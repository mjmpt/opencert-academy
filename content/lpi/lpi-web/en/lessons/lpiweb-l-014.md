---
id: lpiweb-l-014
exam: lpi-web
objective_ids:
- lpi-web-034.1
lang: en
title: Run and inspect browser JavaScript during a release check
summary: Choose inline or external scripts, understand basic JavaScript statements, and use the browser
  console to diagnose execution.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Introduction
  title: Introduction to JavaScript (MDN)
  checked: '2026-12-13'
  expect:
  - JavaScript is a cross-platform, object-oriented scripting language used to make webpages interactive
  - overview about the JavaScript language and its objects
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Grammar_and_types
  title: Grammar and types (MDN)
  checked: '2026-12-13'
  expect:
  - case-sensitive
  - semicolon
- url: https://developer.mozilla.org/en-US/docs/Web/API/console
  title: console (MDN)
  checked: '2026-12-13'
  expect:
  - debugging console
  - console.log
- url: https://developer.mozilla.org/en-US/docs/Web/HTML/Element/script
  title: The script element (MDN)
  checked: '2026-12-13'
  expect:
  - JavaScript code
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: 1.0 (objectives version 1.0.0)
---

:::brief Scenario
A small medical-supply distributor is preparing a release of its order lookup page. The page loads, but the shipment status never appears, and one browser reports a syntax error while another shows a failed script request. The support engineer needs a repeatable way to tell whether the code is embedded correctly, whether the browser fetched the external file, and what the JavaScript runtime reports.
:::

## What you need to know

### JavaScript runs in an execution environment

JavaScript is a programming language used in browsers and other environments. In a web page, the browser parses HTML and encounters script instructions. A script can be written in the HTML document or loaded from a separate file. The browser then parses and executes it in the page's environment, subject to the document lifecycle, security rules, and available APIs.

A browser JavaScript environment exposes objects such as `window` and `document`, as well as Web APIs. The same basic language can run outside the browser in environments such as Node.js, but browser globals are not automatically available there. This distinction matters when a developer copies a browser example into a server-side program or tries to debug the wrong runtime.

### Inline and external scripts

An inline script places JavaScript between `<script>` and `</script>` tags in an HTML document. It can be useful for a very small demonstration or page-specific initialization, but it couples behavior to markup. A syntax mistake can prevent the browser from parsing the affected script. Content Security Policy may also restrict inline code unless the response policy permits it with an appropriate nonce or hash.

An external script uses the `src` attribute to load a separate resource. This separates behavior from structure and lets a browser cache the file according to response headers. A failed request, wrong path, incorrect MIME handling, or blocked policy can prevent the code from running. The `defer` attribute on a classic external script tells the browser to fetch the script without blocking HTML parsing and execute it after parsing, before the document's `DOMContentLoaded` event. A script placed near the end of the body is another common approach, though external script loading behavior should be chosen deliberately.

Module scripts use `type="module"` and have different loading and scope behavior from classic scripts. Do not mix assumptions about classic scripts and modules without checking the page's script type. The simplest troubleshooting starts by identifying the exact element and file involved, then confirming that the browser requested and received the expected resource.

### Basic syntax and statements

JavaScript source consists of statements and expressions. An expression produces a value, such as the number `2` or the result of a comparison. A statement performs an action or controls which statements execute. A variable declaration introduces a binding. A function declaration defines reusable behavior. A function call invokes that behavior.

JavaScript is case-sensitive. `statusLabel` and `statuslabel` name different identifiers. Strings can use single quotes, double quotes, or template literals. Braces group blocks, and parentheses group expressions or function arguments. Semicolons separate statements; automatic semicolon insertion exists, but explicit semicolons help avoid some confusing line-break cases and make small examples easier to scan. Consistent formatting makes syntax errors and misspelled names easier to locate.

Comments explain intent to maintainers but are ignored as executable code. A single-line comment begins with `//`, and a block comment is enclosed by `/*` and `*/`. Comments do not repair an expression or suppress a runtime error. When a line fails, read the reported location and inspect the surrounding syntax, including the line before it.

