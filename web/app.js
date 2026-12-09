"use strict";

const $ = (id) => document.getElementById(id);
const pages = new Set(["overview", "setup", "server", "mods", "world", "loot", "logs", "backups", "visual", "diagnostics", "gear"]);
let session;
let state = {};
let currentPage = "";
let navigating = 0;
let lootRequest = 0;
let toastTimer;
let lootTimer;
let selectedLoot;
let selectedPatrol;
let busy = false;

function el(tag, className = "", text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function control(text, className = "", handler) {
  const node = el("button", ("button " + className).trim(), text);
  node.type = "button";
  if (handler) node.addEventListener("click", handler);
  return node;
}

async function api(path, body) {
  const options = {};
  if (body !== undefined) {
    options.method = "POST";
    options.headers = { "Content-Type": "application/json", "X-Panel-Session": session };
    options.body = JSON.stringify(body);
  }
  const response = await fetch("/api/" + path, options);
  const isJSON = response.headers.get("content-type")?.includes("application/json");
  const payload = isJSON ? await response.json() : null;
  if (!response.ok) throw new Error(payload?.error || "Ошибка сервера панели (" + response.status + ")");
  return payload;
}

function toast(message, error = false) {
  const target = $("toast");
  target.textContent = message;
  target.classList.toggle("error", error);
  target.hidden = false;
  window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => { target.hidden = true; }, error ? 8000 : 3600);
}

async function perform(path, payload, success, after) {
  if (busy) return;
  busy = true;
  renderServerState();
  try {
    await api(path, payload);
    if (path !== "quit") await refreshState();
    if (after) await after();
    if (success) toast(success);
  } catch (error) {
    toast(error.message, true);
  } finally {
    busy = false;
    renderServerState();
  }
}

function updateList(host, events, limit) {
  const selection = events.slice(-limit).reverse();
  if (host.dataset.source === JSON.stringify(selection)) return;
  host.dataset.source = JSON.stringify(selection);
  if (selection.length === 0) {
    host.replaceChildren(el("li", "muted", "Пока нет событий."));
    return;
  }
  host.replaceChildren(...selection.map((line) => {
    const row = el("li");
    row.append(el("time", "", line.slice(0, 8)), el("span", "", line.slice(10)));
    return row;
  }));
}

function durations(s) {
  const minutes = Math.floor(s / 60);
  if (minutes > 59) return Math.floor(minutes / 60) + " ч " + minutes % 60 + " мин";
  if (minutes) return minutes + " мин " + s % 60 + " с";
  return s + " с";
}

function renderServerState() {
  const status = $("header-status");
  status.className = "status " + (state.running ? "live" : state.portBusy ? "warn" : "neutral");
  status.lastElementChild.textContent = !state.configured ? "Не настроено" :
    state.running ? "Запущен" : state.portBusy ? "Порт занят" : "Остановлен";
  $("host-name").textContent = state.hostname || "Сервер DayZ";
  $("host-mission").textContent = state.mission?.replace(/^dayzOffline\./, "") || "DayZ";
  $("endpoint").textContent = "127.0.0.1:" + (state.port || 2302);
  $("slots").textContent = state.slots || "—";
  $("mods-count").textContent = state.mods ?? "—";
  $("uptime").textContent = state.running ? durations(state.uptime) : "—";
  $("server-pid").textContent = state.running ? "PID " + state.pid : "Для запуска из панели";
  $("start-button").disabled = !!(busy || state.running || state.portBusy || !state.configured);
  $("stop-button").disabled = !!(busy || !state.running);
  $("restart-button").disabled = !!(busy || !state.running);
  $("quit-button").disabled = !!(busy || state.running);
  $("port-notice").hidden = !state.portBusy;
  document.querySelectorAll("[data-idle]").forEach((item) => {
    item.disabled = !!(busy || state.running || state.portBusy || item.dataset.blocked === "1");
  });
  document.querySelectorAll(".navigation a").forEach((link) => {
    const active = link.hash === "#" + currentPage;
    if (active) link.setAttribute("aria-current", "page");
    else link.removeAttribute("aria-current");
  });
  updateList($("recent-events"), state.events || [], 5);
}

async function refreshState() {
  state = await api("state");
  renderServerState();
}

