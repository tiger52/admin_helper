#!/usr/bin/env python3

import http.server
import socketserver
import logging
import sys

PORT = 80
LOG_FILE = "/var/log/my_python_server.log"

# Налаштування логування: запис у файл та вивід у консоль
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(message)s',
    handlers=[
        logging.FileHandler(LOG_FILE, encoding='utf-8'),
        logging.StreamHandler(sys.stdout)
    ]
)

class MyHandler(http.server.SimpleHTTPRequestHandler):
    def do_GET(self):
        # Формуємо рядок з заголовками для запису
        log_entry = [f"--- Request Headers for {self.path} ---"]
        for header, value in self.headers.items():
            log_entry.append(f"{header}: {value}")
        log_entry.append("--------------------------------------")

        # Записуємо все одним блоком через logging
        logging.info("\n" + "\n".join(log_entry))
        # Custom path /app
        if self.path == '/app' or self.path == '/app/':
            self.send_response(200)
            self.send_header('Content-type', 'text/plain; charset=utf-8')
            self.end_headers()
            self.wfile.write(b'it is working')
            return

        # Custom path /pic — SVG
        if self.path == '/pic' or self.path == '/pic/':
            svg = '''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 80 60" width="320" height="240"><path fill="#e07c3a" d="M40 4l-12 16h6l-8 36 14-20-4 20 18-32h-6L40 4z"/><ellipse cx="40" cy="32" rx="16" ry="14" fill="#e07c3a"/><ellipse cx="40" cy="38" rx="8" ry="6" fill="#fff"/><circle cx="40" cy="38" r="2" fill="#333"/><circle cx="34" cy="30" r="2.5" fill="#333"/><circle cx="46" cy="30" r="2.5" fill="#333"/><path fill="#c45a2a" d="M32 10L26 4l8 10h-2zm16 0l6-6-8 10h2z"/></svg>'''
            self.send_response(200)
            self.send_header('Content-type', 'image/svg+xml; charset=utf-8')
            self.end_headers()
            self.wfile.write(svg.encode('utf-8'))
            return
        # Викликаємо стандартний метод (він також виведе в консоль GET запис)
        super().do_GET()

    # Перевизначаємо log_message, щоб стандартні логи сервера теж йшли через logging
    def log_message(self, format, *args):
        logging.info("%s - - [%s] %s" % (self.address_string(), self.log_date_time_string(), format % args))

# Дозволяємо повторне використання порту (вирішує проблему FIN_WAIT)
socketserver.TCPServer.allow_reuse_address = True

try:
    with socketserver.TCPServer(("", PORT), MyHandler) as httpd:
        logging.info(f"Serving at port {PORT}. Logs saved to {LOG_FILE}")
        httpd.serve_forever()
except KeyboardInterrupt:
    logging.info("\n[!] Stopping server...")
    sys.exit(0)
except PermissionError:
    print(f"Помилка: Необхідні права root для запуску на порту {PORT} (використовуйте sudo)")