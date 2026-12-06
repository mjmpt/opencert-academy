---
id: jse-l-1.2
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-1.2]
lang: en
title: "Running scripts in a page and in the console"
summary: "How to run a first script: in the browser console, in a script element on a page, from an external file with defer, and from a terminal with Node.js, and how to read console.log output."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/script
    title: "The script element (MDN)"
    checked: 2026-12-06
    expect: ["defer", "src"]
  - url: https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Scripting/What_is_JavaScript
    title: "What is JavaScript? (MDN)"
    checked: 2026-12-06
    expect: ["defer", "console"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/console/log_static
    title: "console: log() static method (MDN)"
    checked: 2026-12-06
    expect: ["log"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The team lead asks Tomas, a new hire, to add a "welcome back" message to the booking site's home page. He has never written JavaScript before. He needs a working setup within the hour: a text editor, a browser, and a way to see what his code does. He also wants to know where to try small ideas quickly without editing the real page every time.

This lesson walks through the simple environment that every beginner needs: the browser console for quick tests, a `script` element inside an HTML page, an external script file loaded with `defer`, and Node.js for running a file from a terminal. It also shows how to read output printed with `console.log`.

## What you need to know

### The tools you need

A basic JavaScript setup has only three parts.

1. A **text editor** to write code. Any editor that saves plain text works. Editors made for code add colour and error hints.
2. A **browser**. It contains a JavaScript engine and developer tools.
3. Optionally, **Node.js**, to run script files from a terminal without a browser.

You do not need to install a compiler or run a build step, because the engine reads the source directly.

### The browser console

Every major browser has developer tools. They open with the F12 key on most systems, or from the page menu. One of the tabs is the **console**. You type a line of JavaScript at the prompt, press Enter, and the engine runs it at once. The console also shows messages that the page's own scripts print, plus error messages.

The console is the fastest place to test an idea such as `2 + 3` or `"abc".length`. It also prints the result of the last expression you typed. Nothing is saved: when you reload the page, the line you typed is gone.

### console.log

The standard way to see a value from a running script is `console.log()`. It prints its arguments to the console, separated by spaces. The browser console shows them in the developer tools. Node.js prints them in the terminal.

```js
console.log("Hello");
console.log("Total:", 3 * 4);
console.log(10, true, "text");
```

The three calls print:

```text
Hello
Total: 12
10 true text
```

Note that `console.log` is the object `console` with its method `log`. It is not the same as `alert`, which opens a dialog. For debugging, `console.log` is preferred because it does not interrupt the page.

### Scripts inside a page

To run code as part of a web page, put it in a `<script>` element in the HTML. The browser reads the HTML from top to bottom. When it reaches the script, it runs the code.

```html
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Booking site</title>
</head>
<body>
  <h1 id="title">Welcome</h1>
  <script>
    console.log("page script runs");
  </script>
</body>
</html>
```

Code written directly between the tags is called an **inline script**. It is fine for small experiments. For real projects, scripts live in separate files.

### External script files

An **external script** is a file with the extension `.js`. The HTML points at it with the `src` attribute of the `script` element.

```html
<script src="app.js"></script>
```

External files keep HTML and code apart, can be reused on many pages, and can be cached by the browser. An element that has a `src` attribute should not also contain inline code, so use the element either with `src` or with inline code, not both.

### Where the script tag goes, and defer

The position of a script matters because the browser builds the page while it reads. If a script that needs the page's elements runs before they exist, it cannot find them. MDN gives two ways to avoid that: place the script at the end of the body, or add the `defer` attribute to a script in the head. A **deferred** script is downloaded while the HTML is parsed and runs after the whole document has been parsed. The MDN learning page recommends `defer` for external scripts, or `async` if the script does not need the HTML to be ready.

| Approach | When the script runs | Typical use |
|---|---|---|
| Inline `<script>` in body | When the parser reaches it | Small tests |
| `<script src="app.js">` in head, no attribute | Immediately, blocks parsing | Rare, old pages |
| `<script src="app.js" defer>` | After the HTML is parsed, in order | Normal choice for page code |
| `<script src="app.js" async>` | As soon as it is downloaded | Independent scripts |

### Running a file with Node.js

With Node.js installed, you save code in a file and run it from a terminal. No page is involved.

```text
$ node hello.js
```

Node.js runs the file, prints the `console.log` output in the terminal and exits when the script is done. Typing `node` with no file name opens an interactive prompt, which works like the browser console.

## How it works in practice

Tomas creates a folder with two files. The first is `index.html`.

```html
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Booking site</title>
  <script src="app.js" defer></script>
</head>
<body>
  <h1>Booking site</h1>
</body>
</html>
```

The second is `app.js`, in the same folder.

```js
const visitor = "Tomas";
console.log("Welcome back, " + visitor);
console.log("Items in cart:", 0);
```

He opens `index.html` in the browser, presses F12 and selects the Console tab. The console shows:

```text
Welcome back, Tomas
Items in cart: 0
```

To confirm the order of work, he tries three experiments.

1. He removes `defer` and the script still prints, because it does not touch the page's elements yet. He puts it back, since later steps will need the elements.
2. He misspells `console` as `consol`. The console shows a `ReferenceError`, and the file name and line number are shown next to the message, so he can open the right line.
3. He types `console.log("Tomas".length)` at the console prompt. It prints `5`, the number of characters in the text.

Finally he runs the same file outside the browser to compare environments.

```text
$ node app.js
Welcome back, Tomas
Items in cart: 0
```

Both environments print the same text because the code uses only language features and `console.log`, which exist in both. If he had used `alert`, Node.js would have failed, because `alert` belongs to the browser.

## Common pitfalls

- **Opening the page but not the console.** Errors are not shown on the page. Open the developer tools console to see them.
- **Putting code between `<script src="...">` and `</script>`.** An element with `src` should not hold inline code. Use two separate elements.
- **A script that cannot find page elements.** The script ran before the HTML existed. Use `defer`, or move the script to the end of the body.
- **Typing a wrong file name in `src`.** The page loads, but the script does not, and the Network tab shows a failed request. Check the path and the case of the letters.
- **Expecting console experiments to persist.** Console input is lost on reload. Put code you want to keep in a file.
- **Using `alert` to debug.** It stops the page until closed, and it does not exist in Node.js. Use `console.log`.

## Exam focus

- Name the ways to run a script: console, inline `script` element, external file with `src`, and Node.js from a terminal.
- Read the output of a few `console.log` calls, including more than one argument.
- Explain what `defer` does and why script position matters.
- Know that `console.log` writes to the console, while `alert` shows a dialog.
- Tell what can run in both environments and what is browser only.

## Summary

- You need an editor and a browser. Node.js is optional for running files outside a page.
- The browser console runs single lines at once and shows messages and errors.
- `console.log()` prints its arguments, separated by spaces.
- Inline scripts live between `<script>` tags. External scripts use `src` and must not have inline code.
- `defer` runs an external script after the HTML is parsed, in order.
- `node file.js` runs a script file in a terminal.
