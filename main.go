package main
import ("encoding/json";"fmt";"os")
func printVals(v []float64) { vals:=calculate(v); for i:=range vals{fmt.Printf("  %s = %.4f %s\n",outputKeys[i],vals[i],outputUnits[i])} }
func main() { args:=os.Args[1:]; lang:="en"; var clean []string
 for i:=0;i<len(args);i++{ if args[i]=="--lang"&&i+1<len(args){lang=args[i+1];i++} else {clean=append(clean,args[i])} }
 _=lang; cmd:="demo"; if len(clean)>0{cmd=clean[0]}
 switch cmd {
 case "--version","version": fmt.Println("ara1616 1.0.0")
 case "demo": fmt.Println("ARA 1616 Torque and Levers Lab — demo (2026-12-18)"); printVals(defaults)
 case "calculate","analyze": if len(clean)<2{fmt.Fprintln(os.Stderr,"usage: calculate exemplo/input.json");os.Exit(2)}
  data,err:=os.ReadFile(clean[1]); if err!=nil{panic(err)}; var m map[string]float64; if err:=json.Unmarshal(data,&m);err!=nil{panic(err)}
  v:=make([]float64,4); for i,k:=range fieldKeys{v[i]=m[k]}; if err:=validate(v);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(2)}; printVals(v)
 case "grafico": out:="assets/grafico.svg"; if len(clean)>1{out=clean[1]}; if err:=os.WriteFile(out,[]byte(graficoSVG()),0644);err!=nil{panic(err)}
 case "serve": if err:=serve();err!=nil{panic(err)}
 default: fmt.Fprintln(os.Stderr,"commands: demo|calculate|grafico|serve|--version"); os.Exit(2) } }
