---
id: encor-l-6.4
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-6.4]
lang: en
title: "Catalyst Center APIs for inventory, templates and assurance automation"
summary: "Catalyst Center APIs expose inventory, template and assurance resources over HTTPS. Tokens authenticate API calls with expiry and role based authorization. Pagination discipline prevents silent truncation of large collections. Reporting identities receive read roles rather than deployment rights. Resource, method and provenance statements make integrations auditable."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc8040.txt
    title: "RFC 8040, RESTCONF Protocol (IETF)"
    checked: 2026-12-10
    expect: ["RESTCONF"]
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
An operations team wants a weekly compliance report without logging in to nine hundred switches. The data already exists in Cisco Catalyst Center inventory, template results and assurance health views. The team builds a read mostly integration that lists devices, fetches compliance state and exports issue summaries to a ticketing system. The engineer must describe the API resource families, authentication tokens and pagination behavior that make the integration reliable.
:::

## What you need to know

### Controller APIs expose managed resources by URI

Catalyst Center APIs are REST style HTTPS interfaces that expose controller resources such as devices, sites, templates, compliance state, wireless data and assurance issues. A request path names the resource collection, query parameters filter results and HTTP methods state the operation intent. JSON payloads carry device identifiers, management addresses, roles and state values. The exam expects students to describe API use at resource level rather than memorize endpoint catalogs. Inventory endpoints answer which devices exist and how they are classified. Template endpoints support deployment workflows and deployment status reads. Assurance endpoints expose health and issue data for monitoring integrations. Versioned paths and vendor media conventions can appear in production documentation. Reading a request therefore starts with resource identity and method. A GET on a device collection reads inventory. A POST to a deployment resource starts a workflow. Confusing a read collection with an action endpoint is the structural error these questions test

### Token authentication separates controller login from API calls

Catalyst Center API access commonly begins with an authentication request that exchanges controller credentials for a token presented in subsequent headers. Token expiry then forces renewal during long integrations. Role based authorization on the controller decides which API operations a token identity may perform, so a reporting integration receives read oriented roles rather than template deployment rights. TLS validation protects credentials and tokens in transit under the REST security principles from earlier lessons. Exam stems signal token behavior with expiry errors mid report, unauthorized deployment attempts from a reporting account or successful reads after renewal. The corrective pattern is runtime token acquisition, short storage of secrets, renewal before expiry and least privilege controller accounts. Hardcoding a token in a spreadsheet export script recreates the leaked secret problem from the REST lesson at controller scale. Naming token lifecycle and role scope is the expected descriptive answer

### Pagination and filtering keep large inventories usable

Controller collections can contain thousands of devices, clients and issues. APIs therefore support query filters and paginated responses with limits and offsets or cursor style progression depending on endpoint design. A report that requests one unbounded collection may receive a truncated first page and silently miss devices at the end of the estate. Reliable integrations page until an empty or final page signal appears, filter by site or role server side where supported and record the query parameters in the report provenance. Exam scenarios embed the fault as a compliance report covering only the first page of switches after an estate expansion doubled device count. The fix is client pagination discipline rather than controller tuning. Timestamps and version fields in responses also matter when a report joins inventory data with assurance data captured at different times. Stating query time and filters beside exported results prevents false joins during incident review. Those habits separate API consumers from API readers

### Read integrations and write workflows carry different risk

A read mostly integration that lists devices and exports compliance state poses availability and confidentiality risk if tokens leak. A write integration that deploys templates or provisions devices poses change risk at estate scale. Exam descriptive answers should state which risk family the scenario belongs to before naming endpoints. Template deployment through APIs still follows controller safeguards: preview, pilot scopes, success and failure reporting per device and rollback through template correction. Assurance reads support monitoring without device change risk beyond token scope. The objective asks students to describe APIs for Catalyst Center and SD-WAN Manager, so resource families and safe operating patterns are the target knowledge. Deep endpoint memorization fades across releases, while resource, token, pagination and risk principles transfer across versions. Anchoring answers in those principles produces correct responses even when a stem presents a new endpoint name

## How it works in practice

The weekly report obtains a token, pages through the device inventory and reads compliance summaries. The HTTP fragments below show the request pattern without production secrets.

```text
POST /dna/system/api/v1/auth/token HTTP/1.1
Host: catalyst-center.example.net
Authorization: Basic dashboard-user-example

HTTP/1.1 200 OK
{"Token": "example-token-value", "expiry": "..."}

GET /dna/intent/api/v1/network-device?limit=100&offset=0 HTTP/1.1
Host: catalyst-center.example.net
X-Auth-Token: example-token-value
Accept: application/json

HTTP/1.1 200 OK
{"response": [{"id": "dev-001", "hostname": "SW12", "role": "ACCESS"}], "version": "1.0"}
```

The exchange demonstrates the integration lifecycle. The authentication request returns a token with expiry information, and the inventory request presents that token while filtering through paginated parameters. The response wraps device records in a response object with a version field, which the client parses before exporting rows. Advancing the offset until the device collection is exhausted produces a complete report whose provenance records token identity, query filters and collection time. A later expiry error during the overnight run is handled by renewal logic rather than by alerting operators to paste a fresh token manually.

The write path is deliberately absent from this integration. Template deployment stays in controller workflows operated by network engineers with change approval, while the reporting token holds read oriented controller roles. That separation limits blast radius if the reporting script is compromised. The design record states resource families used, token lifecycle, pagination rule and role scope in four lines, which is the descriptive completeness the objective expects from students

### Comparison

| API concern | Correct pattern | Fault signature |
| --- | --- | --- |
| Authentication | Runtime token request with renewal before expiry | Report dies mid run on expiry errors |
| Authorization | Least privilege role for the integration purpose | Read report account can deploy templates |
| Pagination | Page until collection exhaustion with filters recorded | Report covers first page only after growth |
| Resource intent | Method and path match read or workflow purpose | GET collection treated as a deployment action |

:::warning Common pitfalls
- Hardcoding a controller token in a reporting script shared across the team.
- Reading only the first inventory page and publishing an incomplete compliance report.
- Granting template deployment rights to a read only reporting identity.
- Treating a controller API resource as a device RESTCONF YANG path.
- Joining inventory and assurance exports without recording query time and filters.
:::

:::exam-lens Exam focus
- Describe Catalyst Center resource families: devices, templates, compliance and assurance.
- Explain token acquisition, expiry renewal and least privilege controller roles.
- Page large collections completely and record filters with exported evidence.
- Separate read integration risk from template deployment change risk.
:::

:::predict A Catalyst Center inventory query returns a device record, while a template deployment reports partial completion and assurance shows one client health change. What evidence should the operator gather before rerunning the deployment?
Review the deployment task and per-device outcomes, then verify current device configuration and relevant assurance state. The partial result does not establish that every device needs a retry.
:::

## Summary

- Catalyst Center APIs expose inventory, template and assurance resources over HTTPS.
- Tokens authenticate API calls with expiry and role based authorization.
- Pagination discipline prevents silent truncation of large collections.
- Reporting identities receive read roles rather than deployment rights.
- Resource, method and provenance statements make integrations auditable.
