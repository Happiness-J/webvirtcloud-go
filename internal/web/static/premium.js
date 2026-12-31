/* 面板动效：KPI 数字由 number-flow 滚动；侧栏当前项与主区域只做一次淡入。
   悬停用 CSS。prefers-reduced-motion 时跳过动画，直接显示最终数值。 */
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
    if (el.closest(".monitor-kpi")) return;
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
      }, 70 + i * 50);
      window.setTimeout(function () {
        try { el.animated = false; el.update(value); el.animated = true; } catch (e) {}
      }, 1700 + i * 50);
    } catch (e) { el.textContent = String(value); }
  });

  if (reduced || !animate) return;
  var staged = [];
  var active = document.querySelector(".sidebar a.active");
  if (active) staged.push(active);
  root.querySelectorAll(".page-head, .stats, .panel").forEach(function (el) {
    if (staged.length < 6) staged.push(el);
  });
  staged.forEach(function (el, i) {
    try {
      animate(el, { opacity: [0.55, 1], transform: ["translateY(6px)", "translateY(0px)"] }, { duration: 0.32, delay: i * 0.04, ease: "easeOut" });
    } catch (e) { el.style.transform = "none"; el.style.opacity = "1"; }
  });
})();
