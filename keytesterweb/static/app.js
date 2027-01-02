"use strict";

const $ = (id) => document.getElementById(id);
const colorModes = [
  { id: "usage", label: "Usage" },
  { id: "finger", label: "Finger" },
  { id: "grade", label: "Key grade" },
];
const ICON = (d) => `<svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${d}</svg>`;
const SUN = ICON('<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>');
const MOON = ICON('<path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z"/>');
let usageLow = [255, 255, 255];
const usageHigh = [127, 140, 203];
// One color per finger, left pinky to right pinky.
const fingerColors = ["#ef9a9a", "#ffcc80", "#fff59d", "#a5d6a7", "#80deea", "#90caf9", "#b39ddb", "#f48fb1"];
// Key grade 1 (easiest) to 5 (hardest): green, yellow, red.
const gradeStops = [[143, 209, 158], [255, 224, 138], [240, 138, 138]];

const state = {
  keyboard: "ansi", layout: "", color: "usage",
  keys: {},        // key ID -> {base, shift}, for the current layout
  fingers: {},     // key ID -> finger 0..7, for the current keyboard
  grades: {},      // key ID -> grade 1..5 (graded keys only)
  text: "",        // what the layout typed, with backspaces applied: the metrics are computed from it
  counts: {},      // key ID -> keystrokes, from the last metrics response
  lastStats: {},   // stat name -> {value, digits}, from the last metrics response
  compare: null,   // stats to compare the next response against, set when the layout changes
  base: null,      // layout the deltas are relative to, or null when there are none
  changes: {},     // stat name -> {cls, text, unit} since the last layout change; kept until the next one
  held: new Map(), // event.code -> the key element lit by it
};

// ---- setup ----

// The keyboards are drawn ahead of time (site.json), so the page works right
// away. The metrics come from Go compiled to WebAssembly (see keytesterweb/wasm),
// which loads in the background. Each call returns a JSON string.
let wasmReady;

function loadWasm() {
  wasmReady ??= (async () => {
    const go = new Go();
    const { instance } = await WebAssembly.instantiateStreaming(fetch("keytester.wasm"), go.importObject);
    go.run(instance); // runs until the page closes
  })();
  return wasmReady;
}

async function call(fn, ...args) {
  await loadWasm();
  const body = JSON.parse(window[fn](...args));
  if (body.error) throw new Error(body.error);
  return body;
}

let site;

async function loadSite() {
  const res = await fetch("site.json");
  if (!res.ok) throw new Error("could not load site.json: " + res.statusText);
  site = await res.json();
}

function saved(name, fallback, allowed) {
  const v = localStorage.getItem("keytester." + name);
  return v !== null && (!allowed || allowed.includes(v)) ? v : fallback;
}

function save(name, value) {
  try { localStorage.setItem("keytester." + name, value); } catch (_) { /* private mode */ }
}

function markLayout() {
  for (const b of $("layouts").children) {
    const on = b.dataset.layout === state.layout;
    b.classList.toggle("on", on);
    b.classList.toggle("base", b.dataset.layout === state.base);
    b.setAttribute("aria-pressed", on);
  }
}