function switchPage() {
  let name = location.hash.slice(1) || "overview";
  if (!pages.has(name)) name = "overview";
  if (!state.configured) name = "setup";
  if(currentPage==="visual"&&name!=="visual"&&typeof visualDirty!=="undefined"&&visualDirty){
    if(!askDiscard()){history.replaceState(null,"","#visual");return;}
    visualDirty=false;
  }
  if(currentPage==="gear"&&name!=="gear"&&typeof gearDirty!=="undefined"&&gearDirty){
    if(!confirm("Несохранённый комплект будет потерян. Продолжить?")){history.replaceState(null,"","#gear");return;}
    gearDirty=false;
  }
  currentPage = name;
  const marker = ++navigating;
  document.querySelectorAll(".page").forEach((page) => { page.hidden = page.id !== "page-" + name; });
  if (name === "setup") $("setup-root").value = state.root || state.pathHint || "";
  const loads = {
    server: () => loadSettings(name, marker),
    world: () => loadSettings(name, marker),
    mods: () => loadMods(marker),
    loot: () => loadLoot(marker),
    logs: () => loadLogs(marker),
    backups: () => loadBackups(marker),
    visual: () => loadVisual(marker),
    gear: () => loadGear(marker),
  };
  if (loads[name]) loads[name]().catch((error) => toast(error.message, true));
  renderServerState();
}

function field(parent, name, labelText, type, value, options = {}) {
  const label = el("label", type === "checkbox" ? "switch" : "");
  const input = el("input");
  input.name = name;
  input.type = type;
  const title = el("span", "", labelText);
  if (type === "checkbox") {
    input.checked = !!value;
    label.append(input, title);
  } else {
    input.value = value ?? "";
    label.append(title, input);
  }
  Object.entries(options).forEach(([key, data]) => { input[key] = data; });
  parent.append(label);
  return input;
}

function settingsCard(root, title, section, source, fields, help) {
  const form = el("form", "card form-card");
  form.append(el("h2", "", title));
  if (help) form.append(el("p", "field-help", help));
  const grid = el("div", "field-grid");
  form.append(grid);
  const inputs = fields.map(([name, label, type, options]) =>
    field(grid, name, label, type, source[name], options)
  );
  const actions = el("div", "form-actions");
  const save = control("Сохранить", "primary");
  save.type = "submit";
  save.dataset.idle = "1";
  actions.append(save, el("small", "muted", "Правки сохраняются на остановленном сервере."));
  form.append(actions);
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const values = {};
    for (const input of inputs) {
      if (input.type === "number" && input.value === "") continue;
      const value = input.type === "checkbox" ? input.checked : input.type === "number" ? input.valueAsNumber : input.value;
      if (value !== source[input.name]) values[input.name] = value;
    }
    if (Object.keys(values).length === 0) return toast("Параметры уже сохранены.");
    perform("settings", {section, values}, "Настройки сохранены", () => loadSettings(currentPage, navigating));
  });
  root.append(form);
}

async function loadSettings(name, marker) {
  const data = await api("settings");
  if (marker !== navigating) return;
  if (name === "server") {
    const holder = $("server-form-content");
    holder.replaceChildren();
    settingsCard(holder, "Основное", "server", data.server, [
      ["hostname", "Название сервера", "text", {required: true, maxLength: 255}],
      ["password", "Пароль входа", "password", {maxLength: 100}],
      ["maxPlayers", "Слоты игроков", "number", {min: 1, max: 255}],
      ["port", "Игровой порт", "number", {min: 1, max: 65535}],
      ["serverTimeAcceleration", "Ускорение времени", "number", {min: 0, max: 24, step: 0.1}],
      ["serverNightTimeAcceleration", "Ускорение ночи", "number", {min: 0, max: 64, step: 0.1}],
      ["thirdPerson", "Вид от третьего лица", "checkbox"],
    ]);
  } else {
    const holder = $("world-form-content");
    holder.replaceChildren();
    settingsCard(holder, "Таймеры и лимиты", "world", data.world, [
      ["TimeLogin", "Вход, секунды", "number", {min: 0, max: 65536}],
      ["TimeLogout", "Выход, секунды", "number", {min: 0, max: 65536}],
      ["ZombieMaxCount", "Общий лимит заражённых", "number", {min: 0, max: 100000}],
      ["AnimalMaxCount", "Общий лимит животных", "number", {min: 0, max: 100000}],
    ]);
    if (data.paths.gameplay) settingsCard(holder, "Карта", "world", data.world, [
      ["ignoreMapOwnership", "Открывать карту по M без предмета", "checkbox"],
      ["ignoreNavItemsOwnership", "Подсказки без GPS и компаса", "checkbox"],
      ["displayPlayerPosition", "Показывать мою позицию", "checkbox"],
    ], "Сохранение изменений включает cfggameplay.json на сервере.");
    if (data.paths.ai) settingsCard(holder, "Expansion AI", "ai", data.ai, [
      ["AccuracyMin", "Минимальная точность", "number", {min: 0, max: 1, step: 0.01}],
      ["AccuracyMax", "Максимальная точность", "number", {min: 0, max: 1, step: 0.01}],
      ["ThreatDistanceLimit", "Дальность реагирования, м", "number", {min: 0, max: 10000, step: 1}],
      ["DamageMultiplier", "Множитель урона", "number", {min: 0, max: 100, step: 0.01}],
    ], "Общие значения. Отдельный патруль может задавать свои.");
    else holder.append(el("p", "notice", "AISettings.json появится после первого запуска Expansion AI."));
    if (data.paths.patrols) await loadPatrols(holder, marker);
  }
  renderServerState();
}

