// OpenCert Academy: interactive lesson widgets (auto-playing platform
// walkthroughs, animated flows, guided terminal, browser code validator,
// policy evaluator, subnet lab, and branching scenarios).
// Pure JavaScript, strict CSP (no inline styles, no eval, no external calls),
// zero user installation, works fully offline.
(function () {
  "use strict";

  var doc = document;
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

  var readSpec = function (root) {
    var tpl = root.querySelector("template.oca-spec");
    if (!tpl) return null;
    try {
      return JSON.parse(tpl.content.textContent || "");
    } catch (e) {
      return null;
    }
  };

  // ---------- 1. Auto-playing walkthroughs (portal & flow) ----------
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

    var frame = el("div", spec.mode === "flow" ? "oca-flow" : "oca-portal");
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

    stage.appendChild(frame);
    stage.appendChild(prog);
    stage.appendChild(noteBox);
    stage.appendChild(bar);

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
          var fbox = el("div", "oca-pfilter" + (st.highlight === "filter" ? " is-hi" : ""), st.filter || "Filter navigator...");
          nav.appendChild(fbox);
        }
        var ul = el("ul");
        spec.nav.forEach(function (item) {
          var active = st.activeNav === item;
          var li = el("li", active ? "is-active" : "", item);
          ul.appendChild(li);
        });
        nav.appendChild(ul);
        body.appendChild(nav);
      }

      var main = el("div", "oca-pmain");
      if (st.breadcrumb) {
        main.appendChild(el("p", "oca-pcrumb" + (st.highlight === "breadcrumb" ? " is-hi" : ""), st.breadcrumb));
      }
      var view = st.view || {};
      if (view.heading) {
        main.appendChild(el("p", "oca-phead", view.heading));
      }
      if (Array.isArray(view.rows) && view.rows.length) {
        var tbl = el("table", "oca-ptable");
        var tb = el("tbody");
        view.rows.forEach(function (row, rIdx) {
          var tr = el("tr", st.highlightRow === rIdx ? "is-hi" : "");
          row.forEach(function (cell, cIdx) {
            tr.appendChild(el(cIdx === 0 ? "th" : "td", null, cell));
          });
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
      if (st.callout) {
        main.appendChild(el("p", "oca-pcallout", st.callout));
      }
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
        if (st.states && st.states[node.id]) {
          box.appendChild(el("code", "oca-fstate", st.states[node.id]));
        }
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
      if (st.badge) {
        frame.appendChild(el("p", "oca-fbadge", st.badge));
      }
    };

    var render = function () {
      var st = steps[idx];
      if (spec.mode === "flow") renderFlow(st);
      else renderPortal(st);
      noteStep.textContent = (st.label || ("Step " + (idx + 1))) + ": ";
      noteText.textContent = st.note || "";
      prog.value = idx + 1;
      counter.textContent = (idx + 1) + " / " + steps.length;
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
      var ms = Math.round((spec.stepMs || 3400) / speeds[speedIdx]);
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
      }, { threshold: 0.45 });
      io.observe(root);
    }
  };

  // ---------- 2. Guided Interactive Terminal ----------
  var initTerminal = function (root, spec) {
    var stage = root.querySelector("[data-oca-stage]");
    if (!stage || !Array.isArray(spec.tasks) || !spec.tasks.length) return;

    var tasks = spec.tasks;
    var done = {};
    var curIdx = 0;
    var hist = [];
    var histPos = -1;
    var files = spec.files || {};
    var promptText = spec.promptText || spec.shellPrompt || "admin@host:~$";

    var taskBox = el("div", "oca-ltasks");
    var taskItems = [];
    tasks.forEach(function (t, i) {
      var row = el("div", "oca-ltask" + (i === 0 ? " is-cur" : ""));
      row.appendChild(el("span", "oca-ltask-num", String(i + 1)));
      row.appendChild(el("span", "oca-ltask-txt", t.prompt));
      taskBox.appendChild(row);
      taskItems.push(row);
    });

    var term = el("div", "oca-term");
    term.dir = "ltr";
    var screen = el("div", "oca-term-out");
    screen.setAttribute("role", "log");
    screen.setAttribute("aria-live", "polite");

    var appendLine = function (text, cls) {
      screen.appendChild(el("pre", "oca-tline" + (cls ? " " + cls : ""), text));
      screen.scrollTop = screen.scrollHeight;
    };

    appendLine(spec.welcome || "Interactive browser shell ready. Type a command and press Enter (type 'help' for built-in inspection commands).", "is-sys");

    var form = el("form", "oca-term-form");
    var pSpan = el("span", "oca-term-prompt", promptText);
    var inp = el("input", "oca-term-in");
    inp.type = "text";
    inp.autocomplete = "off";
    inp.autocapitalize = "off";
    inp.spellcheck = false;
    inp.setAttribute("aria-label", "Terminal command input");
    var runBtn = el("button", "btn small", "Run");
    runBtn.type = "submit";
    form.appendChild(pSpan);
    form.appendChild(inp);
    form.appendChild(runBtn);

    term.appendChild(screen);
    term.appendChild(form);

    var ctl = el("div", "oca-wctl");
    var hintBtn = el("button", "btn ghost small", "Show hint");
    hintBtn.type = "button";
    var resetBtn = el("button", "btn ghost small", "Reset");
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
        status.textContent = "All " + tasks.length + " tasks completed";
        saveLabDone(spec.id);
      } else {
        status.textContent = count + " / " + tasks.length + " tasks";
      }
    };

    var runBuiltin = function (cmd) {
      if (cmd === "clear") { screen.textContent = ""; return true; }
      if (cmd === "help") {
        appendLine("Built-in inspection commands: ls, cat <file>, head <file>, tail <file>, pwd, clear. Complete each task above using the exact syntax taught in this lesson.", "is-sys");
        return true;
      }
      if (cmd === "pwd") { appendLine(spec.cwd || "/home/admin"); return true; }
      if (cmd === "ls" || cmd === "ls -l" || cmd === "ls -la") {
        var keys = Object.keys(files);
        appendLine(keys.length ? keys.join("\n") : "(no sample files listed)");
        return true;
      }
      if (cmd.indexOf("cat ") === 0) {
        var fn = cmd.slice(4).trim();
        if (Object.prototype.hasOwnProperty.call(files, fn)) {
          appendLine(files[fn]);
          return true;
        }
      }
      return false;
    };

    var matchesTask = function (task, cmd) {
      var list = task.accept || [];
      for (var i = 0; i < list.length; i++) {
        try {
          if (new RegExp(list[i]).test(cmd)) return true;
        } catch (e) { /* invalid pattern */ }
      }
      return false;
    };

    var findDiagnostic = function (task, cmd) {
      var list = task.diagnostics || [];
      for (var i = 0; i < list.length; i++) {
        try {
          if (new RegExp(list[i].match).test(cmd)) return list[i].why;
        } catch (e) { /* invalid pattern */ }
      }
      return "";
    };

    form.addEventListener("submit", function (ev) {
      ev.preventDefault();
      var cmd = inp.value.trim();
      if (!cmd) return;
      hist.push(cmd);
      histPos = hist.length;
      inp.value = "";
      appendLine(promptText + " " + cmd, "is-cmd");

      var task = tasks[curIdx];
      if (task && matchesTask(task, cmd)) {
        if (task.output) appendLine(task.output, "is-out");
        appendLine("PASS: " + (task.success || "Command matches the objective."), "is-ok");
        done[curIdx] = true;
        if (curIdx < tasks.length - 1) curIdx++;
        syncTasks();
        return;
      }
      if (task) {
        var why = findDiagnostic(task, cmd);
        if (why) {
          appendLine("CHECK: " + why, "is-err");
          return;
        }
      }
      if (runBuiltin(cmd)) return;
      appendLine("Not quite for task " + (curIdx + 1) + ". Check flags, quotes, stream order, or click 'Show hint'.", "is-err");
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
      }
    });

    hintBtn.addEventListener("click", function () {
      var task = tasks[curIdx];
      if (task && task.hint) appendLine("HINT (task " + (curIdx + 1) + "): " + task.hint, "is-sys");
    });

    resetBtn.addEventListener("click", function () {
      done = {};
      curIdx = 0;
      screen.textContent = "";
      appendLine("Session reset. Start from task 1.", "is-sys");
      syncTasks();
    });

    syncTasks();
  };

  // ---------- 3. Pure-JS Browser Code Validator & Mini Python Evaluator ----------
  var runMiniPython = function (code) {
    var lines = code.replace(/\r\n/g, "\n").split("\n");
    var env = {};
    var out = [];
    var err = null;

    var evalExpr = function (expr, lineNo) {
      var s = expr.trim();
      if (!s) return "";
      if (/^["'].*["']$/.test(s) && s[0] === s[s.length - 1]) {
        return s.slice(1, -1);
      }
      if (/^-?\d+(\.\d+)?$/.test(s)) return Number(s);
      if (s === "True") return true;
      if (s === "False") return false;
      if (s === "None") return null;
      if (/^[A-Za-z_][A-Za-z0-9_]*$/.test(s)) {
        if (Object.prototype.hasOwnProperty.call(env, s)) return env[s];
        throw { line: lineNo, kind: "NameError", msg: "name '" + s + "' is not defined" };
      }
      // Simple binary operations (+, -, *, /, //, %) outside quotes
      var m = s.match(/^(.+?)\s*(\/\/|[+\-*/%])\s*(.+)$/);
      if (m) {
        var a = evalExpr(m[1], lineNo);
        var op = m[2];
        var b = evalExpr(m[3], lineNo);
        if (op === "+") {
          if (typeof a === "string" && typeof b === "string") return a + b;
          if (typeof a === "number" && typeof b === "number") return a + b;
          throw { line: lineNo, kind: "TypeError", msg: "cannot concatenate " + typeof a + " and " + typeof b + " without explicit conversion (int() or str())" };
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
      var lenCall = s.match(/^len\((.+)\)$/);
      if (lenCall) {
        var lv = evalExpr(lenCall[1], lineNo);
        if (typeof lv === "string") return lv.length;
      }
      throw { line: lineNo, kind: "SyntaxError", msg: "could not parse expression: " + s };
    };

    try {
      for (var i = 0; i < lines.length; i++) {
        var raw = lines[i];
        var line = raw.trim();
        var lineNo = i + 1;
        if (!line || line[0] === "#") continue;

        // Basic lexical / syntax checks before execution
        if (/\$/.test(line) && !/["'].*\$.*["']/.test(line)) {
          throw { line: lineNo, kind: "SyntaxError", msg: "invalid character '$' in Python syntax (lexical error)" };
        }
        var opens = (line.match(/\(/g) || []).length;
        var closes = (line.match(/\)/g) || []).length;
        if (opens !== closes) {
          throw { line: lineNo, kind: "SyntaxError", msg: "unbalanced parentheses on line " + lineNo };
        }

        var pm = line.match(/^print\((.*)\)$/);
        if (pm) {
          var val = evalExpr(pm[1], lineNo);
          out.push(String(val));
          continue;
        }
        var am = line.match(/^([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.+)$/);
        if (am) {
          env[am[1]] = evalExpr(am[2], lineNo);
          continue;
        }
        if (/^(if|elif|else|for|while|def)\b/.test(line) && !/:$/.test(line)) {
          throw { line: lineNo, kind: "SyntaxError", msg: "expected ':' at end of statement" };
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

      // 1. Check author-defined diagnostics for known mistakes first
      (spec.diagnostics || []).forEach(function (d) {
        try {
          if (new RegExp(d.match, "m").test(src)) {
            report("is-err", "Diagnostic", d.why);
            failed = true;
          }
        } catch (e) { /* skip */ }
      });

      // 2. Language-specific local execution / static checks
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

      // 3. Test assertions
      var tests = spec.tests || [];
      tests.forEach(function (t) {
        var ok = true;
        if (t.mustMatch) {
          try { if (!new RegExp(t.mustMatch, "m").test(src)) ok = false; } catch (e) { ok = false; }
        }
        if (t.mustNotMatch) {
          try { if (new RegExp(t.mustNotMatch, "m").test(src)) ok = false; } catch (e) { ok = false; }
        }
        if (t.expectOutput !== undefined && pyRes) {
          if (pyRes.error || pyRes.output.trim() !== String(t.expectOutput).trim()) ok = false;
        }
        if (!ok) failed = true;
        report(ok ? "is-ok" : "is-err", (ok ? "PASS: " : "FAIL: ") + (t.name || "Check"), ok ? (t.okMsg || "") : (t.failMsg || "Output or syntax did not match expected behavior."));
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
        if (allowHit) {
          decision = "ALLOW";
          matchedRule = allowHit.id;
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
