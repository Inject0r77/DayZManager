package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/xml"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
)

type visualSpec struct { id, file, title, root string }
var visualSpecs = []visualSpec{
 {"weather","cfgweather.xml","Погода","weather"},
 {"gameplay","cfggameplay.json","Геймплей",""},
 {"attachments","cfgspawnabletypes.xml","Обвесы и комплектность","spawnabletypes"},
 {"events","db/events.xml","События и транспорт","events"},
 {"eventspawns","cfgeventspawns.xml","Точки событий","eventposdef"},
 {"playerspawns","cfgplayerspawnpoints.xml","Точки игроков","playerspawnpoints"},
 {"presets","cfgrandompresets.xml","Пресеты предметов","randompresets"},
 {"globals","db/globals.xml","Глобальные настройки","variables"},
}
type visualFile struct {
 ID string `json:"id"`
 Title string `json:"title"`
 Path string `json:"path"`
 Available bool `json:"available"`
}
type visualDocument struct {
 visualFile
 Text string `json:"text"`
 Revision string `json:"revision"`
 Terrain string `json:"terrain,omitempty"`
}
type visualUpdate struct {
 ID string `json:"id"`
 Text string `json:"text"`
 Revision string `json:"revision"`
}
func digest(b []byte) string { h:=sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func visualPath(mission string, spec visualSpec) string { return filepath.Join(mission,filepath.FromSlash(spec.file)) }
func visualPaths(mission string) []string {
 out:=[]string{}
 for _,s:=range visualSpecs { p:=visualPath(mission,s); if isFile(p) {out=append(out,p)} }
 return out
}
func (m *manager) visualList() ([]visualFile,error) {
 m.mu.Lock(); defer m.mu.Unlock()
 mission,err:=m.activeMission(); if err!=nil{return nil,err}
 out:=[]visualFile{}
 for _,s:=range visualSpecs {p:=visualPath(mission,s);out=append(out,visualFile{s.id,s.title,s.file,isFile(p)})}
 return out,nil
}
func visualFind(id string) (visualSpec,error) {
 for _,s:=range visualSpecs {if s.id==id{return s,nil}}
 return visualSpec{},errors.New("Неизвестный редактор")
}
func (m *manager) visualRead(id string) (visualDocument,error) {
 m.mu.Lock(); defer m.mu.Unlock()
 s,err:=visualFind(id);if err!=nil{return visualDocument{},err}
 mission,err:=m.activeMission();if err!=nil{return visualDocument{},err}
 p:=visualPath(mission,s)
 data,err:=os.ReadFile(p);if err!=nil{return visualDocument{},err}
 terrain := ""
 if _, world, ok := strings.Cut(filepath.Base(mission), "."); ok {
  terrain = strings.ToLower(world)
 }
 return visualDocument{visualFile{id,s.title,s.file,true},string(trimBOM(data)),digest(data),terrain},nil
}
func validateVisual(s visualSpec,data []byte) error {
 data=trimBOM(data)
 if s.root=="" {_,err:=readJSONObject(data);return err}
 d:=xml.NewDecoder(bytes.NewReader(data)); depth,roots:=0,0
 for {
  token,err:=d.Token();if err==io.EOF{break};if err!=nil{return err}
  switch t:=token.(type){
  case xml.StartElement:
   if depth==0 {roots++;if roots!=1||t.Name.Local!=s.root{return fmt.Errorf("Ожидается корневой элемент %s",s.root)}}
   depth++
  case xml.EndElement: depth--
  case xml.CharData: if depth==0&&strings.TrimSpace(string(t))!=""{return errors.New("Текст вне корневого элемента")}
  case xml.Directive: return errors.New("XML-директивы не поддерживаются")
  }
 }
 if roots!=1||depth!=0{return errors.New("Неполный XML")}
 return nil
}
func (m *manager) visualSave(in visualUpdate) error {
 m.mu.Lock();defer m.mu.Unlock()
 if err:=m.requireIdle();err!=nil{return err}
 s,err:=visualFind(in.ID);if err!=nil{return err}
 mission,err:=m.activeMission();if err!=nil{return err}
 p:=visualPath(mission,s)
 old,err:=os.ReadFile(p);if err!=nil{return err}
 if digest(old)!=in.Revision{return errors.New("Файл изменился. Откройте редактор заново.")}
 next:=[]byte(in.Text);if err:=validateVisual(s,next);err!=nil{return err}
 changes:=[]fileChange{{p,old,next}}
 if in.ID=="gameplay" {
  cfg:=filepath.Join(m.prefs.Root,"serverDZ.cfg");before,err:=os.ReadFile(cfg);if err!=nil{return err}
  after,err:=patchCFG(before,"enableCfgGameplayFile","1");if err!=nil{return err}
  changes=append(changes,fileChange{cfg,before,after})
 }
 if err:=m.applyChanges(changes,"Визуальный редактор: "+s.title);err!=nil{return err}
 m.event("Сохранено: "+s.title);return nil
}
type checkIssue struct {
 Level string `json:"level"`
 Subject string `json:"subject"`
 Message string `json:"message"`
}
func (m *manager) checkConfigs() ([]checkIssue,error) {
 m.mu.Lock();defer m.mu.Unlock()
 mission,err:=m.activeMission();if err!=nil{return nil,err}
 out:=[]checkIssue{}
 for _,s:=range visualSpecs {
  data,err:=os.ReadFile(visualPath(mission,s))
  if errors.Is(err,os.ErrNotExist){continue}
  if err==nil{err=validateVisual(s,data)}
  if err!=nil{out=append(out,checkIssue{"error",s.file,err.Error()})}
 }
 path:=filepath.Join(mission,"db","types.xml")
 data,err:=os.ReadFile(path)
 if err==nil {
  err=validateVisual(visualSpec{root:"types"},data)
  if err==nil {
   var rows []lootRow
   rows,err=parseLoot(data)
   if err==nil {
    seen:=map[string]bool{}
    for _,row:=range rows {
     if seen[row.Name]{out=append(out,checkIssue{"warning",row.Name,"Повтор имени в types.xml"})}
     seen[row.Name]=true
     if row.Minimum>row.Nominal||row.Minimum<0||row.Nominal<0||row.Lifetime<0||row.Restock<0{out=append(out,checkIssue{"warning",row.Name,"Некорректные количества или таймеры"})}
    }
   }
  }
 }
 if err!=nil{out=append(out,checkIssue{"error","db/types.xml",err.Error()})}
 for _,name:=range m.prefs.Enabled {
  if !validFolderName(name)||pboCount(filepath.Join(m.prefs.Root,name))==0 {out=append(out,checkIssue{"error",name,"Нет PBO включённого мода"})}
 }
 return out,nil
}
func pboFiles(root string) (map[string]string,error) {
 dir:=filepath.Join(root,"Addons")
 entries,err:=os.ReadDir(dir)
 if errors.Is(err,os.ErrNotExist){dir=filepath.Join(root,"addons");entries,err=os.ReadDir(dir)}
 if err!=nil{return nil,err}
 out:=map[string]string{}
 for _,e:=range entries{
  if e.IsDir()||!strings.EqualFold(filepath.Ext(e.Name()),".pbo"){continue}
  key:=strings.ToLower(e.Name())
  if _,ok:=out[key];ok{return nil,fmt.Errorf("Дубликат PBO: %s",e.Name())}
  out[key]=filepath.Join(dir,e.Name())
 }
 return out,nil
}
func hashFile(path string) (string,error) {
 f,err:=os.Open(path);if err!=nil{return "",err};defer f.Close()
 h:=sha256.New();if _,err=io.Copy(h,f);err!=nil{return "",err};return hex.EncodeToString(h.Sum(nil)),nil
}
func (m *manager) checkPBO() ([]checkIssue,error) {
 m.mu.Lock()
 if m.prefs.Root==""{m.mu.Unlock();return nil,errSetup}
 root:=m.prefs.Root; paths:=m.workshopPaths(); enabled:=append([]string{},m.prefs.Enabled...)
 m.mu.Unlock()
 out:=[]checkIssue{}
 for _,name:=range enabled {
  if !validFolderName(name){continue}
  dest:=filepath.Join(root,name); id:=installedID(dest)
  if id=="" {for k,v:=range workshopNames {if strings.EqualFold(v.Folder,name){id=k;break}}}
  if id==""&&workshopID.MatchString(strings.TrimPrefix(name,"@")){id=strings.TrimPrefix(name,"@")}
  var src string
  if workshopID.MatchString(id){for _,p:=range paths {candidate:=filepath.Join(p,id);if pboCount(candidate)>0{src=candidate;break}}}
  if src=="" {out=append(out,checkIssue{"warning",name,"Не найден локальный источник Workshop; сравнение невозможно"});continue}
  a,e:=pboFiles(src);b,f:=pboFiles(dest)
  if e!=nil||f!=nil{out=append(out,checkIssue{"error",name,fmt.Sprint(errors.Join(e,f))});continue}
  before:=len(out)
  for n,p:=range a{
   q,ok:=b[n];if !ok{out=append(out,checkIssue{"error",name,n+" отсутствует на сервере"});continue}
   h1,e:=hashFile(p);h2,f:=hashFile(q)
   if e!=nil||f!=nil{out=append(out,checkIssue{"error",name,n+": "+fmt.Sprint(errors.Join(e,f))})}else if h1!=h2{out=append(out,checkIssue{"error",name,n+": различается SHA-256"})}
  }
  for n:=range b{if _,ok:=a[n];!ok{out=append(out,checkIssue{"error",name,n+" отсутствует в источнике Workshop"})}}
  if len(out)==before{out=append(out,checkIssue{"ok",name,fmt.Sprintf("Совпадают %d PBO (SHA-256)",len(a))})}
 }
 return out,nil
}
