---
id: kcsa-l-020
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-3.3
lang: en
title: Authenticate users and workloads to the API server
summary: Trace how Kubernetes authentication maps credentials to an identity and distinguish
  human access from service account access.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/authentication/
  title: Authenticating
  checked: '2026-12-13'
  expect:
  - objects which represent normal user accounts
- url: https://kubernetes.io/docs/concepts/security/
  title: Security
  checked: '2026-12-13'
  expect:
  - Concepts for keeping your cloud-native workload secure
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
A media company is moving its deployment process from a shared administrator kubeconfig to individual engineer access. A workload also needs to read a small set of configuration data from the Kubernetes API. The security engineer must explain which credentials identify each caller and where authentication ends before permissions are evaluated.
:::

## What you need to know

### Authentication establishes a request identity

Every Kubernetes API request must be authenticated or treated as anonymous, when anonymous access is enabled. Authentication plugins inspect credentials and associate identity attributes with the request, such as a username, UID, groups, or extra fields. These values identify the caller to later authorization checks. Authentication itself does not decide whether the caller may list Pods or modify a Deployment.

Normal user accounts are not Kubernetes API objects. Organizations generally manage human identities outside the cluster, then connect them to Kubernetes through credentials and authentication integration. This is different from a ServiceAccount, which is an API object that represents a workload identity. A valid client certificate can identify a human username from its subject common name. Certificate validity and trust chain matter, and RBAC still determines the actions available to that authenticated identity.

Kubernetes can accept multiple authentication methods. Common choices include X.509 client certificates, bearer tokens, service account tokens, OpenID Connect tokens, authentication webhooks, and an authenticating reverse proxy. The API server can use more than one authenticator. The first successful authenticator handles the request, and operators should not depend on a particular ordering among enabled modules.

### Human credentials and integrations

A client certificate is useful when an organization has a certificate issuance and rotation process. The API server trusts a configured client CA. The certificate identifies a user, and groups can be conveyed through certificate attributes according to the cluster's authentication arrangement. Protect the private key as an identity credential. If an engineer leaves or a key is exposed, the organization needs a revocation or replacement process appropriate to its certificate setup.

Bearer tokens are presented by clients as credentials. They may be JWTs or tokens validated through an integration. OpenID Connect allows an external identity provider to issue tokens that Kubernetes can validate according to configured issuer and audience details. A webhook authenticator lets an external service validate a token and return the user identity. An authenticating proxy can handle a protocol that the API server does not natively process and pass identity information through configured headers. These integrations require careful trust boundaries. For example, the API server must only trust identity headers from the intended proxy, and the proxy must authenticate its own upstream users.

For client-side protocols that client-go does not natively support, kubeconfig can invoke an exec credential plugin. The plugin obtains or refreshes credentials and returns them to the Kubernetes client in the expected ExecCredential format. It handles a client-side exchange; a compatible API-server-side authenticator must still understand or validate the resulting credential. Installing a plugin alone does not add a new authentication method to the cluster.

### ServiceAccounts identify workloads

A ServiceAccount is namespaced and can be assigned to a Pod through `spec.serviceAccountName`. The API server and admission behavior make credentials available to workloads according to the cluster configuration. A Pod's process can then present its bearer token to the API server. Service account authentication produces a username in the `system:serviceaccount:<namespace>:<name>` form and membership in service account groups.

Use a dedicated ServiceAccount for a workload that calls the API. Then bind only the required permissions to it through RBAC. A token proves which ServiceAccount is making the request. It does not grant broad access by itself; authorization policy determines what the identity may do. If a Pod does not need to call the Kubernetes API, disable automatic token mounting for that Pod or ServiceAccount where appropriate. This reduces exposure if application code is compromised.

Modern clusters can provide short-lived, bound service account tokens to Pods. Avoid treating a long-lived credential as a convenient generic password. Tokens should be protected from logs, image layers, source control, and unnecessary Secret access. Someone who obtains a usable token can act as that identity until the token expires or becomes invalid under the cluster's validation behavior.

### Authentication failures differ from authorization failures

A rejected or missing credential can produce an authentication failure. A caller that authenticates successfully but lacks permission receives an authorization denial. This distinction helps incident response. Inspect the active kubeconfig context, credential plugin, certificate or token validity, and API server authentication configuration for identity failures. For authorization failures, inspect RBAC bindings and the exact verb, resource, namespace, and identity involved.

A successful `kubectl` command as an administrator does not prove that the same action works for an application identity. Test with the intended kubeconfig context or ServiceAccount and a narrowly scoped operation. Avoid resolving a 403 by handing out a human administrator kubeconfig. First confirm that the caller is the intended identity, then grant only the needed authorization.

## How it works in practice

The media company creates a ServiceAccount for its deployment observer in the `release` namespace, then references it from the Pod template. An administrator reviews the identity separately from its RoleBinding. This fragment selects the workload identity without embedding a credential in the image:

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: release-observer
  namespace: release
