package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const version = "0.5.6"
const repo = "baju953/dota2-academy"
const assetName = "Dota2_Academy.exe"
const maxAsset = 100 << 20

var versionRE = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)
var digestRE = regexp.MustCompile(`^sha256:[a-fA-F0-9]{64}$`)
var updateMu sync.Mutex
var updateStarted bool

type asset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}
type release struct {
	Tag        string  `json:"tag_name"`
	Notes      string  `json:"body"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}
type updateInfo struct {
	Available bool   `json:"available"`
	Version   string `json:"version,omitempty"`
	Message   string `json:"message"`
	Notes     string `json:"notes,omitempty"`
	Asset     asset  `json:"-"`
}

func newer(candidate, current string) bool {
	a, b := versionRE.FindStringSubmatch(candidate), versionRE.FindStringSubmatch(current)
	if a == nil || b == nil {
		return false
	}
	for i := 1; i <= 3; i++ {
		x, e := strconv.ParseUint(a[i], 10, 32)
		y, f := strconv.ParseUint(b[i], 10, 32)
		if e != nil || f != nil {
			return false
		}
		if x != y {
			return x > y
		}
	}
	return false
}
func parseRelease(r release) (updateInfo, error) {
	if r.Draft || r.Prerelease || !newer(r.Tag, version) {
		return updateInfo{Message: "Brak nowszego stabilnego wydania. Wersja " + version + "."}, nil
	}
	for _, a := range r.Assets {
		if a.Name != assetName {
			continue
		}
		expected := "https://github.com/" + repo + "/releases/download/" + r.Tag + "/" + assetName
		if a.URL != expected || !digestRE.MatchString(a.Digest) || a.Size <= 0 || a.Size > maxAsset {
			return updateInfo{}, errors.New("Wydanie ma nieprawidłowy plik lub brak SHA-256. Instalacja zablokowana.")
		}
		return updateInfo{true, r.Tag, "Dostępna aktualizacja " + r.Tag + ".", r.Notes, a}, nil
	}
	return updateInfo{}, errors.New("Wydanie nie zawiera " + assetName)
}
func latest() (updateInfo, error) {
 if testMode(){return updateInfo{Message:"TEST: updater disabled"},nil}
	c := &http.Client{Timeout: 12 * time.Second}
	req, e := http.NewRequest("GET", "https://api.github.com/repos/"+repo+"/releases/latest", nil)
	if e != nil {
		return updateInfo{}, e
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Dota2Academy/"+version)
	resp, e := c.Do(req)
	if e != nil {
		return updateInfo{}, e
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return updateInfo{Message: "Nie opublikowano jeszcze wydania w " + repo + ". Program działa lokalnie; aktualizacje będą dostępne po publikacji."}, nil
	}
	if resp.StatusCode != 200 {
		return updateInfo{}, fmt.Errorf("GitHub HTTP %d", resp.StatusCode)
	}
	var r release
	if e = json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&r); e != nil {
		return updateInfo{}, e
	}
	return parseRelease(r)
}
func jsonReply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, code int, e error) {
	jsonReply(w, code, map[string]string{"message": e.Error()})
}
func verifyDownload(reader io.Reader, a asset, path string) error {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if e != nil {
		return e
	}
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(reader, maxAsset+1))
	ce := f.Close()
	if e != nil || ce != nil || n != a.Size || !strings.EqualFold("sha256:"+hex.EncodeToString(h.Sum(nil)), a.Digest) {
		os.Remove(path)
		return errors.New("Nieprawidłowy rozmiar lub SHA-256. Plik odrzucony.")
	}
	return nil
}
func download(a asset, path string) error {
	c := &http.Client{Timeout: 3 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 8 || req.URL.Scheme != "https" {
			return errors.New("Niebezpieczne przekierowanie")
		}
		h := req.URL.Hostname()
		if h != "github.com" && h != "release-assets.githubusercontent.com" && h != "objects.githubusercontent.com" && h != "github-releases.githubusercontent.com" {
			return errors.New("Nieoczekiwany serwer pliku")
		}
		return nil
	}}
	resp, e := c.Get(a.URL)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("Pobieranie HTTP %d", resp.StatusCode)
	}
	return verifyDownload(resp.Body, a, path)
}
func copySelf(src, dst string) error {
	in, e := os.Open(src)
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, in)
	ce := out.Close()
	if e != nil {
		return e
	}
	return ce
}
func installHandler(w http.ResponseWriter, r *http.Request, base string) {
 if testMode(){fail(w,403,errors.New("TEST: updater disabled"));return}
	if r.Method != "POST" || r.Header.Get("Origin") != base {
		fail(w, 403, errors.New("Niedozwolone żądanie"))
		return
	}
	updateMu.Lock()
	defer updateMu.Unlock()
	if updateStarted {
		fail(w, 409, errors.New("Aktualizacja już trwa"))
		return
	}
	var in struct {
		Version string `json:"version"`
	}
	if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); e != nil {
		fail(w, 400, e)
		return
	}
	info, e := latest()
	if e != nil {
		fail(w, 502, e)
		return
	}
	if !info.Available || info.Version != in.Version {
		fail(w, 409, errors.New("Wydanie zmieniło się. Sprawdź aktualizacje ponownie."))
		return
	}
	target, e := os.Executable()
	if e != nil {
		fail(w, 500, e)
		return
	}
	target, e = filepath.Abs(target)
	if e != nil {
		fail(w, 500, e)
		return
	}
	dir, e := os.MkdirTemp(filepath.Dir(target), ".dota-update-")
	if e != nil {
		fail(w, 500, errors.New("Nie można zapisać obok programu. Rozpakuj aplikację do własnego folderu."))
		return
	}
	staged := filepath.Join(dir, "new.exe")
	helper := filepath.Join(dir, "helper.exe")
	if e = download(info.Asset, staged); e == nil {
		e = copySelf(target, helper)
	}
	if e == nil {
		e = exec.Command(helper, "--apply-update", target, staged, info.Asset.Digest, strconv.Itoa(os.Getpid())).Start()
	}
	if e != nil {
		os.RemoveAll(dir)
		fail(w, 500, e)
		return
	}
	updateStarted = true
	jsonReply(w, 200, map[string]string{"message": "Plik zweryfikowany. Aktualizator uruchomiony."})
	go func() { time.Sleep(time.Second); os.Exit(0) }()
}
func hashFile(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, io.LimitReader(f, maxAsset+1))
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), e
}
// Retry transient Windows file locks, including locks on the downloaded file.
func retryRename(from, to string) error {
	var e error
	for i := 0; i < 80; i++ {
		if e = os.Rename(from, to); e == nil { return nil }
		time.Sleep(250 * time.Millisecond)
	}
	return e
}
func swapWithBackup(target, staged, digest string) (string, error) {
	if !digestRE.MatchString(digest) { return "", errors.New("Niepoprawna suma") }
	d, e := hashFile(staged)
	if e != nil || !strings.EqualFold(d, digest) { return "", errors.New("Niezgodna suma pliku aktualizacji") }
	backup := target + ".previous"
	if _, e = os.Stat(backup); e == nil {
		// Retain the previous backup when it is locked rather than aborting.
		if e = os.Remove(backup); e != nil {
			backup = fmt.Sprintf("%s.previous.%d", target, time.Now().UnixNano())
		}
	} else if !os.IsNotExist(e) {
		return "", fmt.Errorf("Sprawdzanie kopii zapasowej: %w", e)
	}
	if e = retryRename(target, backup); e != nil {
		return "", fmt.Errorf("Nie można zmienić nazwy starego EXE (zamknij inne instancje aplikacji): %w", e)
	}
	if e = retryRename(staged, target); e != nil {
		if restore := retryRename(backup, target); restore != nil {
			return "", fmt.Errorf("Podmiana EXE: %v; przywracanie z %s: %v", e, backup, restore)
		}
		return "", fmt.Errorf("Podmiana nowego EXE: %w", e)
	}
	return backup, nil
}
func swap(target, staged, digest string) error {
	_, e := swapWithBackup(target, staged, digest)
	return e
}
func updateError(target string, e error) {
	message := fmt.Sprintf("%s | updater %s | %v", time.Now().Format(time.RFC3339), version, e)
	_ = os.WriteFile(target+".update-error.txt", []byte(message), 0600)
	if dir, err := appConfigDir(); err == nil {
		dir = filepath.Join(dir, "Dota2Academy")
		if os.MkdirAll(dir, 0700) == nil {
			_ = os.WriteFile(filepath.Join(dir, "update-error.txt"), []byte(message), 0600)
		}
	}
}
func clearUpdateError(target string) {
	_ = os.Remove(target+".update-error.txt")
	if dir, err := appConfigDir(); err == nil { _ = os.Remove(filepath.Join(dir,"Dota2Academy","update-error.txt")) }
}
func updateStatus(w http.ResponseWriter, r *http.Request) {
 if testMode(){if r.Method!="GET"{w.WriteHeader(405);return};jsonReply(w,200,map[string]string{"version":version,"error":"","mode":"test"});return}
	if r.Method != "GET" { w.WriteHeader(405); return }
	target, e := os.Executable()
	if e != nil { fail(w,500,e); return }
	b, _ := os.ReadFile(target+".update-error.txt")
	if len(b)==0 {
		if dir, err := appConfigDir(); err==nil { b,_=os.ReadFile(filepath.Join(dir,"Dota2Academy","update-error.txt")) }
	}
	if len(b)>4096 { b=b[:4096] }
	jsonReply(w,200,map[string]string{"version":version,"error":string(b)})
}
func applyUpdate(target, staged, digest string, parentPID int) {
 if testMode(){return}
	// Never terminate a process that could be using the app. Wait for the
	// original instance to exit, then use bounded retries for other locks.
	if parentPID > 0 {
		if e := waitForUpdateParent(parentPID); e != nil {
			updateError(target, fmt.Errorf("Oczekiwanie na zakończenie starej wersji: %w", e))
			return
		}
	} else { time.Sleep(2*time.Second) }
	backup, e := swapWithBackup(target, staged, digest)
	if e != nil {
		updateError(target, e)
		if _, err := os.Stat(target); err == nil { _ = exec.Command(target).Start() }
		return
	}
	clearUpdateError(target)
	if e = exec.Command(target).Start(); e != nil {
		failed := target + fmt.Sprintf(".failed.%d", time.Now().UnixNano())
		moveErr := retryRename(target, failed)
		if moveErr == nil {
			moveErr = retryRename(backup, target)
		}
		if moveErr != nil { updateError(target,fmt.Errorf("Uruchomienie: %v; przywracanie: %v",e,moveErr)); return }
		updateError(target, fmt.Errorf("Nie można uruchomić nowej wersji: %w",e))
		_ = exec.Command(target).Start()
	}
}
