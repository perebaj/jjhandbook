# Mini-Almoxarifado & Bancada de Eletrônica

Lista de referência para montar um estoque base de componentes discretos e instrumentos de bancada no Brasil (**Florianópolis / SC — rede 220 V**), com fontes verificadas e faixas de preço em R$.

---

## Lojas de referência

### Brasil (pronta entrega, sem surpresa alfandegária)
- [**Proesi**](https://proesi.com.br/) — Blumenau/SC (frete rápido para Florianópolis); forte em componentes avulsos, fontes de bancada e instrumentos.
- [**Usinainfo**](https://www.usinainfo.com.br/) — kits grandes de componentes (até 1.400+ peças), analisador lógico USB, módulos e ferramentas.
- [**MakerHero**](https://www.makerhero.com/) — placas oficiais (Raspberry Pi Pico, ESP32, STM32), sensores e protoboards.
- [**Baú da Eletrônica**](https://www.baudaeletronica.com.br/) — componentes discretos avulsos, resistores, capacitores e kits de reposição.
- [**Eletrogate**](https://www.eletrogate.com/) — módulos de prototipagem rápida, sensores e kits de bancada.

### Internacional (para pacotes `< US$ 50` / peças específicas)
- [**Tayda Electronics**](https://www.taydaelectronics.com/) — referência mundial em custo-benefício para resistores filme metálico 1%, op-amps (`TL072`, `NE5532`), potenciômetros, jacks e enclosures Hammond (ótimo para pedais de guitarra e analógica).
- [**LCSC**](https://www.lcsc.com/) — componentes originais (SMD/THT) com datasheet verificado.
- [**Pine64**](https://pine64.com/) — fabricante oficial do ferro de solda **Pinecil V2**.

---

## 1. Bancada Essencial (Fase 1 — Entrada)

Foco em começar rápido sem imobilizar R$ 4k+ em osciloscópio no dia 1.

| Equipamento | Modelo | Faixa estimada (R$) | Onde encontrar | Observação |
| --- | --- | --- | --- | --- |
| Osciloscópio inicial | **Raspberry Pi Pico** + firmware [Scoppy](https://github.com/fhdm-dev/scoppy) | R$ 35 – 45 | [MakerHero](https://www.makerhero.com/) / [Usinainfo](https://www.usinainfo.com.br/) | ~100 kHz úteis, entrada 0–3,3 V (usar divisor resistivo + diodos de proteção). Cobre áudio, pedal e sinais lentos. |
| Analisador lógico | **USB 24 MHz 8 canais** (compatível Saleae + [PulseView](https://sigrok.org/wiki/PulseView)) | R$ 40 – 80 | [Usinainfo](https://www.usinainfo.com.br/) / ML | Decodifica `UART`, `SPI`, `I2C` e `DShot` byte a byte — essencial para firmware. |
| Ferro de solda | **Pinecil V2** + fonte USB-C PD 65 W | R$ 250 – 400 | [Pine64](https://pine64.com/) / AliExpress / ML | THT e SMD; adicionar estação T12 depois para fios grossos / XT60. |
| Multímetro | **UNI-T UT61E+** (True RMS, 22.000 contagens) | R$ 450 – 650 | Lojas BR / ML | Precisão excelente para polarização de transistores, continuidade e trilhos de alimentação. |
| Fonte de bancada | **Wanptek 30 V / 10 A** (DPS3010U / TPS3010) | R$ 350 – 600 | [Proesi](https://proesi.com.br/) / ML / KaBuM | Limitação de corrente salva placas no primeiro energizamento. |
| Impressora 3D | **Bambu Lab A1 mini** + filamento PLA/PETG | R$ 2.100 – 2.500 | Loja oficial BR / ML | Essencial desde o início: gabinetes (RFID, Sweep Kit, Laser Surround), suportes de câmera/lente (Star-Tracker, Multispectral) e peças de robótica. |
| Consumíveis de solda | Estanho, fluxo, malha dessoldadora, pinça ESD, fios silicone, termo-retrátil, exaustor | R$ 250 – 400 | [Proesi](https://proesi.com.br/) / [Usinainfo](https://www.usinainfo.com.br/) | Comprar uma vez e repor conforme uso. |

**Subtotal Fase 1 (entrada):** ~**R$ 3.475 – 4.675**

---

## 2. Mini-Almoxarifado de Componentes Discretos

Evitar kits "Arduino" genéricos cheios de módulos brinquedo; montar caixas organizadoras de componentes básicos que servem para qualquer projeto analógico, RF ou embarcado.

| Categoria | Itens exatos para ter na gaveta | Faixa estimada (R$) | Fontes recomendadas |
| --- | --- | --- | --- |
| **Resistores (1/4 W, filme metálico 1%)** | 600–1.000 peças, série E24 (`10 Ω` a `1 MΩ`) — preferir filme metálico 1% (azuis) por menor ruído em áudio e TIA | R$ 35 – 60 | [Usinainfo](https://www.usinainfo.com.br/) / [Baú da Eletrônica](https://www.baudaeletronica.com.br/) / [Tayda](https://www.taydaelectronics.com/) |
| **Capacitores** | Cerâmicos (`10 pF`–`100 nF`, bastante `100 nF` para desacoplamento), poliéster/filme (áudio) e eletrolíticos (`1 µF`–`1000 µF`, 25 V/50 V) | R$ 45 – 80 | [Usinainfo](https://www.usinainfo.com.br/) / [Tayda](https://www.taydaelectronics.com/) |
| **Diodos** | `1N4148` (sinal rápido / clipping), `1N4007` (retificador / proteção reversa), `1N5819` (Schottky) e Zeners (`3,3 V`, `5,1 V`, `12 V`) | R$ 25 – 45 | [Baú da Eletrônica](https://www.baudaeletronica.com.br/) / [Tayda](https://www.taydaelectronics.com/) |
| **Transistores (BJT + MOSFET)** | NPN: `2N3904`, `2N2222`, `BC547` · PNP: `2N3906`, `BC557` · MOSFETs: `2N7000` (sinal) e `IRLZ44N` (lógica 3,3 V / 5 V para cargas) | R$ 40 – 75 | [Proesi](https://proesi.com.br/) / [Tayda](https://www.taydaelectronics.com/) |
| **Op-Amps & CIs clássicos** | `TL072` (JFET baixo ruído — pedal/áudio), `NE5532` (áudio Hi-Fi), `LM358` (uso geral), `LM393` (comparador), `NE555`, reguladores `LM7805` e `AMS1117-3.3` | R$ 50 – 90 | [Tayda](https://www.taydaelectronics.com/) / [Proesi](https://proesi.com.br/) / [LCSC](https://www.lcsc.com/) |
| **Prototipagem & controles** | 2× protoboard 830 pontos, jumpers rígidos, kit potenciômetros (`10k`, `50k`, `100k`, `500k`), push-buttons, LEDs e soquetes DIP-8 | R$ 60 – 100 | [MakerHero](https://www.makerhero.com/) / [Eletrogate](https://www.eletrogate.com/) / [Usinainfo](https://www.usinainfo.com.br/) |

> **Atalho prático:** a [Usinainfo](https://www.usinainfo.com.br/) vende combos fechados de ~1.400 peças (resistores + capacitores + diodos + transistores + LEDs) por ~R$ 90–140 — basta complementar com a caixinha de **Op-Amps/CIs** e **protoboards/potenciômetros**.

**Subtotal Mini-Almoxarifado:** ~**R$ 255 – 450**

---

## 3. Upgrades Futuros (conforme os projetos exigirem)

Comprar apenas quando o projeto seguinte bater no limite da bancada inicial:

| Equipamento | Modelo | Faixa estimada (R$) | Quando destravar |
| --- | --- | --- | --- |
| Osciloscópio portátil (bateria) | **ZOYI ZT-703S** (2 ch, 50 MHz, 3-em-1) | R$ 450 – 850 | Antes de **Class D**, **Laser Warning Receiver** ou **BLDC** (roda na bateria = isolado da rede). |
| Osciloscópio de bancada *(opcional)* | **Rigol DHO804** (70 MHz, 4 ch, 12-bit) | R$ 3.600 – 4.800 | Quando precisar de 4 canais simultâneos e alta resolução (gate-drive / controle). |
| Fonte alta potência | **Riden RD6018** (60 V / 18 A) — kit completo | R$ 1.100 – 1.600 | Para **Class D 48 V** e **BLDC Controller** (adicionar resistor de freio para regeneração). |
| Sonda diferencial | **Micsig DP750-100** | R$ 1.300 – 1.700 | Obrigatória antes de medir gate-drive high-side ou saídas BTL com osciloscópio aterrado. |
| VNA (RF 1–6 GHz) | **LiteVNA-64** + cabos SMA | R$ 1.100 – 1.500 | Para **Geometric RF Filter** e antenas UHF. |

---

## Resumo de desembolso imediato

- **Fase 1 (Bancada Essencial + Bambu A1 mini) + Mini-Almoxarifado completo:** ~**R$ 3.730 – 5.125**
- **Com upgrade imediato para osciloscópio portátil (ZOYI ZT-703S):** ~**R$ 4.180 – 5.975**
