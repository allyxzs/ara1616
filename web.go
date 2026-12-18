package main
import ("encoding/json";"fmt";"net/http")
func inputMap(v []float64) map[string]float64 { m:=map[string]float64{}; for i,k:=range fieldKeys{m[k]=v[i]}; return m }
func handler() http.Handler { mux:=http.NewServeMux()
 mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){ w.Header().Set("Content-Type","text/html; charset=utf-8"); fmt.Fprint(w,paginaHTML) })
 mux.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){ w.Header().Set("Content-Type","application/json"); fmt.Fprintf(w,`{"ok":true,"agente":"ara1616","porta":16160}`) })
 mux.HandleFunc("/api/demo",func(w http.ResponseWriter,r *http.Request){ w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]any{"input":inputMap(defaults),"values":demoValues(),"keys":outputKeys}) })
 mux.HandleFunc("/api/calculate",func(w http.ResponseWriter,r *http.Request){ var m map[string]float64; if err:=json.NewDecoder(r.Body).Decode(&m);err!=nil{http.Error(w,"bad json",400);return}
  v:=make([]float64,4); for i,k:=range fieldKeys{x,ok:=m[k]; if !ok{http.Error(w,"missing "+k,400);return}; v[i]=x}
  if err:=validate(v);err!=nil{http.Error(w,err.Error(),400);return}
  w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(map[string]any{"values":calculate(v),"keys":outputKeys}) })
 return mux }
func serve() error { fmt.Println("http://127.0.0.1:16160"); return http.ListenAndServe("127.0.0.1:16160",handler()) }
