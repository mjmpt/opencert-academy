---
id: az700-l-connectivity-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-2
lang: en
title: Configure point-to-site authentication and clients
summary: Configure point-to-site identity methods and client profiles, then diagnose
  authentication, routing, DNS and platform-specific failures.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Configure RADIUS authentication Configure authentication by using Microsoft Entra
    ID
  - Implement a VPN client configuration file
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-about
  title: About point-to-site VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - lets you create a secure connection to your virtual network
  - Install the client certificate on each connecting client computer
  - A P2S connection is established by starting it from the client computer
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-entra-gateway
  title: Configure Microsoft Entra authentication for P2S VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - using the new Microsoft-registered Azure VPN Client App ID
  - Configure P2S VPN gateway for Microsoft Entra ID authentication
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
A healthcare analytics team is expanding remote access from a small Windows pilot to Windows and macOS devices. The security architecture calls for Microsoft Entra sign-in, while a legacy contractor group still authenticates through a RADIUS service. The current gateway profile was generated before the new client pool and DNS settings were approved. You must configure the authentication path, publish a correct client package, and troubleshoot user reports without weakening access controls.
:::

## What you need to know

### Entra ID authentication has specific prerequisites

Microsoft Entra ID authentication for Azure VPN Gateway is supported only with documented combinations of gateway configuration, tunnel type, and VPN client. Review the current Microsoft Learn procedure for the tenant, gateway, and client requirements. The administrator configures the appropriate tenant and audience values, enables the supported P2S tunnel, and downloads a profile intended for that configuration. A generic OpenVPN profile may not contain the Entra-specific settings needed for sign-in.

Identity configuration should follow least privilege. Assign access only to groups that need remote connectivity and review membership regularly. Authentication proves the user's identity; it does not automatically grant access to every application or subnet. Use network controls and application authorization to constrain what an authenticated client can reach. Keep sign-in failures and VPN connection events available to the operations team, while avoiding collection of unnecessary personal data.

A successful browser sign-in can still be followed by a client tunnel failure. Check whether the installed Azure VPN Client version supports the generated profile and whether the profile was imported correctly. Verify tenant selection, account eligibility, and any documented client registration steps. Compare a failing user's configuration with a known-good managed device, but do not copy authentication tokens or user-specific secrets between endpoints.

### RADIUS authentication delegates the decision

With RADIUS, Azure VPN Gateway sends authentication requests to the configured RADIUS server. The gateway needs network reachability to the server and matching configuration, including the shared secret. The RADIUS service must recognize the connecting user and return an allowed or rejected result. Check server logs and gateway diagnostics together to locate a failure. A timeout suggests reachability, firewall, or service availability; an explicit reject points toward user policy or credentials.

Design for RADIUS availability. Use the supported primary and secondary server configuration where applicable, validate routes and security rules from the gateway subnet, and test failover. Securely rotate the shared secret on both sides. Do not include it in a script committed to source control or pasted into a ticket. If the organization cannot operate the RADIUS path reliably, prefer an authentication method that meets the same requirements with fewer dependencies.

### Certificate authentication and client requirements

Certificate authentication depends on a valid chain from the client certificate to the trusted root configured for the VPN gateway. Ensure the certificate is within its validity period, intended for the required authentication use, and installed with its private key on the connecting device. A certificate installed only in a user store may not be visible to a client expecting a machine certificate, or vice versa. Follow the platform-specific import procedure.

Revocation and renewal must be planned. A lost laptop should not retain access merely because a profile file was removed from a portal. Use the organization's certificate lifecycle process and validate how the selected Azure configuration handles revoked or expired certificates. If multiple trusted roots are configured, track which client cohorts depend on each one so retirement does not unexpectedly disconnect users.

### Configure and distribute the client profile

The profile package is part of the production configuration. It identifies the gateway and connection behavior, and may contain protocol-specific configuration. Generate a fresh profile after relevant gateway changes and distribute it through managed endpoint tooling. Users should not fetch arbitrary profiles from a shared drive or a link that can be replaced without review.

Client operating systems differ in supported protocols, certificate stores, and profile import steps. Maintain separate, tested instructions for each platform. For OpenVPN, use the client application Microsoft documents for the selected authentication mode. For IKEv2 or SSTP, verify platform support and the required built-in client configuration. Keep client versions current under endpoint policy and test upgrades in a pilot ring.

If full tunneling is required, route client internet traffic through Azure and account for firewall inspection, outbound connectivity, and capacity. If split tunneling is used, send only approved private prefixes through the VPN and document that ordinary internet traffic exits locally. DNS behavior must match the routing decision. A resolver that is not reachable through the active tunnel cannot resolve private names. Test both a private name and an external name to confirm the intended path.

### Diagnose by evidence

Collect the user identity category, client operating system and version, profile version, connection timestamp, assigned client IP, authentication method, and relevant error text. Do not ask the user to send private keys, passwords, or token contents. Compare the event against gateway diagnostics and, for RADIUS, the server's corresponding request record.

An authentication failure should be investigated at the identity, certificate, or RADIUS layer. A tunnel negotiation failure calls for checking protocol support, profile configuration, and gateway settings. A connected client that cannot reach a subnet needs route, NSG, firewall, and return-path analysis. A private name lookup failure needs DNS server and suffix checks. This ordering avoids replacing a working client profile to solve an unrelated application rule.

## How it works in practice

The team divides users into two cohorts. Employees use Microsoft Entra authentication through the supported OpenVPN client configuration. Contractors continue through RADIUS while their contract remains active. The team confirms the gateway SKU and P2S settings support the required configurations, then documents which profile package belongs to each group. It verifies that the address pool is unique and that remote prefixes and DNS resolver addresses are reachable from clients.

