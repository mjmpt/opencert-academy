---
id: cpa-l-1.1
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-1.1]
lang: en
title: "Unary, binary and ternary operators: precedence and associativity"
summary: "An operator value depends on its operands and on the grouping fixed by precedence and associativity. Unary operators act on one operand, binary operators on two, and the ternary operator on three. Postfix and prefix forms have different result values even when the final variable value is the same. Parentheses and clear intermediate variables remove ambiguity better than memorised tables alone. Assignment and the conditional operator group from right to left."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/cpp-built-in-operators-precedence-and-associativity
    title: "C++ built-in operators, precedence, and associativity (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["precedence", "associativity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A grouped maintenance calculation produces a different total

A billing tool computes a late fee from a count, a rate and a discount flag in one long return statement. Review shows the fee is sometimes calculated with the discount applied to the count instead of the total, and nobody can tell from reading the line which operator runs first. The team needs a rule based explanation they can apply to any mixed expression, plus a rewritten version whose grouping is obvious at a glance during a code review.
## Operator forms, precedence, and associativity
### Three operand shapes

A unary operator takes exactly one operand, as in negating a balance with `-balance` or flipping a flag with `!ready`. A binary operator takes two operands, as in `price*quantity` or `total+tax`. The conditional operator `condition ? first : second` is ternary because it takes three operands, and it is the only ternary operator in the language. The shape matters because it decides where operands can appear. A binary operator needs a value on each side, so `5+` is incomplete, while a unary minus needs only the value to its right. In an exam expression, counting operands is a fast first check: if an operator is written with the wrong number of neighbouring values, the expression is ill formed before any precedence question arises. It also tells you what kind of result to expect, since a unary logical negation yields a bool value of 0 or 1, while a binary arithmetic operator yields a numeric result whose type follows the usual conversions.

The same symbol can play different roles in different positions. The plus sign is unary in `+x` and binary in `x+y`, and the result differs in kind because the binary form combines two values. The ampersand is the address operator when it precedes one operand and the bitwise AND operator when it sits between two integers. Reading an expression therefore starts with position, not with the symbol alone. Code reviewers use the same habit: they check whether each operator has the operands its shape requires, then ask how the whole expression is grouped.

### Precedence decides between different operators

Precedence ranks operators so that a flat expression has one defined grouping. Multiplication, division and remainder bind more tightly than addition and subtraction, so `2+3*4` is grouped as `2+(3*4)` and evaluates to 14. Postfix increment and member access bind very tightly at the top, unary operators sit below them, then the multiplicative group, then the additive group, then shifts, then relational operators, then equality, then the bitwise groups, then logical AND, then logical OR, then the conditional and assignment operators, with the comma operator lowest. You do not need to recite the whole table for most questions. You need the few boundaries that change answers in practice: multiplication before addition, addition before comparison, comparison before bitwise AND, bitwise AND before logical AND, and everything before assignment. A comparison such as `a+1<limit` compares the sum with limit because addition binds tighter than the relational operator.

Precedence also explains classic traps. In `sum==total&mask` the equality test binds tighter than bitwise AND, so the expression groups as `(sum==total)&mask` and the result is a small integer, not a clean flag test. In `flags&mask==0` the comparison again binds tighter than the AND, giving `flags&(mask==0)`. Both look plausible to a quick reader and both are usually wrong for the intended test. The safe professional habit is to parenthesise comparisons that feed bitwise operators and to store an intermediate bool when the intent matters more than brevity.

### Associativity decides between equal operators

When two operators share the same precedence level, associativity fixes the grouping direction. Most binary operators associate from left to right, so `a-b-c` groups as `(a-b)-c` and `a/b/c` groups as `(a/b)/c`. Assignment operators and the conditional operator associate from right to left, so `a=b=c` groups as `a=(b=c)` and a chained conditional groups its alternatives from the right. Unary operators also group from the right, which is why `- -x` with a space or `-(-x)` negates twice. An exam expression often hides the real question inside associativity: `100-20-10` is 70 from left grouping, while a right grouping would give 90, and only the left to right rule matches the language.

Evaluation order and grouping are related but not identical ideas. Precedence and associativity define the parse tree, which fixes the value of a correct expression. The order in which independent subexpressions happen to be evaluated is a separate concern, and code that depends on side effects inside one full expression is fragile. The practical rule is to let precedence build the tree and to avoid hiding two modifications of the same variable in one expression. If a line changes a counter and also tests it, split the line. The rewritten billing return uses named intermediate values for the subtotal and the discounted total, so the tree is visible in the variable names rather than recovered from operator ranks.

## Trace grouping without assuming operand evaluation order

The billing fix replaces one dense return with named steps. The program below keeps the arithmetic small enough to trace by hand, and each printed line isolates one grouping rule so the reader can check the tree against the output.

