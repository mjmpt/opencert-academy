---
id: jf-l-6.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-6.1]
lang: en
title: "Essential String methods and zero-based indexing"
summary: "How to inspect, search, slice, transform, and concatenate immutable String objects using core methods while avoiding StringIndexOutOfBoundsException."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/data/manipstrings.html
    title: "Manipulating Characters in a String (Oracle)"
    checked: 2026-12-23
    expect: ["Indices begin at 0", "throws a StringIndexOutOfBoundsException"]
  - url: https://docs.oracle.com/javase/tutorial/java/data/strings.html
    title: "Strings (Oracle)"
    checked: 2026-12-23
    expect: ["String class is immutable", "create and return a new string"]
  - url: https://docs.oracle.com/javase/8/docs/api/java/lang/String.html
    title: "String (Java Platform SE 8) (Oracle)"
    checked: 2026-12-23
    expect: ["Returns the length of this string", "Returns true if and only if"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A parser slices a label at the wrong index

A support portal ingests product SKU labels typed by warehouse staff, such as `"  sku:java8-guide  "`. A junior developer files a bug ticket: after calling `raw.trim()` and `raw.toUpperCase()`, the variable `raw` still contains leading spaces and lowercase letters. Worse, when the parser tries to extract the text after the colon using `substring`, an unexpected input with no colon crashes the batch job with `StringIndexOutOfBoundsException`. Lesson 4.3 introduced `String` literals, `new String`, and immutability. This lesson covers the `String` methods tested on the exam, how zero-based indexing works for `charAt` and `substring`, and why chaining or reassigning return values is required.

## String length, search positions, and substring endpoints

### String immutability and basic inspection methods

In Java, the `String` class is immutable: once a `String` object is created, its characters cannot be altered. Methods that look like modifiers actually create and return a new string with the updated characters, leaving the original string untouched. Whenever you call `trim()`, `toUpperCase()`, `toLowerCase()`, `replace()`, or `concat()`, you must assign the returned `String` to a variable (or chain another call onto it) or the result is discarded.

To measure a string and read individual characters, use `length()` and `charAt(int index)`:

- `length()` returns the number of `char` units in the string as an `int`. Notice the parentheses: arrays use a `.length` field, while `String` uses a `.length()` method.
- `charAt(int index)` returns the `char` at the specified zero-based position. Indices begin at `0`, so the first character sits at `0` and the last character sits at `length()-1`.

```java
String code = "Java8";
int size = code.length();
char first = code.charAt(0);
char last = code.charAt(size-1);
```

Here `size` is `5`, `first` is `'J'`, and `last` is `'8'`. Passing a negative index or an index greater than or equal to `length()` to `charAt` throws `StringIndexOutOfBoundsException`.

### Searching with indexOf, contains, and startsWith

Before slicing a string, locate or verify its contents using search methods:

- `indexOf(int ch)` and `indexOf(String str)` scan forward from index `0` and return the index of the first match, or `-1` if the character or substring is absent. Overloaded versions `indexOf(int ch, int fromIndex)` and `indexOf(String str, int fromIndex)` start scanning from `fromIndex`.
- `contains(CharSequence s)` returns `true` if and only if the string contains the specified character sequence. Because `String` implements `CharSequence`, pass any `String` directly to `contains`.
- `startsWith(String prefix)` tests whether the string begins with the exact `prefix` and returns a `boolean`. An overloaded `startsWith(String prefix, int toffset)` checks starting at `toffset`.

When `indexOf` returns `-1`, never pass that `-1` directly into `charAt` or `substring` without checking first.

### Slicing with substring and index boundaries

The `substring` method has two overloads that extract part of a string into a new `String`:

- `substring(int beginIndex)` starts at `beginIndex` and runs through the end of the string.
- `substring(int beginIndex, int endIndex)` starts at `beginIndex` and stops at `endIndex-1`. The character at `endIndex` is excluded.

Because `endIndex` is exclusive, `endIndex-beginIndex` equals the length of the returned substring. A subtle legal boundary exists: `substring(str.length())` is valid and returns an empty string `""`, because `substring` accepts an index equal to the string's length to mean the end of the string. Passing a negative index, an index greater than `length()`, or `beginIndex > endIndex` throws `StringIndexOutOfBoundsException`.

### Transforming and joining strings

The following table compares the core inspection, transformation, and search methods of `String`:

| Method | Return type | Behavior and edge case |
|---|---|---|
| `length()` | `int` | Character count; empty `""` returns `0` |
| `charAt(int index)` | `char` | Valid range `0` to `length()-1`; throws on invalid index |
| `substring(int begin, int end)` | `String` | Includes `begin`, excludes `end`; `begin == end` yields `""` |
| `indexOf(String str)` | `int` | First matching index from left, or `-1` if not found |
| `toUpperCase()` / `toLowerCase()` | `String` | Returns a copy converted to upper or lower case |
| `trim()` | `String` | Returns a copy with leading and trailing whitespace removed |
| `replace(old, new)` | `String` | Replaces all matching `char` or `CharSequence` occurrences |
| `contains(CharSequence s)` | `boolean` | `true` if sequence is present; case-sensitive |
| `startsWith(String prefix)` | `boolean` | `true` if string starts with `prefix`; case-sensitive |
| `concat(String str)` | `String` | Returns `this` followed by `str`; throws if `str` is `null` |

Two details often trip up callers. First, `replace` replaces every occurrence (whether you pass two `char` values or two `CharSequence` values such as `String`), not only the first match. Second, `concat(String str)` requires a non-null `String` argument and throws a `NullPointerException` if passed `null`, unlike `+` which converts `null` to `"null"`. Remember that all of these methods are case-sensitive: `"Java".startsWith("java")` is `false`.

## Trace a method call with a known record

To resolve the SKU ticket, the developer assigns the return value of `trim()` to a new variable, checks `indexOf(':')` before slicing, chains transformations cleanly, and guards against out-of-bounds positions.

```java
public class Main {
    public static void main(String[] args) {
        String raw = "  sku:java8-guide  ";
        String clean = raw.trim();

        System.out.println("Raw length: " + raw.length());
        System.out.println("Clean: [" + clean + "], length: " + clean.length());
        System.out.println("Raw unchanged (immutable): [" + raw + "]");

        String upper = clean.toUpperCase();
        String lower = upper.toLowerCase();
        System.out.println("Upper: " + upper);
        System.out.println("Lower: " + lower);

        System.out.println("startsWith(\"sku:\"): " + clean.startsWith("sku:"));
        System.out.println("contains(\"java8\"): " + clean.contains("java8"));

        int colonIdx = clean.indexOf(':');
        int missingIdx = clean.indexOf("python");
        System.out.println("Index of ':': " + colonIdx);
        System.out.println("Index of \"python\": " + missingIdx);
        System.out.println("charAt(0): " + clean.charAt(0));
        System.out.println("charAt(last): " + clean.charAt(clean.length()-1));

        String prefix = clean.substring(0, colonIdx);
        String name = clean.substring(colonIdx + 1);
        System.out.println("Prefix: " + prefix);
        System.out.println("Name: " + name);

        String dashed = name.replace('-', '_');
        String updated = dashed.replace("guide", "manual");
        String tagged = updated.concat("_v8");
        System.out.println("Replaced and concat: " + tagged);

        try {
            char bad = clean.charAt(clean.length());
            System.out.println(bad);
        } catch (StringIndexOutOfBoundsException e) {
            System.out.println("Caught out of bounds: " + e.getClass().getSimpleName());
        }
    }
}
```

Compiling and running `Main` produces:

```text
Raw length: 19
Clean: [sku:java8-guide], length: 15
Raw unchanged (immutable): [  sku:java8-guide  ]
Upper: SKU:JAVA8-GUIDE
Lower: sku:java8-guide
startsWith("sku:"): true
contains("java8"): true
Index of ':': 3
Index of "python": -1
charAt(0): s
charAt(last): e
Prefix: sku
Name: java8-guide
Replaced and concat: java8_manual_v8
Caught out of bounds: StringIndexOutOfBoundsException
```

Notice how `raw` stays 19 characters long with its spaces intact even after `trim()` produces `clean`. Extracting `clean.substring(0, 3)` returns `"sku"` (indices 0, 1, and 2, stopping before index 3), while `clean.charAt(clean.length())` triggers `StringIndexOutOfBoundsException` because the valid indices run from `0` to `14`.

## Parse a status with a missing-marker fallback

Oracle's [Manipulating Characters in a String tutorial](https://docs.oracle.com/javase/tutorial/java/data/manipstrings.html) extracts a substring using an inclusive start and an exclusive end. The [String API](https://docs.oracle.com/javase/8/docs/api/java/lang/String.html#indexOf-java.lang.String-) documents the failure value of the search. Adapt both to an audit record with a known status prefix.

```java
final class StringMethodsProbe {
    private static String status(String line) {
        String marker = "state=";
        int offset = line.indexOf(marker);
        return offset < 0 ? "missing" : line.substring(offset + marker.length());
    }

    public static void main(String[] args) {
        if (!"ready".equals(status("state=ready"))
                || !"hold".equals(status("R14 state=hold"))
                || !"missing".equals(status("R15"))) {
            throw new AssertionError("status parsing");
        }
        System.out.println(status("state=ready"));
    }
}
```

Position zero is a valid match, position four is also valid in the second fixture, and negative one marks absence. The line's source format determines how to treat a marker at the very end. Java's substring would return an empty string in that case, so reporting missing and reporting an empty value can remain separate. A test of only a middle position would miss a guard that accidentally rejects zero.

```oca-walkthrough
{
  "id": "jf-l-6-1-flow",
  "platform": "Java SE 8 foundations",
  "mode": "flow",
  "title": "Find the marker before extracting its suffix",
  "caption": "Illustrative trace of the Java example verified with a native JDK.",
  "trademark": "Java and Oracle are registered trademarks of Oracle and its affiliates.",
  "nodes": [
    {
      "id": "step0",
      "label": "Search the String"
    },
    {
      "id": "step1",
      "label": "Check for absence"
    },
    {
      "id": "step2",
      "label": "Extract the measured suffix"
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
      "label": "Search the String",
      "note": "indexOf gives the first match offset, including zero for a leading marker.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Check for absence",
      "note": "A negative result selects missing and never calls substring.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Extract the measured suffix",
      "note": "Add the marker width to a valid offset and read from that position.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Check negative search results before slicing

- **Ignoring the return value of `String` methods.** Calling `s.trim();` or `s.replace('a', 'b');` without assigning the result leaves `s` completely unchanged because `String` objects are immutable.
- **Using `str.length()` as an index in `charAt`.** Because indexing starts at `0`, the final character is at `str.length()-1`; calling `charAt(str.length())` throws `StringIndexOutOfBoundsException`.
- **Expecting `substring(begin, end)` to include `end`.** The character at `endIndex` is excluded, so `"abcde".substring(1, 3)` returns `"bc"`, not `"bcd"`.
- **Forgetting that `indexOf` returns `-1` when missing.** Passing an unchecked `indexOf` result into `substring` or `charAt` fails at runtime with `StringIndexOutOfBoundsException`.
- **Assuming `trim()` removes spaces inside the string.** `trim()` strips only leading and trailing whitespace; spaces in the middle of the text remain untouched.

## Predict String method results for the exam

- Trace chained `String` calls such as `s.trim().toUpperCase().substring(1, 4)` and identify what value each step returns versus what `s` still holds.
- Compute exact zero-based indices for `charAt`, `indexOf`, and both overloads of `substring`.
- Distinguish between valid boundary calls like `s.substring(s.length())` (returns `""`) and invalid calls like `s.charAt(s.length())` (throws `StringIndexOutOfBoundsException`).
- Know that `replace`, `contains`, and `startsWith` are case-sensitive and that `concat` only accepts a `String`.

## Verify position zero and the exclusive end

- `String` objects are immutable; methods like `trim`, `toUpperCase`, `toLowerCase`, `replace`, and `concat` always return a new `String` rather than modifying the original.
- Character positions start at `0` and end at `length()-1`; invalid indices throw `StringIndexOutOfBoundsException`.
- `substring(beginIndex, endIndex)` includes `beginIndex` and excludes `endIndex`, while `substring(beginIndex)` runs to the end of the string.
- `indexOf` returns the zero-based position of the first match or `-1` if absent, whereas `contains` and `startsWith` return `boolean`.
- Always capture the return value of `String` transformation methods when you need the modified text.
