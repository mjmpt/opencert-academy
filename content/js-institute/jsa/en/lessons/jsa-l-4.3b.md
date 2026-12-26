---
id: jsa-l-4.3b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-4.3]
lang: en
title: "Generator functions and lazy sequences"
summary: "Yield values lazily with function star syntax, drive generators with next arguments, and compose sequences without eager evaluation."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/function*
    title: "function* declarations (MDN)"
    checked: 2026-12-09
    expect: ["generator"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Iteration_protocols
    title: "Iteration protocols (MDN)"
    checked: 2026-12-09
    expect: ["iteration protocols", "iterable"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Symbol/iterator
    title: "Symbol.iterator (MDN)"
    checked: 2026-12-09
    expect: ["Symbol.iterator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A report generator must process a large log in chunks, yielding one summary paragraph at a time as the reader requests more. An eager array version computes every paragraph before display, wasting work when the reader stops early. A generator version yields lazily, and a driver script passes values back into the paused generator through next arguments. The ticket asks for yield mechanics, two way communication, and early termination handling for lazy sequences.
:::

## What you need to know

### Core ideas


**Generator declarations**: A generator function declared with function star returns a generator object without executing its body. Execution starts only when next is called and pauses at each yield expression. The returned object is both an iterator and an iterable through its Symbol.iterator behaviour. Start generator bodies lazily through next calls only.

**Yield suspension**: Yield pauses execution and sends a value to the caller as the next result value. Resuming continues after the yield point with internal state intact, including local variables and loop positions. Laziness follows from suspension, because unrequested yields never execute their surrounding work. Treat yield as a pause and resume checkpoint with state retained.

**Sending values into generators**: Next can accept an argument that becomes the result of the suspended yield expression inside the generator. This two way channel lets callers answer questions the generator asks mid sequence. Drivers that send values must still handle the outward yielded values on each step. Use next arguments to answer yield expressions deliberately.

### How the pieces fit together


**Return and throw methods**: Generator objects expose return to finish the generator early and throw to inject an exception at the suspension point. A finally block inside the generator runs during return driven completion. Cleanup code therefore belongs in finally when early stops are expected. Finish generators through return when consumers stop early.

**Lazy composition**: Generators compose by yielding values from other iterables or by consuming sequences on demand inside loops. Work happens per request rather than for the whole collection upfront. Early consumer exit then avoids computing items that are never requested. Compose generators for demand driven processing of large sequences.

**Completion values**: When a generator body returns, the final next result has done true and its value is the return value. Ordinary for of consumers ignore that completion value while manual drivers can observe it. Distinguishing yielded values from the return value prevents off by one expectations in exercises. Separate yielded sequence values from the completion return value.

| Operation | Effect on generator |
|---|---|
| call generator function | creates object, body not started |
| next() | runs to next yield or completion |
| next(value) | supplies yield expression result |
| return(value) | finishes, finally blocks run |
| throw(error) | raises at suspension point |

### Checking your understanding

Trace a generator by numbering each yield in the source and writing a step table with columns for the driver call, the yielded value, the value sent back in, and the next suspension point reached. Filling the table for the lines example reveals that the reply sent on one call is consumed at the previous yield, a timing detail that surprises first readers. A second exercise wraps the loop body in try and finally blocks, then calls return mid sequence and observes the finally log line during completion. That observation connects early termination to cleanup handling. Finishing with a for of loop over a fresh generator confirms that ordinary consumers ignore the completion return value while still stopping correctly at done.

## How it works in practice

The generator yields each word, receives a reply through the next argument at the suspension point, logs the reply, and finally returns its completion value.

```js
function* lines(words) {
  for (const word of words) {
    const shout = yield word;
    console.log("heard", shout);
  }
  return "finished";
}
const gen = lines(["one", "two"]);
console.log(gen.next().value);
console.log(gen.next("reply-one").value);
console.log(gen.next());
console.log(gen.next());
```

The first next call runs the body to the first yield and returns one without logging anything, proving lazy start. The second call supplies reply-one as the yield result, so the body logs the heard line and then yields two. The third call resumes after the second yield, finishes the loop, and returns finished with done true. A fourth call would report done true with an undefined value. Exam questions trace exactly this exchange sequence plus early return cleanup, and each step follows from suspension points rather than from ordinary function return behaviour. Marking yield positions before tracing solves generator scenarios reliably.

A generator is easy to misread because calling it does not run the body. When a result looks wrong, add one probe at a time: confirm the first `next()` call, confirm the value each `yield` produces, and confirm what `return` puts in the final `done` result. That order separates three different faults that look alike from the outside. It also shows why a generator that yields nothing is still a valid sequence, and why consuming it twice is not the same as replaying a stored array.

### Diagnostic follow-up

The driver calls next with `reply-one` before the generator reaches its first `yield`, and the reply is never logged. The argument to `next` becomes the result of the currently suspended `yield`; before the first suspension there is no yield expression to receive it. Trace each call: first `next()` runs to the first yield, a later call supplies the reply, and the final result carries the generator's return value with `done: true`. If the consumer stops early, use the iterator's return path and any `finally` cleanup deliberately. Test the exact call sequence rather than treating a generator like an eager array.

:::predict The driver passes `reply-one` to the first `next()` call, but the generator does not log it. Where does a `next` argument go?
A `next` argument becomes the value of the currently suspended `yield`; the first call starts execution before any yield is suspended, so its argument is ignored. Call once to reach the yield, then send the reply and inspect the final `done` result.
:::

```oca-lab
{
  "id": "jsa-l-4.3b-branch",
  "type": "branch",
  "title": "Trace generator send and completion",
  "prompt": "Follow `next` arguments only after a yield has suspended.",
  "trademark": "Illustrative JavaScript exercise based on the ECMAScript language specification. OpenCert Academy is independent of JavaScript standards bodies.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A generator first yields `one`. The driver calls next with `reply-one` as its first call and nothing logs. Why?",
      "choices": [
        {
          "label": "The generator discarded all console output because it is lazy.",
          "verdict": "avoid",
          "outcome": "Lazy start explains the first step, but not the later reply rule.",
          "explain": "Trace each call and suspension point."
        },
        {
          "label": "The first `next` starts execution and reaches the yield; its argument has no suspended yield to become a result for.",
          "verdict": "best",
          "outcome": "The trace matches the generator's initial execution state.",
          "explain": "A later `next` argument becomes the value of the suspended yield.",
          "next": "second"
        },
        {
          "label": "The argument is automatically returned as the generator's final value.",
          "verdict": "avoid",
          "outcome": "A next argument is delivered to a suspended yield, not the return statement.",
          "explain": "Inspect `done` and `value` for each result."
        }
      ]
    },
    "second": {
      "prompt": "After the first call yields `one`, the driver sends `reply-one`, and the generator later returns `finished`. What should be observed?",
      "choices": [
        {
          "label": "The reply replaces the word that was already yielded.",
          "verdict": "avoid",
          "outcome": "The prior result was returned before the next argument was supplied.",
          "explain": "The argument becomes the suspended yield expression's result."
        },
        {
          "label": "The return value appears as an ordinary yielded word with done false.",
          "verdict": "avoid",
          "outcome": "A generator return completes iteration with done true.",
          "explain": "Distinguish yield results from the terminal return result."
        },
        {
          "label": "The generator logs the reply, yields the next word, then completes with value `finished` and `done: true`.",
          "verdict": "best",
          "outcome": "The sequence follows the suspension and return points.",
          "explain": "A subsequent next call returns done true with undefined value."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Expecting the generator body to run at creation.** Calling a generator function only constructs the object, so work waits for the first next call.
- **Treating yield like return.** Yield suspends with state retained and permits resumption, while return completes the generator.
- **Sending values on the first next call expecting effect.** The first next argument has no suspended yield to receive it and is effectively unused.
- **Ignoring finally cleanup on early stops.** Return driven completion runs finally blocks, which hold release logic for lazy resources.
- **Reading the completion value as another sequence item.** The return value arrives with done true and for of consumers skip it.
:::

:::exam-lens Exam focus
- Trace next calls through yield points including values sent back into suspension points.
- State lazy start behaviour when a generator object is created.
- Finish a generator early with return and predict finally block execution.
- Separate yielded values from the final completion return value.
:::

## Summary

- **Generator declarations**: Start generator bodies lazily through next calls only.
- **Yield suspension**: Treat yield as a pause and resume checkpoint with state retained.
- **Sending values into generators**: Use next arguments to answer yield expressions deliberately.
- **Return and throw methods**: Finish generators through return when consumers stop early.
- **Lazy composition**: Compose generators for demand driven processing of large sequences.
- **Completion values**: Separate yielded sequence values from the completion return value.
