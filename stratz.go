package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const stratzEndpoint = "https://api.stratz.com/graphql"
const statsTTL = 30 * time.Minute

type cachedStats struct {
	Data    json.RawMessage `json:"data"`
	Fetched time.Time       `json:"fetched"`
}
type statsClient struct {
	mu         sync.Mutex
	token      string
	path       string
	cache      map[string]cachedStats
	client     *http.Client
	endpoint   string
	retryAfter time.Time
}

func newStatsClient() *statsClient {
	s := &statsClient{cache: map[string]cachedStats{}, endpoint: stratzEndpoint, client: &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	if d, e := appConfigDir(); e == nil {
		s.path = filepath.Join(d, "Dota2Academy", "stratz-token")
		if b, e := os.ReadFile(s.path); e == nil {
			s.token = strings.TrimSpace(string(b))
		}
	}
	if t := strings.TrimSpace(os.Getenv("STRATZ_TOKEN")); !testMode() && t != "" {
		s.token = t
	}
	return s
}
func (s *statsClient) query(q string, vars map[string]any, force bool) (cachedStats, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token == "" {
		return cachedStats{}, errors.New("Najpierw zapisz token STRATZ w ustawieniach danych.")
	}
	body, _ := json.Marshal(map[string]any{"query": q, "variables": vars})
	key := string(body)
	if v, ok := s.cache[key]; ok && !force && time.Since(v.Fetched) < statsTTL {
		return v, nil
	}
	if time.Now().Before(s.retryAfter) {
		return cachedStats{}, errors.New("Limit STRATZ. Spróbuj ponownie za minutę.")
	}
	req, e := http.NewRequest("POST", s.endpoint, bytes.NewReader(body))
	if e != nil {
		return cachedStats{}, e
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "STRATZ_API")
	res, e := s.client.Do(req)
	if e != nil {
		return cachedStats{}, errors.New("Brak połączenia z API STRATZ.")
	}
	defer res.Body.Close()
	if res.StatusCode == 429 {
		s.retryAfter = time.Now().Add(time.Minute)
		return cachedStats{}, errors.New("STRATZ HTTP 429: limit zapytań.")
	}
	if res.StatusCode != 200 {
		return cachedStats{}, fmt.Errorf("STRATZ HTTP %d: sprawdź token, dostęp i połączenie.", res.StatusCode)
	}
	var out struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if e = json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(&out); e != nil {
		return cachedStats{}, errors.New("Nieprawidłowa odpowiedź STRATZ.")
	}
	if len(out.Errors) > 0 {
		message := strings.ReplaceAll(out.Errors[0].Message, s.token, "[ukryto]")
		message = strings.Join(strings.Fields(message), " ")
		if len(message) > 320 { message = message[:320] }
		return cachedStats{}, fmt.Errorf("STRATZ GraphQL: %s", message)
	}
	if len(out.Data) == 0 || string(out.Data) == "null" {
		return cachedStats{}, errors.New("STRATZ zwrócił pustą odpowiedź GraphQL.")
	}
	v := cachedStats{out.Data, time.Now().UTC()}
	if len(s.cache) > 500 {
		s.cache = map[string]cachedStats{}
	}
	s.cache[key] = v
	return v, nil
}
func (s *statsClient) tokenHandler(w http.ResponseWriter, r *http.Request, base string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Method == "GET" {
		jsonReply(w, 200, map[string]bool{"configured": s.token != ""})
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != base {
		w.WriteHeader(403)
		return
	}
	var in struct {
		Token string `json:"token"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&in) != nil {
		w.WriteHeader(400)
		return
	}
	t := strings.TrimSpace(in.Token)
	if len(t) > 4096 || strings.ContainsAny(t, "\r\n\t ") {
		fail(w, 400, errors.New("Nieprawidłowy format tokenu"))
		return
	}
	if s.path == "" {
		fail(w, 500, errors.New("Brak lokalnego folderu ustawień"))
		return
	}
	if t == "" {
		if e := os.Remove(s.path); e != nil && !os.IsNotExist(e) {
			fail(w, 500, errors.New("Nie udało się usunąć tokenu"))
			return
		}
	} else {
		if e := os.MkdirAll(filepath.Dir(s.path), 0700); e != nil {
			fail(w, 500, e)
			return
		}
		if e := os.WriteFile(s.path, []byte(t), 0600); e != nil {
			fail(w, 500, e)
			return
		}
	}
	s.token = t
	s.cache = map[string]cachedStats{}
	s.retryAfter = time.Time{}
	jsonReply(w, 200, map[string]bool{"configured": t != ""})
}
func statsOperation(kind string, pos, hero int) (string, map[string]any, error) {
	vars := map[string]any{}
	position := ""
	if pos >= 1 && pos <= 5 {
		position = fmt.Sprintf("positionIds:[POSITION_%d],", pos)
	} else if pos != 0 {
		return "", nil, errors.New("Nieprawidłowa pozycja")
	}
	switch kind {
	case "heroes":
		return `query { constants { heroes { id displayName name } } }`, vars, nil
	case "itemnames":
		return `query { constants { items { id name } } }`, vars, nil
	case "meta":
		return `query { heroStats { winWeek(` + position + `take:200) { week heroId matchCount winCount } } }`, vars, nil
	case "matchup", "matchup_ranked":
		if hero < 1 || hero > 32767 {
			break
		}
		vars["h"] = hero
		brackets := ""
		if kind == "matchup_ranked" { brackets = "bracketBasicIds:[HERALD_GUARDIAN,CRUSADER_ARCHON,LEGEND_ANCIENT,DIVINE_IMMORTAL]," }
		return `query($h:Short){ heroStats { matchUp(heroId:$h,` + brackets + `take:200) { heroId vs { heroId1 heroId2 week matchCount winCount } with { heroId1 heroId2 week matchCount winCount } } } }`, vars, nil
	case "items":
		if hero < 1 || hero > 32767 {
			break
		}
		vars["h"] = hero
		return `query($h:Short!){ heroStats { itemFullPurchase(heroId:$h,` + position + `minTime:1) { week itemId matchCount winCount } } }`, vars, nil
	}
	return "", nil, errors.New("Nieprawidłowa operacja")
}
func (s *statsClient) handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	a := r.URL.Query()
	pos, e := strconv.Atoi(a.Get("pos"))
	if e != nil {
		pos = 0
	}
	hero, _ := strconv.Atoi(a.Get("hero"))
	q, v, e := statsOperation(a.Get("kind"), pos, hero)
	if e == nil && a.Get("week") != "" {
		week, parseErr := strconv.ParseInt(a.Get("week"), 10, 64)
		if (a.Get("kind") != "matchup" && a.Get("kind") != "matchup_ranked") || parseErr != nil || week < 0 || week > 9007199254740991 {
			e = errors.New("Nieprawidłowy tydzień statystyk")
		} else {
			q = strings.Replace(q, "matchUp(heroId:$h,", "matchUp(heroId:$h,week:"+strconv.FormatInt(week,10)+",", 1)
		}
	}
	if e != nil {
		fail(w, 400, e)
		return
	}
	out, e := s.query(q, v, a.Get("force") == "1")
	if e != nil {
		fail(w, 502, e)
		return
	}
	jsonReply(w, 200, out)
}
