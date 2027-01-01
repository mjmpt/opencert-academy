// Shared navigation. The checkbox and links work without JavaScript too.
(function () {
  "use strict";
  const doc = document, view = doc.body.dataset.view;
  const rail = doc.querySelector(".summit-side"), toggle = doc.getElementById("navtoggle");
  if (!rail || !toggle) return;
  const mobile = matchMedia("(max-width: 860px)");
  function mark() {
    const hash = location.hash.slice(1);
    let current = ({ lesson: "courses", exam: "courses", practice: "tests", sim: "tests", result: "tests" })[view] || view;
    if (view === "my" && ["courses", "labs", "tests"].includes(hash)) current = hash;
    if (view === "progress" && ["bookmarks", "achievements", "settings"].includes(hash)) current = hash;
    if (view === "home") current = hash === "how" ? "how" : rail.querySelector('[data-section="home"]') && !hash ? "home" : "catalog";
    for (const a of rail.querySelectorAll("a[data-section]")) {
      a.title = a.textContent.trim();
      if (a.dataset.section === current) a.setAttribute("aria-current", "page");
      else a.removeAttribute("aria-current");
    }
    if ((view === "progress" || view === "my") && doc.body.dataset.icons) {
      doc.querySelectorAll(".langlist a[lang]").forEach(a => { a.hash = location.hash; });
    }
  }
  mark();
  window.addEventListener("hashchange", mark);
  function sync() {
    const open = mobile.matches && toggle.checked;
    for (const area of doc.querySelectorAll("body > .top, body > main, body > footer, body > .skip")) area.inert = open;
    if (open) (rail.querySelector("[aria-current]") || rail.querySelector("a")).focus();
  }
  function restore() {
    toggle.checked = false;
    try { if (!mobile.matches) toggle.checked = localStorage.getItem("oca:rail") === "compact"; } catch (_) { /* optional */ }
    sync();
  }
  function close() {
    if (!mobile.matches || !toggle.checked) return;
    toggle.checked = false;
    sync();
    toggle.focus({ preventScroll: true });
  }
  toggle.addEventListener("change", () => {
    if (!mobile.matches) {
      try { localStorage.setItem("oca:rail", toggle.checked ? "compact" : "full"); } catch (_) { /* optional */ }
    }
    sync();
  });
  rail.addEventListener("click", ev => { if (ev.target.closest("a")) close(); });
  doc.addEventListener("keydown", ev => { if (ev.key === "Escape") close(); });
  mobile.addEventListener("change", restore);
  window.addEventListener("pageshow", restore);
  restore();

  // Count each answered question once. A generated question list includes
  // blanks. Older builds even recorded those blanks as failed reviews.
  function answeredQuestions(p) {
    const answered = new Set(), skipped = new Map();
    for (const a of p.att) {
      if (!a.fin) continue;
      for (const id of a.ids || []) {
        const key = a.e + "/" + id;
        if (a.ans?.[id]?.length || a.typed?.includes(id)) answered.add(key);
        else if (a.ans) skipped.set(key, Math.max(skipped.get(key) || 0, a.fin));
      }
    }
    // Preserve review history after the 40-attempt window rolls over.
    for (const [exam, rows] of Object.entries(p.review || {})) {
      for (const [id, row] of Object.entries(rows)) {
        const key = exam + "/" + id;
        if (row[2] || skipped.get(key) !== row[0]) answered.add(key);
      }
    }
    return answered;
  }

  // Browser progress stays in static.js. These views consume its v1 record.
  window.ocaSummit = function ({ progress, index, el, icon, canSave, edit }) {
    const T = window.ocaText;
    const xp = rail.querySelector("[data-xp]"), streak = doc.querySelector(".summit-streak");
    const save = doc.querySelector("[data-summit-save]");
    const course = doc.querySelector("[data-course]"), lesson = doc.querySelector("[data-complete]");
    const key = lesson ? lesson.dataset.complete + "/" + lesson.dataset.lesson : course ? course.dataset.course + "/" : null;
    const shelves = doc.querySelectorAll("[data-shelf]"), grid = doc.querySelector(".medal-grid");
    const library = doc.querySelector(".library-list"), overview = doc.querySelector("[data-overview]");
    const text = n => n.toLocaleString(doc.documentElement.lang);
    let dayCount;
    try { dayCount = new Intl.NumberFormat(doc.documentElement.lang, { style: "unit", unit: "day" }); }
    catch (_) { dayCount = { format: text }; }
    const localDay = date => Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()) / 86400000;

    function stats(p) {
      const days = new Set(), reviewed = answeredQuestions(p);
      const add = ts => { if (ts) days.add(localDay(new Date(ts))); };
      let lessons = 0, labs = 0, projects = 0;
      for (const bucket of Object.values(p.done)) {
        const times = Object.values(bucket || {});
        lessons += times.length;
        times.forEach(add);
      }
      for (const [id, ts] of Object.entries(p.labs)) {
        if (id.startsWith("work.")) projects++;
        else labs++;
        add(ts);
      }
      for (const rows of Object.values(p.review || {})) {
        for (const row of Object.values(rows)) add(row[0]);
      }
      for (const a of p.att) {
        if (a.fin && (a.typed?.length || a.ids.some(id => a.ans?.[id]?.length))) add(a.fin);
      }
      let day = localDay(new Date()), run = 0;
      if (!days.has(day)) day--;
      while (days.has(day--)) run++;
      const points = 50 * lessons + 60 * labs + 75 * projects + 10 * reviewed.size;
      const level = Math.floor(points / 500) + 1;
      xp.hidden = false;
      xp.querySelector("bdi").textContent = text(level);
      xp.querySelector("small").textContent = text(points % 500) + " / " + text(500) + " XP";
      xp.querySelector("progress").value = points % 500;
      xp.title = xp.querySelector("b").textContent + " · " + text(points) + " XP";
      streak.hidden = !run;
      streak.querySelector("bdi").textContent = dayCount.format(run);
      if (overview) {
        overview.hidden = false;
        overview.querySelector('[data-total="lessons"]').textContent = text(lessons);
        overview.querySelector('[data-total="labs"]').textContent = text(labs);
        overview.querySelector('[data-total="questions"]').textContent = text(reviewed.size);
        overview.querySelector('[data-total="points"]').textContent = text(points) + " XP";
      }
      if (!grid) return;
      doc.querySelector("[data-total-xp]").textContent = text(points) + " XP";
      grid.replaceChildren();
      for (const [name, title, count, goal] of [
        ["compass", "dash.lessons", lessons, 1], ["book", "dash.lessons", lessons, 20],
        ["terminal", "dash.labs", labs, 3], ["target", "quality.question", reviewed.size, 50],
        ["bolt", "work.title", projects, 1], ["flame", "summit.streak", run, 7],
        ["certificate", "home.level_label", level, 5], ["trophy", "dash.lessons", lessons, 100]
      ]) {
        const card = el("li", count >= goal ? "earned" : "");
        const mark = el("span", "medal-score", text(Math.min(count, goal)) + " / " + text(goal));
        if (count >= goal) mark.prepend(icon("check"));
        card.append(icon(name), el("h2", null, T[title]), mark);
        grid.append(card);
      }
    }

    function change(key, values) {
      if (edit(key, values)) return true;
      window.alert(T["static.nostore_h"]);
      return false;
    }
    function label(button, on) {
      button.title = T[on ? "summit.unmark" : "summit.bookmark"];
      button.setAttribute("aria-label", button.title);
      button.setAttribute("aria-pressed", String(on));
    }
    if (save && key && canSave) {
      save.append(icon("bookmark"));
      save.hidden = false;
      save.addEventListener("click", () => {
        const added = save.getAttribute("aria-pressed") !== "true";
        const prior = doc.querySelector(".saved-tip");
        if (prior) prior.remove();
        if (!change(key, { saved: added }) || !added) return;
        const tip = el("a", "saved-tip", T["prefs.saved"] + " " + T["summit.notes"]);
        tip.setAttribute("role", "status");
        tip.href = rail.querySelector('[data-section="bookmarks"]').href;
        tip.append(icon("arrow"));
        doc.body.append(tip);
        setTimeout(() => tip.remove(), 5000);
      });
    }
    function drawLibrary(idx) {
      // Only link to titles and destinations in this language's course index.
      const drafts = new Map();
      for (const field of library.querySelectorAll("textarea")) {
        if (field.defaultValue !== field.value) drafts.set(field.dataset.key, field.value);
      }
      const rows = Object.entries(progress.library || {}).sort((a, b) => b[1].at - a[1].at);
      library.replaceChildren();
      for (const [id, item] of rows) {
        if (!item.saved && !item.note && !drafts.has(id)) continue;
        const [exam, lesson] = id.split("/"), c = idx[exam];
        if (!c || !c.h) continue;
        const l = lesson && c.l.find(r => r[0] === lesson);
        if (lesson && !l) continue;
        const card = el("article", "box saved-item");
        const a = el("a", "", l ? l[1] : c.n);
        a.href = l ? l[2] : c.h;
        const title = el("h2");
        title.append(a);
        const bookmark = el("button", "library-star");
        bookmark.append(icon("bookmark"));
        label(bookmark, item.saved);
        bookmark.onclick = () => change(id, { saved: !item.saved });
        card.append(bookmark, el("p", "muted small", l ? c.n : c.v), title);
        const notes = el("details"), summary = el("summary", null, T["summit.notes"]);
        const input = el("textarea"), submit = el("button", "btn small", T["prefs.save"]);
        input.defaultValue = item.note;
        input.dataset.key = id;
        if (drafts.has(id)) input.value = drafts.get(id);
        input.maxLength = 2000;
        input.rows = 4;
        input.dir = "auto";
        input.setAttribute("aria-label", T["summit.notes"]);
        notes.open = !!item.note || drafts.has(id);
        submit.onclick = () => {
          if (change(id, { note: input.value.trim() })) {
            input.defaultValue = input.value;
            doc.querySelector("[data-note-status]").textContent = T["prefs.saved"];
          }
        };
        notes.append(summary, input, submit);
        card.append(notes);
        library.append(card);
      }
      if (!library.childElementCount) library.append(el("p", "box", T["summit.empty"]));
    }

    function shelf() {
      const name = ["bookmarks", "settings", "achievements"].includes(location.hash.slice(1)) ? location.hash.slice(1) : "progress";
      for (const panel of shelves) panel.hidden = panel.dataset.shelf !== name;
      if (name === "bookmarks") index().then(drawLibrary).catch(() => { library.textContent = T["dash.unavailable"]; });
    }
    if (shelves.length) {
      const nameForm = doc.querySelector(".display-name"), input = nameForm.querySelector("input");
      if (canSave) {
        nameForm.hidden = false;
        input.value = localStorage.getItem("oca:nickname") || "";
        const status = nameForm.querySelector("[role=status]");
        input.oninput = () => { status.textContent = ""; };
        nameForm.onsubmit = ev => {
          ev.preventDefault();
          try {
            localStorage.setItem("oca:nickname", input.value.trim());
            status.textContent = T["prefs.saved"];
          } catch (_) { status.textContent = T["static.nostore_h"]; }
        };
      }
      const langs = doc.querySelector("[data-settings-language]");
      doc.querySelectorAll(".langlist a[lang]").forEach(a => {
        const option = el("option", "", a.textContent.trim());
        option.value = a.href;
        option.selected = a.hasAttribute("aria-current");
        langs.append(option);
      });
      window.addEventListener("hashchange", () => {
        if (canSave && location.hash === "#settings") input.value = localStorage.getItem("oca:nickname") || "";
      });
      langs.onchange = () => { location.href = langs.value.split("#")[0] + "#settings"; };
      window.addEventListener("hashchange", () => { shelf(); window.scrollTo(0, 0); });
    }
    function paint(p) {
      progress = p;
      stats(p);
      if (save && key) label(save, !!(p.library && p.library[key] && p.library[key].saved));
      if (shelves.length) shelf();
    }
    paint(progress);
    return paint;
  };
})();
