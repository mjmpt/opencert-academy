(() => {
  "use strict";

  const course = document.querySelector(".course-body");
  if (course) {
    // The browser edition restores completed rows after rendering the course.
    const next = course.querySelector(".lrow:not(.done)");
    course.querySelectorAll(".lrow.current").forEach(row => row.classList.remove("current"));
    if (next) {
      next.classList.add("current");
      next.querySelector("a").setAttribute("aria-current", "step");
    }

    // Follow links from lesson objectives into the matching course disclosure.
    const showSection = () => {
      const section = document.getElementById(location.hash.slice(1));
      if (!section || !course.contains(section)) return;
      for (let group = section.closest("details"); group; group = group.parentElement.closest("details")) {
        group.open = true;
      }
    };
    showSection();
    window.addEventListener("hashchange", showSection);
  }

  const focus = document.querySelector("[data-study-focus]");
  if (!focus) return;

  const labLink = document.querySelector("[data-study-lab]");
  if (labLink && document.getElementById(labLink.hash.slice(1))) labLink.hidden = false;

  const reading = "summit-reading";
  const bar = focus.closest(".player-bar");
  const article = document.querySelector(".lesson");
  // Link to authored content without changing heading IDs or the table of contents.
  const jumps = article.querySelector(".guide-jumps");
  if (jumps) {
    const prose = article.querySelector(".prose");
    for (const [id, selector] of [["scenario", ".callout-scenario, .oca-widget"], ["takeaways", ".callout-exam"]]) {
      const target = prose.querySelector(selector) || (id === "takeaways" && Array.from(prose.querySelectorAll("h2")).pop());
      const link = jumps.querySelector('a[href="#' + id + '"]');
      if (!target) link.remove();
      else if (target.id) link.hash = target.id;
      else target.id = id;
    }
    jumps.hidden = jumps.children.length < 2;
  }
  const changeFocus = on => {
    // Track the paragraph at the top of the reading area while the column reflows.
    const edge = bar.getBoundingClientRect().bottom;
    const rect = article.getBoundingClientRect();
    const anchor = rect.top <= edge && document.elementFromPoint(rect.left + rect.width / 2, edge + 1);
    const block = anchor && anchor.closest(".prose > *, .lesson > *");
    const top = block && block.getBoundingClientRect().top;

    document.body.classList.toggle(reading, on);
    focus.setAttribute("aria-pressed", String(on));
    if (block) {
      window.scrollBy({top: block.getBoundingClientRect().top - top, behavior: "instant"});
    } else if (on && rect.top > edge) {
      window.scrollTo({top: 0, behavior: "instant"});
    }
  };

  focus.hidden = false;
  focus.addEventListener("click", () => changeFocus(!document.body.classList.contains(reading)));
  document.addEventListener("keydown", event => {
    if (event.key !== "Escape" || event.defaultPrevented || !document.body.classList.contains(reading)) return;
    if (document.querySelector("dialog[open]") || event.target.closest("input, textarea, select, [contenteditable]")) return;
    changeFocus(false);
  });
})();
