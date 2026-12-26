---
id: devops-l-4.1j
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-4.1]
lang: en
title: "Select a PyEZ configuration data format"
summary: "Choose text, set commands, XML, JSON, or Jinja2 input and make the parser format explicit."
scenario: "An automation job loads configuration from different sources and needs to avoid format detection errors."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-program-configuration-data-loading.html
    title: "Use Junos PyEZ Config Utility to Configure Junos Devices"
    checked: 2026-12-19
    expect: ["ASCII text, Junos XML elements", "JSON"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/concept/junos-pyez-configuration-process-and-data-formats.html
    title: "Use Junos PyEZ to Configure Junos Devices"
    checked: 2026-12-19
    expect: ["structured and unstructured configuration changes", "Jinja2 Templates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A network team receives configuration snippets from three sources. One file uses Junos `set` commands, another service sends JSON, and a local template produces text. A PyEZ job tries to load each file with the same format setting. The first file works, while the other two fail or produce an unexpected candidate. You need to identify the supported formats and decide how to make format handling explicit.
:::

## What you need to know

### PyEZ accepts several configuration representations

The Config utility can load configuration data as strings, files, XML objects, or Jinja2 template objects. Supported data formats include ASCII text, Junos XML elements, Junos `set` commands, and JSON. These formats represent configuration content differently, but they can all describe device changes. The input source and serialization format are separate choices: a local file can contain text or JSON, and a string can contain another supported format.

The caller should know which format it is loading. If the file extension identifies the format, PyEZ can use that information. If the extension does not indicate the format, include an explicit format parameter. Juniper documents XML as the default format when none is specified. A JSON string that is treated as XML can fail even though the JSON itself is valid.

### Understand each format's role

ASCII text can contain configuration statements in a supported Junos syntax. `set` commands are compact and can be convenient for reviewed, narrow changes. Junos XML elements represent configuration in a structured XML hierarchy; XML input must use the expected top-level configuration element. JSON represents configuration data as objects and arrays. Jinja2 templates generate supported configuration data from reusable structure and variable values.

Format selection should not be confused with change scope. A text file can contain a broad configuration. A JSON object can contain a narrow change. A template can generate a large or small result. Inspect the content and candidate diff to understand what will change. The parser needs the correct format, while the operator still needs to confirm scope and intent.

| Representation | Typical source | Format consideration |
|---|---|---|
| ASCII text | Local snippet or string | Identify whether content is text or `set` syntax |
| Junos `set` commands | Reviewed command list | Use the `set` format; some overwrite or update modes do not support it |
| Junos XML | XML file or object | Include the required top-level `<configuration>` element |
| JSON | API response or JSON file | Use JSON format and verify the Junos release supports it |
| Jinja2 template | Template file or object | Provide the template path and its variable dictionary |

### Make file and method inputs agree

The `load()` method can reference a local file, template, or data object. File extensions may identify the format. When they do not, specify the format explicitly. For a Jinja2 template file, use `template_path` and provide `template_vars`. For an already loaded Jinja2 Template object, use the `template` parameter. Do not mix the two parameter forms.

The file name should reflect the representation, but naming is not sufficient. A file called `config.json` can still contain invalid JSON or a different structure than the task requires. Parse and validate the content before connecting to devices. If input comes from a service, validate its type and schema before mapping it to configuration data.

### Check platform support and load options

Juniper documents that devices running Junos OS Release 16.1R1 or later support loading configuration data in JSON format. A fleet may contain different releases, so verify support for each target group. A format accepted by one router may not be accepted by another. Report an unsupported format as a device capability issue rather than changing the file silently.

The supported load options can have restrictions. Juniper notes that `set` command format cannot be used when the `overwrite` or `update` parameter is set to `True`. Do not combine options without checking their compatibility. Test the chosen format and load mode on a lab target before using it in a broad change.

## How it works in practice

For three sources, normalize data before opening a device session. Parse the JSON response with a JSON parser. Validate the text file and identify whether it contains `set` statements or hierarchical text. Render the Jinja2 template locally with validated variables. Each source produces an explicit format marker so the load step does not guess.

```python
with Device(host=target, user=automation_user) as dev:
    with Config(dev, mode="exclusive") as cu:
        cu.load(path="interfaces.set", format="set", merge=True)
        print(cu.diff())
```

This example shows explicit `set` format and a merge load. The production job must check whether its chosen options are supported together, inspect the candidate diff, and proceed only after approval. For JSON, specify JSON format and confirm that the target Junos release supports it. For a template, pass the path and variables, then inspect the rendered candidate rather than assuming variable substitution produced the intended statements.

If the load fails, classify whether the error is a syntax error, format mismatch, unsupported option, permission denial, or platform capability issue. Correct the input or method. Do not switch to a broad format or privileged account merely to bypass an unexplained error.

Keep one format per input artifact and identify it in the job configuration. This makes review and troubleshooting easier because operators do not need to infer how a mixed file should be parsed. If an API returns JSON but the device load expects Junos configuration JSON, validate that the response has the right schema before using it. API response JSON and configuration JSON may both use braces, but their fields and meaning can differ.

For a template, retain the variable input used for rendering along with the template revision. Re-rendering the same inputs should produce the same candidate data. If a template variable changes after review, regenerate the diff and review the new output before commit. This ties the selected format to a reproducible change plan.

:::warning Common pitfalls
- Assuming every file loads as text. Use the actual format or identify it explicitly.
- Omitting the XML top-level configuration element when the XML input requires it.
- Passing a Jinja2 Template object through `template_path`. Use the parameter matching the object type.
- Combining `set` format with unsupported overwrite or update options.
- Assuming JSON configuration works on every release without checking platform support.
:::

:::exam-lens Exam focus
- Identify data sources and formats accepted by the PyEZ Config utility.
- Explain when a format parameter is needed.
- Recognize the distinct inputs for Jinja2 template files and objects.
- Identify compatibility constraints between formats, load options, and Junos releases.
:::

:::predict A reviewed change file contains Junos `set` statements, while an API payload is JSON and a third input is rendered by Jinja2 into text configuration. The loader currently sets `format="xml"` for every input. What should the engineer change before loading?
Select an explicit format that matches each actual representation, and validate the rendered template output before loading it. Use the documented PyEZ format value for set commands, JSON, and text or template output as appropriate. Do not label JSON or set syntax as XML. Inspect the candidate configuration after load so a parser success is not mistaken for the intended configuration effect.
:::

```oca-lab
{
  "id": "jncia-devops-41j-format-triage",
  "type": "branch",
  "title": "Match PyEZ input formats",
  "prompt": "Inspect each source representation before loading the candidate configuration.",
  "start": "set-file",
  "nodes": {
    "set-file": {
      "prompt": "The approved file contains lines beginning with `set system services`. Which format should the loader use?",
      "choices": [
        {
          "label": "Set the PyEZ load format to `set` and inspect the resulting candidate before proceeding.",
          "next": "rendered-output",
          "verdict": "best",
          "outcome": "The declared format matches the file syntax",
          "explain": "The input is Junos set command text. Declaring that representation lets the loader parse the intended hierarchy before the operator reviews the candidate."
        },
        {
          "label": "Keep the XML format because the destination device stores configuration as XML internally.",
          "verdict": "avoid",
          "outcome": "The loader is told to parse a representation the file does not use",
          "explain": "The device’s internal representation does not change the syntax of this input file. The format option must describe the supplied data."
        }
      ]
    },
    "rendered-output": {
      "prompt": "A Jinja2 template renders to text configuration, but the loader reports a parse error when the source is labeled JSON. What is the corrective step?",
      "choices": [
        {
          "label": "Keep the JSON label and add braces around the rendered text so the parser can infer the template variables.",
          "verdict": "avoid",
          "outcome": "Template output is still not JSON merely because braces were added",
          "explain": "The rendered configuration must be checked as the actual output. Wrapping unrelated text does not convert it into valid JSON or correct its meaning."
        },
        {
          "label": "Render the template, inspect the result, and load it using the documented text format for that output.",
          "verdict": "best",
          "outcome": "The parser receives the format produced by the template",
          "explain": "Jinja2 generates content; it is not itself the final data format. Inspecting the rendered text and declaring its real format makes the load behavior reviewable."
        }
      ]
    }
  },
  "trademark": "Illustrative Junos configuration exercise. Juniper and Junos are trademarks of Juniper Networks, Inc. OpenCert Academy is not affiliated with or endorsed by Juniper Networks."
}
```

## Summary

- PyEZ Config accepts strings, files, XML objects, and Jinja2 template objects.
- Supported formats include text, Junos XML, `set` commands, and JSON.
- File extensions can signal a format; otherwise specify it explicitly.
- Template files need a path and variable dictionary, while template objects use a different parameter.
- Check Junos release and load-option compatibility, then inspect the candidate diff.
