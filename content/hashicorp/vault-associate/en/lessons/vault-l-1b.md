---
id: vault-l-1b
exam: vault-associate
exam_version: "Vault Associate 003; Vault 1.19"
objective_ids: [vault-1b]
lang: en
title: "Choose an auth method from the client trust boundary"
summary: "The client identity and trust boundary drive method selection."
origin: ai-draft
sources:
  - url: https://developer.hashicorp.com/vault/docs/auth/approle
    title: AppRole authentication (HashiCorp Vault)
    checked: 2026-12-12
    expect:
      - The default endpoint is auth/approle/login . If this auth method was enabled at a different path
  - url: https://developer.hashicorp.com/vault/docs/auth/jwt
    title: JWT/OIDC authentication (HashiCorp Vault)
    checked: 2026-12-12
    expect:
      - Once a JWT has been validated as being properly signed and not expired
  - url: https://developer.hashicorp.com/vault/docs/auth
    title: Auth Methods (HashiCorp Vault)
    checked: 2026-12-12
    expect:
      - Auth methods can be enabled/disabled using the CLI or the API.

review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A release engineering group is moving a deployment task from a shared shell host to an isolated runner. The old job uses an employee LDAP password stored in its environment. The architecture review asks which identity evidence the new runner can present, and who can withdraw it if the runner is compromised.
:::

## What you need to know

### Start with evidence, not product labels

Selecting an auth method is a trust-design decision. Begin by writing down what the client can actually present at runtime. Is it a user completing an interactive sign-in? A cloud instance with platform identity? A pod with a Kubernetes service account? A signed JWT from a continuous-delivery system? Or a process that can only receive a provisioned secret?

Next identify the issuer or authority behind that evidence. Vault must be configured to trust the right source and validate the relevant credential. A method name that sounds appropriate does not prove that the configured issuer, audience, role, or credential delivery matches the running client. The design is complete only when the team can explain both how login succeeds and how access is withdrawn.

Separate authentication constraints from the permissions granted after login. A role or method configuration limits which credentials may authenticate. Token policies limit what the resulting token can do. These layers should both be narrow, but they solve different problems. A valid release runner should not automatically receive access to every path used by every pipeline.

### Compare common machine choices

| Evidence available to the process | Likely method pattern | Questions before choosing |
|---|---|---|
| Signed claims from a trusted issuer | JWT | Does Vault validate issuer, audience, signature, and required claims? |
| Interactive browser login through an identity provider | OIDC | Can the user complete the browser redirect and callback flow? |
| RoleID and provisioned SecretID | AppRole | How are SecretIDs delivered, rotated, and kept out of logs? |
| Cloud platform identity | Cloud-specific auth | Can the workload obtain an identity bound to its runtime? |
| Kubernetes service account evidence | Kubernetes auth | Is the service account and cluster trust configured correctly? |

These are patterns, not automatic prescriptions. A cloud method is useful when the workload really runs on the supported platform and the team can validate its identity there. Kubernetes auth is useful when the job runs as a pod and its service account is the intended principal. If a workload runs in a generic external runner, those methods may not describe its evidence.

### AppRole and its operational burden

AppRole authenticates an application or machine using a RoleID and, when configured, a SecretID. The RoleID identifies the role and is not equivalent to a password. The SecretID is sensitive credential material and needs controlled distribution. The team must understand the role's SecretID requirements and constraints rather than treating a RoleID alone as sufficient proof.

AppRole can suit a system that lacks a federated identity source. Its cost is operational: someone or something must deliver, protect, rotate, and revoke the SecretID. If the runner is ephemeral, bootstrap can inject it at launch, but that does not make the injection channel irrelevant. Avoid putting values in image layers, source control, build logs, or command history. A rotation procedure should include the running jobs and the old credential's retirement.

### JWT and OIDC serve related but different flows

A JWT is a signed set of claims. Vault's JWT auth configuration can verify tokens against a trusted issuer or key configuration and apply role conditions to claims. Audience and subject constraints help ensure a token minted for one service is not accepted for an unrelated use. The operator should reason from the actual claims the runner receives, not from assumptions about its name in a deployment system.

OIDC uses an identity provider flow commonly designed for a human to sign in through a browser. The browser interaction and callback matter. A noninteractive process with a preexisting signed assertion often needs JWT login semantics instead. Both relate to identity providers, but the client interaction differs. Selecting OIDC for a headless job can fail even when the issuer is otherwise trusted.

### Evaluate lifecycle and failure handling

A method choice should include the control plane that provisions and disables credentials. Ask what happens when an employee leaves, a runner is replaced, a cloud role changes, or an issuer rotates signing keys. Also ask how an expired token is detected and which team can repair a failed trust mapping. A method whose credential exists only in one administrator's memory is not a repeatable service design.

Consider the failure behavior before the migration window. If a claim changes, should login fail closed? Which logs or audit records help identify the mismatch without disclosing tokens? Can a rollback restore the prior identity path without reviving an employee password shared among jobs? These questions make the selection operational, not merely syntactic.

## How it works in practice

For the isolated release runner, the platform team first confirms that each run receives a signed assertion from its delivery system. They inspect a non-production example to identify issuer, audience, subject, and any stable project claim. The Vault administrator configures a JWT role with the expected issuer trust, an audience constraint, and claim binding for the release project. The resulting token gets only the `release-read` policy needed to fetch deployment inputs.

