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

:::brief Bug Ticket: Duplicate Email Validation Across Browser and Server
Priya is a junior developer on a small team that runs an online booking site. Her first ticket reads: "The sign-up form accepts an email without an @ sign. Fix it." She opens the repository and finds two places that check the email. One is a script that runs in the visitor's browser. The other is a Node.js file on the company server. Her lead says both checks must stay. Priya asks the obvious question: "Why do we validate the same input twice, and why does the same language run in both places?"
:::

## Interpreted versus compiled execution

A computer processor does not understand JavaScript, C++, or Python. It executes machine code. Some program has to translate source text into instructions the processor can run. There are two classic models for that translation.

- **Ahead-of-time (AOT) compilation.** A program called a **compiler** reads all of your source code first and produces a separate executable file of machine code. You run that binary later. Languages such as C++, Rust, and Go follow this model. If the compiler finds a grammar or type mistake, the build fails before the program can start at all.
- **Interpretation.** A program called an **interpreter** reads your source code and carries it out from top to bottom without asking you to generate a separate output file first. MDN describes interpreted languages as ones where code executes top to bottom and results appear immediately.

MDN calls JavaScript a lightweight interpreted language. That is the core answer the exam expects when it asks whether JavaScript is interpreted or compiled. You hand source text to a JavaScript engine, and it runs that text directly. You do not invoke a separate compiler step just to run a small script.

### Just-in-time compilation inside modern engines

Modern JavaScript engines do more than read text line by line. MDN notes that most modern interpreters use **just-in-time (JIT) compiling** to improve performance. While the script runs, the engine compiles hot code paths into a faster binary form behind the scenes. The MDN glossary contrasts two styles of compilation: **ahead-of-time (AOT)**, where all translation finishes before execution starts, and **just-in-time (JIT)**, where translation happens during the run.

The practical summary is straightforward. JavaScript is categorized as an interpreted language, and its engines are free to compile parts of it internally for speed. As a developer, you still ship source text and never run a manual compiler step yourself.

```oca-walkthrough
{
  "id": "jse-l-1-1-engine-flow",
  "mode": "flow",
  "platform": "ECMAScript Engine Pipeline",
  "title": "From JavaScript source text to runtime execution",
  "caption": "How a JavaScript engine parses source code, catches syntax errors early, and uses JIT compilation behind the scenes.",
  "trademark": "Illustrative execution diagram. JavaScript is a registered trademark of Oracle Corporation. ECMAScript is a standard of Ecma International. Node.js is a trademark of the OpenJS Foundation.",
  "nodes": [
    { "id": "src", "role": "Input", "label": "Source (.js)" },
    { "id": "parse", "role": "Stage 1", "label": "Parser & Syntax Check" },
    { "id": "jit", "role": "Stage 2", "label": "Interpreter & JIT" },
    { "id": "host", "role": "Host API", "label": "Browser DOM / Node.js" }
  ],
  "edges": [
    { "from": "src", "to": "parse", "label": "read source" },
    { "from": "parse", "to": "jit", "label": "AST / bytecode" },
    { "from": "jit", "to": "host", "label": "host calls" }
  ],
  "steps": [
    {
      "label": "1. Parse source before line 1 executes",
      "note": "The engine scans and parses the entire script first. A missing parenthesis or bracket triggers a SyntaxError here, so zero lines run.",
      "activeNodes": ["src", "parse"],
      "activeEdge": "src->parse",
      "states": { "parse": "SyntaxError check" },
      "badge": "No output if parsing fails"
    },
    {
      "label": "2. Interpret and JIT-compile hot paths",
      "note": "Statements execute top to bottom. Modern engines compile frequently executed functions just in time to native machine code for speed.",
      "activeNodes": ["parse", "jit"],
      "activeEdge": "parse->jit",
      "states": { "jit": "JIT active" },
      "badge": "No manual compile command needed"
    },
    {
      "label": "3. Call host environment APIs",
      "note": "Core language rules stay identical everywhere. Browser engines provide document and window, while Node.js provides process and file APIs.",
      "activeNodes": ["jit", "host"],
      "activeEdge": "jit->host",
      "states": { "host": "environment call" },
      "badge": "Runtime errors stop only the failing line"
    }
  ]
}
```

### When syntax errors and runtime errors appear

Because the engine parses the script when it loads it, mistakes surface at two distinct moments.

- A **syntax error** (for example a missing closing parenthesis) is detected while the engine parses the file. Execution never begins, and nothing in the file runs.
- A **runtime error** (for example calling a function that does not exist) is detected only when execution reaches that exact line. Every earlier line has already executed, and its side effects remain.

This explains why a script can log two messages and then crash on line three. It also explains why untested branches hide bugs: a typo inside an `if` branch that never executes stays invisible until the day that condition becomes true in production.

