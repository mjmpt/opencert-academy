---
id: jf-l-11.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-11.1]
lang: en
title: "One-dimensional arrays"
summary: "How to declare, create, initialize, index, measure, and copy one-dimensional arrays in Java, and what default values uninitialized array elements receive."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/arrays.html
    title: "Arrays (Oracle)"
    checked: 2026-12-23
    expect: ["fixed number of values", "numbering begins with 0", "built-in length property", "copy data from one array"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/datatypes.html
    title: "Primitive Data Types (Oracle)"
    checked: 2026-12-23
    expect: ["set to a reasonable default", "zero or null"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A fixed set of readings needs positional access

You are reviewing a sensor-logging utility written by a teammate. The code collects five daily temperature readings in an `int[]`, prints the last reading using `temps[temps.length]`, and copies the first three readings into a backup array by assigning `int[] backup = temps;`. During testing, the last-element line crashes with `ArrayIndexOutOfBoundsException`, and editing `backup[0]` unexpectedly overwrites `temps[0]`. Both mistakes come from misunderstanding how Java allocates, indexes, and copies one-dimensional arrays.

## Array creation, element defaults, and length

### Declaring and creating an array

An **array** is a container object that holds a fixed number of values of a single type. Its length is set when the array is created, and once created, its length cannot change.

Declaring an array variable tells the compiler the element type and variable name, using empty brackets:

```java
int[] scores;
String[] names;
```

You are allowed to place brackets after the variable name, as in `float values[];`, though Java convention discourages this because the brackets belong to the type. Notice that declaring an array variable does not create an array object or reserve space for elements; it only creates a reference variable.

To allocate the array in memory, use `new` with the element type and desired length inside brackets:

```java
scores = new int[5];
names = new String[3];
```

You can also combine declaration and creation in a single statement: `int[] scores = new int[5];`. If you try to read or index an array variable before allocating or assigning an array to it, the compiler rejects the program because the local variable may not have been initialized.

### Initializing elements and default values

Each item in an array is an **element**, accessed by its numerical **index**. Numbering begins with `0`, so an array of length `5` has valid indices `0`, `1`, `2`, `3`, and `4`. The last valid index of any non-empty array `arr` is always `arr.length-1`.

When you create an array with `new`, Java automatically fills every slot with the type's default value, the same defaults used for class fields:

- `byte`, `short`, `int`: `0`
- `long`: `0L`
- `float`: `0.0f`
- `double`: `0.0d`
- `char`: `'\u0000'`
- `boolean`: `false`
- `String` or any object reference type: `null`

You can assign values one index at a time after creation, or use the **shortcut array initializer** syntax when you know all elements upfront:

```java
int[] levels = {100, 200, 300, 400};
```

Here the compiler determines the length (`4`) from the comma-separated values between the braces. Note that this brace-only shortcut works at declaration time; to assign a new array to an already declared variable later, use `new int[]{100, 200}`.

### Array length and traversal

Every array object has a built-in `length` property (a field, not a method). You read it without parentheses:

```java
int[] levels = {100, 200, 300};
System.out.println(levels.length);
```

That prints `3`. To visit every element with its index, use a standard `for` loop from `0` while `i < arr.length`. When you only need each element's value in order and do not need the index or to replace elements in the array, use an enhanced `for` loop (`for (int val : levels)`).

Because valid indices run from `0` to `arr.length-1`, accessing `arr[arr.length]` or a negative index like `arr[-1]` compiles cleanly (the compiler only checks that the index expression is an `int`), then throws `ArrayIndexOutOfBoundsException` at runtime. Also remember that arrays of size `0` (`new int[0]`) are legal: their `length` is `0`, and any index access throws `ArrayIndexOutOfBoundsException`.

### Copying arrays properly

Assigning `int[] backup = temps;` does **not** copy elements; it copies the reference so both variables point to the same array object. Modifying `backup[0]` changes `temps[0]`.

To create an independent copy of some or all elements, Java provides two standard library approaches alongside writing a manual `for` loop:

- `System.arraycopy(src, srcPos, dest, destPos, length)` copies `length` elements from `src` starting at `srcPos` into an existing `dest` array starting at `destPos`. You must create `dest` beforehand.
- `java.util.Arrays.copyOfRange(original, from, to)` allocates and returns a new array containing elements from `from` (inclusive) up to `to` (exclusive).
- `java.util.Arrays.toString(arr)` converts an array into a readable bracketed string such as `[10, 20, 30]`, avoiding the raw object hash printed by `System.out.println(arr)`.

| Technique | Creates destination array | Parameters or syntax | Key rule to remember |
|---|---|---|---|
| `new type[size]` | Yes, filled with defaults | `int[] a = new int[4];` | Size is fixed; elements start at `0`, `false`, or `null` |
| `{v1, v2, ...}` initializer | Yes, sized to value count | `int[] a = {10, 20, 30};` | Length is counted automatically at declaration |
| `System.arraycopy` | No, caller allocates `dest` | `arraycopy(src, 2, dest, 0, 3)` | Fifth argument is element count, not end index |
| `Arrays.copyOfRange` | Yes, returns a new array | `Arrays.copyOfRange(src, 1, 3)` | `from` is inclusive, `to` is exclusive |

The `java.util.Arrays` class also includes `sort` (ascending order), `binarySearch`, `equals`, and `fill` for common one-dimensional array tasks.

## Trace a positional update on a fixed-size array

This program demonstrates array declaration, default element values, index assignment, `length`, `System.arraycopy`, `Arrays.copyOfRange`, and enhanced `for` traversal.

```java
import java.util.Arrays;

public class Main {
    public static void main(String[] args) {
        int[] scores = new int[4];
        System.out.println("Default int[0]: " + scores[0]);
        String[] labels = new String[2];
        System.out.println("Default String[0]: " + labels[0]);

        scores[0] = 82;
        scores[1] = 91;
        scores[2] = 76;
        scores[3] = 88;

        System.out.println("Length: " + scores.length);
        System.out.println("Last element: " + scores[scores.length-1]);

        int sum = 0;
        for (int i = 0; i < scores.length; i++) {
            sum += scores[i];
        }
        System.out.println("Sum: " + sum);

        int[] copyManual = new int[3];
        System.arraycopy(scores, 1, copyManual, 0, 3);
        System.out.println("arraycopy slice: " + Arrays.toString(copyManual));

        int[] copyRange = Arrays.copyOfRange(scores, 1, 3);
        System.out.println("copyOfRange(1, 3): " + Arrays.toString(copyRange));

        int[] preset = {10, 20, 30};
        for (int value : preset) {
            System.out.print(value + " ");
        }
        System.out.println();
    }
}
```

Output when compiled and run:

```text
Default int[0]: 0
Default String[0]: null
Length: 4
Last element: 88
Sum: 337
arraycopy slice: [91, 76, 88]
copyOfRange(1, 3): [91, 76]
10 20 30 
```

Notice the difference between `arraycopy(scores, 1, copyManual, 0, 3)` and `Arrays.copyOfRange(scores, 1, 3)`: the `arraycopy` call takes a count of `3` elements (indices `1`, `2`, `3`), whereas `copyOfRange` takes an exclusive ending index `3` (so it copies only indices `1` and `2`).

## Check array size and the last valid position

Oracle's [Arrays tutorial](https://docs.oracle.com/javase/tutorial/java/nutsandbolts/arrays.html) shows an int array, zero-based indexing, and the length field. The report fixture uses three values and replaces one while preserving the number of array positions.

```java
final class ArrayProbe {
    public static void main(String[] args) {
        int[] readings = {5, 6, 9};
        readings[1] = 8;
        if (readings.length != 3 || readings[0] != 5
                || readings[readings.length - 1] != 9) {
            throw new AssertionError("array");
        }
        System.out.println(readings[1]);
    }
}
```

Saving a value into position one changes the second element and leaves the other positions and length alone. The fixture prints eight. A loop reading positions while index is below length visits the last valid index and stops. A test of only a middle position would miss an accidental upper-bound comparison that also attempts the length index. For a method that receives an array from elsewhere, handle empty input before deriving a last-element position.

## Guard bounds and distinguish the length field

- **Using `arr.length()` with parentheses.** For arrays, `length` is a field, not a method (`String` uses `length()`, `ArrayList` uses `size()`). Writing `arr.length()` fails to compile.
- **Off-by-one access at `arr[arr.length]`.** Indices start at `0`, so the final element is at `arr.length-1`. Accessing `arr[arr.length]` throws `ArrayIndexOutOfBoundsException`.
- **Putting a size inside brackets on declaration.** Writing `int[5] scores;` is a syntax error; size belongs only on the `new int[5]` creation expression.
- **Confusing reference assignment with copying.** `int[] b = a;` creates two references to one array, not two separate arrays.
- **Mixing up `arraycopy` count with `copyOfRange` end index.** `arraycopy` takes how many elements to copy; `copyOfRange` takes an exclusive upper index.

## Read array declarations and indices for the exam

- Recognize valid and invalid array declarations, creations (`new type[n]`), and brace initializers (`{...}`).
- State the default element values for arrays of primitives and object references.
- Trace loops over `0` to `arr.length-1` and identify when `ArrayIndexOutOfBoundsException` occurs.
- Distinguish `arr.length` (array field) from `String.length()` and `ArrayList.size()`.
- Predict the result of `System.arraycopy` and `Arrays.copyOfRange` calls, plus reference aliasing when two variables point to the same array.

## Test first, last, and unavailable positions

- An array holds a fixed number of elements of a single type, with its length established at creation.
- Valid array indices run from `0` through `arr.length-1`; out-of-range indices throw `ArrayIndexOutOfBoundsException`.
- Arrays created with `new` receive default element values (`0`, `0.0`, `false`, `'\u0000'`, or `null`).
- Array initializers like `{10, 20, 30}` size and populate the array in one declaration statement.
- Use `System.arraycopy` or `Arrays.copyOfRange` to copy elements into an independent array, and `Arrays.toString` to format an array for printing.
