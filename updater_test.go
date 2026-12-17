package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	for _, x := range []struct {
		a, b string
		want bool
	}{{"v0.3.0", "0.2.0", true}, {"0.2.0", "0.2.0", false}, {"0.1.9", "0.2.0", false}, {"0.2.10", "0.2.9", true}, {"v1.0.0-beta", "0.2.0", false}} {
		if newer(x.a, x.b) != x.want {
			t.Fatal(x)
		}
	}
}
func TestDownloadAndSwap(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "app.exe")
	stage := filepath.Join(dir, "new.exe")
	os.WriteFile(target, []byte("old"), 0700)
	a := asset{Size: 3, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("new")))}
	if e := verifyDownload(strings.NewReader("bad"), a, stage); e == nil {
		t.Fatal("wrong digest accepted")
	}
	if e := verifyDownload(strings.NewReader("new"), a, stage); e != nil {
		t.Fatal(e)
	}
	if e := swap(target, stage, a.Digest); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(target)
	old, _ := os.ReadFile(target + ".previous")
	if string(b) != "new" || string(old) != "old" {
		t.Fatal("swap or backup failed")
	}
}
func TestRelease(t *testing.T) {
	r := release{Tag: "v99.0.0", Assets: []asset{{Name: assetName, URL: "https://github.com/" + repo + "/releases/download/v99.0.0/" + assetName, Digest: "sha256:" + strings.Repeat("a", 64), Size: 100}}}
	v, e := parseRelease(r)
	if e != nil || !v.Available {
		t.Fatal(v, e)
	}
	r.Assets[0].Digest = ""
	if _, e = parseRelease(r); e == nil {
		t.Fatal("missing digest accepted")
	}
}
