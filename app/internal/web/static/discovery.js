// Present the existing catalog filters, search results and study plan.
// Selection, recommendations and persistence stay with their original handlers.
(function () {
  "use strict";
  var catalog = document.querySelector(".catalog-sec");
  if (catalog) {
    var query = catalog.querySelector("#cq");
    // A search made from the pinned toolbar should reveal the first result.
    query.addEventListener("input", function () {
      if (catalog.getBoundingClientRect().top < 0) catalog.scrollIntoView({ behavior: "instant" });
    });
    catalog.querySelector("[data-reset-catalog]").addEventListener("click", function () {
      catalog.querySelector("[data-vfilter]").value = "all";
      catalog.querySelector("[data-lfilter]").value = "all";
      query.value = "";
      var native = catalog.querySelector('[data-native-filter][aria-pressed="true"]');
      if (native) native.click();
      catalog.querySelector("[data-dchip]").click();
      query.focus();
    });
  }

  var heading = document.querySelector("[data-search-count]");
  if (heading) {
    var all = heading.textContent;
    var search = document.querySelector("[data-static-search]");
    var results = document.querySelector("[data-search-list]");
    function showCount() {
      var shown = results.querySelectorAll("li:not([hidden])").length;
      heading.textContent = !search.elements.q.value.trim() ? all :
        shown === 1 ? heading.dataset.resultOne : heading.dataset.resultMany.replace("%d", shown);
    }
    // Run after static.js has filtered the list for the current URL or input.
    document.addEventListener("DOMContentLoaded", showCount);
    search.addEventListener("input", showCount);
  }

  var map = document.querySelector(".route-preview");
  if (!map) return;
  var labels = window.ocaText;
  var codes = new Map();
  document.querySelectorAll(".ptile.course").forEach(function (tile) {
    codes.set(tile.getAttribute("href"), tile.querySelector(".pt-code").textContent);
  });
  var template = map.querySelector("template");
  var title = document.querySelector("[data-route-heading]");
  map.closest("[data-planner]").addEventListener("oca:roadmap", function (event) {
    var plan = event.detail;
    title.textContent = labels["road." + plan.role];
    map.querySelectorAll(".route-stop").forEach(function (link) { link.remove(); });
    // The paths supplied by the catalog have three or four checkpoints.
    // Longer routes still have their full, interactive stage list.
    map.hidden = plan.stages.length !== 3 && plan.stages.length !== 4;
    if (map.hidden) return;
    map.classList.toggle("four-stops", plan.stages.length === 4);
    plan.stages.forEach(function (stage, index) {
      var course = stage.course;
      var complete = stage.done === course.l.length;
      var next = stage.id === plan.next;
      var code = codes.get(course.h);
      var text = labels["road.stage"] + " " + (index + 1);
      var link = template.content.firstElementChild.cloneNode(true);
      var description = course.n + " · " + text + " · " + labels["road.progress"] +
          " " + stage.done + "/" + course.l.length;
      if (course.art) {
        var art = document.createElement("img");
        art.src = course.art;
        art.alt = "";
        link.querySelector(".route-pin").appendChild(art);
      }
      link.href = course.h;
      link.title = description;
      link.setAttribute("aria-label", description);
      if (next) link.setAttribute("aria-current", "step");
      link.classList.toggle("route-prior", index < plan.start);
      link.classList.toggle("route-complete", complete);
      link.querySelector("bdi").textContent = code && code.length <= 14 ? code : course.v;
      link.querySelector("small").textContent = complete ? labels["dash.done"] :
          stage.done ? stage.done + "/" + course.l.length : text;
      map.appendChild(link);
    });
  });
})();
