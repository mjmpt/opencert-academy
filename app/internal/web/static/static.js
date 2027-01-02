// OpenCert Academy, browser edition. The static site has no server, so this
// script keeps the learner's progress in this browser (localStorage key
// "oca:progress"): lessons marked done and practice exams. It protects that
// data three ways:
//   1. it asks the browser to keep the storage (navigator.storage.persist);
//   2. the Progress page saves it to a file and loads it back, in any browser
//      on any device, and a reminder asks for a new file now and then;
//   3. it warns when the browser cannot store anything (storage off) or may
//      throw the data away (a private window, storage not kept).
// It also builds practice exams from the exam's question file with the same
// rules as the server (package sim), scores them and shows the result.
// Everything shown comes from the site's own files and is inserted as text.
(function () {
  "use strict";

  var doc = document, html = doc.documentElement;
  var base = html.getAttribute("data-base") || "";
  var KEY = "oca:progress", DAY = 864e5;
  var pageLang = (location.pathname.slice(base.length).split("/")[1] || "en");

  var store = null;
  try {
    store = window.localStorage;
    store.setItem("oca:probe", "1");
    store.removeItem("oca:probe");
  } catch (e) { store = null; }

  var parse = function (s) { try { return JSON.parse(s); } catch (e) { return null; } };
  var T = window.ocaText || {};
  var fmt = function (s) {
    var a = Array.prototype.slice.call(arguments, 1), i = 0;
    return String(s).replace(/%([%ds])/g, function (m, c) { return c === "%" ? "%" : String(a[i++]); });
  };
  var tr = function (dict, k) { return (dict && dict[k]) || T[k] || k; };
  var el = function (tag, cls, text) {
    var e = doc.createElement(tag);
    if (cls) e.className = cls;
    if (text != null) e.textContent = text;
    return e;
  };
  var icon = function (name) {
    var ns = "http://www.w3.org/2000/svg", svg = doc.createElementNS(ns, "svg");
    svg.setAttribute("class", /^(arrow|back|play)$/.test(name) ? "i flip-rtl" : "i");
    svg.setAttribute("aria-hidden", "true");
    var use = doc.createElementNS(ns, "use");
    use.setAttribute("href", doc.body.dataset.icons + "#" + name);
    svg.appendChild(use);
    return svg;
  };
  var tagLang = function (e, l) {
    if (!l || l === pageLang) return e;
    var map = { "pt-br": "pt-BR", "zh-hans": "zh-Hans", "zh-hant": "zh-Hant" };
    e.lang = map[l] || l;
    e.dir = (l === "ar" || l === "ur") ? "rtl" : "ltr";
    return e;
  };
  var pct = function (a, b) { return b ? Math.floor((200 * a + b) / (2 * b)) : 0; };
  var day = function (ts) { return new Date(ts).toISOString().slice(0, 10); };

  // ---------- the progress record ----------
  var reviewKinds = ["smart", "diagnostic", "due", "weak", "mistakes", "unseen", "custom"];
  var fresh = function () { return { v: 1, done: {}, att: [], labs: {}, plans: {}, at: Date.now() }; };
  var load = function () {
    var p = store && parse(store.getItem(KEY));
    if (!p || p.v !== 1 || typeof p !== "object") p = fresh();
    if (!p.done || typeof p.done !== "object") p.done = {};
    if (!Array.isArray(p.att)) p.att = [];
    p.labs = p.labs || {};
    p.plans = p.plans || {};
    var records = p.library;
    delete p.library;
    mergeLibrary(p, records);
    var road = p.road;
    delete p.road;
    mergeRoad(p, road);
    if (store) mergeLabs(p.labs, parse(store.getItem("oca:labs")));
    return p;
  };
  var P = load();
  // Earlier browser versions kept labs separately. Merge them lazily so old
  // offline lessons and new progress backups can be used together.
  function mergeLabs(dest, labs) {
    Object.keys(labs || {}).forEach(function (id) {
      var ts = labs[id];
      if (/^[A-Za-z0-9._-]{1,80}$/.test(id) && !(id in Object.prototype) && id !== "prototype" &&
          Number.isSafeInteger(ts) && ts > (dest[id] || 0) && ts <= Date.now() + DAY) dest[id] = ts;
    });
  }
  // Backups only carry course and lesson IDs. Page titles and links always
  // come from the localized index. Keep deletions to resolve older backups.
  function mergeLibrary(dest, records) {
    if (!records || typeof records !== "object" || Array.isArray(records)) return;
    Object.keys(records).forEach(function (key) {
      var row = records[key], ids = key.split("/");
      if (ids.length !== 2 || !ids[0] || !ids.every(function (s) {
        return /^[A-Za-z0-9._-]{0,80}$/.test(s) && !(s in Object.prototype) && s !== "prototype";
      }) || !row || !Number.isSafeInteger(row.at) || row.at <= 0 || row.at > Date.now() + DAY ||
      typeof row.note !== "string" || row.note.length > 2000 || typeof row.saved !== "boolean") return;
      var library = dest.library = dest.library || {};
      if (!library[key] || row.at > library[key].at) library[key] = { at: row.at, note: row.note, saved: row.saved };
    });
  }
  var put = function () {
    if (!store) return false;
    try {
      // Preserve newer schedules and lab completions from other open pages.
      var latest = load();
      mergeLibrary(P, latest.library);
      mergeLabs(P.labs, latest.labs);
      mergeRoad(P, latest.road);
      Object.keys(latest.plans).forEach(function (exam) {
        var plan = latest.plans[exam];
        if (!P.plans[exam] || plan.updated > P.plans[exam].updated) P.plans[exam] = plan;
      });
      store.setItem(KEY, JSON.stringify(P));
      return true;
    } catch (e) { return false; }
  };
  var asked = false;
  var askPersist = function () {
    if (asked || !navigator.storage || !navigator.storage.persist) return;
    asked = true;
    navigator.storage.persisted().then(function (y) {
      return y || navigator.storage.persist();
    }).then(function (ok) {
      try { store.setItem("oca:persist", ok ? "1" : "0"); } catch (e) { /* storage off */ }
    }).catch(function () { /* not supported */ });
  };
  var save = function () {
    P.changed = Date.now();
    var ok = put();
    if (ok) { askPersist(); if (summit) summit(P); }
    return ok;
  };
  doc.addEventListener("oca:labdone", function (event) {
    var data = event.detail, lesson = doc.querySelector("[data-complete]");
    if (!lesson || !data) return;
    if (store) P = load();
    mergeLabs(P.labs, data);
    P.last = { e: lesson.dataset.complete, ts: Date.now() };
    save();
  });
  var lessonCount = function () {
    var n = 0;
    Object.keys(P.done).forEach(function (e) { n += Object.keys(P.done[e] || {}).length; });
    return n;
  };
  var simCount = function () { return P.att.filter(function (a) { return a.fin; }).length; };
  var hasProgress = function () { return Object.values(P.library || {}).some(function (r) { return r.saved || r.note; }) || !!P.road || lessonCount() > 0 || P.att.length > 0 || Object.keys(P.plans).length > 0 || Object.keys(P.labs).length > 0; };
  // At most 40 practice exams are kept; the oldest go first.
  var trim = function () {
    P.att.sort(function (a, b) { return (a.s || 0) - (b.s || 0); });
    while (P.att.length > 40) P.att.shift();
  };

  var exportFile = function () {
    if (store) P = load();
    var data = { app: "opencert-academy", kind: "progress", v: 1, exported: new Date().toISOString(), progress: P };
    var blob = new Blob([JSON.stringify(data)], { type: "application/json" });
    var a = el("a");
    a.href = URL.createObjectURL(blob);
    a.download = "opencert-progress-" + day(Date.now()) + ".json";
    doc.body.appendChild(a);
    a.click();
    window.setTimeout(function () { URL.revokeObjectURL(a.href); a.remove(); }, 2000);
    P.saved = Date.now();
    put();
  };
  // importData merges a progress file into this browser: lessons done in
  // either place stay done, practice exams from both are kept.
  var importData = function (data) {
    if (!data || data.app !== "opencert-academy" || data.kind !== "progress" || !data.progress || typeof data.progress !== "object") return null;
    // A backup file is untrusted input: keep only well-formed ids (never the
    // names that reach Object.prototype) and copy known fields only.
    if (data.v !== 1 || data.progress.v !== 1 || !data.progress.done ||
        typeof data.progress.done !== "object" || Array.isArray(data.progress.done) || !Array.isArray(data.progress.att)) return null;
    // Merge into a private copy. A quota error must leave existing progress intact.
    var original = store ? load() : P;
    P = parse(JSON.stringify(original));
    var src = data.progress, n = 0, m = 0, ok = /^[A-Za-z0-9._-]{1,80}$/;
    var good = function (s) { if (typeof s !== "string" && typeof s !== "number") return false; s = String(s); return ok.test(s) && s !== "prototype" && !Object.prototype.hasOwnProperty.call(Object.prototype, s); };
    var num = function (x) { return Number.isSafeInteger(x) && x > 0 && x <= 8640000000000000 ? x : 0; };
    var ids = function (a) { return Array.isArray(a) ? a.filter(function (x) { return typeof x === "string" && good(x); }).slice(0, 500) : []; };
    var lists = function (o) {
      var r = {};
      if (o && typeof o === "object") Object.keys(o).forEach(function (k) { if (good(k)) r[k] = ids(o[k]); });
      return r;
    };
    mergeLibrary(P, src.library);
    mergeLabs(P.labs, src.labs);
    mergeRoad(P, src.road);
    Object.keys(src.plans || {}).forEach(function (id) {
      var plan = src.plans[id];
      if (!good(id) || !validDashboardPlan(plan) || !num(plan.updated) || plan.updated > Date.now() + DAY) return;
      if (!P.plans[id] || plan.updated > P.plans[id].updated) {
        P.plans[id] = { date: plan.date, minutes: plan.minutes, days: plan.days, updated: plan.updated };
      }
    });
    Object.keys(src.done || {}).forEach(function (e) {
      var d = src.done[e];
      if (!good(e) || !d || typeof d !== "object" || Array.isArray(d)) return;
      P.done[e] = P.done[e] || {};
      Object.keys(d).forEach(function (l) {
        if (!good(l) || P.done[e][l]) return;
        P.done[e][l] = num(d[l]) || Date.now();
        n++;
      });
    });
    // Review history outlives the 40 full attempts. Merge per question,
    // preferring the latest completed review, including when restoring twice.
    Object.keys(src.review || {}).forEach(function (exam) {
      var records = src.review[exam];
      if (!good(exam) || !records || typeof records !== "object" || Array.isArray(records)) return;
      Object.keys(records).forEach(function (id) {
        var row = records[id];
        if (!good(id) || !Array.isArray(row) || row.length !== 3 || !num(row[0]) ||
            row[0] > Date.now() + DAY || !Number.isInteger(row[1]) || row[1] < 0 || row[1] > 5 ||
            ![0, 1, 2].includes(row[2])) return;
        P.review = P.review || {};
        var dest = P.review[exam] = P.review[exam] || {};
        if (!dest[id] || dest[id][0] < row[0]) dest[id] = row.slice();
      });
    });
    var have = {};
    P.att.forEach(function (a) { have[a.id] = true; });
    (Array.isArray(src.att) ? src.att : []).forEach(function (a) {
      if (!a || typeof a !== "object" || !good(a.id) || !good(a.e) || !Array.isArray(a.ids) || have[a.id]) return;
      var questions = ids(a.ids);
      if (!questions.length || questions.length !== a.ids.length || new Set(questions).size !== questions.length) return;
      P.att.push({
        id: String(a.id), e: String(a.e), m: a.m === "learn" ? "learn" : "exam", ql: typeof a.ql === "string" && good(a.ql) ? a.ql : "en",
        focus: a.m === "learn" && reviewKinds.includes(a.focus) ? a.focus : undefined,
        typed: ids(a.typed).filter(function (id) { return questions.includes(id); }),
        unsure: ids(a.unsure).filter(function (id) { return questions.includes(id); }),
        n: Number.isSafeInteger(a.n) && a.n >= num(a.c) && a.n <= questions.length ? a.n : undefined,
        archived: a.archived ? lists(a.archived) : undefined,
        s: num(a.s), dl: num(a.dl), min: num(a.min), ids: questions, ord: lists(a.ord), ans: lists(a.ans), c: Math.min(num(a.c), questions.length), fin: num(a.fin), late: a.late === true
      });
      have[a.id] = true;
      m++;
    });
    trim();
    if (src.last && good(src.last.e) && (!P.last || num(src.last.ts) > (P.last.ts || 0))) P.last = { e: String(src.last.e), ts: num(src.last.ts) };
    if (!save()) { P = original; return null; }
    return [n, m];
  };

  // ---------- warnings and the backup reminder ----------
  var main = doc.getElementById("main");
  var note = function (h, p, cls) {
    var box = el("div", "notice static-note " + (cls || "warn"));
    box.setAttribute("role", "status");
    var t = el("p");
    t.appendChild(el("b", null, h));
    t.appendChild(doc.createTextNode(" " + p));
    box.appendChild(t);
    if (main) main.insertBefore(box, main.firstChild);
    return box;
  };
  var onProgressPage = !!doc.querySelector("[data-progress-page]");
  if (main && !doc.body.hasAttribute("data-root-langs")) {
    if (!store) {
      note(tr(null, "static.nostore_h"), tr(null, "static.nostore_p"), "err");
    } else if (!onProgressPage && hasProgress()) {
      var now = Date.now(), since = P.saved || P.at || now;
      var stale = !P.saved || (P.changed || 0) > P.saved;
      if (stale && now - since > 7 * DAY && now > (P.snooze || 0)) {
        var box = note(tr(null, "static.remind_h"), tr(null, "static.remind_p"));
        var act = el("p", "static-note-act");
        var sv = el("button", "btn small", tr(null, "static.save"));
        sv.type = "button";
        var later = el("button", "btn ghost small", tr(null, "static.later"));
        later.type = "button";
        sv.addEventListener("click", function () { exportFile(); box.remove(); });
        later.addEventListener("click", function () { if (store) P = load(); P.snooze = Date.now() + 7 * DAY; put(); box.remove(); });
        act.appendChild(sv);
        act.appendChild(later);
        box.appendChild(act);
      }
    }
    // A private window or a browser that does not keep the storage: say so
    // once per visit, as soon as there is something to lose.
    if (store && hasProgress() && navigator.storage && navigator.storage.persisted && navigator.storage.estimate) {
      Promise.all([navigator.storage.persisted(), navigator.storage.estimate()]).then(function (r) {
        var risky = !r[0] && r[1] && r[1].quota && r[1].quota < 120 * 1024 * 1024;
        var seen = false;
        try { seen = window.sessionStorage.getItem("oca:risk") === "1"; window.sessionStorage.setItem("oca:risk", "1"); } catch (e) { seen = false; }
        if (risky && (!seen || onProgressPage)) note(tr(null, "static.risk_h"), tr(null, "static.risk_p"));
      }).catch(function () { /* not supported */ });
    }
  }

  // ---------- language and theme ----------
  if (store && /^[a-z]{2}(-[a-z]+)?$/.test(pageLang) && !doc.body.hasAttribute("data-root-langs")) {
    try { store.setItem("oca:lang", pageLang); } catch (e) { /* storage off */ }
  }
  if (doc.body.hasAttribute("data-root-langs")) {
    // The front door: go on to the language used last, or the browser's own.
    var links = Array.prototype.slice.call(doc.querySelectorAll("a[data-lang]"));
    var have = links.map(function (a) { return a.getAttribute("data-lang"); });
    var pick = store && store.getItem("oca:lang");
    if (have.indexOf(pick) < 0) {
      pick = null;
      (navigator.languages || [navigator.language || "en"]).some(function (l) {
        l = String(l).toLowerCase();
        var c = l === "zh-tw" || l === "zh-hk" || l === "zh-mo" || l.indexOf("zh-hant") === 0 ? "zh-hant" : l.indexOf("zh") === 0 ? "zh-hans" : l.indexOf("pt") === 0 ? "pt-br" : l.split("-")[0];
        if (have.indexOf(c) >= 0) { pick = c; return true; }
        return false;
      });
    }
    location.replace(base + "/" + (pick || "en") + "/");
    return;
  }

  var tick = doc.querySelector(".thememenu .tick");
  var applyTheme = function (th) {
    if (th === "light" || th === "dark") html.setAttribute("data-theme", th); else html.removeAttribute("data-theme");
    var cur = th === "light" || th === "dark" ? th : "system";
    doc.querySelectorAll("[data-theme-set]").forEach(function (a) {
      var on = a.getAttribute("data-theme-set") === cur, tk = a.querySelector(".tick");
      if (on) a.setAttribute("aria-current", "true"); else a.removeAttribute("aria-current");
      if (on && !tk && tick) a.appendChild(tick.cloneNode(true));
      if (!on && tk) tk.remove();
      if (on) {
        var sum = doc.querySelector(".thememenu summary"), ic = a.querySelector("svg.i");
        if (sum && ic) { sum.textContent = ""; sum.appendChild(ic.cloneNode(true)); }
        var nm = a.querySelector("span");
        if (sum && nm) sum.setAttribute("aria-label", tr(null, "theme.label") + ": " + nm.textContent);
      }
    });
  };
  if (store) applyTheme(store.getItem("oca:theme"));
  doc.querySelectorAll("[data-theme-set]").forEach(function (a) {
    a.addEventListener("click", function (ev) {
      ev.preventDefault();
      var th = a.getAttribute("data-theme-set");
      try { store.setItem("oca:theme", th); } catch (e) { /* storage off */ }
      applyTheme(th);
      var d = a.closest("details");
      if (d) d.open = false;
    });
  });

  // ---------- offline: service worker and "save this course" ----------
  var swOK = "serviceWorker" in navigator && (location.protocol === "https:" || location.hostname === "localhost" || location.hostname === "127.0.0.1");
  if (swOK) navigator.serviceWorker.register(base + "/sw.js", { scope: base + "/" }).catch(function () { /* offline use only */ });

  var courseIndex = null;
  var getIndex = function () {
    if (!courseIndex) {
      courseIndex = fetch(base + "/data/c/" + pageLang + ".json").then(function (r) {
        if (!r.ok) throw new Error("index");
        return r.json();
      });
    }
    return courseIndex;
  };

  var summit = window.ocaSummit && window.ocaSummit({
    progress: P, index: getIndex, el: el, icon: icon, canSave: !!store,
    edit: function (key, changes) {
      // Read the latest version first. A note in an older tab must never
      // revert a lesson, attempt or study plan saved in another tab.
      var previous = P;
      P = load();
      var entry = (P.library || {})[key] || { saved: false, note: "", at: 0 };
      var updated = Object.assign({}, entry, changes, { at: Math.max(Date.now(), entry.at + 1) });
      mergeLibrary(P, { [key]: updated });
      if (save()) return true;
      P = previous;
      return false;
    }
  });
  if (summit && store) {
    function refreshSummit() {
      var latest = load();
      if (onProgressPage) {
        P = latest;
        paintStatus();
      }
      summit(latest);
    }
    window.addEventListener("storage", function (ev) {
      if (ev.key === KEY || ev.key === null) refreshSummit();
    });
    window.addEventListener("pageshow", function (ev) { if (ev.persisted) refreshSummit(); });
  }

  var offBtn = doc.querySelector("[data-offline]");
  if (offBtn && swOK && window.caches) {
    offBtn.hidden = false;
    var offOut = doc.querySelector("[data-offline-out]");
    offBtn.addEventListener("click", function () {
      var ex = offBtn.getAttribute("data-offline");
      offBtn.disabled = true;
      getIndex().then(function (idx) {
        var c = idx[ex];
        if (!c || !c.outline) throw new Error("course");
        var urls = [c.h, c.h + "practice/", base + "/404.html", base + "/" + pageLang + "/", base + "/" + pageLang + "/my/", base + "/" + pageLang + "/progress/"];
        urls.push(base + "/" + pageLang + "/paths/", base + "/data/roadmaps.json");
        if (c.q) urls.push(c.q);
        c.l.forEach(function (l) { urls.push(l[2]); });
        var assets = [doc.body.dataset.icons, c.outline];
        if (c.ui) assets.push(c.ui);
        if (Array.isArray(c.assets)) c.assets.forEach(function (a) { assets.push(a); });
        doc.querySelectorAll('link[rel="stylesheet"], link[rel="preload"], script[src]').forEach(function (n) { assets.push(n.href || n.src); });
        ["inter-var.woff2", "jbmono-var.woff2", "jakarta.woff2", "icon.svg", "field-rank.svg"].forEach(function (f) { assets.push(base + "/static/" + f); });
        // The dashboard and catalog use the full set, even when just one course is saved.
        var topics = ["cloud", "security", "networking", "ai", "development", "business"];
        var drawings = ["workbench", "monitor", "achievement"].concat(topics, topics.map(function (key) { return "role-" + key; }));
        Object.values(idx).forEach(function (item) {
          if (item.art) assets.push(item.art);
        });
        drawings.forEach(function (key) { assets.push(base + "/static/field-" + key + ".svg"); });
        urls.push(base + "/data/c/" + pageLang + ".json");
        var done = 0, bad = 0;
        return Promise.all([caches.open("oca-pages"), caches.open("oca-assets")]).then(function (cs) {
          var next = function (i) {
            if (i >= urls.length) return null;
            if (offOut) offOut.textContent = fmt(tr(null, "static.offline_busy"), i + 1, urls.length);
            return cs[0].add(urls[i]).then(function () { done++; }, function () { bad++; }).then(function () { return next(i + 1); });
          };
          // Keep concurrent requests bounded even when the catalog grows.
          var queue = Array.from(new Set(assets));
          function cacheAsset() {
            if (!queue.length) return;
            return cs[1].add(queue.pop()).catch(function () { bad++; }).then(cacheAsset);
          }
          return Promise.all(Array.from({ length: 6 }, cacheAsset)).then(function () { return next(0); });
        }).then(function () {
          if (offOut) offOut.textContent = tr(null, bad ? "static.offline_fail" : "static.offline_done");
          offBtn.disabled = false;
        });
      }).catch(function () {
        if (offOut) offOut.textContent = tr(null, "static.offline_fail");
        offBtn.disabled = false;
      });
    });
  }

  // ---------- course page: progress, done marks, continue ----------
  var setIcon = function (holder, name) {
    if (!holder) return;
    holder.textContent = "";
    if (name) holder.appendChild(icon(name));
  };
  var card = doc.querySelector(".course-card[data-course]");
  if (card) {
    var cx = card.getAttribute("data-course"), cd = P.done[cx] || {};
    var rows = doc.querySelectorAll(".lrow[data-lesson]"), n = 0, nxt = null;
    rows.forEach(function (r) {
      var on = !!cd[r.getAttribute("data-lesson")];
      r.classList.toggle("done", on);
      setIcon(r.querySelector(".st"), on ? "check" : "play");
      if (on) n++; else if (!nxt) nxt = r;
    });
    var total = rows.length, pc = pct(n, total);
    var val = card.querySelector(".ring .val"), lab = card.querySelector(".ring-wrap span"), of = card.querySelector(".prog .muted");
    if (val) val.setAttribute("stroke-dasharray", pc + " 100");
    if (lab) lab.textContent = pc + "%";
    if (of) of.textContent = fmt(tr(null, "course.done_of"), n, total);
    var weekEl = card.querySelector("[data-week]");
    if (weekEl) {
      var goal = P.plans[cx] || defaultPlan();
      var schedule = dashboardSchedule(goal, courseActivity(P, cx, weekEl.dataset.labs.split(" ")), 0, new Date());
      renderWeek(weekEl, schedule, goal.days);
    }
    var np = card.querySelector("[data-next-p]"), na = card.querySelector("[data-next-a]");
    if (n && np && na) {
      np.textContent = "";
      if (nxt) {
        var lt = nxt.querySelector(".lt"), b = el("b", null, lt && lt.firstChild ? lt.firstChild.textContent : "");
        if (lt && lt.lang) { b.lang = lt.lang; b.dir = lt.dir; }
        np.appendChild(doc.createTextNode(tr(null, "course.continue_with")));
        np.appendChild(b);
        na.href = nxt.querySelector("a").href;
        var sp = na.querySelector("span");
        if (sp) sp.textContent = tr(null, "course.continue");
      } else {
        np.id = "done";
        np.appendChild(el("b", null, tr(null, "course.all_done")));
        np.appendChild(doc.createTextNode(tr(null, "course.all_done_p")));
        na.hidden = true;
      }
    }
  }

  // ---------- lesson page: mark done, undo ----------
  // Each lesson loads the same small, deferred outline as its neighbours.
  // Leave the course link in place if that file isn't available.
  function showOutline(rows, lessonID) {
    var fallback = doc.querySelector("[data-outline-fallback]");
    if (!fallback || !rows || !rows.length) return;
    var outline = fallback.parentNode, tree = doc.createDocumentFragment();
    var section, list, current;
    rows.forEach(function (row) {
      if (row.section) {
        section = el("div", "osec");
        section.appendChild(el("h3", "", row.section));
        tree.appendChild(section);
      }
      if (row.number) {
        var group = el("div", "omod"), title = el("p");
        title.append(el("span", "", row.number), row.module);
        list = el("ol");
        group.append(title, list);
        section.appendChild(group);
      }
      var item = el("li"), link = el("a"), label = el("span", "", row.title);
      item.dataset.lesson = row.id;
      link.href = fallback.getAttribute("href") + "lessons/" + encodeURIComponent(row.id) + "/";
      if (row.id === lessonID) {
        link.setAttribute("aria-current", "page");
        current = link;
      }
      tagLang(label, row.lang);
      if (row.check) {
        var check = el("em", "cp");
        check.title = T["lesson.kc_title"];
        check.appendChild(icon("check"));
        label.append(" ", check);
      }
      link.append(el("span", "st"), label, el("small", "", fmt(T["course.min"], row.min)));
      item.appendChild(link);
      list.appendChild(item);
    });
    if (!current) return;
    fallback.replaceWith(tree);
    if (outline.open && outline.scrollHeight > outline.clientHeight) {
      outline.scrollTop = current.offsetTop - outline.clientHeight / 3;
    }
  }

  function completionControls(box) {
    var next = !box.hasAttribute("data-last");
    function block(state) {
      var row = el("div");
      row.dataset.when = state;
      box.appendChild(row);
      return row;
    }
    block("todo").append(el("b", "", T["lesson.finish_h"]),
      el("p", "", T[next ? "lesson.finish_p" : "lesson.finish_last"]));
    var mark = el("button", "btn");
    mark.type = "button";
    mark.dataset.mark = "";
    mark.append(icon("check"), T[next ? "lesson.complete_next" : "lesson.complete"]);
    block("todo").appendChild(mark);
    var badge = el("span", "done-mark");
    badge.append(icon("check"), T["lesson.completed"]);
    block("done").append(badge, el("p", "", T["lesson.done_p"]));
    var actions = block("done");
    if (next) {
      var link = el("a", "btn");
      link.href = box.dataset.href;
      link.append(T["lesson.next"] + " ", icon("arrow"));
      actions.appendChild(link);
    }
    var undo = el("button", "undo", T["lesson.undo"]);
    undo.type = "button";
    undo.dataset.unmark = "";
    actions.appendChild(undo);
  }

  var comp = doc.querySelector("[data-complete]");
  if (comp) showOutline(window.ocaOutline, comp.dataset.lesson);
  if (comp && store) {
    completionControls(comp);
    var lx = comp.getAttribute("data-complete"), lid = comp.getAttribute("data-lesson");
    var paintLesson = function () {
      var d = P.done[lx] || {}, on = !!d[lid];
      comp.hidden = false;
      comp.querySelectorAll("[data-when]").forEach(function (w) { w.hidden = (w.getAttribute("data-when") === "done") !== on; });
      var tag = doc.querySelector("[data-done-tag]");
      if (tag) tag.hidden = !on;
      var items = doc.querySelectorAll(".outline li[data-lesson]"), k = 0;
      items.forEach(function (li) {
        var x = !!d[li.getAttribute("data-lesson")];
        li.classList.toggle("done", x);
        setIcon(li.querySelector(".st"), x ? "check" : "");
        if (x) k++;
      });
      var pb = doc.querySelector("[data-pb]");
      if (pb && items.length) {
        var s = pb.querySelector("span"), pr = pb.querySelector("progress");
        if (s) s.textContent = fmt(tr(null, "course.done_of"), k, items.length);
        if (pr) { pr.value = k; pr.textContent = pct(k, items.length) + "%"; }
      }
    };
    paintLesson();
    comp.querySelector("[data-mark]").addEventListener("click", function () {
      P = load();
      P.done[lx] = P.done[lx] || {};
      P.done[lx][lid] = Date.now();
      P.last = { e: lx, ts: Date.now() };
      if (!save()) { P = load(); window.alert(T["static.nostore_h"]); return; }
      location.href = comp.getAttribute("data-href");
    });
    comp.querySelector("[data-unmark]").addEventListener("click", function () {
      P = load();
      if (P.done[lx]) delete P.done[lx][lid];
      if (!save()) { P = load(); window.alert(T["static.nostore_h"]); }
      paintLesson();
    });
  }

  function showCover(parent, c, lazy) {
    if (!c.art) return;
    var img = el("img", "course-art");
    img.alt = "";
    if (lazy) img.loading = "lazy";
    img.src = c.art;
    parent.appendChild(img);
  }

  // ---------- landing page: pick up where you left off ----------
  var nextLesson = function (c, ex) {
    var d = P.done[ex] || {};
    for (var i = 0; i < c.l.length; i++) if (!d[c.l[i][0]]) return c.l[i];
    return null;
  };
  var resume = doc.querySelector("[data-resume]");
  if (resume && P.last && P.last.e) {
    getIndex().then(function (idx) {
      var c = idx[P.last.e], l = c && nextLesson(c, P.last.e);
      if (!l) return;
      resume.querySelector("a").href = l[2];
      resume.querySelector("[data-resume-exam]").textContent = c.n;
      resume.querySelector("[data-resume-lesson]").textContent = l[1];
      if (typeof c.scene === "string") resume.parentElement.classList.replace("scene-workbench", "scene-" + c.scene);
      showCover(resume.parentElement, c);
      resume.hidden = false;
    }).catch(function () { /* offline and not saved */ });
  }

  // ---------- landing page: progress bars on catalog cards ----------
  var cardProgs = doc.querySelectorAll("[data-cardprog]");
  if (cardProgs.length && store) {
    cardProgs.forEach(function (cp) {
      var doneMap = P.done[cp.getAttribute("data-cardprog")] || {};
      var dn = Object.keys(doneMap).length;
      var tot = parseInt(cp.getAttribute("data-total") || "0", 10);
      if (!dn || !tot) { return; }
      var pcc = pct(Math.min(dn, tot), tot);
      if (!pcc) { return; }
      var bar = cp.querySelector(".pbar i");
      if (bar) { bar.style.setProperty("--w", pcc + "%"); }
      var sm = cp.querySelector("small");
      if (sm) { sm.textContent = fmt(cp.getAttribute("data-t-pct") || "%d%%", pcc); }
      cp.hidden = false;
    });
  }

  // BEGIN dashboard calculations
  function validDashboardPlan(plan) {
    if (!plan || !Number.isInteger(plan.minutes) || plan.minutes < 1 || plan.minutes > 1440 ||
        !Number.isInteger(plan.days) || plan.days < 1 || plan.days > 7) return false;
    if (plan.date === "") return true;
    if (typeof plan.date !== "string" || !/^\d{4}-\d{2}-\d{2}$/.test(plan.date) || plan.date < "1900-01-01") return false;
    var date = new Date(plan.date + "T00:00:00Z");
    return Number.isFinite(date.getTime()) && date.toISOString().slice(0, 10) === plan.date;
  }

  // Convert local calendar dates to day numbers so DST never costs a study day.
  function dashboardSchedule(plan, activity, remaining, now) {
    function ordinal(date) { return Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()) / DAY; }
    var today = ordinal(now), monday = today - (now.getDay() + 6) % 7, week = Array(7).fill(false);
    activity.forEach(function (ts) {
      var date = ordinal(new Date(ts));
      if (date >= monday && date <= today) week[date - monday] = true;
    });
    var daysLeft = plan.date ? Date.parse(plan.date + "T00:00:00Z") / DAY - today : null;
    var pace = null;
    if (daysLeft !== null && daysLeft >= 0) {
      var planned = Math.max(1, Math.ceil(daysLeft * plan.days / 7));
      pace = Math.ceil(remaining / planned);
    }
    return { daysLeft: daysLeft, pace: pace, week: week, studied: week.filter(Boolean).length };
  }

  function courseActivity(progress, id, labIDs) {
    var times = Object.values(progress.done[id] || {});
    for (var i = 0; i < 6; i++) {
      var project = progress.labs["work." + id + "." + i];
      if (project) times.push(project);
    }
    (labIDs || []).forEach(function (key) { if (progress.labs[key]) times.push(progress.labs[key]); });
    progress.att.forEach(function (a) {
      if (a.e === id) times.push(a.fin || a.s);
    });
    return times;
  }

  function dashboardSummary(c, F, progress, state, now) {
    var id = F.exam.id, done = progress.done[id] || {}, labs = [], read = 0, remaining = 0;
    var next = null, pending = null, correct = 0, due = 0, weak = new Map(), completed = 0;
    c.l.forEach(function (lesson) {
      var info = F.study[lesson[0]];
      if (done[lesson[0]]) read++;
      else {
        remaining += info.min;
        if (!next) next = lesson;
      }
      (info.labs || []).forEach(function (lab) {
        labs.push(lab[0]);
        if (progress.labs[lab[0]]) completed++;
        else if (!pending) pending = { id: lab[0], title: lab[1], url: lesson[2] };
      });
    });
    F.questions.forEach(function (q) {
      var row = state[q.id];
      if (!row) return;
      if (row[2] === 2) correct++;
      else weak.set(q.o, (weak.get(q.o) || 0) + 1);
      if (reviewDue(row) <= now) due++;
    });
    var gap = null;
    weak.forEach(function (count, objective) {
      if (F.lessons[objective] && (!gap || count > weak.get(gap))) gap = objective;
    });
    var fractions = [read / c.l.length, correct / F.questions.length];
    if (labs.length) fractions.push(completed / labs.length);
    var preparation = Math.round(100 * fractions.reduce(function (a, b) { return a + b; }, 0) / fractions.length);
    if (preparation === 100 && fractions.some(function (value) { return value < 1; })) preparation = 99;
    var open = progress.att.filter(function (a) { return a.e === id && !a.fin && (!a.dl || a.dl > now); }).pop();
    if (open) {
      var available = new Set(F.questions.concat(F.saved || []).map(function (q) { return q.id; }));
      if (!open.ids.every(function (qid) { return available.has(qid); })) open = null;
    }
    return { read: read, remaining: remaining, next: next, lab: pending, completed: completed, labs: labs.length,
      correct: correct, due: due, gap: F.lessons[gap], preparation: preparation, open: open,
      activity: courseActivity(progress, id, labs) };
  }
  // END dashboard calculations

  function defaultPlan() { return { minutes: 30, days: 5, date: "" }; }

  function renderWeek(container, schedule, goal) {
    var now = new Date(), dow = (now.getDay() + 6) % 7;
    var text = fmt(T["course.week_goal"], schedule.studied, goal);
    container.hidden = false;
    container.className = "weekdots";
    container.setAttribute("role", "img");
    container.setAttribute("aria-label", T["dash.week"] + " · " + text);
    container.appendChild(el("span", "wd-label", T["course.week_label"]));
    schedule.week.forEach(function (on, i) {
      var date = new Date(now.getFullYear(), now.getMonth(), now.getDate() - dow + i);
      container.appendChild(el("span", on ? "done" : i === dow ? "today" : "",
        date.toLocaleDateString(html.lang, { weekday: "narrow" })));
    });
    container.appendChild(el("p", "weekgoal", text));
  }

  // Course navigation stays derived from the localized index. No extra banks
  // are downloaded to build cards, the featured course or the tool libraries.
  function dashboardProgress(read, total) {
    var wrap = el("div", "study-progress"), meter = el("progress");
    meter.max = total;
    meter.value = read;
    meter.setAttribute("aria-label", fmt(T["course.done_of"], read, total));
    wrap.append(meter, el("b", null, pct(read, total) + "%"));
    return wrap;
  }

  function dashboardCard(id, c, mode) {
    var li = el("li"), body = el("div", "mc-body"), tool = mode === "tests" || mode === "labs";
    var cover = el("div", "study-cover scene-" + (typeof c.scene === "string" ? c.scene : "workbench"));
    if (c.code && c.code !== c.n) cover.appendChild(el("bdi", null, c.code));
    showCover(cover, c, true);
    var target = mode === "tests" ? c.h + "#practice" : mode === "labs" ? "?course=" + encodeURIComponent(id) + "#labs" : c.h;
    var heading = el(tool ? "h2" : "h3");
    heading.appendChild(linkTo(c.n, target, "study-card-link"));
    body.append(el("p", "vendor", c.v + (c.lv ? " · " + c.lv : "")), heading);
    if (mode === "course") {
      var d = P.done[id] || {}, read = c.l.filter(function (l) { return d[l[0]]; }).length;
      var actions = el("div", "study-card-actions"), next = nextLesson(c, id);
      if (next) {
        var upcoming = el("p", "study-card-next", T["dash.read"] + " · ");
        upcoming.appendChild(el("bdi", null, next[1]));
        body.appendChild(upcoming);
      }
      var progress = dashboardProgress(read, c.l.length);
      progress.prepend(el("span", null, fmt(T["course.done_of"], read, c.l.length)));
      body.appendChild(progress);
      if (next) {
        var go = linkTo(T["course.continue"], next[2]);
        go.prepend(icon("play"));
        go.title = next[1];
        actions.appendChild(go);
      } else {
        actions.appendChild(el("span", "muted small", T["course.all_done"]));
      }
      actions.appendChild(linkTo(T["dash.title"], "?course=" + encodeURIComponent(id), "textlink dash-open"));
      body.appendChild(actions);
    } else {
      var labels = mode === "tests" ? [fmt(MT["home.questions"], c.coverage.questions)]
        : mode === "labs" ? [T["quality.lab"] + " " + (c.labs || []).length, T["work.title"] + " " + c.coverage.projects]
        : [fmt(MT["home.lessons"], c.l.length), fmt(T["course.total_min"], c.minutes)];
      body.appendChild(el("p", "study-card-meta", labels.join(" · ")));
    }
    li.append(cover, body);
    return li;
  }

  function dashboardLibrary(host, idx, ids, mode, selected, t) {
    host.replaceChildren();
    host.id = mode;
    var title = el("h1", null, t("summit." + mode));
    title.prepend(icon(mode === "labs" ? "terminal" : "target"));
    host.appendChild(title);
    if (mode === "labs" && selected) {
      var course = idx[selected], back = linkTo(t("dash.choose"), "./#labs");
      back.prepend(icon("back"));
      var courseTitle = el("h2", null, course.n);
      if (course.code && course.code !== course.n) courseTitle.prepend(el("bdi", null, course.code), " · ");
      host.append(back, courseTitle);
      return;
    }
    var controls = el("div", "dash-row"), search = el("label", "study-search");
    var box = el("input", "adapt-select"), count = el("span"), items = el("ul", "mycourses");
    box.type = "search";
    box.placeholder = t("search.title");
    box.setAttribute("aria-label", t("search.title"));
    count.setAttribute("role", "status");
    search.append(icon("search"), box);
    controls.append(search, count);
    host.append(controls, items);
    var cards = new Map();
    function filter() {
      var term = box.value.trim().toLowerCase().replace(/[- ]/g, "");
      var matches = ids.filter(function (id) {
        var c = idx[id];
        if (!c.q || mode === "labs" && !c.coverage.projects && !(c.labs || []).length) return false;
        return [id, c.code, c.n, c.v].join(" ").toLowerCase().replace(/[- ]/g, "").includes(term);
      });
      items.replaceChildren(...matches.map(function (id) {
        if (!cards.has(id)) cards.set(id, dashboardCard(id, idx[id], mode));
        return cards.get(id);
      }));
      var result = matches.length === 1 && MT["search.results_one"] || t("search.results");
      count.textContent = matches.length ? fmt(term ? result : t("home.showing"), matches.length) : fmt(t("search.none"), box.value);
    }
    box.addEventListener("input", filter);
    filter();
  }

  function mountDashboard(my, idx, order) {
    var host = my.querySelector("[data-dashboard]"), t = function (key) { return tr(MT, key); };
    var top = host.querySelector(".dash-heading"), content = host.querySelector("[data-today]");
    var details = host.querySelector("[data-study-details]"), library = my.querySelector("[data-library]");
    var ids = Object.keys(idx).sort(function (a, b) { return idx[a].n.localeCompare(idx[b].n, html.lang); });
    if (order.length) {
      var nickname = store && store.getItem("oca:nickname");
      var heading = top.querySelector("h1");
      heading.replaceChildren(t("summit.welcome"));
      if (nickname) heading.append(pageLang === "en" ? ", " : " ", el("bdi", null, nickname.slice(0, 40)));
    }
    function renderCourses() {
      var list = my.querySelector("[data-my-list]");
      var cards = order.length ? order : ["az-900", "clf-c02", "secplus-v8"].filter(function (id) { return idx[id]; });
      if (order.length) host.querySelector("#courses").hidden = false;
      host.querySelector("#courses h2").textContent = t(order.length ? "dash.all" : "home.catalog");
      list.replaceChildren(...cards.map(function (id) { return dashboardCard(id, idx[id], order.length ? "course" : "start"); }));
      my.querySelector("[data-my-empty]").hidden = order.length > 0;
    }
    renderCourses();
    mountRoadmaps(my.querySelector("[data-my-road]"), true);

    var selection = new URLSearchParams(location.search).get("course");
    if (!ids.includes(selection)) selection = order[0] || "";
    function choose(id, direction) {
      selection = id;
      var hadHash = !!location.hash;
      history.replaceState(null, "", location.pathname + (id ? "?course=" + encodeURIComponent(id) : ""));
      show(direction);
      if (hadHash) window.dispatchEvent(new Event("hashchange"));
    }
    var revision = 0, currentView;
    function show(direction) {
      var requested = new URLSearchParams(location.search).get("course");
      var chosen = ids.includes(requested) ? requested : "";
      var id = chosen || selection, c = idx[id];
      var section = location.hash.slice(1);
      var tool = section === "labs" || section === "tests";
      if (section === "labs" && chosen && !c.coverage.projects && !(c.labs || []).length) chosen = "";
      doc.querySelectorAll(".langlist a[lang][href*='/my/']").forEach(function (a) {
        var query = tool ? chosen : id;
        a.href = a.href.split(/[?#]/)[0] + (query ? "?course=" + encodeURIComponent(query) : "") + location.hash;
      });
      // Hide duplicate starter cards until the learner selects My courses.
      host.querySelector("#courses").hidden = !!id && !order.length && section !== "courses";
      // In-page links leave any unfinished edits in the schedule intact.
      var view = tool ? section + ":" + chosen : "dashboard:" + id;
      if (view === currentView) {
        if (section === "courses") host.querySelector("#courses").scrollIntoView();
        return;
      }
      currentView = view;
      var current = ++revision;
      host.hidden = tool;
      library.hidden = !tool;
      if (tool) {
        window.scrollTo(0, 0);
        dashboardLibrary(library, idx, order.concat(ids.filter(function (k) { return !order.includes(k); })), section, chosen, t);
        if (section !== "labs" || !chosen) return;
      } else {
        library.replaceChildren();
        library.removeAttribute("id");
      }
      details.replaceChildren();
      function scrollToSection() {
        var hash = location.hash.slice(1);
        if (hash === "courses" || hash === "activity" || hash === "study-plan") {
          var anchor = doc.getElementById(hash);
          if (anchor) anchor.scrollIntoView();
        }
      }
      if (!id) {
        content.replaceChildren(my.querySelector("[data-start-hero]").content.cloneNode(true));
        if (!order.length) {
          var empty = dashboardActivity([], dashboardSchedule(defaultPlan(), [], 0, new Date()), 0, t);
          empty.classList.add("study-empty");
          details.appendChild(empty);
        }
        scrollToSection();
        return;
      }
      var target = tool ? el("div", "dash-body") : content;
      if (tool) library.appendChild(target);
      target.replaceChildren(el("p", "muted", t("static.loading")));
      resource(c.q).then(function (F) {
        if (revision !== current) return;
        if (F.exam.id !== id || !F.study) throw new Error("metadata");
        if (tool) {
          target.replaceChildren();
          dashboardExercises(target, F, c, P, t, true);
          return;
        }
        drawDashboard(content, details, c, F, t, order, choose, renderCourses);
        if (direction) {
          var control = content.querySelector(".study-slides button:" + (direction < 0 ? "first" : "last") + "-child");
          if (control) control.focus({ preventScroll: true });
        }
        scrollToSection();
      }).catch(function () {
        if (revision === current) target.replaceChildren(el("p", "notice", t("dash.unavailable")));
      });
    }
    window.addEventListener("hashchange", function () { show(); });
    show();
  }

  function dashboardHero(c, id, summary, t, order, choose) {
    var hero = el("section", "study-hero scene-" + (typeof c.scene === "string" ? c.scene : "workbench")), body = el("div", "study-summary");
    var label = el("p", "study-kicker", t(summary.read ? "home.final_continue" : "summit.start"));
    label.prepend(icon("open-book"));
    var header = el("h2", "dash-course");
    header.appendChild(linkTo(c.n, c.h, "study-course-link"));
    if (c.code && c.code !== c.n) header.append(" ", el("bdi", null, c.code));
    var next = summary.next;
    var title = el("p", "study-next");
    if (next) title.append(fmt(t("lesson.pos"), c.l.indexOf(next) + 1, c.l.length) + " · ", el("bdi", null, next[1]));
    else title.textContent = t("course.all_done");
    var actions = el("div", "study-actions");
    var go = linkTo(t(next ? summary.read ? "course.continue" : "course.start" : "adapt.title"), next ? next[2] : c.h + "practice/?mode=review", "btn");
    if (summary.open) {
      label.lastChild.textContent = t("dash.resume");
      title.textContent = t(summary.open.focus ? "adapt." + summary.open.focus : summary.open.m === "learn" ? "sim.mode_learn" : "sim.mode_exam");
      go = linkTo(t("dash.resume"), c.h + "practice/?a=" + encodeURIComponent(summary.open.id), "btn");
    } else if (summary.due) {
      label.lastChild.textContent = t("adapt.due");
      title.textContent = t("dash.review") + " · " + summary.due;
      go = linkTo(t("dash.review"), c.h + "practice/?mode=review&due=" + Math.min(summary.due, 10) + "#session", "btn");
    }
    go.prepend(icon("play"));
    actions.append(go, linkTo(t("course.content"), c.h));
    var progress = dashboardProgress(summary.read, c.l.length);
    body.append(label, header, title, el("p", "study-completion", fmt(t("course.done_of"), summary.read, c.l.length)), progress, actions);
    hero.appendChild(body);
    showCover(hero, c);
    if (order.length > 1 && order.includes(id)) {
      var controls = el("div", "study-slides"), pos = order.indexOf(id);
      function move(direction, glyph, key) {
        var btn = el("button");
        btn.type = "button";
        btn.appendChild(icon(glyph));
        btn.setAttribute("aria-label", t(key));
        btn.addEventListener("click", function () { choose(order[(pos + order.length + direction) % order.length], direction); });
        return btn;
      }
      var counter = el("bdi", null, (pos + 1) + " / " + order.length);
      if (order.length <= 5) {
        counter.className = "study-dots";
        counter.setAttribute("role", "img");
        counter.setAttribute("aria-label", counter.textContent);
        counter.replaceChildren();
        order.forEach(function (item) { counter.appendChild(el("i", item === id ? "is-current" : "")); });
      }
      controls.append(move(-1, "back", "quiz.prev"), counter, move(1, "arrow", "quiz.next"));
      hero.appendChild(controls);
    }
    return hero;
  }

  // Count recorded study events, never infer minutes spent from lesson estimates.
  function dashboardActivity(activity, schedule, goal, t) {
    var host = el("section", "adapt-panel dash-activity"), now = new Date();
    host.id = "activity";
    var heading = el("div", "dash-row"), edit = linkTo(t("dash.plan"), "#study-plan");
    heading.appendChild(el("h3", null, t("summit.activity")));
    if (goal) heading.appendChild(edit);
    var stat = el("p", "study-days", goal ? fmt(t("course.week_goal"), schedule.studied, goal) : t("dash.start"));
    var days = el("ol", "study-week"), dow = (now.getDay() + 6) % 7;
    var counts = Array(7).fill(0);
    activity.forEach(function (ts) {
      var date = new Date(ts);
      var dayIndex = dow + (Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()) - Date.UTC(now.getFullYear(), now.getMonth(), now.getDate())) / DAY;
      if (dayIndex >= 0 && dayIndex <= dow) counts[dayIndex]++;
    });
    var max = Math.max.apply(null, counts.concat(1));
    counts.forEach(function (n, i) {
      var date = new Date(now.getFullYear(), now.getMonth(), now.getDate() - dow + i);
      var day = el("li", i === dow ? "is-current" : "");
      var meter = el("progress");
      meter.max = max;
      meter.value = n;
      meter.setAttribute("aria-hidden", "true");
      var bar = el("div", "study-column");
      bar.appendChild(meter);
      var short = el("span", null, date.toLocaleDateString(html.lang, { weekday: "short" }));
      short.title = date.toLocaleDateString(html.lang, { weekday: "long", day: "numeric", month: "short" });
      day.append(el("b", null, i > dow ? "" : n.toLocaleString(html.lang)), bar, short);
      days.appendChild(day);
    });
    host.append(heading, stat, days);
    return host;
  }

  function drawDashboard(host, details, c, F, t, order, choose, renderCourses) {
    var id = F.exam.id, state = reviewState(F, P), plan = P.plans[id] || defaultPlan();
    var summary = dashboardSummary(c, F, P, state, Date.now());
    var header = dashboardHero(c, id, summary, t, order, choose);
    var overview = el("div", "dash-overview"), prep = el("section", "adapt-panel dash-prep");
    var title = el("h3", null, t("dash.prep"));
    title.appendChild(el("strong", null, summary.preparation + "%"));
    prep.appendChild(title);
    function metric(key, value, total) {
      var label = el("label", "dash-metric", t(key));
      label.appendChild(el("b", null, value + "/" + total));
      var bar = el("progress");
      bar.max = total;
      bar.value = value;
      label.appendChild(bar);
      prep.appendChild(label);
    }
    metric("dash.lessons", summary.read, c.l.length);
    if (summary.labs) metric("dash.labs", summary.completed, summary.labs);
    metric("dash.confident", summary.correct, F.questions.length);
    prep.appendChild(el("p", "adapt-note", t("dash.formula")));
    var today = el("section", "adapt-panel dash-today");
    var activity = el("div", "study-activity-slot");
    overview.append(today, activity);
    var planner = el("section", "adapt-panel dash-plan"), form = el("form", "dash-fields");
    planner.appendChild(el("h3", null, t("dash.plan")));
    function input(key, type, value, min, max) {
      var label = el("label", "adapt-field", t("dash." + key)), control = el("input", "adapt-select");
      control.type = type;
      control.name = key;
      control.value = value;
      control.min = min;
      control.max = max;
      control.required = type !== "date";
      label.appendChild(control);
      form.appendChild(label);
      return control;
    }
    var date = input("date", "date", plan.date, "1900-01-01", "9999-12-31");
    var minutes = input("minutes", "number", plan.minutes, 1, 1440);
    var days = input("days", "number", plan.days, 1, 7);
    var output = el("div", "dash-pace"), status = el("div", "adapt-note");
    status.setAttribute("role", "status");
    form.appendChild(el("button", "btn", t("dash.save")));
    planner.append(form, status, output);
    planner.id = "study-plan";
    host.replaceChildren(header, overview);
    var caption = el("h2", "study-detail-title");
    caption.appendChild(linkTo(c.n, c.h));
    if (c.code && c.code !== c.n) caption.append(" ", el("bdi", null, c.code));
    var planning = el("div", "study-planning");
    planning.append(prep, planner);
    details.append(caption, planning);
    function refresh() {
      var s = dashboardSchedule(plan, summary.activity, summary.remaining, new Date());
      var week = el("div");
      renderWeek(week, s, plan.days);
      activity.replaceChildren(dashboardActivity(summary.activity, s, plan.days, t));
      output.replaceChildren(week);
      function info(key, value) {
        var line = el("p", null, t("dash." + key) + " · ");
        line.appendChild(el("strong", null, value));
        output.appendChild(line);
      }
      info("remaining", fmt(t("course.min"), summary.remaining));
      if (s.daysLeft !== null) {
        if (s.daysLeft < 0) output.appendChild(el("p", "notice warn", t("dash.past")));
        else {
          info("left", s.daysLeft);
          info("pace", s.pace);
          if (s.pace > plan.minutes) output.appendChild(el("p", "notice warn", t("dash.short")));
        }
      }
      var heading = el("div", "dash-row"), time = el("span", null, fmt(t("course.min"), plan.minutes));
      time.title = t("dash.budget");
      time.prepend(icon("clock"));
      heading.append(el("h3", null, t("dash.today")), time);
      today.replaceChildren(heading);
      var budget = plan.minutes, practice = c.h + "practice/";
      function task(key, title, href, note) {
        var link = el("a", "dash-task");
        var type = { "dash.read": "open-book", "dash.gap": "open-book", "dash.lab": "terminal",
          "dash.resume": "play", "dash.review": "clock", "adapt.title": "target" }[key];
        var glyph = el("span", "study-tile study-" + type), label = el("span", "study-task-label");
        glyph.appendChild(icon(type));
        link.href = href;
        label.appendChild(el("strong", null, title || t(key)));
        var meta = el("span");
        if (title) meta.append(t(key));
        if (c.code && c.code !== c.n) meta.append(title ? " · " : "", el("bdi", null, c.code));
        if (note) meta.append(meta.childNodes.length ? " · " : "", note);
        if (meta.childNodes.length) label.appendChild(meta);
        link.append(glyph, label, icon("arrow"));
        today.appendChild(link);
      }
      if (summary.open) {
        task("dash.resume", "", practice + "?a=" + encodeURIComponent(summary.open.id), new Date(summary.open.s).toLocaleDateString(html.lang));
      } else if (summary.due && budget >= 2) {
        var n = Math.min(summary.due, Math.max(1, Math.floor(budget / (summary.next ? 4 : 2))));
        task("dash.review", "", practice + "?mode=review&due=" + n + "#session", n + " · " + t("dash.review_p"));
        budget -= n * 2;
      }
      if (summary.next && budget > 0) {
        var duration = F.study[summary.next[0]].min;
        task("dash.read", summary.next[1], summary.next[2], fmt(t("course.min"), Math.min(budget, duration)));
        if (duration > budget) today.appendChild(el("p", "adapt-note", t("dash.split")));
        budget -= duration;
      }
      if (summary.gap && (!summary.next || summary.gap[1] !== summary.next[2]) && budget > 0) {
        task("dash.gap", summary.gap[0], summary.gap[1]);
      } else if (summary.lab && budget > 0) {
        task("dash.lab", summary.lab.title, summary.lab.url + "#lab-" + encodeURIComponent(summary.lab.id));
      }
      if (!summary.open && !summary.due) task("adapt.title", "", practice + "?mode=review");
    }
    form.addEventListener("input", function () { status.textContent = ""; });
    form.addEventListener("submit", function (event) {
      event.preventDefault();
      var update = { date: date.value, minutes: Number(minutes.value), days: Number(days.value), updated: Date.now() };
      if (!validDashboardPlan(update)) return;
      // Another tab may have completed a lesson since this schedule opened.
      if (store) P = load();
      var previous = P.plans[id];
      P.plans[id] = update;
      if (!save()) {
        if (previous) P.plans[id] = previous;
        else delete P.plans[id];
        status.textContent = t("dash.failed");
        return;
      }
      plan = update;
      if (!order.includes(id)) {
        order.unshift(id);
        renderCourses();
        header.replaceWith(dashboardHero(c, id, summary, t, order, choose));
      }
      status.textContent = t("dash.saved");
      refresh();
    });
    refresh();
    dashboardDetails(details, F, c, P, state, t);
    dashboardExercises(details, F, c, P, t, false);
    if (F.quality) details.appendChild(linkTo(T["quality.title"], c.h + "#coverage"));
  }

  function dashboardDetails(host, F, c, progress, state, t) {
    var history = el("section", "adapt-panel dash-section");
    history.appendChild(el("h3", null, t("dash.trend")));
    var done = progress.att.filter(function (a) { return a.e === F.exam.id && a.fin; })
      .sort(function (a, b) { return a.fin - b.fin; }).slice(-10);
    history.appendChild(el("p", "adapt-note", t(done.length ? "dash.trend_p" : "dash.none")));
    var chart = el("ol", "dash-chart");
    done.forEach(function (a) {
      var score = pct(a.c || 0, a.n ?? a.ids.length);
      var item = el("li", "dash-chart-item"), link = el("a", "dash-chart-link");
      link.href = c.h + "practice/?a=" + encodeURIComponent(a.id);
      var mode = a.focus ? "adapt." + a.focus : a.m === "learn" ? "sim.mode_learn" : "sim.mode_exam";
      link.appendChild(el("span", "dash-chart-date", new Date(a.fin).toLocaleDateString(html.lang)));
      link.appendChild(el("span", "dash-chart-mode", t(mode)));
      var bar = el("progress", "dash-chart-meter");
      bar.max = 100;
      bar.value = score;
      bar.setAttribute("aria-label", t(mode));
      link.append(bar, el("strong", "dash-chart-score", score + "%"), el("span", "dash-chart-count", (a.c || 0) + "/" + (a.n ?? a.ids.length)));
      item.appendChild(link);
      chart.appendChild(item);
    });
    history.appendChild(chart);
    host.appendChild(history);

    var now = Date.now(), topics = el("section", "adapt-panel dash-section");
    topics.append(el("h3", null, t("dash.topics")), el("p", "adapt-note", t("dash.topic_p")));
    function results(questions) {
      var seen = 0, missed = 0, unsure = 0, due = 0;
      questions.forEach(function (q) {
        var row = state[q.id];
        if (!row) return;
        seen++;
        if (row[2] === 0) missed++;
        if (row[2] === 1) unsure++;
        if (reviewDue(row) <= now) due++;
      });
      var line = el("span", "dash-counts");
      line.appendChild(el("span", null, t("adapt.seen") + " " + seen + "/" + questions.length));
      if (seen) {
        line.appendChild(el("span", null, t("adapt.retained") + " " + (seen - missed) + "/" + seen));
        if (missed) line.appendChild(el("b", null, t("dash.missed") + " " + missed));
        if (unsure) line.appendChild(el("b", null, t("dash.unsure") + " " + unsure));
        if (due) line.appendChild(el("b", null, t("adapt.due") + " " + due));
      }
      return line;
    }
    F.exam.domains.forEach(function (domain) {
      var questions = F.questions.filter(function (q) { return q.d === domain.id; });
      var section = el("details", "dash-group"), heading = el("summary", null, domain.name);
      heading.appendChild(questions.length ? results(questions) : el("span", "dash-counts", t("dash.no_data")));
      section.appendChild(heading);
      var groups = new Map();
      questions.forEach(function (q) {
        if (!groups.has(q.o)) groups.set(q.o, []);
        groups.get(q.o).push(q);
      });
      groups.forEach(function (rows, oid) {
        var topic = el("div", "dash-topic"), links = el("div", "dash-lesson-links");
        topic.append(el("bdi", null, oid), results(rows));
        c.l.forEach(function (lesson) {
          if (!(F.study[lesson[0]].objectives || []).includes(oid)) return;
          var link = el("a", "adapt-link", lesson[1]);
          link.href = lesson[2];
          links.appendChild(link);
        });
        topic.appendChild(links);
        section.appendChild(topic);
      });
      topics.appendChild(section);
    });
    host.appendChild(topics);
  }

  function dashboardExercises(host, F, c, progress, t, expanded) {
    var id = F.exam.id;
    var list = el("ul", "dash-labs");
    c.l.forEach(function (lesson) {
      (F.study[lesson[0]].labs || []).forEach(function (lab) {
        var item = el("li", "dash-lab-row"), link = el("a", "adapt-link", lab[1]);
        link.href = lesson[2] + "#lab-" + encodeURIComponent(lab[0]);
        var complete = progress.labs[lab[0]];
        item.append(link, el("span", complete ? "tag brand" : "tag", t(complete ? "dash.done" : "dash.todo")));
        list.appendChild(item);
      });
    });
    if (list.childElementCount) {
      var labs = el("details", "adapt-panel dash-group dash-lab-panel");
      labs.append(el("summary", null, t("dash.activities") + " · " + list.childElementCount), list);
      labs.open = expanded;
      host.appendChild(labs);
    }
    if (F.projects && F.projects.length) {
      var panel = el("details", "extra-box"), body = el("div");
      var finished = F.projects.filter(function (_, i) { return progress.labs[projectKey(id, i)]; }).length;
      panel.append(el("summary", null, T["work.title"] + " · " + finished + "/" + F.projects.length), body);
      projectList(body, F, c, false);
      panel.open = expanded;
      host.appendChild(panel);
    }
  }

  // Course evidence and projects reuse the bank saved by the offline button.
  function resource(url) {
    return fetch(url).then(function (response) {
      if (!response.ok) throw new Error("Course data unavailable");
      return response.json();
    });
  }

  function linkTo(text, url, cls) {
    var link = el("a", cls || "textlink", text);
    link.href = url;
    return link;
  }

  function publicQuality(host, F) {
    var data = F.quality, info = el("dl", "coverage-info");
    function fact(label, value) {
      info.append(el("dt", null, T[label]), el("dd", null, value));
    }
    var checked = Date.parse(data.checked);
    fact("quality.checked", Number.isFinite(checked) ? data.checked + " · " +
      T[Date.now() - checked > 90 * DAY ? "quality.stale" : "quality.fresh"] : T["quality.unknown"]);
    if (data.version) fact("quality.version", data.version);
    if (data.retirement && !/^(not stated|none|to confirm)$/i.test(data.retirement)) fact("quality.retire", data.retirement);
    fact("quality.review", data.reviewed + "/" + (data.lessons + data.questions));
    fact("quality.last", data.lastReview || T["quality.unknown"]);
    fact("quality.languages", data.languages.join(" · "));
    var labCount = Object.values(F.study).reduce(function (n, lesson) { return n + (lesson.labs || []).length; }, 0);
    if (F.questions[0].lang !== "en") {
      var parity = data.parity;
      fact("quality.match", T["quality.lesson"] + " " + parity.lessons + "/" + data.lessons +
        " · " + T["quality.question"] + " " + parity.questions + "/" + data.questions +
        (labCount ? " · " + T["quality.lab"] + " " + parity.labs + "/" + labCount : ""));
    }
    host.append(info, el("p", "muted small", T["quality.reviewNote"]));
    var sources = el("details", "source-list");
    sources.appendChild(el("summary", null, T["quality.official"]));
    data.sources.forEach(function (url) {
      if (/^https:\/\//.test(url)) sources.appendChild(linkTo(url, url));
    });
    host.append(sources, el("h3", null, T["quality.coverage"]), el("p", "muted small", T["quality.note"] + " " + T["quality.name"]));
    var filter = el("label", "coverage-filter"), box = el("input");
    box.type = "checkbox";
    filter.append(box, doc.createTextNode(T["quality.gap"]));
    var wrap = el("div", "coverage-wrap"), table = el("table", "coverage-table"), header = table.createTHead().insertRow();
    var columns = ["adapt.objective", "quality.lesson", "quality.question", "quality.lab"];
    if (F.projects && F.projects.length) columns.push("work.title");
    columns.forEach(function (key) {
      var th = el("th", null, T[key]);
      th.scope = "col";
      header.appendChild(th);
    });
    var body = table.createTBody(), projects = F.projects || [];
    data.objectives.forEach(function (o) {
      var row = body.insertRow(), name = el("th");
      name.scope = "row";
      name.appendChild(el("bdi", null, o.id + " "));
      var lesson = F.lessons[o.id];
      name.appendChild(tagLang(lesson ? linkTo(o.name, lesson[1]) : el("span", null, o.name), "en"));
      row.appendChild(name);
      var counts = [o.lessons, o.questions, o.labs];
      if (projects.length) counts.push(o.projects);
      counts.forEach(function (n) {
        var cell = row.insertCell();
        cell.textContent = n;
        if (!n) cell.className = "coverage-zero";
      });
    });
    var none = el("p", "muted", T["quality.empty"]);
    none.hidden = true;
    box.addEventListener("change", function () {
      var visible = 0;
      Array.from(body.rows).forEach(function (row) {
        row.hidden = box.checked && !row.querySelector(".coverage-zero");
        if (!row.hidden) visible++;
      });
      none.hidden = visible > 0;
    });
    wrap.tabIndex = 0;
    wrap.appendChild(table);
    host.append(filter, wrap, none, linkTo(T["nav.exams"] + " · " + T["quality.title"], base + "/" + pageLang + "/paths/#catalog-coverage"));
  }

  function projectKey(exam, index) { return "work." + exam + "." + index; }
  function projectKind(i) { return T[i < 3 ? "work.incident" : i < 5 ? "work.challenge" : "work.capstone"]; }

  function projectList(host, F, course, active) {
    var list = el("ol", "project-list"), finished = 0, exam = F.exam.id;
    F.projects.forEach(function (project, i) {
      var item = el("li"), done = P.labs[projectKey(exam, i)];
      if (done) finished++;
      var label = el("span", "project-type", projectKind(i) + " · " + (i + 1));
      var button = el("button", "project-open");
      button.type = "button";
      button.append(label, tagLang(el("strong", null, project.title), F.questions[0].lang));
      if (done) button.appendChild(el("span", "tag ok", T["dash.done"]));
      else button.appendChild(icon("arrow"));
      button.addEventListener("click", function () {
        if (active) openProject(host, F, course, i);
        else location.href = course.h + "?project=" + (i + 1) + "#projects";
      });
      item.appendChild(button);
      list.appendChild(item);
    });
    host.replaceChildren(el("p", "muted", T["work.intro"]), el("b", null, T["work.progress"] + " · " + finished + "/" + F.projects.length), list);
  }

  function openProject(host, F, course, index) {
    var project = F.projects[index], key = projectKey(F.exam.id, index), guided = false;
    var lang = F.questions[0].lang;
    var back = el("button", "btn ghost small", T["work.go"]);
    back.type = "button";
    back.addEventListener("click", function () {
      history.replaceState(null, "", location.pathname + "#projects");
      projectList(host, F, course, true);
      host.querySelectorAll(".project-open")[index].focus();
    });
    history.replaceState(null, "", location.pathname + "?project=" + (index + 1) + "#projects");
    var heading = tagLang(el("h3", null, project.title), lang);
    heading.tabIndex = -1;
    var form = el("form", "project-form"), outcome = el("p", "notice");
    outcome.setAttribute("role", "status");
    outcome.hidden = true;
    var fields = project.rows.map(function (row) {
      var evidence = F.questions.find(function (q) { return q.id === row[0]; });
      var field = el("fieldset", "project-field");
      field.appendChild(tagLang(el("legend", null, row[1]), lang));
      var before = el("p", "small", T["work.initial"] + " · ");
      before.appendChild(tagLang(el("bdi", null, row[2]), lang));
      var choices = el("div", "project-choices");
      choices.appendChild(el("strong", null, T["work.setting"]));
      shuffle([2, 3, 4]).forEach(function (slot) {
        var option = el("label"), input = el("input");
        input.type = "radio";
        input.name = row[0];
        input.value = slot;
        input.checked = slot === 2;
        option.append(input, tagLang(el("span", null, row[slot]), lang));
        choices.appendChild(option);
      });
      var result = el("p", "project-result"), help = el("div", "project-help"), hint = el("button", "btn ghost small", T["work.hint"]);
      hint.type = "button";
      var stage = 0;
      hint.addEventListener("click", function () {
        if (stage === 0) {
          help.appendChild(tagLang(el("p", null, row[5]), lang));
          hint.textContent = T["work.more"];
        } else if (stage === 1) {
          var lesson = F.lessons[evidence.o];
          if (lesson) help.appendChild(linkTo(T["adapt.lesson"] + " · " + lesson[0], lesson[1]));
          hint.textContent = T["work.solution"];
        } else {
          guided = true;
          help.appendChild(tagLang(el("p", null, row[3] + " · " + row[6]), lang));
          hint.hidden = true;
          outcome.hidden = false;
          outcome.textContent = T["work.coached"];
        }
        stage++;
      });
      var refs = el("details", "source-list");
      refs.appendChild(el("summary", null, T["work.evidence"] + " · " + evidence.oids.join(", ")));
      evidence.src.forEach(function (s) {
        if (/^https:\/\//.test(s[1])) {
          var a = linkTo(s[0] || s[1], s[1]);
          a.target = "_blank";
          a.rel = "noopener noreferrer";
          refs.appendChild(a);
        }
      });
      choices.addEventListener("change", function () {
        result.textContent = "";
        outcome.hidden = true;
        next.hidden = true;
        field.classList.remove("verified");
      });
      field.append(before, choices, result, hint, help, refs);
      form.appendChild(field);
      return function () {
        var ok = choices.querySelector("input:checked").value === "3";
        field.classList.toggle("verified", ok);
        result.replaceChildren(el("strong", null, T[ok ? "work.fixed" : "work.retry"]));
        if (ok) result.appendChild(tagLang(el("span", null, " · " + row[6]), lang));
        return ok;
      };
    });
    var check = el("button", "btn", T["work.check"]), reset = el("button", "btn ghost", T["work.reset"]);
    reset.type = "button";
    reset.addEventListener("click", function () { openProject(host, F, course, index); });
    var next = el("button", "btn", T["work.next"]);
    next.type = "button";
    next.hidden = true;
    next.addEventListener("click", function () { openProject(host, F, course, index + 1); });
    form.append(check, reset, outcome, next);
    form.addEventListener("submit", function (event) {
      event.preventDefault();
      var passed = fields.map(function (test) { return test(); }).filter(Boolean).length;
      outcome.hidden = false;
      var ok = passed === fields.length;
      outcome.textContent = passed + "/" + fields.length + " · " + T[!ok ? "work.try" : guided ? "work.coached" : "work.success"];
      if (!ok) outcome.appendChild(el("br"));
      form.querySelectorAll(".project-field:not(.verified)").forEach(function (field) {
        var retry = el("button", "btn ghost small");
        retry.type = "button";
        retry.appendChild(tagLang(el("span", null, field.querySelector("legend").textContent), lang));
        retry.addEventListener("click", function () {
          field.querySelector("input:checked").focus({ preventScroll: true });
          field.scrollIntoView({ block: "center" });
        });
        outcome.append(" ", retry);
      });
      outcome.scrollIntoView({ block: "nearest" });
      next.hidden = !ok || index + 1 === F.projects.length;
      if (ok && !guided) {
        if (store) P = load();
        P.labs[key] = Date.now();
        P.last = { e: F.exam.id, ts: P.labs[key] };
        outcome.appendChild(el("span", null, " " + T[save() ? "work.saved" : "dash.failed"]));
      }
    });
    host.replaceChildren(back, el("p", "eyebrow", projectKind(index)), heading,
      tagLang(el("p", null, project.brief), lang), el("p", "muted small", T["work.hints"]), form);
    heading.focus();
  }

  var extras = doc.querySelector("[data-extras]");
  if (extras) {
    var bank;
    extras.querySelectorAll(".extra-box").forEach(function (panel) {
      var host = panel.querySelector("div");
      function displayPanel() {
        if (!panel.open || host.childElementCount) return;
        host.textContent = T["static.loading"];
        var id = extras.dataset.extras;
        if (!bank) bank = getIndex().then(function (idx) {
          return resource(idx[id].q).then(function (file) { return [file, idx[id]]; });
        });
        bank.then(function (pair) {
          var F = pair[0], course = pair[1], project = Number(new URLSearchParams(location.search).get("project")) - 1;
          host.textContent = "";
          if (panel.id === "coverage") publicQuality(host, F);
          else if (F.projects[project]) openProject(host, F, course, project);
          else projectList(host, F, course, true);
        }).catch(function () { bank = null; host.textContent = T["dash.unavailable"]; });
      }
      panel.addEventListener("toggle", displayPanel);
      function openHash() { if (location.hash === "#" + panel.id) panel.open = true; }
      window.addEventListener("hashchange", openHash);
      openHash();
    });
  }

  // BEGIN roadmap calculations
  function mergeRoad(progress, road) {
    function valid(id) { return typeof id === "string" && /^[a-z0-9][a-z0-9-]{0,79}$/.test(id) && !(id in Object.prototype); }
    if (!road || !valid(road.role) || !Array.isArray(road.choices) || !road.choices.every(valid) ||
        road.choices.length > 30 || !Number.isInteger(road.start) || road.start < 0 || road.start >= road.choices.length ||
        !Number.isSafeInteger(road.updated) || road.updated <= 0 || road.updated > Date.now() + DAY ||
        (progress.road && progress.road.updated >= road.updated)) return;
    progress.road = { role: road.role, choices: road.choices.slice(), start: road.start, updated: road.updated };
  }

  // At the last stage, show the preceding course alongside the current one.
  function roadPair(plan) {
    var first = Math.min(plan.start, plan.choices.length - 2);
    return plan.choices.slice(first, first + 2);
  }

  function roadState(data, idx, progress) {
    var count = {}, learned = new Set(), score = {};
    Object.keys(data.catalog).forEach(function (id) {
      var done = progress.done[id] || {};
      count[id] = idx[id].l.filter(function (l) { return done[l[0]]; }).length;
      if (count[id] === idx[id].l.length) data.skills[id].forEach(function (s) { learned.add(s); });
    });
    Object.keys(count).forEach(function (id) {
      score[id] = (count[id] ? 100 : 0) + data.skills[id].filter(function (s) { return learned.has(s); }).length;
    });
    function best(ids, value) { return ids.reduce(function (a, b) { return value(b) > value(a) ? b : a; }); }
    var saved = progress.road || {}, roles = Object.keys(data.routes);
    var role = roles.includes(saved.role) ? saved.role : best(roles, function (r) {
      return Math.max.apply(null, data.routes[r].flat().map(function (id) { return score[id]; }));
    });
    function plan(r) {
      var reuse = r === saved.role, stages = data.routes[r];
      return { role: r, start: reuse && saved.start < stages.length ? saved.start : 0,
        choices: stages.map(function (options, i) {
          if (reuse && options.includes(saved.choices[i])) return saved.choices[i];
          return best(options, function (id) { return score[id] + (count[id] === idx[id].l.length ? 50 : 0); });
        }) };
    }
    function next(path) {
      var courses = path.choices.slice(path.start).filter(function (id) { return count[id] < idx[id].l.length; });
      return courses.find(function (id) { return count[id]; }) || courses[0];
    }
    return { role: role, count: count, plan: plan, next: next };
  }
  // END roadmap calculations

  function mountRoadmaps(host, dashboard) {
    var href = base + "/" + pageLang + "/paths/#roadmaps";
    if (dashboard) {
      host.appendChild(linkTo(T["road.title"], href));
      if (!P.road) return;
    }
    Promise.all([getIndex(), resource(base + "/data/roadmaps.json")]).then(function (parts) {
      var idx = parts[0], data = parts[1], state = roadState(data, idx, P), plan = state.plan(state.role);
      function recommendation(output) {
        var next = state.next(plan);
        output.replaceChildren(el("b", null, T[next ? "road.recommend" : "road.complete"]));
        if (next) output.appendChild(linkTo(idx[next].n, idx[next].h));
      }
      if (dashboard) {
        host.replaceChildren(linkTo(T["road.current"] + " · " + T["road." + plan.role], href));
        var rec = el("div", "road-rec");
        recommendation(rec);
        host.appendChild(rec);
        return;
      }
      function picker(parent, title, ids, value, label, change) {
        var field = el("label", "adapt-field", T[title]), select = el("select", "adapt-select");
        ids.forEach(function (id) { select.add(new Option(label(id), id)); });
        select.value = value;
        select.addEventListener("change", function () { change(select.value); });
        field.appendChild(select);
        parent.appendChild(field);
        return select;
      }
      function name(id) { return idx[id].n; }
      function skills(list) { return list.map(function (s) { return T["skill." + s]; }).join(" · "); }
      function minutes(id) { return idx[id].minutes || data.catalog[id].minutes; }
      function duration(n) { return fmt(T["course.min"], n); }
      function progress(id) { return state.count[id] + "/" + idx[id].l.length; }
      function describe(id) {
        var c = idx[id], card = el("article", "road-card"), meta = data.catalog[id];
        card.append(linkTo(c.n, c.h), el("p", null, c.v + " · " + c.lv + " · " + duration(minutes(id))),
          el("p", null, T["road.progress"] + " · " + progress(id)), el("p", null, skills(data.skills[id])));
        if (meta.prereq) {
          var requirement = el("p", null, T["road.prereq"] + " · ");
          requirement.appendChild(tagLang(el("span", null, meta.prereq), "en"));
          card.appendChild(requirement);
        }
        card.appendChild(linkTo(T["road.vendor"], meta.url));
        return card;
      }
      picker(host, "road.role", Object.keys(data.routes), plan.role, function (role) { return T["road." + role]; },
        function (role) { plan = state.plan(role); render(); });
      var stages = el("div"), total = el("p"), suggestion = el("div", "road-rec");
      suggestion.setAttribute("aria-live", "polite");
      var button = el("button", "btn", T["road.save"]), status = el("p", "muted");
      status.setAttribute("role", "status");
      button.addEventListener("click", function () {
        if (store) P = load();
        plan.updated = Date.now();
        mergeRoad(P, plan);
        status.textContent = T[save() ? "road.saved" : "dash.failed"];
      });
      host.append(stages, total, suggestion, el("p", "small muted", T["road.why"]), button, status);
      function refresh() {
        status.textContent = "";
        var pair = roadPair(plan);
        a.value = pair[0];
        b.value = pair[1];
        compare();
        total.textContent = T["road.work"] + " · " + duration(plan.choices.slice(plan.start).reduce(function (n, id) { return n + minutes(id); }, 0));
        recommendation(suggestion);
        // Keep the visual route in sync with this same plan, including unsaved edits.
        host.dispatchEvent(new CustomEvent("oca:roadmap", { detail: {
          stages: plan.choices.map(function (id) { return { id: id, course: idx[id], done: state.count[id] }; }),
          role: plan.role, start: plan.start, next: state.next(plan)
        } }));
      }
      function render() {
        stages.replaceChildren();
        var route = data.routes[plan.role], rows = el("ol", "road-stages");
        picker(stages, "road.start", route.map(function (_, i) { return i; }), plan.start,
          function (i) { return (i + 1) + " · " + name(plan.choices[i]); }, function (value) { plan.start = Number(value); draw(); });
        stages.appendChild(rows);
        function draw() {
          rows.replaceChildren();
          rows.start = plan.start + 1;
          route.forEach(function (options, i) {
            if (i < plan.start) return;
            var row = el("li"), card = describe(plan.choices[i]);
            if (options.length > 1) picker(row, "road.choice", options, plan.choices[i], name, function (id) {
              plan.choices[i] = id;
              var updated = describe(id);
              card.replaceWith(updated);
              card = updated;
              stages.querySelector("select").options[i].textContent = (i + 1) + " · " + name(id);
              refresh();
            });
            row.appendChild(card);
            rows.appendChild(row);
          });
          refresh();
        }
        draw();
      }
      var ids = Object.keys(data.catalog).sort(function (a, b) { return name(a).localeCompare(name(b)); });
      var controls = el("div", "road-grid"), cards = el("div", "road-grid"), shared = el("p", "road-rec");
      shared.setAttribute("aria-live", "polite");
      var a = picker(controls, "road.course", ids, plan.choices[0], name, compare);
      var b = picker(controls, "road.compareWith", ids, plan.choices[1], name, compare);
      host.append(el("h3", null, T["road.compare"]), controls, cards, shared, el("p", "small muted", T["road.overlap"]));
      function compare() {
        cards.replaceChildren(describe(a.value), describe(b.value));
        var common = data.skills[a.value].filter(function (s) { return data.skills[b.value].includes(s); });
        shared.textContent = T["road.shared"] + " · " + (skills(common) || T["road.none"]);
      }
      render();
    }).catch(function () { host.appendChild(el("p", "muted", T["dash.unavailable"])); });
  }
  var catalogPanel = doc.querySelector("[data-catalog-coverage]");
  if (catalogPanel) {
    var drawer = catalogPanel.parentElement;
    if (location.hash === "#catalog-coverage") drawer.open = true;
    drawer.addEventListener("toggle", function () {
      if (!drawer.open || catalogPanel.childElementCount) return;
      getIndex().then(function (idx) {
        var wrap = el("div", "coverage-wrap"), table = el("table", "coverage-table"), header = table.createTHead().insertRow();
        var body = table.createTBody(), filter = el("label", "adapt-field", T["road.course"]), input = el("input", "adapt-select");
        input.type = "search";
        filter.appendChild(input);
        [T["road.course"], T["quality.checked"], T["quality.coverage"] + " (" + T["quality.lesson"] +
          " + " + T["quality.question"] + ")", T["quality.lesson"], T["quality.question"], T["quality.lab"], T["work.title"]].forEach(function (name) {
          var th = el("th", null, name);
          th.scope = "col";
          header.appendChild(th);
        });
        Object.keys(idx).sort().forEach(function (id) {
          var c = idx[id], q = c.coverage;
          if (!q) return;
          var row = body.insertRow(), name = el("th");
          name.scope = "row";
          name.append(linkTo(c.n, c.h + "#coverage"), el("div", "small muted", c.v + " · " + id));
          row.appendChild(name);
          [q.checked || T["quality.unknown"], q.covered + "/" + q.objectives, c.l.length, q.questions,
            (c.labs || []).length, q.projects].forEach(function (value) { row.insertCell().textContent = value; });
        });
        input.addEventListener("input", function () {
          var term = input.value.toLowerCase().trim();
          Array.from(body.rows).forEach(function (row) { row.hidden = !row.cells[0].textContent.toLowerCase().includes(term); });
        });
        wrap.tabIndex = 0;
        wrap.appendChild(table);
        catalogPanel.replaceChildren(filter, wrap);
      }).catch(function () { catalogPanel.textContent = T["dash.unavailable"]; });
    });
  }
  var planner = doc.querySelector("[data-planner]");
  if (planner) mountRoadmaps(planner, false);

  // ---------- My courses ----------
  var my = doc.querySelector("[data-my]");
  if (my) {
    window.addEventListener("pageshow", function (event) {
      if (event.persisted) location.reload();
    });
    var MT = parse(my.getAttribute("data-i18n")) || {};
    getIndex().then(function (idx) {
      var recent = {};
      Object.keys(P.done).forEach(function (e) {
        Object.keys(P.done[e] || {}).forEach(function (l) { recent[e] = Math.max(recent[e] || 0, P.done[e][l] || 0); });
      });
      P.att.forEach(function (a) { recent[a.e] = Math.max(recent[a.e] || 0, a.s || 0); });
      Object.keys(P.plans).forEach(function (e) { recent[e] = Math.max(recent[e] || 0, P.plans[e].updated); });
      Object.keys(P.review || {}).forEach(function (e) {
        Object.values(P.review[e]).forEach(function (row) { recent[e] = Math.max(recent[e] || 0, row[0]); });
      });
      Object.keys(idx).forEach(function (e) {
        for (var i = 0; i < 6; i++) {
          var completed = P.labs[projectKey(e, i)];
          if (completed) recent[e] = Math.max(recent[e] || 0, completed);
        }
        (idx[e].labs || []).forEach(function (key) {
          if (P.labs[key]) recent[e] = Math.max(recent[e] || 0, P.labs[key]);
        });
      });
      var order = Object.keys(recent).filter(function (e) { return idx[e]; }).sort(function (a, b) { return recent[b] - recent[a]; });
      mountDashboard(my, idx, order);
      var sims = P.att.slice().sort(function (a, b) { return (b.s || 0) - (a.s || 0); }).filter(function (a) { return idx[a.e]; }).slice(0, 10);
      if (sims.length) {
        var tb = my.querySelector("[data-my-sims] tbody");
        sims.forEach(function (a) {
          var tr2 = el("tr"), link = el("a", null, a.fin ? a.c + "/" + (a.n ?? a.ids.length) : tr(MT, "my.open"));
          link.href = idx[a.e].h + "practice/?a=" + encodeURIComponent(a.id);
          tr2.appendChild(el("td", null, day(a.s || Date.now())));
          tr2.appendChild(el("td", null, idx[a.e].n));
          tr2.appendChild(el("td", null, tr(MT, a.focus ? "adapt." + a.focus : a.m === "learn" ? "sim.mode_learn" : "sim.mode_exam")));
          var td = el("td");
          td.appendChild(link);
          tr2.appendChild(td);
          tb.appendChild(tr2);
        });
        my.querySelector("[data-my-sims]").hidden = false;
      }
    }).catch(function () {
      my.querySelector("[data-today]").textContent = tr(null, "dash.unavailable");
      my.querySelector("[data-my-empty]").hidden = false;
    });
  }

  // ---------- Progress page ----------
  var pp = doc.querySelector("[data-progress-page]");
  if (pp) {
    var PT = parse(pp.getAttribute("data-i18n")) || {};
    var paintStatus = function () {
      pp.querySelector("[data-st-count]").textContent = fmt(tr(PT, "static.st_lessons"), lessonCount()) + " · " + fmt(tr(PT, "static.st_sims"), simCount());
      pp.querySelector("[data-st-saved]").textContent = P.saved ? fmt(tr(PT, "static.st_saved"), day(P.saved)) : tr(PT, "static.st_never");
      var keep = pp.querySelector("[data-st-keep]");
      if (!store) keep.textContent = tr(null, "static.nostore_p");
      else if (navigator.storage && navigator.storage.persisted) {
        navigator.storage.persisted().then(function (y) { keep.textContent = tr(PT, y ? "static.st_kept" : "static.st_notkept"); });
      } else keep.textContent = tr(PT, "static.st_notkept");
    };
    paintStatus();
    var lout = pp.querySelector("[data-load-out]");
    pp.querySelector("[data-save]").addEventListener("click", function () {
      exportFile();
      lout.textContent = tr(PT, "static.saved");
      paintStatus();
    });
    pp.querySelector("[data-load]").addEventListener("change", function (ev) {
      var f = ev.target.files && ev.target.files[0];
      if (!f) return;
      if (f.size > 5 * 1024 * 1024) { lout.textContent = tr(PT, "static.load_bad"); return; }
      f.text().then(function (txt) {
        var r = importData(parse(txt));
        lout.textContent = r ? fmt(tr(PT, "static.loaded"), r[0], r[1]) : tr(PT, "static.load_bad");
        paintStatus();
      });
      ev.target.value = "";
    });
    var cout = pp.querySelector("[data-clear-out]");
    pp.querySelector("[data-clear]").addEventListener("click", function () {
      if (!window.confirm(tr(PT, "static.clear_confirm"))) return;
      try {
        for (var i = store.length - 1; i >= 0; i--) {
          var k = store.key(i);
          if (k && k.indexOf("oca:") === 0 && k !== "oca:theme" && k !== "oca:lang") store.removeItem(k);
        }
      } catch (e) { /* storage off */ }
      P = fresh();
      if (summit) summit(P);
      cout.textContent = tr(PT, "static.cleared");
      paintStatus();
    });
  }

  // ---------- search ----------
  var sform = doc.querySelector("form[data-static-search]");
  if (sform) {
    var sinput = sform.querySelector("input[name=q]"), slist = doc.querySelector("[data-search-list]"), snone = doc.querySelector("[data-search-none]");
    var filter = function () {
      var matches = window.OCA.courseMatcher(sinput.value), shown = 0;
      slist.querySelectorAll(":scope > li").forEach(function (li) {
        var on = matches(li);
        li.hidden = !on;
        if (on) shown++;
      });
      snone.hidden = shown > 0 || !sinput.value.trim();
      snone.textContent = fmt(tr(null, "search.none"), sinput.value.trim());
    };
    sform.addEventListener("submit", function (ev) { ev.preventDefault(); filter(); });
    sinput.addEventListener("input", filter);
    var q0 = new URLSearchParams(location.search).get("q");
    if (q0) { sinput.value = q0.slice(0, 80); filter(); }
  }

  // ---------- practice exams ----------
  var prac = doc.querySelector("[data-practice]");
  if (prac) practice(prac);

  function shuffle(a) {
    for (var i = a.length - 1; i > 0; i--) {
      var j = Math.floor(Math.random() * (i + 1)), t = a[i];
      a[i] = a[j];
      a[j] = t;
    }
    return a;
  }

  // allocate splits size questions across domains by weight (largest
  // remainder), like sim.Allocate.
  function allocate(domains, size) {
    var out = {};
    if (!domains.length || !size) return out;
    var w = domains.map(function (d) { return d.w || 0; });
    var total = w.reduce(function (a, b) { return a + b; }, 0);
    if (total === 0) { w = w.map(function () { return 1; }); total = w.length; }
    var rems = [], given = 0;
    domains.forEach(function (d, i) {
      var exact = size * w[i] / total, n = Math.floor(exact);
      out[d.id] = n;
      given += n;
      rems.push({ i: i, r: exact - n });
    });
    rems.sort(function (a, b) { return b.r - a.r; });
    for (var k = 0; given < size; k++) {
      out[domains[rems[k % rems.length].i].id]++;
      given++;
    }
    return out;
  }

  // allocateCapped never gives a domain more than it holds, like
  // sim.AllocateCapped.
  function allocateCapped(domains, size, supply) {
    var out = {}, left = size;
    var active = domains.filter(function (d) { return supply[d.id] > 0; });
    while (active.length && left > 0) {
      var alloc = allocate(active, left), keep = [];
      active.forEach(function (d) {
        if (alloc[d.id] >= supply[d.id]) { out[d.id] = supply[d.id]; left -= supply[d.id]; } else keep.push(d);
      });
      if (keep.length === active.length) {
        active.forEach(function (d) { out[d.id] = alloc[d.id]; });
        return out;
      }
      active = keep;
    }
    return out;
  }

  // build picks the questions of a new attempt, like sim.Build: domains by
  // vendor weight, objectives in turn, questions seen least in the last ten
  // attempts first, final order shuffled.
  function sessionSize(F) {
    var ex = F.exam, size = Math.min(ex.size, F.questions.length);
    return { size: size, minutes: size < ex.size ? Math.max(5, Math.ceil(ex.minutes * size / ex.size)) : ex.minutes };
  }
  function build(F, mode, ql) {
    var ex = F.exam, pool = F.questions, session = sessionSize(F), size = session.size;
    var seen = {};
    P.att.filter(function (a) { return a.e === ex.id; }).slice(-10).forEach(function (a) {
      a.ids.forEach(function (id) { seen[id] = (seen[id] || 0) + 1; });
    });
    var groups = {}, supply = {};
    pool.forEach(function (q) {
      var d = q.d || "", o = q.o || "";
      groups[d] = groups[d] || {};
      (groups[d][o] = groups[d][o] || []).push(q);
      supply[d] = (supply[d] || 0) + 1;
    });
    var picked = [], used = {};
    var take = function (d, n) {
      var byObj = groups[d] || {};
      var queues = shuffle(Object.keys(byObj).sort()).map(function (k) {
        return shuffle(byObj[k].slice()).sort(function (a, b) { return (seen[a.id] || 0) - (seen[b.id] || 0); });
      });
      // Prefer a fresh form if it can still cover all objectives in this domain.
      var fresh = queues.map(function (queue) {
        return queue.filter(function (q) { return !seen[q.id] && !used[q.id]; });
      });
      if (fresh.every(function (q) { return q.length; }) &&
          fresh.reduce(function (sum, q) { return sum + q.length; }, 0) >= n) queues = fresh;
      while (n > 0) {
        var progress = false;
        for (var i = 0; i < queues.length && n > 0; i++) {
          while (queues[i].length && used[queues[i][0].id]) queues[i].shift();
          if (!queues[i].length) continue;
          var q = queues[i].shift();
          used[q.id] = true;
          picked.push(q.id);
          n--;
          progress = true;
        }
        if (!progress) return;
      }
    };
    var quota = allocateCapped(ex.domains, size, supply);
    ex.domains.forEach(function (d) { take(d.id, quota[d.id] || 0); });
    if (picked.length < size) take("", size - picked.length);
    if (picked.length < size) Object.keys(groups).sort().forEach(function (d) { take(d, size - picked.length); });
    shuffle(picked);
    return makeAttempt(ex, mode, ql, picked, session.minutes, pool);
  }

  function makeAttempt(ex, mode, ql, picked, minutes, pool) {
    var byId = Object.create(null);
    pool.forEach(function (q) { byId[q.id] = q; });
    var ord = {};
    picked.forEach(function (id) { ord[id] = shuffle(byId[id].opts.map(function (o) { return o[0]; })); });
    var rnd = new Uint8Array(8);
    window.crypto.getRandomValues(rnd);
    var id = Array.prototype.map.call(rnd, function (b) { return ("0" + b.toString(16)).slice(-2); }).join("");
    var now = Date.now();
    return { id: id, e: ex.id, m: mode, ql: ql, s: now, dl: mode === "exam" ? now + minutes * 60e3 : 0, min: minutes, ids: picked, ord: ord };
  }

  function sameSet(a, b) {
    a = (a || []).slice().sort();
    b = (b || []).slice().sort();
    return a.length === b.length && a.every(function (x, i) { return x === b[i]; });
  }

  // BEGIN adaptive engine
  // Each record stores the finish time, interval index and latest outcome
  // (0 missed, 1 correct but uncertain, 2 correct). Keep it after attempts expire.
  function reviewDue(row) {
    return row ? row[0] + [0, 1, 3, 7, 14, 30][row[1]] * DAY : 0;
  }

  function reviewState(F, progress) {
    var exam = F.exam.id, known = new Map(), out = Object.create(null);
    F.questions.forEach(function (q) { known.set(q.id, q); });
    Object.assign(out, (progress.review || {})[exam]);
    // Replay legacy attempts and imports in completion order. Reloading a
    // result must never advance a question or overwrite a newer backup.
    progress.att.filter(function (a) {
      return a.e === exam && a.fin && a.fin <= Date.now() + DAY;
    }).sort(function (a, b) { return a.fin - b.fin; }).forEach(function (a) {
      a.ids.forEach(function (id) {
        var q = known.get(id), prev = out[id];
        // An omission still costs a mark, but is not a study event. Keep
        // earlier review intervals and legacy records without answer data.
        if (!q || (prev && prev[0] >= a.fin) || (a.ans && !a.ans[id]?.length && !a.typed?.includes(id))) return;
        var correct = sameSet((a.ans || {})[id], q.a);
        var outcome = !correct ? 0 : (a.unsure || []).includes(id) ? 1 : 2;
        var stage = outcome;
        if (outcome === 2) {
          stage = prev ? prev[1] : 0;
          if (a.fin >= reviewDue(prev)) stage = Math.min(5, stage + 1);
        }
        out[id] = [a.fin, stage, outcome];
      });
    });
    return out;
  }

  function reviewPool(F, state, kind, domain, objective, now) {
    var weak = new Set();
    F.questions.forEach(function (q) {
      if (state[q.id] && state[q.id][2] < 2) weak.add(q.o);
    });
    function due(q) { return state[q.id] && reviewDue(state[q.id]) <= now; }
    var pool = F.questions.filter(function (q) {
      if ((domain && q.d !== domain) || (objective && q.o !== objective)) return false;
      if (kind === "smart") return due(q) || !state[q.id];
      if (kind === "weak") return weak.has(q.o);
      if (kind === "due") return due(q);
      if (kind === "mistakes") return state[q.id] && state[q.id][2] === 0;
      if (kind === "unseen") return !state[q.id];
      return true;
    });
    if (kind === "diagnostic") {
      // Interleave objectives within domains, then domains within the session.
      function alternate(items, field) {
        var groups = new Map(), result = [];
        items.forEach(function (q) {
          if (!groups.has(q[field])) groups.set(q[field], []);
          groups.get(q[field]).push(q);
        });
        var queues = Array.from(groups.values());
        if (field === "d") queues = queues.map(function (group) { return alternate(group, "o"); });
        for (var i = 0; result.length < items.length; i++) {
          queues.forEach(function (group) { if (group[i]) result.push(group[i]); });
        }
        return result;
      }
      // Prefer fresh examples within each topic on a repeat assessment.
      pool.sort(function (a, b) { return reviewDue(state[a.id]) - reviewDue(state[b.id]); });
      return alternate(pool, "d");
    }
    function rank(q) {
      if (due(q)) return 0;
      if (!state[q.id]) return weak.has(q.o) ? 1 : 2;
      return weak.has(q.o) ? 3 : 4;
    }
    return pool.sort(function (a, b) {
      return rank(a) - rank(b) || reviewDue(state[a.id]) - reviewDue(state[b.id]);
    });
  }
  // END adaptive engine

  function showReview(body, F, state, t, start) {
    var now = Date.now(), groups = new Map(), seen = 0, correct = 0, due = 0, next = Infinity;
    var lessons = F.lessons || {};
    F.questions.forEach(function (q) {
      if (!groups.has(q.o)) groups.set(q.o, { domain: q.d, total: 0, seen: 0, correct: 0, due: 0 });
      var g = groups.get(q.o), record = state[q.id];
      g.total++;
      if (!record) return;
      seen++;
      g.seen++;
      if (record[2] !== 0) { correct++; g.correct++; }
      if (reviewDue(record) <= now) { due++; g.due++; }
      next = Math.min(next, reviewDue(record));
    });
    body.textContent = "";
    var wrap = el("section", "adapt-dashboard"), head = el("header", "adapt-head");
    head.appendChild(el("p", "adapt-kicker", F.exam.name));
    head.appendChild(el("h1", null, t("adapt.title")));
    head.appendChild(el("p", null, t("adapt.intro")));
    wrap.appendChild(head);

    if (seen) {
      var stats = el("div", "adapt-stats");
      [["seen", seen + "/" + F.questions.length], ["retained", correct + "/" + seen], ["due", due]].forEach(function (x) {
        var stat = el("div", "adapt-stat");
        stat.appendChild(el("span", null, t("adapt." + x[0])));
        stat.appendChild(el("strong", null, x[1]));
        stats.appendChild(stat);
      });
      wrap.appendChild(stats);
      var schedule = el("div", "adapt-next");
      schedule.appendChild(el("strong", null, t("adapt.next") + " · " + (due ? t("adapt.now") : new Date(next).toLocaleString(html.lang))));
      schedule.appendChild(el("div", "adapt-note", t("adapt.schedule")));
      wrap.appendChild(schedule);
    }

    var top = el("div", "adapt-grid");
    ["diagnostic", "smart"].forEach(function (kind) {
      var primary = kind === (seen ? "smart" : "diagnostic");
      var card = el("article", "adapt-card" + (primary ? " is-recommended" : ""));
      card.appendChild(el("h2", null, t("adapt." + kind)));
      card.appendChild(el("p", null, t("adapt." + kind + "_p")));
      var n = Math.min(10, reviewPool(F, state, kind, "", "", now).length);
      var b = el("button", "btn" + (primary ? "" : " ghost"), t("adapt.start") + " · " + n);
      b.type = "button";
      b.disabled = !n;
      if (!n) b.textContent = t("adapt.next") + " · " + new Date(next).toLocaleDateString(html.lang);
      b.setAttribute("aria-label", t("adapt." + kind) + " · " + b.textContent);
      b.addEventListener("click", function () {
        start(kind, reviewPool(F, state, kind, "", "", Date.now()).slice(0, n));
      });
      card.appendChild(b);
      top.appendChild(card);
    });
    wrap.appendChild(top);

    var custom = el("section", "adapt-panel"), form = el("div", "adapt-controls");
    custom.appendChild(el("h2", null, t("adapt.custom")));
    function field(key) {
      var label = el("label", "adapt-field"), select = el("select", "adapt-select");
      label.appendChild(el("span", null, t("adapt." + key)));
      label.appendChild(select);
      form.appendChild(label);
      return select;
    }
    function option(select, value, text) {
      var op = el("option", null, text);
      op.value = value;
      select.appendChild(op);
    }
    var mode = field("session"), domain = field("domain"), objective = field("objective"), size = field("questions");
    ["custom", "weak", "due", "mistakes", "unseen"].forEach(function (kind) {
      option(mode, kind, t("adapt." + kind));
    });
    option(domain, "", t("adapt.all"));
    F.exam.domains.forEach(function (d) { option(domain, d.id, d.name); });
    function topic(id) { return lessons[id] ? id + " · " + lessons[id][0] : id; }
    function topics() {
      objective.textContent = "";
      option(objective, "", t("adapt.all"));
      groups.forEach(function (g, id) {
        if (!domain.value || domain.value === g.domain) option(objective, id, topic(id));
      });
    }
    topics();
    var count = el("p", "adapt-count"), go = el("button", "btn", t("adapt.start"));
    count.setAttribute("aria-live", "polite");
    go.type = "button";
    function matches() { return reviewPool(F, state, mode.value, domain.value, objective.value, Date.now()); }
    function update() {
      var n = matches().length, wanted = Number(size.value) || 10;
      count.textContent = n ? t("adapt.available") + " · " + n : t("adapt.empty");
      go.disabled = size.disabled = !n;
      size.textContent = "";
      for (var i = 1; i <= n; i++) option(size, i, i);
      size.value = String(Math.min(n, wanted));
    }
    domain.addEventListener("change", topics);
    [mode, domain, objective].forEach(function (select) { select.addEventListener("change", update); });
    var requestedDue = Number(new URLSearchParams(location.search).get("due"));
    if (Number.isInteger(requestedDue) && requestedDue > 0) mode.value = "due";
    update();
    if (mode.value === "due" && size.options.length) {
      size.value = String(Math.min(requestedDue, size.options.length));
      custom.id = "session";
    }
    go.addEventListener("click", function () {
      var pool = matches();
      if (mode.value === "custom" || mode.value === "unseen") shuffle(pool);
      start(mode.value, pool.slice(0, Number(size.value)));
    });
    form.appendChild(count);
    form.appendChild(go);
    custom.appendChild(form);
    wrap.appendChild(custom);

    var errors = reviewPool(F, state, "mistakes", "", "", now);
    var notebook = el("details", "adapt-panel adapt-notebook");
    notebook.appendChild(el("summary", null, t("adapt.mistakes") + " · " + errors.length));
    errors.forEach(function (q) {
      var item = el("article", "adapt-mistake");
      if (q.s) item.appendChild(tagLang(el("p", "scenario", q.s), q.lang));
      item.appendChild(tagLang(el("h3", null, q.q), q.lang));
      var detail = el("details", "adapt-explanation");
      detail.appendChild(el("summary", null, t("adapt.reveal")));
      detail.appendChild(el("b", null, t("sim.answer_is")));
      q.opts.forEach(function (o) {
        if (q.a.includes(o[0])) detail.appendChild(tagLang(el("p", "ans", o[1]), q.lang));
      });
      detail.appendChild(tagLang(el("p", null, q.ec), q.lang));
      item.appendChild(detail);
      if (lessons[q.o]) {
        var link = el("a", "adapt-link", t("adapt.lesson") + " · " + lessons[q.o][0]);
        link.href = lessons[q.o][1];
        item.appendChild(link);
      }
      notebook.appendChild(item);
    });
    if (errors.length) wrap.appendChild(notebook);

    var breakdown = el("section", "adapt-panel");
    breakdown.appendChild(el("h2", null, t("adapt.progress")));
    breakdown.appendChild(el("p", "adapt-note", t("adapt.saved") + " " + t("adapt.note")));
    groups.forEach(function (g, id) {
      var row = el("div", "adapt-objective"), name = el(lessons[id] ? "a" : "strong", null, topic(id));
      if (lessons[id]) name.href = lessons[id][1];
      row.appendChild(name);
      row.appendChild(el("span", null, t("adapt.seen") + " " + g.seen + "/" + g.total + " · " + t("adapt.due") + " " + g.due));
      if (g.seen) {
        row.appendChild(el("span", null, t("adapt.retained") + " " + g.correct + "/" + g.seen));
        var meter = el("meter");
        meter.max = g.seen;
        meter.value = g.correct;
        meter.setAttribute("aria-label", t("adapt.retained") + " · " + topic(id));
        meter.setAttribute("aria-valuetext", g.correct + "/" + g.seen);
        row.appendChild(meter);
      }
      breakdown.appendChild(row);
    });
    wrap.appendChild(breakdown);
    body.appendChild(wrap);
    if (custom.id === "session") custom.scrollIntoView();
  }


  function practice(root) {
    var D = T;
    var t = function (k) { return tr(D, k); };
    var body = root.querySelector("[data-practice-body]");
    var msg = function (text) {
      body.textContent = "";
      body.appendChild(el("p", "notice", text));
    };
    var qs = new URLSearchParams(location.search);
    var persisted = !!qs.get("a");
    // Only the mode buttons start an attempt. A bare link (a bookmark, the
    // language menu) goes back to the mode choice instead of starting a new
    // attempt each time, which would push older results out of the list.
    if (!qs.get("a") && qs.get("mode") !== "exam" && qs.get("mode") !== "learn" && qs.get("mode") !== "review") {
      location.replace(root.getAttribute("data-href") + "#practice");
      return;
    }
    var src = root.getAttribute("data-src"), ql = src.split("/").slice(-2)[0];
    fetch(src).then(function (r) {
      if (!r.ok) throw new Error("questions");
      return r.json();
    }).then(function (F) {
      var byId = Object.create(null);
      F.questions.forEach(function (q) { byId[q.id] = q; });
      var A = null, aid = qs.get("a");
      function begin(attempt) {
        if (store) P = load();
        P.att.push(attempt);
        trim();
        persisted = save();
        if (store && !persisted) window.alert(t("static.nostore_h"));
        history.replaceState(null, "", location.pathname + "?a=" + attempt.id);
        display(attempt);
      }
      if (aid) {
        // Only a previously stored attempt may use superseded questions.
        (F.saved || []).forEach(function (q) { byId[q.id] = q; });
        A = P.att.filter(function (a) { return a.id === aid && a.e === F.exam.id; })[0];
        if (!A || A.ids.some(function (id) { return !byId[id]; })) { msg(t("static.no_attempt")); return; }
      } else {
        if (!F.questions.length) { msg(t("exam.empty_pool")); return; }
        if (qs.get("mode") === "review") {
          setLanguageLinks("?mode=review");
          showReview(body, F, reviewState(F, P), t, function (kind, questions) {
            if (!questions.length) return;
            var attempt = makeAttempt(F.exam, "learn", ql, questions.map(function (q) { return q.id; }), 0, questions);
            attempt.focus = kind;
            begin(attempt);
            window.scrollTo(0, 0);
          });
          return;
        }
        if (qs.get("mode") === "learn") {
          begin(build(F, "learn", ql));
          return;
        }
        // Visiting, reloading or translating this screen costs no time or
        // history slots. Only the explicit start button creates a deadline.
        setLanguageLinks("?mode=exam");
        var limits = sessionSize(F), ready = el("section", "exam-ready");
        var start = el("button", "btn", t("guide.start"));
        start.type = "button";
        start.prepend(icon("timer"));
        start.addEventListener("click", function () {
          start.disabled = true;
          begin(build(F, "exam", ql));
          var heading = body.querySelector("h1");
          heading.tabIndex = -1;
          heading.focus();
          window.scrollTo(0, 0);
        }, { once: true });
        ready.append(el("p", "eyebrow", F.exam.name), el("h1", null, t("guide.ready")),
          el("p", "exam-limits", fmt(t("home.questions"), limits.size) + " · " + fmt(t("exam.minutes"), limits.minutes)),
          el("p", null, t("sim.mode_exam_p")), el("p", null, t("guide.rules")),
          start, linkTo(t("sim.start_learn"), "?mode=learn", "btn ghost"));
        body.replaceChildren(ready, aidNode());
        return;
      }
      display(A);

      function setLanguageLinks(query) {
        doc.querySelectorAll(".langlist a[href*='/practice/']").forEach(function (a) {
          a.setAttribute("href", a.getAttribute("href").split("?")[0] + query);
        });
      }
      function display(attempt) {
        setLanguageLinks("?a=" + encodeURIComponent(attempt.id));
        if (attempt.fin) showResult(F, byId, attempt); else showSim(F, byId, attempt);
      }
    }).catch(function () { msg(t("static.load_fail")); });

    var aidNode = function () {
      var tpl = doc.getElementById("tpl-studyaid");
      return tpl ? tpl.content.cloneNode(true) : doc.createTextNode("");
    };
    var head = function (A, F, title, sub) {
      var wrap = el("div", "simhead"), inner = el("div"), eb = el("p", "eyebrow");
      eb.appendChild(el("span", A.m === "learn" ? "tag brand" : "tag", t(A.focus ? "adapt." + A.focus : A.m === "learn" ? "sim.mode_learn" : "sim.mode_exam")));
      eb.appendChild(el("span", null, F.exam.name));
      inner.appendChild(eb);
      inner.appendChild(el("h1", null, title));
      if (sub) inner.appendChild(el("p", "muted", sub));
      wrap.appendChild(inner);
      return wrap;
    };
    var sources = function (q) {
      var ul = tagLang(el("ul", "sources small"), q.lang);
      (q.src || []).forEach(function (s) {
        var li = el("li"), a = el("a", null, s[0]);
        if (!/^https:\/\//.test(s[1])) return;
        a.href = s[1];
        a.rel = "noopener noreferrer";
        a.target = "_blank";
        li.appendChild(a);
        ul.appendChild(li);
      });
      return ul;
    };
    var optText = function (q, id) {
      for (var i = 0; i < q.opts.length; i++) if (q.opts[i][0] === id) return q.opts[i][1];
      return "";
    };

    function showSim(F, byId, A) {
      // Only mutate this attempt in the latest record. If another tab
      // submitted it, use that result instead of scoring the same exam twice.
      function refreshAttempt() {
        if (!store) return true;
        P = load();
        var current = P.att.find(function (row) { return row.id === A.id && row.e === A.e; });
        if (current) {
          if (current.fin) { showResult(F, byId, current); return false; }
          A = current;
          A.unsure = A.unsure || [];
        } else if (persisted) {
          msg(t("static.no_attempt"));
          return false;
        } else {
          P.att.push(A);
          trim();
        }
        return true;
      }
      var learn = A.m === "learn", total = A.ids.length;
      body.textContent = "";
      body.appendChild(head(A, F, t(learn ? "sim.learn_title" : "sim.title"), learn ? t("sim.learn_p") : ""));
      var form = el("form", "quiz");
      form.id = "simform";
      form.action = "#";
      form.setAttribute("data-pager", "");
      form.setAttribute("data-store", "sim:" + A.id);
      form.setAttribute("data-mode", learn ? "learn" : "exam");
      form.setAttribute("data-confirm", t("sim.confirm"));
      form.setAttribute("data-t-qn", t("sim.question"));
      form.setAttribute("data-t-right", t("result.right"));
      form.setAttribute("data-t-wrong", t("result.wrong"));
      var bar = el("div", "qbar"), cnt = el("span", "qcount");
      cnt.setAttribute("data-qcount", "");
      cnt.hidden = true;
      var pos = el("b", null, "1");
      pos.setAttribute("data-qpos", "");
      cnt.appendChild(pos);
      cnt.appendChild(el("span", "qof", "/ " + total));
      bar.appendChild(cnt);
      var strip = el("div", "qstrip");
      strip.setAttribute("data-qstrip", "");
      strip.hidden = true;
      strip.setAttribute("aria-hidden", "true");
      bar.appendChild(strip);
      if (!learn) {
        var tm = el("div", "timer");
        tm.id = "timer";
        tm.setAttribute("data-deadline", String(A.dl));
        tm.setAttribute("aria-live", "off");
        tm.appendChild(el("span", "muted", t("sim.time_left")));
        tm.appendChild(doc.createTextNode(" "));
        tm.appendChild(el("strong", null, A.min + ":00"));
        bar.appendChild(tm);
      }
      form.appendChild(bar);
      A.ids.forEach(function (id, n) {
        var q = byId[id], fs = el("fieldset", "q");
        fs.id = id;
        fs.setAttribute("data-qitem", "");
        var lg = el("legend");
        lg.appendChild(el("span", "qn", fmt(t("sim.question"), n + 1, total)));
        fs.appendChild(lg);
        if (q.s) fs.appendChild(tagLang(el("p", "scenario", q.s), q.lang));
        fs.appendChild(tagLang(el("p", "stem", q.q), q.lang));
        if (q.w) {
          var correction = el("p", "notice warn");
          correction.appendChild(tagLang(el("span", null, q.ec), q.lang));
          fs.appendChild(correction);
          // The pager restores unfinished selections by input value. Keep
          // them visible but read-only, without offering a new answer.
          fs.setAttribute("data-ungraded", "");
          var historyOptions = el("div", "opts-in");
          q.opts.forEach(function (option) {
            var label = tagLang(el("label", "opt"), q.lang), input = el("input");
            input.type = q.m ? "checkbox" : "radio";
            input.disabled = true;
            input.name = "q_" + id;
            input.value = option[0];
            label.append(input, doc.createTextNode(" " + option[1]));
            historyOptions.appendChild(label);
          });
          fs.appendChild(historyOptions);
          form.appendChild(fs);
          return;
        }
        fs.appendChild(el("p", "muted small pick", q.f ? t("quiz.fill_hint") : q.m ? fmt(t("sim.pick_many"), q.a.length) : t("sim.pick_one")));
        var opts = el("div", q.f ? "opts-in fillopts" : "opts-in");
        // Backups and old attempts must not hide, duplicate or invent choices.
        var validOptions = q.opts.map(function (o) { return o[0]; });
        var order = sameSet(A.ord[id], validOptions) ? A.ord[id] : validOptions;
        order.forEach(function (oid) {
          var lab = tagLang(el("label", "opt" + (learn && q.a.indexOf(oid) >= 0 ? " right" : "")), q.lang);
          var inp = el("input");
          inp.type = q.m ? "checkbox" : "radio";
          inp.name = "q_" + id;
          inp.value = oid;
          if (q.f) { inp.setAttribute("data-text", optText(q, oid)); inp.tabIndex = -1; }
          lab.appendChild(inp);
          lab.appendChild(doc.createTextNode(" "));
          lab.appendChild(el("span", null, optText(q, oid)));
          opts.appendChild(lab);
        });
        if (q.f) {
          // Typed answer: a text box with the options as autocomplete list;
          // app.js ticks the hidden option the text matches.
          var box = el("div", "fillbox"), fin = el("input", "fillin"), dl = el("datalist");
          box.setAttribute("data-fill", "");
          if (q.fc) box.setAttribute("data-fold", "");
          fin.type = "text";
          fin.name = "t_" + id;
          fin.maxLength = 200;
          fin.dir = "ltr";
          fin.autocomplete = "off";
          fin.spellcheck = false;
          fin.setAttribute("autocapitalize", "off");
          fin.setAttribute("aria-label", t("quiz.fill_label"));
          dl.id = "dl_" + id;
          fin.setAttribute("list", dl.id);
          order.forEach(function (oid) {
            var op = el("option");
            op.value = optText(q, oid);
            dl.appendChild(op);
          });
          box.appendChild(fin);
          box.appendChild(dl);
          if (learn) (q.acc || []).forEach(function (a) { var d = el("data"); d.value = a; d.setAttribute("data-acc", ""); d.hidden = true; box.appendChild(d); });
          opts.hidden = true;
          box.appendChild(opts);
          fs.appendChild(box);
        } else fs.appendChild(opts);
        if (learn) {
          var unsure = el("button", "btn small ghost", t("adapt.unsure"));
          unsure.type = "button";
          A.unsure = A.unsure || [];
          function paintConfidence() {
            var selected = A.unsure.includes(id);
            unsure.setAttribute("aria-pressed", String(selected));
            unsure.classList.toggle("ghost", !selected);
            unsure.textContent = (selected ? "✓ " : "") + t("adapt.unsure");
          }
          paintConfidence();
          unsure.addEventListener("click", function () {
            if (!refreshAttempt()) return;
            if (A.unsure.includes(id)) A.unsure = A.unsure.filter(function (x) { return x !== id; });
            else A.unsure.push(id);
            if (save()) persisted = true;
            else if (store) { window.alert(t("static.nostore_h")); return; }
            paintConfidence();
          });
          fs.appendChild(unsure);
          var det = el("details", "reveal");
          det.setAttribute("data-reveal", "");
          det.appendChild(el("summary", null, t("sim.show_answer")));
          var ex = el("div", "explain"), vl = el("p", "verdict-line");
          vl.setAttribute("data-verdict", "");
          vl.hidden = true;
          ex.appendChild(vl);
          var ans = el("p");
          ans.appendChild(el("b", null, t("sim.answer_is")));
          q.opts.forEach(function (o) {
            if (q.a.indexOf(o[0]) < 0) return;
            ans.appendChild(doc.createTextNode(" "));
            ans.appendChild(tagLang(el("span", "ans", o[1]), q.lang));
          });
          ex.appendChild(ans);
          ex.appendChild(tagLang(el("p", null, q.ec), q.lang));
          if (q.ew) {
            var ul = tagLang(el("ul", "small"), q.lang);
            q.opts.forEach(function (o) { if (q.ew[o[0]]) ul.appendChild(el("li", null, o[1] + ": " + q.ew[o[0]])); });
            ex.appendChild(ul);
          }
          ex.appendChild(sources(q));
          det.appendChild(ex);
          fs.appendChild(det);
        }
        form.appendChild(fs);
      });
      var ctl = doc.getElementById(learn ? "tpl-quizctl-learn" : "tpl-quizctl-exam");
      if (ctl) form.appendChild(ctl.content.cloneNode(true));
      var sub = el("div", "qsubmit");
      sub.setAttribute("data-qsubmit", "");
      sub.appendChild(el("button", "btn", t(learn ? "sim.learn_submit" : "sim.submit")));
      form.appendChild(sub);
      body.appendChild(form);
      if (window.OCA) {
        window.OCA.pager(form);
        window.OCA.sim(form);
      }
      form.addEventListener("submit", function (ev) {
        if (ev.defaultPrevented) return;
        ev.preventDefault();
        if (!refreshAttempt()) return;
        var ans = {}, typed = [], c = 0;
        A.ids.forEach(function (id) {
          var q = byId[id], v = [];
          form.querySelectorAll('input[name="q_' + id + '"]:checked').forEach(function (x) { v.push(x.value); });
          var ti = form.querySelector('input[name="t_' + id + '"]');
          if (q.w) {
            // Keep historical selections separate from answers that earn XP.
            if (v.length) {
              A.archived = A.archived || {};
              A.archived[id] = v;
            }
            return;
          }
          if (!v.length && ti && q.f) {
            // Accepted spellings that are not option texts (same rule as the server).
            var norm = function (s) { s = String(s).trim().split(/\s+/).join(" "); return q.fc ? s.toLowerCase() : s; };
            var tv = norm(ti.value);
            if (tv && (q.acc || []).some(function (a) { return norm(a) === tv; })) v = q.a.slice(0, 1);
            // Credit a real typed attempt, without storing arbitrary input.
            else if (tv) typed.push(id);
          }
          if (v.length) ans[id] = v;
          if (sameSet(v, q.a)) c++;
        });
        A.ans = ans;
        if (typed.length) A.typed = typed;
        A.c = c;
        A.n = A.ids.filter(function (id) { return !byId[id].w; }).length;
        A.fin = Date.now();
        A.late = !!(A.dl && A.fin > A.dl + 60e3);
        P.review = P.review || {};
        P.review[A.e] = reviewState(F, P);
        P.last = { e: A.e, ts: A.fin };
        var saved = save();
        if (saved) {
          try { store.removeItem("oca:sim:" + A.id); } catch (e) { /* storage off */ }
        }
        showResult(F, byId, A);
        if (!saved) body.prepend(el("p", "notice err", t("static.nostore_h")));
        window.scrollTo({ top: 0, behavior: "instant" });
        var resultTitle = body.querySelector("h1");
        resultTitle.tabIndex = -1;
        resultTitle.focus({ preventScroll: true });
      });
    }

    function showResult(F, byId, A) {
      var ex = F.exam, total = A.ids.length, gradable = A.n === undefined ? total : A.n, c = A.c || 0, ans = A.ans || {};
      var score = Math.round(ex.min + (gradable ? c / gradable : 0) * (ex.max - ex.min)), passed = score >= ex.pass;
      body.textContent = "";
      var h1 = el("h1", null, t("result.title") + " ");
      h1.appendChild(el("span", A.m === "learn" ? "tag brand" : "tag", t(A.focus ? "adapt." + A.focus : A.m === "learn" ? "sim.mode_learn" : "sim.mode_exam")));
      body.appendChild(h1);
      if (A.focus) {
        body.appendChild(el("p", "score", fmt(t("result.score"), c, gradable, pct(c, gradable))));
        body.appendChild(el("p", "muted", t("adapt.note")));
      } else if (A.n === 0 && total > 0) {
        var withdrawn = A.ids.map(function (id) { return byId[id]; }).find(function (q) { return q && q.w; });
        if (withdrawn) body.appendChild(tagLang(el("p", "notice warn", withdrawn.ec), withdrawn.lang));
      } else {
        var sec = el("section", "verdict " + (passed ? "pass" : "fail")), vs = el("div", "vscore");
        vs.appendChild(el("span", "big", score + (ex.pct ? "%" : "")));
        vs.appendChild(el("span", "muted", ex.pct ? t("result.scale_pct") : fmt(t("result.scale"), ex.min, ex.max)));
        sec.appendChild(vs);
        var right = el("div"), vline = el("p", "vline");
        vline.appendChild(el("strong", null, t(passed ? "result.pass" : "result.fail")));
        vline.appendChild(doc.createTextNode(" · " + fmt(t(ex.pct ? "result.pass_mark_pct" : "result.pass_mark"), ex.pass) + (ex.passEst ? " (" + t("result.estimate") + ")" : "")));
        right.appendChild(vline);
        right.appendChild(el("p", "score", fmt(t("result.score"), c, gradable, pct(c, gradable)) + " · " + fmt(t("result.wrong_n"), gradable - c)));
        var tg = el("p", "target");
        tg.appendChild(icon("target"));
        tg.appendChild(doc.createTextNode(" " + fmt(t(ex.pct ? "result.target_pct" : "result.target"), ex.target)));
        if (score >= ex.target) { tg.appendChild(doc.createTextNode(" ")); tg.appendChild(el("b", null, t("result.target_met"))); }
        right.appendChild(tg);
        right.appendChild(el("p", "muted small", t(c === gradable ? "adapt.note" : "guide.score")));
        sec.appendChild(right);
        body.appendChild(sec);
        if (A.late) body.appendChild(el("p", "notice warn", t("result.late")));
        var scoring = el("details", "score-help");
        scoring.append(el("summary", null, t("exam.sim_pass")), el("p", null, t("result.target_why") + " " + t("result.scale_note")));
        body.appendChild(scoring);
      }
      function related(q) {
        if (!F.lessons) return;
        return (q.oids || []).map(function (oid) { return F.lessons[oid]; }).find(Boolean) || F.lessons[q.o];
      }
      // Prioritize actual mistakes over blanks, then the most frequent gaps.
      var gaps = new Map();
      A.ids.forEach(function (id) {
        var q = byId[id], lesson = related(q);
        if (q.w || !lesson || sameSet(ans[id], q.a)) return;
        var gap = gaps.get(lesson[1]) || { lesson: lesson, misses: 0, count: 0 };
        gap.count++;
        if (ans[id]?.length || A.typed?.includes(id)) gap.misses++;
        gaps.set(lesson[1], gap);
      });
      if (gaps.size) {
        var links = el("section", "study-recommendations");
        links.appendChild(el("h2", null, t("adapt.lesson")));
        Array.from(gaps.values()).sort(function (a, b) { return b.misses - a.misses || b.count - a.count; })
          .slice(0, 3).forEach(function (gap) {
            var link = linkTo(gap.lesson[0], gap.lesson[1], "textlink");
            link.prepend(icon("book"));
            links.appendChild(link);
          });
        body.appendChild(links);
      }
      var reviewLink = el("a", "btn", t(A.focus ? "adapt.again" : "adapt.title"));
      reviewLink.href = "?mode=review";
      body.appendChild(reviewLink);

      body.appendChild(el("h2", null, t("result.by_domain")));
      var tbl = el("table", "domains"), tb = el("tbody"), per = {};
      A.ids.forEach(function (id) {
        var q = byId[id], d = q && q.d;
        if (!q || q.w || !d) return;
        per[d] = per[d] || [0, 0];
        per[d][1]++;
        if (sameSet(ans[id], q.a)) per[d][0]++;
      });
      ex.domains.forEach(function (d) {
        var x = per[d.id];
        if (!x || !x[1]) return;
        var p2 = Math.round(100 * x[0] / x[1]), tr2 = el("tr"), th = el("th", null, d.name);
        th.scope = "row";
        tr2.appendChild(th);
        tr2.appendChild(el("td", "num", x[0] + "/" + x[1]));
        var bc = el("td", "barcell"), m = el("meter", null, p2 + "%");
        m.min = 0; m.max = 100; m.low = 60; m.high = 80; m.optimum = 100; m.value = p2;
        bc.appendChild(m);
        tr2.appendChild(bc);
        tr2.appendChild(el("td", "num", p2 + "%"));
        tb.appendChild(tr2);
      });
      tbl.appendChild(tb);
      body.appendChild(tbl);

      var again = el("form", "again");
      again.method = "get";
      again.action = location.pathname;
      [["exam", "btn", "sim.start_exam"], ["learn", "btn ghost", "sim.start_learn"]].forEach(function (b) {
        var bt = el("button", b[1], t(b[2]));
        bt.name = "mode";
        bt.value = b[0];
        again.appendChild(bt);
      });
      body.appendChild(again);

      body.appendChild(el("h2", null, t("result.review")));
      var wrong = gradable - c;
      if (wrong) {
        var rf = el("p", "reviewfilter");
        [["#review-wrong", "result.only_wrong"], ["#review-all", "result.show_all"]].forEach(function (x) {
          var a = el("a", "btn ghost small", t(x[1]));
          a.href = x[0];
          rf.appendChild(a);
          rf.appendChild(doc.createTextNode(" "));
        });
        body.appendChild(rf);
      }
      var outer = el("div", "review-wrap"), list = el("div", "review-list");
      outer.id = "review-wrong";
      list.id = "review-all";
      var repo = root.getAttribute("data-repo");
      A.ids.forEach(function (id, n) {
        var q = byId[id], picked = ans[id] || (q.w && A.archived?.[id]) || [], ok = !q.w && sameSet(picked, q.a);
        var art = el("article", "q review " + (q.w ? "ungraded" : ok ? "right" : "wrong"));
        art.id = id;
        var qn = el("p", "qn", fmt(t("sim.question"), n + 1, total) + " · ");
        if (!q.w) qn.appendChild(el("strong", null, t(ok ? "result.right" : "result.wrong")));
        qn.appendChild(doc.createTextNode(" "));
        qn.appendChild(el("span", "oid", (q.oids || []).join(" ")));
        art.appendChild(qn);
        if (q.s) art.appendChild(tagLang(el("p", "scenario", q.s), q.lang));
        art.appendChild(tagLang(el("p", "stem", q.q), q.lang));
        var ul = tagLang(el("ul", "opts"), q.lang);
        q.opts.forEach(function (o) {
          var isA = !q.w && q.a.indexOf(o[0]) >= 0, isP = picked.indexOf(o[0]) >= 0;
          var pickClass = isP ? (q.w ? "is-picked is-ungraded" : "is-picked") : "";
          var marker = isA ? "✓" : (isP ? (q.w ? "•" : "✗") : "");
          var li = el("li", (isA ? "is-answer " : "") + pickClass);
          li.appendChild(el("span", "mark-col", marker));
          li.appendChild(doc.createTextNode(" " + o[1] + " "));
          if (isP) {
            var em = el("em", "muted", "(" + t("result.your_answer") + ")");
            if (q.lang !== pageLang) { em.lang = html.lang; em.dir = html.dir; }
            li.appendChild(em);
          }
          ul.appendChild(li);
        });
        art.appendChild(ul);
        if (!picked.length && !A.typed?.includes(id)) art.appendChild(el("p", "muted", t("result.your_answer") + ": " + t("result.none")));
        var exp = el("div", "explain");
        if (q.w) {
          exp.appendChild(tagLang(el("p", "notice warn", q.ec), q.lang));
        } else {
          exp.appendChild(tagLang(el("p", null, q.ec), q.lang));
        }
        if (q.ew && !q.w) {
          exp.appendChild(el("p", "muted small", t("result.why_wrong")));
          var wl = tagLang(el("ul", "small"), q.lang);
          q.opts.forEach(function (o) { if (q.ew[o[0]]) wl.appendChild(el("li", null, o[1] + ": " + q.ew[o[0]])); });
          exp.appendChild(wl);
        }
        var lesson = !q.w && !ok && related(q);
        if (lesson) {
          var link = el("a", "textlink", t("adapt.lesson") + " · " + lesson[0]);
          link.href = lesson[1];
          exp.appendChild(link);
        }
        exp.appendChild(sources(q));
        art.appendChild(exp);
        if (/^https:\/\/github\.com\/[\w.-]+\/[\w.-]+$/.test(repo || "")) {
          var rep = el("details", "report");
          rep.appendChild(el("summary", null, t("report.summary")));
          rep.appendChild(el("p", "muted small", t("static.report_p")));
          var go = el("a", "btn small", t("static.report_go"));
          go.href = repo + "/issues/new?title=" + encodeURIComponent("Question " + id) +
            "&body=" + encodeURIComponent("Question: " + id + "\nExam: " + A.e + "\nLanguage: " + (q.lang || "en") + "\n\nWhat is wrong:\n");
          go.rel = "noopener noreferrer";
          go.target = "_blank";
          rep.appendChild(go);
          art.appendChild(rep);
        }
        list.appendChild(art);
      });
      outer.appendChild(list);
      body.appendChild(outer);
    }
  }
})();
