---
id: cpe-l-3.5
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids:
  - cpe-3.5
lang: en
title: Performing Pointer Conversions with static_cast and dynamic_cast
summary: Learn how static_cast handles compile-time numeric, void*, and hierarchy conversions, and how dynamic_cast performs safe runtime-checked downcasts on polymorphic types.
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: C++ Institute CPE-20-01 Exam Syllabus
    checked: 2026-12-23
    expect:
      - CPE-20-01
      - Vectors and Pointers
  - url: https://learn.microsoft.com/en-us/cpp/cpp/static-cast-operator
    title: Microsoft Learn static_cast Operator reference
    checked: 2026-12-23
    expect:
      - static_cast
  - url: https://learn.microsoft.com/en-us/cpp/cpp/dynamic-cast-operator
    title: Microsoft Learn dynamic_cast Operator reference
    checked: 2026-12-23
    expect:
      - dynamic_cast
review:
  expert:
    by: ""
    date: ""
  second:
    by: ""
    date: ""
status: draft
---

## A report sees different derived objects at run time

Imagine you are building a hardware abstraction layer where all connected components inherit from a common `Device` base class, with specialized subclasses such as `Sensor` and `Actuator`. Most of your registry stores `Device*` pointers, yet occasionally a diagnostic routine needs to check whether a `Device*` actually points to a `Sensor` so it can call `read_celsius()`. Meanwhile, a low-level callback API passes user state through an untyped `void*` pointer, and a telemetry formatter must convert an integer sum to `double` before dividing.

C-style casts like `(Sensor*)dev` hide dangerous mistakes because they silently perform unrelated pointer reinterpretation if the hierarchy changes. Modern C++ provides named cast operators, and the CPE-20-01 exam specifically tests when to use `static_cast` versus `dynamic_cast`, what each checks at compile time or runtime, and what happens when a `dynamic_cast` fails.

## Static and checked runtime pointer conversions

### `static_cast`: compile-time checked conversions

`static_cast<TargetType>(expr)` performs conversions that are well-defined at compile time without incurring runtime type-checking overhead. Common uses include:

- **Numeric conversions:** Converting `int` to `double` (`static_cast<double>(total) / count`) to avoid integer truncation, or explicitly narrowing `double` to `int` to silence compiler warnings.
- **`void*` round-trip conversions:** Converting any non-const object pointer `T*` to `void*` (for C-style callback state) and converting that `void*` back to the exact original `T*` (`static_cast<int*>(raw)`). Converting `void*` back to a *different* unrelated type and dereferencing it is undefined behavior.
- **Class hierarchy upcasts and downcasts:** Converting `Derived*` to `Base*` (upcast) is always safe. Converting `Base*` to `Derived*` (downcast) with `static_cast` compiles as long as `Derived` inherits from `Base`, **but `static_cast` performs no runtime check**. If the `Base*` does not actually point to a `Derived` object, using the resulting pointer causes undefined behavior.

Notice what `static_cast` refuses to do: it cannot cast between unrelated pointer types such as `int*` and `double*`, and it cannot strip away `const` (which requires `const_cast`).

### `dynamic_cast`: runtime-checked polymorphic downcasts

`dynamic_cast<TargetType>(expr)` safely converts pointers or references within an inheritance hierarchy **at runtime**, using Run-Time Type Information (RTTI).

To use `dynamic_cast` for a downcast (`Base*` to `Derived*`) or a cross-cast, the source class **must be polymorphic**, meaning it must declare or inherit at least one `virtual` function (most commonly a `virtual` destructor, `virtual ~Device() = default;`). If `Base` has no `virtual` functions, `dynamic_cast<Derived*>(base_ptr)` fails to compile.

When `dynamic_cast<Derived*>(base_ptr)` runs:

- If `base_ptr` is `nullptr`, `dynamic_cast` returns `nullptr`.
- If `base_ptr` actually points to a `Derived` object (or a class derived from `Derived`), `dynamic_cast` returns a valid `Derived*`.
- If `base_ptr` points to a different sibling class (such as `Actuator`) or a plain `Base` object, `dynamic_cast` **returns `nullptr`** without crashing.

