---
id: pcap-l-3.2.3
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-3.2.3]
lang: en
title: "Analyzing string search and ordering behavior"
summary: "Locating text with in, find(), index(), count(), startswith() and endswith(), knowing which return -1 or raise ValueError, and predicting how sorted() orders strings."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/stdtypes.html#str.find
    title: "str.find (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Return -1 if sub is not found"]
  - url: https://docs.python.org/3/library/stdtypes.html#str.count
    title: "str.count (Python Library Reference)"
    checked: 2026-12-23
    expect: ["non-overlapping occurrences"]
  - url: https://docs.python.org/3/library/stdtypes.html#str.startswith
    title: "str.startswith (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Return True if string starts with the prefix"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A timeout scanner ignores a match at position zero

A log-cleaning job reads a file of server messages and extracts the lines that report a timeout. The first version uses `index()` to find the word "timeout". On lines that do not contain the word, the job crashes with `ValueError`. The second version uses `find()` and then forgets that `-1` is a valid result, so it prints the text from the end of the line. The change ticket asks for a search that never crashes on a normal line, returns a clear answer when the word is missing, and sorts the output by the server name. This lesson covers the search methods of `str`, the results they return on failure, and the ordering that `sorted()` applies to the output.

## Membership, positions, counting, and ordering

### Membership with the in operator

The operator `in` tests whether one string is a substring of another. The result is a `bool`, and the operator never raises an error for a missing substring. It is the right tool when you only need a yes or no answer.

```text
"timeout" in "connection timeout after 30 s"   -> True
"timeout" in "disk full"                       -> False
```

The operator `not in` gives the opposite result.

### Finding a position with find() and index()

The method `find(sub)` returns the lowest index where `sub` starts. When `sub` is not found, it returns `-1`. The value `-1` is a valid return value, not an error, so the caller must test for it. The method accepts optional `start` and `end` arguments that limit the search to a slice.

The method `index(sub)` returns the same index, but it raises `ValueError` when `sub` is not found. Use `index()` only when the substring must be present, and when the error is a real defect that should stop the program. For normal input that may lack the word, `find()` or `in` is the correct choice.

The reverse methods `rfind()` and `rindex()` search from the right. They return the highest index.

### Counting and checking the edges

The method `count(sub)` returns the number of non-overlapping occurrences of `sub`. Non-overlapping means that once a match is counted, the search continues after it. For example, `"aaaa".count("aa")` returns 2, not 3.

The methods `startswith(prefix)` and `endswith(suffix)` return `True` or `False`. Both accept a tuple of candidates, and they return `True` when any candidate matches. This is more readable than a chain of `or` comparisons.

### Comparison of search methods

| Method | Result when found | Result when missing | Typical use |
|---|---|---|---|
| `sub in text` | True | False | yes or no |
| `text.find(sub)` | index of the first match | -1 | position, optional |
| `text.index(sub)` | index of the first match | ValueError | position, required |
| `text.count(sub)` | number of matches | 0 | counting |
| `text.startswith(p)` | True | False | prefix test |

### Ordering with sorted()

The function `sorted()` returns a new list of strings in ascending order. The order follows the rule from the previous objective: code points are compared one position at a time. The function accepts a `key` argument that changes what is compared. A key function returns the value to compare for each item, and the items keep their original text. The `reverse=True` argument reverses the result.

## Find timeout records without raising on absence

The first program finds the timeout lines without crashing. It uses `in` for the test and `find()` only when it needs the position.

```python
# find_timeouts.py
lines = [
    "web-01 connection timeout after 30 s",
    "db-02 disk full",
    "web-03 timeout while reading response",
]

for line in lines:
    if "timeout" in line:
        position = line.find("timeout")
        print(position, line.split()[0])
```

The output is:

```text
18 web-01
7 web-03
```

Trace the first line. The word `timeout` starts at index 18 in `"web-01 connection timeout after 30 s"`. The prefix `web-01 ` takes indexes 0 to 6, which is 7 characters, and `connection ` adds 11 more characters, which makes 18. The `find()` call returns that position. The second line is skipped by the `in` test, so `find()` never returns `-1` in this program. Trace the third line the same way: `web-03 ` is 7 characters, so `timeout` starts at index 7.

The second program shows the mistake from the scenario and the correct handling of `-1`.

```python
# find_handling.py
line = "db-02 disk full"

position = line.find("timeout")
if position == -1:
    print("no timeout on this line")
else:
    print(line[position:])
```

Without the `if` test, `line[-1:]` would print the last character of the line, which is a silent error. The test for `-1` prevents that.

The third program uses the other methods on one message.

