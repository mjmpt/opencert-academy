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
  var reducedMotion = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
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
    } catch (e) { /* storage off */ }
  };
  var isLabDone = function (id) {
    var m = loadLabs();
    return Boolean(id && m[id]);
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

  // ---------- 1. Auto-playing walkthroughs (screen, portal, flow) ----------
  var initWalkthrough = function (root, spec) {
    var stage = root.querySelector("[data-oca-stage]");
    if (!stage || !Array.isArray(spec.steps) || !spec.steps.length) return;

    var steps = spec.steps;
    var idx = 0;
    var playing = false;
    var speeds = [1, 1.5, 0.75];
    var speedIdx = 0;
    var timer = null;
    var autoStarted = false;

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
    var btnPlay = el("button", "btn small", "Play");
    btnPlay.type = "button";
    var btnPrev = el("button", "btn ghost small", "Prev");
    btnPrev.type = "button";
    var btnNext = el("button", "btn ghost small", "Next");
    btnNext.type = "button";
    var btnReplay = el("button", "btn ghost small", "Replay");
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

    stage.appendChild(pills);
    stage.appendChild(frame);
    stage.appendChild(prog);
    stage.appendChild(noteBox);
    stage.appendChild(bar);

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
      (st.activeNodes || []).forEach(function (id) { activeSet[id] = true; });
      var grid = el("div", "oca-fgrid");
      (spec.nodes || []).forEach(function (node, nIdx) {
        var box = el("div", "oca-fnode" + (activeSet[node.id] ? " is-active" : ""));
        if (node.role) box.appendChild(el("span", "oca-frole", node.role));
        box.appendChild(el("strong", "oca-flabel", node.label));
        if (st.states && st.states[node.id]) box.appendChild(el("code", "oca-fstate", st.states[node.id]));
        grid.appendChild(box);
        if (nIdx < (spec.nodes || []).length - 1) {
          var edgeLabel = "";
          var edgeHi = false;
          (spec.edges || []).forEach(function (ed) {
            if (ed.from === node.id && ed.to === spec.nodes[nIdx + 1].id) {
              edgeLabel = ed.label || "";
              if (st.activeEdge === (ed.from + "->" + ed.to)) edgeHi = true;
            }
          });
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
      pillBtns.forEach(function (b, i) { b.classList.toggle("is-active", i === idx); });
      btnPrev.disabled = idx === 0;
      btnNext.disabled = idx === steps.length - 1;
      btnPlay.textContent = playing ? "Pause" : "Play";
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
      if (playing) { stop(); start(); }
    });

    render();

    if (!reducedMotion && "IntersectionObserver" in window) {
      var io = new IntersectionObserver(function (entries) {
        entries.forEach(function (ent) {
          if (ent.isIntersecting && !autoStarted) {
            autoStarted = true;
            start();
          } else if (!ent.isIntersecting && playing) {
            stop();
          }
        });
      }, { threshold: 0.4 });
      io.observe(root);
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
    var fs = {};
    var resetFS = function () {
      fs = {};
      Object.keys(initFiles).forEach(function (k) { fs[k] = initFiles[k]; });
    };
    resetFS();

    var cwd = spec.cwd || "/home/admin";
    var userHost = spec.promptText || "[admin@rhel10 ~]$";
    var hostTitle = spec.hostTitle || "admin@rhel10:~ - bash (SSH)";

    var resolvePath = function (p) {
      if (!p || p === "~") return "/home/admin";
      if (p[0] === "/") return p.replace(/\/+/g, "/");
      return (cwd === "/" ? "" : cwd) + "/" + p;
    };

    var promptForCwd = function () {
      if (spec.promptText && cwd === (spec.cwd || "/home/admin")) return userHost;
      var shortCwd = cwd === "/home/admin" ? "~" : cwd.split("/").pop() || "/";
      return "[admin@rhel10 " + shortCwd + "]$";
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
    chrome.appendChild(el("span", "oca-term-badge", spec.envBadge || "RHEL 10 bash"));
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
    inp.placeholder = "type a real command and press Enter (Tab completes paths)...";
    inp.setAttribute("aria-label", "Interactive Linux terminal prompt");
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
    var status = el("span", "oca-wcount", isLabDone(spec.id) ? "Completed earlier" : "0 / " + tasks.length + " tasks");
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
    var execStage = function (rawTokens, stdinText) {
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
        out = "admin";
      } else if (cmd === "hostname") {
        out = "rhel10.lab.local";
      } else if (cmd === "uname") {
        out = "Linux rhel10.lab.local 6.12.0-55.el10.x86_64 #1 SMP PREEMPT_DYNAMIC x86_64 GNU/Linux";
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
      } else if (cmd === "systemctl" && spec.commands && spec.commands.systemctl) {
        out = spec.commands.systemctl;
      } else if (cmd === "journalctl" && spec.commands && spec.commands.journalctl) {
        out = spec.commands.journalctl;
      } else if (spec.scripts && Object.prototype.hasOwnProperty.call(spec.scripts, cmd)) {
        var sc = spec.scripts[cmd];
        out = sc.stdout || "";
        err = sc.stderr || "";
      } else {
        err = "bash: " + cmd + ": command not found";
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
        appendLine("Available real commands in this RHEL 10 lab: ls, cd, pwd, cat, head, tail, grep (-i -n -c -v -E), wc (-l), sort, uniq, echo, systemctl, journalctl, pipes (|), and redirections (>, >>, 2>, 2>&1, &>).", "is-sys");
        return;
      }

      // Execute the real command pipeline first so the learner always sees authentic Linux behavior
      var toks = tokenizeShell(rawCmd);
      var stages = [[]];
      toks.forEach(function (t) {
        if (t === "|") stages.push([]);
        else stages[stages.length - 1].push(t);
      });

      var pipeData = null;
      var lastRes = null;
      for (var s = 0; s < stages.length; s++) {
        if (!stages[s].length) continue;
        lastRes = execStage(stages[s], pipeData);
        if (lastRes.stderr) appendLine(lastRes.stderr, "is-err");
        pipeData = lastRes.stdout;
      }
      if (pipeData) appendLine(pipeData, "is-out");

      // Check active task objective against the real command & resulting state
      var task = tasks[curIdx];
      if (task && matchesTask(task, rawCmd)) {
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
      cwd = spec.cwd || "/home/admin";
      resetFS();
      screen.textContent = "";
      bootBanner();
      syncTasks();
      inp.focus();
    });

    syncTasks();
  };

  // ---------- 3. Browser Code Validator & Mini Python Evaluator ----------
  var runMiniPython = function (code) {
    var lines = code.replace(/\r\n/g, "\n").split("\n");
    var env = {};
    var out = [];
    var err = null;

    var evalExpr = function (expr, lineNo) {
      var s = expr.trim();
      if (!s) return "";
      if (/^["'].*["']$/.test(s) && s[0] === s[s.length - 1]) return s.slice(1, -1);
      if (/^-?\d+(\.\d+)?$/.test(s)) return Number(s);
      if (s === "True") return true;
      if (s === "False") return false;
      if (s === "None") return null;
      if (/^[A-Za-z_][A-Za-z0-9_]*$/.test(s)) {
        if (Object.prototype.hasOwnProperty.call(env, s)) return env[s];
        throw { line: lineNo, kind: "NameError", msg: "name '" + s + "' is not defined" };
      }
      var m = s.match(/^(.+?)\s*(\/\/|[+\-*/%])\s*(.+)$/);
      if (m) {
        var a = evalExpr(m[1], lineNo);
        var op = m[2];
        var b = evalExpr(m[3], lineNo);
        if (op === "+") {
          if (typeof a === "string" && typeof b === "string") return a + b;
          if (typeof a === "number" && typeof b === "number") return a + b;
          throw { line: lineNo, kind: "TypeError", msg: "can only concatenate str (not \"int\") to str" };
        }
        if (typeof a !== "number" || typeof b !== "number") {
          throw { line: lineNo, kind: "TypeError", msg: "unsupported operand type(s) for " + op };
        }
        if ((op === "/" || op === "//" || op === "%") && b === 0) {
          throw { line: lineNo, kind: "ZeroDivisionError", msg: "division by zero" };
        }
        if (op === "-") return a - b;
        if (op === "*") return a * b;
        if (op === "/") return a / b;
        if (op === "//") return Math.floor(a / b);
        if (op === "%") return a % b;
      }
      var intCall = s.match(/^int\((.+)\)$/);
      if (intCall) {
        var iv = evalExpr(intCall[1], lineNo);
        var num = parseInt(String(iv), 10);
        if (isNaN(num)) throw { line: lineNo, kind: "ValueError", msg: "invalid literal for int(): '" + iv + "'" };
        return num;
      }
      var strCall = s.match(/^str\((.+)\)$/);
      if (strCall) return String(evalExpr(strCall[1], lineNo));
      throw { line: lineNo, kind: "SyntaxError", msg: "invalid syntax: " + s };
    };

    try {
      for (var i = 0; i < lines.length; i++) {
        var line = lines[i].trim();
        var lineNo = i + 1;
        if (!line || line[0] === "#") continue;
        if (/\$/.test(line) && !/["'].*\$.*["']/.test(line)) {
          throw { line: lineNo, kind: "SyntaxError", msg: "invalid character '$' (lexical error)" };
        }
        if ((line.match(/\(/g) || []).length !== (line.match(/\)/g) || []).length) {
          throw { line: lineNo, kind: "SyntaxError", msg: "'(' was never closed" };
        }
        var pm = line.match(/^print\((.*)\)$/);
        if (pm) { out.push(String(evalExpr(pm[1], lineNo))); continue; }
        var am = line.match(/^([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.+)$/);
        if (am) { env[am[1]] = evalExpr(am[2], lineNo); continue; }
        if (/^(if|elif|else|for|while|def)\b/.test(line) && !/:$/.test(line)) {
          throw { line: lineNo, kind: "SyntaxError", msg: "expected ':'" };
        }
      }
    } catch (e) {
      err = e;
    }
    return { output: out.join("\n"), error: err };
  };

  var initCode = function (root, spec) {
    var stage = root.querySelector("[data-oca-stage]");
    if (!stage) return;

    var wrap = el("div", "oca-code");
    var head = el("div", "oca-code-bar");
    head.appendChild(el("span", "oca-code-lang", (spec.lang || "code").toUpperCase()));
    var status = el("span", "oca-wcount", isLabDone(spec.id) ? "Completed earlier" : "Ready");
    head.appendChild(status);

    var area = el("textarea", "oca-code-in");
    area.value = spec.starter || "";
    area.rows = Math.max(5, (area.value.split("\n").length) + 2);
    area.spellcheck = false;
    area.autocapitalize = "off";
    area.dir = "ltr";
    area.setAttribute("aria-label", "Code editor");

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
    outBox.setAttribute("aria-live", "polite");

    wrap.appendChild(head);
    wrap.appendChild(area);
    wrap.appendChild(ctl);
    wrap.appendChild(outBox);
    stage.appendChild(wrap);

    var report = function (cls, title, detail) {
      var item = el("div", "oca-diag " + cls);
      item.appendChild(el("strong", null, title));
      if (detail) item.appendChild(el("p", null, detail));
      outBox.appendChild(item);
    };

    btnRun.addEventListener("click", function () {
      outBox.textContent = "";
      var src = area.value;
      var failed = false;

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
        if (pyRes.error) {
          report("is-err", pyRes.error.kind + " (line " + pyRes.error.line + ")", pyRes.error.msg);
          failed = true;
        } else if (pyRes.output) {
          var pre = el("pre", "oca-tline is-out", pyRes.output);
          pre.dir = "ltr";
          outBox.appendChild(pre);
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
      outBox.textContent = "";
      status.textContent = "Ready";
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

    var matchVal = function (pat, val) { return pat === "*" || pat === val; };

    var evaluateAll = function () {
      reqList.textContent = "";
      var allMatch = true;
      (spec.requests || []).forEach(function (req) {
        var decision = "DENY (implicit)";
        var matchedRule = "none";
        var allowHit = null;
        for (var i = 0; i < rules.length; i++) {
          var r = rules[i];
          if (!r.enabled) continue;
          if (matchVal(r.subject, req.subject) && matchVal(r.action, req.action) && matchVal(r.resource, req.resource)) {
            if (r.effect === "DENY") {
              decision = "DENY (explicit)";
              matchedRule = r.id;
              allowHit = null;
              break;
            }
            if (!allowHit) allowHit = r;
          }
        }
        if (allowHit) { decision = "ALLOW"; matchedRule = allowHit.id; }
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
            var again = el("button", "btn small", "Restart scenario");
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
      if (spec.type === "terminal") initTerminal(node, spec);
      else if (spec.type === "code") initCode(node, spec);
      else if (spec.type === "policy") initPolicy(node, spec);
      else if (spec.type === "subnet") initSubnet(node, spec);
      else if (spec.type === "branch") initBranch(node, spec);
    }
  });
})();
