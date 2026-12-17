package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func languageHandler(w http.ResponseWriter, r *http.Request, base string) {
	dir, e := os.UserConfigDir()
	if e != nil {
		fail(w, 500, e)
		return
	}
	dir = filepath.Join(dir, "Dota2Academy")
	p := filepath.Join(dir, "language")
	valid := func(s string) bool { return s == "pl" || s == "en" || s == "ru" }
	if r.Method == "GET" {
		b, _ := os.ReadFile(p)
		v := strings.TrimSpace(string(b))
		if !valid(v) {
			v = "pl"
		}
		jsonReply(w, 200, map[string]string{"language": v})
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != base {
		w.WriteHeader(403)
		return
	}
	var d struct {
		Language string `json:"language"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&d) != nil || !valid(d.Language) {
		w.WriteHeader(400)
		return
	}
	if e = os.MkdirAll(dir, 0700); e == nil {
		e = os.WriteFile(p, []byte(d.Language), 0600)
	}
	if e != nil {
		fail(w, 500, e)
		return
	}
	jsonReply(w, 200, d)
}
