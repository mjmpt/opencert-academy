---
id: ghactions-l-028
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-3
lang: en
title: Designing runner IP allow lists and network paths
summary: Match runner networking to source-address requirements and private resource reachability
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/runners/larger-runners
  title: Larger runners reference
  checked: '2026-12-13'
  expect:
  - By default, larger runners receive a dynamic IP address that changes for each job run
- url: https://docs.github.com/en/actions/concepts/runners/private-networking
  title: Private networking with GitHub-hosted runners
  checked: '2026-12-13'
  expect:
  - You can connect GitHub-hosted runners to resources on a private network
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
A financial services team allows GitHub Actions to deploy to a vendor-hosted staging API. The vendor accepts traffic only from approved source addresses. The team first adds the published GitHub Actions IP ranges, then discovers that the list is large and changes over time. The network engineer must select a sustainable runner network design and verify that the allow list protects the intended direction of traffic.
:::

## What you need to know

### Clarify which side has the allow list

An IP allow list can protect different resources. An enterprise allow list on GitHub restricts which client addresses can reach the GitHub enterprise. A firewall allow list at an external vendor controls which sources may reach that vendor. A private network policy controls access to internal services. These are different controls and require different addresses.

For a self-hosted runner to communicate with GitHub through an enterprise IP allow list, the organization must permit the runner's public egress address or range. If GitHub Actions must reach an external API that has its own allow list, that API needs to permit the runner's egress source. A GitHub-hosted runner's source address is not a stable per-repository identity by default. First draw the connection direction, identify the firewall owner, and name the address the receiving service actually observes.

### Standard hosted runner address ranges

GitHub publishes ranges used by its services, including Actions ranges through the `actions` key of the REST API `GET /meta` response. The set is broad and is updated periodically. It is not a dedicated address list for one repository or organization. Adding all published Actions ranges to an internal resource allow list may permit unrelated workloads within those ranges, which weakens the intended restriction. Eligible Linux hosted jobs can also use a multi-cloud compute pool, so a policy that assumes Azure-only egress can fail.

For these reasons, GitHub does not recommend using the full standard hosted runner range as an allow list for internal resources. If you have a strict source-address requirement, consider a self-hosted runner with controlled egress or an eligible larger runner configured for a static IP range. Check the current plan and operating system support before choosing. Static IP support applies to larger runners in supported configurations. macOS larger runners do not support static IP addresses.

### Static IPs and larger runner pools

A larger runner can be assigned a static public IP range for use in firewall rules. The range is associated with a runner pool. The pool can scale to concurrent jobs, and its jobs share the assigned range. Configure the receiving firewall to allow that range, then restrict which repositories can access the pool. A stable source address is useful, but it does not authenticate a job or prove that its code is trusted. Keep repository access narrow and give the workflow only the required secret and token permissions.

Static addresses have availability and configuration limits. GitHub documents a limit on the number of static IP runner pools, and unused ranges can be removed after an extended period. Verify current limits in the runner reference before designing a large fleet. Do not copy a range from an old ticket into a firewall rule without checking the runner configuration that owns it. If the runner is deleted or reconfigured, validate the address and update the firewall through a reviewed change.

### Private networking and dynamic addresses

GitHub-hosted larger runners can use Azure private networking to connect to resources in a configured virtual network. This provides network policy control and private access without exposing the private service to the public internet. The runner receives an address from the Azure subnet configuration. GitHub documents that Azure private networking for hosted runners does not support static IP addresses for larger runners. Therefore, a workflow that requires a fixed public egress address should not assume that VNET injection provides one.

Private networking solves reachability and segmentation needs. It does not automatically make all traffic private, and it does not remove the need for runner group restrictions or identity checks. Define subnet, route, DNS, and outbound rules with the network team. Confirm that GitHub-owned endpoints required by the runner remain reachable. Also confirm that the job has access to only the internal resources it needs.

### Self-hosted egress control

A self-hosted runner can use a fixed NAT gateway or proxy under your control. This gives an external API a stable address, provided the network path is designed so all runner egress uses that gateway. Configure outbound rules for GitHub communication and required build dependencies. Avoid opening broad inbound access to the runner. A runner typically initiates connections to GitHub, and restrictive inbound firewall rules are usually preferable.

A single egress address can simplify a vendor allow list, but it becomes a shared choke point. Monitor it, plan redundancy, and distinguish workloads that need the route. Do not route untrusted pull request code through a network that can reach sensitive systems. Use separate runner groups, network segments, and credentials for deployment and routine builds.

### Comparison table

