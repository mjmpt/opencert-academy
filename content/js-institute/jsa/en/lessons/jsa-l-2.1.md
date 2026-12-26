---
id: jsa-l-2.1
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-2.1]
lang: en
title: "Declaring classes with constructors, fields, and methods"
summary: "Declare classes with constructors and public fields, define instance methods, and create instances correctly with new."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/class
    title: "Class declarations (MDN)"
    checked: 2026-12-09
    expect: ["class declarations"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes/Constructor
    title: "Constructor (MDN)"
    checked: 2026-12-09
    expect: ["constructor"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes/Public_class_fields
    title: "Public class fields (MDN)"
    checked: 2026-12-09
    expect: ["class fields"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A billing module moves from constructor functions to classes so that validation rules are visible in one declaration. The first draft declares a constructor that sets an account balance, a deposit method, and a field for the account holder. Instances created without new fail at runtime, which the team initially treats as a class defect. A second draft initialises a field both in the constructor and as a class field, and the final value depends on declaration order. The ticket requires a clean class declaration with predictable initialisation timing.
:::

## What you need to know

### Core ideas


**Class declarations**: A class declaration introduces a named constructor function with a prototype for its methods and a defined internal structure. Classes are evaluated in strict mode and are not hoisted like function declarations, so using a class before its declaration in code order fails. The declaration form reads as a blueprint while remaining built from the same prototype machinery as constructor functions. State that classes are strict mode constructors that are not hoisted.

**Constructors in classes**: A class constructor explicitly named constructor runs when new creates an instance, after field initialisation ordering rules are applied. It assigns fields through this and may validate parameters before assignment. A class without an explicit constructor receives a default constructor, which forwards arguments to the parent in derived classes or does nothing in base classes. Name the constructor as the per instance setup step for new calls.

**Public class fields**: Public fields declared in a class body are installed as own properties on each instance during construction. Their initialisers run in declaration order at the point the language specifies, which can overwrite constructor assignments when both set the same name. Field timing is therefore part of the ordering contract, not an afterthought. Place field initialisers deliberately because they run during construction in order.

### How the pieces fit together


**Instance methods**: Methods declared in a class body live on the prototype and are shared by instances, receiving this from the call receiver. They are non enumerable, unlike methods added by assignment in older styles. Calling a method through an instance follows the same receiver rule as object methods, including failures when extracted without binding. Describe class methods as shared prototype functions bound by call form.

**Creating instances with new**: Class constructors throw when called without new, which prevents the accidental global writes seen with plain constructor functions. The new expression creates the instance, runs fields and constructor logic, and yields the instance. That enforcement is one practical advantage of classes in modern code, beyond readability. Always create class instances through new and expect plain calls to throw.

**Class expressions**: A class expression assigned to a variable creates an anonymous or optionally named class value usable in the same ways. It suits factories that generate a class from parameters. The resulting value behaves like a declared class once created, including prototype methods and new enforcement. Use class expressions when a class value must be manufactured.

| Class member | Where it lives | Runs when |
|---|---|---|
| field | own property per instance | during construction |
| constructor body | assignments to this | during new invocation |
| method | prototype, shared | at call time |
| static member | on the class itself | accessed through class |

### Checking your understanding

A reliable lab exercise is to declare one class with a field initialiser that logs a line, a constructor that logs another line, and a method that logs a third line. Create an instance, then call the method, and match each log line to its timing phase. Construction logs appear during new before any method call, while the method log appears only at invocation. Next, set the same property from both the field and the constructor and predict the survivor before running the change. That prediction drill covers the most tested ordering trap in class declarations. Finishing with a plain call attempt shows the TypeError that distinguishes class constructors from older function constructors in scenario questions.

## How it works in practice

The holder field initialises first, the constructor then assigns the supplied holder and balance, and deposit updates the instance through this.

```js
class Account {
  holder = "unassigned";
  constructor(holder, balance) {
    this.holder = holder;
    this.balance = balance;
  }
  deposit(amount) { this.balance += amount; return this.balance; }
}
const acct = new Account("Ada", 50);
console.log(acct.deposit(25), acct.holder);
```

The deposit call returns 75 because the method runs with acct as receiver and adds to its own balance field. The holder read returns Ada, showing that the constructor assignment won over the field initialiser assigned earlier during construction. Reversing that order in the source would change which value survives, which is why field timing belongs in review checklists. Creating an instance without new would throw a TypeError instead of producing a usable object, a protection plain constructor functions lack. Exam scenarios probe declaration order, field initialisation, method receiver behaviour, and the new requirement as separate facts inside one short class.

### Worked diagnostic: construction order explains the displayed balance

A support report shows an `Account` with a balance different from the class field's default. The constructor receives `50`, assigns it to `this.balance`, and the caller later runs `deposit(25)`. The visible result is `75`, while the holder is the constructor argument `Ada`. Trace the instance in order: the field initializer first creates the own property, the constructor assignment then replaces that value, and the prototype method updates the same instance. This is not a shared prototype balance, because each `new Account(...)` gets its own fields. If a method is extracted and called as a plain function, its receiver can differ; test the call form before blaming the constructor. A useful review records the initial field value, constructor arguments, and the receiver at the method call.

:::predict The trace for `new Account("Ada", 50)` followed by `deposit(25)` prints `75 Ada`, even though the class field starts `holder` as `"unassigned"`. Which construction steps explain the output?
The field initializer runs during construction, then the constructor assigns `holder` to `"Ada"` and `balance` to `50`. `deposit` later runs with the instance as its receiver and raises its balance to `75`. The constructor assignment is the later holder write.
:::

:::warning Common pitfalls
- **Calling a class without new.** Class constructors throw on plain calls, so instance creation requires the new operator.
- **Setting one field in two places without knowing order.** Field initialisers and constructor assignments run at defined times, and the later effect wins.
- **Expecting class declarations to hoist like functions.** Classes are in a temporal dead zone before declaration and throw if used early.
- **Extracting class methods and expecting receiver retention.** Ordinary prototype methods still depend on the call receiver.
- **Confusing a class value with an instance.** The declaration creates a constructor function, while new creates the data bearing instances.
:::

:::exam-lens Exam focus
- Trace field initialisation order relative to constructor assignments for the same property.
- State that class methods live on the prototype and are non enumerable.
- Predict the error outcome when a class is called without new.
- Explain what a default constructor does in a base class and in a derived class.
:::

## Summary

- **Class declarations**: State that classes are strict mode constructors that are not hoisted.
- **Constructors in classes**: Name the constructor as the per instance setup step for new calls.
- **Public class fields**: Place field initialisers deliberately because they run during construction in order.
- **Instance methods**: Describe class methods as shared prototype functions bound by call form.
- **Creating instances with new**: Always create class instances through new and expect plain calls to throw.
- **Class expressions**: Use class expressions when a class value must be manufactured.
