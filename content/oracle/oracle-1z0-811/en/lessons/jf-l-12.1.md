---
id: jf-l-12.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-12.1, j8f-12.2, j8f-12.3]
lang: en
title: "Writing classes, creating objects, and controlling member access"
summary: "How to declare a class with fields, methods, and main, create objects with new, access members with the dot operator, and control visibility with private and other access modifiers."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/classes.html
    title: "Classes (Oracle)"
    checked: 2026-12-23
    expect: ["overview of a class declaration", "inherits all the fields"]
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/accesscontrol.html
    title: "Controlling Access to Members of a Class (Oracle)"
    checked: 2026-12-23
    expect: ["accessed in its own class", "most restrictive access level"]
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/usingobject.html
    title: "Using Objects (Oracle)"
    checked: 2026-12-23
    expect: ["object reference or expression", "eligible for garbage collection"]
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/objectcreation.html
    title: "Creating Objects (Oracle)"
    checked: 2026-12-23
    expect: ["class provides the blueprint", "allocating memory for a new object"]
  - url: https://docs.oracle.com/javase/specs/jls/se8/html/jls-7.html
    title: "Java SE 8 Language Specification, 7 Packages (Oracle)"
    checked: 2026-12-27
    expect: ["implicitly imports"]
  - url: https://docs.oracle.com/javase/specs/jls/se8/html/jls-12.html
    title: "Java SE 8 Language Specification, 12.1.4 Invoking main (Oracle)"
    checked: 2026-12-27
    expect: ["either of the following declarations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A review exposes an implementation field to other callers

During a code review of a small billing prototype, you notice two issues. First, the `Invoice` class marks its `balance` field as `public`, so external code sets `inv.balance = -500.0;` directly and bypasses validation. Second, a junior developer writes `Invoice.total` inside `main` without creating an `Invoice` object and hits a compiler error saying a non-static field cannot be referenced from a static context. Fixing both issues requires knowing how a class acts as a blueprint, how objects hold their own members, and how access modifiers protect fields.

## Classes, members, objects, and access modifiers

### Declaring a class and its main method

A **class** provides the blueprint from which objects are created. A typical class declaration contains fields (variables that hold state), constructors (which initialize new objects), and methods (which define behavior).

A Java 8 application can declare its entry point as `public static void main(String[] args)`. A Java source file can contain helper classes alongside the class holding `main`, as long as at most one top-level class is marked `public` and the file name matches that `public` class name (such as `Main.java`).

```java
public class Ledger {
    private int count;
    public void increment() {
        count++;
    }
    public int getCount() {
        return count;
    }
}
```

By convention, class names start with an uppercase letter (`Ledger`, `BankAccount`), while field and method names start with a lowercase letter (`count`, `getCount`).

### Creating objects and understanding references

Creating an object is called **instantiating** a class. A statement such as `BankAccount primary = new BankAccount("Maya", 250.0, "USD");` has three parts:

1. **Declaration**: `BankAccount primary` associates the variable name `primary` with the `BankAccount` type. Declaring a reference variable alone does **not** create an object; you must assign an object before using it, or the compiler reports an error.
2. **Instantiation**: The `new` operator allocates memory for a new object and returns a reference to that memory.
3. **Initialization**: The `new` operator is followed by a call to a constructor, which initializes the new object.

Because `new` returns a reference, multiple variables can point to the same object (`BankAccount alias = primary;`), and modifying the object through `alias` is visible through `primary`. You can also use a `new` expression directly without storing it in a variable, as in `new BankAccount("Ava", 10.0, "USD").getBalance()`. After that expression runs, the program holds no reference to the temporary `BankAccount` object. Once no references to an object remain (because variables go out of scope or are explicitly set to `null`), the object becomes eligible for **garbage collection**, and the Java runtime environment frees its memory automatically. Note that if multiple variables refer to the same object, all references must be dropped before the object is eligible for garbage collection.

### Relationship between an object and its members

A class's fields and methods (and nested types) are its **members**. Every object created from a class gets its own distinct copy of the class's instance fields. Changing `primary`'s balance does not affect `backup`'s balance.

Inside the class's own methods, you can refer to instance fields and methods by their simple names (`balance`, `owner`). Outside the class, code cannot use simple field names because those fields belong to a specific object. Instead, external code uses an object reference followed by the **dot (.) operator** and the member name:

```java
primary.deposit(50.0);
System.out.println(primary.currency);
```

Trying to access `balance` alone inside `Main.main` produces a compiler error because `Main` has no `balance` field and no object reference was supplied.

### Controlling access with private and other modifiers

Access level modifiers control whether other classes can use a class or its members. Top-level classes allow `public` (visible everywhere) or no modifier, known as **package-private** (visible only inside the same package).

At the member level (fields, constructors, and methods), Java provides four access levels:

| Modifier | Same class | Same package | Subclass (other package) | World (everywhere) |
|---|---|---|---|---|
| `public` | Yes | Yes | Yes | Yes |
| `protected` | Yes | Yes | Yes | No |
| No modifier (package-private) | Yes | Yes | No | No |
| `private` | Yes | No | No | No |

Oracle's guideline is simple: use the most restrictive access level that makes sense for a member, and use `private` unless you have a good reason not to. Avoid `public` fields except for constants, because `public` fields expose internal representation and let external callers bypass validation. Making fields `private` and exposing controlled `public` methods protects object state and keeps your class easy to change later. Notice how the access table works across package boundaries too: a class in the same package can read `public`, `protected`, and package-private members, whereas an unrelated class in a different package can reach only `public` members. A subclass in another package can reach `public` and `protected` members, but never package-private or `private` ones.

## Construct an object and call its public behavior

The `BankAccount` class keeps `owner` and `balance` `private`, exposes `deposit`, `getOwner`, and `getBalance` as `public` methods, and contrasts that with a `public` field `currency`. `Main` instantiates two separate `BankAccount` objects, interacts with their members using the dot operator, and shows reference aliasing.

```java
class BankAccount {
    private String owner;
    private double balance;
    public String currency;

    public BankAccount(String ownerName, double initialBalance, String currencyCode) {
        owner = ownerName;
        balance = initialBalance;
        currency = currencyCode;
    }

    public void deposit(double amount) {
        if (amount > 0) {
            balance += amount;
        }
    }

    public String getOwner() {
        return owner;
    }

    public double getBalance() {
        return balance;
    }
}

public class Main {
    public static void main(String[] args) {
        BankAccount primary = new BankAccount("Maya", 250.0, "USD");
        BankAccount backup = new BankAccount("Liam", 100.0, "EUR");

        primary.deposit(50.0);
        System.out.println(primary.getOwner() + ": " + primary.getBalance() + " " + primary.currency);
        System.out.println(backup.getOwner() + ": " + backup.getBalance() + " " + backup.currency);

        BankAccount alias = primary;
        alias.deposit(25.0);
        System.out.println("Primary after alias deposit: " + primary.getBalance());
    }
}
```

Output when compiled and run:

```text
Maya: 300.0 USD
Liam: 100.0 EUR
Primary after alias deposit: 325.0
```

Each `BankAccount` object holds its own `owner`, `balance`, and `currency`. Calling `primary.deposit(50.0)` changes only `primary`, whereas `alias.deposit(25.0)` updates `primary` as well because both variables hold a reference to the same object. Attempting `primary.balance` inside `Main` would fail to compile because `balance` is `private` to `BankAccount`.

## Protect an owned count with a private field

Oracle's [Controlling Access to Members of a Class tutorial](https://docs.oracle.com/javase/tutorial/java/javaOO/accesscontrol.html) describes what private permits, and the [class declaration tutorial](https://docs.oracle.com/javase/tutorial/java/javaOO/classdecl.html) explains class structure. The sample defines a job object with a small public interface.

```java
final class WorkCount {
    private int count;

    public void add() {
        count++;
    }

    public int count() {
        return count;
    }
}

final class AccessProbe {
    public static void main(String[] args) {
        WorkCount job = new WorkCount();
        job.add();
        job.add();
        if (job.count() != 2) {
            throw new AssertionError("public behavior");
        }
        System.out.println(job.count());
    }
}
```

The caller creates a new object and uses its public operations. A separate top-level class cannot write that object's private field directly. The verification reads count through the exposed method and prints two. A scratch version that tries to access the private field directly is a compile-time boundary test. Test the public method as well, because a modifier can restrict callers even when the class implementation still computes an incorrect value.

## Keep invariants behind the class interface

- **Assuming declaring a variable creates an object.** `BankAccount a;` only declares a reference variable; calling `a.getBalance()` without `a = new BankAccount(...)` fails to compile because `a` is uninitialized.
- **Accessing `private` members from another class.** `private` members are visible only inside their own class, even if two classes live in the same `.java` file.
- **Confusing package-private (no modifier) with `protected`.** Package-private allows access in the same package only; `protected` adds access for subclasses in other packages.
- **Thinking two variables always mean two objects.** Assigning `alias = primary` copies the reference, so changes via `alias` affect `primary`.
- **Leaving mutable fields `public`.** Any external code can write invalid values into a `public` field without running validation logic.

## Recognize access rules for the exam

- Identify the parts of a class declaration (`class`, fields, methods, `public static void main(String[] args)`).
- Explain declaration, instantiation (`new`), and initialization, and trace object references and garbage collection eligibility.
- Predict compiler errors when accessing `private` or package-private members from another class or package.
- Apply the four-row access level table (`public`, `protected`, no modifier, `private`) across class, package, subclass, and world.
- Trace how instance fields stay independent per object while shared references mutate the same object.

## Verify expected state through supported methods

- A class is a blueprint defining fields and methods; an object is an instance created with `new`.
- Every object stores its own copy of instance fields, accessed from outside the class with `objectRef.member`.
- Declaring a reference variable does not allocate an object; unreferenced objects become eligible for garbage collection automatically.
- `private` restricts access to the declaring class alone, while `public` grants access everywhere.
- Prefer `private` fields with `public` methods to prevent external code from corrupting object state.
