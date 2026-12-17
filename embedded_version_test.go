package main
import ("testing";"strings")
func TestEmbeddedRelease(t *testing.T){
	b,e:=files.ReadFile("index.html");if e!=nil {t.Fatal(e)}
	s:=string(b)
	if !strings.Contains(s,"id=\"actualVersion\">"+version+"<"){t.Fatal("UI version differs from backend")}
	for _,id:=range []string{"heroesGuide","neutralGuide","mapGuide","counterGuide","coachGuide"}{
		if !strings.Contains(s,"data-tab=\""+id+"\"")||!strings.Contains(s,"<section id=\""+id+"\""){t.Fatal("missing tab",id)}
	}
	if _,e=files.ReadFile("knowledge.js");e!=nil {t.Fatal(e)}
}
