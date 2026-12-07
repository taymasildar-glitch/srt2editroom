const $ = (id) => document.getElementById(id);
let filePath = "";
let connected = false;
let fonts = [];

const log = (text, cls = "") => {
  const line = document.createElement("div");
  if (cls) line.className = cls;
  line.textContent = text;
  $("log").prepend(line);
};

function setFile(path) {
  filePath = path;
  $("file").textContent = path.split("/").pop();
  $("file").title = path;
  updateStart();
}

function pickFile() {
  if (!window.go || !window.go.main) return;
  window.go.main.App.PickSRT()
    .then((p) => p && setFile(p))
    .catch((e) => log("Не удалось открыть выбор файла: " + (e && e.message ? e.message : e), "err"));
}

$("drop").addEventListener("click", pickFile);

// Drop anywhere in the window; false = no --wails-drop-target requirement.
if (window.runtime && window.runtime.OnFileDrop) {
  window.runtime.OnFileDrop((x, y, paths) => {
    const srt = paths.find((p) => p.toLowerCase().endsWith(".srt"));
    if (!srt) {
      log("Это не .srt: " + (paths[0] || ""), "warn");
      return;
    }
    setFile(srt);
  }, false);
} else {
  log("Перетаскивание недоступно — выберите файл кликом", "warn");
}

const isFileDrag = (e) => e.dataTransfer && [...e.dataTransfer.types].includes("Files");
window.addEventListener("dragover", (e) => isFileDrag(e) && $("drop").classList.add("hot"));
window.addEventListener("dragleave", (e) => isFileDrag(e) && $("drop").classList.remove("hot"));
window.addEventListener("drop", () => $("drop").classList.remove("hot"));

async function refresh() {
  try {
    const s = await window.go.main.App.Status();
    connected = !!s.connected;
    $("dot").className = "dot " + (connected ? "on" : "off");
    $("conn").textContent = connected ? "Editroom подключён" : "Нет связи с Editroom";
    $("proj").textContent = connected
      ? `${s.project || "Без имени"} · ${s.width}×${s.height} · ${s.fps} fps · ${s.duration.toFixed(1)} с · ${s.clips} клипов`
      : s.error || "запустите Editroom";
  } catch (e) {
    connected = false;
    $("dot").className = "dot off";
    $("conn").textContent = "Нет связи с Editroom";
    $("proj").textContent = String(e);
  }
  updateStart();
}

function updateStart() {
  $("start").disabled = !connected || !filePath;
}

function showFonts(filter) {
  const q = (filter || "").trim().toLowerCase();
  const items = (q ? fonts.filter((f) => f.toLowerCase().includes(q)) : fonts).slice(0, 200);
  const list = $("fontlist");
  list.innerHTML = "";
  for (const f of items) {
    const opt = document.createElement("div");
    opt.className = "opt";
    opt.textContent = f;
    opt.addEventListener("mousedown", (e) => {
      e.preventDefault();
      $("font").value = f;
      list.hidden = true;
    });
    list.append(opt);
  }
  list.hidden = items.length === 0;
}

function hideFontsSoon() {
  setTimeout(() => { $("fontlist").hidden = true; }, 120);
}

async function loadFonts() {
  try {
    fonts = await window.go.main.App.Fonts();
    $("font").value = fonts.includes("Stengazeta") ? "Stengazeta" : "";
  } catch (e) {
    log("Не удалось получить список шрифтов: " + e, "warn");
  }
}

$("font").addEventListener("focus", () => showFonts(""));
$("font").addEventListener("input", () => showFonts($("font").value));
$("font").addEventListener("blur", hideFontsSoon);
$("font").addEventListener("keydown", (e) => {
  if (e.key === "Escape") {
    $("fontlist").hidden = true;
    return;
  }
  if (e.key === "Enter") {
    const first = $("fontlist").querySelector(".opt");
    if (first && !$("fontlist").hidden) {
      e.preventDefault();
      $("font").value = first.textContent;
      $("fontlist").hidden = true;
    }
  }
});

$("start").addEventListener("click", async () => {
  if (!filePath) return;
  $("start").disabled = true;
  const size = parseInt($("size").value, 10) || 72;
  const req = {
    path: filePath,
    family: $("font").value.trim(),
    size,
    color: $("color").value,
  };
  log(`Импорт ${filePath.split("/").pop()} → шрифт ${req.family || "System"}, ${size} pt, ${req.color}`);
  try {
    const r = await window.go.main.App.ImportSRT(req);
    log(`Готово: ${r.count} реплик на ${r.track}, ${r.start.toFixed(2)}–${r.end.toFixed(2)} с`, "ok");
    for (const w of r.warnings || []) log(w, "warn");
  } catch (e) {
    log("Ошибка: " + (e && e.message ? e.message : e), "err");
  }
  updateStart();
});

refresh();
setInterval(refresh, 2000);
loadFonts();
