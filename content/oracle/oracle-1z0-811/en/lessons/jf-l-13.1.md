---
id: jf-l-13.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-13.1, j8f-13.2]
lang: en
title: "Writing methods, passing arguments, and accessor and mutator methods"
summary: "The six parts of a Java method declaration, how primitive and reference arguments pass by value, how return works, and how getters and setters protect object fields."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/methods.html
    title: "Defining Methods (Oracle)"
    checked: 2026-12-23
    expect: ["six components", "comprise the method signature"]
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/arguments.html
    title: "Passing Information to a Method or a Constructor (Oracle)"
    checked: 2026-12-23
    expect: ["passed into methods by value", "Reference data type parameters"]
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/returnvalue.html
    title: "Returning a Value from a Method (Oracle)"
    checked: 2026-12-23
    expect: ["method declared void", "must contain a return statement", "declared return type"]
  - url: https://docs.oracle.com/javase/specs/jls/se8/html/jls-8.html
    title: "Java SE 8 Language Specification, 8.4.2 Method Signature (Oracle)"
    checked: 2026-12-27
    expect: ["same type parameters"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A helper should update one object without replacing the caller reference

Liam opens a bug ticket on a building automation project. Two things went wrong in a `Thermostat` controller class. First, a junior developer wrote a helper method `raiseTemp(int temp)` to add 5 degrees to a local reading, passed an `int` variable to it, and wondered why the caller's variable never changed. Second, another method allowed external code to set `targetTemp` to `99` degrees because the field was modified without checks. Lesson 12.1 introduced `private` fields and the dot operator. This lesson shows how to write clean Java methods, how arguments actually enter a method by value, how `return` sends values back, and how accessor and mutator methods protect object state with validation.

## Method declarations, calls, and pass-by-value

### The six parts of a method declaration

A method declaration in Java has up to six components, written in a fixed order:

1. **Modifiers**, such as `public`, `private`, or `static`.
2. **The return type**, which is the data type of the value returned by the method, or `void` when the method returns no value.
3. **The method name**, which follows variable identifier rules and, by Java convention, starts with a lowercase verb such as `run`, `getRoom`, `setTargetTemp`, or `isEcoMode`.
4. **The parameter list in parentheses**, a comma-separated list of types and parameter names such as `(int x, int y)`, or empty `()` when there are no parameters.
5. **An exception list**, an optional `throws` clause for exceptions the method can throw.
6. **The method body**, the code enclosed in braces `{}` that declares local variables and runs statements.

A method such as `public double calculateRate(int tier, double weight)` has the signature `calculateRate(int, double)`. For a non-generic method, use the method name and the ordered parameter types. Generic methods also have type parameters to compare. Modifiers, parameter names and the return type do not belong to the signature.

### Parameters, arguments, and pass by value

Oracle distinguishes two closely related terms: **parameters** are the variable declarations in the method header, and **arguments** are the actual values supplied when the method is called. Every argument you pass must match the parameter's type and position, and a parameter name must not clash with another parameter or a local variable in the same method. Java also supports **varargs**, written with three dots after the last parameter's type such as `String... tags`, which lets the caller pass zero or more values that the method receives as an array.

The single most tested rule about Java method calls is that **all arguments are passed into methods by value**:

- **Primitive arguments**: When you pass an `int`, `double`, or `boolean`, Java copies the primitive value into the parameter variable. Changing the parameter inside the method changes only that local copy. When the method returns, the parameter disappears and the caller's variable still holds its original value.
- **Reference arguments**: Reference data type parameters, such as object references or arrays, are also passed by value. Java copies the reference value (the memory handle pointing to the object), not the object itself. Because both the caller's variable and the parameter point to the same object in memory, calling a mutator or changing an accessible field through the parameter modifies that shared object, and those field changes remain visible after the method returns. However, if the method reassigns the parameter variable to a `new` object, that reassignment affects only the local parameter copy; the caller's variable still points to the original object.

| Argument kind | What Java copies into the parameter | Mutating object fields via the parameter | Reassigning the parameter inside the method |
|---|---|---|---|
| Primitive (`int`, `double`, `boolean`) | A copy of the numeric or boolean value | Not applicable (no fields) | Changes only the local parameter; caller's variable is unchanged |
| Reference (objects, arrays) | A copy of the reference pointing to the object | Persists on the shared object after the method returns | Points only the local parameter to a new object; caller's variable still points to the original object |

### Returning a value or exiting early

A method returns control to the code that called it when it reaches the closing brace of its body, executes a `return` statement, or throws an exception.

A method declared `void` does not return a value. It does not require a `return` statement at the end, though you may write a bare `return;` inside a branch to exit the method early, such as when an input fails validation. Trying to return a value like `return 0;` from a `void` method causes a compile-time error.

Any method that is not declared `void` must return a value on every execution path using `return expression;`. The type of the returned value must be compatible with the method's declared return type. For example, a method declared to return `int` cannot return a `boolean`, and a method declared to return `Thermostat` must return a `Thermostat` reference (or a subclass of it, or `null`).

```java
public class BoxMath {
    public static int area(int width, int height) {
        return width * height;
    }

    public static void printPositive(int value) {
        if (value <= 0) {
            return;
        }
        System.out.println("Value: " + value);
    }
}
```

In `area`, `width * height` evaluates to an `int`, matching the declared return type. In `printPositive`, `return;` exits immediately when `value` is not positive without returning any value.

### Accessor and mutator methods with validation

In object-oriented Java classes, fields are normally marked `private` so external code cannot put an object into an invalid state. You expose controlled read and write access through **accessor** and **mutator** methods, commonly called **getters** and **setters**.

- **Accessor methods (getters)** read and return the value of a field without changing it. Their return type matches the field's type, they usually take no parameters, and by convention their names start with `get` (or `is` for a `boolean` field), such as `getTargetTemp()` or `isEcoMode()`.
- **Mutator methods (setters)** update a field's value. They are typically declared `public void`, take a parameter matching the field's type, and start with `set`, such as `setTargetTemp(int targetTemp)`. Because a mutator is a method, it can validate the incoming value before writing `this.targetTemp = targetTemp;`. If the input is out of range, the setter can reject it and exit early with `return;`, keeping the previous valid state intact.

Constructors often call the class's own setters as well so validation lives in one place rather than being duplicated in both the constructor and the mutator.

## Trace a mutator and a reassigned parameter

Liam rewrites `Thermostat` with `private` fields, accessor methods (`getRoom`, `getTargetTemp`, `isEcoMode`), and a validating mutator (`setTargetTemp`) that rejects temperatures outside `10` to `30`. The `Main` class also runs both a primitive pass-by-value test and a reference pass-by-value test so the junior developer can see the difference in real output.

```java
class Thermostat {
    private String room;
    private int targetTemp = 20;
    private boolean ecoMode;

    public Thermostat(String room, int initialTemp) {
        this.room = room;
        setTargetTemp(initialTemp);
    }

    public String getRoom() {
        return room;
    }

    public int getTargetTemp() {
        return targetTemp;
    }

    public boolean isEcoMode() {
        return ecoMode;
    }

    public void setTargetTemp(int targetTemp) {
        if (targetTemp < 10 || targetTemp > 30) {
            System.out.println("Rejected temperature " + targetTemp + " for " + room);
            return;
        }
        this.targetTemp = targetTemp;
    }

    public void setEcoMode(boolean ecoMode) {
        this.ecoMode = ecoMode;
    }

    public String formatStatus() {
        return room + ": target=" + targetTemp + "C, eco=" + ecoMode;
    }
}

public class Main {
    public static void tryRaisePrimitive(int temp) {
        temp = temp + 5;
        System.out.println("Inside tryRaisePrimitive: temp=" + temp);
    }

    public static void nudgeAndReassign(Thermostat unit, int delta) {
        unit.setTargetTemp(unit.getTargetTemp() + delta);
        unit = new Thermostat("Spare", 15);
        System.out.println("Inside nudgeAndReassign after reassign: " + unit.formatStatus());
    }

    public static void main(String[] args) {
        Thermostat lobby = new Thermostat("Lobby", 22);
        lobby.setEcoMode(true);
        System.out.println("Start: " + lobby.formatStatus());

        lobby.setTargetTemp(45);
        System.out.println("After invalid set: " + lobby.formatStatus());

        int localReading = 18;
        tryRaisePrimitive(localReading);
        System.out.println("After tryRaisePrimitive: localReading=" + localReading);

        nudgeAndReassign(lobby, 3);
        System.out.println("After nudgeAndReassign: " + lobby.formatStatus());
    }
}
```

Compiling with `javac --release 8 Main.java` and running `java Main` prints:

```text
Start: Lobby: target=22C, eco=true
Rejected temperature 45 for Lobby
After invalid set: Lobby: target=22C, eco=true
Inside tryRaisePrimitive: temp=23
After tryRaisePrimitive: localReading=18
Inside nudgeAndReassign after reassign: Spare: target=15C, eco=false
After nudgeAndReassign: Lobby: target=25C, eco=true
```

Three behaviors stand out in the output. First, `lobby.setTargetTemp(45)` prints the rejection notice and hits `return;`, leaving `Lobby` safely at `22C`. Second, `tryRaisePrimitive` changes `temp` to `23` locally, yet `localReading` in `main` remains `18`. Third, `nudgeAndReassign` raises `Lobby` from `22C` to `25C` through the copied reference before reassigning its local `unit` parameter to `"Spare"`, and `main`'s `lobby` variable still points to the `"Lobby"` object at `25C`.

## Distinguish reassigning a parameter from mutating its object

Oracle's [Passing Information to a Method tutorial](https://docs.oracle.com/javase/tutorial/java/javaOO/arguments.html) shows Java's pass-by-value behavior for primitives and object references. The example verifies reference reassignment and a supported object mutation independently.

```java
final class WorkLabel {
    private String label;

    WorkLabel(String label) {
        this.label = label;
    }

    String getLabel() {
        return label;
    }

    void setLabel(String next) {
        label = next;
    }
}

final class ArgumentProbe {
    private static WorkLabel replacement(WorkLabel value) {
        value = new WorkLabel("other");
        return value;
    }

    public static void main(String[] args) {
        WorkLabel original = new WorkLabel("ready");
        WorkLabel other = replacement(original);
        original.setLabel("done");
        if (!"done".equals(original.getLabel()) || !"other".equals(other.getLabel())) {
            throw new AssertionError("references");
        }
        System.out.println(original.getLabel() + " " + other.getLabel());
    }
}
```

The method receives a copy of the object reference. Reassigning its parameter binds that local name to a new object and does not replace the original caller variable. Returning the new reference makes it available under other. Mutating the original object through its setter changes what a getter sees on that object. The program prints `done other`. A test of just the returned reference would miss changes to the caller's original object, so verify both values.

## Distinguish object mutation from reference reassignment

- **Expecting a method to modify a caller's primitive variable.** Passing `int x` copies the number; reassigning the parameter inside the method has no effect after the method returns. Return the new value and assign it in the caller if you need to update a primitive.
- **Expecting reassigning an object parameter to replace the caller's object.** Writing `unit = new Thermostat(...);` inside a method changes only the local parameter reference, not the caller's variable.
- **Returning a value from a `void` method.** A `void` method can use `return;` to exit early, but writing `return 42;` fails to compile.
- **Missing a `return` on one branch of a non-void method.** Every execution path in a method with a return type other than `void` must end in a `return` statement (or throw an exception), otherwise the compiler rejects it.
- **Forgetting validation in setters or constructors.** Writing `public void setTargetTemp(int t)` without range checks lets callers store invalid data, defeating the purpose of making fields `private`.

## Read parameter and return types for the exam

- Identify the name and ordered parameter types in the signature of a non-generic method.
- Distinguish parameters (variables in the declaration) from arguments (values passed at the call site).
- Trace pass-by-value behavior for both primitive arguments and object reference arguments, including field mutation vs. parameter reassignment.
- Verify that non-void methods always return a compatible type and that `void` methods may use a bare `return;` to exit early.
- Write and recognize standard accessor (`getX`, `isFlag`) and mutator (`setX`) methods on `private` fields, including validation checks.

## Check caller state after a method returns

- A method declaration has modifiers, a return type, a name, a parameter list in `()`, an optional `throws` list, and a `{}` body.
- A non-generic method signature consists of the name and ordered parameter types, not the return type or modifiers.
- Java passes all arguments by value: primitive values are copied directly, and object references are copied so fields can change while parameter reassignment stays local.
- Non-void methods must return a value matching the declared return type; `void` methods return nothing and may exit early with `return;`.
- Accessors (`get...`, `is...`) read `private` fields and mutators (`set...`) validate and update them safely.
