#!/usr/bin/env python3
"""End-to-end check of the Unicorn Proxy workspace against a running server."""
import os, json, sys, time, urllib.request, urllib.error, http.cookiejar, socket

BASE = "http://127.0.0.1:" + os.environ.get("UP_TEST_PORT", "18080")
jar = http.cookiejar.CookieJar()
opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))
fails = []

def req(method, path, body=None):
    data = None
    headers = {}
    if body is not None:
        data = json.dumps(body).encode()
        headers["Content-Type"] = "application/json"
    r = urllib.request.Request(BASE + path, data=data, headers=headers, method=method)
    try:
        with opener.open(r, timeout=30) as resp:
            payload = resp.read()
            try:
                return resp.status, json.loads(payload)
            except Exception:
                return resp.status, payload.decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        payload = e.read()
        try:
            return e.code, json.loads(payload)
        except Exception:
            return e.code, payload.decode("utf-8", "replace")

def check(name, cond, detail=""):
    if not cond:
        fails.append(name)
    print(f"[{'PASS' if cond else 'FAIL'}] {name} {detail}")

def wait_port(port, timeout=25):
    end = time.time() + timeout
    while time.time() < end:
        try:
            socket.create_connection(("127.0.0.1", port), 1).close()
            return True
        except OSError:
            time.sleep(0.2)
    return False

# ---------- setup + first administrator ----------
st, body = req("GET", "/api/setup")
print("setup:", st, body)
check("setup reachable", st == 200, "")

email = f"e2e_{int(time.time())}@example.com"
st, body = req("POST", "/api/auth/login",
               {"name": "E2E Admin", "email": email, "password": "Passw0rd!23"})
if st != 200:
    # The workspace already has an administrator. The check then signs in with
    # the account of the database, so that it can run on a used database too.
    import sqlite3
    db = sqlite3.connect(os.environ.get("UP_TEST_DB", "/tmp/up_e2e/up.db"))
    row = db.execute("select email from users where role='admin' limit 1").fetchone()
    db.close()
    if row:
        email = row[0]
        st, body = req("POST", "/api/auth/login",
                       {"email": email, "password": "Passw0rd!23"})
        check("sign in as the administrator", st == 200, f"{st} {body if st >= 400 else ''}")
    else:
        check("register first admin", st == 200, f"{st} {body if st >= 400 else ''}")
else:
    check("register first admin", True, "")

st, body = req("GET", "/api/me")
check("me", st == 200 and isinstance(body, dict), f"{st} {body if st >= 400 else ''}")

# ---------- import ----------
# A workspace that already holds proxies is cleared first, so that the counts
# below belong to this run.
st, body = req("GET", "/api/proxies")
existing = body.get("items", []) if isinstance(body, dict) else []
if existing:
    st, body = req("POST", "/api/proxies/delete", {"ids": [p["id"] for p in existing]})
    print("   cleared", len(existing), "existing proxies:", st)

sample = """# comment line
http://1.2.3.4:8080
socks5://5.6.7.8:1080
user1:pass1@9.10.11.12:3128
13.14.15.16:8888:user2:pass2
http://17.18.19.20:9000:u3:p3
https://21.22.23.24:443
socks5h://25.26.27.28:1080:u4:p4
"""
st, body = req("POST", "/api/proxies/import", {"text": sample, "name": "batch-a"})
check("import 7 proxies", st == 200 and body.get("count") == 7,
      f"{st} count={body.get('count') if isinstance(body, dict) else body}")
if st != 200:
    print(body)
    sys.exit(1)

st, body = req("GET", "/api/proxies")
items = body.get("items", []) if isinstance(body, dict) else []
check("list proxies", st == 200 and len(items) == 7, f"count={len(items)}")
if items:
    p0 = items[0]
    for key in ("id", "name", "type", "server", "port", "endpointUsername",
                "status", "enabled", "endpointMode", "trafficBytes", "createdAt"):
        check(f"field {key}", key in p0, "")
    check("endpoint password hidden", "endpointPassword" not in p0, "")

