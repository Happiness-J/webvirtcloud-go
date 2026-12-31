"use strict";
try {
  var density = localStorage.getItem("wvc-density");
  document.documentElement.setAttribute("data-density", density === "comfortable" ? "comfortable" : "compact");
} catch (e) {
  document.documentElement.setAttribute("data-density", "compact");
}
