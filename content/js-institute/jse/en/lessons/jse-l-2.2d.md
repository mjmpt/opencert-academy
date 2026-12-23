---
id: jse-l-2.2d
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.2]
lang: en
title: "Objects"
summary: "Object literals, properties, dot and bracket access, adding, changing and deleting properties, methods, the in operator, Object.keys, and objects as references."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
    title: "Object (MDN)"
    checked: 2026-12-06
    expect: ["properties", "key"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/keys
    title: "Object.keys() (MDN)"
    checked: 2026-12-06
    expect: ["Object.keys"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Grammar_and_types
    title: "Grammar and types (MDN)"
    checked: 2026-12-06
    expect: ["typeof", "undefined"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Feature Ticket: Customer Profile Record and Accidental Cross-Screen Mutation
Tomas needs to store four values for each booking-site customer: name, email address, age, and newsletter subscription status. Passing four loose variables between functions has already caused one bug where two arguments arrived swapped. His lead tells him to group the data inside an object literal. Soon after, a second ticket appears: editing the plan inside the upgrade modal unexpectedly changes the main profile screen too.
:::

## Object literals and key-value properties

An **object** is an unordered collection of **properties**, where each property maps a **key** (string or symbol) to a **value** of any type, including primitives, arrays, nested objects, or functions. The most common way to create an object is an **object literal** wrapped in curly braces:

```js
const customer = {
  name: "Ada",
  email: "ada@example.com",
  age: 36,
  subscribed: true
};
console.log(customer);
console.log(typeof customer);
```

Output: `{ name: 'Ada', email: 'ada@example.com', age: 36, subscribed: true }`, then `object`.

## Dot notation versus bracket notation

JavaScript gives you two ways to read or write a property:

- **Dot notation** (`customer.name`): concise and preferred whenever the key is a known, valid identifier.
- **Bracket notation** (`customer["home city"]` or `customer[field]`): required whenever the key contains spaces, hyphens, starts with a digit, or lives inside a variable.

```js
const customer = { name: "Ada", "home city": "London" };
const field = "name";
console.log(customer.name);
console.log(customer[field]);
console.log(customer["home city"]);
console.log(customer.phone);
```

Output: `Ada`, `Ada`, `London`, and `undefined`. Reading a missing property returns `undefined` rather than raising an error.

## Adding, updating, deleting, and inspecting properties

Objects are mutable even when declared with `const`, because `const` locks only the variable binding, not the object's internal properties. Assign to an existing key to update it, assign to a new key to add it, and use the `delete` operator to remove it:

```js
const customer = { name: "Ada", age: 36 };
customer.age = 37;
customer.country = "UK";
delete customer.name;
console.log(customer);
```

Output: `{ age: 37, country: 'UK' }`.

To check whether a key exists without confusing "missing" with "present but set to `undefined`," use the `in` operator. To enumerate own enumerable keys or values as arrays, use `Object.keys()` and `Object.values()`:

```js
const customer = { name: "Ada", phone: undefined };
console.log("name" in customer);
console.log("phone" in customer);
console.log("email" in customer);
console.log(Object.keys(customer));
console.log(Object.values(customer));
```

Output: `true`, `true`, `false`, `[ 'name', 'phone' ]`, and `[ 'Ada', undefined ]`.

| Task | Syntax | Behavior |
|---|---|---|
| Read known key | `obj.key` | Value or `undefined` |
| Read dynamic or spaced key | `obj[keyVar]` / `obj["a b"]` | Evaluates expression inside brackets |
| Add or update property | `obj.key = value` | Mutates object in place |
| Delete property | `delete obj.key` | Removes key from object |
| Test key presence | `"key" in obj` | `true` even if value is `undefined` |
| List own keys | `Object.keys(obj)` | Returns array of string keys |

## Methods, `this`, and nested structures

A property whose value is a function is called a **method**. When invoked through dot notation (`customer.greet()`), `this` inside a regular method refers to the object before the dot:

```js
const customer = {
  name: "Ada",
  greet() {
    return "Hello, " + this.name;
  }
};
console.log(customer.greet());
```

Output: `Hello, Ada`.

Objects frequently nest other objects and arrays. Chain dot and bracket lookups to drill down:

```js
const order = {
  id: 7,
  customer: { name: "Ada" },
  items: ["pen", "book"]
};
console.log(order.customer.name);
console.log(order.items[1]);
console.log(order.items.length);
```

Output: `Ada`, `book`, and `2`. Attempting to read `order.payment.method` when `order.payment` is `undefined` throws a `TypeError`. Use optional chaining (`order.payment?.method`) to short-circuit and return `undefined` safely.

## Objects are passed and compared by reference

Like arrays, objects live on the heap and are assigned **by reference**. Assigning `const b = a` creates a second alias pointing to the exact same object. Comparing two separate object literals with `===` evaluates to `false` even when their keys and values match:

```js
const a = { n: 1 };
const b = a;
b.n = 2;
console.log(a.n);
console.log(a === { n: 2 });
```

Output: `2` and `false`. To create a **shallow copy** when a modal or helper needs to edit fields independently, use object spread: `const copy = { ...original };`. Note that shallow copy duplicates only top-level properties; nested objects inside remain shared by reference unless cloned as well.

:::predict Predict the output: `const user = { name: "Ada" }; const key = "name"; console.log(user.key, user[key]);`
It prints `undefined Ada`. Dot notation `user.key` searches for a property literally named `"key"`, which does not exist. Bracket notation `user[key]` evaluates the variable `key` to `"name"` and returns `"Ada"`.
:::

## Walkthrough: Resolving both customer profile tickets

First, Tomas builds the customer record with a formatting method and updates its properties:

```js
const customer = {
  name: "Ada",
  email: "ada@example.com",
  age: 36,
  subscribed: true,
  label() {
    return `${this.name} <${this.email}>`;
  }
};

customer.subscribed = false;
customer.plan = "basic";
console.log(customer.label());
console.log(customer.plan);
console.log(customer.phone);
console.log(Object.keys(customer).length);
```

Output: `Ada <ada@example.com>`, `basic`, `undefined`, and `6`. The six own keys are `name`, `email`, `age`, `subscribed`, `label`, and `plan`.

Next, he builds a diagnostic summary string for support tickets using `Object.keys()` and bracket lookup:

```js
const customer = { name: "Ada", age: 36, plan: "basic" };
const parts = [];
for (const key of Object.keys(customer)) {
  parts.push(`${key}=${customer[key]}`);
}
console.log(parts.join(", "));
```

Output: `name=Ada, age=36, plan=basic`.

Finally, he resolves the cross-screen mutation bug by passing a shallow copy into the upgrade modal instead of the live customer object:

```js
const original = { name: "Ada", plan: "basic" };
const copy = { ...original };
copy.plan = "premium";
console.log(original.plan);
console.log(copy.plan);
```

Output: `basic` and `premium`. Canceling the modal now leaves `original` intact until the user confirms the save.

### Code review check: key casing and missing nested branches

Two additional object bugs appear routinely in entry-level reviews. First, object keys are case sensitive: `customer.Name` returns `undefined` when the stored key is `name`. Second, spread copying (`{ ...order }`) copies top-level fields only. If `order.address.city` is edited on the copy, `original.address.city` also changes because both objects point to the same nested `address` object. Knowing when a shallow copy is enough prevents subtle state leaks across UI screens.

Third, watch the difference between testing a property with `obj.key !== undefined` and testing with `"key" in obj`. If a customer record stores `{ phone: undefined }`, the property exists on the object even though its value is `undefined`. Checking `"phone" in customer` returns `true`, and `Object.keys(customer)` includes `"phone"`. By contrast, `customer.phone === undefined` returns `true` for both a missing property and an existing property explicitly set to `undefined`. Picking the right test matters whenever code merges partial update payloads or validates required fields from an external API.

Finally, remember that `delete` removes the key completely from the object, so `Object.keys()` shrinks by one and `"key" in obj` flips to `false`. Assigning `obj.key = undefined` leaves the key in place.

:::warning Common object pitfalls
- **Using dot notation with a variable key.** `obj.key` looks up the literal key `"key"`. Always use `obj[key]`.
- **Dereferencing missing nested objects.** `order.payment.method` throws a `TypeError` when `payment` is missing. Guard with `if` or optional chaining `?.`.
- **Assuming `const` makes an object immutable.** Properties can still be added, modified, or deleted.
- **Comparing objects with `===`.** Two distinct objects with identical properties are never strictly equal.
- **Assigning `const copy = original`.** That creates a reference alias, not a clone. Use `{ ...original }` for a shallow copy.
:::

:::exam-lens What JSE-2.2 (objects) tests
Expect questions on dot versus bracket notation (especially dynamic variable keys and keys with spaces), adding/modifying/deleting properties on a `const` object, distinguishing `"key" in obj` from `obj.key !== undefined`, `Object.keys()` output, `this` inside object methods, and object aliasing versus shallow copies.
:::

## Quick recap

- Object literals store `key: value` pairs inside curly braces `{ ... }`.
- Use dot notation (`obj.prop`) for known identifier keys and bracket notation (`obj[varName]`) for dynamic or special keys.
- Reading a missing property yields `undefined`; reading a property of `undefined` throws a `TypeError`.
- `"key" in obj` tests existence even when the value is `undefined`; `Object.keys(obj)` returns an array of own keys.
- Objects are shared by reference; use `{ ...obj }` to create a shallow copy.
