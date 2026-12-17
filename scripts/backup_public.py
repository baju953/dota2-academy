"""Read-only public repository backup, used in the recovery rehearsal.
Run in a fresh directory, with a verified local mirror and a read-only token.
Never collect local profiles, credentials, Actions secrets, or admin-only data.
"""
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys

REPO = "baju953/dota2-academy"
# Immutable known releases, cross-checked against the earlier verified backup.
KNOWN = {
 "v0.4.0":("b58318920e86bd29240c35528f19e9e77afb8bee","3063395ebcae0bb4cf8cd65223b80605f2a715da53a76fb55a7499249b6c6256"),
 "v0.5.0":("1802a79523ebcae67ce918e0da5e1a9fce4813d0","f541571d4b51b374e8952bf76bf3ae0ef3dc4801621e7c048e29ca243ae6f235"),
 "v0.5.1":("057ce0e306cdf3b448e1e7b5b781279fe9e912b4","723b3525970ace007fb877cb9beb655d3f3a846de3c61db9d2142a3362b5dbbe"),
 "v0.5.2":("b9dbb8530d2cb12dbcc1bda8b604de9d2c2b41b7","a3b0fd32e88b93f0c0cd3a770925ee53535c132d7503667a04577f516cf91db3"),
 "v0.5.3":("a2eb3ad354b9b132c7a6c5ab0f467e7e348f5c59","42ee38038e74896635fd46a227bb7f8e67122c8288b62ecd8cc57b2d18777cc9"),
 "v0.5.4":("3e62fd933a29e928d659e010488de8816575c204","ee1efde030b849244b15933b0774537ff5719492270a125051ae2bee0a2a5f1e"),
 "v0.5.5":("1a69ec9c7dd17a7f62625eb6545e50b77382bba3","1a8091de003e54edbac18cac8335154aea4654c97e5204798cf2a739a1c0f552"),
 "v0.5.6":("6c37b950f70a8d9acacd697a86f8aad0997fb6fe","53856c2f0c4fe8c1612c2b3b9e4619c21914bfe4efe2722bc87ff52e58db502a"),
}

def gh(path, pages=False):
    args=["gh","api"]
    if pages: args+=["--paginate","--slurp"]
    p=subprocess.run(args+[f"repos/{REPO}"+path],capture_output=True,check=True)
    data=json.loads(p.stdout)
    return [v for page in data for v in page] if pages else data

def save(path,data):
    path.write_text(json.dumps(data,ensure_ascii=False,indent=2)+"\n",encoding="utf-8")

def digest(path):
    with path.open("rb") as f: return hashlib.file_digest(f,"sha256").hexdigest()

def main():
    root=Path(sys.argv[1]).resolve(); mirror=Path(sys.argv[2]).resolve()
    meta=root/"metadata";meta.mkdir()
    r=gh("")
    save(meta/"repository.json",{k:r.get(k) for k in ("full_name","visibility","private","default_branch","has_issues","has_wiki","archived","allow_merge_commit","allow_squash_merge","allow_rebase_merge","delete_branch_on_merge")})
    for name in ("branches","labels","rulesets"):
        save(meta/(name+".json"),gh("/"+name+"?per_page=100",True))
    save(meta/"workflows.json",gh("/actions/workflows?per_page=100"))
    releases=gh("/releases?per_page=100",True)
    save(meta/"releases.json",releases)
    manifest=[];seen=set()
    for r in releases:
        if r["draft"] or r["prerelease"]: continue
        tag=r["tag_name"]
        if not re.fullmatch(r"v\d+\.\d+\.\d+",tag): raise ValueError("Unexpected stable tag")
        if tag in seen: raise ValueError("Duplicate stable tag")
        seen.add(tag)
        assets=[a for a in r["assets"] if a["name"]=="Dota2_Academy.exe"]
        if len(assets)!=1: raise ValueError("Missing or duplicate EXE: "+tag)
        a=assets[0]; h=a.get("digest","")
        if not isinstance(h,str) or not re.fullmatch(r"sha256:[0-9a-f]{64}",h): raise ValueError("Missing digest: "+tag)
        commit=subprocess.check_output(["git","-C",str(mirror),"rev-parse","refs/tags/"+tag+"^{commit}"],text=True).strip()
        if tag in KNOWN and KNOWN[tag]!=(commit,h[7:]): raise ValueError("Known release changed: "+tag)
        folder=root/"releases"/tag;folder.mkdir(parents=True)
        exe=folder/"Dota2_Academy.exe"
        subprocess.run(["gh","release","download",tag,"--repo",REPO,"--pattern",exe.name,"--dir",str(folder)],check=True)
        if exe.stat().st_size!=a["size"] or digest(exe)!=h[7:]: raise ValueError("EXE integrity mismatch: "+tag)
        source=folder/"source.zip"
        subprocess.run(["git","-C",str(mirror),"archive","--format=zip","--output="+str(source),commit],check=True)
        manifest.append({"tag":tag,"commit":commit,"exe_sha256":h[7:],"size":a["size"],"source_sha256":digest(source)})
        print("PASS:",tag,"EXE and source verified",flush=True)
    if not set(KNOWN)<=seen: raise ValueError("Known release missing")
    save(root/"release-manifest.json",manifest)
    issues=gh("/issues?state=all&per_page=100",True)
    pulls=gh("/pulls?state=all&per_page=100",True)
    save(meta/"issues.json",issues);save(meta/"pulls.json",pulls)
    for i in issues:
        n=int(i["number"]);save(meta/f"issue-{n}-comments.json",gh(f"/issues/{n}/comments?per_page=100",True))
    for p in pulls:
        n=int(p["number"])
        save(meta/f"pr-{n}-reviews.json",gh(f"/pulls/{n}/reviews?per_page=100",True))
        save(meta/f"pr-{n}-review-comments.json",gh(f"/pulls/{n}/comments?per_page=100",True))
    # Detailed admin settings and binary attachments require separate owner export.
    (meta/"LIMITATIONS.txt").write_text("Public metadata snapshot; API may omit admin-only settings. No secrets, private profiles or binary attachments collected. Owner must separately record detailed branch/tag rules, Actions permissions and release environment. Not an automatic import of issue/PR history.\n")
    print(f"PASS: {len(manifest)} original stable EXEs, sources, metadata and discussion exports",flush=True)

if __name__=="__main__": main()
