---
id: jf-l-13.3
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-13.3, j8f-13.4]
lang: en
title: "Overloaded methods and static methods"
summary: "How Java differentiates overloaded methods by parameter list rather than return type, how static methods belong to the class, and why static methods cannot access instance members directly."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/methods.html
    title: "Defining Methods (Oracle)"
    checked: 2026-12-23
    expect: ["different parameter lists", "Overloaded methods are differentiated", "does not consider return type"]
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/classvars.html
    title: "Understanding Class Members (Oracle)"
    checked: 2026-12-23
    expect: ["invoked with the class name", "access static fields", "cannot use the this keyword"]
  - url: https://docs.oracle.com/javase/specs/jls/se8/html/jls-8.html
    title: "Java SE 8 Language Specification, 8.4.2 Method Signature (Oracle)"
    checked: 2026-12-27
    expect: ["same type parameters"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A method name has both numeric and text overloads

Nadia reviews a pull request for a ticket office utility. The author wrote three separate methods named `calculateSingle`, `calculateGroup`, and `calculateDiscounted` that all compute ticket totals, and made `getTotalIssued()` an instance method that callers must create a dummy `new TicketOffice("tmp")` just to invoke. Worse, another helper marked `static` tries to read `this.deskName` directly and fails to compile. The team lead leaves two comments: collapse the calculation methods into overloaded `calculateTotal` methods, and make the network-wide counter method `static` while obeying Java's class-member access rules.

## Static helpers and overload resolution

### Method overloading and parameter lists

Java supports **method overloading**, which means a class can declare multiple methods with the **same name** as long as they have **different parameter lists**. When you call the method, the Java compiler looks at the arguments you pass and picks the matching overload.

Overloaded methods are differentiated by two things in their parameter lists:

- **The number of parameters**: `calculateTotal(double price)` and `calculateTotal(double price, int quantity)` are distinct because one takes one parameter and the other takes two.
- **The types and order of parameters**: `formatLabel(int code)` and `formatLabel(String code)` both take one parameter, yet they are valid overloads because `int` and `String` are different types. Similarly, `(int, double)` and `(double, int)` are distinct parameter lists because the parameter types appear in a different order.

```java
public class DataArtist {
    public void draw(String s) {
        System.out.println("String: " + s);
    }

    public void draw(int i) {
        System.out.println("int: " + i);
    }

    public void draw(double f) {
        System.out.println("double: " + f);
    }

    public void draw(int i, double f) {
        System.out.println("int and double: " + i + ", " + f);
    }
}
```

Oracle notes that overloaded methods should be used thoughtfully so code remains readable. Use overloading when several methods perform the same logical job on different combinations of inputs, such as formatting an ID from either an `int` or a `String`.

### Why return type alone does not overload a method

For the non-generic methods in this example, compare the **method name and ordered parameter types**. Generic methods also require comparing type parameters. Changing only the return type cannot create a new overload. Declaring both `int size()` and `double size()` in the same class causes a compile-time error.

```java
public class BadOverload {
    public int compute(int x) {
        return x * 2;
    }
    // Adding `public double compute(int x)` here would fail to compile!
}
```

Why does Java forbid differing only by return type? Because callers do not always use a method's return value. A statement like `obj.compute(5);` ignores the returned value completely, so the compiler would have no way to tell whether you meant the `int` version or the `double` version. Changing only the access modifier (`public` vs. `private`) or parameter names also fails to create a valid overload. Overloaded methods may have different return types if you want, but their parameter lists must still differ.

### Static methods belong to the class

In Lesson 12.4 you saw that a `static` field (a **class variable**) is shared across the whole class rather than owned by any single object. Java supports **static methods** (also called **class methods**) in the exact same way. Adding the `static` modifier to a method declaration binds that method to the class itself rather than to individual instances.

Because a static method belongs to the class, you should call it with the **class name**, without needing to instantiate an object first:

```java
int total = TicketOffice.getTotalIssued();
```

You already use static methods every time you call `Math.sqrt(16)` or write `public static void main(String[] args)`, which the JVM calls on your main class before any object of that class exists. Note that Java technically allows you to call a static method through an object reference such as `north.getTotalIssued()`, even when that reference is `null`, because the compiler resolves the call using the variable's class type. However, Oracle explicitly discourages calling static methods on an instance reference because it misleads readers into thinking the method depends on that particular object's state. Always write `ClassName.methodName(args)`.

### What static methods can and cannot access

A static method runs without any current object attached to it. That rule creates strict boundaries around which members a method can touch directly:

- **Instance methods** can access instance fields and instance methods directly, and they can also access static fields and static methods directly.
- **Static (class) methods** can access static fields and static methods directly.
- **Static (class) methods cannot access instance fields or instance methods directly.** They must go through an explicit object reference such as `office.getDeskSummary()`.
- **Static methods cannot use the `this` keyword**, because `this` refers to the current object instance and a static method has no current instance.

Think of `TicketOffice.getTotalIssued()` vs. `deskName`. Every `TicketOffice` instance has its own `deskName`, such as `"North"` or `"South"`. If you call `TicketOffice.getDeskSummary()` as a static method without an object, which desk's `deskName` could Java possibly read? None exists. If a static method needs data from a specific object, pass an object reference as a parameter, or create an instance inside the method and access members through that reference.

### Instance methods vs. static methods compared

| Aspect | Instance method | Static (class) method |
|---|---|---|
| Modifier in declaration | No `static` keyword | Has `static` keyword |
| Ownership | Belongs to each object instance | Belongs to the class as a whole |
| Recommended call syntax | `objectRef.methodName(args)` | `ClassName.methodName(args)` |
| Requires an object before calling | Yes, an instance must exist | No, can be called with no instances created |
| Direct access to instance members | Yes | No, must use an object reference |
| Direct access to static members | Yes | Yes |
| Can use `this` | Yes | No, causes a compile-time error |

## Call two signatures and compare their results

Nadia refactors `TicketOffice` so that `totalIssued` is a `static` field read by the static method `getTotalIssued()`, `inspectOffice(TicketOffice office)` shows how a static method reads instance data through a passed object reference, and `calculateTotal` and `formatLabel` demonstrate valid method overloading by parameter count and parameter type.

```java
class TicketOffice {
    private String deskName;
    private int issuedHere;
    private static int totalIssued = 0;

    public TicketOffice(String deskName) {
        this.deskName = deskName;
    }

    public void issueTicket() {
        issuedHere++;
        totalIssued++;
    }

    public String getDeskSummary() {
        return deskName + " issued " + issuedHere + " (network total=" + totalIssued + ")";
    }

    public static int getTotalIssued() {
        return totalIssued;
    }

    public static String inspectOffice(TicketOffice office) {
        return "Inspect " + office.deskName + ": " + office.issuedHere;
    }

    public static double calculateTotal(double price) {
        return price;
    }

    public static double calculateTotal(double price, int quantity) {
        return price * quantity;
    }

    public static double calculateTotal(double price, int quantity, double discountPercent) {
        double subtotal = price * quantity;
        return subtotal * (1.0-discountPercent / 100.0);
    }

    public static String formatLabel(int code) {
        return "NUM#" + code;
    }

    public static String formatLabel(String code) {
        return "STR#" + code.toUpperCase();
    }
}

public class Main {
    public static void main(String[] args) {
        System.out.println("Initial total: " + TicketOffice.getTotalIssued());

        TicketOffice north = new TicketOffice("North");
        TicketOffice south = new TicketOffice("South");

        north.issueTicket();
        north.issueTicket();
        south.issueTicket();

        System.out.println(north.getDeskSummary());
        System.out.println(south.getDeskSummary());
        System.out.println("Total across desks: " + TicketOffice.getTotalIssued());
        System.out.println(TicketOffice.inspectOffice(north));

        System.out.println("1 ticket: " + TicketOffice.calculateTotal(25.0));
        System.out.println("3 tickets: " + TicketOffice.calculateTotal(25.0, 3));
        System.out.println("3 tickets with 10% off: " + TicketOffice.calculateTotal(25.0, 3, 10.0));
        System.out.println(TicketOffice.formatLabel(402));
        System.out.println(TicketOffice.formatLabel("vip"));
    }
}
```

Compiling with `javac --release 8 Main.java` and running `java Main` gives this exact output:

```text
Initial total: 0
North issued 2 (network total=3)
South issued 1 (network total=3)
Total across desks: 3
Inspect North: 2
1 ticket: 25.0
3 tickets: 75.0
3 tickets with 10% off: 67.5
NUM#402
STR#VIP
```

Before any `TicketOffice` object is created, `TicketOffice.getTotalIssued()` already runs and returns `0`. After `north` issues two tickets and `south` issues one, both instance methods (`getDeskSummary()`) and the static method (`getTotalIssued()`) report the shared total `3`, while `inspectOffice(north)` reads `north`'s instance fields safely through the `office` reference. Meanwhile, the three `calculateTotal` overloads and the two `formatLabel` overloads resolve cleanly based on the argument counts and types at each call site.

## Exercise separate overloads through the class

Oracle's [Defining Methods tutorial](https://docs.oracle.com/javase/tutorial/java/javaOO/methods.html) shows methods with one name and different parameter lists. Its [class members tutorial](https://docs.oracle.com/javase/tutorial/java/javaOO/classvars.html) describes calling static methods without an object. The adaptation prints sample references supplied as text or as a number.

```java
final class OverloadProbe {
    private static String label(int id) {
        return "number:" + id;
    }

    private static String label(String id) {
        return "text:" + id;
    }

    public static void main(String[] args) {
        String result = OverloadProbe.label(7) + " " + OverloadProbe.label("07");
        if (!"number:7 text:07".equals(result)) {
            throw new AssertionError("overload");
        }
        System.out.println(result);
    }
}
```

The calls select different declared parameter types. The numeric value is an int. The quoted value is a String that preserves the leading zero. The format of the result makes the overload choice observable, even though both methods return the same type. Writing a second declaration with identical parameter types and only a changed return type is not an overload. A level-appropriate test supplies known argument types and verifies the returned value rather than inferring the selected method from its name alone.

## Use parameter types rather than return type to distinguish overloads

- **Trying to overload methods by changing only the return type.** Writing `int calc(int x)` and `double calc(int x)` in the same class fails to compile because Java ignores return types when distinguishing overloads.
- **Trying to overload by changing only parameter names or modifiers.** `void log(int code)` and `private void log(int id)` have the same signature `log(int)` and cause a compile-time error.
- **Accessing an instance field or method directly from `main` or another `static` method.** Calling an instance helper or reading an instance field inside `static` code without an object reference fails with a non-static reference compiler error.
- **Using `this` inside a `static` method.** Because a static method is called on the class rather than an object, `this` does not exist there and fails to compile.
- **Calling static methods through an object variable.** While `north.getTotalIssued()` compiles, it hides the fact that the method is `static`; prefer `TicketOffice.getTotalIssued()`.

## Resolve simple method calls for the exam

- Determine whether two method declarations in the same class are valid overloads by comparing parameter count, parameter types, and parameter order, ignoring return types and parameter names.
- Match a method call to the correct overloaded method based on its argument list.
- Identify why a `static` method should be invoked via `ClassName.methodName(...)` rather than an instance variable.
- Spot compile-time errors when a `static` method tries to use `this` or access an instance field or instance method without an object reference.
- Recognize that instance methods can directly access both instance members and `static` members of the same class.

## Verify the overload chosen for each argument type

- Overloaded methods share the same name within a class and have different parameter lists (different number, types, or order of parameters).
- The compiler ignores return type, modifiers, and parameter names when checking overloaded method signatures.
- A `static` method belongs to the class, can run before any object is instantiated, and should be called using `ClassName.methodName(...)`.
- Static methods can directly access `static` fields and other `static` methods, and are commonly used as utility helpers or static field accessors.
- Static methods cannot use `this` and cannot access instance fields or instance methods directly without an object reference.
