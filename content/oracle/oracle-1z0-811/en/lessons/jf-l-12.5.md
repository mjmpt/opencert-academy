---
id: jf-l-12.5
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-12.5, j8f-12.6, j8f-12.7]
lang: en
title: "Constructors, overloading, and the this keyword"
summary: "How Java constructors initialize new objects, when the compiler supplies a default constructor, how to overload constructors, and how this.field and this(...) work."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/constructors.html
    title: "Providing Constructors for Your Classes (Oracle)"
    checked: 2026-12-23
    expect: ["invoked to create objects", "have no return type", "any class without constructors", "number and type of arguments"]
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/objectcreation.html
    title: "Creating Objects (Oracle)"
    checked: 2026-12-23
    expect: ["new operator instantiates a class", "must have different signatures"]
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/thiskey.html
    title: "Using the this Keyword (Oracle)"
    checked: 2026-12-23
    expect: ["reference to the current object", "field is shadowed by", "first line in the constructor"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Adding a constructor breaks a no-argument call

Maya is working on a warehouse shipping ticket. The team has a `Parcel` class that originally declared fields and no constructors, so the test suite created empty objects with `new Parcel()` and set fields afterward. Maya adds a constructor `public Parcel(String label, int weightGrams)` so callers can set the label and weight in one step. Two problems appear right away. First, every old test that still calls `new Parcel()` fails to compile. Second, a teammate adds a three-parameter constructor where `label = label;` leaves the object's `label` field as `null`. Neither problem is a mystery once you understand how Java constructors work. When you declare any constructor, the compiler stops generating a default constructor for you. And when a parameter shares a name with a field, the parameter shadows the field unless you qualify the field with `this`.

## Default constructors, overloads, and constructor delegation

### What a constructor does when new runs

A class is a blueprint, and a constructor is the special block of code invoked to create objects from that blueprint. A constructor declaration looks similar to a method declaration, with two strict differences: it must have the exact same name as its class, and it has no return type, not even `void`. If you write `void` in front of a constructor's name, Java treats it as an ordinary method instead of a constructor.

Creating an object with a statement such as `Point origin = new Point(23, 94);` has three parts:

- **Declaration**: `Point origin` declares a reference variable named `origin` of type `Point`. Declaring the variable alone does not create an object.
- **Instantiation**: The `new` operator instantiates a class by allocating memory for the new object and returning a reference to that memory.
- **Initialization**: `new` is followed by a call to a constructor, such as `Point(23, 94)`, which runs to initialize the new object's fields.

Once the object exists, you can read or modify its accessible fields using the dot operator, or pass initial values straight into the constructor when `new` runs. You can also apply access modifiers such as `public` or `private` to a constructor to control which classes are allowed to instantiate the class directly. If another class cannot call a constructor of `MyClass`, it cannot directly create `MyClass` objects with `new`.

### The compiler default constructor and your own no-argument constructor

Every Java class has at least one constructor. If you write a class without any constructor declarations, the Java compiler automatically provides a no-argument constructor called the **default constructor**. That generated constructor takes no parameters, calls the no-argument constructor of the superclass (`Object` if your class has no explicit superclass), and leaves the class's own fields at their standard defaults (`0` for numbers, `false` for `boolean`, `null` for reference types) unless field initializers set them.

```java
class Box {
    int width;
    String tag;
}
```

Because `Box` declares no constructors, `new Box()` compiles cleanly and produces an object with `width` equal to `0` and `tag` equal to `null`. You can then modify those fields directly if they are accessible, for example `box.width = 12;`.

The moment you write even one constructor of your own, the compiler stops providing the default constructor. If you add `public Box(int w)` to `Box`, then `new Box()` causes a compile-time error because no zero-parameter constructor exists anymore. If you still want callers to create a `Box` with no arguments, you must write your own explicit no-argument constructor:

```java
class Box {
    int width;
    String tag;

    public Box() {
        width = 10;
        tag = "STANDARD";
    }

    public Box(int w) {
        width = w;
        tag = "CUSTOM";
    }
}
```

Notice the distinction in terminology on the exam: a constructor you write yourself with `()` is an explicit **no-argument constructor**, whereas the **default constructor** is the one the compiler generates automatically when you provide none. Both are called with zero arguments, and if the superclass lacks a no-argument constructor, the compiler rejects a generated default constructor.

### Constructors with parameters and overloading

A class often needs more than one way to initialize its objects. Just like methods, constructors can take any number of parameters of primitive or reference types, and you can declare several constructors in the same class. Declaring multiple constructors in one class is called **constructor overloading**.

The Java compiler tells overloaded constructors apart by their parameter lists, specifically the number of parameters and their types in order. Because every constructor in a class shares the class name, the parameter list is the only thing that differentiates them.

```java
public class Point {
    public int x = 0;
    public int y = 0;

    public Point() {
        x = 0;
        y = 0;
    }

    public Point(int a) {
        x = a;
        y = a;
    }

    public Point(int a, int b) {
        x = a;
        y = b;
    }
}
```

Here `Point` has three constructors: zero `int` parameters, one `int` parameter, and two `int` parameters. Each has a different signature, so calls like `new Point()`, `new Point(5)`, and `new Point(5, 12)` each match a single unambiguous constructor. You can also vary parameter types at the same count, such as `Parcel(String label)` and `Parcel(int weightGrams)`.

You cannot write two constructors that have the same number and types of parameters in the same order, even if you give the parameters different names. For example, adding `public Point(int first, int second)` alongside `public Point(int a, int b)` is a compile-time error because both accept `(int, int)` and the compiler cannot distinguish them.

### Using this.field when parameters shadow fields

Inside any instance method or constructor, the keyword `this` is a reference to the current object, meaning the object whose constructor or method is currently executing. You can access any member of the current object through `this`.

The most common reason to write `this.field` inside a constructor is **shadowing**. A parameter name is local to the constructor. When a parameter has the same name as a field of the class, the parameter hides, or shadows, the field inside the constructor body. Using the bare name refers to the parameter, not the field.

```java
public class LabelTag {
    private String code;
    private int priority;

    public LabelTag(String code, int priority) {
        this.code = code;
        this.priority = priority;
    }
}
```

If you mistakenly write `code = code;` without `this.`, both sides refer to the parameter `code`. The assignment copies the parameter onto itself and leaves the instance field `this.code` untouched at `null`. Writing `this.code = code;` tells Java to store the parameter's value into the current object's `code` field. Using meaningful parameter names that match the fields, paired with `this.field`, avoids invented parameter names like `c` or `newCode` while keeping initialization clear.

### Chaining constructors with this(...)

When a class has several overloaded constructors, they often share validation or setup work. Instead of duplicating the same assignments across every constructor, one constructor can call another constructor in the same class using `this(...)`. This is called an **explicit constructor invocation**.

```java
public class Rectangle {
    private int x;
    private int y;
    private int width;
    private int height;

    public Rectangle() {
        this(0, 0, 1, 1);
    }

    public Rectangle(int width, int height) {
        this(0, 0, width, height);
    }

    public Rectangle(int x, int y, int width, int height) {
        this.x = x;
        this.y = y;
        this.width = width;
        this.height = height;
    }
}
```

When `new Rectangle(5, 8)` runs, the two-argument constructor calls the four-argument constructor via `this(0, 0, width, height)`. The compiler selects the matching constructor from the number and types of the arguments inside `this(...)`.

There is one strict placement rule: if a constructor uses `this(...)`, that call **must be the very first statement** in the constructor body. Placing a variable declaration, a `System.out.println`, or a field assignment above `this(...)` causes a compile-time error. A constructor also cannot call itself recursively, and two constructors cannot call each other in a cycle.

### Constructor forms compared

| Form | When it exists | Parameter list | Key behavior | Typical use |
|---|---|---|---|---|
| Compiler default constructor | Generated only when no constructor is declared | None | Calls superclass no-arg constructor; fields keep default or field-initializer values | Simple data classes with no custom setup |
| Explicit no-argument constructor | Written by the programmer | None | Sets chosen starting values or chains via `this(...)` | Supporting `new ClassName()` with safe defaults |
| Parameterized constructor | Written by the programmer | One or more typed parameters | Accepts caller values and assigns fields, often using `this.field` | Requiring or accepting initial state at creation |
| Chaining constructor using `this(...)` | Written inside a multi-constructor class | Any parameter list | Delegates to another constructor in the same class as its first line | Sharing setup logic across overloaded constructors |

## Construct both default and explicit records

Maya fixes the `Parcel` class and verifies how both default constructors and overloaded constructors behave in one complete program. `DefaultBox` declares no constructors so the compiler supplies its default constructor, and `Parcel` provides three overloaded constructors that chain with `this(...)` and resolve shadowed parameters with `this.field`.

```java
class DefaultBox {
    int width;
    String tag;
}

class Parcel {
    String label;
    int weightGrams;
    boolean fragile;

    Parcel() {
        this("UNASSIGNED", 500, false);
    }

    Parcel(String label, int weightGrams) {
        this(label, weightGrams, false);
    }

    Parcel(String label, int weightGrams, boolean fragile) {
        this.label = label;
        this.weightGrams = weightGrams;
        this.fragile = fragile;
    }

    String describe() {
        return label + " | " + weightGrams + "g | fragile=" + fragile;
    }
}

public class Main {
    public static void main(String[] args) {
        DefaultBox box = new DefaultBox();
        System.out.println("DefaultBox initial: width=" + box.width + ", tag=" + box.tag);
        box.width = 12;
        box.tag = "SMALL";
        System.out.println("DefaultBox updated: width=" + box.width + ", tag=" + box.tag);

        Parcel standard = new Parcel();
        Parcel express = new Parcel("EXP-104", 1250);
        Parcel glass = new Parcel("GLS-209", 800, true);

        System.out.println(standard.describe());
        System.out.println(express.describe());
        System.out.println(glass.describe());

        express.weightGrams = 1400;
        System.out.println("Updated express: " + express.describe());
    }
}
```

Compiling with `javac --release 8 Main.java` and running `java Main` produces this exact output:

```text
DefaultBox initial: width=0, tag=null
DefaultBox updated: width=12, tag=SMALL
UNASSIGNED | 500g | fragile=false
EXP-104 | 1250g | fragile=false
GLS-209 | 800g | fragile=true
Updated express: EXP-104 | 1400g | fragile=false
```

Notice how `DefaultBox` starts with `0` and `null` from the compiler-generated default constructor, and then its fields are modified with the dot operator. Meanwhile, `Parcel` keeps a no-argument constructor alongside two parameterized constructors by writing all three explicitly and delegating the shorter constructors to the three-parameter constructor.

## Delegate the no-argument constructor to a single initializer

Oracle's [Providing Constructors for Your Classes tutorial](https://docs.oracle.com/javase/tutorial/java/javaOO/constructors.html) explains when a compiler-supplied default constructor exists. The [this keyword tutorial](https://docs.oracle.com/javase/tutorial/java/javaOO/thiskey.html) demonstrates invoking a different constructor from one constructor. The sample uses a known default area and an explicit alternative.

```java
final class ReportArea {
    private final String label;

    ReportArea() {
        this("general");
    }

    ReportArea(String label) {
        this.label = label;
    }

    String label() {
        return label;
    }
}

final class ConstructorProbe {
    public static void main(String[] args) {
        if (!"general".equals(new ReportArea().label())
                || !"west".equals(new ReportArea("west").label())) {
            throw new AssertionError("constructors");
        }
        System.out.println(new ReportArea().label());
    }
}
```

The explicit no-argument constructor chooses a label and delegates to the second constructor. The constructor call appears first in its body under the Java 8 rule. Both paths initialize the same final field before the object is used. Because ReportArea declares constructors, the compiler does not supply an additional default constructor. An explicit no-argument constructor and the automatically provided one are distinct concepts, even if a caller uses the same invocation shape.

```oca-walkthrough
{
  "id": "jf-l-12-5-flow",
  "platform": "Java SE 8 foundations",
  "mode": "flow",
  "title": "Follow constructor delegation",
  "caption": "Illustrative trace of the Java example verified with a native JDK.",
  "trademark": "Java and Oracle are registered trademarks of Oracle and its affiliates.",
  "nodes": [
    {
      "id": "step0",
      "label": "Choose the no-argument overload"
    },
    {
      "id": "step1",
      "label": "Delegate with a default label"
    },
    {
      "id": "step2",
      "label": "Initialize the field once"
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
      "label": "Choose the no-argument overload",
      "note": "The no-argument caller begins in ReportArea().",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Delegate with a default label",
      "note": "The first statement invokes the String overload with general.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Initialize the field once",
      "note": "The shared initializer sets the final label for both entry paths.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Keep each constructor path valid

- **Assuming the default constructor still exists after adding one.** Once you write any constructor, the compiler does not generate a no-argument constructor. Add an explicit `ClassName() { ... }` constructor if callers still invoke `new ClassName()`.
- **Adding a return type to a constructor.** Writing `public void Parcel()` compiles without warning as a regular method, not a constructor, so `new Parcel()` will not call it and may fail if another constructor exists.
- **Forgetting `this.` when a parameter shadows a field.** Writing `label = label;` assigns the parameter to itself and leaves the object's `label` field unchanged. Use `this.label = label;`.
- **Placing code before `this(...)`.** An explicit constructor invocation with `this(...)` must be the very first statement inside the constructor body. Even a `println` or local variable before it causes a compile-time error.
- **Overloading with identical parameter types.** Giving two constructors `(int a, int b)` and `(int x, int y)` fails to compile because parameter names are not part of the signature.

## Recognize constructor forms for the exam

- Know that the compiler provides a default no-argument constructor only when a class declares zero constructors.
- Recognize that constructors share the class name, have no return type, and are invoked by `new` to initialize objects.
- Differentiate overloaded constructors by the number and types of their parameters in order.
- Identify field shadowing in a constructor and predict that `x = x;` fails to update the instance field while `this.x = x;` updates it.
- Verify that `this(...)` calls another constructor in the same class and must appear on the first line of the constructor body.

## Test shared initialization through both overloads

- A constructor has the same name as its class, has no return type, and runs when `new` creates an object.
- If a class declares no constructors, the compiler automatically supplies a no-argument default constructor.
- Writing any constructor suppresses the compiler's default constructor, so declare an explicit no-argument constructor if needed.
- Overloaded constructors share the class name and differ in the number or types of their parameters.
- `this` refers to the current object; `this.field` accesses a shadowed field during initialization.
- `this(...)` invokes another overloaded constructor in the same class and must be the first statement in the constructor.
