(() => {
  const root = document.getElementById("monitor-kpis");
  if (!root || !window.wvcMonitorChart) return;
  const host = location.pathname.split("/").filter(Boolean)[1];
  const alerts = document.getElementById("monitor-alerts");
  const rows = document.getElementById("monitor-rows");
  const note = document.getElementById("monitor-range-note");
  const error = document.getElementById("monitor-error");
  const live = document.getElementById("monitor-live");
  const charts = document.getElementById("monitor-charts");
  const cards = [...root.querySelectorAll(".monitor-kpi")];
  const rangeButtons = [...document.querySelectorAll("[data-range]")];
  const chartApi = window.wvcMonitorChart;
  const pad = { left: 8, right: 8, top: 12, bottom: 18 };
  const fields = {
    cpu: [{ key: "cpu_percent", label: "CPU", color: "brand" }],
    memory: [{ key: "memory_percent", label: "内存", color: "brand" }],
    net: [{ key: "net_rx_bps", label: "收", color: "brand" }, { key: "net_tx_bps", label: "发", color: "ok" }],
    disk: [{ key: "disk_read_bps", label: "读", color: "brand" }, { key: "disk_write_bps", label: "写", color: "ok" }],
  };
  let current = chartApi.parseRange(new URLSearchParams(location.search).get("range"));
  let liveOn = false;
  let timer = 0;
  let lastPayload = null;
  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  const percent = (value) => value == null ? "等待采样" : `${Number(value).toFixed(1)}%`;
  const count = (value) => value == null ? "等待采样" : String(value);
  const bps = (value) => {
    if (value == null) return "等待采样";
    const n = Number(value);
    const abs = Math.abs(n);
    const sign = n < 0 ? "-" : "";
    if (abs >= 1073741824) return `${sign}${(abs / 1073741824).toFixed(1)} GiB/s`;
    if (abs >= 1048576) return `${sign}${(abs / 1048576).toFixed(1)} MiB/s`;
    if (abs >= 1024) return `${sign}${(abs / 1024).toFixed(1)} KiB/s`;
    return `${sign}${abs} B/s`;
  };
  const dash = (value, format) => value == null ? "—" : format(value);
  const when = (value) => {
    if (!value) return "—";
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return "—";
    return date.toLocaleString();
  };
  const stateLabel = (state) => ({ running: "运行中", "shut off": "已关机", shutoff: "已关机", paused: "已暂停" }[state] || (state ? state : "未在清单"));
  const metricLabel = (metric) => metric === "cpu" ? "主机 CPU" : metric === "memory" ? "内存" : metric;
  const cssColor = (name) => getComputedStyle(document.documentElement).getPropertyValue(`--${name}`).trim() || "#5E6AD2";

  const setFlow = (node, value) => {
    const flow = node.querySelector("number-flow") || node;
    const suffix = flow.dataset.suffix || "";
    const numeric = /^-?\d+(?:\.\d+)?$/.test(value) ? Number(value) : null;
    flow.numberSuffix = numeric == null ? "" : suffix;
    flow.textContent = value;
    flow.setAttribute("data-value", value);
    if (numeric == null || typeof flow.update !== "function") return;
    flow.locales = "zh-CN";
    const fraction = value.includes(".") ? 1 : 0;
    flow.format = { minimumFractionDigits: fraction, maximumFractionDigits: fraction };
    const shown = numeric.toLocaleString("zh-CN", flow.format);
    try { flow.update(numeric); } catch (_) {}
    if ((flow.textContent || "").replace(/\s+/g, "") !== shown.replace(/\s+/g, "")) {
      flow.textContent = shown;
      flow.setAttribute("data-value", shown);
    }
  };

  const drawSpark = (card, points) => {
    const svg = card.querySelector("svg");
    svg.replaceChildren();
    if (!points) return;
    const line = document.createElementNS("http://www.w3.org/2000/svg", "polyline");
    line.setAttribute("points", points);
    svg.appendChild(line);
  };

  const paintCharts = (data) => {
    if (!charts) return;
    const series = data.series || [];
    charts.querySelectorAll(".monitor-chart").forEach((card) => {
      const spec = fields[card.dataset.chart] || [];
      const canvas = card.querySelector("canvas");
      const empty = card.querySelector(".monitor-empty");
      const model = chartApi.chartModel(series, spec.map((item) => item.key));
      const rect = canvas.getBoundingClientRect();
      const ratio = window.devicePixelRatio || 1;
      canvas.width = Math.max(1, Math.floor((rect.width || 320) * ratio));
      canvas.height = Math.max(1, Math.floor((rect.height || 180) * ratio));
      const ctx = canvas.getContext("2d");
      ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
      const width = canvas.width / ratio;
      const height = canvas.height / ratio;
      ctx.clearRect(0, 0, width, height);
      empty.hidden = model.present;
      if (!model.present) return;
      ctx.strokeStyle = cssColor("line");
      ctx.lineWidth = 1;
      ctx.globalAlpha = 0.7;
      for (let step = 0; step < 4; step += 1) {
        const y = pad.top + ((height - pad.top - pad.bottom) / 3) * step;
        ctx.beginPath();
        ctx.moveTo(pad.left, y);
        ctx.lineTo(width - pad.right, y);
        ctx.stroke();
      }
      ctx.globalAlpha = 1;
      spec.forEach((item, lineIndex) => {
        const color = cssColor(item.color);
        ctx.beginPath();
        let open = false;
        let first = null;
        let last = null;
        model.lines[lineIndex].forEach((_, index) => {
          const point = chartApi.coordinates(model, index, width, height, pad)[lineIndex];
          if (!point) {
            open = false;
            return;
          }
          if (!open) {
            ctx.moveTo(point.x, point.y);
            first = point;
            open = true;
          } else ctx.lineTo(point.x, point.y);
          last = point;
        });
        if (!first || !last) return;
        if (spec.length === 1) {
          ctx.lineTo(last.x, height - pad.bottom);
          ctx.lineTo(first.x, height - pad.bottom);
          ctx.closePath();
          ctx.fillStyle = color;
          ctx.globalAlpha = 0.16;
          ctx.fill();
          ctx.globalAlpha = 1;
          ctx.beginPath();
          open = false;
          model.lines[lineIndex].forEach((_, index) => {
            const point = chartApi.coordinates(model, index, width, height, pad)[lineIndex];
            if (!point) { open = false; return; }
            if (!open) { ctx.moveTo(point.x, point.y); open = true; }
            else ctx.lineTo(point.x, point.y);
          });
        }
        ctx.strokeStyle = color;
        ctx.lineWidth = 1.75;
        ctx.stroke();
      });
      if (canvas._cursor != null) {
        ctx.strokeStyle = cssColor("muted");
        ctx.globalAlpha = 0.45;
        ctx.lineWidth = 1;
        ctx.beginPath();
        ctx.moveTo(canvas._cursor, pad.top);
        ctx.lineTo(canvas._cursor, height - pad.bottom);
        ctx.stroke();
        ctx.globalAlpha = 1;
      }
      canvas._model = model;
      canvas._series = series;
      canvas._spec = spec;
    });
  };

  const paint = (data) => {
    lastPayload = data;
    const kpi = data.kpi || {};
    const values = [
      kpi.cpu_percent == null ? "等待采样" : Number(kpi.cpu_percent).toFixed(1),
      kpi.memory_percent == null ? "等待采样" : Number(kpi.memory_percent).toFixed(1),
      count(kpi.running_vms),
      bps(kpi.net_bps),
      bps(kpi.disk_bps),
    ];
    const notes = [
      kpi.cpu_source === "host" ? "节点读数" : kpi.cpu_source === "guests" ? "虚拟机均值" : (kpi.sampled_at ? `采样 ${when(kpi.sampled_at)}` : "等待采样"),
      "虚拟机均值",
      kpi.vm_total == null ? "VM 总数 —" : `VM 总数 ${kpi.vm_total}`,
      "收 + 发",
      "读 + 写",
    ];
    const sparks = [kpi.spark_cpu, kpi.spark_memory, kpi.spark_running, kpi.spark_net, kpi.spark_disk];
    cards.forEach((card, index) => {
      setFlow(card.querySelector(".monitor-value"), values[index]);
      card.querySelector("[data-note]").textContent = notes[index];
      drawSpark(card, sparks[index]);
    });
    if (note) note.textContent = `范围 ${data.range || current} · 采样 60 秒 · 每桶 ${data.bucket_seconds || 60} 秒 · 等时间桶均值，最多 60 桶，不插值。`;
    paintCharts(data);

    const breaches = data.alerts || [];
    alerts.hidden = false;
    alerts.replaceChildren();
    alerts.dataset.quiet = breaches.length ? "0" : "1";
    charts?.querySelectorAll(".monitor-failure").forEach((node) => { node.hidden = true; });
    if (!breaches.length) {
      alerts.dataset.state = "empty";
      const line = document.createElement("p");
      line.className = "monitor-quiet";
      line.textContent = "无告警";
      alerts.appendChild(line);
    } else {
      alerts.dataset.state = "alert";
      breaches.forEach((item) => {
        const line = document.createElement("p");
        line.textContent = `${item.vm || "主机"} · ${metricLabel(item.metric)} ${Number(item.value).toFixed(1)}% · 阈值 ${Number(item.threshold).toFixed(1)}%`;
        alerts.appendChild(line);
      });
    }

    rows.replaceChildren();
    const vms = data.vms || [];
    if (!vms.length) {
      const tr = document.createElement("tr");
      const td = document.createElement("td");
      td.colSpan = 9;
      td.className = "muted";
      td.textContent = data.sampled ? "所选范围没有虚拟机采样" : "等待采样";
      tr.appendChild(td);
      rows.appendChild(tr);
      return;
    }
    vms.forEach((vm) => {
      const tr = document.createElement("tr");
      const cells = [
        vm.name, stateLabel(vm.state),
        dash(vm.cpu_percent, (value) => `${Number(value).toFixed(1)}%`),
        dash(vm.memory_percent, (value) => `${Number(value).toFixed(1)}%`),
        dash(vm.disk_read_bps, bps), dash(vm.disk_write_bps, bps),
        dash(vm.net_rx_bps, bps), dash(vm.net_tx_bps, bps),
        vm.sampled_at ? when(vm.sampled_at) : "—",
      ];
      cells.forEach((value, index) => {
        const td = document.createElement("td");
        if (index >= 2 && index <= 7) td.className = "num";
        if (index === 2 || index === 3) {
          const wrap = document.createElement("span");
          wrap.className = "monitor-meter";
          const label = document.createElement("span");
          label.textContent = value;
          wrap.appendChild(label);
          if (value !== "—") {
            const bar = document.createElement("span");
            bar.className = "meter";
            const fill = document.createElement("span");
            const raw = index === 2 ? vm.cpu_percent : vm.memory_percent;
            fill.style.width = `${Math.max(0, Math.min(100, Number(raw) || 0))}%`;
            bar.appendChild(fill);
            wrap.appendChild(bar);
          }
          td.appendChild(wrap);
        } else td.textContent = value;
        tr.appendChild(td);
      });
      rows.appendChild(tr);
    });
  };

  const syncRange = (range, push) => {
    current = chartApi.parseRange(range);
    rangeButtons.forEach((button) => {
      const on = button.dataset.range === current;
      button.setAttribute("aria-pressed", on ? "true" : "false");
    });
    const url = new URL(location.href);
    url.searchParams.set("range", current);
    history[push ? "pushState" : "replaceState"]({}, "", url);
  };

  const load = async () => {
    try {
      const response = await fetch(`/hosts/${encodeURIComponent(host)}/monitoring/data?range=${encodeURIComponent(current)}`, { headers: { Accept: "application/json" }, credentials: "same-origin" });
      if (!response.ok) throw new Error(String(response.status));
      error.hidden = true;
      paint(await response.json());
    } catch (_) {
      error.hidden = false;
      error.textContent = lastPayload ? "刷新失败，仍显示上次数据。" : "监控数据暂时不可用。";
      if (!lastPayload && alerts) {
        alerts.hidden = false;
        alerts.dataset.quiet = "1";
        alerts.dataset.state = "error";
        alerts.replaceChildren();
        const line = document.createElement("p");
        line.className = "monitor-quiet";
        line.textContent = "告警暂时不可用";
        alerts.appendChild(line);
      }
      if (!lastPayload) {
        charts?.querySelectorAll(".monitor-chart").forEach((card) => {
          const empty = card.querySelector(".monitor-empty");
          const failure = card.querySelector(".monitor-failure");
          if (empty) empty.hidden = true;
          if (failure) failure.hidden = false;
        });
      }
      if (!lastPayload && rows) {
        rows.replaceChildren();
        const tr = document.createElement("tr");
        const td = document.createElement("td");
        td.colSpan = 9;
        td.className = "muted";
        td.textContent = "监控数据暂时不可用";
        tr.appendChild(td);
        rows.appendChild(tr);
      }
    }
  };

  const arm = () => {
    window.clearTimeout(timer);
    const delay = chartApi.liveDelay(document.visibilityState !== "hidden", liveOn);
    if (!delay) return;
    timer = window.setTimeout(async () => {
      await load();
      arm();
    }, delay);
  };

  rangeButtons.forEach((button) => button.addEventListener("click", () => {
    syncRange(button.dataset.range, true);
    load();
  }));
  window.addEventListener("popstate", () => {
    syncRange(new URLSearchParams(location.search).get("range"), false);
    load();
  });
  if (live) {
    live.addEventListener("click", () => {
      liveOn = !liveOn;
      live.setAttribute("aria-pressed", liveOn ? "true" : "false");
      live.classList.toggle("is-on", liveOn);
      if (liveOn) load();
      arm();
    });
  }
  document.addEventListener("visibilitychange", arm);
  window.addEventListener("resize", () => { if (lastPayload) paintCharts(lastPayload); });
  void reduced;

  charts?.querySelectorAll(".monitor-plot").forEach((plot) => {
    const canvas = plot.querySelector("canvas");
    const tip = plot.querySelector(".monitor-tip");
    const move = (event) => {
      const rect = canvas.getBoundingClientRect();
      canvas._cursor = Math.min(rect.width - pad.right, Math.max(pad.left, event.clientX - rect.left));
      if (lastPayload) paintCharts(lastPayload);
      const model = canvas._model;
      if (!model || !model.present) { tip.hidden = true; return; }
      const index = chartApi.nearestIndex(model, canvas._cursor, rect.width, pad);
      const kind = canvas.closest("[data-chart]").dataset.chart;
      const info = chartApi.tooltip(canvas._series, index, canvas._spec, (value) => kind === "cpu" || kind === "memory" ? `${value.toFixed(1)}%` : bps(value));
      if (!info) { tip.hidden = true; return; }
      tip.hidden = false;
      tip.replaceChildren();
      const time = document.createElement("strong");
      time.textContent = info.at;
      tip.appendChild(time);
      info.lines.forEach((line) => {
        const row = document.createElement("span");
        row.textContent = `${line.label} ${line.text}`;
        tip.appendChild(row);
      });
      tip.style.left = `${canvas._cursor}px`;
    };
    plot.addEventListener("pointermove", move);
    plot.addEventListener("pointerleave", () => {
      tip.hidden = true;
      canvas._cursor = null;
      if (lastPayload) paintCharts(lastPayload);
    });
  });

  syncRange(current, false);
  load();
})();
