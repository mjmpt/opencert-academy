---
id: cpa-l-2.1b
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-2.1]
lang: en
title: "Loop control: do while, break, continue and goto"
summary: "A do while loop runs its body once before the first test. break exits the innermost enclosing loop or switch immediately. continue skips to the next iteration test of the innermost loop. goto transfers control to a labelled statement and is kept for error exits. Nested loops each need their own control decision because break affects only the innermost."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/expressions-cpp
    title: "Expressions (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["Expressions", "precedence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## An inner scan must skip placeholders and finish at a sentinel

A menu keeps asking until the operator chooses quit, a search must stop at the first matching record in a nested table, and a validation routine must skip blank lines without skipping the read that loads the next line. Each job needs a different control exit: run once then test, leave the innermost loop at a match, and pass to the next iteration after skipping. The original draft used break for all three and either exited too early or spun on blank input.
## Do while, break, continue, and local labels
### do while: body first, test after

A do while loop executes its body once and only then evaluates its condition, repeating while the condition remains true. The body therefore runs at least once even when the condition starts false, which suits prompts and menus that must display and read before any exit test can be meaningful. The statement ends with a semicolon after the closing parenthesis, unlike the other loops, and omitting that semicolon is a compile error. Variables read by the condition must be assigned inside the body before the first test, because the test waits for the body. A do while that tests a variable never set in the body reads an indeterminate or stale value in exactly the way a while loop with a priming read avoids.

Choosing do while is a semantic decision about the first iteration. If zero iterations are acceptable, a while or for loop states that honestly. If one iteration is mandatory, the do form states the guarantee in the keyword itself. Exam traces hinge on that guarantee: an input that would fail the first while test still processes once in a do while, then fails the trailing test and stops. Counting iterations for do while therefore starts at one and adds one for each true trailing test.

### break and continue in nested loops

The break statement exits the innermost enclosing loop or switch at once, skipping the rest of the body and all later tests of that loop. Execution resumes after the loop. In nested loops break leaves only the inner loop, after which the outer loop continues with its next iteration unless its own break or condition intervenes. Searching a nested table for a match therefore needs either a flag tested by the outer loop or a return or goto when the match must abandon both levels. The continue statement skips the remainder of the current iteration body and moves to the loop test, running the for iteration expression first in a for loop. Blank line skipping is the canonical continue use: the read progress already happened, the processing is skipped, and the next test loads fresh state.

Break and continue interact with loops differently in one more case. A continue inside a while loop jumps straight to the condition with no automatic progress step, so a continue placed before the progress statement in a while body can spin forever on unchanged state. In a for loop the same continue still runs the iteration expression, which is a genuine semantic difference and a favourite exam probe. Traces must therefore name, for each loop kind, exactly which statements run after a continue: test only for while and do while, iteration expression then test for for.

### goto and labelled exits

The goto statement transfers control unconditionally to a statement carrying a label in the same function. Labels sit before a statement followed by a colon, and control may jump forward or backward, though backward jumps that loop are better written as loops. Modern guidance restricts goto to narrow uses such as jumping to an error cleanup section from deep nesting, where structured alternatives would need flags and repeated checks. Jumping into a block past variable initialisations, or out of nested scopes past destructors, is restricted or dangerous, and jumping over a variable declaration can make that variable unusable at the label. Exam items test recognition of the label syntax, the requirement that the label be in the same function, and the difference between goto exits and structured break or return exits.

A disciplined goto cleanup pattern declares the resources first, performs fallible steps in order, and jumps to a single cleanup label that releases in reverse order. That pattern predates modern resource classes and still appears in C style code bases. For associate level work the expected judgement is conservative: use loops with break and continue for iteration control, return for function exit, and reserve goto for jumping out of deeply nested validation when the cleanup label is clearly safer than duplicated checks. Any trace involving goto is followed literally from label to label with variable states carried along, exactly as loop traces are followed.

## Trace visited slots around a loop transfer

The practice program runs a do while once on a failing first test, uses break to stop a search at the first match, and uses continue to skip a zero reading in a for loop.