### The browser console

The developer tools console displays messages from the browser and allows a developer to evaluate JavaScript in the current page context. `console.log()` prints a value for inspection. `console.warn()` and `console.error()` indicate other message levels. A thrown exception appears with a message and a stack trace that can help identify the source location. The console is a diagnostic tool, not a production logging service. Messages may be cleared, filtered, or differ between reloads, so capture useful context when recording a defect.

The console prompt can run expressions and inspect page objects, but commands typed there do not automatically become part of the deployed source. A change made only in the console disappears when the page is reloaded. Use it to test a hypothesis, then make the correction in the source file and repeat the check after a clean reload.

| Method | Where code lives | Typical use | Common failure to check |
|---|---|---|---|
| Inline classic script | Inside the HTML document | A tiny demonstration or tightly scoped initialization | Syntax error, blocked inline policy, or execution before required markup exists |
| External classic script | Separate file referenced by `src` | Reusable page behavior and independent maintenance | Network path, response status, policy, or execution timing |
| External deferred script | Separate file with `defer` | Classic script that should wait for HTML parsing | The file still must load successfully and its assumptions must match the page |
| Module script | Separate module referenced with `type="module"` | Code organized with module imports and scope | Module loading rules, imports, and origin or MIME problems |

## How it works in practice

The engineer opens the affected page and selects the Console and Network panels in developer tools. A red syntax error points to `order-status.js:12`, while the Network panel shows that the file loaded with a successful response. This rules out a missing file as the first cause. The engineer opens the indicated source line, checks nearby braces and string delimiters, and notices that a closing parenthesis is missing.

After correcting the source file, the engineer verifies that HTML references it once and that the path is relative to the page location. A basic page might use:

```html
<script defer src="/assets/order-status.js"></script>
```

The external file contains a small, observable check:

```javascript
const releaseLabel = "2026-12-13";
console.log("Order status script loaded", releaseLabel);

function showStatus(orderId, status) {
  if (!orderId || !status) {
    console.error("Order status is incomplete");
    return;
  }

  console.log(`Status for ${orderId}: ${status}`);
}
```

The code declares a constant string, logs a message, declares a function with parameters, checks a condition, and returns early when required values are missing. The template literal uses backticks and `${...}` to insert expression values into a string. The code does not perform a network request or alter the page. It provides a small way to confirm that parsing and function calls work before investigating DOM behavior, which belongs to another objective.

The engineer reloads the page with developer tools open. The Network panel confirms the current script request and response. The Console shows the startup message without a syntax error. The engineer then tests the function from the console with representative values:

```javascript
showStatus("ORD-4182", "Dispatched");
showStatus("ORD-4183", "");
```

The first call displays a formatted status message; the second logs the validation error. This checks both a normal path and an invalid-input path. The source remains in the external file, so a page reload can reproduce the behavior. If console output is absent, the engineer checks the script URL, status, response content, console filters, and whether a policy blocked the resource. If the file loads but a runtime exception appears, the stack trace and source location guide the next inspection.

### A disciplined debugging sequence

Record the page URL, browser, time, and exact console message. Clear filters that could hide errors, then reload so the output belongs to the current page load. In Network, confirm the request URL and status for the script. Open the response body when the response is unexpected, since a server may return an HTML error page with a success-looking status in a misconfigured environment. In Sources, inspect the line from the stack trace and set a breakpoint if the failure depends on a particular execution path.

Change one thing at a time. If the issue is a parse error, fix syntax first. If the script request failed, resolve the path or server response before debugging code that never executed. If the script runs but a value is unexpected, log the value near the point where it is produced and check the assumptions about type and casing. Remove temporary diagnostic noise after the defect is resolved, while retaining useful error reporting where operators can act on it.

The console can execute commands with the page's privileges. Do not paste code from an untrusted source into a production session. For routine diagnosis, use the application's source and browser developer tools to inspect behavior. Keep credentials, personal information, and sensitive order data out of console logs because those messages may appear in screenshots or support records.

