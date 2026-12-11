---
id: sfadmin-l-7.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-7.2]
lang: en
title: Validation rules and formula fields that hold the line
summary: "Write validation rules and formula fields with correct functions, returns, and error messages users can act on."
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/flow-basics/meet-flow-builder
    title: "Meet Flow Builder (Trailhead)"
    checked: 2026-12-11
    expect: ["Meet Flow Builder", "elements, connectors, and resources"]
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-security-and-data-management/review-data-management
    title: "Practice Data and Analytics Management (Trailhead)"
    checked: 2026-12-11
    expect: ["Practice Data and Analytics Management", "Data Import Wizard"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Reps close six figure deals with no close date, discount totals contradict line items, and users cannot tell which field a vague error blames. The administrator writes targeted validation rules with actionable messages, fixes a discount formula, and tests boundary records that should pass and fail, instead of tightening every field until entry stalls.

## What you need to know

### Validation rules return true for bad data

A validation rule formula evaluates to true when the record violates the rule, and the save stops with your error message. Inverting this logic is the beginner fault that blocks good records and passes bad ones. The close date rule fired when the stage was closed won and the date was blank, expressed with ISBLANK and AND so open deals saved freely. Writing the violating condition in words before coding prevents inversion errors under pressure.

True means invalid. State the violation in words, then code it with AND and ISBLANK deliberately.

### Formulas calculate with typed returns

Formula fields and validation both use functions returning values of the declared type. Text formulas join strings, number formulas do arithmetic, date formulas compute differences. The discount fault came from a percent field treated as a whole number multiplier. Fixing the return type and testing with 0, small, and large sample amounts exposed the hundredfold error before finance reports consumed it.

Declared return type must match the computation. Test zero, typical, and extreme amounts.

### Error messages must name the fix

Users act on messages that name the field, the required condition, and the example. Closed won opportunities need a close date was fixed in one reading. Please enter required data was bounced by a reviewer and rewritten for every rule in the audit. Error location settings place guidance beside the field where layouts support it. Exam scenarios test message quality through user behaviour, not through grammar preferences.

Name field, condition, and example in every message. Vague errors train bypass habits.

### Cross object formulas need relationship care

Formulas can pull values through relationships such as account type onto opportunity validation. Cross object references break when the related record is missing, so ISBLANK guards on the relationship come first. The enterprise discount rule read account type through the lookup and guarded blanks, which stopped null driven false blocks on new accounts. Relationship fields in formulas deserve the same boundary testing as local fields.

Guard relationship references against blanks. Null parents break clever formulas silently.

Verification means proving the org state, not remembering the clicks you made. Re-run the read only check for the validation and formula cleanup and compare each field with the ticket requirement: the exact setting value, the profile or permission set assignment, the report folder sharing, or the flow version status. Then test as an affected user where the exam demands it, because an administrator view hides field level security, list view sharing, and running user effects that a standard user experiences. Check neighbours too. A currency change affects every monetary field and report, a list view change is visible to every user in its sharing scope, and a homepage assignment can strand one profile on a blank page while others look fine. Record before and after values with the date and the actor, because on a change ticket the reviewed end state is the only evidence that counts. Build a second source check into every repair: read the same fact through Setup beside a report or a list view, or through the affected user session beside your admin session, because two independent views agreeing is stronger evidence than one screen repeated. When views disagree, trust the affected user experience over the administrator intention, then fix the assignment, sharing, or permission layer feeding the mistaken view. Record screenshots or exported rows with timestamps in the ticket so a reviewer can reproduce the diagnosis without guessing which user, profile, or moment produced the evidence. Finish by asking what the next login, refresh, or release will preserve of your change, and prove that persistence explicitly when the task depends on it. That reproducibility is what separates a graded end state from a lucky session in a sandbox.

## How it works in practice

Write the close date and discount rules with boundary tests users can understand.

1. State each violation in plain words and code the true means invalid logic.
2. Build the closed won close date rule with an actionable message and field location.
3. Fix the discount formula return type and test zero, typical, and extreme amounts.
4. Add cross object account type checks with blank relationship guards.
5. Test passing and failing sample records as reps and record both outcomes.

```text
Validation: AND(StageName = "Closed Won", ISBLANK(CloseDate))
Message: Add the actual close date for closed won deals. Example format follows your locale date picker.
Validation: AND(Account.Type = "Enterprise", DiscountPct__c > 0.30, ISBLANK(ApprovalStamp__c))
Formula return: Number, Amount * (1-DiscountPct__c)
```

The expressions show the house style. Validation formulas return true only for violating records, so closed won without a date fails while open deals pass. The enterprise rule guards discount depth through an approval stamp and reads account type cross object. The formula line declares a number return with the multiplier written explicitly. Each expression was tested at boundaries, including blank account and zero discount.

| Expression need | Pattern shape | Boundary test |
|---|---|---|
| Block missing required value | AND with ISBLANK on the condition | Open stage passes, closed blank fails |
| Guard discount depth | Comparison on percent field | 29 percent passes, 31 percent blocks |
| Cross object check | Relationship field with blank guard | New account without type passes safely |
| Money calculation | Number return with explicit multiplier | Zero, typical, and large amounts |

## Common pitfalls

- **Inverting validation logic.** True means invalid. Write the violation in words first.
- **Vague error messages.** Users guess fields. Name field, condition, and example.
- **Wrong formula return types.** Hundredfold discount errors hide here. Test at extremes.
- **Unguarded cross object references.** Blank parents break rules. Guard relationships first.
- **Tightening every field at once.** Entry stalls and workarounds grow. Rule by rule with business owners.

## Exam focus

- Write validation formulas that return true only for violating records.
- Match formula return types to computations and test boundary amounts.
- Write error messages naming the field, condition, and a concrete example.
- Guard cross object references against blank relationships.

## Summary

- **Validation rules return true for bad data**: A validation rule formula evaluates to true when the record violates the rule, and the save stops with your error message.
- **Formulas calculate with typed returns**: Formula fields and validation both use functions returning values of the declared type.
- **Error messages must name the fix**: Users act on messages that name the field, the required condition, and the example.
- **Cross object formulas need relationship care**: Formulas can pull values through relationships such as account type onto opportunity validation.
- Prove the end state as an affected user and record before and after values in the ticket.
