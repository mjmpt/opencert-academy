// OpenCert Academy: the only script on the site. Everything works without it;
// it adds the simulation countdown, a confirm step before submitting, a
// disabled "Create account" button until the agreement is accepted, live
// password rule ticks, and a few comforts: the course outline scrolls to the current lesson, and open
// menus close on an outside click or Escape.
(function () {
  "use strict";

  var outline = document.querySelector(".outline");
  var current = outline && outline.querySelector('[aria-current="page"]');
  // On narrow screens the outline sits above the lesson: start it closed.
  if (outline && window.matchMedia("(max-width: 1000px)").matches) outline.open = false;
  if (current && outline.open && outline.scrollHeight > outline.clientHeight) {
    outline.scrollTop = current.offsetTop - outline.clientHeight / 3;
  }

  // Certification paths: redraw the map as soon as a choice changes (the
  // "Show path" button does the same without JavaScript).
  document.querySelectorAll("form[data-autosubmit] select").forEach(function (s) {
    s.addEventListener("change", function () { s.form.submit(); });
  });

  var menus = document.querySelectorAll("details.langmenu");
  document.addEventListener("click", function (ev) {
    menus.forEach(function (d) { if (d.open && !d.contains(ev.target)) d.open = false; });
  });
  document.addEventListener("keydown", function (ev) {
    if (ev.key === "Escape") menus.forEach(function (d) { d.open = false; });
  });

  // Consent forms (sign-up, re-acceptance): the submit button stays disabled
  // until every agreement box is ticked. Without JavaScript the button works
  // and the server refuses a form without acceptance.
  document.querySelectorAll("form[data-consent]").forEach(function (cf) {
    var boxes = cf.querySelectorAll("input[data-consent-box]");
    var btn = cf.querySelector("[data-consent-submit]");
    if (!btn || !boxes.length) return;
    var sync = function () {
      var ok = true;
      boxes.forEach(function (b) { if (!b.checked) ok = false; });
      btn.disabled = !ok;
    };
    boxes.forEach(function (b) { b.addEventListener("change", sync); });
    sync();
  });

  // Password rules: tick each rule as it is met while the user types. The
  // server applies the same rules (auth.FailedRules); this is only guidance.
  var pwTests = {
    length: function (v) { return Array.from(v).length >= 12; },
    letter: function (v) { return /\p{L}/u.test(v); },
    digit: function (v) { return /\p{Nd}/u.test(v); },
    symbol: function (v) { return /[\p{P}\p{S}\p{Zs}]/u.test(v); }
  };
  document.querySelectorAll("input[data-pwcheck]").forEach(function (inp) {
    var list = document.getElementById(inp.getAttribute("aria-describedby"));
    if (!list) return;
    var update = function () {
      var v = inp.value;
      list.querySelectorAll("li[data-rule]").forEach(function (li) {
        var t = pwTests[li.getAttribute("data-rule")];
        var ok = t ? t(v) : true;
        li.classList.toggle("ok", ok);
        li.classList.toggle("bad", !ok && v.length > 0);
      });
    };
    inp.addEventListener("input", update);
    update();
  });

  // ---------- one question per screen ----------
  // Simulations (a form) and checkpoint quizzes (no form) carry data-pager.
  // Each question is a [data-qitem]; the pager shows one at a time with
  // Previous/Next, a thin strip with one cell per question, a question map,
  // keyboard keys and, where answers are known on the page (learning mode,
  // checkpoint quizzes), a "Check answer" step that opens the explanation at
  // the bottom of the question and locks the choice. A simulation keeps its
  // answers, flags and position in localStorage, so a reload loses nothing.
  // Saved in localStorage so a closed tab or a browser restart loses nothing;
  // cleared on submit, and entries older than two days are dropped.
  var storePrefix = "oca:";
  var store = null;
  try { store = window.localStorage; } catch (e) { store = null; }
  if (store) {
    try {
      for (var si = store.length - 1; si >= 0; si--) {
        var sk = store.key(si);
        if (sk && sk.indexOf(storePrefix + "sim:") === 0) {
          var sv = null;
          try { sv = JSON.parse(store.getItem(sk)); } catch (e) { sv = null; }
          if (!sv || !sv.t || Date.now() - sv.t > 2 * 864e5) store.removeItem(sk);
        }
      }
    } catch (e) { /* storage off */ }
  }
  var fmt = function (s, a, b) {
    var v = [a, b], i = 0;
    return s.replace(/%d/g, function () { return String(v[i++]); });
  };
  var clearStore = function (el) {
    var k = el && el.getAttribute("data-store");
    if (k && store) { try { store.removeItem(storePrefix + k); } catch (e) { /* storage off */ } }
  };
  var pagers = [];

  // initPager turns one [data-pager] element into the pager. The static site
  // builds its practice exams in the browser and calls it (window.OCA.pager)
  // once the questions are on the page.
  var initPager = function (root) {
    var items = Array.prototype.slice.call(root.querySelectorAll("[data-qitem]"));
    if (!items.length) return;
    var q = function (sel) { return root.querySelector(sel); };
    var mode = root.getAttribute("data-mode");
    var checks = mode !== "exam";
    var key = root.getAttribute("data-store");
    key = key ? storePrefix + key : null;
    var ctl = q("[data-qctl]"), nav = q("[data-qnav]"), grid = q("[data-qgrid]"), strip = q("[data-qstrip]");
    var count = q("[data-qcount]"), pos = q("[data-qpos]"), doneOut = q("[data-qdone]");
    var prev = q("[data-prev]"), next = q("[data-next]"), check = q("[data-check]"), flag = q("[data-flag]");
    var finish = q("[data-finish]"), fallback = q("[data-qsubmit]");
    var tqn = root.getAttribute("data-t-qn") || "%d / %d";
    var tRight = root.getAttribute("data-t-right") || "", tWrong = root.getAttribute("data-t-wrong") || "";
    var rtl = document.documentElement.dir === "rtl";
    var ids = items.map(function (it, n) { return it.id || "q" + n; });
    var flags = {}, shown = {}, cur = 0, restoring = false;
    var cells = [], btns = [];

    root.classList.add("paged");
    [ctl, nav, count, strip].forEach(function (el) { if (el) el.hidden = false; });
    if (fallback) fallback.hidden = true;

    items.forEach(function (it, n) {
      it.setAttribute("tabindex", "-1");
      if (strip) { var c = document.createElement("i"); strip.appendChild(c); cells.push(c); }
      if (grid) {
        var b = document.createElement("button");
        b.type = "button";
        b.textContent = String(n + 1);
        b.setAttribute("aria-label", fmt(tqn, n + 1, items.length));
        b.addEventListener("click", function () { if (nav) nav.open = false; go(n, true); });
        grid.appendChild(b);
        btns.push(b);
      }
    });

    var options = function (it) { return it.querySelectorAll("input[type=radio], input[type=checkbox]"); };
    var fillIn = function (it) { return it.querySelector("input.fillin"); };
    var typed = function (it) { var f = fillIn(it); return f ? f.value.trim() : ""; };
    var answered = function (it) { return !!it.querySelector("input:checked") || typed(it) !== ""; };
    // true, false, or null when nothing was picked. The right options carry
    // class "right" only where the page already shows the answer.
    var verdict = function (it) {
      var ok = true, any = false;
      options(it).forEach(function (inp) {
        var right = !!(inp.closest("label") && inp.closest("label").classList.contains("right"));
        if (inp.checked) any = true;
        if (right !== inp.checked) ok = false;
      });
      if (!any && typed(it) !== "") return false; // typed text that matches nothing
      return any ? ok : null;
    };
    // Typed answers: the text box ticks the hidden option it matches (same
    // rule as the server: trimmed, inner spaces collapsed, case kept unless
    // the item folds case). Accepted spellings tick the right option.
    items.forEach(function (it) {
      var box = it.querySelector("[data-fill]"), f = fillIn(it);
      if (!box || !f) return;
      var fold = box.hasAttribute("data-fold");
      var norm = function (s) { s = String(s).trim().split(/\s+/).join(" "); return fold ? s.toLowerCase() : s; };
      var sync = function () {
        var t = norm(f.value), hit = null;
        options(it).forEach(function (o) { if (t && norm(o.getAttribute("data-text") || "") === t) hit = o; });
        if (!hit && t) {
          box.querySelectorAll("[data-acc]").forEach(function (d) {
            if (norm(d.getAttribute("value") || "") === t) hit = box.querySelector("label.right input");
          });
        }
        options(it).forEach(function (o) { o.checked = o === hit; });
      };
      f.addEventListener("input", function () { sync(); paint(); save(); });
      f.addEventListener("change", sync);
      f.addEventListener("keydown", function (ev) {
        if (ev.key !== "Enter" || ev.isComposing) return;
        ev.preventDefault(); // never submit the whole form from a text box
        sync();
        forward();
      });
      it._fillSync = sync;
    });

    var save = function () {
      if (!key || !store || restoring) return;
      var a = {}, tx = {};
      items.forEach(function (it, k) {
        var v = [];
        it.querySelectorAll("input:checked").forEach(function (x) { v.push(x.value); });
        if (v.length) a[ids[k]] = v;
        if (typed(it)) tx[ids[k]] = fillIn(it).value.slice(0, 200);
      });
      try { store.setItem(key, JSON.stringify({ t: Date.now(), i: cur, a: a, x: tx, f: flags, r: shown })); } catch (e) { /* storage off */ }
    };

    var paint = function () {
      var n = 0;
      items.forEach(function (it, k) {
        var a = answered(it);
        if (a) n++;
        var st = shown[ids[k]] ? (it.classList.contains("is-right") ? "ok" : it.classList.contains("is-wrong") ? "bad" : "seen") : (a ? "ans" : "");
        var cls = [st, flags[ids[k]] ? "flag" : "", k === cur ? "cur" : ""].join(" ").trim();
        if (cells[k]) cells[k].className = cls;
        if (btns[k]) {
          btns[k].className = cls;
          if (k === cur) btns[k].setAttribute("aria-current", "step"); else btns[k].removeAttribute("aria-current");
        }
      });
      if (doneOut) doneOut.textContent = n + " / " + items.length;
    };

    // Small celebration on a correct answer: colored dots burst from the
    // question box. Skipped under reduced motion. Pure DOM, no assets.
    var burst = function (host) {
      if (!host || window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
      var colors = ["#1d4ed8", "#0284c7", "#0d9488", "#15803d"];
      for (var bi = 0; bi < 14; bi++) {
        var bit = document.createElement("span");
        bit.className = "burst-bit";
        bit.setAttribute("aria-hidden", "true");
        var ang = (Math.PI * 2 * bi) / 14, dist = 42 + Math.random() * 40;
        bit.style.setProperty("--dx", Math.cos(ang) * dist + "px");
        bit.style.setProperty("--dy", Math.sin(ang) * dist + "px");
        bit.style.background = colors[bi % colors.length];
        bit.style.left = "55%";
        bit.style.top = "42%";
        host.appendChild(bit);
        window.setTimeout(function (el) { el.remove(); }, 800, bit);
      }
    };

    var reveal = function (k) {
      var it = items[k], d = it.querySelector("[data-reveal]");
      shown[ids[k]] = 1;
      if (d) d.open = true;
      it.classList.add("checked");
      if (fillIn(it)) fillIn(it).readOnly = true;
      var v = verdict(it), line = it.querySelector("[data-verdict]");
      it.classList.toggle("is-right", v === true);
      it.classList.toggle("is-wrong", v === false);
      if (line) {
        line.hidden = v === null;
        line.textContent = v ? tRight : tWrong;
        line.className = "verdict-line " + (v ? "ok" : "bad");
      }
      if (v === true) burst(it);
      if (k === cur) go(k, false);
      paint();
      save();
    };

    var go = function (n, focus) {
      if (n < 0 || n >= items.length) return;
      cur = n;
      items.forEach(function (it, k) { it.classList.toggle("is-current", k === n); });
      if (pos) pos.textContent = String(n + 1);
      var last = n === items.length - 1, done = !!shown[ids[n]];
      if (prev) prev.disabled = n === 0;
      if (check) check.hidden = done;
      if (next) {
        next.hidden = last;
        next.classList.toggle("ghost", !!check && !done);
      }
      if (finish) finish.hidden = !last;
      if (flag) flag.setAttribute("aria-pressed", flags[ids[n]] ? "true" : "false");
      paint();
      save();
      if (focus) {
        var top = root.getBoundingClientRect().top;
        if (top < 0 || top > window.innerHeight * 0.6) root.scrollIntoView({ block: "start" });
        items[n].focus({ preventScroll: true });
      }
    };

    var forward = function () {
      if (checks && check && !shown[ids[cur]]) { reveal(cur); return; }
      if (cur < items.length - 1) go(cur + 1, true);
      else if (finish) finish.click();
    };

    if (prev) prev.addEventListener("click", function () { go(cur - 1, true); });
    if (next) next.addEventListener("click", function () { go(cur + 1, true); });
    if (check) check.addEventListener("click", function () { reveal(cur); });
    if (flag) flag.addEventListener("click", function () {
      if (flags[ids[cur]]) delete flags[ids[cur]]; else flags[ids[cur]] = 1;
      go(cur, false);
    });
    root.addEventListener("change", function () { paint(); save(); });
    // A checked question keeps its answer: clicks on its options do nothing.
    root.addEventListener("click", function (ev) {
      var it = ev.target.closest && ev.target.closest("[data-qitem]");
      if (it && shown[ids[items.indexOf(it)]] && ev.target.closest("label")) ev.preventDefault();
    });
    // Each question's own "show answer" summary works too (it is hidden in
    // the pager, but stays usable for anyone who reaches it).
    items.forEach(function (it, k) {
      var d = it.querySelector("[data-reveal]");
      if (d) d.addEventListener("toggle", function () { if (d.open && !shown[ids[k]]) reveal(k); });
    });

    // Restore a saved simulation.
    if (key && store) {
      var s = null;
      try { s = JSON.parse(store.getItem(key) || "null"); } catch (e) { s = null; }
      if (s) {
        restoring = true;
        items.forEach(function (it, k) {
          var v = (s.a || {})[ids[k]];
          if (v) options(it).forEach(function (x) { x.checked = v.indexOf(x.value) >= 0; });
          var tv = (s.x || {})[ids[k]];
          if (tv && fillIn(it)) { fillIn(it).value = String(tv).slice(0, 200); if (it._fillSync) it._fillSync(); }
        });
        flags = s.f || {};
        cur = Math.min(Math.max(0, parseInt(s.i, 10) || 0), items.length - 1);
        Object.keys(s.r || {}).forEach(function (id) { var k = ids.indexOf(id); if (k >= 0) reveal(k); });
        restoring = false;
      }
    }
    go(cur, false);

    pagers.push({
      root: root,
      onScreen: function () {
        var r = root.getBoundingClientRect();
        return r.top < window.innerHeight && r.bottom > 0;
      },
      key: function (ev) {
        var k = ev.key, t = ev.target, tag = t && t.tagName;
        var choice = tag === "INPUT" && (t.type === "radio" || t.type === "checkbox");
        if (k === "Enter") {
          if (tag === "BUTTON" || tag === "A" || tag === "SUMMARY") return false;
          forward();
          return true;
        }
        if (k === "ArrowRight" || k === "ArrowLeft") {
          var fwd = (k === "ArrowRight") !== rtl;
          go(cur + (fwd ? 1 : -1), true);
          return true;
        }
        if (choice && (k === "ArrowUp" || k === "ArrowDown")) return false;
        var opts = options(items[cur]), idx = -1;
        if (/^[1-9]$/.test(k)) idx = parseInt(k, 10) - 1;
        else if (/^[a-z]$/i.test(k)) idx = k.toLowerCase().charCodeAt(0) - 97;
        if (flag && (k === "f" || k === "F") && opts.length < 6) { flag.click(); return true; }
        if (fillIn(items[cur])) {
          // Typed items take no letter keys: any key starts typing instead.
          if (k.length === 1 && !shown[ids[cur]]) fillIn(items[cur]).focus();
          return false;
        }
        if (idx >= 0 && idx < opts.length) {
          if (!shown[ids[cur]]) {
            var o = opts[idx];
            o.checked = o.type === "radio" ? true : !o.checked;
            o.dispatchEvent(new Event("change", { bubbles: true }));
          }
          return true;
        }
        return false;
      }
    });
  };
  document.querySelectorAll("[data-pager]").forEach(initPager);

  document.addEventListener("keydown", function (ev) {
    if (!pagers.length) return;
    if (ev.altKey || ev.ctrlKey || ev.metaKey || ev.isComposing) return;
    var t = ev.target, tag = t && t.tagName;
    if (tag === "TEXTAREA" || tag === "SELECT" || (t && t.isContentEditable)) return;
    if (tag === "INPUT" && t.type !== "radio" && t.type !== "checkbox") return;
    for (var i = 0; i < pagers.length; i++) {
      if (pagers[i].onScreen() && pagers[i].key(ev)) { ev.preventDefault(); return; }
    }
  });

  // ---------- lesson: section list and reading progress ----------
  var prose = document.querySelector(".lesson .prose");
  var toc = document.querySelector("[data-ltoc]");
  if (prose && toc) {
    var heads = prose.querySelectorAll(":scope > h2");
    var links = [];
    if (heads.length > 2) {
      var tocList = toc.querySelector("ol");
      heads.forEach(function (h, n) {
        if (!h.id) h.id = "s" + (n + 1);
        var li = document.createElement("li"), a = document.createElement("a");
        a.href = "#" + h.id;
        a.textContent = h.textContent;
        li.appendChild(a);
        tocList.appendChild(li);
        links.push(a);
      });
      toc.hidden = false;
      if ("IntersectionObserver" in window) {
        var io = new IntersectionObserver(function (entries) {
          entries.forEach(function (en) {
            if (!en.isIntersecting) return;
            var n = Array.prototype.indexOf.call(heads, en.target);
            links.forEach(function (a, k) { if (k === n) a.setAttribute("aria-current", "location"); else a.removeAttribute("aria-current"); });
          });
        }, { rootMargin: "-15% 0px -70% 0px" });
        heads.forEach(function (h) { io.observe(h); });
      }
    }
  }
  // The bar follows the lesson text itself, not the quiz and links below it.
  var readbar = document.querySelector("[data-readbar]");
  var article = prose || document.querySelector("article.lesson");
  if (readbar && article) {
    readbar.hidden = false;
    var readUpd = function () {
      var r = article.getBoundingClientRect(), total = r.height - window.innerHeight;
      var v = total > 0 ? Math.min(1, Math.max(0, -r.top / total)) : 1;
      readbar.value = Math.round(v * 1000);
    };
    window.addEventListener("scroll", readUpd, { passive: true });
    window.addEventListener("resize", readUpd);
    readUpd();
  }

  // ---------- simulation: confirm, countdown ----------
  // initSim adds both to the simulation form. On the static site the form
  // is built in the browser, which calls it (window.OCA.sim) afterwards.
  var initSim = function (form) {
    var timer = document.getElementById("timer");
    var submitted = false;
    form.addEventListener("submit", function (ev) {
      if (submitted) return;
      var msg = form.getAttribute("data-confirm");
      var total = form.querySelectorAll("fieldset.q").length;
      var answered = 0;
      form.querySelectorAll("fieldset.q").forEach(function (fs) {
        var ft = fs.querySelector("input.fillin");
        if (fs.querySelector("input:checked") || (ft && ft.value.trim())) answered++;
      });
      if (answered < total && msg && !window.confirm(msg)) {
        ev.preventDefault();
        return;
      }
      submitted = true;
      clearStore(form);
    });
    if (!timer) return;
    var deadline = parseInt(timer.getAttribute("data-deadline"), 10);
    var out = timer.querySelector("strong");
    var tick = function () {
      var left = Math.max(0, Math.round((deadline - Date.now()) / 1000));
      var h = Math.floor(left / 3600), m = Math.floor((left % 3600) / 60), s = left % 60;
      out.textContent = (h ? h + ":" + String(m).padStart(2, "0") : m) + ":" + String(s).padStart(2, "0");
      timer.classList.toggle("low", left <= 300);
      if (left === 0 && !submitted) {
        submitted = true;
        clearStore(form);
        // requestSubmit fires the submit event (the static site scores the
        // attempt there); the handler above skips its confirm step.
        if (form.requestSubmit) form.requestSubmit(); else form.submit();
        return;
      }
      window.setTimeout(tick, 1000);
    };
    tick();
  };
  var simForm = document.getElementById("simform");
  if (simForm) initSim(simForm);
  window.OCA = { pager: initPager, sim: initSim };

  // ---------- support reminder ----------
  // A small card in the corner, never a blocking dialog. It counts only time
  // the page is visible, across reading pages (the server renders the card
  // only on those, never during a simulation). After 4 minutes of reading it
  // appears; "Maybe later" waits 7 days, closing it 30 days, following the
  // link 120 days. The state lives in this browser only ("oca:support"), and
  // "?support=1" shows the card at once for testing.
  var sup = document.querySelector("[data-support]");
  if (sup) {
    var supKey = storePrefix + "support", day = 864e5, need = 4 * 60e3;
    var supGet = function () {
      var v = null;
      try { v = JSON.parse((store && store.getItem(supKey)) || "null"); } catch (e) { v = null; }
      return v && typeof v === "object" ? v : { seen: 0, until: 0 };
    };
    var supPut = function (v) { try { if (store) store.setItem(supKey, JSON.stringify(v)); } catch (e) { /* storage off */ } };
    var supSnooze = function (days) { supPut({ seen: 0, until: Date.now() + days * day }); sup.hidden = true; };
    var supShow = function () { sup.hidden = false; };
    var st0 = supGet();
    if (/[?&]support=1\b/.test(location.search)) supShow();
    else if (store && Date.now() >= (st0.until || 0)) {
      var last = Date.now();
      var supTick = window.setInterval(function () {
        var now = Date.now(), v = supGet();
        if (document.visibilityState === "visible") v.seen = (v.seen || 0) + Math.min(now - last, 2000);
        last = now;
        supPut(v);
        if (v.seen >= need) { window.clearInterval(supTick); supShow(); }
      }, 1000);
    }
    var on = function (sel, fn) { var b = sup.querySelector(sel); if (b) b.addEventListener("click", fn); };
    on("[data-support-close]", function () { supSnooze(30); });
    on("[data-support-later]", function () { supSnooze(7); });
    on("[data-support-go]", function () { supSnooze(120); });
    document.addEventListener("keydown", function (ev) {
      if (ev.key === "Escape" && !sup.hidden && sup.contains(document.activeElement)) supSnooze(30);
    });
  }

  // ---------- account: clear what this site keeps in the browser ----------
  var dev = document.querySelector("[data-device]");
  var clr = dev && dev.querySelector("[data-clear-local]");
  if (dev && clr && store) {
    dev.hidden = false;
    var outEl = dev.querySelector("[data-clear-out]");
    clr.addEventListener("click", function () {
      var n = 0;
      try {
        for (var ci = store.length - 1; ci >= 0; ci--) {
          var ck = store.key(ci);
          if (ck && ck.indexOf(storePrefix) === 0) { store.removeItem(ck); n++; }
        }
      } catch (e) { /* storage off */ }
      if (outEl) outEl.textContent = n ? fmt(clr.getAttribute("data-t-done") || "%d", n) : (clr.getAttribute("data-t-empty") || "");
    });
  }

  // ---------- home: instant catalog filter, vendor tabs, and "/" shortcut ----------
  var catInput = document.getElementById("cq");
  var vgroups = document.querySelector(".vgroups");
  var vtabsWrap = document.querySelector("[data-vtabs]");
  if (vgroups) {
    var groups = Array.prototype.slice.call(vgroups.querySelectorAll(".vgroup"));
    var activeVendor = "all";
    var activeLevel = "all";
    var activeDomain = "all";
    var showingEl = document.querySelector("[data-showing]");
    var filterCatalog = function () {
      var q = catInput ? catInput.value.trim().toLowerCase() : "";
      var terms = q ? q.split(/\s+/) : [];
      var totalShown = 0;
      groups.forEach(function (g) {
        var slug = g.getAttribute("data-vendor") || g.id;
        if (activeVendor !== "all" && slug !== activeVendor) {
          g.hidden = true;
          return;
        }
        var rows = g.querySelectorAll(".index > li");
        var shown = 0;
        for (var i = 0; i < rows.length; i++) {
          var row = rows[i];
          var band = row.getAttribute("data-level") || "intermediate";
          var hay = (row.textContent || "").toLowerCase();
          var ok = activeLevel === "all" || band === activeLevel;
          if (ok && activeDomain !== "all") {
            var doms = (row.getAttribute("data-domains") || "").split(/\s+/);
            if (doms.indexOf(activeDomain) < 0) ok = false;
          }
          for (var j = 0; ok && j < terms.length; j++) {
            if (hay.indexOf(terms[j]) < 0) { ok = false; break; }
          }
          row.hidden = !ok;
          if (ok) shown++;
        }
        totalShown += shown;
        g.hidden = shown === 0;
      });
      if (showingEl) {
        var tpl = showingEl.getAttribute("data-t-showing") || "%d";
        showingEl.textContent = fmt(tpl, totalShown);
      }
    };
    if (catInput) {
      catInput.addEventListener("input", filterCatalog);
      if (catInput.value) filterCatalog();
    }
    if (vtabsWrap) {
      var tabs = Array.prototype.slice.call(vtabsWrap.querySelectorAll("[data-vfilter]"));
      tabs.forEach(function (tab) {
        tab.addEventListener("click", function (ev) {
          ev.preventDefault();
          activeVendor = tab.getAttribute("data-vfilter") || "all";
          tabs.forEach(function (t) {
            var on = t === tab;
            t.classList.toggle("is-active", on);
            if (on) t.setAttribute("aria-current", "true");
            else t.removeAttribute("aria-current");
          });
          filterCatalog();
        });
      });
      var ltabs = Array.prototype.slice.call(document.querySelectorAll("[data-lfilter]"));
      ltabs.forEach(function (tab) {
        tab.addEventListener("click", function () {
          activeLevel = tab.getAttribute("data-lfilter") || "all";
          ltabs.forEach(function (t) {
            var on = t === tab;
            t.classList.toggle("is-active", on);
            t.setAttribute("aria-pressed", on ? "true" : "false");
          });
          filterCatalog();
        });
      });
    }
    /* Start-here tiles: each picks a skill area (domain) from data/paths.yaml
       and filters the catalog to that area across all vendors. Picking a tile
       resets the vendor, level and hero search so the result is exactly that
       area; the vendor and level controls then narrow it further. Picking the
       active tile again, or the chip in the catalog controls, clears it. */
    var dchip = document.querySelector("[data-dchip]");
    var dchipName = dchip && dchip.querySelector("[data-dchip-name]");
    var startCards = Array.prototype.slice.call(document.querySelectorAll("[data-start]"));
    var syncDomain = function () {
      startCards.forEach(function (card) {
        var on = activeDomain !== "all" && card.getAttribute("data-start") === activeDomain;
        card.classList.toggle("is-active", on);
        var btn = card.querySelector("[data-dfilter]");
        if (btn) btn.setAttribute("aria-pressed", on ? "true" : "false");
      });
      if (dchip) {
        dchip.hidden = activeDomain === "all";
        if (!dchip.hidden && dchipName) {
          var card = null;
          startCards.forEach(function (c) { if (c.getAttribute("data-start") === activeDomain) card = c; });
          dchipName.textContent = card ? (card.getAttribute("data-dname") || "") : activeDomain;
        }
      }
    };
    var setVendorAll = function () {
      activeVendor = "all";
      if (vtabsWrap) {
        Array.prototype.forEach.call(vtabsWrap.querySelectorAll("[data-vfilter]"), function (t) {
          var on = t.getAttribute("data-vfilter") === "all";
          t.classList.toggle("is-active", on);
          if (on) t.setAttribute("aria-current", "true"); else t.removeAttribute("aria-current");
        });
      }
    };
    var setLevelAll = function () {
      activeLevel = "all";
      Array.prototype.forEach.call(document.querySelectorAll("[data-lfilter]"), function (t) {
        var on = t.getAttribute("data-lfilter") === "all";
        t.classList.toggle("is-active", on);
        t.setAttribute("aria-pressed", on ? "true" : "false");
      });
    };
    var reducedMotion = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    startCards.forEach(function (card) {
      card.addEventListener("click", function (ev) {
        if (ev.target.closest && ev.target.closest("a")) return; // chain links go to their course
        var dom = card.getAttribute("data-start") || "all";
        activeDomain = activeDomain === dom ? "all" : dom;
        if (activeDomain !== "all") {
          setVendorAll();
          setLevelAll();
          if (catInput) catInput.value = "";
        }
        syncDomain();
        filterCatalog();
        if (activeDomain !== "all") {
          var cat = document.getElementById("catalog");
          if (cat && cat.scrollIntoView) cat.scrollIntoView({ behavior: reducedMotion ? "auto" : "smooth", block: "start" });
        }
      });
    });
    if (dchip) {
      dchip.addEventListener("click", function () {
        activeDomain = "all";
        syncDomain();
        filterCatalog();
      });
    }
  }

  var searchBox = catInput || document.querySelector('.searchbar input[type="search"]');
  if (searchBox) {
    document.addEventListener("keydown", function (ev) {
      if (ev.key !== "/" || ev.ctrlKey || ev.metaKey || ev.altKey) return;
      var t = ev.target;
      if (t && (/^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName) || t.isContentEditable)) return;
      ev.preventDefault();
      var pal = document.querySelector("[data-palette]");
      if (pal && pal._ocaOpen) { pal._ocaOpen(); return; }
      searchBox.focus();
      searchBox.select();
    });
  }

  // ---------- lesson: copy button on code blocks ----------
  if (navigator.clipboard && navigator.clipboard.writeText) {
    var pres = document.querySelectorAll(".prose pre");
    for (var pi = 0; pi < pres.length; pi++) {
      (function (pre) {
        if (!pre.parentNode || pre.parentNode.classList.contains("code-wrap")) return;
        var wrap = document.createElement("div");
        wrap.className = "code-wrap";
        pre.parentNode.insertBefore(wrap, pre);
        wrap.appendChild(pre);
        var btn = document.createElement("button");
        btn.type = "button";
        btn.className = "code-copy";
        btn.textContent = "Copy";
        var timer = 0;
        btn.addEventListener("click", function () {
          var code = pre.querySelector("code");
          var text = (code || pre).textContent || "";
          navigator.clipboard.writeText(text).then(function () {
            btn.classList.add("copied");
            btn.textContent = "Copied";
            if (timer) window.clearTimeout(timer);
            timer = window.setTimeout(function () {
              btn.classList.remove("copied");
              btn.textContent = "Copy";
            }, 1600);
          }, function () { /* clipboard denied */ });
        });
        wrap.appendChild(btn);
      })(pres[pi]);
    }
  }
})();

