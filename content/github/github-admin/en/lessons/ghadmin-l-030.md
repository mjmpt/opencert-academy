---
id: ghadmin-l-030
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-4.4
lang: en
title: Control Actions runner network access
summary: Align IP allow lists, runner egress, and Azure private networking with the resources a workflow must reach.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/keeping-your-organization-secure/managing-security-settings-for-your-organization/managing-allowed-ip-addresses-for-your-organization
  title: Managing allowed IP addresses for your organization
  checked: '2026-12-13'
  expect:
  - you must use self-hosted runners or GitHub-hosted larger runners with static IP address ranges
- url: https://docs.github.com/en/organizations/managing-organization-settings/about-azure-private-networking-for-github-hosted-runners-in-your-organization
  title: About Azure private networking for GitHub-hosted runners in your organization
  checked: '2026-12-13'
  expect:
  - You can use GitHub-hosted runners in an Azure VNET
  - the IPs are not predictable and cannot be added to the GitHub IP allow list
- url: https://docs.github.com/en/organizations/managing-organization-settings/configuring-private-networking-for-github-hosted-runners-in-your-organization
  title: Configuring private networking for GitHub-hosted runners in your organization
  checked: '2026-12-13'
  expect:
  - DNS/domain control (recommended)
  - you must check for new domains on a weekly basis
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
A health analytics company enables an organization IP allow list after a network audit. Its build workflows can no longer reach GitHub, and a deployment job must also connect to a private package registry in Azure. The network team proposes allowing a broad range of cloud addresses. You need to identify the correct runner and network design without weakening the access boundary.
:::

## What you need to know

### The two directions of network access

An IP allow list controls which source addresses can access an organization or enterprise. Actions jobs also need network connectivity to GitHub services, and some jobs need outbound connectivity from the runner to private resources. These are related but distinct paths. An allowlist entry for runner egress does not create a route to an internal registry. A private route does not automatically authorize the runner's source IP to access an organization protected by an allow list.

When an organization uses an IP allow list and needs GitHub Actions, GitHub documents using self-hosted runners or GitHub-hosted larger runners with static IP address ranges. When Azure private networking is configured, the subnet IPs are used for the relevant allow list. A standard hosted runner with changing public egress addresses is not a suitable choice for a rule that requires a stable source address.

A load balancer can reduce the number of addresses required in an allowlist design, where the network architecture supports it. Confirm the actual source address visible to GitHub before changing the list. Account for caching: GitHub notes that adding or removing entries can take a few minutes to take effect. Use the IP checking feature to evaluate whether an address would be allowed before or during a controlled rollout.

### Azure VNET private networking

GitHub-hosted runners can connect to resources inside an Azure Virtual Network through a supported private networking configuration. The runner remains GitHub-managed, while its network interface is deployed into the configured VNET. Network security group and routing controls then shape what the runner can reach. This can provide private access to a package registry or connected on-premises resource without exposing that service to the public internet.

The capability is for larger GitHub-hosted runners, not standard hosted runners. The documented organization configuration requires the GitHub Team plan and organization owner administration. GitHub-hosted larger runners with Azure private networking use dynamic IP addresses by default, so do not assume that a subnet address implies static IP assignment to each job. Use the documented subnet IPs for allowlist needs and confirm the current configuration details.

Azure VNET networking gives the organization control over network policies, but it does not make every destination safe by default. Review route tables, DNS, outbound rules, firewall policy, and access to connected networks. Explicitly block inbound connections to the runner environment as GitHub recommends. Monitor network logs where available and ensure a test job can resolve and reach only the intended private endpoints.

### Egress policy and changing requirements

GitHub recommends domain-based controls for Azure VNET egress. Required domains are published in GitHub's meta endpoint, which GitHub updates as network requirements change. The exact domain lists differ by specificity. A narrow list can reduce destinations, but the configuration procedure says administrators using the more specific lists must check for new domains weekly. An incomplete list can break job startup, action downloads, or log delivery.

Do not treat an IP range copied from an old blog post or old runbook as a durable source of truth. Network requirements change, and default Azure outbound access does not provide predictable IPs that can be added to the GitHub allow list. Use current official documentation and a maintenance owner for updates. Where a static egress address is a hard requirement, choose a supported design that actually provides it and test the address observed at the destination.

### Choosing a design

Start with the destination and trust boundary. If the job needs only public dependencies and ordinary GitHub access, standard hosted runners may be simplest, except where an IP allowlist requires stable addresses. If the job must reach Azure private resources while retaining GitHub-managed runner operation, evaluate hosted larger runners with Azure private networking. If custom network control or hardware is needed beyond supported hosted options, self-hosted runners may fit, but the organization then operates and secures those machines.

Keep runner group access narrow for private network workloads. Only repositories with a documented need should be able to schedule on the network-attached group. A workflow file choosing a runner group does not replace repository authorization, and a network route does not grant GitHub Actions permission to use a runner group.

## How it works in practice

The health analytics company has a private Azure package registry and an organization IP allow list. It chooses a supported GitHub-hosted larger runner in an Azure VNET for the integration job. The VNET has a dedicated subnet, an NSG that permits required outbound traffic, routes to the registry, and no inbound rule that accepts unsolicited connections to runners.

