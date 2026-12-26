---
id: lpiweb-l-019
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-035.2
lang: en
title: Route requests, serve assets, and render EJS forms
summary: Build a small Express request flow that serves static files, renders an EJS form, validates submitted
  values, and returns a useful response.
origin: ai-draft
sources:
- url: https://expressjs.com/en/guide/routing/
  title: Routing (Express)
  checked: '2026-12-13'
  expect:
  - app.get()
  - app.post
- url: https://expressjs.com/en/starter/static-files/
  title: Serving static files in Express
  checked: '2026-12-13'
  expect:
  - express.static
  - root directory
- url: https://expressjs.com/en/guide/using-template-engines/
  title: Using template engines with Express
  checked: '2026-12-13'
  expect:
  - view engine
  - res.render()
- url: https://expressjs.com/en/guide/using-middleware/
  title: Using middleware (Express)
  checked: '2026-12-13'
  expect:
  - request-response cycle
  - call next()
status: draft
---

:::brief Scenario
A small repair company needs an internal page where technicians can submit equipment issues. The current page is a static HTML file, so reports disappear when it is closed. You will build a simple Express flow that serves the page assets, displays a form from EJS, and accepts a validated POST request.
:::

## What you need to know

### Routes match method and path

An Express route connects an HTTP method and a path to one or more handler functions. A GET request commonly retrieves a page or data. A POST request commonly submits data that should be processed. These are conventions, not automatic guarantees: the handler must choose what to do and send a response.

For example, `app.get('/reports/new', handler)` handles GET requests for that path. `app.post('/reports', handler)` handles POST requests to the collection path. A request to the same path with a different method does not automatically use the first handler. This separation lets a browser retrieve a form with GET and submit it with POST.

Route parameters represent named parts of a path, such as `/reports/:id`. Query parameters follow a question mark in the URL, such as `/reports?status=open`. Form fields submitted as URL-encoded data normally appear in `req.body` after the application installs the matching body parser. A route should not assume that a parser has run just because a browser sent a form.

### Middleware ordering affects the request

Express processes middleware and routes in registration order. A middleware function can inspect or change the request, send a response, or pass control onward with `next()`. If it neither responds nor calls `next()`, the request remains unfinished. Install body parsing before routes that read `req.body`.

`express.urlencoded({ extended: false })` parses URL-encoded form bodies into an object suitable for ordinary fields. Parsing is not validation. A field may be absent, empty, unexpectedly long, or supplied by a non-browser client. Treat all request data as untrusted and check types and allowed values before using them.

### Static files and rendered views solve different jobs

`express.static` exposes files such as CSS, client-side JavaScript, and images from a configured directory. The directory name itself is not necessarily part of the public URL. For instance, mounting `public` at `/assets` makes a file at `public/site.css` available under `/assets/site.css`.

A template engine fills a template with values at runtime and produces HTML. Express can be configured with a view directory and a view engine. With EJS installed, a route can call `res.render('report-form', locals)` and pass only the values the page needs. EJS has escaped output syntax and raw output syntax. Use escaped output for user-controlled text. Raw output should be reserved for trusted, deliberately generated markup.

Keep the responsibility clear. Static files are unchanged for each request. A rendered view depends on route data. A form page can be rendered on GET and re-rendered with a safe error message after invalid input. A successful POST can redirect to a confirmation or detail route, which reduces accidental duplicate submissions when the browser reloads.

### Validate inputs at the server

HTML attributes such as `required` and `maxlength` improve the browser experience, but a client can bypass them. The server should confirm that expected fields are strings, trim surrounding whitespace where appropriate, reject empty values, and enforce practical length limits. Do not copy arbitrary form keys into application state or pass raw objects to templates.

For a simple internal report form, define a bounded set of fields such as asset tag, summary, and priority. Allow only known priority values. If an invalid value arrives, return a user-friendly response and avoid pretending the report was accepted. In production, also consider authentication, authorization, request size limits, CSRF defenses, and durable storage. They are separate controls, not features provided automatically by a route declaration.

### Route errors and responses

Every route should reach a clear outcome. `res.send()` can return simple text or HTML, `res.json()` returns JSON, `res.render()` renders a view, and `res.redirect()` asks the client to make another request. A handler should not send two responses for one request. After sending a response, return or otherwise ensure later code cannot try to respond again.

Central error middleware uses four parameters, conventionally `(err, req, res, next)`, and is registered after routes. In Express 5, rejected promises from async handlers are passed to error handling; code targeting older Express versions needs to follow that version's documented async error pattern. Keep error pages useful without revealing stack traces or secrets to users.

## How it works in practice

The repair company serves CSS from `public` and renders templates from `views`. It uses a small allowlist for priority and checks input length before showing a success page. Assume the project has installed `express` and `ejs`.

