---
id: jsa-l-4.4
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-4.4]
lang: en
title: "Callbacks, promises, and chaining asynchronous work"
summary: "Sequence asynchronous operations with callbacks and promises, chain then handlers, propagate errors to catch, and settle once with finally."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Promise
    title: "Promise (MDN)"
    checked: 2026-12-09
    expect: ["Promise"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/async_function
    title: "Async functions (MDN)"
    checked: 2026-12-09
    expect: ["async function"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Closure
    title: "Closure (MDN)"
    checked: 2026-12-09
    expect: ["closure"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A profile loader must fetch a user, then fetch that user orders, then render totals. A callback version nests three levels deep and handles errors unevenly at each level. A promise version chains handlers, and one failed step now reaches a single catch block while later success handlers are skipped. A cleanup step must run whether the chain succeeds or fails. The ticket asks for promise states, chaining rules, and error propagation through then and catch handlers.
:::

## What you need to know

### Core ideas


**Asynchronous callbacks**: A callback is a function supplied to an asynchronous operation for invocation when its result arrives. Nested callbacks express dependent steps by placing each next step inside the previous completion handler. Error handling repeats at every level in that style, which produces deep nesting and scattered failure paths. Sequence dependent steps through nested callbacks and expect scattered errors.

**Promise states**: A promise represents a future value with three states: pending, fulfilled with a value, or rejected with a reason. Settlement happens at most once, after which the state and settled value are fixed. Consumers attach handlers that run after settlement rather than polling the state directly. Decide outcomes from pending, fulfilled, and rejected settlement.

**Executor and resolution**: A promise is created with an executor function receiving resolve and reject callbacks for the eventual outcome. Calling resolve fulfils with a value while calling reject settles as rejected with a reason. Synchronous throws inside the executor reject the promise automatically. Create promises through executors that resolve or reject exactly once.

### How the pieces fit together


**Chaining with then**: Then registers fulfilment and rejection handlers and returns a new promise for the handler result. Returning a promise from a handler makes the chain adopt its eventual state, which sequences dependent asynchronous steps flatly. Returning a plain value fulfils the next link with that value after the handler completes. Chain dependent steps by returning values or promises from handlers.

**Error propagation to catch**: A throw inside a handler or a rejected returned promise rejects the derived promise, skipping ahead to the next rejection handler. Catch registers rejection handling and can recover the chain by returning a value. Errors therefore travel forward through links until a catch handles them or the chain ends unhandled. Send failures forward to catch and recover by return value.

**Finally settlement handling**: Finally registers a handler that runs after settlement regardless of outcome, without receiving the settled value or reason. Its return value does not replace the chain outcome unless the handler itself throws or returns a rejected promise. Cleanup such as spinner dismissal belongs in finally handlers. Run cleanup in finally while preserving the settled outcome.

| State or link | Meaning | Next consumer sees |
|---|---|---|
| pending | not settled yet | handlers wait |
| fulfilled | value available | value in then handler |
| rejected | failure available | reason in catch handler |
| then return | new promise state | adopted downstream |

### Checking your understanding

Trace a promise chain on paper as a sequence of promise boxes, marking each box pending, fulfilled, or rejected only after its handler runs. Returning a promise from a handler links the next box to that inner promise state, which is the adoption step learners most often omit. A second exercise makes the middle link throw after logging, then records which later handlers run and confirms that catch receives the thrown reason while finally still executes. A third variation returns a recovery value from catch and observes the chain becoming fulfilled again for any following then handlers. Those three traces cover success, failure, and recovery paths that scenario questions rotate through with different domain stories.

## How it works in practice

The chain doubles through a returned promise, logs the fulfilled result, and runs a finally handler after settlement on the success path.

```js
function delayValue(value, fail) {
  return new Promise((resolve, reject) => {
    setTimeout(() => {
      if (fail) reject(new Error("failed"));
      else resolve(value);
    }, 5);
  });
}
delayValue(2, false)
  .then((v) => delayValue(v*3, false))
  .then((v) => console.log("result", v))
  .catch((e) => console.log("caught", e.message))
  .finally(() => console.log("settled"));
```

The first handler receives 2 and returns a promise that fulfils with 6 after its timer, so the second handler logs result 6. The catch handler stays silent on the success path because no link rejected. The finally handler prints settled after the handlers because settlement has occurred by then. Changing the second delayValue call to fail would skip the result handler, deliver the error to catch, and still run finally, demonstrating forward error propagation in one variation. Exam questions vary which link fails and ask what prints, and tracing settlement link by link with adoption rules answers every variation without memorising outputs.

When asynchronous code misbehaves, reproduce it with the smallest possible delay first. Replace the real network or timer with a short promise that resolves to a known value, and log the order of the synchronous lines and the asynchronous callbacks. Most ordering faults become obvious in that trace, because the synchronous lines always finish before any callback runs. Once the order is understood, widen the delay and confirm that the same chain still produces the same result without depending on timing luck.

### Diagnostic follow-up

The profile request rejects, but the UI still renders a stale total from a prior user. Trace the promise chain through the rejection and catch handler, then inspect state updates around the chain. A rejection skips later fulfillment handlers until a rejection handler is reached; `finally` runs after settlement but does not convert the failure into success. Clear or mark the displayed state before starting a new request, and only publish the new total from a fulfilled chain. Test both a fulfilled request and a rejected first or second step with a short deterministic promise.

:::predict A profile request rejects, yet the UI shows a previous user's total. What should the chain and state handling be checked for?
Trace which fulfillment handlers are skipped and where the rejection is caught. `finally` runs after settlement but does not create a success value. Clear or mark old UI state before loading and publish totals only from the current fulfilled result.
:::

:::warning Common pitfalls
- **Nesting callbacks for dependent steps without discipline.** Deep nesting scatters error handling and makes ordering hard to review.
- **Forgetting to return promises inside then handlers.** Without the return, the chain proceeds immediately instead of adopting the inner settlement.
- **Expecting later then handlers to run after a rejection.** Rejection skips fulfilment handlers until a catch link handles the reason.
- **Settling a promise more than once in reasoning.** The first resolve or reject wins and later calls are ignored.
- **Using finally to replace outcomes.** Finally runs cleanup while the settled value or reason normally continues downstream.
:::

:::exam-lens Exam focus
- Trace fulfilment through then chains where handlers return values or promises.
- Predict which handlers skip when a middle link rejects or throws.
- Recover a rejected chain by returning a value from catch.
- Run cleanup in finally for both success and failure paths.
:::

## Summary

- **Asynchronous callbacks**: Sequence dependent steps through nested callbacks and expect scattered errors.
- **Promise states**: Decide outcomes from pending, fulfilled, and rejected settlement.
- **Executor and resolution**: Create promises through executors that resolve or reject exactly once.
- **Chaining with then**: Chain dependent steps by returning values or promises from handlers.
- **Error propagation to catch**: Send failures forward to catch and recover by return value.
- **Finally settlement handling**: Run cleanup in finally while preserving the settled outcome.
