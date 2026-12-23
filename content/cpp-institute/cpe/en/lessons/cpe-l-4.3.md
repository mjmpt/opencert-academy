---
id: cpe-l-4.3
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids:
  - cpe-4.3
lang: en
title: Declare vectors of structures and access their fields
summary: Learn how to store structures in std::vector, add elements with push_back and emplace_back, access fields via indexing and range-based for loops, and filter or update records in place.
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: "CPE: C++ Certified Entry-Level Programmer Certification (C++ Institute)"
    checked: 2026-12-23
    expect:
      - CPE-20-01
      - Structures and Strings
  - url: https://learn.microsoft.com/en-us/cpp/standard-library/vector-class
    title: "vector class | Microsoft Learn"
    checked: 2026-12-23
    expect:
      - vector
      - data
review:
  expert:
    by: ""
    date: ""
  second:
    by: ""
    date: ""
status: draft
---

## A vector update accidentally changes a copy of the record

Suppose you are building an operations dashboard that tracks maintenance tasks. Each `Task` has an integer ID, a title, a priority level, and a boolean completion flag. Unlike a fixed-size classroom roster, the number of tasks grows and shrinks throughout the day as engineers log new issues and resolve existing ones. Using a fixed-size C-style array forces you to guess a maximum capacity in advance and track the active count manually.

Combining `struct` with `std::vector` solves both problems cleanly. A `std::vector<Task>` grows dynamically as you append records, stores all `Task` objects contiguously in memory, and lets you inspect, filter, or update individual task fields using familiar indexing and range-based `for` loops.

## Vectors of structures and loop bindings

### Declaring and initializing `std::vector<Record>`

To use `std::vector`, include the `<vector>` header. You declare a vector of structures by placing the structure type inside the angle brackets:

```cpp
#include <vector>

struct Record {
    int id;
    std::string label;
};

std::vector<Record> records; // empty vector
```

You can also initialize a `std::vector<Record>` with a braced list of elements, create a vector with a specific starting count, or leave it empty and add elements dynamically:

```cpp
std::vector<Record> preset{
    {1, "Alpha"},
    {2, "Beta"}
};
std::vector<Record> fiveDefaults(5); // 5 default-initialized Record objects
```

Notice the difference between `{}` and `()`: `std::vector<Record> v(5)` creates five default-initialized elements, whereas `std::vector<Record> v{5}` fails to compile unless `Record` can be constructed from a single `int`.

### Adding structures: `push_back` vs `emplace_back`

Both `push_back` and `emplace_back` append a new element to the end of a `std::vector`, automatically resizing the vector's internal buffer if needed:

| Method | How it works | When to use in C++17 |
| --- | --- | --- |
| `push_back(obj)` | Copies or moves an existing `Record` (or braced aggregate `{...}`) into the vector | Always works for aggregates and existing variables |
| `emplace_back(args...)` | Forwards constructor arguments to construct the element directly in place | Works when `Record` has a matching constructor (or pass an existing object) |

With `push_back`, you can pass an existing `Record` variable, a temporary `Record{...}`, or even a braced list `{...}`:

```cpp
records.push_back(Record{1, "Alpha"});
records.push_back({2, "Beta"});
```

With `emplace_back`, `std::vector` forwards the arguments directly to a constructor of `Record` inside the vector's storage, avoiding a temporary object. Note an important C++17 rule: if `Record` is a plain aggregate without a user-declared constructor, calling `records.emplace_back(1, "Alpha")` fails to compile in C++17 because `emplace_back` uses parentheses (constructor call) rather than braces (aggregate initialization). Defining a constructor on `Record` enables `records.emplace_back(1, "Alpha")` in C++17:

```cpp
struct Task {
    int id;
    std::string title;
    int priority;
    bool completed;

    Task(int i, std::string t, int p, bool c = false)
        : id(i), title(std::move(t)), priority(p), completed(c) {}
};
```

### Indexed access: `records[i].field` and `at(i).field`

Because `std::vector` stores elements in contiguous memory, you can access any element in constant time using the subscript operator `[]` or the `.at()` member function, then chain the dot operator `.` to read or modify a field:

```cpp
tasks[0].completed = true;
std::cout << tasks[0].title << "\n";
std::cout << tasks.at(1).priority << "\n";
```

