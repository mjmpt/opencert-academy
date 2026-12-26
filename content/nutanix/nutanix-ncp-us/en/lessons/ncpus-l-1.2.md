---
id: ncpus-l-1.2
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-1.2]
lang: en
title: "Identify the steps to deploy Nutanix Objects"
summary: "Prepare network pools, DNS, TLS, and sizing inputs, deploy an S3-compatible Nutanix Objects store on AOS, and validate endpoint and bucket access."
scenario: "A data engineering team requests a new S3-compatible object store for analytics datasets and long-term backup archives. You need to prepare the prerequisites, deploy the object store across the cluster, and verify access before handing credentials to the application owner."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/objects
    title: "Nutanix Objects Storage"
    checked: 2026-12-18
    expect: ["s3 compatible storage tier on top of your nutanix aos platform", "amazon s3 rest api", "metadata goes with the object"]
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS) datasheet"
    checked: 2026-12-18
    expect: ["consolidates file, object, and block storage", "geo-federated global namespaces", "nutanix unified storage has two licenses: starter and pro"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Your organization's analytics team is moving large parquet datasets and immutable backup archives off a legacy appliance. They require an Amazon S3 REST API endpoint hosted inside the local datacenter with FIPS 140-2 encryption readiness and room to scale from a few dozen terabytes to multiple petabytes. You receive a project ticket to deploy Nutanix Objects on an existing AOS cluster. Before triggering deployment, you must confirm Prism Central readiness, allocate public and storage IP pools, pick an appropriate object store sizing profile, and confirm how client applications will resolve and trust the S3 endpoint.
:::

## What you need to know

### Nutanix Objects architecture

Nutanix Objects delivers an S3-compatible storage tier on top of Nutanix AOS. It deploys as a coordinated set of virtual machines that provide scalable access to storage resources on nodes within a single cluster or across multiple clusters. Because metadata goes with the object, there is no need to maintain a separate external database to map object names to content. Applications can attach custom metadata and tags directly to objects to simplify discovery, retention, and lifecycle workflows.

Objects supports three primary deployment patterns:

- **Shared cluster:** Deployed on an existing AOS cluster for smaller object storage requirements or pilot workloads.
- **Dedicated cluster:** Deployed on storage-dense nodes dedicated to object storage when maximum throughput, capacity, or fault isolation is required.
- **Multi-cluster namespace:** Spanning multiple clusters to present a single, large namespace and use capacity across underutilized clusters.

### Prerequisites before deployment

Deploying Objects successfully requires coordination across management, networking, identity, and DNS teams. Review these prerequisites before opening the deployment wizard:

1. **Management plane:** Ensure Prism Central is deployed, healthy, and registered with the target AOS cluster. Objects lifecycle and configuration are managed through the Objects service interface integrated with Prism Central.
2. **Cluster health and capacity:** Confirm the underlying AOS cluster has no critical health alerts, sufficient CPU and memory headroom for Objects worker and management VMs, and usable storage capacity aligned with the licensed NUS tier (STARTER or PRO).
3. **Storage network (internal):** A VLAN/subnet used for communication between Objects VMs and AOS storage services.
4. **Public network (client-facing):** A routable VLAN/subnet with static IP addresses assigned to client-facing endpoints and load balancers so external applications can reach the S3 REST API.
5. **DNS and NTP:** Accurate DNS records for the object store domain name so S3 clients can resolve bucket and endpoint URLs, plus synchronized NTP servers across Prism Central, AOS CVMs, and Objects VMs.
6. **TLS certificates:** Plan whether to start with a self-signed certificate during internal lab validation or immediately install a CA-signed certificate trusted by backup software and analytics clients.
7. **Directory services (optional at deploy):** If you plan to use Active Directory or LDAP identities for object store users and access policies, verify directory reachability and bind credentials.

### Sizing profiles and scaling considerations

During deployment, you choose a resource profile that matches expected request rates, object sizes, and total capacity. A small profile fits backup targets, light testing, or remote office workloads. Larger profiles add more worker VMs, vCPU, and memory to sustain concurrent S3 PUT/GET operations, multipart uploads, and background replication tasks.

Remember that object storage performance depends on both raw disk throughput and metadata handling. Do not choose the smallest worker profile for a high-concurrency analytics cluster simply because initial capacity is small. As demand grows, you can scale horizontally by adding nodes and expanding the object store without migrating applications to a different endpoint.

| Deployment input | Purpose | Common failure if misconfigured |
|---|---|---|
| Prism Central registration | Control plane for Objects deployment and admin | Objects wizard cannot discover or target the cluster |
| Public network IP pool | Serves S3 REST API traffic to clients and load balancers | Clients time out or cannot reach the endpoint URL |
| Storage network IP pool | Connects Objects VMs to AOS storage | Deployment stalls or internal storage health degrades |
| Object store domain name | Forms the FQDN used by S3 clients | Certificate mismatch or DNS lookup failures |
| NTP configuration | Keeps clocks aligned across VMs and auth services | S3 Signature V4 requests fail with clock skew errors |
| Sizing profile | Allocates worker VMs, vCPU, and memory | Poor throughput or high request latency under load |

### S3 endpoint readiness and access validation

Once deployment finishes, the object store exposes an S3-compatible endpoint that supports the Amazon S3 REST API. Applications do not use SMB or NFS mount points to consume Objects directly. Instead, they authenticate with access keys and secret keys tied to IAM or directory-based user identities, then call bucket and object operations over HTTPS.

Before releasing the endpoint to production teams, confirm that:

- The object store status in Prism Central reports healthy across all deployed VMs.
- DNS resolves the object store FQDN from the application subnet.
- The TLS certificate matches the endpoint hostname and is trusted by test clients.
- A test bucket accepts a write, read, list, and delete operation using an S3 client tool with valid access keys.

## How it works in practice

To deploy a new object store for the data engineering team during the change window, execute these steps in order:

1. **Verify management and cluster readiness:** Log in to Prism Central, confirm the target AOS cluster is registered and healthy, and verify enough CPU, memory, and usable storage capacity are available.
2. **Enable or verify the Objects service:** Confirm the Objects service and compatible MSP (Microservices Platform) or underlying runtime components are enabled and updated to the release approved in your change ticket.
3. **Prepare IP pools and DNS:** Allocate static IP addresses for the storage network and public network. Reserve DNS entries for the object store FQDN and verify forward and reverse lookups.
4. **Launch the Create Object Store wizard:** Enter the object store name and domain. Confirm the name follows DNS naming rules and matches what client applications expect.
5. **Select the target cluster and sizing profile:** Choose the AOS cluster and select the deployment capacity and worker count that fit the analytics workload profile.
6. **Assign networks and static IPs:** Map the storage network and public network VLANs, enter subnet masks, gateways, DNS servers, NTP servers, and static IP ranges.
7. **Complete deployment and monitor tasks:** Track task progress in Prism Central until all Objects VMs start, internal services pass health checks, and the S3 endpoint becomes reachable.
8. **Configure TLS and run a smoke test:** Apply the approved CA-signed certificate if required. Create a temporary verification user, generate access keys, create a test bucket, upload a sample object, read it back, and delete the test object.
9. **Document handoff details:** Record the endpoint FQDN, public VIPs, certificate expiration date, and assigned bucket owner details in the ticket.

### Separate the symptoms before handoff

The service can be healthy and DNS can succeed on the management subnet while backup clients fail on another path. A TLS name mismatch points to endpoint identity or certificate configuration. An address shortage can prevent deployment or expansion of the planned configuration. Correcting DNS cannot by itself repair a certificate name. Reserving an address cannot establish client trust. Track both conditions and test from the backup subnet.

For a timeout, consider a missing route, blocked traffic, an incorrect DNS answer, an exhausted IP pool or a service that is not listening. Record the exact client error and time. Resolve the FQDN from that client and compare it with the plan. Verify the route and permitted ports with the network owner. Check service status and deployment events. A test from another subnet may use different policies. Keep the review limited to the required flows.

For signature errors, check the intended endpoint, credential selection, clock synchronization and whether an intermediary changes the request. A TLS trust error alone does not justify rotating credentials. Correct the identity or trust chain and repeat the test with certificate verification enabled.

Record the endpoint FQDN, network scope, certificate owner and renewal date, service status, capacity assumptions, profile and application owner. Reference the credential store without including secret values. List the client subnet and operations tested, remaining issues and owners. Retain the application test evidence and obtain owner confirmation before closing the change.

:::predict The ticket shows the deployment task completed, the object store reports healthy, DNS resolves from the admin subnet, but backup clients report TLS name mismatch and the pool is one address short. What should the administrator resolve before handing over the endpoint?
Treat endpoint trust and address capacity as separate unresolved conditions. Confirm the full address requirement and reserve the missing address through the network owner. Then install or validate a certificate whose identity matches the client facing DNS name and test resolution and trust from the backup subnet. Healthy service status proves internal components passed their checks, but does not prove that every client network can reach and trust the endpoint.
:::

```oca-lab
{
  "id": "ncpus-objects-endpoint-readiness-branch-2026",
  "type": "branch",
  "title": "Triage an Objects endpoint handoff",
  "start": "pool",
  "nodes": {
    "pool": {
      "prompt": "The deployment worksheet requires six public addresses, but the reservation list contains five. The service task has not started. What is the next action?",
      "choices": [
        {
          "label": "Start deployment and select any apparently unused address later",
          "verdict": "avoid",
          "outcome": "The deployment proceeds with an incomplete reservation plan.",
          "explain": "An address that looks unused may be active or reserved elsewhere. The known shortfall must be corrected before starting."
        },
        {
          "label": "Ask the network owner to reserve and verify the full pool, then resume the approved deployment",
          "verdict": "best",
          "outcome": "Address capacity is a recorded readiness blocker and has an owner.",
          "explain": "The stated design requires six addresses, so five reservations are insufficient evidence of readiness. Resolve the exact pool before provisioning.",
          "next": "tls"
        }
      ]
    },
    "tls": {
      "prompt": "After the pool is corrected, the store is healthy and resolves from the backup subnet. The client reports that the certificate name does not match the endpoint FQDN. What should you do?",
      "choices": [
        {
          "label": "Disable certificate checks on the backup client and close the ticket",
          "verdict": "avoid",
          "outcome": "The client bypasses a transport identity failure and trust remains unverified.",
          "explain": "Disabling validation hides the mismatch and weakens the client’s assurance. The ticket evidence still shows a failed acceptance condition."
        },
        {
          "label": "Correct the certificate identity or endpoint naming, then retest trust from the backup subnet",
          "verdict": "best",
          "outcome": "The endpoint identity is aligned and tested on the actual client path.",
          "explain": "DNS reachability and service health are already demonstrated. The remaining evidence identifies a certificate identity mismatch, so correct that relationship and repeat the client test."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Confusing object storage access with file shares.** Nutanix Objects serves data through the S3 REST API over HTTP/HTTPS, not via SMB or NFS mounts.
- **Exhausting IP addresses in the public or storage pool.** Running out of static IPs prevents the deployment wizard from completing or blocks future horizontal expansion.
- **Allowing NTP clock drift.** Amazon S3 Signature V4 authentication rejects requests when client and server clocks diverge beyond a small window.
- **Skipping CA-signed certificate planning.** Backup tools and SDKs often reject self-signed certificates by default, causing avoidable connection errors during onboarding.
- **Under-provisioning worker resources for small-object workloads.** High request rates require adequate worker CPU and memory even when total stored capacity is still low.
:::

:::exam-lens Exam focus
- Recall that Nutanix Objects runs on top of AOS and exposes an Amazon S3 REST API compatible endpoint.
- Explain why metadata stays with the object and how this supports horizontal scaling without a separate metadata database.
- Identify the required deployment inputs: Prism Central, cluster capacity, public and storage network pools, DNS, NTP, sizing profile, and TLS planning.
- Contrast shared cluster, dedicated cluster, and multi-cluster namespace deployment options.
- Describe post-deployment smoke testing using an S3 client, access keys, and a test bucket.
:::

## Summary

Deploying Nutanix Objects requires careful preparation across Prism Central, networking, DNS, NTP, and sizing before the wizard begins. Objects deploys a set of virtual machines on top of AOS to provide S3-compatible storage where metadata resides directly with each object. By confirming static IP pools for both public and storage networks, matching the worker profile to expected request rates, and validating TLS trust and bucket operations immediately after deployment, you deliver a reliable object store ready for analytics, backup, and cloud-native workloads.
