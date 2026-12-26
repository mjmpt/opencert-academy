---
id: gcpnet-l-039
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-6.3
lang: en
title: Controlling private workload egress with NAT and proxy policy
summary: Combine Cloud NAT address translation with Secure Web Proxy policy for predictable, governed outbound access.
origin: ai-draft
sources:
- url: https://cloud.google.com/nat/docs/overview
  title: Cloud NAT overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - doesn't allow unsolicited inbound connections
  - Public NAT
- url: https://cloud.google.com/nat/docs/ports-and-addresses
  title: IP addresses and ports (Cloud NAT)
  checked: '2026-12-13'
  expect:
  - you cannot predict the next IP address
  - manual NAT IP address assignment
- url: https://cloud.google.com/secure-web-proxy/docs/overview
  title: Secure Web Proxy overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - deny-all
  - filters destination hostnames, URLs, headers, and methods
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
A software publisher runs build workers in private subnets. The workers must download signed packages from a vendor, but auditors require stable public source addresses for the vendor allowlist and centralized control over web destinations. The current team proposes Public Cloud NAT and an egress proxy. You must determine which service translates addresses, which service evaluates web requests, how to size and assign NAT addresses, and how to prevent direct egress from bypassing the proxy.
:::

## What you need to know

### Public Cloud NAT and direction

Public Cloud NAT lets supported resources without external IPv4 addresses initiate connections to IPv4 destinations on the internet. It translates source addresses and ports using a regional gateway that serves configured subnet ranges. Return packets for established connections are translated back. Cloud NAT does not accept unsolicited inbound connections, so it is not a public inbound service and does not replace a load balancer or firewall policy.

A gateway is regional. Configure it for the subnet ranges whose resources need translation. The gateway allocates external addresses and source ports to workloads. This allows private VMs to reach package repositories without assigning each VM an external IP. NAT changes how outbound flows appear to the destination; it does not inspect HTTP paths, approve hostnames, or determine whether a package is trusted. Those requirements need another control.

Public NAT can use automatic or manual public IP allocation. Automatic allocation adjusts the set of addresses based on usage and port needs. It is operationally convenient, but the next address is not predictable. If a partner must allowlist a fixed set of source IPs, manually assign reserved regional external addresses and plan sufficient capacity. A manual pool that runs out of addresses can cause packets to be dropped. Estimate concurrent connections and port use, monitor errors, and have a change process for increasing the pool.

Changing a gateway’s network tier can replace its assigned address set. Automatic addresses are not preserved as a reusable manual set if the assignment method changes. Plan vendor allowlist updates and connection behavior before making such a change. NAT IP draining and address reassignment can help manage transitions, but active connections and partner controls must be considered. Do not promise that an automatically allocated address will remain stable merely because it is currently visible in the console.

### Secure Web Proxy for egress governance

Secure Web Proxy is an explicit web proxy for outbound HTTP and HTTPS traffic. Workloads must be configured to use it, and network controls must prevent or restrict direct paths that would bypass it. It evaluates policies for web destinations and can apply identity-aware decisions using workload identities, service accounts, secure tags, or client certificates, depending on the supported configuration. It can filter hostnames, URLs, headers, and methods.

A proxy provides a policy checkpoint at the application layer. Cloud NAT supplies address translation for qualifying traffic. They solve different problems and may be used together. The proxy’s connections to destinations can still require network egress and source translation. Cloud NAT does not automatically force traffic through Secure Web Proxy; routing, client configuration, and firewall controls establish that path.

Secure Web Proxy policies can use a deny-by-default posture when configured with gateway security policies. This is useful for controlled build systems: allow the required package hostnames and methods, then deny unapproved web destinations. Define the expected behavior for direct IP access, DNS, non-web protocols, and proxy failure. An HTTP proxy policy does not govern every protocol merely because the VM has a default route. Use network firewall rules and route design to constrain traffic outside the proxy’s scope.

### Identity, destination policy, and observability

Prefer workload identity over a source subnet alone when the supported policy can distinguish service accounts or secure tags. A source range may include unrelated workloads. A service account is meaningful only if its assignment is governed; a broadly reusable identity can undermine policy separation. Use distinct identities for build workers and production services, and limit who can attach them.

Destination rules should reflect actual dependency requirements. Build a list from package managers, artifact sources, time synchronization, certificate checks, and update systems. Validate redirects and CDN hostnames instead of allowing an entire internet range. If a package vendor publishes changing endpoints, define how the allowlist is maintained. Use logs to detect blocked destinations and investigate before adding broad wildcards.

### Address capacity and failure planning

NAT capacity is affected by the number of source ports reserved and concurrent flows. A workload that opens many connections to many destinations may need more ports or addresses than a quiet VM. Manual assignment gives predictability, but capacity is your responsibility. Start with measured concurrency, monitor allocation and errors, and load test a representative batch job. Consider bursts, rolling deployments, and simultaneous package downloads.

## How it works in practice

First map the build subnet, region, required HTTP destinations, and expected concurrent workers. Create a Public NAT gateway for that region and subnet. Because the vendor requires fixed source IPs, reserve regional external addresses and configure manual assignment. Verify the selected network tier matches the external addresses and the organization’s routing design. Size the pool from observed source-port needs and expected peak concurrency, then enable NAT error visibility.

