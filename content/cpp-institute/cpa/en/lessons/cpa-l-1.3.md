---
id: cpa-l-1.3
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-1.3]
lang: en
title: "Applying the ternary conditional operator"
summary: "The conditional operator tests one condition and evaluates exactly one of its two result operands. Its associativity is right to left, which supports chained alternatives without extra nesting at the start. The result type is a common type derived from the second and third operands. Only one branch runs, so side effects in the unused branch never happen. Long chains are clearer as if statements when branches carry several statements."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/conditional-operator-q
    title: "Conditional Operator (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["ternary operator", "Only one of the last two operands is evaluated"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A status expression mixes a missing value with a new label

A pricing screen shows a label that depends on stock level: the word Low for a small quantity, the word Ready for a normal quantity, and the word Bulk for a large quantity. A first attempt strings three conditional expressions together and a reviewer cannot tell which branch the middle test belongs to. The team also needs the branch choice to stay cheap, with no function call running in a branch that was not selected.
## Conditional operands and result types
### Form and short-circuit branch choice

The conditional operator has the form `condition ? valueWhenTrue : valueWhenFalse` and is the only ternary operator in C++. The condition is converted to bool, and then exactly one of the other two operands is evaluated. That single branch rule is the point most often tested: the unused operand does not run, its function calls do not happen, and its side effects do not occur. The phrase sometimes used in teaching is that the operator short-circuits between its result operands, in the same spirit as logical operators skipping a right operand. An exam item may place an increment or a function call in the unused branch and ask for the printed value, and the correct trace simply never executes that branch.

The result flows as one value that can be stored, returned, printed or passed as an argument. Because only one branch runs, the common beginner fix of evaluating both branches and picking a value afterwards is wrong in observable behaviour even when the final number happens to match. Code that counts calls, updates a total, or writes a log line in a branch exposes the difference immediately. The practice program therefore includes a call counter that increments only inside a helper, so the trace proves which branch ran.

### Right associativity and chaining

When conditional operators chain, associativity groups them from the right. The expression `a ? x : b ? y : z` groups as `a ? x : (b ? y : z)`, so the first test decides between x and the whole second conditional. That grouping is exactly what a multi way label needs: test the highest condition first, then fall through to the next test. Parentheses around the nested conditional make the grouping explicit and are recommended in review even though the language already defines it. Reading the chain from the left with mistaken left grouping predicts the wrong label for middle values, which is the standard distractor pattern.

Chaining has a readability limit. A single conditional that chooses a value is idiomatic. A short chain of two or three alternatives that each produce a simple value is still readable with parentheses. A long chain where each branch performs several statements belongs in if statements, because if statements can carry blocks, comments and early exits without compressing everything into one expression. The exam expects that judgement: pick the ternary form when one value is being selected, and pick the if form when behaviour with several steps is being selected.

### Result type rules

The type of a conditional expression is a common type derived from the second and third operands. If both operands share a type, the result has that type. If both are arithmetic types, the usual arithmetic conversions produce a common arithmetic type, so an int branch and a double branch yield a double result. If both are pointers to related classes, pointer conversions can bring them to a common pointer type. If both operands are void expressions, the whole conditional has type void and is used as a statement rather than as a value. Mixed types that have no common conversion make the expression ill formed. Choosing branch literals of the intended result type is therefore part of writing the operator correctly, not a cosmetic detail.

A practical consequence is that storing a conditional result into a narrower variable converts after the common type is chosen. Writing `double price = stock>10 ? 12 : 9;` stores 12.0 because the target type converts the integer result, while writing a print of a conditional whose branches are int and double prints with floating formatting. Tracing the common type first and the store second prevents most surprises. The practice program keeps branch types uniform for labels and uses one numeric conditional, so the trace stays focused on branch selection and associativity.

## Verify that only one result expression is evaluated

The sample selects a stock label with a chained conditional and a fee with a single conditional, while a helper counter proves that only the selected branch of a function call based conditional runs.

