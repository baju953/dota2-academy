"""Fail-closed verification and promotion of an already built candidate.
No rebuild. Called only by the manually dispatched protected release workflow.
"""
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import zipfile

REPO = "baju953/dota2-academy"
MAX_EXE = 100 * 1024 * 1024
CANDIDATE = "Dota2_Academy_TEST.exe"
STABLE = "Dota2_Academy.exe"

def require(ok, message):
    if not ok:
        raise ValueError(message)

def version_tuple(v):
    require(isinstance(v, str) and re.fullmatch(r"v(?:0|[1-9]\d*)\.(?:0|[1-9]\d*)\.(?:0|[1-9]\d*)", v), "Invalid stable version")
    return tuple(map(int, v[1:].split(".")))

def validate_gate(text):
    require(re.search(r"^## Security Gate — OPEN\s*$", text, re.M), "Security Gate is not OPEN")
    rows = re.findall(r"^\| (SG-\d{2}) \|[^|]+\| (PASS|PARTIAL|PENDING) \|", text, re.M)
    require(len(rows) == 18 and dict(rows) == {f"SG-{i:02}": "PASS" for i in range(1,19)}, "Security Gate criteria are not all PASS")

def validate_approval(body, expected):
    require(isinstance(body, str), "Missing release issue body")
    require("RELEASE BLOCKED" not in body and "RELEASE_BLOCKED" not in body, "Release is blocked")
    values = {}
    keys = {"STATE","VERSION","COMMIT","RUN_ID","ARTIFACT_ID","SHA256"}
    for line in body.splitlines():
        key, sep, value = line.partition(":")
        if sep and key.strip() in keys:
            key = key.strip()
            require(key not in values, "Duplicate release approval field")
            values[key] = value.strip()
    require(values == expected, "Release issue is not approved for exactly this candidate")

def validate_blocks(comments):
    active = set()
    for c in comments:
        for line in (c.get("body") or "").splitlines():
            m = re.fullmatch(r"RELEASE (BLOCKED|UNBLOCKED): ([A-Za-z0-9_-]{1,60})", line.strip())
            if not m:
                continue
            action, block_id = m.groups()
            if action == "BLOCKED":
                active.add(block_id)
            elif c.get("user", {}).get("login") == "baju953":
                active.discard(block_id)
    require(not active, "Unresolved RELEASE BLOCKED report")

def verify_archive(path, wanted, attempt, out):
    with zipfile.ZipFile(path) as z:
        names = z.namelist()
        require(len(names) == 2 and set(names) == {CANDIDATE, "manifest.json"}, "Unexpected archive entries")
        require(z.getinfo("manifest.json").file_size <= 65536, "Manifest too large")
        manifest = json.loads(z.read("manifest.json"))
        for k, v in {"version": wanted["VERSION"][1:], "commit": wanted["COMMIT"], "run_id": wanted["RUN_ID"], "run_attempt": str(attempt), "filename": CANDIDATE, "sha256": wanted["SHA256"], "status": "UNAPPROVED_CANDIDATE", "publication": "DISABLED"}.items():
            require(manifest.get(k) == v, "Manifest mismatch: " + k)
        size = z.getinfo(CANDIDATE).file_size
        require(0 < size <= MAX_EXE and manifest.get("size") == size, "Invalid executable size")
        data = z.read(CANDIDATE)
        require(len(data) == size and hashlib.sha256(data).hexdigest() == wanted["SHA256"], "Executable digest mismatch")
        require(data.startswith(b"MZ"), "Not a Windows executable")
        # Rename only; the stable asset has exactly the candidate bytes.
        out.write_bytes(data)
        require(hashlib.sha256(out.read_bytes()).hexdigest() == wanted["SHA256"], "Written asset digest mismatch")
    return manifest

def api(path):
    p = subprocess.run(["gh","api",f"repos/{REPO}/{path}"], capture_output=True, check=False)
    require(p.returncode == 0, "GitHub API request failed: " + path)
    return json.loads(p.stdout)

def api_comments(number):
    p = subprocess.run(["gh","api","--paginate","--slurp",f"repos/{REPO}/issues/{number}/comments?per_page=100"],capture_output=True,check=False)
    require(p.returncode == 0, "Cannot verify release block comments")
    return [c for page in json.loads(p.stdout) for c in page]

def validate_inputs():
    version=os.environ["REQUEST_VERSION"]
    version_tuple(version)
    commit=os.environ["REQUEST_COMMIT"]
    digest=os.environ["REQUEST_SHA256"]
    run=os.environ["REQUEST_RUN_ID"]
    artifact=os.environ["REQUEST_ARTIFACT_ID"]
    issue=os.environ["REQUEST_ISSUE"]
    require(re.fullmatch(r"[0-9a-f]{40}",commit), "Invalid commit")
    require(re.fullmatch(r"[0-9a-f]{64}",digest), "Invalid SHA-256")
    require(all(re.fullmatch(r"[1-9][0-9]{0,18}",i) for i in [run,artifact,issue]) and issue != "3", "Invalid run/artifact/issue")
    require(os.environ.get("GITHUB_REF")=="refs/heads/main" and os.environ.get("GITHUB_SHA")==commit, "Dispatch must target the exact current main commit")
    return {"STATE":"RELEASE_APPROVED","VERSION":version,"COMMIT":commit,"RUN_ID":run,"ARTIFACT_ID":artifact,"SHA256":digest},issue

