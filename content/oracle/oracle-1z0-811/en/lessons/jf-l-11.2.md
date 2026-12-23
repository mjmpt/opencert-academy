---
id: jf-l-11.2
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-11.2, j8f-11.3, j8f-11.4]
lang: en
title: "Working with ArrayList and comparing it to arrays"
summary: "How to create and manipulate a generic ArrayList, traverse its elements with loops and Iterator, and choose between an array and an ArrayList."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/8/docs/api/java/util/ArrayList.html
    title: "ArrayList (Java Platform SE 8) (Oracle)"
    checked: 2026-12-23
    expect: ["implementation of the List interface", "capacity grows automatically"]
  - url: https://docs.oracle.com/javase/tutorial/collections/interfaces/list.html
    title: "The List Interface (Oracle)"
    checked: 2026-12-23
    expect: ["may contain duplicate elements", "numerical position in the list"]
  - url: https://docs.oracle.com/javase/tutorial/collections/interfaces/collection.html
    title: "The Collection Interface (Oracle)"
    checked: 2026-12-23
    expect: ["three ways to traverse collections", "only safe way to modify"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A growing report needs to distinguish indices from values

You are migrating a fixed-size `String[10]` checklist in a deployment tool because teams now add and remove steps dynamically at runtime. A junior developer tries `ArrayList<int>` and gets a compile error, then switches to `ArrayList<Integer>` and removes items inside an enhanced `for` loop, which throws `ConcurrentModificationException`. Choosing `ArrayList` with the right wrapper type, methods, and traversal pattern solves both errors cleanly.

## ArrayList size, methods, and element operations

### Creating an ArrayList with generics and wrapper types

`ArrayList<E>` in `java.util` is a resizable-array implementation of the `List` interface. Unlike an array, an `ArrayList` grows automatically as elements are added and shrinks when elements are removed. Like all `List` implementations, it keeps elements in sequence, supports positional access by index starting at `0`, and may contain duplicate elements as well as `null`.

Because generics require reference types, you cannot write `ArrayList<int>` or `ArrayList<double>`. Instead, use wrapper classes from `java.lang` such as `Integer`, `Double`, or `Boolean`. Java's diamond operator (`<>`, added in Java SE 7) lets you omit the type argument on the right side:

```java
import java.util.ArrayList;
import java.util.List;

List<String> names = new ArrayList<>();
ArrayList<Integer> scores = new ArrayList<>();
```

Programmers often declare the variable with the interface type `List<String>` and instantiate `new ArrayList<>()`, or use `ArrayList<String>` on both sides. Note that `ArrayList` lives in `java.util`, so you must import it (along with `List` or `Iterator` if used).

### Core ArrayList methods: add, get, set, remove, size, contains

The `ArrayList` API gives you methods to add, inspect, replace, and remove elements:

- `add(E e)` appends `e` to the end of the list and returns `true`.
- `add(int index, E element)` inserts `element` at `index` and shifts existing elements from `index` onward one position to the right.
- `get(int index)` returns the element at `index` without modifying the list.
- `set(int index, E element)` replaces the element at `index` and returns the previous value.
- `remove(int index)` removes the element at `index`, shifts subsequent elements to the left, and returns the removed element.
- `remove(Object o)` removes the first occurrence of `o` (using `equals`) if present, and returns `true` if the list changed.
- `size()` returns the current number of elements as an `int`.
- `isEmpty()` returns `true` when `size()` is `0`.
- `contains(Object o)` returns `true` if the list holds at least one matching element.
- `indexOf(Object o)` and `lastIndexOf(Object o)` return the first or last matching index, or `-1` if not found.
- `clear()` removes every element from the list, leaving it empty.

Watch out for `ArrayList<Integer>`: `list.remove(1)` calls `remove(int index)` and deletes index `1`, whereas `list.remove(Integer.valueOf(1))` calls `remove(Object o)` and deletes the value `1`. Calling `get`, `set`, or `remove(int)` with an index less than `0` or greater than or equal to `size()` throws `IndexOutOfBoundsException`.

Also keep `Arrays.asList(...)` distinct from `new ArrayList<>(...)`. Calling `Arrays.asList` returns a fixed-size `List` backed by the original array: changes write through to the array, and calling `add` or `remove` is unsupported because arrays cannot resize. Passing `Arrays.asList(...)` into `new ArrayList<>(Arrays.asList(...))` creates an independent, resizable `ArrayList`.

### Traversing an ArrayList with for, enhanced for, and Iterator

You can walk an `ArrayList` in three common ways:

1. **Indexed `for` loop**: Use `for (int i = 0; i < list.size(); i++)` and `list.get(i)` when you need the index or want to replace elements with `list.set(i, ...)`.
2. **Enhanced `for` loop**: Use `for (String s : list)` for clean read-only traversal in sequence. Do not add or remove elements directly on `list` inside an enhanced `for` loop, because `ArrayList` iterators are fail-fast and throw `ConcurrentModificationException`.
3. **`Iterator<E>`**: Call `list.iterator()` to obtain an `Iterator` with `hasNext()`, `next()`, and `remove()`. Calling `it.remove()` is the only safe way to remove the current element during iteration.

```java
Iterator<String> it = names.iterator();
while (it.hasNext()) {
    if (it.next().startsWith("tmp")) {
        it.remove();
    }
}
```

Each call to `it.remove()` deletes the last element returned by `it.next()`, and you may call `it.remove()` at most once per `it.next()`. Note that if you modify an `ArrayList` structurally through `list.add` or `list.remove` after creating an `Iterator`, the iterator fails fast and throws `ConcurrentModificationException`. For lists that need backward traversal or element replacement during iteration, `list.listIterator()` returns a `ListIterator<E>` with `hasPrevious()`, `previous()`, `set(E)`, and `add(E)`.

### Comparing arrays and ArrayList

Both store ordered elements by zero-based index, yet their rules differ in ways that the 1Z0-811 exam tests frequently.

| Feature | Array (`type[]`) | `ArrayList<E>` |
|---|---|---|
| Size behavior | Fixed at creation | Resizable, grows and shrinks automatically |
| Element types | Primitives or object references | Object references only (use wrappers for primitives) |
| Element count | `arr.length` (field, no parentheses) | `list.size()` (method, with parentheses) |
| Read and update | `arr[i]` and `arr[i] = val` | `list.get(i)` and `list.set(i, val)` |
| Built-in search or delete | No direct instance methods | `contains(o)`, `indexOf(o)`, `remove(i)`, `remove(o)` |
| Print directly | Prints type and hash code unless using `Arrays.toString` | Prints `[a, b, c]` via `toString()` |

Choose a plain array when the count is fixed and memory or primitive performance matters. Choose `ArrayList` when items are added or removed dynamically or when `List` methods make the code clearer.

## Add, remove, and traverse a known record list

This program builds a deployment task list, exercises `add`, `get`, `set`, `contains`, `size`, and both forms of `remove`, filters safely with an `Iterator`, and demonstrates `remove(int)` versus `remove(Integer)` on a list of integers.

```java
import java.util.ArrayList;
import java.util.Iterator;
import java.util.List;

public class Main {
    public static void main(String[] args) {
        List<String> tasks = new ArrayList<>();
        tasks.add("Build");
        tasks.add("Test");
        tasks.add("Deploy");
        tasks.add(1, "Lint");

        System.out.println("Initial list: " + tasks);
        System.out.println("Size: " + tasks.size());
        System.out.println("Item at 2: " + tasks.get(2));
        System.out.println("Contains Lint: " + tasks.contains("Lint"));

        String replaced = tasks.set(2, "Verify");
        System.out.println("Replaced: " + replaced);
        System.out.println("After set: " + tasks);

        tasks.remove("Lint");
        System.out.println("After remove(\"Lint\"): " + tasks);

        Iterator<String> it = tasks.iterator();
        while (it.hasNext()) {
            String item = it.next();
            if (item.equals("Verify")) {
                it.remove();
            }
        }
        System.out.println("After Iterator remove: " + tasks);

        List<Integer> codes = new ArrayList<>();
        codes.add(10);
        codes.add(20);
        codes.add(30);
        codes.remove(1);
        codes.remove(Integer.valueOf(30));
        System.out.println("Remaining codes: " + codes);
    }
}
```

Output when compiled and run:

```text
Initial list: [Build, Lint, Test, Deploy]
Size: 4
Item at 2: Test
Contains Lint: true
Replaced: Test
After set: [Build, Lint, Verify, Deploy]
After remove("Lint"): [Build, Verify, Deploy]
After Iterator remove: [Build, Deploy]
Remaining codes: [10]
```

On `codes`, `codes.remove(1)` removes element `20` (at index `1`), and `codes.remove(Integer.valueOf(30))` removes the `Integer` object `30`, leaving `[10]`.

## Compare removing an element by index and by value

The Java 8 [ArrayList API](https://docs.oracle.com/javase/8/docs/api/java/util/ArrayList.html) documents two remove methods, one taking an index and another taking an object. The fixture uses integers so the two calls are easy to confuse but visibly different.

```java
import java.util.ArrayList;
import java.util.Arrays;

final class ListProbe {
    public static void main(String[] args) {
        ArrayList<Integer> ids = new ArrayList<>(Arrays.asList(7, 1, 8));
        Integer removed = ids.remove(0);
        boolean removedByValue = ids.remove(Integer.valueOf(8));
        int sum = 0;
        for (int id : ids) {
            sum += id;
        }
        if (removed != 7 || !removedByValue || ids.size() != 1 || sum != 1) {
            throw new AssertionError("list removal");
        }
        System.out.println(sum);
    }
}
```

The first call interprets zero as a position and returns seven. The second explicitly supplies an Integer object, so it removes the matching value and reports success. The result contains just one. Removing changes the list size and subsequent positions. A long-running iteration should not modify the list through an unrelated structural call. Use a documented iteration-safe operation or collect the changes for a separate phase. Test both overloads with a position that differs from the stored value.

```oca-walkthrough
{
  "id": "jf-l-11-2-flow",
  "platform": "Java SE 8 foundations",
  "mode": "flow",
  "title": "Distinguish two ArrayList removal overloads",
  "caption": "Illustrative trace of the Java example verified with a native JDK.",
  "trademark": "Java and Oracle are registered trademarks of Oracle and its affiliates.",
  "nodes": [
    {
      "id": "step0",
      "label": "Call the index overload"
    },
    {
      "id": "step1",
      "label": "Call the object overload"
    },
    {
      "id": "step2",
      "label": "Verify the resulting collection"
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
      "label": "Call the index overload",
      "note": "The primitive int zero selects the first position and returns seven.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Call the object overload",
      "note": "Integer.valueOf(8) selects removal of the matching stored object.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Verify the resulting collection",
      "note": "The list retains only one and the enhanced loop observes that value.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Choose the intended removal overload

- **Using primitive types in generics.** `ArrayList<int>` fails to compile; always use a wrapper class such as `ArrayList<Integer>`.
- **Confusing `remove(int)` with `remove(Object)` on `ArrayList<Integer>`.** Passing a plain `int` like `remove(2)` deletes the element at index `2`, not the value `2`.
- **Modifying the list inside an enhanced `for` loop.** Calling `list.remove(...)` or `list.add(...)` during `for (String s : list)` throws `ConcurrentModificationException`; use `Iterator.remove()` instead.
- **Writing `list.length` or `list.size` without parentheses.** `ArrayList` uses the `size()` method, while arrays use the `length` field.
- **Using `add(index, element)` beyond `size()`.** Inserting at index `size()` appends to the end and is valid, while any index greater than `size()` throws `IndexOutOfBoundsException`.

## Trace ArrayList methods and iteration for the exam

- Write imports and declarations for `ArrayList<E>` using wrapper types and the diamond operator `<>`.
- Trace list contents and return values after `add`, `add(index, element)`, `get`, `set`, `remove(index)`, `remove(Object)`, `size`, and `contains`.
- Distinguish `remove(int)` from `remove(Integer)` in `ArrayList<Integer>`.
- Identify safe vs unsafe removal during traversal with `for`, enhanced `for`, and `Iterator`.
- Compare arrays and `ArrayList` across sizing, primitive support, syntax, and `length` vs `size()`.

## Verify list shape after each modification

- `ArrayList<E>` is a resizable, ordered `List` implementation in `java.util` that stores object references and allows duplicates and `null`.
- Primitives must be stored using wrapper types such as `Integer`, `Double`, or `Boolean`.
- Key operations include `add`, `get`, `set`, `remove`, `size`, and `contains`, with `set` and `remove(int)` returning the old element.
- Traverse with an indexed `for` loop, an enhanced `for` loop, or an `Iterator`; use `Iterator.remove()` to delete elements safely while iterating.
- Arrays have fixed length and hold primitives directly via `[]` and `.length`, while `ArrayList` resizes dynamically and uses methods such as `.size()`.
