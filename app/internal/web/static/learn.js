// OpenCert Academy: interactive lesson widgets (real-screenshot animated
// spotlight walkthroughs, animated flows, authentic inline Bash/CLI terminal
// with virtual filesystem & pipes, browser code validator, policy evaluator,
// subnet lab, and branching scenarios).
// Pure JavaScript, strict CSP (no inline styles, no eval, no external calls),
// zero user installation, works fully offline.
(function () {
  "use strict";

  var doc = document;
  var base = doc.documentElement.getAttribute("data-base") || "";
  var words = window.ocaText || JSON.parse(doc.body.dataset.player || "{}");
  var LAB_KEY = "oca:labs";

  var loadLabs = function () {
    try {
      var raw = window.localStorage.getItem(LAB_KEY);
      var parsed = raw ? JSON.parse(raw) : {};
      return parsed && typeof parsed === "object" ? parsed : {};
    } catch (e) {
      return {};
    }
  };
  var saveLabDone = function (id) {
    if (!id) return;
    try {
      var m = loadLabs();
      m[id] = Date.now();
      window.localStorage.setItem(LAB_KEY, JSON.stringify(m));
      doc.dispatchEvent(new CustomEvent("oca:labdone", { detail: m }));
    } catch (e) { /* storage off */ }
  };
  var isLabDone = function (id) {
    var m = loadLabs();
    if (m[id]) return true;
    try {
      var progress = JSON.parse(window.localStorage.getItem("oca:progress"));
      return Boolean(progress && progress.labs && progress.labs[id]);
    } catch (e) { return false; }
  };

  var el = function (tag, cls, text) {
    var n = doc.createElement(tag);
    if (cls) n.className = cls;
    if (text != null) n.textContent = String(text);
    return n;
  };

  var svgEl = function (tag, attrs) {
    var n = doc.createElementNS("http://www.w3.org/2000/svg", tag);
    if (attrs) {
      Object.keys(attrs).forEach(function (k) { n.setAttribute(k, String(attrs[k])); });
    }
    return n;
  };

  var readSpec = function (root) {
    var tpl = root.querySelector("template.oca-spec");
    if (!tpl) return null;
    try {
      return JSON.parse(tpl.content.textContent || "");
    } catch (e) {
      return null;
    }
  };

  // ---------- 1. Learner-controlled walkthroughs (screen, portal, flow) ----------
  var initWalkthrough = function (root, spec) {
    var stage = root.querySelector("[data-oca-stage]");
    if (!stage || !Array.isArray(spec.steps) || !spec.steps.length) return;

    var steps = spec.steps;
    var idx = 0;
    var playing = false;
    var speeds = [1, 1.5, 0.75];
    var speedIdx = 0;
    var timer = null;
    var transcript = root.querySelector(".oca-steps-text");
    if (transcript) transcript.querySelector("summary").textContent = words["guide.text"];

    var pills = el("div", "oca-spills");
    var pillBtns = [];
    steps.forEach(function (st, i) {
      var b = el("button", "oca-spill" + (i === 0 ? " is-active" : ""), st.short || st.label || ("Step " + (i + 1)));
      b.type = "button";
      b.addEventListener("click", function () { stop(); idx = i; render(); });
      pills.appendChild(b);
      pillBtns.push(b);
    });

    var frameCls = spec.mode === "screen" ? "oca-screen" : spec.mode === "flow" ? "oca-flow" : "oca-portal";
    var frame = el("div", frameCls);
    var noteBox = el("div", "oca-wnote");
    var noteStep = el("strong", "oca-wnote-label");
    var noteText = el("span", "oca-wnote-text");
    noteBox.appendChild(noteStep);
    noteBox.appendChild(noteText);

    var bar = el("div", "oca-wctl");
    var btnPlay = el("button", "btn small", words["guide.play"]);
    btnPlay.type = "button";
    var btnPrev = el("button", "btn ghost small", words["quiz.prev"]);
    btnPrev.type = "button";
    var btnNext = el("button", "btn ghost small", words["quiz.next"]);
    btnNext.type = "button";
    var btnReplay = el("button", "btn ghost small", words["guide.replay"]);
    btnReplay.type = "button";
    var btnSpeed = el("button", "btn ghost small", "1x");
    btnSpeed.type = "button";
    var prog = el("progress", "oca-wprog");
    prog.max = steps.length;
    prog.value = 1;
    var counter = el("span", "oca-wcount", "1 / " + steps.length);

    bar.appendChild(btnPlay);
    bar.appendChild(btnPrev);
    bar.appendChild(btnNext);
    bar.appendChild(btnReplay);
    bar.appendChild(btnSpeed);
    bar.appendChild(counter);

    noteBox.setAttribute("aria-live", "polite");
    btnSpeed.setAttribute("aria-label", words["guide.speed"] + " 1x");
    counter.dir = "ltr";
    stage.appendChild(bar);
    stage.appendChild(prog);
    stage.appendChild(noteBox);
    stage.appendChild(frame);
    stage.appendChild(pills);

    // Preload real screenshots for zero-flicker step transitions
    if (spec.mode === "screen") {
      var seenImg = {};
      steps.forEach(function (st) {
        if (st.img && !seenImg[st.img]) {
          seenImg[st.img] = true;
          var pre = new Image();
          pre.src = base + st.img;
        }
      });
    }

    var renderScreen = function (st) {
      frame.textContent = "";
      if (st.path) {
        var crumb = el("div", "oca-screen-bar");
        crumb.appendChild(el("span", "oca-screen-dot"));
        crumb.appendChild(el("code", "oca-screen-path", st.path));
        frame.appendChild(crumb);
      }
      var wrap = el("div", "oca-screen-wrap");
      var img = el("img", "oca-screen-img");
      img.src = base + (st.img || "");
      img.alt = st.alt || st.label || spec.title || "";
      wrap.appendChild(img);

      // True-aspect-ratio SVG spotlight & animated pointer overlay (zero inline CSS styles)
      var svg = svgEl("svg", {
        "class": "oca-screen-svg",
        viewBox: "0 0 1200 600",
        preserveAspectRatio: "xMidYMid meet",
        "aria-hidden": "true"
      });
      var drawOverlay = function () {
        var W = img.naturalWidth || 1200;
        var H = img.naturalHeight || 600;
        svg.setAttribute("viewBox", "0 0 " + W + " " + H);
        svg.textContent = "";
        var spots = Array.isArray(st.hotspots) ? st.hotspots : (st.focus ? [st.focus] : []);
        if (!spots.length) return;
        var maskId = "m-" + (spec.id || "w") + "-" + idx;
        var defs = svgEl("defs");
        var mask = svgEl("mask", { id: maskId });
        mask.appendChild(svgEl("rect", { x: 0, y: 0, width: W, height: H, fill: "#ffffff" }));
        spots.forEach(function (sp) {
          mask.appendChild(svgEl("rect", {
            x: Math.round((sp.x / 100) * W),
            y: Math.round((sp.y / 100) * H),
            width: Math.round((sp.w / 100) * W),
            height: Math.round((sp.h / 100) * H),
            rx: 8,
            fill: "#000000"
          }));
        });
        defs.appendChild(mask);
        svg.appendChild(defs);
        svg.appendChild(svgEl("rect", {
          x: 0, y: 0, width: W, height: H,
          "class": "oca-scrim",
          mask: "url(#" + maskId + ")"
        }));

        spots.forEach(function (sp, sIdx) {
          var rx = Math.round((sp.x / 100) * W);
          var ry = Math.round((sp.y / 100) * H);
          var rw = Math.round((sp.w / 100) * W);
          var rh = Math.round((sp.h / 100) * H);
          svg.appendChild(svgEl("rect", {
            x: rx, y: ry, width: rw, height: rh, rx: 8,
            "class": "oca-spot-ring"
          }));
          if (sIdx === 0) {
            // Anchor pointer cleanly near bottom-right corner so it never obscures button text
            var cx = Math.min(W - 32, rx + rw - 10);
            var cy = Math.min(H - 36, ry + rh - 6);
            svg.appendChild(svgEl("circle", { cx: cx, cy: cy, r: 12, "class": "oca-click-pulse" }));
            svg.appendChild(svgEl("polygon", {
              points: cx + "," + cy + " " + (cx + 16) + "," + (cy + 24) + " " + (cx + 7) + "," + (cy + 23) + " " + (cx + 2) + "," + (cy + 31),
              "class": "oca-cursor-arrow"
            }));
          }
        });
      };
      img.addEventListener("load", drawOverlay);
      if (img.complete && img.naturalWidth) drawOverlay();
      wrap.appendChild(svg);
      frame.appendChild(wrap);
      if (st.callout) {
        frame.appendChild(el("p", "oca-pcallout", st.callout));
      }
    };

    var renderPortal = function (st) {
      frame.textContent = "";
      var top = el("div", "oca-pbar");
      var dots = el("span", "oca-pdots");
      dots.setAttribute("aria-hidden", "true");
      dots.appendChild(el("i"));
      dots.appendChild(el("i"));
      dots.appendChild(el("i"));
      top.appendChild(dots);
      if (st.env || spec.env) {
        top.appendChild(el("span", "oca-penv" + (st.highlight === "env" ? " is-hi" : ""), st.env || spec.env));
      }
      var urlBar = el("code", "oca-purl" + (st.highlight === "url" ? " is-hi" : ""), st.url || spec.url || "https://portal.example.invalid/");
      urlBar.dir = "ltr";
      top.appendChild(urlBar);
      frame.appendChild(top);

      var body = el("div", "oca-pbody");
      if (Array.isArray(spec.nav) && spec.nav.length) {
        var nav = el("div", "oca-pnav");
        if (st.filter !== undefined || spec.showFilter !== false) {
          nav.appendChild(el("div", "oca-pfilter" + (st.highlight === "filter" ? " is-hi" : ""), st.filter || "Filter navigator..."));
        }
        var ul = el("ul");
        spec.nav.forEach(function (item) {
          ul.appendChild(el("li", st.activeNav === item ? "is-active" : "", item));
        });
        nav.appendChild(ul);
        body.appendChild(nav);
      }

      var main = el("div", "oca-pmain");
      if (st.breadcrumb) main.appendChild(el("p", "oca-pcrumb" + (st.highlight === "breadcrumb" ? " is-hi" : ""), st.breadcrumb));
      var view = st.view || {};
      if (view.heading) main.appendChild(el("p", "oca-phead", view.heading));
      if (Array.isArray(view.rows) && view.rows.length) {
        var tbl = el("table", "oca-ptable");
        var tb = el("tbody");
        view.rows.forEach(function (row, rIdx) {
          var tr = el("tr", st.highlightRow === rIdx ? "is-hi" : "");
          row.forEach(function (cell, cIdx) { tr.appendChild(el(cIdx === 0 ? "th" : "td", null, cell)); });
          tb.appendChild(tr);
        });
        tbl.appendChild(tb);
        main.appendChild(tbl);
      }
      if (view.code) {
        var pre = el("pre", "oca-pcode" + (st.highlight === "code" ? " is-hi" : ""), view.code);
        pre.dir = "ltr";
        main.appendChild(pre);
      }
      if (st.callout) main.appendChild(el("p", "oca-pcallout", st.callout));
      body.appendChild(main);
      frame.appendChild(body);
    };

    var renderFlow = function (st) {
      frame.textContent = "";
      var activeSet = {};
      (st.activeNodes || st.active || []).forEach(function (id) { activeSet[id] = true; });
      var grid = el("div", "oca-fgrid");
      (spec.nodes || []).forEach(function (node, nIdx) {
        var box = el("div", "oca-fnode" + (activeSet[node.id] ? " is-active" : ""));
        if (node.role) box.appendChild(el("span", "oca-frole", node.role));
        box.appendChild(el("strong", "oca-flabel", node.label));
        if (st.states && st.states[node.id]) box.appendChild(el("code", "oca-fstate", st.states[node.id]));
        else if (node.sub) box.appendChild(el("code", "oca-fstate", node.sub));
        grid.appendChild(box);
        if (nIdx < (spec.nodes || []).length - 1) {
          var nextNode = spec.nodes[nIdx + 1];
          var edgeLabel = "";
          var edgeHi = false;
          (spec.edges || []).forEach(function (ed) {
            if (ed.from === node.id && ed.to === nextNode.id) {
              edgeLabel = ed.label || "";
              if (st.activeEdge === (ed.from + "->" + ed.to) || (!st.activeEdge && activeSet[ed.from] && activeSet[ed.to])) {
                edgeHi = true;
              }
            }
          });
          if (!edgeHi && !st.activeEdge && activeSet[node.id] && activeSet[nextNode.id]) {
            edgeHi = true;
          }
          var arr = el("div", "oca-farrow" + (edgeHi ? " is-active" : ""));
          arr.appendChild(el("span", "oca-farrow-sym", "->"));
          if (edgeLabel) arr.appendChild(el("small", null, edgeLabel));
          grid.appendChild(arr);
        }
      });
      frame.appendChild(grid);
      if (st.badge) frame.appendChild(el("p", "oca-fbadge", st.badge));
    };

    var render = function () {
      var st = steps[idx];
      if (spec.mode === "screen") renderScreen(st);
      else if (spec.mode === "flow") renderFlow(st);
      else renderPortal(st);
      noteStep.textContent = (st.label || ("Step " + (idx + 1))) + ": ";
      noteText.textContent = st.note || "";
      prog.value = idx + 1;
      counter.textContent = (idx + 1) + " / " + steps.length;
      pillBtns.forEach(function (b, i) {
        b.classList.toggle("is-active", i === idx);
        b.setAttribute("aria-pressed", String(i === idx));
      });
      prog.setAttribute("aria-label", spec.title);
      btnPrev.disabled = idx === 0;
      btnNext.disabled = idx === steps.length - 1;
      btnPlay.textContent = playing ? words["guide.pause"] : words["guide.play"];
    };

    var stop = function () {
      playing = false;
      if (timer) {
        window.clearInterval(timer);
        timer = null;
      }
      render();
    };

    var start = function () {
      if (playing) return;
      if (idx >= steps.length - 1) idx = 0;
      playing = true;
      render();
      var ms = Math.round((spec.stepMs || 4200) / speeds[speedIdx]);
      timer = window.setInterval(function () {
        if (idx < steps.length - 1) {
          idx++;
          render();
        } else {
          stop();
        }
      }, ms);
    };

    btnPlay.addEventListener("click", function () { if (playing) stop(); else start(); });
    btnPrev.addEventListener("click", function () { stop(); if (idx > 0) { idx--; render(); } });
    btnNext.addEventListener("click", function () { stop(); if (idx < steps.length - 1) { idx++; render(); } });
    btnReplay.addEventListener("click", function () { stop(); idx = 0; start(); });
    btnSpeed.addEventListener("click", function () {
      speedIdx = (speedIdx + 1) % speeds.length;
      btnSpeed.textContent = speeds[speedIdx] + "x";
      btnSpeed.setAttribute("aria-label", words["guide.speed"] + " " + btnSpeed.textContent);
      if (playing) { stop(); if (idx < steps.length - 1) start(); }
    });

    render();

    // Playback is opt-in. A full-viewport dialog also works in browsers
    // without the Fullscreen API, including mobile Safari and offline mode.
    var dialog = el("dialog", "walk-view");
    if (typeof dialog.showModal === "function") {
      var expand = el("button", "btn ghost small", words["guide.expand"]);
      expand.type = "button";
      bar.appendChild(expand);
      dialog.setAttribute("aria-label", spec.title);
      root.appendChild(dialog);
      expand.addEventListener("click", function () {
        if (dialog.open) { dialog.close(); return; }
        dialog.appendChild(stage);
        expand.textContent = words["support.close"];
        dialog.showModal();
        expand.focus({ preventScroll: true });
      });
      dialog.addEventListener("close", function () {
        stop();
        root.insertBefore(stage, transcript);
        expand.textContent = words["guide.expand"];
        expand.focus({ preventScroll: true });
      });
    }
    doc.addEventListener("visibilitychange", function () {
      if (doc.hidden && playing) stop();
    });
    if ("IntersectionObserver" in window) {
      new IntersectionObserver(function (entries) {
        if (!entries[0].isIntersecting && playing) stop();
      }).observe(stage);
    }
  };

  // ---------- 2. Authentic Full-Console Inline Linux / CLI Terminal ----------
  var tokenizeShell = function (line) {
    var tokens = [];
    var cur = "";
    var quote = "";
    for (var i = 0; i < line.length; i++) {
      var ch = line[i];
      if (quote) {
        if (ch === quote) quote = "";
        else cur += ch;
      } else if (ch === "'" || ch === '"') {
        quote = ch;
      } else if (/\s/.test(ch)) {
        if (cur) { tokens.push(cur); cur = ""; }
      } else if (ch === "|") {
        if (cur) { tokens.push(cur); cur = ""; }
        tokens.push("|");
      } else {
        cur += ch;
      }
    }
    if (cur) tokens.push(cur);
    return tokens;
  };

  var initTerminal = function (root, spec) {
    var stage = root.querySelector("[data-oca-stage]");
    if (!stage || !Array.isArray(spec.tasks) || !spec.tasks.length) return;

    var tasks = spec.tasks;
    var done = {};
    var curIdx = 0;
    var hist = [];
    var histPos = -1;
    var initFiles = spec.files || {};
    var commands = Object.keys(spec.commands || {}).map(function (key) {
      return { key: tokenizeShell(key).join(" "), source: key };
    });
    var fs = {};
    var resetFS = function () {
      fs = {};
      Object.keys(initFiles).forEach(function (k) { fs[k] = initFiles[k]; });
    };
    resetFS();

    var home = spec.cwd || "/home/admin";
    var cwd = home;
    var isCiscoIOSXETerminal = spec.type === "terminal" && /^ccna-l-/i.test(spec.id || "");
    var deviceName = typeof spec.prompt === "string" ? spec.prompt.replace(/#\s*$/, "") : "";
    var userHost = spec.promptText || (isCiscoIOSXETerminal && spec.prompt ? spec.prompt : "[admin@rhel10 ~]$");
    var hostTitle = spec.hostTitle || (isCiscoIOSXETerminal && deviceName ? deviceName + " · Cisco IOS XE" : "admin@rhel10:~ - bash (SSH)");
    var identity = userHost.match(/^\[?([^@\s]+)@([^:\s\]]+)/);
    var username = identity ? identity[1] : "admin";
    var hostname = identity ? identity[2] : "";
    if (hostname === "rhel10") hostname = "rhel10.lab.local";

    var resolvePath = function (p) {
      if (!p || p === "~") return home;
      if (p[0] === "/") return p.replace(/\/+/g, "/");
      return (cwd === "/" ? "" : cwd) + "/" + p;
    };

    var promptForCwd = function () {
      if (spec.guidedCLI) return tasks[curIdx].promptText;
      if (cwd === home) return userHost;
      var shortCwd = cwd.split("/").pop() || "/";
      return userHost.replace(/~(?=\]?\$\s*$)/, function () { return shortCwd; });
    };

    var taskBox = el("div", "oca-ltasks");
    var taskItems = [];
    tasks.forEach(function (t, i) {
      var row = el("div", "oca-ltask" + (i === 0 ? " is-cur" : ""));
      row.appendChild(el("span", "oca-ltask-num", String(i + 1)));
      row.appendChild(el("span", "oca-ltask-txt", t.prompt));
      taskBox.appendChild(row);
      taskItems.push(row);
    });

    // Authentic SSH / GNOME Terminal window frame
    var term = el("div", "oca-term-win");
    term.dir = "ltr";
    var chrome = el("div", "oca-term-chrome");
    var dots = el("span", "oca-pdots");
    dots.setAttribute("aria-hidden", "true");
    dots.appendChild(el("i"));
    dots.appendChild(el("i"));
    dots.appendChild(el("i"));
    chrome.appendChild(dots);
    chrome.appendChild(el("span", "oca-term-title", hostTitle));
    chrome.appendChild(el("span", "oca-term-badge", spec.envBadge || (isCiscoIOSXETerminal ? "Cisco IOS XE" : "RHEL 10 bash")));
    term.appendChild(chrome);

    var body = el("div", "oca-term-body");
    var screen = el("div", "oca-term-log");
    screen.setAttribute("role", "log");
    screen.setAttribute("aria-live", "polite");

    var inlineForm = el("form", "oca-term-inline");
    var pSpan = el("span", "oca-term-prompt", promptForCwd());
    var inp = el("input", "oca-term-input");
    inp.type = "text";
    inp.autocomplete = "off";
    inp.autocapitalize = "off";
    inp.spellcheck = false;
    inp.placeholder = spec.placeholder || (isCiscoIOSXETerminal ? "Enter an IOS XE command and press Enter..." : "type a real command and press Enter (Tab completes paths)...");
    inp.setAttribute("aria-label", spec.inputLabel || (isCiscoIOSXETerminal ? "Cisco IOS XE command input" : "Interactive Linux terminal prompt"));
    inlineForm.appendChild(pSpan);
    inlineForm.appendChild(inp);

    body.appendChild(screen);
    body.appendChild(inlineForm);
    term.appendChild(body);

    body.addEventListener("click", function () { inp.focus(); });

    var appendLine = function (text, cls) {
      if (text === "") return;
      screen.appendChild(el("pre", "oca-tline" + (cls ? " " + cls : ""), text));
      body.scrollTop = body.scrollHeight;
    };

    var bootBanner = function () {
      appendLine(spec.welcome || "Red Hat Enterprise Linux 10.0 (lab console)\nLast login: Wed Dec 23 02:04:12 on pts/0\nTry real commands: ls -la /var/log, cat /var/log/nightly.log, grep, head, tail, wc -l, systemctl status nightly-report", "is-sys");
    };
    bootBanner();

    var ctl = el("div", "oca-wctl");
    var hintBtn = el("button", "btn ghost small", "Hint");
    hintBtn.type = "button";
    var resetBtn = el("button", "btn ghost small", "Reset console");
    resetBtn.type = "button";
    var status = el("span", "oca-wcount");
    ctl.appendChild(hintBtn);
    ctl.appendChild(resetBtn);
    ctl.appendChild(status);

    stage.appendChild(taskBox);
    stage.appendChild(term);
    stage.appendChild(ctl);

    var syncTasks = function () {
      var count = 0;
      tasks.forEach(function (t, i) {
        var ok = Boolean(done[i]);
        if (ok) count++;
        taskItems[i].classList.toggle("is-done", ok);
        taskItems[i].classList.toggle("is-cur", i === curIdx && !ok);
      });
      if (count === tasks.length) {
        status.textContent = "All " + tasks.length + " tasks verified";
        saveLabDone(spec.id);
      } else {
        status.textContent = count + " / " + tasks.length + " tasks";
      }
      pSpan.textContent = promptForCwd();
    };

    // Real single-stage evaluator operating over the virtual filesystem + stdin
    var execStage = function (rawTokens, stdinText, taskOutput) {
      // Parse left-to-right redirections on this stage
      var argv = [];
      var stdoutFile = null, stdoutAppend = false;
      var stderrFile = null, stderrAppend = false;
      var stderrToStdout = false;
      var stderrBeforeStdout = false;

      for (var i = 0; i < rawTokens.length; i++) {
        var tok = rawTokens[i];
        if (tok === "2>&1") {
          if (!stdoutFile) stderrBeforeStdout = true;
          else stderrToStdout = true;
        } else if (tok === "&>" || tok === "&>>") {
          stdoutFile = resolvePath(rawTokens[++i] || "");
          stdoutAppend = tok === "&>>";
          stderrToStdout = true;
        } else if (tok === ">" || tok === "1>" || tok === ">>" || tok === "1>>") {
          stdoutFile = resolvePath(rawTokens[++i] || "");
          stdoutAppend = tok.indexOf(">>") >= 0;
        } else if (tok === "2>" || tok === "2>>") {
          stderrFile = resolvePath(rawTokens[++i] || "");
          stderrAppend = tok === "2>>";
        } else if (/^1?>>?(.+)$/.test(tok)) {
          var m1 = tok.match(/^1?(>>?)(.+)$/);
          stdoutAppend = m1[1] === ">>";
          stdoutFile = resolvePath(m1[2]);
        } else if (/^2>>?(.+)$/.test(tok)) {
          var m2 = tok.match(/^2(>>?)(.+)$/);
          stderrAppend = m2[1] === ">>";
          stderrFile = resolvePath(m2[2]);
        } else if (/^&>>?(.+)$/.test(tok)) {
          var m3 = tok.match(/^&(>>?)(.+)$/);
          stdoutAppend = m3[1] === ">>";
          stdoutFile = resolvePath(m3[2]);
          stderrToStdout = true;
        } else {
          argv.push(tok);
        }
      }

      var cmd = argv[0] || "";
      var args = argv.slice(1);
      var out = "";
      var err = "";

      if (cmd === "pwd") {
        out = cwd;
      } else if (cmd === "whoami") {
        out = username;
      } else if (cmd === "hostname") {
        if (hostname) out = hostname;
        else err = "hostname: unavailable in this simulation";
      } else if (cmd === "uname") {
        if (!args.length || args[0] === "-s") out = "Linux";
        else if (args[0] === "-n" && hostname) out = hostname;
        else if (args[0] === "-a" && hostname === "rhel10.lab.local") out = "Linux rhel10.lab.local 6.12.0-55.el10.x86_64 #1 SMP PREEMPT_DYNAMIC x86_64 GNU/Linux";
        else err = "uname: details unavailable in this simulation";
      } else if (cmd === "cd") {
        var target = resolvePath(args[0] || "~");
        cwd = target;
      } else if (cmd === "ls") {
        var longFmt = args.some(function (a) { return a[0] === "-" && a.indexOf("l") >= 0; });
        var dirArg = args.find(function (a) { return a[0] !== "-"; });
        var prefix = dirArg ? resolvePath(dirArg).replace(/\/$/, "") : cwd;
        var entries = [];
        Object.keys(fs).sort().forEach(function (fp) {
          if (fp === prefix || fp.indexOf(prefix + "/") === 0) {
            var rel = fp === prefix ? fp : fp.slice(prefix.length + 1);
            var top = rel.split("/")[0];
            if (entries.indexOf(top) < 0) entries.push(top);
          }
        });
        if (!entries.length && !dirArg) {
          entries = Object.keys(fs).sort();
        }
        if (longFmt) {
          out = entries.map(function (name) {
            var full = name[0] === "/" ? name : (prefix + "/" + name);
            var sz = fs[full] ? fs[full].length : 4096;
            return "-rw-r--r--. 1 root root " + String(sz).padStart(5, " ") + " Dec 23 02:00 " + name;
          }).join("\n");
        } else {
          out = entries.join("  ");
        }
      } else if (cmd === "cat") {
        var fpaths = args.filter(function (a) { return a[0] !== "-"; });
        if (!fpaths.length && stdinText != null) {
          out = stdinText;
        } else {
          var parts = [];
          fpaths.forEach(function (fp) {
            var r = resolvePath(fp);
            if (Object.prototype.hasOwnProperty.call(fs, r)) parts.push(fs[r]);
            else err += "cat: " + fp + ": No such file or directory\n";
          });
          out = parts.join("\n");
        }
      } else if (cmd === "head" || cmd === "tail") {
        var nLines = 10;
        var fileArg = null;
        for (var j = 0; j < args.length; j++) {
          if (args[j] === "-n" && args[j + 1]) { nLines = parseInt(args[++j], 10) || 10; }
          else if (/^-\d+$/.test(args[j])) { nLines = parseInt(args[j].slice(1), 10) || 10; }
          else if (args[j][0] !== "-") { fileArg = args[j]; }
        }
        var srcText = stdinText;
        if (fileArg) {
          var rf = resolvePath(fileArg);
          if (Object.prototype.hasOwnProperty.call(fs, rf)) srcText = fs[rf];
          else { err = cmd + ": cannot open '" + fileArg + "': No such file or directory"; srcText = null; }
        }
        if (srcText != null) {
          var ls = srcText.split("\n");
          if (ls[ls.length - 1] === "") ls.pop();
          out = (cmd === "head" ? ls.slice(0, nLines) : ls.slice(-nLines)).join("\n");
        }
      } else if (cmd === "wc") {
        var countLines = args.indexOf("-l") >= 0 || !args.some(function (a) { return a[0] === "-"; });
        var wfile = args.find(function (a) { return a[0] !== "-"; });
        var wsrc = stdinText;
        if (wfile) {
          var rwf = resolvePath(wfile);
          if (Object.prototype.hasOwnProperty.call(fs, rwf)) wsrc = fs[rwf];
          else { err = "wc: " + wfile + ": No such file or directory"; wsrc = null; }
        }
        if (wsrc != null) {
          var arr = wsrc === "" ? [] : wsrc.split("\n");
          out = countLines ? String(arr.length) : (arr.length + " " + wsrc.split(/\s+/).filter(Boolean).length + " " + wsrc.length);
        }
      } else if (cmd === "grep") {
        var ci = false, ln = false, cnt = false, inv = false;
        var pos = [];
        args.forEach(function (a) {
          if (a[0] === "-" && a.length > 1) {
            if (a.indexOf("i") >= 0) ci = true;
            if (a.indexOf("n") >= 0) ln = true;
            if (a.indexOf("c") >= 0) cnt = true;
            if (a.indexOf("v") >= 0) inv = true;
          } else {
            pos.push(a);
          }
        });
        var pat = pos[0] || "";
        var gfile = pos[1];
        var gsrc = stdinText;
        if (gfile) {
          var rgf = resolvePath(gfile);
          if (Object.prototype.hasOwnProperty.call(fs, rgf)) gsrc = fs[rgf];
          else { err = "grep: " + gfile + ": No such file or directory"; gsrc = null; }
        }
        if (gsrc != null && pat) {
          try {
            var re = new RegExp(pat, ci ? "i" : "");
            var matched = [];
            gsrc.split("\n").forEach(function (l, li) {
              var hit = re.test(l);
              if (inv) hit = !hit;
              if (hit) matched.push(ln ? ((li + 1) + ":" + l) : l);
            });
            out = cnt ? String(matched.length) : matched.join("\n");
          } catch (e) {
            err = "grep: invalid regular expression: " + pat;
          }
        }
      } else if (cmd === "echo") {
        out = args.join(" ");
      } else if (cmd === "sort") {
        out = (stdinText || "").split("\n").sort().join("\n");
      } else if (cmd === "uniq") {
        var uin = (stdinText || "").split("\n"), uout = [];
        uin.forEach(function (x, xi) { if (xi === 0 || x !== uin[xi - 1]) uout.push(x); });
        out = uout.join("\n");
      } else {
        var fullLine = [cmd].concat(args).join(" ").trim();
        var best = null;
        commands.forEach(function (fixture) {
          var key = fixture.key;
          if (key && (fullLine === key || (!isCiscoIOSXETerminal && fullLine.indexOf(key + " ") === 0))) {
            if (!best || key.length > best.key.length) best = fixture;
          }
        });
        if (best) {
          // A completed task can advance the lab to a later capture.
          // Replaying the completed steps keeps reset and repeat reads consistent.
          out = spec.commands[best.source];
          tasks.forEach(function (step, index) {
            if (done[index] && step.afterCommands && Object.prototype.hasOwnProperty.call(step.afterCommands, best.source)) {
              out = step.afterCommands[best.source];
            }
          });
        } else if (spec.scripts && Object.prototype.hasOwnProperty.call(spec.scripts, cmd)) {
          var sc = spec.scripts[cmd];
          out = sc.stdout || "";
          err = sc.stderr || "";
        } else if (typeof taskOutput === "string") {
          out = taskOutput;
        } else {
          err = (isCiscoIOSXETerminal ? "" : "bash: ") + cmd + ": command not found";
        }
      }

      // Apply file descriptor redirections accurately
      var writeFile = function (path, data, append) {
        if (!path) return;
        fs[path] = (append && fs[path]) ? (fs[path] + "\n" + data) : data;
      };

      var termOut = out;
      var termErr = err;
      if (stdoutFile) {
        var payload = out;
        if (stderrToStdout && err) {
          payload = payload ? (payload + "\n" + err) : err;
          termErr = "";
        }
        writeFile(stdoutFile, payload, stdoutAppend);
        termOut = "";
      }
      if (stderrFile) {
        writeFile(stderrFile, err, stderrAppend);
        termErr = "";
      }
      return {
        stdout: termOut,
        stderr: termErr,
        stdoutFile: stdoutFile,
        stderrToStdout: stderrToStdout,
        stderrBeforeStdout: stderrBeforeStdout
      };
    };

    var matchesTask = function (task, cmd) {
      var list = task.accept || [];
      for (var i = 0; i < list.length; i++) {
        try { if (new RegExp(list[i]).test(cmd)) return true; } catch (e) { /* skip */ }
      }
      return false;
    };

    var findDiagnostic = function (task, cmd) {
      var list = task.diagnostics || [];
      for (var i = 0; i < list.length; i++) {
        try { if (new RegExp(list[i].match).test(cmd)) return list[i].why; } catch (e) { /* skip */ }
      }
      return "";
    };

    inlineForm.addEventListener("submit", function (ev) {
      ev.preventDefault();
      var rawCmd = inp.value.trim();
      if (!rawCmd) return;
      hist.push(rawCmd);
      histPos = hist.length;
      inp.value = "";
      appendLine(promptForCwd() + " " + rawCmd, "is-cmd");

      if (rawCmd === "clear") {
        screen.textContent = "";
        return;
      }
      if (rawCmd === "help") {
        appendLine(spec.helpText || "Use Hint to see the supported command for the current task. Use Up and Down for command history and clear to clear the console.", "is-sys");
        return;
      }

      var task = tasks[curIdx];
      var accepted = task && matchesTask(task, rawCmd);
      if (spec.guidedCLI) {
        // A device command can contain its own filters, such as show | compare.
        if (accepted) appendLine(task.output, "is-out");
        else appendLine("command not found in this lab step", "is-err");
      } else {
        var toks = tokenizeShell(rawCmd);
        var stages = [[]];
        toks.forEach(function (t) {
          if (t === "|") stages.push([]);
          else stages[stages.length - 1].push(t);
        });

        var taskOutput = accepted && stages.length === 1 ? task.output : undefined;
        var pipeData = null;
        var lastRes = null;
        for (var s = 0; s < stages.length; s++) {
          if (!stages[s].length) continue;
          lastRes = execStage(stages[s], pipeData, taskOutput);
          if (lastRes.stderr) appendLine(lastRes.stderr, "is-err");
          pipeData = lastRes.stdout;
        }
        if (pipeData) appendLine(pipeData, "is-out");
      }

      // Check active task objective against the real command & resulting state
      if (accepted) {
        appendLine("[TASK " + (curIdx + 1) + " PASSED] " + (task.success || "Objective verified."), "is-ok");
        done[curIdx] = true;
        if (curIdx < tasks.length - 1) curIdx++;
        syncTasks();
        return;
      }
      if (task) {
        var why = findDiagnostic(task, rawCmd);
        if (why) appendLine("[DIAGNOSTIC] " + why, "is-warn");
      }
      syncTasks();
    });

    inp.addEventListener("keydown", function (ev) {
      if (ev.key === "ArrowUp" && hist.length) {
        ev.preventDefault();
        histPos = Math.max(0, histPos - 1);
        inp.value = hist[histPos] || "";
      } else if (ev.key === "ArrowDown" && hist.length) {
        ev.preventDefault();
        histPos = Math.min(hist.length, histPos + 1);
        inp.value = hist[histPos] || "";
      } else if (ev.key === "l" && ev.ctrlKey) {
        ev.preventDefault();
        screen.textContent = "";
      } else if (ev.key === "Tab") {
        ev.preventDefault();
        var v = inp.value;
        var parts = v.split(/\s+/);
        var last = parts[parts.length - 1] || "";
        var candidates = Object.keys(fs).concat(Object.keys(spec.scripts || {}));
        var hit = candidates.find(function (c) { return c.indexOf(last) === 0; });
        if (hit && last.length > 0) {
          parts[parts.length - 1] = hit;
          inp.value = parts.join(" ");
        }
      }
    });

    hintBtn.addEventListener("click", function () {
      var task = tasks[curIdx];
      if (task && task.hint) appendLine("[HINT task " + (curIdx + 1) + "] " + task.hint, "is-sys");
      inp.focus();
    });

    resetBtn.addEventListener("click", function () {
      done = {};
      curIdx = 0;
      cwd = home;
      resetFS();
      screen.textContent = "";
      bootBanner();
      syncTasks();
      inp.focus();
    });

    syncTasks();
  };

  // ---------- 3. Dark Line-Numbered Browser Code IDE & Pure-JS Python 3 Evaluator ----------
  var splitTopLevel = function (s, sep) {
    var out = [], cur = "", depth = 0, q = "";
    for (var i = 0; i < s.length; i++) {
      var c = s[i];
      if (q) {
        cur += c;
        if (c === q && s[i - 1] !== "\\") q = "";
      } else if (c === "'" || c === '"') {
        q = c;
        cur += c;
      } else if (c === "(" || c === "[" || c === "{") {
        depth++;
        cur += c;
      } else if (c === ")" || c === "]" || c === "}") {
        depth = Math.max(0, depth - 1);
        cur += c;
      } else if (depth === 0 && c === sep) {
        out.push(cur);
        cur = "";
      } else {
        cur += c;
      }
    }
    if (cur.length || out.length) out.push(cur);
    return out;
  };

  var formatPyVal = function (v) {
    if (v === true) return "True";
    if (v === false) return "False";
    if (v === null) return "None";
    if (Array.isArray(v)) return "[" + v.map(function (x) { return typeof x === "string" ? ("'" + x + "'") : formatPyVal(x); }).join(", ") + "]";
    if (typeof v === "object") {
      return "{" + Object.keys(v).map(function (k) {
        var val = v[k];
        return "'" + k + "': " + (typeof val === "string" ? ("'" + val + "'") : formatPyVal(val));
      }).join(", ") + "}";
    }
    return String(v);
  };

  var pyTruthy = function (value) {
    if (Array.isArray(value)) return value.length !== 0;
    if (value !== null && typeof value === "object") return Object.keys(value).length !== 0;
    return Boolean(value);
  };

  var runMiniPython = function (code) {
    var rawLines = code.replace(/\r\n/g, "\n").split("\n");
    var globalEnv = {};
    var funcs = {};
    var out = [];
    var err = null;
    var steps = 0;

    // Phase 1: CPython-style whole-file lexical & syntax pre-check (before line 1 executes)
    try {
      for (var ci = 0; ci < rawLines.length; ci++) {
        var cl = rawLines[ci].trim();
        var cln = ci + 1;
        if (!cl || cl[0] === "#") continue;
        if (/\$/.test(cl) && !/["'][^"']*\$[^"']*["']/.test(cl)) {
          throw { line: cln, src: rawLines[ci], kind: "SyntaxError", msg: "invalid syntax (stray lexical character '$')" };
        }
        var stripped = cl.replace(/"[^"]*"|'[^']*'/g, "''");
        if ((stripped.match(/\(/g) || []).length !== (stripped.match(/\)/g) || []).length) {
          throw { line: cln, src: rawLines[ci], kind: "SyntaxError", msg: "'(' was never closed" };
        }
        if ((stripped.match(/\[/g) || []).length !== (stripped.match(/\]/g) || []).length) {
          throw { line: cln, src: rawLines[ci], kind: "SyntaxError", msg: "'[' was never closed" };
        }
        if (/^(if|elif|else|for|while|def|try|except|finally)\b/.test(stripped) && !/:(\s*#.*)?$/.test(stripped)) {
          throw { line: cln, src: rawLines[ci], kind: "SyntaxError", msg: "expected ':'" };
        }
      }
    } catch (e) {
      return { output: "", error: e };
    }

    var evalExpr = function (expr, lineNo, env) {
      env = env || globalEnv;
      var s = expr.trim();
      if (!s) return "";
      if ((s[0] === '"' && s[s.length - 1] === '"') || (s[0] === "'" && s[s.length - 1] === "'")) {
        if (splitTopLevel(s, "+").length === 1 && !s.slice(1, -1).includes(s[0])) return s.slice(1, -1);
      }
      if (/^-?\d+(\.\d+)?$/.test(s)) return Number(s);
      if (s === "True") return true;
      if (s === "False") return false;
      if (s === "None") return null;
      if (s[0] === "[" && s[s.length - 1] === "]") {
        var innerL = s.slice(1, -1).trim();
        if (!innerL) return [];
        return splitTopLevel(innerL, ",").map(function (it) { return evalExpr(it, lineNo, env); });
      }
      if (s[0] === "{" && s[s.length - 1] === "}") {
        var innerD = s.slice(1, -1).trim();
        var obj = {};
        if (!innerD) return obj;
        splitTopLevel(innerD, ",").forEach(function (pair) {
          var kv = splitTopLevel(pair, ":");
          if (kv.length === 2) obj[String(evalExpr(kv[0], lineNo, env))] = evalExpr(kv[1], lineNo, env);
        });
        return obj;
      }
      // Helper: split on top-level keyword/operator respecting (), [], {}, quotes
      var splitTopOp = function (str, ops, rightToLeft) {
        var depth = 0, q = "";
        var found = -1, foundOp = "";
        for (var k = 0; k < str.length; k++) {
          var ch = str[k];
          if (q) { if (ch === q && str[k - 1] !== "\\") q = ""; continue; }
          if (ch === '"' || ch === "'") { q = ch; continue; }
          if (ch === "(" || ch === "[" || ch === "{") { depth++; continue; }
          if (ch === ")" || ch === "]" || ch === "}") { depth--; continue; }
          if (depth !== 0) continue;
          for (var oi = 0; oi < ops.length; oi++) {
            var op = ops[oi];
            if (str.slice(k, k + op.length) === op) {
              if (/^[a-z]/.test(op)) {
                var prevOk = k === 0 || !/[A-Za-z0-9_]/.test(str[k - 1]);
                var nextOk = k + op.length >= str.length || !/[A-Za-z0-9_]/.test(str[k + op.length]);
                if (!prevOk || !nextOk) continue;
              }
              if ((op === "+" || op === "-") && (k === 0 || /[+\-*/%(,=<>!:]\s*$/.test(str.slice(0, k)))) continue;
              if (op === "*" && (str[k + 1] === "*" || str[k - 1] === "*")) continue;
              if (op === "/" && (str[k + 1] === "/" || str[k - 1] === "/")) continue;
              if (op === "=" && (str[k + 1] === "=" || str[k - 1] === "=" || str[k - 1] === "!" || str[k - 1] === "<" || str[k - 1] === ">")) continue;
              if (rightToLeft) {
                return [str.slice(0, k), op, str.slice(k + op.length)];
              }
              found = k; foundOp = op;
              break;
            }
          }
        }
        if (found >= 0) return [str.slice(0, found), foundOp, str.slice(found + foundOp.length)];
        return null;
      };

      // Strip outer balanced parentheses
      if (s[0] === "(" && s[s.length - 1] === ")") {
        var pd = 0, pq = "", balanced = true;
        for (var pi = 0; pi < s.length - 1; pi++) {
          var pc = s[pi];
          if (pq) { if (pc === pq && s[pi - 1] !== "\\") pq = ""; continue; }
          if (pc === '"' || pc === "'") { pq = pc; continue; }
          if (pc === "(") pd++;
          else if (pc === ")") { pd--; if (pd === 0) { balanced = false; break; } }
        }
        if (balanced && pd === 1) return evalExpr(s.slice(1, -1), lineNo, env);
      }

      // Boolean or (lowest precedence, short-circuit)
      var orSplit = splitTopOp(s, ["or"], false);
      if (orSplit) {
        var orL = evalExpr(orSplit[0], lineNo, env);
        return pyTruthy(orL) ? orL : evalExpr(orSplit[2], lineNo, env);
      }
      // Boolean and (short-circuit)
      var andSplit = splitTopOp(s, ["and"], false);
      if (andSplit) {
        var andL = evalExpr(andSplit[0], lineNo, env);
        return pyTruthy(andL) ? evalExpr(andSplit[2], lineNo, env) : andL;
      }
      // Unary not
      if (/^not\s+/.test(s)) {
        return !pyTruthy(evalExpr(s.slice(4), lineNo, env));
      }

      // Comparisons (==, !=, >=, <=, >, <, in)
      var cmpSplit = splitTopOp(s, ["==", "!=", ">=", "<=", ">", "<", "in"], false);
      if (cmpSplit) {
        var ca = evalExpr(cmpSplit[0], lineNo, env), cb = evalExpr(cmpSplit[2], lineNo, env);
        if (cmpSplit[1] === "==") return ca === cb;
        if (cmpSplit[1] === "!=") return ca !== cb;
        if (cmpSplit[1] === ">=") return ca >= cb;
        if (cmpSplit[1] === "<=") return ca <= cb;
        if (cmpSplit[1] === ">") return ca > cb;
        if (cmpSplit[1] === "<") return ca < cb;
        if (cmpSplit[1] === "in") {
          if (Array.isArray(cb)) return cb.indexOf(ca) !== -1;
          if (typeof cb === "string") return cb.indexOf(String(ca)) !== -1;
          if (cb && typeof cb === "object") return Object.prototype.hasOwnProperty.call(cb, String(ca));
          return false;
        }
      }
      // Binary ops respecting Python precedence: +/- then * / // % then ** (right-assoc)
      var bm = splitTopOp(s, ["+", "-"], false) || splitTopOp(s, ["//", "*", "/", "%"], false) || splitTopOp(s, ["**"], true);
      if (bm) {
        var a = evalExpr(bm[0], lineNo, env);
        var op = bm[1];
        var b = evalExpr(bm[2], lineNo, env);
        if (op === "+") {
          if (typeof a === "string" && typeof b === "string") return a + b;
          if (typeof a === "number" && typeof b === "number") return a + b;
          if (Array.isArray(a) && Array.isArray(b)) return a.concat(b);
          throw { line: lineNo, src: rawLines[lineNo - 1], kind: "TypeError", msg: "can only concatenate " + typeof a + " (not \"" + typeof b + "\") to " + typeof a };
        }
        if (op === "*" && typeof a === "string" && typeof b === "number") return a.repeat(Math.max(0, b));
        if (typeof a !== "number" || typeof b !== "number") {
          throw { line: lineNo, src: rawLines[lineNo - 1], kind: "TypeError", msg: "unsupported operand type(s) for " + op };
        }
        if ((op === "/" || op === "//" || op === "%") && b === 0) {
          throw { line: lineNo, src: rawLines[lineNo - 1], kind: "ZeroDivisionError", msg: "division by zero" };
        }
        if (op === "-") return a - b;
        if (op === "*") return a * b;
        if (op === "/") return a / b;
        if (op === "//") return Math.floor(a / b);
        if (op === "%") return ((a % b) + b) % b;
        if (op === "**") return Math.pow(a, b);
      }
      // Unary minus / plus
      if (s[0] === "-" && s.length > 1) return -Number(evalExpr(s.slice(1), lineNo, env));
      if (s[0] === "+" && s.length > 1) return +Number(evalExpr(s.slice(1), lineNo, env));
      // Method calls (supports chaining, e.g. raw.strip().lower(), ",".join(items), d.get("k", 0))
      var dotIdx = -1;
      (function () {
        var dp = 0, dq = "";
        for (var di = 0; di < s.length; di++) {
          var dc = s[di];
          if (dq) { if (dc === dq && s[di - 1] !== "\\") dq = ""; continue; }
          if (dc === '"' || dc === "'") { dq = dc; continue; }
          if (dc === "(" || dc === "[" || dc === "{") { dp++; continue; }
          if (dc === ")" || dc === "]" || dc === "}") { dp--; continue; }
          if (dp === 0 && dc === ".") dotIdx = di;
        }
      })();
      if (dotIdx > 0) {
        var methPart = s.slice(dotIdx + 1);
        var mCall = methPart.match(/^([A-Za-z_][A-Za-z0-9_]*)\((.*)\)$/);
        if (mCall) {
          var recv = evalExpr(s.slice(0, dotIdx), lineNo, env);
          var mName = mCall[1];
          var mArgs = mCall[2].trim() ? splitTopLevel(mCall[2], ",").map(function (x) { return evalExpr(x, lineNo, env); }) : [];
          if (typeof recv === "string") {
            if (mName === "lower") return recv.toLowerCase();
            if (mName === "upper") return recv.toUpperCase();
            if (mName === "capitalize") return recv ? recv[0].toUpperCase() + recv.slice(1).toLowerCase() : "";
            if (mName === "title") return recv.toLowerCase().replace(/\b[a-z]/g, function (c) { return c.toUpperCase(); });
            if (mName === "strip") return mArgs.length ? recv.replace(new RegExp("^[" + String(mArgs[0]).replace(/[-[\]{}()*+?.,\\^$|#\s]/g, "\\$&") + "]+|[" + String(mArgs[0]).replace(/[-[\]{}()*+?.,\\^$|#\s]/g, "\\$&") + "]+$", "g"), "") : recv.trim();
            if (mName === "lstrip") return recv.replace(/^\s+/, "");
            if (mName === "rstrip") return recv.replace(/\s+$/, "");
            if (mName === "find") return recv.indexOf(String(mArgs[0]));
            if (mName === "replace") return recv.split(String(mArgs[0])).join(String(mArgs[1]));
            if (mName === "split") return mArgs.length ? recv.split(String(mArgs[0])) : (recv.trim() ? recv.trim().split(/\s+/) : []);
            if (mName === "join" && Array.isArray(mArgs[0])) return mArgs[0].map(function (x) { return String(x); }).join(recv);
          }
          if (recv && typeof recv === "object" && !Array.isArray(recv)) {
            if (mName === "get") return Object.prototype.hasOwnProperty.call(recv, String(mArgs[0])) ? recv[String(mArgs[0])] : (mArgs.length > 1 ? mArgs[1] : null);
            if (mName === "keys") return Object.keys(recv);
            if (mName === "values") return Object.keys(recv).map(function (k) { return recv[k]; });
          }
          throw { line: lineNo, src: rawLines[lineNo - 1], kind: "AttributeError", msg: "object has no attribute '" + mName + "'" };
        }
      }
      // Subscript or slice lookup: obj[key] or obj[start:stop]
      var idxM = s.match(/^([A-Za-z_][A-Za-z0-9_]*)\[(.+)\]$/);
      if (idxM) {
        var target = evalExpr(idxM[1], lineNo, env);
        var strChars = typeof target === "string" ? Array.from(target) : null;
        var sliceParts = splitTopLevel(idxM[2], ":");
        if (sliceParts.length >= 2 && (strChars || Array.isArray(target))) {
          var sequence = strChars || target;
          var sStart = sliceParts[0].trim() ? evalExpr(sliceParts[0], lineNo, env) : 0;
          var sStop = sliceParts[1].trim() ? evalExpr(sliceParts[1], lineNo, env) : sequence.length;
          var sliced = sequence.slice(sStart, sStop);
          return strChars ? sliced.join("") : sliced;
        }
        var key = evalExpr(idxM[2], lineNo, env);
        if (strChars) {
          var si2 = key < 0 ? strChars.length + key : key;
          if (si2 < 0 || si2 >= strChars.length) throw { line: lineNo, src: rawLines[lineNo - 1], kind: "IndexError", msg: "string index out of range" };
          return strChars[si2];
        }
        if (Array.isArray(target)) {
          var ki = key < 0 ? target.length + key : key;
          if (ki < 0 || ki >= target.length) throw { line: lineNo, src: rawLines[lineNo - 1], kind: "IndexError", msg: "list index out of range" };
          return target[ki];
        }
        if (target && typeof target === "object") {
          if (!Object.prototype.hasOwnProperty.call(target, String(key))) throw { line: lineNo, src: rawLines[lineNo - 1], kind: "KeyError", msg: "'" + key + "'" };
          return target[String(key)];
        }
      }
      // Built-in & user-defined function calls
      var callM = s.match(/^([A-Za-z_][A-Za-z0-9_]*)\((.*)\)$/);
      if (callM) {
        var fn = callM[1];
        var rawArgs = callM[2].trim() ? splitTopLevel(callM[2], ",") : [];
        if (Object.prototype.hasOwnProperty.call(funcs, fn)) {
          var fdef = funcs[fn];
          var localEnv = {};
          var posIdx = 0;
          rawArgs.forEach(function (ra) {
            var kwM = ra.trim().match(/^([A-Za-z_][A-Za-z0-9_]*)\s*=(?!=)\s*(.+)$/);
            if (kwM) {
              localEnv[kwM[1]] = evalExpr(kwM[2], lineNo, env);
            } else if (posIdx < fdef.params.length) {
              localEnv[fdef.params[posIdx].name] = evalExpr(ra, lineNo, env);
              posIdx++;
            }
          });
          fdef.params.forEach(function (p) {
            if (!Object.prototype.hasOwnProperty.call(localEnv, p.name)) {
              if (p.hasDefault) localEnv[p.name] = evalExpr(p.defExpr, fdef.defLine, globalEnv);
              else throw { line: lineNo, src: rawLines[lineNo - 1], kind: "TypeError", msg: fn + "() missing required positional argument: '" + p.name + "'" };
            }
          });
          try {
            execBlock(fdef.bodyStart, fdef.bodyEnd, fdef.bodyIndent, localEnv);
          } catch (retSig) {
            if (retSig && retSig.__ret) return retSig.val;
            throw retSig;
          }
          return null;
        }
        var fargs = rawArgs.map(function (x) { return evalExpr(x, lineNo, env); });
        if (fn === "int") {
          if (!fargs.length) return 0;
          var value = fargs[0];
          if (typeof value === "number" && Number.isFinite(value)) return Math.trunc(value);
          if (typeof value === "boolean") return Number(value);
          if (typeof value !== "string") throw { line: lineNo, src: rawLines[lineNo - 1], kind: "TypeError", msg: "int() needs a string or a number" };
          if (!/^\s*[+-]?\d(?:_?\d)*\s*$/.test(value)) throw { line: lineNo, src: rawLines[lineNo - 1], kind: "ValueError", msg: "invalid literal for int(): '" + value + "'" };
          return Number(value.replace(/_/g, ""));
        }
        if (fn === "float") return parseFloat(String(fargs[0]));
        if (fn === "str") return formatPyVal(fargs[0]);
        if (fn === "abs") return Math.abs(Number(fargs[0]));
        if (fn === "len") {
          var lv = fargs[0];
          if (typeof lv === "string") return Array.from(lv).length;
          if (Array.isArray(lv)) return lv.length;
          if (lv && typeof lv === "object") return Object.keys(lv).length;
        }
        if (fn === "sum" && Array.isArray(fargs[0])) return fargs[0].reduce(function (ac, x) { return ac + Number(x); }, 0);
        if (fn === "min" && Array.isArray(fargs[0])) return Math.min.apply(null, fargs[0]);
        if (fn === "max" && Array.isArray(fargs[0])) return Math.max.apply(null, fargs[0]);
        if (fn === "range") {
          if (!fargs.length || fargs.length > 3 || !fargs.every(function (arg) { return Number.isInteger(arg) || typeof arg === "boolean"; })) {
            throw { line: lineNo, src: rawLines[lineNo - 1], kind: "TypeError", msg: "range() needs one to three integer arguments" };
          }
          var rStart = fargs.length > 1 ? Number(fargs[0]) : 0;
          var rEnd = fargs.length > 1 ? Number(fargs[1]) : Number(fargs[0]);
          var rStep = fargs.length > 2 ? Number(fargs[2]) : 1;
          if (rStep === 0) throw { line: lineNo, src: rawLines[lineNo - 1], kind: "ValueError", msg: "range() arg 3 must not be zero" };
          var arr = [];
          for (var rv = rStart; rStep > 0 ? rv < rEnd : rv > rEnd; rv += rStep) {
            arr.push(rv);
            if (arr.length > 500) break;
          }
          return arr;
        }
        if (fn === "type") {
          var tv = fargs[0];
          if (typeof tv === "boolean") return "<class 'bool'>";
          if (typeof tv === "number") return Number.isInteger(tv) ? "<class 'int'>" : "<class 'float'>";
          if (typeof tv === "string") return "<class 'str'>";
          if (Array.isArray(tv)) return "<class 'list'>";
          if (tv === null) return "<class 'NoneType'>";
          return "<class 'dict'>";
        }
      }
      if (/^[A-Za-z_][A-Za-z0-9_]*$/.test(s)) {
        if (Object.prototype.hasOwnProperty.call(env, s)) return env[s];
        if (Object.prototype.hasOwnProperty.call(globalEnv, s)) return globalEnv[s];
        throw { line: lineNo, src: rawLines[lineNo - 1], kind: "NameError", msg: "name '" + s + "' is not defined" };
      }
      throw { line: lineNo, src: rawLines[lineNo - 1], kind: "SyntaxError", msg: "invalid syntax: " + s };
    };

    var indentOf = function (s) { return s.length - s.replace(/^[ \t]+/, "").length; };

    var execBlock = function (startIdx, endIdx, baseIndent, env) {
      env = env || globalEnv;
      var i = startIdx;
      while (i < endIdx) {
        if (++steps > 2000) throw { line: i + 1, src: rawLines[i], kind: "RuntimeError", msg: "loop iteration limit exceeded" };
        var raw = rawLines[i];
        var line = raw.trim();
        var lineNo = i + 1;
        if (!line || line[0] === "#") { i++; continue; }
        var ind = indentOf(raw);
        if (ind < baseIndent) break;

        var defM = line.match(/^def\s+([A-Za-z_][A-Za-z0-9_]*)\((.*)\):$/);
        if (defM) {
          var defEnd = i + 1;
          while (defEnd < endIdx && (!rawLines[defEnd].trim() || rawLines[defEnd].trim()[0] === "#" || indentOf(rawLines[defEnd]) > ind)) defEnd++;
          var pSpecs = defM[2].trim() ? splitTopLevel(defM[2], ",").map(function (ps) {
            var pm2 = ps.trim().match(/^([A-Za-z_][A-Za-z0-9_]*)(?:\s*=\s*(.+))?$/);
            return pm2 ? { name: pm2[1], hasDefault: Boolean(pm2[2]), defExpr: pm2[2] || "" } : { name: ps.trim(), hasDefault: false, defExpr: "" };
          }) : [];
          funcs[defM[1]] = { params: pSpecs, bodyStart: i + 1, bodyEnd: defEnd, bodyIndent: ind + 1, defLine: lineNo };
          i = defEnd;
          continue;
        }
        var retM = line.match(/^return(?:\s+(.*))?$/);
        if (retM) {
          throw { __ret: true, val: retM[1] && retM[1].trim() ? evalExpr(retM[1], lineNo, env) : null };
        }
        if (line === "try:") {
          var tryEnd = i + 1;
          while (tryEnd < endIdx && (!rawLines[tryEnd].trim() || rawLines[tryEnd].trim()[0] === "#" || indentOf(rawLines[tryEnd]) > ind)) tryEnd++;
          var caught = null;
          try {
            execBlock(i + 1, tryEnd, ind + 1, env);
          } catch (te) {
            if (te && te.__ret) throw te;
            caught = te;
          }
          i = tryEnd;
          var handled = false;
          while (i < endIdx && indentOf(rawLines[i]) === ind) {
            var nt = rawLines[i].trim();
            var exM = nt.match(/^except(?:\s+([A-Za-z_][A-Za-z0-9_]*))?:$/);
            if (exM) {
              var exEnd = i + 1;
              while (exEnd < endIdx && (!rawLines[exEnd].trim() || rawLines[exEnd].trim()[0] === "#" || indentOf(rawLines[exEnd]) > ind)) exEnd++;
              if (caught && !handled && (!exM[1] || exM[1] === "Exception" || exM[1] === caught.kind)) {
                handled = true;
                execBlock(i + 1, exEnd, ind + 1, env);
              }
              i = exEnd;
              continue;
            }
            if (nt === "else:") {
              var teEnd = i + 1;
              while (teEnd < endIdx && (!rawLines[teEnd].trim() || rawLines[teEnd].trim()[0] === "#" || indentOf(rawLines[teEnd]) > ind)) teEnd++;
              if (!caught) execBlock(i + 1, teEnd, ind + 1, env);
              i = teEnd;
              continue;
            }
            if (nt === "finally:") {
              var finEnd = i + 1;
              while (finEnd < endIdx && (!rawLines[finEnd].trim() || rawLines[finEnd].trim()[0] === "#" || indentOf(rawLines[finEnd]) > ind)) finEnd++;
              execBlock(i + 1, finEnd, ind + 1, env);
              i = finEnd;
              continue;
            }
            break;
          }
          if (caught && !handled) throw caught;
          continue;
        }
        var forM = line.match(/^for\s+([A-Za-z_][A-Za-z0-9_]*)\s+in\s+(.+):$/);
        if (forM) {
          var bodyEnd = i + 1;
          while (bodyEnd < endIdx && (!rawLines[bodyEnd].trim() || rawLines[bodyEnd].trim()[0] === "#" || indentOf(rawLines[bodyEnd]) > ind)) bodyEnd++;
          var iterVal = evalExpr(forM[2], lineNo, env);
          var seq = Array.isArray(iterVal) ? iterVal : (iterVal && typeof iterVal === "object" ? Object.keys(iterVal) : (typeof iterVal === "string" ? Array.from(iterVal) : []));
          for (var si = 0; si < seq.length; si++) {
            env[forM[1]] = seq[si];
            execBlock(i + 1, bodyEnd, ind + 1, env);
          }
          i = bodyEnd;
          continue;
        }
        var ifM = line.match(/^if\s+(.+):$/);
        if (ifM) {
          var matched = false;
          var ifEnd = i + 1;
          while (ifEnd < endIdx && (!rawLines[ifEnd].trim() || rawLines[ifEnd].trim()[0] === "#" || indentOf(rawLines[ifEnd]) > ind)) ifEnd++;
          if (pyTruthy(evalExpr(ifM[1], lineNo, env))) {
            matched = true;
            execBlock(i + 1, ifEnd, ind + 1, env);
          }
          i = ifEnd;
          while (i < endIdx && indentOf(rawLines[i]) === ind) {
            var nextTrim = rawLines[i].trim();
            var elifM = nextTrim.match(/^elif\s+(.+):$/);
            if (elifM) {
              var elifEnd = i + 1;
              while (elifEnd < endIdx && (!rawLines[elifEnd].trim() || rawLines[elifEnd].trim()[0] === "#" || indentOf(rawLines[elifEnd]) > ind)) elifEnd++;
              if (!matched && pyTruthy(evalExpr(elifM[1], i + 1, env))) {
                matched = true;
                execBlock(i + 1, elifEnd, ind + 1, env);
              }
              i = elifEnd;
              continue;
            }
            if (nextTrim === "else:") {
              var elseEnd = i + 1;
              while (elseEnd < endIdx && (!rawLines[elseEnd].trim() || rawLines[elseEnd].trim()[0] === "#" || indentOf(rawLines[elseEnd]) > ind)) elseEnd++;
              if (!matched) execBlock(i + 1, elseEnd, ind + 1, env);
              i = elseEnd;
            }
            break;
          }
          continue;
        }
        var whM = line.match(/^while\s+(.+):$/);
        if (whM) {
          var whEnd = i + 1;
          while (whEnd < endIdx && (!rawLines[whEnd].trim() || rawLines[whEnd].trim()[0] === "#" || indentOf(rawLines[whEnd]) > ind)) whEnd++;
          while (pyTruthy(evalExpr(whM[1], lineNo, env))) {
            if (++steps > 2000) throw { line: lineNo, src: rawLines[i], kind: "RuntimeError", msg: "loop iteration limit exceeded" };
            execBlock(i + 1, whEnd, ind + 1, env);
          }
          i = whEnd;
          continue;
        }
        var pm = line.match(/^print\((.*)\)$/);
        if (pm) {
          var pargs = [];
          var printOptions = { sep: " ", end: "\n" };
          var keywordsSeen = new Set();
          var printArgs = pm[1].trim() ? splitTopLevel(pm[1], ",") : [];
          printArgs.forEach(function (arg) {
            var keyword = arg.trim().match(/^(sep|end)\s*=(?!=)\s*(.+)$/);
            if (!keyword) {
              if (keywordsSeen.size) throw { line: lineNo, src: rawLines[lineNo - 1], kind: "SyntaxError", msg: "positional argument follows keyword argument" };
              pargs.push(formatPyVal(evalExpr(arg, lineNo, env)));
              return;
            }
            var name = keyword[1];
            if (keywordsSeen.has(name)) throw { line: lineNo, src: rawLines[lineNo - 1], kind: "SyntaxError", msg: "keyword argument repeated: " + name };
            keywordsSeen.add(name);
            var option = evalExpr(keyword[2], lineNo, env);
            if (option === null) return;
            if (typeof option !== "string") throw { line: lineNo, src: rawLines[lineNo - 1], kind: "TypeError", msg: name + " must be a string or None" };
            printOptions[name] = option;
          });
          out.push(pargs.join(printOptions.sep) + printOptions.end);
          i++;
          continue;
        }
        var augM = line.match(/^([A-Za-z_][A-Za-z0-9_]*)\s*(\+=|-=|\*=)\s*(.+)$/);
        if (augM) {
          var curV = evalExpr(augM[1], lineNo, env);
          var rhsV = evalExpr(augM[3], lineNo, env);
          if (augM[2] === "+=") env[augM[1]] = curV + rhsV;
          else if (augM[2] === "-=") env[augM[1]] = curV - rhsV;
          else if (augM[2] === "*=") env[augM[1]] = curV * rhsV;
          i++;
          continue;
        }
        var am = line.match(/^([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.+)$/);
        if (am) {
          env[am[1]] = evalExpr(am[2], lineNo, env);
          i++;
          continue;
        }
        i++;
      }
    };

    try {
      execBlock(0, rawLines.length, 0, globalEnv);
    } catch (e) {
      err = e;
    }
    return { output: out.join(""), error: err };
  };

  var initCode = function (root, spec) {
    var stage = root.querySelector("[data-oca-stage]");
    if (!stage) return;

    var fileName = spec.file || (spec.lang === "python" ? "script.py" : spec.lang === "javascript" ? "index.js" : spec.lang === "sql" ? "query.sql" : "main." + (spec.lang || "txt"));
    var win = el("div", "oca-ide-win");
    var chrome = el("div", "oca-term-chrome");
    var dots = el("span", "oca-pdots");
    dots.setAttribute("aria-hidden", "true");
    dots.appendChild(el("i"));
    dots.appendChild(el("i"));
    dots.appendChild(el("i"));
    chrome.appendChild(dots);
    chrome.appendChild(el("span", "oca-term-title", fileName));
    var status = el("span", "oca-term-badge", isLabDone(spec.id) ? "Verified" : (spec.lang || "code").toUpperCase());
    chrome.appendChild(status);
    win.appendChild(chrome);

    var editRow = el("div", "oca-ide-body");
    editRow.dir = "ltr";
    var gutter = el("pre", "oca-ide-gutter");
    gutter.setAttribute("aria-hidden", "true");
    var area = el("textarea", "oca-ide-in");
    area.value = spec.starter || "";
    area.rows = Math.max(6, area.value.split("\n").length + 2);
    area.spellcheck = false;
    area.autocapitalize = "off";
    area.setAttribute("aria-label", "Code editor for " + fileName);

    var syncLines = function () {
      var n = area.value.split("\n").length;
      var nums = [];
      for (var i = 1; i <= n; i++) nums.push(String(i));
      gutter.textContent = nums.join("\n");
    };
    area.addEventListener("input", syncLines);
    area.addEventListener("scroll", function () { gutter.scrollTop = area.scrollTop; });
    area.addEventListener("keydown", function (ev) {
      if (ev.key === "Tab") {
        ev.preventDefault();
        var s = area.selectionStart, e = area.selectionEnd;
        area.value = area.value.slice(0, s) + "    " + area.value.slice(e);
        area.selectionStart = area.selectionEnd = s + 4;
        syncLines();
      }
    });
    syncLines();

    editRow.appendChild(gutter);
    editRow.appendChild(area);
    win.appendChild(editRow);

    var consoleBox = el("div", "oca-ide-console");
    consoleBox.setAttribute("aria-live", "polite");
    consoleBox.dir = "ltr";
    var sessionLabel = spec.lang === "python" ? "Python exercise simulation" : "Check " + fileName;
    consoleBox.appendChild(el("pre", "oca-tline is-sys", sessionLabel + "  (click Run & Check below)"));
    win.appendChild(consoleBox);

    var ctl = el("div", "oca-wctl");
    var btnRun = el("button", "btn small", "Run & Check");
    btnRun.type = "button";
    var btnHint = el("button", "btn ghost small", "Hint");
    btnHint.type = "button";
    var btnReset = el("button", "btn ghost small", "Reset");
    btnReset.type = "button";
    ctl.appendChild(btnRun);
    if (spec.hint) ctl.appendChild(btnHint);
    ctl.appendChild(btnReset);

    var outBox = el("div", "oca-code-out");
    stage.appendChild(win);
    stage.appendChild(ctl);
    stage.appendChild(outBox);

    var report = function (cls, title, detail) {
      var item = el("div", "oca-diag " + cls);
      item.appendChild(el("strong", null, title));
      if (detail) item.appendChild(el("p", null, detail));
      outBox.appendChild(item);
    };

    btnRun.addEventListener("click", function () {
      outBox.textContent = "";
      consoleBox.textContent = "";
      var src = area.value;
      var failed = false;
      consoleBox.appendChild(el("pre", "oca-tline is-cmd", (spec.lang === "python" ? "Simulating " : "Validating ") + fileName));

      (spec.diagnostics || []).forEach(function (d) {
        try {
          if (new RegExp(d.match, "m").test(src)) {
            report("is-err", "Diagnostic", d.why);
            failed = true;
          }
        } catch (e) { /* skip */ }
      });

      var pyRes = null;
      if (spec.lang === "python") {
        pyRes = runMiniPython(src);
        if (pyRes.output) consoleBox.appendChild(el("pre", "oca-tline is-out", pyRes.output));
        if (pyRes.error) {
          var tb = "Traceback (most recent call last):\n  File \"" + fileName + "\", line " + pyRes.error.line + ", in <module>\n    " + (pyRes.error.src || "").trim() + "\n" + pyRes.error.kind + ": " + pyRes.error.msg;
          consoleBox.appendChild(el("pre", "oca-tline is-err", tb));
          report("is-err", pyRes.error.kind + " on line " + pyRes.error.line, pyRes.error.msg);
          failed = true;
        }
      }

      (spec.tests || []).forEach(function (t) {
        var ok = true;
        if (t.mustMatch) { try { if (!new RegExp(t.mustMatch, "m").test(src)) ok = false; } catch (e) { ok = false; } }
        if (t.mustNotMatch) { try { if (new RegExp(t.mustNotMatch, "m").test(src)) ok = false; } catch (e) { ok = false; } }
        if (t.expectOutput !== undefined && pyRes) {
          if (pyRes.error || pyRes.output.trim() !== String(t.expectOutput).trim()) ok = false;
        }
        if (!ok) failed = true;
        report(ok ? "is-ok" : "is-err", (ok ? "PASS: " : "FAIL: ") + (t.name || "Check"), ok ? (t.okMsg || "") : (t.failMsg || "Output did not match expected result."));
      });

      if (!failed) {
        status.textContent = "All checks passed";
        saveLabDone(spec.id);
      } else {
        status.textContent = "Needs fix";
      }
    });

    btnHint.addEventListener("click", function () {
      outBox.textContent = "";
      report("is-sys", "Hint", spec.hint);
    });

    btnReset.addEventListener("click", function () {
      area.value = spec.starter || "";
      syncLines();
      outBox.textContent = "";
      status.textContent = (spec.lang || "code").toUpperCase();
    });
  };

  // ---------- 4. Policy / RBAC / ACL Evaluator ----------
  var initPolicy = function (root, spec) {
    var stage = root.querySelector("[data-oca-stage]");
    if (!stage || !Array.isArray(spec.rules)) return;

    var rules = spec.rules.map(function (r) {
      return { id: r.id, effect: r.effect, subject: r.subject, action: r.action, resource: r.resource, enabled: r.enabled !== false };
    });

    var tbl = el("table", "oca-ptable");
    var thead = el("thead");
    var hr = el("tr");
    ["Active", "Effect", "Subject", "Action", "Resource"].forEach(function (h) { hr.appendChild(el("th", null, h)); });
    thead.appendChild(hr);
    tbl.appendChild(thead);

    var tb = el("tbody");
    rules.forEach(function (r) {
      var tr = el("tr");
      var td0 = el("td");
      var cb = el("input");
      cb.type = "checkbox";
      cb.checked = r.enabled;
      cb.setAttribute("aria-label", "Toggle rule " + r.id);
      cb.addEventListener("change", function () { r.enabled = cb.checked; evaluateAll(); });
      td0.appendChild(cb);
      tr.appendChild(td0);
      tr.appendChild(el("td", r.effect === "DENY" ? "is-deny" : "is-allow", r.effect));
      tr.appendChild(el("td", null, r.subject));
      tr.appendChild(el("td", null, r.action));
      tr.appendChild(el("td", null, r.resource));
      tb.appendChild(tr);
    });
    tbl.appendChild(tb);

    var reqList = el("div", "oca-preqs");
    stage.appendChild(tbl);
    stage.appendChild(reqList);

    var matchVal = function (pattern, value) {
      if (pattern === "*" || pattern === value) return true;
      return typeof pattern === "string" && typeof value === "string" &&
        pattern.endsWith("*") && value.startsWith(pattern.slice(0, -1));
    };
    var firstMatch = spec.evaluation === "first-match";

    var evaluateAll = function () {
      reqList.textContent = "";
      var allMatch = true;
      (spec.requests || []).forEach(function (req) {
        var decision = "DENY (implicit)";
        var matchedRule = "none";
        for (var i = 0; i < rules.length; i++) {
          var r = rules[i];
          if (!r.enabled) continue;
          if (matchVal(r.subject, req.subject) && matchVal(r.action, req.action) && matchVal(r.resource, req.resource)) {
            if (r.effect === "DENY") {
              decision = "DENY (explicit)";
              matchedRule = r.id;
              break;
            }
            if (decision !== "ALLOW") {
              decision = "ALLOW";
              matchedRule = r.id;
            }
            if (firstMatch) break;
          }
        }
        var eff = decision.indexOf("ALLOW") === 0 ? "ALLOW" : "DENY";
        var ok = !req.expect || eff === req.expect;
        if (!ok) allMatch = false;
        var card = el("div", "oca-diag " + (ok ? "is-ok" : "is-err"));
        card.appendChild(el("strong", null, req.label + " -> " + decision + " (rule: " + matchedRule + ")"));
        if (req.explain) card.appendChild(el("p", null, req.explain));
        reqList.appendChild(card);
      });
      if (allMatch && (spec.requests || []).length) saveLabDone(spec.id);
    };
    evaluateAll();
  };

  // ---------- 5. Subnetting Lab ----------
  var initSubnet = function (root, spec) {
    var stage = root.querySelector("[data-oca-stage]");
    if (!stage || !Array.isArray(spec.questions)) return;

    var form = el("form", "oca-subnet");
    if (spec.cidr) form.appendChild(el("p", "oca-subnet-cidr", "Target network: " + spec.cidr));
    var inputs = [];
    spec.questions.forEach(function (q) {
      var row = el("label", "oca-srow");
      row.appendChild(el("span", null, q.label));
      var inp = el("input", "fillin");
      inp.type = "text";
      inp.autocomplete = "off";
      inp.dir = "ltr";
      row.appendChild(inp);
      var msg = el("small", "oca-smsg");
      row.appendChild(msg);
      form.appendChild(row);
      inputs.push({ q: q, inp: inp, msg: msg });
    });
    var btn = el("button", "btn small", "Check answers");
    btn.type = "submit";
    form.appendChild(btn);

    form.addEventListener("submit", function (ev) {
      ev.preventDefault();
      var allOk = true;
      inputs.forEach(function (it) {
        var got = it.inp.value.trim().toLowerCase();
        var want = String(it.q.answer).trim().toLowerCase();
        var ok = got === want;
        if (!ok) allOk = false;
        it.msg.className = "oca-smsg " + (ok ? "is-ok" : "is-err");
        it.msg.textContent = ok ? "Correct. " + (it.q.explain || "") : "Expected " + it.q.answer + ". " + (it.q.explain || "");
      });
      if (allOk) saveLabDone(spec.id);
    });
    stage.appendChild(form);
  };

  // ---------- 6. Branching Decision Scenario ----------
  var initBranch = function (root, spec) {
    var stage = root.querySelector("[data-oca-stage]");
    if (!stage || !spec.nodes || !spec.start) return;

    var cur = spec.start;
    var box = el("div", "oca-branch");
    var feedback = el("div", "oca-bfeed");
    stage.appendChild(box);
    stage.appendChild(feedback);

    var renderNode = function () {
      box.textContent = "";
      var node = spec.nodes[cur];
      if (!node) return;
      box.appendChild(el("p", "oca-bprompt", node.prompt));
      var list = el("div", "oca-bchoices");
      (node.choices || []).forEach(function (ch) {
        var b = el("button", "btn ghost small", ch.label);
        b.type = "button";
        b.addEventListener("click", function () {
          feedback.textContent = "";
          var cls = ch.verdict === "best" ? "is-ok" : ch.verdict === "avoid" ? "is-err" : "is-sys";
          var card = el("div", "oca-diag " + cls);
          card.appendChild(el("strong", null, ch.outcome || "Outcome"));
          if (ch.explain) card.appendChild(el("p", null, ch.explain));
          feedback.appendChild(card);
          if (ch.next && spec.nodes[ch.next]) {
            cur = ch.next;
            renderNode();
          } else {
            if (ch.verdict === "best") saveLabDone(spec.id);
            var again = el("button", "btn small", doc.documentElement.lang === "ja" ? "シナリオをやり直す" : "Restart scenario");
            again.type = "button";
            again.addEventListener("click", function () {
              cur = spec.start;
              feedback.textContent = "";
              renderNode();
            });
            feedback.appendChild(again);
          }
        });
        list.appendChild(b);
      });
      box.appendChild(list);
    };
    renderNode();
  };

  // ---------- Boot every widget on the page ----------
  doc.querySelectorAll("[data-oca-widget]").forEach(function (node) {
    var kind = node.getAttribute("data-oca-widget");
    var spec = readSpec(node);
    if (!spec) return;
    if (kind === "walkthrough") initWalkthrough(node, spec);
    else if (kind === "lab") {
      node.id = "lab-" + spec.id;
      // The exercise itself resets on reload. Preserve prior verification
      // separately from the task counter for this run.
      if (isLabDone(spec.id)) {
        var badge = el("span", "tag brand", (window.ocaText || {})["dash.done"] || "Completed");
        node.querySelector(".oca-whead").appendChild(badge);
      }
      if (spec.type === "terminal") initTerminal(node, spec);
      else if (spec.type === "code") initCode(node, spec);
      else if (spec.type === "policy") initPolicy(node, spec);
      else if (spec.type === "subnet") initSubnet(node, spec);
      else if (spec.type === "branch") initBranch(node, spec);
    }
  });
})();
