---
id: lpiweb-l-003
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-031.2
lang: en
title: Trace a web request across browser, server, and data store
summary: Follow a request through a browser, HTTP server, application code, and database, and locate failures at
  the correct layer.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Learn_web_development/Howto/Web_mechanics/What_is_a_web_server
  title: What is a web server? (MDN)
  checked: '2026-12-13'
  expect:
  - a dynamic web server consists of a static web server plus extra software
- url: https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Server-side/First_steps/Introduction
  title: Introduction to the server side (MDN)
  checked: '2026-12-13'
  expect:
  - server-side code handles tasks like validating submitted data and requests
- url: https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Server-side/First_steps/Client-Server_overview
  title: Client-server overview (MDN)
  checked: '2026-12-13'
  expect:
  - dynamically creates an HTML page
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional parts distributor reports that its catalogue page loads, but searching for a part returns an empty result. The browser has downloaded HTML, CSS, and JavaScript successfully. The support analyst needs to separate a browser rendering problem from an application or database problem before escalating the ticket.
:::

## What you need to know

### The browser is the client

A browser acts as a client. It makes requests for resources identified by URLs, receives responses, and interprets returned content. HTML provides document structure, CSS controls presentation, and JavaScript can respond to user actions or request more data. The browser can display a static file without an application database. A successful page load therefore proves only that some requested resources were delivered. It does not prove that search logic or stored catalogue data works.

Client code runs in the user's browser environment. It can update the page and send network requests, but its results are not authoritative for protected business data. A user can inspect or alter code and values sent by the browser. The server must validate input and enforce access rules before using a request to read or change records.

### The server has several roles

The phrase web server can refer to the machine and to software. At minimum, HTTP server software accepts requests and returns responses. It may return a file such as an image directly. For a dynamic request, it can pass work to application code. Application code applies business rules, validates data, and chooses what response to send. A database stores structured records that the application needs to retrieve or update.

These are logical responsibilities. They can run on one computer or on several systems. A reverse proxy or web server may forward a request to application processes. Those processes may connect to a separate database host. The browser still experiences a request and response, even when the path behind the public address contains several components.

An application does not have to use a database for every request. It can return a fixed page, calculate a value, call another service, or return an error. Likewise, a database does not decide what a user is allowed to see. The application is responsible for connecting the incoming request to the appropriate data operation and response.

### Static and dynamic delivery

A static server sends stored files as they are hosted. A dynamic application can combine a template with data and return generated HTML, or return structured data such as JSON for browser code to render. A site may use both methods. Its logo and stylesheet can be static files while a catalogue search is dynamic.

| Request path | Typical work | Example response |
|---|---|---|
| Static resource | HTTP server locates a stored file | CSS stylesheet or product image |
| Server-rendered page | Application reads data and fills a template | HTML containing matching parts |
| Data API request | Application validates input and serializes results | JSON array for browser JavaScript |

An API is an interface through which software requests a defined operation or data. In a web application, an HTTP API commonly exposes URLs and accepted request formats. The browser may call it using JavaScript. The API response can update part of the current page without a full navigation. API does not mean database: the API is the application-facing contract, while the database is one possible backing store.

### Keep the data path clear

For a search, the browser gathers the search term and sends a request. The server routes it to the application. The application checks that the value is acceptable, queries the data store, and converts the result into HTML or JSON. The browser then displays the response. A failure at each boundary can look like “search is broken,” so identify which operation completed and what response followed.

The database should not normally be exposed directly to public browser code. The application keeps database credentials and query rules on the server side. It can also map database rows to a limited response shape. That reduces accidental exposure of internal fields and gives the application a place to apply authorization and validation.

## How it works in practice

The distributor's support analyst opens browser developer tools and checks the Network panel. The page request and its assets return successfully, while the search request receives an HTTP response containing an empty JSON list. This evidence points beyond initial page delivery. It does not yet prove whether the application query or the database data is at fault.

The application team follows the request using a request identifier recorded by the web tier. They confirm that the route receives the expected query parameter. They then run a read-only query against the catalogue database with the same normalized part number. The database has the row, but the application applies an active-region filter that excludes it. The team corrects the mapping and adds a regression check. This sequence tests each boundary without bypassing the application or changing production records manually.

An illustrative data flow is:

```text
Browser: GET /api/parts?q=AX-410
HTTP server: route /api/parts to catalogue application
Application: validate q, apply user and region rules
Database: select permitted matching catalogue rows
Application: serialize result as JSON
Browser: render matching rows in the page
```

The exact route and database syntax depend on the application. The useful operational distinction is which component owns each step. A browser console error may show that JavaScript failed before a request was sent. A failed request with a server error points to request handling or a dependency. A successful response with no rows requires checking the query, filters, and data. A returned row that does not appear on screen points back to browser-side rendering.

The team also tests the page with a known part number and a term with no matches. Those cases verify both a populated response and the expected empty state. A single successful query does not validate authorization or all search behavior. In a real change, use a test account and a safe environment when possible, and keep production investigation read-only unless an approved change is needed.

:::predict The HTML, CSS, and JavaScript requests return successfully. The search request returns an empty JSON array, while a read-only database check finds part `AX-410`; the application log shows an active-region filter. Which boundary owns the likely defect?

**Answer:** The application query or its region mapping is the likely boundary. The browser received a valid empty response and the database contains the row, so review the application’s filter and verify the permitted result through the normal route.
:::

:::warning Common pitfalls
- **Treating a loaded page as proof that the whole application works.** Check the separate API or form request that performs the failing action.
- **Calling every component “the server.”** Distinguish the HTTP server, application code, and database when assigning the investigation.
- **Assuming the API is the database.** The API is an application interface and may use a database, another service, or fixed data.
- **Trusting browser-provided values.** Validate and authorize values on the server before querying or changing records.
- **Exposing database access to browser code.** Keep credentials and data access behind application controls.
- **Changing production data to test a suspected issue.** Begin with request evidence and read-only checks, then use an approved change process.
:::

:::exam-lens Exam focus
- Trace a browser request through HTTP handling and application processing.
- Distinguish static file delivery from dynamically generated content.
- Explain how application code uses a database without making the browser a direct database client.
- Identify whether a problem belongs to browser behavior, request routing, application logic, or stored data.
:::

## Summary

- A browser requests resources and renders the responses it receives.
- HTTP server software serves files or routes dynamic work to an application.
- Application code validates requests and decides how data is accessed and returned.
- A database stores records; an API defines an application interface to operations or data.
- Use request evidence to locate a fault at the correct boundary before changing data.
