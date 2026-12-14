package main
import("errors";"fmt";"math";"os";"path/filepath";"strings")
type bulkInput struct{
 Category string `json:"category"`
 Factor float64 `json:"factor"`
 Revision string `json:"revision"`
}
type bulkView struct{
 Revision string `json:"revision"`
 Count int `json:"count"`
 Before int64 `json:"before"`
 After int64 `json:"after"`
}
func bulkPlan(data []byte,in bulkInput)(bulkView,[]byte,error){
 v:=bulkView{Revision:digest(data)}
 if math.IsNaN(in.Factor)||in.Factor<0.1||in.Factor>10{return v,nil,errors.New("Коэффициент от 0.1 до 10")}
 rows,err:=parseLoot(data);if err!=nil{return v,nil,err}
 out:=append([]byte{},data...)
 seen:=map[string]bool{}
 for _,row:=range rows{
  if seen[row.Name]{return v,nil,fmt.Errorf("Повтор имени в types.xml: %s",row.Name)}
  seen[row.Name]=true
 }
 for i:=len(rows)-1;i>=0;i--{
  row:=rows[i]
  if in.Category!=""&&!strings.EqualFold(row.Category.Name,in.Category){continue}
  if row.Nominal<0||row.Minimum<0||row.Minimum>row.Nominal{return v,nil,fmt.Errorf("Некорректный лут: %s",row.Name)}
  n:=int(math.Round(float64(row.Nominal)*in.Factor));mi:=int(math.Round(float64(row.Minimum)*in.Factor))
  if n>100000{return v,nil,fmt.Errorf("Слишком большое количество: %s",row.Name)}
  if mi>n{mi=n}
  v.Count++;v.Before+=int64(row.Nominal);v.After+=int64(n)
  if n==row.Nominal&&mi==row.Minimum{continue}
  part,err:=patchLoot(data[row.start:row.end],map[string]int{"nominal":n,"min":mi})
  if err!=nil{return v,nil,err};out=replaceSpan(out,row.start,row.end,string(part))
 }
 if v.Count==0{return v,nil,errors.New("В выбранной категории нет предметов")}
 return v,out,nil
}
func (m *manager) bulkLoot(in bulkInput,apply bool)(bulkView,error){
 m.mu.Lock();defer m.mu.Unlock()
 var v bulkView
 if apply{if err:=m.requireIdle();err!=nil{return v,err}}
 mission,err:=m.activeMission();if err!=nil{return v,err}
 p:=filepath.Join(mission,"db","types.xml");data,err:=os.ReadFile(p);if err!=nil{return v,err}
 if apply&&in.Revision!=digest(data){return v,errors.New("Лут изменился после предпросмотра. Повторите расчёт.")}
 v,next,err:=bulkPlan(data,in);if err!=nil{return v,err}
 if apply{if err=m.applyChanges([]fileChange{{p,data,next}},"Массовое изменение лута");err!=nil{return v,err};m.event("Массовое изменение лута сохранено")}
 return v,nil
}
