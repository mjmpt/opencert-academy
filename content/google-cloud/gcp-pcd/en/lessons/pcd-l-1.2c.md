---
id: pcd-l-1.2c
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.2]
lang: en
title: "Authenticate service calls with workload identities"
summary: "Use attached service accounts, short-lived credentials, and least-privilege IAM instead of distributing service account keys."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/service-account-overview
    title: "Service accounts overview"
    checked: 2026-12-19
    expect: ["identities for workloads", "access to Google Cloud resources"]
  - url: https://cloud.google.com/iam/docs/workload-identity-federation
    title: "Workload Identity Federation"
    checked: 2026-12-19
    expect: ["Workload Identity Federation", "short-lived credentials"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A build system running outside Google Cloud deploys a container to Cloud Run. The current pipeline stores a service account JSON key in a repository secret and rotates it every quarter. The security team wants to remove the long-lived key and ensure the production service can read one bucket and publish to one topic, but cannot administer the project.
:::

## What you need to know

### A service account represents an application identity

A service account is a principal for a workload or application. A Google Cloud service can attach a service account to a runtime, and client libraries can use Application Default Credentials to obtain credentials for API calls. The identity is separate from the human who deployed the application. This separation lets the runtime perform its required operations without inheriting a developer's personal permissions.

Assign a dedicated service account to each workload or trust boundary where practical. Grant only the roles needed for its tasks. A service that reads a bucket and publishes a message should not receive Project Editor. Prefer predefined or custom roles that fit the required permissions, and grant them at the narrowest applicable resource level. Review inherited permissions because a project-level grant can widen access beyond one bucket or topic.

An attached service account is generally safer than distributing a private key. The runtime obtains credentials from the platform's identity mechanisms. Do not download a key file for a workload that can use an attached identity. If a workload runs outside Google Cloud, consider Workload Identity Federation when its identity provider is supported and the trust can be restricted appropriately.

### Workload Identity Federation exchanges trusted identity

Workload Identity Federation lets an external workload use its existing identity provider to obtain short-lived Google Cloud credentials. A workload identity pool and provider establish trust, and attribute conditions can restrict which external identities are accepted. The design maps external claims to a principal that receives Google Cloud IAM permissions.

Federation is not anonymous access. Carefully configure the issuer, audience, attribute mappings, and conditions. Restrict trust to the expected organization, repository, branch, environment, or workload identity. A broad condition can allow an unintended external workload to impersonate the federated principal. Test both a permitted identity and a rejected identity.

Service account impersonation can provide short-lived credentials for a workload that is authorized to impersonate a service account. The impersonating principal needs the relevant permission, and the service account's own IAM grants determine the resulting access. Keep the chain clear in audit records: which external identity was trusted, which service account was impersonated, and which resource it accessed.

### Authentication is separate from authorization

Authentication proves an identity. Authorization determines whether that identity can perform an operation on a resource. A successful token exchange does not imply access to every API. The service account needs the appropriate role, and the target resource must accept that principal. Enable required APIs and use the correct project and resource scope.

Credential lifecycle is part of the design. Prefer short-lived credentials and automatic rotation where available. If a key is unavoidable for a legacy integration, store it securely, restrict its use, rotate it, monitor access, and plan revocation. Never commit keys to source control or bake them into images. Removing the key from the latest commit is insufficient if it remains in repository history.

| Workload location | Preferred identity pattern | Key concern |
|---|---|---|
| Cloud Run service | Attach a dedicated runtime service account | Scope roles to the service's data and APIs |
| GKE workload | Use Workload Identity Federation for GKE | Bind Kubernetes identity to Google identity narrowly |
| Compute Engine VM | Attach a service account to the VM | Limit access scopes and IAM roles appropriately |
| External CI platform | Workload Identity Federation | Restrict provider claims and attribute conditions |
| Legacy system with key requirement | Protected service account key as exception | Secure storage, rotation, monitoring, revocation |

## How it works in practice

The platform team creates a dedicated runtime service account for the container. It grants the account object read access to a specific bucket and publish access to a specific Pub/Sub topic. It attaches that identity to the Cloud Run revision. The application uses a Google Cloud client library and Application Default Credentials rather than a key file.

For the external build runner, the security team configures a workload identity pool and provider for the runner's identity issuer. It maps stable claims and restricts the provider to the expected repository and protected release branch. The federated principal can impersonate only the deployment service account. The pipeline can deploy the approved service but cannot access application data as the runtime identity unless that is explicitly granted.

```text
External build identity
  -> provider validates issuer and audience
  -> attribute condition accepts approved repository and branch
  -> federated principal impersonates deployment service account
  -> deployment identity updates Cloud Run service

Cloud Run runtime identity
  -> client library obtains platform credentials
  -> service account reads one bucket and publishes to one topic
```

The team tests the pipeline from an untrusted branch and expects the federation condition to reject it. It then tests the protected release branch and confirms the deployment succeeds. A separate runtime test verifies that the application can access the required bucket and topic but receives permission errors when it attempts an unrelated administrative operation.

The security owner reviews audit logs for the federated principal and service account. It documents the provider trust, attribute mappings, service account roles, resource scopes, and revocation path. If a build identity is compromised, the team can remove the provider or impersonation grant without rotating a long-lived private key across every system.

:::warning Common pitfalls
- **Using a human credential in production.** Give the workload its own service identity.
- **Creating a service account key for a managed runtime.** Attach a service account instead.
- **Trusting every subject from an external identity provider.** Add strict attribute conditions.
- **Granting Project Editor to simplify deployment.** Limit permissions to the resources and actions required.
- **Assuming successful authentication means API access.** Verify the required IAM authorization separately.
- **Leaving key material in repository history.** Revoke and replace compromised keys, then remove future exposure.
:::

:::exam-lens Exam focus
- Choose attached service accounts for Google Cloud workloads.
- Explain how Workload Identity Federation avoids long-lived external keys.
- Separate deployer identity and application runtime identity.
- Apply least privilege at the narrowest resource scope.
- Identify trust conditions that prevent unrelated external workloads from authenticating.
:::

:::predict The incident ticket reports: An external build runner can deploy a Cloud Run revision, but the running service receives permission denied when reading its bucket. The pipeline uses a repository secret containing a service account key. Which evidence-led interpretation and next administrative action best separates the competing causes while limiting operational risk?
Successful deployment confirms the build identity's deployment permission, not the running service's bucket access. Check the service account attached to the Cloud Run revision and that identity's effective IAM on the bucket, then test the runtime request. Grant only the missing bucket permission to the dedicated runtime identity. Configure the external runner to use Workload Identity Federation with restrictive issuer, audience, and repository conditions, verify an untrusted branch is rejected, then revoke the stored key through the change process.
:::

```oca-lab
{
  "id": "gcppcd-identity-branch",
  "type": "branch",
  "title": "Choose an administrative response: identity",
  "prompt": "A federated build runner deploys successfully, but the runtime cannot read one bucket. The current pipeline also stores a long-lived key.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "What should be checked first?",
      "choices": [
        {
          "label": "Inspect the service account attached to the revision and its effective bucket IAM separately from deployer permissions.",
          "next": "action",
          "verdict": "best",
          "outcome": "Comparing the revision runtime principal with the bucket policy isolates a data-plane denial from deploy permissions.",
          "explain": "Deployment and runtime are separate principals with separate authorization decisions."
        },
        {
          "label": "Grant the build identity project-wide editor access.",
          "verdict": "avoid",
          "outcome": "The build principal gains broad project control, while the runtime access path remains unverified.",
          "explain": "That broadens deployment authority and does not establish the runtime identity path."
        }
      ]
    },
    "action": {
      "prompt": "The runtime identity is correct but lacks the required bucket permission. What is the narrow fix?",
      "choices": [
        {
          "label": "Grant the runtime service account the needed bucket access and validate an allowed and denied runtime request.",
          "verdict": "best",
          "outcome": "The runtime can make the required bucket request while unrelated denied requests remain blocked.",
          "explain": "This grants the application only its data-plane need and verifies scope."
        },
        {
          "label": "Give the external runner a key for the runtime service account.",
          "verdict": "avoid",
          "outcome": "A long-lived key adds credential exposure and leaves the runtime principal path unclear.",
          "explain": "A distributed long-lived key blurs identity boundaries and adds credential exposure."
        }
      ]
    }
  }
}
```

## Case evidence and resolution

The evidence shows at least two identities: the external deployer and the runtime service account. Successful deployment proves only that the deployer can update the service. It does not prove the runtime identity has bucket access. The team checks the identity attached to the revision, effective IAM on the bucket, and the runtime error. It then plans Workload Identity Federation for the external runner with issuer, audience, and repository or environment conditions restricted to the approved release path.

A common but unsafe shortcut is granting the deployer broader project permissions so the deployed application works. That confuses authentication and authorization and expands the blast radius. Instead, the deployment identity receives deployment permissions, while a dedicated runtime identity receives only the needed bucket access. The pipeline is tested from an untrusted branch and approved branch; the former must fail federation conditions. A runtime test confirms allowed bucket operations and denial of unrelated administration. Once the federated path is verified, the long-lived key can be revoked through the change process. Audit records should make the external principal, impersonation chain, and resource access distinguishable.

## Summary

- Service accounts provide workload identities distinct from human users.
- Attached identities and federation avoid many long-lived key risks.
- Federation trust depends on issuer, audience, claims, and restrictive conditions.
- Authentication and IAM authorization are separate steps.
- Test allowed and denied identities and review audit evidence.
