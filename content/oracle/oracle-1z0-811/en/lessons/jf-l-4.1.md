---
id: jf-l-4.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-4.1]
lang: en
title: "Variables and primitive types"
summary: "The eight primitive types, how fields get default values while local variables do not, and how to write a literal with the type you mean."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/datatypes.html
    title: "Primitive Data Types (Oracle)"
    checked: 2026-12-23
    expect: ["seven other primitive data types", "all variables must first be declared", "declared but not initialized", "never assigns a default value"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/variables.html
    title: "Variables (Oracle)"
    checked: 2026-12-23
    expect: ["exactly one copy of this variable", "only visible to the methods", "Variable names are case-sensitive", "capitalize the first letter"]
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/classvars.html
    title: "Understanding Class Members (Oracle)"
    checked: 2026-12-23
    expect: ["associated with the class", "value of this field cannot change", "spelled in uppercase letters"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A retry counter has the wrong type or initial value

A ticket lands on the team board. Rui, a junior developer, wrote a class that keeps one reading per machine and reports the totals. When he runs it, every field he never set prints as `0`, `0.0` or `false`, and one line that reads a counter into a local variable fails to compile with a message about a variable that might not have been initialized. He is confused, because he thought Java gives every variable a starting value. He also wants to know whether the number `8900000000` fits in an `int`.

The reviewer opens the primitive data types page and the variables page. The answer has three parts: which variables get a default and which do not, how big each primitive type is, and how to write a literal so that it has the type you mean.

## Primitive declarations and final variables

### Four kinds of variables

The Java programming language defines four kinds of variables. Instance variables, also called non-static fields, are declared without the `static` keyword, and their values are unique to each instance of a class: the current speed of one bicycle is independent from the current speed of another. Class variables are declared with the `static` modifier, and that tells the compiler that there is exactly one copy of this variable in existence, no matter how many times the class is instantiated; the number of gears of a kind of bicycle is a good example. Local variables hold the temporary state of a method. There is no special keyword for them, the location decides it, and they are only visible to the methods in which they are declared. Parameters, such as `args` in `public static void main(String[] args)`, are always variables and never fields.

Naming follows a few conventions. Variable names are case-sensitive, so `gear` and `Gear` are different names. A name of one word is spelled in all lowercase letters, and a name of more than one word capitalizes the first letter of each subsequent word, as in `gearRatio` and `currentGear`. A field that stores a constant value changes the pattern and is written in uppercase with underscores between the words.

### Eight primitive types

The Java programming language is statically typed, which means that all variables must first be declared before they can be used, and the declaration states the type. Besides `int`, the language supports seven other primitive data types. `byte` is an 8-bit signed two's complement integer with a minimum value of -128 and a maximum value of 127. `short` is a 16-bit signed two's complement integer from -32,768 to 32,767. `int` is a 32-bit signed two's complement integer from -2^31 to 2^31-1, and it is the default type for integer values. `long` is a 64-bit two's complement integer, for values wider than `int` provides. `float` is a single-precision 32-bit IEEE 754 floating point. `double` is a double-precision 64-bit IEEE 754 floating point, the general default choice for decimal values, and the type that should never be used for precise values such as currency. `boolean` has only two possible values, true and false, and it represents one bit of information even though its size is not precisely defined. `char` is a single 16-bit Unicode character, from '\u0000' to '\uffff'.

### Fields get defaults, local variables do not

It is not always necessary to assign a value when a field is declared. Fields that are declared but not initialized will be set to a reasonable default by the compiler, and that default is generally zero or null depending on the data type. The tutorial adds that relying on such default values is generally considered bad programming style. Local variables are different: the compiler never assigns a default value to an uninitialized local variable. If you cannot initialize it where it is declared, assign it a value before you attempt to use it, because accessing an uninitialized local variable will result in a compile-time error. That is the error Rui hit.

### Writing literals

A literal is the source code representation of a fixed value, written directly in your code without requiring computation. An integer literal is of type `long` if it ends with the letter `L` or `l`; otherwise it is of type `int`. The tutorial recommends the upper case `L`, because the lower case `l` is hard to distinguish from the digit 1. Integer literals can be written in decimal, in hexadecimal with the prefix `0x`, and in binary with the prefix `0b`. A floating-point literal is of type `float` if it ends with the letter `F` or `f`; otherwise its type is `double`, and it can optionally end with the letter `D` or `d`. Scientific notation uses `e` or `E`, so `1.234e2` is a `double` with the value 123.4. Use single quotes for `char` literals and double quotes for `String` literals. There is also a special `null` literal that can be used as a value for any reference type, but never for a variable of a primitive type.

### Underscores in numeric literals

In Java SE 7 and later, any number of underscore characters can appear anywhere between digits in a numerical literal. This lets you group digits and improves readability, as in `8_900_000_000L`. Underscores can only be placed between digits. You cannot place them at the beginning or end of a number, adjacent to a decimal point in a floating point literal, prior to an `F` or `L` suffix, or in positions where a string of digits is expected. So `999_99_9999_L` is invalid, while `5_2` is fine.

### Constants with final

A field declared with `static` is associated with the class rather than with any object, so every instance sees the same copy. Adding `final` indicates that the value of this field cannot change, and the compiler rejects any attempt to assign it again. By convention, the names of constant values are spelled in uppercase letters, with the underscore character separating the words, as in `static final int NUM_GEARS = 6`.

### The eight types at a glance

| Type | Size | Default value for a field | Range |
| --- | --- | --- | --- |
| `byte` | 8 bits, signed | `0` | -128 to 127 |
| `short` | 16 bits, signed | `0` | -32,768 to 32,767 |
| `int` | 32 bits, signed | `0` | -2^31 to 2^31-1 |
| `long` | 64 bits, signed | `0L` | -2^63 to 2^63-1 |
| `float` | 32 bits, IEEE 754 | `0.0f` | given in the language specification |
| `double` | 64 bits, IEEE 754 | `0.0d` | given in the language specification |
| `char` | 16 bits, Unicode | `'\u0000'` | 0 to 65,535 |
| `boolean` | one bit of information, size not precisely defined | `false` | true and false |

## Trace initial values and intentional updates

The program below declares every field and prints it, then declares a group of local variables written with the literal forms that matter. It is the class Rui should have written first, and it answers both of his questions in one run.

```java
public class Main {
    static byte fieldByte;
    static short fieldShort;
    static int fieldInt;
    static long fieldLong;
    static float fieldFloat;
    static double fieldDouble;
    static char fieldChar;
    static boolean fieldBoolean;
    static String fieldString;
    static final int MAX_GEARS = 6;

    public static void main(String[] args) {
        System.out.println("byte " + fieldByte);
        System.out.println("short " + fieldShort);
        System.out.println("int " + fieldInt);
        System.out.println("long " + fieldLong);
        System.out.println("float " + fieldFloat);
        System.out.println("double " + fieldDouble);
        System.out.println("char " + ((int) fieldChar));
        System.out.println("boolean " + fieldBoolean);
        System.out.println("String " + fieldString);

        int local = 0;
        long population = 8_900_000_000L;
        float ratio = 0.75f;
        double scientific = 1.234e2;
        char letter = 'C';
        boolean ready = true;

        System.out.println("local " + local);
        System.out.println("population " + population);
        System.out.println("ratio " + ratio);
        System.out.println("scientific " + scientific);
        System.out.println("letter " + letter);
        System.out.println("ready " + ready);
        System.out.println("gears " + MAX_GEARS);
    }
}
```

The program prints:

```text
byte 0
short 0
int 0
long 0
float 0.0
double 0.0
char 0
boolean false
String null
local 0
population 8900000000
ratio 0.75
scientific 123.4
letter C
ready true
gears 6
```

The first block shows the defaults: `0` for the integral types, `0.0` for `float` and `double`, `false` for `boolean`, and `null` for the `String` field. The `char` field prints as `0` because the program casts it to `int` first; a `char` holds a number, not a letter, until you assign one. The second block shows the literal forms. `8_900_000_000L` needs the `L` suffix because the value is wider than `int`, the underscores only group digits for the reader, `0.75f` needs the `f` suffix because a floating-point literal with no suffix is a `double`, and `1.234e2` prints as 123.4 because scientific notation is another way of writing the same value.

## Verify a final variable alongside a mutable counter

Oracle's [primitive types tutorial](https://docs.oracle.com/javase/tutorial/java/nutsandbolts/datatypes.html) defines default values for fields and notes that local variables need definite assignment before use. The [variable tutorial](https://docs.oracle.com/javase/tutorial/java/nutsandbolts/variables.html) describes local variables, fields, variables passed as parameters, and class variables. The example uses fields and local variables in a small counter.

```java
final class VariableProbe {
    private static int observed;

    public static void main(String[] args) {
        final int planned = 3;
        int remaining = planned;
        if (observed != 0) {
            throw new AssertionError("initial field");
        }
        remaining--;
        if (remaining != 2 || planned != 3) {
            throw new AssertionError("local state");
        }
        System.out.println(planned + ":" + remaining);
    }
}
```

The static field initially reads zero. Both local variables are assigned before their first read. The final declaration prevents a second assignment to planned, but the distinct remaining counter can change. Try making remaining uninitialized in a scratch copy to test the compiler's requirement. The output is `3:2`. When the final variable instead holds an object reference, field or collection mutations can still occur if that object permits them. Use a separate abstraction if the task requires immutable contents.

## Separate final references from immutable objects

- **Assuming a local variable has a default.** Fields do, local variables do not, and using an uninitialized local variable is a compile-time error.
- **Writing a large number with no suffix.** `8900000000` is wider than `int`, so without the `L` suffix the compiler rejects the literal.
- **Writing `float ratio = 0.75;`.** A floating-point literal with no suffix is a `double`, and a `double` does not fit into a `float` without a cast, so the `f` suffix is the short way out.
- **Trusting the defaults.** The tutorial calls reliance on default values bad programming style; assign the field yourself where it belongs.
- **Putting an underscore in the wrong place.** `999_99_9999_L` is invalid, because an underscore cannot sit before the `L` suffix or next to a decimal point.
- **Mixing up the quotes.** `'C'` is a `char` and `"C"` is a `String`, and the two are not interchangeable.

## Recognize declared and initialized variables for the exam

- Know the eight primitive types and the size of each one.
- Know the default value of each type for a field, and know that local variables get no default at all.
- Know the `L` and `F` suffixes, and know that a floating-point literal with no suffix is a `double`.
- Know where underscores may and may not appear in a numeric literal.
- Know that a `static final` field is a constant and that constant names are conventionally spelled in uppercase letters.

## Check the original and updated values

- Java is statically typed, so every variable is declared with a type before it can be used.
- Four kinds of variables: instance fields, class fields, local variables and parameters.
- Eight primitive types: `byte`, `short`, `int`, `long`, `float`, `double`, `char` and `boolean`.
- Uninitialized fields get a default, usually zero or null, but a local variable must be initialized before use.
- Integer literals are `int` unless they end with `L`, and floating-point literals are `double` unless they end with `F`.
- Underscores group digits and may only sit between digits, and a `static final` field is the constant.
