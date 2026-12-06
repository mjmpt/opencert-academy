---
id: jf-l-9.3
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-9.3, j8f-9.4, j8f-9.5]
lang: en
title: "Comparing while, do-while, and for loops"
summary: "How while and do-while loops evaluate conditions, why a do-while body always runs at least once, and how to choose between for, while, and do-while."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/while.html
    title: "The while and do-while Statements (Oracle)"
    checked: 2026-12-06
    expect: ["must return a boolean value", "always executed at least once"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/for.html
    title: "The for Statement (Oracle)"
    checked: 2026-12-06
    expect: ["initialization expression initializes the loop", "termination expression evaluates to false"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A support engineer brings you two bug tickets from a command-line retry utility. In the first ticket, a `while` loop that polls a connection queue skips its body entirely when the queue starts empty, which was intended, except a developer tried to reuse the same `while` pattern for a user menu prompt and wondered why the menu never appeared on screen when `choice` was initialized to `0`. In the second ticket, a `do-while` loop fails to compile because the developer forgot the semicolon after the closing `while (condition)`. Choosing cleanly among `while`, `do-while`, and `for` depends on two questions: do you know the iteration count up front, and must the body execute at least once?

## What you need to know

### The while statement

The `while` statement continually executes a block of statements while a particular condition is `true`. Its syntax is:

```text
while (expression) {
    statement(s)
}
```

The `while` statement evaluates `expression`, which must return a `boolean` value. Java does not allow an `int` such as `1` or `0` in place of a `boolean` condition. Before every iteration, including the very first one, Java evaluates `expression`. If it is `true`, the block runs, and then `expression` is tested again. If `expression` evaluates to `false` on the first test, the loop body runs zero times and execution moves to the statement after the `while` block.

```java
int count = 1;
while (count < 4) {
    System.out.println("Count is: " + count);
    count++;
}
```

You can create an infinite `while` loop by passing the literal `true`:

```text
while (true) {
    // runs until exited with break, return, or an exception
}
```

Because `while` checks its condition at the top, any state variable tested by `expression` must be initialized before the loop begins and updated inside the loop body (unless an external exit like `break` stops it).

### The do-while statement

Java also provides the `do-while` statement, written as:

```text
do {
    statement(s)
} while (expression);
```

Notice the required semicolon `;` right after `(expression)`. Unlike `while`, which has no semicolon after its header unless the body is empty, `do-while` ends with a semicolon. Omitting it causes a compile-time syntax error.

The key behavioral difference between `do-while` and `while` is when `expression` is evaluated. A `while` loop evaluates its condition at the top of the loop before running the body. A `do-while` loop evaluates its `boolean` expression at the bottom of the loop after running the body. Therefore, the statements inside the `do` block are always executed at least once, even if `expression` is already `false` on the first check.

```java
int count = 10;
do {
    System.out.println("Runs once with count=" + count);
    count++;
} while (count < 5);
```

Here `count < 5` is `false` from the beginning, yet the `do` block still prints `Runs once with count=10` before checking `count < 5` at the bottom and exiting.

### Choosing among for, while, and do-while

All three Java loop statements repeat a block while a `boolean` condition holds, and any counting loop written with `for` can be rewritten as a `while` loop. Still, each construct signals a different intent and fits a distinct problem:

- **Use `for` (or enhanced `for`)** when iterating over a known range of values or traversing every element of an array or collection. Keeping initialization, termination, and increment together in one header makes counting loops concise and keeps the loop counter scoped to the loop.
- **Use `while`** when you do not know in advance how many times the loop will run and zero iterations is a valid outcome. Examples include reading lines until an end marker appears, draining a queue until it is empty, or waiting while a status flag stays `true`.
- **Use `do-while`** when the loop body must execute at least once before the exit test makes sense. Examples include showing a prompt and then validating what the user entered, or attempting a network connection at least once before checking whether to retry.

### Side-by-side comparison of Java loops

| Loop type | When condition is tested | Minimum executions | Trailing semicolon required | Best fit |
|---|---|---|---|---|
| `for` | Top, before each pass | 0 | No (semicolons sit inside `(...)`) | Fixed range or indexed traversal |
| Enhanced `for` | Managed automatically | 0 (empty array) | No | Sequential read of array or collection |
| `while` | Top, before each pass | 0 | No | Unknown count, zero passes allowed |
| `do-while` | Bottom, after each pass | 1 | Yes, after `while (expr);` | Unknown count, must run at least once |

## How it works in practice

The program below demonstrates a `while` loop draining a backlog, a `while` loop whose initial condition is `false` (running zero times), a `do-while` loop retrying a simulated server status array until connected, and a `do-while` loop that runs once even though its condition starts `false`.

```java
public class Main {
    public static void main(String[] args) {
        int backlog = 3;
        while (backlog > 0) {
            System.out.println("while processing item, remaining: " + backlog);
            backlog--;
        }

        int ready = 0;
        while (ready > 0) {
            System.out.println("This never prints");
            ready--;
        }
        System.out.println("After zero-iteration while, ready=" + ready);

        int[] serverUp = {0, 0, 1};
        int attempt = 0;
        boolean connected = false;
        do {
            System.out.println("do-while attempt #" + (attempt + 1));
            if (serverUp[attempt] == 1) {
                connected = true;
            }
            attempt++;
        } while (!connected && attempt < serverUp.length);
        System.out.println("Connected: " + connected + " after " + attempt + " attempts");

        int check = 10;
        do {
            System.out.println("do-while ran once with check=" + check);
        } while (check < 5);
    }
}
```

```text
while processing item, remaining: 3
while processing item, remaining: 2
while processing item, remaining: 1
After zero-iteration while, ready=0
do-while attempt #1
do-while attempt #2
do-while attempt #3
Connected: true after 3 attempts
do-while ran once with check=10
```

Look closely at the contrast in the output. When `ready` is `0`, `ready > 0` is `false` at the top of the second `while` loop, so `"This never prints"` is skipped completely. In the `do-while` retry loop, the body always runs first to make an attempt, updates `connected` and `attempt`, and checks `!connected && attempt < serverUp.length` at the bottom. Even when `check` starts at `10` (`check < 5` is `false`), the final `do-while` still executes its body one time.

## Common pitfalls

- **Forgetting the semicolon at the end of do-while.** A `do { ... } while (cond)` statement without a trailing `;` fails to compile.
- **Putting an accidental semicolon after a while header.** Writing `while (count < 5); { count++; }` creates an empty infinite loop if `count < 5` is `true`, because the `;` acts as an empty loop body and `count++` never executes inside the loop.
- **Using a non-boolean expression in while or do-while.** Java requires `expression` to evaluate strictly to `boolean`; writing `while (count)` where `count` is an `int` causes a compile-time error.
- **Assuming a while loop runs once.** If the initial state makes the `while` condition `false`, the body runs zero times. Use `do-while` when at least one pass is mandatory.
- **Forgetting to update the condition variable.** In a `while` or `do-while` loop, there is no automatic increment section like in `for`. Forgetting `count++` or `backlog--` turns the loop into an infinite loop.

## Exam focus

- Trace the exact number of iterations for both `while` and `do-while` when the condition starts `false` (0 for `while`, 1 for `do-while`).
- Spot missing semicolons after `do { ... } while (expression);` and stray semicolons after `while (expression);`.
- Verify that the loop condition evaluates to a `boolean` type (`=` instead of `==` on an `int`, or a bare `int`, will not compile).
- Choose the most suitable loop (`for`, enhanced `for`, `while`, or `do-while`) for a described programming requirement.
- Predict variable values after a `while` or `do-while` loop exits.

## Summary

- The `while` statement tests a `boolean` expression at the top of the loop before each pass; if initially `false`, its body runs zero times.
- `while (true)` creates an infinite loop that requires an explicit exit such as `break` or `return`.
- The `do-while` statement tests its `boolean` expression at the bottom of the loop and ends with a required semicolon.
- Because the test happens at the bottom, a `do-while` body always executes at least once.
- Prefer `for` (or enhanced `for`) for known ranges and arrays, `while` when zero passes are valid and iteration count is unknown, and `do-while` when at least one pass is required.
