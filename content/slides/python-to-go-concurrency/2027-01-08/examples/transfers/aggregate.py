"""Total completed transfers per corridor, sequentially or with threads."""

import argparse
import json
from collections import Counter
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path


def aggregate_file(path):
    totals = Counter()
    with open(path) as f:
        for line_no, line in enumerate(f, 1):
            try:
                transfer = json.loads(line)
            except ValueError as err:
                return Counter(), f"{path.name}: line {line_no}: {err}"
            if transfer["status"] == "completed":
                totals[transfer["corridor"]] += transfer["amount_minor"]
    return totals, None


def aggregate(paths):
    totals, errors = Counter(), []
    for path in paths:
        file_totals, err = aggregate_file(path)
        totals += file_totals
        if err:
            errors.append(err)
    return totals, errors


def aggregate_threads(paths, threads):
    totals, errors = Counter(), []
    with ThreadPoolExecutor(threads) as pool:
        for file_totals, err in pool.map(aggregate_file, paths):
            totals += file_totals
            if err:
                errors.append(err)
    return totals, errors


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("dir", type=Path)
    parser.add_argument("--threads", type=int, default=0, help="0 = one at a time")
    args = parser.parse_args()
    paths = sorted(args.dir.glob("*.jsonl"))
    if args.threads:
        totals, errors = aggregate_threads(paths, args.threads)
    else:
        totals, errors = aggregate(paths)
    print(json.dumps({"totals": dict(sorted(totals.items())), "errors": errors}))