async function loadPatrols(holder, marker) {
  try {
    const data = await api("patrols");
    if (marker !== navigating) return;
    const rows = data.rows.map((patrol) => {
      const row = el("tr");
      row.append(titledCell(patrol.name, patrol.location), el("td","",patrol.faction || "—"),
        el("td","",String(patrol.count)), el("td","",(patrol.chance * 100).toLocaleString("ru") + "%"));
      const actions = el("td");
      actions.append(idleButton("Редактировать", () => {
        selectedPatrol = {revision:data.revision,index:patrol.index};
        $("patrol-title").textContent = patrol.name;
        $("patrol-form").elements.count.value = patrol.count;
        $("patrol-form").elements.chance.value = Math.round(patrol.chance * 10000) / 100;
        $("patrol-dialog").showModal();
      }));
      row.append(actions);
      return row;
    });
    holder.append(tableCard("Патрули",["Патруль","Фракция","Группа","Вероятность",""],rows,"В файле пока нет патрулей."));
  } catch (error) {
    if (marker === navigating) holder.append(el("p", "notice warning", error.message));
  }
}

function tableCard(title, headers, rows, empty) {
  const card = el("section", "card table-card");
  const header = el("div", "card-heading");
  header.append(el("h2", "", title));
  card.append(header);
  if (!rows.length) {
    card.append(el("p", "empty", empty));
    return card;
  }
  const scroll = el("div", "table-scroll");
  const table = el("table");
  const head = el("thead");
  const headRow = el("tr");
  headers.forEach((text) => headRow.append(el("th", "", text)));
  head.append(headRow);
  const body = el("tbody");
  body.append(...rows);
  table.append(head,body);
  scroll.append(table);
  card.append(scroll);
  return card;
}

function titledCell(title, caption) {
  const node = el("td");
  node.append(el("span","mod-name",title),el("code","mod-path",caption));
  return node;
}

function idleButton(text, handler, blocked = false) {
  const button = control(text, "small", handler);
  button.dataset.idle = "1";
  button.dataset.blocked = blocked ? "1" : "0";
  return button;
}

async function loadMods(marker) {
  const data = await api("mods");
  if (marker !== navigating) return;
  const holder = $("mods-content");
  const enabledCount = data.installed.filter((m) => m.enabled).length;
  const refresh = () => loadMods(navigating);
  const save = (payload, success) => perform("mods",payload,success,refresh);
  const installed = data.installed.map((m, index) => {
    const row = el("tr");
    row.append(titledCell(m.title, m.name), el("td", m.pbo ? "" : "muted", String(m.pbo)), el("td", "", m.enabled ? "Включён" : "Выключен"));
    const actions = el("td");
    const buttons = el("div", "row-actions");
    buttons.append(idleButton(m.enabled ? "Выключить" : "Включить",
      () => save({action:"toggle",name:m.name,enabled:!m.enabled}, "Список запуска обновлён"), !m.pbo && !m.enabled));
    if (m.enabled) {
      const up = idleButton("↑", () => save({action:"move",name:m.name,direction:"up"}, "Порядок обновлён"), index === 0);
      const down = idleButton("↓", () => save({action:"move",name:m.name,direction:"down"}, "Порядок обновлён"), index >= enabledCount - 1);
      up.setAttribute("aria-label","Поднять " + m.title);
      down.setAttribute("aria-label","Опустить " + m.title);
      buttons.append(up,down);
    }
    actions.append(buttons);
    row.append(actions);
    return row;
  });
  const available = data.available.map((m) => {
    const row = el("tr");
    row.append(titledCell(m.title, m.id),el("td","",String(m.pbo)),el("td","",m.installed || "—"));
    const actions = el("td");
    actions.append(idleButton(m.installed ? "Обновить файлы" : "Установить",
      () => save({action:"install",id:m.id},"Файлы мода готовы. Проверь список запуска.")));
    row.append(actions);
    return row;
  });
  const workshop = tableCard("Моды из Workshop",["Мод","PBO","На сервере",""],available,
    "Скачай моды через Steam или укажи папку Workshop в настройках.");
  for (const path of data.paths) workshop.append(el("p","source-info",path));
  holder.replaceChildren(
    tableCard("На сервере", ["Мод", "PBO", "Статус", ""], installed, "Серверные папки модов пока не найдены."),
    workshop
  );
  renderServerState();
}

