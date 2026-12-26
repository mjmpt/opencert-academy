---
id: pcdb-l-011
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.3
lang: en
title: Plan database encryption and key controls
summary: Separate network encryption, database credentials, and customer-managed encryption keys in a Cloud SQL
  security design.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/sql/docs/mysql/configure-ssl-instance
  title: Configure SSL for Cloud SQL (Google Cloud)
  checked: '2026-12-13'
  expect:
  - SSL/TLS certificates
- url: https://docs.cloud.google.com/sql/docs/mysql/configure-cmek
  title: Configure customer-managed encryption keys (Google Cloud)
  checked: '2026-12-13'
  expect:
  - customer-managed encryption keys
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
A financial services company is preparing a Cloud SQL deployment for an internal ledger application. The security architect requires protected application connections and asks whether the company must control the encryption key used for stored database data. The database team must explain the difference between connection encryption, Google-managed encryption, and customer-managed encryption keys before the change window.
:::

## What you need to know

### Protect the connection in transit

Transport encryption protects data as it moves between an application and the database. Cloud SQL supports SSL/TLS connection configurations, and clients must be configured to use the intended secure mode. A connection proxy or language connector may manage aspects of the secure connection path, while a direct client must follow the relevant certificate and connection guidance. Check the current instructions for the database engine and connection method rather than copying certificate filenames from another environment.

Encryption in transit does not identify the human or service that may query a table. It also does not determine the SQL privileges of a database user. Authentication and authorization remain separate controls. For a service account based design, grant the workload the required IAM permission to connect, then map its database access to the intended database identity and role model. Avoid a shared administrative account for an application with read-only requirements.

### Understand encryption at rest and CMEK

Google Cloud encrypts customer data at rest by default using Google-managed encryption keys. Some organizations need additional control over the key lifecycle, separation of duties, or audit evidence. Cloud SQL supports customer-managed encryption keys for supported configurations. With CMEK, the organization controls key material and policy through Cloud Key Management Service, while Cloud SQL uses the configured key for supported encryption operations.

CMEK introduces an operational dependency. The Cloud SQL service agent must have permission to use the key, the key must be in a supported location, and the key must remain available for the service to operate. Disabling or destroying a key can make encrypted data unavailable. A key policy is therefore part of database availability planning, not only a compliance checkbox. Before rollout, document key administrators, database operators, break-glass steps, rotation approach, and recovery responsibilities.

CMEK is not a replacement for least privilege, backups, or transport encryption. It does not prevent an authorized database user from reading data through a valid query. It does not automatically make application secrets safe. It addresses encryption key control for data at rest in supported service configurations. Use database roles, IAM, secret management, network controls, and audit logging for their respective purposes.

### Choose controls by threat and requirement

A compliance requirement may specify that the organization controls key usage, that a connection uses TLS, or that database access is auditable. Those are different statements and require different evidence. Confirm the scope: which instance, environment, database engine, client path, and data classification are in scope? Then map each requirement to a control and a test. Avoid claiming that “encryption is enabled” without saying whether you mean transport or storage.

| Control | Protects or governs | Does not replace |
|---|---|---|
| SSL/TLS client connection | Data in transit between client and database path | IAM permission or SQL privileges |
| Google-managed encryption | Data at rest using keys managed by Google | Access restrictions or application secret handling |
| CMEK | Organization control over key policy and lifecycle for supported data | Backups, database roles, or TLS configuration |
| IAM and database roles | Connection identity and allowed operations | Encryption of stored or transmitted data |

## How it works in practice

For the ledger service, the security engineer first classifies the data and reads the Cloud SQL CMEK prerequisites for the chosen engine and region. The key administrator creates or selects a key in the required location. The appropriate Cloud SQL service agent receives the needed key-use permission. The database team then provisions the instance with the key choice and records the resource relationship in the deployment change. The app connection is configured separately to use the selected secure method.

The review can verify the design without exposing secrets:

1. Record the instance, engine, region, and required encryption control.
2. Confirm that the CMEK feature supports that instance configuration.
3. Verify the key location and service-agent permission before provisioning.
4. Configure the client path for TLS or use the documented proxy or connector behavior.
5. Test using the application identity and a limited database role.
6. Inspect audit evidence for key administration and database access actions.
7. Exercise the key recovery and rotation runbook in a nonproduction environment.

A key rotation plan should state who can schedule a rotation, how the service observes the key, and how the team detects permission failures. Operators should not test production key revocation casually. A denied key operation can affect the service's ability to access encrypted data. Use a controlled nonproduction exercise and follow the service documentation for rotation and key version behavior.

For transport verification, test the actual application configuration rather than only checking a console toggle. Confirm the selected connection method, client settings, and expected certificate validation behavior. A successful connection from a command-line utility with different flags does not prove that the deployed application enforces the intended mode. Capture the effective configuration in a secure change record, excluding passwords and private key material.

Key control also needs a clear separation of duties. The team that administers database schemas may not need permission to change key policy, and key administrators may not need database superuser access. Record which group handles each operation and how an emergency request is approved. During an incident, this separation lets responders restore key access without granting broader database permissions as a shortcut. Keep the escalation path tested and current.

For a production rollout, define what evidence proves each requirement and who reviews it. A console setting alone may not demonstrate that the deployed client uses the intended path. A TLS test should record the client method and verification result, while a CMEK review should record the key resource, permission owner, and recovery contact. Neither record should include tokens or key material. This makes later audits useful without turning the change record into a secret store.

:::predict At the ledger change review, packet capture shows TLS on the client connection, while the control worksheet says the security team must suspend the storage key during a separation-of-duties test; which evidence proves the two controls are independently satisfied, and what operational consequence must the team assess?

TLS evidence addresses data in transit only. The key policy and Cloud SQL CMEK configuration establish control of supported data at rest. The team must also verify service-agent key-use permission and the consequence of disabling the key, since loss of key availability can interrupt database operations.
:::

:::warning Common pitfalls
- **Treating CMEK as database authorization.** Continue to restrict IAM identities and SQL privileges.
- **Assuming TLS controls stored data.** Specify the separate at-rest requirement and key policy.
- **Removing key use permission during cleanup.** Check service dependencies before changing key IAM.
- **Treating default encryption as proof of a compliance control.** Map the requirement to the documented key model.
- **Putting certificates or credentials in a shared ticket.** Store sensitive material in approved secret systems.
:::

:::exam-lens Exam focus
- Distinguish encryption in transit from encryption at rest.
- Explain what CMEK changes about key control and what it does not change.
- Include service-agent permission and key availability in the design.
- Pair encryption with identity, authorization, and operational evidence.
:::

## Summary

- Secure transport and storage encryption address different exposure points.
- Google-managed keys are the default, while CMEK adds organization-managed key policy for supported configurations.
- Key availability and IAM permissions affect database availability.
- CMEK does not replace SQL roles, workload identity, TLS, or backups.
- Verify controls using the deployed client path and documented key operations.
