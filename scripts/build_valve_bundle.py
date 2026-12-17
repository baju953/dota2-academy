"""Build a dated, offline neutral catalogue from public Valve HTTPS endpoints."""
import concurrent.futures, datetime, json, pathlib, re, time, urllib.request, urllib.parse
OUT=pathlib.Path("valve_bundle")
OUT.mkdir(exist_ok=True)
JS=pathlib.Path("knowledge.js").read_text(encoding="utf-8")
pool=json.loads("["+re.search(r"const neutralSnapshot=\[([\s\S]*?)\]\.flatMap",JS).group(1)+"]")
assert len(pool)==4 and all(len(p)==12 for p in pool)
def norm(s): return re.sub(r"gauntlets$","gauntlet",re.sub(r"[^a-z0-9]","",str(s or "").lower()))
def request(url,limit=12*1024*1024):
    last=None
    for attempt in range(2):
        try:
            with urllib.request.urlopen(urllib.request.Request(url,headers={"User-Agent":"Dota2Academy/0.5.4","Accept":"*/*"}),timeout=10) as r:
                body=r.read(limit+1)
                if len(body)>limit: raise ValueError("response too large")
                return body
        except Exception as e: last=e;time.sleep(.35)
    raise RuntimeError(str(last))
def feed(kind,language="english",id=None):
    q={"language":language}
    if id is not None:q["item_id"]=id
    result=json.loads(request("https://www.dota2.com/datafeed/"+kind+"?"+urllib.parse.urlencode(q)))["result"]
    if result.get("status",1)!=1: raise ValueError("explicit Valve failure")
    rows=result["data"]["itemabilities" if kind=="itemlist" else "items"]
    if not isinstance(rows,list) or not rows or (id is not None and (len(rows)!=1 or rows[0]["id"]!=id)):raise ValueError("invalid result")
    return rows
def save(kind,locale,rows,id=""):
    (OUT/f"{kind}-{locale}-{id}.json").write_text(json.dumps({"fetched":datetime.datetime.now(datetime.timezone.utc).isoformat(),"data":rows,"language":locale,"source":"bundle"},ensure_ascii=False),encoding="utf-8")
rows=feed("itemlist")
save("itemlist","en",rows)
matched=[]
for tier,names in enumerate(pool,1):
    for name in names:
        candidates=[r for r in rows if isinstance(r.get("id"),int) and r["id"]>0 and "recipe" not in r.get("name","") and norm(name) in {norm(r.get("name_english_loc")),norm(r.get("name_loc")),norm(r.get("name","").removeprefix("item_"))}]
        def score(r):
            t=r.get("neutral_item_tier",-1)
            return 10*(isinstance(t,int) and 0<=t<=4)+3*(t==tier-1)+2*(t==tier)+bool(re.search("neutral|artifact",r["name"]))
        if not candidates:
            print("UNMATCHED",name,flush=True)
            continue
        row=max(candidates,key=score)
        print("MATCH",tier,name,row["id"],row["name"],"tier field",row.get("neutral_item_tier"),flush=True)
        matched.append((name,row))
def icon(row):
    key=row["name"].removeprefix("item_")
    if not re.fullmatch(r"[a-z0-9_]{1,100}",key):return False
    for host in ("cdn.cloudflare.steamstatic.com","cdn.akamai.steamstatic.com","shared.cloudflare.steamstatic.com"):
        try:
            b=request(f"https://{host}/apps/dota2/images/dota_react/items/{key}.png",1024*1024)
            if not b.startswith(b"\x89PNG\r\n\x1a\n"):raise ValueError("not PNG")
            (OUT/f"icon-{key}.png").write_bytes(b);return True
        except Exception:continue
    print("MISSING ICON",key,flush=True);return False
def worker(pair):
    name,row=pair;ok={}
    for locale,language in (("en","english"),("pl","polish"),("ru","russian")):
        try:
            d=feed("itemdata",language,row["id"])
            if not (d[0].get("desc_loc") or d[0].get("special_values")):raise ValueError("no description or stats")
            save("itemdata",locale,d,row["id"]);ok[locale]=True
        except Exception as e: print("DETAIL UNAVAILABLE",locale,name,str(e),flush=True);ok[locale]=False
    ok["icon"]=icon(row)
    return ok
with concurrent.futures.ThreadPoolExecutor(max_workers=4) as executor:
    results=list(executor.map(worker,matched))
summary={"catalogue":len(matched),"expected":48,**{k:sum(r[k] for r in results) for k in ("en","pl","ru","icon")}}
(OUT/"manifest.json").write_text(json.dumps(summary))
print("VALVE_BUNDLE_SUMMARY",json.dumps(summary),flush=True)
if summary["catalogue"]!=48 or summary["en"]!=48: raise SystemExit("Incomplete official neutral data, release blocked")