```cpp
#include <iostream>
int main() {
    int count = 3;
    int rate = 4;
    int discount = 1;
    int flat = 2 + 3 * 4;
    int grouped = (2 + 3) * 4;
    int chain = 100-20-10;
    int fee = count * rate + discount;
    int shown = count * (rate + discount);
    int a = 0;
    int b = 0;
    a = b = 7;
    bool over = fee > 10;
    std::cout << flat << " " << grouped << " " << chain << "\n";
    std::cout << fee << " " << shown << " " << a << " " << b << " " << over << "\n";
    return 0;
}
```

The first printed line separates precedence from parentheses. In `flat` the multiplication binds tighter than the addition, so the result is 2 plus 12, which is 14. In `grouped` the parentheses force the addition first, giving 5 times 4, which is 20. Same operands and same operators, different tree, different value. The third value shows left associativity for subtraction at equal precedence: `100-20-10` is `(100-20)-10`, which is 70, not `100-(20-10)`. Subtraction has no spaces around the minus signs in the code, and that spacing choice is deliberate in this course so that no spaced hyphen can be mistaken for punctuation.

The second printed line applies the same rules to the fee calculation. `fee` multiplies first and then adds the discount once, giving 13, while `shown` adds the discount to the rate before multiplying, giving 15. Neither line is a typo; both are correct evaluations of different trees. The assignment `a=b=7` shows right associativity: the value 7 is assigned to b first, then the resulting value is assigned to a, so both variables hold 7. The final bool shows that `fee>10` is evaluated before it is stored, because the relational operator binds tighter than assignment.

The program prints:

```text
14 20 70
13 15 7 7 1
```

### Comparison table

| Question | Higher or earlier grouping | Practical effect |
| --- | --- | --- |
| `2+3*4` | Multiplication before addition | Result is 14, not 20 |
| `100-20-10` | Left to right at equal precedence | Result is 70, not 90 |
| `a=b=7` | Right to left for assignment | Both variables receive 7 |
| `count*rate+discount` | Product formed before the addition | Discount is added once to the total |

Use the table as a trace pattern: name the tightest operator first, then the next level, rather than reading the line from left to right. If two readings give different values, the table row for that operator family decides the answer.

## Compute the same inputs with two explicitly different groupings

The [Microsoft Learn built-in operator table](https://learn.microsoft.com/en-us/cpp/cpp/cpp-built-in-operators-precedence-and-associativity) places prefix negation above multiplication or division and places those operators above binary addition and subtraction. The fixture uses the same three operands to distinguish grouping from operand values.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    const int pool{24};
    const int reserve{8};
    const int buckets{2};
    const int partial = pool - reserve / buckets;
    const int distribute = (pool - reserve) / buckets;
    const int display = distribute > 0 ? distribute : -distribute;
    assert(partial == 20 && distribute == 8 && display == 8);
    std::cout << partial << ' ' << distribute << ' ' << display << '\n';
}
```

The division inside partial binds before binary subtraction, while the parentheses in distribute make the subtraction the numerator. The final declaration uses the ternary only after the amount has been computed. On its alternate branch the minus sign is a unary operation. The output shows why grammar and policy both need review. Precedence tells the compiler how the operators are grouped. An independent expectation from the change request is what distinguishes a valid computation of twenty from the intended distribution of eight.

```oca-walkthrough
{
  "id": "cpa-l-1-1-flow",
  "platform": "C++ associate programming",
  "mode": "flow",
  "title": "Trace grouping in a capacity expression",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Bind division first"
    },
    {
      "id": "step1",
      "label": "Apply the grouped numerator"
    },
    {
      "id": "step2",
      "label": "Select a display value"
    }
  ],
  "edges": [
    {
      "from": "step0",
      "to": "step1",
      "label": "next"
    },
    {
      "from": "step1",
      "to": "step2",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Bind division first",
      "note": "The ungrouped reserve division produces four before subtraction from the pool.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Apply the grouped numerator",
      "note": "Parentheses make the full pool minus reserve the numerator.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Select a display value",
      "note": "The conditional displays the positive distributed value of eight.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Check the meaning of consecutive operators

- Reading a flat expression strictly from left to right and ignoring that multiplication binds tighter than addition.
- Assuming subtraction and division group from the right because assignment groups from the right.
- Omitting parentheses around a comparison that feeds a bitwise operator, which reverses the intended test.
- Reading `a=-b` as subtraction when the minus sign is unary negation applied to one operand.
- Hiding a counter change and a test of that counter in one expression, then guessing the order from the layout.

## Read unary, binary, and conditional expressions for the exam

- Trace a mixed arithmetic expression by precedence levels before assigning any value.
- Decide whether equal precedence operators group from the left or from the right.
- Distinguish a unary use of plus, minus, ampersand or star from the binary use of the same symbol.
- Recognise that assignment and the conditional operator associate from right to left.
- Predict the effect of parentheses on the parse tree of a short expression.

## Verify syntax grouping against known results

- An operator value depends on its operands and on the grouping fixed by precedence and associativity.
- Unary operators act on one operand, binary operators on two, and the ternary operator on three.
- Postfix and prefix forms have different result values even when the final variable value is the same.
- Parentheses and clear intermediate variables remove ambiguity better than memorised tables alone.
- Assignment and the conditional operator group from right to left.
