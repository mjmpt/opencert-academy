---
id: cpe-l-4.1
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids:
  - cpe-4.1
lang: en
title: Declare and define structures in C++
summary: Learn how to declare and define C++ structures with the struct keyword, member variables, default member initializers, aggregate initialization, and how struct differs from class in default member access.
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: "CPE: C++ Certified Entry-Level Programmer Certification (C++ Institute)"
    checked: 2026-12-23
    expect:
      - CPE-20-01
      - Structures and Strings
  - url: https://learn.microsoft.com/en-us/cpp/cpp/struct-cpp
    title: "struct (C++) | Microsoft Learn"
    checked: 2026-12-23
    expect:
      - struct
review:
  expert:
    by: ""
    date: ""
  second:
    by: ""
    date: ""
status: draft
---

## A report adds a field to a device record

Imagine you are writing a monitoring tool for a server room. Each temperature sensor reports four related values: an integer sensor ID, a room name, a temperature reading in degrees Celsius, and a boolean flag indicating whether the sensor is active. Storing these four values in four separate variables (`sensorId`, `sensorRoom`, `sensorTemp`, `sensorActive`) works for a single sensor, yet it becomes unmanageable as soon as you track ten or fifty sensors. Keeping parallel arrays synchronized is error-prone because sorting or removing an entry in one array requires updating every other array at the exact same index.

C++ solves this problem with structures. By grouping logically related variables of different types under a single user-defined type using the `struct` keyword, you can treat each sensor reading as one cohesive unit. Every `SensorReading` object carries its own ID, location, temperature, and status together, making your code easier to read, pass to functions, and maintain.

## Structure declarations, definitions, and aggregates

### The `struct` keyword and syntax

A structure (often called a `struct`) is a user-defined composite data type that groups one or more variables, known as member variables or fields, under a single name. Unlike an array, whose elements must all share the same type, a `struct` can combine `int`, `double`, `bool`, `std::string`, and even other structures.

You define a structure using the `struct` keyword, followed by the type name, an opening brace `{`, the member declarations, a closing brace `}`, and a mandatory trailing semicolon `;`:

```cpp
struct SensorReading {
    int id;
    std::string location;
    double celsius;
    bool active;
};
```

Forgetting the trailing semicolon after the closing brace is one of the most common syntax errors in C++. The compiler expects the semicolon because C++ allows you to declare variables of the structure type immediately between `}` and `;` (for example, `struct Point { int x; int y; } origin;`), although declaring the type and variables in separate statements is much clearer and preferred in modern C++.

Notice that defining a `struct` does not allocate memory by itself. It creates a blueprint (a type). Memory is allocated only when you declare variables (instances) of that type, such as `SensorReading labSensor;`.

### Member variables and default member initializers

Inside a structure definition, you declare member variables just as you declare ordinary variables, each ending with its own semicolon. In C++98, member variables could not be given default values directly inside the `struct` body; uninitialized built-in members (such as `int` or `double`) contained indeterminate garbage values if a variable was default-initialized.

Since C++11, you can provide default member initializers (also called in-class member initializers) directly in the `struct` definition using either `=` or `{}`:

```cpp
struct SensorReading {
    int id = 0;
    std::string location = "unassigned";
    double celsius{20.0};
    bool active = true;
};
```

When you create a `SensorReading` object without supplying explicit values, each member receives its default member initializer. If you do supply values during initialization, your explicit values override the defaults.

### Aggregate initialization and partial initialization

A structure with all `public` non-static data members, no user-declared constructors, no private or protected members, and no virtual functions is an aggregate. C++ supports aggregate initialization using braced initializer lists `{}`:

```cpp
SensorReading labSensor{101, "Lab-A", 23.5, true};
```

The values inside the braces are assigned to the structure members in the exact order they are declared in the `struct` definition. In the example above, `101` initializes `id`, `"Lab-A"` initializes `location`, `23.5` initializes `celsius`, and `true` initializes `active`.

If you provide fewer initializers than there are members, C++ initializes the remaining members using their default member initializers (if present) or value-initializes them (setting built-in numeric types to `0`, booleans to `false`, and calling default constructors for class types like `std::string`). Providing more initializers than members causes a compilation error.

You can also use copy-list-initialization syntax with `=`:

```cpp
SensorReading s = {102, "Storage", 18.0, false};
```

Both `SensorReading s{...};` and `SensorReading s = {...};` perform aggregate initialization. Note that direct-list-initialization without `=` is slightly preferred in modern C++ because it avoids extra syntactic noise and prevents narrowing conversions (for example, passing `3.14` to an `int` member triggers a compiler error or warning under brace initialization).

### Comparing `struct` and `class` in C++

In C++, `struct` and `class` are almost identical. Both can contain data members, member functions, constructors, destructors, and access specifiers (`public`, `private`, `protected`). The fundamental difference between them is the default access level:

| Feature | `struct` | `class` |
| --- | --- | --- |
| Default member access | `public` | `private` |
| Default inheritance access | `public` | `private` |
| Can contain member functions | Yes | Yes |
| Can have constructors | Yes | Yes |
| Typical C++ convention | Plain data records and passive bundles | Encapsulated objects with invariants |

If you omit an access specifier inside a `struct`, every member is `public` by default, meaning any function in your program can read or modify those members directly. In a `class`, members are `private` by default, restricting access to member functions and friends.

By convention, C++ developers use `struct` for simple data aggregates where members can be freely read and written without breaking class invariants, and `class` when internal state must be protected behind `private` members and `public` methods.

### Forward declarations and scope

