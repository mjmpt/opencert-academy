---
id: jf-l-5.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-5.1, j8f-5.2, j8f-5.4]
lang: en
title: "Arithmetic operators and increment"
summary: "The five arithmetic operators, the remainder operator, prefix and postfix increment, compound assignment, and the precedence that decides which part of an expression runs first."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/operators.html
    title: "Operators (Oracle)"
    checked: 2026-12-23
    expect: ["special symbols that perform specific operations", "have equal precedence", "evaluated from left to right"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/op1.html
    title: "Assignment, Arithmetic, and Unary Operators (Oracle)"
    checked: 2026-12-23
    expect: ["returns the remainder as its result", "create compound assignments", "evaluates to the incremented value", "evaluates to the original value", "require only one operand"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/expressions.html
    title: "Expressions, Statements, and Blocks (Oracle)"
    checked: 2026-12-23
    expect: ["evaluates to a single value", "has a higher precedence than", "indicate with parentheses"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A batch report confuses truncation with the leftover count

A code review of a billing class. Lena writes the total in a loop and uses `total = total + 1` in one place and `total++` in another. A colleague asks which form to keep, and her answer is that both do the same job as a statement but not the same job as an expression. The reviewer then finds two real bugs in the same file: an average computed with `/` on two `int` values, and a line that reads `x = x * 2;` where the team style asks for the compound form.

The fixes are small. The reasons are precedence and promotion, and both of those come back in the lessons that follow.

## Arithmetic, increment, and assignment forms

### The arithmetic operators

Operators are special symbols that perform specific operations on one, two, or three operands, and then return a result. The arithmetic operators are the five you use for numbers: `+` for addition, `-` for subtraction, `*` for multiplication, `/` for division and `%` for the remainder. The `+` operator also concatenates strings, which is the one case where it does not add anything.

### The remainder operator

The `%` operator divides one operand by another and returns the remainder as its result. It is the operator you reach for when you need to know whether a number is even, or to wrap a value into a fixed range, for example a minute of the hour or a slot of a wheel. `10 % 3` is 1 and `10 % 2` is 0.

### Prefix and postfix

The increment and decrement operators add or remove one. They belong to the group of unary operators, and the unary operators require only one operand; the others are the unary plus, which indicates a positive value, the unary minus, which negates an expression, and the logical complement, which inverts the value of a boolean. The two forms of increment differ in the value they produce. The prefix version, `++result`, evaluates to the incremented value. The postfix version, `result++`, evaluates to the original value. In both forms the variable itself ends up one higher afterwards, so the difference only shows when the expression uses the value of the operator, as in a print statement or in an argument.

### Compound assignment

The simple assignment operator assigns the value on its right to the operand on its left, as in `total = 0;`. You can also combine the arithmetic operators with the simple assignment operator to create compound assignments. `total += 5;` does the same job as `total = total + 5;`, and the same holds for `-=`, `*=`, `/=` and `%=`. The assignment operators are evaluated right to left, so in `a = b = 0;` the assignment to `b` runs first.

### Expressions and precedence

An expression is a construct that evaluates to a single value. When an expression mixes operators, precedence decides which part runs first: the closer an operator appears to the top of the precedence table, the higher its precedence, and operators with higher precedence are evaluated before operators with relatively lower precedence. The multiplicative operators have a higher precedence than the additive operators, so `2 + 3 * 4` is 14. Operators on the same line have equal precedence, and all binary operators except for the assignment operators are evaluated from left to right. Where the meaning is not obvious, indicate with parentheses which operators should be evaluated first; `(2 + 3) * 4` is 20.

### The operators on one page

| Operator | Name | Example | Value |
| --- | --- | --- | --- |
| `+` | addition | `4 + 3` | 7 |
| `-` | subtraction | `9-4` | 5 |
| `*` | multiplication | `3 * 4` | 12 |
| `/` | division | `7 / 2` | 3, because both operands are int |
| `%` | remainder | `10 % 3` | 1 |
| `+=` | compound assignment | `total = 10; total += 5` | 15 |
| `++x` | prefix increment | `x = 3; ++x` | 4, and x is 4 |
| `x++` | postfix increment | `x = 3; x++` | 3, and x is 4 |

## Trace counting and remainder under a known capacity

Lena rewrites the billing loop, and the program below walks through every operator in one run, so the team can compare the forms side by side.

```java
public class Main {
    public static void main(String[] args) {
        int result = 1 + 2;
        System.out.println("plus " + result);
        result = result * 2;
        System.out.println("times " + result);
        result = result / 4;
        System.out.println("divided " + result);
        result = result + 9;
        System.out.println("plus again " + result);
        result = result % 7;
        System.out.println("remainder " + result);

        // Compound assignment does the same job with one operator.
        int total = 10;
        total += 5;
        System.out.println("compound plus " + total);
        total -= 3;
        System.out.println("compound minus " + total);
        total *= 2;
        System.out.println("compound times " + total);
        total /= 4;
        System.out.println("compound divided " + total);
        total %= 4;
        System.out.println("compound remainder " + total);

        // Prefix and postfix increment do not return the same value.
        int i = 3;
        System.out.println("postfix value " + i++);
        System.out.println("after postfix " + i);
        System.out.println("prefix value " + ++i);
        System.out.println("after prefix " + i);

        // Precedence: multiplication is evaluated before addition.
        int mixed = 2 + 3 * 4;
        System.out.println("mixed " + mixed);
        int grouped = (2 + 3) * 4;
        System.out.println("grouped " + grouped);
    }
}
```

The program prints:

```text
plus 3
times 6
divided 1
plus again 10
remainder 3
compound plus 15
compound minus 12
compound times 24
compound divided 6
compound remainder 2
postfix value 3
after postfix 4
prefix value 5
after prefix 5
mixed 14
grouped 20
```

The first block is the plain form: `1 + 2` is 3, times 2 is 6, divided by 4 is 1 because both operands are ints and the fraction is dropped, plus 9 is 10, and `10 % 7` is 3. The second block repeats the same five operations with compound assignment and reaches the same values with one operator each. The third block is the one that matters: `i++` printed 3 and left `i` at 4, while `++i` evaluated to 5 and left `i` at 5. The last two lines show precedence: `2 + 3 * 4` is 14 because multiplication runs first, and `(2 + 3) * 4` is 20 because the parentheses change the order.

## Verify the whole-row count and the remaining units

Oracle's [Arithmetic and Unary Operators tutorial](https://docs.oracle.com/javase/tutorial/java/nutsandbolts/op1.html) shows a chain of arithmetic assignments and illustrates the difference between preincrement and postincrement. Adapt those operations to a sample report that fits six records per block.

```java
final class ArithmeticProbe {
    public static void main(String[] args) {
        int records = 17;
        int perBlock = 6;
        int fullBlocks = records / perBlock;
        int remaining = records % perBlock;
        int nextId = 3;
        int first = nextId++;
        int second = ++nextId;
        if (fullBlocks != 2 || remaining != 5 || first != 3 || second != 5) {
            throw new AssertionError("arithmetic");
        }
        System.out.println(fullBlocks + " " + remaining + " " + nextId);
    }
}
```

The division yields two full blocks, and the remainder is five. The postincrement produces the old value three for first and stores four into nextId. The preincrement raises nextId to five before producing the value assigned to second. The output is `2 5 5`. Test an exact multiple such as 18 to check that the remainder reaches zero while the quotient increases. For a real allocator whose size is input, reject a zero block size before division. Invalid integers can still fit the storage type, so the caller's validation and Java's arithmetic rules belong in different tests.

## Check operand types and compound assignment effects

- **Assuming `i++` and `++i` are interchangeable.** As a statement both add one, but as an expression they produce different values, and that is where the bug hides.
- **Dividing two ints.** `7 / 2` is 3; make one operand a floating point value if you need the fraction.
- **Reading `%` as a division.** It returns the remainder of the division, so `10 % 3` is 1 and not 3.33.
- **Relying on precedence you had to remember.** Write the parentheses; the tutorial recommends indicating with parentheses which operators should be evaluated first.
- **Chaining assignments without thinking.** `a = b = 0;` works because assignment is evaluated right to left, but it hides two steps in one line.
- **Using `+` for two different jobs.** `"total " + 1` prints `total 1` while `1 + 2` prints 3, so read the operand types before you read the symbol.

## Solve arithmetic and increment traces for the exam

- Know the five arithmetic operators and what `%` returns.
- Know the difference between prefix and postfix increment and decrement.
- Know the compound assignment forms and what `x += 1` means.
- Know that the multiplicative operators have a higher precedence than the additive operators.
- Know that binary operators are evaluated from left to right and assignment operators from right to left.

## Test neighboring capacities and the returned value

- Operators are symbols that perform specific operations on operands, and the arithmetic ones are `+`, `-`, `*`, `/` and `%`.
- `%` returns the remainder of a division as its result.
- Prefix increment evaluates to the incremented value and postfix increment to the original value.
- Compound assignment combines the operator with `=`, and the assignment operators are evaluated right to left.
- Precedence decides the order of an expression, and parentheses make that order explicit.
