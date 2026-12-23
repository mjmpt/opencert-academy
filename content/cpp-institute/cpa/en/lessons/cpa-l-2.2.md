---
id: cpa-l-2.2
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-2.2]
lang: en
title: "Multiple selection with switch, case and default"
summary: "A switch tests one controlling value against constant case labels. Execution falls through case groups until a break or another exit intervenes. The default label handles every value that matches no case. Case labels must be compile time constants and must be unique in one switch. A switch on a scoped enum is exhaustive in intent when every enumerator is covered."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/functions-cpp
    title: "Functions (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["A function is a block of code", "parameter list"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A matched dispatch status runs another case unintentionally

A command menu dispatches on a one letter code for print, save, load and quit, with any other code rejected as unknown. A draft without breaks runs the save and quit actions after a print request, destroying work the operator meant to keep. The repair needs labelled groups, a guaranteed break or exit per group, and a default that catches mistyped codes loudly instead of silently doing nothing.
## Switch labels, default selection, and break
### Controlling value and case labels

A switch statement evaluates its controlling expression once, promotes it as required, and compares the result with each case constant in order. Case labels are converted constant expressions, typically integer literals, character literals, or enumerators, and duplicate constant values in one switch are a compile error. The labels do not form a sequence of nested tests in the if sense; control jumps directly to the matching label anywhere inside the switch block. Statements before the first label are unreachable by normal entry, though they can be reached by falling through only when placed after a label, which is why disciplined code contains none. The controlling type is an integral or enumeration type after promotion, and floating controlling values are ill formed.

Grouping several labels above one body is the standard way to share an action: consecutive labels with no statements between them all select that body. That stacking is intentional fallthrough at the label level and must be distinguished from accidental fallthrough where a finished group continues into the next group. Reviewers check every group for its terminating break, return, or deliberate fallthrough comment. An exam trace follows the matching label first and then executes every statement downward from there until an exit, which is a different reading order from if chains and must be applied literally.

### Fallthrough as defined behaviour

Without a break at the end of a case group, execution continues into the statements of the next group regardless of its label value. Fallthrough is defined behaviour, not an error, and it is occasionally used deliberately when several inputs share a suffix action after a specific prefix action. Accidental fallthrough is a classic defect because the matching logic looks correct at the label level while the executed path is longer than intended. The compiler warns about unannotated fallthrough in many toolchains, and modern C++ provides the fallthrough attribute to state deliberate cases explicitly. Those warnings turn an invisible logic error into a reviewable annotation decision.

Break inside a switch exits the switch only, not any enclosing loop. A break written inside a loop that contains a switch must be placed with its target in mind: inside a case body it breaks the switch, after the switch it breaks the loop. Return exits the function from any switch group. These three exits produce three different landing spots from the same visual position, and tracing which enclosing structure owns the break keyword is a standard exam probe. The practice program reads its menu code through a switch with a break per group and a default rejection group, so each printed token maps to exactly one group.

### default and enum coverage

The default label is entered when no case constant matches the controlling value. At most one default may appear in a switch, and its position in the block does not need to be last, though last is the readable convention. Omitting default is legal, and then unmatched values simply fall out of the switch doing nothing, which is the silent failure the scenario wants replaced with loud rejection. For a controlling enum class, covering every enumerator with a case makes the intent exhaustive, and many compilers warn when an enumerator is missing and no default is present. Adding a default to an enum switch trades that exhaustiveness warning for runtime protection against out of range enumerator values cast into the type.

Case constants for a scoped enum are written with the enum qualifier, because enumerators do not leak into scope. The controlling expression and the case constants must have compatible integral or enumeration types after promotion. Character codes such as 'p' for print are integral constants and work as labels directly. Variables, function calls, and input values can never be case labels, because the dispatch table is fixed at compile time. An exam item that offers a run time variable as a case label is testing that compile time rule, and an item that offers duplicate constants is testing the uniqueness rule.

## Route known and unknown status codes

The program dispatches two menu codes through a switch with one break per group and a default group, then shows which statements run when those breaks are removed in a second tracing pass described in the walkthrough.

```cpp
#include <iostream>
int main() {
    char first = 'p';
    char action[3] = {'p', 's', 'x'};
    int results[3] = {0, 0, 0};
    for (int i = 0; i < 3; ++i) {
        int code = 0;
        switch (action[i]) {
            case 'p':
                code = 1;
                break;
            case 's':
                code = 2;
                break;
            default:
                code = 9;
                break;
        }
        results[i] = code;
    }
    char label = first;
    std::cout << label << " " << results[0] << " " << results[1] << " " << results[2] << "\n";
    return 0;
}
```

