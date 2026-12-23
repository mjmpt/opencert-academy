---
id: pcpp1-l-022
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.11
lang: en
title: Persist keyed Python values with shelve
summary: Use a shelf as a small persistent mapping while accounting for pickle trust, mutable values, and single-writer
  limits.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/shelve.html
  title: shelve, Python object persistence
  checked: '2026-12-23'
  expect:
  - Shelf objects support most of the methods and operations supported by dictionaries
  - By default modified objects are written only when assigned to the shelf
  - Do not rely on the shelf being closed automatically
- url: https://docs.python.org/3/library/pickle.html
  title: pickle, Python object serialization
  checked: '2026-12-23'
  expect:
  - The pickle module is not secure
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A stored mapping must save an edited nested record

A small research office maintains named instrument profiles for its overnight calibration utility. The current program rewrites a whole JSON document whenever one profile changes, and operators want dictionary-style lookup by instrument ID. They are considering `shelve`, but need to avoid lost mutations, unsafe restored data, and simultaneous writers corrupting an operational workflow.

## Shelve, mutable values, and explicit reassignment

### A shelf is a persistent mapping

The `shelve` module exposes a dictionary-like interface backed by a DBM-style file. Keys are strings. Values can be Python objects that the configured serializer can process; by default, those values use pickle. This makes a shelf convenient for a local utility that needs to assign and retrieve values by key without rewriting application code around a single large object.

Opening a shelf with `shelve.open(path)` returns an object that behaves like a persistent mapping. Its default flag is `c`, which creates the backing database if needed and opens it for reading and writing. Other flags can request existing data or read-only access. The exact underlying database implementation depends on the platform and available DBM interface. The filename is a base name: an implementation may append an extension or create more than one file. Do not hard-code assumptions about one universal on-disk filename or open the backing files directly through `dbm`.

A shelf is appropriate for modest local key/value persistence with a clear single-process owner. It is not a relational database, a network service, or a concurrent multi-writer store. Its simplicity is useful when the operational constraints fit. If access must be coordinated across processes, users, or machines, select a storage system designed for that concurrency model.

### Mutable values require reassignment

When you retrieve a mutable value, such as a list or dictionary, you get a Python object. Changing that object does not automatically tell the shelf that it should write a new value. The ordinary safe pattern is to retrieve, modify, and assign the value back under its key. This explicit assignment is easy to review and avoids hidden persistence behavior.

The optional `writeback=True` changes the behavior by caching accessed entries and writing them back on `sync()` and `close()`. This permits a natural in-place update, but every accessed value may remain cached. A large number of reads can therefore increase memory use and make closing the shelf slow. The cache cannot tell which entries were modified, so it may write all accessed entries. Enable it only when the data volume and lifecycle make that tradeoff acceptable.

Always close the shelf. A `with shelve.open(...) as db:` block closes it when control leaves the block, including when an exception propagates. Explicit `close()` is also available. With `writeback=True`, closing flushes cached values as well, so predictable closure matters. A closed shelf rejects further operations.

### Security and operational boundaries

Because the default shelf serializer is pickle, opening a shelf from an untrusted source can run arbitrary code during deserialization. File permissions alone are not a complete trust argument if another user or process can replace the file. Keep the shelf in a protected application-owned location and control who can write there. Do not accept a shelf file from a user and open it as though it were a passive data document.

The shelf module does not support concurrent read/write access. Multiple simultaneous readers are safe according to the documentation, but when a program has the shelf open for writing, no other program should open it for reading or writing. Put ownership in a single process, serialize access with a well-understood operating-system mechanism, or choose another database. Do not assume that a Python lock inside one process coordinates separate processes.

DBM implementations have constraints. Stored objects should be fairly small, and rare key collisions may cause a database to refuse updates. Portability depends on available database modules. A shelf file from one environment may not behave identically everywhere. Backups and restore tests should include the actual runtime and DBM environment expected in production.

| Behavior | Default shelf | `writeback=True` |
|---|---|---|
| Mutable value changed after lookup | Reassign it to persist | Cached changes are written at sync or close |
| Memory use | Values are loaded as used | Accessed values remain cached |
| Close cost | Closes the backing mapping | May write all accessed entries first |
| Concurrent access limits | No concurrent read/write support | Same limitation |

### Match the format to the purpose

Use `pickle` directly when the application needs to serialize a specific object graph to a file or byte stream and manages the file lifecycle itself. Use `shelve` when a small local persistent mapping with string keys is the desired interface. Use SQLite when relational tables, transactions, indexed queries, and a documented concurrency model are needed. Use JSON or another explicit interchange format when data must be inspected or consumed by other languages. Each format has boundaries; convenience does not remove validation, access control, or backup requirements.

