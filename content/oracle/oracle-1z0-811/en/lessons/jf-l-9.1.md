---
id: jf-l-9.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-9.1, j8f-9.2]
lang: en
title: "The for loop and enhanced for loop"
summary: "How the three header parts of a standard for loop control execution, how the enhanced for loop traverses arrays, and how infinite loops happen."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/for.html
    title: "The for Statement (Oracle)"
    checked: 2026-12-23
    expect: ["iterate over a range", "enhanced for statement"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/arrays.html
    title: "Arrays (Oracle)"
    checked: 2026-12-23
    expect: ["length of an array", "accessed by its numerical index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A report misses the last array item

During a code review of a grading script, you notice two recurring issues. First, a junior developer wrote a `for` loop to inspect every element in an `int[]` array of quiz scores using `i <= scores.length`, which crashes on the last iteration with an `ArrayIndexOutOfBoundsException`. Second, another method uses an enhanced `for` loop to add five bonus points to every score, yet when the array prints afterward, none of the scores changed. Both mistakes come down to how Java loops track indices, bounds, and loop variables. Understanding the three expressions in a standard `for` header and the exact behavior of the enhanced `for` statement prevents both bugs.

## Counted and enhanced for loop forms

### Parts of the standard for statement

A looping statement lets a program execute a block of code repeatedly until a condition is satisfied. The `for` statement provides a compact way to iterate over a range of values. Its general form has three header expressions separated by semicolons:

```text
for ( initialization ; termination ; increment ) {
    statement(s)
}
```

Each part has a strict timing rule:

1. **Initialization**: executes once when the loop begins. It commonly declares and initializes a loop control variable such as `int i = 0`.
2. **Termination**: a `boolean` expression evaluated before each iteration. While it evaluates to `true`, the loop body executes. When it evaluates to `false`, the loop terminates immediately.
3. **Increment**: runs after each completed iteration of the body, right before the termination expression is evaluated again. Despite its name, this expression can increment (`i++`), decrement (`i--`), or step by any amount (`i += 2`).

```java
for (int i = 1; i < 6; i++) {
    System.out.println("Count is: " + i);
}
```

When a variable is declared inside the initialization expression, its scope extends from its declaration to the end of the block governed by the `for` statement. It is visible in the termination expression, the increment expression, and the loop body, but not after the loop finishes. Declaring loop variables like `i`, `j`, and `k` inside the `for` header limits their life span and reduces errors. If you need the final counter value after the loop ends, declare the variable before the `for` statement instead.

### Iterating over arrays with standard for

An array is a container object that holds a fixed number of values of a single type. Each item is an element accessed by its numerical index, starting at `0`. The built-in `length` property gives the number of elements in the array, so valid indices run from `0` through `array.length-1`.

```java
int[] scores = {70, 82, 91};
for (int i = 0; i < scores.length; i++) {
    scores[i] += 5;
}
```

Notice the strict `<` condition (`i < scores.length`). When `scores.length` is `3`, valid indices are `0`, `1`, and `2`. Using `i <= scores.length` attempts to read `scores[3]`, which is out of bounds. A standard `for` loop is the right tool whenever you need the index `i`, want to overwrite elements in `scores[i]`, need to walk backward (`i = scores.length-1; i >= 0; i--`), or need to skip elements (`i += 2`).

### The enhanced for statement

Java provides a second form of the `for` statement designed for iterating through arrays and collections, often called the enhanced `for` statement (or for-each loop). It removes the index variable, termination test, and increment expression:

```java
int[] numbers = {10, 20, 30};
for (int item : numbers) {
    System.out.println(item);
}
```

On each iteration, the loop variable (`item`) receives the next element from `numbers`, starting at index `0` and ending at the last element. The variable type must match (or be compatible with) the array element type. Oracle recommends using the enhanced `for` statement instead of the general `for` statement whenever possible because it is more compact, easier to read, and eliminates off-by-one index errors.

However, the enhanced `for` loop has a critical limitation: the loop variable holds a copy of the current array value, not a reference to the array slot itself. Assigning `item = item + 5;` inside an enhanced `for` loop updates only the local variable `item` for that iteration and leaves the `numbers` array unchanged.

### Infinite loops with for

All three expressions in a `for` header are optional. Omitting all three produces an infinite loop:

```text
for ( ; ; ) {
    // runs forever unless exited with break or return
}
```

When the termination expression is omitted, Java treats it as `true`. Infinite loops can also happen by mistake when the termination condition never becomes `false` (for example, `for (int i = 1; i > 0; i++)` until overflow, or `for (int i = 10; i >= 0; i++)` moving away from `0`, or forgetting to update the loop variable). Always verify that every iteration moves the state closer to making the termination expression `false`.

### Standard for versus enhanced for

| Feature | Standard `for` | Enhanced `for` |
|---|---|---|
| Header syntax | `for (init; condition; update)` | `for (Type item : arrayOrCollection)` |
| Access to current index | Yes, via loop counter | No |
| Modify array elements in place | Yes, via `arr[i] = ...` | No, reassigning `item` does not change array |
| Direction and step size | Forward, backward, or custom step | Forward one element at a time only |
| Off-by-one index risk | Possible if bounds use `<=` | None, handles bounds automatically |

## Trace index-based and value-based visits

The program below shows a standard `for` loop stepping by 2, another standard `for` loop updating array elements by index, an enhanced `for` loop summing values (showing that assigning to the loop variable does not change the array), and a countdown loop.

```java
public class Main {
    public static void main(String[] args) {
        int[] scores = {70, 82, 91, 64};

        System.out.println("Every second score:");
        for (int i = 0; i < scores.length; i += 2) {
            System.out.println("Index " + i + ": " + scores[i]);
        }

        System.out.println("Adding 5-point bonus via index:");
        for (int i = 0; i < scores.length; i++) {
            scores[i] += 5;
        }

        int total = 0;
        for (int score : scores) {
            total += score;
            score = 0; // modifies only the local loop variable
        }

        System.out.println("Updated scores:");
        for (int score : scores) {
            System.out.println(score);
        }
        System.out.println("Total: " + total);

        System.out.println("Countdown:");
        for (int n = 3; n >= 1; n--) {
            System.out.println("T=" + n);
        }
    }
}
```

```text
Every second score:
Index 0: 70
Index 2: 91
Adding 5-point bonus via index:
Updated scores:
75
87
96
69
Total: 327
Countdown:
T=3
T=2
T=1
```

Notice how the output confirms every rule. The `i += 2` loop visits only indices `0` and `2`. The standard `for` loop updates `scores[i]` in place, raising every score by `5`. Inside the next enhanced `for` loop, `score = 0;` resets only the local `score` variable; printing the array afterward shows `75`, `87`, `96`, and `69` intact. Finally, the countdown loop uses `n--` in the increment position to count down cleanly from `3` to `1`.

## Produce the same sum through both documented for forms

Oracle's [for statement tutorial](https://docs.oracle.com/javase/tutorial/java/nutsandbolts/for.html) uses both a standard counted loop and an enhanced loop over an array. This adaptation verifies that both visit the same readings.

```java
final class ForProbe {
    public static void main(String[] args) {
        int[] readings = {2, 4, 8};
        int indexed = 0;
        for (int index = 0; index < readings.length; index++) {
            indexed += readings[index];
        }
        int enhanced = 0;
        for (int value : readings) {
            enhanced += value;
        }
        if (indexed != 14 || enhanced != indexed) {
            throw new AssertionError("loop total");
        }
        System.out.println(enhanced);
    }
}
```

The counted condition excludes the array length because the last valid index is one less than length. The enhanced loop receives successive values directly. Both produce fourteen. If the task needs the original slot number in a log message, the indexed form already supplies it. When only values are required, the enhanced form can avoid maintaining a separate counter. Test an empty array and a single-element array to catch a mistaken first or last visit.

## Check loop bounds before reading positions

- **Using <= instead of < with array.length.** Because array indices run from `0` to `array.length-1`, writing `i <= arr.length` accesses one slot past the end and throws an exception at runtime.
- **Trying to modify array elements in an enhanced for loop.** Reassigning the enhanced `for` variable (`score = 0;`) changes only the temporary loop variable, not the element stored in the array.
- **Reading a for-header variable outside the loop.** A variable declared in the `for` initialization (`for (int i = 0; ...)`) goes out of scope at the closing brace of the loop. Referencing `i` after the loop fails to compile.
- **Writing a semicolon right after the for header.** Writing `for (int i = 0; i < 5; i++);` makes the loop body an empty statement, so the block below it executes only once after the loop finishes.
- **Accidentally creating an infinite loop.** Updating the counter in the wrong direction (such as `i++` with `i >= 0`) or omitting the update causes the termination condition to remain `true`.

## Predict for-loop traces for the exam

- Trace the exact execution order of a `for` loop: initialization once, then termination check, then body, then increment, then termination check again.
- Determine the scope of variables declared inside the `for` initialization versus before the loop.
- Recognize valid and invalid enhanced `for` syntax (`for (Type item : array)`), including why you cannot use it to assign new values into primitive array slots or read the index.
- Identify infinite `for` loops, including `for ( ; ; )` and mismatched termination/increment expressions.
- Catch off-by-one errors when iterating over arrays with `length`.

## Decide whether the caller needs indices or values

- A standard `for` loop has three optional header parts: initialization (runs once), termination (`boolean` checked before each pass), and increment (runs after each pass).
- Declaring the loop counter inside the `for` header scopes it strictly to the loop statement.
- Arrays are zero-indexed up to `array.length-1`; use `< array.length` to stay in bounds.
- The enhanced `for` loop (`for (Type item : array)`) simplifies sequential traversal of arrays and collections without an index variable.
- Use a standard `for` loop when you need the index, want to replace array elements, or need to step backward or skip elements.
- `for ( ; ; )` omits all three expressions and creates an infinite loop because an empty termination condition defaults to `true`.
