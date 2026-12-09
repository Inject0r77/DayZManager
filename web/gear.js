"use strict";
let gearDirty=false;
async function loadGear(marker){
 const v=await api("gear");if(marker!==navigating)return;
 gearDirty=false;const data=JSON.parse(v.text);
 if(!Array.isArray(data.attachmentSlotItemSets))data.attachmentSlotItemSets=[];
 if(!Array.isArray(data.discreteUnsortedItemSets))data.discreteUnsortedItemSets=[];
 const host=$("gear-content"),card=el("section","card form-card"),top=el("div","field-grid");
 card.append(el("h2","","Комплект Inject0r"),el("p","field-help","Действует только на новых персонажей. Включение подключит JSON к cfggameplay.json; другие зарегистрированные наборы сохраняются."));
 const name=field(top,"name","Название","text",data.name||"Inject0r",{required:true});
 const weight=field(top,"weight","Вес выбора","number",data.spawnWeight||1,{min:1,step:1,required:true});
 const enabled=field(top,"enabled","Использовать комплект","checkbox",v.registered);
 for(const x of [name,weight,enabled])x.addEventListener("input",()=>gearDirty=true);
 card.append(top);
 if(v.otherPresets.length)card.append(el("p","notice","Другие активные наборы: "+v.otherPresets.join(", ")+". Новый комплект будет одним из вариантов."));
 const layout=el("div","gear-layout"),left=el("div","gear-slot-list"),right=el("div","gear-slot-list"),pic=el("img","gear-figure");pic.src="/gear.svg";pic.alt="Схема персонажа";
 const detail=el("div","gear-detail visual-group");layout.append(left,pic,right);card.append(layout,detail);
 const slots=[["Headgear","Голова"],["Mask","Маска"],["Eyewear","Очки"],["Body","Верх"],["Vest","Жилет"],["Gloves","Перчатки"],["Back","Рюкзак"],["shoulderL","Плечо"],["shoulderR","Второе плечо"],["Hips","Пояс"],["Legs","Ноги"],["Feet","Обувь"]];
 let active="Body";
 function match(key){return data.attachmentSlotItemSets.find(x=>String(x.slotName).toLowerCase()===key.toLowerCase());}
 function drawSlots(){
  left.replaceChildren();right.replaceChildren();
  slots.forEach(([key,label],i)=>{const a=match(key),items=a?.discreteItemSets||[];const b=control(label+" · "+(items.length?items.map(x=>x.itemType).join(", "):"пусто"),"gear-slot",()=>{active=key;drawSlots();drawDetail();});b.classList.toggle("selected",active===key);b.classList.toggle("filled",items.length>0);(i<6?left:right).append(b);});
 }
 function drawDetail(){
  detail.replaceChildren(el("h3","",slots.find(s=>s[0]===active)?.[1]||active));
  const s=match(active);
  for(const item of s?.discreteItemSets||[]){
   const row=el("div","gear-item");
   editValue(row,"Класс предмета",item.itemType||"",val=>{item.itemType=val;gearDirty=true;drawSlots();});
   editValue(row,"Вес",Number(item.spawnWeight||1),val=>{item.spawnWeight=val;gearDirty=true;});
   editValue(row,"Быстрый слот",Number(item.quickBarSlot??-1),val=>{item.quickBarSlot=val;gearDirty=true;});
   const more=el("details","visual-group");more.append(el("summary","","Дополнительные атрибуты"));const attrs=item.attributes||{healthMin:1,healthMax:1,quantityMin:1,quantityMax:1};renderJSON(attrs,more,()=>{item.attributes=attrs;gearDirty=true;});row.append(more);
   row.append(control("Удалить вариант","small",()=>{s.discreteItemSets=s.discreteItemSets.filter(x=>x!==item);if(!s.discreteItemSets.length)data.attachmentSlotItemSets=data.attachmentSlotItemSets.filter(x=>x!==s);gearDirty=true;drawSlots();drawDetail();}));detail.append(row);
  }
  detail.append(control("Добавить вариант","",()=>{let s=match(active);if(!s){s={slotName:active,discreteItemSets:[]};data.attachmentSlotItemSets.push(s);}s.discreteItemSets.push({itemType:"",spawnWeight:1,quickBarSlot:-1,attributes:{healthMin:1,healthMax:1,quantityMin:1,quantityMax:1}});gearDirty=true;drawSlots();drawDetail();}));
 }
 const cargo=el("details","visual-group");cargo.append(el("summary","","Содержимое карманов и рюкзака"));const cargoBody=el("div");cargo.append(cargoBody);
 function drawCargo(){
  cargoBody.replaceChildren();for(const group of data.discreteUnsortedItemSets)renderJSON(group,cargoBody,()=>gearDirty=true);
  cargoBody.append(control("Добавить группу предметов","",()=>{data.discreteUnsortedItemSets.push({name:"Cargo",spawnWeight:1,simpleChildrenTypes:[],complexChildrenTypes:[],simpleChildrenUseDefaultAttributes:true});gearDirty=true;drawCargo();}));
  for(const g of data.discreteUnsortedItemSets){
   cargoBody.append(control("Добавить предмет в "+(g.name||"Cargo"),"small",()=>{if(!Array.isArray(g.simpleChildrenTypes))g.simpleChildrenTypes=[];g.simpleChildrenTypes.push("");gearDirty=true;drawCargo();}));
  }
 }
 card.append(cargo);drawCargo();drawSlots();drawDetail();
 const actions=el("div","form-actions");
 const save=idleButton("Сохранить комплект",()=>{
  data.name=name.value;data.spawnWeight=weight.valueAsNumber;
  if(!name.value.trim()||!Number.isInteger(data.spawnWeight)||data.spawnWeight<1)return toast("Проверь название и вес.",true);
  if(enabled.checked&&data.attachmentSlotItemSets.length===0&&!confirm("Набор не содержит надетых вещей. Включить его всё равно?"))return;
  perform("gear",{text:JSON.stringify(data,null,2)+"\n",revision:v.revision,enabled:enabled.checked},"Комплект сохранён",()=>{gearDirty=false;return loadGear(navigating);});
 });save.classList.add("primary");actions.append(save,el("small","muted","Классы предметов должны существовать в установленной игре или модах."));
 card.append(actions);host.replaceChildren(card);renderServerState();
}
const bulkForm=$("bulk-form");let bulkPreview=null;
function resetBulk(){bulkPreview=null;$("bulk-result").hidden=true;$("bulk-apply").disabled=true;}
$("bulk-open").addEventListener("click",()=>{resetBulk();$("bulk-dialog").showModal();});
bulkForm.addEventListener("input",resetBulk);
function bulkPayload(){return {category:bulkForm.elements.category.value.trim(),factor:bulkForm.elements.factor.valueAsNumber,revision:""};}
bulkForm.addEventListener("submit",async e=>{
 e.preventDefault();resetBulk();
 const input=bulkPayload();
 try{
  const v=await api("loot/preview",input);
  if(JSON.stringify(input)!==JSON.stringify(bulkPayload()))return;
  bulkPreview={...input,revision:v.revision};
  $("bulk-result").textContent="Записей: "+v.count+" · nominal: "+v.before+" → "+v.after;
  $("bulk-result").hidden=false;$("bulk-apply").disabled=false;
 }catch(e){toast(e.message,true);}
});
$("bulk-apply").addEventListener("click",()=>{
 if(!bulkPreview||!confirm("Применить изменения? Будет создана резервная копия types.xml."))return;
 perform("loot/bulk",bulkPreview,"Лут обновлён",()=>{$("bulk-dialog").close();resetBulk();return loadLoot(navigating);});
});
