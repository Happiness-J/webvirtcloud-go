const assert = require("node:assert");
const chart = require("./monitoring-chart.js");
const series = [
  { at: "2026-12-31T01:00:00Z", cpu_percent: 10, net_rx_bps: 100, net_tx_bps: null },
  { at: "2026-12-31T01:01:00Z" },
  { at: "2026-12-31T01:02:00Z", cpu_percent: 40, net_rx_bps: 300, net_tx_bps: 50 },
];
const model = chart.chartModel(series, ["cpu_percent"]);
assert.equal(model.count, 3);
assert.equal(model.lines[0][1], null);
assert.equal(model.present, true);
assert.equal(chart.chartModel([{at:"t"}], ["cpu_percent"]).present, false);
const pad = {left:8,right:8,top:12,bottom:18};
const mid = chart.coordinates(model, 1, 200, 100, pad);
assert.equal(mid[0], null);
assert.equal(chart.nearestIndex(model, 8, 200, pad), 0);
assert.equal(chart.nearestIndex(model, 192, 200, pad), 2);
assert.equal(chart.tooltip(series, 1, [{key:"cpu_percent", label:"CPU"}], (v)=>v+"%"), null);
const shown = chart.tooltip(series, 2, [{key:"net_rx_bps", label:"收"},{key:"net_tx_bps", label:"发"}], (v)=>String(v));
assert.equal(shown.lines[0].text, "300");
assert.equal(shown.lines[1].text, "50");
const gap = chart.tooltip(series, 1, [{key:"net_tx_bps", label:"发"}], (v)=>String(v));
assert.equal(gap, null);
assert.equal(chart.parseRange("7d"), "1h");
assert.equal(chart.parseRange("5m"), "5m");
assert.equal(chart.liveDelay(true, true), 30000);
assert.equal(chart.liveDelay(false, true), 0);
assert.equal(chart.liveDelay(true, false), 0);
const percentAxis = chart.axisScale(72.4, true);
assert.equal(percentAxis.max, 100);
assert.deepEqual(percentAxis.ticks.map((tick) => tick.text), ["100%", "75%", "50%", "25%", "0%"]);
const rateAxis = chart.axisScale(180000, false);
assert.equal(rateAxis.max, 204800);
assert.deepEqual(rateAxis.ticks.map((tick) => tick.text), ["200 KiB/s", "150 KiB/s", "100 KiB/s", "50 KiB/s", "0 KiB/s"]);
assert.equal(chart.axisScale(1572864, false).ticks[0].text, "2.0 MiB/s");
console.log("chart ok");
