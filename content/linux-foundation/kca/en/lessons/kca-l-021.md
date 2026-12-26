---
id: kca-l-021
exam: kca
exam_version: Current public KCA domains and competencies; no outline revision date stated
objective_ids:
- kca-5.4
lang: en
title: Verify image signatures and digests
summary: Configure image verification around trusted signers, scoped image references, and immutable digests.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/policy-types/cluster-policy/verify-images/
  title: 'ClusterPolicy Verify Image Rules: Overview'
  checked: '2026-12-13'
  expect:
  - imageReferences
  - mutateDigest is set to true
  - Sigstore Cosign supports public keys, certificates, and keyless attestors
- url: https://kyverno.io/docs/policy-types/cluster-policy/verify-images/sigstore/
  title: 'ClusterPolicy Verify Image Rules: Sigstore'
  checked: '2026-12-13'
  expect:
  - Cosign
  - public key
  - attestors
- url: https://kyverno.io/docs/policy-types/image-validating-policy/
  title: ImageValidatingPolicy
  checked: '2026-12-13'
  expect:
  - matchImageReferences
  - attestors
  - validationConfigurations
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
A regional health-services company runs workloads from a private OCI registry. During a routine image rollout, an operator discovers that the deployment uses a mutable tag and that the build signing key is not documented in the cluster change record. The platform team needs an admission rule that accepts only images from the application registry when Kyverno can verify a trusted signature, while recording exactly which policy behavior depends on its installed Kyverno version.
:::

## What you need to know

### Verification proves a relationship, not general safety

An image signature lets a verifier check that an image digest is associated with a signer or signing identity that the policy trusts. It does not prove that the image is free of vulnerabilities, that its source code was reviewed, or that its runtime behavior is safe. Those claims require other evidence and controls. Keep the claim narrow: the configured attestor verified the signature for this image reference under the verification rules in force.

In the `ClusterPolicy` API, a rule can use `verifyImages`. The rule selects image references, declares trusted attestors, and can declare signed attestations with conditions. Cosign public-key signing, certificate-based signing, and keyless identities are distinct trust arrangements. A key-based policy trusts possession of a configured public key's matching private key. A keyless policy verifies certificate identity and issuer constraints. The choice should reflect how the build system authenticates and how the organization protects its signing identity.

Kyverno's current documentation also describes the newer `ImageValidatingPolicy` API. It uses a different schema and CEL expressions. The legacy `ClusterPolicy` material remains useful where a course objective or installed environment uses that API, but a new deployment should first check the installed Kyverno release, CRDs, and current migration guidance. Do not copy fields between these APIs as if they were interchangeable.

### Match the intended images narrowly

`imageReferences` contains patterns for images covered by a verification rule. Scope the pattern to the registry and repositories that the team owns. A broad wildcard can unexpectedly include sidecars or images from unrelated registries. A narrow pattern is easier to explain during incident response and easier to test against representative Pods.

`required` controls whether a matching image must be verified. `verifyDigest` requires a digest form during validation. `mutateDigest` can resolve a tag and mutate the resource to use the resolved digest. The current documented default for `mutateDigest` is true. Digests make the selected artifact immutable, so the exact content admitted can be tied to the content the signer signed. A tag such as `stable` can point to different content later; a digest identifies a particular manifest.

Mutation and validation have separate roles. Kyverno performs image verification in the mutation phase so it can resolve and add a digest. It then uses validation to enforce required verification and digest checks. Other mutation rules can alter the reference before verification. This order matters when a policy rewrites an old registry hostname to a new one. Test the final reference and admission outcome, not just the input YAML.

### Attestors define the trust boundary

An attestor entry tells Kyverno which cryptographic identity can establish a signature. With a public key, protect the corresponding private key in the build environment and rotate trust deliberately. With keyless signing, constrain both the certificate identity and its issuer. A certificate from a trusted issuer alone can be too broad if many identities use that issuer.

When a rule lists multiple attestor entries, the count setting controls how many entries must verify; when omitted, all listed entries are required. This is different from putting multiple keys in one entry, which can represent alternatives within that entry. Read the nesting carefully. For a two-person release process, the policy should express the intended threshold explicitly and the team must test both accepted and rejected cases.

Attestations are signed metadata associated with an image, such as provenance or a software bill of materials. Signature verification establishes who signed the attestation. Conditions inspect claims in its JSON payload. A valid signature does not automatically make every claim true or acceptable. Specify the exact predicate or field that matters, such as the expected repository identity, and reject missing or mismatched values.

### Registry access and operational behavior matter

Kyverno needs to retrieve image metadata and signature material from the registry or configured repository. Private registries therefore require credentials that Kyverno can use. Verify network access, credential scope, and how the selected Kyverno version handles failures. Registry unavailability can affect admission latency or outcomes, so include a controlled test in the change plan.

Verification caches can reduce repeated remote lookups. A cached success is still bounded by the cache configuration and policy inputs. When investigating a newly revoked key or changed remote signature, account for cache lifetime and policy changes. Do not assume a cached result immediately reflects every registry-side event.

