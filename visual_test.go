package main
import("path/filepath";"strings";"testing")
func TestVisualRevisionAndRestore(t *testing.T){
 m,_,mission:=fixture(t)
 p:=filepath.Join(mission,"cfgweather.xml")
 old:="<weather><rain><current actual=\"0\"/></rain></weather>"
 put(t,p,old)
 d,err:=m.visualRead("weather");if err!=nil{t.Fatal(err)}
 updated:=strings.Replace(old,"actual=\"0\"","actual=\"0.5\"",1)
 if err=m.visualSave(visualUpdate{"weather",updated,d.Revision});err!=nil{t.Fatal(err)}
 if read(t,p)!=updated{t.Fatal("not saved")}
 if err=m.visualSave(visualUpdate{"weather",old,d.Revision});err==nil{t.Fatal("stale revision accepted")}
 copies,err:=m.listBackups();if err!=nil||len(copies)!=1{t.Fatal(copies,err)}
 if err=m.restoreBackup(copies[0].ID);err!=nil{t.Fatal(err)}
 if read(t,p)!=old{t.Fatal("restore failed")}
}
func TestVisualValidation(t *testing.T){
 s,_:=visualFind("weather")
 for _,bad:=range []string{"<other/>","<weather/><weather/>","<weather>","junk<weather/>"}{if validateVisual(s,[]byte(bad))==nil{t.Fatal(bad)}}
 if validateVisual(s,[]byte("<weather/>"))!=nil{t.Fatal("valid document rejected")}
}
func TestPBOCheck(t *testing.T){
 m,root,_:=fixture(t); src:=t.TempDir();m.prefs.Workshop=src
 put(t,filepath.Join(src,"1559212036","Addons","CF.pbo"),"fixture")
 result,err:=m.checkPBO();if err!=nil||len(result)!=1||result[0].Level!="ok"{t.Fatal(result,err)}
 put(t,filepath.Join(root,"@CF","Addons","CF.pbo"),"different")
 result,err=m.checkPBO();if err!=nil||len(result)!=1||result[0].Level!="error"{t.Fatal(result,err)}
}
