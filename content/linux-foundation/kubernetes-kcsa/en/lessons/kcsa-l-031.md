---
id: kcsa-l-031
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-4.6
lang: en
title: Trace paths to sensitive Kubernetes data
summary: Identify how API permissions, Secret mounts, node access, and application
  behavior expose sensitive data.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/secret/
  title: Secrets
  checked: '2026-12-13'
  expect:
  - Secret data
- url: https://kubernetes.io/docs/concepts/security/secrets-good-practices/
  title: Good practices for Kubernetes Secrets
  checked: '2026-12-13'
  expect:
  - Restrict Access for Secrets
  - Use separate namespaces to isolate access to mounted secrets.
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: Role Based Access Control Good Practices
  checked: '2026-12-13'
  expect:
  - Avoid providing wildcard permissions when possible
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
A regional health provider receives an audit finding after an application support account retrieves a database credential from a production namespace. The account was meant to inspect Pod health, but a broad Role also allowed it to read Secrets. The team must trace where that credential could travel and reduce exposure without disrupting the service.
:::

## What you need to know

### Sensitive data has several paths

A Kubernetes Secret is an API object intended to hold confidential values such as passwords, tokens, and keys. Calling an object a Secret does not by itself make every path to it safe. A user with permission to read the object can obtain its data through the API. A Pod that references the Secret may receive the value in a mounted volume or environment variable. A process with access to that mount can read it, and software can then copy it into logs, crash reports, or a request to another system.

Think in terms of the data path and the identity at every step: administrator or automation to API server, API server to etcd, kubelet to Pod, and application process to its dependencies. Each hop has a separate control. RBAC governs API requests by authenticated users and service accounts. Namespace boundaries scope names and many permissions. Pod specification controls which Secret a workload references. Node access can expose workload files and runtime state. Application behavior controls whether data leaves the intended process.

Base64 encoding in a Secret manifest is a representation, not confidentiality. Anyone who can read the encoded value can decode it. Kubernetes documentation describes encryption at rest as an additional control that must be configured for the cluster. Encryption does not replace authorization. A principal that is allowed to read a Secret through the API can still receive its plaintext after the API server processes that request.

### Authorization, namespace, and workload scope

A Role grants permissions within one namespace, and a RoleBinding attaches a Role to users, groups, or service accounts. A ClusterRole can describe permissions across the cluster or be bound within a namespace. Review the actual verbs and resources. A rule granting `get`, `list`, or `watch` on `secrets` has data exposure implications. `list` and `watch` can reveal multiple Secret objects, even if the caller only expected to inspect one workload. Wildcards make later API additions relevant to an old grant, so specific resource and verb lists are easier to audit.

Namespace separation helps only when permissions and workload references respect that separation. A Pod cannot mount a Secret from another namespace by simply naming it. However, an identity with read rights in multiple namespaces can query those objects. Likewise, a user allowed to create or alter Pods in a namespace may arrange for a Pod to use a Secret in that namespace and make the value available to a process. Do not equate “cannot directly get Secret” with “cannot cause a workload to use Secret.” Evaluate the caller's full set of permissions and admission controls.

### Storage and process exposure

By default, Kubernetes Secret data is stored unencrypted in etcd unless encryption at rest is configured. Protect etcd backups, access to the control plane, and the encryption configuration and keys. A backup can outlive the cluster and become a separate disclosure path. Encryption at rest limits exposure from storage theft, but it does not prevent an authorized API response or an application from printing a credential.

Secret volumes are generally a narrower exposure than environment variables because only containers that mount the volume receive it. A mounted Secret is still readable by the process running in that container, and a privileged or compromised process may copy it elsewhere. Environment variables can be inherited by child processes and may appear in diagnostic output. Neither delivery method should be treated as a complete secrecy boundary. Prefer mounting only required keys into only the required container, and avoid giving a workload access to unrelated credentials.

A Secret value can also leak through source control, build logs, shell history, support bundles, or application telemetry before Kubernetes receives it. A Secret created with `kubectl` from a command line may be exposed by local process or shell practices. Operators should avoid placing real values in manifests committed to a repository. Use controlled secret provisioning, limit access to the deployment pipeline, and rotate a credential if its exposure is suspected.

## How it works in practice

A support team requests read access to Pod status in the `payments` namespace. The first step is not to add a convenient broad role. Inspect existing bindings and evaluate the proposed identity using a non-secret authorization check:

