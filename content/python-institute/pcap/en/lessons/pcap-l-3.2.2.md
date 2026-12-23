---
id: pcap-l-3.2.2
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-3.2.2]
lang: en
title: "Classifying and validating string contents with is...() methods"
summary: "Using the str is...() methods to test what a string contains, knowing the empty-string and digit-variant results, and combining checks to validate input."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/stdtypes.html#str.isalpha
    title: "str.isalpha (Python Library Reference)"
    checked: 2026-12-23
    expect: ["are alphabetic and there is at least one character"]
  - url: https://docs.python.org/3/library/stdtypes.html#str.isdigit
    title: "str.isdigit (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Digits include decimal characters and digits that need special handling"]
  - url: https://docs.python.org/3/library/stdtypes.html#str.isidentifier
    title: "str.isidentifier (Python Library Reference)"
    checked: 2026-12-23
    expect: ["valid identifier according to the language definition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Valid all-digit product codes are rejected

A customer portal accepts a product code of exactly eight characters, made of uppercase letters and digits, and a quantity that must be a positive whole number. A tester sends the code "12345678" and the portal rejects it, although the team's specification allows it. Another tester sends an empty quantity, and the portal accepts it, then stores zero. Both defects come from the same place: the validation uses the `str` classification methods without knowing their exact rules. This lesson explains how each `is...()` method decides its answer, which results surprise people, and how to combine the checks into a validator.

## Which characters satisfy each string classifier

### The classification methods

The `str` type has a family of methods whose names begin with `is`. Each returns `True` or `False` for the whole string. The most useful ones are:

- `isalpha()` tests for alphabetic characters, which include letters from every script, such as `é`.
- `isdigit()`, `isdecimal()` and `isnumeric()` test for digit characters, with different rules.
- `isalnum()` is true when every character is alphabetic or numeric.
- `isupper()` and `islower()` test the case of the cased characters.
- `istitle()` tests whether each word starts with an uppercase letter and the rest is lowercase.
- `isspace()` tests for whitespace characters, such as space, tab and newline.
- `isidentifier()` tests whether the string is a valid identifier according to the language definition.
- `isprintable()` tests whether the characters are printable. A newline is not printable.
- `isascii()` tests whether every character is in the ASCII range.

The Python documentation states the rule for each method. For `isalpha()`, the string must contain at least one character, and all characters must be alphabetic. The empty string therefore returns `False`.

### Empty strings

Most classification methods return `False` for an empty string, because they require at least one character. The method `isascii()` is the exception. It returns `True` for an empty string, because no character is outside the ASCII range. A validator must check for emptiness itself, usually with `len(text) > 0` or with a direct comparison to `""`.

### The three digit methods

The three digit methods agree for ordinary digits, such as `"2024"`. They differ for special characters.

| Text | `isdecimal()` | `isdigit()` | `isnumeric()` | Why |
|---|---|---|---|---|
| `"2024"` | True | True | True | ordinary digits |
| `"²"` (superscript two) | False | True | True | a digit, but not a decimal digit |
| `"½"` (one half) | False | False | True | a number, but not a digit |
| `"-3"` | False | False | False | the sign is not a digit |

For validation of quantities, `isdecimal()` is the strictest choice. It accepts only the characters that can build a number in base 10.

### Uppercase needs a cased letter

The method `isupper()` returns `True` only when the string has at least one cased character and every cased character is uppercase. Digits have no case, so `"12345678".isupper()` returns `False`. The scenario bug came from this rule. A code made only of digits fails the uppercase test, even though the specification allows it. The fix is to test the characters that matter with a different rule, not to change the specification.

### Combining checks

A validator usually combines several checks with `and`. Each check handles one rule, and the order matters: the length check comes first, so that later checks run only on strings of the right size. Use `isalnum()` for "letters and digits only", and add `isupper()` only when the code must contain at least one letter. The next section shows the complete validator.

## Apply classification to codes and quantities

The first validator checks product codes against the rules. It treats uppercase as a requirement only for codes that contain letters.

```python
# validate_sku.py
def is_valid_sku(sku):
    if len(sku) != 8:
        return False
    if not sku.isalnum():
        return False
    letters = [ch for ch in sku if ch.isalpha()]
    if letters and not "".join(letters).isupper():
        return False
    return True

for code in ["AB12CD34", "12345678", "ab12cd34", "AB-12CD34", "ABCDEFGH"]:
    print(code, is_valid_sku(code))
```

The output is:

```text
AB12CD34 True
12345678 True
ab12cd34 False
AB-12CD34 False
ABCDEFGH True
```

Trace the cases:

1. `AB12CD34` has eight characters, and all are alphanumeric. The letters are `ABCD`, which is uppercase, so the result is `True`.
2. `12345678` has no letters, so the list `letters` is empty, the uppercase test is skipped, and the result is `True`. This is the case the portal wrongly rejected.
3. `ab12cd34` has lowercase letters, so `"abcd".isupper()` is `False`, and the result is `False`.
4. `AB-12CD34` has nine characters, so the length check returns `False` before the character test runs. The hyphen would also fail the `isalnum()` check.
5. `ABCDEFGH` is uppercase throughout, so the result is `True`.

The second validator checks a quantity. The check must reject the empty string, a sign, and a decimal point, and it must accept only whole numbers.

```python
# validate_quantity.py
def is_valid_quantity(text):
    return len(text) > 0 and text.isdecimal() and int(text) > 0

print(is_valid_quantity("12"))     # True
print(is_valid_quantity(""))       # False
print(is_valid_quantity("-3"))     # False
print(is_valid_quantity("2.5"))    # False
print(is_valid_quantity("0"))      # False
```

The length check is not needed for correctness here, because `"".isdecimal()` returns `False` and the `and` chain stops at that point. It is still worth writing, because it shows the reviewer that empty input was considered. The `int()` call runs only when the text contains decimal digits, so it cannot raise `ValueError` for these inputs.

The third example checks identifiers. A Python variable name must pass `isidentifier()`, but a keyword also passes, which is a common surprise.

```python
# identifiers.py
for word in ["report_1", "1report", "class", "my name"]:
    print(word, word.isidentifier())
```

The output is `report_1 True`, `1report False`, `class True` and `my name False`. The keyword `class` passes the check because it has the form of an identifier. It is still illegal as a variable name, so a validator for variable names must also check `keyword.iskeyword()`.

## Check a decimal rule that accepts only ASCII digits

The [string decimal reference](https://docs.python.org/3/library/stdtypes.html#str.isdecimal) uses Arabic-Indic digits to illustrate which Unicode characters the method accepts. The [ASCII predicate reference](https://docs.python.org/3/library/stdtypes.html#str.isascii) explains the independent ASCII test. The example combines both to enforce a training contract for an eight-digit external reference.

```python
def valid_reference(text):
    return len(text) == 8 and text.isascii() and text.isdecimal()

assert valid_reference("12345678") is True
assert valid_reference("") is False
assert "١٢٣٤٥٦٧٨".isdecimal() is True
assert valid_reference("١٢٣٤٥٦٧٨") is False
assert valid_reference("1234²678") is False
print(valid_reference("00004210"))
```

The output is `True`, and the leading zeros remain in the identifier text. Length alone permits Unicode digits. Decimal classification alone also permits them. The combination checks the file format's specific alphabet and length. If the upstream system permits all Unicode decimal digits, omit the ASCII requirement and test the corresponding boundary. An identifier is distinct from a quantity. A numeric parser can accept digital values while removing leading zeros, which could break a lookup for textual references.

## Make the accepted alphabet explicit

- **Expecting `isupper()` to pass for digits.** It needs at least one cased character. Test the letters separately when letters are optional.
- **Forgetting that the empty string fails most checks.** A validator must handle empty input before it relies on any check.
- **Mixing up the three digit methods.** Use `isdecimal()` for quantities, because it rejects superscripts and fractions.
- **Trusting `isidentifier()` for variable names.** Keywords such as `class` pass it. Check `keyword.iskeyword()` as well.
- **Treating `isascii()` as a validity check for letters.** It returns `True` for the empty string and says nothing about letters.

## Compare classifier results for the exam

- Predict the result of an `is...()` method for a string with digits, letters, spaces or no characters at all.
- Explain why `isupper()` is `False` for a string with digits only.
- Choose the correct digit method for a validation rule, and explain the difference from `isdigit()` and `isnumeric()`.
- Recognize that keywords pass `isidentifier()`.
- Write a validator that combines length, character-class and case checks in a safe order.

## Test boundary characters and empty input

- The `is...()` methods test the whole string and return `True` or `False`.
- Most of them return `False` for the empty string, and `isascii()` returns `True` for it.
- `isdecimal()`, `isdigit()` and `isnumeric()` differ for superscripts and fractions.
- `isupper()` needs at least one cased character, so digit-only text fails it.
- `isidentifier()` accepts keywords, so variable-name checks need `keyword.iskeyword()` too.
