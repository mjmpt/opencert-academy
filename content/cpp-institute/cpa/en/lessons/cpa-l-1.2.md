---
id: cpa-l-1.2
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-1.2]
lang: en
title: "Arithmetic, relational, logical and short-circuit operators"
summary: "Integer division truncates toward zero and the remainder operator follows the dividend sign. Relational and equality operators yield bool values and bind looser than arithmetic operators. Logical AND and logical OR short-circuit, so the right operand runs only when needed. Compound assignment forms combine an operation with a store and evaluate the left operand once in intent. Side effects belong in their own statements when the tested value would become ambiguous."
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
## A ratio check must handle zero available samples

A stock check decides whether a reorder is needed, but the reorder line sometimes runs for discontinued items and sometimes crashes on a zero divisor in a diagnostic expression. The condition mixes a quantity test, a status flag and a division used as a guard. The support engineer must explain which tests run, in which order, and which parts never run, then rewrite the condition so the guard protects every later test.
## Arithmetic, comparisons, and short-circuit conditions
### Arithmetic operators and integer behaviour

The arithmetic family covers addition, subtraction, multiplication, division and remainder for built in numeric types. With two integers, division truncates toward zero, so `7/2` is 3 and `-7/2` is `-3`, with no rounding toward negative infinity. The remainder operator `%` then gives the part left after that truncated division, so `7%2` is 1 and `-7%2` is `-1` because the sign follows the dividend. Division by zero with integers is undefined behaviour, not a large result, so a guard must run before any division that uses a variable divisor. When one operand is floating point, the division is floating point division and the remainder operator does not apply to floating operands. A cast or a floating literal changes the whole operation, which is why `9/2` and `9.0/2` produce different kinds of answers.

Arithmetic also interacts with the usual conversions. Two small integer values are promoted before many operations, and a floating operand pulls an integer operand into floating point arithmetic. The result type is decided by the operand types after those conversions, not by the type of the variable that will store the result. Assigning `9/2` to a double stores 4, because the integer division already happened. Reordering such expressions is a common exam trap, and the fix is to convert the operand before the operation when a fractional result is intended.

### Relational, equality and logical operators

Relational operators compare two values and yield bool: less than, greater than, less than or equal, and greater than or equal. Equality operators test for equal or not equal values and also yield bool. Chained comparisons do not mean what they mean in mathematics. The expression `0<=x<10` groups as `(0<=x)<10`, where the first comparison yields true or false, converts to 1 or 0, and is then compared with 10, so almost every value passes. Correct code writes both tests and joins them with logical AND. Logical negation with `!` turns a bool value into its opposite and yields 1 for false and 0 for true when printed without boolalpha. Equality binds tighter than bitwise AND and looser than relational operators, which is another reason to parenthesise flag tests.

Logical AND `&&` and logical OR `||` combine two bool expressions. Their precedence sits below equality and below the bitwise groups, so a plain condition such as `count>0&&ready` evaluates the comparison first and then combines the flags. Mixing `&` with `&&` changes both the type of the result and the evaluation rule. The single ampersand on integers is bitwise AND and always examines both operands as bit patterns. The double ampersand on conditions is logical AND, yields a bool, and may skip the right operand entirely. Exam items exploit that symbol level difference directly.

### Short-circuit evaluation as a guard

Short-circuit evaluation means the right operand of `&&` runs only when the left operand is true, and the right operand of `||` runs only when the left operand is false. The left operand always runs first. This makes the idiom `denominator!=0&&total/denominator>2` safe, because the division is reached only after the guard has passed. Reversing the order destroys the protection. Short-circuiting also skips side effects on the right, so a function call placed there runs conditionally. That behaviour is useful for guards and for optional work, but it is a defect when the right operand was expected to update a counter on every pass. A reviewer should ask whether skipped work is intended before accepting the expression.

Because the left operand runs first, order inside a compound condition is part of the logic. Put cheap and protective tests first, then tests that assume earlier tests passed. In a reorder condition, the active flag and the nonzero divisor checks belong before any division or indexing that depends on them. The rewritten condition in the practice program prints the guard result without performing the dangerous division, and the trace shows the right operand of a false AND being skipped. That trace, not intuition about symbols, is what predicts the printed values.

## Trace divide-by-zero prevention and a true result

The sample program separates three ideas that are often merged by mistake: integer division and remainder, chained comparison behaviour, and a guarded division that short-circuit evaluation makes safe.

