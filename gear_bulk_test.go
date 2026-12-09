package main
import("path/filepath";"strings";"testing")
func TestBulkLootPreviewAndApply(t *testing.T){
 m,_,mission:=fixture(t)
 in:=bulkInput{Category:"tools",Factor:2}
 v,err:=m.bulkLoot(in,false);if err!=nil||v.Before!=10||v.After!=20||v.Count!=1{t.Fatal(v,err)}
 if read(t,filepath.Join(mission,"db","types.xml"))!=sampleLoot{t.Fatal("preview modified file")}
 in.Revision=v.Revision
 if _,err=m.bulkLoot(in,true);err!=nil{t.Fatal(err)}
 if !strings.Contains(read(t,filepath.Join(mission,"db","types.xml")),"<nominal> 20 </nominal>"){t.Fatal("bulk not applied")}
 if _,err=m.bulkLoot(in,true);err==nil{t.Fatal("stale revision accepted")}
}
func TestGearRegistration(t *testing.T){
 m,root,mission:=fixture(t)
 v,err:=m.readGear();if err!=nil||v.Registered{t.Fatal(v,err)}
 body:=`{"name":"Test","spawnWeight":1,"attachmentSlotItemSets":[{"slotName":"Body","discreteItemSets":[{"itemType":"TShirt_Grey","spawnWeight":1}]}],"characterTypes":[],"discreteUnsortedItemSets":[]}`
 if err=m.saveGear(gearInput{body,v.Revision,true});err!=nil{t.Fatal(err)}
 if !strings.Contains(read(t,filepath.Join(mission,"cfggameplay.json")),managedGearFile)||cfgField([]byte(read(t,filepath.Join(root,"serverDZ.cfg"))),"enableCfgGameplayFile")!="1"{t.Fatal("not registered")}
 v,err=m.readGear();if err!=nil||!v.Registered||v.Revision==""{t.Fatal(v,err)}
 if err=m.saveGear(gearInput{body,v.Revision,false});err!=nil{t.Fatal(err)}
 v,err=m.readGear();if err!=nil||v.Registered{t.Fatal(v,err)}
 if !isFile(filepath.Join(mission,managedGearFile)){t.Fatal("preset removed")}
}
