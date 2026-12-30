"""Generate a day of transfer logs, then aggregate it four ways and compare."""

import json
import os
import subprocess
import sys
import tempfile
from pathlib import Path
from time import perf_counter

from generate import generate

HERE = Path(__file__).parent
FILES, ROWS = 200, 10_000


def timed(label, command):
    start = perf_counter()
    out = subprocess.run(command, check=True, capture_output=True, text=True).stdout
    seconds = perf_counter() - start
    result = json.loads(out)
    return label, seconds, result["totals"], result["errors"]


def main():
    workers = os.cpu_count() or 1
    data = HERE / "data"  # Generated once, then reused: the live demo starts instantly.
    paths = sorted(data.glob("*.jsonl")) or generate(data, files=FILES, rows=ROWS)
    with tempfile.TemporaryDirectory() as tmp:
        binary = str(Path(tmp) / "aggregate")
        subprocess.run(["go", "build", "-o", binary, "."], cwd=HERE, check=True)
        py = [sys.executable, str(HERE / "aggregate.py"), str(data)]
        runs = [
            timed("Python, one file at a time", py),
            timed("Python, 8 threads", py + ["--threads", "8"]),
            timed("Go, one file at a time", [binary, "-dir", str(data), "-workers", "1"]),
            timed(f"Go, {workers} workers", [binary, "-dir", str(data), "-workers", str(workers)]),
        ]
    print(f"{len(paths)} files · {len(paths) * ROWS:,} transfers · {workers} CPU cores\n")
    for label, seconds, _, errors in runs:
        print(f"{label:<28} {seconds:5.1f} s · {len(errors)} file rejected")
    totals = [run[2] for run in runs]
    assert all(t == totals[0] for t in totals), "totals differ"
    print("\nSame totals every time. Rejected:", runs[-1][3][0])
    for corridor, amount in sorted(totals[0].items()):
        print(f"  {corridor}  {corridor[:3]} {amount / 100:>15,.2f}")


if __name__ == "__main__":
    main()
