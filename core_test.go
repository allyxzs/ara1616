package main
import ("math";"os";"strings";"testing")
func TestDemoKnown(t *testing.T) { got:=demoValues()[0]; if math.Abs(got-(196.2000000000))>1e-6 {t.Fatalf("got %v want 196.20000000000002",got)} }
func TestValidate(t *testing.T) { bad:=append([]float64{},defaults...); bad[0]=-99999; if validate(bad)==nil{t.Fatal("expected error")} }
func TestReadmes(t *testing.T) { for _,f:=range []string{"README.md","README.pt-BR.md","README.es.md"}{b,err:=os.ReadFile(f); if err!=nil{t.Fatal(err)}; if !strings.Contains(string(b),"README.pt-BR.md")||!strings.Contains(string(b),"README.es.md"){t.Fatal("links missing in "+f)}} }
