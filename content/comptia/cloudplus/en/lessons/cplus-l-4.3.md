---
id: cplus-l-4.3
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-4.3]
lang: en
title: "Identity for the control plane and the data plane"
summary: "Splits management access from resource access, compares authentication and authorization models, and shows how a bastion host, a scoped role and an audit trail replace shared administrator credentials."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/entra/fundamentals/what-is-entra
    title: "What is Microsoft Entra (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "a cloud-based identity and access management service"
      - "provides authentication, policy enforcement, and protection"
      - "provides managed domain services like group policy"
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/introduction.html
    title: "What is IAM (AWS)"
    checked: 2027-01-02
    expect:
      - "securely control access to aws resources"
      - "control who is authenticated (signed in) and authorized"
  - url: https://learn.microsoft.com/en-us/entra/identity/authentication/concept-mfa-howitworks
    title: "How Microsoft Entra multifactor authentication works (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "prompt users and groups for additional verification"
      - "biometrics like a fingerprint or face scan"
  - url: https://www.rfc-editor.org/rfc/rfc6749
    title: "RFC 6749, The OAuth 2.0 Authorization Framework (IETF)"
    checked: 2027-01-02
    expect:
      - "access tokens are issued to third-party clients"
      - "requests a new access token"
  - url: https://learn.microsoft.com/en-us/azure/bastion/bastion-overview
    title: "What is Azure Bastion (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "secure connectivity over tls"
      - "using rdp/ssh over tls on port 443"
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_elements.html
    title: "IAM JSON policy elements reference (AWS)"
    checked: 2027-01-02
    expect:
      - "the order of the elements doesn't matter"
      - "can come before the action element"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Oakhurst Community College shared admin account

Oakhurst Community College runs its student records platform in one cloud subscription. In September a contractor's laptop was lost. The security team then found that four administrators shared one break-glass account, that two virtual machines had public addresses with SSH open because a bastion session was slow, and that a build pipeline still held a long-lived key with full rights on the subscription. The registrar's auditor asked one question: who can change the environment, who can read the records, and can you show the log for both? The college has a portal, a command line tool and an API, and until September it had treated all three as the same door.

:::

## Two planes and four doors into the account

A cloud account has a control plane and a data plane, and they fail in different ways. The control plane changes the shape of the environment: networks, virtual machines, policies, role assignments. The data plane reads and writes what the environment holds. An attacker who reaches the control plane can grant themselves the data plane, so the control plane usually deserves the stricter rule, not the looser one.

| Door | Plane | Credential in use | What it can reach |
|---|---|---|---|
| Web portal | Control | User sign-in, often with MFA | Everything the signed-in role allows |
| CLI on a workstation | Control | User token or access key | Same as the role behind the credential |
| API and SDK from a pipeline | Control | Service credential or workload identity | Whatever the pipeline role allows |
| SSH to a virtual machine | Data | Key pair or password on the guest | The host, its files and its network position |
| RDP to a virtual machine | Data | Guest account and password | The desktop session and anything it can open |
| Bastion session | Data, brokered | User sign-in, then RDP or SSH over TLS | One host at a time, logged in the session record |

The college's four shared administrators used one portal identity, so the trail could only say that the account changed something. Its two public SSH hosts were data plane doors standing open because the control plane allowed them. Both problems start with treating a door as a person.

## Authentication asks who, authorization asks what

Authentication proves the caller is who they claim. Authorization decides what that caller may do. AWS Identity and Access Management is a web service for controlling access to AWS resources, and it manages the permissions that decide which resources a user can reach while controlling who is authenticated and authorized. Microsoft Entra ID is a hosted service for identity and access management, and it handles authentication, policy enforcement and protection across users, devices, apps and resources. Both describe the same split: a verified identity first, a permission decision second.

The first identity in a new AWS account is the root user, which has complete access to every service and resource. AWS recommends against using it for everyday tasks. That recommendation is the lesson in one line: the most powerful credential should be the least used, held for the few tasks that require it and protected with MFA.

