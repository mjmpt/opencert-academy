---
id: jf-l-8.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-8.1, j8f-8.2]
lang: en
title: "Making decisions with if-else and switch"
summary: "How to branch execution with if-then, if-then-else, else if chains, and switch statements over int, char, String, and enum values."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/if.html
    title: "The if-then and if-then-else Statements (Oracle)"
    checked: 2026-12-23
    expect: ["most basic of all", "secondary path of execution"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/switch.html
    title: "The switch Statement (Oracle)"
    checked: 2026-12-23
    expect: ["possible execution paths", "statements in switch blocks fall through", "default section handles all values"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A dispatch code triggers the next case by accident

A logistics dispatcher routes packages based on score tiers, quarter numbers, letter grades, zone names, and priority levels. A ticket comes back from QA with two bugs. First, when a package receives grade `'B'`, the `switch` block prints `"Pass"` and then unexpectedly prints `"Eligible"` and `"Retake"` because the developer forgot `break` statements. Second, when an order arrives with `zone = null`, `switch (zone.toLowerCase())` throws a `NullPointerException`. The lead asks for a cleanup showing when to choose `if-else` chains versus `switch`, how fall-through works, and how to handle `String` and `enum` switches safely.

## Case labels, fall-through, and if-else branches

### The if-then, if-then-else, and else if chain

The `if-then` statement is the most basic of all control flow statements: it runs a block only when a `boolean` condition evaluates to `true`. Adding an `else` clause creates an `if-then-else` statement that provides a secondary path of execution when the condition is `false`.

When you need to choose among several mutually exclusive ranges or conditions, chain `else if` clauses together:

```java
int score = 84;
char grade;
if (score >= 90) {
    grade = 'A';
} else if (score >= 80) {
    grade = 'B';
} else if (score >= 70) {
    grade = 'C';
} else {
    grade = 'F';
}
```

Java evaluates the conditions from top to bottom. Once a condition is satisfied, its block runs and all remaining `else if` and `else` conditions are skipped, even if later tests (such as `score >= 70`) would also be `true`. Although braces `{}` are optional when a branch holds a single statement, omitting them makes code brittle: adding a second indented statement later without adding braces causes it to run unconditionally outside the `if`, and the compiler will not warn you.

### How switch works and supported types

Unlike `if-then-else`, which can test arbitrary boolean conditions and numeric ranges, a `switch` statement evaluates one expression and jumps directly to a matching `case` label among multiple possible execution paths.

In Java 8, the selector expression of a `switch` statement may have one of these types:

- Primitive types `byte`, `short`, `char`, and `int`
- Wrapper classes `Byte`, `Short`, `Character`, and `Integer`
- Enumerated types (`enum`)
- `String` (supported since Java SE 7)

Types such as `long`, `float`, `double`, and `boolean` are **not** allowed in `switch`. Every `case` label must be a compile-time constant expression compatible with the switch type, and no two `case` labels may share the same value. When `switch` operates on a `String`, Java compares the value against each `case` label as if calling `String.equals`, so matching is case-sensitive unless you normalize first (for example, with `toLowerCase()`).

### Break, fall-through, and the default section

Inside a switch block, execution starts at the matching `case` label and continues sequentially downward across subsequent `case` labels until it hits a `break` (or `return`) or reaches the closing brace of the `switch`. This behavior is called **fall-through**.

- When each case should run independently, end every case with `break;`.
- When several values share the same action, stack their `case` labels intentionally without `break` between them (such as `case 'A': case 'B':`).
- The `default` section handles all values that do not match any `case` label. It is optional and usually placed last, though Java permits placing `default` anywhere in the switch block (if placed earlier without `break`, it falls through just like a `case`).

Always check whether a `String` or `enum` reference passed to `switch` could be `null` before entering the `switch`. Switching on a `null` reference throws `NullPointerException`.

### Comparing if-else chains and switch

| Feature | `if-then-else` / `else if` | `switch` |
|---|---|---|
| Testable expressions | Any `boolean` condition, ranges (`>=`), compound `&&` / `||` | Single discrete value (`int`, `char`, `byte`, `short`, `String`, `enum`, wrappers) |
| Unsupported types | None (any expression producing `boolean`) | `long`, `float`, `double`, `boolean` do not compile |
| Fall-through | Never; only the first matching branch runs | Falls through to next cases unless stopped by `break` or `return` |
| Null behavior | Can test `x == null` safely inside the condition | Switching on `null` `String`, `enum`, or wrapper throws `NullPointerException` |
| Fallback branch | Trailing `else` | `default:` label |

## Return one result for each defined state

The developer fixes the dispatcher in `Main.java`. An `else if` chain maps a numeric score to a grade, an `int` switch maps a quarter number with `break` and `default`, a `char` switch demonstrates intentional fall-through from `'B'` to `'C'`, a `String` switch guards against `null` and normalizes case, and an `enum` switch routes the priority queue.

```java
public class Main {
    enum Priority {
        LOW, MEDIUM, HIGH
    }

    static String shippingLabel(String zone) {
        if (zone == null) {
            return "Missing zone";
        }
        switch (zone.toLowerCase()) {
            case "local":
                return "Same-day van";
            case "regional":
                return "Ground courier";
            case "air":
                return "Next-day flight";
            default:
                return "Unknown zone";
        }
    }

    public static void main(String[] args) {
        int score = 84;
        char grade;
        if (score >= 90) {
            grade = 'A';
        } else if (score >= 80) {
            grade = 'B';
        } else if (score >= 70) {
            grade = 'C';
        } else {
            grade = 'F';
        }
        System.out.println("Score " + score + " -> Grade " + grade);

        int quarter = 2;
        String season;
        switch (quarter) {
            case 1:
                season = "Q1 Winter";
                break;
            case 2:
                season = "Q2 Spring";
                break;
            case 3:
                season = "Q3 Summer";
                break;
            case 4:
                season = "Q4 Autumn";
                break;
            default:
                season = "Invalid";
                break;
        }
        System.out.println("Quarter " + quarter + ": " + season);

        System.out.print("Fall-through from B: ");
        switch (grade) {
            case 'A':
            case 'B':
                System.out.print("Pass ");
            case 'C':
                System.out.println("Eligible");
                break;
            default:
                System.out.println("Retake");
                break;
        }

        System.out.println("Zone AIR: " + shippingLabel("AIR"));
        System.out.println("Zone null: " + shippingLabel(null));

        Priority level = Priority.HIGH;
        switch (level) {
            case LOW:
                System.out.println("Queue: standard");
                break;
            case MEDIUM:
                System.out.println("Queue: priority");
                break;
            case HIGH:
                System.out.println("Queue: immediate");
                break;
        }
    }
}
```

Compiling and running `Main` produces:

```text
Score 84 -> Grade B
Quarter 2: Q2 Spring
Fall-through from B: Pass Eligible
Zone AIR: Next-day flight
Zone null: Missing zone
Queue: immediate
```

When `grade` is `'B'`, execution matches `case 'B':`, prints `"Pass "`, falls through into `case 'C':`, prints `"Eligible"`, and stops at `break;`, leaving `default:` untouched. Checking `if (zone == null)` before `switch (zone.toLowerCase())` returns `"Missing zone"` instead of crashing.

## Use break to preserve the chosen switch result

Oracle's [switch tutorial](https://docs.oracle.com/javase/tutorial/java/nutsandbolts/switch.html) demonstrates selecting a case, ending it with break, and providing a default. The adaptation classifies a sample queue status.

```java
final class SwitchProbe {
    private static String route(int code) {
        String result;
        switch (code) {
            case 1:
                result = "assign";
                break;
            case 2:
                result = "hold";
                break;
            default:
                result = "review";
                break;
        }
        return result;
    }

    public static void main(String[] args) {
        if (!"assign".equals(route(1))
                || !"hold".equals(route(2))
                || !"review".equals(route(9))) {
            throw new AssertionError("routing");
        }
        System.out.println(route(1));
    }
}
```

Removing the first break allows the result for one to be overwritten by the case-two assignment. A test with code two alone would still pass and therefore miss the defect. Keep one fixture for each declared case and one for the unknown value. The position of default in the lesson example improves readability. Its selection depends on the absence of a matching case rather than on its line position. The optional browser exercise tests source placement only, while this native example verifies what each branch returns.

```oca-lab
{
  "id": "jf-l-8-1-switch-code",
  "type": "code",
  "lang": "java",
  "file": "SwitchProbe.java",
  "title": "Prevent an accidental fall-through",
  "prompt": "Put break; after the first assignment so execution does not enter case 2 from case 1. This exercise checks the source pattern.",
  "trademark": "Java and Oracle are registered trademarks of Oracle and its affiliates.",
  "starter": "switch (code) {\n    case 1:\n        result = \"assign\";\n    case 2:\n        result = \"hold\";\n        break;\n    default:\n        result = \"review\";\n        break;\n}",
  "hint": "Insert break; between result = \"assign\"; and case 2:.",
  "tests": [
    {
      "name": "Case 1 exits before case 2",
      "mustMatch": "case\\s+1\\s*:\\s*result\\s*=\\s*\\\"assign\\\"\\s*;\\s*break\\s*;\\s*case\\s+2\\s*:"
    }
  ]
}
```

## Ensure a case exits or deliberately shares code

- **Forgetting `break` in a `switch` case.** Without `break` (or `return`), control falls right into the next `case` or `default` block and executes its statements too.
- **Omitting braces on multi-line `if` or `else` branches.** Only the first statement after an unbraced `if` belongs to the branch; any second statement always executes regardless of the condition.
- **Switching on `long`, `float`, `double`, or `boolean`.** These types are invalid in a Java `switch` and trigger a compile error.
- **Switching on a `null` `String`, wrapper, or `enum`.** Passing `null` into `switch (value)` compiles cleanly and throws `NullPointerException` at runtime.
- **Ordering `else if` branches from smallest to largest when using `>=`.** Checking `if (score >= 60)` before `else if (score >= 90)` traps `95` in the `60` branch and never reaches `90`.

## Predict switch and if outcomes for the exam

- Trace `switch` statements with missing `break` statements, stacked `case` labels, and `default` positioned in the middle or at the end.
- Identify which variable types compile in a `switch` (`byte`, `short`, `char`, `int`, their wrappers, `String`, and `enum`) versus which fail (`long`, `float`, `double`, `boolean`).
- Predict output when an `if` or `else` omits curly braces `{}` and indents a second line underneath.
- Verify that `else if` chains stop at the first `true` branch and spot `NullPointerException` when a `switch` selector is `null`.

## Test each case and its default branch

- `if-then` runs code only when a `boolean` condition is `true`, `if-then-else` adds an alternate path for `false`, and `else if` chains select the first matching condition from top to bottom.
- Use `if-else` for ranges and boolean conditions, and `switch` when branching on a single discrete `int`, `char`, `byte`, `short`, `String`, `enum`, or supported wrapper value.
- Statements in `switch` blocks fall through after a matching `case` until a `break`, `return`, or the end of the `switch` block is reached.
- The `default` label catches any value not matched by a `case` label; ending the final block with `break` keeps future edits safer.
- Guard `String`, wrapper, and `enum` switch selectors against `null` to prevent a `NullPointerException`.
