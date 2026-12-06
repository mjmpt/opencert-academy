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

## Scenario

A discount rule for the booking site reads: "Members get a discount, or anyone who books more than four seats, but never when the promotion is closed." Tomas writes the condition in one line and tests it. Customers who should get nothing receive a discount, and a customer with a default quantity of zero is shown "10 seats" because of a short default expression. Both bugs are about **logical operators** and about the **order** in which the engine runs operators. He needs to learn both, and to know when to add parentheses.

## What you need to know

### AND, OR and NOT

The three logical operators combine boolean conditions.

| Operator | Name | Result |
|---|---|---|
| `&&` | AND | `true` only if both sides are true |
| `\|\|` | OR | `true` if at least one side is true |
| `!` | NOT | The opposite of the value |

```js
const isMember = true;
const seats = 2;
console.log(isMember && seats > 4);
console.log(isMember || seats > 4);
console.log(!isMember);
console.log(!(seats > 4));
```

The output is `false`, `true`, `false` and `true`. A truth table for two inputs: AND is `true` only for true and true. OR is `false` only for false and false.

### They return values, not only booleans

The operators `&&` and `||` do not always return `true` or `false`. They return **one of the two operand values**. The rule: `&&` returns the first operand if it is falsy, and otherwise the second. `||` returns the first operand if it is truthy, and otherwise the second.

```js
console.log("a" && "b");
console.log("" && "b");
console.log("a" || "b");
console.log("" || "b");
console.log(0 || null);
console.log(!"text");
console.log(!!"text");
```

The output is `b`, an empty line, `a`, `b`, `null`, `false` and `true`. The `!` operator always returns a boolean. The double not `!!` converts any value to its boolean form.

### Short-circuit evaluation

Both `&&` and `||` stop as soon as the answer is known, and they **do not evaluate the right side** after that. This is called **short-circuit evaluation**. With `&&`, a falsy left side ends the evaluation. With `||`, a truthy left side ends it.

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

The output is `false`, `true`, `0`, `true` and `1`. The function was called only in the last expression. Short-circuiting is used to guard against errors: `user && user.name` reads the name only when `user` exists.

### Defaults with || and ??

A common use of `||` is a default value: `const qty = input || 1`. It has a flaw: it replaces every **falsy** value, including `0` and the empty string, which may be valid. The **nullish coalescing** operator `??` replaces only `null` and `undefined`.

```js
const input = 0;
console.log(input || 10);
console.log(input ?? 10);
console.log(null ?? "default");
console.log(undefined ?? "default");
console.log("" ?? "default");
```

The output is `10`, `0`, `default`, `default` and an empty line. This is the second bug in the scenario: a quantity of zero was replaced by a default with `||`. With `??` the zero is kept.

### Operator precedence

**Precedence** decides which operator runs first when an expression has several. Operators with higher precedence run before those with lower precedence. **Associativity** decides the order for operators of the same level: most go from left to right, but a few, such as `**` and `=`, go from right to left. Parentheses `( )` override both.

From highest to lowest, the groups you need are:

| Level | Operators |
|---|---|
| 1 | Grouping `( )` |
| 2 | Member access `.`, call `f()` |
| 3 | Unary: `!`, `-x`, `+x`, `typeof`, `++x` |
| 4 | `**` (right to left) |
| 5 | `*` `/` `%` |
| 6 | `+` `-` |
| 7 | `<` `<=` `>` `>=` |
| 8 | `==` `!=` `===` `!==` |
| 9 | `&&` |
| 10 | `\|\|` and `??` |
| 11 | `?:` ternary |
| 12 | Assignment `=` `+=` and so on (right to left) |

```js
console.log(2 + 3 * 4);
console.log((2 + 3) * 4);
console.log(2 ** 3 ** 2);
console.log(10 - 4 - 3);
console.log(true || false && false);
console.log((true || false) && false);
console.log(1 + 2 > 2 && "yes");
```

The output is `14`, `20`, `512`, `3`, `true`, `false` and `yes`. Multiplication binds tighter than addition. The exponent goes from the right. Subtraction goes from the left, so `10-4-3` is `(10-4)-3`. AND binds tighter than OR, so `true || false && false` is `true || (false && false)`.

JavaScript also forbids mixing `??` with `&&` or `||` without parentheses. Writing `a ?? b || c` is a `SyntaxError`.

## How it works in practice

Tomas writes the discount rule and then checks each case.

```js
function hasDiscount(isMember, seats, promoOpen) {
  return promoOpen && (isMember || seats > 4);
}
console.log(hasDiscount(true, 2, true));
console.log(hasDiscount(false, 5, true));
console.log(hasDiscount(false, 2, true));
console.log(hasDiscount(true, 6, false));
```

The output is `true`, `true`, `false` and `false`. The parentheses are needed. Without them, `promoOpen && isMember || seats > 4` means `(promoOpen && isMember) || seats > 4`, and a group of five seats would get the discount even when the promotion is closed. That was bug number one.

For the second bug, he rewrites the default for the seat count.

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

The output is `0 seat(s)`, `1 seat(s)`, `1 seat(s)` and `3 seat(s)`. Whether zero is a valid number of seats is a product question, and the code now shows that it was decided on purpose. If zero should not be allowed, a separate check reports it.

Last, he guards a property read with `&&` and with the optional chain.

```js
const booking = { guest: { name: "Ada" } };
const missing = {};
console.log(booking.guest && booking.guest.name);
console.log(missing.guest && missing.guest.name);
console.log(missing.guest?.name);
```

The output is `Ada`, `undefined` and `undefined`. Without the guard, `missing.guest.name` would raise a `TypeError`.

## Common pitfalls

- **Forgetting that AND binds tighter than OR.** `a || b && c` means `a || (b && c)`. Add parentheses.
- **Using `||` for defaults when zero or an empty string is valid.** Use `??`.
- **Expecting a boolean from `&&` or `||`.** They return one of the operands.
- **Relying on a function call in the right operand.** It may never run, because of short-circuiting.
- **Mixing `??` with `&&` or `||` without parentheses.** That is a syntax error.
- **Reading `!a == b` as `!(a == b)`.** The `!` binds first. Add parentheses.

## Exam focus

- Evaluate expressions with `&&`, `||` and `!`, including the returned value, not just truthiness.
- Explain short-circuit evaluation and what it skips.
- Choose between `||` and `??` for defaults.
- Apply precedence and associativity to compute a result, and know where to add parentheses.
- Know the order: unary, exponent, multiplicative, additive, relational, equality, AND, OR, assignment.

## Summary

- `&&` is AND, `||` is OR and `!` is NOT. `&&` and `||` return one of their operands.
- Evaluation stops as soon as the result is known (short-circuit).
- `??` replaces only `null` and `undefined`, so it keeps `0` and `""`.
- Precedence runs higher operators first. `&&` goes before `||`, and `*` before `+`.
- `**` and assignment group from the right, most others from the left.
- Use parentheses to make the intended order clear.
