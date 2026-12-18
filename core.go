package main
import ("errors";"math")
var fieldKeys=[]string{"effortArmM","loadArmM","loadMassKg","effortAngleDeg"}
var outputKeys=[]string{"loadTorque","effortForce","mechanicalAdvantage","loadForce","idealEffort"}
var outputUnits=[]string{"N·m","N","×","N","N"}
var defaults=[]float64{2,0.5,40,90}
var mins=[]float64{0.01,0.01,0.001,1}
var maxs=[]float64{100,100,100000,179}
func validate(v []float64) error { if len(v)!=4 {return errors.New("need 4 inputs")}; for i,x:=range v { if math.IsNaN(x)||math.IsInf(x,0)||x<mins[i]||x>maxs[i] {return errors.New("input out of range: "+fieldKeys[i])} }; return nil }
func calculate(v []float64) []float64 { lt:=v[2]*9.81*v[1]; s:=math.Sin(v[3]*math.Pi/180); return []float64{lt,lt/(v[0]*s),v[0]*s/v[1],v[2]*9.81,lt/v[0]} }
func demoValues() []float64 { return calculate(defaults) }
