---
id: cpa-l-2.1
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-2.1]
lang: en
title: "Conditionals and loops: if, else, while and for"
summary: "An if statement runs its branch only when the condition converts to true. An else branch belongs to the nearest unmatched if in the dangling else rule. A while loop tests before each iteration and a for loop packages test, step and body. Zero iterations are possible in while and for loops when the first test fails. Nested blocks define scope for variables declared inside the branch or loop body."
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
## A loop reports success for one invalid input

A batch job processes readings until a sentinel value arrives, then a second job must process exactly the first ten records. The first draft uses one loop shape for both jobs and either misses the sentinel test or processes an eleventh record. The fix separates condition first loops from counted loops and makes the exit test readable in one line that a reviewer can check before the body runs.
## If branches, counted loops, and accumulation
### if and else with block scope

The if statement evaluates its condition, converts the result to bool, and runs the controlled statement only when that result is true. The controlled statement is one statement, which may be a compound block in braces, so several actions under one test need braces. Without braces only the first following statement is controlled, and the remaining lines run unconditionally, which is a classic indentation trap. An else branch runs when the condition is false. Variables declared inside a controlled block exist only within that block, so a value computed inside a branch cannot be read after the closing brace unless it was declared outside. Initialising a result variable before the branch and assigning inside it is the standard pattern when both branches contribute to one outcome.

The dangling else rule attaches an else to the nearest preceding if that has no else yet. Nested ifs without braces therefore pair in a way that surprises readers who match by indentation. Braces around every branch remove the ambiguity and are the professional default. A chain written as if, else if, else tests alternatives in written order and stops at the first true condition. That chain form is the correct tool for mutually exclusive ranges, while separate if statements each get their own independent test and may both run. Exam tracing distinguishes the chain, where later tests are skipped after a match, from separate ifs, where every test runs.

### while loops: test first, body second

A while loop evaluates its condition before each iteration and runs the body while the condition is true. When the first test is already false, the body runs zero times, which suits input driven processing where the first token may be the sentinel itself. Each iteration must move the tested state toward falsity, usually by reading the next value or advancing a counter inside the body. Forgetting that progress step creates an infinite loop that repeats the same test with the same state forever. The body of a while loop is one controlled statement, again normally a braced block, and variables declared in the condition or body follow their scope rules strictly.

Sentinel driven reading is the canonical while shape: test the current value, process it, read the next value, and test again. Ordering the read at the end of the body keeps exactly one read pending at each test. Processing inside the loop should not include a second test of the same condition by hand, because the loop head already performs it. Break and continue refine while loops but belong to the split lesson on loop control exits. For this lesson the core skill is predicting iteration counts for while loops from the initial state and the progress step, including the zero iteration case that counted loops also share.

### for loops: the counted form

A for loop has three parts inside its parentheses separated by semicolons: an initialisation that runs once before the first test, a condition tested before each iteration, and an iteration expression that runs after each body execution. Omitting the condition entirely means the condition is treated as true, so `for(;;)` loops forever until a break or return intervenes. Variables declared in the initialisation are scoped to the loop and cease to exist after it ends. The classic counted form starts an index at zero, tests it below the count, and increments it after each iteration, visiting every index from zero to count minus one exactly once.

The three parts are ordinary statements and expressions, so clever packing is possible and usually unwise. Incrementing the index inside the body as well as in the iteration expression skips elements, and modifying the tested bound inside the body changes the trip count in ways a trace must follow literally. The reliable counting method is to list the test results in order: the loop runs once for each true test, and the first false test ends the loop without a body run. That method handles zero iterations, exact counts, and bounds mutated by the body with the same procedure, and it is the procedure the exam expects for every loop trace.

## Trace a filtered total over fixed inputs

The program uses an if chain to classify a reading, a while loop that stops at a sentinel value of zero, and a for loop that visits exactly four array elements by index.

