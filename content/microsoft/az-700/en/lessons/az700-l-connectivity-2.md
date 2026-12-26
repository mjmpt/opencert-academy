---
id: az700-l-connectivity-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-2
lang: en
title: Plan point-to-site VPN access
summary: Choose compatible point-to-site tunnel and authentication options, and validate
  address pools, client profiles, routes and DNS.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Select an appropriate virtual network gateway SKU for point-to-site VPN requirements
  - Select and configure a tunnel type
  - Select an appropriate authentication method
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-about
  title: About point-to-site VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - lets you create a secure connection to your virtual network
  - A P2S connection is established by starting it from the client computer
  - Install the client certificate on each connecting client computer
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
A consulting firm needs engineers to reach private Azure subnets from managed laptops while they travel. The security team requires individual authentication, controlled client configuration, and a clear process for certificate renewal. A pilot connects successfully from one laptop but fails on another because the client has a different operating system and an incompatible tunnel option. You must select a point-to-site design and produce a repeatable client rollout.
:::

## What you need to know

### Understand the point-to-site path

A point-to-site (P2S) VPN creates an encrypted connection from an individual client to an Azure virtual network gateway. The client receives a VPN address from the configured address pool. Azure routes traffic from that client toward the selected VNet and connected networks according to gateway and network routes. The pool must not overlap with the VNet, on-premises networks, or other client pools that participate in the same routed environment.

P2S access is useful for mobile or remote users who need private network connectivity without a dedicated site-to-site edge device. It is not automatically a replacement for application-level access controls. A connected client still needs routes, DNS resolution, and authorization to reach the intended service. Limit the address ranges and network rules to the business need, and monitor the gateway and client sign-in events.

The gateway SKU and gateway configuration constrain which tunnel types and features can be enabled. Check the current Azure VPN Gateway support matrix for the selected SKU, operating systems, and authentication type. Do not infer support from a client app alone. A client package generated for one tunnel type may not contain the right configuration for another.

### Choose tunnel type and authentication together

Azure P2S supports multiple tunnel protocols, with support varying by platform and gateway configuration. OpenVPN uses TLS and is often useful when clients need broad platform support or Entra ID authentication. IKEv2 is an IPsec-based option with operating-system support requirements. SSTP has its own client and platform constraints. Choose based on required clients, authentication method, network policy, and gateway capabilities, then verify the current support table.

Authentication determines how Azure validates the connecting user or device. Certificate authentication uses a trusted root certificate configured on the gateway and a client certificate installed on each device. The client certificate must chain to the trusted root and be valid. This method requires secure issuance, distribution, renewal, and revocation processes. A copied client profile without a valid certificate is not sufficient.

Microsoft Entra ID authentication provides identity-based sign-in for supported OpenVPN configurations. It requires the correct gateway configuration, tenant settings, and compatible VPN client. Administrators should validate the documented audience and client requirements rather than assuming any Entra-joined device can connect. Conditional Access and user assignment should be designed with the identity configuration, but they do not replace network-level segmentation.

RADIUS authentication delegates user authentication to a RADIUS server. The Azure gateway must be configured to reach the RADIUS endpoint, and the client and server settings must align. This can integrate with an existing authentication platform, but adds a dependency on server availability and network reachability. Plan redundant RADIUS service and test the full chain, including shared-secret management, before rollout.

### Client configuration and routing

After configuring P2S, download or generate the VPN client profile using the supported portal, PowerShell, or CLI workflow. The package can include configuration for supported client operating systems and tunnel types. Distribute only the relevant profile. Keep private keys and client certificates protected, and provide installation steps suited to the managed device platform.

Client routes determine which destinations use the VPN. Depending on the design, the client can send traffic for Azure prefixes through the tunnel while ordinary internet traffic stays local, or route a broader set of traffic through Azure. Review split-tunnel behavior deliberately. If DNS names fail while IP connectivity works, inspect the client DNS configuration and the DNS servers reachable through the tunnel. A working tunnel does not guarantee that the client learned the expected DNS suffix or resolver.

When a VNet or connected network prefix changes, update the gateway and regenerate or redistribute client configuration if the documented workflow requires it. Old profiles may omit new routes or point users to stale gateway configuration. Version client packages and record the date, supported tunnel, and certificate expiry policy. Do not email private keys or store them in a shared public folder.

### Decide through a requirements matrix

