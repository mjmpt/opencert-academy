---
id: gcpnet-l-002
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-1.1
lang: en
title: Build resilient hybrid DNS and service paths
summary: Coordinate private connectivity, DNS, load balancing, and managed-service access in a resilient design.
origin: ai-draft
sources:
- url: https://cloud.google.com/dns/docs/overview
  title: Cloud DNS overview
  checked: '2026-12-13'
  expect:
  - managed DNS
  - forwarding
- url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
  title: Cloud Load Balancing overview
  checked: '2026-12-13'
  expect:
  - global
  - regional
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
A hospital group is moving a patient scheduling application to Google Cloud while its identity service and a reporting database remain in a data center. Staff report intermittent name resolution failures during a planned network change. The network engineer must design a path that survives a link failure and keeps private service names consistent without exposing internal records publicly.
:::

## What you need to know

### Treat DNS as part of the traffic path
A client connection depends on more than a route. The client must resolve a name to an address appropriate for its location, reach that address through an allowed path, and complete the application protocol. A design review should therefore trace a request from the client resolver through forwarding or authoritative DNS, then through routes, firewall rules, load balancing, and the backend. A successful DNS response does not prove that the destination is reachable. A working route does not prove the resolver returned the intended address.

Cloud DNS provides managed public and private zones, forwarding, and peering capabilities. A private zone is visible to the VPC networks to which it is associated, subject to the service's configuration. Hybrid designs often need queries to flow between on-premises resolvers and Google Cloud private zones. Choose the authoritative owner for each namespace and document which side forwards which suffix. Avoid creating two independent authorities for the same name unless the split-horizon behavior is deliberate and tested.

Forwarding direction matters. A forwarding zone can direct queries for a namespace to designated name servers. A server policy can affect how queries from a VPC are sent to on-premises resolvers. These are distinct configuration choices. Before changing either, capture the client location, queried name, resolver, expected answer, and intended authority. That information makes testing specific rather than relying on a generic “DNS is broken” report.

### Resilience across hybrid links
A hybrid application may reach an on-premises service over Cloud VPN or Cloud Interconnect. The correct choice depends on capacity, availability, latency, encryption requirements, and existing facilities. HA VPN offers a managed VPN design with high availability when configured with redundant tunnels and appropriate peer-side redundancy. Interconnect provides private connectivity through a physical or partner arrangement and has its own redundancy models. A resilient design evaluates the full path, including customer edge routers, provider facilities, Google Cloud attachments, routes, and service endpoints.

Redundant components are useful only when failure domains differ and routing reacts as expected. Two tunnels terminating on one customer router do not protect against that router's failure. Two attachments sharing a single facility may share a physical risk. Review the vendor's current topology guidance and the organization's actual carrier and site design. Include maintenance and failover tests in the operational plan.

Cloud Router exchanges routes using BGP for supported hybrid connectivity. Advertised and learned prefixes must reflect the intended reachability policy. Route propagation does not automatically make every service accessible; firewall policy and service configuration still apply. Make route ownership explicit. A data center advertisement that overlaps a VPC subnet can create ambiguous or unusable reachability, so resolve address collisions during planning.

### Load balancing and managed services
Load balancing provides a stable service entry point and can distribute requests across eligible backends, but the appropriate type depends on protocol, scope, and backend placement. Google's load balancing portfolio includes external and internal options, with global or regional variants for different use cases. Do not select solely because “global” sounds more resilient. Confirm whether the front end, backend service, and required features match the application's protocol and location needs.

For managed services, determine how clients should connect: public endpoint with controlled egress, private IP access, Private Service Connect, or another documented attachment. These options have different ownership and DNS implications. A private endpoint is not a substitute for authorization. Service IAM, application identity, firewall policy, and DNS all need review. Avoid assuming that a service will be reachable merely because a VM can reach a subnet.

GKE adds another layer. Cluster nodes, pods, services, and control-plane access have their own address and access models. A design should identify which actors need the Kubernetes API and whether that access should be private or restricted through authorized networks. In a hybrid scenario, test both workload traffic and administrative access. A healthy API endpoint does not demonstrate that a pod can resolve and reach an on-premises dependency.

### Operational proof
For each dependency, maintain a path record: source, destination name, expected answer, destination range, route source, firewall owner, protocol, and health check. This record supports a change review and later troubleshooting. Build tests from representative client locations rather than testing only from an administrator's laptop. For resilient services, include controlled failure tests that verify DNS answers and routing after one link or backend becomes unavailable.

## How it works in practice

A hospital's application in `us-central1` queries `ehr.corp.example`, which is hosted in the data center. Its data center clients also need to resolve a private application name hosted in Cloud DNS. The engineer maps both directions before creating records:

