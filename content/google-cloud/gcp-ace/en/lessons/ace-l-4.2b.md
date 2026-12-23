---
id: ace-l-4.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-4.2]
lang: en
title: "Impersonation, Workload Identity Federation and keyless authentication"
summary: "Replace service account keys with impersonation and Workload Identity Federation for CI/CD, other clouds and GKE Pods."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/impersonating-service-accounts
    title: "Service account impersonation (Google Cloud)"
    checked: 2026-11-23
    expect: ["impersonat"]
  - url: https://cloud.google.com/iam/docs/workload-identity-federation
    title: "Workload Identity Federation (Google Cloud)"
    checked: 2026-11-23
    expect: ["workload identity federation"]
  - url: https://cloud.google.com/iam/docs/best-practices-for-managing-service-account-keys
    title: "Best practices for managing service account keys (Google Cloud)"
    checked: 2026-11-23
    expect: ["key"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
A GitHub Actions pipeline deploys to Google Cloud using a service account key stored as a repository secret. The key is two years old and has Editor on production. Another team runs a service on AWS that needs to read a Cloud Storage bucket, and a platform engineer wants to run Terraform as a deployment service account without ever holding its key. You move all three to keyless authentication.
:::

## Impersonation and Workload Identity Federation

### Why keyless

A key is a long-lived password for a machine. Anyone who holds the file is the service account, from anywhere, with no second factor and often with no expiry. The alternatives give **short-lived credentials** that are issued after proving identity, and that expire in minutes to an hour. Credentials that expire are credentials that cannot be quietly stolen and reused months later.

### Service account impersonation

**Impersonation** lets a principal act as a service account by requesting a short-lived access token for it. The caller needs `roles/iam.serviceAccountTokenCreator` on the target service account (or specific permissions such as `iam.serviceAccounts.getAccessToken`). Audit logs show both the caller and the service account, which helps accountability. This is the recommended way for people to run privileged tasks: your user has almost no standing permissions, and you impersonate a deployer account only when needed.

Benefits: no key to leak, the person's own identity is logged, access can be limited by IAM conditions, and revoking the Token Creator role removes access instantly. A related concept is **delegation chains**, where one service account impersonates another, used sparingly.

### Workload Identity Federation

**Workload Identity Federation** lets workloads outside Google Cloud authenticate with credentials from their own identity provider, and exchange them for short-lived Google tokens. A **workload identity pool** holds the external identities, and a **provider** within it trusts one identity source: AWS, Azure, an OIDC provider (GitHub, GitLab, Kubernetes) or a SAML provider. **Attribute mapping** copies claims from the external token into Google attributes, and an **attribute condition** limits which external identities are accepted, such as only a specific GitHub repository and branch. The federated identity then either receives roles directly on resources, or impersonates a service account.

### Workload Identity Federation for GKE

Within GKE, the same idea lets a Kubernetes service account stand for an IAM principal. Pods get access to Google APIs with no key files. IAM roles are granted to a principal identifier that names the project, namespace and Kubernetes service account. Autopilot clusters have it enabled; for Standard clusters you enable it on the cluster and node pools.

### Workforce Identity Federation

Different from the above, **Workforce Identity Federation** lets human users from an external IdP, such as Microsoft Entra ID or Okta, sign in to Google Cloud without Google accounts. Mentioning it here keeps the two names separate: workload federation is for machines, workforce federation is for people.

### Checking which identity a workload uses

When a workload gets "permission denied", first confirm which identity it runs as. On Compute Engine, the instance details show the attached service account; on Cloud Run, the service's revision settings show it; in GKE with Workload Identity Federation, check the Kubernetes service account mapping. Then use Policy Troubleshooter for that principal and permission. Many access tickets come from the workload using a default identity rather than the intended one.

## Replace long-lived keys with short-lived tokens

Run Terraform as the deployer account through impersonation, with no key:

```bash
gcloud iam service-accounts add-iam-policy-binding \
  tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com \
  --member="group:platform-engineers@retail.example" \
  --role="roles/iam.serviceAccountTokenCreator"

gcloud auth application-default login
export GOOGLE_IMPERSONATE_SERVICE_ACCOUNT=tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com
terraform plan
```

Or per command: `gcloud storage ls --impersonate-service-account=tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com`.

Set up federation for GitHub Actions. Create the pool and provider, restrict it to one repository and let that identity impersonate the deployer:

```bash
gcloud iam workload-identity-pools create github-pool --location=global --display-name="GitHub"

gcloud iam workload-identity-pools providers create-oidc github-provider \
  --location=global --workload-identity-pool=github-pool \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository" \
  --attribute-condition="assertion.repository=='retail/infra'"

gcloud iam service-accounts add-iam-policy-binding \
  tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com \
  --role="roles/iam.workloadIdentityUser" \
  --member="principalSet://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/github-pool/attribute.repository/retail/infra"
```

The workflow then authenticates with the provider name and service account, with no secret stored:

```yaml
permissions:
  id-token: write
  contents: read
steps:
  - uses: google-github-actions/auth@v2
    with:
      workload_identity_provider: projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/github-pool/providers/github-provider
      service_account: tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com
```

Grant an AWS workload read access to one bucket by creating an AWS provider in a pool and a binding that lets the matching AWS role impersonate a reader service account. Generate the credential configuration file for the client:

```bash
gcloud iam workload-identity-pools create-cred-config \
  projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/aws-pool/providers/aws-provider \
  --service-account=reader@ecom-data-dev-4823.iam.gserviceaccount.com \
  --aws --output-file=aws-wif-config.json
```

The file holds no secret, only instructions on how to exchange the AWS credential. For GKE Pods, grant a role to the Kubernetes identity directly:

```bash
gcloud projects add-iam-policy-binding ecom-web-prod-4821 \
  --role="roles/storage.objectViewer" \
  --member="principal://iam.googleapis.com/projects/PROJECT_NUMBER/locations/global/workloadIdentityPools/ecom-web-prod-4821.svc.id.goog/subject/ns/shop/sa/catalog"
```

Finally, delete the old key and block new ones with the organization policy from lesson 4.2.

### Selecting the method

| Situation | Method |
|---|---|
| Person needs higher rights briefly | Impersonation |
| CI/CD on GitHub, GitLab, Azure, AWS | Workload Identity Federation |
| Pod in GKE | Workload Identity Federation for GKE |
| People from another IdP | Workforce Identity Federation |
| Legacy tool that only accepts a key | Last resort, short-lived and monitored |

Record the identity you found and the missing permission in the ticket, so the fix can be repeated in other environments such as staging and production.

Then close the ticket with the fix.

```oca-lab
{
  "id": "ace-l-4-2b-keyless-auth",
  "type": "branch",
  "title": "Choose keyless authentication over service account keys",
  "prompt": "Select the recommended Google Cloud authentication mechanism for each workload.",
  "trademark": "Illustrative browser simulation based on Google Cloud documentation. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage, and Cloud IAM are trademarks of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "A GitHub Actions CI pipeline deploys Cloud Run services in Google Cloud. How should it authenticate without storing long-lived JSON keys in secrets?",
      "choices": [
        {
          "label": "Workload Identity Federation (OIDC token exchange)",
          "next": "s2",
          "verdict": "best",
          "outcome": "Zero static keys stored",
          "explain": "Workload Identity Federation exchanges GitHub's short-lived OIDC token for temporary Google Cloud credentials."
        },
        {
          "label": "Download a service account JSON key and paste into repo secrets",
          "verdict": "avoid",
          "outcome": "Long-lived credential risk",
          "explain": "User-managed SA keys never expire by default and violate security best practices."
        }
      ]
    },
    "s2": {
      "prompt": "A developer running gcloud locally needs to temporarily run one Terraform plan with a deployer service account's permissions. What is the safest approach?",
      "choices": [
        {
          "label": "Service account impersonation (--impersonate-service-account)",
          "verdict": "best",
          "outcome": "Audited short-lived credentials",
          "explain": "Grant roles/iam.serviceAccountTokenCreator on the target SA to let the developer impersonate it without downloading a key."
        },
        {
          "label": "Share a downloaded SA key file over chat",
          "verdict": "avoid",
          "outcome": "Unrevocable key sprawl",
          "explain": "Sharing static JSON keys breaks auditability and invites leaks."
        }
      ]
    }
  }
}
```

## Operational gotchas to watch for

- **Federation without an attribute condition.** Any repository on the same issuer could request tokens. Restrict by repository, branch or subject.
- **Granting Token Creator to everyone.** It equals the permissions of the service account. Grant narrowly.
- **Confusing the roles.** `serviceAccountUser` is to attach or run as; `serviceAccountTokenCreator` is to impersonate.
- **Leaving the old key active after migration.** Delete it and confirm no use.
- **Using the pool name in place of the project number.** Principal identifiers use the project number.
- **Long-lived federated token lifetime.** Keep defaults and short sessions.

:::warning Enforce iam.disableServiceAccountKeyCreation organization-wide
User-managed service account JSON keys do not expire by default and are a top source of cloud credential leaks when accidentally committed to Git or shared in chat. Enforce the `iam.disableServiceAccountKeyCreation` organization policy constraint at the organization or production folder level and adopt keyless alternatives.
:::

:::predict An existing Kubernetes cluster running on AWS needs to read datasets in Google BigQuery without downloading a permanent Google Cloud JSON key. Which Google Cloud feature enables secure cross-cloud access?
**Workload Identity Federation**. Configure a Workload Identity Pool and AWS provider trusting the AWS IAM role, then bind that federated principal to a least-privilege Google Cloud service account via `roles/iam.workloadIdentityUser`.
:::

For local admin testing, prefer **service account impersonation** (`gcloud compute instances list --impersonate-service-account=SA_EMAIL`), which generates short-lived tokens and logs both the human caller and the impersonated service account in Cloud Audit Logs.

Keep **Workload Identity Pool** attribute conditions tightly scoped to your exact repository owner, branch, or AWS account ID so external tokens from unrelated forks or test accounts can never exchange into production Google Cloud credentials. Audit **Service Account Key** usage metrics monthly in Cloud Monitoring to confirm zero legacy static JSON keys remain active across production projects.

Monitor Cloud Audit Logs for unexpected `GenerateAccessToken` spikes on high-privilege service accounts so unusual impersonation patterns trigger rapid security review before lateral movement occurs.

:::exam-lens What the exam tests
- Replace service account keys with impersonation or federation.
- Know the role required to impersonate and the role to attach.
- Configure Workload Identity Federation with an attribute condition.
- Choose Workforce versus Workload federation by who or what authenticates.
- Use GKE Workload Identity Federation for Pods.
:::