/* ---------- enhancement layer (2026-12-11): reveals, count-up,
   spotlight, hero try-it question, search palette ----------
   Progressive enhancement only: with this file gone, every page still
   works. Reveal classes are added to below-fold elements only, so the
   first screen never flashes and print stays readable. */
(function () {
  "use strict";
  var reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  var doc = document;

  /* Scroll reveals: tag below-fold targets, reveal once on entry. */
  var revealSel = ".section-head, .startcard, .pillar, .steps4 li, .card-grid > li, .faq details, [data-segbar], .pathline, .curr li, .kcbox, .callout-scenario, .callout-exam, .learn-box, .intro-box, .vgroup, .box, .trust .wrap > div";
  var revealEls = Array.prototype.slice.call(doc.querySelectorAll(revealSel));
  var vh = window.innerHeight || 800;
  var below = revealEls.filter(function (el) { return el.getBoundingClientRect().top > vh * 0.92; });
  below.forEach(function (el, i) {
    el.classList.add("will-reveal");
    el.style.setProperty("--d", (i % 4) * 70 + "ms");
  });
  if ("IntersectionObserver" in window && !reduced && below.length) {
    var io = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) {
        if (en.isIntersecting) { en.target.classList.add("in-view"); io.unobserve(en.target); }
      });
    }, { threshold: 0.12, rootMargin: "0px 0px -6% 0px" });
    below.forEach(function (el) { io.observe(el); });
  } else {
    below.forEach(function (el) { el.classList.add("in-view"); });
  }

  /* Count-up for hero statistics. */
  var counters = doc.querySelectorAll("[data-count]");
  function countUp(el) {
    var target = parseInt(el.getAttribute("data-count"), 10) || 0;
    var loc = doc.documentElement.lang || "en";
    if (reduced) { el.textContent = target.toLocaleString(loc); return; }
    var t0 = null, dur = 1100;
    function tick(t) {
      if (!t0) { t0 = t; }
      var p = Math.min(1, (t - t0) / dur);
      el.textContent = Math.round(target * (1 - Math.pow(1 - p, 3))).toLocaleString(loc);
      if (p < 1) { requestAnimationFrame(tick); }
    }
    requestAnimationFrame(tick);
  }
  if (counters.length) {
    if ("IntersectionObserver" in window) {
      var co = new IntersectionObserver(function (es) {
        es.forEach(function (en) { if (en.isIntersecting) { countUp(en.target); co.unobserve(en.target); } });
      }, { threshold: 0.4 });
      counters.forEach(function (el) { co.observe(el); });
    } else {
      counters.forEach(countUp);
    }
  }

  /* Spotlight glow follows the pointer on cards (fine pointers only). */
  if (!reduced && window.matchMedia("(hover: hover) and (pointer: fine)").matches) {
    doc.querySelectorAll(".startcard, .pillar, .card-grid > li, .steps4 li").forEach(function (card) {
      card.classList.add("spot");
      card.addEventListener("pointermove", function (e) {
        var r = card.getBoundingClientRect();
        card.style.setProperty("--mx", ((e.clientX - r.left) / r.width * 100) + "%");
        card.style.setProperty("--my", ((e.clientY - r.top) / r.height * 100) + "%");
      }, { passive: true });
    });
  }

  /* Hero try-it question: instant feedback, same pattern as the sample. */
  doc.querySelectorAll("[data-tryquiz]").forEach(function (box) {
    var fb = box.querySelector("[data-tryfb]");
    var tRight = box.getAttribute("data-t-right") || "";
    var tWrong = box.getAttribute("data-t-wrong") || "";
    box.querySelectorAll("[data-tryopt]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        var right = btn.getAttribute("data-correct") === "1";
        box.querySelectorAll("[data-tryopt]").forEach(function (b) {
          b.disabled = true;
          if (b.getAttribute("data-correct") === "1") { b.classList.add("is-right"); }
        });
        if (!right) { btn.classList.add("is-wrong"); }
        if (fb) {
          fb.textContent = right ? tRight : tWrong;
          fb.className = "try-fb show " + (right ? "ok" : "no");
        }
      });
    });
  });

  /* Search palette: items are server-rendered in layout.html, this code
     only filters and navigates. "/" opens it (handled in the main script
     above through _ocaOpen), Ctrl/Cmd+K toggles it anywhere. */
  var pal = doc.querySelector("[data-palette]");
  if (pal) {
    var input = pal.querySelector("[data-palette-input]");
    var form = pal.querySelector("[data-palette-form]");
    var empty = pal.querySelector("[data-palette-empty]");
    var items = Array.prototype.slice.call(pal.querySelectorAll("[data-pal-item]"));
    var rows = items.map(function (b) { return b.closest("li"); });
    var active = -1, lastFocus = null;
    function visibleItems() {
      return items.filter(function (b, i) { return rows[i] && !rows[i].hidden; });
    }
    function setActive(i) {
      var vis = visibleItems();
      if (!vis.length) { active = -1; return; }
      active = Math.max(0, Math.min(vis.length - 1, i));
      items.forEach(function (b) { b.setAttribute("aria-selected", "false"); });
      vis[active].setAttribute("aria-selected", "true");
      vis[active].scrollIntoView({ block: "nearest" });
    }
    function applyFilter() {
      var q = (input.value || "").trim().toLowerCase();
      var terms = q ? q.split(/\s+/) : [];
      var any = false;
      items.forEach(function (b, i) {
        var hay = b.getAttribute("data-pal-text") || "";
        var ok = true;
        terms.forEach(function (t) { if (hay.indexOf(t) < 0) { ok = false; } });
        rows[i].hidden = !ok;
        if (ok) { any = true; }
      });
      if (empty) { empty.hidden = any; }
      setActive(0);
    }
    function go(btn) {
      var href = btn.getAttribute("data-href");
      if (href) { window.location.href = href; }
    }
    function openPal() {
      lastFocus = doc.activeElement;
      pal.hidden = false;
      pal.classList.add("open");
      input.value = "";
      applyFilter();
      input.focus();
      input.select();
    }
    function closePal() {
      pal.classList.remove("open");
      pal.hidden = true;
      if (lastFocus && lastFocus.focus) { lastFocus.focus(); }
    }
    pal._ocaOpen = openPal;
    items.forEach(function (b) {
      b.addEventListener("click", function () { go(b); });
      b.addEventListener("pointermove", function () {
        var vis = visibleItems();
        var i = vis.indexOf(b);
        if (i >= 0) { setActive(i); }
      }, { passive: true });
    });
    if (input) { input.addEventListener("input", applyFilter); }
    if (form) {
      form.addEventListener("submit", function (e) {
        var vis = visibleItems();
        if (vis.length && active >= 0) { e.preventDefault(); go(vis[active]); }
      });
    }
    pal.addEventListener("click", function (e) { if (e.target === pal) { closePal(); } });
    doc.addEventListener("keydown", function (e) {
      if ((e.ctrlKey || e.metaKey) && (e.key === "k" || e.key === "K")) {
        e.preventDefault();
        if (pal.classList.contains("open")) { closePal(); } else { openPal(); }
        return;
      }
      if (!pal.classList.contains("open")) { return; }
      if (e.key === "Escape") { e.preventDefault(); closePal(); }
      else if (e.key === "ArrowDown") { e.preventDefault(); setActive(active + 1); }
      else if (e.key === "ArrowUp") { e.preventDefault(); setActive(active - 1); }
    });
  }
})();
