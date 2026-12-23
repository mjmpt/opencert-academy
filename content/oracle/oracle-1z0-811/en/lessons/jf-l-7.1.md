---
id: jf-l-7.1
exam: oracle-1z0-811
exam_version: "not stated on the page (dev.java notes it uses Java 8)"
objective_ids: [j8f-7.1, j8f-7.2]
lang: en
title: "Generating random values with Random and Math"
summary: "How to generate pseudorandom numbers with java.util.Random and Math.random(), reproduce sequences with seeds, and compute numeric results with Math methods."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/javase/8/docs/api/java/util/Random.html
    title: "Random (Java Platform SE 8) (Oracle)"
    checked: 2026-12-23
    expect: ["generate a stream of", "identical sequences of numbers", "if bound is not positive"]
  - url: https://docs.oracle.com/javase/8/docs/api/java/lang/Math.html
    title: "Math (Java Platform SE 8) (Oracle)"
    checked: 2026-12-23
    expect: ["correctly rounded positive square root", "closest long to the argument"]
  - url: https://docs.oracle.com/javase/tutorial/java/data/beyondmath.html
    title: "Beyond Basic Arithmetic (Oracle)"
    checked: 2026-12-23
    expect: ["methods in the Math class", "returns a pseudo-randomly selected number"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A sampling fixture needs repeatable values and a bounded range

A QA engineer is testing a warehouse simulator that picks random storage bins and computes diagonal rack distances. The tests keep failing intermittently because each run uses `Math.random()`, making bug reproduction impossible. Meanwhile, a ceiling-height calculation calls `Math.floor(-4.2)` expecting `-4.0` and gets `-5.0`, and a roll generator calls `nextInt(6)` expecting values from `1` to `6` but occasionally sees `0`. To stabilize the test suite, the team switches the simulator to a seeded `java.util.Random` instance and reviews the exact contracts of `Math.abs`, `pow`, `sqrt`, `max`, `min`, `round`, `ceil`, and `floor`.

## Random seeds, exclusive bounds, and Math rounding

### Generating numbers with java.util.Random and seeds

The `java.util.Random` class creates an object that can generate a stream of pseudorandom numbers. Because it lives in `java.util`, you must import `java.util.Random` (unlike `Math`, which is in `java.lang`).

`Random` offers two constructors:

- `new Random()` sets the 48-bit seed to a value very likely to differ from other invocations.
- `new Random(long seed)` initializes the internal state with a specific `long` seed.

If two `Random` instances are created with the same seed and receive the same sequence of method calls, they produce identical sequences of numbers. That makes `new Random(seed)` essential for repeatable tests and simulations. You can also reset an existing generator's state with `setSeed(long seed)`.

The two most tested methods on `Random` are:

- `nextInt(int bound)` returns a pseudorandom `int` from `0` (inclusive) up to `bound` (exclusive), meaning `0` through `bound-1`. Passing `bound <= 0` throws `IllegalArgumentException`. To simulate a 6-sided die (`1` through `6`), shift the result: `rng.nextInt(6) + 1`.
- `nextDouble()` returns a `double` from `0.0` (inclusive) to `1.0` (exclusive).

### Using Math.random() for single random values

The `java.lang.Math` class provides a static `Math.random()` method when you only need a quick random value without creating a `Random` object. On its first call, `Math.random()` creates a single internal `new java.util.Random()` instance and reuses it on future calls.

`Math.random()` returns a `double` greater than or equal to `0.0` and strictly less than `1.0`: `0.0 <= Math.random() < 1.0`. To scale that range into integers from `0` to `n-1`, multiply and cast to `int`:

```java
int zeroToNine = (int)(Math.random() * 10);
int oneToSix = (int)(Math.random() * 6) + 1;
```

Always wrap `Math.random() * 10` in parentheses before casting to `int`. Because casting `(int)` has higher precedence than `*`, writing `(int) Math.random() * 10` casts the `0.0..0.999` value to `0` first and always produces `0`.

### Core Math methods for arithmetic and rounding

Because the methods in the `Math` class are all `static` and `Math` is in `java.lang`, you call them directly as `Math.methodName(...)` with no `import` and no `new Math()`. (The `Math` class constructor is private, so you cannot instantiate it.)

| Method signature | Return type | Behavior and key rule |
|---|---|---|
| `Math.abs(x)` | Same as `x` (`int`, `long`, `float`, `double`) | Returns absolute (non-negative) value |
| `Math.pow(double a, double b)` | `double` | Returns `a` raised to the power `b` |
| `Math.sqrt(double a)` | `double` | Returns correctly rounded positive square root; returns `NaN` if `a < 0` |
| `Math.max(a, b)` / `Math.min(a, b)` | Same as arguments | Returns larger or smaller of two values |
| `Math.ceil(double a)` | `double` | Smallest integer value `>= a`, returned as `double` |
| `Math.floor(double a)` | `double` | Largest integer value `<= a`, returned as `double` |
| `Math.round(double a)` | `long` (`int` for `float`) | Closest integer, with `.5` ties rounding toward positive infinity |

Pay special attention to how `ceil`, `floor`, and `round` behave on negative numbers and return types:

- `Math.ceil(-4.2)` is `-4.0` because `-4.0` is greater than `-4.2` (`-4.0 >= -4.2`).
- `Math.floor(-4.2)` is `-5.0` because `-5.0` is smaller than `-4.2` (`-5.0 <= -4.2`).
- `Math.round(double)` returns a `long`, not a `double` or an `int`, while `Math.round(float)` returns an `int`. Because ties round toward positive infinity, `Math.round(2.5)` is `3` and `Math.round(-2.5)` is `-2` (`-2 > -2.5`).

`Math` also defines two `public static final double` constants: `Math.PI` and `Math.E`.

## Verify deterministic test generators and rounding directions

The QA engineer updates the simulator test harness in `Main.java`. Two `Random` instances with the same `42L` seed verify deterministic rolls, a range check validates `Math.random()`, and the `Math` helpers compute magnitudes, powers, roots, bounds, and rounding.

```java
import java.util.Random;

public class Main {
    public static void main(String[] args) {
        Random rngA = new Random(42L);
        Random rngB = new Random(42L);

        int roll1 = rngA.nextInt(6) + 1;
        int roll2 = rngA.nextInt(6) + 1;
        double chanceA = rngA.nextDouble();

        int repeat1 = rngB.nextInt(6) + 1;
        int repeat2 = rngB.nextInt(6) + 1;

        System.out.println("Seed 42 dice rolls: " + roll1 + ", " + roll2);
        System.out.printf("Seed 42 nextDouble: %.4f%n", chanceA);
        System.out.println("Second Random(42L) rolls: " + repeat1 + ", " + repeat2);

        double unit = Math.random();
        int bucket = (int)(unit * 10);
        System.out.println("Math.random() in [0.0, 1.0): " + (unit >= 0.0 && unit < 1.0));
        System.out.println("Scaled int in [0, 9]: " + (bucket >= 0 && bucket <= 9));

        double delta = -12.75;
        double negVal = -4.2;
        System.out.println("Math.abs(-12.75): " + Math.abs(delta));
        System.out.println("Math.pow(2.0, 5.0): " + Math.pow(2.0, 5.0));
        System.out.println("Math.sqrt(81.0): " + Math.sqrt(81.0));
        System.out.println("Math.max(18, 25): " + Math.max(18, 25));
        System.out.println("Math.min(18, 25): " + Math.min(18, 25));
        System.out.println("Math.ceil(-4.2): " + Math.ceil(negVal));
        System.out.println("Math.floor(-4.2): " + Math.floor(negVal));
        System.out.println("Math.round(2.5): " + Math.round(2.5));
        System.out.println("Math.round(-2.5): " + Math.round(-2.5));
    }
}
```

Compiling and running `Main` produces:

```text
Seed 42 dice rolls: 3, 4
Seed 42 nextDouble: 0.6832
Second Random(42L) rolls: 3, 4
Math.random() in [0.0, 1.0): true
Scaled int in [0, 9]: true
Math.abs(-12.75): 12.75
Math.pow(2.0, 5.0): 32.0
Math.sqrt(81.0): 9.0
Math.max(18, 25): 25
Math.min(18, 25): 18
Math.ceil(-4.2): -4.0
Math.floor(-4.2): -5.0
Math.round(2.5): 3
Math.round(-2.5): -2
```

Notice how `rngA` and `rngB` both roll `3` then `4` from seed `42L`, making tests completely repeatable. On `-4.2`, `Math.ceil` moves up toward zero to `-4.0`, while `Math.floor` moves down to `-5.0`.

## Reproduce a seeded QA sequence without assuming its values

The Java 8 [Random API](https://docs.oracle.com/javase/8/docs/api/java/util/Random.html#nextInt-int-) defines a zero-inclusive, upper-exclusive result for a positive bound. The class reference specifies the same sequence for two generators with the same seed and call sequence. The [Math floor and ceil API](https://docs.oracle.com/javase/8/docs/api/java/lang/Math.html) defines opposite rounding directions. The fixture checks both.

```java
import java.util.Random;

final class RandomMathProbe {
    public static void main(String[] args) {
        Random first = new Random(14L);
        Random repeat = new Random(14L);
        for (int attempt = 0; attempt < 8; attempt++) {
            int value = first.nextInt(6);
            if (value < 0 || value >= 6 || value != repeat.nextInt(6)) {
                throw new AssertionError("sample");
            }
        }
        System.out.println((int) Math.floor(-2.2) + " " + (int) Math.ceil(-2.2));
    }
}
```

The fixture expects only values from zero through five. Matching seeds make the run reproducible, while the range assertion checks the bound rule separately. To display the faces one through six, add one to each result after generation. The printed rounding values are `-3 -2`. For negative numbers, floor moves toward smaller values, while ceil moves toward larger ones. This random fixture models repeatable QA data. It does not choose credentials or security-sensitive values.

## Separate a test seed from application randomness

- **Assuming `nextInt(bound)` can return `bound`.** `nextInt(10)` produces `0` through `9`, never `10`; passing `0` or a negative bound throws `IllegalArgumentException`.
- **Casting `Math.random()` before multiplying.** Writing `(int) Math.random() * 6` casts `0.0..0.999` to `0` first and always evaluates to `0`; write `(int)(Math.random() * 6)`.
- **Storing `Math.round(double)` in an `int` without a cast.** `Math.round(double)` returns a `long`, so `int x = Math.round(3.4);` fails to compile unless you cast or pass a `float` (`3.4f`).
- **Confusing `Math.ceil` and `Math.floor` on negative inputs.** `floor` moves toward negative infinity (`Math.floor(-4.2)` is `-5.0`), whereas `ceil` moves toward positive infinity (`Math.ceil(-4.2)` is `-4.0`).
- **Forgetting to import `java.util.Random`.** Unlike `Math` in `java.lang`, `Random` is in `java.util` and does not compile without an `import` or fully qualified name.

## Predict Random ranges and Math results for the exam

- Determine the exact inclusive/exclusive range of `Random.nextInt(bound)`, `Random.nextDouble()`, and `Math.random()`, including shifted ranges like `nextInt(6) + 1`.
- Know that two `Random` objects constructed with the same `long` seed generate identical sequences of values when called in the same order.
- Identify the return types (`double` vs `long` vs `int`) and exact outputs of `Math.abs`, `pow`, `sqrt`, `max`, `min`, `round`, `ceil`, and `floor`, especially for negative numbers and `.5` ties.
- Spot missing parentheses in `(int)(Math.random() * n)` and missing `import java.util.Random;`.

## Check endpoints before trusting generated values

- `java.util.Random` generates pseudorandom streams; passing a `long` seed to `new Random(seed)` makes the sequence reproducible.
- `nextInt(bound)` returns an `int` in `[0, bound-1]` and throws `IllegalArgumentException` if `bound <= 0`; `nextDouble()` and `Math.random()` return a `double` in `[0.0, 1.0)`.
- `Math` methods are all `static` and live in `java.lang`, so they are called directly on `Math` without importing or instantiating.
- `Math.ceil` and `Math.floor` return `double` values, while `Math.round(double)` returns `long` and `Math.round(float)` returns `int`.
- For negative numbers, `Math.floor` rounds down away from zero, `Math.ceil` rounds up toward zero, and `Math.round` breaks `.5` ties toward positive infinity.
