"use strict";
let visualID="weather", visualDoc=null, visualDirty=false, visualSeq=0;
function askDiscard(){return !visualDirty||confirm("Несохранённые изменения будут потеряны. Продолжить?");}
async function loadVisual(marker){
 const list=await api("visual");
 if(marker!==navigating)return;
 $("visual-tabs").replaceChildren(...list.map(s=>{
  const b=control(s.title,"editor-tab",()=>{if(!askDiscard())return;visualID=s.id;visualDirty=false;loadVisual(navigating).catch(e=>toast(e.message,true));});
  b.disabled=!s.available;b.classList.toggle("selected",s.id===visualID);return b;
 }));
 const selected=list.find(s=>s.id===visualID&&s.available)||list.find(s=>s.available);
 if(!selected){$("visual-content").replaceChildren(el("p","notice","Файлы миссии не найдены."));return;}
 visualID=selected.id;for(const b of $("visual-tabs").children)b.classList.toggle("selected",b.textContent===selected.title);const seq=++visualSeq;
 const doc=await api("visual/file?id="+encodeURIComponent(visualID));
 if(marker!==navigating||seq!==visualSeq)return;
 visualDoc=doc;visualDirty=false;renderVisual(doc);
}
function renderVisual(doc){
 const host=$("visual-content"),card=el("section","card form-card");
 const header=el("div","card-heading");header.append(el("h2","",doc.title),el("code","muted",doc.path));card.append(header);
 const tools=el("div","form-actions"),raw=el("textarea","raw-editor"),content=el("div","visual-fields");
 raw.value=doc.text;raw.hidden=true;
 const mode=control("Исходный файл","",()=>{if(raw.hidden){raw.hidden=false;content.hidden=true;mode.textContent="Визуальный режим";}else{try{draw();raw.hidden=true;content.hidden=false;mode.textContent="Исходный файл";}catch(e){toast(e.message,true);}}});
 const save=idleButton("Сохранить",()=>{if(!visualDirty)return toast("Нет изменений.");perform("visual",{id:doc.id,revision:doc.revision,text:raw.value},"Файл сохранён",()=>{visualDirty=false;return loadVisual(navigating);});});
 save.classList.add("primary");
 tools.append(mode,save);card.append(tools,content,raw,el("p","field-help","Редактируются существующие записи. Сохранение создаёт резервную копию. Визуальный режим может изменить форматирование файла."));
 raw.addEventListener("input",()=>{visualDirty=true;});
 function change(text){raw.value=text;visualDirty=true;}
 function draw(){
  content.replaceChildren();
  if(doc.path.endsWith(".json")){
   const data=JSON.parse(raw.value);
   renderJSON(data,content,()=>change(JSON.stringify(data,null,2)+"\n"));
  }else{
   const xml=new DOMParser().parseFromString(raw.value,"application/xml");
   if(xml.querySelector("parsererror"))throw Error("Некорректный XML");
   const update=()=>change(new XMLSerializer().serializeToString(xml));
   if(doc.id==="weather")renderWeather(xml,content,update);
   else if(["eventspawns","playerspawns"].includes(doc.id))renderPositions(xml,content,update);
   else renderXML(xml,content,update,doc.id);
  }
 }
 try{draw();}catch(e){content.append(el("p","notice",e.message));}
 host.replaceChildren(card);renderServerState();
}
function editValue(parent,label,value,callback){
 const wrap=el("label","visual-value");wrap.append(el("span","",label));
 const input=el("input");input.type=typeof value==="boolean"?"checkbox":typeof value==="number"?"number":"text";
 if(input.type==="checkbox")input.checked=value;else input.value=value;
 if(input.type==="number")input.step="any";
 input.addEventListener("change",()=>{if(input.type==="number"&&!Number.isFinite(input.valueAsNumber))return;callback(input.type==="checkbox"?input.checked:input.type==="number"?input.valueAsNumber:input.value);});
 wrap.append(input);parent.append(wrap);return input;
}
function renderJSON(obj,host,update){
 for(const [key,value] of Object.entries(obj)){
  if(value!==null&&typeof value==="object"){
   const group=el("details","visual-group");group.open=!Array.isArray(value);group.append(el("summary","",key));renderJSON(value,group,update);host.append(group);
  }else if(value!==null)editValue(host,key,value,v=>{obj[key]=v;update();});
 }
}
function renderXML(xml,host,update,kind){
 const root=xml.documentElement,rows=Array.from(root.children),search=el("input");search.type="search";search.placeholder="Поиск записи по имени";
 const list=el("div","visual-records"),editor=el("div","visual-record-editor"),layout=el("div","editor-split");
 layout.append(list,editor);host.append(search,layout);
 function show(node){
  editor.replaceChildren(el("h3","",node.getAttribute("name")||node.nodeName));
  if(kind==="attachments")editor.append(el("p","field-help","Группы attachments и cargo: chance — шанс группы, chance предмета — относительный вес."));
  function fields(n,parent,depth){
   for(const a of Array.from(n.attributes)){
    const numeric=/^-?\d+(\.\d+)?$/.test(a.value)&&a.name!=="name";
    editValue(parent,a.name,numeric?Number(a.value):a.value,v=>{n.setAttribute(a.name,String(v));update();});
   }
   if(!n.children.length&&n.textContent.trim()){
    const s=n.textContent.trim();editValue(parent,"Значение",/^-?\d+(\.\d+)?$/.test(s)?Number(s):s,v=>{n.textContent=String(v);update();});
   }
   for(const child of Array.from(n.children)){
    const section=el("details","visual-group");section.open=depth<1;section.append(el("summary","",child.nodeName+" "+(child.getAttribute("name")||child.getAttribute("chance")||"")));fields(child,section,depth+1);parent.append(section);
   }
  }
  fields(node,editor,0);
 }
 function filter(){const q=search.value.toLowerCase();const found=rows.filter(n=>(n.nodeName+" "+(n.getAttribute("name")||"")).toLowerCase().includes(q));list.replaceChildren(...found.slice(0,250).map(n=>control(n.getAttribute("name")||n.nodeName,"record-button",()=>show(n))));if(found.length>250)list.append(el("small","muted","Уточни поиск: показаны первые 250."));}
 search.addEventListener("input",filter);filter();if(rows.length)show(rows[0]);
}
function renderWeather(xml,host,update){
 const preview=el("div","weather-preview");const sky=el("div","weather-sky"),sun=el("div","weather-sun"),cloud=el("div","weather-cloud"),land=el("div","weather-land"),rain=el("div","weather-rain");sky.append(sun,cloud,land,rain);preview.append(sky);
 const caption=el("p","field-help","Условная иллюстрация текущих параметров при старте, не прогноз в реальном времени.");host.append(preview,caption);
 const fields={};for(const key of ["overcast","fog","rain"]){const n=xml.documentElement.querySelector(key+" > current");if(n&&n.hasAttribute("actual"))fields[key]=n;}
 function redraw(){const n=k=>Number(fields[k]?.getAttribute("actual")||0);sky.classList.toggle("cloudy",n("overcast")>=0.5);sky.classList.toggle("foggy",n("fog")>=0.3);sky.classList.toggle("rainy",n("rain")>0.1);}
 const presets=el("div","editor-tabs");
 for(const [label,o,f,r] of [["Ясно",0.1,0,0],["Облачно",0.75,0.05,0],["Туман",0.6,0.8,0],["Дождь",0.95,0.1,0.65]]){
  const b=control(label,"editor-tab",()=>{xml.documentElement.setAttribute("enable","1");for(const [k,v] of Object.entries({overcast:o,fog:f,rain:r}))if(fields[k])fields[k].setAttribute("actual",String(v));update();redraw();details.replaceChildren();renderXML(xml,details,()=>{update();redraw();},"weather");});b.disabled=Object.keys(fields).length!==3;presets.append(b);
 }
 host.append(presets);
 const details=el("div");host.append(details);renderXML(xml,details,()=>{update();redraw();},"weather");redraw();
}
function renderPositions(xml,host,update){
 const nodes=Array.from(xml.querySelectorAll("[x][z]")).filter(n=>Number.isFinite(Number(n.getAttribute("x")))&&Number.isFinite(Number(n.getAttribute("z"))));
 const info=el("p","field-help","Схема координат X/Z, не географическая карта. Точки читаются из файла; изменение координат сохраняется в XML.");
 const split=el("div","editor-split"),map=document.createElementNS("http://www.w3.org/2000/svg","svg");map.setAttribute("viewBox","0 0 600 600");map.classList.add("coordinate-map");
 const panel=el("div","visual-record-editor");split.append(map,panel);host.append(info,split);
 const values=nodes.map(n=>[Number(n.getAttribute("x")),Number(n.getAttribute("z"))]);
 const minX=Math.min(0,...values.map(v=>v[0])),minZ=Math.min(0,...values.map(v=>v[1])),maxX=Math.max(1,...values.map(v=>v[0])),maxZ=Math.max(1,...values.map(v=>v[1])),span=Math.max(maxX-minX,maxZ-minZ);
 function project(n){return [20+(Number(n.getAttribute("x"))-minX)/span*560,580-(Number(n.getAttribute("z"))-minZ)/span*560];}
 let selected=null;
 function select(n){selected=n;panel.replaceChildren(el("h3","",n.parentElement?.getAttribute("name")||n.nodeName));for(const key of ["x","z","a","y"]){if(n.hasAttribute(key))editValue(panel,key.toUpperCase(),Number(n.getAttribute(key)),v=>{n.setAttribute(key,String(v));update();redraw();});}redraw();}
 function redraw(){map.replaceChildren();for(const n of nodes){const [x,y]=project(n);const c=document.createElementNS(map.namespaceURI,"circle");c.setAttribute("cx",x);c.setAttribute("cy",y);c.setAttribute("r",n===selected?6:3);c.classList.add(n===selected?"selected-point":"map-point");c.addEventListener("click",()=>select(n));map.append(c);}}
 if(nodes.length)select(nodes[0]);else panel.append(el("p","notice","Точки с атрибутами x/z не обнаружены."));redraw();
}
async function runCheck(kind){
 const root=$("check-results");root.replaceChildren(el("p","muted",kind==="pbo"?"Чтение и сравнение файлов…":"Проверка…"));
 $("check-config").disabled=$("check-pbo").disabled=true;
 try{
  const result=await api("check/"+kind);
  root.replaceChildren();
  if(!result.length)root.append(el("p","notice","Проверка завершена. В проверенных файлах проблем не найдено."));
  for(const issue of result){const row=el("div","diagnostic-row "+issue.level);row.append(el("strong","",issue.subject),el("span","",issue.message));root.append(row);}
 }catch(e){root.replaceChildren(el("p","notice",e.message));}
 finally{$("check-config").disabled=$("check-pbo").disabled=false;}
}
$("check-config").addEventListener("click",()=>runCheck("config"));
$("check-pbo").addEventListener("click",()=>runCheck("pbo"));
