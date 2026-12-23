---
id: cpa-l-1.2b
exam: cpa
exam_version: "CPA-21-02 (active), syllabus last updated 2025-07-22"
objective_ids: [cpa-1.2]
lang: en
title: "Bitwise operators, compound assignment and increment/decrement"
summary: "Bitwise operators act on the binary representation of integer operands. Shifts move bits within the operand width and can create overflow in signed types. Compound assignment stores the combined result back into the left operand. Prefix increment changes the value before yielding it and postfix increment yields the old value first. Increment inside a larger expression needs a separate statement for safe tracing."
origin: ai-draft
sources:
  - url: https://cppinstitute.org/cpa
    title: "CPA: C++ Certified Associate Programmer (C++ Institute)"
    checked: 2026-12-23
    expect: ["CPA-21-02", "C++ Certified Associate Programmer"]
  - url: https://learn.microsoft.com/en-us/cpp/cpp/cpp-built-in-operators-precedence-and-associativity
    title: "C++ built-in operators, precedence, and associativity (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["precedence", "associativity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## A packed report flag update changes the wrong bit

A device driver packs three status flags into one integer and clears one flag without disturbing the others. A second bug appears in a retry loop where a postfix increment inside a print statement makes the log line show the previous attempt number while the loop variable has already moved on. The maintainer needs to separate bit manipulation from value returning increments, then rewrite both spots so the printed trace and the stored state agree.
## Bit masks, compound assignment, and increment operators
### Bitwise AND, OR, XOR and complement

Bitwise operators read integers as sequences of bits. AND keeps a bit only when both operands have it set, OR keeps a bit when either operand has it set, XOR keeps a bit when exactly one operand has it set, and unary complement flips every bit in the operand width. Flags are therefore tested with AND against a mask, set with OR against a mask, cleared with AND against the complement of a mask, and toggled with XOR against a mask. The mask value must be built in the same integer width as the flags, and a literal such as 4 sets bit position two when bits are counted from zero at the right. Exam items count bits from the right starting at zero, so a mask of 8 tests the fourth bit from the right. Signed negative values use a two complement representation on modern implementations, so complement and shift results for negative operands must be traced with the actual width in mind.

Bitwise result type follows the operand types after integral promotion. A single ampersand between two bool values is still a bitwise operation on promoted integers, not a logical test, and it examines both operands. That distinction is the core trap in conditions that mix flags and bools. Keep flag arithmetic in integer variables and keep truth tests in bool variables joined by logical operators. When a result must become a truth test, write the comparison explicitly, for example `(flags&mask)!=0`, so no reader has to guess whether a nonzero integer was meant as true.

### Shifts and compound assignment

The left shift operator moves bits toward more significant positions and fills new low bits with zero. Shifting a value left by n multiplies it by two to the power n when the result stays inside the representable range. Shifting a signed value into overflow is undefined, and shifting by a negative amount or by a width at or beyond the operand width is also undefined. The right shift fills vacated high bits with the sign bit for signed negative values and with zero for unsigned values. Shifts therefore have a legitimate use for building masks and for fast scaling by powers of two, and a hard limit set by operand width and signedness. An exam trace that shifts 1 left by 3 expects 8, while a trace that shifts a wide value beyond its width has no defined answer to predict.

Compound assignment operators combine an operation with a store: `+=`, `-=`, `*=`, `/=`, `%=`, `<<=`, `>>=`, `&=`, `|=`, and `^=`. The statement `total+=extra` is equivalent in effect to `total=total+extra` for built in types, with the left operand evaluated once in intent. The right operand is the whole expression after the operator, subject to precedence, so `x*=2+3` multiplies by five rather than adding three after multiplying by two. These forms are common in loops and flag updates, and they hide an assignment whose precedence is low and right associative. Reading them as a single combined step is correct for value tracing, provided the operation itself is traced with the right operand grouping.

### Prefix and postfix increment and decrement

The increment operator adds one and the decrement operator subtracts one, in prefix form `++x` and `--x` and in postfix form `x++` and `x--`. The stored value ends the same way in both forms when the increment stands alone as a statement. The yielded value differs: prefix yields the new value, postfix yields the old value and then changes the stored value. That single difference explains most log line bugs. Printing `count++` shows the old count while leaving count one higher for the next statement. Printing `++count` shows the incremented count at once. The operators work on variables and on dereferenced pointers and array elements, which is why pointer loops use them so often.

An increment inside a larger expression is a side effect that must be traced with care. The language leaves the exact sequencing of independent subexpressions unspecified in several such cases, so `x++ + x` has no portable promised value and must not appear in real code or be predicted in an exam answer. Professional code isolates the increment in its own statement and then uses the variable in the next statement. The practice program follows that rule: each increment is a separate statement, and the yielded values are stored in named variables before printing. That style turns a guessing exercise into a deterministic trace.

