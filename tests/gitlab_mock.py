"""Disposable GitLab fixture for release.bats. Never persist request bodies."""
import itertools
import json
import re
from http.server import BaseHTTPRequestHandler, HTTPServer

hooks = {}
ids = itertools.count(100)
reject_legacy = False


class GitLab(BaseHTTPRequestHandler):
    def reply(self, status, data):
        body = json.dumps(data).encode() if data is not None else b""
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path == "/state":
            return self.reply(200, hooks)
        if self.path.startswith("/api/v4/projects/"):
            return self.reply(200, {"id": 42})
        self.reply(404, {})

    def do_POST(self):
        global reject_legacy
        if self.path in ("/reject", "/allow"):
            reject_legacy = self.path == "/reject"
            return self.reply(204, None)
        match = re.fullmatch(r"/api/v4/projects/42/hooks(?:/(\d+))?", self.path)
        if not match:
            return self.reply(404, {})
        payload = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        version = re.search(r"/webhook/(v[12])/", payload["url"])
        if not version or str(payload["push_events"]).lower() != "true":
            return self.reply(400, {"message": "invalid hook"})
        if reject_legacy and version[1] == "v1":
            return self.reply(403, {"message": "mock rejected legacy hook"})
        hook = match[1] or str(next(ids))
        hooks[hook] = version[1]
        self.reply(200 if match[1] else 201, {"id": int(hook)})

    do_PUT = do_POST

    def do_DELETE(self):
        match = re.fullmatch(r"/api/v4/projects/42/hooks/(\d+)", self.path)
        if not match or hooks.pop(match[1], None) is None:
            return self.reply(404, {})
        self.reply(204, None)


if __name__ == "__main__":
    HTTPServer(("0.0.0.0", 8080), GitLab).serve_forever()