| Requirement | Suitable pattern | Address behavior | Main concern |
| --- | --- | --- | --- |
| Reach public service without fixed source requirement | Standard hosted runner | Shared, changing ranges | Do not treat broad ranges as a narrow identity boundary |
| Vendor needs a stable public source | Larger runner with static IP, or self-hosted runner behind controlled NAT | Stable configured range or NAT egress | Limit repository access and maintain the firewall rule |
| Reach private Azure resources | Larger runner with Azure private networking | Address from configured VNET; dynamic | Plan subnet, routes, DNS, outbound policy, and group access |
| Limit clients that can reach GitHub Enterprise | Enterprise IP allow list plus allowed runner egress | Your runner's observed public source | This protects GitHub ingress, not a third-party service |

## How it works in practice

The team has two independent network policies: GitHub Enterprise allows only corporate and runner addresses to access GitHub, while the staging vendor accepts requests only from the CI egress range. The team provisions a Linux larger-runner pool with static IP support, records the assigned range, and asks the vendor to allow that range. The enterprise allow list is updated separately with the runner's egress addresses if required by the GitHub access policy.

The repository is then granted access to the runner group. The workflow targets the named runner and uses a protected environment for deployment:

```yaml
name: Deploy staging
on:
  workflow_dispatch:

permissions:
  contents: read

jobs:
  deploy:
    runs-on: [self-hosted, linux, staging-egress]
    environment: staging
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@v4
      - name: Request deployment identity
        run: ./scripts/deploy-staging.sh
```

This illustrative workflow uses a self-hosted label; a configured larger runner is selected using its assigned runner label or group according to the organization's setup. Pin actions to reviewed commit SHAs in production, and configure the environment's required reviewers and OIDC trust policy as appropriate. The allow list controls network reachability, while the environment and identity policy control who can deploy. These controls solve different problems.

Validate the path from the job to the destination. Review runner configuration to confirm the selected pool and its assigned static range. Check firewall logs at the vendor boundary and confirm the observed source address. Make a controlled connection test to a health endpoint that does not change data. Then run the deployment through the protected environment and verify the target's audit log. If access fails, check DNS resolution, route selection, proxy settings, outbound firewall rules, and the receiving allow list in that order. A successful connection to GitHub does not prove that the vendor endpoint accepts the same egress path.

If the team instead uses standard hosted runners, it can retrieve the current Actions ranges from the REST metadata endpoint for operational awareness. Because the ranges are shared and periodically updated, an automated synchronization process must handle additions and removals safely. Even then, a broad shared range may not satisfy a requirement for narrow workload identity. A dedicated static runner range or controlled self-hosted egress is usually a better fit for strict vendor allow lists.

For Azure VNET injection, plan the subnet for maximum job concurrency and required address headroom. Connect the runner group to the intended network configuration, then verify private DNS and routes to the target. Do not add a public static IP allow rule as a substitute for private routing. GitHub's documented model uses VNET network policy and dynamic addresses for this configuration.

:::predict Evidence: a vendor firewall requires a stable public source address, but standard GitHub-hosted Actions ranges are shared and change over time; the target is public staging. Which network design and verification fit the requirement?
Answer: use an eligible larger runner with a configured static range or a self-hosted runner behind controlled NAT, restrict runner-group access, and confirm the source address seen in vendor firewall logs.
:::

:::warning Common pitfalls
- Confusing a GitHub enterprise IP allow list with a vendor firewall allow list. Identify who receives the connection before changing either rule.
- Treating the `actions` ranges from `GET /meta` as dedicated to one repository. The ranges are shared and can change.
- Assuming all hosted Linux jobs originate from Azure. Eligible multi-cloud jobs may use another cloud provider.
- Assuming Azure VNET private networking gives a static public IP. GitHub documents dynamic addresses for that mode.
- Believing a static source address authenticates workflow code. Restrict runner group access and protect deployment identity separately.
- Opening inbound ports to make a runner work. Diagnose its required outbound endpoints and restrict ingress.
:::

:::exam-lens Exam focus
- Distinguish source egress allow lists from rules that restrict access to GitHub itself.
- Choose static larger-runner ranges or controlled self-hosted egress when a stable source is required.
- Recognize the broad, shared, changing nature of standard hosted runner IP ranges.
- Select private networking when the requirement is private resource reachability and segmentation.
- Pair network controls with runner group, environment, and token permissions.
:::

## Summary

- Draw the connection direction before selecting an IP allow list.
- Standard hosted runner ranges are shared, broad, and subject to updates.
- Larger runners can provide static IP ranges in supported configurations.
- Azure private networking uses dynamic addresses and provides private network access.
- Stable egress narrows network rules but does not replace repository authorization or job identity.
