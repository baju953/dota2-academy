package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/http"
	"io"
	"fmt"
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

func TestValveWebsiteShapes(t *testing.T) {
	for _,x:=range []struct{kind,id,body string}{
		{"herolist","",`{"result":{"data":{"heroes":[{"id":1,"name":"npc_dota_hero_antimage","primary_attr":1}]}}}`},
		{"itemlist","",`{"result":{"data":{"itemabilities":[{"id":1,"name":"item_blink"}]}}}`},
		{"herodata","1",`{"result":{"data":{"heroes":[{"id":1,"name":"npc_dota_hero_antimage","abilities":[]}]}}}`},
		{"itemdata","1",`{"result":{"data":{"items":[{"id":1,"name":"item_blink","item_cost":2250}]},"status":1}}`},
	} {
		if _,e:=validateValve([]byte(x.body),x.kind,x.id);e!=nil{t.Errorf("%s: %v",x.kind,e)}
	}
	if _,e:=validateValve([]byte(`{"result":{"status":0,"data":{"heroes":[{"id":1,"name":"hero"}]}}}`),"herolist","");e==nil{t.Fatal("explicit failure accepted")}
}
type valveTestTransport func(*http.Request)(*http.Response,error)
func (f valveTestTransport) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestValveHandlerLocaleFallback(t *testing.T){
	t.Setenv("XDG_CONFIG_HOME",t.TempDir());t.Setenv("APPDATA",os.Getenv("XDG_CONFIG_HOME"))
	old:=valveHTTP;defer func(){valveHTTP=old}()
	calls:=0
	valveHTTP=&http.Client{Transport:valveTestTransport(func(r *http.Request)(*http.Response,error){
		calls++
		if r.URL.Query().Get("language")=="polish" {return &http.Response{StatusCode:503,Body:io.NopCloser(strings.NewReader(""))},nil}
		return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(`{"result":{"data":{"heroes":[{"id":1,"name":"npc_dota_hero_antimage"}]}}}`))},nil
	})}
	for i:=0;i<2;i++{
		w:=httptest.NewRecorder()
		valveHandler(w,httptest.NewRequest("GET","/api/valve?kind=herolist&lang=pl",nil))
		var c valveCache
		if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&c)!=nil||c.Language!="en"||c.Stale{t.Fatal(w.Code,w.Body.String())}
	}
	if calls!=2 {t.Fatal("cache did not prevent duplicate requests",calls)}
}
func TestValveLive(t *testing.T){
	if os.Getenv("DOTA_TEST_VALVE_LIVE")!="1" {t.Skip("live feed probe opt-in")}
	for _,x:=range [][3]string{{"herolist","en",""},{"itemlist","en",""},{"herodata","en","1"},{"itemdata","en","1"},{"herolist","pl",""}}{
		t.Run(fmt.Sprint(x),func(t *testing.T){
			u,_,e:=valvePath(x[0],x[1],x[2]);if e!=nil{t.Fatal(e)}
			d,e:=fetchValve(context.Background(),u,x[0],x[2]);if e!=nil{t.Fatal(e)}
			var rows []json.RawMessage
			if e=json.Unmarshal(d,&rows);e!=nil||len(rows)==0{t.Fatal("empty result",e)}
			t.Logf("%s/%s: %d rows",x[0],x[1],len(rows))
		})
	}
}