---
apiVersion: v1
kind: Pod
metadata:
  name: release-check
  namespace: release
spec:
  serviceAccountName: release-observer
  containers:
  - name: check
    image: registry.example.invalid/ops/checker:v1
```

In production, use an approved image registry and verify its provenance. The example focuses on the identity field. A Role and RoleBinding should grant only the specific read action that the process needs. Do not bind a service account to `cluster-admin` just to make an initial connectivity test pass.

To inspect the chosen identity and check its authorization as an administrator, use:

```sh
kubectl get pod release-check -n release -o jsonpath='{.spec.serviceAccountName}{"\\n"}'
kubectl auth can-i get configmaps -n release --as=system:serviceaccount:release:release-observer
```

The first command reports the ServiceAccount named by the Pod spec. The second asks the authorization layer whether that identity can perform a specific request. It does not mint a token or authenticate the workload itself. A real verification also checks Pod events, token projection behavior, and application logs without printing credential contents.

For a human user, inspect the kubeconfig context and credential source without copying private keys or tokens into tickets. When an exec plugin is configured, verify that the expected binary is installed and returns the version requested by kubeconfig. The API server must accept the resulting credential. A client-side plugin can fail before the request reaches the API server, while an invalid token can be rejected during authentication. A `kubectl auth can-i` result depends on the identity presented and the authorization configuration, so record the context used during the check.

| Credential path | Typical identity | Main operational concern |
|---|---|---|
| Client certificate | Human or automation user | Protect and rotate the private key and certificate |
| OIDC or webhook token | Federated human or service identity | Configure issuer or validation integration and audiences correctly |
| Exec credential plugin | Identity returned by external client integration | Install trusted plugin and configure server-side validation |
| ServiceAccount token | Namespaced workload identity | Limit RBAC permissions and prevent token exposure |

## Worked incident: evidence before change

A reporting job starts successfully but receives a forbidden response when it tries to read ConfigMaps in its own namespace. Pod inspection confirms that the template names the intended ServiceAccount. The application log contains no token value, and the API response includes the workload identity. A developer argues that the token is invalid because the operation failed. The administrator checks authentication evidence and confirms that the request is authenticated as the expected ServiceAccount. A separate authorization check for that identity and exact resource returns no permission. The RoleBinding is in a different namespace, so its scope does not grant the requested namespaced access. The team creates or corrects a narrowly scoped RoleBinding in the workload namespace for the required read operation, then verifies that the job can read the intended ConfigMap and cannot perform an unrelated write. It does not replace the identity with a human admin credential or grant cluster-admin. If authentication evidence had instead shown an unknown or missing identity, the next investigation would have been token projection and API server validation, not RBAC. The case's response and identity settle that branch. The ticket records the caller, namespace, verb, resource, and binding scope, but never records credential material. This distinction prevents a common escalation path: treating every forbidden response as a token problem and broadening credentials before checking the authorization decision. The workload keeps its dedicated identity, and its permission is limited to the API read it actually needs.

:::predict The reporting job's request is authenticated as its intended ServiceAccount, but the exact ConfigMap read is denied. Its RoleBinding exists in another namespace. What should the administrator change?
Bind a namespaced Role granting only the required ConfigMap read to that ServiceAccount in the workload namespace, then verify the read and an unrelated denied action. Authentication already established the correct identity; the binding scope explains the authorization denial.
:::

:::warning Common pitfalls
- **Assuming Kubernetes stores human user objects.** Normal users are usually external identities represented by credentials. Manage their lifecycle through the identity and certificate systems in use.
- **Treating authentication as permission.** A valid credential establishes identity. RBAC or another authorizer still decides whether the requested operation is allowed.
- **Using a ServiceAccount for engineers.** ServiceAccounts are API-managed workload identities. Use the organization's human identity integration for people.
- **Giving every Pod the same powerful identity.** Assign a dedicated ServiceAccount and bind minimal permissions per workload.
- **Assuming an exec plugin changes API server behavior.** It supplies client credentials. The cluster still needs an authenticator capable of accepting them.
- **Debugging all failures as RBAC.** Authentication failures mean the API server could not establish the requested identity. Confirm credentials before changing permissions.
:::

:::exam-lens Exam focus
- Explain how authentication associates request credentials with a username, groups, and related attributes.
- Distinguish Kubernetes-managed ServiceAccounts from externally managed normal users.
- Recognize certificates, bearer tokens, OIDC, webhooks, proxies, and client credential plugins as authentication paths.
- Separate authentication from authorization and identify the different symptoms of failure.
- Select a dedicated workload identity and keep its credentials and RBAC scope limited.
:::

## Summary

- Kubernetes authentication establishes the identity associated with an API request.
- Normal user accounts are generally managed outside the Kubernetes API.
- ServiceAccounts are API objects used as workload identities.
- Client certificates, tokens, OIDC, webhooks, proxies, and exec plugins support different credential paths.
- An exec plugin supplies client credentials but does not configure server-side trust.
- Authentication identifies a caller; authorization decides what that caller may do.