Because `dynamic_cast` returns `nullptr` on an invalid pointer cast, you can test the result directly in an `if` statement: `if (Sensor* sp = dynamic_cast<Sensor*>(dev)) { ... }`. (By contrast, `dynamic_cast` on a *reference* throws `std::bad_cast` on failure because there is no null reference.)

### Comparison of `static_cast` and `dynamic_cast`

| Feature | `static_cast` | `dynamic_cast` |
| :--- | :--- | :--- |
| When checked | Compile time only | Runtime (plus compile-time checks) |
| Runtime overhead | Zero | Small RTTI lookup cost |
| Requires `virtual` function? | No | Yes (for downcasts and cross-casts) |
| Numeric conversions (`int` to `double`) | Yes | No (compile error) |
| `void*` to `T*` conversion | Yes | No (compile error) |
| Invalid `Base*` to `Derived*` result | Compiles, but undefined behavior if used | Returns `nullptr` safely |

## Try a checked downcast on two known object types

Let us trace a program that uses `static_cast` for floating-point division and a `void*` round-trip, then uses `dynamic_cast` on a polymorphic `Device` hierarchy to distinguish a `Sensor` from an `Actuator`.

1. Define `Device` with a `virtual ~Device() = default;` and a `virtual const char* kind() const`, plus subclasses `Sensor` and `Actuator`.
2. Compute `static_cast<double>(total) / count` so `7 / 2` yields `3.5` instead of `3`.
3. Cast `&code` (`int*`) to `void*` and back to `int*` using `static_cast`, then dereference it.
4. Store `&s` (`Sensor`) and `&a` (`Actuator`) in `Device*` pointers `d1` and `d2`.
5. Use `dynamic_cast<Sensor*>(d1)` and `dynamic_cast<Sensor*>(d2)` inside `if` conditions to verify that `d1` succeeds and `d2` returns `nullptr`.

```cpp
#include <iostream>

class Device {
public:
    virtual ~Device() = default;
    virtual const char* kind() const { return "Device"; }
};

class Sensor : public Device {
public:
    const char* kind() const override { return "Sensor"; }
    int read_celsius() const { return 24; }
};

class Actuator : public Device {
public:
    const char* kind() const override { return "Actuator"; }
};

int main() {
    int total = 7;
    int count = 2;
    double average = static_cast<double>(total) / count;
    std::cout << "Average: " << average << '\n';

    int code = 105;
    void* raw = static_cast<void*>(&code);
    int* restored = static_cast<int*>(raw);
    std::cout << "Restored int: " << *restored << '\n';

    Sensor s;
    Actuator a;
    Device* d1 = &s;
    Device* d2 = &a;

    if (Sensor* sp = dynamic_cast<Sensor*>(d1)) {
        std::cout << "d1 is Sensor, temp = " << sp->read_celsius() << '\n';
    }
    if (Sensor* sp2 = dynamic_cast<Sensor*>(d2)) {
        std::cout << "d2 is Sensor, temp = " << sp2->read_celsius() << '\n';
    } else {
        std::cout << "d2 is not a Sensor (dynamic_cast returned nullptr)\n";
    }
    return 0;
}
```

Compiling with `g++ -std=c++17 -Wall -Wextra` and running produces:

```text
Average: 3.5
Restored int: 105
d1 is Sensor, temp = 24
d2 is not a Sensor (dynamic_cast returned nullptr)
```

Notice how `d2` points to an `Actuator`, which is also a `Device` but not a `Sensor`. Instead of corrupting memory, `dynamic_cast<Sensor*>(d2)` inspected the runtime type information through `Device`'s virtual table and returned `nullptr`, allowing the `else` branch to handle the mismatch cleanly.

## Verify both outcomes of a checked downcast

