---
id: jsa-l-4.3
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-4.3]
lang: en
title: "Iterators and the iterable protocol"
summary: "Implement the iterator protocol with next results, consume iterables with for of, and customise iteration through Symbol.iterator."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Iteration_protocols
    title: "Iteration protocols (MDN)"
    checked: 2026-12-09
    expect: ["iteration protocols", "iterable"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Symbol/iterator
    title: "Symbol.iterator (MDN)"
    checked: 2026-12-09
    expect: ["Symbol.iterator"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array
    title: "Array (MDN)"
    checked: 2026-12-09
    expect: ["Array"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A paged data source must yield records one at a time without loading every page into memory. A handmade iterator object returns value and done pairs, and a for of loop consumes it through the iterable protocol. A range object then needs its own iteration from a start to an end value exclusive. The ticket asks for protocol mechanics, manual next driving, and a custom iterable built around Symbol.iterator.
:::

## What you need to know

### Core ideas


**Iterator result objects**: An iterator is an object with a next method returning result objects containing value and done fields. The done flag signals completion separately from the current value, which may itself be undefined. Consumers stop when done is true and typically ignore the final value field for ordinary sequences. Drive consumers through value and done result pairs.

**Iterable protocol**: An iterable is an object with a Symbol.iterator method returning an iterator for each traversal. Arrays, strings, Maps, Sets, and typed arrays implement this protocol natively. for of loops and spread syntax consume objects through this protocol rather than through indexes. Expose iteration by providing Symbol.iterator returning an iterator.

**for of consumers**: A for of loop repeatedly calls next on the iterator obtained from Symbol.iterator until done reports true. Breaking out of the loop invokes the iterator return method when present for cleanup. Index based loops remain possible, but protocol consumers work uniformly across built in and custom iterables. Consume every iterable kind through one for of pattern.

### How the pieces fit together


**Custom iterable objects**: A range object can implement Symbol.iterator to return a fresh iterator closing over current position state. Each traversal calls Symbol.iterator again, so repeated loops restart from the beginning. Iterator state lives in the returned object rather than shared on the iterable itself. Return a fresh iterator per Symbol.iterator call.

**Manual next driving**: Calling next manually reveals protocol steps that for of hides, including the final done result. Manual driving suits exercises and specialised consumers that need stepwise control. Errors thrown inside next propagate to the manual caller just as they would inside a loop. Use manual next calls to inspect stepwise protocol behaviour.

**Spread and destructuring consumers**: Spread into arrays and array destructuring also consume iterables through the protocol. Destructuring a generator or custom iterable pulls exactly the needed number of results. Protocol awareness therefore covers loops, spreads, and patterns with one mechanism. Recognise spread and destructuring as protocol consumers.

| Participant | Required surface | Produces |
|---|---|---|
| iterable | Symbol.iterator method | iterator per traversal |
| iterator | next method | value and done pairs |
| for of loop | iterable input | stepwise consumer |
| manual caller | iterator reference | observed result objects |

### Checking your understanding

Drive the range iterator manually in a lab script by calling next five times and printing each result object. The sequence shows values with done false followed by a final result whose done is true and whose value is absent. That observation fixes the common misconception that done arrives together with the last value. Next, iterate the range twice in the same script to confirm that each traversal restarts because Symbol.iterator manufactures a new iterator with fresh state. Finally, break out of a for of loop after two values and add a return method to the iterator that logs cleanup. Observing the cleanup call demonstrates early exit handling that scenario questions include when they ask about generators and custom iterables stopped mid stream.

## How it works in practice

The range object returns a fresh iterator per traversal, the for of loop prints each value until done, and spread collects the same sequence into an array.

```js
const range = {
  from: 2,
  to: 5,
  [Symbol.iterator]() {
    let current = this.from;
    const end = this.to;
    return {
      next() {
        return current < end
          ? { value: current++, done: false }
          : { done: true };
      }
    };
  }
};
for (const n of range) console.log(n);
console.log([...range].join(","));
```

The loop prints 2, 3, and 4 because the iterator increments its closed over current value until the end bound is reached, then returns a done result without a value. Spreading the range into an array repeats the protocol from a fresh iterator, joining the values as 2,3,4. Manual next calls would show the same value and done pairs one step at a time, including the terminating result. Exam questions supply protocol objects and ask for loop output, spread contents, or the effect of breaking early, and tracing next results step by step settles each case from the protocol definition alone.

Before you ship iterator code, test the three shapes of input separately: a built in iterable such as an array or a string, a custom object with an iterator method, and an iterator that has already been exhausted. Each shape can fail in a different way, and a loop that works on the first shape may quietly do nothing on the third. Recording the count of steps in a test makes the difference visible and prevents an empty result from passing as a successful empty list.

### Diagnostic follow-up

The range prints 2, 3, and 4, then a later `for...of` loop produces no values because a previously stored iterator was exhausted. Compare the iterable object with the iterator returned by its `Symbol.iterator` method. The range can create a fresh iterator for each traversal, but an iterator's `next()` state advances and is not reset automatically. Check the final `{ done: true }` result and whether the caller retained the iterable or only the consumed iterator. Test two traversals of the range and a manual `next()` sequence ending at `done: true`.

:::predict A second `for...of` over the saved iterator produces no values, while spreading the range works again. What distinction explains this?
The range is iterable and can return a fresh iterator; the saved iterator has already advanced to `done: true`. Retain the iterable for repeat traversal and test both fresh traversals and the terminal `next()` result.
:::

:::warning Common pitfalls
- **Returning one shared iterator from Symbol.iterator.** Repeated traversals would continue from exhausted state instead of restarting.
- **Signalling completion through the value alone.** Consumers depend on the done flag, since undefined can be a legitimate yielded value.
- **Assuming strings iterate by code points without checking.** String iteration follows code points through the protocol, unlike length based indexing.
- **Forgetting cleanup on early loop exit.** Iterators may define return for release when loops break before exhaustion.
- **Confusing iterable with iterator.** Iterables manufacture iterators, while iterators perform stepwise production through next.
:::

:::exam-lens Exam focus
- Trace next result objects through a manual iteration sequence to completion.
- Implement Symbol.iterator returning a fresh iterator per traversal.
- Predict for of, spread, and destructuring results for a custom iterable.
- State the effect of breaking a loop before iterator exhaustion.
:::

## Summary

- **Iterator result objects**: Drive consumers through value and done result pairs.
- **Iterable protocol**: Expose iteration by providing Symbol.iterator returning an iterator.
- **for of consumers**: Consume every iterable kind through one for of pattern.
- **Custom iterable objects**: Return a fresh iterator per Symbol.iterator call.
- **Manual next driving**: Use manual next calls to inspect stepwise protocol behaviour.
- **Spread and destructuring consumers**: Recognise spread and destructuring as protocol consumers.
