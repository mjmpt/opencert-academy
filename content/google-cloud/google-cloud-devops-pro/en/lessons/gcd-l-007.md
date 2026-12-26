---
id: gcd-l-007
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.3
lang: en
title: Give Cloud Build private access to hybrid resources
summary: Choose a build execution network that can reach private dependencies without widening production access.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/build/docs/private-pools/use-in-private-network
  title: Using Cloud Build in a private network
  checked: '2026-12-13'
  expect:
  - create a private connection between the private pool and your managed VPC network
- url: https://docs.cloud.google.com/build/docs/overview
  title: Overview of Cloud Build
  checked: '2026-12-13'
  expect:
  - Private pools are private, dedicated pools of workers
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
A regional payments company runs integration tests against a private GKE cluster and an internal package mirror. Its default Cloud Build workers can reach public dependencies but cannot route to either private endpoint. The platform team needs a managed build environment with narrowly scoped connectivity and a predictable source address for firewall review.
:::

## What you need to know

### Pick the worker pool for the network requirement
Cloud Build runs steps in managed workers. The default pool is hosted and isolated per build, and is suitable when the build only needs public internet access. Its network customization is limited. A private pool is a dedicated, managed worker pool for a customer project. Google documents private pools as able to access resources in a private network when a private connection links the pool network and the managed VPC. The service still manages the worker infrastructure and scales it without the customer operating worker VMs.

The choice is about reachability and controls, not simply whether source code is confidential. A private pool is appropriate when a build must reach an internal repository, database, secret service, or private runtime. It does not automatically make every destination reachable. Routing, firewall rules, DNS, IAM, and service configuration still determine success. A private pool with no route to a dependency will fail just as a default worker would.

### Understand the network path
The pool has a Google-managed VPC. To connect it to your VPC, configure the private connection described in the Cloud Build documentation. Allocate a non-overlapping address range for the pool connection. The range matters because build workers need addresses and the connected network must route replies. Review existing subnet ranges, peerings, VPN routes, and private service ranges before choosing it. Address overlap can create an apparently intermittent problem when only some destinations are reachable.

For shared VPC, the project that owns the private pool must be attached to the host project containing that shared network. Treat this as a project and network ownership requirement. Granting a build service account access to a resource does not attach the project to the network. Conversely, network reachability does not grant permission to read an artifact or deploy a workload. Keep IAM and routing as separate checks during diagnosis.

VPC peering is not transitive. Suppose a private pool peers with a shared VPC, and a managed service is separately peered with that shared VPC. The pool cannot assume it can reach the managed service through the shared VPC. Google calls out this missing transitive peering behavior for private pools and managed services. A design may need a supported VPN or Interconnect path, or another documented service-specific connection. Verify the actual network topology before adding routes that cannot solve the peering limitation.

### Control egress deliberately
Private pools can be configured with `NO_PUBLIC_EGRESS`. This removes public internet access. It is useful when builds should only contact approved private destinations, but it can also prevent dependency downloads, source retrieval, or calls to public APIs. Inventory every build step's network dependencies before disabling public egress. Where internet access remains necessary, use firewall controls and approved mirrors to reduce exposure.

A static internal range can help when a destination allowlists source addresses. The internal address range is not the same thing as a promise about arbitrary external egress addresses. If an external vendor requires a reserved source IP, Google's guidance describes routing through a proxy VM. Confirm whether the destination is internal or external before designing an allowlist around the pool CIDR.

### Separate network access from build identity
A worker's network location does not define what APIs it may call. Assign the build service account only the permissions needed for the build and deploy stages. Avoid putting production deployment permissions on a general test build. A useful design uses a build identity for compilation and artifact publication, while a distinct, controlled deployment identity performs release actions. Access to private endpoints should be similarly narrow, using firewall rules and service-level authorization.

| Requirement | Design choice | Check before rollout |
|---|---|---|
| Public dependencies only | Default pool may be sufficient | Confirm no private endpoint is required |
| Private VPC service access | Private pool and private connection | Routes, firewall, DNS, IAM |
| Shared VPC | Attach pool project to host project | Project ownership and subnet selection |
| No build internet egress | `NO_PUBLIC_EGRESS` | Mirror and source access paths |
| Vendor external IP allowlist | Egress proxy design | Do not assume pool internal range is external source IP |

## How it works in practice

A team first lists what the pipeline contacts: Git provider, dependency mirror, Artifact Registry, test database, GKE endpoint, and logging destination. The owners mark each dependency public or private and record its DNS name, port, and required identity. Network engineers then choose a pool region near the relevant services and reserve a non-overlapping internal range. This is a design review step, not a value to guess from a quick-start sample.

The team provisions the private connection and firewall paths, then tests access from a minimally privileged build. A small diagnostic step can resolve names and make a bounded connection test, but it should not print credentials or dump environment variables. A successful DNS lookup proves only name resolution. A successful TCP handshake proves only transport. The actual build still needs service-level authentication and authorization.

A simplified Cloud Build configuration can select the pool for the build. The resource name must match the configured pool in the project and region.

