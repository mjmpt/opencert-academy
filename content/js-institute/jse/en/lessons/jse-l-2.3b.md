---
id: jse-l-2.3b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.3]
lang: en
title: "Implicit conversion and truthy and falsy values"
summary: "How JavaScript converts values on its own in arithmetic, string joins, comparisons and conditions, and the rules for plus versus minus, loose equality, and truthy and falsy values."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Addition
    title: "Addition (+) (MDN)"
    checked: 2026-12-06
    expect: ["concatenat"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Equality
    title: "Equality (==) (MDN)"
    checked: 2026-12-06
    expect: ["=="]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Truthy
    title: "Truthy (MDN glossary)"
    checked: 2026-12-06
    expect: ["truthy"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Falsy
    title: "Falsy (MDN glossary)"
    checked: 2026-12-06
    expect: ["falsy", "0n"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Code Review Ticket: `1015` Invoice Total and `cartCount == '0'`
Two subtle bugs show up in the same sprint. On the checkout page, a "price + tax" display prints `1015` instead of `25`. In a pull request, a reviewer flags `if (cartCount == '0')` as fragile even though unit tests pass today. Both issues stem from **implicit conversion** (type coercion): JavaScript silently converting operands to match an operator without raising an error.
:::

## How implicit conversion works

Whenever an operator or conditional expects one type and receives another, JavaScript applies automatic conversion rules defined by ECMAScript instead of throwing a type error. Knowing these rules lets you read existing code accurately and spot hidden coercion bugs before they reach production.

```oca-walkthrough
{
  "id": "jse-l-2-3b-coercion-flow",
  "mode": "flow",
  "platform": "ECMAScript Coercion Rules",
  "title": "How JavaScript decides what type to coerce an operand to",
  "caption": "Trace the three main coercion paths: binary plus, other arithmetic operators, and boolean conditions.",
  "trademark": "Illustrative execution diagram. JavaScript is a registered trademark of Oracle Corporation. ECMAScript is a standard of Ecma International.",
  "nodes": [
    { "id": "op", "role": "Expression", "label": "Operator / Context" },
    { "id": "str", "role": "Rule A", "label": "+ with a string -> concat" },
    { "id": "num", "role": "Rule B", "label": "- * / % ** -> ToNumber" },
    { "id": "bool", "role": "Rule C", "label": "if / while / ! -> ToBoolean" }
  ],
  "edges": [
    { "from": "op", "to": "str", "label": "either side string" },
    { "from": "op", "to": "num", "label": "numeric operator" },
    { "from": "op", "to": "bool", "label": "condition context" }
  ],
  "steps": [
    {
      "label": "1. Binary + favors string concatenation",
      "note": "If either operand of + is a string, JavaScript converts the other operand to a string and concatenates left to right.",
      "activeNodes": ["op", "str"],
      "activeEdge": "op->str",
      "states": { "str": "\"10\" + 5 = \"105\"" },
      "badge": "Order matters: 10 + 5 + \"px\" is \"15px\""
    },
    {
      "label": "2. Other arithmetic operators force numeric coercion",
      "note": "Minus (-), multiply (*), divide (/), remainder (%), and exponentiation (**) always convert both operands to numbers.",
      "activeNodes": ["op", "num"],
      "activeEdge": "op->num",
      "states": { "num": "\"10\" - 5 = 5" },
      "badge": "null becomes 0; undefined becomes NaN"
    },
    {
      "label": "3. Conditionals convert via truthy/falsy rules",
      "note": "Only eight values are falsy (false, 0, -0, 0n, \"\", null, undefined, NaN). Everything else, including \"0\" and [], is truthy.",
      "activeNodes": ["op", "bool"],
      "activeEdge": "op->bool",
      "states": { "bool": "\"0\" is truthy" },
      "badge": "Check === null or === undefined when 0 is valid"
    }
  ]
}
```

## The `+` operator versus other arithmetic operators

The `+` operator performs either numeric addition or string concatenation. If **either** operand is a string, string concatenation wins and the other operand is converted to a string. Because `+` evaluates left to right, grouping changes the result dramatically:

```js
console.log("10" + 5);
console.log(10 + 5);
console.log("Total: " + 10 + 5);
console.log(10 + 5 + " units");
console.log(1 + true);
console.log("a" + null);
```

Output: `105`, `15`, `Total: 105`, `15 units`, `2`, and `anull`. In `"Total: " + 10 + 5`, the first `+` produces `"Total: 10"`, forcing the second `+` to concatenate `"5"`. In `10 + 5 + " units"`, the two numbers add to `15` first. When neither operand is a string, booleans coerce to numbers (`true` -> `1`, `false` -> `0`).

By contrast, `-`, `*`, `/`, `%`, and `**` **always** coerce both operands to numbers:

```js
console.log("10" - 5);
console.log("6" * "7");
console.log("8" / 2);
console.log("abc" * 2);
console.log(true * 5);
console.log(null + 1);
console.log(undefined + 1);
```

Output: `5`, `42`, `4`, `NaN`, `5`, `1`, and `NaN`. Remember the critical pair: `null` converts to `0` numerically, while `undefined` converts to `NaN`. A unary plus (`+"42"`) converts a single operand to a number (`42`), though `Number("42")` is usually clearer to readers.

## Loose equality (`==`) versus strict equality (`===`)

- **Loose equality (`==`)** attempts type coercion before comparing values of different types.
- **Strict equality (`===`)** compares both type and value without coercion; mismatched types always return `false`.

```js
console.log(5 == "5");
console.log(5 === "5");
console.log(0 == "");
console.log(0 == "0");
console.log("" == "0");
console.log(null == undefined);
console.log(null == 0);
console.log(NaN == NaN);
```

Output: `true`, `false`, `true`, `true`, `false`, `true`, `false`, and `false`. Notice that `==` is not even transitive: `0 == ""` and `0 == "0"` are both `true`, yet `"" == "0"` is `false`. Also memorize the special `null` rule: `null == undefined` is `true`, and `null` does not loosely equal `0`, `""`, or `false`. Use `===` and `!==` by default in production code.

## Truthy and falsy values in conditions

Inside `if`, `while`, ternary `?:`, and logical operators, JavaScript converts values to booleans. The exact eight **falsy** values are `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined`, and `NaN`. Everything else is **truthy**:

```js
const values = [0, "0", "", " ", [], {}, null, NaN, "false"];
for (const v of values) {
  console.log(v ? "truthy" : "falsy");
}
```

Output: `falsy`, `truthy`, `falsy`, `truthy`, `truthy`, `truthy`, `falsy`, `falsy`, and `truthy`. Non-empty strings like `"0"` and `"false"`, plus empty arrays `[]` and empty objects `{}`, all evaluate as truthy.

## Relational comparisons on strings versus numbers

The operators `<`, `>`, `<=`, and `>=` compare numerically unless **both** operands are strings, in which case they compare lexicographically (UTF-16 code unit order):

```js
console.log(10 > 9);
console.log("10" > "9");
console.log("10" > 9);
console.log("a" < "b");
```

Output: `true`, `false`, `true`, and `true`. `"10" > "9"` is `false` because `"1"` comes before `"9"` in character order.

| Expression | Result | Coercion rule |
|---|---|---|
| `"5" + 2` | `"52"` | `+` concatenates when either side is a string |
| `"5"-2` | `3` | `-` coerces both sides to numbers |
| `"5" * "2"` | `10` | `*` coerces both sides to numbers |
| `5 == "5"` | `true` | `==` converts types before comparing |
| `5 === "5"` | `false` | `===` rejects different types |
| `null == undefined` | `true` | Special loose-equality rule |
| `[] ? "yes" : "no"` | `"yes"` | Empty array is truthy |

:::predict Predict the output: `console.log(1 + 2 + "3", "3" + 2 + 1, "10"-"4" + 1);`
It prints `33 321 7`. Evaluation runs left to right: `1 + 2` is `3` then `"33"`; `"3" + 2` is `"32"` then `"321"`; `"10"-"4"` is numeric `6` then `+ 1` gives `7`.
:::

## Walkthrough: Fixing all three coercion bugs

First, Tomas fixes the `1015` subtotal by converting the string input explicitly before adding tax:

```js
const price = "10";
const tax = 15;
console.log(price + tax);
console.log(Number(price) + tax);
console.log(+price + tax);
```

Output: `1015`, `25`, and `25`.

Second, he replaces loose equality with strict equality on the cart counter:

```js
const cartCount = 0;
console.log(cartCount == "0");
console.log(cartCount == "");
console.log(cartCount === 0);
console.log(!cartCount);
```

Output: `true`, `true`, `true`, and `true`. The first two only pass by accident through coercion; `cartCount === 0` communicates exact intent.

Third, he fixes a search bug where `if (value)` wrongly treated a valid search for `0` as missing input:

```js
function describe(value) {
  if (value === undefined || value === null) {
    return "missing";
  }
  return "got " + value;
}
console.log(describe(0));
console.log(describe(undefined));
```

Output: `got 0` and `missing`.

### Auditing a codebase for silent coercion bugs

When Tomas performs a pull-request audit across older booking modules, he uses a short four-point checklist to spot implicit coercion risks before they trigger production tickets:

1. **Search for `==` and `!=`.** Unless a line intentionally checks `value == null` to match both `null` and `undefined`, replace loose equality with strict `===` or `!==`.
2. **Inspect every `+` expression that mixes variables.** If any variable might arrive from a form field, URL parameter, or `prompt()` dialog, convert it explicitly with `Number()` before adding. Use template literals whenever you actually want string formatting so addition and concatenation never share the same expression.
3. **Check `if (value)` conditions on numbers and strings.** If `0`, `0n`, or `""` is a valid business value (such as zero seats, free shipping, or a cleared note), replace the truthiness check with an explicit `value !== null && value !== undefined` comparison.
4. **Verify string-versus-number ordering.** Whenever code compares or sorts numeric IDs, prices, or ages using `<`, `>`, `<=`, or `>=`, confirm both operands are actual `number` values first.

This checklist eliminates an entire category of subtle runtime defects without adding any external libraries.


### Review ticket: normalize form values at the boundary

During a checkout review, the API contract says `quantity` is a non-negative integer, but a browser form supplies text. Do not let each caller guess whether `+` means arithmetic. Validate once at the boundary and return a number or a clear rejection:

```js
function parseQuantity(raw) {
  if (typeof raw !== "string" || raw.trim() === "") return null;
  const quantity = Number(raw);
  if (!Number.isInteger(quantity) || quantity < 0) return null;
  return quantity;
}
for (const raw of ["0", " 3 ", "3items", "", "-1"]) {
  const quantity = parseQuantity(raw);
  console.log(raw, quantity, quantity === null ? "reject" : "accept");
}
```

The accepted cases are `"0"` and `" 3 "`; both become numbers, so adding a fee or comparing a stock count behaves numerically. `"3items"` becomes `NaN`, the blank string would become `0` if it reached `Number()` unguarded, and `"-1"` violates the business rule. The first guard therefore protects the meaning of blank input, while the integer and range checks enforce the contract. A falsy check such as `if (!quantity)` would incorrectly reject the valid zero quantity.

A reviewer can trace this in three stages: identify the input type, identify the operator's conversion rule, then decide whether the converted value satisfies the business rule. For a display, use a template literal after calculating a numeric total: `` `Total: ${quantity * unitPrice}` ``. For arithmetic, use `Number()` at the boundary and keep internal variables numeric. For optional values, distinguish absence (`null` or `undefined`) from valid `0` and `""`. MDN's JavaScript language overview summarizes these coercion paths, but a ticket should still test the exact input cases that the feature accepts and rejects.

:::warning Implicit coercion traps
- **Left-to-right `+` chains.** `"Total: " + 10 + 5` evaluates to `"Total: 105"`. Use parentheses or convert before concatenating.
- **Assuming `if (x)` checks whether `x` is defined.** It rejects valid values `0` and `""`. Compare explicitly against `null` and `undefined`.
- **Relying on `==`.** Non-transitive quirks (`0 == ""` and `0 == "0"` yet `"" != "0"`) hide bugs. Default to `===`.
- **Comparing numeric strings with `<` or `>`.** `"10" > "9"` is `false` because both sides are strings.
:::

:::exam-lens What JSE-2.3 (implicit conversion) tests
Expect expression-tracing questions mixing strings, numbers, booleans, `null`, and `undefined` with `+`, `-`, `*`, `==`, `===`, and `<`/`>`. Memorize the exact eight falsy values and remember that `null + 1` is `1` while `undefined + 1` is `NaN`.
:::

## Quick recap

- `+` concatenates left to right when either operand is a string; `-`, `*`, `/`, `%`, and `**` always coerce to numbers.
- `true` -> `1`, `false` -> `0`, `null` -> `0`, `undefined` -> `NaN` in numeric coercion.
- `==` performs coercion; `===` does not. Prefer `===`.
- Eight falsy values exist: `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined`, and `NaN`.
- Two strings compare alphabetically by character code, not numerically.
