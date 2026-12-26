---
id: pcd-l-4.2d
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-4.2]
lang: en
title: "Call Cloud APIs with the application's service account"
summary: "Use Application Default Credentials and narrow IAM roles for API calls, while keeping human and workload identities separate."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/authentication/application-default-credentials
    title: "Application Default Credentials"
    checked: 2026-12-19
    expect: ["Application Default Credentials", "service account"]
  - url: https://cloud.google.com/iam/docs/best-practices-service-accounts
    title: "Best practices for using service accounts"
    checked: 2026-12-19
    expect: ["least privilege", "service account keys"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A Cloud Run service calls the Cloud Translation API and writes the result to Cloud Storage. It works in a developer's local environment but returns permission errors in production. A teammate proposes copying the developer's credentials file into the container. The team instead configures a runtime service account and grants it only the API and bucket permissions required.
:::

## What you need to know

### Application Default Credentials find credentials for the environment

Application Default Credentials (ADC) is a strategy used by Google Cloud client libraries to find credentials in the current environment. In local development, a user can authenticate using the approved development flow. On Google Cloud, attached service accounts or workload identities provide credentials through the runtime platform. This lets the same application code use an environment-appropriate identity.

Do not package a developer credential file or service account key in a container. A key file is a long-lived credential that can be copied and reused if leaked. Managed runtimes can usually attach a service account, and external platforms can often use Workload Identity Federation. Use keys only as an approved exception with narrow access and a rotation and revocation plan.

The service account is the principal making the API call. Grant it roles that include the specific API permissions needed. Prefer resource-level grants when supported. A permission on the project can affect many resources, so inspect inherited IAM policies and avoid broad roles such as Owner or Editor for application runtime identities.

### API enablement and IAM are separate prerequisites

The target API must be enabled in the project used for the call. The service account must also have permission to invoke the API operation on the target resource. These are separate checks. A service can report an API disabled error even when the identity is valid, or permission denied when the API is enabled.

Some services also require resource-level policy or service-specific roles. For Cloud Storage, a bucket permission controls object access. For Secret Manager, access to a secret version is distinct from general project administration. Check the API's authorization documentation and grant the smallest role at the narrowest supported scope.

### Authenticate service-to-service calls with short-lived credentials

For service-to-service calls, the client library obtains credentials from the runtime identity. When a service calls a private Cloud Run endpoint, it may need an identity token with the audience set to the target service, along with Cloud Run Invoker permission. When calling a Google Cloud API, OAuth access credentials are used according to the API's expected scopes and IAM model. Do not interchange an identity token and an access token without checking the service's authentication requirement.

Audit logs can show which principal called an API. Use distinct service accounts for workloads with different access boundaries. This makes it easier to diagnose and revoke access without disrupting unrelated services. Review service account impersonation and key creation permissions because an overly broad ability to mint credentials can bypass intended boundaries.

| Task | Identity or permission | Validation |
|---|---|---|
| Local development API call | Developer ADC in approved environment | Confirm nonproduction project and user identity |
| Cloud Run API call | Attached runtime service account | Test the service with runtime permissions |
| Private Cloud Run invocation | Caller identity token and Invoker role | Verify audience and target service IAM |
| Cloud Storage object access | Runtime identity with bucket-level role | Test read/write scope against intended bucket |
| External CI call | Workload Identity Federation where supported | Test claims and reject untrusted identities |

## How it works in practice

The team creates a service account for the translation service and attaches it to the Cloud Run revision. It enables the required API in the project and grants the runtime account permission to call the translation operation and write objects to one destination bucket. The developer runs locally with ADC against a test project.

```sh
gcloud run services update translator \
  --region=us-central1 \
  --service-account=translator-runtime@PROJECT_ID.iam.gserviceaccount.com
```

The command illustrates attaching a runtime identity. The team applies IAM bindings through its reviewed configuration. It does not download the service account key. After deployment, an integration test calls the API and writes a synthetic result. The test also confirms that access to an unrelated bucket is denied.

When the API reports an error, the operator checks the active principal in logs, the target project, API enablement, and resource-level IAM. The response is not “grant Editor” by default. If a new permission is needed, the team identifies the exact operation and scope, grants the narrow role, and tests both allowed and denied behavior.

For service-to-service HTTP calls, distinguish OAuth access tokens used for Google APIs from identity tokens used by some private service endpoints. The target's authentication documentation states which token is expected and how its audience is validated. A token of the wrong type may authenticate neither the intended resource nor the intended principal. Use supported client libraries or metadata-based credential flows rather than manually constructing long-lived tokens.

When a workload needs more than one permission, review whether one broad role can be replaced by narrower roles on individual resources. Revisit access after feature removal or service retirement. A service account that accumulates permissions over years can become a powerful credential if compromised. Use IAM policy analysis and audit logs to understand who can impersonate it and which resources it can reach.

For local development, ADC can use a developer login, but that identity may have more access than the deployed service. A local success can therefore hide a missing runtime grant. Integration tests should run under a dedicated test service account or a restricted cloud identity that resembles production. Keep local credentials out of build artifacts and ensure developers switch to a nonproduction project for writes.

## Case evidence: Credential scope review

A scheduled worker can read project metadata but receives permission errors when writing one bucket. Its runtime identity changed during deployment, while the bucket policy did not. A disabled API or wrong project could also explain a failure, so compare the active project, API state, and identity in the workload’s execution context. If the request reaches the intended bucket under the new identity and lacks the required permission, repair the narrow role binding through the approved access process. Do not add broad project ownership or create a long-lived key to bypass the issue. Verify the effective principal and resource in audit records, then test a minimal write to a non-production object. Confirm the deployment uses the expected attached identity and remove obsolete grants only after checking other workloads. Document the role, resource, reason, and review date.

:::predict The workload now runs as a new identity, targets the expected bucket, and audit records show denied writes while reads still succeed. What is the least risky next action?
Confirm the effective principal and required bucket permission, then request the narrow resource-level grant through the access process. The evidence points to authorization scope. Do not broaden project-wide access or introduce a key.
:::

```oca-lab
{
  "id": "bucket-access-review",
  "type": "branch",
  "title": "Review a workload access denial",
  "prompt": "Choose the safest evidence-led response at each stage.",
  "start": "principal",
  "nodes": {
    "principal": {
      "prompt": "The scheduled worker changed runtime identity; audit records show denied writes to the expected bucket. What should be verified?",
      "choices": [
        {
          "label": "Confirm the effective principal and required bucket permission, then request a narrow resource-level grant.",
          "verdict": "best",
          "outcome": "Identity and resource scope are validated",
          "explain": "The denial follows the identity change. A scoped permission review addresses the evidence while retaining least privilege.",
          "next": "cleanup"
        },
        {
          "label": "Attach a long-lived key and grant project-wide owner.",
          "verdict": "avoid",
          "outcome": "Credential expansion hides the scope problem",
          "explain": "A key and broad role introduce unnecessary access. Verify workload identity and grant only needed resource permission."
        }
      ]
    },
    "cleanup": {
      "prompt": "A narrow grant restores the test write, but the old identity remains in one scheduled job. What should happen next?",
      "choices": [
        {
          "label": "Update that job reference, verify its effective identity, then remove obsolete access after dependent workloads are checked.",
          "verdict": "best",
          "outcome": "The remaining workload is corrected before cleanup",
          "explain": "Removing access before checking consumers risks breaking another job. Confirm active identity and dependency inventory, then perform controlled cleanup."
        },
        {
          "label": "Remove every old identity binding immediately because one test passed.",
          "verdict": "avoid",
          "outcome": "One successful test does not establish all dependencies",
          "explain": "Other scheduled jobs may depend on the old identity. Inventory active consumers and verify each before removing grants."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Copying developer credentials into production.** Use a dedicated runtime identity.
- **Confusing API enablement with authorization.** Check both project API state and IAM.
- **Granting broad project roles.** Scope permissions to the specific resource and operation.
- **Using an identity token where an access token is required.** Follow the target service's auth contract.
- **Sharing one service account across unrelated services.** Separate identities by trust boundary.
- **Ignoring key creation permissions.** Restrict who can create or impersonate service account credentials.
:::

:::exam-lens Exam focus
- Explain ADC behavior across local development and Google Cloud runtime.
- Select a service account as the application principal.
- Distinguish API activation, authentication, and authorization.
- Apply least privilege at the resource scope.
- Choose the correct credential type for API versus private service invocation.
:::

## Summary

- ADC lets client libraries obtain credentials appropriate to the runtime.
- Production workloads should use dedicated service accounts or federated identities.
- API enablement and IAM authorization are separate requirements.
- Use least privilege and resource-level grants where available.
- Keep long-lived keys out of images and use audit logs to verify principals.
