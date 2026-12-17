package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLanguage(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	base := "http://127.0.0.1:12345"
	post := func(origin, value string) int {
		r := httptest.NewRequest("POST", base+"/api/language", strings.NewReader(`{"language":"`+value+`"}`))
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		languageHandler(w, r, base)
		return w.Code
	}
	if post("https://other.invalid", "ru") != 403 {
		t.Fatal("wrong origin accepted")
	}
	if post(base, "xx") != 400 {
		t.Fatal("invalid language accepted")
	}
	if post(base, "ru") != 200 {
		t.Fatal("failed to save")
	}
	w := httptest.NewRecorder()
	languageHandler(w, httptest.NewRequest("GET", base+"/api/language", nil), base)
	if !strings.Contains(w.Body.String(), `"ru"`) {
		t.Fatal(w.Body.String())
	}
}