Next deploy Secure Web Proxy in the supported region and configure build clients to use it for HTTP and HTTPS. Give build workers a dedicated service account or secure tag under controlled assignment. Write an allow policy for the required vendor and artifact hostnames, then retain a deny-by-default outcome for other web destinations. Test package downloads, certificate validation, redirects, and an intentionally unapproved site in a controlled environment.

Use firewall rules to constrain direct egress paths. The policy should allow workers to reach the proxy endpoint and required non-web services, while preventing direct Internet web traffic that would bypass the proxy. Verify routes and DNS behavior. Confirm that a worker cannot simply ignore proxy settings and connect directly to an external address on a permitted port. If the workload needs a non-HTTP protocol, document and control that path separately.

During acceptance, confirm the vendor sees one of the assigned NAT IPs, proxy logs show the expected identity and destination, and NAT logs or metrics show no allocation errors. Run enough parallel workers to represent a normal peak. If source address stability is mandatory, verify every address in the manual assignment is on the partner’s allowlist before rollout. Maintain a change runbook for pool expansion, IP draining, and vendor notification.

## Comparison

| Service or method | Primary job | What it does not do |
|---|---|---|
| Public Cloud NAT | Translate outbound source addresses and ports | Does not inspect web URLs or permit unsolicited inbound connections |
| Secure Web Proxy | Apply policy to outbound HTTP and HTTPS requests | Does not automatically route all protocols through itself |
| External IP on each VM | Give a VM direct public addressing | Does not provide centralized web destination policy |
| VPC firewall egress rule | Allow or deny network flows | Does not provide full HTTP hostname and URL policy |

```oca-lab
{
  "id": "gcpnet-l-039-egress-path-branch",
  "title": "Separate proxy enforcement from NAT identity",
  "start": "bypass",
  "nodes": {
    "bypass": {
      "prompt": "Build workers have approved proxy logs, but one worker reaches an unapproved HTTPS destination directly. NAT reports no errors. What should the operator investigate first?",
      "choices": [
        {
          "label": "Review routes and egress firewall controls for direct web paths, then test that only the proxy path is available.",
          "verdict": "best",
          "next": "address",
          "outcome": "The web policy bypass is addressed at the path boundary",
          "explain": "Proxy logs prove some requests used the proxy, not that all requests must use it. NAT translates qualifying traffic and does not enforce proxy use."
        },
        {
          "label": "Increase the manual NAT address pool because a larger pool will force clients through Secure Web Proxy.",
          "verdict": "avoid",
          "outcome": "Address capacity does not enforce application routing",
          "explain": "Pool sizing affects translation capacity, not proxy selection. Restrict the direct path with the supported route and firewall design."
        }
      ]
    },
    "address": {
      "prompt": "After direct egress is blocked, the vendor still reports changing source IPs, although NAT has no allocation errors. A fixed allowlist is mandatory. What should the change plan specify?",
      "choices": [
        {
          "label": "Use reserved regional external addresses with manual assignment, size for observed peak concurrency, and verify every address with the partner.",
          "verdict": "best",
          "outcome": "Predictable source identity is planned independently",
          "explain": "Manual assignment provides the predictable pool needed for allowlisting, while capacity and partner confirmation prevent a rollout that works only at low load."
        },
        {
          "label": "Keep automatic allocation and ask the partner to allow the currently visible address only.",
          "verdict": "avoid",
          "outcome": "The allowlist depends on an address that may change",
          "explain": "Automatic addresses are not guaranteed stable. A currently observed address does not establish a durable partner identity."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- **Expecting NAT to accept new inbound sessions.** Use an appropriate ingress design for inbound services.
- **Allowlisting automatic NAT addresses.** Automatic allocation is not predictable; use manual addresses when fixed identities are required.
- **Under-sizing a manual pool.** Monitor port use and errors, then plan capacity for bursts and deployment overlap.
- **Assuming NAT forces proxy use.** Configure clients and block direct egress paths that bypass the proxy.
- **Using a proxy for every protocol.** Secure Web Proxy covers web traffic; govern other protocols separately.
- **Allowing all vendor IP space for convenience.** Prefer tested hostname policy and maintain it as dependencies change.
:::

:::predict Build workers show proxy logs for approved package hostnames, but a worker can also open a direct HTTPS connection to an unapproved external address. The partner sees a changing source IP and NAT reports no allocation errors. Which issue explains the policy bypass, and which separate design choice addresses source stability?
The direct connection shows that client proxy settings are not enforced by the network path. Restrict direct web egress with the approved firewall and route design, while allowing the proxy endpoint. The changing partner-visible address is a separate NAT allocation issue: use reserved regional external addresses with manual assignment when fixed source addresses are required, and confirm pool capacity and partner allowlisting. NAT health does not prove proxy enforcement.
:::

:::exam-lens Exam focus
- Select Public NAT for outbound connectivity from resources without external IPv4 addresses.
- Distinguish address translation from application-layer web policy.
- Choose manual IP assignment when an external partner requires predictable source addresses.
- Recognize that Secure Web Proxy requires traffic to be directed through it.
- Plan capacity, logging, identity, and firewall controls to prevent egress bypass.
:::

## Summary

- Public Cloud NAT translates qualifying outbound flows and permits return traffic for established connections.
- NAT is regional and serves configured subnet ranges.
- Manual NAT addresses support predictable partner allowlists but require capacity planning.
- Secure Web Proxy evaluates outbound web requests using policy and workload identity.
- NAT and proxy controls complement each other, but routing and firewall rules must enforce the intended path.
- Logs from proxy, NAT, and network flow systems answer distinct operational questions.