```cpp
#include <iostream>
int main() {
    int attempts = 0;
    int doRuns = 0;
    int choice = 0;
    do {
        ++doRuns;
        ++attempts;
    } while (choice != 0);
    int table[3] = {8, 3, 7};
    int foundIndex = -1;
    for (int i = 0; i < 3; ++i) {
        if (table[i] == 3) {
            foundIndex = i;
            break;
        }
    }
    int values[4] = {4, 0, 5, 6};
    int total = 0;
    int visited = 0;
    for (int i = 0; i < 4; ++i) {
        ++visited;
        if (values[i] == 0) {
            continue;
        }
        total += values[i];
    }
    std::cout << doRuns << " " << attempts << " " << foundIndex << " " << total << " " << visited << "\n";
    return 0;
}
```

The do while body runs once before its test, incrementing both counters to one. The condition `choice!=0` is false because choice is zero, so the loop stops after exactly one run and both counters print 1. The same condition as a while loop would have run zero times, which isolates the body first guarantee in one printed value.

The search loop tests 8 at index 0 without a match, then 3 at index 1, records index 1 and breaks before testing index 2. The found index prints 1. The final loop increments visited on every iteration including the zero reading, hits continue at index 1 so the zero adds nothing, and adds 4, 5 and 6 for a total of 15 with visited equal to 4. The continue still ran the for increment expression, which is why the loop advanced past the zero instead of repeating index 1 forever as a while continue placed before the increment would have done.

The program prints:

```text
1 1 1 15 4
```

### Comparison table

| Keyword | Jump target | Progress step on the way |
| --- | --- | --- |
| break in a loop | Statement after the innermost loop | None, the loop is abandoned |
| break in a switch | Statement after the switch | None, the case group ends |
| continue in for | Iteration expression, then the test | The for step still runs |
| continue in while | The condition test directly | No automatic progress step runs |
| goto label | The labelled statement in this function | Variables keep their current values |
| return | Function exit to the caller | Destructors of locals run |

For every control keyword, name the landing spot and the statements skipped on the way. A trace that names the landing spot correctly cannot also miscount iterations, because the next executed statement is then forced.

## Distinguish an early loop exit from a skipped visit

The [Microsoft Learn continue reference](https://learn.microsoft.com/en-us/cpp/cpp/continue-statement-cpp) documents resuming the closest iteration, and the [break reference](https://learn.microsoft.com/en-us/cpp/cpp/break-statement-cpp) describes leaving the closest loop or switch. The fixture accepts positive labels until a negative status ends the scan.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    const int states[]{0, 3, -1, 8};
    int visits{0};
    int total{0};
    for (int state : states) {
        ++visits;
        if (state == 0) {
            continue;
        }
        if (state < 0) {
            break;
        }
        total += state;
    }
    assert(visits == 3 && total == 3);
    std::cout << visits << ' ' << total << '\n';
}
```

A zero still increments visits, then skips the accumulation. The negative item increments visits and exits, so eight is never visited. Replacing break with continue would produce four visits and a total of eleven. The fixture's capture of both counts makes that review defect visible. In a nested scan, a break normally leaves only the nearest enclosing eligible construct.

## Check the closest block before moving a control statement

- Writing a do while without the semicolon that terminates the statement.
- Expecting break in a nested loop to abandon the outer loop as well.
- Placing continue before the progress step in a while body and looping forever.
- Using do while when zero iterations are acceptable and the first body run is unwanted work.
- Jumping with goto past an initialisation into a scope that needs the variable.
- Forgetting that continue in a for loop still runs the iteration expression.

## Determine the next statement for the exam

- Count do while iterations when the first test is already false.
- State that break exits only the innermost enclosing loop or switch.
- Trace continue in a for loop versus a while loop.
- Recognise label and goto syntax within one function.
- Choose the control keyword that matches a required exit pattern.

## Count visits and accepted items independently

- A do while loop runs its body once before the first test.
- break exits the innermost enclosing loop or switch immediately.
- continue skips to the next iteration test of the innermost loop.
- goto transfers control to a labelled statement and is kept for error exits.
- Nested loops each need their own control decision because break affects only the innermost.
