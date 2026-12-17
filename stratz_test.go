package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type fakeTransport func(*http.Request) (*http.Response, error)

func (f fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestStatsClientCache(t *testing.T) {
	count := 0
	s := &statsClient{token: "test-only", endpoint: stratzEndpoint, cache: map[string]cachedStats{}, client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		count++
		if r.Header.Get("Authorization") != "Bearer test-only" || r.Header.Get("User-Agent") != "STRATZ_API" || r.URL.Host != "api.stratz.com" {
			t.Fatal("wrong request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"data":{"heroStats":{"winWeek":[]}}}`))}, nil
	})}}
	q, v, e := statsOperation("meta", 2, 0)
	if e != nil || !strings.Contains(q, "POSITION_2") {
		t.Fatal(q, e)
	}
	for i := 0; i < 2; i++ {
		if _, e = s.query(q, v, false); e != nil {
			t.Fatal(e)
		}
	}
	if count != 1 {
		t.Fatal(count)
	}
	s.query(q, v, true)
	if count != 2 {
		t.Fatal(count)
	}
	s.token = ""
	if _, e = s.query(q, v, false); e == nil {
		t.Fatal("missing token accepted")
	}
}
func TestStatsErrors(t *testing.T) {
	for _, status := range []int{200, 401, 429} {
		s := &statsClient{token: "test", endpoint: stratzEndpoint, cache: map[string]cachedStats{}, client: &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(`{"errors":[{"message":"invalid query"}]}`))}, nil
		})}}
		if _, e := s.query("query", nil, false); e == nil {
			t.Fatal("bad data accepted")
		}
		if status == 429 && !s.retryAfter.After(time.Now()) {
			t.Fatal("no backoff")
		}
		if len(s.cache) != 0 {
			t.Fatal("cached failure")
		}
	}
	if _, _, e := statsOperation("anything", 0, 0); e == nil {
		t.Fatal("arbitrary query accepted")
	}
}

func TestRankedMatchupQuery(t *testing.T) {
	q, v, e := statsOperation("matchup_ranked", 0, 1)
	if e != nil || v["h"] != 1 || !strings.Contains(q, "bracketBasicIds:[HERALD_GUARDIAN,CRUSADER_ARCHON,LEGEND_ANCIENT,DIVINE_IMMORTAL]") { t.Fatal(q,v,e) }
}
