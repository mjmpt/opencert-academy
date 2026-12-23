---
id: jf-l-5.3
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-5.3, j8f-5.5, j8f-5.6]
lang: en
title: "Relational, conditional, and ternary operators"
summary: "How Java compares values with relational operators, evaluates && and || with short-circuiting, chooses values with ?:, and orders operations using precedence and parentheses."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/op2.html
    title: "Equality, Relational, and Conditional Operators (Oracle)"
    checked: 2026-12-23
    expect: ["equality and relational operators", "second operand is evaluated only", "ternary operator"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/operators.html
    title: "Operators (Oracle)"
    checked: 2026-12-23
    expect: ["higher precedence are evaluated before", "right to left"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/expressions.html
    title: "Expressions, Statements, and Blocks (Oracle)"
    checked: 2026-12-23
    expect: ["evaluates to a single value", "balanced parenthesis"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A guarded comparison decides whether to inspect a count

During a code review on an order checkout service, a junior developer submits a pull request with two bugs in the discount rule. The ticket asks for free shipping when a buyer either holds a VIP badge or carries a promo pass, provided the account is not blocked. The junior developer writes `isVip || hasPass && !isBlocked` without parentheses. On a blocked VIP account, the condition still evaluates to `true`, so blocked buyers receive free shipping. On the next line, a coupon check writes `if (couponCount = 0)` instead of `==`, which fails to compile because an assignment to an `int` does not produce a `boolean`. Lesson 5.1 covered arithmetic, increment, and compound assignment operators. This lesson explains how relational operators compare values, how `&&` and `||` short-circuit, how the `?:` operator picks between two expressions, and how Java's precedence table governs compound expressions.

## Relational tests, short-circuit logic, and ternary selection

### Equality and relational operators compare primitive values

The equality and relational operators test how one operand relates to another and evaluate to a `boolean` result (`true` or `false`). Java provides six comparison operators for primitive values:

- `==` tests whether two values are equal.
- `!=` tests whether two values are not equal.
- `>` tests whether the left value is strictly greater than the right value.
- `>=` tests whether the left value is greater than or equal to the right value.
- `<` tests whether the left value is strictly less than the right value.
- `<=` tests whether the left value is less than or equal to the right value.

Always use `==` rather than `=` when testing whether two primitive values are equal. The single `=` is the assignment operator, which stores a value into a variable and evaluates to the assigned value. For `int` variables, `if (count = 5)` fails to compile because `5` is not a `boolean`. Worse, for `boolean` variables, `if (isActive = true)` compiles cleanly, overwrites `isActive` with `true`, and always enters the branch.

```java
int items = 4;
int limit = 4;
boolean exactMatch = (items == limit);
boolean underLimit = (items < limit);
boolean atLeastLimit = (items >= limit);
```

In this snippet, `exactMatch` is `true`, `underLimit` is `false`, and `atLeastLimit` is `true`. Note that `==` and `!=` work on all primitive types including `boolean`, whereas `<`, `<=`, `>`, and `>=` work on numeric types (and `char`, which widens to `int`), not on `boolean`.

### Conditional operators && and || short-circuit

The `&&` (Conditional-AND) and `||` (Conditional-OR) operators combine two `boolean` expressions into a single `boolean` result. `a && b` is `true` only when both `a` and `b` are `true`. `a || b` is `true` when at least one of `a` or `b` is `true`.

Both operators use **short-circuiting behavior**. Java evaluates the left operand first, and the second operand is evaluated only if needed to determine the final result:

- With `left && right`, if `left` is `false`, the whole expression must be `false`, so Java skips `right`.
- With `left || right`, if `left` is `true`, the whole expression must be `true`, so Java skips `right`.

Short-circuiting protects against runtime errors and avoids wasted work. A common guard checks a divisor before dividing:

```java
int count = 0;
int total = 100;
boolean validAverage = (count > 0) && (total / count >= 20);
```

Because `count > 0` evaluates to `false`, Java never evaluates `total / count >= 20`, avoiding an `ArithmeticException` from division by zero. Notice the difference from the bitwise operators `&` and `|` when applied to `boolean` operands: `&` and `|` always evaluate both sides, whereas `&&` and `||` stop as soon as the outcome is certain.

### The ternary operator ?: chooses between two values

Java includes one ternary operator, `?:`, because it takes three operands. It acts as a compact expression form of `if-then-else` and evaluates to a single value:

```java
int orderTotal = 120;
int shippingFee = (orderTotal >= 100) ? 0 : 15;
```

Read `condition ? valueIfTrue : valueIfFalse` as: if `condition` is `true`, the whole expression evaluates to `valueIfTrue`; otherwise, it evaluates to `valueIfFalse`. Only the chosen branch is evaluated at runtime. Because `orderTotal >= 100` is `true`, `shippingFee` receives `0`, and `15` is never used.

Unlike an `if-then-else` statement, `?:` is an expression, so you can pass it directly to a method or assign it to a variable. Keep the two result expressions compatible in type and free of side effects such as assignments or increments. If a branch needs multiple statements, use a regular `if-then-else` block for clarity.

### Operator precedence and parentheses

When an expression combines several operators without parentheses, Java applies its precedence table. Operators with higher precedence are evaluated before operators with lower precedence. When two binary operators share the same precedence level, Java evaluates them from left to right, except for assignment operators (`=`, `+=`, and so on), which associate from right to left.

| Precedence group | Operators | Associativity |
|---|---|---|
| Postfix and unary | `expr++`, `expr--`, `++expr`, `--expr`, `!`, `+`, `-` | Right to left (unary) |
| Multiplicative and additive | `*`, `/`, `%`, then `+`, `-` | Left to right |
| Relational and equality | `<`, `>`, `<=`, `>=`, `instanceof`, then `==`, `!=` | Left to right |
| Conditional AND and OR | `&&`, then `||` | Left to right |
| Ternary and assignment | `?:`, then `=`, `+=`, `-=`, `*=`, `/=`, `%=` | Right to left |

This table explains the code review bug. Because `&&` sits above `||`, `isVip || hasPass && !isBlocked` is grouped by the compiler as `isVip || (hasPass && !isBlocked)`. When `isVip` is `true` and `isBlocked` is `true`, the left side of `||` is `true`, so Java short-circuits and returns `true` without checking `!isBlocked`. Adding balanced parentheses fixes the grouping:

```java
boolean isVip = true;
boolean hasPass = false;
boolean isBlocked = true;
boolean freeShipping = (isVip || hasPass) && !isBlocked;
```

Balanced parentheses `(` and `)` force Java to evaluate `isVip || hasPass` first (`true`), then combine it with `!isBlocked` (`false`), yielding `false`. Use parentheses whenever an expression mixes `&&` with `||`, or mixes arithmetic with comparisons, even when the default precedence already matches your intent. Explicit grouping makes compound expressions unambiguous for readers and safer during future edits.

## Observe branch decisions and whether the right operand ran

The team fixes the checkout discount logic and builds a small verification driver in `Main.java`. The program tests relational comparisons, confirms with a helper method that `&&` and `||` skip their right-hand operand when short-circuiting, guards against division by zero, picks a shipping tier with `?:`, and compares grouped versus ungrouped expressions.

```java
public class Main {
    static boolean isMemberBonus(boolean flag) {
        System.out.println("  evaluated right-hand side");
        return flag;
    }

    public static void main(String[] args) {
        int items = 4;
        int minItems = 3;
        int totalCost = 120;
        int count = 0;

        System.out.println("items == minItems: " + (items == minItems));
        System.out.println("items != minItems: " + (items != minItems));
        System.out.println("items >= minItems: " + (items >= minItems));
        System.out.println("totalCost < 150: " + (totalCost < 150));

        System.out.println("Short-circuit && (left is false):");
        boolean skipAnd = (items < minItems) && isMemberBonus(true);
        System.out.println("  result: " + skipAnd);

        System.out.println("Short-circuit || (left is true):");
        boolean skipOr = (items >= minItems) || isMemberBonus(false);
        System.out.println("  result: " + skipOr);

        boolean safeAverage = (count > 0) && (totalCost / count >= 20);
        System.out.println("Safe guard avoids / by zero: " + safeAverage);

        int fee = (totalCost >= 100) ? 0 : 15;
        String tier = (items >= 5) ? "Bulk" : "Standard";
        System.out.println("Shipping fee: " + fee + ", Tier: " + tier);

        boolean isVip = true;
        boolean hasPass = false;
        boolean isBlocked = true;

        boolean withoutParens = isVip || hasPass && !isBlocked;
        boolean withParens = (isVip || hasPass) && !isBlocked;
        System.out.println("Without parentheses (&& beats ||): " + withoutParens);
        System.out.println("With parentheses ((||) before &&): " + withParens);

        int precedenceMath = 10 + 4 * 3;
        int groupedMath = (10 + 4) * 3;
        System.out.println("10 + 4 * 3 = " + precedenceMath);
        System.out.println("(10 + 4) * 3 = " + groupedMath);
    }
}
```

Compiling and running `Main` produces the following output:

```text
items == minItems: false
items != minItems: true
items >= minItems: true
totalCost < 150: true
Short-circuit && (left is false):
  result: false
Short-circuit || (left is true):
  result: true
Safe guard avoids / by zero: false
Shipping fee: 0, Tier: Standard
Without parentheses (&& beats ||): true
With parentheses ((||) before &&): false
10 + 4 * 3 = 22
(10 + 4) * 3 = 42
```

Notice that `"  evaluated right-hand side"` never prints in either short-circuit check because the left operand alone decides the result. The `withoutParens` line prints `true` while `withParens` prints `false`, proving why explicit parentheses resolved the ticket.

## Verify safe short-circuit evaluation on a zero count

Oracle's [Equality, Relational, and Conditional Operators tutorial](https://docs.oracle.com/javase/tutorial/java/nutsandbolts/op2.html) demonstrates conditional AND and the ternary operator. The sample reports a guarded number and then selects a text result.

```java
final class ConditionProbe {
    private static String label(int count) {
        return count != 0 && 12 / count > 3 ? "review" : "hold";
    }

    public static void main(String[] args) {
        if (!"hold".equals(label(0))
                || !"review".equals(label(2))
                || !"hold".equals(label(4))) {
            throw new AssertionError("condition");
        }
        System.out.println(label(0) + " " + label(2) + " " + label(4));
    }
}
```

With a zero count, the false left operand skips the division. With two, the right operand is true and chooses review. With four, the right operand is evaluated and is false because three does not exceed three. The two hold results have different control-flow traces, so keep both tests. Replacing the short-circuit AND with the non-short-circuit Boolean operator would attempt the division even for zero. Native testing verifies the behavior that a source comparison alone cannot establish.

```oca-walkthrough
{
  "id": "jf-l-5-3-flow",
  "platform": "Java SE 8 foundations",
  "mode": "flow",
  "title": "Trace a guarded conditional expression",
  "caption": "Illustrative trace of the Java example verified with a native JDK.",
  "trademark": "Java and Oracle are registered trademarks of Oracle and its affiliates.",
  "nodes": [
    {
      "id": "step0",
      "label": "Validate the count"
    },
    {
      "id": "step1",
      "label": "Evaluate a valid count"
    },
    {
      "id": "step2",
      "label": "Choose the text result"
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
      "label": "Validate the count",
      "note": "The count of zero makes the left operand false, so division is skipped.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Evaluate a valid count",
      "note": "A positive fixture evaluates the quotient and the comparison.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Choose the text result",
      "note": "The ternary chooses review only when the full conditional expression is true.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Group mixed conditions by their intended policy

- **Writing `=` instead of `==` in a condition.** For numeric variables, `if (x = 5)` causes a compile error; for `boolean` variables, `if (flag = true)` compiles, mutates `flag`, and always evaluates to `true`.
- **Mixing `&&` and `||` without parentheses.** Because `&&` has higher precedence than `||`, `a || b && c` binds as `a || (b && c)` rather than `(a || b) && c`.
- **Relying on side effects in the right operand of `&&` or `||`.** Short-circuiting skips the second operand whenever the first decides the outcome, so a method call or `i++` on the right side might not run.
- **Chaining relational operators like math notation.** Expressions such as `1 <= x <= 10` do not compile in Java because `1 <= x` yields a `boolean`, which cannot be compared to `10`; write `(1 <= x) && (x <= 10)`.
- **Nesting or mis-typing ternary expressions.** Writing `?:` with incompatible branch types or without a colon causes compile errors, and nested `?:` expressions quickly become hard to read.

## Trace conditional operators for the exam

- Predict the exact boolean result of expressions using `==`, `!=`, `>`, `>=`, `<`, and `<=`, including spotting `=` used by mistake in a `boolean` condition.
- Trace side effects (such as `i++` or helper calls) on the right side of `&&` and `||` when the left operand already determines the result.
- Evaluate `?:` expressions, including nested ternary expressions and cases where only one branch is executed.
- Determine the evaluation order of mixed arithmetic, unary, relational, logical, and assignment operators using Java's precedence rules and parentheses.

## Check the result and skipped work independently

- Relational operators (`==`, `!=`, `>`, `>=`, `<`, `<=`) compare primitive operands and return a `boolean`.
- `&&` and `||` short-circuit: the right operand is evaluated only when the left operand does not settle the result.
- The ternary operator `condition ? expr1 : expr2` evaluates `condition` and returns the value of whichever branch matches.
- Precedence determines grouping when parentheses are omitted: unary runs before multiplicative, multiplicative before additive, relational before equality, `&&` before `||`, and `?:` before assignment.
- Equal-precedence binary operators evaluate left to right, while unary, ternary, and assignment operators associate right to left; balanced parentheses override precedence and clarify intent.
