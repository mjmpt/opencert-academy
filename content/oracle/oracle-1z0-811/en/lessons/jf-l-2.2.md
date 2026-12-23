---
id: jf-l-2.2
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-2.2]
lang: en
title: "Objects, classes, inheritance, interfaces and packages"
summary: "An object stores its state in fields and exposes its behavior through methods, a class is the blueprint for those objects, and inheritance, interfaces and packages organize the code around them."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/java/concepts/object.html
    title: "What Is an Object? (Oracle)"
    checked: 2026-12-23
    expect: ["state and behavior", "stores its state in fields", "known as data encapsulation"]
  - url: https://docs.oracle.com/javase/tutorial/java/concepts/class.html
    title: "What Is a Class? (Oracle)"
    checked: 2026-12-23
    expect: ["A class is the blueprint", "does not contain a main method"]
  - url: https://docs.oracle.com/javase/tutorial/java/concepts/inheritance.html
    title: "What Is Inheritance? (Oracle)"
    checked: 2026-12-23
    expect: ["inherit commonly used state and behavior", "one direct superclass", "use the extends keyword"]
  - url: https://docs.oracle.com/javase/tutorial/java/concepts/interface.html
    title: "What Is an Interface? (Oracle)"
    checked: 2026-12-23
    expect: ["a group of related methods", "use the implements keyword", "enforced at build time"]
  - url: https://docs.oracle.com/javase/tutorial/java/concepts/package.html
    title: "What Is a Package? (Oracle)"
    checked: 2026-12-23
    expect: ["A package is a namespace", "provides an enormous class library"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A teammate confuses objects with their shared type

Priya takes over a small reporting tool from a developer who has left. The tool has one class with forty fields and no structure at all: bike data, invoice data and user data live side by side. Her reviewer asks her to split it, and she replies that she does not know where to start because everything is one object. That is the symptom of a design that never used the object-oriented ideas the language is built on. The fix is not a bigger refactor. It is naming the state, grouping it into a class, letting related classes share code through inheritance, writing the contract an outside user depends on as an interface, and putting the result into packages. This lesson defines those five words precisely, because the rest of the course is built on them.

## Classes, inheritance, and declared interfaces

### An object has state and behavior

Real-world objects share two characteristics: they all have state and behavior. A dog has state, such as name, color and breed, and behavior, such as barking and fetching. A bicycle has state, such as current gear, current pedal cadence and current speed, and behavior, such as changing gear and applying brakes.

A software object is conceptually similar. An object stores its state in fields, which are variables in some other languages, and exposes its behavior through methods, which are functions in some other languages. Methods operate on an object's internal state and serve as the primary mechanism for object-to-object communication. Hiding internal state and requiring all interaction to be performed through an object's methods is known as data encapsulation, and it is a fundamental principle of object-oriented programming.

The bicycle example shows why encapsulation matters. If a bicycle only has six gears, a method that changes gears can reject any value less than one or greater than six. The object stays in control of how the outside world is allowed to use it.

### Bundling code into objects pays

The page lists four benefits of bundling code into individual software objects.

- **Modularity**: the source code for an object can be written and maintained independently of the source code for other objects, and once created an object can be passed around inside the system.
- **Information-hiding**: by interacting only with an object's methods, the details of its internal implementation remain hidden from the outside world.
- **Code re-use**: if an object already exists, perhaps written by another developer, you can use it in your program and trust it to run in your own code.
- **Pluggability and debugging ease**: if an object turns out to be problematic you can remove it and plug in a different one, the way you replace a broken bolt instead of the whole machine.

### A class is the blueprint

In the real world you find many individual objects of the same kind. There may be thousands of bicycles of the same make and model, each built from the same set of blueprints. In object-oriented terms, your bicycle is an instance of the class of objects known as bicycles. A class is the blueprint from which individual objects are created.

The tutorial's `Bicycle` class holds three fields, `cadence`, `speed` and `gear`, and five methods: `changeCadence`, `changeGear`, `speedUp`, `applyBrakes` and `printStates`. The fields represent the object's state and the methods define its interaction with the outside world.

Notice what that class does not have. It does not contain a main method. That is because it is not a complete application; it is just the blueprint for bicycles that might be used in an application. The responsibility of creating and using new objects belongs to some other class. A demo class creates two `Bicycle` objects and invokes methods on them, and the two objects end up with different states.

### Inheritance lets a class reuse another

Different kinds of objects often have a certain amount in common. Mountain bikes, road bikes and tandem bikes all share the characteristics of bicycles, yet each also defines additional features. Object-oriented programming allows classes to inherit commonly used state and behavior from other classes.

In the bicycle example, `Bicycle` becomes the superclass of `MountainBike`, `RoadBike` and `TandemBike`. In the Java programming language each class is allowed to have one direct superclass, and each superclass has the potential for an unlimited number of subclasses. You write a subclass with the `extends` keyword at the beginning of the class declaration:

```java
class MountainBike extends Bicycle {
    // new fields and methods for a mountain bike go here
}
```

That gives the subclass all the same fields and methods as the superclass, yet lets its code focus exclusively on the features that make it unique. The page adds a warning: you must document the state and behavior that each superclass defines, because that code will not appear in the source file of each subclass.

### An interface is a contract

Methods form the object's interface with the outside world, the way the buttons on the front of a television form the interface between you and the wiring behind the casing. In its most common form, an interface is a group of related methods with empty bodies.

A class takes on that contract with the `implements` keyword:

```java
class RoadBike implements Rideable {
    public void describeRide() {
        System.out.println("road bike ride");
    }
}
```

Implementing an interface allows a class to become more formal about the behavior it promises to provide. Interfaces form a contract between the class and the outside world, and this contract is enforced at build time by the compiler. If your class claims to implement an interface, all methods defined by that interface must appear in its source code before the class will successfully compile. One practical note from the page: to compile such a class you must add the `public` keyword to the implemented interface methods.

### A package is a namespace

A package is a namespace that organizes a set of related classes and interfaces. Conceptually you can think of packages as folders on your computer: pages in one folder, images in another, scripts in a third. Because software written in Java can be composed of hundreds or thousands of individual classes, it makes sense to keep things organized by placing related classes and interfaces into packages.

The Java platform provides an enormous class library, that is, a set of packages, suitable for use in your own applications. This library is the API. Its packages represent the tasks most commonly associated with general-purpose programming: a `String` object holds state and behavior for character strings, a `File` object lets you create, delete, inspect, compare or modify a file, and a `Socket` object supports network sockets. There are thousands of classes to choose from, which lets you focus on the design of your application rather than the infrastructure.

| Concept | What it is | How it appears in code |
|---|---|---|
| Object | An instance that stores state in fields and exposes behavior through methods | `Bicycle bike1 = new Bicycle();` |
| Class | The blueprint from which individual objects are created | `class Bicycle { int gear = 1; }` |
| Inheritance | A class inherits state and behavior from its superclass, one direct superclass only | `class MountainBike extends Bicycle` |
| Interface | A group of related methods, a contract enforced at build time by the compiler | `class RoadBike implements Rideable` |
| Package | A namespace that organizes a set of related classes and interfaces | The packages of the API, such as the ones holding `String` and `File` |

## Create related objects and inspect shared behavior

Priya splits her reporting tool. The bike part becomes a `Bicycle` class with state and methods, a `Rideable` interface that promises a description, and a `MountainBike` subclass that inherits the state and adds one field of its own. The `Main` class holds the entry point and creates the objects, exactly as the tutorial says a blueprint should not.

```java
interface Rideable {
    void describeRide();
}

class Bicycle {
    int cadence = 0;
    int speed = 0;
    int gear = 1;

    void changeCadence(int newValue) {
        cadence = newValue;
    }

    void changeGear(int newValue) {
        gear = newValue;
    }

    void speedUp(int increment) {
        speed = speed + increment;
    }

    void applyBrakes(int decrement) {
        speed -= decrement;
    }
}

class MountainBike extends Bicycle implements Rideable {
    int suspensionTravel = 120;

    public void describeRide() {
        System.out.println("cadence:" + cadence + " speed:" + speed + " gear:" + gear);
    }
}

public class Main {
    public static void main(String[] args) {
        Bicycle city = new Bicycle();
        city.changeCadence(50);
        city.speedUp(10);
        city.changeGear(2);
        System.out.println("city bike speed: " + city.speed);
        System.out.println("city bike gear: " + city.gear);

        MountainBike trail = new MountainBike();
        trail.changeCadence(40);
        trail.speedUp(15);
        trail.changeGear(3);
        trail.describeRide();
        System.out.println("suspension travel: " + trail.suspensionTravel);

        trail.applyBrakes(5);
        System.out.println("trail speed after braking: " + trail.speed);
        System.out.println("city speed is still: " + city.speed);
    }
}
```

The output is:

```text
city bike speed: 10
city bike gear: 2
cadence:40 speed:15 gear:3
suspension travel: 120
trail speed after braking: 10
city speed is still: 10
```

Every idea in the lesson shows up in that output. The two objects `city` and `trail` are separate instances of two classes, and their state is independent: braking the trail bike leaves the city bike at speed 10. The `trail` object calls `changeCadence`, `speedUp`, `changeGear` and `applyBrakes` without declaring them, because it inherited them from `Bicycle`. It also has `suspensionTravel`, which only it has. The call to `describeRide` works because `MountainBike` implements `Rideable` and the compiler checked that the method was there.

Priya's reviewer approves the split and asks one more thing: put the classes into packages so that the invoice part of the tool cannot collide with the bike part. That is the next step, and the package lesson in this course covers the syntax.

## Compare one interface with two independent objects

Oracle's [class tutorial](https://docs.oracle.com/javase/tutorial/java/concepts/class.html) builds two bicycle objects from one class and calls the same methods on both. Its [interface tutorial](https://docs.oracle.com/javase/tutorial/java/concepts/interface.html) describes an interface as a contract. This fixture uses two counters with independent state.

```java
interface Counted {
    int count();
}

final class Inventory implements Counted {
    private final int units;

    Inventory(int units) {
        this.units = units;
    }

    public int count() {
        return units;
    }
}

final class ObjectProbe {
    public static void main(String[] args) {
        Counted east = new Inventory(3);
        Counted west = new Inventory(7);
        if (east == west || east.count() != 3 || west.count() != 7) {
            throw new AssertionError("independent state");
        }
        System.out.println(east.count() + west.count());
    }
}
```

The variables have an interface type. Each new expression constructs its own object with a different value. The caller accesses only the declared interface operation and prints the combined count of ten. A reviewer can now check both the common behavior and the separate object state. Sharing one type is distinct from sharing one instance. A future Inventory implementation can change the internal storage while keeping the count contract for these callers.

## Preserve the distinction between state and behavior

- **Putting everything in one class.** If a class holds state that never travels together, you have no objects, only a bag of fields. Split by state and behavior, not by file size.
- **Letting outside code touch the fields directly.** Interaction should go through methods. That is what data encapsulation means, and it is what lets a method reject an invalid value.
- **Expecting a blueprint class to run.** A class such as `Bicycle` does not contain a main method, because creating and using objects belongs to another class.
- **Thinking a class can have several superclasses.** Each class is allowed to have one direct superclass, although a superclass can have an unlimited number of subclasses.
- **Copying superclass code into a subclass.** Inheritance gives you the fields and methods already. Duplicating them hides the design and creates two things to maintain.
- **Claiming an interface without implementing it.** The contract is enforced at build time by the compiler, so a missing method stops the build, and the implemented methods must be public.

## Identify object relationships for the exam

- Describe an object in terms of state and behavior, and say where each is stored.
- Name data encapsulation and explain what hiding internal state buys you.
- State the relationship between a class and an object, using the blueprint and instance wording.
- Recall the rule of one direct superclass and the keyword that names it.
- Explain what the compiler enforces when a class implements an interface.
- Define a package and say why the API is organized into packages.

## Check the contract through the caller's type

- Real-world and software objects alike have state and behavior; an object stores state in fields and exposes behavior through methods.
- Data encapsulation means hiding internal state and requiring all interaction to go through methods.
- Bundling code into objects gives modularity, information-hiding, code re-use, and pluggability.
- A class is the blueprint from which individual objects are created, and a blueprint class need not have a main method.
- Inheritance lets a subclass inherit commonly used state and behavior, with one direct superclass and unlimited subclasses.
- An interface is a group of related methods that forms a contract enforced at build time by the compiler.
- A package is a namespace that organizes related classes and interfaces, and the API is a large set of them.