The [Microsoft Learn dynamic_cast example](https://learn.microsoft.com/en-us/cpp/cpp/dynamic-cast-operator) distinguishes valid downcasts from casts that yield a null pointer. The [static_cast reference](https://learn.microsoft.com/en-us/cpp/cpp/static-cast-operator) covers the related explicit conversions. The fixture creates both kinds of live object directly.

```cpp
#include <cassert>
#include <iostream>

struct Report {
    virtual ~Report() = default;
};

struct Detailed : Report {
    int lines{4};
};

struct Summary : Report {};

int main()
{
    Detailed detailed;
    Summary summary;
    Report* report = static_cast<Report*>(&detailed);
    Report* other = &summary;
    const auto* detail = dynamic_cast<const Detailed*>(report);
    assert(detail != nullptr && detail->lines == 4);
    assert(dynamic_cast<const Detailed*>(other) == nullptr);
    std::cout << detail->lines << '\n';
}
```

The conversion from Detailed to its accessible Report base is safe here and can also be implicit. Report has a virtual destructor, so it is polymorphic. A dynamic cast back to Detailed succeeds for the first object and produces null for the unrelated Summary instance. The assertion checks the result before accessing the derived field. The failure fixture matters because a test using only Detailed cannot prove that the caller handles alternative subclasses. When a base class already exposes the needed operation through a virtual member, use that member so clients need fewer assumptions about the actual derived type.

```oca-walkthrough
{
  "id": "cpe-l-3-5-flow",
  "platform": "C++ collections and object lifetimes",
  "mode": "flow",
  "title": "Check a polymorphic pointer before accessing a derived field",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Establish the base pointer"
    },
    {
      "id": "step1",
      "label": "Check the Detailed fixture"
    },
    {
      "id": "step2",
      "label": "Check the Summary fixture"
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
      "label": "Establish the base pointer",
      "note": "Both concrete fixtures can be viewed through their Report base.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Check the Detailed fixture",
      "note": "The runtime cast succeeds and the validated pointer exposes four lines.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Check the Summary fixture",
      "note": "The pointer conversion to Detailed returns null. Do not access a derived field on this result.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Keep cast assumptions aligned with the object relationship

- **Using `dynamic_cast` on a non-polymorphic base class:** If `Base` has no `virtual` functions, `dynamic_cast<Derived*>(base_ptr)` fails to compile. Always give polymorphic base classes a `virtual` destructor.
- **Using `static_cast` for an unverified downcast:** `static_cast<Sensor*>(d2)` compiles without warning even when `d2` actually points to an `Actuator`, resulting in undefined behavior when `sp->read_celsius()` is called.
- **Forgetting to check the pointer returned by `dynamic_cast`:** Immediately writing `dynamic_cast<Sensor*>(d2)->read_celsius()` dereferences `nullptr` whenever the cast fails.
- **Trying to cast unrelated pointers with `static_cast`:** `static_cast<double*>(int_ptr)` is a compile error; `static_cast` only converts between related types or to and from `void*`.
- **Trying to remove `const` with `static_cast` or `dynamic_cast`:** Neither operator can strip `const` qualifiers from a pointer; that requires `const_cast`.

## Predict cast success and failure for the exam

- Know that `static_cast` performs compile-time conversions (numeric types, `void*` round-trips, and unchecked hierarchy casts) with zero runtime overhead.
- Remember that `dynamic_cast` requires a polymorphic source type (at least one `virtual` function) when downcasting.
- Expect questions asking what `dynamic_cast<Derived*>(base_ptr)` returns when `base_ptr` points to a different derived class: it returns `nullptr`.
- Be able to spot compile errors where `static_cast` is applied to unrelated pointer types like `int*` to `char*`.

## Use the checked result before accessing derived behavior

- `static_cast<T>(expr)` handles numeric conversions, `void*` round-trips, and compile-time hierarchy casts without runtime type checking.
- `dynamic_cast<T*>(base_ptr)` checks the dynamic type at runtime and requires at least one `virtual` function in the base class.
- When a `dynamic_cast` on a pointer fails, it returns `nullptr`, which should always be checked before dereferencing.
- Never downcast with `static_cast` unless you are already certain of the object's true dynamic type.
- Neither `static_cast` nor `dynamic_cast` can cast away `const` or convert between unrelated concrete pointer types.