```cpp
#include <iostream>
#include <string>
int calls = 0;
int chosenValue(bool useFirst) {
    ++calls;
    return useFirst ? 40 : 2;
}
int main() {
    int stock = 6;
    std::string label = stock < 3 ? "Low" : (stock < 15 ? "Ready" : "Bulk");
    int fee = stock >= 10 ? 2 : 5;
    int value = chosenValue(false);
    std::string band = stock > 20 ? "High" : "Normal";
    std::cout << label << " " << fee << " " << value << " " << calls << " " << band << "\n";
    return 0;
}
```

The label chain tests `stock<3` first. With stock equal to 6 that test is false, so evaluation moves to the nested conditional in the false branch, exactly as right associativity promises. The nested test `stock<15` is true, so the label is Ready. A left grouping misreading would attach the second test to the wrong pair of operands and could not produce this clean three way selection. The fee uses one test: stock 6 is not at least 10, so the false branch value 5 is stored.

The helper call passes false, so the conditional inside the helper selects 2 while the counter increments once at helper entry. The printed calls value is 1, which proves the helper ran once. The branch inside the helper that was not selected contributed no second increment because it contained no code at all; the point is that the selected value 2, not 40, is returned and printed. The final band test is false at stock 6, so Normal is printed. Every printed token follows from exactly one executed branch per conditional.

The program prints:

```text
Ready 5 2 1 Normal
```

### Comparison table

| Situation | Preferred form | Why |
| --- | --- | --- |
| Choose one simple value | Ternary conditional | Result is one value with clear branches |
| Choose among three labels by thresholds | Chained ternary with parentheses | Right associativity nests the later tests |
| Run several statements per case | If statements with blocks | Blocks and early exits stay readable |
| Call a helper only on one path | Conditional selecting the call result | Unused branch does not run |
| Branches have different arithmetic types | Conditional plus common type check | Result type follows conversion rules |

Use the table at design time: if every row in a branch needs its own block, the if form has already won. If the branch is a single value, the ternary form keeps the selection where the value is used.

## Corroborate which operand ran in a conditional expression

The [Microsoft Learn conditional operator reference](https://learn.microsoft.com/en-us/cpp/cpp/conditional-operator-q) describes evaluating the second or third operand after the condition, depending on its value. This controlled counter fixture exposes the selected operand directly.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    int queries{0};
    const auto refresh = [&queries]() { ++queries; return 75; };
    const int saved{42};
    const bool cached = true;
    const int first = cached ? saved : refresh();
    const int second = !cached ? saved : refresh();
    assert(first == 42 && second == 75 && queries == 1);
    std::cout << first << ' ' << second << ' ' << queries << '\n';
}
```

The first expression uses the existing value without calling refresh. The next expression chooses the third operand and executes refresh once. Its side effect is deliberately counted in the fixture, independent of the chosen value. A conditional whose alternatives compute different types can involve conversions before the resulting value is used. Here both alternatives are ints, leaving the branch selection easy to observe. Prefer a named decision when several nested conditions obscure which action a report actually takes.

## Keep conversions and deferred work visible

- Assuming both result operands run and only then a winner is picked.
- Reading a chained conditional with left grouping and attaching the middle test to the wrong operands.
- Mixing branch types without checking the common result type of the conditional.
- Compressing multi statement branches into nested ternaries until the code cannot be reviewed.
- Forgetting parentheses around a nested conditional in the false branch during a busy edit.
- Placing a required update in the unused branch and wondering why the total never changes.

## Trace ternary branches for the exam

- Predict which branch of a conditional runs for a given condition value.
- Group a chained conditional using right associativity with explicit parentheses.
- State that exactly one result operand is evaluated.
- Determine the common type of a conditional from its second and third operands.
- Choose between a ternary expression and if statements by branch complexity.

## Check both branches with sentinel inputs

- The conditional operator tests one condition and evaluates exactly one of its two result operands.
- Its associativity is right to left, which supports chained alternatives without extra nesting at the start.
- The result type is a common type derived from the second and third operands.
- Only one branch runs, so side effects in the unused branch never happen.
- Long chains are clearer as if statements when branches carry several statements.
