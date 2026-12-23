---
id: jf-l-12.4
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-12.4]
lang: en
title: "Class variables, instance variables, and local variables"
summary: "How class (static) variables, instance variables, local variables, and parameters differ in declaration location, memory copies, lifetime, default values, and access rules."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/classvars.html
    title: "Understanding Class Members (Oracle)"
    checked: 2026-12-23
    expect: ["distinct copies of instance variables", "associated with the class"]
  - url: https://docs.oracle.com/javase/tutorial/java/nutsandbolts/variables.html
    title: "Variables (Oracle)"
    checked: 2026-12-23
    expect: ["unique to each instance", "only visible to the methods"]
  - url: https://docs.oracle.com/javase/tutorial/java/javaOO/variables.html
    title: "Declaring Member Variables (Oracle)"
    checked: 2026-12-23
    expect: ["Member variables in a class", "called local variables"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## One object's update unexpectedly affects a shared count

A developer on your support-portal team adds a counter field `int totalCreated = 0;` to the `SupportTicket` class so every new ticket gets a sequential ID. When QA runs the app, every single ticket prints ID `101` instead of `101`, `102`, `103`. In the same pull request, a method declares `String status;` inside an `if` block without initializing it on the `else` branch, and the build fails to compile. Both bugs stem from mixing up instance variables, `static` class variables, and local variables.

## Static fields, instance state, and method-local variables

### Instance variables store per-object state

Fields declared inside a class body (outside any method or constructor) **without** the `static` keyword are **instance variables** (non-static fields). Each object created from the class gets its own distinct copy of every instance variable, stored in its own memory location. That is why one `SupportTicket` object can have `resolved = true` while another has `resolved = false`.

An instance variable exists for as long as its object exists in memory. If you do not explicitly assign an initial value to an instance variable, Java gives it a default value automatically (`0` for integer primitives, `0.0f` or `0.0d` for floating-point primitives, `'\u0000'` for `char`, `false` for `boolean`, and `null` for reference types such as `String`). Inside instance methods and constructors of the same class, you access instance variables directly by name; outside the class (if permitted by access modifiers), you access them through an object reference (`ticket.title`).

### Class variables share one copy across the class

Fields declared inside a class body **with** the `static` modifier are **class variables** (static fields). A class variable belongs to the class as a whole rather than to any single object. There is exactly one copy in one fixed memory location, regardless of whether zero objects or ten thousand objects have been instantiated.

Because a class variable exists independently of any object, you can read or modify it even before creating an instance of the class, and all instances share any update to it. Just like instance variables, uninitialized class variables receive default values (`0`, `false`, `null`, and so on).

Reference class variables through the class name, such as `SupportTicket.PREFIX`. Although Java permits accessing a static field through an object reference like `first.PREFIX`, Oracle's documentation discourages it because it hides the fact that the field is shared by the entire class.

Combining `static` with `final` defines a constant (`public static final String PREFIX = "TK";`), whose value cannot be reassigned. By convention, constant names use uppercase letters with underscores separating words.

### Local variables and parameters live inside methods

Variables declared inside the opening and closing braces of a method, constructor, or block are **local variables**. There is no `local` keyword; a variable is local solely because of where it is declared.

Local variables are visible only inside the method or block where they are declared and cease to exist as soon as that method or block finishes running. Crucially, the compiler **never** assigns a default value to an uninitialized local variable. If you declare `int temp;` inside a method and try to read `temp` before every execution path assigns it a value, compilation fails.

Variables listed in a method or constructor declaration (such as `int priority` in `formatSummary(int priority)`) are **parameters**. Java classifies parameters as variables rather than fields: they receive values from the caller when the method starts and are visible only inside that method or constructor.

### Comparing the four variable kinds

| Variable kind | Where declared | Copies in memory | Default value if uninitialized | Visibility and access |
|---|---|---|---|---|
| Class variable (`static` field) | Class body, with `static` | One copy shared by the class | Yes (`0`, `0.0`, `false`, `null`) | Class name (`ClassName.var`), or directly inside class |
| Instance variable (non-static field) | Class body, without `static` | One distinct copy per object | Yes (`0`, `0.0`, `false`, `null`) | Object reference (`obj.var`), or directly in instance methods |
| Local variable | Inside a method, constructor, or block | Created per block execution | No, must initialize before reading | Only within the declaring method or block |
| Parameter | Method, constructor, or `catch` signature | Created per call | Receives caller argument (no default) | Only within the declaring method, constructor, or handler |

One extra access rule matters on the exam: instance methods can read both instance variables and class variables directly, whereas `static` class methods can access class variables directly but **cannot** access instance variables directly without an object reference (and cannot use `this`).

## Trace one class counter and two independent record fields

The `SupportTicket` class uses a `static final` constant `PREFIX`, a `static` counter `totalCreated` (which starts at its default `0`), three instance fields (`title`, `ticketId`, and `resolved`, which starts at its default `false`), a parameter `priority`, and a local variable `status`.

```java
class SupportTicket {
    public static final String PREFIX = "TK";
    private static int totalCreated;

    private String title;
    private int ticketId;
    private boolean resolved;

    public SupportTicket(String ticketTitle) {
        title = ticketTitle;
        totalCreated++;
        ticketId = 100 + totalCreated;
    }

    public String formatSummary(int priority) {
        String status = resolved ? "CLOSED" : "OPEN";
        return PREFIX + ticketId + " [" + status + ", P" + priority + "] " + title;
    }

    public void close() {
        resolved = true;
    }

    public static int getTotalCreated() {
        return totalCreated;
    }
}

public class Main {
    public static void main(String[] args) {
        System.out.println("Before objects, totalCreated: " + SupportTicket.getTotalCreated());

        SupportTicket first = new SupportTicket("Login timeout");
        SupportTicket second = new SupportTicket("CSV export");

        first.close();

        System.out.println(first.formatSummary(1));
        System.out.println(second.formatSummary(2));
        System.out.println("After objects, totalCreated: " + SupportTicket.getTotalCreated());
    }
}
```

Output when compiled and run:

```text
Before objects, totalCreated: 0
TK101 [CLOSED, P1] Login timeout
TK102 [OPEN, P2] CSV export
After objects, totalCreated: 2
```

Notice three behaviors in the output. First, `SupportTicket.getTotalCreated()` returns `0` before any `SupportTicket` object exists because `totalCreated` is a class variable with default value `0`. Second, `second` prints `OPEN` even though `resolved` was never explicitly assigned `false`, because instance fields default to `false`. Third, incrementing `totalCreated` inside the constructor gives `first` ID `101` and `second` ID `102`, whereas making `totalCreated` non-static would have left both tickets at `101`.

## Verify shared class state and independent instance state

Oracle's [Understanding Class Members tutorial](https://docs.oracle.com/javase/tutorial/java/javaOO/classvars.html) distinguishes static fields from instance fields using an assigned identifier counter. The report fixture adapts that pattern to two tickets.

```java
final class TicketCounter {
    private static int created;
    private final int id;

    TicketCounter() {
        id = ++created;
    }

    int label() {
        int current = id;
        return current;
    }

    static int created() {
        return created;
    }
}

final class ClassStateProbe {
    public static void main(String[] args) {
        TicketCounter first = new TicketCounter();
        TicketCounter second = new TicketCounter();
        if (first.label() != 1 || second.label() != 2 || TicketCounter.created() != 2) {
            throw new AssertionError("state");
        }
        System.out.println(first.label() + " " + second.label());
    }
}
```

Class initialization supplies one static counter for this class. Each constructed object receives its own final ID. The local current variable exists for its method invocation and carries the current object's ID back to the caller. A test that creates only one object cannot distinguish an improperly shared ID from an independent one. Two constructions and a later read of the first label check the intended lifecycle.

```oca-walkthrough
{
  "id": "jf-l-12-4-flow",
  "platform": "Java SE 8 foundations",
  "mode": "flow",
  "title": "Track one static count and two instance IDs",
  "caption": "Illustrative trace of the Java example verified with a native JDK.",
  "trademark": "Java and Oracle are registered trademarks of Oracle and its affiliates.",
  "nodes": [
    {
      "id": "step0",
      "label": "Construct the first record"
    },
    {
      "id": "step1",
      "label": "Construct the second record"
    },
    {
      "id": "step2",
      "label": "Read instance and class state"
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
      "label": "Construct the first record",
      "note": "The shared created count becomes one and the first object's final ID is one.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Construct the second record",
      "note": "The shared count becomes two and the second object's final ID is two.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Read instance and class state",
      "note": "The first object still reports one, while the class reports that two objects were created.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Record which declarations have one value per instance

- **Forgetting `static` on shared counters.** An instance variable resets to `0` for each new object; shared state across all objects requires `static`.
- **Reading an uninitialized local variable.** Fields get default values, but local variables do not; reading a local variable before guaranteed assignment fails to compile.
- **Using `static` inside a method body.** Writing `static int count = 0;` inside a method is a compile error; only class-level fields can be `static`.
- **Referencing an instance variable from a `static` method.** Inside `main` or any `static` method, you cannot read a non-static field directly without an object reference.
- **Shadowing a field with a local variable or parameter.** Declaring a local variable with the same name as a field hides the field inside that method unless qualified (such as `this.field` for instance fields or `ClassName.field` for static fields).

## Identify each scope and lifetime for the exam

- Classify variables in a code listing as class variables, instance variables, local variables, or parameters.
- Predict which variables receive default values (`0`, `false`, `null`) and which cause a compile error if read before initialization.
- Trace shared updates to `static` fields across multiple object creations versus independent updates to instance fields.
- Spot compile errors caused by accessing instance variables directly from `static` methods or placing `static` on local variables.
- Know the naming convention for `static final` constants (uppercase with underscores) and preferred access via the class name.

## Check updates across two objects

- Instance variables (non-static fields) live inside each object, giving every instance its own copy and default values.
- Class variables (`static` fields) belong to the class itself, with one shared copy created regardless of how many objects exist.
- Local variables live only inside their declaring method or block, receive no default value, and must be initialized before use.
- Method parameters are local-scope variables initialized by the caller's arguments.
- Access `static` fields through the class name, and remember that `static` methods cannot directly access instance fields without an object reference.
