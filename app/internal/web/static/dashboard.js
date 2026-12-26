// Display the learner's own calendar date in both the offline and hosted editions.
// Course cards, plans and charts use static.js's existing progress snapshot.
(function () {
  "use strict";
  var date = document.querySelector("[data-study-date]");
  if (!date) return;
  function paint() {
    var now = new Date();
    date.textContent = now.toLocaleDateString(document.documentElement.lang, {
      weekday: "long", month: "long", day: "numeric"
    });
  }
  paint();
  window.addEventListener("pageshow", paint);
})();
