// OpenCert Academy, browser edition: the service worker. It makes pages the
// learner opened (and whole courses saved with "Save this course for offline
// use") work without a connection. `oca static` puts this file at the top of
// the site and replaces __BASE__ with the path the site is served under.
//
// Pages and data: network first, so updates arrive at once; the cached copy
// answers when the network does not. Versioned assets (style, scripts, fonts):
// cache first. Nothing outside the site is ever touched.
"use strict";

var BASE = "__BASE__";
var PAGES = "oca-pages", ASSETS = "oca-assets";

self.addEventListener("install", function () { self.skipWaiting(); });
self.addEventListener("activate", function (ev) { ev.waitUntil(self.clients.claim()); });

self.addEventListener("fetch", function (ev) {
  var req = ev.request;
  if (req.method !== "GET") return;
  var url = new URL(req.url);
  if (url.origin !== self.location.origin || url.pathname.indexOf(BASE + "/") !== 0) return;

  if (url.pathname.indexOf(BASE + "/static/") === 0) {
    ev.respondWith(caches.open(ASSETS).then(function (c) {
      return c.match(req).then(function (hit) {
        return hit || fetch(req).then(function (res) {
          if (res.ok) {
            c.put(req, res.clone());
            // A new version of an asset replaces the old ones (?v= changes
            // with every release), so the cache does not grow per release.
            c.keys().then(function (ks) {
              ks.forEach(function (k) {
                var u = new URL(k.url);
                if (u.pathname === url.pathname && u.search !== url.search) c.delete(k);
              });
            });
          }
          return res;
        });
      });
    }));
    return;
  }

  ev.respondWith(fetch(req).then(function (res) {
    if (res.ok && res.type === "basic") {
      var copy = res.clone();
      caches.open(PAGES).then(function (c) { c.put(url.origin + url.pathname, copy); });
    }
    return res;
  }).catch(function () {
    // Offline: the saved copy of the page, whatever its query string
    // (?mode= and ?a= on practice pages are read by static.js).
    return caches.open(PAGES).then(function (c) {
      return c.match(url.origin + url.pathname).then(function (hit) {
        return hit || c.match(BASE + "/404.html").then(function (nf) {
          return nf || new Response("Offline", { status: 503, headers: { "Content-Type": "text/plain" } });
        });
      });
    });
  }));
});
