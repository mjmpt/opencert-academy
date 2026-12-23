---
id: jf-l-4.3
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-4.3]
lang: en
title: "String variables"
summary: "How to create strings, why they cannot be changed once they are made, and how to move between numbers and strings."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/data/strings.html
    title: "Strings (Oracle)"
    checked: 2026-12-23
    expect: ["strings are objects", "series of characters in your code", "The String class is immutable", "create and return a new string", "Strings are more commonly concatenated", "literal strings to span lines"]
  - url: https://docs.oracle.com/javase/8/docs/api/java/lang/String.html
    title: "Class String (Oracle)"
    checked: 2026-12-23
    expect: ["class represents character strings", "Strings are constant", "String objects are immutable", "String concatenation is implemented", "to the end of this string"]
  - url: https://docs.oracle.com/javase/tutorial/java/data/converting.html
    title: "Converting Between Numbers and Strings (Oracle)"
    checked: 2026-12-23
    expect: ["converts a string to an object", "The valueOf class method", "primitive type to a string"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A label variable is confused with its object identity

Ken, a junior developer, writes a small label builder for a report. He has `String label = "total";` and on the next line he calls `label.toUpperCase();`, then prints `label`. The output is `total`, not `TOTAL`, and he files a question asking whether the method is broken or whether his build is stale.

The reviewer replies with one sentence: the method never changed the string, it returned a new one. That sentence is the whole lesson, because it decides how you write every line that touches text, and the same idea shows up again when you build a report line from numbers.

## String references, literals, and immutability

### Strings are objects

In the Java programming language, strings are objects. A string is a series of characters in your code that is enclosed in double quotes, and the `String` class provides the operations you perform on them. Enclosing your character string within double quotes automatically creates a new `String` object. The class documentation puts it the same way: the `String` class represents character strings, and all string literals in Java programs, such as `"abc"`, are implemented as instances of this class. `String` is not a primitive type, but it has the special support of the language, so it is easy to think of it as one.

### Two ways to create a string

The shortest way is a literal: `String greeting = "Hello";`. The second way is a constructor that takes a `char[]`: `String built = new String(letters);`. Both give you a `String` holding the same characters, and the literal form is the one you will write most of the time. A third form appears when you build text from pieces, with the `+` operator or with `concat()`, and both of those create a new string as well.

### Strings cannot be changed

The `String` class is immutable, so that once it is created a `String` object cannot be changed. The class has a number of methods that appear to modify strings, but since strings are immutable, what these methods really do is create and return a new string that contains the result of the operation. That is the answer to Ken's question: `toUpperCase()` returned a new string, and the program threw the old one away by not keeping the result. The class documentation says the same thing from the other side: strings are constant, their values cannot be changed after they are created, and because `String` objects are immutable they can be shared.

### Concatenation with + and with concat()

The `concat()` method returns a new string that is the first string with the second one added to it at the end, so `"cares".concat("s")` returns `"caress"`. Strings are more commonly concatenated with the `+` operator, as in `"Hello," + " world" + "!"`. A concatenation can be a mixture of any objects: for each object that is not a `String`, its `toString()` method is called to convert it to a `String`. The class documentation adds that string concatenation is implemented through the `StringBuilder` or `StringBuffer` class and its `append` method, and that string conversions are implemented through the `toString` method defined by `Object` and inherited by all classes.

The language does not permit literal strings to span lines in source files, so a long message is broken over several lines with `+` at the end of each line.

### Numbers and strings, in both directions

To go from a number to a string, concatenate it with an empty string, as in `String s1 = "" + i;`, or use `String.valueOf(i)`. Each of the wrapper classes also has a `toString()` method that converts its primitive type to a string, for example `Integer.toString(i)` and `Double.toString(d)`. To go the other way, the wrapper classes `Integer`, `Double`, `Float`, `Long` and `Short` each provide a class method named `valueOf` that converts a string to an object of that type. Each of those classes also provides a `parseXXXX()` method, such as `parseFloat()`, that converts a string to a primitive number, and since a primitive type is returned instead of an object, `parseFloat()` is the more direct of the two.

### The moves at a glance

| What you want | Code | Result |
| --- | --- | --- |
| A string from a literal | `String a = "Hello";` | a `String` object |
| A string from characters | `String b = new String(letters);` | a `String` object |
| A new string with more text | `a + "!"` | a new `String`, `a` unchanged |
| The letters in upper case | `a.toUpperCase()` | a new `String`, `a` unchanged |
| A number as text | `String.valueOf(4)` | the `String` `"4"` |
| Text as a number | `Float.parseFloat("2.5")` | the primitive `float` 2.5 |

## Create and merge text while preserving the original

Ken fixes his label builder, and the program below shows the four moves he needed: create a string, build a new one with `+`, print a number through `+`, and turn text back into a number.

```java
public class Main {
    public static void main(String[] args) {
        // A string literal creates the String object for you.
        String greeting = "Hello";
        System.out.println(greeting);

        // A new String built from a char array holds the same characters.
        char[] letters = { 'h', 'e', 'l', 'l', 'o' };
        String built = new String(letters);
        System.out.println(built);

        // Strings are immutable, so + returns a new string.
        String first = "ab";
        String joined = first + "cd";
        System.out.println("first " + first);
        System.out.println("joined " + joined);

        // The + operator converts another type with toString.
        int tickets = 4;
        System.out.println("tickets " + tickets);

        // Numbers to strings, and a string back to a number.
        String asText = String.valueOf(tickets);
        String fromDouble = Double.toString(3.5);
        float parsed = Float.parseFloat("2.5");
        System.out.println(asText);
        System.out.println(fromDouble);
        System.out.println(parsed);
    }
}
```

The program prints:

```text
Hello
hello
first ab
joined abcd
tickets 4
4
3.5
2.5
```

The third and fourth lines are the point of the lesson. `first` still prints `ab` after `joined` was built from it, because `+` created a new string instead of changing the old one. The line `tickets 4` shows the `+` operator calling `toString()` on the `int` for you. The last three lines show both directions of conversion: `String.valueOf(tickets)` and `Double.toString(3.5)` produce text, and `Float.parseFloat("2.5")` produces a `float` that the program prints as 2.5.

## Keep an original String when constructing a labeled copy

Oracle's [Strings tutorial](https://docs.oracle.com/javase/tutorial/java/data/strings.html) describes creating strings from literals and discusses concatenation and immutability. In the adapted report only the constructed display label includes a prefix.

```java
final class StringProbe {
    public static void main(String[] args) {
        String location = "east";
        String original = location;
        location = "rack:" + location;
        if (!"east".equals(original) || !"rack:east".equals(location)) {
            throw new AssertionError("string values");
        }
        System.out.println(original + " " + location);
    }
}
```

The assignment to original initially shares a reference, but concatenation constructs the value assigned back to location. Nothing mutates the original String. The output confirms both values: `east rack:east`. If a variable may contain null, invoking a method through it would fail. Compare against a nonnull expected value in this simple type-specific case, or establish a null policy for more general comparisons. Interning can make two literal references point to one String, so don't use identity as the report's value comparison.

## Handle null and compare values deliberately

- **Calling a method and ignoring the result.** `label.toUpperCase()` returns a new string; if you do not keep it, the old string is unchanged and your code looks broken.
- **Writing `new String("Hello")` when a literal will do.** The literal form is shorter, and the class documentation says all string literals are instances of the class.
- **Expecting a literal to span two lines.** The language does not permit it, so break the line with `+` at the end of each part.
- **Assuming `+` only joins strings.** It converts any other object with `toString()`, which is why `"tickets " + tickets` prints `tickets 4`.
- **Mixing up the two directions.** `String.valueOf` and the wrapper `toString` methods go from a number to text, while the `parse` methods and the wrapper `valueOf` methods go from text to a number.
- **Forgetting that the result must be stored.** Every method that looks like a change returns a new string, so the useful line is always `label = label.toUpperCase();`.

## Trace String initialization for the exam

- Know that strings are objects and the two ways to create one, a literal and `new String(char[])`.
- Know that the `String` class is immutable and that its methods return new strings.
- Know that `+` concatenates and that it converts another object with `toString()`.
- Know `String.valueOf` and `toString()` for number to string, and the `parse` methods for string to number.
- Know that a literal string cannot span lines in a source file.

## Check assigned values and reference identity separately

- A string is a series of characters enclosed in double quotes, and strings are objects of the `String` class.
- Two common ways to create one: a literal and `new String(char[])`.
- Strings are immutable, so every method that looks like a change returns a new string.
- `+` and `concat()` both return a new string, and `+` converts other objects with `toString()`.
- Numbers become text with `String.valueOf` or `toString`, and text becomes a number with the `parse` methods.
