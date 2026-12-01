# Detectando telemetria duplicada em voo

**Detecção em fluxo com memória limitada**

*Por Jonathan Silva · 30 de novembro de 2026 · FOSDEM 2027 — Monitoring & Observability*

> Uma configuração errada nos OpenTelemetry Collectors pode enviar a mesma telemetria várias vezes pela rede, multiplicando a conta sem trazer nenhuma informação nova. Consultar o banco de dados depois que os dados já foram gravados não suporta essa conta em escala. Levar a detecção para o fluxo ao vivo em Go resolve a matemática — até que dezenas de milhares de serviços ativos, o custo oculto de mapas em Go e ondas de despejo de memória imponham duas lições duras em produção.

---

A maioria das discussões sobre custo de observabilidade concentra-se em amostragem, logs verbosos demais ou rótulos de métricas com valores únicos em excesso. Ainda assim, um dos problemas mais caros em um fluxo OpenTelemetry (OTLP) é muito mais simples: **entregar exatamente o mesmo registro mais de uma vez pela rede**. O mesmo *span*, a mesma linha de log ou o mesmo ponto de métrica — com o mesmo instante de evento — chega repetidas vezes.

As causas são comuns para quem opera coletores em Kubernetes: várias réplicas coletando o mesmo alvo sem coordenar quem é o responsável, um exportador antigo esquecido após uma migração ou um coletor encaminhando o mesmo tráfego por dois caminhos de saída ao mesmo tempo. O resultado é uma conta de ingestão, armazenamento e consulta multiplicada para zero informação adicional.

Esse tipo de cópia de rede é fácil de confundir com uma *tempestade de logs*, na qual uma aplicação imprime a mesma mensagem de erro milhares de vezes em momentos diferentes. Os dois problemas têm causas e correções opostas: uma tempestade de logs é defeito na aplicação (cópias com instantes distintos), enquanto a duplicação de transporte é defeito na configuração dos coletores (a mesma medição com o mesmo instante exato). Detectar o defeito de configuração sem estourar a memória exige repensar onde e como contamos registros únicos.

| Estágio do Projeto | Crescimento de Memória | O Que Quebrou | Mudança Arquitetural |
| --- | --- | --- | --- |
| **`COUNT(DISTINCT)` no banco após gravar** | Cresce com total de linhas, $O(N_{\text{linhas}})$ | Banco estourou memória sobre centenas de milhões de linhas | Abandonar consultas em lote; mover detecção para o fluxo ao vivo |
| **Contador em fluxo + mapas exatos em Go** | Limitado por fluxo, ilimitado entre fluxos | 990 MiB de heap em contêiner de 1 GiB com 86.672 fluxos; trava de GC | Criar teto global de entradas exatas (5M) e reduzir piso por fluxo para 20k |
| **Teto global drenando apenas até 90%** | Limitado globalmente, instável perto do teto | Despejos a cada 0,7 s, 83 avisos, alocações de 16 KB, fila de 44k | Drenar até 70%, usar contadores de 4 KB ($p=12$) no despejo forçado e limitar logs |
| **Hash de recurso reaproveitado + chaves `struct`** | Limitado globalmente, <500 ns/registro | 30,9% das alocações recalculando os mesmos atributos de recurso | Calcular o hash do recurso uma vez por bloco OTLP (~5× mais rápido em métricas) |

*Tabela 1: Evolução do detector de telemetria duplicada, das consultas no banco após gravação até um motor em fluxo escrito em Go com memória limitada (novembro de 2026).*

## I. Por que um banco de dados não resolve

A maneira mais natural de procurar registros duplicados é consultar o banco de observabilidade depois que os dados já chegaram: agrupar por sinal, escopo e serviço em uma janela de tempo e calcular `count() / count(DISTINCT record_hash)`. Em um ambiente pequeno, isso funciona. Em volume real de telemetria, desmorona.

