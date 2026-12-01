import json
import threading
import unittest
from http.server import BaseHTTPRequestHandler, HTTPServer

from observer.buffer import EventBuffer, MetricEvent
from observer.config import ObserverConfig
from observer.normalizer import RouteNormalizer
from observer.client import ObserverClient


class TestPythonSDK(unittest.TestCase):
    def test_route_normalizer(self):
        n = RouteNormalizer()
        self.assertEqual(n.normalize("/users/42?active=1"), "/users/:id")
        self.assertEqual(
            n.normalize("/orders/550e8400-e29b-41d4-a716-446655440000"),
            "/orders/:id",
        )
        self.assertEqual(n.normalize("/users/dev@example.com#hash"), "/users/:email")
        self.assertEqual(n.normalize("status/"), "/status")

    def test_event_buffer_overflow(self):
        buf = EventBuffer(2)
        for i in range(3):
            buf.add(MetricEvent("svc", "test", i, 1.0, "GET", f"/r{i}", 200, False))
        self.assertEqual(len(buf), 2)
        flushed = buf.flush()
        self.assertEqual([e.route for e in flushed], ["/r1", "/r2"])
        self.assertEqual(len(buf), 0)

    def test_config_validation(self):
        with self.assertRaises(ValueError):
            ObserverConfig("", "key", "svc", "test").validate()

    def test_client_sends_metrics(self):
        received = []

        class Handler(BaseHTTPRequestHandler):
            def do_POST(self):
                length = int(self.headers.get("Content-Length", "0"))
                body = json.loads(self.rfile.read(length).decode("utf-8"))
                received.append(
                    {
                        "path": self.path,
                        "api_key": self.headers.get("X-Observer-API-Key"),
                        "body": body,
                    }
                )
                self.send_response(202)
                self.end_headers()
                self.wfile.write(b'{"success":true}')

            def log_message(self, format, *args):
                return

        server = HTTPServer(("127.0.0.1", 0), Handler)
        port = server.server_address[1]
        t = threading.Thread(target=server.serve_forever, daemon=True)
        t.start()

        try:
            cfg = ObserverConfig(
                ingest_url=f"http://127.0.0.1:{port}",
                api_key="obs_py_test",
                service_name="py-svc",
                environment="test",
                flush_interval_seconds=60.0,
            )
            with ObserverClient(cfg) as client:
                client.track("post", "/orders/123", 201, 18.4)
                client.flush()
        finally:
            server.shutdown()
            server.server_close()

        self.assertEqual(len(received), 1)
        self.assertEqual(received[0]["path"], "/api/v1/ingest")
        self.assertEqual(received[0]["api_key"], "obs_py_test")
        self.assertEqual(received[0]["body"]["http"]["route"], "/orders/:id")
        self.assertEqual(received[0]["body"]["http"]["method"], "POST")


if __name__ == "__main__":
    unittest.main()
