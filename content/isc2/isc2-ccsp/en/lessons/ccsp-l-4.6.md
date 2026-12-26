---
id: ccsp-l-4.6
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-4.6]
lang: en
title: "Cloud application architecture: supplemental security components and cryptography"
summary: "How cloud applications are protected by architecture: web application firewalls, database activity monitoring, XML and API gateways, cryptography in applications, sandboxing, application virtualization and orchestration, and microservices and serverless patterns."
origin: ai-draft
sources:
  - url: https://owasp.org/www-project-top-ten/
    title: "OWASP Top 10"
    checked: 2026-11-24
    expect: ["web application security risks"]
  - url: https://csrc.nist.gov/pubs/sp/800/190/final
    title: "NIST SP 800-190, Application Container Security Guide"
    checked: 2026-11-24
    expect: ["container"]
  - url: https://cloudsecurityalliance.org/research/guidance
    title: "CSA Security Guidance"
    checked: 2026-11-24
    expect: ["security guidance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A ticketing company is splitting its monolith into microservices on a public cloud: a web front end, a public API, services for events, orders and payments, a serverless function that generates PDF tickets, and a managed database. During design review, the architect asks which security components belong in front of and between these pieces, where cryptography is applied, and how services are isolated from each other. The cloud security lead answers with a reference architecture.
:::

## What you need to know

### Supplemental security components

| Component | What it does | Placement |
|---|---|---|
| Web application firewall (WAF) | Filters HTTP traffic for attacks such as injection and cross-site scripting, bots and rate abuse | In front of web apps and APIs (often at the CDN or load balancer) |
| API gateway | Authenticates clients, enforces quotas, validates requests, routes to services, logs calls | In front of APIs, also between internal domains |
| XML gateway | Inspects and validates XML and SOAP messages, schema enforcement, XML threat protection | In front of legacy XML services and B2B integrations |
| Database activity monitoring (DAM) | Monitors and alerts on database queries and privileged activity, independent of the database's own logs | Close to databases |
| Service mesh | Mutual TLS between services, traffic policies, telemetry | Between microservices |
| Content delivery network | Caches content, absorbs DDoS traffic at the edge | In front of public content |

These components add defense in depth but do not replace secure code.

### Cryptography in applications

- **TLS** for all traffic, including internal calls (often through a service mesh with mutual TLS).
- **Encryption at rest** handled by managed services, plus **application-level encryption** for especially sensitive fields (encrypt before storing, so database administrators see ciphertext).
- **Envelope encryption** with keys from a KMS; never hard-code keys.
- **Signing** of tokens (JWT with strong algorithms, key rotation), webhooks and messages for integrity and authenticity.
- **Password hashing** with slow, salted algorithms.

### Sandboxing and isolation

**Sandboxing** runs code in a restricted environment so a compromise does not spread: separate containers or VMs per service, gVisor-style or microVM sandboxes for untrusted code, restricted system calls, read-only file systems, no unnecessary privileges. Serverless functions run in provider-managed sandboxes; customers still control their permissions and code.

### Application virtualization and orchestration

**Containers** package applications with their dependencies; **orchestrators** (Kubernetes) schedule and manage them. Security of orchestration includes: securing the control plane API, RBAC, network policies between pods, admission control (only signed, scanned images; no privileged pods), secrets management, and node hardening (NIST SP 800-190). **Application virtualization** can also mean delivering applications to users from central servers, isolating them from endpoints.

### Microservices and serverless patterns

- **Zero trust between services**: authenticate and authorize every call (service identities, mTLS, scopes), never trust the network.
- **Least privilege per service**: each function or service has its own identity and only the permissions it needs.
- **Event-driven designs**: validate and authorize events, not just HTTP calls; protect queues and topics.
- **Secrets**: from a secrets manager at run time.
- **Observability**: distributed tracing and centralized logs to investigate across many small components.

### Monitoring the components

Each component produces security signals: WAF block logs, gateway authentication failures, mesh authorization denials, DAM alerts. Send them to the SIEM with consistent identifiers so analysts can follow a request from the edge to the database.

## How it works in practice

The lead's reference architecture for the ticketing platform:

1. **Edge**: CDN with DDoS protection; WAF with managed rule sets, bot protection and rate limits on login and purchase endpoints.
2. **API gateway**: OAuth 2.0 for mobile and partner clients; request schema validation; per-client quotas.
3. **Service mesh**: mutual TLS between all services; authorization policies so only the orders service can call payments.
4. **Payments service**: card data never stored (tokens from the payment provider); field-level encryption for customer phone numbers with a KMS key only the orders service can use.
5. **PDF function**: serverless, its own identity with read access to one queue and write access to one bucket; dependencies scanned; runs with a short timeout.
6. **Database**: managed database with private endpoint only; DAM alerts on bulk selects of customer tables and on privileged changes.
7. **Kubernetes**: admission policy blocks unsigned images and privileged pods; network policies default-deny between namespaces.

An authorization policy in the mesh (simplified):

```yaml
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: payments-allow-orders
  namespace: payments
spec:
  action: ALLOW
  rules:
  - from:
    - source:
        principals: ["cluster.local/ns/orders/sa/orders-service"]
    to:
    - operation:
        methods: ["POST"]
        paths: ["/v1/charges"]
```

### Balancing components and complexity

Each added component adds operations work and possible failure points. Choose components by risk: a WAF and API gateway are standard for internet-facing apps; DAM is justified for databases with Restricted data; an XML gateway only where XML integrations exist. Managed versions from the provider reduce operations burden. Review the architecture as services are added, so security components keep up with the system.

### Testing the architecture

Verify that components actually protect: run WAF tests with known attack payloads in staging, confirm that a service without the right identity is denied by the mesh, and check that DAM alerts fire on simulated bulk exports. Untested controls create false confidence.

:::predict The university requires passkeys for staff, yet a contractor still has a local password in one federated SaaS app and a manager reports that a leaver remained active overnight. Which identity lifecycle issue should be closed first?
Close the leaver access path first by making the authoritative HR status change disable the federated identity and revoke active sessions within the required window. Then verify that the SaaS application receives deprovisioning and that its local password path is disabled or controlled. The local account is a bypass, but the known leaver account is already an active access risk. Test the complete joiner, mover and leaver flow with a named application owner, capture timestamps from the source event through provider deactivation, and review external identities as well as employees. If the app cannot support automated deprovisioning, assign a tracked manual control with a short deadline and evidence. Do not treat successful SSO as proof that lifecycle removal works.
:::

```oca-lab
{
  "id": "ccsp-identity-decision-v1",
  "type": "branch",
  "title": "Review an access decision",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A contractor's HR end date passed, but the federated SaaS account still signs in. What is the first response?",
      "choices": [
        {
          "label": "Disable the source identity, revoke sessions, and verify SaaS deprovisioning.",
          "verdict": "best",
          "outcome": "The known leaver path is closed and checked.",
          "explain": "Use the authoritative lifecycle event, then confirm downstream removal.",
          "next": "second"
        },
        {
          "label": "Wait for the next quarterly access review.",
          "verdict": "avoid",
          "outcome": "The account remains active during the review gap.",
          "explain": "Periodic review does not replace timely deprovisioning."
        }
      ]
    },
    "second": {
      "prompt": "The SaaS app cannot automate removal. What control should the owner put in place?",
      "choices": [
        {
          "label": "Track a prompt manual disable with owner, deadline and evidence.",
          "verdict": "best",
          "outcome": "Removal is accountable and verifiable.",
          "explain": "Use a time-bounded manual process and reassess the integration."
        },
        {
          "label": "Keep the account active until the vendor adds support.",
          "verdict": "avoid",
          "outcome": "The known gap has no compensating control.",
          "explain": "Documented limitations still need an owner and action."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating the WAF as a fix for insecure code.** It reduces risk but attackers bypass rules. Fix the code too.
- **Plain HTTP between internal services.** Attackers inside the network read and change traffic. Use mutual TLS.
- **One identity for all services.** A compromise spreads. Give each service its own identity and permissions.
- **Privileged containers.** Escape to the host becomes easier. Block them by policy.
- **Unprotected event channels.** Attackers inject events. Authenticate producers and validate events.
- **Too many unmanaged components.** Operations fail. Prefer managed components and justify each by risk.

- **Gateways that log full request bodies.** Logs fill with tokens and personal data. Log metadata and mask sensitive fields.
- **No owner for security components.** WAF rules and mesh policies go stale. Assign owners and review them.
:::

:::exam-lens Exam focus
- Know the purpose and placement of WAF, API gateway, XML gateway, DAM and service mesh.
- Apply cryptography in applications: TLS, field-level encryption, signing, key management.
- Use sandboxing, container orchestration security and microservice and serverless patterns.
:::

## Summary

- Supplemental components add layers around and between application parts.
- Cryptography protects traffic, sensitive fields and message integrity.
- Sandboxing and orchestration controls contain compromises.
- Microservices need zero trust between services and least privilege per service.
- Test the architecture and keep it proportionate to risk.
- Send component signals to the SIEM with shared identifiers, and log metadata rather than full bodies.