## Persist a fixture value and reopen the shelf

The calibration utility stores a plain dictionary of settings per instrument. It changes the selected setting and assigns the full updated dictionary back. Context-manager use ensures the underlying database is closed after the update.

```python
import shelve

with shelve.open("calibration_profiles") as profiles:
    current = profiles.get("spectrometer-12", {})
    current["last_reference"] = "reference-2026-11"
    current["tolerance"] = 0.02
    profiles["spectrometer-12"] = current

with shelve.open("calibration_profiles", flag="r") as profiles:
    print(profiles["spectrometer-12"]["tolerance"])
```

The first block opens a writable shelf using its normal create-or-open behavior. The value is read, modified, and assigned back, making persistence explicit. The second block requests read-only access and still closes the shelf reliably. The read-only flag does not make an untrusted database safe to deserialize: its contents still need to come from a trusted source.

A common error is to assume that retrieving a list and appending to it updates persistent storage:

```python
with shelve.open("calibration_profiles") as profiles:
    recent = profiles.get("spectrometer-12", {}).get("recent", [])
    recent.append("2026-12-13")
    profile = profiles.get("spectrometer-12", {})
    profile["recent"] = recent
    profiles["spectrometer-12"] = profile
```

The code writes the changed nested list back as part of the full profile assignment. Another approach is to construct a fresh value from the old value and assign once. This can make the mutation boundary clearer and reduces accidental partial state if validation fails. Keep values modest and validate their shape before using them.

If the team considers `writeback=True`, first estimate how many keys a typical run reads and how large their values become. The cache can grow with reads, not only updates. Measure close behavior with realistic data and ensure every control path reaches `close()` or exits its context manager. A short script that touches a handful of entries may behave differently from a long-lived service that scans every profile.

Deployment should enforce one writer. For example, a scheduled calibration job can own the shelf while interactive tools use an API provided by that job. If another tool must edit profiles, route edits through the owner or migrate to a database that supports the required access pattern. A process-local mutex does not protect against a second process. Document the shelf path, DBM environment, backup schedule, and restore procedure with the application.

## Persist a changed value by assigning it to its key

The [Python shelve example](https://docs.python.org/3/library/shelve.html#example) demonstrates reading an item, editing it, and reassigning it when writeback is disabled. The fixture uses a temporary local database created by the same run.

```python
import shelve
from pathlib import Path
from tempfile import TemporaryDirectory

with TemporaryDirectory() as work:
    path = str(Path(work) / "tickets")
    with shelve.open(path) as storage:
        storage["R14"] = ["open"]
        state = storage["R14"]
        state.append("reviewed")
        storage["R14"] = state
    with shelve.open(path, flag="r") as storage:
        assert storage["R14"] == ["open", "reviewed"]
        print(storage["R14"])
```

The reassignment stores the updated list explicitly under the original key. The second open tests persisted state rather than a live in-memory object. The backing store can use different implementations, so keep the complete temporary directory until the readback has finished. Shelf values use pickle internally and the documentation's trusted-input warning applies. This fixture creates and consumes only its own local data.

## Limit shelf use to files the application controls

- **Mutating a retrieved list and assuming it is saved.** Assign the modified value to the same shelf key.
- **Turning on writeback without measuring.** Account for memory growth and slower synchronization at close.
- **Opening one writable shelf from two programs.** Establish a single writer or use a storage design that supports the required concurrency.
- **Treating a read-only open as a security control.** The shelf still deserializes pickle-backed values; only trusted data may be loaded.
- **Assuming one filename or DBM format everywhere.** Treat the shelf name as a base path and test on the target platform.
- **Leaving closure to garbage collection.** Use a context manager or close explicitly.

## Trace shelf writes and checkpoints for the exam

- Identify a shelf as a persistent dictionary-like mapping with string keys and pickle-backed values by default.
- Explain why a mutated value usually needs reassignment when `writeback` is false.
- Compare default mutation behavior with the cache and close costs of `writeback=True`.
- Recognize that shelf files inherit pickle's untrusted-data risk.
- Apply the documented single-writer constraint when choosing a persistence method.

## Verify persistence after reopening

- `shelve` provides keyed persistence for Python values through a DBM-style database.
- String keys map to values serialized with pickle by default.
- Reassign changed mutable values unless deliberate writeback caching is enabled.
- Close shelves reliably and plan for a single writer.
- Use another format or database when portability, untrusted input, scale, or concurrent writes require it.
