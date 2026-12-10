#!/usr/bin/env python3
"""Time the batch check against unreachable upstreams: the answer has to come
back inside the gateway budget, and every proxy has to be answered."""
import os, json, time, urllib.request, urllib.error, http.cookiejar, sqlite3, sys

BASE="http://127.0.0.1:"+os.environ.get("UP_TEST_PORT","18080")
fails=[]
def check(n,c,d=""):
    if not c: fails.append(n)
    print(f"[{'PASS' if c else 'FAIL'}] {n} {d}")

jar=http.cookiejar.CookieJar()
op=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))
def req(m,p,b=None):
    d=json.dumps(b).encode() if b is not None else None
    h={"Content-Type":"application/json"} if b is not None else {}
    r=urllib.request.Request(BASE+p,data=d,headers=h,method=m)
    try:
        with op.open(r,timeout=60) as x:
            raw=x.read()
            try: return x.status,json.loads(raw)
            except Exception: return x.status,raw.decode("utf-8","replace")
    except urllib.error.HTTPError as e:
        raw=e.read()
        try: return e.code,json.loads(raw)
        except Exception: return e.code,raw.decode("utf-8","replace")

db=sqlite3.connect(os.environ.get("UP_TEST_DB","/tmp/up_e2e/up.db"))
email=db.execute("select email from users where role='admin' limit 1").fetchone()[0]
db.close()
st,body=req("POST","/api/auth/login",{"email":email,"password":"Passw0rd!23"})
check("admin signed in",st==200,f"{st}")

# a batch of proxies that point at addresses nothing answers on
lines=[f"http://10.99.{i}.{i+1}:9{i}" for i in range(1,13)]
st,body=req("POST","/api/proxies/import",{"text":"\n".join(lines),"name":"unreachable"})
check("import unreachable batch",st==200 and body.get("count")==12,f"{st} {body if st>=400 else body.get('count')}")
ids=[i["id"] for i in (body.get("items") or [])] if st==200 else []
if not ids:
    st,body=req("GET","/api/proxies")
    ids=[p["id"] for p in body.get("items",[]) if p["server"].startswith("10.99.")]
check("batch ids collected",len(ids)>=12,f"{len(ids)}")

for round_no in (1,2):
    t0=time.time()
    st,body=req("POST","/api/proxies/check",{"ids":ids})
    dt=time.time()-t0
    items=(body or {}).get("items",[]) if isinstance(body,dict) else []
    answered={i["id"] for i in items}
    check(f"round {round_no} answered",st==200,f"{st} {body if st>=400 else ''}")
    check(f"round {round_no} every proxy answered",answered>=set(ids),f"{len(answered)}/{len(ids)}")
    check(f"round {round_no} came back in time",dt<10,f"{dt:.1f}s")
    print(f"   round {round_no} took {dt:.1f}s")

# a single check on a proxy that never answers
t0=time.time()
st,body=req("POST",f"/api/proxies/{ids[0]}/check",{})
dt=time.time()-t0
check("single check answers",st==200,f"{st}")
check("single check came back in time",dt<20,f"{dt:.1f}s")
print(f"   single check took {dt:.1f}s")

# the workspace still answers after the batch
st,body=req("GET","/api/dashboard")
check("dashboard still answers",st==200,f"{st}")

print()
print("FAILURES:",fails if fails else "none")
sys.exit(1 if fails else 0)