```yaml
steps:
- name: 'gcr.io/cloud-builders/gcloud'
  entrypoint: 'bash'
  args: ['-c', 'echo Run tests against approved private endpoints']
options:
  pool:
    name: 'projects/BUILD_PROJECT/locations/us-central1/workerPools/ci-private'
```

This fragment illustrates pool selection. It does not configure the private connection, IAM, or firewalls. Those are prerequisites managed through the relevant Cloud Build and network configuration. Store the configuration in version control and validate it in a nonproduction project before changing a shared production pipeline.

For a private GKE cluster, confirm whether the control plane has a public or private endpoint. Google's private network documentation describes different connection patterns for each. A pool with a public route and an allowlisted address can suit a cluster with a public endpoint. A private endpoint requires the private connectivity pattern. If a build reaches Artifact Registry but times out to the GKE endpoint, investigate the endpoint path instead of broadening artifact permissions.

During cutover, run the same integration suite on the old and new worker configurations. Compare resolved dependency versions, test results, and access logs. Watch for builds that silently rely on public egress. If the private pool is meant to be mandatory, evaluate the organization policy constraint for allowed worker pools. Apply it only after approved pipelines have been migrated, since enforcement can stop builds that still depend on the default pool.

:::warning Common pitfalls
- **Treating a private pool as an automatic VPN.** Configure the documented private connection and routes.
- **Assuming VPC peering chains transit.** Account for Google's non-transitive peering behavior.
- **Using `NO_PUBLIC_EGRESS` before inventorying dependencies.** Test source, package, and API access first.
- **Confusing routing with IAM.** Verify both path and identity permissions.
- **Allowlisting the wrong address.** Distinguish internal pool ranges from external egress addresses.
:::

:::exam-lens Exam focus
- Choose a private pool when the build must access private network resources.
- Distinguish a worker pool's network path from its service account permissions.
- Recognize the shared VPC attachment and non-transitive peering constraints.
- Predict the effect of removing public egress on dependency retrieval.
:::

### Case review: Private pool connectivity

A Cloud Build private pool can resolve `packages.corp.example` but package downloads time out. A developer workstation succeeds, and the build identity has read access to the repository. The team considers rotating credentials, but two network explanations are more plausible: the private pool is attached to a VPC with a missing route, or a firewall rule blocks the destination port. DNS success proves only name resolution. Compare the resolved address with the intended private endpoint, inspect routes in both directions, and review firewall logs for the pool source range. A proxy requirement or endpoint allowlist can also explain why the workstation succeeds while the pool fails. If the TCP connection reaches the repository and returns an authorization response, then investigate identity. Avoid opening broad egress as a diagnostic shortcut. Make one scoped network correction, rerun a small read-only fetch, and retain the successful destination and timestamp as evidence. Network reachability and service authorization are separate checks.

:::predict The pool resolves the private repository name but times out before any HTTP response. What should be examined before credential rotation?
Check the resolved endpoint, bidirectional routes, firewall decisions and any repository allowlist for the pool source range.
:::

```oca-lab
{
  "id": "gcd-devops-007-private-pool-timeout-branch",
  "type": "branch",
  "title": "Separate private pool connectivity from identity",
  "start": "timeout",
  "nodes": {
    "timeout": {
      "prompt": "A private pool resolves packages.corp.example but times out before receiving HTTP. The deployment identity has repository read access. Which check comes first?",
      "choices": [
        {"label": "Compare the resolved address, pool routes, firewall decisions, and repository source allowlist.", "next": "probe", "verdict": "best", "outcome": "The investigation follows the observed network failure stage.", "explain": "DNS works, but no HTTP response arrives. That points to reachability or filtering before service authorization."},
        {"label": "Rotate the build identity credentials and grant broader repository roles.", "verdict": "avoid", "outcome": "Credential changes do not address a connection timeout.", "explain": "The request has not reached an HTTP authorization decision. Broadening roles adds access without evidence that IAM caused the timeout."}
      ]
    },
    "probe": {
      "prompt": "The route is valid and firewall logs show the pool source is denied at the repository destination port. What is the next step?",
      "choices": [
        {"label": "Request a narrowly scoped rule for the pool source range and required destination, then repeat a read-only fetch.", "verdict": "best", "outcome": "The suspected network control is tested with bounded access.", "explain": "The firewall log identifies the blocked path. A narrow rule and repeat probe verify the correction without opening general egress."},
        {"label": "Allow all outbound traffic from every build pool to avoid future timeouts.", "verdict": "avoid", "outcome": "The diagnostic evidence would be answered with excessive network access.", "explain": "Only one source and destination path is implicated. Broad egress expands exposure and makes future failures harder to attribute."}
      ]
    }
  }
}
```

## Summary

- The default pool is suited to builds that do not need private VPC access.
- A private pool can connect to private resources through a configured private connection.
- Shared VPC attachment, routes, firewall rules, DNS, and IAM each matter.
- VPC peering does not provide transitive connectivity.
- `NO_PUBLIC_EGRESS` removes public internet access and requires dependency planning.
- Treat egress allowlists as a distinct design concern from internal pool addressing.
