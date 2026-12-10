#!/usr/bin/env python3
"""Soak test: many sequential and concurrent tunnels through the shared port,
checking that the forwarder stays healthy and the counters add up."""
import os
import base64, json, socket, sqlite3, sys, threading, time, urllib.request, urllib.error, http.cookiejar

API = "http://127.0.0.1:" + os.environ.get("UP_TEST_PORT", "18080")
# The shared proxy port has to match the server under test. The default below
# is the production port, so a test instance running on another one silently
# fails every tunnel; set UP_TEST_SHARED_PORT whenever the instance differs.
SHARED = int(os.environ.get("UP_TEST_SHARED_PORT", "18792"))
fails = []
lock = threading.Lock()

def check(name, cond, detail=""):
    with lock:
        if not cond:
            fails.append(name)
        print(f"[{'PASS' if cond else 'FAIL'}] {name} {detail}")

# ---- origin ----
origin = socket.socket()
origin.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
origin.bind(("127.0.0.1", 0))
origin.listen(64)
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
                    d = c.recv(65536)
                    if not d:
                        break
                    c.sendall(d)
            except OSError:
                pass
            finally:
                c.close()
        threading.Thread(target=handle, daemon=True).start()

threading.Thread(target=serve_origin, daemon=True).start()

# ---- upstream HTTP proxy ----
up = socket.socket()
up.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
up.bind(("127.0.0.1", 0))
up.listen(64)
up_port = up.getsockname()[1]
UP_USER, UP_PASS = "u", "p"
EXPECT = "Basic " + base64.b64encode(f"{UP_USER}:{UP_PASS}".encode()).decode()

def serve_up():
    while True:
        try:
            c, _ = up.accept()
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
                headers = {}
                for h in head.split("\r\n")[1:]:
                    if ":" in h:
                        k, v = h.split(":", 1)
                        headers[k.strip().lower()] = v.strip()
                if headers.get("proxy-authorization") != EXPECT:
                    c.sendall(b"HTTP/1.1 407 Proxy Authentication Required\r\nContent-Length: 0\r\n\r\n")
                    return
                line = head.split("\r\n")[0]
                if not line.startswith("CONNECT "):
                    c.sendall(b"HTTP/1.1 405 Method Not Allowed\r\nContent-Length: 0\r\n\r\n")
                    return
                host, port = line.split(" ")[1].rsplit(":", 1)
                remote = socket.create_connection((host, int(port)), 5)
                c.sendall(b"HTTP/1.1 200 Connection established\r\n\r\n")
                def pump(src, dst):
                    try:
                        while True:
                            b = src.recv(65536)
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

threading.Thread(target=serve_up, daemon=True).start()

# ---- workspace session ----
jar = http.cookiejar.CookieJar()
op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))
def api(m, p, b=None):
    d = json.dumps(b).encode() if b is not None else None
    h = {"Content-Type": "application/json"} if b is not None else {}
    r = urllib.request.Request(API + p, data=d, headers=h, method=m)
    try:
        with op.open(r, timeout=30) as x:
            return x.status, json.loads(x.read())
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read())

db = sqlite3.connect(os.environ.get("UP_TEST_DB", "/tmp/up_e2e/up.db"))
email = db.execute("select email from users limit 1").fetchone()[0]
api("POST", "/api/auth/login", {"email": email, "password": "Passw0rd!23"})

st, body = api("POST", "/api/proxies/import",
               {"text": f"http://{UP_USER}:{UP_PASS}@127.0.0.1:{up_port}", "name": "soak"})
proxy_id = body["items"][0]["id"]
st, body = api("GET", "/api/proxies/export?format=url&mode=shared")
entry = next(e for e in body["entries"] if e["ProxyID"] == proxy_id)
ep_user, ep_pass = entry["Username"], entry["Password"]
auth = base64.b64encode(f"{ep_user}:{ep_pass}".encode()).decode()

# The exported entry names the host and port the workspace actually serves, so
# read them back instead of guessing: a test instance on another shared port
# would otherwise fail every tunnel with a misleading "port not serving".
st, dash = api("GET", "/api/dashboard")
if isinstance(dash, dict) and dash.get("sharedPort"):
    SHARED = int(dash["sharedPort"])
elif SHARED != int(os.environ.get("UP_TEST_SHARED_PORT", "18792")):
    print(f"[FAIL] shared port could not be read from the dashboard")
    fails.append("shared port could not be read from the dashboard")

def one_tunnel(payload):
    try:
        s = socket.create_connection(("127.0.0.1", SHARED), 10)
        s.settimeout(20)
        s.sendall((f"CONNECT 127.0.0.1:{origin_port} HTTP/1.1\r\nHost: x\r\n"
                   f"Proxy-Authorization: Basic {auth}\r\n\r\n").encode())
        head = b""
        while b"\r\n\r\n" not in head:
            ch = s.recv(1)
            if not ch:
                s.close()
                return False
            head += ch
        if int(head.split(b" ")[1]) != 200:
            s.close()
            return False
        if s.recv(len(b"HELLO-ORIGIN")) != b"HELLO-ORIGIN":
            s.close()
            return False
        s.sendall(payload)
        echo = b""
        while len(echo) < len(payload):
            chunk = s.recv(len(payload) - len(echo))
            if not chunk:
                break
            echo += chunk
        s.close()
        return echo == payload
    except OSError:
        return False

# ---- 20 sequential tunnels ----
ok = sum(1 for i in range(20) if one_tunnel(f"SEQ-{i}".encode()))
check("20 sequential tunnels", ok == 20, f"{ok}/20")

# ---- 40 concurrent tunnels ----
results = [False] * 40
def worker(i):
    results[i] = one_tunnel(f"CONC-{i}".encode())
threads = [threading.Thread(target=worker, args=(i,)) for i in range(40)]
for t in threads: t.start()
for t in threads: t.join()
ok = sum(results)
check("40 concurrent tunnels", ok == 40, f"{ok}/40")

# ---- the server is still healthy afterwards ----
st, body = api("GET", "/api/dashboard")
check("dashboard still answers", st == 200, f"{st}")
# The server closes the tunnels a moment after the client is done, so the
# counter is polled instead of sampled once.
active = body.get("activeConnections")
deadline = time.time() + 10
while active != 0 and time.time() < deadline:
    time.sleep(0.25)
    st, body = api("GET", "/api/dashboard")
    active = body.get("activeConnections")
check("active connections returned to zero", active == 0,
      f"active={body.get('activeConnections')}")

st, body = api("GET", f"/api/proxies/{proxy_id}")
traffic = body.get("trafficBytes", 0)
expected = 20 * (len(b"SEQ-") + 3) + 40 * (len(b"CONC-") + 3)
check("traffic recorded for every tunnel", traffic >= expected * 0.5,
      f"traffic={traffic} expected>={expected * 0.5}")

# ---- the shared port still accepts new connections ----
check("shared port still serving", one_tunnel(b"FINAL-CHECK"))

print()
print("FAILURES:", fails if fails else "none")
sys.exit(1 if fails else 0)
