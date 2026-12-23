---
id: pcpp1-l-040
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-5.2
lang: en
title: Process structured files and runtime settings
summary: Read CSV and XML safely, configure useful logging, and load INI settings with configparser.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/csv.html
  title: csv, file reading and writing
  checked: '2026-12-23'
  expect:
  - The csv module implements classes to read and write tabular data in CSV format
  - DictReader
- url: https://docs.python.org/3/library/xml.etree.elementtree.html
  title: xml.etree.ElementTree, the ElementTree XML API
  checked: '2026-12-23'
  expect:
  - XML tree and elements
  - Parsing XML
- url: https://docs.python.org/3/library/logging.html
  title: logging, logging facility for Python
  checked: '2026-12-23'
  expect:
  - Logger Objects
- url: https://docs.python.org/3/library/configparser.html
  title: configparser, configuration file parser
  checked: '2026-12-23'
  expect:
  - Supported INI File Structure
  - Supported Datatypes
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A batch report needs explicit input and logging settings

A regional maintenance firm receives daily device inventories as CSV and XML exports. A scheduled Python job normalizes the records, reads a service endpoint and retry limit from an INI file, and reports malformed input to an operations log. Recent runs have silently skipped rows because the CSV delimiter changed, while XML lookup code fails when an optional element is absent. The administrator needs explicit parsing rules and diagnostics that distinguish bad input from a failed job.

## CSV fields, INI conversion, and logging output

### CSV is a structured format, not a split string

CSV records represent rows and fields, but quoting and delimiters make plain string splitting unreliable. A field may contain a comma inside quotes or a line break. Use the `csv` module so the dialect rules are handled consistently. Open CSV text files with `newline=''`; this allows the module to manage newline handling correctly. Set an encoding such as UTF-8 when that is the data contract, and handle decoding errors as a distinct input problem.

`csv.reader` produces each row as a list of strings. `csv.DictReader` maps fields to values using a header row or explicit field names. Validate that required columns exist before processing records. Also validate each row’s values: CSV does not enforce numeric types, dates, or business constraints. Convert fields deliberately and catch `ValueError` around the conversion that can fail. Do not silently substitute zero for an invalid amount unless zero is genuinely the intended fallback.

A dialect captures settings such as delimiter, quote character, and quoting behavior. When a producer contract specifies a semicolon delimiter, configure it explicitly instead of guessing. Automatic sniffing can be useful for exploratory tools, but production ingestion should prefer a declared and tested format. A writer should use the same contract and the correct newline handling, especially on platforms that distinguish newline conventions.

### XML parsing and element structure

XML is hierarchical. ElementTree represents it as elements with tags, attributes, text, and children. `ElementTree.parse()` reads a document from a file and returns a tree, while `fromstring()` parses text that is already in memory. Use the operation that fits the input source, and catch parse errors at the input boundary so a malformed document produces a useful record or job failure.

A tree lookup can return `None` when an optional element is absent. Code should test for that before reading `.text` or attributes. XML text can also be absent or contain only whitespace. Normalize and validate it according to the schema rather than assuming every element has a value. For repeated children, iterate over the matching elements. For untrusted or very large input, review the security and resource characteristics of the chosen parser and avoid loading an unbounded document into memory without a limit.

Namespaces affect element names. A tag from a namespace is not necessarily equal to a bare string such as `device`. Inspect the document’s namespace URI and use ElementTree’s namespace mapping in path expressions. Stripping prefixes as a text trick can confuse two distinct namespaces and should not be used as a substitute for proper matching.

### INI configuration with configparser

`configparser.ConfigParser` reads sections and key-value pairs from INI-style files. Section names and option names are treated case-insensitively by default for option lookup, and values are initially strings. Use typed accessors such as `getint()` or `getboolean()` for values that have those meanings. A missing section or option raises an error unless a fallback is provided. Choose fallbacks only when they are safe and documented; required service endpoints should usually fail startup if absent rather than silently point to a wrong destination.

Keep configuration separate from code so operators can tune environment-specific settings without editing the program. However, the INI file is still input and can contain invalid values. Validate ranges, URLs, and allowed modes after reading it. Do not place credentials in a configuration file that is broadly readable. Use the deployment’s secret-management mechanism for secrets and ensure logs never print secret values.

### Logging as an operational interface

The `logging` module lets a program emit messages with severity levels. A module-level logger created with `logging.getLogger(__name__)` gives each module a useful name. Levels generally let operators filter by severity: `DEBUG` for detailed investigation, `INFO` for routine state transitions, `WARNING` for recoverable unexpected conditions, `ERROR` when an operation failed, and `CRITICAL` for severe failures. Configure handlers and formatting in the application entry point, rather than repeatedly configuring logging inside reusable libraries.

A log message should answer what happened and include useful context such as a batch identifier or source filename. It should not include passwords, access tokens, or unnecessarily complete personal records. Use exception logging such as `logger.exception()` inside an exception handler when a traceback is needed. Avoid writing the same exception at every layer, since duplicate tracebacks make incident review harder. A library should normally use a named logger and leave configuration to the calling application.

## Read configuration and run a reproducible extraction

This example reads a small INI file, parses a CSV inventory, checks an XML source document, and logs each rejected record. The example uses explicit names and validation so changes to the producer contract are visible.