| Model | What the resource trusts | Where the password or key lives | Good fit |
|---|---|---|---|
| Local users | A record on the resource itself | On the host or service | Break-glass accounts, appliances, small isolated systems |
| Directory-based | A directory the resource can query | In the directory | Staff accounts in one organization |
| Federation with SAML | A signed assertion from an identity provider | At the provider, never at the resource | Browser-based single sign-on across many SaaS products |
| OpenID Connect | An identity token issued after an OAuth 2.0 flow | At the provider | Web and mobile applications that need an identity token |
| Token-based | A bearer token or API key presented on each call | In the client, or a secret store | Service-to-service calls and automation |
| Multifactor authentication | An additional factor checked during sign-in | On the user's device or another approved factor | Human sign-ins where policy requires it, especially remote access |

Multifactor authentication sits beside these identity models rather than replacing one. Entra multifactor authentication prompts for additional verification during sign-in, using methods from categories such as something the user knows, something the user has, or a biometric. A stolen password alone can then be insufficient. Conditional Access policy can apply the prompt under configured conditions. For example, an organization might require a second factor for an unmanaged device while allowing a registered corporate device under a different policy.

## Federation keeps the password at the provider

Federation means the resource does not receive the user's password during the federated sign-in flow. The user authenticates at an identity provider, which signs an assertion or issues a token that a trusting resource accepts. SAML is an assertion-based federation protocol. OpenID Connect adds an identity layer on top of OAuth 2.0 and is suited to applications that need an identity token.

Microsoft's identity family shows how the boundary moves with the audience. Entra ID serves staff and their apps. External ID handles customers and business guests. Workload ID covers applications, services and containers that need an identity of their own, which is how a GitHub Actions workflow can reach a subscription without a stored secret. The college's pipeline key is exactly that case: the pipeline proves who it is at run time and receives a short-lived credential instead of a key that never expires.

## Roles, groups and the token that delegates