Verificar unicidade exata sobre cada registro exige memória proporcional ao número de linhas da janela, $O(N_{\text{linhas}})$. Somando *traces*, logs e métricas, uma operação grande facilmente produz centenas de milhões de registros por janela — em taxas próximas de **15,6 bilhões de registros por dia** (~180.000 registros/s no total, com métricas atingindo picos de 148.000 pontos/s). Nenhum banco analítico compartilhado comporta gigabytes de tabelas de hash por consulta apenas para descobrir se um exportador foi duplicado, e rodar a verificação em lotes semanais atrasa a detecção em dias.

Mover a pergunta para o fluxo de entrada (construído e testado sob carga em uma pilha 100% open source: OpenTelemetry Collector, NATS e Go) inverte o problema. Cada registro passa pela rede uma única vez. Em vez de guardar registros ou comparar pares, o detector mantém apenas dois números por fluxo `(sinal, escopo, serviço)` em uma janela fixa de 15 minutos:

1. `total`: contagem inteira exata de registros elegíveis.
2. `unique`: contagem estimada de registros distintos, mantida por um pequeno contador probabilístico de tamanho fixo (um *sketch*) baseado no algoritmo HyperLogLog (HLL).

O fator de duplicação é simplesmente `total / unique`. Fator `1,0` significa que cada registro trouxe informação nova; fator `N` significa que cada medição foi paga `N` vezes. Como os processadores de lote dos coletores normalmente descarregam a cada poucos segundos, cópias chegam com uma pequena diferença $\Delta t$ entre si; escolher uma janela $W$ muito maior que $\Delta t$ (por exemplo, $W = 900\text{ s}$) mantém a fração de pares divididos na fronteira perto de $\Delta t / W$, na casa de poucos por cento.

O HyperLogLog usa $m = 2^p$ registradores de 1 byte (16 KB para $p = 14$, com erro padrão relativo $\mathrm{RSE} \approx 1{,}04 / \sqrt{m} \approx 0{,}81\%$). Como essa estimativa pode errar um pouco para menos ou para mais — e subestimar o denominador inflaria artificialmente a razão —, protegemos contra falsos positivos empurrando o denominador para cima em três desvios-padrão:

$$\frac{\text{total}}{\hat{u} \times (1 + 3 \cdot \mathrm{RSE})} \ge 1{,}2$$

exigido em **duas janelas consecutivas**. Por construção, o erro de estimativa pode atrasar um caso limítrofe perto de 1,2×, mas *jamais* inventa um alarme falso em um fluxo saudável.

## II. Identidade é a parte mais difícil

A aritmética de `total / unique` é direta; decidir *quando dois registros OTLP representam a mesma medição* é onde moram os bugs sutis.

A identidade deve incluir o registro **inteiro** por padrão e remover apenas uma lista curta de campos comprovadamente seguros para ignorar, em vez de escolher manualmente só alguns campos para entrar no hash. Deixar campos de fora sem critério faz registros diferentes parecerem idênticos e fabrica duplicação falsa. Em nossa captura de calibração, ignorar todos os atributos de `Resource` do OTLP (os metadados que identificam a origem do dado, como `k8s.pod.name` e `k8s.namespace.name`) para simplificar o hash fez medições de pods distintos colidirem e criou **517.000 falsos grupos duplicados** apenas no `k8sclusterreceiver`.

Três regras mantêm a identidade honesta:

