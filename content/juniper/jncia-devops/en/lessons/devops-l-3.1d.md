---
id: devops-l-3.1d
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-3.1]
lang: en
title: "Normalize YAML and JSON inputs before a Junos job"
summary: "Translate different serialized inputs into one validated internal model before generating device operations."
scenario: "An automation job receives YAML from engineers and JSON from a controller but must apply the same validation rules."
origin: ai-draft
sources:
  - url: https://networking-training.hpe.com/content/user_activity_info.aspx?id=14321
    title: "Automation and DevOps, Associate certification overview"
    checked: 2026-12-19
    expect: ["Data Serialization", "YAML", "JavaScript Object Notation (JSON)"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-program-configuration-data-loading.html
    title: "Use Junos PyEZ Config Utility to Configure Junos Devices"
    checked: 2026-12-19
    expect: ["configuration data as strings, files, XML objects", "JSON"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A network team receives change requests in YAML files from engineers and a controller sends JSON for automated jobs. Both sources describe device names, interfaces, and descriptions. The existing job has one code path for each format, and the checks differ. A blank description is rejected in YAML but accepted in JSON. The team needs a common model so both sources receive the same validation before a Junos device is contacted.
:::

## What you need to know

### Serialization format and application model are separate

YAML and JSON are serialization formats. They describe data in text so it can be stored, transmitted, and reconstructed by software. YAML uses indentation and supports comments. JSON uses objects, arrays, strings, numbers, Boolean values, and null. Neither format defines what a field means to the network job.

An application model defines the fields and constraints that the task expects. For example, a device change record may require a unique device identifier, a list of interface objects, and a non-empty description string. YAML and JSON can both represent this model. A valid document in either format can still violate the model by omitting a key or supplying the wrong type.

### Parse, normalize, validate, then act

Use the same sequence for both inputs. First parse the source format. Then map values into one internal representation. Validate required keys, value types, uniqueness, allowed device scope, and semantic constraints. Only after these steps should the job create a plan or open a device session.

Normalization can account for documented format differences, such as a YAML file with comments or an API envelope that contains the actual list under a `data` key. It should not guess at misspelled field names or silently substitute missing values. If an input does not match the contract, reject it with a useful message that points to the source record.

### Version the schema and source data

As an API or inventory format evolves, the job needs to know which schema version produced the input. A new producer may add an optional field, rename a key, or change a value from a string to an array. Without versioning, the automation may process incompatible data as though it were unchanged.

Define what the job does with unknown keys. A strict change-file schema can reject unknown fields because they often indicate a typo. An API consumer may need to tolerate optional fields that are irrelevant to the task. This decision should be explicit. Preserve unknown data only when doing so is safe and does not change the device operation.

| Pipeline stage | Input | Output | Example failure |
|---|---|---|---|
| Parse | YAML or JSON text | Language values | Unbalanced bracket or invalid indentation |
| Normalize | Parsed source structure | Common internal object | Expected payload envelope is absent |
| Validate | Common object | Approved task model | Duplicate device or missing interface |
| Plan | Validated model and device state | Proposed operations | Target is outside approved scope |
| Execute | Approved plan | Device request and result | Permission or RPC error |
| Verify | Device state and intended model | Per-target outcome | Observed value differs from target |

### Keep serialization at system boundaries

Use YAML where a human needs to maintain a readable file. Use JSON where a service API already exchanges JSON. Do not convert formats repeatedly inside the business logic. Parse once, normalize once, then use the internal model for plan generation, device operations, and reporting.

When generating output, use a serializer for the target format. Hand-built JSON can break when a string contains a quote or newline. Hand-built YAML can change meaning if indentation is wrong. After serialization, validate the result against the expected schema before another service consumes it.

## How it works in practice

The YAML parser reads an engineer's request and the JSON parser reads the controller response. Both map to a common object containing `device_id`, `interfaces`, and `description`. Validation confirms that device identifiers are unique, each interface name is a string in the approved inventory, and each description is non-empty text. A failure stops before the job opens a Junos session.

The planner reads current device facts and generates an operation list. An operator reviews target devices and candidate values. The PyEZ layer receives the validated model and loads a narrow configuration snippet. It does not need to know whether the original request came from YAML or JSON. After application, the job reads back active configuration and emits a report in the format expected by the controller.

If the controller changes its JSON envelope, the parser adapter is updated and tested. If the team changes the device model, the shared validation and tests are updated. The same plan and execution logic continues using one internal representation. This reduces the chance that the YAML path and JSON path produce different device changes for equivalent inputs.

Keep the raw source available with its provenance when the change record requires traceability, but do not pass it directly into a device operation after parsing. The normalized model is the boundary between external data and Junos configuration logic. That boundary makes it easier to review what the job accepted and to test the same operation with fixtures from each source. If a record is rejected, report the source file or API record identifier and the field that failed validation.

The normalized object should contain only values the task actually needs. Avoid carrying an entire controller response into a template because it might include irrelevant or sensitive fields. A narrow model limits the data that can influence the candidate configuration. It also simplifies approval: the rendered plan shows only devices, interfaces, and values that the change owner intended to review.

:::warning Common pitfalls
- Applying different validation rules to YAML and JSON because they use separate code paths.
- Treating valid serialization syntax as proof that the input matches the job schema.
- Silently accepting unknown or misspelled keys in a change request.
- Converting formats repeatedly throughout the device workflow.
- Generating output with manual string concatenation instead of a serializer.
:::

:::exam-lens Exam focus
- Recognize YAML and JSON as serialization formats, not application schemas.
- Explain why parsing and validation are separate stages.
- Identify normalization as the step that maps different formats to one model.
- Connect validated serialization data to Junos PyEZ configuration input.
:::

### Case review: resolve competing explanations

Two change records reach the job before the maintenance window. YAML for edge-03 contains an empty description. JSON for the same target contains null. The YAML adapter rejects the first value, while the JSON adapter converts null to the text “None.” That difference points to inconsistent normalization, not a trustworthy distinction between formats. Both records violate the shared model because the field requires non-empty text. A team member suggests null may mean “leave unchanged.” That is plausible only if the producer contract says so. Check the schema version and field definition. Without a documented rule, reject both before opening a device session. With a documented partial-update rule, normalize null to absence and apply that rule consistently. Preserve provenance for the rejected record, report the exact field, and do not infer intended device state from syntax.

:::predict Which record should reach planning when the description is empty text in YAML and null in JSON, and the contract defines no null-as-omission rule?
Neither. Both fail the common model validation. Reject the empty string and the undefined null value with field-specific reasons before device access.
:::

## Summary

- YAML and JSON can represent equivalent task data but use different syntax.
- A schema defines required fields, types, and operational constraints.
- Parse and normalize input before applying shared validation.
- Keep serialization at system boundaries and use one internal model.
- Validate generated output and verify the resulting Junos state.
