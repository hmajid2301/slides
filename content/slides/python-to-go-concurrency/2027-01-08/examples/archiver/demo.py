"""Run every attempt against a local fake S3 under the same load and print one table.

python3 demo.py            # about 40 s
python3 demo.py --quick    # 2 s per variant
"""

import argparse
import json
import os
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request
from pathlib import Path

HERE = Path(__file__).parent
S3 = "http://127.0.0.1:29000"
LATENCY, LIMIT, WORKERS = "20ms", 64, 48
CLIENTS, EVENTS, LOGS = 16, 20, 1000


def http(method, url):
    with urllib.request.urlopen(urllib.request.Request(url, method=method), timeout=5) as resp:
        return resp.read()


def ensure_free(port):
    try:
        socket.create_connection(("127.0.0.1", port), timeout=0.2).close()
    except OSError:
        return
    sys.exit(f"port {port} is already in use; stop whatever is listening there first")


def wait_for(port):
    for _ in range(100):
        try:
            urllib.request.urlopen(f"http://127.0.0.1:{port}/", timeout=0.2)
        except urllib.error.HTTPError:
            return
        except OSError:
            time.sleep(0.05)
            continue
        return
    raise RuntimeError(f"nothing listening on {port}")


def cpu_seconds(pid):
    fields = Path(f"/proc/{pid}/stat").read_text().rsplit(")", 1)[1].split()
    return (int(fields[11]) + int(fields[12])) / os.sysconf("SC_CLK_TCK")


def run(label, command, port, load, duration):
    ensure_free(port)
    service = subprocess.Popen(command, stderr=subprocess.DEVNULL)
    try:
        wait_for(port)
        http("POST", f"{S3}/reset")
        cpu, start = cpu_seconds(service.pid), time.perf_counter()
        out = subprocess.run(
            [load, "-url", f"http://127.0.0.1:{port}/", "-clients", str(CLIENTS), "-duration", duration,
             "-events", str(EVENTS), "-logs", str(LOGS)],
            check=True, capture_output=True, text=True).stdout
        cores = (cpu_seconds(service.pid) - cpu) / (time.perf_counter() - start)
    finally:
        service.terminate()
        service.wait()
    result, s3 = json.loads(out), json.loads(http("GET", f"{S3}/stats"))
    tried = s3["stored"] + s3["throttled"]
    lost = 100 * s3["throttled"] / tried if tried else 0
    print(f"{label:<26} {result['rps']:7.1f} {result['p99_ms']:9,.0f} ms {cores:6.1f} {lost:7.0f}%")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--quick", action="store_true")
    duration = "2s" if parser.parse_args().quick else "5s"
    with tempfile.TemporaryDirectory() as tmp:
        bins = {name: str(Path(tmp) / name) for name in ("archiver", "fakes3", "load")}
        for name, pkg in (("archiver", "."), ("fakes3", "./fakes3"), ("load", "./load")):
            subprocess.run(["go", "build", "-o", bins[name], pkg], cwd=HERE, check=True)
        ensure_free(29000)
        fake = subprocess.Popen([bins["fakes3"], "-addr", "127.0.0.1:29000", "-latency", LATENCY, "-limit", str(LIMIT)], stderr=subprocess.DEVNULL)
        try:
            wait_for(29000)
            print(f"{CLIENTS} clients · {EVENTS} events per batch · {LOGS} log lines per event · "
                  f"S3: {LATENCY} per PUT, 503 above {LIMIT} at once · {os.cpu_count()} CPU cores\n")
            print(f"{'':<26} {'req/s':>7} {'p99':>12} {'cores':>6} {'lost':>8}")
            py = [sys.executable, "-I", str(HERE / "service.py"), "--port", "28082", "--s3", f"{S3}/telemetry"]
            go = [bins["archiver"], "-addr", "127.0.0.1:28081", "-s3", f"{S3}/telemetry", "-workers", str(WORKERS), "-mode"]
            run("Python, loop", py, 28082, bins["load"], duration)
            run("Python, 8 threads", py + ["--threads", "8"], 28082, bins["load"], duration)
            run("Go, loop", go + ["loop"], 28081, bins["load"], duration)
            run("Go, go per event", go + ["spawn"], 28081, bins["load"], duration)
            run("Go, queue + 1 worker", go + ["queue"], 28081, bins["load"], duration)
            run(f"Go, queue + {WORKERS} workers", go + ["pool"], 28081, bins["load"], duration)
        finally:
            fake.terminate()
            fake.wait()


if __name__ == "__main__":
    main()