The subscript expression `tasks[i]` returns a reference (`Task&`, or `const Task&` if the vector is `const`). That is why `tasks[0].completed = true;` modifies the element directly inside the vector rather than a temporary copy.

The difference between `[]` and `.at()` is bounds checking: `tasks[i]` performs no bounds check (accessing an out-of-range index causes undefined behavior), whereas `tasks.at(i)` checks `i < tasks.size()` and throws `std::out_of_range` if `i` is invalid. Always check `tasks.size()` or `!tasks.empty()` before accessing `tasks[0]` or `tasks.back()`.

### Range-based `for` loops: reading vs updating

C++11 range-based `for` loops are the cleanest way to iterate over a `std::vector<Task>`. Choosing between value, `const auto&`, and `auto&` determines both performance and mutability:

```cpp
// Read-only without copying each Task:
for (const auto& t : tasks) {
    std::cout << t.id << ": " << t.title << "\n";
}

// Modify elements in place:
for (auto& t : tasks) {
    if (t.priority == 1) {
        t.completed = true;
    }
}
```

If you omit the `&` and write `for (auto t : tasks)`, each iteration copies the entire `Task` struct (including its `std::string title`) into a local variable `t`. Modifying `t.completed = true;` inside such a loop changes only the temporary copy and leaves the vector untouched. Using `const auto&` for reading and `auto&` for modifying avoids unnecessary copies and prevents subtle bugs.

### Filtering and updating records in a vector

Common tasks on a `std::vector<Record>` include filtering elements that match a condition, counting matches, or updating fields in place. For example, to collect only high-priority pending tasks into a second vector:

```cpp
std::vector<Task> urgent;
for (const auto& t : tasks) {
    if (!t.completed && t.priority == 1) {
        urgent.push_back(t);
    }
}
```

When you need the index as well as the element (for example, to print a 1-based row number or compare adjacent elements), use a classic index loop with `std::size_t`:

```cpp
for (std::size_t i = 0; i < tasks.size(); ++i) {
    std::cout << (i + 1) << ". " << tasks[i].title << "\n";
}
```

Using `std::size_t` (the unsigned type returned by `tasks.size()`) avoids signed/unsigned comparison warnings under `-Wall -Wextra`.

## Modify selected fields through a reference

Let us trace a complete program that manages a `std::vector<Task>`, adds elements using both `push_back` and `emplace_back`, updates an element by index, and filters pending high-priority tasks with a range-based `for` loop.

1. Include `<iostream>`, `<string>`, and `<vector>`.
2. Define `Task` with a constructor that defaults `completed` to `false`.
3. Create `std::vector<Task> tasks;` in `main()`.
4. Add task `1` with `push_back(Task{...})` and tasks `2` and `3` with `emplace_back(...)`, taking advantage of the default argument `completed = false`.
5. Mark task `0` completed using `tasks[0].completed = true;`.
6. Print the total count with `tasks.size()`, then iterate with `for (const auto& t : tasks)` to display only tasks where `!t.completed && t.priority == 1`.

```cpp
#include <iostream>
#include <string>
#include <vector>

struct Task {
    int id;
    std::string title;
    int priority;
    bool completed;

    Task(int i, std::string t, int p, bool c = false)
        : id(i), title(std::move(t)), priority(p), completed(c) {}
};

int main() {
    std::vector<Task> tasks;
    tasks.push_back(Task{1, "Configure firewall", 1, false});
    tasks.emplace_back(2, "Update documentation", 3);
    tasks.emplace_back(3, "Patch database", 1);

    tasks[0].completed = true;

    std::cout << "Total tasks: " << tasks.size() << "\n";
    std::cout << "Pending high-priority tasks:\n";
    for (const auto& t : tasks) {
        if (!t.completed && t.priority == 1) {
            std::cout << "  [" << t.id << "] " << t.title << "\n";
        }
    }
    return 0;
}
```

Compiling with `g++ -std=c++17 -Wall -Wextra` and running produces:

```text
Total tasks: 3
Pending high-priority tasks:
  [3] Patch database
```

Task `1` was excluded because `tasks[0].completed` was set to `true`, and task `2` was excluded because its priority is `3` rather than `1`. Only task `3` matches both conditions.

## Confirm that a range loop updates the stored structures

