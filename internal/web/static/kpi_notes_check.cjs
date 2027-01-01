const fs = require("fs");
const vm = require("vm");
const source = fs.readFileSync(require("path").join(__dirname, "app.js"), "utf8");
const marker = "const paintKpis = (samples) => {";
const start = source.indexOf(marker);
const end = source.indexOf("const paintRows");
const band = source.lastIndexOf("const band", start);
if (start < 0 || end < 0 || band < 0) {
  console.error("kpi helpers missing");
  process.exit(1);
}
const cards = ["cpu", "memory", "net", "disk"].map((key) => ({
  dataset: { kpi: key },
  valueNode: { text: "" },
  note: { textContent: "" },
  svg: {
    kids: [],
    replaceChildren() { this.kids = []; },
    appendChild(node) { this.kids.push(node); },
  },
  querySelector(sel) {
    if (sel === ".monitor-value") return this.valueNode;
    if (sel === "[data-note]") return this.note;
    if (sel === "svg") return this.svg;
    return null;
  },
}));
function finite(value) {
  if (value == null || value === "") return null;
  const number = Number(value);
  return Number.isFinite(number) ? number : null;
}
function bps(value) {
  if (value == null || Number.isNaN(Number(value))) return "—";
  const n = Number(value);
  const abs = Math.abs(n);
  if (abs >= 1024) return (abs / 1024).toFixed(1) + " KiB/s";
  return Math.round(abs) + " B/s";
}
function setFlow(node, value) { node.text = value; }
function sparkPoints() { return "0,0"; }
function latest(samples, key) {
  for (let index = samples.length - 1; index >= 0; index -= 1) {
    const value = finite(samples[index][key]);
    if (value != null) return value;
  }
  return null;
}
const document = { createElementNS() { return { setAttribute() {} }; } };
const context = { cards, reduced: true, finite, bps, setFlow, sparkPoints, latest, console, document };

vm.createContext(context);
vm.runInContext(source.slice(band, end) + `
const samples = [
  { CPUPercent: 10, MemoryPercent: 20, NetRxBps: 100, NetTxBps: null, DiskReadBps: 2048, DiskWriteBps: 0 },
  { CPUPercent: 30, MemoryPercent: 40, NetRxBps: 100, NetTxBps: 512, DiskReadBps: 2048, DiskWriteBps: 1024 },
];
paintKpis(samples);
const note = (key) => cards.find((item) => item.dataset.kpi === key).note.textContent;
const value = (key) => cards.find((item) => item.dataset.kpi === key).valueNode.text;
const assert = (ok, message) => { if (!ok) throw new Error(message); };
assert(value("cpu") === "30.0" && note("cpu") === "均值 20.0% · 峰值 30.0%", "cpu " + value("cpu") + " " + note("cpu"));
assert(value("memory") === "40.0" && note("memory") === "均值 30.0% · 峰值 40.0%", "memory " + note("memory"));
assert(note("net").includes("收 100 B/s") && note("net").includes("发 512 B/s"), "net " + note("net"));
assert(note("disk").includes("读 2.0 KiB/s") && note("disk").includes("写 1.0 KiB/s"), "disk " + note("disk"));
assert(cards[0].svg.kids.length === 1, "spark missing");
paintKpis([{ CPUPercent: null, MemoryPercent: null }]);
assert(note("cpu") === "等待采样" && note("memory") === "等待采样" && note("net") === "等待采样" && note("disk") === "等待采样", "empty " + note("cpu") + "|" + note("net") + "|" + note("disk"));
assert(value("cpu") === "等待采样" && value("net") === "等待采样", "empty value");
console.log("kpi notes ok");
`, context, { filename: "kpi-notes.js" });
