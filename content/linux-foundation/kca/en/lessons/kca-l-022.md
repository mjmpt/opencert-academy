---
id: kca-l-022
exam: kca
exam_version: Current public KCA domains and competencies; no outline revision date stated
objective_ids:
- kca-5.5
lang: en
title: Use variables and Kubernetes API data
summary: Build policy context from admission fields and narrowly scoped Kubernetes API calls.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/policy-types/cluster-policy/variables/
  title: ClusterPolicy Variables
  checked: '2026-12-13'
  expect:
  - Variables make policies smarter and reusable
  - Variables are stored as JSON
  - JMESPath
- url: https://kyverno.io/docs/policy-types/cluster-policy/external-data-sources/
  title: ClusterPolicy External Data Sources
  checked: '2026-12-13'
  expect:
  - API calls
  - urlPath
  - jmesPath
- url: https://kyverno.io/docs/policy-types/cluster-policy/jmespath/
  title: ClusterPolicy JMESPath
  checked: '2026-12-13'
  expect:
  - JMESPath
  - filters
  - JSON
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
A SaaS operator has a namespace label that records the owning service tier. A policy must compare each incoming Pod's requested memory with a limit stored in a central ConfigMap, and a second rule must reject a new Service when the namespace already has too many public load balancers. The platform administrator wants reusable policy data, a safe Kubernetes API lookup, and clear behavior when the source data is absent or stale.
:::

## What you need to know

### Variables provide data to a rule

Kyverno variables let a rule refer to fields in the admission request, policy definition, inline context, ConfigMaps, Kubernetes API responses, image registries, or supported service calls. Values are represented as JSON, and JMESPath selects or transforms the data. In many legacy `ClusterPolicy` locations, a variable reference is written with double braces, such as `{{request.object.metadata.namespace}}`. The exact syntax varies by field and policy API, so follow the relevant reference page for the installed release.

Admission request data describes the object being submitted and the requesting identity. It is not necessarily available during background scans of existing resources. A policy using request-only fields may need background scanning disabled, depending on the policy and variable. Rules are matched before their context is evaluated, then preconditions are checked, and then the mutation, validation, generation, or other rule body runs. Variables are not supported in every location. In the legacy schema, matching and exclusion selectors must be simple enough to choose rules before context processing.

Inline context variables are declared under a rule's `context`. They can hold literal values or derive a value from a request field. If one context variable references another, define the source first because context entries are evaluated in order. A default can handle an unresolved value, but a default should represent a deliberate safe behavior, not conceal a failed lookup.

### API calls enrich context from Kubernetes

A context entry with `apiCall` can query the Kubernetes API server. `urlPath` supplies the API path, and `jmesPath` can extract a compact value from the returned JSON into the named context variable. The API server call uses Kyverno's service identity and is subject to its RBAC permissions. A successful policy therefore depends on both correct request construction and authorization to read the target resource.

A `GET` request is the normal pattern for reading inventory. Kyverno also documents `POST` calls for APIs such as SubjectAccessReview, where the request body contains structured data. Keep API lookups narrow. Listing every Pod in a large cluster for each admission request can add latency and API load. Scope the path to the relevant namespace or resource and extract only the field needed for the decision.

Service calls use a distinct service configuration rather than the Kubernetes API `urlPath`. A call to an external service has network, TLS, response-format, and authentication considerations. The documentation for the selected release describes supported authentication behavior. Do not assume an API server call and an arbitrary HTTP call have identical trust or access controls.

### JMESPath selects values from JSON

A response such as a list of Services is JSON. JMESPath can filter that list and calculate a count. For a namespaced list response, `items` is the array. A projection or filter can keep only objects with the relevant field, then `length(@)` counts the result. Inspect the raw response and test the expression with representative empty and populated data; a valid expression can still return null if the expected key is absent.

### Availability and authorization are part of policy design

An API-backed rule has a dependency on the Kubernetes API server and the Kyverno controller's permissions. If a call fails, the rule may fail to evaluate rather than behaving like an empty list. Define what safe behavior means for the protected resource, check the installed Kyverno failure behavior, and test with denied RBAC as well as a successful response. Do not grant broad cluster-admin rights just to make a policy work. Grant the narrow read permissions needed for the API resources and namespaces queried.

Admission requests happen on the write path. An expensive call can slow deployments, and a failing dependency can affect availability. Prefer data already present in the admission object or a carefully maintained ConfigMap when that is enough. Use API calls when the policy truly requires current cluster state. If the requirement can tolerate bounded staleness and applies across many policies, examine the documented global context caching feature for the installed version rather than repeating an expensive call per rule.

## How it works in practice

