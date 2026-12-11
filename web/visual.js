"use strict";
const gameplayLabels = {
 GeneralData:["Правила сервера"], PlayerData:["Персонаж"], WorldsData:["Климат и освещение"],
 BaseBuildingData:["Строительство"], HologramData:["Размещение постройки"], ConstructionData:["Сборка и разрушение"],
 UIData:["Интерфейс"], MapData:["Карта в игре"], VehicleData:["Транспорт"],
 StaminaData:["Выносливость"], ShockHandlingData:["Восстановление после шока"], MovementData:["Движение"],
 DrowningData:["Утопление"], WeaponObstructionData:["Оружие возле препятствий"], HitIndicationData:["Индикация попаданий"],
 version:["Версия формата", "Значение зависит от версии DayZ. Оставь исходное, если игра уже читает файл."],
 disableBaseDamage:["Отключить урон по базам"], disableContainerDamage:["Отключить урон по контейнерам"],
 disableRespawnDialog:["Пропускать окно возрождения"], disableRespawnInUnconsciousness:["Запретить возрождение без сознания"],
 disablePersonalLight:["Отключить личное освещение персонажа"],
 spawnGearPresetFiles:["Файлы стартовых наборов", "Пути к JSON относительно папки миссии. Готовый набор включается в разделе «Стартовый комплект»."],
 sprintStaminaModifierErc:["Расход выносливости при спринте стоя", "Множитель. 1 соответствует обычному расходу."],
 sprintStaminaModifierCro:["Расход выносливости при быстром беге в приседе", "Множитель. 1 соответствует обычному расходу."],
 staminaWeightLimitThreshold:["Вес без штрафа к выносливости, г"], staminaMax:["Максимум выносливости"],
 staminaKgToStaminaPercentPenalty:["Штраф к выносливости за лишний килограмм"], staminaMinCap:["Нижний предел запаса выносливости"],
 sprintSwimmingStaminaModifier:["Множитель расхода при быстром плавании"], sprintLadderStaminaModifier:["Множитель расхода на лестнице"],
 meleeStaminaModifier:["Множитель расхода в ближнем бою"], obstacleTraversalStaminaModifier:["Множитель расхода на преодоление препятствий"],
 holdBreathStaminaModifier:["Множитель расхода при задержке дыхания"],
 shockRefillSpeedConscious:["Восстановление от шока в сознании"], shockRefillSpeedUnconscious:["Восстановление от шока без сознания"],
 allowRefillSpeedModifier:["Применять модификаторы восстановления"],
 timeToStrafeJog:["Переход к движению вбок на бегу, с"], rotationSpeedJog:["Скорость разворота на бегу"],
 timeToSprint:["Переход к спринту, с"], timeToStrafeSprint:["Переход к движению вбок в спринте, с"],
 rotationSpeedSprint:["Скорость разворота в спринте"], allowStaminaAffectInertia:["Выносливость влияет на инерцию"],
 staminaDepletionSpeed:["Потеря выносливости под водой"], healthDepletionSpeed:["Потеря здоровья под водой"], shockDepletionSpeed:["Потеря сознания под водой"],
 staticMode:["Режим для неподвижных препятствий"], dynamicMode:["Режим для подвижных препятствий"],
 lightingConfig:["Режим освещения", "0 — стандартное освещение. 1 — более тёмная ночь."],
 environmentMinTemps:["Минимальная температура по месяцам, °C"], environmentMaxTemps:["Максимальная температура по месяцам, °C"],
 wetnessWeightModifiers:["Множители веса по степени намокания"], objectSpawnersArr:["Файлы дополнительных объектов"],
 disableIsCollidingBBoxCheck:["Разрешить пересечения с объектами"], disableIsCollidingPlayerCheck:["Игнорировать персонажей в месте установки"],
 disableIsClippingRoofCheck:["Разрешить пересечение с крышей"], disableIsBaseViableCheck:["Игнорировать проверку опоры"],
 disableIsCollidingGPlotCheck:["Игнорировать пересечение с грядкой"], disableIsCollidingAngleCheck:["Игнорировать ограничение наклона"],
 disableIsPlacementPermittedCheck:["Игнорировать запрет установки в отдельных местах"],
 disableHeightPlacementCheck:["Игнорировать ограничение высоты установки"], disableIsUnderwaterCheck:["Разрешить установку под водой"],
 disableIsInTerrainCheck:["Разрешить установку с заходом в грунт"], disableColdAreaBuildingCheck:["Разрешить строительство в холодной зоне"],
 disallowedTypesInUnderground:["Запрещённые наборы для строительства под землёй"],
 disablePerformRoofCheck:["Игнорировать крышу при сборке"], disableIsCollidingCheck:["Игнорировать пересечения при сборке"],
 disableDistanceCheck:["Игнорировать расстояние до постройки при сборке"], disableItemFalling:["Отключить падение частей при обрушении"],
 disableDropAttachmentsOnFall:["Отключить выпадение прикреплённых предметов при обрушении"], disableRefundMaterialsOnFall:["Отключить возврат материалов при обрушении"],
 use3DMap:["Использовать трёхмерную карту"], hitDirectionOverrideEnabled:["Использовать настройки индикации ниже"],
 hitDirectionBehaviour:["Поведение индикатора попадания"], hitDirectionStyle:["Стиль индикатора попадания"],
 hitDirectionIndicatorColorStr:["Цвет индикатора, ARGB"], hitDirectionMaxDuration:["Время показа индикатора, с"],
 hitDirectionBreakPointRelative:["Доля времени до затухания индикатора"], hitDirectionScatter:["Разброс направления индикатора"],
 hitIndicationPostProcessEnabled:["Показывать экранный эффект урона"],
 ignoreMapOwnership:["Открывать карту без предмета «Карта»", "Разрешает открыть карту в игре, даже если её нет в инвентаре."],
 ignoreNavItemsOwnership:["Показывать навигацию без GPS и компаса"], displayPlayerPosition:["Показывать себя на карте"],
 displayNavInfo:["Показывать навигационные данные на карте"],
 carDecayMultiplier:["Множитель износа автомобилей"], boatDecayMultiplier:["Множитель износа лодок"],
 motorbikeDecayMultiplier:["Множитель износа мотоциклов"],
 canDetachAttachedCarWheels:["Разрешить снимать колёса автомобилей"], canDamageAttachedCarWheels:["Разрешить повреждать колёса автомобилей"],
 canDetachAttachedBikeWheels:["Разрешить снимать колёса мотоциклов"], canDamageAttachedBikeWheels:["Разрешить повреждать колёса мотоциклов"],
};
const globalLabels = {
 AnimalMaxCount:["Лимит животных"], ZombieMaxCount:["Лимит заражённых"],
 CleanupAvoidance:["Радиус блокировки уборки рядом с игроком, м"], LootSpawnAvoidance:["Радиус блокировки появления лута рядом с игроком, м"],
 CleanupLifetimeDeadAnimal:["Время до уборки туши животного, с"], CleanupLifetimeDeadInfected:["Время до уборки тела заражённого, с"],
 CleanupLifetimeDeadPlayer:["Время до уборки тела игрока, с"], CleanupLifetimeDefault:["Время до уборки разрушенных объектов без своего таймера, с"],
 CleanupLifetimeLimit:["Лимит предметов при уборке"], CleanupLifetimeRuined:["Время до уборки разрушенного предмета, с"],
 FlagRefreshFrequency:["Интервал обновления построек флагом, с"], FlagRefreshMaxDuration:["Время действия поднятого флага, с"],
 FoodDecay:["Порча еды", "1 — включена, 0 — выключена."], IdleModeCountdown:["Задержка до режима простоя, с"],
 IdleModeStartup:["Запуск в режиме простоя", "1 — включено, 0 — выключено."], WorldWetTempUpdate:["Обновлять температуру и влажность объектов", "1 — включено, 0 — выключено."],
 InitialSpawn:["Начальное заполнение экономики, %"], LootDamageMax:["Максимальное повреждение лута", "Доля от 0 до 1."],
 LootDamageMin:["Минимальное повреждение лута", "Доля от 0 до 1."], LootProxyPlacement:["Размещать лут в позициях моделей"],
 RespawnAttempt:["Попыток разместить предмет за цикл"], RespawnLimit:["Лимит создаваемых предметов за цикл"],
 RespawnTypes:["Лимит типов создаваемых предметов за цикл"], RestartSpawn:["Пополнение при перезапуске"],
 SpawnInitial:["Циклов первоначального заполнения"], TimeHopping:["Ожидание при смене сервера, с"],
 TimeLogin:["Ожидание при входе, с"], TimeLogout:["Ожидание при выходе, с"], TimePenalty:["Дополнительное время ожидания, с"],
 ZoneSpawnDist:["Дистанция активации зон событий, м"],
};
const xmlLabels = {
 name:["Имя в конфиге"], type:["Тип"], item:["Предмет"], hoarder:["Контейнер для хранения"],
 attachments:["Установленные обвесы"], cargo:["Предметы внутри"], attachmentsPreset:["Пресет обвесов"], cargoPreset:["Пресет содержимого"],
 flags:["Правила события"], children:["Варианты события"], child:["Вариант"], usage:["Назначение зоны"], value:["Значение"],
 nominal:["Целевое количество"], min:["Минимум"], max:["Максимум"], lifetime:["Время жизни, с"], restock:["Интервал пополнения, с"],
 saferadius:["Радиус безопасности, м"], distanceradius:["Расстояние между событиями, м"], cleanupradius:["Радиус очистки, м"],
 position:["Тип размещения"], limit:["Схема лимитов"], active:["Событие включено", "1 — включено, 0 — выключено."],
 deletable:["Экономика может удалять событие"], init_random:["Случайное количество при запуске"], remove_damaged:["Убирать повреждённые объекты"],
 lootmax:["Максимум лута"], lootmin:["Минимум лута"],
 overcast:["Облачность"], fog:["Туман"], rain:["Дождь"], snowfall:["Снег"], windMagnitude:["Сила ветра"], windDirection:["Направление ветра"],
 current:["При старте"], limits:["Пределы"], timelimits:["Пределы длительности, с"], changelimits:["Пределы изменения"],
 thresholds:["Условия появления осадков"], actual:["Начальное значение"], time:["Переход, с"], duration:["Длительность, с"],
 enable:["Использовать настройки", "1 — включено, 0 — выключено."], reset:["Сбросить сохранённую погоду при запуске"],
};
const presetLabels = {
 foodHermit:"Еда · отшельники", foodVillage:"Еда · деревни", foodCity:"Еда · города", foodArmy:"Еда · военные",
 toolsFarm:"Инструменты · фермы", toolsVillage:"Инструменты · деревни", toolsCity:"Инструменты · города",
 toolsMedic:"Предметы · медицина", toolsPolice:"Предметы · полиция", toolsHunter:"Предметы · охота",
 toolsIndustrial:"Инструменты · промзоны", toolsArmy:"Инструменты · военные",
};
const gearLabels = {
 name:["Название"], itemType:["Класс предмета"], spawnWeight:["Вес выбора", "При нескольких вариантах больший вес даёт более частый выбор."],
 quickBarSlot:["Ячейка быстрого доступа", "0 — первая ячейка, −1 — без назначения."], attributes:["Состояние и наполнение"],
 healthMin:["Минимальное состояние", "Доля от 0 до 1. 1 — целый предмет."], healthMax:["Максимальное состояние"],
 quantityMin:["Минимальное наполнение", "Доля от 0 до 1. Для магазина это доля патронов от ёмкости."], quantityMax:["Максимальное наполнение"],
 simpleChildrenTypes:["Обычные вложенные предметы"], complexChildrenTypes:["Вложенные предметы с настройками"],
 simpleChildrenUseDefaultAttributes:["Использовать стандартное состояние обычных предметов"],
};
const monthLabels = ["Январь","Февраль","Март","Апрель","Май","Июнь","Июль","Август","Сентябрь","Октябрь","Ноябрь","Декабрь"];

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
   renderJSON(data,content,()=>change(JSON.stringify(data,null,2)+"\n"),gameplayLabels);
  }else{
   const xml=new DOMParser().parseFromString(raw.value,"application/xml");
   if(xml.querySelector("parsererror"))throw Error("Некорректный XML");
   const update=()=>change(new XMLSerializer().serializeToString(xml));
   if(doc.id==="weather")renderWeather(xml,content,update);
   else if(["eventspawns","playerspawns"].includes(doc.id))renderPositions(xml,content,update,doc.terrain,doc.id);
   else renderXML(xml,content,update,doc.id);
  }
 }
 try{draw();}catch(e){content.append(el("p","notice",e.message));}
 host.replaceChildren(card);renderServerState();
}
function editValue(parent,label,value,callback,help){
 const wrap=el("label","visual-value"),title=el("span","visual-value-title",label);
 if(help)title.append(el("small","field-help",help));
 wrap.append(title);
 const input=el("input");input.type=typeof value==="boolean"?"checkbox":typeof value==="number"?"number":"text";
 if(input.type==="checkbox")input.checked=value;else input.value=value;
 if(input.type==="number")input.step="any";
 input.addEventListener("change",()=>{if(input.type==="number"&&!Number.isFinite(input.valueAsNumber))return;callback(input.type==="checkbox"?input.checked:input.type==="number"?input.valueAsNumber:input.value);});
 wrap.append(input);parent.append(wrap);return input;
}
function renderJSON(obj,host,update,labels={},section=""){
 for(const [key,value] of Object.entries(obj)){
  const month=section==="environmentMinTemps"||section==="environmentMaxTemps";
  const [label,help]=(Object.hasOwn(labels,key)&&labels[key])||(Array.isArray(obj)?[month?monthLabels[Number(key)]:`Позиция ${Number(key)+1}`]:[key]);
  if(value!==null&&typeof value==="object"){
   const group=el("details","visual-group");group.open=!Array.isArray(value)&&section!=="";group.append(el("summary","",label));if(help)group.append(el("p","field-help",help));renderJSON(value,group,update,labels,key);host.append(group);
  }else if(value!==null)editValue(host,label,value,v=>{obj[key]=v;update();},help);
 }
}
function renderXML(xml,host,update,kind){
 const root=xml.documentElement,rows=Array.from(root.children),search=el("input");search.type="search";search.placeholder="Поиск записи по имени";
 const list=el("div","visual-records"),editor=el("div","visual-record-editor"),layout=el("div","editor-split");
 layout.append(list,editor);host.append(search,layout);
 function recordTitle(node){
  const name=node.getAttribute("name");
  return (kind==="globals"&&globalLabels[name]?.[0])||(kind==="presets"&&Object.hasOwn(presetLabels,name)&&presetLabels[name])||name||xmlLabels[node.nodeName]?.[0]||node.nodeName;
 }
 function show(node){
  const name=node.getAttribute("name");
  editor.replaceChildren(el("h3","",recordTitle(node)));
  if(name&&name!==recordTitle(node))editor.append(el("code","muted",name));
  if(kind==="attachments")editor.append(el("p","field-help","Обвесы устанавливаются на предмет. Содержимое кладётся внутрь, если предмет выступает контейнером."));
  function fields(n,parent,depth){
   for(const a of Array.from(n.attributes)){
    const label=a.name==="chance"?(n.nodeName==="item"?["Вес выбора предмета","Больше вес — чаще выбирается этот предмет среди вариантов."]:["Шанс выпадения группы","От 0 до 1. 0 — никогда, 1 — всегда."]):
     kind==="globals"&&a.name==="value"?["Значение",globalLabels[name]?.[1]]:xmlLabels[a.name]||[a.name];
    if(kind==="globals"&&a.name==="type"){
     parent.append(el("p","field-help",`Формат значения — ${["целое число","дробное число","текст"][a.value]||a.value}.`));
     continue;
    }
    const numeric=/^-?\d+(\.\d+)?$/.test(a.value)&&a.name!=="name"&&!(kind==="globals"&&n.getAttribute("type")==="2");
    editValue(parent,label[0],numeric?Number(a.value):a.value,v=>{n.setAttribute(a.name,String(v));update();},label[1]);
   }
   if(!n.children.length&&n.textContent.trim()){
    const s=n.textContent.trim(),[label,help]=xmlLabels[n.nodeName]||["Значение"];editValue(parent,label,/^-?\d+(\.\d+)?$/.test(s)?Number(s):s,v=>{n.textContent=String(v);update();},help);
   }
   for(const child of Array.from(n.children)){
    const [label,help]=xmlLabels[child.nodeName]||[child.nodeName];
    if(!child.children.length&&!child.attributes.length&&child.textContent.trim()){
     fields(child,parent,depth+1);
     continue;
    }
    const section=el("details","visual-group");section.open=depth<1;section.append(el("summary","",[label,child.getAttribute("name")||child.getAttribute("chance")].filter(Boolean).join(" · ")));if(help)section.append(el("p","field-help",help));fields(child,section,depth+1);parent.append(section);
   }
  }
  fields(node,editor,0);
 }
 function filter(){const q=search.value.toLowerCase();const found=rows.filter(n=>[recordTitle(n),n.nodeName,n.getAttribute("name")].join(" ").toLowerCase().includes(q));list.replaceChildren(...found.slice(0,250).map(n=>control(recordTitle(n),"record-button",()=>show(n))));if(found.length>250)list.append(el("small","muted","Уточни поиск: показаны первые 250."));}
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
const chernarusPlaces = [
 [6770,2520,"Черногорск"], [10450,2250,"Электрозаводск"], [12670,9700,"Березино"],
 [4530,10250,"Северо-западный аэродром"], [8390,12750,"Североград"], [11510,14430,"Новодмитровск"],
 [13930,13260,"Светлоярск"], [2720,5300,"Зеленогорск"], [4450,2420,"Балота"], [1720,13970,"Тисы"],
 [9620,8830,"Горка"], [5800,10070,"Кабанино"], [8690,6550,"Гуглово"], [6590,6070,"Вышное"],
];
const spawnSections = {fresh:"Новые персонажи",hop:"Переход с другого сервера",travel:"Переход между картами"};
function renderPositions(xml,host,update,terrain,kind){
 const namespace="http://www.w3.org/2000/svg";
 function graphic(tag, attrs){
  const node=document.createElementNS(namespace,tag);
  for(const [key,value] of Object.entries(attrs))node.setAttribute(key,value);
  return node;
 }
 const players=kind==="playerspawns", chernarus=terrain==="chernarusplus";
 const nodes=Array.from(xml.querySelectorAll("[x][z]")).filter(n=>["x","z"].every(axis=>n.getAttribute(axis).trim()&&Number.isFinite(Number(n.getAttribute(axis)))));
 const points=nodes.map((node,id)=>{
  const section=players?node.closest("fresh,hop,travel")?.nodeName:"";
  const group=node.parentElement?.getAttribute("name")||node.nodeName;
  return {node,id,group,filter:players?(spawnSections[section]||section||"Другие точки"):group};
 });
 if(!points.length){host.append(el("p","notice","В файле нет точек с координатами X и Z."));return;}
 const values=axis=>nodes.map(n=>Number(n.getAttribute(axis)));
 const x=values("x"),z=values("z");
 const minX=chernarus?0:Math.min(0,...x),minZ=chernarus?0:Math.min(0,...z);
 const span=chernarus?15360:Math.max(Math.max(1,...x)-minX,Math.max(1,...z)-minZ);
 const size=600;
 function project(x,z){return [(x-minX)/span*size,(1-(z-minZ)/span)*size];}
 const clamp=(n,min,max)=>Math.max(min,Math.min(max,n));
 let view={x:0,y:0,size},selected=null,placing=false,gesture=null;
 const split=el("div","map-editor"),canvas=el("div","map-surface"),panel=el("div","visual-record-editor");
 const title=chernarus?"Чернарусь · спутниковая карта":"Координаты миссии";
 const map=graphic("svg",{viewBox:`0 0 ${size} ${size}`,role:"img","aria-label":title});
 map.classList.add("coordinate-map");
 if(chernarus){
  const raster=graphic("image",{href:"/chernarusplus.webp",width:size,height:size});
  raster.addEventListener("error",()=>details.textContent="Спутниковый слой не загрузился. Координаты доступны на сетке.");
  map.append(raster);
 }
 const grid=graphic("g",{class:"map-grid"});
 for(let tick=size/8;tick<size;tick+=size/8){
  grid.append(graphic("path",{d:`M${tick} 0v${size}M0 ${tick}h${size}`}));
 }
 map.append(grid);
 const labels=graphic("g",{class:"map-labels"}),markers=graphic("g",{class:"map-markers"});
 map.append(markers,labels);
 const filter=el("select"), pointPicker=el("select"), message=el("p","field-help");
 const filterLabel=el("label","map-control",players?"Категория точек":"Событие");
 const pointLabel=el("label","map-control","Точка");
 filter.setAttribute("aria-label",filterLabel.textContent);pointPicker.setAttribute("aria-label",pointLabel.textContent);
 const place=control("Перенести точку на карте","",()=>setPlacing(!placing));
 const filters=[...new Set(points.map(point=>point.filter))].sort((a,b)=>a.localeCompare(b,"ru"));
 function option(value,label){const node=el("option","",label);node.value=value;return node;}
 filter.append(option("","Все точки"),...filters.map(name=>option(name,name)));filterLabel.append(filter);pointLabel.append(pointPicker);
 const controls=el("div","map-controls");
 const zoomIn=control("+","",()=>zoom(1.5)),zoomOut=control("−","",()=>zoom(1/1.5));
 zoomIn.setAttribute("aria-label","Приблизить карту");zoomOut.setAttribute("aria-label","Отдалить карту");
 controls.append(zoomIn,zoomOut,control("Вся карта","",()=>setView(0,0,size)));
 canvas.append(map,controls,el("span","map-north","↑ Север"));
 const details=el("p","field-help",chernarus?"Прокрути колёсико для масштаба. Перетаскивай карту мышью. Клик по точке открывает координаты.":"Для этой миссии доступна сетка координат. Выбери точку на сетке или из списка.");
 const mapColumn=el("div","map-column");mapColumn.append(el("h3","",title),canvas,details);
 if(chernarus){
  const credit=el("a","map-credit","Карта © Bohemia Interactive · ADPL-SA");
  credit.href="https://github.com/BohemiaInteractive/DayZ-Central-Economy/tree/master/CETool/ChernarusPlus";
  credit.target="_blank";credit.rel="noopener noreferrer";
  mapColumn.append(credit);
 }
 const editor=el("div","visual-record-editor");panel.append(filterLabel,pointLabel,editor,place,message);
 split.append(mapColumn,panel);host.append(split);
 function visible(){return points.filter(p=>!filter.value||p.filter===filter.value);}
 function mapXY(point){return project(Number(point.node.getAttribute("x")),Number(point.node.getAttribute("z")));}
 function redraw(){
  const scale=view.size/size;
  const ordered=visible().filter(p=>p!==selected);
  if(selected)ordered.push(selected);
  markers.replaceChildren(...ordered.map(point=>{
   const [cx,cy]=mapXY(point);
   const marker=graphic("circle",{cx,cy,r:(point===selected?6:3.6)*scale,"data-point":point.id});
   marker.classList.add(point===selected?"selected-point":"map-point");
   return marker;
  }));
  if(chernarus)labels.replaceChildren(...chernarusPlaces.map(([x,z,name])=>{
   const [px,py]=project(x,z);
   const label=graphic("text",{x:px,y:py-7*scale,"font-size":12*scale});
   label.textContent=name;
   return label;
  }));
 }
 function setView(x,y,extent){
  view={x:clamp(x,0,size-extent),y:clamp(y,0,size-extent),size:extent};
  map.setAttribute("viewBox",`${view.x} ${view.y} ${view.size} ${view.size}`);
  zoomIn.disabled=extent<=size/12;zoomOut.disabled=extent>=size;
  redraw();
 }
 function zoom(factor,relativeX=.5,relativeY=.5){
  const extent=clamp(view.size/factor,size/12,size);
  setView(view.x+relativeX*(view.size-extent),view.y+relativeY*(view.size-extent),extent);
 }
 function setPlacing(value){
  placing=value;
  place.classList.toggle("selected",value);place.setAttribute("aria-pressed",value);
  map.classList.toggle("placing-point",value);
  message.textContent=value?"Кликни в новом месте. После переноса нажми «Сохранить».":"Координаты можно ввести вручную или перенести точку на карте.";
 }
 function select(point,focus=false){
  selected=point;pointPicker.value=String(point.id);setPlacing(false);
  editor.replaceChildren(el("h3","",point.group));
  const axes={x:"X · восток, м",z:"Z · север, м",a:"Угол поворота, °",y:"Y · высота, м"};
  for(const [key,label] of Object.entries(axes)){
   if(point.node.hasAttribute(key))editValue(editor,label,Number(point.node.getAttribute(key)),v=>{
    point.node.setAttribute(key,String(v));
    pointPicker.selectedOptions[0].textContent=pointLabelText(point);
    update();redraw();
   });
  }
  if(focus){const [x,y]=mapXY(point);setView(x-view.size/2,y-view.size/2,view.size);}
  else redraw();
 }
 function pointLabelText(point){
  const x = Math.round(Number(point.node.getAttribute("x")));
  const z = Math.round(Number(point.node.getAttribute("z")));
  return `${point.group} · ${x}, ${z}`;
 }
 function filterPoints(){
  const available=visible();
  pointPicker.replaceChildren(...available.map(point=>option(String(point.id),pointLabelText(point))));
  select(available.includes(selected)?selected:available[0]);
 }
 filter.addEventListener("change",filterPoints);
 pointPicker.addEventListener("change",()=>select(points[Number(pointPicker.value)],true));
 function relativePosition(e){
  const rect=map.getBoundingClientRect();
  return [(e.clientX-rect.left)/rect.width,(e.clientY-rect.top)/rect.height];
 }
 map.addEventListener("wheel",e=>{e.preventDefault();zoom(e.deltaY<0?1.25:.8,...relativePosition(e));},{passive:false});
 map.addEventListener("pointerdown",e=>{
  if(e.button!==0)return;
  e.preventDefault();
  gesture={id:e.pointerId,x:e.clientX,y:e.clientY,view:{...view},point:e.target.dataset.point,dragged:false};
  map.setPointerCapture(e.pointerId);
 });
 map.addEventListener("pointermove",e=>{
  if(gesture?.id!==e.pointerId)return;
  const dx=e.clientX-gesture.x,dy=e.clientY-gesture.y;
  if(!gesture.dragged&&Math.hypot(dx,dy)<5)return;
  gesture.dragged=true;
  const ratio=gesture.view.size/map.getBoundingClientRect().width;
  setView(gesture.view.x-dx*ratio,gesture.view.y-dy*ratio,gesture.view.size);
 });
 map.addEventListener("pointerup",e=>{
  if(gesture?.id!==e.pointerId)return;
  const {point,dragged}=gesture;gesture=null;
  if(dragged)return;
  if(placing){
   const [rx,ry]=relativePosition(e);
   const x=minX+(view.x+clamp(rx,0,1)*view.size)/size*span;
   const z=minZ+(1-(view.y+clamp(ry,0,1)*view.size)/size)*span;
   selected.node.setAttribute("x",x.toFixed(2));selected.node.setAttribute("z",z.toFixed(2));
   update();filterPoints();
  }else if(point!==undefined)select(points[Number(point)]);
 });
 map.addEventListener("pointercancel",()=>gesture=null);
 setView(0,0,size);filterPoints();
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
