---
id: jf-l-8.3
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-8.3, j8f-8.4]
lang: en
title: "Comparing primitives, objects, and Strings"
summary: "Why == compares values on primitives and references on objects, and how equals, equalsIgnoreCase, and compareTo compare String content and order."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/op2.html
    title: "Equality, Relational, and Conditional Operators (Oracle)"
    checked: 2026-12-23
    expect: ["equality and relational operators", "two primitive values are equal"]
  - url: https://docs.oracle.com/javase/tutorial/java/data/comparestrings.html
    title: "Comparing Strings and Portions of Strings (Oracle)"
    checked: 2026-12-23
    expect: ["Compares two strings lexicographically", "ignoring differences in case"]
  - url: https://docs.oracle.com/javase/8/docs/api/java/lang/String.html
    title: "String (Java Platform SE 8) (Oracle)"
    checked: 2026-12-23
    expect: ["same sequence of characters", "string from the pool"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A label comparison changes when data comes from a new object

You are reviewing a pull request for an authentication helper written by a junior developer. Two bugs show up in the ticket queue within an hour of deployment. First, users who type `"admin"` into the sign-in form are rejected even though the expected role string is `"admin"`, because the input came from a newly built `String` object and the code checked `role == "admin"`. Second, a sorting helper that orders customer codes alphabetically prints wrong results whenever codes differ in capitalization. The developer assumed `==` checks text equality everywhere and expected `compareTo` to return only `-1`, `0`, or `1`. Knowing how Java compares primitive values, object references, and `String` characters solves both defects cleanly.

## Primitive equality, reference identity, and String ordering

### How == compares primitives versus object references

The equality and relational operators in Java include `==` (equal to) and `!=` (not equal to). Keep in mind that you must use `==`, not the assignment operator `=`, when testing if two primitive values are equal. On primitive types such as `int`, `double`, `boolean`, and `char`, `==` compares the actual values stored in the variables.

```java
int countA = 10;
int countB = 10;
char letter = 'A';
char code = 65;
System.out.println(countA == countB);
System.out.println(letter == code);
```

Both lines print `true`. Even though `letter` uses a character literal and `code` uses a numeric literal, both hold the same numeric value `65`, so `==` returns `true`.

On reference types (objects), `==` behaves differently. A reference variable does not hold the object's fields directly; it holds a reference to an object in memory. Therefore, `==` between two object references checks whether both variables refer to the exact same object instance, not whether two separate objects happen to contain identical data.

This distinction matters constantly with `String` objects. All literal strings and string-valued constant expressions in Java are interned in a private pool maintained by the `String` class. Two identical literals such as `"guest"` and `"guest"` point to the same pooled `String` instance, so `==` happens to return `true`. However, creating a string with `new String("guest")`, reading user input, or building a string at runtime produces a distinct `String` object outside the literal pool. Comparing two separate `String` objects with `==` returns `false` even when their characters match.

```java
String literal = "guest";
String built = new String("guest");
System.out.println(literal == built);
System.out.println(literal.equals(built));
```

Here `literal == built` prints `false`, while `literal.equals(built)` prints `true`. Always use methods, not `==`, to compare `String` content.

### Comparing String content with equals and equalsIgnoreCase

The `String` class provides `equals(Object anObject)` to test character-by-character equality. It returns `true` if and only if the argument is not `null` and is a `String` object that represents the same sequence of characters as the target string. Notice that `equals` is case-sensitive, so `"Admin".equals("admin")` returns `false`.

When case differences should not matter, use `equalsIgnoreCase(String anotherString)`. Two strings are considered equal ignoring case if they have the same length and corresponding characters match after case folding (`Character.toUpperCase` or `Character.toLowerCase` produces the same result, or the characters match with `==`). If the argument is `null`, both `equals` and `equalsIgnoreCase` return `false`.

```java
String expected = "Active";
String fromForm = "active";
System.out.println(expected.equals(fromForm));
System.out.println(expected.equalsIgnoreCase(fromForm));
```

The first call prints `false` and the second prints `true`. Be careful with `null` on the left side of the dot: if a variable `input` is `null`, calling `input.equals("Active")` throws a `NullPointerException`. Writing `"Active".equals(input)` or checking `input != null` first avoids that crash, because a string literal is never `null` and `equals` handles a `null` argument by returning `false`.

### Comparing String order with compareTo

When you need to sort or rank strings rather than just test equality, use `compareTo(String anotherString)`. It compares two strings lexicographically based on the Unicode value of each character and returns an `int`:

- **Negative integer (`< 0`)**: the calling string lexicographically precedes the argument string.
- **Zero (`0`)**: the two strings are equal; `compareTo` returns `0` exactly when `equals` returns `true`.
- **Positive integer (`> 0`)**: the calling string lexicographically follows the argument string.

If the two strings differ at one or more index positions, let `k` be the smallest index where they differ. The method returns `this.charAt(k)-anotherString.charAt(k)`. That is why `"apple".compareTo("banana")` returns `-1` (`'a'` minus `'b'`), while `"Alpha".compareTo("alpha")` returns `-32` (`'A'` is 65 and `'a'` is 97, so `65-97` equals `-32`). Never check `result == -1` or `result == 1`; always check `< 0`, `== 0`, or `> 0`.

If there is no index where the characters differ (one string is a prefix of the other), the shorter string precedes the longer one, and `compareTo` returns `this.length()-anotherString.length()`. For example, `"cat".compareTo("catalog")` returns `-4`. For case-insensitive ordering, `String` also defines `compareToIgnoreCase(String str)`.

### Choosing the right comparison tool

| Comparison form | What it compares | Return type | Case-sensitive | Safe for String content |
|---|---|---|---|---|
| `==` on primitives | Primitive values | `boolean` | N/A | N/A (primitives only) |
| `==` on objects | Object references in memory | `boolean` | N/A | No, fails on distinct `String` objects |
| `equals(Object)` | Exact character sequence | `boolean` | Yes | Yes |
| `equalsIgnoreCase(String)` | Characters ignoring case | `boolean` | No | Yes |
| `compareTo(String)` | Unicode lexicographic order | `int` (`< 0`, `0`, `> 0`) | Yes | Yes |

## Compare equal Strings with distinct identities

The team updates the authentication and sorting utilities into a small verification program. Notice how primitives, pooled literals, `new String` instances, case-insensitive role names, and `compareTo` signs all behave in one run.

```java
public class Main {
    public static void main(String[] args) {
        int portA = 8080;
        int portB = 8080;
        char gradeChar = 'A';
        char gradeCode = 65;

        System.out.println("Primitive int ==: " + (portA == portB));
        System.out.println("Primitive char ==: " + (gradeChar == gradeCode));

        String lit1 = "guest";
        String lit2 = "guest";
        String obj1 = new String("guest");
        String obj2 = new String("guest");

        System.out.println("lit1 == lit2: " + (lit1 == lit2));
        System.out.println("lit1 == obj1: " + (lit1 == obj1));
        System.out.println("obj1 == obj2: " + (obj1 == obj2));
        System.out.println("lit1.equals(obj1): " + lit1.equals(obj1));
        System.out.println("obj1.equals(obj2): " + obj1.equals(obj2));

        String roleInput = "Admin";
        System.out.println("equals \"admin\": " + roleInput.equals("admin"));
        System.out.println("equalsIgnoreCase \"admin\": " + roleInput.equalsIgnoreCase("admin"));

        System.out.println("\"apple\".compareTo(\"banana\"): " + "apple".compareTo("banana"));
        System.out.println("\"banana\".compareTo(\"banana\"): " + "banana".compareTo("banana"));
        System.out.println("\"banana\".compareTo(\"apple\"): " + "banana".compareTo("apple"));
        System.out.println("\"Alpha\".compareTo(\"alpha\"): " + "Alpha".compareTo("alpha"));
        System.out.println("\"cat\".compareTo(\"catalog\"): " + "cat".compareTo("catalog"));
    }
}
```

```text
Primitive int ==: true
Primitive char ==: true
lit1 == lit2: true
lit1 == obj1: false
obj1 == obj2: false
lit1.equals(obj1): true
obj1.equals(obj2): true
equals "admin": false
equalsIgnoreCase "admin": true
"apple".compareTo("banana"): -1
"banana".compareTo("banana"): 0
"banana".compareTo("apple"): 1
"Alpha".compareTo("alpha"): -32
"cat".compareTo("catalog"): -4
```

The output confirms the root cause of both tickets. Both `lit1` and `lit2` refer to the same interned literal, so `lit1 == lit2` is `true`, whereas `obj1` and `obj2` are distinct heap objects so `==` returns `false` while `equals` returns `true`. The `compareTo` calls return exact character or length differences (`-32` for `'A'` versus `'a'`, and `-4` for `"cat"` versus `"catalog"`), proving why callers must test the sign of the returned `int` rather than comparing to `-1` or `1`.

## Test String content independently of object identity

The [Java 8 String API](https://docs.oracle.com/javase/8/docs/api/java/lang/String.html#equals-java.lang.Object-) defines equality by character sequence. Its [compareTo reference](https://docs.oracle.com/javase/8/docs/api/java/lang/String.html#compareTo-java.lang.String-) defines lexicographic order, and the [Java 8 equality operators specification](https://docs.oracle.com/javase/specs/jls/se8/html/jls-15.html#jls-15.21.3) describes reference equality. The fixture constructs a separate object on purpose to make the distinction observable.

```java
final class CompareProbe {
    public static void main(String[] args) {
        String stored = "east";
        String parsed = new String("east");
        String later = "west";
        if (stored == parsed || !stored.equals(parsed)
                || stored.compareTo(parsed) != 0 || stored.compareTo(later) >= 0) {
            throw new AssertionError("comparison");
        }
        System.out.println(stored.equals(parsed));
    }
}
```

The printed value is true. The two references denote distinct objects with the same text. Comparing content with equals answers the lookup question. Checking the sign of compareTo answers the sorting question. Test negative, zero, and positive comparison outcomes if a report relies on ordering. A client normally has no need to construct a new String merely to compare text. The separate object in this fixture is a control for reference identity.

## Choose equals or compareTo according to the test

- **Using == to compare String content.** Comparing two `String` objects with `==` tests reference identity, not text. It can appear to work on string literals during quick tests and then fail in production on strings built with `new String` or read from input.
- **Confusing = with == in conditions.** A single `=` is assignment. Writing `if (flag = true)` assigns `true` to a `boolean` variable instead of comparing, and on `int` variables it fails to compile.
- **Calling equals on a null reference.** Invoking `userInput.equals("admin")` when `userInput` is `null` throws a `NullPointerException`. Put the non-null literal first (`"admin".equals(userInput)`) or guard with `userInput != null`.
- **Testing compareTo for exact -1 or 1.** `compareTo` returns any negative or positive `int`, such as `-32` or `-4`. Always compare the result against `0` (`< 0`, `== 0`, `> 0`).
- **Forgetting that uppercase precedes lowercase in Unicode.** Because `'Z'` (90) is less than `'a'` (97), `"Zebra".compareTo("apple")` returns a negative value. Use `compareToIgnoreCase` when uppercase and lowercase letters should sort together.

## Read comparison outcomes for the exam

- Predict the `boolean` result when comparing primitive variables (including `char` and numeric types) with `==`.
- Distinguish between two string literals (`==` is `true` due to interning) and `new String(...)` objects (`==` is `false`, `equals` is `true`).
- Know that `equals` is case-sensitive and returns `false` for `null` arguments, while `equalsIgnoreCase` ignores case.
- Identify the sign and meaning of `compareTo` return values: negative when the receiver comes first, `0` when equal, positive when the receiver comes second.
- Compute small `compareTo` examples such as `"A".compareTo("a")` or prefix strings of different lengths.

## Verify equality and order with separate fixtures

- On primitive types, `==` and `!=` compare values directly.
- On reference types such as `String`, `==` compares object references (whether both variables point to the same object).
- String literals are interned in a shared pool, while `new String(...)` creates a separate object, so `==` is unreliable for text comparison.
- `equals` checks exact, case-sensitive character equality; `equalsIgnoreCase` compares characters without regard to case.
- `compareTo` returns an `int` representing lexicographic order based on Unicode values: `< 0`, `0`, or `> 0`.
- Always check the sign of `compareTo` against `0` rather than testing for `-1` or `1`.