## Trace a selective flag update and a cursor advance

The program packs flags with bitwise operators, updates a total with compound assignment, and then shows prefix and postfix increments as separate statements with named result variables.

```cpp
#include <iostream>
int main() {
    int flags = 0;
    flags |= 4;
    flags |= 1;
    bool hasFour = (flags & 4) != 0;
    flags &= ~4;
    int shifted = 1 << 3;
    int total = 10;
    total += 5;
    total *= 2;
    int shownPost = 0;
    int count = 3;
    shownPost = count++;
    int shownPre = ++count;
    std::cout << flags << " " << hasFour << " " << shifted << "\n";
    std::cout << total << " " << shownPost << " " << shownPre << " " << count << "\n";
    return 0;
}
```

The flag steps build a small state machine in bits. Starting from zero, `flags|=4` sets the bit with value 4, then `flags|=1` sets the low bit, so the intermediate value is 5. The test `(flags&4)!=0` is true because the 4 bit is present. Clearing with `flags&=~4` flips the mask so that only the low bit survives, leaving flags equal to 1. The shift `1<<3` moves the single bit three places to the value 8. Each step is a whole integer operation, and the printed flags value of 1 confirms that clearing one flag left the other flag untouched.

The total begins at 10, compound addition makes 15, and compound multiplication doubles it to 30. The increment trace then isolates yielded value from stored value. Starting count at 3, the postfix form yields 3 into `shownPost` and leaves count at 4. The prefix form then increments count to 5 first and yields 5 into `shownPre`. The final printed line therefore shows total 30, old value 3, new value 5, and stored count 5. If the postfix form had been used inside the print statement itself, the printed value would still be the old one, but the surrounding sequencing would be harder to defend in review.

The program prints:

```text
1 1 8
30 3 5 5
```

### Comparison table

| Goal | Operator pattern | Effect on other bits |
| --- | --- | --- |
| Test one flag | `(flags&mask)!=0` | No change to stored flags |
| Set one flag | `flags|=mask` | Other bits are preserved |
| Clear one flag | `flags&=~mask` | Other bits are preserved |
| Toggle one flag | `flags^=mask` | Other bits are preserved |
| Show old then change | `count++` as a statement | Yielded value is the old count |
| Change then show | `++count` as a statement | Yielded value is the new count |

Keep the two families apart in your notes: bitwise rows describe stored bit patterns, while increment rows describe the value an expression yields. Most wrong answers in this area come from applying a rule from the wrong family.

## Combine a flag mask and a separately observed cursor result

The [Microsoft Learn bitwise inclusive OR reference](https://learn.microsoft.com/en-us/cpp/cpp/bitwise-inclusive-or-operator-pipe) describes setting the positions present in either operand. Its [prefix increment and decrement reference](https://learn.microsoft.com/en-us/cpp/cpp/prefix-increment-and-decrement-operators-increment-and-decrement) contrasts old and updated values. The test exercises those effects on two unrelated pieces of state.

```cpp
#include <cassert>
#include <iostream>

int main()
{
    constexpr unsigned ready = 1u << 0;
    constexpr unsigned checked = 1u << 1;
    unsigned flags = ready;
    flags |= checked;
    assert(flags == 3u);
    flags &= ~ready;
    assert(flags == checked);
    unsigned cursor{2};
    const unsigned prior = cursor++;
    const unsigned current = ++cursor;
    assert(prior == 2u && current == 4u && cursor == 4u);
    std::cout << flags << ' ' << cursor << '\n';
}
```

The bit operations affect the flag word. Postincrement then captures the old cursor before advancing it from two to three. Preincrement advances it to four before yielding a value. Separate the state effects so a reviewer can check which quantity is being changed. For the mask example, compare the full expected flag word along with individual checks when the requirement is to avoid changing other positions.

## Keep unsigned masks and tested shift widths explicit

- Testing a flag with logical AND instead of bitwise AND against a mask.
- Clearing a flag with `flags&=mask` and removing every other flag as well.
- Shifting by a count that reaches or exceeds the operand width.
- Expecting postfix increment to yield the new value in the same expression.
- Placing two modifications of one variable inside a single larger expression.
- Forgetting that compound assignment applies the whole right expression before storing.

## Read bit operations and increment results for the exam

- Predict flag state after set, clear and toggle operations on a small mask.
- Trace a shift result inside the representable range of the operand type.
- State the yielded value of prefix and postfix increment and decrement.
- Expand a compound assignment into its operation plus store for tracing.
- Recognise expressions whose sequencing is not portable and reject them.

## Verify both affected and unaffected positions

- Bitwise operators act on the binary representation of integer operands.
- Shifts move bits within the operand width and can create overflow in signed types.
- Compound assignment stores the combined result back into the left operand.
- Prefix increment changes the value before yielding it and postfix increment yields the old value first.
- Increment inside a larger expression needs a separate statement for safe tracing.
