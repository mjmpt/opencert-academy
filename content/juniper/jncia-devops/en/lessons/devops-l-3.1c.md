---
id: devops-l-3.1c
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-3.1]
lang: en
title: "Use YAML for PyEZ table definitions and inventory"
summary: "Distinguish human-edited inventory from PyEZ YAML tables and validate both before automation uses them."
scenario: "An engineer adds a PyEZ Table definition and device inventory to the same repository, but confuses their YAML structures."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-tables-config-defining.html
    title: "Define Junos PyEZ Configuration Tables"
    checked: 2026-12-19
    expect: ["Tables are formatted using YAML", "Configuration scope"]
  - url: https://networking-training.hpe.com/content/user_activity_info.aspx?id=14321
    title: "Automation and DevOps, Associate certification overview"
    checked: 2026-12-19
    expect: ["Data Serialization", "YAML"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An automation engineer adds a YAML file for a Junos PyEZ configuration Table, then copies a device list into the same folder. A teammate assumes both files follow the same schema and changes indentation to make them look alike. The Table stops retrieving the intended configuration, while the inventory still parses but assigns an interface to the wrong router. You need to explain that YAML is a serialization format, while the application defines the meaning and structure of each file.
:::

## What you need to know

### YAML provides a readable data representation

YAML represents mappings, sequences, and scalar values using indentation and punctuation. It can be convenient for human-edited nested data because keys and values are visible without many braces. Indentation defines the nesting, so changing spaces can change which values belong to a record. A parser can accept a syntactically valid file even when the structure does not match the application that consumes it.

YAML is not a schema. The same file can be interpreted differently by different programs. A PyEZ Table definition uses YAML fields such as the table name, retrieval or configuration scope, and views. A device inventory uses fields such as hostname, management address, and site. The common serialization format does not make these structures interchangeable.

### PyEZ configuration Tables use YAML definitions

Junos PyEZ configuration Tables are formatted using YAML. A Table can extract specific configuration data or define structured resources for configuration. A Table definition specifies the configuration scope with `get` or `set`. The associated View describes how fields map to elements. This definition is not the same as a device inventory, even though both may be written in YAML.

The Table schema controls what the PyEZ code selects or configures. A typo in the `get` scope or View field can produce no data or the wrong data. A `set` Table can retrieve and configure, while a `get` Table is limited to retrieval. Review the Table file according to its own schema and test it against a representative device before using it broadly.

### Inventory has a different contract

An inventory file tells a job which devices and values to use. It should have its own schema, required keys, and validation rules. For example, the job may require a unique device name, a management address, a site group, and a list of interface records. Validate the structure before opening a device session. Reject duplicate targets, missing addresses, or unexpected fields that indicate a likely typo.

Keep the inventory distinct from the Table definition in both purpose and review. A Table error can change the data retrieved from each device. An inventory error can select the wrong device. Both errors can occur in a valid YAML document. The reviewer should inspect the parsed structure or a rendered plan rather than relying only on the appearance of the source file.

| YAML file type | Consumer | Example contents | Primary validation |
|---|---|---|---|
| PyEZ Table definition | PyEZ Table loader | Scope, key fields, and View mappings | Table schema and data selection on a device |
| Device inventory | Automation job | Device identity, address, and target groups | Required fields, uniqueness, and approved scope |
| Change variables | Template renderer | Interface names and descriptions | Types, allowed values, and rendered configuration |
| JSNAPy test file | JSNAPy | Test names, commands, XPath, and test operators | Supported file structure and matching response data |

### Validate the parsed shape

YAML parsers can interpret certain plain scalars as numbers or Booleans. If a value must remain exact text, quote it and validate its type after parsing. Device names, circuit identifiers, and interface descriptions are often identifiers or literal text, even when they contain digits. Do not rely on an editor's syntax coloring as proof that the parser produced the intended value.

Use a separate validation step for each file contract. A PyEZ Table can be loaded in a small read-only tool and checked for expected fields. Inventory can be checked for a fixed set of required keys and duplicate names. Template variables can be validated against device facts before rendering. JSNAPy files can be run on a lab target and inspected for test results. One generic YAML parse check is not enough for all these uses.

## How it works in practice

Here is a small inventory for a reporting job. The keys belong to this example application. A PyEZ Table definition goes in its own file.

```yaml
targets:
  - host: edge-01.example.net
    interfaces:
      - ge-0/0/7
      - ge-0/0/8
  - host: edge-02.example.net
    interfaces:
      - ge-0/0/1
```

Count two devices and three device-interface pairs. Change the last entry to `interfaces: ge-0/0/1` and parse the file again. YAML still accepts the document, but a loop over the scalar string can return individual characters. The job should reject that record before opening any sessions.

Keep the Table definition, inventory, and change variables in separate files with names that describe their purpose. Before a report run, the job parses inventory and validates target fields. A developer independently loads the Table and confirms that its `get` scope retrieves only the desired configuration data. A test device provides a known configuration so the returned fields can be compared with the device's direct output.

For a change run, the job selects approved devices from inventory, validates each interface value, and passes those values to a template. The Table file remains responsible for structured configuration scope; it is not dynamically overwritten with inventory content. The rendered plan lists device name, interface, and proposed value. An operator checks that plan before device sessions open.

If the Table returns no entries, investigate the Table definition and device schema. If the inventory parser returns the wrong site group, investigate indentation and inventory validation. If the template renders unexpected configuration, inspect its variable dictionary and template. Keeping the files separate narrows the likely cause and makes each change easier to review.

:::warning Common pitfalls
- Assuming two YAML files share a schema because they share a format. Validate each for its own consumer.
- Changing indentation without checking the parsed nesting. Render or validate the object structure.
- Using a `set` Table when the application should retrieve data only. Understand the Table scope.
- Treating valid YAML syntax as proof that the selected devices are approved.
- Passing inventory values directly into a template without type and semantic checks.
:::

## Case evidence and diagnosis

A useful review treats each YAML file as a contract with its consumer. In a reported failure, the inventory parser returns two devices and the Table loader returns no configuration rows. One explanation is indentation that moved the inventory interface list under the wrong host. Another is that the Table's `get` scope or View mapping does not match the device response. Both files may parse without error. Compare the parsed inventory object with the approved device list, then test the Table independently against a known read-only response. This ordering avoids changing a Table to compensate for a target selection error. It also avoids changing inventory because a retrieval mapping is wrong. Where a Table uses `set` scope, review it with additional care because the definition can participate in configuration work. Do not infer safety from a filename or folder. Enforce separate schemas and filenames, and validate the expected top-level keys for each consumer. Show a rendered plan before opening sessions, and include the Table name and target device in diagnostic output. A valid YAML parser result proves only that the serialization can be read. The consumer-specific checks establish whether it means the intended thing. Keep changes small, compare before and after results on one lab device, and retain the evidence that supports moving to a wider read or change run.

:::predict A PyEZ Table returns zero rows on a pilot router, but the parsed inventory matches the approved host and interface list exactly. The Table definition uses a `get` scope and its YAML parses cleanly. Should the operator edit inventory indentation first?
No. The evidence points to the Table retrieval scope or View mapping, because inventory selection has already matched the approved target and a `get` Table controls retrieval. Compare the definition with the router's read-only response and adjust only the mismatched mapping, then rerun the pilot.
:::

:::exam-lens Exam focus
- Recognize YAML as a serialization format used for PyEZ Table definitions.
- Distinguish a Table definition, inventory, template variables, and JSNAPy test file by their roles.
- Explain why syntax validation does not replace schema validation.
- Identify `get` and `set` as different configuration scopes for PyEZ Tables.
:::

## Summary

- YAML provides structure but does not define the meaning of a file by itself.
- PyEZ Table definitions, inventories, template variables, and JSNAPy tests have separate schemas.
- Validate parsed structure, values, and operational meaning before connecting to devices.
- A `get` Table retrieves data; a `set` Table can retrieve and configure resources.
- Separate file roles so reviews and troubleshooting can identify the source of an error.
