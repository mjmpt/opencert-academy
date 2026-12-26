---
id: encor-l-6.3
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-6.3]
lang: en
title: "YANG data modeling: principles and benefits for network automation"
summary: "YANG models data structure separately from XML or JSON encoding. Modules and namespaces organize reusable definitions without collisions. List keys and typed leaves constrain valid configuration instances. Schema validation rejects malformed values before device logic runs. Standard and native models trade portability against platform coverage."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc7950.txt
    title: "RFC 7950, The YANG 1.1 Data Modeling Language (IETF)"
    checked: 2026-12-10
    expect: ["YANG 1.1"]
  - url: https://www.rfc-editor.org/rfc/rfc6241.txt
    title: "RFC 6241, Network Configuration Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Network Configuration Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Three automation tools configure the same routers through three different text scrapes. Each tool breaks after a software upgrade changes an interface name or a prompt. The platform team proposes YANG models exposed through NETCONF and RESTCONF so clients address modeled data instead of terminal screens. The engineer must explain what a data modeling language contributes, how modules and identities organize a model and why validation improves when syntax comes from a schema.
:::

## What you need to know

### YANG describes data structure independent of encoding

YANG is a data modeling language for configuration and state data used by network management protocols. A YANG module describes a tree of containers, lists, leafs and leaf lists, with types, mandatory rules, defaults and validation constraints. The same model can be encoded in XML for NETCONF or JSON for RESTCONF because the model describes data rather than wire format. That separation is the central principle students must state. CLI screen scraping depends on human text layout. Model driven management depends on named nodes in a schema. An interface list defined by a name key exists in the model whether the encoding carries XML tags or JSON members. Exam stems signal model driven management with module names, namespaces and datastore paths. The correct descriptive answer names structure, constraints and encoding independence. A claim that YANG is a programming language or an encryption protocol confuses the layer. YANG describes what data means. NETCONF and RESTCONF transport operations on that data. The device validates instances against the model

### Modules, identities and groupings organize models

YANG modules bundle related definitions for an area such as interfaces, routing or system services. A module declares its namespace and prefix so other modules can import and reuse definitions without name collisions. Identities provide extensible enumerations where implementations can add values under a shared base type, such as interface types. Groupings define reusable sets of leaves that several lists can apply consistently. Augment statements extend a model tree from another module in defined places, which is how platform specific features attach to standard nodes. Exam reading at blueprint level stays descriptive: students recognize module, list key, leaf type and identity concepts in fragments. A list key leaf identifies each entry, such as interface name in an interface list. A leaf with a union or enumerated type restricts values. Those constraints explain why a model driven API can reject an invalid interface type before device logic runs. Naming the organizing concept in a stem answer is usually the scored point

### Validation and tooling benefits follow from schema

Schema driven validation is the practical benefit automation teams feel first. Clients can generate code from models, validate payloads offline and discover available leaves without reverse engineering device output. Protocol operations gain predictable error reporting against model paths. Toolchains can compare intended configuration with modeled running state in a structured diff. Versioning through module revisions and deviation statements records where a device implements a subset or variation of a standard model. Those benefits explain the migration away from screen scraping after upgrades. The exam may present a benefit list and ask students to select correct statements. Correct benefits stay at modeling and validation level: consistent data structure, protocol independence, machine readable discovery and schema validation. Inflated claims such as guaranteed forwarding correctness after a valid model edit exceed what a schema can promise. A valid instance can still describe a wrong operational intent. YANG ensures the request is well formed against the model. The engineer remains responsible for choosing correct values

### Standard models and native models coexist

IETF standard models cover common functions such as interfaces, system and routing adjacencies. Vendor native models expose platform specific features that standard models do not yet describe. Automation design often prefers standard models for portability and uses native models where a required feature exists only there. Exam stems signal that choice with module names containing ietf or vendor identifiers. The descriptive principle is portability against coverage tradeoff. A standard interface model travels across vendors with common leaves. A native model may expose queueing or platform counters that the standard model omits. Deviations record unsupported nodes so clients do not assume identical coverage everywhere. Students should avoid absolutist answers that standard models cover everything or that native models are always preferable. The blueprint asks for high level principles and benefits, so the scored answer contrasts TEXT scraping fragility with modeled structure and validation. Naming standard and native scope with one tradeoff sentence satisfies that level without deep schema design detail

## How it works in practice

The interface model fragment below shows a list keyed by name with typed leaves. The same structure appears as XML in NETCONF operations and as JSON members in RESTCONF requests.

```text
module example-interfaces {
  namespace "urn:example:interfaces";
  prefix ex;
  import ietf-interfaces { prefix if; }
  identity link-type {
    base if:interface-type;
  }
  identity ethernet-csmacd { base link-type; }
  augment "/if:interfaces/if:interface" {
    leaf description {
      type string;
    }
    leaf mtu {
      type uint16 {
        range "68 .. 9216";
      }
      default 1500;
    }
  }
}
```

The fragment demonstrates the modeling ideas at reading level. The module declares a namespace and imports the standard interfaces module. The identity hierarchy extends an interface type base with a specific ethernet identity. The augment adds description and mtu leaves to the standard interface list, with an integer range constraint and a default value stated in the schema. A RESTCONF payload that sets mtu outside the stated range can be rejected against the model before device application logic evaluates the change. That validation outcome is a schema benefit, not a transport property.

The automation team then generates client stubs from the interface model and standard modules, replacing screen scrapes in the three tools. Upgrade breakage shifts from prompt text changes to explicit module revision handling, which the team can test against a lab device. The documented tradeoff remains visible in the design record: standard leaves for common interface work, native leaves only where a platform feature has no standard equivalent. That scoped adoption matches the principle level the objective expects

### Comparison

| YANG concept | Role in reading a model | Benefit it enables |
| --- | --- | --- |
| Module and namespace | Bundles definitions under a unique name | Imports without collisions across vendors |
| List key leaf | Identifies each entry in a list | Addressing one interface among many |
| Identity hierarchy | Extensible type values under a base identity | Standard type with device specific additions |
| Range and default | Constraints and fallback values in schema | Validation before configuration is applied |

:::warning Common pitfalls
- Calling YANG a transport protocol instead of the modeling language NETCONF and RESTCONF use.
- Expecting a schema valid payload to guarantee correct operational intent.
- Addressing list entries without the key leaf that identifies each interface.
- Assuming standard modules cover every platform feature that native models expose.
- Scraping CLI output after a model path exists and reintroducing upgrade fragility.
:::

:::exam-lens Exam focus
- Define YANG as a schema for configuration and state independent of encoding.
- Recognize modules, namespaces, lists, keys, identities and augment concepts.
- Name benefits: validation, discovery, tooling generation and protocol independence.
- Contrast standard model portability with native model platform coverage.
:::

:::predict A change review shows a NETCONF payload with a leaf named `admin-status`, but the team cannot tell its allowed values or parent container from the payload alone. What evidence should the engineer consult?
Consult the applicable YANG module and revision. It defines the schema hierarchy, data types, constraints and permitted values for the leaf.
:::

## Summary

- YANG models data structure separately from XML or JSON encoding.
- Modules and namespaces organize reusable definitions without collisions.
- List keys and typed leaves constrain valid configuration instances.
- Schema validation rejects malformed values before device logic runs.
- Standard and native models trade portability against platform coverage.