## How it works in practice

The security team publishes application images under `registry.example.net/payments/`. Its build pipeline signs each image with a protected Cosign key. The cluster administrator first checks that the installed Kyverno version supports the fields below and that the ClusterPolicy CRD is installed. The example uses the legacy ClusterPolicy schema. Supply the organization approved public key through its reviewed policy configuration; key material is intentionally omitted here.

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: verify-payments-images
spec:
  validationFailureAction: Enforce
  background: false
  rules:
    - name: verify-payments-signature
      match:
        any:
          - resources:
              kinds:
                - Pod
      verifyImages:
        - imageReferences:
            - "registry.example.net/payments/*"
          required: true
          verifyDigest: true
          mutateDigest: true
          attestors:
            - entries:
                - keys:
                    publicKeys: |-
                      -----BEGIN PUBLIC KEY-----
                      -----END PUBLIC KEY-----
```

The administrator reviews the policy against the CRD schema before applying it. They run it first in a non-production cluster with one signed image, one unsigned image, one image from another repository, and one image whose tag is moved after signing. The expected result is that the trusted signed image is admitted and pinned to its digest. The unsigned matching image is rejected in enforcement mode. The out-of-scope image is not covered by this rule. The changed tag must resolve to content whose signature satisfies the configured trust check.

A safe rollout starts with a representative inventory. Record the image references used by Deployments, StatefulSets, Jobs, and direct Pods. Confirm whether admission auto-generation or a separate controller policy covers each workload kind in the chosen API and release. A Pod-only match may still protect controller-created Pods at admission, but test it with the actual controller templates. Then deploy in audit or reporting mode where supported by the selected release, review the results, correct registry and signer gaps, and move to enforcement through a reviewed change.

For a failed admission, inspect the Kyverno policy report and controller logs using the installed release's documented commands. Separate a cryptographic rejection from a registry authentication problem, a network timeout, or a pattern mismatch. Each points to a different remedy. Do not weaken the trusted identity condition merely to clear an unexplained error.

| Control | What it establishes | What it does not establish | Operational check |
|---|---|---|---|
| Signature verification | A trusted signer signed the image content | Image is vulnerability-free | Verify expected signer and digest |
| Digest enforcement | The selected image content is immutable | The content is approved | Check digest against release record |
| Attestation condition | Signed metadata has required claims | Claims are independently correct | Verify predicate and build identity |
| Registry credentials | Kyverno can retrieve private artifacts | Retrieved artifacts are trustworthy | Test least-privilege read access |

:::predict A Deployment references `registry.example.net/payments/api:stable`. Admission reports that verification failed. The build record says the image was signed, but it does not include the digest or signing identity; a known-good image from another repository is admitted; the registry is reachable; and the policy's image pattern covers only `registry.example.net/payments/*`. Which evidence should the administrator collect before changing policy scope?
Keep the scope narrow while collecting the exact submitted image reference and resolved digest, the signature or attestation associated with that digest, the configured attestor identity, and the Kyverno verification result. A build record that merely says signed does not establish that the specific digest was signed by an identity trusted by this policy. The other repository's admission is consistent with the pattern and does not test the payments rule. Registry reachability makes a general outage less likely, though credentials and access to signature material still need checking for this repository. Compare the policy and signing configuration with the installed Kyverno API version. Test a known signed digest and an intentionally untrusted digest in a controlled namespace. Do not widen the image pattern or weaken required verification to make the tag pass.
:::

:::warning Common pitfalls
- **Trusting a registry namespace as proof of signature.** Registry location is a match condition, not cryptographic evidence. Configure and test an attestor.
- **Using a mutable tag as the release identity.** Tags can move. Enable digest mutation and require digest validation when that matches the release design.
- **Accepting any certificate from a popular issuer.** Constrain the identity and issuer to the approved build workflow.
- **Confusing an image signature with an attestation condition.** Verify the signer and inspect the specific metadata claim separately.
- **Copying legacy fields into the newer policy API.** Confirm the resource kind and installed schema before adapting examples.
- **Enforcing before observing real workloads.** Inventory images and test both expected success and failure paths before a production rollout.
:::

:::exam-lens Exam focus
- Explain how `verifyImages` relates image patterns, attestors, signatures, and attestations.
- Distinguish mutable tags from content-addressed digests and identify digest-related settings.
- Select a key-based or identity-based trust model from the signing workflow described.
- Diagnose whether a failure concerns trust, scope, registry access, or policy version.
:::

## Summary

- Image verification checks a configured signature trust relationship for matching images.
- Attestors define accepted signing authorities; attestations add signed claims to inspect.
- Digest mutation can pin a tag to immutable image content.
- Registry matching, credentials, and network availability affect practical admission.
- `ClusterPolicy` and `ImageValidatingPolicy` use different schemas; verify the installed API before deployment.
- Test real controller workloads and negative cases before enforcing a new rule.
