"""The Python archiver: scrub each event, upload it to S3, answer 200.

python3 service.py              # one event at a time
python3 service.py --threads 8  # a thread pool per batch (uploads overlap, scrubbing doesn't)
"""

import argparse
import http.client
import json
import re
from concurrent.futures import ThreadPoolExecutor
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlsplit

EMAIL = re.compile(r"[\w.+-]+@[\w-]+\.[\w.]+")
IPV4 = re.compile(r"\b\d{1,3}(?:\.\d{1,3}){3}\b")


def scrub(event):
    event["logs"] = [IPV4.sub("<ip>", EMAIL.sub("<email>", line)) for line in event["logs"]]
    return json.dumps(event).encode()


def upload(bucket, key, body):
    url = urlsplit(bucket)
    conn = http.client.HTTPConnection(url.netloc, timeout=5)
    try:
        conn.request("PUT", f"{url.path}/{key}", body)
        resp = conn.getresponse()
        resp.read()
        if resp.status != 200:
            raise RuntimeError(f"put {key}: {resp.status}")
    finally:
        conn.close()


def archive(bucket, event):
    body = scrub(event)
    key = event["id"]
    upload(bucket, key, body)


def make_handler(bucket, threads):
    class Handler(BaseHTTPRequestHandler):
        def do_POST(self):
            batch = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
            try:
                if threads:
                    with ThreadPoolExecutor(threads) as pool:
                        for event in batch["events"]:
                            pool.submit(archive, bucket, event)
                else:
                    for event in batch["events"]:
                        archive(bucket, event)
            except Exception as err:  # noqa: BLE001 - report any upload failure to the client
                self.send_error(502, str(err))
                return
            self.send_response(200)
            self.send_header("Content-Length", "0")
            self.end_headers()

        def log_message(self, *args):
            pass

    return Handler


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--port", type=int, default=8082)
    parser.add_argument("--s3", default="http://127.0.0.1:9000/telemetry")
    parser.add_argument("--threads", type=int, default=0)
    args = parser.parse_args()
    # A thread per request, like Flask or gunicorn threads; net/http does the same with goroutines.
    ThreadingHTTPServer(("127.0.0.1", args.port), make_handler(args.s3, args.threads)).serve_forever()


if __name__ == "__main__":
    main()