```python
# message_checks.py
message = "timeout, retry, timeout"
print(message.count("timeout"))           # 2
print(message.startswith("timeout"))      # True
print(message.endswith((".log", ".txt")))  # False
print(message.index("retry"))             # 9
```

The `count()` call returns 2, because two non-overlapping matches exist. The `endswith()` call receives a tuple, and it returns `False` because the message ends with neither suffix.

The fourth program sorts server names by their numeric part. The default sort would place `web-10` before `web-2`, because the comparison works character by character. The key function returns the number, so the sort uses it instead.

```python
# sort_servers.py
servers = ["web-10", "web-2", "web-1"]

print(sorted(servers))                    # ['web-1', 'web-10', 'web-2']

def server_number(name):
    return int(name.split("-")[1])

print(sorted(servers, key=server_number)) # ['web-1', 'web-2', 'web-10']
```

The first output puts `web-10` second, because `"1"` is less than `"2"` at the first character that differs. The second output uses the numbers 1, 2 and 10, and the names keep their original text.

## Distinguish the first position from absence

The [find reference](https://docs.python.org/3/library/stdtypes.html#str.find) specifies the lowest matching position and a negative-one result when absent. It recommends membership when a position is unnecessary. The training fixtures below use ASCII text so the browser exercise and CPython agree on offsets.

```python
for line in ["timeout: retry", "db timeout", "ready"]:
    offset = line.find("timeout")
    if offset != -1:
        print(offset)
    else:
        print("clear")
```

The output is `0`, `3`, and `clear` on separate lines. The first match starts immediately, so testing `if offset:` incorrectly enters the else suite for that fixture. An absent substring produces a truthy negative one and would take the match branch. Test both outcomes and a positive position. Doing so catches a guard that masks an absent search as well as a guard that drops a leading match.

```oca-lab
{
  "id": "pcap-l-3-2-3-find-code",
  "type": "code",
  "lang": "python",
  "file": "timeout_scan.py",
  "title": "Keep matches at position zero",
  "prompt": "Make the condition accept every found position and report clear when find returns -1. Keep the three original fixtures.",
  "trademark": "Simulated Python exercise for ASCII strings. Python is a registered trademark of the Python Software Foundation.",
  "starter": "for line in [\"timeout: retry\", \"db timeout\", \"ready\"]:\n    offset = line.find(\"timeout\")\n    if offset:\n        print(offset)\n    else:\n        print(\"clear\")",
  "hint": "Test offset != -1 or offset >= 0 in the condition.",
  "tests": [
    {
      "name": "Checks the missing-position sentinel and prints 0, 3, clear",
      "mustMatch": "^\\s*if\\s+offset\\s*(?:!=\\s*-1|>=\\s*0|>\\s*-1)\\s*:",
      "expectOutput": "0\n3\nclear",
      "okMsg": "Zero and positive positions are accepted. A missing substring reports clear.",
      "failMsg": "Make the if condition compare offset with -1 or 0, then print the three expected results."
    }
  ]
}
```

The reported offset counts characters in these plain ASCII fixtures. The browser workbench operates on a limited subset, and its JavaScript implementation can produce different offsets for non-ASCII strings containing supplementary characters. Check the Unicode cases in CPython before applying the scanner to data with arbitrary text.

## Handle the missing-position sentinel explicitly

- **Using `index()` on input that may be missing the text.** It raises `ValueError`. Use `find()` or `in` for optional text.
- **Forgetting the `-1` result of `find()`.** The value is truthy in a boolean test, so `if line.find("x"):` is wrong. Compare with `-1` or use `in`.
- **Expecting `count()` to count overlapping matches.** `"aaaa".count("aa")` is 2.
- **Passing a list to `startswith()`.** It accepts a string or a tuple. A list raises `TypeError`.
- **Sorting text that contains numbers.** The result is alphabetical. Use a key function to compare the numeric part.

## Choose the search API for the exam

- Predict the result of `find()`, `index()` and `in` for a substring that is present and one that is missing.
- Explain why `find()` returning `-1` must not be treated as a position.
- Count non-overlapping matches with `count()` and explain why overlapping matches are not counted.
- Use `startswith()` and `endswith()` with a tuple of candidates.
- Predict the output of `sorted()` with and without a key function for strings that contain numbers.

## Verify the search results at both boundaries

- The `in` operator returns a Boolean and never raises an error.
- `find()` returns the index or `-1`, and `index()` raises `ValueError` when the text is missing.
- `count()` counts non-overlapping matches, so `"aaaa".count("aa")` is 2.
- `startswith()` and `endswith()` accept a tuple of candidates.
- `sorted()` compares code points, and a key function changes what is compared.
