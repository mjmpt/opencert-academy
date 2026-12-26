---
id: cks-l-034
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-5.3
lang: en
title: Constrain image sources and verify signed artifacts
summary: Combine approved registry policy with signature checks that bind a trusted identity to exact image content.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/containers/images/
  title: Images (Kubernetes)
  checked: '2026-12-13'
  expect:
  - imagePullSecrets
- url: https://docs.sigstore.dev/cosign/verifying/verify/
  title: Verifying Signatures (Sigstore)
  checked: '2026-12-13'
  expect:
  - cosign verify
  - certificate-identity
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
A payment company finds several workloads pulling images from personal namespaces and public registries. The platform team has selected an internal registry for production, but developers still need a clear release path and operators need a way to reject images that were not approved. You are asked to restrict image sources and verify that a release signature matches both the trusted publisher and the exact image.
:::

## What you need to know

### Registry restriction is a policy problem

A registry is a location from which a container image can be obtained. Kubernetes image references can name a registry, repository, and tag or digest. Restricting sources means deciding which locations are permitted and enforcing that decision across every way workloads enter the cluster. A naming convention in a deployment template helps developers, but it does not by itself prevent an alternate manifest or controller from requesting another source.

Enforcement can occur in admission policy, a policy controller, or a platform-specific control that evaluates workload specifications. Define allowed registry hosts and repositories, account for system images and approved exceptions, and test the policy against representative workloads. A deny rule that blocks required control-plane or observability images can interrupt operations. Conversely, an allow rule that accepts every repository under a broad public host may fail to constrain ownership.

Authentication and authorization are related but separate. Private registry credentials let an authorized workload pull content. Kubernetes supports `imagePullSecrets` in a Pod specification, and those Secrets must be in the same namespace. Credentials do not establish that an image is approved or signed. A user who can create Pods and access a broad pull secret may have more access than intended, so use scoped credentials and restrict who can read or attach them.

### Tags, digests, and signatures

A tag is useful for humans and release channels, but it can be reassigned. A digest is a content identifier. A signature can bind an assertion from a signer to an artifact, commonly including the image digest. Verification should check the cryptographic signature and the expected trust identity or public key. In keyless Sigstore workflows, identity and OIDC issuer constraints help define which workload or publisher is trusted.

A valid signature does not automatically mean an artifact meets every local rule. The policy must decide which identities are trusted, which issuer is accepted, whether the signature refers to the requested digest, and what to do when verification is unavailable. Verification proves a relationship under the configured trust model. It does not prove the build was free of vulnerabilities or that a trusted identity was uncompromised.

Cosign documentation gives `cosign verify` as the general image verification command and documents identity-based verification flags. By default, Cosign validates that the digest in the signature payload matches the image. Do not disable claim checks merely to make a failing verification pass. Investigate whether the wrong image, identity, issuer, or signature was supplied.

### Where controls fit

Registry allowlisting narrows where content may come from. Signature verification establishes a trusted publisher and content relationship. Vulnerability scanning assesses known component risks. Provenance can describe how an artifact was built. These controls answer different questions and are strongest when combined. A trusted signature on an unreviewed public image may meet an identity check while violating organization policy.

| Control | Decision it supports | Typical failure to investigate |
|---|---|---|
| Registry allowlist | Is this source location approved? | Unexpected host or repository path |
| Pull credentials | Can this workload retrieve private content? | Missing, overbroad, or expired credentials |
| Digest pinning | Is this the exact content reviewed? | Tag moved or digest differs |
| Signature verification | Did a trusted identity sign this content? | Identity, issuer, signature, or digest mismatch |
| Vulnerability policy | Does known risk exceed the accepted threshold? | Advisory match or stale scan result |

## How it works in practice

Start by inventorying current image references from Deployments, StatefulSets, DaemonSets, Jobs, and admission paths used by the platform. Categorize approved internal registries and necessary system sources. Agree on exception ownership and expiry. Then enforce the registry rule at admission so a workload cannot bypass it by using a different deployment tool. Test rejection in a nonproduction namespace and check audit events before broad enforcement.

For an approved image, resolve the release to a digest and verify its signature before promotion. An identity-based Cosign check has this general form:

```sh
cosign verify registry.example.com/payments/api@sha256:REPLACE_WITH_APPROVED_DIGEST \
  --certificate-identity=release-bot@example.com \
  --certificate-oidc-issuer=https://issuer.example.com
```

Replace the illustrative identity and issuer with values obtained from the organization’s signing workflow. Do not copy the example identity into production policy. The Sigstore verification guide documents these flags and explains that image verification validates the digest claim by default. A successful local command is useful evidence, but production admission should apply the same trust constraints to the exact image reference that will run.

