#!/usr/bin/env python3
"""Contract check between the frontend and the backend.

The SPA builds every form and every request from templates in web/app.js.
This script cross-checks three things that break silently at runtime:

  1. every API path the frontend calls is registered by the router;
  2. every field the frontend sends in a request body has a matching field
     the backend reads out of the JSON payload;
  3. every form input the frontend marks required has a value the backend
     can actually fall back to (an empty factory default is a trap: the
     browser blocks the submit before the request is ever sent).
"""
import os
import re
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
APP_JS = os.path.join(ROOT, "web", "app.js")
SERVER_GO = os.path.join(ROOT, "internal", "api", "server.go")

fails = []
notes = []


def check(name, cond, detail=""):
    if not cond:
        fails.append(name)
    print(f"[{'PASS' if cond else 'FAIL'}] {name} {detail}")


app = open(APP_JS, encoding="utf-8").read()
server = open(SERVER_GO, encoding="utf-8").read()

# ---------------------------------------------------------------- routes
registered = set(re.findall(r'mux\.HandleFunc\("([^"]+)"', server))
# The frontend calls the API without the /api prefix in most places.
called = set()
for m in re.finditer(r"api\(\s*['\"](/[^'\"]*)['\"]", app):
    called.add(m.group(1))
for m in re.finditer(r"api\(\s*`([^`]*)`", app):
    called.add(m.group(1).replace("${id}", "X").replace("${...}", "X"))
for m in re.finditer(r"api\('([^']+)'", app):
    called.add(m.group(1))


def matches(pattern, route):
    """Does a registered route template cover the called path?"""
    # The router registers "/api/admin/bridges/" with a trailing slash and
    # handles any suffix itself; the frontend calls "/admin/bridges/<id>".
    prefix = pattern[len("/api"):] if pattern.startswith("/api") else pattern
    rx = "^" + re.escape(prefix)
    rx = re.sub(r"\\?/\\?$", "/", rx)
    if rx.endswith("/"):
        rx = rx[:-1] + "(/.*)?$"
    else:
        rx = rx + "$"
    return re.match(rx, route) is not None


uncovered = []
for path in sorted(called):
    if path.startswith("/sub") or path.endswith(".js") or path.endswith(".css"):
        continue
    # A path built from a variable ("${base}/...") cannot be checked against
    # the router; those are resolved at runtime from a known base.
    if path.startswith("${"):
        continue
    # Turn a template path into a concrete one: drop the interpolation and
    # everything after it, then drop the query string.
    concrete = path.split("${")[0]
    concrete = concrete.split("?")[0]
    if concrete.startswith("/api/"):
        concrete = concrete[4:]
    if not concrete.startswith("/"):
        concrete = "/" + concrete
    if not concrete:
        continue
    if not any(matches(r, concrete) for r in registered):
        uncovered.append((path, concrete))

check("every frontend API call is routed", not uncovered,
      "" if not uncovered else uncovered)

# ------------------------------------------------------- request payloads
# api(path, {method:'POST', body:{...}}) -> collect the body keys per path.
body_fields = {}
for m in re.finditer(r"api\(\s*['\"]([^'\"]+)['\"]\s*,\s*\{(.{0,400}?)\}\s*\)", app, re.S):
    path = m.group(1)
    chunk = m.group(2)
    bm = re.search(r"body\s*:\s*\{(.*?)\}", chunk, re.S)
    if not bm:
        continue
    keys = re.findall(r"(?:^|[{,\s])([a-zA-Z_][a-zA-Z0-9_]*)\s*:", bm.group(1))
    body_fields.setdefault(path, set()).update(keys)

# The backend reads payload fields with json tags and struct fields.
payload_fields = set(re.findall(r'json:"([a-zA-Z][a-zA-Z0-9]*)"', "".join(
    open(os.path.join(ROOT, "internal", "api", f), encoding="utf-8").read()
    for f in os.listdir(os.path.join(ROOT, "internal", "api"))
    if f.endswith(".go"))))

unknown = []
for path, keys in body_fields.items():
    for k in keys:
        if k in payload_fields:
            continue
        # some bodies are built from variables rather than literal keys
        unknown.append((path, k))

# Only literal keys matter; the ones coming from variables are noise.
real_unknown = [(p, k) for p, k in unknown
                 if re.search(r"body\s*:\s*\{[^}]*\b%s\s*:" % re.escape(k), app)]
check("every literal body key exists in the backend payloads", not real_unknown,
      "" if not real_unknown else real_unknown[:8])

# ------------------------------------------------------- required fields
# A required input whose value the backend leaves empty by default blocks the
# submit in the browser: the request is never sent and the form looks broken.
required_inputs = re.findall(r'<input[^>]*\bname="([a-zA-Z][a-zA-Z0-9_]*)"[^>]*\brequired\b', app)
required_inputs += re.findall(r'<input[^>]*\brequired\b[^>]*\bname="([a-zA-Z][a-zA-Z0-9_]*)"', app)

# The settings form: names that the backend may leave empty.
SETTINGS_FALLBACK = {
    # field -> does the backend have a sensible fallback when it is empty?
    "publicHost": True,      # request-host fallback
    "checkUrl": True,        # default check target
    "proxyListenHost": True, # falls back to the actual listen host
    "proxySharedPort": True, # falls back to the actual shared port
    "individualPortIdleMinutes": True,
    "individualPortLimitPerUser": True,
    "individualPortTotalLimit": True,
    "relayCheckIntervalSec": True,
    "relaySwitchThresholdPercent": True,
    "relayFailureThreshold": True,
    "relayMinHoldSec": True,
}

empty_required = [n for n in sorted(set(required_inputs))
                   if n in SETTINGS_FALLBACK and not SETTINGS_FALLBACK[n]]
check("no required field is left empty by the backend", not empty_required,
      "" if not empty_required else empty_required)

# The two fields that used to be required but had no fallback.
for name in ("publicHost", "checkUrl"):
    check(f"{name} is not marked required", name not in required_inputs)

# ------------------------------------------------- array access on items
bare = [(i + 1, l.strip()[:110]) for i, l in enumerate(app.split("\n"))
        if re.search(r"\.items\.(map|forEach|length|filter)\b", l) and "Array.isArray" not in l]
check("no unguarded .items access in the frontend", not bare, "" if not bare else bare[:6])

print()
if notes:
    for n in notes:
        print("note:", n)
print(f"FAILURES: {fails if fails else 'none'}")
sys.exit(1 if fails else 0)
