---
id: lpiweb-l-016
exam: lpi-web
exam_version: 1.0 (objectives version 1.0.0)
objective_ids:
- lpi-web-034.3
lang: en
title: Route maintenance requests with conditions and functions
summary: Evaluate change requests predictably with comparisons, loops, and parameterized functions.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Control_flow_and_error_handling
  title: Control flow and error handling (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - A switch statement allows a program to evaluate an expression
  - If break is omitted, the program continues execution inside the switch statement
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Loops_and_iteration
  title: Loops and iteration (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - A for loop repeats until a specified condition evaluates to false
  - for...of statement creates a loop
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Functions
  title: Functions (MDN Web Docs)
  checked: '2026-12-13'
  expect:
  - The return statement specifies the value returned by the function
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
A regional web agency receives maintenance requests from several departments. Each request includes an environment, a risk rating, and a list of systems that need checks before the change window. A previous script marked a test environment as production because it used a loose comparison, then continued through a switch branch after a missing `break`. The team wants a small, testable decision function that processes every request and returns a clear result.
:::

## What you need to know

### Conditions choose a path

An `if` statement evaluates a condition and runs a block when the result is truthy. An `else if` tests another condition only when earlier conditions failed. The final `else` gives a default path. Order matters. Put narrow and exceptional conditions before broad ones so that the broad rule does not capture cases that need special treatment.

Use comparison operators to produce Boolean decisions. Strict equality, `===`, compares values without converting their types. Relational operators such as `<` and `>=` compare values, but numeric strings may be converted during relational comparisons. For a predictable decision, validate and convert external text before comparing it. Use `&&` when both conditions must pass, and `||` when either condition is enough. Parentheses help make multi-part conditions readable.

A `switch` statement is useful when one expression should be compared against several fixed cases. Each `case` label is matched to the expression, and a matching branch runs. Include `break` when the branch should stop after its action. Without it, execution falls through into later cases. Use a `default` branch to handle an unrecognized value. A switch is usually clearer than a long chain of equality checks when the cases are discrete labels, such as `low`, `medium`, and `high`.

### Loops process a sequence

A loop repeats a block while processing a collection or while a condition remains true. A `for` loop is useful when the iteration count or index matters. Its initializer runs first, the condition is checked before each iteration, and the afterthought runs after each completed body. An incorrect condition or a counter that never changes can create an infinite loop.

A `while` loop is suitable when the end condition depends on a changing value and the number of iterations is not known in advance. A `do...while` loop checks its condition after the body, so it always runs the body at least once. These differences are useful when reading code and predicting whether a validation prompt or retry happens zero times or at least once.

Use `for...of` to visit values in an iterable such as an array. This form avoids manual index handling when an index is unnecessary. Use a regular `for` loop when you need the index to produce a row number or to update a particular position. `for...in` iterates property names and suits object keys, not ordinary array values. `break` exits a loop, and `continue` skips the remainder of the current iteration and proceeds to the next one.

### Functions accept inputs and return results

A function packages an operation so it can be called from multiple places. Parameters name the inputs that a caller supplies as arguments. A function may return a value to its caller with `return`. Returning is different from logging: the caller can use a returned Boolean, object, or number in another condition, while console output is only a side effect for a person inspecting the console.

A function without an explicit return value returns `undefined`. Once JavaScript executes a `return`, it leaves that function. Place a return after the decision has been made, and ensure every intended branch returns a useful value. Small functions with clear inputs and outputs are easier to test. Avoid a function that silently reads unrelated global variables, changes a large amount of state, and reports its result only through logging.

Function declarations and function expressions both define callable functions. An arrow function is a concise expression often used as a callback. For foundational control flow, focus on the inputs, the body, and the returned value. A function can call another function, including itself, though recursive algorithms need a terminating condition. For routine inventory checks, a loop is usually easier to inspect than recursion.

## How it works in practice

The change desk receives validated request objects. The script classifies each one, checks its system list, and returns a result object for the caller. This example keeps classification separate from iteration:

```js
function riskBand(score) {
  if (!Number.isFinite(score) || score < 0 || score > 10) {
    return "invalid";
  }
  if (score >= 7) {
    return "high";
  }
  if (score >= 4) {
    return "medium";
  }
  return "low";
}

function summarizeRequest(request) {
  let systemsChecked = 0;
  for (const system of request.systems) {
    if (system.enabled === true) {
      systemsChecked += 1;
    }
  }

  let action;
  switch (request.environment) {
    case "production":
      action = "require approval";
      break;
    case "staging":
      action = "check the deployment window";
      break;
    default:
      action = "confirm the environment";
  }

  return {
    risk: riskBand(request.score),
    systemsChecked,
    action,
  };
}

const result = summarizeRequest({
  environment: "staging",
  score: 5,
  systems: [{ enabled: true }, { enabled: false }],
});
console.log(result);
```

The first function rejects values outside the documented local policy range used by this example. The exact score range is an application decision, not a JavaScript rule. It then checks the highest threshold first. A score of eight returns `high`; it does not continue to the medium condition. A score below four returns `low` only after passing validation.

The request summary initializes a counter and processes every system value with `for...of`. It increments only when `enabled` is exactly Boolean true. If a data source provides the string `"true"`, that record is not silently accepted as enabled. The system should validate and normalize external data before calling this function if strings are a documented input form.

The `switch` block maps known environment labels to actions. Each case ends with `break`, so the staging request does not also acquire the default action. The default keeps unknown labels from being treated as production or staging. The function returns an object rather than printing individual values. Another part of the application can render that object, write it to a test assertion, or pass it to another function.

One test can call `summarizeRequest` with an empty array and confirm that the count is zero. Another can pass one enabled system and one disabled system and check that the count is one. Test the classification boundaries with a value just below, at, and just above each threshold. This catches errors caused by using `>` where the requirement calls for `>=`.

### Choosing a control structure

| Requirement | Useful construct | Review point |
|---|---|---|
| Two-way decision | `if` and `else` | Check that conditions cover the intended cases |
| Several fixed labels | `switch` | End branches with `break` unless fall-through is deliberate |
| Process each value | `for...of` | The loop variable is the current value |
| Use each numeric position | `for` | Confirm initialization, condition, and increment |
| Reuse a decision | Function with parameters | Return a value the caller can inspect |
| Repeat until a state changes | `while` | Ensure each path can eventually make the condition false |

### Worked diagnostic: a missing break replaces the intended staging action

The request summary receives `environment: "staging"` and `score: 5`. `riskBand(5)` correctly returns `medium`, and the system loop counts only records whose `enabled` value is Boolean `true`. However, the action is `confirm the environment` instead of `check the deployment window`. Inspect the `switch`: if the staging branch sets its action and then falls through to `default`, the later assignment overwrites the correct text. Add a `break` after the staging action and verify the production and unknown-environment branches separately. Also validate a score before comparing it; a numeric string should not be silently treated as a trusted numeric score when the function contract expects a Number.

:::predict The summarized request has `environment: "staging"`, `score: 5`, and one enabled system. The risk is `medium`, the count is 1, but the action says `confirm the environment`. Which control-flow evidence explains the mismatch?
The staging `case` likely falls through into `default`, so the default action overwrites `check the deployment window`. Add a `break` after the staging assignment, then test staging, production, and an unknown environment. The risk and system count are separate computations and already match their inputs.
:::

```oca-lab
{
  "id": "lpiweb-l-016-trace-switch-fallthrough",
  "type": "branch",
  "title": "Trace switch fall-through in a request summary",
  "prompt": "Follow the matched branch and the next assignment, then verify all environment outcomes.",
  "trademark": "Illustrative JavaScript exercise based on the ECMAScript language.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A request has `environment = 'staging'`, `score = 5`, and one enabled system. Its risk is medium, but its action is `confirm the environment`. In the switch, staging sets `check the deployment window` and falls through to default. What caused the final action?",
      "choices": [
        {"label": "The score of 5 makes the environment action invalid.", "verdict": "avoid", "outcome": "Risk scoring is computed separately and does not choose the switch action.", "explain": "The observed medium risk matches the supplied score."},
        {"label": "The default branch runs after the staging case and overwrites the action because `break` is missing.", "verdict": "best", "outcome": "The last assignment is the default text, matching the observed output.", "explain": "Switch fall-through occurs when a matching case does not stop execution.", "next": "second"},
        {"label": "The system loop runs zero times and resets the action.", "verdict": "avoid", "outcome": "The loop changes only `systemsChecked`; it does not assign `action`.", "explain": "Trace state changes by variable and control-flow block."}
      ]
    },
    "second": {
      "prompt": "A `break` is added after the staging action. Which checks verify the branch and its fallback without weakening the assertion?",
      "choices": [
        {"label": "Check staging, production, and an unknown environment against their exact returned action strings.", "verdict": "best", "outcome": "Each case verifies a different branch and the staging result cannot be overwritten by default.", "explain": "Exact output checks catch accidental fall-through and missing fallback behavior."},
        {"label": "Check only that every result is a nonempty string.", "verdict": "avoid", "outcome": "The wrong default text would satisfy that broad condition.", "explain": "Assert the specific action required for each input."},
        {"label": "Delete the default case and ignore unknown environments.", "verdict": "avoid", "outcome": "The summary can return an undefined action for an unrecognized environment.", "explain": "Keep an intentional default and test it explicitly."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using `=` inside a condition by mistake.** Assignment changes a binding. Use a comparison operator when the code must decide whether values match.
- **Comparing unvalidated form strings with numbers.** Convert at the boundary, reject invalid values, and then compare.
- **Omitting `break` from a switch branch.** Later cases may run. Add a break unless fall-through is an intentional design.
- **Writing a loop condition that never becomes false.** Check that each iteration updates the value used by the condition.
- **Using `for...in` to process array values.** It supplies property names. Use `for...of` when the elements themselves are needed.
- **Logging instead of returning.** A caller cannot use console output as a function result. Return the value needed by the next step.
:::

:::exam-lens Exam focus
- Trace the order of conditions and determine which branch executes.
- Explain the different stopping behavior of `for`, `while`, and `do...while` loops.
- Distinguish array value iteration from property-name iteration.
- Identify when a switch case falls through and how `break` changes execution.
- Read a function call by matching arguments to parameters and following its return path.
:::

## Summary

- Conditions choose paths based on Boolean expressions and comparisons.
- Validate external values before using them in numeric comparisons.
- Loops differ in when they test conditions and what their loop variable represents.
- A function parameter receives input, while `return` provides a result to the caller.
- Small, testable functions and explicit branches make maintenance decisions easier to audit.
