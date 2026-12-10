#!/usr/bin/env python3
"""Live tunnel check: a client connects through the shared port to a real
upstream proxy and reaches an origin server."""
import os
import base64, json, socket, sys, threading, time, urllib.request, urllib.error, http.cookiejar

API = "http://127.0.0.1:" + os.environ.get("UP_TEST_PORT", "18080")
SHARED_PORT = int(os.environ.get("UP_TEST_SHARED_PORT", "18792"))
fails = []

def check(name, cond, detail=""):
    if not cond:
        fails.append(name)
    print(f"[{'PASS' if cond else 'FAIL'}] {name} {detail}")

# ---- origin server: returns a fixed banner then echoes ----
origin = socket.socket()
origin.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
origin.bind(("127.0.0.1", 0))
origin.listen(8)
origin_port = origin.getsockname()[1]

def serve_origin():
    while True:
        try:
            c, _ = origin.accept()
        except OSError:
            return
        def handle(c=c):
            try:
                c.sendall(b"HELLO-ORIGIN")
                while True:
                    data = c.recv(4096)
                    if not data:
                        break
                    c.sendall(data)
            except OSError:
                pass
            finally:
                c.close()
        threading.Thread(target=handle, daemon=True).start()

threading.Thread(target=serve_origin, daemon=True).start()

# ---- upstream HTTP proxy: supports CONNECT with Basic auth ----
UP_USER, UP_PASS = "upuser", "uppass"
upstream = socket.socket()
upstream.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
upstream.bind(("127.0.0.1", 0))
upstream.listen(8)
upstream_port = upstream.getsockname()[1]
EXPECT_AUTH = "Basic " + base64.b64encode(f"{UP_USER}:{UP_PASS}".encode()).decode()

def serve_upstream():
    while True:
        try:
            c, _ = upstream.accept()
        except OSError:
            return
        def handle(c=c):
            try:
                data = b""
                while b"\r\n\r\n" not in data:
                    chunk = c.recv(4096)
                    if not chunk:
                        return
                    data += chunk
                head = data.decode("utf-8", "replace")
                line = head.split("\r\n")[0]
                headers = {}
                for h in head.split("\r\n")[1:]:
                    if ":" in h:
                        k, v = h.split(":", 1)
                        headers[k.strip().lower()] = v.strip()
                if headers.get("proxy-authorization") != EXPECT_AUTH:
                    c.sendall(b"HTTP/1.1 407 Proxy Authentication Required\r\nContent-Length: 0\r\n\r\n")
                    return
                if not line.startswith("CONNECT "):
                    c.sendall(b"HTTP/1.1 405 Method Not Allowed\r\nContent-Length: 0\r\n\r\n")
                    return
                target = line.split(" ")[1]
                host, port = target.rsplit(":", 1)
                remote = socket.create_connection((host, int(port)), 5)
                c.sendall(b"HTTP/1.1 200 Connection established\r\n\r\n")
                def pump(src, dst):
                    try:
                        while True:
                            b = src.recv(4096)
                            if not b:
                                break
                            dst.sendall(b)
                    except OSError:
                        pass
                    finally:
                        try: dst.shutdown(socket.SHUT_WR)
                        except OSError: pass
                threading.Thread(target=pump, args=(c, remote), daemon=True).start()
                pump(remote, c)
            except Exception:
                pass
            finally:
                try: c.close()
                except OSError: pass
        threading.Thread(target=handle, daemon=True).start()

threading.Thread(target=serve_upstream, daemon=True).start()

# ---- sign in to the workspace and register the upstream ----
jar = http.cookiejar.CookieJar()
op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))

def api(method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    h = {"Content-Type": "application/json"} if body is not None else {}
    r = urllib.request.Request(API + path, data=data, headers=h, method=method)
    try:
        with op.open(r, timeout=20) as x:
            return x.status, json.loads(x.read())
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read())

import sqlite3
db = sqlite3.connect(os.environ.get("UP_TEST_DB", "/tmp/up_e2e/up.db"))
email = db.execute("select email from users limit 1").fetchone()[0]
st, _ = api("POST", "/api/auth/login", {"email": email, "password": "Passw0rd!23"})
check("sign in", st == 200, f"{st}")

st, body = api("POST", "/api/proxies/import",
               {"text": f"http://{UP_USER}:{UP_PASS}@127.0.0.1:{upstream_port}", "name": "live"})
check("import live upstream", st == 200, f"{st} {body if st >= 400 else ''}")
proxy_id = body["items"][0]["id"] if st == 200 else None

# ---- read the endpoint credentials from the export ----
st, body = api("GET", "/api/proxies/export?format=url&mode=shared")
entry = next(e for e in body["entries"] if e["ProxyID"] == proxy_id)
ep_user, ep_pass = entry["Username"], entry["Password"]

# Read the shared port back from the workspace: a test instance running on
# another port would otherwise be dialled on the wrong one and every tunnel
# would fail for the wrong reason.
st, dash = api("GET", "/api/dashboard")
if isinstance(dash, dict) and dash.get("sharedPort"):
    SHARED_PORT = int(dash["sharedPort"])
print(f"   endpoint: {ep_user} / {ep_pass[:6]}...  shared port {SHARED_PORT}")

