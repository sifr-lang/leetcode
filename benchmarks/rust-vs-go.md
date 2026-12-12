# Rust and Go benchmark results

On December 12, 2026, both implementations passed all 1,178 registered
problem and input-size combinations across 394 problems. Their checksums
matched at the configured loop counts. The [CSV](rust-vs-go.csv) includes
each case's size, loop count, timings in milliseconds and peak RSS in bytes.

| Cases | Count | Rust faster | Go faster | Median Go time / Rust time |
| --- | ---: | ---: | ---: | ---: |
| All | 1,178 | 819 | 359 | 1.285× |
| Both timing series stable | 847 | 616 | 231 | 1.314× |
| Both mean times at least 10 ms | 386 | 254 | 132 | 1.197× |

Each case gets one vote. The ratio divides Go's mean elapsed time for the
case by Rust's. For example, across all cases Go took 28.5% longer at the
median. A stable case has a standard deviation no greater than 10% of the
mean in each language. Small differences in noisy cases may reverse on reruns.

The median peak resident set size was **1.09 MiB for Rust** and **6.47 MiB
for Go**. The median of the case-by-case Go/Rust ratios was 4.07×. RSS covers
the entire process, including each language's runtime.

## How the measurements were taken

- Linux x86-64, AMD EPYC 9V45, four CPUs of quota. Four independent pairs
  ran concurrently. Each pair ran Rust then Go on the same pinned CPU with
  `GOMAXPROCS=1`.
- Go 1.27.5 with `go build` and Rust 1.100.1 with `rustc -O --edition=2024`.
  All binaries were built before timing.
- Hyperfine 1.19.0 ran three warmups and 20 timed samples for each language
  and case, launching the binaries directly. All 47,120 timed samples exited
  successfully. Three separate GNU time runs per language and case supplied
  7,068 memory samples. Each peak is the maximum of those three samples.
- Each timed process includes startup, fixture parsing, expected-output
  validation, repeated solution calls and checksums. Startup and differences
  in input copying and representation can materially affect short cases.

See the [runner instructions](README.md#compare-rust-and-go) to repeat the
suite. The CLI runs cases sequentially by default. The 16 alternate versions
and the additional Meeting Rooms II solution have no separate Rust entries.
All 17 Go variants passed their corresponding base problem's three fixtures.
