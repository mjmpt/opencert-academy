---
id: jsa-l-1.1
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-1.1]
lang: en
title: "Creating, reading, updating, and deleting object properties"
summary: "Create and change plain object properties, choose dot or bracket notation correctly, and remove properties with delete."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
    title: "Object (MDN)"
    checked: 2026-12-09
    expect: ["Object", "properties"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/in
    title: "in operator (MDN)"
    checked: 2026-12-09
    expect: ["in operator"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/delete
    title: "delete operator (MDN)"
    checked: 2026-12-09
    expect: ["delete operator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A storefront script builds a cart object from form fields. Two fields have fixed names such as quantity and coupon, while one field name arrives from a server configuration key such as `promo-2026` or `tax rate`. The first version uses dot notation everywhere, and it fails to parse for the dynamic names. A later version reads a missing coupon property and prints undefined as if the coupon existed with an empty value. The ticket asks for a corrected snippet that creates, reads, updates, and deletes properties deliberately, and that states when bracket notation is required.
:::

## What you need to know

### Core ideas


**Objects and properties**: An object is a collection of named properties, each holding a value, plus an internal prototype link used for lookup. Object literals create such a collection directly, and properties can be added later by assignment. Property values may be primitives, functions, arrays, or other objects without any special registration step. Name the property being created and its value whenever you describe an assignment.

**Dot notation**: Dot notation such as `cart.quantity` works when the property name is a valid identifier known in the source text. It is concise and readable for fixed fields, and it cannot express names containing spaces, hyphens, or names computed at runtime. Choosing dot notation is therefore a statement that the name is fixed and identifier shaped. Use dot notation only for fixed identifier names written in the code.

**Bracket notation**: Bracket notation such as `cart[field]` evaluates the expression inside the brackets and converts the result to a property key. This is the correct form for dynamic names, names with punctuation, and numeric keys supplied by data. Bracket notation also works for ordinary fixed names when a string literal is used, although dot notation reads better for those cases. Use brackets whenever the key is a variable or the name is not a plain identifier.

### How the pieces fit together


**Reading a missing property**: Reading a property that the object does not own yields undefined unless the prototype chain supplies a value. The value undefined therefore covers both an absent property and a property explicitly set to undefined, and those two situations are not the same for later checks. Code that must distinguish absence should test membership rather than compare against undefined alone. Treat undefined from a read as a prompt to check membership before deciding.

**Updating a property**: Assignment to an existing property replaces its value without changing the object identity. Assignment to a new property name creates that property as an own property. This single mechanism explains both updates and additions, which is why object mutation in plain scripts needs no separate declaration step. Say assignment either updates an existing value or creates a new own property.

**Deleting a property**: The delete operator removes an own property and returns true when removal succeeds or the property was absent. Delete cannot remove inherited properties, because those belong to the prototype rather than to the object itself. Assigning undefined keeps the property present, while delete makes the key disappear from later enumeration. Use delete to remove a key, and assignment of undefined only to clear a value.

| Task | Dot form | Bracket form |
|---|---|---|
| Read fixed field | cart.quantity | cart["quantity"] |
| Read dynamic field | not available | cart[fieldName] |
| Set new field | cart.coupon = code | cart[fieldName] = value |
| Remove field | delete cart.coupon | delete cart[fieldName] |

### Checking your understanding

A useful drill is to write the same cart code twice, once with dot notation only and once with bracket notation for every access, then compare which version survives a change of field names in the source data. The dot version fails at parse time for a hyphenated name, while the bracket version continues to run but becomes harder to read for fixed fields. That contrast explains the professional convention: dots signal fixed fields to a reader, and brackets signal computed access. A second drill focuses on absence. Print a property, test it with the in operator, assign undefined to it, and test again. Observing that enumeration still lists the key after assignment, but not after delete, fixes the distinction between clearing a value and removing a property in memory rather than as a guess.



## How it works in practice

The script creates a literal, adds a dynamic field with brackets, updates a fixed field with dots, reads a missing field, then deletes a field and lists the remaining keys.

```js
const cart = { quantity: 2, coupon: "SAVE10" };
const field = "promo-2026";
cart[field] = "EXTRA5";
cart.quantity = 3;
console.log(cart.quantity, cart[field], cart.discount);
delete cart.coupon;
console.log("coupon" in cart, Object.keys(cart));
```

The quantity update replaces 2 with 3 on the same object, while the bracket assignment creates the hyphenated promo-2026 property that dot notation could not express. Reading cart.discount returns undefined because no own or inherited discount property exists, which is different from a discount deliberately set to undefined. After delete cart.coupon, the in operator reports false for coupon, and Object.keys lists only quantity and the dynamic field. A reviewer can therefore separate three claims: the value changed, the key was created, and the coupon key was removed. Exam options often blur those claims by treating assignment of undefined as deletion, so naming whether the key still exists is the decisive habit.


### Worked diagnostic: a blank coupon is still a present property

A checkout report prints undefined for the coupon field. The source object shows that the coupon was deliberately initialized to undefined while the cart was being assembled. The support script treats that read as proof that no coupon key exists and then omits a required audit line. Those are different states: a missing property and an own property whose value is undefined produce the same read, but membership and enumeration distinguish them.

The synthetic trace uses a fixed quantity field and a computed promo key. It checks the coupon before and after delete, then prints the remaining own keys. The first check is true even though the value is undefined. After deletion it is false, and the key disappears from Object.keys. Keep the code’s decision explicit: use Object.hasOwn when the report asks whether the cart itself supplied a field; use a value comparison only when the question concerns the stored content. Bracket notation is needed for promo-2026 because the key contains a hyphen and is held in a variable.

For the fix, update ordinary fixed names with dot notation and data-driven names with brackets. Add a regression case for absent, false, undefined, and present values so truthiness does not collapse them into one result. If the property is inherited from a prototype, use an own-property check when user-supplied data is required. This keeps cart behavior and audit output aligned.

For a dynamic form, validate the key before assigning it so a typo does not create an unintended field. If deleting a key is part of an update, confirm that no later reader expects an own property with an undefined value. These checks belong near the data boundary, where the script still knows whether the field was supplied, cleared, or removed.

```js
const cart = { quantity: 2, coupon: undefined };
const field = "promo-2026";
cart[field] = "EXTRA5";
cart.quantity = 3;
console.log(Object.hasOwn(cart, "coupon"), cart.coupon);
delete cart.coupon;
console.log("coupon" in cart, Object.keys(cart).join(","));
```

```text
true undefined
false quantity,promo-2026
```

:::predict Evidence: reading cart.coupon returns undefined, but Object.hasOwn(cart, "coupon") is true. What does the report need to distinguish?
The key is present with an undefined value. Use membership to distinguish it from absence, and use delete only when the key itself must be removed.
:::

:::warning Common pitfalls
- **Using dot notation for dynamic keys.** A variable name after a dot is treated as a literal property name, so computed fields silently read the wrong property.
- **Treating undefined as proof of absence.** A present property can hold undefined, so membership tests answer a different question than value reads.
- **Assigning undefined to delete.** The key remains and still appears during enumeration, which can break later output.
- **Expecting delete to remove inherited properties.** Delete acts on own properties only, so prototype values can reappear through lookup.
- **Reading a misspelled fixed field.** The result is undefined rather than an error, so quiet wrong output is a common script fault.
:::

:::exam-lens Exam focus
- Predict the value read through dot notation and through bracket notation when the key comes from a variable.
- Distinguish a property set to undefined from a property removed with delete by checking membership and enumeration.
- Decide whether bracket notation is required for names containing hyphens, spaces, or runtime values.
- State what delete returns and what it cannot remove from the prototype chain.
:::

## Summary

- **Objects and properties**: Name the property being created and its value whenever you describe an assignment.
- **Dot notation**: Use dot notation only for fixed identifier names written in the code.
- **Bracket notation**: Use brackets whenever the key is a variable or the name is not a plain identifier.
- **Reading a missing property**: Treat undefined from a read as a prompt to check membership before deciding.
- **Updating a property**: Say assignment either updates an existing value or creates a new own property.
- **Deleting a property**: Use delete to remove a key, and assignment of undefined only to clear a value.
