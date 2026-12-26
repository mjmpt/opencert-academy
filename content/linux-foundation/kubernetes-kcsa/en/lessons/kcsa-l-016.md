---
id: kcsa-l-016
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-2.10
lang: en
title: Protecting Kubernetes client access
summary: Control kubectl and API client access by protecting kubeconfig credentials,
  contexts, and authentication mechanisms.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/organize-cluster-access-kubeconfig/
  title: Organizing Cluster Access Using kubeconfig Files (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Only use kubeconfig files from trusted sources.
  - The kubectl command-line tool uses kubeconfig files
- url: https://kubernetes.io/docs/reference/access-authn-authz/authentication/
  title: Authenticating (Kubernetes)
  checked: '2026-12-13'
  expect:
  - objects which represent normal user accounts
- url: https://kubernetes.io/docs/concepts/overview/kubectl/
  title: The kubectl command-line tool (Kubernetes)
  checked: '2026-12-13'
  expect:
  - kubectl translates your intent into one or more HTTP requests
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
A managed-service provider rotates an engineer off a customer account after a contract ends. The engineer's laptop still has several kubeconfig files and a shell shortcut that selects a production cluster. The security lead needs to remove the old access, reduce the risk of accidental commands against the wrong cluster, and establish a safe process for future client credentials.
:::

## What you need to know

### A client is a credentialed API caller

`kubectl` is a client for the Kubernetes API. It translates commands into API requests, authenticates, and receives results allowed to that identity. Controllers, dashboards, and custom programs also make API requests. Client security includes credentials and the authority granted to each identity.

Kubernetes distinguishes user identities from namespaced API objects. Normal user accounts are not represented by ordinary Kubernetes objects. An external identity provider or certificate process commonly supplies user identity, while Kubernetes service accounts are represented in the API and are intended for processes. Authorization is a separate step. Successful authentication proves an identity; it does not mean that identity should be allowed to read Secrets or change workloads. Use least-privilege authorization and remove access when a person or process no longer needs it.

### What kubeconfig contains

A kubeconfig organizes cluster connection information, user authentication configuration, and contexts. A context associates a cluster, a user, and optionally a default namespace. The current context tells `kubectl` which context to use when a command does not specify another. Context names are local labels, not proof of the identity or environment behind them. A context called `prod-readonly` can still point to a cluster where its user has write access.

By default, `kubectl` looks for `config` in `$HOME/.kube`. `KUBECONFIG` can name files, and `--kubeconfig` selects a file for an invocation. When files are merged, overlapping values follow kubeconfig merge behavior. Inspect the effective context and endpoint before sensitive work.

Kubeconfig can contain client certificates, private keys, bearer tokens, or an exec credential plugin configuration. Treat it as sensitive even if it points to a nonproduction cluster. A credential may be reused elsewhere, and an authentication plugin can invoke a local executable. Kubernetes documentation warns that a specially crafted untrusted kubeconfig can cause code execution or file exposure. Do not accept a file from an unknown ticket attachment and immediately run commands with it. Review its cluster URLs, certificate data, authentication fields, and any exec configuration through a trusted process.

File permissions help prevent casual local access, but do not replace credential expiration, host security, or revocation. Do not commit kubeconfigs or paste them into tickets. If exposed, identify reachable clusters, revoke or rotate the credential through its issuer, and review API audit records. Deleting one file does not invalidate a copied credential.

### Context selection and safe operation

Use context names that identify the environment, and verify the server endpoint. `kubectl config get-contexts` lists contexts and the current one. `kubectl config current-context` prints its name. `kubectl config view --minify` shows the current configuration and may expose credentials. `kubectl config use-context` changes the default for later commands.

For high-impact operations, specify the context explicitly with `--context` and consider a restricted configuration file. This makes the target visible in review. Verify the endpoint and identity through approved records. Use a read-only identity for routine inspection and controlled elevation for changes.

Authentication configuration can invoke credential plugins or depend on external providers. Control those binaries like other administrative tools. Prefer short-lived credentials where supported. Avoid putting tokens in command lines that may be captured by process listings or shell history. Use approved secret delivery with limited scope and rotation.

### Comparison of client access controls

| Control | Protects | Limitation |
|---|---|---|
| Kubeconfig file permissions | Local copies from other local accounts | Does not revoke copied credentials or constrain API permissions |
| Authentication credential rotation | Invalidates a compromised or departed identity credential | Must be performed by the system that issued or accepts it |
| Kubernetes authorization policy | Limits API actions available to an authenticated identity | Does not protect the credential from theft |
| Explicit context selection | Reduces ambiguity about the intended target | A context label can be misleading or stale |
| Endpoint verification | Helps confirm the API server destination | Does not determine what the identity may do |

## How it works in practice

The provider inventory shows the departing engineer used a user certificate through an external identity process. The team disables that identity and revokes the certificate according to the issuer's process. It reviews API audit data for the certificate identity and checks the corresponding authorization bindings. The team then removes the local file from managed devices and confirms no automation depends on that user's identity. Credential invalidation is the control that cuts off copied credentials; local deletion is cleanup.

For a new change, an engineer first lists the available targets and identifies the expected endpoint:

```sh
kubectl config get-contexts
kubectl config current-context
kubectl config view --minify
```

The last command may display sensitive configuration depending on the selected authentication method. Run it only in a trusted terminal and do not paste unredacted output into chat or tickets. The engineer checks the endpoint against the internal cluster inventory. A context name alone is not sufficient evidence.

The change request names the production context, so the operator pins it on commands and starts with a read-only check:

```sh
kubectl --context=customer-prod-readonly get namespaces
kubectl --context=customer-prod-readonly auth can-i get pods --all-namespaces
```

The authorization check asks whether the active identity can perform that API action. It is not a substitute for reviewing the change or confirming the cluster endpoint. If an operation requires additional permission, the operator obtains the approved temporary identity and runs a separately reviewed command with an explicit context. A shell alias that silently changes context is removed from the production procedure.

When a support ticket includes a kubeconfig, the responder does not run it directly. The responder inspects the file in an isolated review process, checks for unexpected `exec` commands and external endpoints, confirms the credential issuer, and requests a clean credential through the normal access channel. If the file has already been used, treat it as potentially compromised and follow credential revocation and audit steps. A YAML parser can help display fields, but parsing does not establish that the configuration is trustworthy.

At offboarding, the access owner compares identity provider membership, certificates or tokens, Kubernetes authorization, automation references, and audit evidence. The owner records the revocation result and tests that the old identity can no longer authenticate. This is stronger evidence than observing that a laptop no longer has a file. For a service account used by automation, trace the consuming workload before removal, then replace its credential or permissions without leaving an unowned long-lived token in a pipeline.

## Worked incident: evidence before change

A release engineer opens a ticket after a manifest apply returns a forbidden response. The engineer says the account was granted deployment access yesterday. The kubeconfig context points to the production cluster, but its user entry invokes an exec credential plugin that now exits with a missing executable error. In a separate terminal, an administrator's context successfully reads the Deployment. These facts create two hypotheses: the engineer's request is unauthenticated because the client cannot obtain credentials, or the engineer authenticated but lacks authorization. The administrator verifies the context and plugin path without asking the engineer to paste a token or key into the ticket. The plugin failure occurs before a usable credential is sent, so the forbidden result must be interpreted with the actual client output and API response rather than assumed to be a definitive RBAC denial. The team restores the approved plugin package from its trusted distribution channel and confirms that it returns the expected credential format. The engineer retries a narrowly scoped read and then the intended deployment action using the same context. If the authenticated request still returns forbidden, the administrator compares the identity, verb, resource, and namespace against the RoleBinding. It does not hand over the administrator kubeconfig as a workaround. The case is closed only after the engineer's intended identity is confirmed and the required action is authorized by a narrow binding. The ticket records context name, plugin version, response class, and the binding change, while excluding credential contents. This evidence-based sequence keeps client credential acquisition separate from server-side authorization.

:::predict The engineer's selected context invokes a missing exec credential plugin. The admin context works, but that does not prove the engineer's identity or permissions. What is the next diagnostic action?
Restore the approved client plugin, confirm it returns the configured credential format, and retry with the engineer's context before reviewing RBAC. The client cannot currently establish the intended request identity, so changing a RoleBinding or sharing an admin kubeconfig would be premature.
:::

:::warning Common pitfalls
- **Trusting a context name.** Verify the API endpoint and identity because local labels can be inaccurate.
- **Deleting a kubeconfig as revocation.** Revoke or rotate the credential at its issuer, then remove local copies.
- **Running an attachment immediately.** Inspect untrusted kubeconfig content, especially cluster URLs and exec plugin commands.
- **Assuming authentication grants only safe access.** Review authorization independently and grant only necessary API verbs and resources.
- **Printing credentials into tickets.** Redact sensitive values and use approved secret handling for diagnostics.
- **Removing a service identity without tracing consumers.** Find dependent automation, replace its credential deliberately, and confirm the old identity is no longer used.
:::

:::exam-lens Exam focus
- Distinguish client configuration, authentication, and authorization.
- Identify kubeconfig contexts and how `kubectl` selects a cluster and user.
- Recognize the risk of untrusted kubeconfig files and exec credential plugins.
- Choose credential revocation or rotation when access has been exposed or should end.
- Use context and endpoint checks to reduce wrong-cluster operations.
:::

## Summary

- Kubernetes clients authenticate to the API and then act within their authorization.
- Kubeconfig organizes clusters, users, and contexts and can contain sensitive credentials.
- Context names are labels; verify the endpoint and identity before privileged work.
- Untrusted kubeconfig files can create code execution or file exposure risks.
- Delete local copies as cleanup, but revoke exposed credentials through their issuer.
- Protect client credentials and use least privilege for both people and automation.