def check_authorization(wanted, issue):
    commit=wanted["COMMIT"]
    require(api("git/ref/heads/main")["object"]["sha"]==commit, "main has changed")
    status=api(f"contents/PROJECT_STATUS.md?ref={commit}")
    validate_gate(base64.b64decode(status["content"]).decode("utf-8"))
    require(api("issues/3")["state"]=="closed", "Security setup issue #3 is still open")
    release_issue=api(f"issues/{issue}")
    require(release_issue["state"]=="open" and "pull_request" not in release_issue, "Use an open release approval Issue")
    validate_approval(release_issue["body"],wanted)
    validate_blocks(api_comments(issue))
    require(version_tuple(wanted["VERSION"])>version_tuple(api("releases/latest")["tag_name"]), "Version must be newer than Latest Release")
    # Ref already existing is a hard stop, even if a release was deleted.
    p=subprocess.run(["gh","api",f"repos/{REPO}/git/ref/tags/{wanted['VERSION']}"],capture_output=True,check=False)
    require(p.returncode!=0 and b"HTTP 404" in p.stderr, "Tag exists or tag absence cannot be verified")

def prepare(wanted, issue, target):
    check_authorization(wanted,issue)
    run=api(f"actions/runs/{wanted['RUN_ID']}")
    workflow=api("actions/workflows/release.yml")
    require(run["workflow_id"]==workflow["id"] and run["head_sha"]==wanted["COMMIT"] and run["head_branch"]=="main" and run["event"] in ("workflow_dispatch","push") and run["status"]=="completed" and run["conclusion"]=="success", "Candidate run is not an approved source workflow success")
    artifacts=api(f"actions/runs/{wanted['RUN_ID']}/artifacts?per_page=100")
    require(artifacts["total_count"]<=100,"Too many artifacts to verify")
    found=[a for a in artifacts["artifacts"] if str(a["id"])==wanted["ARTIFACT_ID"]]
    require(len(found)==1,"Artifact does not belong to candidate run")
    a=found[0]
    require(not a["expired"] and a["name"]==f"candidate-{wanted['COMMIT']}-{run['run_attempt']}" and 0<a["size_in_bytes"]<=MAX_EXE+1024*1024,"Wrong/expired candidate artifact")
    target.mkdir(parents=True,exist_ok=False)
    archive=target/"candidate.zip"
    with archive.open("wb") as stream:
        p=subprocess.run(["gh","api",f"repos/{REPO}/actions/artifacts/{wanted['ARTIFACT_ID']}/zip"],stdout=stream,stderr=subprocess.PIPE,check=False)
    require(p.returncode==0 and 0<archive.stat().st_size<=MAX_EXE+1024*1024,"Artifact download failed or invalid size")
    asset=target/STABLE
    verify_archive(archive,wanted,run["run_attempt"],asset)
    print("Verified candidate", wanted["COMMIT"], wanted["SHA256"])
    return asset

def main():
    require(len(sys.argv)==2 and sys.argv[1] in ("check","publish"),"Expected check or publish")
    publish=sys.argv[1]=="publish"
    if publish:
        require(os.environ.get("STABLE_RELEASE_ENABLED")=="enabled","Protected release environment is not enabled")
    wanted,issue=validate_inputs()
    asset=prepare(wanted,issue,Path(os.environ["RUNNER_TEMP"])/("validated-release-"+sys.argv[1]))
    if publish:
        # Recheck mutable controls immediately before creating a new release.
        check_authorization(wanted,issue)
        notes=f"Approved candidate from commit {wanted['COMMIT']}; SHA-256 {wanted['SHA256']}; approval issue #{issue}."
        subprocess.run(["gh","release","create",wanted["VERSION"],str(asset),"--repo",REPO,"--target",wanted["COMMIT"],"--title","Dota 2 Academy "+wanted["VERSION"],"--notes",notes,"--latest"],check=True)
        release=api("releases/tags/"+wanted["VERSION"])
        a=[x for x in release["assets"] if x["name"]==STABLE]
        require(len(a)==1 and a[0]["digest"]=="sha256:"+wanted["SHA256"],"Published digest verification failed; stop and investigate, do not overwrite")
        print("Published verified identical artifact")

if __name__=="__main__":
    try:
        main()
    except Exception as e:
        print("RELEASE DENIED / FAILED:", str(e), file=sys.stderr)
        sys.exit(1)
