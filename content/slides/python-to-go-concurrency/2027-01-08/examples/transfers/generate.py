"""Write a day of fake money-transfer logs as JSON Lines files."""

import argparse
import json
import random
from pathlib import Path

CORRIDORS = ["GBP-KES", "GBP-NGN", "GBP-UGX", "USD-KES", "EUR-NGN", "GBP-GHS"]
STATUSES = ["completed"] * 8 + ["failed", "refunded"]


def generate(out, files, rows, seed=8):
    rng = random.Random(seed)
    out.mkdir(parents=True, exist_ok=True)
    paths = []
    n = 0
    for i in range(1, files + 1):
        path = out / f"part-{i:03}.jsonl"
        lines = []
        for _ in range(rows):
            n += 1
            lines.append(json.dumps({
                "id": f"tr_{n:07}",
                "corridor": rng.choice(CORRIDORS),
                "amount_minor": rng.randrange(1_000, 500_000),
                "status": rng.choice(STATUSES),
                "created_at": f"2027-01-07T{n % 24:02}:{n % 60:02}:00Z",
            }))
        if i == 3:
            lines[811] = lines[811][:40]  # A truncated line: part-003 gets rejected.
        path.write_text("\n".join(lines) + "\n")
        paths.append(path)
    return paths


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("out", type=Path)
    parser.add_argument("--files", type=int, default=200)
    parser.add_argument("--rows", type=int, default=5_000)
    args = parser.parse_args()
    generate(args.out, args.files, args.rows)
