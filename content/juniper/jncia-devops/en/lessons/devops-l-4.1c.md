---
id: devops-l-4.1c
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-4.1]
lang: en
title: "Render Junos configuration with Jinja2 and PyEZ"
summary: "Separate reusable configuration structure from per-device values, then inspect rendered output before applying it."
scenario: "An operations team needs to apply the same interface policy to several Junos devices with different port lists."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-program-configuration-data-loading.html
    title: "Use Junos PyEZ Config Utility to Configure Junos Devices"
    checked: 2026-12-19
    expect: ["Junos PyEZ supports using Jinja2 templates", "template_vars"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/concept/junos-pyez-configuration-process-and-data-formats.html
    title: "Use Junos PyEZ to Configure Junos Devices"
    checked: 2026-12-19
    expect: ["structured configuration changes", "Jinja2 Templates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A provider is standardizing interface descriptions and protocol membership across several Junos routers. The desired configuration shape is the same, but the interface list and description differ by device. Copying and editing a separate configuration file for each router has caused inconsistent statements. An engineer proposes a Jinja2 template rendered by Junos PyEZ. You must explain how the template and its variables work, and where to review the resulting configuration before committing it.
:::

## What you need to know

### A template separates structure from values

Jinja2 is a template engine for Python. A template contains reusable text and expressions. At render time, the program supplies variable values, and the engine produces configuration text. Junos PyEZ supports loading configuration data as strings, files, XML objects, or Jinja2 template objects. For a template file, the `Config.load()` method can use `template_path` and `template_vars` to identify the template and provide a dictionary of values.

This separation is useful when several devices share a configuration pattern. The template describes the structure. The input data describes the values for a particular site or device. A list can drive repeated interface statements. This reduces copy-and-paste drift, but it does not guarantee that the input values are correct or that the rendered result is safe.

### Choose the configuration format deliberately

PyEZ supports configuration data in ASCII text, Junos XML, Junos `set` commands, and JSON. When using a template, choose a supported output format and specify it when the file extension does not make the format clear. Juniper documents XML as the default format when none is specified. Explicit format selection makes the code easier to review and prevents a template from being interpreted differently than intended.

Junos PyEZ offers structured and unstructured ways to configure devices. Tables and Views can define limited structured resources and constrain which statements an application can set. The `Config` utility can load broader configuration data in supported formats. For a narrow repeated resource, a structured method can constrain the operation. For a configuration snippet built from a template, `Config` can load the rendered text. The method should match the scope and risk of the change.

| Method | Configuration scope | Useful when |
|---|---|---|
| Table and View | Limited to defined statements | The application needs a bounded resource model |
| Config utility | Broad configuration data | A reviewed snippet or template drives the change |
| Hand-edited per-device files | Separate file for each target | A small exception needs explicit review |
| Jinja2 template and variables | Shared structure with target-specific values | Many devices follow the same approved pattern |

### Validate inputs and rendered output

Template variables should be validated before rendering. Check that required keys exist, lists contain valid interface identifiers, and values use the expected types. A missing variable can produce incomplete output. An unexpected value can generate a syntactically valid but unintended configuration. Validate against an inventory or source of truth where possible.

After rendering, inspect the result before loading it. Confirm the target hierarchy, number of generated statements, and exact values. A loop over three interfaces should create exactly three intended blocks. A template that renders an empty list may produce no configuration, while an overly broad loop may repeat statements unexpectedly. Unit-test representative data combinations and retain rendered examples with tests.

Templates also need clear ownership. Keep the template beside its schema and sample input, and track revisions with the automation code. Review a template diff just as carefully as a Python diff because a single changed loop or conditional can affect every device. Avoid hidden behavior that selects targets or changes hierarchy based on loosely typed input. Put the decision in validated data or explicit code so another engineer can trace why a statement was rendered.

Escaping and quoting deserve attention. A description can contain characters that have special meaning in the generated configuration format. Validate the allowed character set or use an appropriate rendering approach so a value cannot accidentally close a quoted string or introduce another statement. Do not rely on comments in the template as validation. The final rendered configuration is what the device receives, so test the exact text that will be loaded.

There should be a clear boundary between rendering and applying. A local render step can be deterministic and tested without network access. The device connection step should receive only the reviewed output. If a render changes after review because inputs changed, treat it as a new plan and review it again. The operator should be able to reproduce the same output from the recorded template version and input data.

Loading a configuration into the candidate does not mean it should be committed immediately. Inspect the diff, validate the candidate, and use the approved commit process. If there is no difference, do not create an unnecessary commit. If the diff includes unrelated changes, discard or correct the candidate instead of proceeding.

## How it works in practice

Suppose each site provides a list of access interfaces and a standard description. The program validates the list, renders a template, and then loads the rendered output in a controlled PyEZ configuration session. Conceptually, the template might contain a loop:

```jinja2
interfaces {
{% for port in access_ports %}
  {{ port.name }} {
    description "{{ port.description }}";
  }
{% endfor %}
}
```

The Python code supplies an `access_ports` list through `template_vars`. The actual configuration format must be selected correctly. Before any device session, render locally and inspect the output for the intended number of interface blocks. Validate values so a quote or newline in a description cannot create unexpected syntax.

In the change window, open the target device session, enter the appropriate configuration mode, load the reviewed template data, and inspect the candidate diff. Apply only if the diff matches the approved plan. Commit through the authorized process, then read back the affected interface configuration. Report the result for every device and keep the input data, rendered output, diff, and verification together.

If the rendered data contains a statement that is not part of the ticket, do not edit the live candidate by hand and continue. Correct the source template or input, render again, and produce a fresh diff. This keeps the reviewed artifact aligned with the actual configuration. When a device rejects the candidate, preserve the error and rendered input for diagnosis, but redact sensitive values before sharing the record.

:::warning Common pitfalls
- Treating a Jinja template as configuration that is safe before rendering. Inspect generated output.
- Omitting `template_vars` or required values. Validate data before creating a device session.
- Relying on an implicit file format. Specify the format when it is not indicated clearly.
- Loading a broad unstructured snippet for a narrow resource that could use a constrained model.
- Committing immediately after `load()`. Review and validate the candidate diff first.
:::

:::exam-lens Exam focus
- Explain Jinja2 as a way to generate configuration from templates and variables.
- Identify `template_path` and `template_vars` as PyEZ inputs for a template file.
- Compare structured Tables and Views with broader Config utility changes.
- Recognize the need to inspect rendered data and candidate changes before commit.
:::

### Case review: resolve competing explanations

A template rollout on agg-04 renders correct descriptions for two interfaces but also includes ge-0/0/7, which the ticket excludes. The template loop rendered every supplied entry, and the inventory list came from an older site export. A syntax review would not catch this scope error. Stop before loading. Compare each rendered target with the approved list and record the input revision. A competing explanation is that the template itself has a broad loop or an unintended default list. Render a one-interface fixture, then compare that controlled output with the production variable set. If the fixture is correct but production adds the port, inspect input selection and provenance. If both include it, fix the template boundary. Render again and inspect the complete candidate diff. Template, variables, rendered text, and diff are distinct review artifacts and should refer to the same change revision. Correct rendering does not authorize an out-of-scope target.

:::predict Rendered output includes an interface excluded by the ticket, although the template syntax is valid. What should happen before load?
Stop and compare the rendered targets with the approved list. Trace the extra value to template or input data, correct it, then render and review the complete output again.
:::

```oca-lab
{
  "id": "devops-l-4.1c-branch",
  "type": "branch",
  "title": "Rendered-scope review",
  "prompt": "A valid Jinja2 render contains an interface excluded by the change ticket. Trace the mismatch before loading configuration.",
  "start": "render",
  "nodes": {
    "render": {
      "prompt": "The output includes ge-0/0/7, which the approved target list excludes. What happens next?",
      "choices": [
        {
          "label": "Load the candidate and rely on commit validation to remove unauthorized scope.",
          "verdict": "avoid",
          "outcome": "Scope mismatch remains",
          "explain": "Syntax validation does not establish ticket scope. Stop before load."
        },
        {
          "label": "Compare rendered targets with the ticket and trace the extra value to template or input data.",
          "verdict": "best",
          "outcome": "Mismatch source investigation begins",
          "explain": "The rendered output exceeds approved scope. Identify provenance, correct, and render again.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A one-interface fixture renders correctly, but production data adds the excluded port. What is the best conclusion?",
      "choices": [
        {
          "label": "Investigate production input selection and provenance, then review a fresh complete render.",
          "verdict": "best",
          "outcome": "Input path identified",
          "explain": "The controlled fixture narrows the likely cause to production data or its selection."
        },
        {
          "label": "Replace the template with manually assembled commands for each device.",
          "verdict": "avoid",
          "outcome": "Reproducible template retained",
          "explain": "The fixture shows the template can render the intended shape. Investigate the production data boundary."
        }
      ]
    }
  }
}
```

## Summary

- Templates reuse configuration structure while variables supply device-specific values.
- PyEZ can load Jinja2 templates through its Config utility.
- Choose the format and configuration method deliberately.
- Validate variables, rendered output, and candidate diff before applying a change.
- Verify the resulting device state after commit.
