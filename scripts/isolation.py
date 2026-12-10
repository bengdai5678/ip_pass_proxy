#!/usr/bin/env python3
"""Check that a normal account cannot reach the administrator endpoints, and
that it only sees its own proxies."""
import os, json, sys, time, urllib.request, urllib.error, http.cookiejar

BASE = "http://127.0.0.1:" + os.environ.get("UP_TEST_PORT", "18080")
fails = []

def make_client():
    jar = http.cookiejar.CookieJar()
    return urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))

def req(op, m, p, b=None):
    d = json.dumps(b).encode() if b is not None else None
    h = {"Content-Type": "application/json"} if b is not None else {}
    r = urllib.request.Request(BASE + p, data=d, headers=h, method=m)
    try:
        with op.open(r, timeout=20) as x:
            raw = x.read()
            try:
                return x.status, json.loads(raw)
            except Exception:
                return x.status, raw.decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        raw = e.read()
        try:
            return e.code, json.loads(raw)
        except Exception:
            return e.code, raw.decode("utf-8", "replace")

def check(name, cond, detail=""):
    if not cond:
        fails.append(name)
    print(f"[{'PASS' if cond else 'FAIL'}] {name} {detail}")

admin = make_client()
# the first account of the workspace is the administrator; it already exists,
# so the check signs in with it instead of registering a second one
st, body = req(admin, "GET", "/api/setup")
if isinstance(body, dict) and body.get("setupRequired"):
    email = f"admin_iso_{int(time.time())}@example.com"
    st, body = req(admin, "POST", "/api/auth/login",
                   {"name": "Iso Admin", "email": email, "password": "Passw0rd!23"})
    check("admin registered", st == 200, f"{st} {body if st >= 400 else ''}")
else:
    import sqlite3
    db = sqlite3.connect(os.environ.get("UP_TEST_DB", "/tmp/up_e2e/up.db"))
    email = db.execute("select email from users where role='admin' limit 1").fetchone()[0]
    db.close()
    st, body = req(admin, "POST", "/api/auth/login",
                   {"email": email, "password": "Passw0rd!23"})
    check("admin signed in", st == 200, f"{st} {body if st >= 400 else ''}")
if st != 200:
    sys.exit(1)

st, body = req(admin, "POST", "/api/proxies/import",
               {"text": "http://10.0.0.1:8080\nhttp://10.0.0.2:8080", "name": "admin-owned"})
check("admin imported proxies", st == 200 and body.get("count") == 2, f"{st}")
admin_proxies = body.get("items", []) if isinstance(body, dict) else []

# an activation code, in case the workspace asks for one
code = ""
st, body = req(admin, "POST", "/api/admin/invitations", {"name": "iso", "count": 3})
if st == 200 and isinstance(body, dict):
    codes = body.get("items", [])
    if codes:
        code = codes[0].get("code", "")
check("invitation created", st == 200 and bool(code), f"{st} {body if st >= 400 else ''}")

# a second, ordinary account
user = make_client()
uemail = f"user_iso_{int(time.time())}@example.com"
payload = {"name": "Iso User", "email": uemail, "password": "Passw0rd!23"}
if code:
    payload["invitationCode"] = code
st, body = req(user, "POST", "/api/auth/login", payload)
check("user registered", st == 200, f"{st} {body if st >= 400 else ''}")
if st != 200:
    sys.exit(1)

st, body = req(user, "GET", "/api/proxies")
items = body.get("items", []) if isinstance(body, dict) else []
check("user sees only its own proxies", st == 200 and len(items) == 0, f"{st} {len(items)}")

for path in ("/api/admin/status", "/api/admin/users", "/api/admin/settings",
             "/api/admin/bridges", "/api/admin/server-nodes",
             "/api/admin/invitations", "/api/admin/subscriptions",
             "/api/admin/relay", "/api/admin/core"):
    st, body = req(user, "GET", path)
    check(f"user blocked from {path}", st == 403, f"{st} {body if st >= 400 else ''}")

for path, method in (("/api/admin/core/start", "POST"), ("/api/admin/core/stop", "POST"),
                      ("/api/admin/relay/scan", "POST"), ("/api/admin/users", "POST")):
    st, body = req(user, method, path, {})
    check(f"user blocked from {method} {path}", st == 403, f"{st}")

# the user cannot touch the admin's proxy
if admin_proxies:
    pid = admin_proxies[0]["id"]
    st, body = req(user, "PATCH", f"/api/proxies/{pid}", {"name": "hijacked"})
    check("user cannot patch a foreign proxy", st in (403, 404), f"{st} {body if st >= 400 else ''}")
    st, body = req(user, "DELETE", f"/api/proxies/{pid}")
    check("user cannot delete a foreign proxy", st in (403, 404), f"{st}")
    st, body = req(user, "POST", f"/api/proxies/{pid}/port", {"action": "allocate"})
    check("user cannot take a foreign port", st in (403, 404), f"{st}")

# an unauthenticated call is refused
anon = make_client()
st, body = req(anon, "GET", "/api/proxies")
check("anonymous is refused", st == 401, f"{st}")
st, body = req(anon, "GET", "/api/dashboard")
check("anonymous dashboard is refused", st == 401, f"{st}")

# the admin can see the user
st, body = req(admin, "GET", "/api/admin/users")
users = body.get("items", []) if isinstance(body, dict) else []
check("admin sees the new user", any(u.get("email") == uemail for u in users), f"{len(users)}")

print()
print("FAILURES:", fails if fails else "none")
sys.exit(1 if fails else 0)