A structure definition usually appears at file scope (outside `main()` and other functions) or inside a namespace so multiple functions can use the type. You can also define a `struct` locally inside a function if only that function needs it.

If two structures need to refer to each other by pointer or reference, you can write a forward declaration:

```cpp
struct Node; // forward declaration
```

A forward declaration tells the compiler that `Node` is a structure type without yet specifying its members. Until the full definition appears, `Node` is an incomplete type: you can declare pointers or references to `Node`, but you cannot declare a `Node` value or access its members because the compiler does not yet know its size or layout.

## Construct independent records from known values

Let us walk through a complete program that defines a `SensorReading` structure with default member initializers and creates three instances using default initialization, full aggregate initialization, and partial aggregate initialization.

1. Include `<iostream>` for console output and `<string>` for `std::string`.
2. Define `SensorReading` at global scope with four members and default member initializers, ending the definition with a semicolon.
3. Inside `main()`, create `defaultSensor` with no braces or arguments so all four default member initializers take effect.
4. Create `labSensor` with all four values supplied in declaration order.
5. Create `partialSensor` with only two values (`id` and `location`); `celsius` and `active` automatically fall back to their default member initializers (`20.0` and `true`).
6. Print the fields of each structure to verify the resulting values.

```cpp
#include <iostream>
#include <string>

struct SensorReading {
    int id = 0;
    std::string location = "unassigned";
    double celsius = 20.0;
    bool active = true;
};

int main() {
    SensorReading defaultSensor;
    SensorReading labSensor{101, "Lab-A", 23.5, true};
    SensorReading partialSensor{102, "Storage"};

    std::cout << "Default: " << defaultSensor.id << ", " << defaultSensor.location
              << ", " << defaultSensor.celsius << ", " << defaultSensor.active << "\n";
    std::cout << "Lab: " << labSensor.id << ", " << labSensor.location
              << ", " << labSensor.celsius << ", " << labSensor.active << "\n";
    std::cout << "Partial: " << partialSensor.id << ", " << partialSensor.location
              << ", " << partialSensor.celsius << ", " << partialSensor.active << "\n";
    return 0;
}
```

Compiling with `g++ -std=c++17 -Wall -Wextra` and running the executable produces:

```text
Default: 0, unassigned, 20, 1
Lab: 101, Lab-A, 23.5, 1
Partial: 102, Storage, 20, 1
```

Notice how `partialSensor` receives `102` and `"Storage"` from the brace initializer list, while `celsius` remains `20` and `active` remains `1` (`true`) from the default member initializers.

## Use a default on an omitted aggregate member

The [Microsoft Learn struct example](https://learn.microsoft.com/en-us/cpp/cpp/struct-cpp#example) defines a named record and declares separate instances. The [aggregate initialization reference](https://learn.microsoft.com/en-us/cpp/cpp/initializers#agginit) describes how brace initializers map to members. The fixture has a sample label, count, and checked flag.

```cpp
#include <cassert>
#include <iostream>
#include <string>

struct Device {
    std::string name;
    int units{};
    bool checked{false};
};

int main()
{
    Device first{"switch-01", 4};
    Device second{"device-02", 7, true};
    assert(first.name == "switch-01" && first.units == 4 && !first.checked);
    assert(second.units == 7 && second.checked);
    std::cout << first.units << ' ' << second.units << '\n';
}
```

The values in braces follow the declaration order. The first object omits the flag, so the member's default applies. The second explicitly initializes the flag to true. A reordered declaration can change how positional initializers are read. Check the names and values together in tests when members have compatible types, because correct compilation alone might leave a count or flag assigned to the wrong field.

## Keep field order and initialization in view

- **Omitting the trailing semicolon**: Writing `struct Point { int x; int y; }` without `;` at the end causes a syntax error on whatever declaration or function follows the closing brace.
- **Assuming `struct` variables are zero-initialized without defaults**: If a `struct` has no default member initializers and you write `Point p;` inside a function, built-in members like `int` or `double` hold indeterminate values. Use `Point p{};` or add default member initializers to guarantee safe defaults.
- **Misordering values in aggregate initialization**: Braced initialization matches values strictly by declaration order, not by type or name. Swapping two `int` fields in `{10, 20}` compiles silently and assigns the wrong values to each member.
- **Confusing `struct` and `class` default visibility**: Expecting `struct` members to be `private` by default leads to incorrect assumptions about encapsulation; `struct` members are `public` unless you explicitly write `private:`.
- **Trying to compare two structs with `==` automatically**: In C++17 and earlier, `struct` types do not get an automatic `operator==`. Comparing `a == b` without defining `operator==` results in a compilation error.

## Read declarations and definitions for the exam

- Expect questions testing valid `struct` syntax, especially the mandatory semicolon after the closing brace `};`.
- Be ready to identify the default access specifier for `struct` (`public`) versus `class` (`private`).
- Know how aggregate initialization `{val1, val2}` maps values to members in declaration order, and what happens when fewer initializers than members are provided.
- Recognize C++11+ default member initializers inside a `struct` body and understand that explicit brace initializers override them.
- Understand that a `struct` definition declares a type without allocating memory until an object of that type is instantiated.

## Verify defaults as well as supplied fields

- A `struct` groups variables of potentially different types into a single user-defined type.
- Every `struct` definition ends with a closing brace followed by a semicolon (`};`).
- Default member initializers (C++11 and later) assign safe fallback values to members when an object is created without explicit values.
- Aggregate initialization uses `{...}` to initialize members in the exact order they are declared, with omitted trailing members using their defaults or zero-initialization.
- In C++, `struct` defaults to `public` member and inheritance access, whereas `class` defaults to `private`.
