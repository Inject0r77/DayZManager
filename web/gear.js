"use strict";
let gearDirty=false;
const gearCatalog = {
 MakarovIJ70:"Пистолет ИЖ-70", Mag_IJ70_8Rnd:"Магазин ИЖ-70 на 8 патронов", Ammo_380:"Патроны .380 ACP",
 CZ75:"Пистолет CR-75", Mag_CZ75_15Rnd:"Магазин CR-75 на 15 патронов", Ammo_9x19:"Патроны 9×19 мм",
 TunaCan:"Банка тунца", TacticalBaconCan:"Консервы с беконом", SodaCan_Kvass:"Квас", WaterBottle:"Бутылка воды",
 BandageDressing:"Бинт", PainkillerTablets:"Обезболивающее", DisinfectantSpray:"Дезинфицирующий спрей",
 KitchenKnife:"Кухонный нож", Flashlight:"Фонарик", Battery9V:"Батарейка 9 В",
 HikingJacket_Black:"Чёрная куртка", Jeans_Blue:"Синие джинсы", AthleticShoes_Black:"Чёрные кроссовки", TaloonBag_Green:"Зелёный рюкзак Taloon",
};
function gearItemName(type){return (Object.hasOwn(gearCatalog,type)&&gearCatalog[type])||type||"Пустой слот";}
function fixedGearItem(type, quickBarSlot=-1){
 return {itemType:type,quickBarSlot,attributes:{healthMin:1,healthMax:1,quantityMin:1,quantityMax:1}};
}
async function loadGear(marker){
 const v=await api("gear");if(marker!==navigating)return;
 let data=JSON.parse(v.text);
 gearDirty=false;
 if(!Array.isArray(data.attachmentSlotItemSets))data.attachmentSlotItemSets=[];
 if(!Array.isArray(data.discreteUnsortedItemSets))data.discreteUnsortedItemSets=[];
 const host=$("gear-content"),card=el("section","card form-card"),top=el("div","field-grid");
 card.append(el("h2","","Экипировка при возрождении"));
 const state=v.registered?(v.gameplayActive?(v.otherPresets.length?"Сохранён как один из возможных наборов":"Включён для каждого нового персонажа"):"Набор подключён, но файл геймплея выключен в настройках сервера"):"Свой набор пока выключен";
 card.append(el("p","field-help",state));
 const preset=el("section","gear-preset");
 const copy=el("div");
 copy.append(el("h3","","Лёгкий PvE-старт"),el("p","field-help","ИЖ-70 с полным магазином, запасной магазин, тунец, квас, бинт, обезболивающее, нож, одежда и рюкзак."));
 const loadPreset=control("Загрузить набор","",async()=>{
  if ((gearDirty||data.attachmentSlotItemSets.length||data.discreteUnsortedItemSets.length)&&
      !confirm("Заменить содержимое текущего комплекта шаблоном? Файл изменится после сохранения."))return;
  loadPreset.disabled=true;
  try{
   const response=await fetch("/pve-starter.json");
   if(!response.ok)throw Error("Не удалось прочитать шаблон.");
   const presetData=await response.json();
   if(marker!==navigating)return;
   data=presetData;name.value=data.name;weight.value=data.spawnWeight;enabled.checked=true;
   if(exclusive)exclusive.checked=true;
   gearDirty=true;draw();
  }catch(e){toast(e.message,true);}
  finally{loadPreset.disabled=false;}
 });
 preset.append(copy,loadPreset);card.append(preset,top);
 const name=field(top,"name","Название набора","text",data.name||"Стартовый комплект",{required:true});
 const enabled=field(top,"enabled","Выдавать стартовый комплект","checkbox",v.registered);
 const advanced=el("details","visual-group");
 advanced.append(el("summary","","Одежда, слоты и настройки выбора"));
 const weight=field(advanced,"weight","Вес набора среди других","number",data.spawnWeight??1,{min:1,step:1,required:true});
 let exclusive=null;
 if(v.otherPresets.length){
  const previous=el("div","visual-group");
  previous.append(el("p","field-help","В миссии также подключены "+v.otherPresets.join(", ")+". DayZ может выбрать один из них."));
  exclusive=field(previous,"exclusive","Выдавать выбранный набор при каждом возрождении","checkbox",false);
  card.append(previous);
 }
 for(const field of [name,weight,enabled,exclusive].filter(Boolean))field.addEventListener("input",()=>gearDirty=true);
 const supplies=el("section","gear-supplies");card.append(supplies);
 const layout=el("div","gear-layout"),left=el("div","gear-slot-list"),right=el("div","gear-slot-list"),pic=el("img","gear-figure");
 pic.src="/gear.svg";pic.alt="Слоты экипировки персонажа";
 const detail=el("div","gear-detail visual-group");layout.append(left,pic,right);advanced.append(layout,detail);card.append(advanced);
 const slots=[["Headgear","Голова"],["Mask","Маска"],["Eyewear","Очки"],["Body","Верх"],["Vest","Жилет"],["Gloves","Перчатки"],["Back","Рюкзак"],["shoulderL","Плечо"],["shoulderR","Второе плечо"],["Hips","Пояс"],["Legs","Ноги"],["Feet","Обувь"]];
 let active="Body";
 function match(key){return data.attachmentSlotItemSets.find(x=>String(x.slotName).toLowerCase()===key.toLowerCase());}
 function changed(){gearDirty=true;}
 function drawSlots(){
  left.replaceChildren();right.replaceChildren();
  slots.forEach(([key,label],i)=>{
   const items=match(key)?.discreteItemSets||[];
   const b=control(label+" · "+(items.length?items.map(x=>gearItemName(x.itemType)).join(", "):"пусто"),"gear-slot",()=>{active=key;drawSlots();drawDetail();});
   b.classList.toggle("selected",active===key);b.classList.toggle("filled",items.length>0);(i<6?left:right).append(b);
  });
 }
 function drawDetail(){
  detail.replaceChildren(el("h3","",slots.find(s=>s[0]===active)?.[1]||active));
  const s=match(active);
  for(const item of s?.discreteItemSets||[]){
   const row=el("div","gear-item");
   row.append(el("strong","",gearItemName(item.itemType)));
   editValue(row,"Класс предмета",item.itemType||"",value=>{item.itemType=value;changed();drawSlots();});
   editValue(row,gearLabels.spawnWeight[0],Number(item.spawnWeight??1),value=>{item.spawnWeight=value;changed();},gearLabels.spawnWeight[1]);
   const more=el("details","visual-group");more.append(el("summary","","Состояние и вложения"));
   const properties=Object.fromEntries(Object.entries(item).filter(([key])=>!["itemType","spawnWeight"].includes(key)));
   renderJSON(properties,more,()=>{Object.assign(item,properties);changed();},gearLabels);row.append(more);
   row.append(control("Удалить вариант","small",()=>{s.discreteItemSets=s.discreteItemSets.filter(x=>x!==item);if(!s.discreteItemSets.length)data.attachmentSlotItemSets=data.attachmentSlotItemSets.filter(x=>x!==s);changed();drawSlots();drawDetail();}));detail.append(row);
  }
  detail.append(control("Добавить вариант","",()=>{
   let slot=match(active);
   if(!slot){slot={slotName:active,discreteItemSets:[]};data.attachmentSlotItemSets.push(slot);}
   slot.discreteItemSets.push({...fixedGearItem(""),spawnWeight:1});changed();drawSlots();drawDetail();
  }));
 }
 function addGroup(){
  const group={name:"Припасы",spawnWeight:1,attributes:fixedGearItem("").attributes,simpleChildrenTypes:[],complexChildrenTypes:[],simpleChildrenUseDefaultAttributes:true};
  data.discreteUnsortedItemSets.push(group);return group;
 }
 function drawSupplies(){
  supplies.replaceChildren(el("h3","","В карманах и рюкзаке"));
  const groups=data.discreteUnsortedItemSets;
  if(!groups.length)supplies.append(el("p","field-help","Добавь припасы из списка или загрузи готовый набор."));
  if(groups.length>1)supplies.append(el("p","field-help","При каждом появлении DayZ выбирает один из списков припасов с учётом их веса."));
  for(const group of groups){
   const section=el("div","gear-inventory");
   if(groups.length>1)section.append(el("h4","",group.name||"Список припасов"));
   for(const [key,items] of [["complexChildrenTypes",group.complexChildrenTypes||[]],["simpleChildrenTypes",group.simpleChildrenTypes||[]]]){
    items.forEach((item,index)=>{
     const type=typeof item==="string"?item:item.itemType;
     const row=el("div","gear-inventory-row"),label=el("div");
     label.append(el("strong","",gearItemName(type)));
     const children=[...(item.complexChildrenTypes||[]).map(child=>gearItemName(child.itemType)),...(item.simpleChildrenTypes||[]).map(gearItemName)];
     if(children.length)label.append(el("small","field-help","Внутри · "+children.join(", ")));
     const remove=control("Убрать","small",()=>{group[key].splice(index,1);changed();drawSupplies();});
     remove.setAttribute("aria-label","Убрать "+gearItemName(type));row.append(label,remove);section.append(row);
    });
   }
   section.append(addItemControl(group));
   const more=el("details","visual-group");more.append(el("summary","","Дополнительные настройки припасов"));
   renderJSON(group,more,changed,gearLabels);
   more.addEventListener("toggle",()=>{if(!more.open&&more.isConnected){
    const labels=section.querySelectorAll(".gear-inventory-row strong");
    const types=[...(group.complexChildrenTypes||[]).map(x=>x.itemType),...(group.simpleChildrenTypes||[])];
    labels.forEach((label,i)=>{label.textContent=gearItemName(types[i]);});
   }});
   if(groups.length>1)more.append(control("Удалить этот список припасов","small",()=>{data.discreteUnsortedItemSets=groups.filter(x=>x!==group);changed();drawSupplies();}));
   section.append(more);supplies.append(section);
  }
  if(!groups.length)supplies.append(addItemControl(null));
  if(groups.length)supplies.append(control("Добавить вариант списка припасов","small",()=>{addGroup();changed();drawSupplies();}));
 }
 function addItemControl(group){
  const row=el("div","gear-add");
  const picker=el("select"),label=el("label","map-control","Добавить предмет");
  picker.setAttribute("aria-label","Добавить предмет");
  const custom=el("input");custom.hidden=true;custom.placeholder="Класс предмета";custom.setAttribute("aria-label","Класс предмета");
  for(const [type,name] of [["","Выбери предмет"],...Object.entries(gearCatalog),["custom","Свой класс или предмет из мода"]]){
   const option=el("option","",name);option.value=type;picker.append(option);
  }
  const add=control("Добавить","",()=>{
   const type=picker.value==="custom"?custom.value.trim():picker.value;
   if(!type)return;
   const target=group||addGroup();
   if(!Array.isArray(target.complexChildrenTypes))target.complexChildrenTypes=[];
   const child=type==="MakarovIJ70"?"Mag_IJ70_8Rnd":type==="CZ75"?"Mag_CZ75_15Rnd":"";
   const item=fixedGearItem(type);
   if(child)item.complexChildrenTypes=[fixedGearItem(child)];
   target.complexChildrenTypes.push(item);changed();drawSupplies();
  });
  add.disabled=true;
  function updatePicker(){custom.hidden=picker.value!=="custom";add.disabled=!picker.value||(!custom.hidden&&!custom.value.trim());}
  picker.addEventListener("change",updatePicker);custom.addEventListener("input",updatePicker);
  label.append(picker);row.append(label,add,custom);return row;
 }
 function draw(){drawSupplies();drawSlots();drawDetail();}
 const actions=el("div","form-actions");
 const save=idleButton("Сохранить комплект",()=>{
  data.name=name.value.trim();data.spawnWeight=weight.valueAsNumber;
  if(!data.name||!Number.isInteger(data.spawnWeight)||data.spawnWeight<1)return toast("Проверь название и вес.",true);
  if(enabled.checked&&!data.attachmentSlotItemSets.length&&!confirm("Набор не содержит надетых вещей. Включить его всё равно?"))return;
  const replaceOthers=enabled.checked&&!!exclusive?.checked;
  if(replaceOthers&&!confirm("Отключить другие списки выдачи в этой миссии? Их файлы останутся, а прежний список попадёт в резервную копию."))return;
  perform("gear",{text:JSON.stringify(data,null,2)+"\n",revision:v.revision,enabled:enabled.checked,exclusive:replaceOthers,gameplayRevision:v.gameplayRevision},"Комплект сохранён",()=>{gearDirty=false;return loadGear(navigating);});
 });
 save.classList.add("primary");actions.append(save,el("small","muted","Сохрани при остановленном сервере. Набор действует после запуска для новых персонажей, включая возрождение."));
 card.append(actions);draw();host.replaceChildren(card);renderServerState();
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
