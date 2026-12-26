---
id: jsa-l-2.3
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-2.3]
lang: en
title: "Relating classes to constructor and prototype mechanics"
summary: "Explain how classes desugar to constructor functions and prototypes, when class semantics differ, and how to inspect class structure at runtime."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes
    title: "Classes (MDN)"
    checked: 2026-12-09
    expect: ["class", "constructor"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/prototype
    title: "Object.prototype (MDN)"
    checked: 2026-12-09
    expect: ["prototype"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/class
    title: "Class declarations (MDN)"
    checked: 2026-12-09
    expect: ["class declarations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A maintenance engineer inherits a library that mixes classes, constructor functions, and manual prototype assignments for the same domain objects. A review comment claims classes are a separate object system with no connection to prototypes, and a bug follows when a method added to a constructor prototype does not appear on class instances created through a subclass. The ticket asks for one unified explanation of classes as constructor functions, the places where class semantics add stricter rules, and runtime inspections that reveal the structure.
:::

## What you need to know

### Core ideas


**Classes as constructors**: A class value is a function object specially marked for constructor use, with a prototype property whose methods are installed non enumerably. Calling it with new follows the same instance creation model as constructor functions, plus class field and strict mode rules. The relationship explains why prototype techniques continue to work around class bodies. Describe a class as a strict constructor function with added semantics.

**Prototype method installation**: Class body methods are defined on the class prototype with writable and configurable true and enumerable false. Manual assignments such as Ctor.prototype.method = fn create enumerable own properties on that prototype instead. Enumeration differences are therefore visible evidence of which definition style created a method. Compare descriptor enumerability to reveal definition style.

**Static linkage**: Static members are own properties of the class function object, and subclass class objects link to the parent class object for static inheritance. Instance prototypes link separately through the instance chain. Those two parallel chains explain why statics inherit without becoming instance methods. Trace class side and instance side chains separately.

### How the pieces fit together


**Class only restrictions**: Classes run in strict mode, reject construction without new, lack hoisting for declarations, and throw on certain duplicate or legacy constructs. Private fields and derived super rules also have no direct equivalent in plain constructor functions. These restrictions are additions on shared mechanics rather than a new runtime model. List stricter class rules as additions to constructor mechanics.

**Runtime inspection**: Object.getOwnPropertyDescriptor on a prototype reveals method enumerability, Typeof on a class returns function, and Function.prototype.toString shows class source text. Instance prototype retrieval with Object.getPrototypeOf walks the same chain used by lookup. Inspection commands settle definition style disputes with facts. Inspect type, descriptors, and prototype links before arguing about models.

**Mixing styles safely**: Adding a method to a class prototype after declaration works for instances through lookup, while replacing the prototype object severs earlier instances from new members. Subclass instance chains pass through each prototype object in order, so additions to a parent prototype remain visible to subclass instances. Mixing styles is safe when object identity and linkage remain stable. Add to existing prototypes rather than replacing prototype objects.

| Feature | Constructor function | Class |
|---|---|---|
| call without new | allowed with side effects | throws |
| strict mode | only if requested | always |
| class fields | manual assignment | declared in body |
| methods enumerable | assignment style dependent | non enumerable |

### Checking your understanding

Translate a short constructor function example into a class and then back into a function in a lab notebook, listing what must be written differently at each step. The translation exposes which features are sugar, such as method placement, and which are semantic additions, such as private fields, field timing, and the new requirement. Inspect descriptors before and after translation to catch enumerable differences that plain output hides. A second exercise adds a method to a parent prototype after subclass instances already exist and confirms that lookup still finds it, while replacing the prototype object breaks that visibility for earlier instances. Those two outcomes separate adding to a link from replacing a link, a distinction scenario questions probe with care.

## How it works in practice

The constructor function assigns an enumerable prototype method, while the class installs a non enumerable method, and both greet implementations work through instance lookup.

```js
function Old(name) { this.name = name; }
Old.prototype.greet = function() { return "hi " + this.name; };
class Fresh {
  constructor(name) { this.name = name; }
  greet() { return "hi " + this.name; }
}
console.log(typeof Fresh, Object.keys(Fresh.prototype));
console.log(Object.keys(Old.prototype));
console.log(new Fresh("Ada").greet(), new Old("Ada").greet());
```

Both objects greet correctly because instance lookup searches the instance prototype in either style. The keys listings differ: Fresh.prototype reports no enumerable method keys, while Old.prototype lists greet from the assignment style. That single inspection result proves the models share lookup mechanics while differing in descriptor defaults. Calling Fresh without new would throw, while calling Old without new would misbehave quietly, showing the stricter class rule in action. Exam questions ask learners to translate between styles and predict enumerability, call behaviour, and prototype visibility, and the unified model answers all three from one chain picture.

### Worked diagnostic: class syntax preserves constructor-function mechanics

A reviewer inspects `class Receipt { total() { return this.amount; } }` and expects `total` to appear as an own enumerable property on every instance. The runtime checks show the opposite: the method is found through `Receipt.prototype`, and it is not enumerable in the same way as an assignment such as `receipt.extra = ...`. This is consistent with class syntax using constructor and prototype mechanics while preserving class-specific rules such as strict mode and requiring `new`. Compare `Object.hasOwn(receipt, "amount")` with `Object.hasOwn(receipt, "total")`, then inspect `Object.getPrototypeOf(receipt) === Receipt.prototype`. These checks distinguish instance fields from shared methods without treating classes as mere textual aliases for older constructor functions.

:::predict A `Receipt` instance has its own `amount` field, but `Object.hasOwn(receipt, "total")` is false and `receipt.total()` works. Where should the method be found?
The method is shared on `Receipt.prototype`, which is in the instance's prototype chain. Confirm with `Object.getPrototypeOf(receipt) === Receipt.prototype`; the field is an own instance property, while the class method is not.
:::

:::warning Common pitfalls
- **Claiming classes have no prototypes.** Class instances use prototype lookup exactly like constructor function instances.
- **Expecting class methods in Object.keys output.** Class body methods are non enumerable prototype properties.
- **Replacing a prototype object to add behaviour.** Earlier instances keep the former chain and miss the replacement members.
- **Assuming omitted class restrictions exist in functions.** Plain calls, hoisting, and sloppy mode remain available to function constructors.
- **Mixing parallel chains in one mental picture.** Static inheritance follows class links, while method dispatch follows instance prototype links.
:::

:::exam-lens Exam focus
- Explain a class as a constructor function with stricter semantics and prototype methods.
- Predict enumerable differences between assigned prototype methods and class body methods.
- Trace static inheritance and instance dispatch as parallel chains.
- State class only restrictions covering calls without new, strict mode, and declaration order.
:::

## Summary

- **Classes as constructors**: Describe a class as a strict constructor function with added semantics.
- **Prototype method installation**: Compare descriptor enumerability to reveal definition style.
- **Static linkage**: Trace class side and instance side chains separately.
- **Class only restrictions**: List stricter class rules as additions to constructor mechanics.
- **Runtime inspection**: Inspect type, descriptors, and prototype links before arguing about models.
- **Mixing styles safely**: Add to existing prototypes rather than replacing prototype objects.