types = sorted({p["type"] for p in items})
check("all protocols parsed", types == ["http", "https", "socks5", "socks5h"], f"{types}")

# ---------- export ----------
for fmt in ("url", "text", "userpass", "hostpass"):
    st, body = req("GET", f"/api/proxies/export?format={fmt}&mode=shared")
    ok = st == 200 and isinstance(body, dict) and body.get("count") == 7
    check(f"export shared {fmt}", ok, f"{st} count={body.get('count') if isinstance(body,dict) else body}")
    if ok and fmt == "url":
        print("   sample url export:", body["text"].splitlines()[0])
    st, body = req("GET", f"/api/proxies/export?format={fmt}&mode=individual")
    ok = st == 200 and isinstance(body, dict) and body.get("count") == 7
    check(f"export individual {fmt}", ok, f"{st} {body if st != 200 else ''}")

# ---------- individual port ----------
st, body = req("GET", "/api/dashboard")
check("dashboard", st == 200 and "proxyCount" in body, f"{st}")
shared_port = body.get("sharedPort") if isinstance(body, dict) else None
check("shared port assigned", bool(shared_port), f"port={shared_port}")

pid = items[0]["id"]
st, body = req("POST", f"/api/proxies/{pid}/port", {"action": "allocate"})
check("allocate individual port", st == 200, f"{st} {body if st >= 400 else ''}")
lport = body.get("localPort") if st == 200 else None
check("port listening", bool(lport) and wait_port(lport), f"port={lport}")
check("individual mode recorded", st == 200 and body.get("endpointMode") == "leased",
      f"{body.get('endpointMode') if st==200 else ''}")
st, body = req("POST", f"/api/proxies/{pid}/port", {"action": "release"})
check("release port", st == 200 and body.get("localPort") is None, f"{st}")

# ---------- update / credentials ----------
st, body = req("PATCH", f"/api/proxies/{pid}", {"name": "renamed-proxy", "enabled": False})
check("patch proxy", st == 200 and body.get("name") == "renamed-proxy", f"{st} {body if st>=400 else ''}")
st, body = req("POST", f"/api/proxies/{pid}/credentials", {})
check("rotate credentials", st == 200 and "endpointPassword" in body, f"{st}")
st, body = req("POST", f"/api/proxies/{pid}/check", {})
check("check proxy (unreachable upstream reports an error)", st == 200, f"{st} {body if st>=400 else ''}")

# ---------- admin ----------
for path, label in [
    ("/api/admin/status", "admin status"),
    ("/api/admin/users", "admin users"),
    ("/api/admin/invitations", "admin invitations"),
    ("/api/admin/bridges", "admin bridges"),
    ("/api/admin/server-nodes", "admin server-nodes"),
    ("/api/admin/subscriptions", "admin subscriptions"),
    ("/api/admin/settings", "admin settings"),
    ("/api/admin/core", "admin core"),
    ("/api/admin/relay", "admin relay"),
]:
    st, body = req("GET", path)
    check(label, st == 200, f"{st} {body if st >= 400 else ''}")

st, body = req("POST", "/api/admin/invitations", {"name": "e2e", "count": 2})
check("create invitations", st == 200, f"{st} {body if st>=400 else ''}")

st, body = req("GET", "/api/admin/core")
check("core state readable", st == 200, f"{st}")

# ---------- web assets ----------
try:
    with opener.open(BASE + "/", timeout=10) as resp:
        html = resp.read().decode("utf-8", "replace")
    # The brand name changes, so the check looks for the page title rather
    # than for any particular product name.
    check("web index", resp.status == 200 and "<title>" in html.lower(), f"{len(html)}B")
except Exception as e:
    check("web index", False, str(e))
for asset in ("/app.js", "/styles.css", "/brand.svg"):
    try:
        with opener.open(BASE + asset, timeout=10) as resp:
            check(f"asset {asset}", resp.status == 200, f"{resp.status}")
    except Exception as e:
        check(f"asset {asset}", False, str(e))

print()
print("FAILURES:", fails if fails else "none")
sys.exit(1 if fails else 0)
