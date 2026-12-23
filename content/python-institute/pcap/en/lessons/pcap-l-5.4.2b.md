---
id: pcap-l-5.4.2b
exam: pcap
exam_version: "PCAP-31-04 blueprint version 1.5, last revised 2026-11-02"
objective_ids: [pcap-5.4.2]
lang: en
title: "Binary file operations and bytearray buffers"
summary: "Binary I/O with bytes and bytearray, mutable buffers, chunked copying with readinto, and the errors that come from mixing text and bytes."
origin: ai-draft
sources:
  - url: https://docs.python.org/3/library/io.html
    title: "io: Core tools for working with streams (Python documentation)"
    checked: 2026-12-23
    expect: ["Binary I/O", "readinto"]
  - url: https://docs.python.org/3/library/stdtypes.html
    title: "Built-in Types (Python documentation)"
    checked: 2026-12-23
    expect: ["bytearray objects are a mutable counterpart to bytes"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-23
    expect: ["Create and use", "bytearray"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## A binary reader reuses a partly filled buffer

A release engineer copies a firmware image from one folder to another in chunks, so that the script never holds the whole image in memory. The script works for the first test file. For the production image it writes a file that is slightly larger than the original, and the checksum does not match. The bug is in the last chunk. The script reuses a fixed buffer, and it writes the whole buffer each time, including the bytes left over from the previous read. The fix uses the number of bytes that the read actually returned. This lesson covers binary I/O, the difference between `bytes` and `bytearray`, and the buffer pattern that the syllabus names.

## Binary streams and mutable bytearray buffers

### Binary I/O

The `io` reference explains that there are three main types of I/O: text, binary and raw. Binary I/O, which is also called buffered I/O, expects and produces bytes-like objects. In practice, you open a file with a mode that contains `b`, such as `"rb"` or `"wb"`. Reads return `bytes`, and writes accept bytes-like objects. A `str` is not a bytes-like object, so writing a string to a binary file raises a `TypeError`.

Binary mode does not apply an encoding. The bytes are passed through unchanged. If you need text from bytes, you call `decode()` with the encoding that the data uses. The reverse operation is `encode()`.

### bytes and bytearray

The built-in types reference says that a `bytearray` object is a mutable counterpart to `bytes`. A `bytes` object is immutable: you cannot change one byte in place. A `bytearray` object supports item assignment, slice assignment and methods such as `extend`. Both types are sequences of integers from 0 to 255. Iterating over either type gives integers, not single-character strings.

A `bytearray` is a good buffer. You create it once with a fixed size and fill it with data, without creating a new object for each read.

### Reading into a buffer with readinto

The `io` reference lists `readinto` among the methods of the binary stream classes. `readinto(buffer)` reads bytes directly into a buffer that you provide, such as a `bytearray`. It returns the number of bytes that were read. At the end of the file it returns 0.

The number of bytes returned is the important value. The buffer may be larger than the data that was read, so the bytes after that count are old data. Write only the first `n` bytes, using a slice such as `buffer[:n]`.

## Count valid bytes from a short final read

The first example changes a `bytearray` in place, and then converts it to `bytes`.

```python
buf = bytearray(b"hello")
buf[0] = ord("J")          # 104 becomes 74, the code for "J"
buf.extend(b"!")
print(buf)                 # bytearray(b'Jello!')
print(bytes(buf))          # b'Jello!'
```

Trace the steps:

1. `bytearray(b"hello")` creates a mutable copy of the five bytes.
2. `ord("J")` returns 74, the code of the letter J. The item at index 0 changes from 104 to 74. The bytes object would not allow this assignment.
3. `buf.extend(b"!")` adds one byte at the end, so the buffer now holds six bytes.
4. `print(buf)` shows the `bytearray` representation.
5. `bytes(buf)` makes an immutable copy, which prints as a `bytes` literal.

The second example copies a binary file in chunks of four bytes. The buffer is reused, and only the bytes that were read are written.

```python
with open("source.bin", "wb") as f:
    f.write(bytes(range(10)))

with open("source.bin", "rb") as src, open("copy.bin", "wb") as dst:
    buffer = bytearray(4)
    while True:
        n = src.readinto(buffer)
        if n == 0:
            break
        dst.write(buffer[:n])

with open("copy.bin", "rb") as f:
    print(list(f.read()))  # [0, 1, 2, 3, 4, 5, 6, 7, 8, 9]
```

Trace the copy loop with ten bytes and a buffer of four:

1. The first `readinto` fills the buffer with bytes 0, 1, 2 and 3. It returns 4, so `buffer[:4]` is written.
2. The second `readinto` fills the buffer with bytes 4, 5, 6 and 7. It returns 4, and those four bytes are written.
3. The third `readinto` reads bytes 8 and 9 into the first two places of the buffer. It returns 2. The write uses `buffer[:2]`, so the old values in positions 2 and 3 are not written.
4. The fourth `readinto` finds the end of the file and returns 0. The loop breaks.

If the code had written `dst.write(buffer)` on the third step, the output would end with bytes 8, 9, 6 and 7. The file would be longer than the source, which is the bug in the scenario.

The last example shows the errors that come from mixing types:

```python
data = b"abc"
# data[0] = 65          # TypeError: 'bytes' object does not support item assignment
text = data.decode("ascii")
print(text)             # abc
```

Use `bytearray` when you need to change bytes. Use `bytes` when you need a stable value that will not change.

## Comparison: bytes versus bytearray

| Feature | `bytes` | `bytearray` |
|---|---|---|
| Mutable | no | yes |
| Literal syntax | `b"abc"` | no literal, use `bytearray(b"abc")` |
| Item assignment | error | allowed, value 0 to 255 |
| Typical use | a fixed value, a key, a message | a buffer, a file chunk being built |

## Handle the unused tail of a reused byte buffer

The [Python io reference](https://docs.python.org/3/library/io.html#io.BufferedIOBase.readinto) describes reading bytes into a preallocated writable object and returning the number of bytes read. Use `BytesIO` to recreate a short final packet in memory.

```python
from io import BytesIO

source = BytesIO(b"abcdef")
buffer = bytearray(4)
first = source.readinto(buffer)
assert first == 4
assert bytes(buffer[:first]) == b"abcd"
second = source.readinto(buffer)
assert second == 2
assert bytes(buffer) == b"efcd"
assert bytes(buffer[:second]) == b"ef"
assert source.readinto(buffer) == 0
print(first, second)
```

The first read fills four positions. The second overwrites only the first two, so the remaining positions still hold bytes from the previous chunk. Restrict the consumer's slice to the number actually read. The final zero signals no new bytes for this file-like object at EOF. A nonblocking stream can have different no-data behavior, so use its documented return contract before treating every short read as EOF. Test an exact-size source and a source with a short final read. If both tests use only exact-size chunks, stale tail data stays hidden.

```oca-walkthrough
{
  "id": "pcap-l-5-4-2b-flow",
  "platform": "Python standard language and library",
  "mode": "flow",
  "title": "Track a short read in a reused buffer",
  "caption": "Illustrative trace of the runnable CPython example.",
  "trademark": "Python is a registered trademark of the Python Software Foundation.",
  "nodes": [
    {
      "id": "step0",
      "label": "Read the first four bytes"
    },
    {
      "id": "step1",
      "label": "Read the short final chunk"
    },
    {
      "id": "step2",
      "label": "Slice to the valid count"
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
      "label": "Read the first four bytes",
      "note": "The first read stores abcd and reports four bytes.",
      "activeNodes": [
        "step0"
      ]
    },
    {
      "label": "Read the short final chunk",
      "note": "The next read replaces the first two positions with ef and reports two bytes. The old tail remains.",
      "activeNodes": [
        "step1"
      ]
    },
    {
      "label": "Slice to the valid count",
      "note": "A slice limited to the returned count yields only ef.",
      "activeNodes": [
        "step2"
      ]
    }
  ]
}
```

## Use the read count instead of dumping the whole buffer

1. **Writing the whole buffer.** Write `buffer[:n]`, where `n` is the number of bytes that `readinto` returned.
2. **Writing a str to a binary file.** Encode the text first, or open the file in text mode.
3. **Assigning into bytes.** A `bytes` object does not support item assignment. Use a `bytearray`.
4. **Reading integers as characters.** Iterating over bytes gives integers. Use `decode()` to get characters.
5. **Expecting readinto to return a fixed size.** It returns the number of bytes read, which can be smaller than the buffer size, and it returns 0 at the end of the file.

## Trace binary streams and mutable bytearray buffers for the exam

- Predict the result of changing a `bytearray` item, extending it, and converting it to `bytes`.
- Explain why a `bytes` object cannot be changed in place, and which type to use for a buffer.
- Trace a chunked copy loop with `readinto`, including the last, partly filled chunk.
- Recognise the `TypeError` that comes from writing a `str` to a file opened in binary mode.

## Review the binary streams and mutable bytearray buffers contract

- Binary mode reads and writes bytes-like objects, and it does not apply an encoding.
- `bytes` is immutable, and `bytearray` is a mutable counterpart with the same kind of items.
- A `bytearray` works well as a reusable buffer for file chunks.
- `readinto` returns the number of bytes read, and 0 at the end of the file.
- Write only the slice of the buffer that holds the new data.
- Decode bytes to text with the correct encoding, and encode text before writing it to a binary file.
