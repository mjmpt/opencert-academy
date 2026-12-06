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

## Scenario

Tomas has to store a customer for the booking site: a name, an email address, an age, and whether the customer has a newsletter subscription. Four pieces of data that belong together. Four separate variables would work, but passing them around and keeping them in sync is painful. His lead says: "Use an object." This lesson explains how an object groups data, how to read and change it, and what to watch for.

## What you need to know

### What an object is

An **object** is a collection of **properties**. Each property has a **key** (a name) and a **value**. You create an object with an **object literal**: curly braces with `key: value` pairs separated by commas.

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

The output is `{ name: 'Ada', email: 'ada@example.com', age: 36, subscribed: true }` and then `object`. Keys are strings (or symbols), and values can be of any type, including arrays and other objects.

### Reading properties

There are two ways to read a property.

- **Dot notation**: `customer.name`. Use it when you know the key and it is a valid identifier.
- **Bracket notation**: `customer["name"]`. Use it when the key is in a variable or contains characters such as spaces or hyphens.

```js
const customer = { name: "Ada", "home city": "London" };
const field = "name";
console.log(customer.name);
console.log(customer[field]);
console.log(customer["home city"]);
console.log(customer.phone);
```

The output is `Ada`, `Ada`, `London` and `undefined`. Reading a key that does not exist gives `undefined`, not an error.

### Changing, adding and deleting

Assign to a property to change it. Assign to a new key to add it. The `delete` operator removes a property.

```js
const customer = { name: "Ada", age: 36 };
customer.age = 37;
customer.country = "UK";
delete customer.name;
console.log(customer);
```

The output is `{ age: 37, country: 'UK' }`. This works even when the object was declared with `const`, because `const` only prevents assigning a different value to `customer` itself.

### Checking and listing keys

The `in` operator tells whether a key exists. It returns `true` even if the value is `undefined`, which distinguishes "missing" from "present but empty". `Object.keys(obj)` returns an array of the object's own key names, and `Object.values(obj)` returns an array of its values.

```js
const customer = { name: "Ada", phone: undefined };
console.log("name" in customer);
console.log("phone" in customer);
console.log("email" in customer);
console.log(Object.keys(customer));
console.log(Object.values(customer));
```

The output is `true`, `true`, `false`, `[ 'name', 'phone' ]` and `[ 'Ada', undefined ]`.

### Methods

A property whose value is a function is called a **method**. It can use the keyword `this` to read other properties of the same object when it is called with dot notation.

```js
const customer = {
  name: "Ada",
  greet() {
    return "Hello, " + this.name;
  }
};
console.log(customer.greet());
```

The output is `Hello, Ada`. You have already used methods on built-in values, for example `"abc".toUpperCase()` and `cart.push("pen")`.

### Nested objects and arrays

Values may be objects or arrays. Chain the accesses to reach a deep value.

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

The output is `Ada`, `book` and `2`. If an object in the middle of the chain is `undefined`, the next access raises a `TypeError`, for example `order.payment.method` when `payment` is missing. Optional chaining, `order.payment?.method`, stops and returns `undefined` instead.

### Objects are shared by reference

Like arrays, objects are stored by reference. Assigning an object to another variable does not copy it, and comparing two objects with `===` compares identity.

```js
const a = { n: 1 };
const b = a;
b.n = 2;
console.log(a.n);
console.log(a === { n: 2 });
```

The output is `2` and `false`. To make a shallow copy, spread the properties into a new object: `const c = { ...a };`.

| Task | Syntax | Result |
|---|---|---|
| Read | `obj.key` or `obj["key"]` | The value, or `undefined` |
| Add or change | `obj.key = value` | The property is set |
| Remove | `delete obj.key` | The property is gone |
| Test a key | `"key" in obj` | `true` or `false` |
| List keys | `Object.keys(obj)` | Array of strings |

## How it works in practice

Tomas stores the customer from the ticket, adds a function that makes a short label, and adds a safe read for a missing field.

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

The output is `Ada <ada@example.com>`, `basic`, `undefined` and `6`. There are six keys: `name`, `email`, `age`, `subscribed`, `label` and `plan`.

Next he writes a loop over the keys of the object, in order to build a debug line for the support team.

```js
const customer = { name: "Ada", age: 36, plan: "basic" };
const parts = [];
for (const key of Object.keys(customer)) {
  parts.push(`${key}=${customer[key]}`);
}
console.log(parts.join(", "));
```

The output is `name=Ada, age=36, plan=basic`. He uses bracket notation, because the key is held in the variable `key`. Dot notation would look for a property literally named `key`.

Finally he fixes a bug where two screens changed the same customer by accident. Both received the same object. The fix is to give the second screen a copy.

```js
const original = { name: "Ada", plan: "basic" };
const copy = { ...original };
copy.plan = "premium";
console.log(original.plan);
console.log(copy.plan);
```

The output is `basic` and `premium`. The copy is separate, so the second screen can no longer affect the first. The spread copy is shallow: nested objects inside are still shared.

## Common pitfalls

- **Using dot notation with a variable.** `obj.key` looks for a property named `key`. Use `obj[key]` when the name is in a variable.
- **Reading a deep property of a missing object.** `a.b.c` raises a `TypeError` if `a.b` is `undefined`. Check first, or use `?.`.
- **Believing `const` freezes the object.** Properties can still change.
- **Comparing objects with `===`.** Two objects with the same content are not equal. Compare their properties.
- **Copying with `=`.** It creates a second name for the same object. Spread or copy deliberately.
- **Typing the key in the wrong case.** `Name` and `name` are different keys. The wrong one reads as `undefined`.

## Exam focus

- Write and read object literals, with dot and bracket notation.
- Add, change and delete properties, and predict the result.
- Use `in` and `Object.keys()` to inspect keys.
- Predict what happens when two names refer to the same object.
- Know that a missing property is `undefined`.

## Summary

- An object groups properties as `key: value` pairs inside curly braces.
- Read with `obj.key` or `obj["key"]`. A missing key gives `undefined`.
- Assign to add or change a property, and use `delete` to remove one.
- `in` tests whether a key exists, and `Object.keys()` lists the keys.
- A function stored in a property is a method and can use `this`.
- Objects are shared by reference. Spreading creates a shallow copy.
