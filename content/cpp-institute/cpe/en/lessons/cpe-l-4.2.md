---
id: cpe-l-4.2
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids:
  - cpe-4.2
lang: en
title: Access structure members using the dot operator
summary: Learn how to read and modify structure fields with the dot operator, work with nested structures, pass structures by const reference or mutable reference, and contrast dot with the arrow operator.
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

## A report tries to update a pointed-to structure with dot

Once you have defined a structure and created variables of that type, you need a way to inspect and update individual fields. Suppose your human resources application tracks employees using an `Employee` structure that stores an ID, a name, an office `Address` (itself a structure containing a city and postal code), and a salary. When an employee relocates to a new office or earns a raise, your code must update only the relevant fields without rebuilding the entire record from scratch.

At the same time, you want helper functions to print employee details without copying large strings unnecessarily, and other functions to apply a salary increase directly to the original structure. Mastering the dot (`.`) member access operator, nested member access, reference parameters, and the distinction between `.` and `->` gives you complete control over structure data.

## Object and pointer member access

### Reading and modifying members with the dot (`.`) operator

The dot operator (`.`), officially called the member access operator, connects a structure variable (or reference to a structure) on its left with the name of a member on its right:

```cpp
objectName.memberName
```

You use the dot operator both to read a member's value and to assign a new value to it:

```cpp
Employee emp{1001, "Alice", {"Seattle", 98101}, 70000.0};
std::cout << emp.name << "\n";   // reads emp.name
emp.salary = 75000.0;            // modifies emp.salary
```

Because `emp.salary` has type `double`, you can apply any valid `double` operation to it, including compound assignments such as `emp.salary += 2500.0;` or `emp.salary *= 1.10;`.

Unlike arrays, where assigning one array to another is illegal, you can copy an entire structure using the assignment operator `=`:

```cpp
Employee backup = emp;
```

This performs a member-by-member copy of every field from `emp` into `backup`. Modifying `backup.salary` afterward does not affect `emp.salary`, because `backup` is an independent object in memory.

### Nested structures and chained dot access

A structure member can itself have a structure type. This pattern, called composition or nested structures, models hierarchical data cleanly. For example, `Employee` can contain an `Address` member named `office`:

```cpp
struct Address {
    std::string city;
    int postalCode;
};

struct Employee {
    int id;
    std::string name;
    Address office;
    double salary;
};
```

To reach a member inside a nested structure, chain the dot operator from left to right. The dot operator associates left-to-right, so `emp.office.city` first accesses the `office` member of `emp` (which has type `Address`), and then accesses the `city` member of that `Address` (which has type `std::string`):

```cpp
emp.office.city = "Portland";
emp.office.postalCode = 97201;
std::cout << emp.office.city << "\n";
```

You can also initialize nested structures with nested braced initializer lists:

```cpp
Employee alice{1001, "Alice", {"Seattle", 98101}, 70000.0};
```

Note that `Address` must be completely defined before `Employee` declares a member of type `Address`. A forward declaration of `Address` is not enough here because the compiler must know the exact size of `Address` to lay out `Employee` in memory.

### Passing structures to functions: value, `const T&`, and `T&`

Functions frequently accept structures as parameters. Choosing the right parameter passing mechanism affects both performance and whether the function can modify the caller's object:

| Parameter form | Copies struct? | Can modify caller's struct? | Typical use case |
| --- | --- | --- | --- |
| `void f(Employee e)` | Yes | No (modifies local copy) | Small structs when an isolated copy is needed |
| `void f(const Employee& e)` | No | No (read-only enforced by compiler) | Inspecting or printing structs efficiently |
| `void f(Employee& e)` | No | Yes (modifies original) | Updating fields in place |

Passing by value (`Employee e`) copies every member, including strings and nested structures. Inside `f`, writing `e.salary = 0;` changes only the local copy, leaving the caller's variable untouched.

Passing by `const` reference (`const Employee& e`) avoids copying while guaranteeing that `f` cannot modify any member of `e`. Attempting to write `e.salary = 0;` inside a function taking `const Employee&` triggers a compilation error. Notice that you still use the dot operator (`e.name`, `e.office.city`) on a reference, because a reference acts as an alias for the object itself.

Passing by non-const reference (`Employee& e`) also avoids copying and allows the function to mutate the caller's structure directly using the dot operator (`e.salary *= 1.10;`).

### Contrasting `.` with `->` on structure pointers

When you hold a pointer to a structure (`Employee* ptr = &alice;`), `ptr` stores a memory address rather than the structure itself. You cannot write `ptr.name` because a pointer has no members. Instead, you must dereference the pointer first and then apply the dot operator:

```cpp
(*ptr).name
```

The parentheses around `*ptr` are mandatory because the dot operator `.` has higher precedence than the dereference operator `*`. Without parentheses, `*ptr.name` is parsed as `*(ptr.name)`, which fails to compile.

Because `(*ptr).name` is awkward to type and read, C++ provides the arrow operator (`->`), which combines dereferencing and member access in a single operator:

```cpp
ptr->name          // equivalent to (*ptr).name
ptr->office.city   // ptr->office is an Address object, so use . for city!
```

Pay close attention to `ptr->office.city`: `ptr` is a pointer, so you use `->` to reach `office`. However, `office` is a structure value (not a pointer), so you switch back to `.` to reach `city`.

