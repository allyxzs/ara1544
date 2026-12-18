package main

import ("net/http";"net/http/httptest";"os";"strings";"testing")
func TestDemoScore(t *testing.T){r,err:=analyze(cfg.Demo);if err!=nil{t.Fatal(err)}
	if r.Score!=44||r.Counts.Total!=6{t.Fatalf("score=%d total=%d",r.Score,r.Counts.Total)}}
func TestAllDone(t *testing.T){r,_:=analyze(Input{Items:[]Item{{Title:"x",Category:"a",Status:"done",Weight:1}}})
	if r.Score!=100||r.Level!="strong"{t.Fatalf("%+v",r)}}
func TestValidation(t *testing.T){
	if _,err:=analyze(Input{});err==nil{t.Fatal("empty")}
	if _,err:=analyze(Input{Items:[]Item{{Title:"x",Status:"nope"}}});err==nil{t.Fatal("status")}}
func TestPrioritiesDisclaimerPattern(t *testing.T){r,_:=analyze(cfg.Demo)
	if r.Priorities[0].Status!="urgent"{t.Fatal(r.Priorities)}
	joined:=strings.Join(r.Notes,",")
	if !strings.Contains(joined,"disclaimer")||!strings.Contains(joined,"pattern_repeat"){t.Fatal(joined)}}
func TestGraficoDeterministic(t *testing.T){if grafico()!=grafico()||!strings.Contains(grafico(),cfg.Palette){t.Fatal("grafico")}}
func TestI18nPageAndReadmes(t *testing.T){
	for _,s:=range []string{`data-lang="en"`,`data-lang="pt"`,`data-lang="es"`,"localStorage"}{if !strings.Contains(pagina,s){t.Fatal(s)}}
	for _,k:=range []string{"title","subtitle","slogan","run","demo","score","level","priorities","notes","input","result","health","items","urgent","done","evidence","disclaimer","lang","strong","progressing","attention","urgent_level","waiting","category","note_disclaimer","note_age80","note_transport65","note_child","note_adolescent","note_adult_out","note_waiting_long","note_pattern_repeat","note_severity_high","note_retaliation","note_evidence_low","note_evidence_good"}{if strings.Count(pagina,`"`+k+`":`)<3{t.Fatalf("key %s not in 3 dictionaries",k)}}
	for _,f:=range []string{"README.md","README.pt-BR.md","README.es.md"}{b,err:=os.ReadFile(f);if err!=nil{t.Fatal(err)}
		for _,l:=range []string{"README.md","README.pt-BR.md","README.es.md","demo.gif"}{if !strings.Contains(string(b),l){t.Fatalf("%s missing %s",f,l)}}}}
func TestHealthDemoEndpoints(t *testing.T){
	for _,p:=range []string{"/api/health","/api/demo"}{rec:=httptest.NewRecorder()
		handler().ServeHTTP(rec,httptest.NewRequest("GET",p,nil))
		if rec.Code!=http.StatusOK{t.Fatalf("%s %d",p,rec.Code)}}}
