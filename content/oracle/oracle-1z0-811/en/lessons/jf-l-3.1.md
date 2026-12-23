---
id: jf-l-3.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-3.1, j8f-3.2]
lang: en
title: "Naming conventions and reserved words"
summary: "Class names, method names, variable names and constant names follow fixed conventions, and a fixed list of keywords cannot be used as identifiers."
origin: ai-draft
sources:
  - url: https://www.oracle.com/java/technologies/javase/codeconventions-namingconventions.html
    title: "Code Conventions for the Java Programming Language: 9. Naming Conventions (Oracle)"
    checked: 2026-12-23
    expect: ["Class names should be nouns", "Methods should be verbs", "should be short yet meaningful", "should be all uppercase"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/_keywords.html
    title: "Java Language Keywords (Oracle)"
    checked: 2026-12-23
    expect: ["const and goto are reserved", "but they are actually literals", "as identifiers in your programs"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/variables.html
    title: "Variables (Oracle)"
    checked: 2026-12-23
    expect: ["Variable names are case-sensitive", "in all lowercase letters", "keyword or reserved word"]
  - url: https://docs.oracle.com/javase/specs/jls/se8/html/jls-3.html
    title: "Chapter 3. Lexical Structure (Oracle)"
    checked: 2026-12-23
    expect: ["reserved for use as keywords", "cannot have the same spelling", "formed from ASCII letters"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A code review flags an identifier and unclear names

A pull request arrives from a new developer on the team. The code works, but the review is long. A class is called `data2`. A method is called `DoStuff`. A constant is written as `maxWidth` in lower case and is reassigned in two places. One variable is called `class`, which does not compile, and the developer has replaced it with `theClass`, which does. Another name is `x1`, and nobody can tell what it holds. None of these are logic errors. They are naming errors, and naming errors cost the team every time someone reads the code at two in the morning. The conventions exist for that reason. This lesson gives you the rules, the list of words you may not use as names, and the small set of literals that look like keywords but are not.

## Java 8 names, reserved words, and comments

### Why names have rules

Naming conventions make programs more understandable by making them easier to read. They can also give information about the function of the identifier, for example whether it is a constant, a package or a class, which helps in understanding the code. The rules are not decoration. A name that follows the convention tells the reader what kind of thing it is before they read its type.

The conventions page gives a rule for each kind of identifier. Packages use an all-lowercase prefix such as com, edu, gov, mil, net or org, followed by components that follow the organization's own rules. Classes and interfaces, methods, variables and constants each have their own line, summarized in the table below.

### The convention table

| Identifier type | Rule for naming | Example |
|---|---|---|
| Package | All-lowercase prefix from a top-level domain, then internal components | com.sun.eng |
| Class | A noun, in mixed case, first letter of each internal word capitalized | Raster, ImageSprite |
| Interface | Capitalized like class names | RasterDelegate, Storing |
| Method | A verb, mixed case, first letter lowercase | run, runFast, getBackground |
| Variable | Mixed case with a lowercase first letter, internal words capitalized | myWidth, gearRatio |
| Constant | All uppercase with words separated by underscores | MIN_WIDTH, MAX_WIDTH |

The page adds two cautions. Use whole words and avoid acronyms and abbreviations, unless the abbreviation is much more widely used than the long form, such as URL or HTML. And variable names should not start with an underscore or a dollar sign, even though both are allowed.

### Variables and the case rule

Variable names are case-sensitive. A variable's name can be any legal identifier: an unlimited-length sequence of Unicode letters and digits, beginning with a letter, the dollar sign or the underscore character. The convention is to begin with a letter, not with a dollar sign or an underscore, and the dollar sign is never used at all by convention. White space is not permitted.

Subsequent characters may be letters, digits, dollar signs or underscores. When choosing a name, use full words instead of cryptic abbreviations. That makes your code easier to read and understand, and in many cases self-documenting: fields named cadence, speed and gear are much more intuitive than abbreviated versions such as s, c and g.

The spelling rule is short. If the name consists of only one word, spell that word in all lowercase letters. If it consists of more than one word, capitalize the first letter of each subsequent word, as in gearRatio and currentGear. If the variable stores a constant value, such as `static final int NUM_GEARS = 6`, the convention changes: capitalize every letter and separate subsequent words with the underscore character. By convention the underscore is never used elsewhere.

One-character variable names should be avoided except for temporary throwaway variables. The common names for those are i, j, k, m and n for integers, and c, d and e for characters. Variable names should be short yet meaningful, and the choice should be mnemonic, meaning designed to indicate to the casual observer the intent of its use.

### The reserved words

The Java language has a fixed list of keywords. You cannot use any of the following as identifiers in your programs. The list has fifty entries, formed from ASCII letters, and it includes words you will meet soon such as class, public, static, void, int, if, else, for, while, return and new.

Two entries are special. The keywords const and goto are reserved, even though they are not currently used. The reason is practical: reserving them may allow a Java compiler to produce better error messages if these C++ keywords incorrectly appear in programs. So a developer coming from C++ cannot name a variable goto, and cannot use const as a modifier.

Three more words look like keywords but are not. The values true, false and null might seem like keywords, but they are actually literals. You cannot use them as identifiers in your programs either, which is why the review comment on the variable named `class` was right: it is on the keyword list, and the compiler refuses it.

### What the language specification adds

The Java Language Specification states the same rules from the compiler's side. An identifier cannot have the same spelling as a keyword, a boolean literal, or the null literal, or a compile-time error occurs. Two identifiers are the same only if they are identical, meaning they have the same Unicode character for each letter or digit. Identifiers that look the same on screen may yet be different, for example a Latin capital A and a Greek capital alpha.

That last point explains a strange class of bug. A name copied from a document or a chat message can contain a look-alike character from another script, The compiler treats it as a different name and reports that it cannot find the symbol, a message that makes no sense to the person who wrote it. The fix is to retype the name.

## Read declarations and separate comments from source code

The developer renames everything in the pull request. The class stays a noun, the method becomes a verb phrase, the constants go upper case with underscores, the variables go mixed case, and the throwaway loop counters keep the single letters the conventions allow. The developer also keeps a variable that holds no value yet, to show that the null literal is a value and not a name.

```java
public class Main {
    static final int MAX_WIDTH = 999;
    static final int MIN_WIDTH = 4;

    public static void main(String[] args) {
        int myWidth = 20;
        int gearRatio = 6;
        char c = 'w';
        int i = 3;
        String label = null;

        System.out.println("MAX_WIDTH = " + MAX_WIDTH);
        System.out.println("MIN_WIDTH = " + MIN_WIDTH);
        System.out.println("myWidth = " + myWidth);
        System.out.println("gearRatio = " + gearRatio);
        System.out.println("i = " + i);
        System.out.println("c = " + c);
        System.out.println("label = " + label);
        System.out.println();

        reportWidth(20);
        reportWidth(1200);
        reportWidth(2);
    }

    static void reportWidth(int width) {
        if (width > MAX_WIDTH) {
            System.out.println(width + " is above MAX_WIDTH");
        } else if (width < MIN_WIDTH) {
            System.out.println(width + " is below MIN_WIDTH");
        } else {
            System.out.println(width + " is inside the allowed range");
        }
    }
}
```

The output is:

```text
MAX_WIDTH = 999
MIN_WIDTH = 4
myWidth = 20
gearRatio = 6
i = 3
c = w
label = null

20 is inside the allowed range
1200 is above MAX_WIDTH
2 is below MIN_WIDTH
```

Each name in that program follows one rule. `Main` is a class name, a noun in mixed case. `MAX_WIDTH` and `MIN_WIDTH` are class constants, all uppercase with words separated by underscores, and both are declared final so nobody can reassign them. `myWidth` and `gearRatio` are variables in mixed case with a lowercase first letter. `i` and `c` are the temporary single letters the conventions allow. `reportWidth` is a method, a verb phrase with a lowercase first letter.

The line `String label = null;` is there for the reserved-word discussion. The value null is a literal, not a keyword, and printing it shows the word null without quotes. If the developer had tried to declare a variable named `const` or `goto`, the compiler would have refused, because those two words are reserved even though they are not used. The reviewer merges the change and asks for one more thing: a comment saying what gearRatio means, because a short meaningful name is still not an explanation of a business rule.

## Distinguish legal names from the team's conventions

Oracle's [Java language keywords table](https://docs.oracle.com/javase/tutorial/java/nutsandbolts/_keywords.html) lists reserved spellings. The [Java 8 lexical grammar](https://docs.oracle.com/javase/specs/jls/se8/html/jls-3.html#jls-3.8) defines valid identifiers. Read the identifier positions in this fixture and compile a separate scratch copy for any deliberate syntax failure.

```java
final class NamingProbe {
    private static final int MAX_ROWS = 4;

    private static int acceptedRows(int deliveredRows) {
        return Math.min(deliveredRows, MAX_ROWS);
    }

    public static void main(String[] args) {
        // The queue may deliver more rows than the report can include.
        if (acceptedRows(7) != 4) {
            throw new AssertionError("limit");
        }
        System.out.println(acceptedRows(7));
    }
}
```

The identifiers use different naming conventions for a class, method, parameter, and constant. The compiler recognizes those spellings as valid identifiers. It does not enforce the project's choice of upper-case words for constants. A local variable named `class` would fail because the spelling is a keyword. The fixture prints four and makes the runtime rule separate from the naming policy. Use comments for the operational purpose of the limit. The compiled assignment and assertion enforce the actual behavior.

## Apply syntax and style rules independently

- **Naming a class with a verb.** Class names should be nouns. A verb belongs to a method.
- **Writing a constant in mixed case.** A constant is all uppercase with words separated by underscores, and it should be declared final so the name means what it says.
- **Starting a name with an underscore or a dollar sign.** Both are legal characters to begin with, and both are against the convention. The dollar sign is never used by convention.
- **Using an abbreviation that only you understand.** Use whole words. An abbreviation is acceptable only when it is much more widely used than the long form, such as URL or HTML.
- **Trying to name a variable const or goto.** Those two words are reserved even though they are not currently used, so the compiler rejects them.
- **Trusting true, false and null as names.** They look like keywords but they are literals, and you cannot use them as identifiers in your programs.

## Identify reserved spellings for the exam

- Give the naming rule for classes, interfaces, methods, variables and constants, and recognise a violation.
- Recall that const and goto are reserved keywords that are not currently used.
- Explain why true, false and null are literals rather than keywords, and why they still cannot be identifiers.
- State the case rules for a one-word variable name and for a multi-word variable name.
- Explain the convention for class constants, including the underscore separator and the final modifier.

## Choose readable names and test the compiled behavior

- Naming conventions make programs more understandable and can tell the reader what kind of identifier they are looking at.
- Classes are nouns in mixed case, interfaces are capitalized like classes, methods are verbs with a lowercase first letter.
- Variables are mixed case with a lowercase first letter; constants are all uppercase with words separated by underscores.
- Variable names are case-sensitive, may not contain white space, and should begin with a letter rather than an underscore or a dollar sign.
- Use full words instead of cryptic abbreviations, and keep single letters for temporary throwaway variables such as i, j, k, m and n.
- The keyword list is fixed, and const and goto are reserved even though they are not currently used.
- true, false and null are literals, not keywords, and an identifier cannot share their spelling or a compile-time error occurs.