## Update a field through a direct object and its pointer

Let us trace a complete program that demonstrates nested structures, `const` reference parameters, mutable reference parameters, chained dot access, and pointer access with `->`.

1. Define `Address` first, followed by `Employee` containing an `Address office` member.
2. Write `printEmployee(const Employee& emp)` to read and print all fields using `.` and `emp.office.city` without copying the structure.
3. Write `applyRaise(Employee& emp, double percent)` to update `emp.salary` in place.
4. In `main()`, initialize `alice` using nested braces, call `printEmployee(alice)`, apply a 10% raise, and update `alice.office.city` and `alice.office.postalCode` directly.
5. Create a pointer `Employee* ptr = &alice;` and print the updated city and salary using `ptr->name`, `ptr->office.city`, and `ptr->salary`.

```cpp
#include <iostream>
#include <string>

struct Address {
    std::string city;
    int postalCode;
};

struct Employee {
    int id;
    std::string name;
    Address office;
    double salary;
};

void printEmployee(const Employee& emp) {
    std::cout << emp.id << ": " << emp.name << " ("
              << emp.office.city << " " << emp.office.postalCode
              << "), salary=" << emp.salary << "\n";
}

void applyRaise(Employee& emp, double percent) {
    emp.salary *= (1.0 + percent / 100.0);
}

int main() {
    Employee alice{1001, "Alice", {"Seattle", 98101}, 70000.0};
    printEmployee(alice);

    applyRaise(alice, 10.0);
    alice.office.city = "Portland";
    alice.office.postalCode = 97201;

    Employee* ptr = &alice;
    std::cout << "Updated via pointer: " << ptr->name
              << " in " << ptr->office.city
              << ", new salary=" << ptr->salary << "\n";
    return 0;
}
```

Compiling with `g++ -std=c++17 -Wall -Wextra` and running produces:

```text
1001: Alice (Seattle 98101), salary=70000
Updated via pointer: Alice in Portland, new salary=77000
```

Notice how `applyRaise` permanently changed `alice.salary` from `70000` to `77000` because `emp` was passed by non-const reference (`Employee&`). Meanwhile, `ptr->office.city` cleanly combines `->` (for the pointer `ptr`) with `.` (for the nested value member `office`).

## Trace the same live record through dot and arrow

The [Microsoft Learn member access reference](https://learn.microsoft.com/en-us/cpp/cpp/member-access-operators-dot-and) distinguishes dot on an object from arrow on a pointer to an object. The scratch report fixture shows both forms and the parenthesized dereference alternative.

```cpp
#include <cassert>
#include <iostream>

struct Reading {
    int available{};
};

int main()
{
    Reading source{8};
    Reading* position = &source;
    source.available = 9;
    assert(position->available == 9);
    position->available = 11;
    assert((*position).available == source.available);
    std::cout << source.available << '\n';
}
```

Both expressions select the same member of the same live record. The original object changes to eleven, so the shell output confirms there was no detached copy. With a pointer, `(*position).available` groups dereference before dot. Without the parentheses, the parser would attempt member access on the pointer expression before the unary indirection. The arrow spells the ordinary pointer case directly. If a function takes an optional pointer argument, check that it refers to a live record before selecting the member. The local fixture ensures that lifetime and presence.

## Choose access syntax based on the expression type

- **Using `.` on a pointer or `->` on a value**: Writing `ptr.name` when `ptr` is `Employee*`, or `alice->name` when `alice` is `Employee`, causes a compilation error. Use `.` for objects and references, and `->` for pointers.
- **Forgetting parentheses in `(*ptr).member`**: Writing `*ptr.member` fails to compile because `.` binds tighter than `*`. Prefer `ptr->member` to avoid precedence mistakes.
- **Modifying a struct passed by value**: Writing `void applyRaise(Employee emp, double percent)` compiles cleanly, yet changes only the local copy inside the function; the caller's struct remains unchanged.
- **Attempting to modify a `const T&` parameter**: Trying to assign to `emp.salary` inside `void printEmployee(const Employee& emp)` fails to compile because `const` protects every member of `emp` from modification.
- **Using `->` for nested value members**: Writing `ptr->office->city` when `office` is a value member (not a pointer) fails to compile; the correct expression is `ptr->office.city`.

## Recognize dot and arrow expressions for the exam

- Know that the dot operator (`.`) accesses members of a structure object or structure reference, while `->` accesses members through a pointer to a structure.
- Understand chained member access for nested structures (`a.b.c`) and mixed pointer-and-value access (`ptr->b.c`).
- Recognize the behavioral difference between passing a structure by value (`T`), by `const` reference (`const T&`), and by non-const reference (`T&`).
- Remember that `(*ptr).member` and `ptr->member` are identical in meaning, and that parentheses around `*ptr` are required.
- Expect questions where a function accidentally takes a struct by value instead of by reference and you must predict the unchanged output in `main()`.

## Check that both access forms affect the intended object

- The dot operator (`.`) reads and modifies members of a structure variable or reference.
- Structure assignment (`a = b`) copies all members from `b` into `a`, creating an independent copy.
- Nested structures are accessed by chaining `.` from outer to inner (`emp.office.city`).
- Pass structures by `const T&` for read-only efficiency and by `T&` when a function must modify the caller's object.
- Use `->` on structure pointers (`ptr->member`), which is shorthand for `(*ptr).member`.
