package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const portraitCDN = "https://cdn.cloudflare.steamstatic.com/apps/dota2/images/dota_react/heroes/"
const portraitLimit = 2 << 20

var portraitKeyRE = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

type portraitCache struct {
	dir, endpoint string
	client        *http.Client
	keys          []string
	mu            sync.Mutex
	pending       map[string]chan struct{}
	failed        map[string]time.Time
	running       bool
}

func newPortraitCache() *portraitCache {
	d, e := os.UserCacheDir()
	if e != nil {
		d = ""
	}
	var keys []string
	b, _ := files.ReadFile("portrait_keys.json")
	_ = json.Unmarshal(b, &keys)
	p := &portraitCache{endpoint: portraitCDN, keys: keys, pending: map[string]chan struct{}{}, failed: map[string]time.Time{}, client: &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	if d != "" {
		p.dir = filepath.Join(d, "Dota2Academy", "portraits")
	}
	return p
}

func validPNG(b []byte) bool {
	if len(b) == 0 || len(b) > portraitLimit {
		return false
	}
	c, e := png.DecodeConfig(bytes.NewReader(b))
	if e != nil || c.Width < 1 || c.Height < 1 || c.Width > 2048 || c.Height > 2048 {
		return false
	}
	_, e = png.Decode(bytes.NewReader(b))
	return e == nil
}
func (p *portraitCache) local(k string) ([]byte, bool) {
	if p.dir == "" {
		return nil, false
	}
	path := filepath.Join(p.dir, k+".png")
	f, e := os.Open(path)
	if e != nil {
		return nil, false
	}
	b, e := io.ReadAll(io.LimitReader(f, portraitLimit+1))
	f.Close()
	if e == nil && validPNG(b) {
		return b, true
	}
	return nil, false
}
func (p *portraitCache) get(k string) ([]byte, error) {
	if !portraitKeyRE.MatchString(k) {
		return nil, errors.New("nieprawidłowa nazwa portretu")
	}
	for {
		if b, ok := p.local(k); ok {
			return b, nil
		}
		p.mu.Lock()
		if c, ok := p.pending[k]; ok {
			p.mu.Unlock()
			<-c
			continue
		}
		if t := p.failed[k]; time.Now().Before(t) {
			p.mu.Unlock()
			return nil, errors.New("portret chwilowo niedostępny")
		}
		c := make(chan struct{})
		p.pending[k] = c
		p.mu.Unlock()
		b, e := p.download(k)
		p.mu.Lock()
		delete(p.pending, k)
		if e != nil {
			p.failed[k] = time.Now().Add(45 * time.Second)
		} else {
			delete(p.failed, k)
		}
		close(c)
		p.mu.Unlock()
		return b, e
	}
}
func (p *portraitCache) download(k string) ([]byte, error) {
	if p.dir == "" {
		return nil, errors.New("brak katalogu pamięci podręcznej")
	}
	// The key is validated before reaching this function; the host is fixed.
	r, e := http.NewRequest("GET", p.endpoint+k+".png", nil)
	if e != nil {
		return nil, e
	}
	r.Header.Set("User-Agent", "Dota2Academy/"+version)
	r.Header.Set("Accept", "image/png")
	resp, e := p.client.Do(r)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Valve CDN HTTP %d", resp.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, portraitLimit+1))
	if e != nil {
		return nil, e
	}
	if !validPNG(b) {
		return nil, errors.New("nieprawidłowy PNG")
	}
	if e = os.MkdirAll(p.dir, 0700); e != nil {
		return nil, e
	}
	f, e := os.CreateTemp(p.dir, ".portrait-*")
	if e != nil {
		return nil, e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	ce := f.Close()
	if e != nil {
		return nil, e
	}
	if ce != nil {
		return nil, ce
	}
	target := filepath.Join(p.dir, k+".png")
	// A corrupt old file may exist. Never remove a usable cached file.
	if _, ok := p.local(k); ok {
		return b, nil
	}
	_ = os.Remove(target)
	if e = os.Rename(f.Name(), target); e != nil {
		return nil, e
	}
	return b, nil
}
func (p *portraitCache) image(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	k := strings.TrimPrefix(r.URL.Path, "/portraits/")
	if !strings.HasSuffix(k, ".png") {
		http.NotFound(w, r)
		return
	}
	k = strings.TrimSuffix(k, ".png")
	if !portraitKeyRE.MatchString(k) {
		http.NotFound(w, r)
		return
	}
	b, e := p.get(k)
	if e != nil {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "Portret niedostępny", 503)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(b)
}
func (p *portraitCache) start() {
	p.mu.Lock()
	if p.running {
		p.mu.Unlock()
		return
	}
	p.running = true
	p.mu.Unlock()
	go func() {
		defer func() { p.mu.Lock(); p.running = false; p.mu.Unlock() }()
		jobs := make(chan string)
		var wg sync.WaitGroup
		for i := 0; i < 4; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for k := range jobs {
					_, _ = p.get(k)
				}
			}()
		}
		for _, k := range p.keys {
			jobs <- k
		}
		close(jobs)
		wg.Wait()
	}()
}
func (p *portraitCache) status(w http.ResponseWriter, r *http.Request, base string) {
	if r.Method == "POST" {
		if r.Header.Get("Origin") != base {
			w.WriteHeader(403)
			return
		}
		p.mu.Lock()
		p.failed = map[string]time.Time{}
		p.mu.Unlock()
		p.start()
	} else if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	n := 0
	for _, k := range p.keys {
		if p.dir != "" {
			if fi, e := os.Stat(filepath.Join(p.dir, k+".png")); e == nil && fi.Size() > 0 && fi.Size() <= portraitLimit {
				n++
			}
		}
	}
	p.mu.Lock()
	running := p.running
	p.mu.Unlock()
	jsonReply(w, 200, map[string]any{"cached": n, "total": len(p.keys), "running": running, "storage": p.dir != ""})
}