Configure the deployment path to use the verified digest rather than a mutable tag. Require the admission control to evaluate the requested image and reject it when the source is disallowed or required signature verification fails. Keep the signer identity list small and review changes to it. Log the workload, namespace, digest, policy result, and verification reason without recording credentials.

Private image pulls require separate configuration. If the workload uses a namespace-scoped pull secret, verify that the Secret exists in that namespace and that only authorized service owners can use it. Kubernetes documents `imagePullSecrets` as the Pod-level mechanism for private registries. Avoid embedding registry passwords in manifests committed to source control. Where the platform uses node-level credential providers instead, document that trust boundary and test node replacement behavior.

Roll out in stages. First run policy in audit mode if available and report noncompliant references to their owners. Migrate each image to the approved repository and signed release process. Then enforce rejection and monitor denied requests. Keep a break-glass path controlled by incident procedures, with explicit approval and an expiration, rather than a permanent wildcard exemption.

```oca-lab
{
  "id": "cks-l-034-branch-lab",
  "type": "branch",
  "title": "Signed image admission",
  "prompt": "The approved registry has the ticketed digest, but verification reports a staging identity.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "The approved registry has the ticketed digest, but verification reports a staging identity.",
      "choices": [
        {
          "label": "Hold it and confirm issuer and certificate identity against the approved production workflow before verifying the same digest again.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "Verification remains fail-closed",
          "explain": "Registry location and ticket do not prove signer identity. Resolve the mismatch from release process evidence."
        },
        {
          "label": "Allow every identity from the signing provider because the digest matches the ticket.",
          "verdict": "avoid",
          "outcome": "Trust scope becomes too broad",
          "explain": "Broad identity acceptance can admit artifacts from unrelated workflows."
        }
      ]
    },
    "resolution": {
      "prompt": "Verification now passes for the same digest and production identity. What should change control preserve?",
      "choices": [
        {
          "label": "Record registry, digest, expected issuer and identity, verification result, policy revision, and approver.",
          "verdict": "best",
          "outcome": "Approval can be reproduced",
          "explain": "The digest and trust conditions let another reviewer repeat the decision."
        },
        {
          "label": "Record only the image tag and a screenshot.",
          "verdict": "avoid",
          "outcome": "A tag can move, and a screenshot omits reproducible identity and policy context.",
          "explain": "Verification cannot be tied to content"
        }
      ]
    }
  }
}
```

A source restriction and a signature check answer different operational questions. Admission policy can reject an image reference outside an approved registry, but a registry can contain artifacts from several teams and workflows. Signature verification should bind the exact digest to the expected issuer and signer identity. When verification fails, retain the command output, policy revision, image digest, and time of the check. Compare those values with the release pipeline record and certificate identity before deciding whether the cause is a wrong artifact, a changed identity, or a verification configuration error. Each explanation calls for a different correction. Rebuilding is appropriate only when the artifact is wrong; changing trusted identity is appropriate only after the release owner confirms a documented workflow change. Retest the original digest after configuration review so a transient pass does not conceal that the content changed.

Keep a known-good verification example in the release procedure so operators can distinguish an identity mismatch from an unavailable transparency or registry service. Record who owns each recovery step and when policy changes took effect.

:::predict Admission accepts the approved registry, but verification of the ticketed digest reports release-bot@staging.example while policy expects release-bot@prod.example. What is the safe disposition?

Hold the candidate. Confirm issuer and signer identity against the approved production workflow, then verify the exact digest again. Registry location and ticket metadata do not resolve a signing identity mismatch.
:::

:::warning Common pitfalls
- **Allowing a registry host without repository scope.** Review namespace and repository ownership too.
- **Assuming pull authentication is artifact approval.** Add separate signature and policy checks.
- **Verifying a tag and deploying a tag.** Verify and deploy the same immutable digest.
- **Trusting any certificate from an issuer.** Constrain the expected signer identity and issuer.
- **Disabling claim checks after a mismatch.** Find the mismatch and verify the intended artifact.
- **Enforcing an untested deny rule cluster-wide.** Audit, migrate known workloads, then enforce with a recovery procedure.
:::

:::exam-lens Exam focus
- Differentiate registry restrictions, pull authentication, and artifact trust.
- Explain why a digest provides a stable reference while a tag can move.
- Verify signatures using an explicitly trusted key or identity and issuer.
- Apply policy consistently to workloads and account for operational exceptions.
:::

## Summary

- Allowlist the registries and repositories that platform owners have approved.
- Pull credentials grant access to content but do not validate its publisher.
- Pin the digest that was reviewed and signed.
- Signature verification checks content against a configured trust identity.
- Combine source policy, signatures, provenance, and vulnerability assessment.
- Test policy changes in stages and keep exceptions narrow and reviewable.
