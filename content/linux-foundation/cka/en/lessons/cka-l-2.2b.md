---
id: cka-l-2.2b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.2]
lang: en
title: "Secrets: handling sensitive workload data"
summary: "Create and consume Secrets by type, protect them with RBAC and encryption awareness, and avoid leaking values."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/configuration/secret/
    title: "Secrets (Kubernetes)"
    checked: 2026-12-13
    expect: ["A Secret is an object that contains a small amount of sensitive data"]
  - url: https://kubernetes.io/docs/tasks/configmap-secret/managing-secret-using-kubectl/
    title: "Managing Secrets using kubectl (Kubernetes)"
    checked: 2026-12-13
    expect: ["Managing Secrets using kubectl"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An application needs database credentials and a TLS private key. A developer commits both to git in a ConfigMap and the audit finds them within a day. The administrator moves values into Secrets, mounts them only where needed, restricts RBAC reads, and rotates the exposed credentials. Secret handling discipline is tested behaviour in CKA scenarios, including never printing values during troubleshooting.

## What you need to know

### Secrets store base64 encoded sensitive data

Secret data values are base64 encoded in YAML for transport safety; encoding is not encryption. Types include Opaque for generic values, kubernetes.io/tls for certificate and key pairs, kubernetes.io/dockerconfigjson for registry credentials, and service-account tokens. Creation via kubectl create secret supports literal, file, and docker registry flows. StringData accepts plaintext in apply files and stores encoded. The scenario creates a TLS Secret from cert and key files and a database credential Opaque Secret. Audit tooling flags committed Secrets in git as incidents regardless of encoding.

Base64 is encoding, not protection. Treat Secret YAML as sensitive material.

### Consumption mirrors ConfigMap patterns

Secrets mount as files into containers or inject as environment variables, with the same update semantics: volumes update live, env freezes at start. Mounted secret files have restricted permissions by default. Service account image pull secrets attach registry credentials at pod level. TLS Secrets pair with Ingress TLS termination by name reference. The administrator mounts the TLS Secret into the ingress controller pod only, keeping credentials out of application pods entirely. Least exposure means each Secret reaches only its intended consumers.

Mount secrets only into intended consumers. Exposure surface is a design choice.

### RBAC and etcd encryption bound the risk

Anyone with get secrets permission in a namespace can read every Secret there when not using restricted rules with resourceNames. RBAC design therefore limits secret reads tightly. etcd encryption with KMS providers protects data at rest in serious clusters. Rotation means updating the Secret and rolling consumers, plus revoking exposed credentials at issuers. The git exposure in the scenario requires rotating database passwords at the database itself, since deleting the ConfigMap does not unpublish history. Secret incidents are identity incidents, not YAML incidents.

RBAC reads of secrets deserve the tightest rules in your cluster.

### Troubleshooting never prints secret values

kubectl get secret -o yaml shows encoded values for authorised users; decoding is one command away, so output handling matters. Exam environments may check secret existence and consumer behaviour without requiring value reads. Descrive pods show secret references by name, enough for structural verification. The administrator verifies mounts by listing container files without catting private keys in tickets. Incident hygiene bans secret values from chat, tickets, and recordings. Knowing what not to print is professional CKA behaviour.

Verify secret references structurally. Values stay out of tickets and terminals on record.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the committed credentials incident, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the committed credentials incident as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Replace committed credentials with Secrets and rotate the exposed values.

1. Prepare protected local files outside version control. Check that db-password contains only the intended bytes, with no trailing newline. Create the Opaque and TLS Secrets from these files.
2. Mount the TLS Secret only into the ingress controller pod.
3. Inject database credentials as env vars into the application pod.
4. Restrict RBAC secret reads with resourceNames rules.
5. Rotate exposed credentials at the issuer and roll consumers.

```bash
kubectl create secret tls web-tls --cert=tls.crt --key=tls.key -n production
kubectl create secret generic db-creds --from-file=password=./db-password -n production
kubectl get secret web-tls -n production
kubectl describe pod -l app=ingress -n production | grep -i secret
```

Secret creation from files keeps values out of shell history and manifests. TLS type pairs cert and key under expected keys ingress expects. Describe output verifies references structurally without printing values. RBAC restriction and issuer rotation close the exposure created by the original git commit, because deletion alone never revokes leaked credentials.

| Type | Use | Key expectations |
|---|---|---|
| Opaque | Generic credentials | Arbitrary keys |
| kubernetes.io/tls | Certificate pairs | tls.crt and tls.key |
| dockerconfigjson | Registry pull credentials | Registry server entries |
| Service account token | API authentication | Managed token types |

## Common pitfalls

- **Committing Secrets to git.** Encoding does not protect history. Rotate issuers after exposure.
- **Printing values in tickets.** Encoded secrets decode anywhere. Reference names only.
- **Broad get secrets RBAC.** Namespace readers harvest every credential. Restrict with resourceNames.
- **Mounting secrets everywhere.** Exposure surface grows per consumer. Mount minimally.
- **Expecting env secret updates live.** Env freezes at start. Roll pods after rotation.

## Exam focus

- Create Secrets by type from literals and files.
- Mount and inject secrets only into intended consumers.
- Restrict secret reads with RBAC resourceNames.
- Rotate exposed credentials at issuers, not just in clusters.

## Summary

- The committed credentials incident comes first: read current cluster state before changing anything.
- **Secrets store base64 encoded sensitive data**: Secret data values are base64 encoded in YAML for transport safety; encoding is not encryption.
- **Consumption mirrors ConfigMap patterns**: Secrets mount as files into containers or inject as environment variables, with the same update semantics: volumes update live, env freezes at start.
- **RBAC and etcd encryption bound the risk**: Anyone with get secrets permission in a namespace can read every Secret there when not using restricted rules with resourceNames.
- **Troubleshooting never prints secret values**: kubectl get secret -o yaml shows encoded values for authorised users; decoding is one command away, so output handling matters.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