1. Identify the authoritative server for each suffix and obtain the approved resolver addresses.
2. Configure the appropriate Cloud DNS private zone or forwarding behavior for each query direction.
3. Confirm that the VPC and data center have a redundant hybrid route, with no overlapping prefixes.
4. Review firewall rules for the resolver traffic and application protocol. Allow only the required source ranges and destinations.
5. Test resolution and application reachability from a VM and from an on-premises client. Record both the answer and connection result.
6. Disable one approved path during a maintenance exercise and verify that the remaining route and service health remain acceptable.

A sample test record might look like this:

```text
client: application VM in us-central1
query: ehr.corp.example
expected answer: approved private service address
resolver path: VPC resolver -> configured hybrid forwarding path
network path: VPC route -> redundant VPN or Interconnect -> data center
acceptance: expected answer and successful TLS health check
```

This is a test plan, not a DNS configuration command. The concrete Cloud DNS resource configuration depends on whether the team uses forwarding zones, server policies, or another supported design. Use the corresponding current product guide and verify behavior from the actual client resolver. Avoid placing private addresses in public DNS records as a shortcut.

After the test, retain evidence with timestamps, source location, query, returned address, route state, and health result. If resolution succeeds but the connection fails, investigate routing, firewall policy, service listener, and return path. If only one region fails, compare its subnet association, resolver configuration, route advertisements, and regional service dependencies. A layered trace prevents teams from repeatedly changing DNS when the failure is elsewhere.

## Comparison

| Requirement | Design direction | Validation point |
|---|---|---|
| Private names shared with a data center | Cloud DNS private or forwarding design | Query from both cloud and on-premises clients |
| Encrypted IP connectivity over internet | Redundant HA VPN design | Tunnel, BGP, and application failover behavior |
| Private dedicated or partner connectivity | Cloud Interconnect design | Physical diversity, attachments, and route policy |
| Stable application entry point | Suitable internal or external load balancer | Backend health and scope match the service |

```oca-lab
{
  "id": "hybrid-dns-failover",
  "type": "branch",
  "title": "Triage the hospital name and path failure",
  "start": "diagnose",
  "nodes": {
    "diagnose": {
      "prompt": "The private scheduling name resolves correctly, but HTTPS stalls after the primary link is withdrawn. Identify what the evidence proves before changing DNS.",
      "choices": [
        {
          "label": "Trace the failover route and verify firewall decisions for HTTPS to the resolved address.",
          "verdict": "best",
          "outcome": "The test isolates HTTPS delivery after failover.",
          "explain": "The expected address narrows the failure to path or service checks; it does not validate the failover route.",
          "next": "confirm"
        },
        {
          "label": "Replace the private answer with a public record because a public address avoids hybrid route troubleshooting.",
          "verdict": "avoid",
          "outcome": "The private service now has an unnecessary public record.",
          "explain": "Public publication changes exposure and does not establish a working backup route."
        }
      ]
    },
    "confirm": {
      "prompt": "The failover route and firewall both pass review, but the scheduling backend health check is failing in the secondary region. What should be verified before declaring DNS failover complete?",
      "choices": [
        {
          "label": "Compare secondary-region backend health with the resolved address and verify the service return path before marking recovery complete.",
          "verdict": "best",
          "outcome": "The failing regional backend becomes the focus of recovery.",
          "explain": "Backend health is currently failing, so DNS and route readiness alone do not prove application recovery."
        },
        {
          "label": "Publish the internal record publicly and call recovery complete after DNS answers.",
          "verdict": "avoid",
          "outcome": "A successful lookup still sends users to an unhealthy backend.",
          "explain": "A public record changes exposure and does not establish backend health in the secondary region."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud network administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google."
}
```

:::warning Common pitfalls
- **Treating DNS success as application success.** Test the full connection and return path.
- **Creating competing authorities.** Define the owner and forwarding direction for every suffix.
- **Assuming two tunnels mean full resilience.** Examine shared routers, sites, and carrier dependencies.
- **Choosing a load balancer by name alone.** Match protocol, scope, backend, and required features.
- **Assuming private connectivity grants service access.** Review IAM, firewall rules, and service settings.
:::

:::predict The hospital client resolves the private scheduling name to the expected address, but HTTPS times out only after the primary hybrid link is withdrawn. What evidence should the engineer compare first?
Compare the backup route and return route, forwarding target reachability, firewall allowance for DNS over UDP and TCP port 53, and backend health from the affected region. Correct DNS output proves only name resolution. The timed failure after link withdrawal points toward path failover or a dependency that still uses the primary path.
:::

:::exam-lens Exam focus
- Trace a hybrid request across DNS, routing, firewall policy, and service endpoints.
- Select connectivity and load-balancing patterns from explicit availability and access needs.
- Distinguish name resolution, network reachability, and application health.
- Identify whether redundancy covers meaningful failure domains.
:::

## Summary

- DNS, routes, policy, and service health form one end-to-end path.
- Hybrid DNS requires an explicit namespace authority and forwarding direction.
- Redundant links need diverse failure domains and tested route behavior.
- Load-balancer scope and type must fit the protocol and backend design.
- Private endpoints still require identity and network policy controls.
