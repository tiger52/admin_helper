#!/usr/bin/env python3
import http.server
import socketserver

PORT = 8000

class MyHandler(http.server.SimpleHTTPRequestHandler):
    def do_GET(self):
        print(f"--- Request Headers for {self.path} ---")
        for header, value in self.headers.items():
            print(f"{header}: {value}")
        print("--------------------------------------")

        # Call the base class's do_GET to serve the file as usual
        super().do_GET()

with socketserver.TCPServer(("", PORT), MyHandler) as httpd:
    print(f"Serving at port {PORT}")
    httpd.serve_forever()
