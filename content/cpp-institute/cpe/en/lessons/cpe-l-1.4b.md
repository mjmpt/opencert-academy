---
id: cpe-l-1.4b
exam: cpe
exam_version: "CPE-20-01 (active), syllabus last updated 2025-07-22"
objective_ids: [cpe-1.4]
lang: en
title: "Bitwise operators and bit-masking techniques"
summary: "How C++ bitwise AND, OR, XOR, NOT, shift operators, and bitwise compound assignments manipulate individual bits, plus signed vs. unsigned shift pitfalls."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpe
    title: "CPE: C++ Certified Entry-Level Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPE-20-01", "Syntax, Literals, and Operators"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/bitwise-and-operator-amp
    title: "Bitwise AND operator: & (Microsoft Learn C++)"
    checked: 2026-12-23
    expect: ["Bitwise AND"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A device reports two flags in one field

A systems programmer is implementing file access permissions (`READ`, `WRITE`, `EXEC`) inside a compact `unsigned int` status register. Instead of allocating three separate `bool` variables, she packs all three flags into the lowest three bits of a single integer: bit `0` for `READ`, bit `1` for `WRITE`, and bit `2` for `EXEC`. She needs to test whether `WRITE` is enabled, turn on `EXEC` without disturbing `READ`, clear `WRITE`, and toggle `READ`. Bitwise operators and bit masks make these operations exact, fast, and self-contained.

## Unsigned masks and bitwise operators

### The six bitwise operators

Bitwise operators act on the **individual binary bits** of integer operands (`int`, `unsigned int`, `char`, `long`, etc.). They cannot be used on `float` or `double`.

- **`&` (Bitwise AND)**: outputs `1` at a bit position only if **both** corresponding bits are `1`.
- **`|` (Bitwise OR)**: outputs `1` at a bit position if **at least one** corresponding bit is `1`.
- **`^` (Bitwise XOR, exclusive OR)**: outputs `1` at a bit position if the two corresponding bits are **different** (`1` and `0`, or `0` and `1`).
- **`~` (Bitwise NOT / one's complement)**: unary operator that flips every bit (`0` becomes `1`, `1` becomes `0`).
- **`<<` (Left shift)**: shifts all bits left by `n` positions, filling the vacated rightmost bits with `0`. Shifting an unsigned value left by `n` multiplies it by $2^n$ (provided bits do not overflow).
- **`>>` (Right shift)**: shifts all bits right by `n` positions. For unsigned integers, vacated leftmost bits are filled with `0` (logical right shift), effectively dividing by $2^n$ (truncated).

### Bitwise compound assignment operators

Just like arithmetic operators, the binary bitwise operators have compound assignment forms:

- `&=` (bitwise AND assignment): `x &= mask;` means `x = x & mask;`
- `|=` (bitwise OR assignment): `x |= mask;` means `x = x | mask;`
- `^=` (bitwise XOR assignment): `x ^= mask;` means `x = x ^ mask;`
- `<<=` (left shift assignment): `x <<= 2;` means `x = x << 2;`
- `>>=` (right shift assignment): `x >>= 1;` means `x = x >> 1;`

### Bit-masking idioms: test, set, clear, and toggle

A **bit mask** is an integer value with specific bits set to `1` (often constructed with `1u << k` for bit `k`). Using a mask `M`:

1. **Test a bit**: `(flags & M) != 0` checks whether any bit in `M` is `1` in `flags`.
2. **Set a bit (turn on)**: `flags |= M;` forces the bits in `M` to `1` while leaving all other bits unchanged.
3. **Clear a bit (turn off)**: `flags &= ~M;` uses `~M` (which has `0` at the target bit and `1` everywhere else) to force the target bit to `0` without disturbing other bits.
4. **Toggle a bit (flip)**: `flags ^= M;` flips `0` to `1` and `1` to `0` for the bits in `M`.

### Signed vs. unsigned shift pitfalls

Bitwise operations on **signed** integers carry subtle traps in C++:

- **Negative shift counts or counts >= width**: shifting by a negative amount (`x << -1`) or by an amount greater than or equal to the bit width of the promoted left operand (`x << 32` on a 32-bit `int`) is **undefined behavior**.
- **Left-shifting signed negative values or overflowing the sign bit**: in C++17, left-shifting a negative signed integer is undefined behavior. For nonnegative signed operands, the C++17 rule also requires the mathematical result to fit the unsigned counterpart before conversion to the signed result type. Use unsigned operands for new bit-mask code.
- **Right-shifting negative signed integers**: `(-8) >> 1` is **implementation-defined** in C++17 (most compilers perform an arithmetic shift that fills with the sign bit `1`, yielding `-4`, but the standard does not guarantee it).

For bit flags and shifts, **always prefer `unsigned` types** (`unsigned int`, `unsigned long`, or `uint32_t`).

| Operation | Formula | Effect on Target Bit(s) | Example (`flags = 0b0011`, `M = 0b0010`) |
| :--- | :--- | :--- | :--- |
| Test | `(flags & M) != 0` | Reads bit(s) without modifying `flags` | `(0b0011 & 0b0010)` is `0b0010` (true) |
| Set | `flags \|= M;` | Forces target bit(s) to `1` | `0b0011 \| 0b0100` becomes `0b0111` |
| Clear | `flags &= ~M;` | Forces target bit(s) to `0` | `0b0111 & ~0b0010` becomes `0b0101` |
| Toggle | `flags ^= M;` | Flips target bit(s) (`0` to `1`, `1` to `0`) | `0b0101 ^ 0b0001` becomes `0b0100` |
| Left shift | `1u << k` | Creates a mask for bit `k` | `1u << 2` is `0b0100` (`4`) |
| Right shift | `x >> k` | Shifts bits right by `k` positions | `0b1000u >> 2` is `0b0010` (`2`) |

## Set, clear, test, and toggle selected bits

The program below creates three permission masks using `1u << k`, sets `READ` and `WRITE`, checks `WRITE`, sets `EXEC`, clears `WRITE`, and toggles `READ`.

```cpp
#include <iostream>

int main() {
    const unsigned int READ  = 1u << 0; // 0001 (1)
    const unsigned int WRITE = 1u << 1; // 0010 (2)
    const unsigned int EXEC  = 1u << 2; // 0100 (4)

    unsigned int perms = READ | WRITE;  // 0011 (3): set READ and WRITE
    std::cout << "Initial perms: " << perms << '\n';

    bool hasWrite = (perms & WRITE) != 0;
    std::cout << "Has WRITE? " << hasWrite << '\n';

    perms |= EXEC;                      // 0111 (7): set EXEC
    perms &= ~WRITE;                    // 0101 (5): clear WRITE
    perms ^= READ;                      // 0100 (4): toggle READ

    std::cout << "Final perms: " << perms << '\n';
    return 0;
}
```

Step-by-step walkthrough:

1. `READ` is `1` (`0001`), `WRITE` is `2` (`0010`), and `EXEC` is `4` (`0100`), all using `1u` so shifts operate on `unsigned int`.
2. `READ | WRITE` combines `0001` and `0010` to produce `0011` (`3`).
3. `(perms & WRITE) != 0` evaluates `0011 & 0010` (`0010`, non-zero), so `hasWrite` is `true` (`1`).
4. `perms |= EXEC` turns on bit `2`, changing `0011` (`3`) to `0111` (`7`).
5. `perms &= ~WRITE` masks out bit `1`, changing `0111` (`7`) to `0101` (`5`).
6. `perms ^= READ` flips bit `0` from `1` to `0`, changing `0101` (`5`) to `0100` (`4`).

Compiled with `g++ -std=c++17 -Wall -Wextra` and executed, the output is:

```text
Initial perms: 3
Has WRITE? 1
Final perms: 4
```

## Verify one bit change without changing its neighbors

The [Microsoft Learn Bitwise AND example](https://learn.microsoft.com/en-us/cpp/cpp/bitwise-and-operator-amp) shows the result at corresponding positions. The [inclusive OR reference](https://learn.microsoft.com/en-us/cpp/cpp/bitwise-inclusive-or-operator-pipe) describes turning on positions present in either operand. Apply those operations to a sample maintenance flag word.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    constexpr unsigned ready = 1u << 0;
    constexpr unsigned checked = 1u << 1;
    constexpr unsigned pending = 1u << 2;
    unsigned flags = ready | pending;
    flags |= checked;
    assert(flags == 7u);
    flags &= ~pending;
    assert((flags & pending) == 0u);
    assert((flags & ready) == ready);
    assert((flags & checked) == checked);
    std::cout << flags << '\n';
}
```

The initial word sets ready and pending. The OR assignment adds the checked bit without clearing either old bit. Complementing the pending mask produces an AND mask that clears only that position. The result prints 3. Test the presence of individual flags after the edit, not just whether the whole word is nonzero. A mistaken XOR or full assignment can clear a bit already present while leaving another bit set. Using literals of type unsigned int keeps mask operations in the intended unsigned type for these positions.

## Use unsigned flags and valid shift counts

- **Confusing `&` with `&&`, or `|` with `||`**: `4 & 2` is `0` (binary `0100 & 0010 = 0000`), which is `false`, whereas `4 && 2` is `true` (`1`) because both operands are non-zero.
- **Confusing `~` (bitwise NOT) with `!` (logical NOT)**: For `unsigned int x = 1;`, `!x` is `0` (`false`), whereas `~x` flips all 32 bits, producing `4294967294` (`0xFFFFFFFE`).
- **Forgetting parentheses around `&` when comparing**: Because `!=` and `==` have **higher precedence** than `&`, writing `perms & WRITE != 0` parses as `perms & (WRITE != 0)`, which is wrong. Always write `(perms & WRITE) != 0`.
- **Shifting signed values or shifting by >= bit width**: Shifting a negative `int` or shifting by `32` on a 32-bit `int` triggers undefined or implementation-defined behavior. Use `unsigned` types and keep shift counts strictly less than the type's bit width.

## Trace mask results for the exam

- Be able to compute `&`, `|`, `^`, `~`, `<<`, and `>>` on small 4-bit or 8-bit binary numbers by hand.
- Know the four bit-masking idioms: test (`&`), set (`|=`), clear (`&= ~`), and toggle (`^=`).
- Watch for questions that intentionally mix `&` with `&&` or `~` with `!`.
- Remember that `<<` and `>>` on `unsigned` integers are well-defined (within bit width), whereas shifting negative signed integers has implementation-defined or undefined behavior.

## Verify that unrelated flags are preserved

- Bitwise operators (`&`, `|`, `^`, `~`, `<<`, `>>`) and compound assignments (`&=`, `|=`, `^=`, `<<=`, `>>=`) operate on individual bits of integer types.
- Use `|=` to set bits, `&= ~mask` to clear bits, `^=` to toggle bits, and `(val & mask) != 0` to test bits.
- Always parenthesize `(val & mask) != 0` because `!=` and `==` bind tighter than `&`.
- Never confuse bitwise `&`, `|`, `~` with logical `&&`, `||`, `!`.
- Use `unsigned` integer types for bit flags and shifts to avoid signed shift pitfalls.
