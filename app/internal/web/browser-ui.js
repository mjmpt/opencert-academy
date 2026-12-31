// Included with each browser dictionary. Reuse the same controls on every
// page. Only the labels and links come from the localized page or dictionary.
(function (doc, text, controls) {
  "use strict";
  function make(tag, cls, label) {
    var node = doc.createElement(tag);
    if (cls) node.className = cls;
    if (label) node.textContent = label;
    return node;
  }

  // These are fixed html/template fragments compiled into this script.
  // Never interpolate page content or storage into the markup. Resolve
  // links in the inert template before inserting it, including subpath
  // exports and the nested templates used by practice sessions.
  var sprite = doc.body.dataset.icons;
  var base = sprite.slice(0, sprite.lastIndexOf("/static/"));
  function prefix(root) {
    root.querySelectorAll('[href^="/"]').forEach(function (link) {
      link.setAttribute("href", base + link.getAttribute("href"));
    });
    root.querySelectorAll("template").forEach(function (t) { prefix(t.content); });
  }
  doc.querySelectorAll("template[data-ui]").forEach(function (slot) {
    var name = slot.dataset.ui;
    if (!Object.prototype.hasOwnProperty.call(controls, name)) return;
    var t = doc.createElement("template");
    t.innerHTML = controls[name];
    if (base) prefix(t.content);
    slot.replaceWith(t.content);
  });

  // Expand decorative glyphs before the other deferred scripts run.
  doc.querySelectorAll("i[data-g]").forEach(function (slot) {
    var name = slot.dataset.g, ns = "http://www.w3.org/2000/svg";
    var svg = doc.createElementNS(ns, "svg"), use = doc.createElementNS(ns, "use");
    svg.setAttribute("class", /^(arrow|back|play)$/.test(name) ? "i flip-rtl" : "i");
    svg.setAttribute("aria-hidden", "true");
    use.setAttribute("href", sprite + "#" + name);
    svg.appendChild(use);
    slot.replaceWith(svg);
  });

  // The links, language names and writing directions are already in HTML.
  doc.querySelectorAll(".langlist a[lang]").forEach(function (link) {
    var code = link.lang.toLowerCase(), label = link.firstChild;
    var flag = make("span", "flag flag-" + code);
    flag.setAttribute("aria-hidden", "true");
    label.replaceWith(flag, make("span", "", label.textContent));
  });

  // app.js connects the keyboard shortcuts and populates the results.
  var results = doc.querySelector("[data-palette-results]");
  var search = doc.querySelector(".nav-search[href$='/search/']");
  if (!results || !search) return;
  var box = make("div", "palette-box"), form = make("form");
  box.setAttribute("role", "dialog");
  box.setAttribute("aria-modal", "true");
  box.setAttribute("aria-label", text["palette.label"]);
  form.method = "get";
  form.action = search.getAttribute("href");
  form.setAttribute("role", "search");
  form.dataset.paletteForm = "";
  var label = make("label", "sr-only", text["palette.label"]);
  var input = make("input", "palette-input");
  label.htmlFor = input.id = "palette-input";
  input.type = "search";
  input.name = "q";
  input.maxLength = 80;
  input.placeholder = text["palette.placeholder"];
  input.autocomplete = "off";
  input.dataset.paletteInput = "";
  function key(value) {
    var node = make("span", "kbd", value);
    node.setAttribute("aria-hidden", "true");
    return node;
  }
  form.append(search.querySelector("svg").cloneNode(true), label, input, key("esc"));
  var empty = make("p", "palette-empty", text["palette.empty"]);
  empty.dataset.paletteEmpty = "";
  empty.hidden = true;
  var foot = make("div", "palette-foot");
  [["↑↓", "move"], ["Enter", "open"], ["/", "Ctrl K", "anywhere"]].forEach(function (keys) {
    var hint = make("span"), name = keys.pop();
    keys.forEach(function (value) { hint.append(key(value), " "); });
    hint.append(text["palette." + name]);
    foot.appendChild(hint);
  });
  results.replaceWith(box);
  box.append(form, results, empty, foot);
})