async function init() {
  loadWasm().then(() => $("loading").remove(), (err) => {
    $("loading").remove();
    showHint("Could not load the metrics: " + err.message, true);
  });
  await loadSite();
  const opts = site.options;
  state.layout = saved("layout", opts.defaults.layout, opts.layouts);
  state.color = saved("color", "usage", colorModes.map((m) => m.id));

  $("layouts").replaceChildren(...opts.layouts.map((name) => {
    const b = document.createElement("button");
    b.type = "button";
    b.textContent = name;
    b.dataset.layout = name;
    b.addEventListener("click", async () => {
      b.blur(); // keep typing on the page, not on the button
      if (name === state.layout) return;
      state.base = Object.keys(state.lastStats).length ? state.layout : null;
      state.layout = name;
      state.compare = state.lastStats;
      save("layout", name);
      markLayout();
      await loadKeyboard();
    });
    return b;
  }));
  markLayout();
  $("colors").replaceChildren(...colorModes.map((m) => {
    const b = document.createElement("button");
    b.type = "button";
    b.textContent = m.label;
    b.dataset.color = m.id;
    b.addEventListener("click", () => {
      b.blur();
      state.color = m.id;
      save("color", m.id);
      markColor();
      applyColors();
    });
    return b;
  }));
  markColor();

  const dark = matchMedia("(prefers-color-scheme: dark)");
  const theme = () => saved("theme", dark.matches ? "dark" : "light", ["light", "dark"]);
  const applyTheme = (t) => {
    document.documentElement.dataset.theme = t;
    const btn = $("themebtn");
    btn.innerHTML = t === "dark" ? SUN : MOON;
    btn.title = btn.ariaLabel = t === "dark" ? "Switch to light mode" : "Switch to dark mode";
    usageLow = t === "dark" ? [48, 52, 64] : [255, 255, 255];
  };
  applyTheme(theme());
  $("themebtn").addEventListener("click", (e) => {
    e.currentTarget.blur();
    const t = theme() === "dark" ? "light" : "dark";
    save("theme", t);
    applyTheme(t);
    applyColors();
  });

  const help = $("help");
  $("helpbtn").addEventListener("click", (e) => { e.target.blur(); releaseAll(); help.showModal(); });
  help.addEventListener("click", (e) => { if (e.target === help) help.close(); }); // a click on the backdrop
  window.addEventListener("paste", onPaste);
  window.addEventListener("keydown", onKeyDown);
  window.addEventListener("keyup", onKeyUp);
  window.addEventListener("blur", releaseAll);
  // The header is fixed to the top; the left panel sticks just below it.
  new ResizeObserver(() => document.documentElement.style.setProperty("--header-h", $("top").offsetHeight + "px")).observe($("top"));
  await loadKeyboard();
  // Until the first real result, show the metrics of an empty text (all zeros).
  if (Object.keys(state.lastStats).length === 0) renderMetrics(site.empty);
}

async function loadKeyboard() {
  try {
    const kb = site.keyboards[state.layout];
    $("board").innerHTML = kb.svg;
    state.keys = kb.keys;
    state.fingers = kb.fingers;
    state.grades = kb.grades;
    state.held.clear();
    applyColors();
    scheduleMetrics(0);
  } catch (err) {
    showHint(err.message, true);
  }
}

// ---- key highlighting ----

const keyEl = (id) => $("board").querySelector(`[data-key="${CSS.escape(id)}"]`);

function press(code, id) {
  const el = keyEl(id);
  if (!el) return false;
  release(code);
  el.classList.add("pressed");
  state.held.set(code, el);
  return true;
}

function release(code) {
  const el = state.held.get(code);
  if (el) el.classList.remove("pressed");
  state.held.delete(code);
}

function releaseAll() {
  for (const code of [...state.held.keys()]) release(code);
}

function onKeyUp(e) { release(e.code); }

function typingTarget(e) {
  const t = e.target;
  return t instanceof HTMLElement && (t.tagName === "SELECT" || t.tagName === "INPUT" || (t.tagName === "TEXTAREA" && !t.readOnly) || t.isContentEditable);
}

