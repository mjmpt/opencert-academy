---
id: jf-l-10.2
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-10.2, j8f-10.3, j8f-10.4]
lang: en
title: "Handling exceptions with try, catch, and finally"
summary: "How Java represents exceptions, what the Catch or Specify Requirement enforces for checked and unchecked exceptions, and how try, catch, finally, and common runtime exceptions behave."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/essential/exceptions/definition.html
    title: "What Is an Exception? (Oracle)"
    checked: 2026-12-23
    expect: ["disrupts the normal flow", "known as the call stack"]
  - url: https://docs.oracle.com/javase/tutorial/essential/exceptions/catchOrDeclare.html
    title: "The Catch or Specify Requirement (Oracle)"
    checked: 2026-12-23
    expect: ["Catch or Specify Requirement", "known as unchecked exceptions"]
  - url: https://docs.oracle.com/javase/tutorial/essential/exceptions/catch.html
    title: "The catch Blocks (Oracle)"
    checked: 2026-12-23
    expect: ["one or more catch blocks", "separate each exception type"]
  - url: https://docs.oracle.com/javase/tutorial/essential/exceptions/finally.html
    title: "The finally Block (Oracle)"
    checked: 2026-12-23
    expect: ["The finally block always executes", "place to perform cleanup"]
  - url: https://docs.oracle.com/javase/tutorial/essential/exceptions/runtime.html
    title: "Unchecked Exceptions (Oracle)"
    checked: 2026-12-23
    expect: ["result of a programming problem", "make it an unchecked exception"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## An invalid batch value must be reported without losing cleanup

An operations ticket lands on your desk from the warehouse batch importer. Yesterday's run crashed halfway through a CSV file when one row held `"two"` instead of a quantity and another row had a blank cell. Because the helper method had no exception handling, the entire import terminated on row 14 and left an open output stream behind. A junior developer tried to silence the problem by putting `catch (Exception e)` around the whole `main` method, which hid a real array indexing bug in the pricing lookup. You need to explain what Java actually does when an exception is thrown, which exceptions the compiler forces you to handle, how `try`, `catch`, and `finally` work together, and how to handle common runtime failures cleanly.

## Try, matching handlers, and finally

### What an exception is and how the call stack works

An **exception** is an event that occurs during program execution and disrupts the normal flow of instructions. When an error happens inside a method, the method creates an **exception object** containing the error type and the state of the program at that point, and hands that object to the Java runtime system. Creating and handing off that object is called **throwing an exception**.

Once a method throws an exception, the runtime system searches for an **exception handler**, which is a block of code that can deal with that type of exception. It searches the ordered list of methods that were called to reach the failing method, known as the **call stack**. The search begins in the method where the error occurred and moves backward through the call stack in reverse call order. A handler matches if the thrown exception object can legally be assigned to the handler's parameter type. If the runtime system searches the entire call stack without finding a matching handler, the runtime system terminates the program.

### Checked exceptions, errors, and runtime exceptions

Java groups exceptional conditions into three categories. Only one category is subject to the **Catch or Specify Requirement**, which states that code capable of throwing certain exceptions must either enclose the call in a `try` statement that catches the exception or declare the exception in the method's `throws` clause. Code that fails to honor this requirement will not compile.

- **Checked exceptions** are exceptional conditions that a well-written application should anticipate and recover from, such as `java.io.FileNotFoundException` when a user enters a nonexistent filename. Every exception class is checked unless it inherits from `Error`, `RuntimeException`, or their subclasses. Checked exceptions are subject to the Catch or Specify Requirement.
- **Errors** are external conditions that an application usually cannot anticipate or recover from, such as `java.io.IOError` caused by a hardware or system malfunction. Errors inherit from `Error` and are not checked by the compiler.
- **Runtime exceptions** represent internal programming problems, such as logic errors or improper use of an API. They inherit from `RuntimeException` and are not subject to the Catch or Specify Requirement, though you are allowed to catch them.

Errors and runtime exceptions together are known as **unchecked exceptions**. The bottom-line guideline is straightforward: if a caller can reasonably recover from a condition, make it a checked exception; if a caller cannot recover, make it an unchecked exception.

| Exception category | Base class | Subject to Catch or Specify | Typical cause | Recovery expectation |
|---|---|---|---|---|
| Checked exception | `Exception` (excluding `RuntimeException`) | Yes, required at compile time | Missing file, network timeout, bad external input | Caller should catch and recover |
| Runtime exception | `RuntimeException` | No, unchecked | Programming bug such as null reference or bad index | Fix the bug or validate inputs |
| Error | `Error` | No, unchecked | External system or JVM failure | Usually cannot recover |

### Enclosing risky code with try and catch

To handle an exception locally, place the statements that might throw inside a `try` block and place one or more `catch` blocks immediately after it. No code may appear between the closing brace of `try` and the opening `catch`.

```java
try {
    int value = Integer.parseInt(text);
    System.out.println(100 / value);
} catch (NumberFormatException e) {
    System.out.println("Not an integer: " + e.getMessage());
} catch (ArithmeticException e) {
    System.out.println("Cannot divide by zero");
}
```

Each `catch` block specifies an `ExceptionType` that inherits from `Throwable` and a parameter name such as `e`. When an exception is thrown inside `try`, the rest of the `try` block is skipped immediately. Java tests the `catch` blocks from top to bottom and enters the **first** one whose parameter type matches the thrown exception or one of its supertypes.

Because Java checks handlers in order, you must list more specific exception classes before more general superclasses. Placing `catch (Exception e)` before `catch (NumberFormatException e)` causes a compile-time error because the second handler is unreachable.

Starting in Java SE 7, a single `catch` block can handle multiple unrelated exception types separated by a vertical bar (`|`):

```java
catch (ArithmeticException | ArrayIndexOutOfBoundsException e) {
    System.out.println("Calculation or index error: " + e.getClass().getSimpleName());
}
```

When a `catch` clause handles more than one type in this way, its parameter (`e`) is implicitly `final`, so you cannot reassign `e` inside the `catch` block.

### Guaranteeing cleanup with the finally block

The `finally` block always executes when its `try` block exits, whether `try` finishes normally, exits via `return`, `break`, or `continue`, or exits because an exception was thrown and caught (or even thrown without a matching `catch`). This makes `finally` the right place to perform cleanup, though Oracle recommends `try`-with-resources when closing files or streams.

```java
try {
    System.out.println("Opening work");
    int x = 10 / 0;
} catch (ArithmeticException e) {
    System.out.println("Caught math error");
} finally {
    System.out.println("Always runs");
}
```

Here all three messages print in order: `Opening work`, `Caught math error`, and `Always runs`. Notice one subtle boundary: a `finally` block may not execute if the JVM exits while the `try` or `catch` code is running, such as during a call to `System.exit(0)`.

### Common unchecked exceptions on the exam

Four `RuntimeException` subclasses appear regularly in everyday Java bugs and 1Z0-811 questions:

- **`ArithmeticException`**: Thrown on illegal arithmetic, most commonly integer division by zero (`10 / 0`). Floating-point division by zero (`10.0 / 0`) does not throw this exception.
- **`ArrayIndexOutOfBoundsException`**: Thrown when accessing an array with a negative index or an index greater than or equal to the array's length.
- **`NullPointerException`**: Thrown when your code tries to access a field or call a method on a `null` reference, such as calling `raw.length()` when `raw` is `null`.
- **`NumberFormatException`**: Thrown by parsing methods such as `Integer.parseInt("two")` when a string does not contain a valid number.

## Trace valid and invalid parsing attempts

The warehouse importer uses a `try` block with specific `catch` handlers, a multi-catch block, and a `finally` block so that one bad row logs its exact failure and runs cleanup without stopping the remaining items.

```java
public class Main {
    public static void main(String[] args) {
        String[] quantities = {"4", "0", "two", null, "5"};
        int[] prices = {25, 40, 15, 10};

        for (int i = 0; i < quantities.length; i++) {
            System.out.println("=== Item " + i + " ===");
            try {
                String raw = quantities[i];
                int len = raw.length();
                int qty = Integer.parseInt(raw);
                int unitPrice = prices[i];
                int perBatch = 100 / qty;
                System.out.println("Length: " + len + ", total: " + (qty * unitPrice) + ", batch: " + perBatch);
            } catch (NumberFormatException e) {
                System.out.println("NumberFormatException: " + e.getMessage());
            } catch (ArithmeticException | ArrayIndexOutOfBoundsException e) {
                System.out.println("Math or index error: " + e.getClass().getSimpleName() + " (" + e.getMessage() + ")");
            } catch (NullPointerException e) {
                System.out.println("NullPointerException: quantity is null");
            } finally {
                System.out.println("Cleanup finished for item " + i);
            }
        }
    }
}
```

Output when compiled and run:

```text
=== Item 0 ===
Length: 1, total: 100, batch: 25
Cleanup finished for item 0
=== Item 1 ===
Math or index error: ArithmeticException (/ by zero)
Cleanup finished for item 1
=== Item 2 ===
NumberFormatException: For input string: "two"
Cleanup finished for item 2
=== Item 3 ===
NullPointerException: quantity is null
Cleanup finished for item 3
=== Item 4 ===
Math or index error: ArrayIndexOutOfBoundsException (Index 4 out of bounds for length 4)
Cleanup finished for item 4
```

Item `0` succeeds and still runs `finally`. On item `1`, `100 / 0` skips `System.out.println` and enters the multi-catch block. Items `2`, `3`, and `4` each trigger their own specific unchecked exception, yet the loop finishes all five rows cleanly.

## Verify cleanup after both valid and invalid input

Oracle's [Handling Exceptions tutorial](https://docs.oracle.com/javase/tutorial/essential/exceptions/handling.html) explains try, catch, and finally blocks. Its [finally example](https://docs.oracle.com/javase/tutorial/essential/exceptions/finally.html) uses a cleanup path shared across outcomes. This adaptation records cleanup in a counter rather than opening a real resource.

```java
final class ExceptionProbe {
    private static int completed;

    private static int count(String text) {
        try {
            return Integer.parseInt(text);
        } catch (NumberFormatException failure) {
            return 0;
        } finally {
            completed++;
        }
    }

    public static void main(String[] args) {
        if (count("7") != 7 || count("invalid") != 0 || completed != 2) {
            throw new AssertionError("exception trace");
        }
        System.out.println(completed);
    }
}
```

A valid value returns directly from the try suite. An invalid value returns the fixture's fallback after the handler runs. The finally suite increments the counter on each path before the respective return completes. The program prints two. For a real resource, use a suitable closeable implementation and try-with-resources when applicable. If zero is a legitimate parsed value, an importer that needs to distinguish invalid input from an actual zero should report a separate status instead of using this simple fallback.

```oca-walkthrough
{
  "id": "jf-l-10-2-flow",
  "platform": "Java SE 8 foundations",
  "mode": "flow",
  "title": "Trace cleanup on two parsing outcomes",
  "caption": "Illustrative trace of the Java example verified with a native JDK.",
  "trademark": "Java and Oracle are registered trademarks of Oracle and its affiliates.",
  "nodes": [
    {
      "id": "step0",
      "label": "Try a valid source value"
    },
    {
      "id": "step1",
      "label": "Handle an invalid source value"
    },
    {
      "id": "step2",
      "label": "Run the cleanup on both outcomes"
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
      "label": "Try a valid source value",
      "note": "Integer.parseInt returns seven through the try block.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Handle an invalid source value",
      "note": "The parser throws NumberFormatException and the handler selects the course fallback.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Run the cleanup on both outcomes",
      "note": "The finally block increments the independent completion count twice.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Catch only the failure the caller can handle

- **Putting a general catch before a specific catch.** Writing `catch (Exception e)` above `catch (NullPointerException e)` fails to compile because the specific handler can never be reached.
- **Placing code between try and catch.** Any statement between the closing brace of `try` and the first `catch` or `finally` breaks the syntax and triggers a compile error.
- **Reassigning a multi-catch parameter.** In `catch (IOException | SQLException ex)`, the variable `ex` is implicitly `final`, so assigning `ex = null;` will not compile.
- **Assuming finally only runs on failure.** The `finally` block runs on normal completion too, even if `try` or `catch` executes a `return` statement.
- **Using catch to hide programming bugs.** Catching `NullPointerException` or `ArrayIndexOutOfBoundsException` instead of checking for `null` or valid bounds masks logic errors rather than fixing them.

## Predict exception control flow for the exam

- Distinguish checked exceptions from unchecked exceptions (`RuntimeException`, `Error`, and their subclasses) and apply the Catch or Specify Requirement.
- Trace execution order through `try`, multiple `catch` blocks, and `finally`, including when an exception is thrown and when no exception is thrown.
- Identify compile-time errors caused by wrong `catch` ordering or missing checked exception handling.
- Recognize what causes `ArithmeticException`, `ArrayIndexOutOfBoundsException`, `NullPointerException`, and `NumberFormatException` in short code snippets.
- Know the syntax rules for multi-catch (`|`) and that its parameter is implicitly `final`.

## Keep recovery and cleanup evidence distinct

- An exception disrupts normal program flow and travels backward up the call stack until a matching handler catches it or the program terminates.
- Checked exceptions must be caught or declared with `throws`; `Error` and `RuntimeException` subclasses are unchecked.
- A `try` block must be followed immediately by at least one `catch` block, a `finally` block, or both.
- Java enters only the first matching `catch` block, so specific exception types must come before general ones.
- The `finally` block always executes when `try` exits unless the JVM itself terminates during execution.
- Common unchecked exceptions include `ArithmeticException`, `ArrayIndexOutOfBoundsException`, `NullPointerException`, and `NumberFormatException`.
