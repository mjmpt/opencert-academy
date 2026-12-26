---
id: ccnaauto-l-1.5
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-1.5]
title: "Organize automation code with functions, classes, and modules"
summary: "An engineer's inventory script has grown into one file that logs in to controllers, parses device records, calculates changes, and writes reports."
scenario: "An engineer's inventory script has grown into one file that logs in to controllers, parses device records, calculates changes, and writes reports. A second engineer needs to reuse the parsing logic without copying the entire script."
sources:
  - url: https://developer.cisco.com/docs/nx-os/languages-and-environments/
    title: "Languages and Environments, Open NX-OS"
    checked: 2026-12-19
    expect: ["modularity supports using commands like pip", "Support for object-oriented constructs"]
  - url: https://developer.cisco.com/docs/catalyst-center/devices/
    title: "Devices, Cisco Catalyst Center API"
    checked: 2026-12-19
    expect: ["coding without creating functions", "final code with functions"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An engineer's inventory script has grown into one file that logs in to controllers, parses device records, calculates changes, and writes reports. A second engineer needs to reuse the parsing logic without copying the entire script. The team needs boundaries that make each responsibility understandable and allow it to test the change logic without making network calls.
:::

## What you need to know
### Functions give a name to a unit of work
A function groups statements that perform a task and can accept inputs and return a result. Good functions have a clear purpose, a small interface, and predictable behavior. A function that converts an API record into a normalized device object is easier to test than a large workflow that fetches the record, converts it, calculates a configuration, and sends that configuration to a device.

Use parameters for values a function needs and return values for results callers need. Avoid relying on hidden global state. A function should not unexpectedly read a credential from a file, make a network request, and write a report when its name suggests that it only validates a record. Hidden side effects make reuse and testing harder because a caller cannot see all the work from the function signature.

Functions also reduce duplication. If the same validation rule is copied into several scripts, the copies can drift. Moving the rule into one function gives each caller the same behavior and one place to update. Do not split every two lines into a new function. A boundary is useful when it names a meaningful operation, isolates a decision, or removes repeated logic.

### Classes model state and related behavior
A class defines a type of object with data and operations that belong together. An object created from the class can hold state, such as a device identifier and its management address, and expose methods that act on that state. This is useful when several operations share the same validated data or when a library presents resources as objects.

For example, a `Device` object might carry a hostname and a list of interfaces. A method could render a human-readable summary. The class should not automatically apply a configuration just because an object was created. Keep destructive or remote side effects explicit so a caller can see when a change is sent.

Classes are not required for every automation task. A small script that reads records and calls a few pure functions can be clearer without a class hierarchy. Excessive inheritance creates dependencies that are difficult to follow. Use a class when state and related behavior form a useful concept, not simply because the language supports object-oriented code.

### Modules separate files and provide namespaces
A module is a Python file that can define functions, classes, and constants for use elsewhere. Importing a module lets another file reuse those definitions without duplicating them. Modules also create namespaces. A caller can use `inventory.parse_record` and `report.render_summary` to show where related functionality lives.

Keep a module focused. A module named `api_client` should contain API connection and request behavior, while `inventory` can handle normalized records. Put shared constants where their purpose is clear. Avoid a `utils` module that becomes a home for unrelated code because nobody knows where a new function belongs.

Package boundaries help larger projects group modules. Python import behavior depends on the project layout and runtime environment, so test the same invocation pattern used by the automation job. A script that works only when launched from the author's current directory may fail in a scheduler or CI pipeline. Keep credentials and machine-specific settings outside reusable modules and inject them from the execution environment.

| Construct | Groups | Useful when | Common risk |
| --- | --- | --- | --- |
| Function | Inputs, statements, and a result | Naming a decision or reusable operation | Hidden state or side effects obscure behavior |
| Class | State and related methods | A resource has identity and operations over time | Unneeded inheritance or implicit actions |
| Module | Functions, classes, and constants in a file | Separating responsibilities and defining a namespace | Unfocused files and fragile import assumptions |

These constructs work at different levels. A function can be a method on a class. A module can define several related classes and functions. A class can call a function from another module. Choose a boundary based on the responsibility and how other code will use it.

## How it works in practice
Start by separating record validation from retrieval and report generation. The function can receive a parsed dictionary and return a normalized record. The caller can decide where the data came from and what to do with a validation error.

```python
def parse_device_record(raw):
    hostname = raw.get("hostname")
    management_ip = raw.get("management_ip")
    if not isinstance(hostname, str) or not hostname.strip():
        raise ValueError("hostname must be a non-empty string")
    if not isinstance(management_ip, str):
        raise ValueError("management_ip must be a string")
    return {"hostname": hostname.strip(), "management_ip": management_ip}
```

Place this function in `inventory.py`. Another module can import it and use it with a fixture or with data returned by an API client:

```python
from inventory import parse_device_record

raw = {"hostname": "edge-07", "management_ip": "192.0.2.7"}
device = parse_device_record(raw)
print(device["hostname"])
```

The function has no network dependency, so a unit test can give it valid and invalid dictionaries. A separate `api_client.py` can retrieve data, and a `report.py` can format the result. The main script coordinates the workflow and makes side effects visible. This separation also makes it possible to review whether a proposed change is based on the correct record before a deploy function is called.

If the domain grows, a class may be useful for validated device state:

```python
class Device:
    def __init__(self, hostname, management_ip):
        self.hostname = hostname
        self.management_ip = management_ip

    def summary(self):
        return f"{self.hostname} at {self.management_ip}"
```

Keep validation in the constructor or a clearly named factory if every `Device` instance must meet the same contract. Do not hide controller login or configuration deployment in `__init__`. Creating an object should not surprise the caller by changing a network device. A method such as `apply_change` makes the side effect more visible and easier to guard with approval.

Before moving code between files, run the script from the project root and from the actual job entry point. Confirm that imports resolve, required packages exist in the chosen environment, and module names do not collide with standard library modules. Keep a small test that imports the public function used by the job. Refactoring is complete when callers use the shared implementation and the old duplicate logic is removed.

:::warning Common pitfalls
- Making a function do retrieval, parsing, decisions, deployment, and reporting. Separate responsibilities so tests can isolate decisions.
- Returning different types for the same result depending on the input. Define and document the function's output contract.
- Using global mutable state for credentials or current device. Pass required values explicitly or use a controlled configuration object.
- Creating a class for every data structure. Prefer a simple dictionary or function when no stateful behavior needs a class.
- Putting unrelated code into a generic module. Name modules for one responsibility and keep imports understandable.
- Testing imports only from the author's working directory. Exercise the same entry point and environment used by the scheduler or CI.
:::

:::exam-lens Exam focus
- Distinguish functions, classes, and modules by the code and state they organize.
- Recognize when a function improves reuse and testability by isolating a decision.
- Explain how a module provides a reusable namespace across files.
- Identify risks from hidden side effects, shared global state, and unnecessary class hierarchies.
:::

:::predict The inventory script's parser works on a saved controller response, but importing the module also opens a controller session and fails in an offline unit test; what code boundary should be changed?
Keep parsing in a function or module that accepts the saved record as input, and move controller connection creation behind an explicit workflow boundary. Importing reusable parsing code should not cause network side effects. This separation allows deterministic tests and reuse without copying the whole script.
:::

```oca-lab
{
  "id": "ccnaauto-1-5-inventory-module-boundary",
  "title": "Choose a safe code boundary for inventory parsing",
  "type": "branch",
  "start": "failure",
  "nodes": {
    "failure": {
      "prompt": "A test imports `inventory.py` with a saved record for switch sw-22, but import immediately attempts a controller login. What should the engineer inspect first?",
      "choices": [
        {
          "label": "Add a longer timeout to the unit test controller login",
          "verdict": "avoid",
          "outcome": "The test remains coupled to network availability.",
          "explain": "A timeout does not remove the import-time side effect. Offline tests should exercise parsing from the saved input without opening a session."
        },
        {
          "label": "Find top-level connection calls and identify the parser's inputs and outputs",
          "verdict": "best",
          "outcome": "The network side effect and reusable transformation boundary are identified.",
          "explain": "The observed failure occurs during import, before the parser test runs. Locating connection creation clarifies which behavior belongs in the orchestration layer.",
          "next": "design"
        }
      ]
    },
    "design": {
      "prompt": "The parser only needs the saved device record and returns a normalized object. Where should that responsibility live?",
      "choices": [
        {
          "label": "Keep parsing inside the login routine and duplicate it in each report",
          "verdict": "avoid",
          "outcome": "The same logic becomes harder to test and maintain.",
          "explain": "Copying parser logic across reports allows behavior to drift. It also leaves unit tests dependent on a workflow that performs network access."
        },
        {
          "label": "Put the pure transformation in a reusable module and call it from an explicit collection workflow",
          "verdict": "best",
          "outcome": "Parsing can be tested independently and the workflow owns connectivity.",
          "explain": "The module boundary follows the data transformation. The orchestration code can collect records, invoke the parser, and handle connection errors separately."
        }
      ]
    }
  }
}
```

## Summary
- Functions name reusable operations and can make decisions easy to test.
- Classes group state with behavior when a domain concept benefits from both.
- Modules separate related definitions and provide namespaces for imports.
- Keep network side effects explicit and separate from parsing or policy logic.
- Test imports through the same job entry point used in the target environment.