// The page reads physical keys (event.code), so it works whatever layout the
// OS is set to: the key at that position on the chosen layout is what is typed.
function onKeyDown(e) {
  if (typingTarget(e) || $("help").open) return; // the help panel has the keyboard while it is open
  // Alt+1..5 switches to the nth layout. event.code is used because Alt changes event.key on macOS.
  const digit = /^Digit([1-9])$/.exec(e.code);
  if (digit && e.altKey && !e.ctrlKey && !e.metaKey && !e.shiftKey) {
    e.preventDefault();
    $("layouts").children[Number(digit[1]) - 1]?.click();
    return;
  }
  // Alt+Backspace deletes the trailing spaces and the word before them.
  if (e.code === "Backspace" && e.altKey && !e.ctrlKey && !e.metaKey && !e.shiftKey && !e.isComposing) {
    e.preventDefault();
    press(e.code, "Backspace");
    const { start, end } = caret();
    if (start !== end) { setText(state.text.slice(0, start) + state.text.slice(end), start); return; }
    const before = state.text.slice(0, start).replace(/(?:[\p{L}\p{N}_]+|[^\s\p{L}\p{N}_]+)?\s*$/u, "");
    setText(before + state.text.slice(end), before.length);
    return;
  }
  // Select all selects the typed text only, not the whole page.
  if ((e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === "a") {
    e.preventDefault();
    const box = $("text");
    box.focus({ preventScroll: true });
    box.select();
    return;
  }
  if (e.ctrlKey || e.metaKey || e.altKey || e.isComposing) return;
  // With all of the text selected (select all), the next key replaces it.
  if (e.key === "Backspace") {
    e.preventDefault();
    press(e.code, "Backspace");
    const { start, end } = caret();
    const from = start !== end ? start : start - ([...state.text.slice(0, start)].pop() ?? "").length;
    setText(state.text.slice(0, from) + state.text.slice(end), from);
    return;
  }
  if (e.key === "Enter") {
    e.preventDefault();
    press(e.code, "Enter");
    insertText("\n");
    return;
  }
  const c = state.keys[e.code];
  if (!c) {
    // Shift, Tab, and so on: light the key, but type nothing.
    if (press(e.code, e.code)) e.preventDefault();
    if (!e.code) showHint("This browser did not report which physical key was pressed.", true);
    return;
  }
  e.preventDefault();
  press(e.code, e.code);
  showHint("");
  const ch = e.shiftKey ? c.shift : c.base;
  insertText(ch);
}

// ---- text and metrics ----

// Pasted text is added as it is: it is the layout\u2019s characters, not key presses,
// so no keys light up, but the metrics count it. With all of the text selected it replaces it.
function onPaste(e) {
  if (typingTarget(e) || $("help").open) return;
  const pasted = (e.clipboardData?.getData("text") ?? "").replace(/\r\n?/g, "\n");
  e.preventDefault();
  if (pasted === "") return;
  insertText(pasted);
}

// The caret or selection in the text box (clamped to the text).
function caret() {
  const box = $("text");
  const n = state.text.length;
  const a = Math.min(box.selectionStart ?? n, n), b = Math.min(box.selectionEnd ?? n, n);
  return { start: Math.min(a, b), end: Math.max(a, b) };
}

// Insert at the caret, replacing any selection.
function insertText(s) {
  const { start, end } = caret();
  setText(state.text.slice(0, start) + s + state.text.slice(end), start + s.length);
}

function setText(text, pos = text.length) {
  state.text = text;
  state.compare = null; // the old layout's numbers were for different text
  const box = $("text");
  box.value = text;
  box.setSelectionRange(pos, pos);
  if (pos === text.length) box.scrollTop = box.scrollHeight;
  scheduleMetrics(120);
}

function showHint(msg, isError) {
  const el = $("hint");
  el.textContent = msg;
  el.className = isError ? "error" : "";
}

let timer = 0, seq = 0;

function scheduleMetrics(delay) {
  clearTimeout(timer);
  timer = setTimeout(fetchMetrics, delay);
}

async function fetchMetrics() {
  const mine = ++seq;
  try {
    const m = await call("ktMetrics", JSON.stringify({ text: state.text, layout: state.layout, keyboard: state.keyboard }));
    if (mine !== seq) return; // a newer request is in flight
    renderMetrics(m);
  } catch (err) {
    showHint(err.message, true);
  }
}

// compareStat describes how s moved from the old value, at its displayed
// precision: {cls: "better" | "worse", text: "+1.2", unit: "%"}, or null if it did not move
// or neither direction is better.
function compareStat(old, s) {
  if (!old || !s.better) return null;
  const round = (v) => Number(v.toFixed(s.digits));
  const delta = round(round(s.value) - round(old.value));
  if (delta === 0) return null;
  return {
    cls: (delta < 0) === (s.better === "lower") ? "better" : "worse",
    text: (delta > 0 ? "+" : "\u2212") + commas(Math.abs(delta).toFixed(s.digits)),
    unit: s.unit,
  };
}

// fixed formats v with d decimals, or as "0" when it rounds to zero.
const fixed = (v, d) => { const s = v.toFixed(d); return Number(s) === 0 ? "0" : s; };

// num formats an integer with thousands separators.
const num = (n) => n.toLocaleString("en-US");

// commas adds thousands separators to the whole part of a fixed-point string.
const commas = (str) => str.replace(/\B(?=(\d{3})+(?!\d)(?!.*\d\.))/g, ",");

function renderMetrics(m) {
  state.counts = m.keys;
  applyColors();
  $("counts").textContent = `${num(m.totalKeys)} keys (${num(m.spaces)} spaces), ${num(m.ignored)} characters ignored, ${num(m.pairs)} adjacent pairs`;
  if (state.compare) {
    const prev = state.compare;
    state.compare = null;
    state.changes = {};
    for (const s of m.stats) {
      const change = compareStat(prev[s.name], s);
      if (change) state.changes[s.name] = change;
    }
  } else {
    state.changes = {}; // the text changed, so the comparison no longer applies
    state.base = null;
  }
  markLayout();
  state.lastStats = Object.fromEntries(m.stats.map((s) => [s.name, { value: s.value, digits: s.digits }]));
  $("stats").replaceChildren(...m.stats.map((s) => {
    const d = document.createElement("div");
    d.className = "stat";
    // Name, value, and change are the cells of one grid. Every number has the same
    // number of decimals and units are one character wide, so decimal points line up.
    // Text is "<number><unit>". Stats without a unit get a space so numbers still align.
    const cell = (tag, text, unit) => Object.assign(document.createElement(tag), { textContent: text + (unit || " ") });
    const change = state.changes[s.name];
    d.append(Object.assign(document.createElement("span"), { textContent: s.name }),
      change ? Object.assign(cell("u", change.text, change.unit), { className: change.cls }) : document.createElement("u"),
      cell("b", commas(fixed(s.value, s.digits)), s.unit));
    return d;
  }));
  renderFingers(m.fingers);
  renderHands(m.hands);
  renderRows(m.rows);
  pairTable([m.bigrams, m.sameFingerBigrams, m.rollInBigrams, m.rollOutBigrams, m.scissorBigrams, m.lsbBigrams]);
}

// Hands: one bar, 100% wide, split between the left and right hand.
function renderHands(hands) {
  const [l, r] = hands;
  const none = l.value + r.value === 0; // nothing typed yet: show an even, empty split
  const seg = (cls, s, w) => {
    const d = document.createElement("div");
    d.className = cls;
    d.style.width = w + "%";
    d.textContent = none ? s.name : `${s.name} ${fixed(s.value, 1)}%`;
    return d;
  };
  $("hands").replaceChildren(seg("left", l, none ? 50 : l.value), seg("right", r, none ? 50 : r.value));
}

// Rows: a slim horizontal bar each, scaled to the busiest row.
function renderRows(rows) {
  const max = Math.max(1, ...rows.map((s) => s.value));
  $("rows").replaceChildren(...rows.map((s) => {
    const d = document.createElement("div");
    d.className = "hrow";
    d.innerHTML = "<span></span><div class=\"track\"><i></i></div><em></em>";
    d.children[0].textContent = s.name.replace(" row", "");
    d.children[1].firstChild.style.width = (100 * s.value) / max + "%";
    d.children[2].textContent = fixed(s.value, 1) + "%";
    return d;
  }));
}

// Fingers: a slim vertical bar chart, left pinky to right pinky, scaled to the busiest finger.
const fingerLetters = ["P", "R", "M", "I", "I", "M", "R", "P"]; // pinky, ring, middle, index
function renderFingers(stats) {
  const max = Math.max(1, ...stats.map((s) => s.value));
  $("fingers").replaceChildren(...stats.map((s, i) => {
    const d = document.createElement("div");
    d.className = "finger" + (i === stats.length / 2 ? " gap" : "");
    d.title = s.name.replace(/^(Left|Right)/, "$1 ").toLowerCase();
    d.innerHTML = "<em></em><div><i></i></div><span></span>";
    d.children[0].textContent = fixed(s.value, 1);
    d.children[1].firstChild.style.height = (100 * s.value) / max + "%";
    d.children[2].textContent = fingerLetters[i];
    return d;
  }));
}

// Top pairs: one column per kind of pair, ten ranked rows.
function pairTable(lists) {
  const n = 10;
  $("pairrows").replaceChildren(...Array.from({ length: n }, (_, i) => {
    const tr = document.createElement("tr");
    tr.append(Object.assign(document.createElement("th"), { textContent: i + 1 }));
    for (const list of lists) {
      const td = document.createElement("td");
      const b = list[i];
      if (b) {
        const c = document.createElement("code");
        c.textContent = b.label;
        td.append(c, ` ${fixed(b.pct, 2)}%`);
      } else {
        td.textContent = "-";
        td.className = "none";
      }
      tr.append(td);
    }
    return tr;
  }));
}

// ---- key colors ----

function markColor() {
  for (const b of $("colors").children) {
    const on = b.dataset.color === state.color;
    b.classList.toggle("on", on);
    b.setAttribute("aria-pressed", on);
  }
}

const rgb = (c) => "rgb(" + c.map(Math.round).join(",") + ")";
const mix = (a, b, t) => a.map((v, i) => v + (b[i] - v) * t);

// gradeColor is a color on the green to yellow to red scale for a grade of 1 to 5.
function gradeColor(g) {
  const t = Math.min(1, Math.max(0, (g - 1) / 4)) * (gradeStops.length - 1);
  const i = Math.min(gradeStops.length - 2, Math.floor(t));
  return rgb(mix(gradeStops[i], gradeStops[i + 1], t - i));
}

// keyColor is the fill for a key in the current color mode, or "" to leave it plain.
function keyColor(id, maxCount) {
  switch (state.color) {
    case "usage":
      return maxCount === 0 ? "" : rgb(mix(usageLow, usageHigh, (state.counts[id] || 0) / maxCount));
    case "finger":
      return id in state.fingers ? fingerColors[state.fingers[id]] : "";
    case "grade":
      return id in state.grades ? gradeColor(state.grades[id]) : "";
  }
  return "";
}

function applyColors() {
  const max = Math.max(0, ...Object.values(state.counts));
  // Finger and grade colors are light, so dark mode keeps dark labels on them.
  $("board").classList.toggle("pastel", state.color === "finger" || state.color === "grade");
  for (const el of $("board").querySelectorAll("[data-key]")) {
    // Modifier keys keep their own base fill unless the usage heatmap counted them.
    const plain = state.color === "usage" && el.classList.contains("m") && !state.counts[el.dataset.key];
    el.style.fill = plain ? "" : keyColor(el.dataset.key, max);
  }
  renderLegend();
}

function renderLegend() {
  const root = $("legend");
  const ramp = (from, to) => `<i class="ramp" style="background:linear-gradient(to right,${from},${to})"></i>`;
  switch (state.color) {
    case "usage":
      root.innerHTML = `less ${ramp(rgb(usageLow), rgb(usageHigh))} more`;
      break;
    case "finger":
      root.innerHTML = "";
      break;
    case "grade":
      root.innerHTML = `easy ${ramp(gradeColor(1), `${gradeColor(3)},${gradeColor(5)}`)} hard`;
      break;
  }
}

init().catch((err) => showHint(err.message, true));
