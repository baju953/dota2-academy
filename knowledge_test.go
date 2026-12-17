package main

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestValveFeedPath(t *testing.T) {
	u, _, e := valvePath("herodata", "ru", "1")
	if e != nil || u != "https://www.dota2.com/datafeed/herodata?hero_id=1&language=russian" {
		t.Fatal(u, e)
	}
	for _, a := range [][3]string{{"http", "en", ""}, {"itemdata", "en", "../1"}, {"herolist", "x", ""}, {"itemlist", "en", "2"}} {
		if _, _, e = valvePath(a[0], a[1], a[2]); e == nil {
			t.Fatal(a)
		}
	}
}
func TestValveValidate(t *testing.T) {
	b := []byte(`{"result":{"status":1,"data":{"heroes":[{"id":1,"name":"npc_dota_hero_antimage"}]}}}`)
	if _, e := validateValve(b, "herodata", "1"); e != nil {
		t.Fatal(e)
	}
	if _, e := validateValve(b, "herodata", "2"); e == nil {
		t.Fatal("wrong ID accepted")
	}
	if _, e := validateValve([]byte(`{"result":{"status":0}}`), "herolist", ""); e == nil {
		t.Fatal("bad status accepted")
	}
}
func TestFavoriteStorage(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", os.Getenv("XDG_CONFIG_HOME"))
	p := httptest.NewRequest("POST", "http://local/api/favorites", strings.NewReader(`["Sniper","Viper","Sniper"]`))
	p.Header.Set("Origin", "http://local")
	w := httptest.NewRecorder()
	favoritesHandler(w, p, "http://local")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `["Sniper","Viper"]`) {
		t.Fatal(w.Code, w.Body.String())
	}
	g := httptest.NewRecorder()
	favoritesHandler(g, httptest.NewRequest("GET", "http://local/api/favorites", nil), "http://local")
	if !strings.Contains(g.Body.String(), "Sniper") {
		t.Fatal(g.Body.String())
	}
	p = httptest.NewRequest("POST", "http://local/api/favorites", strings.NewReader(`[]`))
	w = httptest.NewRecorder()
	favoritesHandler(w, p, "http://local")
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
