/* 概览页动效：KPI 数字由 number-flow 滚动，面板只做克制的淡入和边框悬停。
   prefers-reduced-motion 时跳过全部动画，直接显示最终数值。 */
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
  if (!root || !root.querySelector(".stats")) return;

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
      }, 80 + i * 40);
      window.setTimeout(function () {
        try { el.animated = false; el.update(value); el.animated = true; } catch (e) {}
      }, 1800 + i * 40);
    } catch (e) { el.textContent = String(value); }
  });

  if (reduced || !animate) return;
  var staged = Array.prototype.slice.call(root.querySelectorAll(".stats .stat, .panel"));
  staged.forEach(function (el, i) {
    el.style.opacity = "0";
    try {
      animate(el, { opacity: [0, 1] }, { duration: 0.22, delay: Math.min(i, 6) * 0.03, ease: "easeOut" });
    } catch (e) { el.style.opacity = "1"; }
  });
})();
