(() => {
  const root = document.getElementById("monitor-kpis");
  if (!root) return;
  const host = location.pathname.split("/").filter(Boolean)[1];
  const alerts = document.getElementById("monitor-alerts");
  const rows = document.getElementById("monitor-rows");
  const note = document.getElementById("monitor-range-note");
  const cards = [...root.querySelectorAll(".monitor-kpi")];

  const text = (node, value) => {
    node.textContent = value;
    node.dataset.value = value;
  };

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

  const draw = (card, points) => {
    const svg = card.querySelector("svg");
    svg.replaceChildren();
    if (!points) return;
    const line = document.createElementNS("http://www.w3.org/2000/svg", "polyline");
    line.setAttribute("points", points);
    svg.appendChild(line);
  };

  const paint = (data) => {
    const kpi = data.kpi || {};
    const values = [percent(kpi.cpu_percent), percent(kpi.memory_percent), count(kpi.running_vms), bps(kpi.net_bps), bps(kpi.disk_bps)];
    const notes = [
      kpi.cpu_source === "host" ? "节点读数" : kpi.cpu_source === "guests" ? "虚拟机均值" : (kpi.sampled_at ? `采样 ${when(kpi.sampled_at)}` : "等待采样"),
      "虚拟机均值",
      kpi.vm_total == null ? "VM 总数 —" : `VM 总数 ${kpi.vm_total}`,
      "收 + 发",
      "读 + 写",
    ];
    const sparks = [kpi.spark_cpu, kpi.spark_memory, kpi.spark_running, kpi.spark_net, kpi.spark_disk];
    cards.forEach((card, index) => {
      text(card.querySelector(".monitor-value"), values[index]);
      card.querySelector("[data-note]").textContent = notes[index];
      draw(card, sparks[index]);
    });
    if (note) note.textContent = `范围 ${data.range || "1h"} · 每桶 ${data.bucket_seconds || 60} 秒 · 等时间桶均值，最多 60 桶。`;

    const breaches = data.alerts || [];
    alerts.hidden = false;
    alerts.replaceChildren();
    alerts.dataset.quiet = breaches.length ? "0" : "1";
    if (!breaches.length) {
      alerts.textContent = "无告警";
    } else {
      breaches.forEach((item) => {
        const line = document.createElement("p");
        const who = item.vm ? item.vm : "主机";
        line.textContent = `${who} · ${metricLabel(item.metric)} ${Number(item.value).toFixed(1)}% · 阈值 ${Number(item.threshold).toFixed(1)}%`;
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
      td.textContent = "等待采样";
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
          if (index === 2 && vm.spark_cpu) appendSpark(wrap, vm.spark_cpu);
          if (index === 3 && vm.spark_memory) appendSpark(wrap, vm.spark_memory);
          td.appendChild(wrap);
        } else {
          td.textContent = value;
        }
        tr.appendChild(td);
      });
      rows.appendChild(tr);
    });
  };

  const appendSpark = (parent, points) => {
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", "0 0 120 26");
    svg.setAttribute("class", "spark spark-mini");
    svg.setAttribute("aria-hidden", "true");
    const line = document.createElementNS("http://www.w3.org/2000/svg", "polyline");
    line.setAttribute("points", points);
    svg.appendChild(line);
    parent.appendChild(svg);
  };

  fetch(`/hosts/${encodeURIComponent(host)}/monitoring/data?range=1h`, { headers: { Accept: "application/json" } })
    .then((response) => {
      if (!response.ok) throw new Error(String(response.status));
      return response.json();
    })
    .then(paint)
    .catch(() => {
      rows.replaceChildren();
      const tr = document.createElement("tr");
      const td = document.createElement("td");
      td.colSpan = 9;
      td.textContent = "无法读取采样。";
      tr.appendChild(td);
      rows.appendChild(tr);
    });
})();
