---
id: cnpa-l-010
exam: cnpa
objective_ids:
- cnpa-2.2
lang: en
title: Establish workload identity for secure service communication
summary: Use workload identities, mutual authentication, and network controls as complementary protections.
origin: ai-draft
sources:
- url: https://spiffe.io/docs/latest/spiffe-about/overview/
  title: SPIFFE Overview
  checked: '2026-12-13'
  expect:
  - mutually authenticate
  - short lived cryptographic identity documents
- url: https://spiffe.io/docs/latest/spire-about/spire-concepts/
  title: SPIRE Concepts
  checked: '2026-12-13'
  expect:
  - Workload registration
  - node attestation
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Kubernetes Network Policies
  checked: '2026-12-13'
  expect:
  - NetworkPolicy
  - network plugin
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPA curriculum, unversioned
---

:::brief Scenario
A healthcare software company runs a patient scheduling API and a billing service in Kubernetes. A security review finds that traffic is encrypted at the external gateway, but east-west service calls rely on namespace boundaries and rotating shared credentials. The platform team needs to establish which workloads may communicate, verify their identities, and constrain network reachability during a staged rollout.
:::

## What you need to know

### Identify workloads independently of location

A workload is a running service or process that needs to communicate with another service. Its IP address and node can change as a scheduler replaces pods or moves work. An IP-based allowlist may still be useful as a network control, but it does not provide a stable identity for a process. SPIFFE defines an identity framework for software systems in dynamic and heterogeneous environments. A SPIFFE ID gives a workload a portable identity that can be used across infrastructure boundaries.

A SPIFFE Verifiable Identity Document, or SVID, carries cryptographic identity material. The SPIFFE specifications include X.509 and JWT forms. Workloads can use these identities to authenticate peers, for example through a TLS connection or signed tokens. Mutual TLS authenticates both endpoints during a TLS handshake when both sides present acceptable credentials and validate the other side. Encryption protects data in transit; authentication tells each endpoint which identity it is communicating with. Encryption without correct identity validation can protect a connection to the wrong service.

SPIRE is one implementation of the SPIFFE APIs. It performs node and workload attestation and issues SVIDs when configured conditions are met. Registration entries associate a SPIFFE ID with selectors describing properties the workload must possess. Attestation evaluates information about the node and process against those selectors. Treat selectors as identity rules that must match the intended deployment. A broad selector can issue a powerful identity to more workloads than the operator intended.

### Identity and network policy solve different problems

A service identity answers who is connecting. A network policy answers which network traffic is permitted according to the policy model implemented by the cluster. Kubernetes NetworkPolicy objects express rules for pod traffic, but enforcement depends on a networking plugin that implements the NetworkPolicy API. Merely creating a policy object does not ensure that the installed network implementation enforces it. Verify the cluster's CNI capability and test both allowed and denied paths.

Use layered controls. Network policy can reduce reachability so unrelated pods cannot open connections. Workload identity and mutual TLS can authenticate a peer even when packets can reach the destination. Authorization then decides what an authenticated identity may do, such as call a particular API operation. These are separate decisions. A successful TLS handshake does not mean the client should be allowed to read every record. Likewise, a network policy does not prove that the process at an allowed address is the expected service.

Identity lifecycle matters. Short-lived credentials reduce the period in which a stolen credential remains useful, but they require reliable issuance, renewal, trust configuration, and clock behavior. Avoid manual long-lived certificates copied into container images. Images are replicated, scanned, cached, and retained, so embedded credentials are difficult to rotate and may be exposed to unrelated consumers. A workload should obtain identity through a controlled runtime mechanism and should fail safely when it cannot renew or validate required credentials.

Trust domains define administrative identity namespaces. Two organizations may use distinct trust domains and need an explicit trust relationship before their workloads accept one another's identities. Do not equate matching service names across clusters with the same trusted identity. Verify the issuer, trust bundle, identity path, and authorization mapping at each side of a connection. Federation can bridge trust domains, but it must be deliberate and limited to the identities and purposes required.

| Control | Decision it supports | Example failure if used alone |
|---|---|---|
| Network policy | Which pod traffic may flow? | Allowed traffic may still come from an unintended process |
| Workload identity | Which service is the peer? | An authenticated peer may have excessive application permissions |
| Mutual TLS | Are both peers authenticated and is traffic protected in transit? | A valid peer may call an unauthorized operation |
| Application authorization | Which actions may this identity perform? | A permitted action may be reachable from too many network locations |
| Secret rotation | How long is exposed credential material useful? | Poorly scoped identity remains dangerous after each rotation |

## How it works in practice

The platform team starts with a service map: scheduling calls billing on a documented API port, while neither service needs to accept connections from arbitrary workloads. The team confirms the cluster network plugin supports Kubernetes NetworkPolicy and identifies the namespaces, pod labels, and service ports used by the deployment. It tests a deny-by-default rule in a staging namespace before changing production traffic.

The identity team defines distinct SPIFFE IDs for the scheduling and billing workloads. Its SPIRE registration entries use selectors that match the actual runtime identity properties in the environment. The team reviews whether the selectors distinguish the intended workload from unrelated pods. It then verifies that each process receives the expected SVID and that its trust bundle contains the issuer accepted by the peer. These checks occur in staging with test requests and observable handshake results.

The authorization layer maps the scheduling identity to the limited billing API operations it needs. Billing rejects connections with missing or untrusted identity material and rejects authenticated clients outside the authorization rule. This provides a clear separation: network policy narrows the possible path, TLS validates workload identity, and application policy limits actions. The team also verifies certificate renewal before the existing identity expires, then observes the renewal across a pod restart.

