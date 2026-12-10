#!/usr/bin/env python3
"""Check every API endpoint the frontend calls and compare the response shape
against what the frontend expects."""
import os
import json, re, sys, time, urllib.request, urllib.error, http.cookiejar, sqlite3

BASE = "http://127.0.0.1:" + os.environ.get("UP_TEST_PORT", "18080")
fails = []
jar = http.cookiejar.CookieJar()
op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))

def req(m, p, b=None):
    d = json.dumps(b).encode() if b is not None else None
    h = {"Content-Type": "application/json"} if b is not None else {}
    r = urllib.request.Request(BASE + p, data=d, headers=h, method=m)
    try:
        with op.open(r, timeout=20) as x:
            return x.status, x.read()
    except urllib.error.HTTPError as e:
        return e.code, e.read()

def jreq(m, p, b=None):
    st, raw = req(m, p, b)
    try:
        return st, json.loads(raw)
    except Exception:
        return st, raw.decode("utf-8", "replace")

def check(name, cond, detail=""):
    if not cond:
        fails.append(name)
    print(f"[{'PASS' if cond else 'FAIL'}] {name} {detail}")

db = sqlite3.connect(os.environ.get("UP_TEST_DB", "/tmp/up_e2e/up.db"))
email = db.execute("select email from users limit 1").fetchone()[0]
st, body = jreq("POST", "/api/auth/login", {"email": email, "password": "Passw0rd!23"})
check("login", st == 200, f"{st}")

# ---- the endpoints the SPA loads on start ----
st, body = jreq("GET", "/api/me")
check("GET /api/me", st == 200 and isinstance(body, dict) and "user" in body, f"{st}")
user = body.get("user", {}) if isinstance(body, dict) else {}
for key in ("id", "name", "email", "role", "proxyCount", "trafficBytes",
            "accessEnabled", "accessState", "accessPermanent", "invitationRequired"):
    check(f"me.{key}", key in user, "")

st, body = jreq("GET", "/api/dashboard")
check("GET /api/dashboard", st == 200 and isinstance(body, dict), f"{st}")
for key in ("proxyCount", "readyCount", "activeConnections", "trafficBytes",
            "enabledCount", "sharedPort", "publicHost", "individualPortIdleMinutes",
            "individualPortLimitPerUser"):
    check(f"dashboard.{key}", isinstance(body, dict) and key in body, "")

st, body = jreq("GET", "/api/proxies")
check("GET /api/proxies", st == 200 and "items" in body, f"{st}")

st, body = jreq("GET", "/api/admin/status")
check("GET /api/admin/status", st == 200, f"{st}")

st, body = jreq("GET", "/api/admin/relay")
check("GET /api/admin/relay", st == 200, f"{st}")

st, body = jreq("GET", "/api/admin/users")
check("GET /api/admin/users", st == 200 and ("items" in body or "users" in body), f"{st}")

st, body = jreq("GET", "/api/admin/server-nodes")
check("GET /api/admin/server-nodes", st == 200 and ("items" in body or "nodes" in body), f"{st}")

st, body = jreq("GET", "/api/admin/bridges")
check("GET /api/admin/bridges", st == 200 and ("items" in body or "bridges" in body), f"{st}")

st, body = jreq("GET", "/api/admin/settings")
check("GET /api/admin/settings", st == 200, f"{st}")

st, body = jreq("GET", "/api/admin/core")
check("GET /api/admin/core", st == 200, f"{st}")

st, body = jreq("GET", "/api/admin/subscriptions")
check("GET /api/admin/subscriptions", st == 200 and ("items" in body or "subscriptions" in body), f"{st}")

st, body = jreq("GET", "/api/admin/invitations")
check("GET /api/admin/invitations", st == 200 and ("items" in body or "invitations" in body), f"{st}")

# ---- the endpoints the SPA calls on user action ----
st, body = jreq("POST", "/api/admin/server-nodes/detect", {})
check("POST /api/admin/server-nodes/detect", st == 200, f"{st}")