```cpp
#include <iostream>
int main() {
    int total = 7;
    int denom = 2;
    int q = total / denom;
    int r = total % denom;
    int negQ = -7 / 2;
    int negR = -7 % 2;
    bool chained = (0 <= 5 < 10);
    bool proper = (0 <= 5 && 5 < 10);
    bool guard = (denom != 0 && total / denom > 2);
    bool blocked = (denom == 0 && total / denom > 2);
    std::cout << q << " " << r << " " << negQ << " " << negR << "\n";
    std::cout << chained << " " << proper << " " << guard << "\n";
    std::cout << blocked << "\n";
    return 0;
}
```

The first printed line shows integer arithmetic exactly. Seven divided by two truncates to 3 with remainder 1. Negative seven divided by two truncates toward zero to `-3`, and the remainder takes the sign of the dividend, giving `-1`. Those two values satisfy the identity that dividend equals quotient times divisor plus remainder, with truncation toward zero. A learner who expects floor division would predict `-4` and `1`, and that prediction is the distractor the exam is built around.

The second line contrasts the chained comparison with the proper joined test. `0<=5<10` first evaluates `0<=5` to true, converts true to 1, and then tests `1<10`, which is also true, so the chained form prints 1 here but for the wrong reason and would accept values far outside the intended range. The proper form joins two bool tests with logical AND and prints 1 for a sound reason. The guard test prints 1 because the divisor is nonzero and the quotient test passes. The blocked line is the important safety trace: the left test is false, so short-circuit evaluation skips the division entirely and the result is 0 with no division by zero. Reversing that guard order would remove the protection.

The program prints:

```text
3 1 -3 -1
1 1 1
0
```

### Comparison table

| Pattern | What runs | Result kind |
| --- | --- | --- |
| `a&&b` with a false | Right operand is skipped | Bool false |
| `a||b` with a true | Right operand is skipped | Bool true |
| `x&y` on integers | Both bit patterns are combined | Integer result |
| `7/2` | Truncated integer division | Value 3 |
| `-7%2` | Remainder follows dividend sign | Value -1 |

Read each row as a lab result rather than a slogan. If a condition contains both a guard and a guarded operation, the leftmost position must hold the guard, and the joining operator must be the logical form that can skip work.

## Check the left operand before computing a dependent quotient

The [Microsoft Learn logical AND reference](https://learn.microsoft.com/en-us/cpp/cpp/logical-and-operator-amp-amp) defines short-circuit execution for built-in operands. The [multiplicative operator reference](https://learn.microsoft.com/en-us/cpp/cpp/multiplicative-operators-and-the-modulus-operator) distinguishes quotient and remainder. The sample combines both in a diagnostic count check.

```cpp
#include <cassert>
#include <iostream>

bool exceeds(int count, int total, int& evaluations)
{
    return count != 0 && (++evaluations, total / count >= 5);
}

int main()
{
    int evaluations{0};
    assert(!exceeds(0, 20, evaluations));
    assert(evaluations == 0);
    assert(exceeds(4, 20, evaluations));
    assert(!exceeds(6, 20, evaluations));
    assert(evaluations == 2);
    std::cout << evaluations << '\n';
}
```

The parenthesized comma expression increments the test trace and then yields the comparison result. Skipping the right operand leaves the trace unchanged when the count is zero. The other cases both evaluate the quotient even though their Boolean results differ. This is native evidence of sequencing, not just of the final result. For a service function choose a domain check that also accounts for invalid negative counts if the input contract disallows them. A zero guard addresses only the division precondition in this fixture.

## Keep prerequisite checks before dependent operands

- Writing `0<=x<10` and expecting a mathematical interval test instead of two joined comparisons.
- Placing a division before its nonzero guard in the same logical AND expression.
- Using single `&` or `|` where a bool result with short-circuit behaviour was intended.
- Expecting `-7/2` to round down to `-4` instead of truncating toward zero to `-3`.
- Assigning an integer division result to a double and expecting the fraction to appear.
- Putting a required counter update on the right of `&&` and then missing updates when the left test fails.

## Predict built-in logical results for the exam

- Trace integer division and remainder with negative operands using truncation toward zero.
- Decide which operand runs under short-circuit evaluation for each truth pattern.
- Spot the chained comparison trap and rewrite it as two tests joined by logical AND.
- Distinguish bitwise operators that yield integers from logical operators that yield bool.
- Place a guard before the operation it protects inside one compound condition.

## Test guarded, false, and true branches

- Integer division truncates toward zero and the remainder operator follows the dividend sign.
- Relational and equality operators yield bool values and bind looser than arithmetic operators.
- Logical AND and logical OR short-circuit, so the right operand runs only when needed.
- Compound assignment forms combine an operation with a store and evaluate the left operand once in intent.
- Side effects belong in their own statements when the tested value would become ambiguous.