Authorization has four common shapes. Role-based access control grants permissions to a role and assigns people to it. Group-based control grants to a group and manages membership. Discretionary control lets the owner of a resource grant access to others. OAuth 2.0 is a delegation framework rather than a role model: the resource owner approves, the authorization server issues an access token to the client, and the client presents that token to the resource server. RFC 6749 names the four roles, notes that access tokens can be issued to third-party clients with the resource owner's approval, and describes a refresh token that lets a client ask for a fresh access token after proving its identity to the authorization server.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "RegistrarReadsStudentRecords",
      "Effect": "Allow",
      "Action": ["s3:GetObject"],
      "Resource": "arn:aws:s3:::oakhurst-records/registrar/*",
      "Condition": {
        "StringEquals": { "aws:PrincipalTag/team": "registrar" }
      }
    }
  ]
}
```

A policy like that is a JSON document built from elements. AWS lists version, id, statement, sid, effect, principal, action, resource and condition, and notes that element order is not significant. Some pairs cannot appear together in one statement: action and notaction, principal and notprincipal, resource and notresource. The service can validate the syntax of a policy, and a separate analyzer checks for permissions that reach further than intended.

Two operational details matter at 3 a.m. IAM is eventually consistent: a change such as a new role or an edited policy takes time to replicate, so it should not sit in a critical path that expects the permission immediately. And a permission granted to a group is invisible in the console until you look at the group, which is why reviews fail on inherited access.

## Bastion hosts replace the public management port

Azure Bastion is a managed platform service that brokers RDP and SSH sessions to virtual machines inside a virtual network. It connects over TLS on port 443 from the portal or from the native SSH or RDP client on the administrator's computer, and the virtual machines it reaches need no public address, no agent and no extra client software. Because the host has no public address, it is not exposed to port scanning from the internet. Azure Bastion has four SKUs: Developer, Basic, Standard and Premium. Developer uses shared infrastructure and does not require a virtual network. Basic, Standard and Premium require a dedicated AzureBastionSubnet and a public IP address. Premium also supports private-only deployment without a public IP. Standard and Premium add native client connections and shareable links. Premium adds session recording. Choose a SKU against the required connection and deployment features, not as though there were only three tiers.

| Approach | Public address on the host | Credential at the host | Session record |
|---|---|---|---|
| Direct RDP or SSH from the internet | Yes | Guest password or key, often shared | None by default |
| VPN, then SSH or RDP | No | Guest password or key | Depends on the VPN |
| Bastion host in the network | No | User sign-in, then guest credential | Available at the premium tier |
| Bastion with session recording | No | User sign-in, then guest credential | Recorded for review |

The college chose the last row for the records subnet and removed the public addresses. That change does not authenticate anyone by itself; it moves the door behind an identity check, which is the part an auditor reads in a log.

## The audit trail and the review that follows it

Accounting is the third leg: who did what, when and from where. Control plane actions belong in the provider's management log, sign-ins belong in the identity provider's sign-in log, and privileged guest sessions belong in a session record or a forwarded host log. A trail that exists only on the host it describes is not evidence after a compromise, because root on that host can edit it.

Reviews turn the trail into a decision. The college counted its assignments before the first review:

```text
accounts with a role assignment = 1,200
average assignments per account = 3
total assignments = 1,200 x 3 = 3,600
review time per assignment = 20 seconds
total review time = 3,600 x 20 = 72,000 seconds = 20 hours
annual effort at one review per quarter = 20 x 4 = 80 hours
```

Twenty hours a quarter is affordable, and it is the reason to reduce assignments before the review rather than during it: a role removed at design time is a row nobody argues about four times a year. The first review found 214 assignments to accounts that had left or changed team.

Treat the disclosed key as an incident. After invalidation, compare the replacement role with observed calls. A 30-day report informs review but cannot prove unseen permissions are unnecessary. Ask the service owner about rare operations before removal.

:::brief Interactive IAM change review

The college's build pipeline used a key that appeared in a repository. Use this simulated decision path to choose the first response and then constrain the replacement identity. Each choice advances to the next decision. The exercise models decisions only. It does not connect to a cloud account or change credentials.

:::

```oca-lab
{
  "id": "cplus-iam-access-review",
  "type": "branch",
  "title": "Review a disclosed key and its replacement role",
  "start": "exposed",
  "nodes": {
    "exposed": {
      "prompt": "A pipeline key was committed to a repository and is still valid. What is the first safe response?",
      "choices": [
        {"label": "Keep the same key active in a vault and wait for the next scan", "verdict": "error", "outcome": "The secret still works.", "explain": "A vault secures storage, not a credential already disclosed.", "next": "replacement"},
        {"label": "Revoke or rotate it, update callers, then test the old key", "verdict": "best", "outcome": "Containment is verified.", "explain": "Invalidate it, update callers, and prove the former value fails.", "next": "replacement"},
        {"label": "Remove the visible line and assume history cleanup revokes the key", "verdict": "error", "outcome": "The credential remains active.", "explain": "Deleting text does not revoke a key or remove all history copies.", "next": "replacement"}
      ]
    },
    "replacement": {
      "prompt": "The replacement role has 46 actions, but 9 appeared in the last 30 days. How should the team narrow it?",
      "choices": [
        {"label": "Keep all 46 actions because the pipeline is trusted and monitored", "verdict": "error", "outcome": "The broad grant remains.", "explain": "Review permissions against task needs, not trust."},
        {"label": "Remove the other 37 actions now because the report did not observe them", "verdict": "error", "outcome": "A rare task may fail.", "explain": "A 30-day window may miss rare deployment or recovery work."},
        {"label": "Review the 37 unused actions with the owner, then test a narrower role", "verdict": "best", "outcome": "The role is reduced with evidence.", "explain": "Confirm the gap with the owner, narrow permissions, and test required operations."}
      ]
    }
  }
}
```

A vault does not revoke a key.

:::exam-lens Splitting identity questions into three parts

Objective 4.3 asks you to separate authentication, authorization and accounting, and to keep the control plane apart from the data plane. Ask what the caller is proving, what the caller may do, and what record survives the session. In OAuth 2.0 the authorization server issues the token and the resource owner approves it; the client does not authorize itself. A bastion host changes where the door is, not who may pass through it, and MFA is authentication rather than a permission. The common wrong turn is answering that a group membership authenticates a user, or that a session recording replaces authorization.

:::

## What the college changed in the September ticket

Four changes closed the finding. The shared account became named accounts with MFA plus a sealed break-glass pair. The pipeline exchanged its long-lived key for a workload identity scoped to one subscription and one storage prefix. The two public addresses were removed and SSH moved behind the bastion, with session recording on for the records subnet. Management, sign-in and bastion records were exported to an account administrators cannot write to.

Each change moves a decision from a shared secret to a named identity and leaves a record the auditor can read.
