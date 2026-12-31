/* Chart geometry shared by the monitoring page. No interpolation: a missing
   sample stays a gap, and five measured points stay five points. */
(function (root, factory) {
  const api = factory();
  if (typeof module === "object" && module.exports) module.exports = api;
  root.wvcMonitorChart = api;
})(typeof globalThis !== "undefined" ? globalThis : this, function () {
  const ranges = ["5m", "15m", "1h", "6h", "24h"];

  function finite(value) {
    if (value == null || value === "") return null;
    const number = Number(value);
    return Number.isFinite(number) ? number : null;
  }

  function chartModel(series, fields) {
    const rows = Array.isArray(series) ? series : [];
    const lines = fields.map((field) => rows.map((row) => finite(row && row[field])));
    const present = lines.some((line) => line.some((value) => value != null));
    let peak = 0;
    lines.forEach((line) => line.forEach((value) => {
      if (value != null && value > peak) peak = value;
    }));
    return { count: rows.length, lines, present, peak: peak > 0 ? peak : 1 };
  }

  function coordinates(model, index, width, height, pad) {
    const span = Math.max(1, model.count - 1);
    const innerW = Math.max(1, width - pad.left - pad.right);
    const innerH = Math.max(1, height - pad.top - pad.bottom);
    return model.lines.map((line) => {
      const value = line[index];
      if (value == null) return null;
      return {
        x: pad.left + (model.count === 1 ? innerW / 2 : (index / span) * innerW),
        y: pad.top + innerH - (Math.max(0, value) / model.peak) * innerH,
        value,
      };
    });
  }

  function nearestIndex(model, x, width, pad) {
    if (!model.count) return -1;
    const innerW = Math.max(1, width - pad.left - pad.right);
    if (model.count === 1) return 0;
    const ratio = Math.min(1, Math.max(0, (x - pad.left) / innerW));
    return Math.round(ratio * (model.count - 1));
  }

  function formatClock(value) {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return "—";
    const pad = (part) => String(part).padStart(2, "0");
    return pad(date.getHours()) + ":" + pad(date.getMinutes()) + ":" + pad(date.getSeconds());
  }

  function tooltip(series, index, fields, formatValue) {
    if (index < 0 || !series || !series[index]) return null;
    const row = series[index];
    const lines = fields.map((field) => {
      const value = finite(row[field.key]);
      return { label: field.label, text: value == null ? "—" : formatValue(value) };
    });
    if (lines.every((line) => line.text === "—")) return null;
    return { at: formatClock(row.at), lines };
  }

  function parseRange(raw) {
    return ranges.includes(raw) ? raw : "1h";
  }

  function liveDelay(visible, enabled) {
    return visible && enabled ? 30000 : 0;
  }

  return { chartModel, coordinates, nearestIndex, tooltip, parseRange, liveDelay, ranges };
});