```js
const express = require('express');
const path = require('node:path');

const app = express();
app.set('views', path.join(__dirname, 'views'));
app.set('view engine', 'ejs');
app.use('/assets', express.static(path.join(__dirname, 'public')));
app.use(express.urlencoded({ extended: false }));

app.get('/reports/new', (req, res) => {
  res.render('report-form', { error: null, values: {} });
});

app.post('/reports', (req, res) => {
  const assetTag = typeof req.body.assetTag === 'string'
    ? req.body.assetTag.trim()
    : '';
  const summary = typeof req.body.summary === 'string'
    ? req.body.summary.trim()
    : '';
  const priority = typeof req.body.priority === 'string'
    ? req.body.priority
    : '';
  const allowedPriorities = new Set(['normal', 'urgent']);

  if (!assetTag || assetTag.length > 40 ||
      !summary || summary.length > 300 ||
      !allowedPriorities.has(priority)) {
    return res.status(400).render('report-form', {
      error: 'Check the asset tag, summary, and priority.',
      values: { assetTag, summary, priority }
    });
  }

  // Persistence is intentionally outside this routing example.
  return res.status(201).render('report-received', {
    assetTag,
    summary,
    priority
  });
});

app.listen(3000);
```

The form template uses named controls that match the server fields. The output tags escape inserted values, which matters when redisplaying a rejected submission.

```html
<form method="post" action="/reports">
  <label>Asset tag <input name="assetTag" required maxlength="40"></label>
  <label>Summary <textarea name="summary" required maxlength="300"></textarea></label>
  <label>Priority
    <select name="priority">
      <option value="normal">Normal</option>
      <option value="urgent">Urgent</option>
    </select>
  </label>
  <button type="submit">Send report</button>
</form>
<% if (error) { %><p role="alert"><%= error %></p><% } %>
```

During a test, request `/reports/new` and confirm that the form renders. Submit a valid URL-encoded body and confirm that the handler reaches the accepted response. Then omit `assetTag` or send an unknown priority. The server should return a client error and show the form again. Confirm the CSS URL separately, because a working template does not prove that the static mount is correct.

For a larger application, move related endpoints into an Express Router and mount it at a stable prefix. Keep parsing, authentication, and error handling in a deliberate order. Add tests for method and path combinations, missing fields, invalid choices, and successful submissions. Do not use a successful browser display as the only evidence that input handling is correct.

## Comparison

| Need | Express approach | Typical result |
|---|---|---|
| Deliver a stylesheet or image | `express.static(root)` | File bytes served from a configured directory |
| Display a page with request data | `res.render(view, locals)` | Template engine returns generated HTML |
| Retrieve a form page | GET route | Browser receives a form without changing server data |
| Process submitted fields | POST route plus body parser | Handler validates parsed values and chooses a response |
| Pass request to another handler | `next()` | Later middleware or route callback continues |

### Worked diagnostic: the POST route runs before body parsing

A technician submits a valid URL-encoded report, but the POST handler treats `assetTag`, `summary`, and `priority` as missing and returns status 400. The route logic validates types and values correctly when it receives a parsed body. Inspect the Express registration order: if the POST route was registered before `express.urlencoded({ extended: false })`, the parser does not run first for that request. Move the body parser before routes that read `req.body`, then repeat one valid and one invalid submission. Confirm that the invalid case still returns the form with a safe error and that a valid case reaches the accepted response. Do not remove server-side validation just because the browser form has `required` fields.

:::predict A valid URL-encoded POST reaches `/reports`, but the handler sees missing fields and returns 400. Its type checks pass with a parsed object. Which middleware evidence should be checked?
Check whether `express.urlencoded({ extended: false })` is registered before the POST route. Express processes middleware in registration order, and parsing is required before the handler reads `req.body`. Retest valid and invalid submissions while retaining the server-side allowlist and length checks.
:::

:::warning Common pitfalls
- **Reading `req.body` before installing a parser.** Register `express.urlencoded` before the POST route.
- **Trusting browser validation.** Repeat required, type, length, and allowed-value checks on the server.
- **Mounting static files at an unexpected path.** Test the public URL and remember that the physical directory name may not appear in it.
- **Using raw template output for submitted text.** Use escaped EJS output for values that came from a request.
- **Leaving a handler without a response or `next()`.** Every path through the handler must finish or hand off control.
- **Rendering success before checking the fields.** Validate first, then persist or confirm the accepted request.
:::

:::exam-lens Exam focus
- Match GET and POST routes to their intended request actions.
- Identify when URL-encoded body parsing is needed and where it belongs.
- Distinguish static asset delivery from a dynamic EJS view.
- Trace a request through ordered middleware and route handlers.
- Choose server-side validation for untrusted form values.
:::

## Summary

- Express routes match HTTP methods and paths.
- Middleware order controls what information a later route can use.
- `express.static` serves files, while a template engine creates request-specific HTML.
- Form fields need server-side validation even when browser controls are present.
- A handler should send one clear response or pass control onward.
