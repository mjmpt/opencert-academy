// OpenCert Academy, browser edition: apply the theme picked on this device
// before the page paints (static.js stores it; the static site has no server
// to remember it).
(function () {
  "use strict";
  try {
    var t = window.localStorage.getItem("oca:theme");
    // Honor existing records, including learners following the system theme.
    if (!t && !window.localStorage.getItem("oca:progress")) {
      window.localStorage.setItem("oca:theme", "dark");
      t = "dark";
    }
    if (t === "light" || t === "dark") document.documentElement.setAttribute("data-theme", t);
  } catch (e) { /* storage off: follow the system theme */ }
})();
