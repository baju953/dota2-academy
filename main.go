package main

import (
	"embed"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

//go:embed index.html portrait_keys.json knowledge.js
var files embed.FS

func main() {
 executable, e := os.Executable()
 if e != nil { panic(e) }
 if candidateMode(executable,os.Args[1:]) {
  if e=initTestProfile();e!=nil {panic(e)}
  // Do not allow the candidate to execute the updater helper.
  if len(os.Args)>1 && os.Args[1]=="--apply-update" {return}
 }
	if (len(os.Args) == 5 || len(os.Args) == 6) && os.Args[1] == "--apply-update" {
		pid := 0
		if len(os.Args) == 6 { pid, _ = strconv.Atoi(os.Args[5]) }
		applyUpdate(os.Args[2], os.Args[3], os.Args[4], pid)
		return
	}

	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	base := "http://" + l.Addr().String()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		b, _ := files.ReadFile("index.html")
		w.Write([]byte(testBanner(string(b))))
	})
	mux.HandleFunc("/knowledge.js", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.WriteHeader(405)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		b, _ := files.ReadFile("knowledge.js")
		w.Write(b)
	})
	mux.HandleFunc("/item-icons/", bundledItemIcon)
	mux.HandleFunc("/api/valve", valveHandler)
	mux.HandleFunc("/api/favorites", func(w http.ResponseWriter, r *http.Request) { favoritesHandler(w, r, base) })
	portraits := newPortraitCache()
	mux.HandleFunc("/portraits/", portraits.image)
	mux.HandleFunc("/api/portraits", func(w http.ResponseWriter, r *http.Request) { portraits.status(w, r, base) })
	if !testMode() { portraits.start() }
	stats := newStatsClient()
	mux.HandleFunc("/api/language", func(w http.ResponseWriter, r *http.Request) { languageHandler(w, r, base) })
	mux.HandleFunc("/api/stratz/token", func(w http.ResponseWriter, r *http.Request) { stats.tokenHandler(w, r, base) })
	mux.HandleFunc("/api/stratz", stats.handler)
	mux.HandleFunc("/close", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.Header.Get("Origin") != base {
			w.WriteHeader(403)
			return
		}
		w.Write([]byte("OK"))
		go func() { time.Sleep(200 * time.Millisecond); os.Exit(0) }()
	})
	mux.HandleFunc("/api/update/status", updateStatus)
	mux.HandleFunc("/api/update/check", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.WriteHeader(405)
			return
		}
		v, e := latest()
		if e != nil {
			fail(w, 502, e)
			return
		}
		jsonReply(w, 200, v)
	})
	mux.HandleFunc("/api/update/install", func(w http.ResponseWriter, r *http.Request) { installHandler(w, r, base) })
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != l.Addr().String() {
			w.WriteHeader(403)
			return
		}
		mux.ServeHTTP(w, r)
	}), ReadHeaderTimeout: 5 * time.Second}
	if e=recordTestURL(base);e!=nil {panic(e)}
	go srv.Serve(l)
	fmt.Println(base)
	if testMode() && noTestBrowser(os.Args[1:]) {select {}}
	if runtime.GOOS == "windows" {
		launched := false
		for _, p := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
			if p == "" {
				continue
			}
			edge := filepath.Join(p, "Microsoft", "Edge", "Application", "msedge.exe")
			if _, e := os.Stat(edge); e == nil {
				if exec.Command(edge, browserArgs(base)...).Start() == nil {
					launched = true
					break
				}
			}
		}
		if !launched && !testMode() {
			exec.Command("rundll32", "url.dll,FileProtocolHandler", base).Start()
		}
	} else if !testMode() && !strings.Contains(os.Getenv("DOTA_NO_BROWSER"), "1") {
		exec.Command("xdg-open", base).Start()
	}
	select {}
}
