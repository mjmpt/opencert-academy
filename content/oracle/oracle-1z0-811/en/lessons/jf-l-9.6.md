---
id: jf-l-9.6
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-9.6]
lang: en
title: "Controlling loops with break, continue, and return"
summary: "How unlabeled and labeled break and continue alter loop execution, and how return exits an entire method."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/branch.html
    title: "Branching Statements (Oracle)"
    checked: 2026-12-23
    expect: ["terminates the innermost", "terminates an outer statement", "skips the current iteration", "exits from the current method"]
  - url: https://docs.oracle.com/javase/specs/jls/se8/html/jls-14.html
    title: "Java SE 8 Language Specification, Chapter 14 (Oracle)"
    checked: 2026-12-23
    expect: ["The break Statement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A nested scan stops one level earlier than intended

You are debugging a data-import tool that scans a two-dimensional grid of batch codes. One helper method is supposed to stop scanning the entire grid as soon as it finds a sentinel value `-1`, yet it uses an unlabeled `break` inside the inner loop and keeps scanning the remaining rows. A second helper counts valid items while skipping negative numbers, and a developer asks whether `continue` exits the loop or skips only the current pass. Java provides three branching statements (`break`, `continue`, and `return`), along with optional labels for nested loops, to control exactly how far execution jumps.

## Control transfers through break, continue, and return

### The break statement (unlabeled and labeled)

The `break` statement has two forms: unlabeled and labeled. You use an unlabeled `break` inside a `switch` statement or inside a `for`, `while`, or `do-while` loop. It immediately terminates the innermost enclosing `switch`, `for`, `while`, or `do-while` statement, and control flow transfers to the statement immediately following that terminated construct.

```java
int[] values = {10, 25, 12, 40};
for (int i = 0; i < values.length; i++) {
    if (values[i] == 12) {
        System.out.println("Found 12 at index " + i);
        break;
    }
}
```

When loops are nested inside other loops, an unlabeled `break` stops only the inner loop; the outer loop continues to its next iteration. To exit an outer loop directly, place a label (an identifier followed by a colon, such as `search:`) right before the outer loop statement and write `break search;`.

A labeled `break` terminates the labeled statement itself; it does not transfer control back to the label to restart the loop. Control transfers to the first statement immediately after the labeled statement.

### The continue statement (unlabeled and labeled)

The `continue` statement skips the current iteration of a `for`, `while`, or `do-while` loop without terminating the loop. The unlabeled form skips any remaining statements in the innermost loop body and jumps to the end of that loop's body to evaluate the boolean expression that controls the next iteration.

Pay special attention to `for` loops: when `continue` executes in a `for` loop, the `for` loop's increment expression still runs before the termination condition is checked. In a `while` or `do-while` loop, `continue` jumps straight to the boolean condition test, so any manual counter update placed after `continue` would be skipped.

```java
for (int i = 0; i < 5; i++) {
    if (i == 2) {
        continue;
    }
    System.out.println(i);
}
```

This loop prints `0`, `1`, `3`, and `4`, skipping `2`.

Just like `break`, `continue` also has a labeled form. A labeled `continue` (for example, `continue outerLoop;`) skips the rest of the current iteration of the outer loop marked with `outerLoop` and advances that outer loop to its next iteration (running the outer `for` loop's increment expression first, then testing its termination condition).

### The return statement

The third branching statement is `return`. Whereas `break` exits a loop or `switch` and keeps running the rest of the method, `return` exits from the current method immediately, and control flow returns to where the method was invoked.

The `return` statement has two forms:

1. **Returning a value**: `return expression;` calculates the value and exits a non-`void` method. The data type of the returned value must match (or be assignable to) the method's declared return type.
2. **Returning without a value**: `return;` exits a method declared `void`. Using `return;` inside a `void` method is useful for an early exit when a precondition is not met, and trying to return a value from a `void` method causes a compile error.

### Comparing Java branching statements

| Statement | Scope affected | Where control goes next | Valid contexts |
|---|---|---|---|
| `break;` | Innermost `switch` or loop | First statement after that `switch` or loop | `switch`, `for`, `while`, `do-while` |
| `break label;` | Statement marked by `label` | First statement after the labeled statement | Labeled statement or loop enclosing the `break` |
| `continue;` | Current pass of innermost loop | Increment (in `for`) then condition test of inner loop | `for`, `while`, `do-while` |
| `continue label;` | Current pass of loop marked by `label` | Increment (in `for`) then condition test of outer labeled loop | Nested `for`, `while`, `do-while` |
| `return;` / `return val;` | Entire enclosing method | Back to the caller of the method | Any method (or constructor with `return;`) |

## Count visits around nested-loop control statements

The complete program below demonstrates all five forms: an unlabeled `break` on a 1D array, a `return` inside a search helper, a labeled `break searchGrid;` exiting nested loops on a 2D array, both unlabeled `continue` and labeled `continue rowLoop;` summing valid even numbers, and `return;` exiting a `void` helper early.

```java
public class Main {
    public static void main(String[] args) {
        int[] batchIds = {104, 109, 115, 122};
        int firstOver110 = -1;
        for (int i = 0; i < batchIds.length; i++) {
            if (batchIds[i] > 110) {
                firstOver110 = batchIds[i];
                break;
            }
        }
        System.out.println("First ID over 110: " + firstOver110);

        int foundIndex = findFirstId(batchIds, 115);
        System.out.println("First match index: " + foundIndex);

        int[][] grid = {
            {12, 45, 78},
            {90, -1, 33},
            {50, 60, 70}
        };

        int targetRow = -1;
        int targetCol = -1;
        searchGrid:
        for (int r = 0; r < grid.length; r++) {
            for (int c = 0; c < grid[r].length; c++) {
                if (grid[r][c] == -1) {
                    targetRow = r;
                    targetCol = c;
                    break searchGrid;
                }
            }
        }
        System.out.println("Sentinel at: " + targetRow + ", " + targetCol);

        int validSum = 0;
        rowLoop:
        for (int r = 0; r < grid.length; r++) {
            for (int c = 0; c < grid[r].length; c++) {
                if (grid[r][c] < 0) {
                    System.out.println("Skipping rest of row " + r);
                    continue rowLoop;
                }
                if (grid[r][c] % 2 != 0) {
                    continue;
                }
                validSum += grid[r][c];
            }
        }
        System.out.println("Even sum from valid prefixes: " + validSum);

        printWarningIfNegative(-5);
        printWarningIfNegative(10);
    }

    static int findFirstId(int[] ids, int target) {
        for (int i = 0; i < ids.length; i++) {
            if (ids[i] == target) {
                return i;
            }
        }
        return -1;
    }

    static void printWarningIfNegative(int value) {
        if (value >= 0) {
            return;
        }
        System.out.println("Warning: negative value " + value);
    }
}
```

```text
First ID over 110: 115
First match index: 2
Sentinel at: 1, 1
Skipping rest of row 1
Even sum from valid prefixes: 360
Warning: negative value -5
```

Trace how each branch shapes the output. The first loop stops as soon as `115` exceeds `110`, never inspecting `122`. In `searchGrid`, `break searchGrid;` terminates both loops at row `1`, column `1`. In `rowLoop`, row `0` contributes `12 + 78 = 90`, row `1` adds `90` and then hits `-1` which triggers `continue rowLoop;` (skipping `33`), and row `2` adds `50 + 60 + 70 = 180`, giving `360`. Notice that `printWarningIfNegative(10)` prints nothing because `return;` exits the `void` method immediately.

## Observe a skipped item and an inner-loop exit

Oracle's [Branching Statements tutorial](https://docs.oracle.com/javase/tutorial/java/nutsandbolts/branch.html) illustrates unlabeled break and continue and gives examples of nested loops. The fixture uses zero as a skipped label and a negative value to end the current row.

```java
final class BranchProbe {
    public static void main(String[] args) {
        int[][] rows = {{0, 3, -1, 8}, {2, 0, 4}};
        int total = 0;
        for (int[] row : rows) {
            for (int value : row) {
                if (value == 0) {
                    continue;
                }
                if (value < 0) {
                    break;
                }
                total += value;
            }
        }
        if (total != 9) {
            throw new AssertionError("row visits");
        }
        System.out.println(total);
    }
}
```

The first row contributes three. The negative item stops that inner loop and prevents eight from being counted. The outer loop then visits the second row, which contributes two plus four. The output is nine. A return inside the inner loop would end the method rather than moving to the next outer iteration. Add a fixture with a row containing only zeroes to verify that several continues leave the overall loop running.

## Identify the target before moving a control statement

- **Using unlabeled break when you mean to exit nested loops.** An unlabeled `break` stops only the innermost loop. Use a labeled `break label;` when you need to exit an outer loop too.
- **Thinking labeled break jumps back to the label.** `break search;` does not restart the loop at `search:`; it terminates the `search` loop and resumes at the statement after it.
- **Skipping the counter update with continue in a while loop.** In a `while` loop, if `count++` sits below `continue`, `continue` skips `count++` and can trap the loop in an infinite cycle. In a `for` loop, the increment expression still runs.
- **Using continue inside a standalone switch.** Unlike `break`, `continue` applies only to loops (`for`, `while`, `do-while`). Using `continue` inside a `switch` that is not inside a loop fails to compile; inside a loop, `continue` skips to the next iteration of the enclosing loop.
- **Returning a value from a void method.** A `void` method accepts only `return;`. Writing `return 0;` in a `void` method causes a compilation error.

## Trace loop transfers for the exam

- Trace nested `for` loops containing unlabeled `break`, labeled `break`, unlabeled `continue`, and labeled `continue` to find final counter and sum values.
- Know that in a `for` loop, `continue` still executes the increment expression before testing the termination condition.
- Distinguish `break` (exits only the innermost loop or `switch`) from `return` (exits the entire method).
- Spot invalid label targets: a labeled `continue` must target an enclosing loop, and a labeled `break` must target an enclosing labeled statement.
- Identify both forms of `return` (`return value;` versus `return;` in `void` methods).

## Verify skipped items and later outer iterations

- Unlabeled `break` terminates the innermost `switch`, `for`, `while`, or `do-while` statement.
- Labeled `break` terminates the specified outer labeled statement and moves execution to the line immediately following it.
- Unlabeled `continue` skips the rest of the current iteration of the innermost loop and proceeds to the next condition check (running the `for` increment first).
- Labeled `continue` skips the rest of the current iteration of the named outer loop and advances that outer loop.
- `return` exits the entire current method immediately, optionally passing back a value matching the method's return type.