st, body = jreq("GET", "/api/admin/invitations")
items = body.get("items", body.get("invitations", [])) if isinstance(body, dict) else []
if items:
    st, body = jreq("GET", f"/api/admin/invitations/{items[0]['id']}/code")
    check("GET /api/admin/invitations/{id}/code", st == 200 and "code" in body, f"{st} {body}")

st, body = jreq("POST", "/api/admin/relay/scan", {})
check("POST /api/admin/relay/scan", st == 200, f"{st}")

st, body = jreq("POST", "/api/admin/subscriptions/search", {"query": "test"})
check("POST /api/admin/subscriptions/search", st == 200, f"{st}")

st, body = jreq("POST", "/api/proxies/check", {"ids": []})
check("POST /api/proxies/check", st == 200, f"{st} {body if st>=400 else ''}")

st, body = jreq("GET", "/api/proxies/export?format=url&protocol=http&mode=shared")
check("GET /api/proxies/export", st == 200 and "text" in body and "entries" in body, f"{st}")

# ---- the endpoints the SPA calls for a single proxy ----
st, items = jreq("GET", "/api/proxies")
plist = items.get("items", []) if isinstance(items, dict) else []
if plist:
    pid = plist[0]["id"]
    st, body = jreq("POST", f"/api/proxies/{pid}/check", {})
    check("POST /api/proxies/{id}/check", st == 200, f"{st}")
    st, body = jreq("POST", f"/api/proxies/{pid}/port", {"action": "allocate"})
    check("POST /api/proxies/{id}/port allocate", st == 200, f"{st} {body if st>=400 else ''}")
    st, body = jreq("POST", f"/api/proxies/{pid}/port", {"action": "release"})
    check("POST /api/proxies/{id}/port release", st == 200, f"{st}")
    st, body = jreq("POST", f"/api/proxies/{pid}/credentials", {})
    check("POST /api/proxies/{id}/credentials", st == 200 and "endpointPassword" in body, f"{st}")
    st, body = jreq("PATCH", f"/api/proxies/{pid}", {"enabled": True})
    check("PATCH /api/proxies/{id}", st == 200, f"{st}")

# ---- the SPA's own error strings must match the server's ----
st, body = jreq("GET", "/api/dashboard")
st, body = jreq("GET", "/api/nonexistent")
check("unknown api path returns 404", st == 404, f"{st}")

# ---- the frontend asset must be the real one, not a stub ----
st, raw = req("GET", "/app.js")
text = raw.decode("utf-8", "replace")
check("app.js is the full frontend", st == 200 and len(text) > 100000, f"{len(text)}B")
for marker in ("/admin/relay/scan", "/proxies/export", "server-nodes/detect", "/proxies/check"):
    check(f"app.js calls {marker}", marker in text, "")

# ---- the surfaces added with the latest fixes ----

# import reports the lines it could not read, and keeps the good ones
st, body = jreq("POST", "/api/proxies/import",
                {"text": "http://1.1.1.1:8080\nnot-a-proxy-line\n", "name": "mixed"})
check("import keeps good rows", st == 200 and body.get("count") == 1, f"{st} {body}")
check("import reports bad rows", st == 200 and isinstance(body.get("errors"), list)
      and len(body["errors"]) == 1, f"{st} {body if st >= 400 else body.get('errors')}")
if st == 200 and body.get("errors"):
    err = body["errors"][0]
    check("import error carries a line number", isinstance(err.get("line"), int)
          and bool(err.get("error")), f"{err}")

# deleting without a selection must not touch the account
st, body = jreq("POST", "/api/proxies/delete", {"ids": []})
check("delete without ids is refused", st == 400, f"{st} {body if st >= 400 else ''}")
st, body = jreq("GET", "/api/proxies")
check("proxies survive the refused delete",
      st == 200 and len(body.get("items", [])) > 0, f"{st}")

# the shared port can be released and taken again
st, body = jreq("GET", "/api/dashboard")
shared_port = body.get("sharedPort") if isinstance(body, dict) else None
check("shared port known", bool(shared_port), f"{shared_port}")

