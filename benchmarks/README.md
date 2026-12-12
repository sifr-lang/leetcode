# LeetCode Benchmarks

This directory contains cross-language benchmarks for the LeetCode audit corpus.

## Compare Rust and Go

See the [measured comparison](rust-vs-go.md) and [per-case results](rust-vs-go.csv).

The registry covers 394 problems and 1,178 problem/size pairs. Each runner
checks the same expected output before repeating the solution with the
registered loop count. Go follows the Rust algorithm where existing
implementations differ. Language-specific representations include Go
slices, pointer-based nodes, and 64-bit native integers on amd64.

Use Python 3.10+, Go 1.27.5 (see [go.mod](go.mod)), and Rust with edition
2024 support. For timings install Hyperfine and GNU or BSD `time` on PATH.
The checked-in fixtures are ready to use. From the repository root, run

```bash
# Verify both implementations without timing.
python3 benchmarks/bench.py run --language rust --language go --check-only

# Run all registered sizes and render the comparison.
python3 benchmarks/bench.py run --language rust --language go
python3 benchmarks/bench.py report-html --language rust --language go
```

Append a problem ID such as `0001_two_sum` to either run command to
select a single problem. A single `--language go` also works. The two-language
correctness check compares the runners' checksums after checking each result
against the fixture. The 16 `_v2` files and `0253_meeting_rooms_ii` have Go
ports but no separate Rust benchmark entries.

Hyperfine launches each compiled binary directly. Each sample includes
process startup, fixture parsing, validation, the solution loop and checksums.
Compilation is outside the measurement. The defaults are three warmups,
20 timed runs, and three separate peak RSS samples per language and size.
Short cases can be dominated by startup. Use the stability filter to inspect
variation. In a Rust/Go report the summary includes all matching measurements,
independently of the historical Sifr audit badges.

## Layout

- `problems/<category>.json` declares benchmark problems and size sweeps.
- `harnesses/go.py` generates a typed entrypoint from the runner declaration.
  The `go_*.go.txt` templates supply parsing, formatting, and node helpers.
  The builder copies one solution into its own directory under `generated/go/`.
- `harnesses/rust.py` renders the Rust entrypoint for the same declaration.
- `harnesses/generic.py` owns data-driven benchmark execution: expected output
  solving, Python execution, and full Sifr runner generation from each
  problem's `runner` declaration in `problems/<category>.json`.
- `cases/<category>/<problem_id>.py` owns problem-specific deterministic input
  generation only.
- `generate_fixtures.py` runs each problem case generator, invokes the Python
  reference through the declared generic runner once per fixture to produce
  expected output, and writes fixture pairs.
- `bench.py` builds runners, verifies correctness and measures runtime and
  peak RSS. Repeat `--language` to select any subset of `python`, `sifr`,
  `nodejs`, `rust`, and `go`.
- `report.py` renders the static HTML report from existing JSON results.
- `specs.py` contains shared registry/path helpers used by the tools.
- `fixtures/` stores checked-in deterministic input/output pairs.

Generated entrypoints and native binaries are written under `generated/`.
Raw benchmark exports are written under `results/.raw`. The rendered HTML report
is written to `results/report.html`. These generated paths are ignored by Git.

## Commands

Generate deterministic fixtures:

```bash
python3 benchmarks/generate_fixtures.py
```

Build all runners with the default language selection.

```bash
python3 benchmarks/bench.py build
```

Run the full benchmark suite with production defaults:

```bash
python3 benchmarks/generate_fixtures.py
python3 benchmarks/bench.py run
python3 benchmarks/bench.py report-html
```

Run a quick smoke benchmark:

```bash
python3 benchmarks/generate_fixtures.py 0001_two_sum
python3 benchmarks/bench.py run --runs 2 --warmup 1 0001_two_sum
```

Run only selected implementations:

```bash
python3 benchmarks/bench.py run --language python --language nodejs 0001_two_sum
python3 benchmarks/bench.py report-html --language python --language nodejs
```

If the Sifr compiler binary is not at `../../target/release/sifr` or
`../../target/debug/sifr`, set `SIFR_BIN`:

```bash
SIFR_BIN=/path/to/sifr python3 benchmarks/bench.py run
```

The HTML report is written to `benchmarks/results/report.html`. It is generated
from raw JSON exports in `benchmarks/results/.raw` and includes
speedup, CPU user/system time, throughput, per-operation cost, peak RSS,
p50/min/max, and variance status.
