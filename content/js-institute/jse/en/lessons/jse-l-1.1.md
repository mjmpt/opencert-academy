---
id: jse-l-1.1
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-1.1]
lang: en
title: "Interpreted or compiled, client or server"
summary: "What it means that JavaScript is an interpreted language that modern engines also compile on the fly, and where JavaScript runs: in the browser (client side) and on a server with Node.js."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Scripting/What_is_JavaScript
    title: "What is JavaScript? (MDN)"
    checked: 2026-12-06
    expect: ["interpreted", "just-in-time compiling", "server-side"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Compile
    title: "Compile (MDN glossary)"
    checked: 2026-12-06
    expect: ["just-in-time", "ahead-of-time"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Introduction
    title: "JavaScript Guide: Introduction (MDN)"
    checked: 2026-12-06
    expect: ["ECMAScript", "Node.js"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Priya is a junior developer on a small team that runs an online booking site. Her first ticket reads: "The sign-up form accepts an email without an @ sign. Fix it." She opens the project and finds two places that check the email. One is a script that runs in the visitor's browser. The other is a Node.js file on the company server. Her lead says both must stay. Priya asks the obvious question: "Why do we check the same thing twice, and why is it the same language in both places?"

To answer, she needs two ideas that the exam also expects. First, how JavaScript code actually gets executed: is it interpreted, compiled, or both? Second, where JavaScript can run: on the client side (the browser) and on the server side (Node.js). This lesson gives both ideas, with small examples you can run in a console.

## What you need to know

### Compiled and interpreted code

A computer processor does not understand JavaScript, C++ or Python. It understands machine code. Something has to translate the code you write into instructions the processor can run. There are two classic ways to do that.

- **Compilation.** A program called a **compiler** reads all of your source code first and produces a separate file of machine code. You run that file later. Languages such as C++, Rust and Go work this way. If the compiler finds a mistake, you get an error before the program starts at all.
- **Interpretation.** A program called an **interpreter** reads your source code and carries it out while it reads, from top to bottom. You do not get a separate output file. The MDN learning pages describe interpreted languages as ones where the code runs from top to bottom and the result is returned immediately.

MDN calls JavaScript a lightweight interpreted language. That is the answer the exam expects when it asks "is JavaScript interpreted or compiled?". In plain terms: you hand the source text to a JavaScript engine, and it runs it. You do not run a separate build step before you can try a small script.

### Modern engines also compile

There is a detail that separates a beginner from a careful learner. MDN notes that most modern JavaScript interpreters use a technique called **just-in-time (JIT) compiling** to improve performance. The source code is compiled into a faster binary form while the script is running, so it can run as quickly as possible. The MDN glossary describes the two common styles of compilation: **ahead-of-time (AOT)**, where all translation happens before the program runs, and **just-in-time (JIT)**, where translation happens during the run.

So the honest summary is this. JavaScript is described as an interpreted language. Its engines are free to compile parts of it behind the scenes. As a programmer you never invoke the compiler yourself. For the exam, remember three facts: JavaScript source is not compiled by you before running, code is executed top to bottom by an engine, and JIT compilation is an engine optimisation, not a step in your workflow.

### What this means for errors

Because the engine reads your script when it loads it, mistakes show up in two different moments.

- A **syntax error** (for example a missing closing bracket) is found when the engine parses the file. The script does not start. Nothing in the file runs.
- A **runtime error** (for example calling a function that does not exist) is found only when execution reaches that line. Lines before it have already run, and their effects remain.

This is why a script can print three lines and then stop with an error on the fourth. It is also why testing every branch of your code matters: a typo inside an `if` branch that never runs will stay hidden until the day it does.

### ECMAScript and engines

JavaScript is defined by a standard called **ECMAScript**, documented in the ECMA-262 specification. The standard describes the language itself: variables, operators, functions, loops and so on. Browsers and other programs implement it in a piece of software called an **engine**. SpiderMonkey (Firefox) and V8 (Chrome) are two well-known engines, and Node.js uses V8. Because the language is standardised, the same `for` loop or arrow function behaves the same way in every compliant engine.

The ECMAScript specification does not describe the Document Object Model (DOM). The DOM, the tree of page elements that a script can read and change, belongs to the browser. That distinction is the key to the next section.

### Client side and server side

**Client-side JavaScript** runs inside the visitor's browser. It reacts to clicks, checks form fields before they are sent, changes what the page shows, and talks to the DOM through objects such as `document` and `window`. The code is downloaded with the page and runs on the visitor's own device.

**Server-side JavaScript** runs on a server, outside any browser. The popular environment for this is **Node.js**. Node.js code can read files, listen for network requests and talk to databases. MDN notes that JavaScript on the server can respond to custom requests sent by code running in the browser. There is no page on the server, so there is no `document` there.

| Question | Client side (browser) | Server side (Node.js) |
|---|---|---|
| Who runs the code? | The visitor's browser | A server owned by the team |
| Typical job | React to clicks, check a form, update the page | Read data, answer requests, store orders |
| DOM available? | Yes: `document`, `window` | No |
| Can the visitor change the code? | Yes, they can open developer tools | No, the code stays on the server |
| Can it be trusted for security checks? | No | Yes |

The same language is used in both places, and the language rules (variables, loops, functions) are identical. What differs is the set of objects the environment provides.

### Why Priya's team checks twice

The browser check gives the visitor instant feedback: a red message appears as soon as the @ sign is missing, and no network trip is needed. The server check is the real gate, because anyone can switch off or edit browser code and send a request directly. The browser check is a convenience, and the server check is the rule. This split between a fast, friendly client and a strict server is the daily reason developers care about the difference.

## How it works in practice

Priya wants to prove to herself which environment she is in. She writes a tiny script that asks whether the browser's `document` object exists, and runs it in two places.

```js
// check-env.js
console.log(typeof document);
console.log(typeof process);
```

Run this file with Node.js on the server:

```text
$ node check-env.js
undefined
object
```

Now paste the same two lines into the console of a browser page. The console prints `object` for `document` and, in a normal browser, `undefined` for `process`. The language did not change. Only the environment changed. The operator `typeof` returns a string that names the type of its operand, and it returns `"undefined"` for a name that does not exist at all, without raising an error.

Next she looks at the order in which an engine runs a file, to see interpretation top to bottom.

```js
console.log("step 1");
console.log("step 2");
console.log(missingFunction());
console.log("step 4");
```

The engine runs the first two lines and prints them. At line three, `missingFunction` is not defined, so a `ReferenceError` is raised and the script stops. Line four never runs. The output is:

```text
step 1
step 2
ReferenceError: missingFunction is not defined
```

Compare this with a missing closing parenthesis on line four. A syntax error is found while the file is parsed, so not even `step 1` is printed. Priya writes both cases in her notes. She adds a third note for her lead: the `typeof document` guard can be used in code that must work in both places, for example a small helper that logs a message in Node.js and shows an alert in a browser.

Finally, she fixes the ticket. In the browser script she checks that the email contains `@` and shows a message if it does not. In the Node.js file she repeats the check and rejects the request. Her lead approves because the visitor gets fast feedback and the server stays in charge.

## Common pitfalls

- **Saying "JavaScript is compiled by me".** There is no compile step that you run before a script. Engines may use JIT compilation internally, but you hand over source text.
- **Believing a browser check is enough.** Visitors can edit or disable client-side code. Any rule that protects data must also run on the server.
- **Using `document` or `window` in Node.js.** They do not exist there. Using them raises a `ReferenceError`. Guard with `typeof document !== "undefined"` when code must run in both places.
- **Mixing up Java and JavaScript.** They are different languages with different uses. The similar name is a historical accident.
- **Thinking the standard and the engine are the same thing.** ECMAScript is the written standard. V8 and SpiderMonkey are engines that implement it.
- **Expecting a runtime error to stop the file before it starts.** Only syntax errors do that. Runtime errors stop the script at the failing line, after earlier lines have already run.

## Exam focus

- Be able to say that JavaScript is an interpreted language, and that modern engines use just-in-time compiling to speed it up.
- Tell compiled and interpreted execution apart: when translation happens and when errors appear.
- Name client-side and server-side contexts and give one task for each, plus the main environment for server-side code, Node.js.
- Know that `document` and `window` belong to the browser, not to the language standard.
- Recognise ECMAScript as the standard that engines implement.

## Summary

- JavaScript is described as an interpreted language: an engine runs the source from top to bottom.
- Modern engines use just-in-time compilation behind the scenes. You do not run a compile step yourself.
- A syntax error stops a script before it starts. A runtime error stops it at the failing line.
- ECMAScript is the standard (ECMA-262). Engines such as V8 and SpiderMonkey implement it.
- Client-side JavaScript runs in the browser and works with the DOM. Server-side JavaScript runs in Node.js and has no DOM.
- Client-side checks give feedback. Server-side checks enforce rules.
