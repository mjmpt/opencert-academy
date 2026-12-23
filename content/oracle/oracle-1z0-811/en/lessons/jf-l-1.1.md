---
id: jf-l-1.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-1.1, j8f-1.2]
lang: en
title: "Java as a language and a platform"
summary: "Java technology is both a programming language and a platform, its source code is compiled into bytecode that the Java Virtual Machine runs, and that is why one build can run on more than one operating system."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/getStarted/intro/definition.html
    title: "About the Java Technology (Oracle)"
    checked: 2026-12-23
    expect: ["a programming language and a platform", "the hardware or software environment", "a software-only platform", "ready-made software components"]
  - url: https://docs.oracle.com/javase/tutorial/getStarted/intro/cando.html
    title: "What Can Java Technology Do? (Oracle)"
    checked: 2026-12-23
    expect: ["a powerful software platform", "the javac compiler", "the core functionality"]
  - url: https://docs.oracle.com/javase/tutorial/getStarted/intro/changemylife.html
    title: "How Will Java Technology Change My Life? (Oracle)"
    checked: 2026-12-23
    expect: ["compiled into machine-independent bytecodes", "helps you avoid memory leaks", "four times smaller"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A team wants one report artifact across machines

Ines is a new developer on a small team that maintains a billing tool. Her first task is one page for the team wiki that answers two questions from the support desk. Is Java a language or a product? And why does the same build run on a Windows laptop and on a Linux server? She writes a draft, and her reviewer strikes two sentences. The first says that a Java program only runs on the machine where it was compiled. The second says that the team must ship a separate build for every operating system. Both sentences are wrong, and both come from the same missing fact. A machine does not run your source code. It runs bytecode, and the Java Virtual Machine reads that bytecode on whatever operating system it sits on. This lesson gives you the vocabulary the rest of the course assumes, so that sentence from the review makes sense.

## Java source, bytecode, runtime, and API

### Java is two things at once

Java technology is both a programming language and a platform. The two parts do different jobs, and the exam asks about both.

The language part is the syntax you write: classes, methods, statements and expressions. The Oracle page describes that language with a list of buzzwords: Simple, Object oriented, Distributed, Multithreaded, Dynamic, Architecture neutral, Portable, High performance, Robust and Secure. You do not have to recite the list. You should notice, though, that words like Architecture neutral and Portable are claims about the language and its runtime together, not about your code alone.

The platform part is the environment the program runs in. A platform is the hardware or software environment in which a program runs. Most platforms, such as Microsoft Windows, Linux, the Solaris operating system and Mac OS, are a combination of an operating system and the hardware underneath it. The Java platform is different. It is a software-only platform that runs on top of other hardware-based platforms. That one sentence explains most of what surprises new developers.

### The platform has two components

The Java platform has two components: the Java Virtual Machine and the Java Application Programming Interface, known as the API.

The Java Virtual Machine, written JVM, is the base of the platform. It is ported onto many hardware-based platforms, so the same bytecode can run on a laptop, a server or a small device. The API is a large collection of ready-made software components that provide many useful capabilities. It is grouped into libraries of related classes and interfaces, and those libraries are known as packages. The API and the Java Virtual Machine insulate the program from the underlying hardware. Your code calls the API, and the JVM turns those calls into work on the real machine.

The page also states the trade-off. As a platform-independent environment, the Java platform can be a bit slower than native code. Advances in compiler and virtual machine technology have brought performance close to native code without threatening portability. Some virtual machines, such as the Java SE HotSpot, do extra steps at runtime, for example finding performance bottlenecks and recompiling frequently used sections of code into native code.

### Source code becomes bytecode

This is the fact that fixes both sentences on Ines's page.

All source code is first written in plain text files ending with the .java extension. The javac compiler compiles those source files into .class files. A .class file does not contain code that is native to your processor. It contains bytecodes, which are the machine language of the Java Virtual Machine. The java launcher tool then runs your application with an instance of the Java Virtual Machine.

Three names appear in that pipeline, and they are not interchangeable:

- `javac` is the compiler. It reads source files and writes class files.
- A `.class` file holds bytecode. It is not native code for your processor.
- `java` is the launcher. It starts a JVM and hands it a class to run.

Because the Java VM is available on many different operating systems, the same .class files are capable of running on Microsoft Windows, the Solaris OS, Linux or Mac OS. You compile once and run anywhere a JVM exists.

### What a full implementation gives you

Every full implementation of the Java platform provides five groups of features.

- **Development Tools**: everything you need for compiling, running, monitoring, debugging and documenting. For a new developer the main tools are the javac compiler, the java launcher and the javadoc documentation tool.
- **API**: the core functionality of the language. It offers a wide array of useful classes ready for use, from basic objects to networking, security, XML generation and database access.
- **Deployment Technologies**: standard mechanisms such as the Java Web Start software and the Java Plug-In software for deploying applications to end users.
- **User Interface Toolkits**: JavaFX, Swing and Java 2D make it possible to create sophisticated graphical user interfaces.
- **Integration Libraries**: Java IDL, JDBC, JNDI, Java RMI and Java RMI-IIOP enable database access and manipulation of remote objects.

You will use the development tools and the API in this course. The other groups appear when you build a real application.

### Why teams choose it

The Oracle page makes four claims you should be able to repeat in your own words.

- **Write less code.** Program metrics such as class counts and method counts suggest that a program written in Java can be four times smaller than the same program written in C++.
- **Write better code.** Automatic garbage collection helps you avoid memory leaks, and object orientation plus a wide-ranging API let you reuse existing, tested code and introduce fewer bugs.
- **Avoid platform dependencies.** You keep a program portable by avoiding the use of libraries written in other languages.
- **Write once, run anywhere.** Applications are compiled into machine-independent bytecodes, so they run consistently on any Java platform.

Read the third claim carefully. Portability is not automatic. It depends on what your program links against. A program that calls a library written in another language stops being portable the moment it does.

| Item | What the page says | Why it matters to you |
|---|---|---|
| Java programming language | A high-level, general-purpose language described as simple, object oriented, distributed, multithreaded, dynamic, architecture neutral, portable, high performance, robust and secure | This is the syntax you type every day |
| Java platform | A software-only platform that runs on top of hardware-based platforms | It is what makes the same program run on several systems |
| Java Virtual Machine | The base of the platform, ported onto many hardware platforms | It reads the bytecode and does the work on your machine |
| API | A large collection of ready-made software components, grouped into packages | You call it instead of writing everything yourself |
| Bytecode | The machine language of the Java Virtual Machine, stored in .class files | It is the portable middle step between source code and a running program |

## Identify the parts of a running Java program

Ines replaces her two wrong sentences with a short program that her teammates can compile and run. The program prints the pipeline and the two components of the platform, and it ends with one small object so that the page shows the language side as well as the platform side.

```java
public class Main {
    public static void main(String[] args) {
        System.out.println("Java technology is both a programming language and a platform.");
        System.out.println();
        System.out.println("Build pipeline:");
        System.out.println("1. you write Bike.java in plain text");
        System.out.println("2. javac compiles it into Bike.class, which holds bytecodes");
        System.out.println("3. java starts an instance of the Java Virtual Machine");
        System.out.println();
        System.out.println("Two components of the Java platform:");
        System.out.println("the Java Virtual Machine and the API.");
        System.out.println();
        Lamp deskLamp = new Lamp();
        deskLamp.turnOn();
        deskLamp.describe();
        deskLamp.turnOff();
        deskLamp.describe();
    }
}

class Lamp {
    boolean on;

    void turnOn() {
        on = true;
    }

    void turnOff() {
        on = false;
    }

    void describe() {
        System.out.println("lamp is on: " + on);
    }
}
```

The output is:

```text
Java technology is both a programming language and a platform.

Build pipeline:
1. you write Bike.java in plain text
2. javac compiles it into Bike.class, which holds bytecodes
3. java starts an instance of the Java Virtual Machine

Two components of the Java platform:
the Java Virtual Machine and the API.

lamp is on: true
lamp is on: false
```

Read the output as a summary of the lesson. Line one is the definition. The three numbered lines are the pipeline: a plain text source file, a compiler that produces a class file holding bytecodes, and a launcher that starts a JVM. The next two lines name the two components of the platform. The last two lines are the language side: `deskLamp` is an object with a state (`on`) and behavior (`turnOn`, `turnOff`, `describe`).

Two details are worth copying into your own notes. First, the file is called `Main.java` because the public class inside it is called `Main`. Second, the class `Lamp` is in the same file but is not public. A file may hold several classes; only the public one has to match the file name. The reviewer accepts the page with one addition: a line saying that portability depends on avoiding libraries written in other languages.

## Inspect the three layers used by a small report

Oracle's [Java technology overview](https://docs.oracle.com/javase/tutorial/getStarted/intro/definition.html) diagrams the path from source code through bytecode to execution in a JVM. Its [Hello World example](https://docs.oracle.com/javase/tutorial/getStarted/cupojava/unix.html) uses the standard output API. This adaptation prints a report label without machine-specific paths.

```java
final class PlatformReport {
    public static void main(String[] args) {
        String record = "R14";
        System.out.println("Report " + record);
    }
}
```

Compile and then launch the class. The output is `Report R14`. The string and concatenation rules come from Java the language. The compiler encodes their behavior in a class file. Loading and executing that class file is a runtime task, and printing uses the standard library. The source and class file serve different purposes, even on the same host. To validate a deployment, check the Java release used for compilation, the target Java version, and whether the program's APIs exist there. The simple report uses Java 8 APIs and has no dependence on the working directory. A real report that reads a platform-specific path still needs its own platform checks.

## Separate platform behavior from application assumptions

- **Calling Java only a language.** It is both a language and a platform. The platform is the JVM plus the API, and it runs on top of hardware-based platforms.
- **Thinking a .class file is native code.** A .class file does not contain code that is native to your processor. It holds bytecodes, which the JVM reads.
- **Mixing up javac and java.** `javac` compiles source files into class files. `java` starts a JVM and runs a class. You need both, in that order.
- **Assuming portability is automatic.** A program stays portable only if you avoid libraries written in other languages. Native code breaks the chain.
- **Confusing the JVM with the API.** The JVM runs the bytecode. The API is the library of ready-made components your code calls. Neither one alone is the platform.
- **Quoting performance as a selling point without the caveat.** The platform can be a bit slower than native code, even though virtual machine technology has closed much of the gap.

## Trace a Java delivery for the exam

- Say that Java technology is both a programming language and a platform, and name the two components of the platform.
- Describe the pipeline from a .java source file to a running program, naming javac, the .class file, bytecode and the java launcher.
- Explain why the same .class files run on Microsoft Windows, Linux, the Solaris OS and Mac OS.
- Identify which buzzwords the page uses for the language, and recognise Architecture neutral and Portable as platform claims.
- State the trade-off the page admits: a platform-independent environment can be slower than native code.

## Check what portability requires from the target

- Java technology is both a programming language and a platform.
- The platform is a software-only layer: the Java Virtual Machine plus the API, and the API is grouped into packages.
- Source code lives in plain text .java files; javac compiles them into .class files that hold bytecode.
- Bytecode is the machine language of the Java Virtual Machine, not the machine language of your processor.
- The java launcher runs your application with an instance of the JVM, which is why one build runs on many operating systems.
- A full implementation gives you development tools, the API, deployment technologies, user interface toolkits and integration libraries.
- Portability depends on you: avoid libraries written in other languages and the program stays portable.