```cpp
#include <iostream>
int main() {
    int reading = 7;
    int label = 0;
    if (reading >= 10) {
        label = 3;
    } else if (reading >= 5) {
        label = 2;
    } else {
        label = 1;
    }
    int values[6] = {4, 0, 9, 9, 9, 9};
    int index = 0;
    int whileTotal = 0;
    while (index < 6 && values[index] != 0) {
        whileTotal += values[index];
        ++index;
    }
    int readings[4] = {5, 9, 2, 4};
    int forTotal = 0;
    for (int i = 0; i < 4; ++i) {
        forTotal += readings[i];
    }
    std::cout << label << " " << whileTotal << " " << forTotal << " " << index << "\n";
    return 0;
}
```

The reading 7 fails the first chain test and passes the second, so label becomes 2 and the else branch never runs. Separate if statements would have tested all three conditions and the final else would still need a false flag to avoid overwriting, which is why the chain form is chosen for exclusive ranges. The printed label is 2.

The while loop tests the index bound and the sentinel together. At index 0 the value 4 passes both tests and is added, then the index moves to 1. At index 1 the value is the sentinel 0, so the second test fails and the loop stops with index equal to 1 and a total of 4. Values after the sentinel are never examined, which is the point of sentinel processing. Short-circuit evaluation also means the subscript is not evaluated once the index bound fails, protecting the test order. The for loop then runs its test four true times for indices 0 to 3, adds 5, 9, 2 and 4 for a total of 20, and stops when the test at index 4 is false.

The program prints:

```text
2 4 20 1
```

### Comparison table

| Construct | Test timing | Zero runs possible |
| --- | --- | --- |
| if statement | Once, before the controlled statement | Branch skipped on false |
| else if chain | In written order until first true | Final else runs when all fail |
| while loop | Before every iteration | Yes, first test may be false |
| for loop | Before every iteration after one initialisation | Yes, when the first test fails |
| Separate if statements | Every test runs independently | Several branches may run |

Count test outcomes in written order. For branches, the first true test in a chain wins. For loops, the number of true tests is the iteration count, and the first false test is the exit that a trace must name explicitly.

## Produce a total only from rows that meet the condition

The [Microsoft Learn if-else example](https://learn.microsoft.com/en-us/cpp/cpp/if-else-statement-cpp) uses a test to select one statement group. The [for reference](https://learn.microsoft.com/en-us/cpp/cpp/for-statement-cpp) describes loop initialization, test, and increment. This report fixture accumulates positive counts and tracks rejected inputs.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    const int counts[]{2, 0, -1, 5};
    int total{0};
    int rejected{0};
    for (int count : counts) {
        if (count > 0) {
            total += count;
        } else {
            ++rejected;
        }
    }
    assert(total == 7 && rejected == 2);
    std::cout << total << ' ' << rejected << '\n';
}
```

Only the positive values enter the first branch. The other iterations still occur and contribute to the rejected count. The two results test different outcomes of the branch. A change that skipped nonpositive rows entirely could keep the total correct while losing the diagnostic count. Add a fixture in which every value is rejected to confirm that the total stays initialized to zero.

## Separate range checks from aggregation

- Omitting braces so only the first statement after if is controlled by the test.
- Matching an else by indentation instead of by the nearest unmatched if rule.
- Forgetting the progress step in a while body and looping forever on unchanged state.
- Incrementing a for index both in the body and in the iteration expression, skipping elements.
- Expecting a variable declared in a for initialisation to survive after the loop.
- Reading a sentinel value as data because the processing ran before the loop test.

## Predict branch choices and loop visits

- Trace an if else if else chain with first true branch winning.
- Predict iteration counts for while and for loops including zero runs.
- Apply the dangling else rule to nested ifs without braces.
- State where a loop variable is in scope and where it is not.
- Choose separate ifs versus a chain from whether branches are exclusive.

## Verify a zero-result case and a mixed case

- An if statement runs its branch only when the condition converts to true.
- An else branch belongs to the nearest unmatched if in the dangling else rule.
- A while loop tests before each iteration and a for loop packages test, step and body.
- Zero iterations are possible in while and for loops when the first test fails.
- Nested blocks define scope for variables declared inside the branch or loop body.
