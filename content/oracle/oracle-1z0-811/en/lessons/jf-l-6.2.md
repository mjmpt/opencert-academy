---
id: jf-l-6.2
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-6.2]
lang: en
title: "Formatting output and escape sequences"
summary: "How to format text and numbers with System.out.printf, String.format, format specifiers (%d, %s, %f, %.2f, %n), and Java escape sequences."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/data/numberformat.html
    title: "Formatting Numeric Print Output (Oracle)"
    checked: 2026-12-23
    expect: ["format and printf", "Format specifiers begin with"]
  - url: https://docs.oracle.com/javase/8/docs/api/java/util/Formatter.html
    title: "Formatter (Java Platform SE 8) (Oracle)"
    checked: 2026-12-23
    expect: ["formatted as a decimal integer", "formatted as a decimal number"]
  - url: https://docs.oracle.com/javase/tutorial/java/data/characters.html
    title: "Characters (Oracle)"
    checked: 2026-12-23
    expect: ["preceded by a backslash", "Insert a tab in the text"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## An output line has an incorrect delimiter or format type

An order-reporting utility builds console receipts using long `+` string concatenations. The output columns drift out of alignment whenever a price has one decimal digit (`49.5` instead of `49.50`) or an item count changes from one digit to two. On top of that, a junior developer pastes a Windows path `"C:\orders\receipt.txt"` into a `println` call, and the compiler rejects `\o` and `\r` as invalid or wrong escape sequences. A senior teammate asks for clean column formatting with `printf`, reusable formatted lines with `String.format`, and properly escaped strings. This lesson covers format specifiers, portable line breaks with `%n`, and escape sequences inside character and string literals.

## Format specifiers, escape sequences, and line endings

### Using System.out.printf, format, and String.format

`System.out` is a `java.io.PrintStream` object, which provides two equivalent formatting methods: `format` and `printf`. Both accept a format string followed by a variable-length list of arguments (`Object... args`), and an optional `Locale` as the first argument when you need region-specific number formatting.

When you want to build and store a formatted string instead of printing it immediately, call the static `String.format` method:

```java
String item = "Book";
int count = 2;
double price = 14.5;
System.out.printf("Bought %d %s(s) for $%.2f%n", count, item, price);
String saved = String.format("Total: $%.2f", count * price);
```

Both `System.out.printf` and `String.format` delegate to `java.util.Formatter` syntax. Notice that `printf` does not append a newline automatically like `println` does; you add `%n` whenever you want a line break.

### Common format specifiers: %d, %s, %f, %.2f, and %n

Format specifiers begin with a percent sign (`%`) and end with a conversion character. Between `%` and the conversion character, you may place optional flags, a minimum width, and a `.precision` value: `%[argument_index$][flags][width][.precision]conversion`.

Here are the core specifiers to know:

- `%d` formats an integral type (`byte`, `short`, `int`, `long`, and their wrappers) as a decimal integer. Passing a `double` or `String` to `%d` throws an `IllegalFormatConversionException` at runtime.
- `%s` formats any argument as a string by calling `toString()` (or printing `"null"` if the reference is `null`).
- `%f` formats floating-point values (`float`, `double`) as a decimal number. By default, `%f` displays six digits after the decimal point.
- `%.2f` sets precision to `2`, rounding the floating-point value to two decimal places (for example, `49.5` prints as `49.50` and `3.14159` prints as `3.14`).
- `%n` outputs the platform-specific line separator without consuming any argument from the argument list.

Width and flags let you align columns neatly. For example, `%6d` pads an integer on the left with spaces to at least 6 characters, `%-10s` left-justifies a string in a 10-character field, and `%05d` pads an integer with leading zeros.

### Portable %n versus \n and escape sequences

In a Java character or string literal, a character preceded by a backslash (`\`) is an **escape sequence** with special meaning to the compiler. You use escape sequences to represent whitespace controls or characters that would otherwise end the literal.

| Sequence or specifier | Where used | Meaning and behavior |
|---|---|---|
| `%n` | Format strings (`printf`, `format`) | Inserts platform-specific line separator (`\n` on Unix, `\r\n` on Windows) |
| `\n` | Any `String` or `char` literal | Inserts a newline (line feed) character literally |
| `\t` | Any `String` or `char` literal | Inserts a horizontal tab at that point in the text |
| `\"` | Any `String` or `char` literal | Inserts a literal double-quote `"` without ending the string |
| `\\` | Any `String` or `char` literal | Inserts a literal backslash `\` character |
| `\'` | `char` or `String` literal | Inserts a literal single-quote `'` (needed in `char q = '\'';`) |

Always prefer `%n` over `\n` inside `printf` and `String.format` format strings so your output uses the line ending expected by the host operating system. Outside format strings, such as inside `println`, `%n` is printed literally as two characters (`%` and `n`), so use `\n` or separate `println` calls there. Remember that a literal backslash in a file path must be doubled (`\\`), and a literal percent sign inside a `printf` format string must be doubled (`%%`).

## Verify an exact output string from a known fixture

The developer rewrites the receipt generator in `Main.java`. It aligns columns using `printf` with width and precision specifiers, saves a reusable receipt summary with `String.format`, tests a French `Locale` to show locale-aware decimal formatting, and prints a Windows path and quoted status using escape sequences.

```java
import java.util.Locale;

public class Main {
    public static void main(String[] args) {
        String item = "Keyboard";
        int qty = 3;
        double unitPrice = 49.5;
        double total = qty * unitPrice;

        System.out.printf("Item\tQty\tTotal%n");
        System.out.printf("%-10s\t%3d\t$%7.2f%n", item, qty, total);

        String line = String.format(Locale.US, "Order: %d x %s = %.2f", qty, item, total);
        System.out.println(line);

        String frLine = String.format(Locale.FRANCE, "France locale: %.2f", total);
        System.out.println(frLine);

        System.out.println("Log message: \"Saved\"\nPath: C:\\orders\\receipt.txt");
    }
}
```

Compiling and running `Main` produces:

```text
Item	Qty	Total
Keyboard  	  3	$ 148.50
Order: 3 x Keyboard = 148.50
France locale: 148,50
Log message: "Saved"
Path: C:\orders\receipt.txt
```

Look closely at the output: `%-10s` pads `"Keyboard"` with two trailing spaces to reach width 10, `%3d` right-aligns `3` with two leading spaces, and `%7.2f` formats `148.5` as ` 148.50`. Under `Locale.FRANCE`, `%.2f` switches the decimal separator from `.` to `,`. In the final `println`, `\"` prints literal double quotes, `\n` breaks the line, and each `\\` prints one backslash.

## Check an exact formatted row including its line terminator

Oracle's [Formatting Numeric Print Output tutorial](https://docs.oracle.com/javase/tutorial/java/data/numberformat.html) shows printf-style format conversions and the platform-dependent newline from `%n`. The Java 8 [Formatter reference](https://docs.oracle.com/javase/8/docs/api/java/util/Formatter.html) also documents percent escaping. The report fixture formats an ASCII label and an integer percentage.

```java
import java.util.Locale;

final class FormatProbe {
    public static void main(String[] args) {
        String row = String.format(Locale.ROOT, "%s	%d%%%n", "batch", 75);
        String expected = "batch	75%" + System.lineSeparator();
        if (!expected.equals(row)) {
            throw new AssertionError("report format");
        }
        System.out.print(row);
    }
}
```

The `%s` consumes the string and `%d` consumes the integer. The separate `%%` contributes a percent sign without consuming another argument. The Java escape sequence `\t` inserts a tab in the string before its format is interpreted. The `%n` conversion inserts the platform's line separator. The assertion checks the exact row using that same platform contract. A text table displayed in a browser may hide the difference between whitespace columns. Verify the actual characters when the output is read by another program.

## Match placeholders to their argument types

- **Passing the wrong argument type to `%d` or `%f`.** Passing a `double` to `%d` or an `int` to `%f` compiles cleanly, then throws `IllegalFormatConversionException` at runtime.
- **Forgetting `%n` at the end of `printf`.** Unlike `println`, `printf` and `format` do not move to a new line automatically, so consecutive calls run together on one line.
- **Using `\n` instead of `%n` in format strings, or `%n` inside `println`.** `\n` hardcodes a single line-feed character inside format strings instead of the platform line separator, while `System.out.println("%n")` prints the literal characters `%n`.
- **Leaving a single backslash in a path literal.** Writing `"C:\orders\receipt.txt"` fails to compile because `\o` is not a valid Java escape sequence; always escape backslashes as `\\`.
- **Writing a bare `%` inside a `printf` format string.** A lone `%` (such as `"100% done"`) is read as a broken format specifier and throws `UnknownFormatConversionException`; write `%%` for a literal percent sign.

## Recognize supported substitutions for the exam

- Match `%d`, `%s`, `%f`, `%.2f`, and `%n` to their valid Java argument types and predict the exact rounded output of `%.2f` and default `%f` (six decimal places).
- Distinguish between `System.out.printf` (prints to console and returns `PrintStream`) and `String.format` (returns a `String` without printing).
- Identify valid escape sequences (`\t`, `\n`, `\"`, `\'`, `\\`, `\r`, `\b`, `\f`) and count the characters produced in a string containing escapes.
- Recognize that `%n` produces the platform-dependent line separator and does not consume an argument from `args`.

## Verify spaces, percent signs, and final newlines

- `System.out.printf` and `System.out.format` are equivalent methods for formatted printing, while `String.format` returns a formatted `String` for later reuse.
- Format specifiers start with `%` and use converters such as `d` (decimal integer), `s` (string), `f` (floating-point decimal), `.2f` (two decimal places), and `n` (platform line separator).
- Width and alignment flags like `%-10s` (left-justified) and `%7.2f` control column spacing.
- Escape sequences begin with `\` inside character and string literals: `\t` inserts a tab, `\n` inserts a newline, `\"` inserts a double quote, and `\\` inserts a backslash.
- Use `%n` in format strings for portable newlines and `%%` when you need a literal percent sign.
