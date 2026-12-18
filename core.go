package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

type Item struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	Status   string `json:"status"`
	Weight   float64 `json:"weight"`
	Days     int    `json:"days"`
	Evidence bool   `json:"evidence"`
	Severity int    `json:"severity"`
}
type Input struct {
	Age   int    `json:"age"`
	Flag  bool   `json:"flag"`
	Items []Item `json:"items"`
}
type Priority struct {
	Title string `json:"title"`; Category string `json:"category"`; Status string `json:"status"`
	Days int `json:"days"`; Severity int `json:"severity"`
}
type CategoryScore struct { Category string `json:"category"`; Score int `json:"score"` }
type Counts struct { Total int `json:"total"`; Done int `json:"done"`; Urgent int `json:"urgent"`; Pending int `json:"pending"`; Progress int `json:"progress"` }
type Result struct {
	Agente string `json:"agente"`; Score int `json:"score"`; Level string `json:"level"`
	Counts Counts `json:"counts"`; EvidencePct int `json:"evidence_pct"`
	Priorities []Priority `json:"priorities"`; Categories []CategoryScore `json:"categories"`
	Notes []string `json:"notes"`; ReferenceDate string `json:"reference_date"`
}
type config struct {
	N int `json:"n"`; Name string `json:"name"`; Port int `json:"port"`; Palette string `json:"palette"`
	Cmd string `json:"cmd"`; Demo Input `json:"demo"`; Notes map[string]map[string]string `json:"notes"`
}
const configJSON = `{"n": 1544, "name": "Bullying Response Log", "port": 15440, "palette": "#818cf8", "cmd": "log", "demo": {"age": 0, "flag": false, "items": [{"title": "Name-calling in corridor", "category": "verbal", "status": "pending", "weight": 2, "days": 9, "evidence": true, "severity": 3}, {"title": "Exclusion from group chat", "category": "online", "status": "progress", "weight": 2, "days": 6, "evidence": true, "severity": 3}, {"title": "Name-calling repeated at lunch", "category": "verbal", "status": "urgent", "weight": 3, "days": 1, "evidence": true, "severity": 4}, {"title": "Belongings hidden", "category": "physical", "status": "pending", "weight": 3, "days": 4, "evidence": false, "severity": 4}, {"title": "Teacher informed in writing", "category": "response", "status": "done", "weight": 3, "days": 0, "evidence": true, "severity": 2}, {"title": "Family-school meeting scheduled", "category": "response", "status": "progress", "weight": 2, "days": 2, "evidence": false, "severity": 2}]}, "notes": {"disclaimer": {"en": "Educational organizer only — not legal advice and not a substitute for a lawyer, public defender, school, union or official body.", "pt": "Organizador educacional apenas — não é aconselhamento jurídico nem substitui advogado, defensoria, escola, sindicato ou órgão oficial.", "es": "Organizador educativo solamente — no es asesoría jurídica ni sustituye a un abogado, defensoría, escuela, sindicato u organismo oficial."}, "age80": {"en": "Age 80+: special priority attention generally applies — confirm locally.", "pt": "80 anos ou mais: em geral há prioridade especial de atendimento — confirme localmente.", "es": "80 años o más: en general hay prioridad especial de atención — confirme localmente."}, "transport65": {"en": "Age 65+: free urban public transport is a common right — check the local card rules.", "pt": "65 anos ou mais: transporte público urbano gratuito é direito comum — confira as regras locais do cartão.", "es": "65 años o más: el transporte público urbano gratuito es un derecho común — revise las reglas locales de la tarjeta."}, "child": {"en": "Age bracket: child (under 12 in the Brazilian ECA framing).", "pt": "Faixa etária: criança (menos de 12 anos no enquadramento do ECA).", "es": "Franja etaria: niño/a (menos de 12 años en el marco del ECA brasileño)."}, "adolescent": {"en": "Age bracket: adolescent (12–17 in the Brazilian ECA framing).", "pt": "Faixa etária: adolescente (12–17 anos no enquadramento do ECA).", "es": "Franja etaria: adolescente (12–17 años en el marco del ECA brasileño)."}, "adult_out": {"en": "Age 18+: outside child/adolescent scope — use adult rights channels.", "pt": "18 anos ou mais: fora do escopo criança/adolescente — use canais de direitos de adultos.", "es": "18 años o más: fuera del alcance niñez/adolescencia — use canales de derechos de adultos."}, "waiting_long": {"en": "A request has waited over 15 days: ask for a written protocol number and deadline.", "pt": "Um pedido espera há mais de 15 dias: peça número de protocolo e prazo por escrito.", "es": "Una solicitud espera hace más de 15 días: pida número de protocolo y plazo por escrito."}, "pattern_repeat": {"en": "Repeated category: treat as a pattern, not isolated incidents, when reporting.", "pt": "Categoria repetida: trate como padrão, não incidentes isolados, ao relatar.", "es": "Categoría repetida: trátela como patrón, no incidentes aislados, al informar."}, "severity_high": {"en": "High-severity item present: prioritize safety and a trusted adult/professional today.", "pt": "Item de alta gravidade presente: priorize segurança e um adulto/profissional de confiança hoje.", "es": "Elemento de alta gravedad presente: priorice la seguridad y un adulto/profesional de confianza hoy."}, "retaliation": {"en": "Retaliation risk flagged: keep copies outside work systems and seek union/legal support before reporting.", "pt": "Risco de retaliação sinalizado: guarde cópias fora dos sistemas do trabalho e busque apoio sindical/jurídico antes de denunciar.", "es": "Riesgo de represalias señalado: guarde copias fuera de los sistemas laborales y busque apoyo sindical/jurídico antes de denunciar."}, "evidence_low": {"en": "Evidence coverage is low: save dates, messages and witness names privately.", "pt": "Cobertura de evidências baixa: guarde datas, mensagens e nomes de testemunhas em privado.", "es": "Cobertura de evidencia baja: guarde fechas, mensajes y nombres de testigos en privado."}, "evidence_good": {"en": "Evidence coverage is good: keep originals unchanged and backed up.", "pt": "Cobertura de evidências boa: mantenha originais inalterados e com backup.", "es": "Cobertura de evidencia buena: mantenga los originales sin cambios y con respaldo."}}}`
var cfg config
func init(){ if err:=json.Unmarshal([]byte(configJSON),&cfg); err!=nil { panic(err) } }
var points=map[string]float64{"done":100,"progress":60,"pending":25,"urgent":0,"missing":0}
func analyze(in Input)(Result,error){
	if len(in.Items)==0 { return Result{},fmt.Errorf("items must be a non-empty array") }
	if in.Age<0||in.Age>120 { return Result{},fmt.Errorf("age must be 0-120") }
	if (cfg.N==1541||cfg.N==1542)&&in.Age<1 { return Result{},fmt.Errorf("age is required (1-120)") }
	var tw,weighted float64; counts:=Counts{Total:len(in.Items)}; evidence:=0
	catSum:=map[string]float64{}; catW:=map[string]float64{}
	for i,it:=range in.Items{
		if it.Title=="" { return Result{},fmt.Errorf("items[%d].title is required",i) }
		p,ok:=points[it.Status]; if !ok { return Result{},fmt.Errorf("items[%d].status invalid: %s",i,it.Status) }
		if it.Weight==0 { it.Weight=1; in.Items[i].Weight=1 }
		if it.Weight<0||it.Weight>10 { return Result{},fmt.Errorf("items[%d].weight must be 1-10",i) }
		if it.Days<0||it.Days>3650 { return Result{},fmt.Errorf("items[%d].days out of range",i) }
		if it.Severity==0 { it.Severity=1; in.Items[i].Severity=1 }
		if it.Severity<1||it.Severity>5 { return Result{},fmt.Errorf("items[%d].severity must be 1-5",i) }
		if it.Category=="" { it.Category="general"; in.Items[i].Category="general" }
		tw+=it.Weight; weighted+=p*it.Weight
		catSum[it.Category]+=p*it.Weight; catW[it.Category]+=it.Weight
		if it.Evidence { evidence++ }
		switch it.Status{case "done":counts.Done++;case "urgent","missing":counts.Urgent++;case "pending":counts.Pending++;case "progress":counts.Progress++}
	}
	score:=int(math.Round(weighted/tw))
	level:="urgent"; if score>=80{level="strong"}else if score>=55{level="progressing"}else if score>=30{level="attention"}
	evidencePct:=int(math.Round(100*float64(evidence)/float64(len(in.Items))))
	var pri []Item
	for _,it:=range in.Items{ if it.Status=="urgent"||it.Status=="missing"||it.Status=="pending"{pri=append(pri,it)} }
	rank:=func(s string)int{ if s=="pending"{return 1}; return 0 }
	sort.Slice(pri,func(i,j int)bool{
		if rank(pri[i].Status)!=rank(pri[j].Status){return rank(pri[i].Status)<rank(pri[j].Status)}
		if pri[i].Weight!=pri[j].Weight{return pri[i].Weight>pri[j].Weight}
		if pri[i].Days!=pri[j].Days{return pri[i].Days>pri[j].Days}
		return pri[i].Title<pri[j].Title})
	if len(pri)>5{pri=pri[:5]}
	priorities:=[]Priority{}
	for _,it:=range pri{priorities=append(priorities,Priority{it.Title,it.Category,it.Status,it.Days,it.Severity})}
	names:=[]string{}; for c:=range catSum{names=append(names,c)}; sort.Strings(names)
	categories:=[]CategoryScore{}
	for _,c:=range names{categories=append(categories,CategoryScore{c,int(math.Round(catSum[c]/catW[c]))})}
	notes:=[]string{"disclaimer"}
	if cfg.N==1541{ if in.Age>=80{notes=append(notes,"age80")}; if in.Age>=65{notes=append(notes,"transport65")} }
	if cfg.N==1542{ if in.Age<12{notes=append(notes,"child")}else if in.Age<18{notes=append(notes,"adolescent")}else{notes=append(notes,"adult_out")} }
	waiting:=false; severe:=false; seen:=map[string]int{}; repeat:=false
	for _,it:=range in.Items{
		if it.Days>15&&it.Status!="done"{waiting=true}
		if it.Severity>=5&&it.Status=="urgent"{severe=true}
		if it.Status!="done"{seen[it.Category]++; if seen[it.Category]>=2{repeat=true}}
	}
	if waiting{notes=append(notes,"waiting_long")}
	if repeat{notes=append(notes,"pattern_repeat")}
	if severe{notes=append(notes,"severity_high")}
	if in.Flag{notes=append(notes,"retaliation")}
	if evidencePct<50{notes=append(notes,"evidence_low")}else{notes=append(notes,"evidence_good")}
	return Result{fmt.Sprintf("ara%d",cfg.N),score,level,counts,evidencePct,priorities,categories,notes,"2026-12-18"},nil
}
func noteText(code,lang string)string{ if m,ok:=cfg.Notes[code];ok{ if s,ok:=m[lang];ok{return s} }; return code }