- **Ordem canônica de atributos:** Mapas de atributos OTLP não garantem ordem de serialização, e dois Collectors podem emitir os mesmos atributos em ordens distintas. As chaves precisam ser ordenadas antes do hash para que a identidade dependa do conteúdo, não da serialização.
- **O timestamp de evento fica na identidade:** Apenas registros com timestamp de evento positivo entram na contagem (o timestamp de observação local do coletor não serve, pois cada coletor carimba seu próprio relógio). Manter o instante exato do evento no hash separa cópias de rede (mesmo nanossegundo) de mensagens repetidas pela aplicação em momentos diferentes.
- **Dois perfis de identidade em camadas:** Todo registro é calculado no perfil *Exato* (registro completo, recurso e timestamp incluídos), pegando fan-out de gateway e exportadores duplicados. Registros oriundos de receptores do Collector (`prometheusreceiver`, `k8sclusterreceiver`) também passam pelo perfil *Sem Carimbo do Collector*, excluindo chaves de mensageiro carimbadas pelo `resourcedetection` (`host.*`, `k8s.node.*`, `os.*`).

A lista de exclusões obedece estritamente à evidência de replay: chaves excluídas devem identificar o *mensageiro*, jamais o alvo medido. Em 200 grupos amostrados de fan-out de scrapers, `host.*` e `k8s.node.*` variaram em 200 de 200 grupos, enquanto `k8s.cluster.name`, `cloud.availability_zone` e `service.instance.id` variaram em zero — portanto zona e cluster permaneceram na identidade. Crucialmente, o perfil sem carimbo nunca se aplica a escopos de SDK, onde `host.*` descreve a própria instância da aplicação.

## III. Por que bancos de séries temporais não salvam você

Uma reação comum de quem opera métricas é perguntar: *"Bancos de séries temporais já não bloqueiam amostras duplicadas no mesmo timestamp?"* Bloqueiam — mas apenas sob uma condição rígida que topologias de OpenTelemetry Collectors quebram com facilidade: **todos os rótulos (*labels*) das duas amostras precisam ser idênticos**.

No Prometheus, Mimir, Thanos e VictoriaMetrics, a trava de timestamp único atua *por série temporal* (nome da métrica + conjunto exato de rótulos). Quando dois Collectors em nodes diferentes do Kubernetes coletam o mesmo alvo e aplicam `resourcedetection` (`host.name`, `k8s.node.name`), promover esses atributos para rótulos transforma a cópia em uma **série temporal totalmente nova**. Nenhum conflito de timestamp dispara, a cardinalidade de séries ativas dobra e agregações como `sum(rate(...))` passam a exibir o dobro do tráfego real.

Mesmo quando os rótulos *são* idênticos, a deduplicação no banco tem três limites estruturais: (1) os mecanismos de alta disponibilidade no Mimir (`ha_tracker`) e no Thanos (`--query.replica-label`) exigem configuração explícita de rótulos de cluster e réplica — exportadores duplicados por acidente passam direto; (2) o Thanos deduplica só na consulta e o VictoriaMetrics durante compactações em segundo plano, ou seja, o tráfego redundante ainda atravessa rede e ingestão; e (3) logs e traces em bancos append-only (ClickHouse, Loki, Tempo) não têm nenhuma trava de timestamp único.

| Backend | Mesmos Rótulos + Mesmo Timestamp | Atributos Diferentes do Collector (`host.*`, `k8s.node.*`) | Ponto Cego Operacional |
| --- | --- | --- | --- |
| **Prometheus (TSDB + OTLP)** | Mesmo valor ignorado; valor distinto rejeitado (`ErrDuplicateSampleForTimestamp`) | Atributos promovidos criam uma **nova série**; sem colisão | Só por série; apenas métricas; duplicatas ainda chegam na ingestão |
| **Grafana Mimir** | Distribuidor rejeita amostras conflitantes no mesmo timestamp | Tratadas como séries distintas se rótulos HA não baterem | `ha_tracker` exige rótulos explícitos `cluster` + `__replica__` |
| **Thanos** | Deduplicação na consulta mescla timestamps idênticos de HA | Recusa mesclar se *qualquer* rótulo além de `replica` diferir | Ambas as cópias são ingeridas e gravadas; exige `--query.replica-label` exato |
| **VictoriaMetrics** | Com `-dedup.minScrapeInterval`, mantém timestamp mais novo (maior valor no empate) | Só deduplica conjuntos de rótulos idênticos; nodes distintos ficam separados | Exige intervalo explícito; tráfego redundante ainda cruza a ingestão |
| **ClickHouse / Loki / Tempo** | Armazenamento append-only aceita cópias byte-idênticas | Toda cópia é gravada e consultada | Não existe trava de timestamp único para logs ou spans |