The [Microsoft Learn range-based for examples](https://learn.microsoft.com/en-us/cpp/cpp/range-based-for-statement-cpp) show binding an element by reference to modify it. The [vector class reference](https://learn.microsoft.com/en-us/cpp/standard-library/vector-class#at) describes checked positional access. The adapted report checks both selection and mutation.

```cpp
#include <cassert>
#include <iostream>
#include <string>
#include <vector>

struct Asset {
    std::string name;
    bool checked{};
};

int main()
{
    std::vector<Asset> inventory{{"edge", false}, {"core", false}};
    for (auto& item : inventory) {
        if (item.name == "edge") {
            item.checked = true;
        }
    }
    assert(inventory.at(0).checked);
    assert(!inventory.at(1).checked);
    std::cout << inventory.at(0).name << '\n';
}
```

The reference binds directly to each stored asset. Changing it only for edge updates the first vector element. As a control, changing the loop to `auto item` would modify a copy, and the first assertion would fail. If the iteration only reads fields, a const reference records that contract and avoids a copy. Do not retain ticked references across operations that may move the underlying vector storage. A saved index can be rechecked against the current size if the application has stable index semantics.

```oca-walkthrough
{
  "id": "cpe-l-4-3-flow",
  "platform": "C++ structures and strings",
  "mode": "flow",
  "title": "Trace a reference binding to a stored record",
  "caption": "Illustrative trace of the native C++ example.",
  "trademark": "Microsoft is a registered trademark of Microsoft Corporation. The illustration applies behavior documented in Microsoft Learn.",
  "nodes": [
    {
      "id": "step0",
      "label": "Visit the first vector element"
    },
    {
      "id": "step1",
      "label": "Update the selected field"
    },
    {
      "id": "step2",
      "label": "Verify both elements"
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
      "label": "Visit the first vector element",
      "note": "The loop binds item as a reference to the stored edge record.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Update the selected field",
      "note": "Changing checked through the reference updates the stored element.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Verify both elements",
      "note": "The edge record is checked, and the core record is unchanged.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Reacquire elements after changing vector storage

- **Iterating by value when intending to update**: Writing `for (auto t : tasks) { t.completed = true; }` modifies only a local copy of each element; the vector's elements remain unchanged. Always use `auto&` when modifying elements.
- **Calling `emplace_back(args...)` on a C++17 aggregate without a constructor**: In C++17, `emplace_back` forwards arguments using parentheses, which requires a matching constructor. Without a constructor, use `push_back({args...})` instead.
- **Accessing `tasks[0]` on an empty vector**: Indexing an empty vector or using an index `>= tasks.size()` causes undefined behavior. Check `!tasks.empty()` or use `tasks.at(i)` when bounds safety is needed.
- **Holding references or pointers across `push_back`**: Appending elements can reallocate the vector's internal memory buffer, invalidating any existing pointers, references, or iterators to elements inside the vector.
- **Using `int` for loop indices against `size()`**: Comparing a signed `int i` with `tasks.size()` (which is unsigned `std::size_t`) triggers compiler warnings under `-Wall -Wextra`. Use `std::size_t` for index loops.

## Trace vector element access for the exam

- Know how to declare `std::vector<StructName>` and include `<vector>`.
- Understand the syntax `vec[i].member` and `vec.at(i).member` for reading and writing fields of a structure stored in a vector.
- Distinguish `for (const auto& x : vec)` (read-only, no copy), `for (auto& x : vec)` (in-place update), and `for (auto x : vec)` (modifies a copy, not the vector).
- Recognize how `push_back` and `emplace_back` append elements and how `size()` and `empty()` report the current element count.
- Be alert to off-by-one indexing bugs (`vec[vec.size()]` is out of bounds; valid indices are `0` through `vec.size()-1`).

## Verify the stored records after an update

- `std::vector<Record>` stores a dynamically sized, contiguous sequence of `Record` structures.
- Use `push_back` to append an existing or braced-initialized structure, and `emplace_back` to construct an element in place from constructor arguments.
- Access fields at a specific position using `records[i].field` (unchecked) or `records.at(i).field` (bounds-checked).
- Use `for (const auto& r : records)` to inspect elements without copying and `for (auto& r : records)` to update fields in place.
- Always verify `!records.empty()` or `i < records.size()` before indexing into a vector.
