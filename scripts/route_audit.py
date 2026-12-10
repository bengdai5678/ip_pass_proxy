#!/usr/bin/env python3
"""Cross-check every API path the frontend calls against the routes the
server registers, so a button that points at a missing endpoint is found
before a user finds it."""
import re
import sys

js = open("web/app.js", encoding="utf-8").read()
go = open("internal/api/server.go", encoding="utf-8").read()

routes = set(re.findall(r'mux\.HandleFunc\("([^"]+)"', go))

# Collect the first literal chunk of every api(...) call.
calls = set()
i = 0
while True:
    j = js.find("api(", i)
    if j < 0:
        break
    i = j + 4
    k = j + 4
    while k < len(js) and js[k] in " \t\r\n":
        k += 1
    if k >= len(js) or js[k] not in "`'\"(":
        continue
    if js[k] in "`'\"":
        quote = js[k]
        end = js.find(quote, k + 1)
        if end < 0:
            continue
        literal = js[k + 1:end]
        calls.add(literal.split("${")[0])
    else:
        # api(`/path/${id}`) — the template still starts with a literal chunk
        end = js.find(")", k)
        if end < 0:
            continue
        literal = js[k + 1:end]
        calls.add(literal.split("${")[0])


def matches(path):
    p = path.split("?")[0]
    # The frontend helper prefixes every call with "/api".
    candidates = [p] if p.startswith("/api/") else ["/api" + p]
    for c in candidates:
        for r in routes:
            if r.endswith("/"):
                if c.startswith(r):
                    return r
            elif c == r or c.startswith(r + "/"):
                return r
    return None


missing = []
for c in sorted(calls):
    if not c.strip():
        continue
    r = matches(c)
    if r:
        print(f"OK   {c:48s} -> {r}")
    else:
        missing.append(c)
        print(f"MISS {c}")

print()
print("MISSING:", missing if missing else "none")
sys.exit(1 if missing else 0)
