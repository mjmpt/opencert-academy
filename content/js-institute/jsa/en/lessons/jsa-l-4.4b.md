---
id: jsa-l-4.4b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-4.4]
lang: en
title: "async and await with fetch based requests"
summary: "Write async functions that await promises sequentially or concurrently, handle rejection with try catch, and send requests with fetch."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/async_function
    title: "Async functions (MDN)"
    checked: 2026-12-09
    expect: ["async function"]
  - url: https://developer.mozilla.org/en-US/docs/Web/API/Fetch_API/Using_Fetch
    title: "Using the Fetch API (MDN)"
    checked: 2026-12-09
    expect: ["fetch"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Promise
    title: "Promise (MDN)"
    checked: 2026-12-09
    expect: ["Promise"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A dashboard loads account data with fetch, then loads preferences only after the account request succeeds, and finally renders both sections. A sequential await version works but stalls independent calls behind one another. A parallel version starts both requests before awaiting. A failed response with a server error status resolves the fetch promise anyway, and the first version renders an error body as if it were data. The ticket asks for async await sequencing, parallel start patterns, and response status handling.
:::

## What you need to know

### Core ideas


**async functions**: An async function always returns a promise, wrapping returned plain values as fulfilled and adopted returned promises by settlement. It may use await to suspend until a promise settles, then resume with the fulfilled value. A throw inside an async function rejects its returned promise rather than throwing synchronously to the caller. Treat every async function call as producing a promise outcome.

**await suspension**: Await pauses the async function until the awaited promise settles, then continues with the value or throws the rejection reason at that point. Code after an await therefore runs later even though it reads sequentially. Sequential awaits impose waiting order, so independent operations awaited one by one sum their latencies. Sequence dependent steps with await in reading order.

**try catch around awaits**: Wrapping await expressions in try catch routes rejections into the catch block as thrown errors. Catch can supply fallback data, log the failure, or rethrow for an outer handler. Without a surrounding catch, rejection propagates to the returned promise of the async function. Handle awaited failures with try catch at the await site.

### How the pieces fit together


**Parallel starts**: Starting promises before awaiting them overlaps independent work, because the operations run concurrently while the function waits. The pattern assigns promise values first, then awaits them when results are needed. Awaiting immediately after starting serialises the operations back into sequence. Start independent promises first and await them afterwards.

**Fetch promise behaviour**: Fetch returns a promise that fulfils with a Response when the network operation completes, including for error HTTP statuses. Rejection signals network level failure rather than server error responses. Code must check response.ok before treating the body as successful data. Check response status before consuming a fetch response body.

**Reading response bodies**: Response bodies are read asynchronously through methods such as json and text, each returning a promise for the content. Awaiting json parses the body and can reject on malformed content. Body reads happen once per response, so the chosen format must match the handling plan. Await body readers matching the expected content format.

| Pattern | Waiting behaviour | Best for |
|---|---|---|
| await inside try | sequential, errors caught | dependent steps |
| start then await | overlapping operations | independent requests |
| fetch then ok check | status gated bodies | server error handling |
| no catch | rejection propagates | caller owned handling |

### Checking your understanding

Measure sequencing with fake promises that record start and finish order instead of real timers. Create two operations that log when invoked and when their promises resolve, then run three patterns: awaiting each immediately, starting both before awaiting, and awaiting inside try catch with one rejecting. Recording the log order for each pattern shows serial, parallel, and caught behaviours distinctly. Next, add a fake fetch response with ok false and a json body, and observe that rendering must branch on status before parsing. That status gate is the most missed fetch rule in scenario questions, because fetch rejection intuition wrongly expects server errors to reject. Observing the fulfilled error response once fixes the mental model permanently.

## How it works in practice

Both fake requests start before any await, the try block awaits their results in order, and a catch fallback covers rejection from either awaited promise.

```js
async function loadBoth(getUser, getPrefs) {
  const userPromise = getUser();
  const prefsPromise = getPrefs();
  try {
    const user = await userPromise;
    const prefs = await prefsPromise;
    return [user, prefs];
  } catch (error) {
    return ["fallback", String(error.message)];
  }
}
const fakeUser = () => Promise.resolve("Ada");
const fakePrefs = () => Promise.resolve("dark");
loadBoth(fakeUser, fakePrefs).then(console.log);
```

Both request promises start before the first await, so their timers or network work overlap instead of summing. The try block resumes with user and then prefs values, returning the paired array that the outer then handler logs. A rejection from either promise would throw at its await point, jump to catch, and return the fallback pair. Real fetch usage adds a response.ok check after the fetch await and before the json body await, because HTTP error statuses fulfil rather than reject. Exam scenarios test start order, catch placement, and status handling as separate decisions inside one async function.

A final review habit covers network code. Make the request fail on purpose once, for example with a wrong address, and confirm that the catch branch runs and that no half updated state remains on screen. Then make it succeed with known data and confirm that the parsed body is checked before use. Those two tests cover the paths learners most often forget: assuming every response is valid JSON, and assuming a rejected promise will announce itself without a catch handler attached.

### Diagnostic follow-up

The fake request functions both start immediately, but the real dashboard receives an HTTP 503 and renders the response body as account data. `fetch` fulfills with a Response for HTTP error statuses; it does not reject solely because the status is 503. Check `response.ok` before awaiting or using the JSON body, and throw or return a controlled error when it is false. Also check that independent promises are started before either await and that both rejections are covered. Test a successful response and a 503 using a stubbed fetch, without making a network request.

:::predict The dashboard receives HTTP 503, but `fetch` does not enter catch and the error body is rendered. What check is missing?
Inspect `response.ok` after the fetch resolves and before consuming JSON. A 503 normally fulfills the fetch promise. Convert non-OK status into the application's error path, then test success and 503 with a stub rather than a live request.
:::

```oca-lab
{
  "id": "jsa-l-4.4b-branch",
  "type": "branch",
  "title": "Handle fulfilled HTTP errors and parallel starts",
  "prompt": "Separate fetch promise settlement from HTTP response status.",
  "trademark": "Illustrative JavaScript exercise based on the ECMAScript language specification. OpenCert Academy is independent of JavaScript standards bodies.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A stubbed fetch returns a Response with status 503. The promise fulfills, and code reads its JSON body as account data. What should happen?",
      "choices": [
        {
          "label": "Check `response.ok` before parsing and route a non-OK response through the controlled error path.",
          "verdict": "best",
          "outcome": "HTTP status is validated separately from promise rejection.",
          "explain": "No live network request is needed to test this branch.",
          "next": "second"
        },
        {
          "label": "Assume fetch rejects automatically for every 5xx status.",
          "verdict": "avoid",
          "outcome": "Fetch generally fulfills with a Response for HTTP error statuses.",
          "explain": "Inspect `ok` or `status` explicitly."
        },
        {
          "label": "Render the error body because it is valid JSON.",
          "verdict": "avoid",
          "outcome": "Valid JSON does not make an unsuccessful response usable account data.",
          "explain": "Validate HTTP status before body use."
        }
      ]
    },
    "second": {
      "prompt": "The error path is correct. Two independent requests must overlap, while either rejection should produce a fallback. What sequence should be verified?",
      "choices": [
        {
          "label": "Await the user request before calling the preferences function.",
          "verdict": "avoid",
          "outcome": "That serializes independent work and delays the second request.",
          "explain": "Create both promises before awaiting either."
        },
        {
          "label": "Check only the first response and leave the second rejection unhandled.",
          "verdict": "avoid",
          "outcome": "Either awaited operation can fail.",
          "explain": "Cover both responses and rejection paths."
        },
        {
          "label": "Start both promises before the first await, check each response status, and catch rejection or converted non-OK errors around the awaited operations.",
          "verdict": "best",
          "outcome": "The pattern preserves overlap and gives both failure paths a controlled result.",
          "explain": "Test a success pair, one rejection, and one 503 response with stubs."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Awaiting each independent request immediately.** Immediate awaits serialise operations that could overlap when started together.
- **Expecting async functions to throw synchronously.** Failures inside async functions reject the returned promise instead.
- **Handling fetch success without a status check.** Error HTTP statuses fulfil the fetch promise with a non ok response.
- **Reading a response body twice in different formats.** Each response body can be consumed once, so choose json or text deliberately.
- **Placing catch outside the awaiting function only by habit.** Await site try catch handles failures where fallbacks are decided most clearly.
:::

:::exam-lens Exam focus
- Sequence dependent steps with await and overlap independent steps by starting promises first.
- Catch rejections from awaited promises at the await site with try catch.
- Check response.ok after fetch before reading the body as data.
- State that async functions return promises for plain, adopted, and thrown outcomes.
:::

## Summary

- **async functions**: Treat every async function call as producing a promise outcome.
- **await suspension**: Sequence dependent steps with await in reading order.
- **try catch around awaits**: Handle awaited failures with try catch at the await site.
- **Parallel starts**: Start independent promises first and await them afterwards.
- **Fetch promise behaviour**: Check response status before consuming a fetch response body.
- **Reading response bodies**: Await body readers matching the expected content format.