```python
import configparser
import csv
import logging
import xml.etree.ElementTree as ET

config = configparser.ConfigParser()
loaded = config.read("maintenance.ini", encoding="utf-8")
if not loaded:
    raise FileNotFoundError("maintenance.ini could not be read")
endpoint = config.get("service", "endpoint")
retries = config.getint("service", "retries", fallback=3)
if not endpoint.startswith("https://") or not 1 <= retries <= 8:
    raise ValueError("service settings are outside the allowed range")

logging.basicConfig(level=logging.INFO,
                    format="%(asctime)s %(levelname)s %(name)s %(message)s")
logger = logging.getLogger(__name__)

with open("devices.csv", newline="", encoding="utf-8") as source:
    rows = csv.DictReader(source, delimiter=",")
    required = {"asset_id", "site"}
    if rows.fieldnames is None or not required.issubset(rows.fieldnames):
        raise ValueError("inventory CSV is missing required columns")
    for line_number, row in enumerate(rows, start=2):
        asset_id = (row.get("asset_id") or "").strip()
        site = (row.get("site") or "").strip()
        if not asset_id or not site:
            logger.warning("skipping incomplete CSV record at line %d", line_number)
            continue
        logger.info("validated asset %s for site %s", asset_id, site)

tree = ET.parse("device-detail.xml")
root = tree.getroot()
serial = root.findtext("serial")
if serial is None or not serial.strip():
    raise ValueError("XML document has no serial value")
```

A real program would send validated records to a database or API after parsing, with its own transaction and retry rules. This fragment keeps those side effects out of the parsing stage. That separation lets an operator determine whether a failure came from configuration, CSV validation, XML parsing, or the downstream operation. If `maintenance.ini` is missing, `read()` returns an empty list and the explicit check stops startup. A missing optional retry setting receives the documented fallback. A missing endpoint does not receive a made-up value, so `get()` reports the configuration error.

The CSV reader handles quoted fields and returns values as text. It does not infer a schema or guarantee that headers are unique. If duplicate or unexpected headers matter to the import, validate them before processing. The XML example uses `findtext()` for a direct child; a nested or namespaced format needs an appropriate path expression and namespace map. `findtext()` may return `None`, which is why the code checks before calling `.strip()`.

## Comparison

| Input or signal | Standard-library tool | Key behavior | Validation to add |
| --- | --- | --- | --- |
| Delimited rows | `csv.reader` or `DictReader` | Parses quoting and fields | Headers, required fields, types, row limits |
| Hierarchical data | `xml.etree.ElementTree` | Parses elements and relationships | Parse errors, optional values, namespaces, size |
| Runtime settings | `configparser` | Reads sections and string values | Required keys, typed conversion, allowed ranges |
| Operational events | `logging` | Routes leveled records to handlers | Redaction, context, useful severity, handler setup |

## Use a typed setting to filter a CSV report

The [configparser quick start](https://docs.python.org/3/library/configparser.html#quick-start) demonstrates retrieving a parsed setting with an explicit type. The [CSV DictReader example](https://docs.python.org/3/library/csv.html#csv.DictReader) maps header columns to values, and the [logging HOWTO](https://docs.python.org/3/howto/logging.html#logging-variable-data) demonstrates variable arguments in a log message. The fixture uses controlled in-memory text.

```python
import configparser
import csv
import io
import logging

settings = configparser.ConfigParser()
settings.read_string("[report]\nminimum=4\n")
minimum = settings.getint("report", "minimum")
records = csv.DictReader(io.StringIO("id,units\nR14,5\nR16,2\n"))
selected = [row["id"] for row in records if int(row["units"]) >= minimum]

messages = io.StringIO()
logger = logging.getLogger("report.fixture")
logger.setLevel(logging.INFO)
logger.addHandler(logging.StreamHandler(messages))
logger.propagate = False
logger.info("selected=%s", len(selected))

assert selected == ["R14"]
assert messages.getvalue().strip() == "selected=1"
print(selected)
```

The INI reader produces a typed threshold only when asked. CSV fields start as strings, so the selection also converts each units value. The log message records how many rows passed without printing their raw data. Check both the selected row IDs and the diagnostic count. For external files, document the encoding and data policy and test malformed quantities separately from valid values that intentionally fail the filter.

## Keep settings, data, and diagnostics distinguishable

- **Calling `split(',')` on CSV text.** Quoted values can contain delimiters. Use `csv` with the declared dialect.
- **Opening CSV without `newline=''`.** Let the CSV module handle newline conventions through the recommended file mode.
- **Assuming parsed CSV cells are typed.** Convert and validate each field explicitly.
- **Dereferencing a missing XML element.** Check for `None`, and handle empty text separately.
- **Ignoring XML namespaces.** Match expanded names with a namespace mapping instead of stripping prefixes.
- **Treating INI values as numbers or booleans automatically.** Use typed getters, then validate the resulting range.
- **Configuring logging in every library module.** Create named loggers in modules and configure handlers once in the application entry point.
- **Logging secrets to simplify debugging.** Record safe identifiers and error context while redacting sensitive values.

## Recognize structured I/O tools for the exam

- Choose `csv.reader` or `DictReader` for structured CSV and explain why ad hoc splitting is unsafe.
- Parse XML using ElementTree and handle absent elements, malformed input, and namespaces.
- Load INI sections with `ConfigParser`, convert values using typed getters, and validate them.
- Select logging levels and avoid duplicated setup in reusable modules.
- Separate parsing, validation, and side effects so failures can be reported precisely.

## Verify configuration values and actual report behavior

- CSV parsing must honor quoting and dialect rules; data still needs application-level validation.
- XML represents nested elements, and a requested element or text value may be absent.
- INI configuration values begin as strings, so convert and validate them deliberately.
- Logging provides named, leveled operational messages when configured at the application boundary.
- Treat every external file as input, enforce limits and schema rules, and keep secrets out of logs.
