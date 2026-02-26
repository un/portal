#!/usr/bin/env python3
import json
import os
from http.server import BaseHTTPRequestHandler, HTTPServer


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/healthz":
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps({"status": "ok", "backend": "mock"}).encode("utf-8"))
            return

        self.send_response(404)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps({"error": "not_found"}).encode("utf-8"))

    def log_message(self, format, *args):
        return


def main():
    port = int(os.environ.get("MOCK_BACKEND_PORT", "3210"))
    server = HTTPServer(("127.0.0.1", port), Handler)
    print(f"mock control backend listening on 127.0.0.1:{port}")
    server.serve_forever()


if __name__ == "__main__":
    main()
