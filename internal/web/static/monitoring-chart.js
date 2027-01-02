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

  function niceStep(value) {
    if (!Number.isFinite(value) || value <= 0) return 1;
    const exponent = Math.floor(Math.log10(value));
    const power = Math.pow(10, exponent);
    const fraction = value / power;
    let nice = 10;
    if (fraction <= 1) nice = 1;
    else if (fraction <= 2) nice = 2;
    else if (fraction <= 2.5) nice = 2.5;
    else if (fraction <= 5) nice = 5;
    return nice * power;
  }

  function tickDecimals(step) {
    if (Number.isInteger(step)) return 0;
    if (Math.abs(step * 10 - Math.round(step * 10)) < 1e-9) return 1;
    return 2;
  }

  function axisScale(peak, percent) {
    const value = finite(peak);
    const safePeak = value != null && value > 0 ? value : 1;
    if (percent) {
      const max = safePeak <= 100 ? 100 : niceStep(safePeak / 4) * 4;
      const step = max / 4;
      const decimals = tickDecimals(step);
      return {
        max,
        ticks: [4, 3, 2, 1, 0].map((index) => {
          const tick = step * index;
          return { value: tick, text: `${tick.toFixed(decimals)}%` };
        }),
      };
    }
    let divisor = 1;
    let unit = "B/s";
    if (safePeak >= 1073741824) {
      divisor = 1073741824;
      unit = "GiB/s";
    } else if (safePeak >= 1048576) {
      divisor = 1048576;
      unit = "MiB/s";
    } else if (safePeak >= 1024) {
      divisor = 1024;
      unit = "KiB/s";
    }
    const scaledStep = niceStep(safePeak / divisor / 4);
    const decimals = tickDecimals(scaledStep);
    const max = scaledStep * 4;
    return {
      max: max * divisor,
      ticks: [4, 3, 2, 1, 0].map((index) => {
        const tick = scaledStep * index;
        return { value: tick * divisor, text: `${tick.toFixed(decimals)} ${unit}` };
      }),
    };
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

  return { chartModel, coordinates, nearestIndex, tooltip, parseRange, liveDelay, ranges, axisScale };
});
