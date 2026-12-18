package main
import ("fmt";"math";"strings")
func graficoSVG() string { vals:=demoValues(); var b strings.Builder
 b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 420"><rect width="760" height="420" fill="#070b14"/>`)
 fmt.Fprintf(&b,`<text x="36" y="48" font-family="sans-serif" font-size="26" font-weight="bold" fill="#eef2ff">ARA 1616 Torque and Levers Lab</text>`)
 for i,v:=range vals { w:=40+560*math.Log10(1+math.Abs(v))/3; if w>640{w=640}; y:=84+i*62
  fmt.Fprintf(&b,`<text x="36" y="%d" font-family="sans-serif" font-size="15" fill="#aeb9d4">%s</text><rect x="36" y="%d" width="%.2f" height="24" rx="8" fill="#818cf8"/><text x="%.2f" y="%d" font-family="sans-serif" font-size="15" fill="#eef2ff">%.4f %s</text>`,y,outputKeys[i],y+8,w,48+w,y+26,v,outputUnits[i]) }
 b.WriteString("</svg>\n"); return b.String() }