*Tabela 2: Como os principais backends open source de observabilidade reagem a telemetria duplicada no mesmo timestamp, e por que carimbos do Collector criam um ponto cego silencioso. Comportamento e parâmetros verificados na documentação oficial em dezembro de 2026.*

## IV. Falha 1: "Poucos MBs" era mentira

O documento de projeto inicial afirmava que a memória ficaria na casa de "poucos megabytes". Essa conta precificou apenas os sketches HyperLogLog e esqueceu o conjunto exato.

Abaixo de um piso por chave (`volume_floor`, originalmente 100.000 registros por janela), o erro do HLL domina o limiar de 1,2×; por isso, chaves pequenas eram contadas exatamente em um `map[uint64]struct{}` em Go com erro zero. No papel, uma chave de 8 bytes parece barata. Em Go 64 bits, somando cabeçalhos de buckets e fator de carga, cada entrada viva custa na prática **~35 bytes**.

A produção expôs a lacuna de imediato. Frotas reais de telemetria têm cauda longa pesada: **86.672 chaves rastreadas**, milhares delas estacionadas na casa das dezenas de milhares de registros por janela — grandes o bastante para segurar mapas pesados, pequenas o bastante para nunca cruzar o piso de promoção de 100.000 registros. Ainda na primeira janela de 15 minutos, `go.memory.used` atingiu **990 MiB contra um limite de 1 GiB**. O coletor de lixo (GC) rodou quase sem parar tentando segurar o teto e a vazão desabou bem abaixo da taxa de chegada.

A falha era estrutural: `volume_floor` limitava o pior caso de *uma* chave, não a soma entre todas. A correção introduziu um segundo teto determinístico: `global_exact_entry_budget` (padrão de 5.000.000 de entradas, ~175 MiB somando chaves, janelas e perfis), aliado à redução de `volume_floor` de 100.000 para 20.000. Sempre que uma nova entrada estouraria o orçamento global, o motor executa uma **varredura de despejo**: seleciona os maiores mapas exatos em memória e os converte antecipadamente em sketches HyperLogLog compactos até o total cair abaixo de um alvo de drenagem. A memória passou a ser limitada por configuração, não pela cardinalidade recebida.

## V. Falha 2: Tempestade de despejos perto do teto

O orçamento global evitou OOMs no rollout seguinte, mas não saiu barato. Perto do fim de cada janela de 15 minutos, essa varredura de despejo (convertendo os maiores mapas exatos em sketches) passou a disparar a cada poucos segundos — acumulando 37, 76, 179, 455, 1.067, 2.009, 2.696 e 3.125 rastreadores despejados em cerca de um minuto.

Duas decisões interagiram para causar essa tempestade de despejos. Primeiro, a varredura drenava o conjunto exato apenas até uma **marca d'água de 90%**, deixando folga tão curta que o fluxo contínuo enchia a lacuna em menos de um segundo. Segundo, cada rastreador despejado alocava um HyperLogLog completo de $p = 14$ (16 KB). Despejar milhares de rastreadores em rajada criava uma tempestade secundária de alocações, enquanto gravar um log de aviso sem limite a cada varredura transformava o próprio detector em um problema de volume de logs.

Três mudanças independentes resolveram o quadro:

1. **Drenagem mais profunda (folga de memória):** Reduzir o alvo de drenagem de `0,9` para `0,7`, comprando um minuto inteiro de fôlego por varredura em vez de frações de segundo.
2. **Sketches menores no despejo forçado:** Rastreadores promovidos cedo pelo orçamento global usam $p = 12$ (4 KB em vez de 16 KB). A margem de $3\sigma$ sobe de 2,4% para 4,8%, ainda confortavelmente dentro da folga de 20% do limiar 1,2×, cortando em 4× o impacto de memória das rajadas.
3. **Logs com rate-limit, métricas livres:** Limitar o log de aviso a uma linha agregada por minuto, mantendo um contador OTel sem limite para toda varredura.

Reproduzida de ponta a ponta em um teste de carga em contêiner de 17 minutos cruzando um fechamento de janela (OpenTelemetry Collector + NATS + Go):

| Métrica (Teste de Carga 17 min) | Antes | Depois |
| --- | ---: | ---: |
| Marca d'água / HLL forçado | 0,9 / $p=14$ | 0,7 / $p=12$ |
| Linhas de aviso de despejo | 83 | 9 |
| Menor intervalo entre varreduras | 0,7 s | 60,1 s |
| Pico de memória (teto 2 GiB) | 2.048 MiB (100%) | 1.789 MiB (87%) |
| Fila pendente ao parar carga | 44.231 msgs | 0 msgs |

*Tabela 3: Comparativo antes/depois da correção das tempestades de despejo em teste de carga de 17 minutos em taxa 1× de produção (medido em novembro de 2026).*

## VI. Desempenho em Go e limites honestos

Com a memória domada, a CPU voltou a ser o gargalo sob nosso orçamento de 2 µs/registro. O perfilamento em lotes com formato de produção (1.700 pontos de métrica por mensagem compartilhando 14 atributos de recurso) revelou 30,9% das alocações e 21% da CPU gastas recalculando os mesmos atributos de recurso para cada ponto do lote.

Calcular um `ResourceHasher` uma única vez por bloco OTLP e clonar seu estado por registro derrubou o hash de métricas de **~1.200 ns para 225 ns/registro** — ganho de cerca de **5×** e metade das alocações, validado por testes de propriedade contra o caminho ingênuo sob ordens embaralhadas de atributos. Dois ajustes adicionais em Go reforçaram o ganho: trocar chaves de mapa baseadas em strings concatenadas com NUL pela própria `struct` comparável (`map[Key]*keyState`) cortou `B/op` em 16,6–29,7%, e reutilizar buffers em pool com `slices.SortFunc` eliminou a reflexão na ordenação. Entre traces, logs e métricas, `Engine.Apply` sustenta **382–452 ns/registro**.

Três limites honestos permanecem em aberto:

- **Sem justiça por tenant:** Um orçamento global compartilhado permite que uma organização "baleia" de altíssima cardinalidade expulse cedo o conjunto exato de uma organização pequena. Particionar consumidores por prefixo de tenant é o caminho natural quando o isolamento for necessário.
- **Restrição de réplica única por consumidor:** Rodar duas réplicas no mesmo consumidor divide cópias duplicadas entre processos, rebaixando silenciosamente `total / unique` abaixo do limiar de disparo — uma falha mais discreta que um crash, pois nada quebra visivelmente.
- **Nunca "corrija" com processador de deduplicação:** Um processador de deduplicação no Collector mascara a má configuração, adiciona estado custoso ao pipeline e não enxerga cópias entre instâncias independentes. A correção correta é sempre remover a rota redundante ou ajustar a eleição de líder.

## Referências

1. Flajolet, P., Fusy, É., Gandouet, O. & Meunier, F. *HyperLogLog: the analysis of a near-optimal cardinality estimation algorithm.* DMTCS Proc. (AofA '07) AH, 127–146 (2007).
2. OpenTelemetry Specification. *OTLP Protocol and Semantic Conventions* (Resource Detection & Collector Receivers). CNCF (2026).
3. Go Runtime Authors. *SwissTable / Map Implementation and Memory Overhead in 64-bit Go.* Go Standard Library Runtime Notes (2025–2026).
