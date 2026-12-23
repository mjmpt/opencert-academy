---
id: jse-l-3.1c
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-3.1]
lang: en
title: "Logical operators and operator precedence"
summary: "The logical operators AND, OR, NOT and nullish coalescing, short-circuit evaluation and the values they return, and the order in which operators run, with grouping parentheses."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Logical_AND
    title: "Logical AND (&&) (MDN)"
    checked: 2026-12-06
    expect: ["&&"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Logical_OR
    title: "Logical OR (MDN)"
    checked: 2026-12-06
    expect: ["short-circuit"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Nullish_coalescing
    title: "Nullish coalescing operator (??) (MDN)"
    checked: 2026-12-06
    expect: ["??"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Operator_precedence
    title: "Operator precedence (MDN)"
    checked: 2026-12-06
    expect: ["precedence", "associativity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bug Ticket: Closed Promo Still Grants Discounts and Zero Seats Become 1
A booking discount rule specifies: "Apply the discount only when the promotion is open, and either the user is a member or the booking exceeds four seats." After deployment, non-members booking five seats still get a discount when the promo is closed. A second bug turns a requested seat count of `0` into `1` because of an `||` fallback. Both defects come from **logical operator behavior** and **operator precedence**.
:::

## Logical AND (`&&`), OR (`||`), and NOT (`!`)

| Operator | Name | Behavior |
|---|---|---|
| `&&` | Logical AND | Returns first falsy operand, else second operand |
| `||` | Logical OR | Returns first truthy operand, else second operand |
| `!` | Logical NOT | Always returns a boolean opposite to operand truthiness |

Unlike some languages, JavaScript's `&&` and `||` return **one of their operand values**, not necessarily a boolean:

```js
console.log("a" && "b");
console.log("" && "b");
console.log("a" || "b");
console.log("" || "b");
console.log(0 || null);
console.log(!"text");
console.log(!!"text");
```

Output: `b`, empty string, `a`, `b`, `null`, `false`, and `true`. Use `!!value` when you explicitly want a boolean result.

## Short-circuit evaluation

Both `&&` and `||` stop evaluating as soon as the outcome is decided, skipping the right-hand side entirely:

```js
let calls = 0;
function check() {
  calls++;
  return true;
}
console.log(false && check());
console.log(true || check());
console.log(calls);
console.log(true && check());
console.log(calls);
```

Output: `false`, `true`, `0`, `true`, and `1`. `check()` ran only on the final expression. Developers rely on short-circuiting to guard property reads safely (`user && user.name`).

## Defaults with `||` versus nullish coalescing (`??`)

Using `||` to apply defaults replaces **every falsy value**, including valid `0`, `""`, and `false`. The **nullish coalescing operator (`??`)** replaces **only `null` and `undefined`**:

```js
const input = 0;
console.log(input || 10);
console.log(input ?? 10);
console.log(null ?? "default");
console.log(undefined ?? "default");
console.log("" ?? "default");
```

Output: `10`, `0`, `default`, `default`, and empty string. Use `??` whenever `0` or `""` is a meaningful input. Remember that mixing `??` directly with `&&` or `||` without parentheses is a **`SyntaxError`**.

## Operator precedence and associativity

**Precedence** controls which operator runs first; **associativity** breaks ties among equal-precedence operators (most run left to right, while `**` and assignments run right to left). Parentheses `( )` override both.

| Priority | Operators |
|---|---|
| 1 (highest) | Grouping `( )` |
| 2 | Member access `.`, function call `f()` |
| 3 | Unary: `!`, `-x`, `+x`, `typeof`, `++x` |
| 4 | `**` (right to left) |
| 5 | `*` `/` `%` |
| 6 | `+` `-` |
| 7 | `<` `<=` `>` `>=` |
| 8 | `==` `!=` `===` `!==` |
| 9 | `&&` |
| 10 | `\|\|` and `??` |
| 11 | Conditional `?:` |
| 12 (lowest) | Assignment `=`, `+=`, and so on (right to left) |

```js
console.log(2 + 3 * 4);
console.log((2 + 3) * 4);
console.log(2 ** 3 ** 2);
console.log(10 - 4 - 3);
console.log(true || false && false);
console.log((true || false) && false);
console.log(1 + 2 > 2 && "yes");
```

Output: `14`, `20`, `512`, `3`, `true`, `false`, and `yes`. Because `&&` binds tighter than `||`, `promoOpen && isMember || seats > 4` parsed as `(promoOpen && isMember) || seats > 4`, granting discounts whenever `seats > 4` even if `promoOpen` was `false`.

:::predict Predict the output: `console.log(null ?? "fallback", 0 || 5, 0 ?? 5, false || "next");`
It prints `fallback 5 0 next`. `??` treats only `null`/`undefined` as missing (keeping `0`), while `||` treats every falsy value (`0` and `false`) as missing.
:::

## Browser code workbench: fix precedence and nullish defaults

Fix both defects in the snippet below: group the discount condition with parentheses so `promoOpen` gates both alternatives, and switch `requested || 1` to `requested ?? 1` so `0` is preserved.

```oca-lab
{
  "id": "jse-l-3-1c-logic-precedence",
  "type": "code",
  "lang": "javascript",
  "file": "discount.js",
  "title": "Fix logical precedence grouping and nullish default",
  "prompt": "Add parentheses around (isMember || seats > 4) in hasDiscount(), and replace requested || 1 with requested ?? 1 in seatsLabel().",
  "trademark": "Browser-based JavaScript pattern validator. JavaScript is a registered trademark of Oracle Corporation. OpenCert Academy is not affiliated with Oracle.",
  "starter": "function hasDiscount(isMember, seats, promoOpen) {\n  return promoOpen && isMember || seats > 4;\n}\nfunction seatsLabel(requested) {\n  const seats = requested || 1;\n  return seats + \" seat(s)\";\n}",
  "hint": "Change line 2 to: return promoOpen && (isMember || seats > 4); and line 5 to: const seats = requested ?? 1;",
  "diagnostics": [
    {
      "match": "promoOpen\\s*&&\\s*isMember\\s*\\|\\|",
      "why": "&& binds tighter than ||, so seats > 4 bypasses promoOpen. Wrap (isMember || seats > 4) in parentheses."
    },
    {
      "match": "requested\\s*\\|\\|\\s*1",
      "why": "Using || overwrites valid 0 with 1. Use nullish coalescing requested ?? 1 instead."
    }
  ],
  "tests": [
    {
      "name": "Group OR inside parentheses",
      "mustMatch": "^[ \\t]*return\\s+promoOpen\\s*&&\\s*\\(\\s*isMember\\s*\\|\\|\\s*seats\\s*>\\s*4\\s*\\)[ \\t]*;?[ \\t]*(?://[^\\n]*)?$",
      "okMsg": "promoOpen now correctly gates both member and group discounts.",
      "failMsg": "Wrap (isMember || seats > 4) in parentheses after promoOpen &&."
    },
    {
      "name": "Preserve 0 with nullish coalescing ??",
      "mustMatch": "^[ \\t]*(?:const|let)\\s+seats\\s*=\\s*requested\\s*\\?\\?\\s*1[ \\t]*;?[ \\t]*(?://[^\\n]*)?$",
      "okMsg": "0 seats is preserved while null/undefined fall back to 1.",
      "failMsg": "Replace requested || 1 with requested ?? 1."
    }
  ]
}
```

## Walkthrough: Fixed discount rule and guarded property reads

Tomas verifies all four combinations of the discount rule plus the `seatsLabel` helper:

```js
function hasDiscount(isMember, seats, promoOpen) {
  return promoOpen && (isMember || seats > 4);
}
console.log(hasDiscount(true, 2, true));
console.log(hasDiscount(false, 5, true));
console.log(hasDiscount(false, 2, true));
console.log(hasDiscount(true, 6, false));
```

Output: `true`, `true`, `false`, and `false`.

```js
function seatsLabel(requested) {
  const seats = requested ?? 1;
  return seats + " seat(s)";
}
console.log(seatsLabel(0));
console.log(seatsLabel(undefined));
console.log(seatsLabel(null));
console.log(seatsLabel(3));
```

Output: `0 seat(s)`, `1 seat(s)`, `1 seat(s)`, and `3 seat(s)`.

Finally, he compares `&&` short-circuit guarding against optional chaining (`?.`):

```js
const booking = { guest: { name: "Ada" } };
const missing = {};
console.log(booking.guest && booking.guest.name);
console.log(missing.guest && missing.guest.name);
console.log(missing.guest?.name);
```

Output: `Ada`, `undefined`, and `undefined`. Both avoid throwing a `TypeError` when `guest` is missing.

### Tracing short-circuit expressions step by step

On exam questions that combine `&&`, `||`, `??`, and `!`, evaluate systematically instead of guessing:

1. **Parentheses first.** Resolve every parenthesized sub-expression from innermost to outermost.
2. **Unary operators next.** Evaluate `!`, `typeof`, unary `+`, and unary `-` before binary operators.
3. **Arithmetic before comparisons.** Evaluate `**`, then `*`/`/`/`%`, then `+`/`-`.
4. **Relational before equality.** Evaluate `<`, `<=`, `>`, `>=` before `===`, `!==`, `==`, `!=`.
5. **Logical `&&` before `||` and `??`.** Remember `&&` returns the first falsy operand (or the second operand if both are truthy), while `||` returns the first truthy operand (or the second if both are falsy).
6. **Track side effects.** Whenever `&&` encounters a falsy left operand or `||` encounters a truthy left operand, stop immediately and do not evaluate the right operand.

### Reading real-world logical guards safely

Notice the subtle distinction between `user && user.name` and `user?.name`. When `user` is `null` or `undefined`, both expressions safely avoid throwing a `TypeError`. However, if `user` is `""` (empty string) or `0`, `user && user.name` returns `""` or `0` directly due to short-circuiting, whereas `user?.name` checks only for `null` and `undefined` (nullish values) and returns `undefined`. Similarly, `requested ?? 1` protects `0`, `false`, and `""` from being replaced by a default, whereas `requested || 1` replaces every falsy value.

Whenever a condition combines more than two operators or mixes `&&` and `||`, wrap logical groups in explicit parentheses. Clarity for the next reviewer always beats saving two characters.

When maintaining legacy code, also watch for **De Morgan's laws** when simplifying negated expressions: `!(a && b)` is equivalent to `!a || !b`, and `!(a || b)` is equivalent to `!a && !b`. Forgetting to flip `&&` to `||` when pushing `!` inside parentheses is a frequent cause of inverted access-control checks in pull requests. Testing all four true/false combinations in a quick truth table confirms the refactor behaves identically to the original condition.


### Review ticket: test the business rule as a decision table

The promotion defect is easiest to review as a four-row table. A closed promotion must reject everyone. An open promotion accepts a member or a party larger than four, and rejects a non-member party of four or fewer. Test both sides of each condition, including the boundary at four seats; a single happy-path test would not reveal that the old expression lets a large party bypass the closed-promotion check.

```js
function hasDiscount(isMember, seats, promoOpen) {
  return promoOpen && (isMember || seats > 4);
}
for (const row of [
  [true, 2, true],
  [false, 5, true],
  [false, 4, true],
  [true, 6, false],
]) {
  console.log(row, hasDiscount(...row));
}
function seatsLabel(requested) {
  const seats = requested ?? 1;
  return seats + " seat(s)";
}
console.log(seatsLabel(0), seatsLabel(null), seatsLabel(undefined));
```

The accepted discount cases are the first two (`true`); the four-seat non-member and the closed promotion are rejected (`false`). The seat labels are `0 seat(s)`, `1 seat(s)`, and `1 seat(s)`: `??` preserves the valid zero but supplies a default for both nullish values. This makes the code widget's structural checks concrete. Its first test requires parentheses so the promotion flag gates the whole member-or-group decision. Its second requires `??` so a real zero request is not replaced. A regex match confirms the intended form was typed, while these behavior cases explain why that form matters.

Short-circuiting also affects side effects. If the right side sends an analytics event or calls a function that changes state, `promoOpen && recordDiscount()` will skip that call when the promotion is closed. Keep side effects out of conditions when possible, and test that rejected rows do not trigger them. The same discipline helps with property access: `user && user.name` is safe for a nullish `user`, but it also returns other falsy values unchanged. Optional chaining (`user?.name`) more directly communicates a missing-property check. Add parentheses when `&&` and `||` appear together, and never mix `??` with either operator without parentheses because the source is a syntax error.

:::warning Logical operator and precedence traps
- **Forgetting that `&&` binds tighter than `||`.** Always add parentheses when mixing `&&` and `||`.
- **Using `||` defaults when `0` or `""` is valid.** Prefer `??`.
- **Mixing `??` with `&&` or `||` without parentheses.** Causes a parse-time `SyntaxError`.
- **Assuming right-hand side effects always execute.** Short-circuiting skips the right operand when the result is already known.
- **Misreading `!a == b`.** Unary `!` binds before `==`; write `!(a == b)` or `a !== b`.
:::

:::exam-lens What JSE-3.1 (logical operators and precedence) tests
Expect questions returning the *actual operand value* of `&&` and `||` (not just booleans), tracking side effects skipped by short-circuiting, choosing `??` over `||` for `0` and `""`, spotting unparenthesized `??` mixed with `&&`/`||`, and applying the precedence table.
:::

## Quick recap

- `&&` returns the first falsy operand (else the second); `||` returns the first truthy operand (else the second).
- Short-circuiting skips evaluating the right side when the answer is already determined.
- `??` replaces only `null` and `undefined`, preserving `0`, `false`, and `""`.
- `&&` has higher precedence than `||`; `*`/`/` bind tighter than `+`/`-`. Use parentheses whenever intent could be misread.
