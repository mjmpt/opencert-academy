---
id: jse-l-4.1b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-4.1]
lang: en
title: "Choosing among many cases with switch"
summary: "How the switch statement compares one value with several case labels using strict equality, how break, default and fall-through work, and when switch is clearer than an if chain."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/switch
    title: "switch (MDN)"
    checked: 2026-12-06
    expect: ["switch", "break"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Control_flow_and_error_handling
    title: "Control flow and error handling (MDN)"
    checked: 2026-12-06
    expect: ["switch", "break"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/break
    title: "break (MDN)"
    checked: 2026-12-06
    expect: ["break"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Ticket: Booking Support Requests Also Reach Technical Team
The booking site has a support form with a topic list: "billing", "booking", "technical" and "other". Each topic goes to a different team mailbox. Tomas writes the routing as a long chain of `else if` statements that compare the same variable again and again. The reviewer suggests a `switch`. When he rewrites it, the "booking" tickets also land in the "technical" mailbox. He has forgotten the `break` statements. This lesson explains how `switch` works, so that he can use it with confidence.
:::

## Matching exact values with `switch`

### The switch statement

A **switch statement** evaluates an expression once, then compares the result with the value of each `case` label, from top to bottom. When it finds a match, it runs the code that follows that label. If no `case` matches, it runs the `default` label, when there is one.

```js
const topic = "booking";
switch (topic) {
  case "billing":
    console.log("billing team");
    break;
  case "booking":
    console.log("booking team");
    break;
  case "technical":
    console.log("technical team");
    break;
  default:
    console.log("general inbox");
}
```

The output is `booking team`. The structure has these parts: the keyword `switch` and the expression in parentheses, a block in braces, one or more `case value:` labels, the code for each case, a `break` and an optional `default:` label.

### Strict comparison

A `switch` compares with **strict equality**, the same rule as `===`. No type conversion takes place. The number `1` does not match the text `"1"`.

```js
const choice = "1";
switch (choice) {
  case 1:
    console.log("number one");
    break;
  case "1":
    console.log("text one");
    break;
}
```

The output is `text one`. If the first label had been the only one, nothing would have run, because `"1" === 1` is `false`. This matters when the value comes from a form or a prompt, which gives text: write the case labels as text, or convert the value to a number first.

### break

The `break` statement leaves the `switch` at once. Without it, the code **falls through**: it keeps running the statements of the next case, whether or not that case matches, until it reaches a `break` or the end of the block.

```js
const level = 2;
switch (level) {
  case 1:
    console.log("one");
  case 2:
    console.log("two");
  case 3:
    console.log("three");
    break;
  default:
    console.log("other");
}
```

The output is `two` and `three`. The matching case was 2, and without a `break` the code continued into case 3. This is exactly Tomas's bug: the missing `break` after "booking" ran the code of the next label as well.

### Fall-through on purpose

Fall-through is useful when several cases share the same code. Stack the labels with no code between them.

```js
const day = "Sat";
switch (day) {
  case "Sat":
  case "Sun":
    console.log("weekend rate");
    break;
  case "Mon":
  case "Tue":
  case "Wed":
  case "Thu":
  case "Fri":
    console.log("weekday rate");
    break;
  default:
    console.log("unknown day");
}
```

The output is `weekend rate`. Add a comment when fall-through is intended, so the next reader does not take it for a mistake.

### default

The `default` label handles every value that no `case` matched. It is optional, and it is good practice to include it, to report unexpected input. It is usually written last, where it needs no `break`. If it is placed elsewhere, the engine still checks all `case` labels first, but then it needs a `break` to avoid falling through into the cases below it.

### Declaring variables inside a case

All the cases of a `switch` share **one block scope**. Two cases that declare the same name with `let` cause a `SyntaxError`. Wrap the code of a case in its own braces when it declares a variable.

```js
const kind = "a";
switch (kind) {
  case "a": {
    const message = "first";
    console.log(message);
    break;
  }
  case "b": {
    const message = "second";
    console.log(message);
    break;
  }
}
```

The output is `first`. Each pair of braces gives the case its own scope, so both `message` constants are legal.

### switch (true)

A `switch` matches values and not ranges. To use it for conditions, a known pattern is `switch (true)` with a condition in each case: the first condition whose value is exactly `true` wins. Many teams prefer an `if` chain for ranges, because it is easier to read.

```js
const age = 30;
switch (true) {
  case age < 18:
    console.log("minor");
    break;
  case age < 65:
    console.log("adult");
    break;
  default:
    console.log("senior");
}
```

The output is `adult`.

### switch or if?

| Situation | Better choice |
|---|---|
| One value compared with many exact values | `switch` |
| Ranges such as `age < 18` | `if` / `else if` |
| Different variables in each test | `if` / `else if` |
| Several values share the same action | `switch` with stacked cases |
| Two outcomes only | `if` / `else` |

:::predict Predict the output: `switch ("1") { case 1: console.log("num"); break; default: console.log("other"); }`
It prints `other`. `switch` compares using strict equality (`===`), so the string `"1"` does not match the number `1`.
:::

## Browser code workbench: fix `switch` fall-through and add `default`

Add the missing `break` statements so `"booking"` routes only to the booking mailbox, and add a `default` branch for unrecognized topics.

```oca-lab
{
  "id": "jse-l-4-1b-switch-break",
  "type": "code",
  "lang": "javascript",
  "file": "route-topic.js",
  "title": "Fix fall-through bugs and missing default in switch",
  "prompt": "Ensure each case assigns team and ends with break, and add a default branch that assigns \"help@example.com\".",
  "trademark": "Browser-based JavaScript pattern validator. JavaScript is a registered trademark of Oracle Corporation. OpenCert Academy is not affiliated with Oracle.",
  "starter": "function routeTeam(topic) {\n  let team = \"\";\n  switch (topic) {\n    case \"billing\":\n      team = \"billing@example.com\";\n    case \"booking\":\n      team = \"booking@example.com\";\n    case \"technical\":\n      team = \"tech@example.com\";\n  }\n  return team;\n}",
  "hint": "Add break; after each case assignment, and add default: team = \"help@example.com\"; at the end.",
  "tests": [
    {
      "name": "Include break after billing case",
      "mustMatch": "billing@example\\.com[\"']\\s*;\\s*break\\s*;",
      "okMsg": "billing no longer falls through into booking.",
      "failMsg": "Add break; after team = \"billing@example.com\";"
    },
    {
      "name": "Include break after booking case",
      "mustMatch": "booking@example\\.com[\"']\\s*;\\s*break\\s*;",
      "okMsg": "booking no longer falls through into technical.",
      "failMsg": "Add break; after team = \"booking@example.com\";"
    },
    {
      "name": "Include a default branch",
      "mustMatch": "default\\s*:",
      "okMsg": "Unexpected topics now fall back safely to help@example.com.",
      "failMsg": "Add a default: case at the bottom of the switch."
    }
  ]
}
```

## Walkthrough: Support mailbox routing with `return` and `break`

Tomas rewrites the routing function. Each case returns a result, so there is no fall-through to guard, because `return` also leaves the function.

```js
function routeTopic(topic) {
  switch (topic) {
    case "billing":
      return "billing@example.com";
    case "booking":
      return "booking@example.com";
    case "technical":
    case "bug":
      return "tech@example.com";
    default:
      return "help@example.com";
  }
}
console.log(routeTopic("billing"));
console.log(routeTopic("bug"));
console.log(routeTopic("other"));
console.log(routeTopic("Booking"));
```

The output is `billing@example.com`, `tech@example.com`, `help@example.com` and `help@example.com`. The last line shows that the comparison is case sensitive: `"Booking"` is not `"booking"`. He adds `topic.toLowerCase()` in the call so that both spellings arrive in the right mailbox.

Next he tests the variant with `break` that had the bug.

```js
function label(code) {
  let text = "";
  switch (code) {
    case 1:
      text += "A";
      break;
    case 2:
      text += "B";
    case 3:
      text += "C";
      break;
    default:
      text += "?";
  }
  return text;
}
console.log(label(1));
console.log(label(2));
console.log(label(3));
console.log(label(9));
```

The output is `A`, `BC`, `C` and `?`. Case 2 has no `break`, so it falls into case 3 and gives `BC`. In his support code the same situation sent mail to two teams. He adds a unit test for each topic that checks that exactly one mailbox is returned. The change is merged with the rule that every case ends in `break`, `return` or a comment that says "fall through on purpose".

### Code review check: normalizing input before `switch`

Before matching user-supplied strings in a `switch`, normalize whitespace and letter casing once at the top (`switch (topic.trim().toLowerCase())`). That way `"Billing"`, `" billing "`, and `"billing"` all hit the exact same `case "billing":` branch without duplicating stacked case labels for every capitalization variant.

:::warning Common `switch` pitfalls
- **Forgetting `break`.** The code falls through into the next case. End each case with `break` or `return`.
- **Expecting type conversion.** `switch` uses strict equality, so `"1"` does not match `1`.
- **Using a range in a case.** `case age < 18:` compares the value to `true`. Use `switch (true)` or an `if` chain.
- **Declaring the same variable in two cases.** The cases share one scope. Use braces around each case.
- **Leaving out `default`.** Unexpected input then passes silently. Add a default that reports it.
- **Ignoring letter case.** `"Booking"` and `"booking"` are different. Normalise first.
:::

:::exam-lens What JSE-4.1 (`switch`) tests
- Trace the output of a `switch` with and without `break`.
- Know that matching uses strict equality, and what happens for mixed types.
- Use stacked cases for shared actions, and `default` for unexpected values.
- Choose between `switch` and `if` chains.
- Recognise scope errors from `let` declarations in cases.
:::

## Quick recap

- `switch` evaluates an expression once and compares it with each `case` using `===`.
- `break` leaves the switch. Without it, execution falls through into the next case.
- Stacked case labels share one block of code.
- `default` runs when nothing matches, and should report unexpected values.
- All cases share one scope. Use braces if a case declares a variable.
- Use `switch` for exact values and `if` for ranges.
