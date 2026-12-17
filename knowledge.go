package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Valve's public website feed, independent of the client and STRATZ.
const valveTTL = 6 * time.Hour
const valveMax = 12 << 20

var valveID = regexp.MustCompile(`^[1-9][0-9]{0,8}$`)
var valveHTTP = &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	if r.URL.Scheme != "https" || r.URL.Hostname() != "www.dota2.com" || len(via) > 4 {
		return errors.New("Unexpected Valve redirect")
	}
	return nil
}}
var valveLocks sync.Map
var valveSlots = make(chan struct{}, 4)

type valveCache struct {
	Fetched time.Time       `json:"fetched"`
	Data    json.RawMessage `json:"data"`
	Stale   bool            `json:"stale"`
	Language string `json:"language,omitempty"`
	Source string `json:"source,omitempty"`
}

func valvePath(kind, lang, id string) (string, string, error) {
	langs := map[string]string{"pl": "polish", "en": "english", "ru": "russian"}
	l, ok := langs[lang]
	if !ok {
		return "", "", errors.New("Invalid language")
	}
	q := url.Values{"language": {l}}
	switch kind {
	case "herolist", "itemlist":
		if id != "" {
			return "", "", errors.New("Unexpected ID")
		}
	case "herodata", "itemdata":
		if !valveID.MatchString(id) {
			return "", "", errors.New("Invalid ID")
		}
		if kind == "herodata" {
			q.Set("hero_id", id)
		} else {
			q.Set("item_id", id)
		}
	default:
		return "", "", errors.New("Invalid feed")
	}
	return "https://www.dota2.com/datafeed/" + kind + "?" + q.Encode(), kind + "-" + lang + "-" + id + ".json", nil
}
func validateValve(raw []byte, kind, id string) (json.RawMessage, error) {
	var e struct {
		Result struct {
			Status *int                       `json:"status"`
			Data   map[string]json.RawMessage `json:"data"`
		} `json:"result"`
	}
	if json.Unmarshal(raw, &e) != nil || (e.Result.Status != nil && *e.Result.Status != 1) {
		return nil, errors.New("Valve returned invalid data")
	}
	key := map[string]string{"herolist": "heroes", "herodata": "heroes", "itemlist": "itemabilities", "itemdata": "items"}[kind]
	d := e.Result.Data[key]
	var rows []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	if json.Unmarshal(d, &rows) != nil || len(rows) == 0 {
		return nil, errors.New("Valve data is empty")
	}
	if id != "" {
		n, _ := strconv.Atoi(id)
		if rows[0].ID != n || len(rows) != 1 {
			return nil, errors.New("Valve returned a different record")
		}
	}
	if rows[0].Name == "" {
		return nil, errors.New("Valve data missing name")
	}
	return d, nil
}
// Website feeds may omit status entirely; reject explicit errors.
func fetchValve(ctx context.Context, endpoint, kind, id string) (json.RawMessage,error) {
	req, e := http.NewRequestWithContext(ctx,"GET",endpoint,nil)
	if e != nil { return nil,e }
	req.Header.Set("User-Agent","Dota2Academy/"+version)
	req.Header.Set("Accept","application/json")
	resp,e:=valveHTTP.Do(req)
	if e!=nil { return nil,e }
	defer resp.Body.Close()
	if resp.StatusCode!=200 { return nil,fmt.Errorf("Valve HTTP %d (%s)",resp.StatusCode,kind) }
	b,e:=io.ReadAll(io.LimitReader(resp.Body,valveMax+1))
	if e!=nil { return nil,e }
	if len(b)>valveMax { return nil,errors.New("Valve response too large") }
	d,e:=validateValve(b,kind,id)
	if e!=nil { return nil,fmt.Errorf("%s: %w",kind,e) }
	return d,nil
}
func atomicCache(path string, data []byte) error {
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".tmp-")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	_, e = f.Write(data)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(name, path)
}
func valveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	q := r.URL.Query()
	kind, lang, id := q.Get("kind"), q.Get("lang"), q.Get("id")
	u, key, e := valvePath(kind, lang, id)
	if e != nil {
		fail(w, 400, e)
		return
	}
	dir, e := os.UserConfigDir()
	if e != nil {
		fail(w, 500, e)
		return
	}
	path := filepath.Join(dir, "Dota2Academy", "valve-v1", key)
	mu, _ := valveLocks.LoadOrStore(key, &sync.Mutex{})
	lock := mu.(*sync.Mutex)
	lock.Lock()
	defer lock.Unlock()
	var c valveCache
	if b, e := os.ReadFile(path); e == nil {
		if json.Unmarshal(b, &c) != nil {
			c = valveCache{}
		}
	}
	valid := len(c.Data) > 2 && json.Valid(c.Data) && !c.Fetched.IsZero()
	bundled, bundledOK := bundledValve(kind, lang, id)
	if !valid && bundledOK && bundled.Language == lang && time.Since(bundled.Fetched) < valveTTL && q.Get("force") != "1" {
		jsonReply(w,200,bundled)
		return
	}
	if valid && time.Since(c.Fetched) < valveTTL && q.Get("force") != "1" {
		c.Stale = false
		jsonReply(w, 200, c)
		return
	}
	func() {
		select {
		case valveSlots <- struct{}{}:
			defer func() { <-valveSlots }()
		case <-r.Context().Done():
			e = r.Context().Err()
			return
		}
		var d json.RawMessage
		d, e = fetchValve(r.Context(), u, kind, id)
		actualLanguage := lang
		if e != nil && lang != "en" && r.Context().Err() == nil {
			firstErr := e
			englishURL, _, pathErr := valvePath(kind, "en", id)
			if pathErr != nil { return }
			d, e = fetchValve(r.Context(), englishURL, kind, id)
			if e != nil { e = fmt.Errorf("%s: %v; EN: %w", lang, firstErr, e); return }
			actualLanguage = "en"
		}
		if e != nil { return }
		c = valveCache{Fetched: time.Now(), Data: d, Language: actualLanguage}
		if b, e2 := json.Marshal(c); e2 == nil {
			_ = atomicCache(path, b)
		}
	}()
	if e != nil {
		if valid {
			c.Stale = true
			jsonReply(w, 200, c)
			return
		}
		if bundledOK {
			bundled.Stale = true
			jsonReply(w,200,bundled)
			return
		}
		fail(w, 502, e)
		return
	}
	jsonReply(w, 200, c)
}
func favoritesHandler(w http.ResponseWriter, r *http.Request, base string) {
	dir, e := os.UserConfigDir()
	if e != nil {
		fail(w, 500, e)
		return
	}
	p := filepath.Join(dir, "Dota2Academy", "favorites.json")
	var a []string
	if r.Method == "GET" {
		if b, e := os.ReadFile(p); e == nil {
			_ = json.Unmarshal(b, &a)
		}
		if a == nil {
			a = []string{}
		}
		jsonReply(w, 200, a)
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != base {
		w.WriteHeader(403)
		return
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768)).Decode(&a) != nil || len(a) > 500 {
		fail(w, 400, errors.New("Invalid favorites"))
		return
	}
	seen := map[string]bool{}
	clean := []string{}
	for _, v := range a {
		v = strings.TrimSpace(v)
		if v == "" || len(v) > 128 {
			fail(w, 400, errors.New("Invalid hero name"))
			return
		}
		if !seen[v] {
			seen[v] = true
			clean = append(clean, v)
		}
	}
	b, _ := json.Marshal(clean)
	if e = atomicCache(p, b); e != nil {
		fail(w, 500, e)
		return
	}
	jsonReply(w, 200, clean)
}
