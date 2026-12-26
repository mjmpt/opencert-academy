---
id: ccnaauto-l-3.1
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-3.1, ccnaauto-3.7]
title: "Use a Cisco SDK and select DevNet resources"
summary: "An engineer must automate onboarding in a Catalyst Center lab."
scenario: "An engineer must automate onboarding in a Catalyst Center lab. The team has a REST reference, a Python SDK, a sandbox reservation, and sample code. The goal is to select resources that fit the task and verify that the SDK call matches the documented operation."
sources:
  - url: https://developer.cisco.com/docs/catalyst-center/quickstart/
    title: "Quickstart, Cisco Catalyst Center SDK"
    checked: 2026-12-19
    expect: ["CatalystCenterAPI", "API operations using simple terms aligned with the API docs"]
  - url: https://developer.cisco.com/docs/sandbox/
    title: "DevNet Sandbox"
    checked: 2026-12-19
    expect: ["develop and test code against a real Cisco product API", "Cisco Modeling Labs"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An engineer must automate a repeatable device-onboarding workflow. The controller API has many endpoints, and the development team would rather use a supported Python SDK than hand-build every HTTP request. A DevNet sandbox is available for experimentation. The engineer still needs to read the operation reference, verify the installed SDK version, and test the result in a safe environment.
:::

## What you need to know
### An SDK wraps API operations, it does not replace the contract
A software development kit can provide client classes, authentication handling, request serialization, and Python methods for API operations. It can reduce repeated boilerplate and make operations easier to call. It does not remove the need to understand the underlying API contract. The SDK may expose only a subset of operations, use a particular API release, or lag behind a controller upgrade. Confirm the SDK's supported version and the controller version before relying on a method.

Cisco Catalyst Center's Python SDK presents operations through a connection object. Its method names use terms aligned with API documentation. The engineer can use the generated method documentation to find the operation, parameters, and response. Start with the API reference to identify the intended task, then use the SDK documentation to locate a corresponding method. Do not select a method only because its name looks close to the desired behavior.

An SDK call still has normal operational behavior. It can fail because authentication is invalid, an input is missing, a controller version is unsupported, the response schema differs, or the network path is unavailable. Understand whether the SDK raises exceptions, returns a response object, or wraps API data. Inspect a safe subset of the result. Do not log full objects that may contain tokens or device configuration.

### Read examples as versioned evidence
An example is useful when it demonstrates authentication, object creation, method invocation, and response handling. Check its publication date, SDK version, controller release, endpoint version, and assumptions about lab credentials. A snippet may omit production details such as timeout, pagination, certificate validation, exception handling, and credential management. Use it as a starting point, not a complete operational design.

Before writing code, answer four questions: which object or workflow is being changed, which API operation implements it, what permissions are required, and how completion is confirmed. Then check Python package documentation for method signatures and return values. Pin a compatible dependency version in the application's dependency file. A deployment should install the same tested SDK version rather than an unbounded “latest” package.

When a generated method is missing, do not immediately construct a guessed method name. Search the SDK's operation index and compare the underlying endpoint with the controller's OpenAPI or API reference. If the SDK does not yet support the operation, use a direct HTTP client for that specific call only after documenting its request contract. Keep authentication, timeout, response validation, and error handling consistent with the rest of the client.

### Turn documentation into a small, testable script
Break the task into configuration, authentication, operation call, response validation, and reporting. Store controller URL, version, and credentials outside source code. Validate required configuration at startup. Use a development or lab target while learning an SDK method. In code, name variables after the network object or operation so a reviewer can see what the script changes.

Start with a read operation or a harmless lookup. Confirm that the returned identifier belongs to the expected lab, site, or organization. Before a write call, display a concise planned change and compare it with the approved request. If the API uses an asynchronous task response, record the task reference and wait for its terminal state. An SDK method returning without an exception does not necessarily mean a controller task completed successfully.

Add validation around values from files and command-line inputs. A device ID should be checked against the intended inventory, and a template name should be selected from an approved list. Avoid constructing a broad change from unvalidated user input. For destructive operations, add explicit safeguards, a dry-run plan if supported, and a clear audit record.

### Pick the right DevNet resource for the question
Cisco DevNet provides different resources for different work. API documentation explains operations and schemas. Learning labs walk through a concept or product task. Sandboxes provide ready-to-use Cisco environments where code can be tested against a real product API. Code Exchange can provide example projects and integration patterns. Community discussions can help find context, but they are not a substitute for official product behavior or a versioned API reference.

Choose a sandbox based on the target product and the required state. An always-on environment can support repeated practice if its reservation rules fit the task. An on-demand sandbox can provide a temporary lab. Read access instructions, topology, time limits, reset behavior, and acceptable use before connecting. A sandbox is shared infrastructure with lifecycle rules; do not assume configuration persists after a reservation ends.

Use the API reference when the question is “what does this endpoint require?” Use an SDK quickstart when the question is “how do I initialize this Python client?” Use a learning lab when the question is “how do I practice this product workflow?” Use a sandbox when the question is “where can I safely run the integration?” A Git repository can show implementation details, but check whether it is maintained and whether it matches the SDK release. A blog may explain motivation but should not override current API documentation.

### Evaluate examples before reuse
Inspect sample code for embedded secrets, certificate verification settings, broad exception suppression, unbounded loops, and destructive defaults. Replace demonstration credentials with protected runtime configuration. Check whether a sample disables TLS verification, uses an old endpoint, or assumes a personal access token. Do not copy those shortcuts into production. Review repository license and maintenance status before incorporating code into a product.

Make the smallest test that demonstrates the operation. First initialize the client and authenticate. Then call one read method and check a known field. Next exercise the target operation against a sandbox with controlled data. Capture a request identifier or task ID where available. Finally, add the script to the team's review and automated test workflow. A reproducible test is more useful than a screenshot of a single successful run.

| Need | Useful Cisco resource | What to verify |
| --- | --- | --- |
| Operation path and schema | API reference or OpenAPI documentation | Version, parameters, permissions, response |
| Python client setup | SDK quickstart and method reference | Package version, constructor, return type |
| Guided practice | DevNet Learning Lab | Product release and expected starting state |
| Safe product access | DevNet Sandbox | Product, reservation, connectivity, reset rules |
| Implementation example | Cisco Code Exchange or SDK repository | Maintenance, release compatibility, license |

## How it works in practice
For a Catalyst Center workflow, the developer installs the documented SDK package, reads its quickstart, sets credentials in the lab runtime, creates a connection object for the correct controller version, and locates the onboarding operation through the SDK method reference. The initial script should query a known workflow and print only its safe identifier or state. After verifying the response structure, the engineer adds the intended action and confirms completion using the returned task state.

If the sandbox returns a version error, stop and compare the controller release with the SDK's supported versions. Do not repeatedly change the script until the version contract is understood. If the request is unauthorized, verify the lab account and role. If the response is empty, confirm the lab data and query scope. Keep these failure paths distinct so a valid “no workflows” result is not misreported as a connection failure.

### Choose resources by evidence, not popularity

An onboarding task has three proposed starting points: a Catalyst Center SDK quickstart, a DevNet Sandbox reservation, and an older code fragment pasted into an internal wiki. The team prefers the fragment because it already contains a login call. That is not enough evidence to reuse it. First identify the required operation in the current API reference, then compare the SDK method and parameters with that operation. The quickstart can establish the SDK's intended use, but the operation reference remains the authority for request and response details. The wiki fragment is useful only after its version, endpoint, and assumptions are confirmed.

The sandbox solves a different question. It provides a controlled environment for exercising behavior against a real or modeled product interface. It does not certify that the code is correct for production, that every release has identical behavior, or that a sample credential is appropriate outside the reservation. Record the sandbox type, reservation window, software version when available, and reachable services. If the API call works in a sandbox but fails in the production change window, compare identity, role, base URL, release, and enabled features before changing code.

A useful review ties each observed behavior to evidence. For a read operation, record the method, documented path, input identifiers, and response fields. For an onboarding action, record whether the API returns a final result or a task reference. A successful SDK method return may only mean the HTTP exchange completed. Inspect the returned status and task details, then verify the device or inventory state. This avoids treating a convenient abstraction as proof of business outcome.

When the SDK does not expose a documented operation, do not guess a method name or reach into private client internals. Check package documentation and supported versions. If direct HTTP is necessary, implement only the documented operation with explicit timeout, TLS verification, authentication, and response validation. Keep the two paths behind the same small interface so callers do not need to know whether the SDK or HTTP transport performed the request.

For onboarding, separate discovery from mutation. Confirm that the target identity is unique and belongs to the approved lab or site. Read existing state before applying a change. Save the task identifier and the exact target in the run record. After completion, read the resource again and compare the required fields. If the API returns a conflict, do not immediately retry with broader permissions. Determine whether the resource already exists, is owned by another workflow, or has an incompatible state. These competing explanations demand different resolutions.

A clean resource plan also limits unnecessary browsing. Use the API reference for contract details, the SDK guide for client construction, the sandbox page for environment access, and a versioned sample only as an implementation example. Each source answers a distinct question. Reusing the right source at the right stage is faster and safer than treating search results as interchangeable.

:::predict The onboarding script works in a reserved DevNet Sandbox and returns a task identifier, but the production change fails with 403. The developer proposes changing the SDK call because the sample code is old. Which evidence should be checked first, and what does the sandbox success establish?
Check the production identity, assigned role, target scope, base URL, and enabled operation against the current API contract before changing the SDK call. Sandbox success shows that the tested request worked in that reserved environment; it does not prove production authorization or identical release configuration. Preserve the 403 and request identifier for the access owner.
:::

:::warning Common pitfalls
- Treating an SDK as proof that an operation is compatible with every controller release.
- Calling a guessed method instead of locating it in the SDK reference.
- Copying credentials or disabling TLS verification from a tutorial into production.
- Treating a returned task ID as proof that a configuration completed.
- Testing a destructive workflow against shared or production infrastructure.
- Relying on an old example when the API reference has changed.
- Using community advice as the final source for an API contract.
:::

:::exam-lens Exam focus
- Use Cisco SDK documentation to map an API task to the correct Python method.
- Validate package and controller version compatibility.
- Choose documentation, labs, examples, and sandboxes according to the task.
- Identify safe testing and credential practices in sample code.
- Verify an operation's response and final task state rather than relying on a successful method return.
:::

## Summary
- An SDK simplifies client code but still follows a versioned API contract.
- Read the operation reference and SDK method documentation together.
- Use a sandbox and guided lab for controlled practice with realistic product behavior.
- Review examples for stale versions, secrets, TLS shortcuts, and missing validation.
- Test incrementally and confirm the controller's final operation state.