:::predict Predict before running: if line 1 prints `step 1` and line 4 has an unclosed parenthesis, what appears in the console?
Nothing appears. A missing parenthesis is a `SyntaxError` caught during parsing, before the engine executes line 1.
:::

## ECMAScript standards and JavaScript engines

JavaScript is specified by a standard called **ECMAScript**, published as ECMA-262. The standard defines the core language: variables, operators, data types, control flow, functions, and error handling. Browsers and server runtimes implement that standard inside a piece of software called an **engine**. SpiderMonkey (Firefox) and V8 (Chrome) are two major engines, and Node.js embeds V8. Because engines follow the same specification, a `for` loop or arrow function produces the same result in every compliant runtime.

The ECMAScript specification does not define the Document Object Model (DOM). The DOM, the tree of page elements that scripts inspect and update, belongs to the browser host environment. That separation is why the same language can run in completely different environments without changing its grammar.

## Client-side versus server-side JavaScript

**Client-side JavaScript** executes inside the visitor's browser. It responds to clicks, validates form inputs before submission, modifies page elements, and interacts with the DOM through globals such as `document` and `window`. The browser downloads the source code with the page and executes it on the visitor's own device.

**Server-side JavaScript** executes on a server outside any browser. The most common runtime is **Node.js**. Server-side code reads files, listens for HTTP requests, and queries databases. MDN notes that JavaScript on the server can respond to custom requests sent by browser code. Because there is no HTML page on the server, there is no `document` or `window` object.

| Question | Client side (browser) | Server side (Node.js) |
|---|---|---|
| Who executes the code? | The visitor's browser | A server controlled by the team |
| Typical responsibilities | React to clicks, validate forms, update DOM | Read files, answer HTTP requests, persist data |
| DOM available? | Yes: `document`, `window` | No |
| Can the visitor alter the code? | Yes, via developer tools | No, source stays on the server |
| Safe as the sole security gate? | No | Yes |

### Why Priya's team validates in both places

The browser check gives the visitor immediate feedback: a red error message appears as soon as the `@` sign is missing, with no network round-trip. The server check is the authoritative gate, because anyone can disable browser scripts, edit client code in developer tools, or send an HTTP request directly. The client check is for user experience, and the server check is for data integrity and security.

## Testing environment differences and execution order

Priya verifies which host environment is running by checking whether `document` and `process` exist.

```js
// check-env.js
console.log(typeof document);
console.log(typeof process);
```

Running this file with Node.js prints:

```text
undefined
object
```

In a normal browser console, the same two lines print `object` for `document` and `undefined` for `process`. The language did not change; only the host environment changed. The `typeof` operator safely returns `"undefined"` for an undeclared global name without throwing a `ReferenceError`.

Next, Priya traces top-to-bottom execution with a runtime failure:

```js
console.log("step 1");
console.log("step 2");
console.log(missingFunction());
console.log("step 4");
```

The engine runs lines 1 and 2, prints `step 1` and `step 2`, and stops at line 3 with `ReferenceError: missingFunction is not defined`. Line 4 never runs. Compare that with a missing parenthesis on line 4, which stops the entire file during parsing before `step 1` ever prints.

Priya documents the `typeof document !== "undefined"` guard for shared helper scripts that need to detect their environment. She then updates both validation checks: the browser form shows instant feedback when `@` is missing, and the Node.js handler rejects any request missing `@`. Her lead approves the fix.

:::warning Common misconceptions during code reviews
- **Claiming JavaScript requires a manual compile step.** Engines may use JIT compilation internally, but developers pass source text directly to the runtime.
- **Relying on client-side validation for security.** Visitors control the browser and can bypass client scripts. Always enforce rules on the server.
- **Using `document` or `window` inside Node.js.** Those objects belong to browsers. Accessing them directly in Node.js throws a `ReferenceError`.
- **Confusing Java with JavaScript.** They are distinct languages with different ecosystems and design goals.
:::

:::exam-lens What JSE-1.1 tests
Expect questions asking whether JavaScript is interpreted or compiled (interpreted language whose modern engines also use JIT compilation), when syntax errors appear compared to runtime errors, what ECMAScript standardizes versus what the browser DOM provides, and how client-side execution differs from server-side Node.js execution.
:::

## Quick recap

- JavaScript is an interpreted language executed top to bottom by an engine. Modern engines also apply just-in-time (JIT) compilation behind the scenes.
- Ahead-of-time (AOT) compilation translates an entire program into a separate binary before execution; JavaScript does not require you to do that step manually.
- A syntax error aborts parsing before line 1 executes. A runtime error stops execution only when that line runs.
- ECMAScript (ECMA-262) defines the core language standard; engines such as V8 and SpiderMonkey implement it.
- Browser JavaScript accesses the DOM (`document`, `window`). Node.js runs server-side JavaScript without a DOM.
