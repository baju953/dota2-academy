package main
import (
	"embed"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"
)
//go:embed valve_bundle/*
var valveBundle embed.FS
var iconKeyRE=regexp.MustCompile("^[a-z0-9_]{1,100}$")
func bundledValve(kind,lang,id string)(valveCache,bool){
	if kind!="itemlist"&&kind!="itemdata" {return valveCache{},false}
	for _,l:=range []string{lang,"en"}{
		_,key,e:=valvePath(kind,l,id);if e!=nil{continue}
		b,e:=valveBundle.ReadFile("valve_bundle/"+key);if e!=nil{continue}
		var c valveCache
		if json.Unmarshal(b,&c)==nil&&len(c.Data)>2&&json.Valid(c.Data)&&!c.Fetched.IsZero(){
			c.Source="bundle";c.Language=l;c.Stale=time.Since(c.Fetched)>=valveTTL
			return c,true
		}
	}
	return valveCache{},false
}
func bundledItemIcon(w http.ResponseWriter,r *http.Request){
	if r.Method!="GET"{w.WriteHeader(405);return}
	path:=strings.TrimPrefix(r.URL.Path,"/item-icons/")
	key:=strings.TrimSuffix(path,".png")
	if path!=key+".png"||!iconKeyRE.MatchString(key){http.NotFound(w,r);return}
	b,e:=valveBundle.ReadFile("valve_bundle/icon-"+key+".png")
	if e!=nil{http.NotFound(w,r);return}
	w.Header().Set("Content-Type","image/png");w.Header().Set("Cache-Control","public, max-age=86400");w.Write(b)
}
