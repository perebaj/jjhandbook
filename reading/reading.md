# My readings and some notes

Instead of one file per article or essay, I'm going to try to keep a list of things I've read and found interesting. I'll try to keep this list up to date, but I'm not going to make any promises.

## [Nobody Cares - Ben Horowitz](https://a16z.com/nobody-cares/)

If nobody cares, the only thing that lefts is to roll up your sleeves and do work.

## [Managing your Go tool versions with go.mod and a tools.go](https://www.jvt.me/posts/2022/06/15/go-tools-dependency-management/)

## [Interviewing Engineer](https://xdg.me/interviewing-engineers/)

- appearance, manners, expressions, interests, resume (DON’T USE THESE)
- knowledge, skills, experience, education, references
- determination, motivation, endurance, communication, integrity

For a junior role: follows directions, asks good questions, writes readable code, makes few obvious error, shows attention to detail.

For a senior role: identifies alternatives, weighs tradeoffs, tailors work to business goals, communicates clearly, pushes back appropriately, teaches best practices, can move between projects and technologies.

## [Pointers a lot of content]

Pointers for performance?
```
- https://youtu.be/ISOjCvpNiYA?si=-pIITjzQWk9VzxYC
- https://youtu.be/b0KoXK8WPq8?si=3n0nGG3-eaXE8Ot1
- https://youtu.be/4m87I_AQ6V8?si=sa6a8Cb8skFGqwbO
```
- [understanding go pointers](https://dave.cheney.net/2017/04/26/understand-go-pointers-in-less-than-800-words-or-your-money-back)
- [There is no pass by reference in go](https://dave.cheney.net/2017/04/29/there-is-no-pass-by-reference-in-go)
- [If a map isn't a reference variable what is it](https://dave.cheney.net/2017/04/30/if-a-map-isnt-a-reference-variable-what-is-it)

## [Unhappy developers stack overflow survey](https://shiftmag.dev/unhappy-developers-stack-overflow-survey-3896/)

## [Things they didn’t teach you about Software Engineering](https://vadimkravcenko.com/shorts/things-they-didnt-teach-you/#h-it-s-not-a-dream-jobhttps://vadimkravcenko.com/shorts/things-they-didnt-teach-you/#h-it-s-not-a-dream-job)

## [Language Mechanics On Stacks And Pointers](https://www.ardanlabs.com/blog/2017/05/language-mechanics-on-stacks-and-pointers.html)

Such a great text about how memory, pointers and stacks work in Go.

## [Myth of thamus and theuth](https://conversational-leadership.net/myth-of-thamus-and-theuth/)

Originally questioned by Socrates and written by Plato, this myth is about the invention of writing and how it would affect the memory of the people.

Theuth, a smarth guy who invented some intresting things, show his inventions to Thamus,saying that his inventions will make the people wiser and improve their memory to spread stories and knowledge. Thamus was against the invention, because for him, the most important thing in that era, was the dialectic, and if people start to write things, they will forget how to convince others with their own words.

## [Probabilistic data structures in Go, part 1 - Anton Zhiyanov](https://antonz.org/probabilistic-data-structures/)

Covers five foundational probabilistic structures in Go (implemented in [`nalgeon/unsure`](https://github.com/nalgeon/unsure), 100–300 LOC each, stdlib only) that trade exactness for large memory savings:

- **Bloom filter** (blocked to fit a 512-bit CPU cache line): set membership with zero false negatives and bounded false positives (~10 bits/item at 1% FPR). Used to skip costly disk or network lookups.
- **Count-min sketch:** approximate frequency table that never undercounts (only overestimates). Useful for rate limiting, alert thresholds, and cache admission.
- **HyperLogLog:** cardinality estimation (~16 KB for ~0.8% error, independent of stream size or item length).
- **T-digest:** streaming quantiles (p50, p99, CDF) in fixed memory (~8 KB, high precision near the tails).
- **Top-k sketch:** finds the *k* most frequent items ("heavy hitters") and their approximate counts using memory proportional only to *k*.

## [Probabilistic data structures in Go, part 2 - Anton Zhiyanov](https://antonz.org/probabilistic-data-structures-2/)

Introduces four newer or more specialized alternatives in `nalgeon/unsure` and compares them against part 1:

- **Binary fuse filter:** static alternative to Bloom filters (built once, no later inserts) using ~25% less memory for the same FPR (~9 bits/item at 0.39% FPR via 3-cell XOR fingerprints). Good fit for immutable database files or fixed blocklists.
- **UltraLogLog:** newer (2024) alternative to HyperLogLog using ~43% less memory for the same error (~8 KB vs. 16 KB), trading slower adds, counts, and merges.
- **Log-linear histogram:** streaming quantiles with a bounded *relative* value error across every quantile (e.g., ±0.39% of the true value in ~14 KB), from median to extreme outliers.
- **MinHash:** fixed-size signatures (e.g., 256 numbers) to estimate Jaccard similarity (`|A∩B| / |A∪B|`) between large sets — useful for near-duplicate documents or overlapping datasets.