:::predict Evidence: the page renders, Network shows `order-status.js` returned 200, and Console points to a syntax error at line 12; no startup message appears. What is the next diagnostic action, and what should wait?
Answer: inspect the reported source line and nearby delimiters, fix the parse error in the file, and reload; defer runtime-value debugging until the script parses and executes.
:::

```oca-lab
{
  "id": "lpiweb-l-014-script-triage",
  "type": "branch",
  "title": "Separate script loading from parsing failures",
  "prompt": "Follow the browser evidence in order. Fix the earliest failure before testing later behavior.",
  "start": "request",
  "nodes": {
    "request": {
      "prompt": "Network shows /assets/order-status.js returned 404, so the console has no startup message. What should the engineer investigate first?",
      "choices": [
        {
          "label": "Change the function's condition because the page did not show a status.",
          "verdict": "avoid",
          "outcome": "The function may never have loaded.",
          "explain": "Resolve the request failure before reasoning about runtime values."
        },
        {
          "label": "Correct the referenced path or deployed file, then reload and confirm a successful response.",
          "verdict": "best",
          "outcome": "The browser can receive the source before parsing or execution is diagnosed.",
          "explain": "A file that was not fetched cannot produce a source syntax failure.",
          "next": "parse"
        },
        {
          "label": "Run a copy of the function in the console and treat the release as fixed.",
          "verdict": "avoid",
          "outcome": "A console-only change disappears on reload and bypasses the broken source path.",
          "explain": "Temporary console evaluation does not update the deployed file."
        }
      ]
    },
    "parse": {
      "prompt": "After the path is fixed, Network returns 200 but Console reports an unexpected ')' at line 12 before the startup log. What is the next step?",
      "choices": [
        {
          "label": "Inspect line 12 and nearby delimiters, correct the source file, then reload to reveal any later error.",
          "verdict": "best",
          "outcome": "The browser can parse the file and proceed to execution.",
          "explain": "Fix the earliest parse failure before investigating runtime behavior."
        },
        {
          "label": "Add defer again even though the request succeeds and parsing stops at line 12.",
          "verdict": "avoid",
          "outcome": "Loading order does not repair the invalid token.",
          "explain": "Timing and source syntax are separate diagnostic layers."
        },
        {
          "label": "Ignore the syntax error because the HTTP response status is 200.",
          "verdict": "avoid",
          "outcome": "The script still cannot execute its statements.",
          "explain": "A successful resource response does not imply valid JavaScript."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming a successful page load means every script ran.** Inspect the script request and response independently.
- **Debugging in the wrong environment.** Browser code can depend on browser APIs that are not present in Node.js, and server code may not have `window` or `document`.
- **Using the console as a source editor.** Console changes are temporary. Reproduce the fix in the source file and reload.
- **Ignoring case in names.** JavaScript identifiers are case-sensitive, so spelling and capitalization must match exactly.
- **Reading only the first error.** A parse failure can prevent later statements from running. Fix the earliest error, reload, and inspect any remaining messages.
- **Logging sensitive data.** Diagnostic output can be captured in screenshots or support records. Log only values needed to reproduce the defect.
:::

:::exam-lens Exam focus
- Identify the difference between inline and external JavaScript in an HTML page.
- Recognize the purpose of `src`, `defer`, and `type="module"` at a basic level.
- Read simple declarations, expressions, function calls, and conditional statements.
- Use the browser console to inspect output and locate a reported runtime or syntax error.
- Distinguish a script-loading failure from a syntax or runtime failure.
:::

## Summary

- Browser JavaScript runs in the browser's page environment, which differs from server-side runtimes.
- Inline scripts live in HTML, while external scripts load from a separate resource.
- Basic syntax includes declarations, expressions, functions, conditions, and case-sensitive identifiers.
- The developer console displays logs and errors and can evaluate temporary diagnostic expressions.
- Confirm resource loading, then investigate parse and runtime messages in order.
