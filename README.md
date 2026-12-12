# Sifr LeetCode Audit Corpus

This repository contains LeetCode-style Sifr fixtures used to audit algorithmic
compatibility and compare Sifr behavior against paired Python references.

Fixtures live under `src/`. Each registered problem has Sifr, Python,
JavaScript, Rust, and Go implementations with the same filename stem.

## Go example tests

Use Go 1.27.5 and Python 3.10+ from the repository root. Each assertion in
the Python reference maps to a separate Go test in `src/<problem>_test.go`,
numbered from 1 in source order. The 16 `_v2` solutions follow their Sifr
examples. Stateful tests rebuild their own setup, including earlier operations
that change the result.

```bash
# Run the second assertion only.
python3 run_go_examples.py 0001_two_sum --example 2

# Run all assertions for one solution.
python3 run_go_examples.py 0001_two_sum

# Run all solutions.
python3 run_go_examples.py
```

The runner checks that every selected assertion has a passing Go test.
You can also use Go directly with the solution, its tests and the shared helpers.

```bash
go test -v -run '^TestExample2$' src/0001_two_sum.go src/0001_two_sum_test.go src/examples_test.go
```

Benchmark builds exclude all `_test.go` files. They still validate the shared
benchmark fixtures independently.

## Go and Rust benchmarks

Use Go 1.27.5 and a Rust compiler supporting edition 2024. To check the
solutions against the shared fixtures, run this from the repository root.

```bash
python3 benchmarks/bench.py run --language rust --language go --check-only
```

Each Go solution is an independent LeetCode snippet. Names such as `Constructor`
and `search` recur across problems. The [benchmark harness](benchmarks/README.md)
builds one file at a time with the required node types and entrypoint.
See the [Rust and Go results](benchmarks/rust-vs-go.md) for timing and memory measurements.

## Use With `sifr-lang/sifr`

Use this repository from a `sifr-lang/sifr` checkout. The expected path is:

```bash
audits/leetcode
```

Fixture paths are then rooted at `audits/leetcode/src`.

To clone or update the corpus, run this from the Sifr checkout:

```bash
scripts/clone_subrepos.sh
```

That script is idempotent: it clones missing sub-repositories and updates
existing ones.

## Repository Layout

- `src/` contains the LeetCode `.sifr` fixtures and paired Python references.
- `run_audit.py` runs the current corpus audit helper.

## Common Commands

Run the audit helper from this repository root:

```bash
python3 run_audit.py
```
