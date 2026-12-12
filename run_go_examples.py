"""Run each solution's Go examples independently of the benchmark suite."""

import argparse
import ast
import json
import subprocess
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

SRC = Path(__file__).resolve().parent / "src"


def reference_count(problem: str) -> int:
    """Each reference assertion has a matching TestExampleN in source order."""
    python = SRC / f"{problem}.py"
    if python.exists():
        tree = ast.parse(python.read_text(encoding="utf-8"))
        return sum(isinstance(node, ast.Assert) for node in ast.walk(tree))
    # The alternate _v2 solutions only have Sifr examples.
    lines = (SRC / f"{problem}.sifr").read_text(encoding="utf-8").splitlines()
    return sum(line.lstrip().startswith("assert ") for line in lines)


def run_examples(problem: str, example: int | None) -> tuple[int, str]:
    count = reference_count(problem)
    if not count or (example is not None and not 1 <= example <= count):
        return 0, f"{problem} has {count} reference examples"
    indices = [example] if example is not None else range(1, count + 1)
    expected = {f"TestExample{i}" for i in indices}
    cmd = ["go", "test", "-json", "-count=1", "-timeout=30s"]
    if example is not None:
        cmd += ["-run", f"^TestExample{example}$"]
    # Each solution is a standalone snippet. Never link unrelated constructors.
    cmd += [f"{problem}.go", f"{problem}_test.go", "examples_test.go"]
    result = subprocess.run(cmd, cwd=SRC, text=True, capture_output=True)
    events = [json.loads(line) for line in result.stdout.splitlines()]
    passed = {e["Test"] for e in events if e["Action"] == "pass" and "Test" in e}
    if result.returncode:
        log = "".join(e.get("Output", "") for e in events)
        return 0, f"{problem}\n{log}{result.stderr}"
    missing = expected - passed
    if missing:
        return 0, f"{problem} did not run {', '.join(sorted(missing))}"
    return len(expected), ""


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("problem", nargs="?", help="filename stem, e.g. 0001_two_sum")
    parser.add_argument("--example", type=int, help="one-based assertion number")
    args = parser.parse_args()
    problems = sorted(
        path.stem for path in SRC.glob("[0-9]*.go") if not path.name.endswith("_test.go")
    )
    if args.problem is not None:
        if args.problem not in problems:
            parser.error(f"unknown Go solution: {args.problem}")
        problems = [args.problem]
    elif args.example is not None:
        parser.error("--example requires a problem")
    if not problems:
        parser.error("no Go solutions found")

    total = failures = 0
    with ThreadPoolExecutor(max_workers=4) as pool:
        results = pool.map(lambda problem: run_examples(problem, args.example), problems)
        for problem, (count, error) in zip(problems, results):
            if error:
                print(f"FAIL {error}", flush=True)
                failures += 1
            else:
                total += count
                if args.problem:
                    indices = [args.example] if args.example else range(1, count + 1)
                    for index in indices:
                        print(f"PASS {problem}/TestExample{index}")
    if args.problem is None:
        print(f"Passed {total} examples across {len(problems) - failures} solutions. Failed suites: {failures}")
    return int(bool(failures))


if __name__ == "__main__":
    raise SystemExit(main())