If the platform cannot provide that assertion, the fallback decision is an AppRole dedicated to this runner. The owner establishes a protected bootstrap path for SecretID delivery, sets a rotation trigger, and tests revocation before production use. They do not reuse one role for unrelated pipelines merely because the same runner service hosts them.

A simplified role configuration illustrates the trust dimensions. Values must match the issuer and claims actually used in the environment:

```text
vault write auth/jwt/role/release \
    role_type="jwt" \
    bound_audiences="vault" \
    user_claim="sub" \
    token_policies="release-read" \
    token_ttl="15m"
```

During the change window, the team tests one intended login and confirms the resulting identity context and policy. Then it tests that an assertion with the wrong audience or project claim is rejected. This negative test checks the trust boundary. A separate authorized read confirms the token policy works. The evidence is the claims expected, role used, policy name, and outcomes, with the bearer token omitted from logs.

The runbook names the identity provider owner, Vault role owner, credential disable procedure, and alert path for rejected logins. If a future platform change alters claims, the team knows which dependency to review before deployment failures start.

### Diagnostic follow-up

A release runner's JWT login fails after the delivery platform changes its assertion audience. The role still binds the expected project claim, but the observed non-production assertion names a different audience than the role configuration. Compare issuer, audience, subject, and project claim from the approved test evidence with the JWT role constraints. Do not loosen every bound claim or switch to an employee password as a quick fix. Ask the identity provider owner to confirm the intended audience, then update the specific role constraint through review and test both the intended assertion and a wrong-project assertion. If the platform cannot provide stable signed evidence, evaluate a dedicated AppRole and its protected SecretID lifecycle separately.

:::predict A non-production runner assertion has the expected project claim but a different audience from the JWT role, and login is rejected. What should be compared before changing trust settings?
Compare the observed issuer, audience, subject, and project claim with the role's exact constraints, using approved non-production evidence. Confirm the audience with the identity provider owner, then update only the justified constraint and test the intended and wrong-project cases. Do not remove unrelated bindings.
:::

```oca-lab
{
  "id": "vault-l-1b-trace-a-workload-login",
  "type": "branch",
  "title": "Trace a workload login trust mismatch",
  "prompt": "Use approved non-production assertion evidence to isolate the role constraint.",
  "trademark": "Illustrative Vault access administration exercise based on HashiCorp Vault documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A runner login fails. The non-production assertion has the expected project claim but an audience different from the role. What should be compared first?",
      "choices": [
        {
          "label": "Remove all claim bindings so any runner can log in.",
          "verdict": "avoid",
          "outcome": "This would broaden the trust boundary beyond the approved project.",
          "explain": "Keep unrelated issuer and project constraints intact."
        },
        {
          "label": "Replace the runner identity with an employee password.",
          "verdict": "avoid",
          "outcome": "A human password does not provide an appropriate unattended workload lifecycle.",
          "explain": "Use the platform's signed workload evidence or a dedicated AppRole design."
        },
        {
          "label": "Compare observed issuer, audience, subject, and project claim with the exact JWT role constraints.",
          "verdict": "best",
          "outcome": "The check isolates the trust mismatch without weakening unrelated claims.",
          "explain": "Confirm the expected audience with the identity provider owner.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The provider owner confirms the new audience is intended for this runner. What controlled validation should follow?",
      "choices": [
        {
          "label": "Update only the audience constraint through review, then test the intended project assertion and a wrong-project assertion in non-production.",
          "verdict": "best",
          "outcome": "The change is narrow and includes positive and negative trust checks.",
          "explain": "Record role and outcome metadata without saving the assertion or bearer token."
        },
        {
          "label": "Remove project binding as well so rollout is less likely to fail.",
          "verdict": "avoid",
          "outcome": "The change authorizes unrelated projects without supporting evidence.",
          "explain": "Preserve the project scope and test it explicitly."
        },
        {
          "label": "Copy the assertion into the change ticket for later debugging.",
          "verdict": "avoid",
          "outcome": "Assertions can act as credentials and should not be retained in the ticket.",
          "explain": "Record only safe claim names and test outcomes."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Choosing AppRole for every workload without checking for platform identity. Prefer evidence that is bound to the runtime when available.
- Treating any decodable JWT as trusted. Signature verification and role constraints must match the configured issuer.
- Choosing OIDC for a headless runner that cannot complete an interactive browser flow.
- Assuming RoleID is a secret and neglecting SecretID controls. Protect the sensitive credential and its delivery path.
- Giving a method role broad policy access because many jobs share the same runner. Scope the token to the specific task.
- Forgetting to document who can revoke or rotate the evidence. A login design needs an owner and an exit path.
:::

:::exam-lens Exam focus
- Select methods by the identity evidence a client can present.
- Compare AppRole bootstrap credentials with JWT or platform-issued evidence.
- Distinguish interactive OIDC from noninteractive JWT login.
- Identify issuer, audience, claims, or SecretID delivery as relevant trust checks.
- Keep login constraints distinct from token policy permissions.
:::

## Summary

- Method choice follows runtime evidence and the authority that issues it.
- AppRole uses a RoleID and may require a protected SecretID.
- JWT roles can bind trusted signed claims to the client context.
- OIDC is suited to interactive provider sign-in flows.
- Plan credential rotation, failure diagnosis, and revocation with the method.
