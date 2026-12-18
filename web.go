package main

import ("encoding/json";"fmt";"net/http")
func handler()http.Handler{
	mux:=http.NewServeMux()
	mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){
		if r.URL.Path!="/"{http.NotFound(w,r);return}
		w.Header().Set("Content-Type","text/html; charset=utf-8"); fmt.Fprint(w,pagina)})
	mux.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Content-Type","application/json")
		json.NewEncoder(w).Encode(map[string]any{"ok":true,"agente":fmt.Sprintf("ara%d",cfg.N),"porta":cfg.Port})})
	mux.HandleFunc("/api/demo",func(w http.ResponseWriter,r *http.Request){
		res,_:=analyze(cfg.Demo); w.Header().Set("Content-Type","application/json")
		json.NewEncoder(w).Encode(map[string]any{"input":cfg.Demo,"result":res})})
	post:=func(w http.ResponseWriter,r *http.Request){
		if r.Method!="POST"{http.Error(w,"method",405);return}
		var in Input
		if err:=json.NewDecoder(r.Body).Decode(&in);err!=nil{w.WriteHeader(400);json.NewEncoder(w).Encode(map[string]string{"error":err.Error()});return}
		res,err:=analyze(in)
		w.Header().Set("Content-Type","application/json")
		if err!=nil{w.WriteHeader(400);json.NewEncoder(w).Encode(map[string]string{"error":err.Error()});return}
		json.NewEncoder(w).Encode(res)}
	mux.HandleFunc("/api/"+cfg.Cmd,post); mux.HandleFunc("/api/analyze",post)
	return mux
}
