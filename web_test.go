package main
import ("encoding/json";"net/http/httptest";"strings";"testing")
func TestHealthAndPage(t *testing.T) { rec:=httptest.NewRecorder(); handler().ServeHTTP(rec,httptest.NewRequest("GET","/api/health",nil))
 if !strings.Contains(rec.Body.String(),`"agente":"ara1616"`){t.Fatal(rec.Body.String())}
 rec=httptest.NewRecorder(); handler().ServeHTTP(rec,httptest.NewRequest("GET","/",nil)); body:=rec.Body.String()
 for _,x:=range []string{`data-lang="en"`,`data-lang="pt"`,`data-lang="es"`,`localStorage`} { if !strings.Contains(body,x){t.Fatal("missing "+x)} }
 start:=strings.Index(body,"const I18N = ")+len("const I18N = "); end:=strings.Index(body[start:],";\n"); var d map[string]map[string]string
 if err:=json.Unmarshal([]byte(body[start:start+end]),&d);err!=nil{t.Fatal(err)}
 if len(d["en"])!=len(d["pt"])||len(d["en"])!=len(d["es"]){t.Fatal("i18n key counts differ")}
 for k:=range d["en"]{ if _,ok:=d["pt"][k];!ok{t.Fatal("pt missing "+k)}; if _,ok:=d["es"][k];!ok{t.Fatal("es missing "+k)} } }
func TestCalculateAPI(t *testing.T) { rec:=httptest.NewRecorder(); req:=httptest.NewRequest("POST","/api/calculate",strings.NewReader(`{"effortArmM": 2, "loadArmM": 0.5, "loadMassKg": 40, "effortAngleDeg": 90}`))
 handler().ServeHTTP(rec,req); if rec.Code!=200||!strings.Contains(rec.Body.String(),"values"){t.Fatal(rec.Code,rec.Body.String())} }
