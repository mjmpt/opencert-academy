---
id: jsa-l-2.2b
exam: jsa
exam_version: "syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)"
objective_ids: [jsa-2.2]
lang: en
title: "Polymorphism, instanceof, and prototype identity"
summary: "Use overriding and super composition across hierarchies, test type with instanceof, and recognise where prototype links can be changed."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes/extends
    title: "extends (MDN)"
    checked: 2026-12-09
    expect: ["extends"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/prototype
    title: "Object.prototype (MDN)"
    checked: 2026-12-09
    expect: ["prototype"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes
    title: "Classes (MDN)"
    checked: 2026-12-09
    expect: ["class", "constructor"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A notification module sends through email, sms, and push objects that share a send method name with different implementations. The caller loop invokes send without caring which subclass it holds, and that polymorphism is the design goal. A validation check then uses a name string comparison and fails for subclasses, while a direct reference comparison breaks after a prototype change in a test double. The ticket asks for a hierarchy where behaviour dispatches by override, type checks use instanceof correctly, and prototype identity limits are understood.

## What you need to know

### Core ideas


**Polymorphic dispatch**: When objects from different subclasses receive the same method call, lookup finds each class most specific override on its own prototype. The caller therefore depends on the shared contract rather than on concrete types. Adding a new subclass means providing the contract methods, after which existing caller loops work unchanged. Describe dispatch as most specific prototype lookup per receiver.

**instanceof checks**: The instanceof operator walks the receiver prototype chain looking for the constructor prototype named on the right side. Subclass instances therefore pass checks for their parent classes as well as for their own class. The check answers chain membership rather than exact class identity, which must be remembered in validation logic. Use instanceof for chain membership, not exact class equality.

**Prototype chain identity**: instanceof depends on the current prototype link and on the prototype object identity of the right hand constructor. Replacing Constructor.prototype breaks earlier instances from matching, because their chain still points to the former prototype object. Cross realm objects can also fail because they carry different realm copies of built in constructors. Remember that instanceof follows live chain links and prototype identity.

### How the pieces fit together


**Constructor property**: Instances reach their constructor through the inherited constructor property pointing back to the class function. Subclass prototypes carry a constructor property set for the subclass by class semantics. Reading instance.constructor can therefore reveal the creating class in ordinary hierarchies, with caveats when prototypes are hand built. Trace instance.constructor as an inherited prototype property.

**Static inheritance and dispatch**: Statics are inherited by subclasses through the class chain, and this inside a static called on a subclass is that subclass. A static factory in a base class can therefore create subclass instances when invoked through the subclass name. Polymorphism applies to the class side as well as to instances. Recognise static dispatch through the subclass receiver.

**Replacing prototypes**: Assigning a new object to Constructor.prototype replaces the object future instances link to, while existing instances keep the former chain. Methods added to the replacement object do not appear on earlier instances. Class declarations manage prototype objects during evaluation, while hand assignments after creation carry this identity consequence. Distinguish replacing a prototype object from adding to the existing one.

| Check | Subclass instance result | Reason |
|---|---|---|
| inst instanceof Sub | true | own class in chain |
| inst instanceof Base | true | parent class in chain |
| inst.constructor === Sub | usually true | inherited constructor property |
| exact class test | needs extra comparison | instanceof is chain aware |

### Checking your understanding

Build a three level chain on paper with instance, subclass prototype, and parent prototype boxes, and mark where send and constructor live in each box. Simulate a send call by searching from the instance box rightward until the first send is found, and simulate instanceof Sender by searching for the exact prototype object owned by Sender. That drawing explains why both subclass checks pass while dispatch still reaches the subclass override first. Then replace the subclass prototype object in a scratch example and observe that old instances keep the former chain, so their instanceof result changes while their already linked methods continue to work. The drawing habit converts identity questions into visible searches.

Prefer reading values through the same operations the exam will use: property access, iteration, explicit method calls on instances, and console output of typeof or Object.keys results. When a result surprises you, narrow the snippet until only one mechanism remains, such as prototype lookup, coercion, or receiver binding. Small experiments with one moving part settle these questions faster than rereading a definition.

## How it works in practice

Both channel objects receive the same send call in one loop expression, and the checks confirm parent chain membership and constructor reachability.

```js
class Sender {
  send() { return "base send"; }
}
class Email extends Sender {
  send() { return "email send"; }
}
class Sms extends Sender {
  send() { return "sms send"; }
}
const channels = [new Email(), new Sms()];
console.log(channels.map((c) => c.send()));
console.log(channels[0] instanceof Sender, channels[0].constructor.name);
```

The mapped results are email send and sms send, proving that each receiver dispatched to its own override while the caller used one expression. The instanceof check against Sender returns true for the Email instance because Email.prototype chains to Sender.prototype and onward to the instance. Reading constructor.name returns Email through the inherited constructor property on the subclass prototype. Exam questions test those three facts together and add traps involving replaced prototypes, where earlier instances stop matching instanceof even though their methods still work through the former chain. Following live links rather than stored type labels resolves those traps.

A quick self check helps before you move on. Write the parent and the child on paper, name the method each one owns, and predict the result of a polymorphic call before you run it. Then confirm with a tiny script and with an `instanceof` test. If the prediction and the output disagree, the cause is almost always a shared prototype, a redefined method, or a value checked against the wrong constructor. Naming those three suspects first saves more time than rereading the whole chain.

## Common pitfalls

- **Treating instanceof as an exact class test.** It reports chain membership, so subclass instances pass parent checks.
- **Comparing type name strings for validation.** Subclass names differ from parent names even when the contract is satisfied.
- **Replacing a prototype object and expecting old instances to update.** Existing instances keep the former chain link.
- **Reading constructor as a guaranteed type tag.** Hand built prototypes can carry misleading constructor properties.
- **Ignoring realm differences for built in checks.** Different realm constructors break identity based instanceof tests.

## Exam focus

- Predict polymorphic dispatch when a caller loop invokes one method name on mixed subclass instances.
- State instanceof results for subclass instances checked against parent and own classes.
- Explain how replacing a constructor prototype object affects existing instances.
- Trace instance.constructor through inherited prototype properties.

## Summary

- **Polymorphic dispatch**: Describe dispatch as most specific prototype lookup per receiver.
- **instanceof checks**: Use instanceof for chain membership, not exact class equality.
- **Prototype chain identity**: Remember that instanceof follows live chain links and prototype identity.
- **Constructor property**: Trace instance.constructor as an inherited prototype property.
- **Static inheritance and dispatch**: Recognise static dispatch through the subclass receiver.
- **Replacing prototypes**: Distinguish replacing a prototype object from adding to the existing one.