| Requirement | Design question | Evidence before deployment |
| --- | --- | --- |
| Managed Windows and macOS clients | Which tunnel protocols are supported by each OS? | Current Azure client and gateway support matrix |
| Individual identity and central policy | Is Entra authentication supported for the selected tunnel? | Tenant, client, and gateway configuration requirements |
| Existing authentication infrastructure | Can RADIUS be reached reliably from the gateway? | Reachability, redundancy, and shared-secret process |
| Device-specific trust | Can certificates be issued and revoked safely? | Root trust, renewal, and revocation procedures |
| Azure-only access | Which VNet prefixes and DNS settings must clients receive? | Generated profile and end-to-end name resolution test |
| Broad traffic inspection | Should internet-bound client traffic traverse Azure? | Route design, firewall capacity, and operational ownership |

## How it works in practice

The consulting firm supports Windows laptops and a smaller macOS fleet. The team first records required Azure subnets, on-premises prefixes, client address pool, and DNS servers. It checks that `172.30.240.0/24` is unused across connected environments. The administrator verifies the selected VPN gateway SKU supports the chosen OpenVPN and Entra authentication configuration in the target region. Only then does the team enable P2S and configure the address pool and authentication settings.

The portal workflow is: open the virtual network gateway, select Point-to-site configuration, configure the address pool, choose a supported tunnel type and authentication method, save, then download the client profile. Exact labels can change, so use the current Learn walkthrough when performing a production change. The generated profile is tested on one managed device per operating system before deployment through endpoint management.

A pilot checklist separates connection from service access:

```text
1. Install the approved VPN client and current profile.
2. Authenticate using the assigned identity or issued certificate.
3. Confirm the client receives an address from 172.30.240.0/24.
4. Confirm the expected Azure private route uses the VPN interface.
5. Resolve the internal service name using the intended resolver.
6. Connect to the approved application port.
7. Disconnect and confirm the client route is removed.
```

If user authentication succeeds but the application name does not resolve, check DNS server settings and the route to that resolver. If DNS resolves and the connection times out, inspect NSGs, firewall rules, effective routes, and the application's listener. If one device cannot establish a tunnel, compare operating-system version, client version, selected tunnel, certificate validity, and generated profile timestamp with the known-good device.

For certificate authentication, issue an individual client certificate from the organization's approved PKI. Install the issuing root certificate in the gateway configuration, upload the public client certificate chain as required by the supported workflow, and install the client certificate with its private key on the managed device. Keep issuance and revocation records. For Entra authentication, grant only the needed users access and validate sign-in using the official client and tenant configuration. For RADIUS, test gateway-to-server reachability and authentication logs before extending the pilot.

When the team updates an address prefix, it creates a new profile version, tests it on pilot devices, then deploys it to the fleet. It announces the retirement date for the older profile and removes outdated packages from distribution. The operations runbook includes a rollback path and a support contact, but does not publish shared credentials or private keys.

:::predict One managed laptop connects by P2S, while a second operating system fails with an incompatible tunnel option; what should the rollout standardize?
Choose a tunnel type supported by each client platform and pair it with the required authentication method. Publish a tested profile with the approved address pool, routes, DNS, and renewal instructions, then validate from each operating system in the pilot.
:::

:::warning Common pitfalls
- **Selecting a tunnel based on preference alone.** Confirm support across the gateway SKU, authentication option, and every client operating system.
- **Overlapping the client pool.** Check it against Azure, datacenter, branch, and other remote-access ranges.
- **Treating successful sign-in as network authorization.** Test routes, DNS, NSGs, firewalls, and application permissions independently.
- **Distributing stale profiles.** Version generated configuration and reissue it when gateway settings or route requirements change.
- **Using certificates without lifecycle controls.** Define issuance, protection, expiry, renewal, and revocation before broad deployment.
- **Assuming Entra authentication works with any client protocol.** Validate the precise supported tunnel and client workflow in current Microsoft documentation.
:::

:::exam-lens Exam focus
- Select a P2S tunnel type based on client platform and feature requirements.
- Compare certificate, Microsoft Entra ID, and RADIUS authentication and their dependencies.
- Identify gateway SKU and operating-system compatibility as design constraints.
- Understand the client address pool, routes, DNS, and generated configuration profile.
- Diagnose client-side failures separately from authentication, gateway, and application-path failures.
:::

## Summary

- P2S provides individual remote clients an encrypted path to an Azure VPN gateway.
- The client address pool must be planned with all routed networks in mind.
- Tunnel type, gateway SKU, authentication, and client operating system must be compatible.
- Certificate, Entra ID, and RADIUS authentication require different configuration and operations.
- Generated profiles, routes, DNS, and application policy all affect the final user experience.
- Test each client platform and the complete service path before broad rollout.
