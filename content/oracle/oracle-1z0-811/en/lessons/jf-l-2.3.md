---
id: jf-l-2.3
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-2.3, j8f-3.3]
lang: en
title: "Anatomy of a Java program"
summary: "A Java program is built from a class declaration, a main method, statements, blocks and comments, and each part has a rule you must follow."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/getStarted/application/index.html
    title: "A Closer Look at the Hello World Application (Oracle)"
    checked: 2026-12-23
    expect: ["three primary components", "Comments are ignored by the compiler", "the entry point for your application", "must contain a main method"]
  - url: https://www.oracle.com/java/technologies/javase/codeconventions-comments.html
    title: "Code Conventions for the Java Programming Language: 5. Comments (Oracle)"
    checked: 2026-12-23
    expect: ["two kinds of comments", "four styles of implementation comments", "Doc comments describe Java classes"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/expressions.html
    title: "Expressions, Statements, and Blocks (Oracle)"
    checked: 2026-12-23
    expect: ["that evaluates to a single value", "A statement forms a complete unit", "between balanced braces", "a higher precedence get evaluated first"]
  - url: https://docs.oracle.com/javase/specs/jls/se8/html/jls-8.html
    title: "Java SE 8 Language Specification, 8.4.2 Method Signature (Oracle)"
    checked: 2026-12-27
    expect: ["same type parameters"]
  - url: https://docs.oracle.com/javase/specs/jls/se8/html/jls-12.html
    title: "Java SE 8 Language Specification, 12.1.4 Invoking main (Oracle)"
    checked: 2026-12-27
    expect: ["either of the following declarations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A class is present but its entry method is missing

The team is onboarding a contractor who writes code in two other languages. His first pull request has three problems that have nothing to do with logic. He put his explanation inside the code as a long block of asterisks, which the conventions page warns against. He wrote a helper method but no entry point, so nobody can run it. And he grouped four statements without braces, so adding a fifth later will change what runs. None of these are hard bugs, but each one costs a review cycle. This lesson takes one small program apart and names every part of it, because knowing the parts is what lets you read a compiler message that points at a line and a position.

## Class structure and the Java 8 entry signature

### Three primary components

The tutorial takes the classic first program and says it consists of three primary components: source code comments, the class definition, and the main method. Everything else in a Java file hangs off those three.

The class definition is the outer box. The keyword `class` begins the class definition for a class named `name`, and the code for each class appears between the opening and closing curly braces. Every application begins with a class definition.

The Java 8 launcher looks for a `public static void` method named `main` with one `String[]` parameter. A common declaration is `public static void main(String[] args)`. The equivalent varargs form `public static void main(String... args)` also works. Both have the signature `main(String[])`. The parameter name is up to you.

### The main method takes one argument

The main method accepts a single argument: an array of elements of type String. That array is the mechanism through which the runtime system passes information to your application. Each string in the array is called a command-line argument, and command-line arguments let users affect the operation of the application without recompiling it. A sorting program might accept a `-descending` argument so the user can choose the order.

The last line of the classic program uses the `System` class from the core library to print a message to standard output. The core library is the API, and you will meet it again in the lessons on strings and output.

### Comments come in three kinds

Comments are ignored by the compiler but are useful to other programmers. The Java programming language supports three kinds:

- `/* text */`: the compiler ignores everything from `/*` to `*/`.
- `/** documentation */`: a documentation comment, or doc comment. The compiler ignores it, and the javadoc tool uses doc comments when preparing automatically generated documentation.
- `// text`: the compiler ignores everything from `//` to the end of the line.

The code conventions page splits comments differently, into implementation comments and documentation comments. Implementation comments are those found in C++, delimited by `/*...*/` and `//`. Doc comments are Java-only, delimited by `/**...*/`, and they can be extracted to HTML files with the javadoc tool. Implementation comments are meant for commenting out code or for comments about the particular implementation. Doc comments are meant to describe the specification of the code, from an implementation-free perspective, to be read by developers who might not have the source code at hand.

The conventions also list four styles of implementation comment: block, single-line, trailing and end-of-line. A block comment describes files, methods, data structures and algorithms, and it should be preceded by a blank line. A trailing comment sits on the same line as the code it describes, shifted far enough to separate it from the statements.

Two rules from the conventions page are worth remembering. Doc comments should not be positioned inside a method or constructor definition block, because Java associates documentation comments with the first declaration after the comment. And comments should never be enclosed in large boxes drawn with asterisks, because redundant comments get out of date as the code evolves.

### Expressions compute values

An expression is a construct made up of variables, operators and method invocations, constructed according to the syntax of the language, that evaluates to a single value. The data type of the value returned by an expression depends on the elements used in it. The expression `cadence = 0` returns an int, because the assignment operator returns a value of the same data type as its left-hand operand. Other expressions return boolean or String values.

You can build compound expressions from smaller ones, as long as the data type required by one part matches the data type of the other. When the order of operations matters, be explicit. Operators that have a higher precedence get evaluated first, and the division operator has a higher precedence than the addition operator. So `x + y / 100` means `x + (y / 100)`. The page recommends writing parentheses even when precedence already gives the same answer, because that practice makes code easier to read and to maintain.

### Statements and blocks

Statements are roughly equivalent to sentences in natural languages. A statement forms a complete unit of execution. You turn an expression into a statement by terminating it with a semicolon. The kinds of expression that can become statements are assignment expressions, any use of `++` or `--`, method invocations and object creation expressions. Those are called expression statements.

Two other kinds of statement exist. A declaration statement declares a variable, as in `double aValue = 8933.234;`. Control flow statements regulate the order in which statements get executed, and you meet them in the lessons on if, switch and loops.

A block is a group of zero or more statements between balanced braces, and it can be used anywhere a single statement is allowed. Braces are what make a group of statements behave as one step inside an if or a loop.

| Part | Example | The rule that matters |
|---|---|---|
| Doc comment | `/** ... */` | Ignored by the compiler, read by the javadoc tool, placed before a declaration |
| Block comment | `/* ... */` | Ignored by the compiler, describes files, methods or algorithms |
| Single-line comment | `// ...` | Ignored from `//` to the end of the line |
| Class declaration | `class Name { }` | Begins with the keyword class, code sits between the braces |
| Main method | `public static void main(String[] args)` | Every application must have one, and it is the entry point |
| Expression | `1 + 2` | Evaluates to a single value |
| Statement | `aValue = 8933.234;` | An expression plus a semicolon, or a declaration, or control flow |
| Block | `{ ... }` | Zero or more statements between balanced braces |

## Trace a main method and its helper call

The contractor's file is rewritten as one small program that shows every part named above: a doc comment before the class, a block comment inside the class, a trailing comment on the main method line, a single-line comment at the end, declaration statements, an if statement with two blocks, and two compound expressions that differ only in parentheses.

```java
/**
 * The Main class shows the parts of a small Java program.
 */
public class Main {
    public static void main(String[] args) { // the entry point of the program
        int first = 10;
        int second = 5;
        int sum;

        /*
         * Block comment: this block adds the two numbers
         * and prints the result.
         */
        if (first > second) {
            sum = first + second;
            System.out.println("sum = " + sum);
        } else {
            System.out.println("sum = " + (first + second));
        }

        System.out.println(first + second / 2);
        System.out.println((first + second) / 2);
        // end of the main method
    }
}
```

The output is:

```text
sum = 15
12
7
```

Walk through it part by part. The doc comment describes the class and is ignored by the compiler; the javadoc tool would use it. The class declaration starts with `class` and the code sits between the braces. The main method meets the Java 8 launcher requirements, and the trailing comment on its line is shifted away from the statement. Inside, `int first = 10;` is a declaration statement, `sum = first + second;` is an assignment statement, and `System.out.println("sum = " + sum);` is a method invocation statement. The if statement has two blocks between balanced braces, and only one of them runs.

The last two lines are the point of the exercise. With `first` at 10 and `second` at 5, the expression `first + second / 2` divides first, because division has a higher precedence than addition, so it prints 10 + 2, which is 12. The expression `(first + second) / 2` forces the addition first, so it prints 15 / 2, and integer division truncates, giving 7. Same numbers, same operators, different answer. The reviewer merges the file and adds one line to the team notes: when the order matters, write the parentheses.

## Pass one argument to main

Oracle's [Hello World application tour](https://docs.oracle.com/javase/tutorial/getStarted/application/) shows the class declaration, main method, and `System.out.println` call. The [Java 8 launcher reference](https://docs.oracle.com/javase/8/docs/technotes/tools/unix/java.html) specifies the public static void entry point and argument array. Save the adaptation as `QueueEntry.java`.

```java
public final class QueueEntry {
    private static String label(String value) {
        return "queue:" + value;
    }

    public static void main(String[] args) {
        String name = args.length == 0 ? "default" : args[0];
        System.out.println(label(name));
    }
}
```

The command `java QueueEntry east` prints `queue:east`; running without the argument prints `queue:default`. The private helper does not act as an entry point. The launcher passes command-line values into main, and main invokes the helper within the same class. The check of argument length occurs before reading the first element. Run both argument cases in a scratch directory to verify that the same class satisfies startup requirements and handles the caller's input.

```oca-lab
{
  "id": "jf-l-2-3-main-code",
  "type": "code",
  "lang": "java",
  "file": "QueueEntry.java",
  "title": "Provide the Java 8 entry signature",
  "prompt": "Replace the incorrect entry method header with public static void main(String[] args). This exercise checks the source pattern; native javac verifies complete code.",
  "trademark": "Java and Oracle are registered trademarks of Oracle and its affiliates.",
  "starter": "public final class QueueEntry {\n    public void main(String[] args) {\n        System.out.println(\"queue ready\");\n    }\n}",
  "hint": "Add static between public and void in the method header.",
  "tests": [
    {
      "name": "Declares the Java 8 entry point",
      "mustMatch": "^\\s*public\\s+static\\s+void\\s+main\\s*\\(\\s*String\\s*\\[\\s*\\]\\s+args\\s*\\)\\s*\\{"
    }
  ]
}
```

## Keep class, file, and launcher names aligned

- **Writing a program with no main method.** Every application must contain one, and the launcher cannot start without it.
- **Changing the signature.** The modifiers public and static may swap places, but the return type void, the name main and the String array parameter are not optional.
- **Putting a doc comment inside a method.** Java associates a doc comment with the first declaration after it, so a comment inside a method body documents nothing.
- **Drawing comment boxes with asterisks.** The conventions say comments should not be enclosed in large boxes, and redundant comments get out of date.
- **Omitting braces around a multi-statement block.** A block can be used anywhere a single statement is allowed, so dropping the braces changes how many statements the control flow covers.
- **Trusting precedence in a compound expression.** Write the parentheses. They make the order explicit and the code easier to read and to maintain.

## Recognize program components for the exam

- Name the three primary components of a first program: comments, the class definition and the main method.
- Identify a valid Java 8 entry point and explain the String array argument.
- Distinguish the three comment forms and say which tool reads doc comments.
- Define an expression, a statement and a block, and give one example of each.
- Predict the value of a compound expression with and without parentheses.

## Check the class and callable entry point

- A program begins with a class definition, and the code for the class sits between balanced braces.
- The Java 8 launcher accepts `public static void main(String[] args)` and the equivalent varargs declaration.
- The main method is the entry point and takes an array of command-line arguments.
- Comments are ignored by the compiler; doc comments are the ones the javadoc tool uses.
- An expression evaluates to a single value, and a statement is an expression plus a semicolon, a declaration, or control flow.
- A block groups zero or more statements between balanced braces and can be used anywhere a single statement is allowed.
- Higher precedence operators are evaluated first, so parentheses are how you make the order explicit.
