/* 概览页高级动效:KPI 数字滚动使用 number-flow,入场 stagger 与悬停过渡使用 motion。
   尊重 prefers-reduced-motion:跳过全部动画,直接呈现最终数值。 */
(function () {
  "use strict";
  var motion = window.Motion || {};
  var nfLib = window.NumberFlowLib || {};
  var animate = typeof motion.animate === "function" ? motion.animate : null;

  function prefersReduced() {
    try {
      if (typeof nfLib.prefersReducedMotion === "function" && nfLib.prefersReducedMotion()) return true;
    } catch (e) {}
    try { return window.matchMedia("(prefers-reduced-motion: reduce)").matches; } catch (e) { return false; }
  }
  var reduced = prefersReduced();
  var root = document.querySelector("main.container");
  if (!root) return;

  root.querySelectorAll("number-flow").forEach(function (el, i) {
    var raw = el.getAttribute("data-value");
    if (raw === null || raw === "") raw = el.textContent;
    var value = Number(String(raw).replace(/[^0-9.eE+-]/g, ""));
    if (!isFinite(value)) return;
    el.textContent = String(value);
    if (reduced || typeof el.update !== "function") return;
    try {
      el.animated = false;
      el.update(0);
      window.setTimeout(function () {
        try { el.animated = true; el.update(value); } catch (e) {}
      }, 260 + i * 120);
      window.setTimeout(function () {
        try { el.animated = false; el.update(value); el.animated = true; } catch (e) {}
      }, 3200 + i * 120);
    } catch (e) { el.textContent = String(value); }
  });

  if (reduced || !animate) return;
  var staged = Array.prototype.slice.call(root.querySelectorAll(".stats .stat, .panel, .resource-group"));
  staged.forEach(function (el, i) {
    el.style.opacity = "0";
    try {
      animate(el, { opacity: [0, 1], y: [14, 0] }, { duration: 0.55, delay: i * 0.07, ease: [0.22, 1, 0.36, 1] });
    } catch (e) { el.style.opacity = "1"; }
  });
  Array.prototype.slice.call(root.querySelectorAll(".stats .stat, .resource-card")).forEach(function (el) {
    el.addEventListener("pointerenter", function () {
      try { animate(el, { y: -3 }, { duration: 0.18, ease: "easeOut" }); } catch (e) {}
    });
    el.addEventListener("pointerleave", function () {
      try { animate(el, { y: 0 }, { duration: 0.3, ease: "easeOut" }); } catch (e) {}
    });
  });
})();
