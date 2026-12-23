---
id: jf-l-2.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-2.1, j8f-2.4]
lang: en
title: "Compiling and running a Java program"
summary: "The JDK holds the development tools, the JRE runs your program, the JVM reads the bytecode, and javac and java are the two commands you type to get from a .java file to a running program."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/tutorial/getStarted/intro/definition.html
    title: "About the Java Technology (Oracle)"
    checked: 2026-12-23
    expect: ["runs your application with an instance"]
  - url: https://docs.oracle.com/javase/tutorial/getStarted/cupojava/win32.html
    title: "Hello World tutorial for Microsoft Windows (Oracle)"
    checked: 2026-12-23
    expect: ["Make sure you download the JDK", "translates its text into instructions", "you must capitalize consistently"]
  - url: https://docs.oracle.com/javase/tutorial/getStarted/problems/index.html
    title: "Common Problems (and Their Solutions) (Oracle)"
    checked: 2026-12-23
    expect: ["Windows cannot find the compiler", "java cannot find your bytecode file", "have a main method"]
  - url: https://docs.oracle.com/javase/8/docs/technotes/tools/windows/javac.html
    title: "javac (Oracle)"
    checked: 2026-12-23
    expect: ["Reads Java class and interface definitions", "must have .java suffixes"]
  - url: https://docs.oracle.com/javase/8/docs/technotes/tools/windows/java.html
    title: "java (Oracle)"
    checked: 2026-12-23
    expect: ["Launches a Java application", "loading the specified class", "must be declared public and static"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## The source file was saved but the class could not launch

A ticket lands on the team board from Tomas, who joined last week. Tomas wrote a small program, saved it, opened a command window and typed `java Main`. The window answers that it could not find or load main class Main. Tomas is sure the file was saved, because the editor showed it being written. Two things are missing. The compiler never ran, so no .class file exists. And when Tomas does run the compiler, the command has to name the file name with its .java suffix, while the launcher takes the class name without any suffix. That mix-up causes most of the first-week failures on any Java team. This lesson walks the two commands from end to end and names the errors that each one produces, so that you can read a message and know which step failed.

## JDK tools, JRE, and JVM responsibilities

### Three names that are not the same thing

The words JDK, JRE and JVM are used as if they were synonyms. They are not.

- **JDK**, the Java SE Development Kit, is the package you install when you write code. The tutorial checklist for a first program asks for the Java SE Development Kit 8 and adds a warning: make sure you download the JDK, not the JRE.
- **JRE**, the Java Runtime Environment, is what the launcher starts. The java command starts a Java application by starting the Java Runtime Environment, loading the specified class and calling that class's main method.
- **JVM**, the Java Virtual Machine, is the engine inside the runtime. It reads bytecode and carries it out on this particular machine. Standard options are guaranteed to be supported by all implementations of the JVM, which is why an option such as the class path works the same everywhere.

A simple way to keep them apart: the JDK is for building, the JRE is for running, and the JVM is the part of the JRE that actually executes.

### The first command: javac

The javac command reads class and interface definitions, written in the Java programming language, and compiles them into bytecode class files. It translates the text of your source file into instructions that the Java virtual machine can understand.

Four rules come with it:

- Source code file names must have .java suffixes, and class file names must have .class suffixes.
- Both files must have root names that identify the class. A class called `MyClass` lives in `MyClass.java` and compiles into `MyClass.class`.
- By default the compiler puts each class file in the same directory as its source file. The `-d` option sets another destination directory, and that directory must already exist.
- Both the compiler and the launcher are case-sensitive, so you must capitalize consistently. `HelloWorldApp` is not the same as `helloworldapp`.

### The second command: java

The java command launches a Java application. Its synopsis is `java [ options ] classname [ args ]`, where classname is the name of the class to be launched and args are the arguments passed to the main method.

The launcher starts the JRE, loads the specified class and calls its main method. That method must be declared public and static, it must not return any value, and it must accept a String array as a parameter. The JRE searches for the startup class and for other classes used by the application in three sets of locations: the bootstrap class path, the installed extensions and the user's class path. Arguments after the class name are passed to the main method.

Two details catch people out. The argument is the name of the class, not the name of the file, so you write `java Main` and never `java Main.class`. And the class you name must contain a main method, because the Java VM requires that the class you execute with it have a main method at which to begin execution.

### The errors you will actually see

The common problems page groups the failures by the step that produced them.

| Step | Message | What it means |
|---|---|---|
| javac | 'javac' is not recognized as an internal or external command, operable program or batch file | Windows cannot find the compiler, so the JDK bin directory is not on your PATH |
| javac | Class names, 'HelloWorldApp', are only accepted if annotation processing is explicitly requested | You forgot the .java suffix and typed `javac HelloWorldApp` |
| javac | Testing.java:8: error: ';' expected | A syntax error; the message shows the line, the code and the position, and no .class file is created |
| javac | Testing.java:8: error: variable count might not have been initialized | A semantic error; again no .class file is created |
| java | Exception in thread "main" java.lang.NoClassDefFoundError: HelloWorldApp | java cannot find your bytecode file, so change to the directory that holds it or fix the class path |
| java | Could not find or load main class HelloWorldApp.class | You ran the launcher on the .class file; the argument is the name of the class, not the filename |
| java | Exception in thread "main" java.lang.NoSuchMethodError: main | The class has no main method for the VM to start from |

Read the message, then ask which of the two commands produced it. A message from javac means no .class file exists yet. A message from java means the class file is there but cannot be found, or cannot be started.

### What happens between the two commands

Between `javac Main.java` and `java Main` the text of your program becomes a .class file holding bytecodes. That file is not native code for your processor. It is the portable middle step, and it is the reason the same build runs on more than one operating system. If the compile step fails, there is nothing for the launcher to run, which is why every compiler error ends with the same advice: fix the errors and try again.

## Compile the source and launch the named class

Tomas fixes the ticket in three steps. First, check that the file name matches the public class name. Then compile. Then run the class, with no suffix. The program below is the one Tomas wrote; it holds two classes in one file so that you can see that the compiler writes a class file for each of them.

```java
class Greeter {
    String shout(String text) {
        return text.toUpperCase() + "!";
    }
}

public class Main {
    public static void main(String[] args) {
        Greeter helper = new Greeter();
        System.out.println(helper.shout("compiled"));
        System.out.println();
        System.out.println("javac Main.java");
        System.out.println("java Main");
        System.out.println();
        System.out.println("classes in this file: Main and Greeter");
        System.out.println("class files after javac: Main.class and Greeter.class");
    }
}
```

The output is:

```text
COMPILED!

javac Main.java
java Main

classes in this file: Main and Greeter
class files after javac: Main.class and Greeter.class
```

The two commands behind that output are typed in this order: first `javac Main.java`, then `java Main`. The compiler takes the file name with its suffix, and the launcher takes the class name without one.

`javac Main.java` reads the file and writes `Main.class` and `Greeter.class` into the same directory. `java Main` starts the JRE, loads `Main`, and calls its main method. The first line printed comes from the `Greeter` object, which proves that both classes were compiled and linked. Tomas closes the ticket with one note for the wiki: compile with the suffix, run without it.

## Verify compilation and launch as separate steps

Oracle's [Hello World tutorial](https://docs.oracle.com/javase/tutorial/getStarted/cupojava/unix.html#unix-2) compiles a named source file and then launches the class without a filename suffix. This report has one public class and writes a single fixture message. Save it as `BuildProbe.java`.

```java
public final class BuildProbe {
    public static void main(String[] args) {
        System.out.println("build probe ready");
    }
}
```

Use a clean scratch directory first, so an older class file cannot mask a failed compile. On a Java 8 compiler use `javac BuildProbe.java`; on a current JDK that supports Java 8 targeting you can run `javac --release 8 BuildProbe.java`. Then run `java -cp . BuildProbe` to print the message. The class path points the launcher to the directory containing the artifact. A native check should assert that the compiler returned success and that the class actually produced the expected output. Attempting to launch before compiling in the empty directory checks the separate class-load failure. A source text validator in a browser cannot produce that artifact.

```oca-walkthrough
{
  "id": "jf-l-2-1-flow",
  "platform": "Java SE 8 foundations",
  "mode": "flow",
  "title": "Compile the Java source before launching the class",
  "caption": "Illustrative trace of the Java example verified with a native JDK.",
  "trademark": "Java and Oracle are registered trademarks of Oracle and its affiliates.",
  "nodes": [
    {
      "id": "step0",
      "label": "Select the source file"
    },
    {
      "id": "step1",
      "label": "Write the class artifact"
    },
    {
      "id": "step2",
      "label": "Launch the class"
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
      "label": "Select the source file",
      "note": "javac reads BuildProbe.java and checks Java source rules.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Write the class artifact",
      "note": "A successful compile creates BuildProbe.class in the selected output directory.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Launch the class",
      "note": "java uses the class name on the class path and invokes its main method.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Diagnose compile and launch failures at their own steps

- **Running java before javac.** Without a .class file there is nothing to launch, and the launcher reports that it cannot find or load the main class.
- **Typing the suffix to the launcher.** `java Main.class` is wrong. The argument is the name of the class, not the filename.
- **Typing the class name to the compiler.** `javac Main` is wrong. Source code file names must have .java suffixes.
- **Fighting the case of a name.** Both tools are case-sensitive. `Main`, `main` and `MAIN` are three different names to them.
- **Running the program from the wrong directory.** The JRE looks in the user's class path, which is usually the current directory. Change to the directory that holds the .class file.
- **Ignoring a compile error.** An error such as an uninitialized variable means no .class file was created, so the run step will fail next.

## Recognize tool commands for the exam

- Name the three components JDK, JRE and JVM, and say which one the java command starts.
- State the required signature of the main method and explain why the launcher needs it.
- Predict the message when you compile without the .java suffix, and when you run with the .class suffix.
- Explain what NoClassDefFoundError tells you about the current directory or the class path.
- Describe where the compiler puts the .class file by default and which option changes that.

## Verify the class artifact and launch directory

- The JDK is the development kit you install to write code; the tutorial says to download the JDK, not the JRE.
- The JRE is the runtime environment that the java command starts; the JVM is the engine inside it that reads bytecode.
- `javac` reads class and interface definitions and compiles them into bytecode class files.
- Source files end in .java, class files end in .class, and both roots identify the class.
- `java [options] classname [args]` loads the class and calls its main method, which must be public, static, void and take a String array.
- The launcher takes the class name with no suffix; the compiler takes the file name with its suffix.
- Compiler errors mean no .class file exists, and launcher errors mean the class file cannot be found or cannot be started.