First, the Azure network team provisions the VNET resources and the GitHub network settings resource following the current GitHub configuration procedure. An organization owner then creates the private networking configuration and associates the runner group with it. Confirm that the runner type and subscription plan meet current feature requirements. The network owner tests DNS resolution, route reachability, and registry authentication from a disposable workflow before enabling production jobs.

Second, configure egress rules from current GitHub documentation. If using domain control, obtain the relevant domain lists from the GitHub meta endpoint and assign an owner to review changes weekly. If using the more specific lists, retain the weekly check in a change process. Do not copy the full meta response into an unrestricted outbound firewall rule without understanding which domain category the organization selected.

Third, configure the GitHub allow list to include the relevant Azure subnet IP ranges for the private network configuration. If the organization uses a load balancer to reduce entries, verify the address that GitHub sees. Stage the change with a small test group to avoid locking out legitimate access.

A workflow can route a job to the approved group. The names below are examples and must match actual group and label configuration:

```yaml
jobs:
  integration:
    runs-on:
      group: azure-private-integration
      labels: ubuntu-24.04
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@v6
      - run: ./scripts/check-private-registry.sh
```

The job should use narrowly scoped credentials and avoid printing authentication material. Verify that a repository outside the authorized set cannot schedule on this group. If the job can reach more network destinations than the registry and required GitHub services, tighten NSG, route, or DNS controls before production use.

| Requirement | Design to evaluate | Verification point |
| --- | --- | --- |
| Organization allow list and stable runner source | Self-hosted or larger hosted runner with a supported stable range | Confirm the actual source address and allowlist entry |
| Private Azure service with hosted execution | Larger GitHub-hosted runner attached to Azure VNET | Verify VNET route, NSG, DNS, and feature eligibility |
| Standard hosted runner with default outbound access | Suitable for general public access, not predictable allowlist source | Do not assume its public IP is stable |
| Tight outbound domain policy | Domain controls based on GitHub's current meta endpoint | Assign weekly review if using specific lists |
| Private network isolation | Runner group limited to required repositories | Test that excluded repositories cannot schedule |

:::predict A standard hosted runner can reach GitHub, but private registry DNS fails. Its observed public egress address changes between runs. What design question must be resolved before editing the organization allow list?
A workflow can reach GitHub but fails to resolve a private package registry after a network change. The evidence must be interpreted with the alert, policy, identity, or network context described above. The administrator should choose the narrowest supported correction, preserve the relevant audit evidence, and verify the outcome against the original symptom. The specific resolution in this case follows from the observed record, not from assumptions about what usually fails.
:::

:::warning Common pitfalls
- **Confusing runner egress with private resource access.** An allowlist entry does not add a route. Configure network paths and authorization independently.
- **Assuming Azure default outbound access is predictable.** Its addresses cannot be relied on for a GitHub IP allow list. Use a supported stable-address design.
- **Using standard hosted runners for Azure VNET private networking.** The documented capability applies to larger runners.
- **Allowing inbound access to the runner subnet by default.** Explicitly block inbound connections unless a separately justified requirement exists.
- **Copying an old GitHub domain list and forgetting it.** Use current published requirements and schedule the required review.
- **Giving every repository access to the private runner group.** Restrict group access, then test both allowed and denied repositories.
:::

:::exam-lens Exam focus
- Explain how an IP allow list affects Actions runner choices.
- Distinguish GitHub-hosted standard and larger runner network capabilities.
- Identify the role of Azure VNET, subnet, NSG, DNS, and outbound controls.
- Recognize why default Azure outbound addresses are unsuitable as predictable allowlist entries.
- Choose restricted runner group access for jobs connected to private resources.
:::

## Worked case: evidence to decision

A workflow can reach GitHub but fails to resolve a private package registry after a network change. The network team proposes adding the runner’s current public address to the organization allow list. Evidence from the job shows it runs on a standard GitHub-hosted runner, whose public egress address is not a stable allowlist identity. The registry hostname also fails DNS resolution, so adding an address would not create a private route or repair name resolution. The administrator separates the two questions: which source addresses may access the organization, and how the job reaches the private registry. The workload requires a private Azure resource, so the team evaluates the documented Azure VNET option for eligible GitHub-hosted larger runners, alongside a self-hosted alternative if its operating burden is justified. Network owners verify DNS, routes, outbound rules, and inbound blocking in a test configuration. The organization owner checks feature eligibility and configures the relevant allowlist entries from the supported design. A test job verifies both GitHub access and registry resolution without granting broad outbound reach. The team records the chosen runner model, repository access, and network owner. The proposed public address is not added as a guessed fix.

## Summary

- IP allow lists and private routing enforce separate parts of network access.
- Organization allow lists require a runner design with supported stable source addresses.
- Azure private networking attaches eligible hosted larger runners to an Azure VNET.
- Use network controls to narrow outbound access and block unwanted inbound paths.
- Keep domain requirements current and restrict private runner groups to justified repositories.
