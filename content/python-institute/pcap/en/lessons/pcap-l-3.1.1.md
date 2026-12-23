---
id: pcap-l-3.1.1
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-3.1.1]
lang: en
title: "Working with character encoding and Unicode code points"
summary: "Distinguishing code points in a Python str from the bytes produced by an encoding such as UTF-8, and converting between them with ord(), chr(), encode() and decode()."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/howto/unicode.html
    title: "Unicode HOWTO (Python Documentation)"
    checked: 2026-12-23
    expect: ["code point"]
  - url: https://docs.python.org/3/library/functions.html#ord
    title: "Built-in Functions: ord (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Unicode code point of that character"]
  - url: https://docs.python.org/3/library/stdtypes.html#str.encode
    title: "str.encode (Python Library Reference)"
    checked: 2026-12-23
    expect: ["Return the string encoded to bytes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A label has different lengths before and after encoding

A customer export arrives as a file. A support analyst opens it in a text editor and sees a name, "Zoë", spelled correctly. The import job reads the same file and writes "ZoÃ«" to the database. A second job counts the characters in a product name and gets 6 for a name that a person counts as 5. The root cause in both cases is the same: the team mixed up characters, code points and bytes. This lesson explains the three levels, the functions that move between them, and the usual sources of errors.

## Code points, encodings, and byte sequences

### Characters are code points

In Python 3, a `str` is a sequence of Unicode **code points**. A code point is a number that identifies one character in the Unicode standard. The letter `A` is code point 65, and the letter `é` is code point 233. The Unicode HOWTO in the Python documentation describes this model. The standard covers well over a hundred thousand characters, and the number is written in hexadecimal notation with the prefix `U+`, for example `U+0041` for `A`.

The function `ord()` returns the code point of a one-character string. The function `chr()` does the reverse and returns a one-character string for a code point. The `len()` function counts code points, not screen width, so `len("café")` is 4.

```text
ord("A")         -> 65
chr(233)         -> 'é'
len("café")      -> 4
```

### Bytes are an encoding of code points

A file, a network connection or a database stores bytes, not code points. An **encoding** is the rule that turns code points into bytes. UTF-8 is the most common encoding. It uses one byte for ASCII characters and up to four bytes for others. The method `str.encode()` produces a `bytes` object, and `bytes.decode()` reverses the process. Both methods take the encoding name as an argument, and UTF-8 is the usual choice.

The same text gives different byte counts in different encodings. The word `café` is 4 code points, 5 bytes in UTF-8, and 4 bytes in Latin-1. The byte count matters for file sizes and for fixed-width fields, and the code point count matters for the text itself. An encoding is chosen when data is written or sent, and every reader must use the same encoding to get the same text back.

### The mismatch that causes errors

The two errors in the scenario come from using the wrong level:

- Reading bytes as text with the wrong encoding produces mojibake, such as `ZoÃ«`. The bytes for `ë` in UTF-8 are read as two Latin-1 characters.
- Counting bytes as characters gives a higher number for any text with accented letters.

Reading a file requires the encoding. Writing one requires it too. Passing `encoding="utf-8"` to `open()` makes the behaviour explicit and independent of the machine's default.

### Combining characters

Some visible characters are built from two or more code points. The letter `é` can be one code point, `U+00E9`, or two code points, the letter `e` followed by the combining accent `U+0301`. Both look the same on screen, but they are different strings. Their `len()` values differ, and they do not compare equal with `==`. Normalization, using the `unicodedata` module, converts between the forms.

### Comparison of the three levels

| Level | Type in Python | Example for `é` | Use it for |
|---|---|---|---|
| Character | `str` of length 1 | `'é'` | reading and displaying text |
| Code point | `int` from `ord()` | `233` | checking or sorting by number |
| Byte | `bytes` after `encode()` | `b'\xc3\xa9'` | files, network, storage |

## Trace text through the file boundary

The first example prints code points and byte counts for a short word.

```python
# codepoints.py
word = "café"                # the same as "café"
print(ord("A"))                   # 65
print(chr(0x41))                  # A
print(len(word))                  # 4
print(ord(word[3]))               # 233
```

The escape `é` writes code point `U+00E9` directly in the source. The character `word[3]` is the last letter, and its code point is 233.

The second example converts the word to bytes and back.

```python
# bytes_round_trip.py
word = "café"
data = word.encode("utf-8")
print(data)                       # b'caf\xc3\xa9'
print(len(word), len(data))       # 4 5
print(data.decode("utf-8") == word)   # True
```

The `bytes` object has five values, because `é` takes two bytes in UTF-8. Decoding with the same encoding returns the original string.

The third example shows the error that appears when the encoding cannot represent a character.

```python
# ascii_error.py
word = "café"
try:
    word.encode("ascii")
except UnicodeEncodeError as err:
    print(type(err).__name__)     # UnicodeEncodeError
    print(err.start)              # 3
```

ASCII has no code point for `é`, so the encoding fails. The error object tells you the position where the problem started, which is index 3 in the string.

The last example shows that visually identical strings can differ.

```python
# combining.py
precomposed = "é"           # one code point
combined = "é"             # two code points
print(len(precomposed), len(combined))   # 1 2
print(precomposed == combined)           # False
```

Both strings are shown as `é` on most screens. A program that compares user input with stored names must normalize both sides first, for example with `unicodedata.normalize("NFC", text)`.

## Send a label through a UTF-8 byte limit

The [Unicode HOWTO](https://docs.python.org/3/howto/unicode.html#the-string-type) takes a Python string, encodes it to UTF-8 bytes, and then decodes it back. The demonstration below adapts that pattern to an export field whose training fixture allows five bytes, excluding any record separator.

```python
label = "Café"
payload = label.encode("utf-8")
assert len(label) == 4
assert len(payload) == 5
assert payload.decode("utf-8") == label
assert ord(label[3]) == 233
print(len(label), len(payload))
```

The procedure prints `4 5`. The string index 3 identifies the code point for the last character, while the same code point takes up two bytes in the encoded payload. Checking a protocol byte limit using `len(label)` would test a different quantity. For example, another fixture could encode five visible letters into more than five bytes, and a byte-based contract would reject or reroute it.

Try a file that discards the last byte of this payload. The remaining bytes end with an incomplete encoded character, so decoding with the default strict error behavior raises `UnicodeDecodeError`. A limit policy that silently slices arbitrary bytes could therefore corrupt valid text. Validate the fully encoded field against the limit, and use the protocol's documented encoding for reading and writing.

The visually equivalent string `"Café"` uses a base letter followed by a combining mark. It has a different code-point sequence, which produces a different byte length. If the product requires normalized identifiers, define the normalization rule before calculating the limit. A limit on transmitted bytes, a limit on code points, and a display-width limit are separate requirements even when an ASCII fixture gives the same answer for all three.

```oca-walkthrough
{
  "id": "pcap-l-3-1-1-flow",
  "mode": "flow",
  "platform": "Python language and tools",
  "title": "Distinguish four Unicode code points from five UTF-8 bytes",
  "caption": "Illustrative trace of the runnable CPython example.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "event0",
      "label": "Count the string"
    },
    {
      "id": "event1",
      "label": "Encode to UTF-8"
    },
    {
      "id": "event2",
      "label": "Decode the payload"
    }
  ],
  "edges": [
    {
      "from": "event0",
      "to": "event1",
      "label": "next"
    },
    {
      "from": "event1",
      "to": "event2",
      "label": "next"
    }
  ],
  "steps": [
    {
      "label": "Count the string",
      "note": "The label Café contains four code points.",
      "activeNodes": [
        "event0"
      ]
    },
    {
      "label": "Encode to UTF-8",
      "note": "The final code point uses two bytes, giving five bytes in the fixture.",
      "activeNodes": [
        "event1"
      ]
    },
    {
      "label": "Decode the payload",
      "note": "Decoding with UTF-8 recovers the original string and code-point count.",
      "activeNodes": [
        "event2"
      ]
    }
  ]
}
```

## Avoid mixing byte offsets with string positions

- **Assuming `len()` returns the screen width.** It counts code points. Wide characters and combining marks can make the visible width differ.
- **Leaving out the encoding.** Calling `open()` without an encoding uses the platform default, which can differ between machines.
- **Decoding with the wrong encoding.** The result looks like mojibake, and no error is raised. Check the encoding of the source.
- **Confusing `bytes` and `str`.** Mixing them raises `TypeError`, so convert explicitly with `encode()` or `decode()`.
- **Comparing strings that differ only in normalization.** Normalize before comparing names or search terms.

## Distinguish text from bytes for the exam

- Explain that a Python `str` is a sequence of Unicode code points, and that `ord()` and `chr()` convert between a character and its code point.
- Predict the output of `len()` for a string with accented characters or combining marks.
- Convert between `str` and `bytes` with `encode()` and `decode()`, and name the encoding involved.
- Identify the cause of mojibake, and the error raised when an encoding cannot represent a character.
- Recognize that visually identical strings can have different code points.

## Check the encoding and what the receiver measures

- A `str` is a sequence of Unicode code points. `ord()` gives the code point, and `chr()` gives the character.
- `encode()` turns a `str` into `bytes` with a named encoding, and `decode()` turns it back.
- UTF-8 uses one to four bytes per code point, so byte counts and character counts differ.
- Wrong encodings produce mojibake, and unsupported characters raise `UnicodeEncodeError`.
- Visually identical strings can differ in code points, so normalize before comparing.
