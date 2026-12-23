---
id: jf-l-4.2
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-4.2]
lang: en
title: "Casting and promotion"
summary: "Which conversions need a cast, which ones the compiler inserts for you, and how promotion and integer division change the value inside an expression."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/specs/jls/se8/html/jls-5.html
    title: "Chapter 5. Conversions and Contexts (Oracle)"
    checked: 2026-12-23
    expect: ["the widening primitive conversions", "the narrowing primitive conversions", "never results in a run-time exception", "the n lowest order bits", "rounded to an integer value", "either operand is of type double", "operands are converted to type int", "narrowing primitive conversion may be used", "is assignment compatible"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/datatypes.html
    title: "Primitive Data Types (Oracle)"
    checked: 2026-12-23
    expect: ["8-bit signed two's complement integer", "declared but not initialized"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A capacity calculation converts after losing a fraction

A bug ticket reaches the dashboard team. Ana's code adds the temperature readings into an `int` and divides by the number of readings, also an `int`, then prints the result. The number looks plausible but is always a whole number, and a second symptom is worse: a counter declared as `byte` walks past 127 and starts printing negative values. Her reviewer says both symptoms come from the same place, conversions and promotion, and points to the chapter of the language specification that lists them.

The chapter is short and worth reading twice, because it decides what the compiler accepts, what a cast really does to the bits, and what type an expression has before any assignment happens.

## Widening, narrowing, and arithmetic promotion

### Two directions, widening and narrowing

The language specification calls the conversions on primitive types the widening primitive conversions and the narrowing primitive conversions. Widening goes to a type that can hold every value of the original type: byte to short, int, long, float or double; short to int, long, float or double; char to int, long, float or double; int to long, float or double; long to float or double; float to double. A widening primitive conversion never results in a run-time exception. It preserves the value exactly when you go from an integral type to another integral type, from byte, short or char to a floating point type, or from int to double. It can lose precision when you go from int to float, from long to float, or from long to double, because the result is a correctly rounded version of the integer value.

Narrowing is the other direction: short to byte or char; char to byte or short; int to byte, short or char; long to byte, short, char or int; float to byte, short, char, int or long; double to byte, short, char, int, long or float. A narrowing primitive conversion may lose information about the overall magnitude of a numeric value, and it may also lose precision and range.

### What a cast actually does

A narrowing conversion of a signed integer to an integral type simply discards all but the n lowest order bits, where n is the number of bits used to represent that type. That is why `(byte) 255` gives -1, and why a counter that walks past 127 prints a negative number: the sign bit of the bits that remain is set. A narrowing conversion of a floating-point number to an integral type takes two steps, and in the first step the floating-point value is rounded to an integer value, rounding toward zero. The fraction is dropped, not rounded to the nearest whole number, so `(int) 9.99` is 9.

### Which conversions an assignment allows

In an assignment, the type of the expression must be assignment compatible with the type of the variable. The conversions allowed in an assignment context are the identity conversion, a widening primitive conversion, a widening reference conversion, boxing and unboxing. A narrowing primitive conversion is not allowed, with one exception: it may be used if the type of the variable is byte, short or char and the value of the constant expression is representable in the type of the variable. That is why `byte theAnswer = 42;` compiles, while `short s = 123;` followed by `char c = s;` does not and would require a cast. If the type of the expression cannot be converted by a conversion permitted in an assignment context, then a compile-time error occurs.

### Numeric promotion inside an expression

Before an arithmetic operation runs, the operands are promoted. The rule is short: if either operand is of type double, the other is converted to double; otherwise, if either operand is of type float, the other is converted to float; otherwise, if either operand is of type long, the other is converted to long; otherwise both operands are converted to type int. That last case surprises people. `byte a = 5; byte b = 7; int sum = a + b;` compiles, because `a + b` is computed as `int`, while `byte a = 5; a = a + 1;` does not, because the result of `a + 1` is an `int` and putting it back into a `byte` would need a cast. The same promotion applies to the multiplicative operators, to addition and subtraction, to the comparisons, to equality and to the bitwise operators.

The same idea covers a single operand. Unary numeric promotion promotes an operand of compile-time type byte, short or char to a value of type int before the operation runs, and it applies to the operand of a unary plus, a unary minus, a bitwise complement and a shift operator.

### Integer division

When both operands of `/` are integers, the result is an integer and the fraction is dropped: `7 / 2` is 3, not 3.5. To keep the fraction, one of the operands must be a floating point value, so `7 / 2.0` is 3.5. This is not a cast problem and it is not an assignment problem. It happens inside the expression, before anything is stored.

### Six cases side by side

| Expression | Type of the result | Value | Why |
| --- | --- | --- | --- |
| `byte a + byte b` with 5 and 7 | int | 12 | both operands are converted to type int |
| `7 / 2` | int | 3 | integer division drops the fraction |
| `7 / 2.0` | double | 3.5 | one operand is a double |
| `(byte) 255` | byte | -1 | only the low order bits are kept |
| `(int) 9.99` | int | 9 | the value is rounded toward zero |
| `long wide = count` | long | the same value | widening needs no cast |

## Compare a cast before and after division

Ana rewrites the report with the conversions written out. The program below shows each case in one place, and it is the program she reviews the ticket with.

```java
public class Main {
    public static void main(String[] args) {
        // Widening: int to long needs no cast.
        int count = 1234567890;
        long wide = count;
        System.out.println("long " + wide);

        // Widening int to float can lose precision.
        float approx = count;
        System.out.println("difference " + (count-(int) approx));

        // Narrowing needs a cast and keeps only the low order bits.
        System.out.println("byte 255 " + (byte) 255);
        System.out.println("short " + Integer.toHexString((short) 0x12345678));

        // A cast of a floating point value to int drops the fraction.
        double price = 9.99;
        System.out.println("int part " + (int) price);

        // Binary numeric promotion: byte plus byte is done as int.
        byte a = 5;
        byte b = 7;
        int sum = a + b;
        System.out.println("sum " + sum);

        // Division of two ints drops the fraction.
        int half = 7 / 2;
        System.out.println("half " + half);
        double exact = 7 / 2.0;
        System.out.println("exact " + exact);
    }
}
```

The program prints:

```text
long 1234567890
difference -46
byte 255 -1
short 5678
int part 9
sum 12
half 3
exact 3.5
```

Read the interesting lines in order. Widening `count` to `long wide` needs no cast and keeps the value. Widening the same `int` to `float` loses precision, and casting that `float` back to `int` gives a number 46 lower than the original, which is the same loss the specification's own example prints. `(byte) 255` prints -1, because a byte keeps eight bits and 255 needs nine; `(short) 0x12345678` keeps the two low order bytes, 0x5678. `(int) price` prints 9, because the fraction of 9.99 is dropped toward zero. `a + b` prints 12 as an `int`, `7 / 2` prints 3, and `7 / 2.0` prints 3.5.

## Verify two cast placements with the same input

The [Java 8 specification on conversion contexts](https://docs.oracle.com/javase/specs/jls/se8/html/jls-5.html#jls-5.1.3) describes narrowing primitive conversions, and its [binary numeric promotion rules](https://docs.oracle.com/javase/specs/jls/se8/html/jls-5.html#jls-5.6.2) determine operand types before arithmetic. Apply both rules to a report verification.

```java
final class PromotionProbe {
    public static void main(String[] args) {
        int total = 7;
        int count = 2;
        double late = (double) (total / count);
        double early = (double) total / count;
        int truncated = (int) early;
        if (late != 3.0 || early != 3.5 || truncated != 3) {
            throw new AssertionError("conversion");
        }
        System.out.println(late + " " + early + " " + truncated);
    }
}
```

The first conversion occurs after integer division, so its double result has already lost the half. The early cast makes the division floating point. Narrowing that result to int then drops the fractional part for this in-range value. The output is `3.0 3.5 3`. An even dividend would hide the choice of cast placement. Use an odd fixture to identify the exact behavior. If the operation processes integers much larger than this sample, check the conversion's documented range and representation before choosing a storage type.

```oca-walkthrough
{
  "id": "jf-l-4-2-flow",
  "platform": "Java SE 8 foundations",
  "mode": "flow",
  "title": "Observe where conversion changes integer division",
  "caption": "Illustrative trace of the Java example verified with a native JDK.",
  "trademark": "Java and Oracle are registered trademarks of Oracle and its affiliates.",
  "nodes": [
    {
      "id": "step0",
      "label": "Divide the integers first"
    },
    {
      "id": "step1",
      "label": "Convert an operand first"
    },
    {
      "id": "step2",
      "label": "Narrow deliberately"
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
      "label": "Divide the integers first",
      "note": "Integer division of seven by two yields three. A later cast represents that result as 3.0.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Convert an operand first",
      "note": "The early cast makes one operand double and division retains the half.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Narrow deliberately",
      "note": "Casting 3.5 to int yields three for this in-range example.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Check the result type before storing a numeric conversion

- **Dividing two ints and expecting a fraction.** `7 / 2` is 3; make one operand a floating point value if you need 3.5.
- **Casting to narrow without thinking about the bits.** `(byte) 255` is -1, because the cast discards everything above the eight low order bits.
- **Assuming widening to float is exact.** int to float can lose precision, so a large `int` stored in a `float` and read back is not the same number.
- **Assigning an int expression to a byte variable.** `byte b = 5; b = b + 1;` is a compile-time error, because `b + 1` is an `int` and the assignment context does not allow narrowing.
- **Expecting a cast to round.** A cast of a floating point value to an integral type rounds toward zero, so `(int) 9.99` is 9 and not 10.
- **Reading the promotion table backwards.** The first operand does not win; the widest type among the two decides the type of the whole operation.

## Trace implicit and explicit conversions for the exam

- Know the widening primitive conversion list and the narrowing primitive conversion list.
- Know that widening never throws at run time, but that int to float can lose precision.
- Know that narrowing discards the low order bits and that float to int rounds toward zero.
- Know which conversions an assignment allows, and the constant expression exception for byte, short and char.
- Know the promotion order: double, then float, then long, then int.

## Place conversions where they preserve the needed value

- Widening goes to a larger type and needs no cast; narrowing goes to a smaller type and needs one.
- A widening conversion never fails at run time, but int to float can lose precision.
- A narrowing conversion keeps only the low order bits, so the sign of the value can change.
- Assignments allow widening, boxing, unboxing and a constant that fits, but not a narrowing conversion.
- Operands are promoted to the widest type in the expression, and two ints always divide to an int.
