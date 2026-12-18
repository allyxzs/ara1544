package main

import ("encoding/json";"fmt";"net/http";"os";"strconv")
func printResult(r Result,lang string){
	b,_:=json.MarshalIndent(r,"","  "); fmt.Println(string(b))
	for _,c:=range r.Notes{fmt.Println("- "+noteText(c,lang))}
}
func main(){
	args:=os.Args[1:]; cmd:="demo"; if len(args)>0{cmd=args[0]}
	lang:="en"; port:=cfg.Port; var file string
	for i,x:=range args{
		if x=="--lang"&&i+1<len(args){lang=args[i+1]}
		if x=="--port"&&i+1<len(args){port,_=strconv.Atoi(args[i+1])}
	}
	if lang!="pt"&&lang!="es"{lang="en"}
	switch cmd{
	case "--version","version": fmt.Printf("ara%d 1.0.0\n",cfg.N)
	case "demo":
		b,_:=json.MarshalIndent(cfg.Demo,"","  "); fmt.Println(string(b))
		r,_:=analyze(cfg.Demo); printResult(r,lang)
	case cfg.Cmd,"analyze":
		for _,x:=range args[1:]{ if len(x)>0&&x[0]!='-'&&x!=lang{file=x} }
		if file==""{fmt.Fprintf(os.Stderr,"usage: ara%d %s <file.json>\n",cfg.N,cfg.Cmd);os.Exit(2)}
		data,err:=os.ReadFile(file); if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
		var in Input; if err:=json.Unmarshal(data,&in);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
		r,err:=analyze(in); if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
		printResult(r,lang)
	case "grafico":
		out:="assets/grafico.svg"; if len(args)>1{out=args[1]}
		if err:=os.WriteFile(out,[]byte(grafico()),0644);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
		fmt.Println(out)
	case "serve":
		fmt.Printf("ARA %d %s at http://127.0.0.1:%d/\n",cfg.N,cfg.Name,port)
		if err:=http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d",port),handler());err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
	default:
		fmt.Fprintf(os.Stderr,"commands: demo | %s <file.json> | grafico [path] | serve [--port N] | --version\n",cfg.Cmd);os.Exit(2)
	}
}
