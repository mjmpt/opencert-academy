---
id: otca-l-003
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-1.2
lang: en
title: Shared names for telemetry attributes
summary: Apply semantic conventions so teams can compare telemetry across services and instrumentation libraries.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/concepts/semantic-conventions/
  title: Semantic Conventions (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - common names for different kinds of operations and data
- url: https://opentelemetry.io/docs/specs/semconv/resource/
  title: Resource semantic conventions (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - Logical grouping of components
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional online retailer has three teams instrumenting checkout, inventory, and delivery services. Each team records the deployment name under a different key, so the incident dashboard cannot group errors by production release. The observability lead needs a consistent attribute vocabulary without forcing teams to share application code.
:::

## What you need to know

### Meaning before spelling

OpenTelemetry semantic conventions define commonly understood names and meanings for telemetry attributes and operations. They let a query, dashboard, or downstream processor interpret data consistently across instrumentation libraries and services. A key is useful because of the contract behind it, not just because its spelling looks familiar. If one team writes `http.method` and another writes `http.request.method`, a query must account for both unless the data is normalized.

Conventions cover multiple signals and entities. An attribute on a span can describe an HTTP operation. A resource attribute describes the entity producing telemetry, such as a service instance or host. A metric name and unit convey what is measured. A log record can carry attributes and context too. The conventions help data consumers compare observations, but they do not automatically add missing attributes or guarantee that every library implements every convention.

Treat the official semantic convention registry and specification pages as the source for exact names, value types, requirement levels, and stability status. Some conventions are stable, while others may be developmental or experimental. An instrumentation upgrade can therefore change names or behavior. Review migration guidance and schema compatibility before changing a shared pipeline. Do not infer that an attribute is required merely because an example contains it.

### Resources, scopes, and records

A resource identifies the telemetry-producing entity. For service telemetry, `service.name` is a key identity attribute and the SDK must provide a value, using a configured value or its documented default behavior. Teams commonly add deployment or instance identity where it helps distinguish replicas or environments. Keep values controlled: a resource attribute is repeated across many records, so uncontrolled values multiply the number of distinct groups in storage and queries.

Instrumentation scope identifies the library or component that emitted telemetry. It answers a different question from the resource. If a service uses a database instrumentation library, the resource still identifies the service while the scope identifies the instrumentation package. A span or metric can then carry operation details. Keeping these layers distinct makes it possible to ask both “which service produced this?” and “which instrumentation emitted it?”

Semantic conventions are not arbitrary labels that an administrator can rename without impact. They are shared interfaces between instrumenters and consumers. A custom business attribute is valid when no standard convention captures the meaning, but name it consistently and document its owner and value shape. Do not invent a custom name to avoid reading the standard. Conversely, do not force a business concept into a standard key whose meaning differs.

### Requirements and data handling

Convention pages identify whether an attribute is required, conditionally required, recommended, or opt-in for a signal. That language guides instrumentation behavior. It also helps reviewers decide whether absent data is a defect or an intentional choice. Requirement levels can differ by operation type and signal. Read the specific table for the relevant span, metric, or resource rather than relying on a general memory of the convention.

Standardized telemetry can still expose sensitive information. A convention’s existence does not make every value safe to collect. URLs, user identifiers, request headers, and database statements can contain personal or secret data. Apply data minimization, redaction, access control, and retention policy at the instrumentation and pipeline layers. High-cardinality values, such as raw request paths containing unique identifiers, can also make aggregation costly or ineffective. Prefer route templates for grouping when the instrumentation provides them.

Semantic conventions evolve with schema versions. A migration may rename an attribute, split a value, or change a requirement. During a transition, an application or collector can emit the new form while consumers temporarily accept both. Track the schema URL or version when available, test queries against representative data, and define a removal date for compatibility aliases. Avoid indefinitely writing both old and new names, which doubles confusion and can distort counts.

## How it works in practice

The retailer’s teams agree to use the standard service resource attribute for service identity and a controlled deployment environment value for environment grouping. For HTTP spans, they inspect the current convention page and use the standardized request method and route fields supported by their instrumentation. They do not put a raw customer identifier in the route value.

An administrator reviews a representative record before changing dashboards:

```text
Resource:
  service.name = "checkout"
  deployment.environment.name = "production"
Span:
  http.request.method = "POST"
  http.route = "/orders/{order_id}"
  http.response.status_code = 503
Instrumentation scope:
  name = "checkout-http-instrumentation"
```

The exact set of attributes depends on the instrumentation and current convention status. The administrator checks the official HTTP span table, confirms the names and required levels, and checks whether the chosen SDK supports the relevant release. Then the teams update dashboards to group on the shared resource identity and route template. They keep the old custom keys in a temporary compatibility query while older services roll forward.

The rollout proceeds in a controlled sequence. First, record current attribute keys and values from each service. Second, map each key to a standard convention only when the meanings match. Third, update one canary service and inspect emitted records for correct types and values. Fourth, verify that dashboards and alerts still return expected counts. Fifth, roll out to the other services and remove aliases only after the retention window no longer contains old-only records.

For example, `service` might have been used as a resource key by one team. If it means the logical deployed service, map it to `service.name`. If it instead means an internal team name, it is not equivalent and should remain a separately named organization attribute. A rename based only on similar words corrupts analysis. A schema mapping needs semantic review, not a bulk text replacement.

The same method applies when a vendor agent or library emits a legacy attribute. Prefer supported configuration or an upgrade path over permanent downstream rewriting. If a collector transform is necessary, document the source key, target key, collision behavior, and removal condition. Keep a test record containing both old and new shapes. That test catches accidental loss during future instrumentation or collector upgrades.

### Comparison table

| Data location | What it identifies | Example use |
|---|---|---|
| Resource attributes | The entity producing telemetry | Group service instances by `service.name` |
| Instrumentation scope | The library or component emitting data | Identify instrumentation source during upgrades |
| Span or log attributes | Details of one operation or record | Filter HTTP requests by method or route |
| Custom attributes | Domain-specific information without a matching convention | Record a documented business workflow category |

:::predict Two service groups have different names but share a deployment identifier. What should you inspect before declaring that two services have different reliability?
Compare the emitted resource identity and configuration paths. A naming inconsistency can split one population in a backend; preserve genuine scope distinctions and verify the corrected grouping.
:::

### Worked case: repair a misleading service identity

A platform team sees two apparent checkout services in its telemetry backend. One has a high error rate and the other looks healthy. The incident channel suggests a partial outage, but a release engineer suspects inconsistent resource attributes. Three explanations remain: separate deployments are behaving differently, one service is emitting duplicate telemetry, or the service identity is changing between instrumentation paths.

The team compares resource attributes on records from both groups. The service name differs only in capitalization and one group is missing the deployment environment. Their instrumentation scope names are also different, which first appears to support separate producers. The team then compares stable deployment identifiers and confirms both groups came from the same rollout and instance set. A release diff shows that one instrumentation path sets service identity from a configuration value while another uses a default. The differing labels split one population in the backend.

The fix is to define the service identity once at process configuration and apply it consistently to both paths. The team preserves the distinction between resource attributes, which describe the emitting entity, and instrumentation scope, which identifies the instrumentation source. It does not merge every differing field: the scope difference remains useful and accurately describes two instrumentation libraries. After a controlled restart, new records share the intended resource identity, while the existing scope values remain distinct. The apparent error-rate split disappears when the query groups the same service population.

Before changing a name, check whether it is part of an established semantic convention and whether downstream dashboards, alerts, or service maps use it. A spelling fix can alter grouping and create an apparent reset in historical series. Record the old and new identity, the rollout boundary, and any dashboard query changes. Attribute consistency improves comparability, but it cannot repair missing records or incorrect instrumentation. Validate the emitted resource values at the source and verify how the backend groups them. The diagnostic conclusion is that inconsistent identity caused a misleading view, not that the underlying errors were imaginary.

:::warning Common pitfalls
- **Treating a familiar key as equivalent.** Check the documented meaning and value type before mapping a custom name to a standard one.
- **Putting instance details in every span.** Use resource identity for producer-level facts and operation attributes for request-level facts.
- **Assuming the convention creates data.** Verify that the instrumentation emits the attribute and that the SDK version supports it.
- **Collecting every available value.** Review privacy, retention, access, and cardinality before capturing headers, identifiers, or raw paths.
- **Changing names without migration.** Support old and new data deliberately, test consumer queries, and set a date to remove compatibility handling.
- **Ignoring stability status.** Check current stability and migration notes before depending on an evolving convention.
:::

:::exam-lens Exam focus
- Explain why shared semantic names make telemetry interoperable.
- Distinguish resource identity from instrumentation scope and operation attributes.
- Select a standard convention only when its documented meaning matches the data.
- Use requirement level and stability information to guide instrumentation decisions.
- Recognize that conventions do not replace privacy and cardinality controls.
:::

## Summary

- Semantic conventions provide shared names and meanings for telemetry data.
- Resources describe producers, scopes describe instrumentation, and record attributes describe signals or operations.
- Verify exact names, types, requirement levels, and stability in the current specification.
- Custom attributes are appropriate when no standard convention represents the business meaning.
- Plan schema transitions and protect sensitive or high-cardinality values.
