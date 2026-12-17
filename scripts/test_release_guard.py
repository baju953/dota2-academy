import hashlib
import json
from pathlib import Path
import tempfile
import unittest
import zipfile
from release_guard import CANDIDATE, validate_gate, validate_approval, validate_blocks, verify_archive, version_tuple

class ReleaseGuardTest(unittest.TestCase):
    def setUp(self):
        self.data=b"MZcandidate fixture"
        self.wanted={"STATE":"RELEASE_APPROVED","VERSION":"v0.5.7","COMMIT":"a"*40,"RUN_ID":"123","ARTIFACT_ID":"456","SHA256":hashlib.sha256(self.data).hexdigest()}
    def test_gate(self):
        good="## Security Gate — OPEN\n"+"\n".join(f"| SG-{i:02} | test | PASS | proof |" for i in range(1,19))
        validate_gate(good)
        for bad in [good.replace("OPEN","CLOSED"),good.replace("SG-01","SG-02"),good.replace("PASS","PENDING",1)]:
            with self.assertRaises(ValueError): validate_gate(bad)
    def test_approval(self):
        good="\n".join(f"{k}: {v}" for k,v in self.wanted.items())
        validate_approval(good,self.wanted)
        for bad in [good+"\nRELEASE BLOCKED",good+"\nSTATE: RELEASE_APPROVED",good.replace("456","457")]:
            with self.assertRaises(ValueError): validate_approval(bad,self.wanted)
    def test_blocks(self):
        block={"body":"RELEASE BLOCKED: test-1","user":{"login":"agent"}}
        with self.assertRaises(ValueError): validate_blocks([block])
        with self.assertRaises(ValueError): validate_blocks([block,{"body":"RELEASE UNBLOCKED: test-1","user":{"login":"other"}}])
        validate_blocks([block,{"body":"RELEASE UNBLOCKED: test-1","user":{"login":"baju953"}}])
    def test_archive(self):
        manifest={"version":"0.5.7","commit":"a"*40,"run_id":"123","run_attempt":"1","filename":CANDIDATE,"sha256":self.wanted["SHA256"],"status":"UNAPPROVED_CANDIDATE","publication":"DISABLED","size":len(self.data)}
        with tempfile.TemporaryDirectory() as d:
            root=Path(d); z=root/"rc.zip"; out=root/"stable.exe"
            def write(data,extra=False):
                with zipfile.ZipFile(z,"w") as a:
                    a.writestr("manifest.json",json.dumps(manifest)); a.writestr(CANDIDATE,data)
                    if extra:a.writestr("../bad","bad")
            write(self.data);verify_archive(z,self.wanted,1,out);self.assertEqual(out.read_bytes(),self.data)
            write(b"MZcorrupt fixture")
            with self.assertRaises(ValueError):verify_archive(z,self.wanted,1,out)
            write(self.data,True)
            with self.assertRaises(ValueError):verify_archive(z,self.wanted,1,out)
    def test_versions(self):
        self.assertGreater(version_tuple("v0.5.7"),version_tuple("v0.5.6"))
        for v in ["0.5.7","v01.5.7","v0.5.7-rc","v0.5.7;bad"]:
            with self.assertRaises(ValueError):version_tuple(v)

if __name__=="__main__":
    unittest.main()