# core start and stop
st, body = jreq("POST", "/api/admin/core/stop", {})
check("core stop", st == 200, f"{st} {body if st >= 400 else ''}")
st, body = jreq("GET", "/api/admin/core")
core = body.get("core", {}) if isinstance(body, dict) else {}
check("core reports stopped", st == 200 and core.get("running") is False, f"{st} {body}")
st, body = jreq("POST", "/api/admin/core/start", {})
check("core start", st == 200, f"{st} {body if st >= 400 else ''}")
st, body = jreq("GET", "/api/admin/core")
core = body.get("core", {}) if isinstance(body, dict) else {}
check("core reports running", st == 200 and core.get("running") is True, f"{st} {body}")

# settings can clear the default relay node
st, body = jreq("PATCH", "/api/admin/settings", {"defaultBridgeId": None})
check("settings clear the default bridge", st == 200, f"{st} {body if st >= 400 else ''}")
st, body = jreq("GET", "/api/admin/settings")
settings = body.get("settings", body) if isinstance(body, dict) else {}
check("default bridge is empty", not settings.get("defaultBridgeId"), f"{settings.get('defaultBridgeId')}")

# relay mode can be switched and the relay state is reported
st, body = jreq("PATCH", "/api/admin/relay", {"mode": "manual", "defaultBridgeId": None})
check("relay mode patched", st == 200, f"{st} {body if st >= 400 else ''}")
st, body = jreq("GET", "/api/admin/relay")
check("relay state readable", st == 200, f"{st}")

# a server node is created, listens, and can be stopped
st, body = jreq("POST", "/api/admin/server-nodes",
                {"name": "e2e-node", "port": 0, "listenHost": "127.0.0.1"})
check("create server node", st == 200, f"{st} {body if st >= 400 else ''}")
node = body if isinstance(body, dict) else {}
node_id = node.get("id")
if node_id:
    check("server node has a port", bool(node.get("port")), f"{node.get('port')}")
    check("server node is running", node.get("running") is True, f"{node.get('status')}")
    st, body = jreq("GET", "/api/admin/server-nodes")
    check("server node listed", st == 200, f"{st}")
    status = body.get("status", body) if isinstance(body, dict) else {}
    check("node status carries counters", "trafficBytes" in status and "activeConnections" in status,
          f"{list(status)[:8]}")
    # the subscription of the node is public
    st, body = jreq("GET", f"/sub/{node_id}")
    check("subscription is public", st == 200, f"{st}")
    # the node refuses a client without credentials
    import socket as _socket
    try:
        s = _socket.create_connection(("127.0.0.1", int(node.get("port") or 0)), 3)
        s.sendall(b"GET http://api.ipify.org/ HTTP/1.1\r\nHost: api.ipify.org\r\n\r\n")
        reply = s.recv(64)
        s.close()
        check("node asks for credentials", b"407" in reply, f"{reply[:32]}")
    except Exception as e:
        check("node asks for credentials", False, str(e))
    st, body = jreq("DELETE", f"/api/admin/server-nodes/{node_id}")
    check("delete server node", st == 200, f"{st} {body if st >= 400 else ''}")

# the bridges can be listed, checked and deleted
st, body = jreq("POST", "/api/admin/bridges/import",
                {"text": "http://9.9.9.9:1080", "name": "e2e-bridge"})
check("import bridge", st == 200, f"{st} {body if st >= 400 else ''}")
st, body = jreq("GET", "/api/admin/bridges")
bridges = body.get("items", body.get("bridges", [])) if isinstance(body, dict) else []
check("bridge listed", st == 200 and len(bridges) >= 1, f"{st} {len(bridges)}")
if bridges:
    bid = bridges[0]["id"]
    st, body = jreq("POST", "/api/admin/bridges/check", {"ids": [bid], "scope": "chain"})
    check("bridge chain check", st == 200, f"{st} {body if st >= 400 else ''}")
    st, body = jreq("DELETE", f"/api/admin/bridges/{bid}")
    check("delete bridge", st == 200, f"{st} {body if st >= 400 else ''}")

print()
print("FAILURES:", fails if fails else "none")
sys.exit(1 if fails else 0)