The platform team needs a count of public LoadBalancer Services in the namespace of an incoming Service. It uses the admission namespace to build a namespace-scoped URL, then filters the API response. The example illustrates legacy `ClusterPolicy` context syntax. Confirm the installed version's CRD and JMESPath behavior before use.

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: limit-public-services
spec:
  background: false
  validationFailureAction: Enforce
  rules:
    - name: cap-loadbalancers
      match:
        any:
          - resources:
              kinds:
                - Service
              operations:
                - CREATE
      context:
        - name: loadBalancerCount
          apiCall:
            urlPath: "/api/v1/namespaces/{{request.namespace}}/services"
            jmesPath: "items[?spec.type == 'LoadBalancer'] | length(@)"
      preconditions:
        all:
          - key: "{{request.object.spec.type}}"
            operator: Equals
            value: LoadBalancer
      validate:
        message: "Namespace already has the allowed number of public services."
        deny:
          conditions:
            any:
              - key: "{{loadBalancerCount}}"
                operator: GreaterThanOrEquals
                value: 2
```

The administrator first tests the API path outside admission with a read-only account, confirms the exact JSON shape, and evaluates the JMESPath expression against an empty list and a list containing two LoadBalancer Services. They then verify the Kyverno controller's permissions. The production version should scope permissions and policy matching consistently. A broad cluster-wide `list services` permission would not be justified by this namespace-scoped lookup unless another documented rule requires it.

Next, they test policy behavior in an isolated namespace: create one LoadBalancer Service, create a second, then attempt a third. The rule's precondition means ordinary ClusterIP Services do not invoke the count-based denial. The administrator also tests an absent namespace value, an API permission error, and a timeout. If the selected release's behavior does not match the operational requirement, they revise the failure strategy before rollout rather than silently treating lookup errors as zero.

A ConfigMap lookup is better for stable policy settings such as a per-team threshold. The ConfigMap content is read dynamically when the policy is evaluated, so updates affect later evaluations. For example, a rule may load a ConfigMap named `service-limits` and reference `limits.data.maxLoadBalancers`. Protect that ConfigMap with RBAC and change review. If the policy reads a threshold from a ConfigMap and counts live Services through an API call, document both dependencies so incident responders know which source to inspect.

| Data source | Good fit | Freshness and cost | Access to review |
|---|---|---|---|
| Admission request | Fields on the object being admitted | Current for the request, no extra lookup | Webhook request data |
| Inline variable | Fixed policy value or derived request field | Evaluated with the rule | Policy definition |
| ConfigMap | Centrally managed configuration | Read during evaluation | Kyverno read access and ConfigMap changes |
| Kubernetes API call | Current cluster inventory or authorization result | Extra request on admission path | Kyverno RBAC and API availability |
| External service call | Data owned by another service | Network and service dependency | URL, TLS, credentials, response contract |

:::predict At 09:14 the `services` API call returns HTTP 403 for namespace `checkout`; the request is a third LoadBalancer Service. The JMESPath expression returns zero only when given an empty `items` array. The policy currently defaults every lookup error to zero. What should the administrator conclude, and what is the safe next check?
A 403 is an authorization failure, not evidence that the namespace has zero LoadBalancer Services. Do not let the rule interpret the failed lookup as an empty result. Check the Kyverno service account permissions for the narrow namespaced Service read, inspect controller logs for the denied request, and test the exact API path using an authorized read-only identity. Then define and verify the policy behavior for lookup failure before changing enforcement. Preserve the request evidence and compare the result with a successful response shape.
:::

:::warning Common pitfalls
- **Using a request variable in a background scan.** Request identity may not exist for stored objects. Check background behavior and disable it when required.
- **Putting variables in match selectors.** Legacy matching happens before context substitution. Use supported fields or a precondition instead.
- **Forgetting RBAC for API lookups.** A correct JMESPath query still fails when Kyverno cannot read the resource.
- **Counting the wrong JSON field.** Confirm the API response shape and test the query with zero and multiple matches.
- **Calling a cluster-wide list for a namespaced decision.** Use the narrowest path and permissions that meet the requirement.
- **Defaulting lookup errors to a permissive value.** Distinguish a missing optional field from an unavailable or unauthorized data source.
:::

:::exam-lens Exam focus
- Identify the source of a variable and the rule stages where it can be evaluated.
- Read a context `apiCall` and explain the purpose of `urlPath`, `jmesPath`, and the variable name.
- Determine the RBAC and availability dependencies introduced by an API lookup.
- Choose between request data, a ConfigMap, and an API call based on freshness and scope.
:::

## Summary

- Variables expose request, policy, and external JSON data to Kyverno rules.
- Context entries can use Kubernetes API calls and JMESPath to derive values.
- Kyverno's permissions and API availability affect whether an API-backed rule can evaluate.
- Keep queries narrow to reduce admission latency and unnecessary access.
- Test expressions against real response shapes, including empty results and failures.
- Use safe defaults only when the missing-data behavior is intentional.