# ---- open a tunnel through the shared port ----
def tunnel(ep_user, ep_pass, target, expect_ok=True):
    s = socket.create_connection(("127.0.0.1", SHARED_PORT), 5)
    s.settimeout(15)
    auth = base64.b64encode(f"{ep_user}:{ep_pass}".encode()).decode()
    req = (f"CONNECT {target} HTTP/1.1\r\nHost: {target}\r\n"
           f"Proxy-Authorization: Basic {auth}\r\n\r\n")
    s.sendall(req.encode())
    head = b""
    while b"\r\n\r\n" not in head:
        chunk = s.recv(1)
        if not chunk:
            return None, s
        head += chunk
    status = int(head.split(b" ")[1])
    if status != 200:
        return status, s
    banner = s.recv(len(b"HELLO-ORIGIN"))
    return banner, s

banner, sock = tunnel(ep_user, ep_pass, f"127.0.0.1:{origin_port}")
check("tunnel through shared port reaches the origin", banner == b"HELLO-ORIGIN", f"got={banner!r}")
if banner == b"HELLO-ORIGIN":
    sock.sendall(b"PING-THROUGH-TUNNEL")
    echoed = sock.recv(64)
    check("payload echoed back through the tunnel", echoed == b"PING-THROUGH-TUNNEL", f"got={echoed!r}")
sock.close()

# ---- the wrong endpoint password must be refused ----
bad, sock2 = tunnel(ep_user, "wrong-password", f"127.0.0.1:{origin_port}")
check("wrong endpoint password refused with 407", bad == 407, f"status={bad}")
sock2.close()

# ---- a foreign endpoint username must be refused ----
bad2, sock3 = tunnel("up_doesnotexist", "whatever", f"127.0.0.1:{origin_port}")
check("unknown endpoint username refused with 407", bad2 == 407, f"status={bad2}")
sock3.close()

# ---- the individual port must serve the same proxy ----
st, body = api("POST", f"/api/proxies/{proxy_id}/port", {"action": "allocate"})
lport = body.get("localPort") if st == 200 else None
check("individual port allocated", st == 200 and lport, f"{st} {lport}")
if lport:
    s = socket.create_connection(("127.0.0.1", lport), 5)
    s.settimeout(15)
    auth = base64.b64encode(f"{ep_user}:{ep_pass}".encode()).decode()
    s.sendall((f"CONNECT 127.0.0.1:{origin_port} HTTP/1.1\r\nHost: x\r\n"
               f"Proxy-Authorization: Basic {auth}\r\n\r\n").encode())
    head = b""
    while b"\r\n\r\n" not in head:
        chunk = s.recv(1)
        if not chunk:
            break
        head += chunk
    status = int(head.split(b" ")[1]) if head else 0
    check("individual port tunnels with the same credentials", status == 200, f"status={status}")
    if status == 200:
        b = s.recv(len(b"HELLO-ORIGIN"))
        check("individual port reaches the origin", b == b"HELLO-ORIGIN", f"got={b!r}")
    s.close()

# ---- traffic must be recorded on the proxy ----
time.sleep(2.5)
st, body = api("GET", f"/api/proxies/{proxy_id}")
traffic = body.get("trafficBytes", 0)
check("traffic recorded", traffic > 0, f"trafficBytes={traffic}")

# ---- a SOCKS5 client must reach the origin through the same shared port ----
s5 = socket.create_connection(("127.0.0.1", SHARED_PORT), 5)
s5.settimeout(15)
s5.sendall(bytes([0x05, 0x01, 0x02]))
greet = s5.recv(2)
check("SOCKS5 greeting accepted", greet == b"\x05\x02", f"{greet.hex()}")
ub, pb = ep_user.encode(), ep_pass.encode()
s5.sendall(bytes([0x01, len(ub)]) + ub + bytes([len(pb)]) + pb)
auth = s5.recv(2)
check("SOCKS5 authentication accepted", auth == b"\x01\x00", f"{auth.hex()}")
s5.sendall(bytes([0x05, 0x01, 0x00, 0x01, 127, 0, 0, 1]) + origin_port.to_bytes(2, "big"))
reply = s5.recv(10)
check("SOCKS5 connect succeeded", len(reply) == 10 and reply[1] == 0x00, f"{reply.hex()}")
if len(reply) == 10 and reply[1] == 0x00:
    banner = s5.recv(len(b"HELLO-ORIGIN"))
    check("SOCKS5 tunnel reaches the origin", banner == b"HELLO-ORIGIN", f"got={banner!r}")
s5.close()

# ---- a SOCKS5 client with wrong credentials must be refused ----
s6 = socket.create_connection(("127.0.0.1", SHARED_PORT), 5)
s6.settimeout(15)
s6.sendall(bytes([0x05, 0x01, 0x02]))
s6.recv(2)
bad = b"wrong-password"
s6.sendall(bytes([0x01, len(ep_user)]) + ep_user.encode() + bytes([len(bad)]) + bad)
auth = s6.recv(2)
check("SOCKS5 wrong password refused", auth == b"\x01\x02", f"{auth.hex()}")
s6.close()

print()
print("FAILURES:", fails if fails else "none")
sys.exit(1 if fails else 0)