```sh
kubectl auth can-i get secrets \
  --as=system:serviceaccount:payments:support-reader \
  -n payments
kubectl auth can-i list secrets \
  --as=system:serviceaccount:payments:support-reader \
  -n payments
```

These checks ask the API authorization layer whether the identity may perform the verb. They do not retrieve data, and they do not prove that the service account token is safe from other paths. Check the binding and referenced Role, then give the support identity only the Pod permissions needed for its ticket. For example, a namespaced Role can allow `get` and `list` on Pods without mentioning Secrets:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: support-pod-reader
  namespace: payments
rules:
- apiGroups: [""]
  resources: ["pods"]
  verbs: ["get", "list"]
```

Before binding it, confirm that support does not need `pods/exec`, Pod creation, or mutation. Those permissions can create other routes to data. Review the service account attached to each Pod, and disable automatic service account token mounting where the workload does not need Kubernetes API access. If it does need access, provide narrow RBAC in the relevant namespace.

Then inventory Secret references in workload specifications and compare them with service ownership. Check both volumes and `env` or `envFrom` fields. Confirm that each consuming container needs the values it receives. Inspect application logging and crash reporting paths with a test credential, not a production credential. Ensure that routine diagnostics redact secret values. For suspected disclosure, revoke or rotate the external credential first, then investigate API audit events and application logs.

| Exposure path | Primary control | Review evidence |
|---|---|---|
| API read of a Secret | Narrow RBAC and authenticated identities | Roles, bindings, and authorization checks |
| Secret mounted into a Pod | Limit references and containers | Pod templates and namespace ownership |
| etcd disk or backup | Encryption at rest and backup controls | API server encryption configuration and backup handling |
| Compromised node or process | Node hardening and least privilege | Node access, runtime configuration, and incident records |
| Application log or telemetry | Redaction and safe diagnostics | Log tests using synthetic markers |
| Repository or build output | Secret provisioning and pipeline access control | Repository history and build permissions |

### Secret access during support

In the payments namespace, the support identity is approved for Pod status during a daytime incident. The access review shows a RoleBinding to a Role that includes `get` on Secrets. The application Pod mounts one database Secret, while its peer Pod does not. The support request record shows no need to inspect credentials. One reviewer argues the actual exposure is limited because the Secret is mounted by only one container; another points to the API permission, which is independent of the mount. The binding is the decisive evidence for direct API access. Remove Secret verbs from the support role, retain the Pod permissions needed for the ticket, and verify authorization again. The workload mount still deserves a separate review because its process can read that value.

:::predict Which control directly explains why the support identity could retrieve the database Secret, despite the mount being limited to one Pod?
The Role granted `get` on Secrets and its RoleBinding attached that grant to the support identity. Pod mount scope limits workload delivery, but it does not cancel API authorization. Removing that verb from the bound role addresses the demonstrated path; the mount remains a distinct workload exposure to assess.
:::

:::warning Common pitfalls
- **Treating base64 as encryption.** Decode any sample value mentally during review and configure encryption at rest for stored data.
- **Granting `list` because the caller needs one item.** Prefer a narrowly named permission only when the workflow supports it, and consider whether a controller can perform the operation instead.
- **Assuming namespaces alone isolate credentials.** Review cross-namespace bindings, cluster-scoped rights, Pod creation, and node access.
- **Giving every container the same mount.** Mount only necessary keys in the specific container that consumes them.
- **Assuming encryption at rest prevents API disclosure.** Keep RBAC and audit controls because authorized API reads still return usable values.
- **Rotating only the Kubernetes object after a leak.** Revoke or rotate the external credential itself, then remove exposed copies and inspect the disclosure route.
:::

:::exam-lens Exam focus
- Trace a sensitive value from API object through storage, Pod delivery, and application use.
- Distinguish encoding from encryption and authorization.
- Identify the exposure created by Secret read permissions, especially broad `list`, `watch`, and wildcard grants.
- Recognize why namespace separation must be paired with scoped identities and workload permissions.
- Select layered controls that protect both stored data and runtime access.
:::

## Summary

- A Secret has multiple exposure paths, each with a control and an owner.
- Base64 is reversible encoding and does not provide confidentiality.
- RBAC should name only the required resources and verbs.
- A Pod that can mount a Secret makes its value available to the relevant process.
- etcd encryption protects stored data but cannot replace API authorization.
- Credential rotation and path investigation are both needed after suspected disclosure.