async function loadLoot(marker) {
  const request = ++lootRequest;
  const data = await api("loot?q=" + encodeURIComponent($("loot-search").value));
  if (marker !== navigating || request !== lootRequest) return;
  $("loot-matches").textContent = data.rows.length + " из " + data.matches;
  $("loot-rows").replaceChildren(...data.rows.map((row) => {
    const tr = el("tr");
    [row.name, row.category.name || "—", row.nominal, row.minimum, row.lifetime, row.restock]
      .forEach((value) => tr.append(el("td", "", String(value))));
    const action = el("td");
    action.append(idleButton("Редактировать", () => {
      selectedLoot = row.name;
      $("loot-title").textContent = row.name;
      for (const key of ["nominal", "minimum", "lifetime", "restock"]) $("loot-form").elements[key].value = row[key];
      $("loot-dialog").showModal();
    }));
    tr.append(action);
    return tr;
  }));
  renderServerState();
}

async function loadLogs(marker) {
  const data = await api("logs");
  if (marker !== navigating) return;
  updateList($("log-events"),data.events || [],40);
  $("log-path").textContent = data.path;
  $("log-tail").textContent = data.tail || "Журнал DayZ пока не найден. Запусти сервер из панели, чтобы записать диагностические сообщения.";
}

async function loadBackups(marker) {
  const data = await api("backups");
  if (marker !== navigating) return;
  const card = el("section","card");
  if (data.length === 0) card.append(el("p","empty","Копий пока нет."));
  for (const backup of data) {
    const row = el("div","backup-row");
    const body = el("div");
    body.append(el("strong","",backup.label));
    const details = el("details");
    details.append(el("summary","",new Date(backup.at).toLocaleString("ru") + " · файлов: " + backup.files.length));
    const names = el("ul");
    for (const name of backup.files) names.append(el("li","",name));
    details.append(names);
    body.append(details);
    row.append(body,idleButton("Восстановить",() => {
      if (confirm("Восстановить эти конфиги? Панель сохранит текущие файлы перед заменой.")) {
        perform("backups",{action:"restore",id:backup.id},"Копия восстановлена",() => loadBackups(navigating));
      }
    }));
    card.append(row);
  }
  $("backups-content").replaceChildren(card);
  renderServerState();
}

for (const action of ["start", "stop", "restart"]) {
  $(action+"-button").addEventListener("click", () => perform("server", {action}, "",
    () => { if (currentPage === "logs") return loadLogs(navigating); }));
}
$("copy-address").addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText($("endpoint").textContent);
    toast("Адрес скопирован");
  } catch { toast("Выдели адрес и нажми Ctrl+C.", true); }
});
$("setup-form").addEventListener("submit", (event) => {
  event.preventDefault();
  perform("setup",{root:$("setup-root").value,workshop:$("setup-workshop").value},"Папка сервера подключена",() => {
    if (location.hash === "#overview") switchPage(); else location.hash = "overview";
  });
});
$("refresh-mods").addEventListener("click", () => loadMods(navigating).catch((err) => toast(err.message,true)));
$("refresh-logs").addEventListener("click", () => loadLogs(navigating).catch((err) => toast(err.message,true)));
$("loot-search").addEventListener("input", () => {
  clearTimeout(lootTimer);
  lootTimer = setTimeout(() => loadLoot(navigating).catch((err) => toast(err.message,true)),160);
});
document.querySelectorAll(".close-dialog").forEach((button) => {
  button.addEventListener("click", () => button.closest("dialog").close());
});
$("loot-form").addEventListener("submit", (event) => {
  event.preventDefault();
  const values = {name:selectedLoot};
  for (const key of ["nominal", "minimum", "lifetime", "restock"]) values[key] = event.target.elements[key].valueAsNumber;
  perform("loot",values,"Лут сохранён", () => { $("loot-dialog").close(); return loadLoot(navigating); });
});
$("patrol-form").addEventListener("submit", (event) => {
  event.preventDefault();
  const {count,chance} = event.target.elements;
  const payload = {...selectedPatrol, count:count.valueAsNumber, chance:chance.valueAsNumber / 100};
  perform("patrols",payload,"Патруль сохранён", () => {
    $("patrol-dialog").close();
    return loadSettings(currentPage,navigating);
  });
});
$("create-backup").addEventListener("click", () =>
  perform("backups",{action:"create"},"Копия создана",() => loadBackups(navigating))
);
$("quit-button").addEventListener("click", () => perform("quit",{},"Панель закрыта. Эту вкладку можно закрыть."));
window.addEventListener("hashchange", switchPage);

(async function init() {
  try {
    session = (await api("session")).token;
    await refreshState();
    switchPage();
    window.setInterval(async () => {
      if (busy || document.hidden) return;
      try {
        await refreshState();
        if (currentPage === "logs") await loadLogs(navigating);
      } catch {
        $("header-status").className = "status warn";
        $("header-status").lastElementChild.textContent = "Панель недоступна";
      }
    }, 3500);
  } catch (err) { toast(err.message,true); }
})();
