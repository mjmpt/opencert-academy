---
id: jf-l-3.4
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-3.4, j8f-3.5]
lang: en
title: "Packages and imports"
summary: "How a package groups related classes, the three ways to use a member from another package, what java.lang gives you for free, and when a qualified name or a static import is the right choice."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/package/usepkgs.html
    title: "Using Package Members (Oracle)"
    checked: 2026-12-23
    expect: ["package members", "fully qualified name", "automatically imports two entire packages", "Use static import very sparingly"]
  - url: https://docs.oracle.com/javase/tutorial/java/concepts/package.html
    title: "What Is a Package? (Oracle)"
    checked: 2026-12-23
    expect: ["a namespace that organizes", "related classes and interfaces", "enormous class library"]
  - url: https://docs.oracle.com/javase/8/docs/api/java/lang/package-summary.html
    title: "Package java.lang (Oracle)"
    checked: 2026-12-23
    expect: ["fundamental to the design", "represents character strings", "root of the class hierarchy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A report names a class from the wrong package

Priya joins the team and adds a small class that prints a factory report. Her file has no package statement and no import statements, and it still compiles, because it only uses `String`, `Math.max` and `System.out.println`. Two weeks later she needs a class that a colleague wrote in another package. She types the short name, saves, and the build stops with a symbol the compiler cannot find. Her question in the review is short: why does one class need no import and the other does?

The reviewer does not just add the missing line. She points at three things: where each class lives, whether that place is java.lang, and how often the name will be typed. The first answer fixes the build. The other two decide whether the fix should be an import statement, a qualified name, or a static import, and the same decision comes back in every lesson that follows.

## Packages, imports, and qualified type names

### A package is a namespace

A package is a namespace that organizes a set of related classes and interfaces. You can think of packages as folders on a disk: a folder keeps related files together, a package keeps related types together. A program is often built from hundreds or thousands of individual classes, so it makes sense to keep related classes and interfaces together in packages. The Java platform provides an enormous class library, a set of packages, that you can use in your own applications, and that library is known as the API. A `String` object holds the state and behavior of character strings, a `File` object represents a file or a directory path, a `Socket` object represents a communication socket, and the graphical user interface objects control buttons, check boxes, text fields and other controls on screen. The types that make up a package are known as the package members.

### Three ways to use a member from another package

To use a public package member from outside its package you must do one of the following: refer to the member by its fully qualified name, import the package member, or import the member's entire package.

The fully qualified name is the package name followed by the member name, as in `graphics.Rectangle myRect = new graphics.Rectangle();`. Qualified names are all right for infrequent use. When a name is used repetitively, typing it becomes tedious and the code becomes difficult to read.

An import statement for a single member goes at the beginning of the source file, before any type definitions and after the package statement if the file has one. `import graphics.Rectangle;` lets you write `Rectangle myRectangle = new Rectangle();`. This works well if you use just a few members of the package.

The third form imports every type in the package with an asterisk wildcard, `import graphics.*;`. After that, any class or interface in the package can be used by its simple name. The asterisk can only specify all the classes within a package; it cannot match a subset of them, so `import graphics.A*;` does not work and generates a compiler error.

### java.lang is imported for you

For convenience, the Java compiler automatically imports two entire packages for each source file: the java.lang package and the current package, the package that holds the file you are compiling. That is the whole answer to Priya's question. `String`, `Math` and `System` are in java.lang, so they need no import, while a class in another package does.

java.lang provides classes that are fundamental to the design of the Java programming language. The most important classes are `Object`, which is the root of the class hierarchy, and `Class`. The wrapper classes `Boolean`, `Character`, `Integer`, `Long`, `Float` and `Double` serve to represent a value of a primitive type as if it were an object. The `String` class represents character strings. The `Math` class contains methods for performing basic numeric operations, such as exponential, logarithmic, square root and trigonometric methods. The `System` class contains several useful class fields and methods, including standard input, standard output and standard error. The `ClassLoader`, `Process`, `ProcessBuilder`, `Runtime`, `SecurityManager` and `System` classes provide system operations.

### Package names are not a hierarchy

Package names use dots, so they look like a folder tree, but the prefix only makes a relationship evident, it does not show inclusion. The package `java.awt.color` is not included in `java.awt`, and `java.awt.font` is not included in `java.awt` either. Importing `java.awt.*` therefore imports all the types in `java.awt`, and it does not import `java.awt.color` or `java.awt.font`. If your code needs types from all three packages, you import all three packages.

### Two names that collide, and a static import

A package can hold a member that shares its name with a member in another package. Suppose `graphics.Rectangle` and `java.awt.Rectangle` both exist and your file imports both packages. The simple name `Rectangle` is then ambiguous, and the compiler cannot pick one for you. In that case refer to each member by its qualified name, `graphics.Rectangle` or `java.awt.Rectangle`.

A static import is a short cut for members that belong to the class instead of to an object: static fields and static methods. `import static java.lang.Math.PI;` lets you write `PI` where you would otherwise write `Math.PI`, and `import static java.lang.Math.*;` lets you write `cos(theta)` instead of `Math.cos(theta)`. The tutorial says to use static import very sparingly. Overusing it can result in code that is difficult to read and maintain, because a reader will not know which class defines a particular static object.

### Choosing between the forms

| Way to reach a member | Import line you write | How you type the name | Reach for it when |
| --- | --- | --- | --- |
| Fully qualified name | none | `graphics.Rectangle myRect = new graphics.Rectangle();` | the name is used once or twice |
| One member | `import graphics.Rectangle;` | `Rectangle myRectangle = new Rectangle();` | you use a few members of one package |
| Whole package | `import graphics.*;` | `Circle myCircle = new Circle();` | you use many types from one package |
| Anything in java.lang | none, it is automatic | `String text = "press";` | the member is in java.lang or in your own package |

## Resolve types from java.lang and explicit imports

The program below stays inside java.lang on purpose. It shows the two automatic imports at work, one static import and one fully qualified name, all in a single class, so nothing depends on a package you do not have.

```java
import static java.lang.Math.PI;

public class Main {
    public static void main(String[] args) {
        // java.lang is imported for every source file, so these names work
        // without an import statement.
        String sensor = "press";
        double value = 1013.25;
        System.out.println(sensor + " reading " + value);

        // A static import drops the class name for one Math member.
        double area = PI * 2.0 * 2.0;
        System.out.println("area " + area);

        // The same class by its fully qualified name.
        System.out.println("square root " + java.lang.Math.sqrt(value));
        System.out.println("cosine " + Math.cos(PI));
    }
}
```

The program prints:

```text
press reading 1013.25
area 12.566370614359172
square root 31.83158808479401
cosine -1.0
```

Four lines, four different routes into the class library. `String` and `System` resolve with no import at all, because java.lang is imported for every source file. `PI` resolves because of the static import on the first line of the file, and the same class is still reachable as `Math`, so the last line can write `Math.cos(PI)`. The square root call uses the fully qualified name `java.lang.Math.sqrt(value)`, which needs no import and can never become ambiguous. The area is printed as 12.566370614359172 rather than as 12.57, because the program never rounded it and `println` prints the stored value.

## Use an imported type beside a fully qualified type

Oracle's [Using Package Members tutorial](https://docs.oracle.com/javase/tutorial/java/package/usepkgs.html) demonstrates referring to a type by its fully qualified name or writing an import for a shorter name. The adaptation assembles a report label from two strings.

```java
import java.util.ArrayList;

final class ImportProbe {
    public static void main(String[] args) {
        ArrayList<String> names = new ArrayList<>();
        names.add("east");
        java.util.List<String> view = names;
        String suffix = " ready";
        if (view.size() != 1) {
            throw new AssertionError("one label");
        }
        System.out.println(view.get(0) + suffix);
    }
}
```

The import lets the class use the simple name ArrayList. The fully qualified List appears in a separate declaration and needs no import there. String, a type from java.lang, is available through Java's implicit import. The output is `east ready`. Removing the explicit import while keeping the simple ArrayList name makes this particular scratch program fail at compile time. If two packages define a class with the same simple name, write the relevant fully qualified name or import only the intended class. A wildcard import does not recursively import every subpackage.

## Make collisions between simple names visible

- **A short name the compiler cannot find.** A class that is not in java.lang and not in your own package needs an import statement or a qualified name, and the error message only says the symbol cannot be found.
- **Believing the asterisk reaches subpackages.** `import java.awt.*;` does not import `java.awt.color`, so a type from that package still needs its own import line.
- **Trying to import part of a package.** The asterisk matches all the classes in a package or nothing at all, so `import graphics.A*;` is a compiler error.
- **Two packages with the same member name.** When both are imported, the simple name is ambiguous and only a qualified name works.
- **Static import everywhere.** It hides the class that defines the member, and the tutorial advises using it very sparingly.
- **The import line in the wrong place.** An import statement belongs at the beginning of the file, before any type definitions and after the package statement when there is one.

## Predict which type is available for the exam

- Name the three ways to use a public member of another package: fully qualified name, import the member, import the package.
- Name the two packages the compiler imports for every source file: java.lang and the current package.
- Know what java.lang holds: `Object` and `Class`, the six wrapper classes, `String`, `Math`, `System` and the system operation classes.
- Know that a package prefix does not show inclusion, so a wildcard import never reaches a nested package.
- Know that an asterisk imports all the types of one package, and that a static import brings in static members of a class.

## Check what the import statement makes accessible

- A package is a namespace that groups related classes and interfaces, and its members are those classes and interfaces.
- Three ways to reach a public member: qualified name, import the member, import the package with an asterisk.
- java.lang and the current package are imported automatically, which is why `String`, `Math` and `System` need no import line.
- java.lang holds `Object`, `Class`, `String`, `Math`, `System`, the six wrapper classes and the classes for system operations.
- A wildcard import stops at the package it names, and a name shared by two imported packages must be written with its qualified form.
- A static import drops the class name for static members and should be used very sparingly.
