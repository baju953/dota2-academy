package main

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestPortraitCache(t *testing.T) {
	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/sniper.png" {
			w.Write(buf.Bytes())
		} else {
			w.Write([]byte("not png"))
		}
	}))
	p := newPortraitCache()
	p.dir = t.TempDir()
	p.endpoint = server.URL + "/"
	if _, e := p.get("../escape"); e == nil {
		t.Fatal("bad key accepted")
	}
	if _, e := p.get("broken"); e == nil {
		t.Fatal("bad PNG accepted")
	}
	if _, e := os.Stat(filepath.Join(p.dir, "broken.png")); !os.IsNotExist(e) {
		t.Fatal("bad PNG saved")
	}
	b, e := p.get("sniper")
	if e != nil || !bytes.Equal(b, buf.Bytes()) {
		t.Fatal(e)
	}
	server.Close()
	before := hits.Load()
	// New cache instance proves persistence after restarting and without the network.
	p2 := newPortraitCache()
	p2.dir = p.dir
	p2.endpoint = server.URL + "/"
	b, e = p2.get("sniper")
	if e != nil || !bytes.Equal(b, buf.Bytes()) || hits.Load() != before {
		t.Fatal("offline read failed", e)
	}
	r := httptest.NewRequest("GET", "/portraits/sniper.png", nil)
	w := httptest.NewRecorder()
	p2.image(w, r)
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatal(w.Code)
	}
}