The operator configures the P2S authentication settings in the virtual network gateway blade, saves the configuration, and retrieves the appropriate client package. The exact UI wording and download layout are subject to product updates, so the change procedure links to Microsoft's current Entra P2S and client configuration articles. The package is scanned, versioned, and assigned through endpoint management to a small pilot group.

The pilot run captures a minimal diagnostic record:

```text
User cohort: employee
Client: Azure VPN Client, managed Windows device
Profile version: p2s-2026-12-12.2
Authentication: Microsoft Entra ID
Assigned client address: 172.30.240.18
Tunnel: connected
Private DNS lookup: success
Application TCP test: success
```

For the contractor test, the operations engineer verifies that the gateway can reach the RADIUS server and that the server records the request. The test account is authorized only for the contractor group. The team rotates a test shared secret during a controlled maintenance task and confirms that both endpoints accept the new value before closing the change.

The support guide groups errors by observable stage. If the user cannot sign in, verify group assignment and the documented tenant/client setup. If sign-in works but no tunnel forms, compare protocol, client version, and profile. If the tunnel forms but private resources fail, inspect routes and security controls. If private names fail, test the configured DNS server address and check that its route goes through the VPN. If only one platform fails, compare its supported protocol and certificate store with the official requirements.

When the gateway address pool or DNS server changes, the administrator creates a new profile version, tests it on each client platform, and deploys it to the pilot ring. A broad rollout follows only after sign-in, tunnel establishment, private DNS, and application access succeed. The prior package remains available for rollback for the approved transition period, then is withdrawn so new devices do not import stale settings.

### Compare authentication models

| Method | Identity evidence | Main operational dependency | Typical diagnostic evidence |
| --- | --- | --- | --- |
| Microsoft Entra ID | User sign-in under supported client configuration | Tenant, group assignment, and compatible VPN client | Sign-in record and client profile version |
| RADIUS | Authentication decision from central RADIUS service | Gateway reachability and RADIUS service health | Gateway event and matching RADIUS log entry |
| Certificate | Client certificate chaining to configured trusted root | Issuance, private-key protection, renewal, and revocation | Certificate chain, validity, and client store |

:::predict Windows and macOS users need Entra authentication, while contractors still use RADIUS; the generated client profile predates an approved pool and DNS change. What should be corrected first?
Confirm the gateway authentication prerequisites and client platform support, regenerate the profile with the approved pool and DNS settings, and distribute the correct package to each user group. Keep the contractor RADIUS path separately tested and retain its intended access scope.
:::
```oca-lab
{
  "id": "az700-connectivity-2b-client-auth-profile",
  "type": "branch",
  "title": "Publish the correct P2S profile for each user group",
  "start": "profile",
  "nodes": {
    "profile": {
      "prompt": "A Windows and macOS pilot needs Entra authentication, but the current package predates an approved address pool and DNS change. What should the team do first?",
      "choices": [
        {
          "label": "Edit the old package on each laptop and leave the gateway profile unchanged.",
          "verdict": "avoid",
          "outcome": "Client configurations can diverge from the gateway and from one another.",
          "explain": "The profile must match approved gateway settings. A repeatable generated package gives the pilot consistent routes and DNS configuration."
        },
        {
          "label": "Verify gateway and client prerequisites, then generate and test a fresh Entra profile with the approved pool and DNS values.",
          "verdict": "best",
          "outcome": "The package matches the current approved configuration and the tested client platforms.",
          "explain": "A stale client package can carry outdated pool or DNS settings. Confirm platform support and publish a fresh profile before distributing it.",
          "next": "contractor"
        }
      ]
    },
    "contractor": {
      "prompt": "Contractors still use RADIUS. How should their access path be handled during the Entra rollout?",
      "choices": [
        {
          "label": "Keep RADIUS as a separately documented and tested authentication path with its intended user and network scope.",
          "verdict": "best",
          "outcome": "The workforce migration can proceed without silently broadening or breaking contractor access.",
          "explain": "The scenario requires two authentication groups. Validate each path and keep its access scope explicit rather than assuming one profile fits both."
        },
        {
          "label": "Switch contractors to the Entra profile without checking identity readiness or their client compatibility.",
          "verdict": "avoid",
          "outcome": "Contractors may lose access or receive a profile whose authentication requirements they cannot satisfy.",
          "explain": "Authentication method, user readiness, and client support must be verified for each group before a profile change."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using a profile for the wrong authentication mode.** Generate and distribute the package associated with the configured tunnel and identity method.
- **Assuming identity sign-in grants broad network access.** Apply network and application authorization after authentication.
- **Ignoring RADIUS reachability.** A correct user policy cannot help if the gateway cannot contact the server.
- **Sharing certificate private keys.** Issue device-appropriate credentials and protect their lifecycle.
- **Testing only one operating system.** Validate actual client versions, profile imports, and certificate stores on each supported platform.
- **Confusing connection status with DNS or application success.** Test the resolver, private name, route, and application port as separate steps.
:::

:::exam-lens Exam focus
- Configure Entra ID, RADIUS, or certificate authentication only with compatible tunnel and client requirements.
- Identify the role of tenant settings, user assignment, RADIUS reachability, and trusted certificate roots.
- Select and distribute the correct client configuration package.
- Troubleshoot sign-in, tunnel formation, routes, DNS, and application access as distinct stages.
- Recognize that client OS and client software requirements affect the design.
:::

## Summary

- Authentication method selection introduces distinct identity and availability dependencies.
- Entra ID P2S requires the documented gateway and client configuration combination.
- RADIUS depends on server reachability, matching settings, and an available service.
- Certificate access requires trusted roots, protected private keys, and lifecycle management.
- Client profiles must match the configured tunnel and be tested on every supported platform.
- Troubleshooting should move from authentication through tunnel, route, DNS, and application checks.
