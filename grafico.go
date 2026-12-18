package main

import ("fmt";"strings")
func grafico()string{
	r,_:=analyze(cfg.Demo); var b strings.Builder
	h:=110+len(r.Categories)*56
	fmt.Fprintf(&b,"<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 720 %d\" width=\"720\" height=\"%d\"><rect width=\"720\" height=\"%d\" rx=\"18\" fill=\"#0b0f17\"/>",h,h,h)
	fmt.Fprintf(&b,"<text x=\"30\" y=\"42\" fill=\"%s\" font-family=\"sans-serif\" font-size=\"23\" font-weight=\"bold\">ARA %d · category scores · demo %d/100</text>\n",cfg.Palette,cfg.N,r.Score)
	for i,c:=range r.Categories{
		y:=70+i*56; wdt:=int(float64(c.Score)*4.2+0.5)
		fmt.Fprintf(&b,"<text x=\"30\" y=\"%d\" fill=\"#e2e8f0\" font-family=\"sans-serif\" font-size=\"17\">%s</text><rect x=\"230\" y=\"%d\" width=\"420\" height=\"30\" rx=\"9\" fill=\"#1e293b\"/><rect x=\"230\" y=\"%d\" width=\"%d\" height=\"30\" rx=\"9\" fill=\"%s\"/><text x=\"665\" y=\"%d\" fill=\"#e2e8f0\" font-family=\"sans-serif\" font-size=\"17\">%d</text>\n",y+22,c.Category,y,y,wdt,cfg.Palette,y+22,c.Score)
	}
	b.WriteString("</svg>\n"); return b.String()
}