Iteration one reads p, jumps directly to the p group, sets code to 1, and breaks out of the switch. Iteration two reads s, jumps to the s group, sets code to 2, and breaks. Iteration three reads x, matches no case constant, enters default, sets code to 9, and breaks. The stored codes print as 1, 2 and 9. Removing the break after the p group would let code 1 be overwritten by the s group value 2 and then by the default value 9 within the same iteration, which is exactly the destructive fallthrough the scenario describes.

The char variable label simply copies first and prints p, anchoring the printed line order. Each loop iteration declares a fresh code inside the loop body, so no iteration can inherit a stale value from the previous pass. The switch itself owns no state between iterations; the matching logic is a pure function of the current character each time. That purity is what makes switch dispatch safe to trace one iteration at a time.

The program prints:

```text
p 1 2 9
```

### Comparison table

| Element | Rule | Effect when violated in a trace |
| --- | --- | --- |
| case constant | Must be a converted constant expression | A variable label is ill formed |
| duplicate constants | Forbidden in one switch | Compile error before any run |
| missing break | Execution falls into the next group | Later groups overwrite earlier results |
| default label | At most one, position flexible | Unmatched values are handled loudly |
| break in a case | Exits the switch only | An enclosing loop still continues |
| stacked labels | Several constants share one body | All listed values select that body |

Trace a switch by jumping to the matching label first and then reading downward. That two phase reading order, jump then fall, replaces the if chain habit of testing every condition in sequence.

## Preserve the first case's assigned result

The [Microsoft Learn switch example](https://learn.microsoft.com/en-us/cpp/cpp/switch-statement-cpp) shows case labels, break, and default. This fixture uses an enum class to make the dispatcher's allowed symbols explicit.

```cpp
#include <cassert>
#include <iostream>
#include <string>

enum class State { ready, delayed, unknown };

std::string disposition(State state)
{
    std::string action;
    switch (state) {
        case State::ready: action = "release"; break;
        case State::delayed: action = "hold"; break;
        default: action = "review"; break;
    }
    return action;
}

int main()
{
    assert(disposition(State::ready) == "release");
    assert(disposition(State::delayed) == "hold");
    assert(disposition(State::unknown) == "review");
    std::cout << disposition(State::ready) << '\n';
}
```

If the first break disappears, ready falls into delayed and the assignment overwrites release. Testing delayed by itself would miss that defect. The default covers the enum value the fixture does not name as a case. In the editor, the pattern exercise checks statement placement rather than executing the compiled program. Run the complete native example to confirm the selected outputs.

```oca-lab
{
  "id": "cpa-l-2-2-switch-code",
  "type": "code",
  "lang": "cpp",
  "file": "dispatch.cpp",
  "title": "Prevent an accidental switch fall-through",
  "prompt": "Add break; after the first assignment so the ready case cannot fall through. This browser exercise validates statement placement with a source pattern.",
  "trademark": "Source validation exercise. Microsoft is a registered trademark of Microsoft Corporation.",
  "starter": "switch (state) {\n    case State::ready: action = \"release\";\n    case State::delayed: action = \"hold\"; break;\n    default: action = \"review\"; break;\n}",
  "hint": "Insert break; after action = \"release\"; and before case State::delayed:.",
  "tests": [
    {
      "name": "Ready exits before the delayed label",
      "mustMatch": "case\\s+State::ready\\s*:\\s*action\\s*=\\s*\\\"release\\\"\\s*;\\s*break\\s*;\\s*case\\s+State::delayed\\s*:"
    }
  ]
}
```

## Mark deliberate fall-through distinctly

- Forgetting break and letting a finished case group fall into the next group.
- Using a run time variable as a case label instead of a constant expression.
- Writing two case labels with the same constant value in one switch.
- Omitting default so unknown menu codes silently do nothing.
- Expecting break inside a switch to also break an enclosing loop.
- Placing statements before the first label and expecting them to run on entry.

## Follow executed labels for the exam

- Jump to the matching case and then trace downward until an exit.
- Predict fallthrough results when a break is missing.
- State which expressions may serve as case constants.
- Explain the role of default for unmatched controlling values.
- Distinguish a switch break from a loop break in nested code.

## Verify individual cases and default

- A switch tests one controlling value against constant case labels.
- Execution falls through case groups until a break or another exit intervenes.
- The default label handles every value that matches no case.
- Case labels must be compile time constants and must be unique in one switch.
- A switch on a scoped enum is exhaustive in intent when every enumerator is covered.