A staged verification matrix helps prevent a one-sided test from producing false confidence:

```text
Test case                                  Expected result
scheduling identity to billing API        TLS succeeds, allowed operation succeeds
unknown workload to billing API           network path denied or identity rejected
scheduling identity to unrelated API      authenticated, authorization denied
billing identity to scheduling API        denied unless explicitly required
expired or untrusted identity             handshake rejected
```

A Kubernetes NetworkPolicy could select the billing pods and limit ingress to scheduling pods on the required port. The following fragment is illustrative. Labels and port must match the deployment, and policy behavior must be confirmed with the cluster's networking implementation.

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: billing-ingress
  namespace: patient-services
spec:
  podSelector:
    matchLabels:
      app: billing
  policyTypes:
    - Ingress
  ingress:
    - from:
        - podSelector:
            matchLabels:
              app: scheduling
      ports:
        - protocol: TCP
          port: 8443
```

This policy selects destination pods in `patient-services` and allows ingress from matching source pods in the same namespace. It does not itself configure TLS, verify SPIFFE IDs, or authorize API methods. If scheduling is in another namespace, the selector needs an explicit namespace selector as well. If the cluster's network plugin does not enforce NetworkPolicy, the object may be stored by the API without providing the expected packet filtering. A test from both an allowed and a disallowed source is part of rollout validation.

During rollout, deploy enforcement in a way that preserves a recovery path. First observe current service communication and remove accidental dependencies. Then apply the policy and verify expected requests, denied probes, service health, and telemetry. Configure identity validation and authorization independently, ideally in a mode that reports mismatches before blocking if the chosen implementation supports it. Move to enforcement only after the actual workload identities and trust roots are confirmed. Keep the change record clear about the rollback trigger and who can approve an exception.

An incident response should distinguish identity failure from reachability failure. A connection timeout may indicate network policy, routing, or an unavailable endpoint. A TLS alert may point to trust or certificate validation. An application 403 after a successful handshake points toward authorization. Logs should avoid private key material and tokens. Record identity names, policy decisions, and correlation identifiers that help operators diagnose the issue without exposing secrets.


### Worked case: a service-to-service request times out

A billing Pod can resolve the hostname of a reporting service, but requests to its API time out. The deployment ticket says the new service identity was granted access yesterday. The application log shows repeated connection timeouts, not authorization denials. DNS lookup returns the expected service address. A teammate proposes widening the reporting service account role, while another proposes allowing all egress from the billing namespace.

Those changes target different layers and neither is justified by the current evidence. Identity authorization controls what an authenticated principal may do. Network policy controls permitted traffic paths. A timeout can indicate a blocked path, a listener problem, an incorrect port, or a destination that is not ready. An authorization failure usually has a response or audit evidence that identifies the denied operation, though the exact signal depends on the application. The operator checks the reporting service endpoints and finds ready endpoints on the expected port. A controlled connection from an approved diagnostic workload in the same namespace succeeds, while the billing Pod cannot establish the connection. The billing Pod’s labels match an egress policy selector that permits DNS but omits the reporting destination.

The team narrows the fix to the intended destination and port, then tests from the billing workload. It leaves the role unchanged because no denied API action was observed. It also avoids opening all egress, which would mask the missing policy path and grant unrelated reachability. If the narrow rule does not resolve the timeout, the next checks are the effective Pod labels, policy selection, destination port, and service endpoints. This order makes each change answer a question. The case demonstrates that “identity was changed recently” is temporal evidence, not proof of an authorization fault. Check the symptom at the layer that can produce it, then use a scoped correction and verify the same request again.

:::predict Given successful DNS, ready endpoints, and a timeout isolated to one workload, which layer should be checked first?

Inspect the billing Pod’s effective egress policy selection and permitted destination and port. The evidence points to reachability. Leave identity permissions unchanged unless an authorization denial is observed.
:::

:::warning Common pitfalls
- **Treating a namespace as an authenticated identity.** A namespace is a useful organizational boundary, but peer authentication still requires a trustworthy identity mechanism.
- **Assuming NetworkPolicy always enforces itself.** Confirm the network plugin supports it and validate allowed and blocked flows.
- **Using broad workload selectors.** Review which processes could satisfy each selector and scope registration to the intended service.
- **Confusing encryption with authorization.** TLS protects and authenticates a connection; application rules still decide permitted actions.
- **Embedding long-lived credentials in images.** Obtain short-lived identity at runtime and verify renewal and trust configuration.
- **Testing only the successful request.** Negative tests reveal whether unintended sources or identities are also accepted.
:::

:::exam-lens Exam focus
- Distinguish workload identity, transport encryption, network reachability, and application authorization.
- Explain how SPIFFE IDs and SVIDs support service authentication across changing infrastructure.
- Describe SPIRE registration and attestation at a conceptual level.
- Recognize that Kubernetes NetworkPolicy enforcement depends on a supporting network plugin.
- Choose layered controls and test both permitted and denied communication paths.
:::

## Summary

- Workload identities remain meaningful as pods and addresses change.
- SPIFFE defines identities and SVID formats; SPIRE is one implementation that attests and issues them.
- Mutual TLS can authenticate both peers and protect traffic in transit.
- Network policies constrain reachability but do not establish service identity.
- Authentication and authorization are separate decisions.
- Validate identity renewal, trust, and negative cases before enforcing a production change.
