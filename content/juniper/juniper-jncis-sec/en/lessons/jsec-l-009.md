---
id: jsec-l-009
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ipsec-1
lang: en
title: Build the IKE control channel before protecting traffic
summary: Follow IKE negotiation from compatible proposals through authenticated peer identity to the IPsec security
  associations that protect site traffic.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/topic-map/security-ike-basics.html
  title: Internet Key Exchange (Juniper Networks)
  checked: '2026-12-23'
  expect:
  - Phase 1 of IKE Tunnel Negotiation
- url: https://www.juniper.net/documentation/us/en/software/junos/vpn-ipsec/topics/topic-map/security-ipsecvpn-overview.html
  title: IPsec VPN Overview (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - During tunnel setup, the peers establish security associations (SAs)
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
A regional hospital is bringing a new branch firewall online before a planned records-system migration. The branch and data-center gateways can reach each other over the internet, but no protected traffic crosses the link. The network engineer needs to tell whether failure is in peer authentication or in negotiation of the traffic-protection association.
:::

## What you need to know

### The two jobs of tunnel establishment

IKE and IPsec have related but distinct jobs. IKE authenticates the peers and negotiates security parameters. IPsec applies the agreed parameters to packets that cross the tunnel. A configured VPN is not proof that either negotiation completed. Each side must have compatible settings, identify the intended peer, and accept a common proposal.

The operational model has two stages. IKE Phase 1 establishes a protected, authenticated channel between the gateways. IKE Phase 2 negotiates one or more IPsec security associations, often shortened to SAs, for protected data. The two stages are sequential. A Phase 1 SA can be up while Phase 2 has failed, leaving a management display that looks partly healthy but carries no matching data traffic.

### Phase 1 agreement

The Phase 1 proposal describes how peers protect and authenticate IKE negotiation. The documentation identifies encryption and authentication algorithms, a Diffie-Hellman group, and an authentication method such as a preshared key or certificates. Both peers need at least one acceptable matching proposal. A list of proposals can permit a controlled range of compatible choices, but it does not make incompatible settings compatible.

IKEv1 main mode carries three two-way exchanges. The peers first agree on encryption and authentication algorithms. They then exchange Diffie-Hellman material and nonces. They exchange and verify identities in the final exchange, protected by the earlier negotiated encryption. The identity matters because a reachable address does not alone prove that the configured partner is the expected gateway.

IKEv1 aggressive mode compresses negotiation into fewer messages, but the identity exchange is not protected in the same manner as main mode. Do not select a mode only to make a failed tunnel come up. Confirm what the peer supports, the identity requirements, and the organization’s security standard. IKEv2 has its own exchange model and does not use IKEv1 main or aggressive mode labels. A troubleshooting note should name the negotiated IKE version instead of mixing the versions’ terminology.

### Phase 2 agreement

After a secure authenticated channel exists, the peers negotiate the IPsec SA parameters. The proposal identifies ESP or AH and the relevant encryption and authentication settings. It can include a Diffie-Hellman group when Perfect Forward Secrecy is configured. Phase 2 also checks traffic selectors or proxy IDs, which describe the local and remote address ranges that may use the association. Mismatched selectors can prevent the data SA from forming even when Phase 1 is healthy.

An SA is directional state used by IPsec, not a single bidirectional pipe with one shared identifier. Operational displays can show separate inbound and outbound entries. A site may also use multiple Phase 2 SAs for separate selectors. Count and naming therefore depend on the VPN design. For fault isolation, ask which negotiation stage is absent instead of assuming every site-to-site connection has exactly one displayed row.

### Distinguish configuration from runtime state

An IKE policy defines acceptable negotiation settings. An IKE gateway associates that policy with a peer and the external interface that receives IKE packets. An IPsec policy describes data-protection parameters. A VPN object connects the gateway and IPsec policy. These configuration objects express intent. Runtime SAs show whether peers actually negotiated and established state.

A successful IKE Phase 1 exchange is necessary but insufficient for user traffic. A tunnel can have an IKE SA and no IPsec SA. Conversely, an IPsec SA entry should be interpreted with the corresponding gateway, selector, direction, and lifetime. Keep the remote address and identity from the change record available when checking the output.

## How it works in practice

During the hospital change window, the engineer first checks reachability and confirms the peer address from the approved design. Then the engineer checks IKE state and IPsec state separately from operational mode:

```text
show security ike security-associations
show security ike security-associations detail
show security ipsec security-associations
show security ipsec security-associations detail
```

Suppose the IKE display contains the expected peer and shows the association up, but the IPsec display has no association for the branch. This narrows the fault to Phase 2 or the VPN binding, not basic IKE peer authentication. Compare the IPsec proposal, VPN references, and local and remote selectors on both devices. Do not change several settings at once. Record the current values, agree on one controlled correction with the remote administrator, and recheck both displays.

If the IKE association is absent, inspect the peer address, external interface, authentication material, and Phase 1 proposal. Check the version and authentication method at both ends. A certificate-based peer needs valid identity and certificate trust settings. A preshared-key peer needs matching secret configuration without disclosing the secret in a ticket. A configuration diff should show object names and parameter changes, never the secret value.

A useful incident worksheet is concise:

```text
Peer: 198.51.100.22
IKE version: IKEv2
IKE SA: UP, verified at 14:12 UTC
IPsec SA: absent for 10.44.0.0/16 to 10.80.0.0/16
Last change: branch selector update, approved ticket CHG-4821
Next check: compare selectors and Phase 2 proposal on both gateways
```

The documentation states that `show security ike security-associations` lists active IKE SAs and `show security ipsec security-associations` lists active IPsec SAs. The separate commands make the stage boundary operationally useful. An IKE SA with no IPsec SA is a specific observation, not a conclusion about the cause. Continue with the proposal and selector comparison.

| Observation | Likely investigation area | Next administrative check |
|---|---|---|
| No IKE SA for the remote peer | Phase 1, peer reachability, authentication | Confirm address, receiving interface, policy, identity, and shared authentication settings |
| IKE SA is up, IPsec SA absent | Phase 2 or VPN references | Compare IPsec proposal, VPN binding, and traffic selectors |
| Both association types appear | Negotiation established | Verify routes, policy, counters, and permitted test traffic |
| SA appears and then expires or drops | Lifetime, rekey, or changing path | Compare timestamps and peer logs before adjusting timers |

```oca-lab
{
  "id": "jsec-l-009-ike-phase-triage",
  "type": "branch",
  "title": "Locate the failed VPN negotiation stage",
  "prompt": "Use the recorded configuration and runtime evidence to select a safe administrative next step.",
  "start": "associations",
  "nodes": {
    "associations": {
      "prompt": "The expected peer has an active IKE SA, but no IPsec SA exists for the branch selector. What should administrators compare?",
      "choices": [
        {
          "label": "Compare Phase 2 proposals, VPN references, and both traffic selectors, starting with the changed selector.",
          "next": "verify",
          "verdict": "best",
          "outcome": "Investigation follows the absent data association",
          "explain": "An active IKE SA is evidence Phase 1 completed. Missing IPsec state points to Phase 2 negotiation or bindings."
        },
        {
          "label": "Replace peer authentication secret before inspecting selectors.",
          "verdict": "avoid",
          "outcome": "A Phase 1 change lacks supporting evidence",
          "explain": "Existing IKE SA shows peer authentication and Phase 1 succeeded. Secret rotation does not address changed selector evidence."
        }
      ]
    },
    "verify": {
      "prompt": "Both IKE and IPsec associations now appear, but the user subnet still cannot reach the application. Which check follows negotiation verification?",
      "choices": [
        {
          "label": "Check route lookup, policy match, selector coverage, and counters for an approved test flow.",
          "verdict": "best",
          "outcome": "Forwarding is checked after negotiation",
          "explain": "A usable tunnel also depends on traffic reaching the correct interface and matching policy and selectors."
        },
        {
          "label": "Rebuild the VPN because an established SA cannot pass traffic reliably.",
          "verdict": "avoid",
          "outcome": "Healthy negotiation is discarded without path evidence",
          "explain": "Associations show negotiation established. Rebuilding does not test forwarding; check route, policy, counters, and selectors."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a configured VPN as an established tunnel.** Verify runtime associations on both peers.
- **Calling Phase 1 success end-to-end success.** Check for the IPsec SA that protects data.
- **Changing Phase 1 settings to fix selector mismatch.** First identify which stage is failing.
- **Assuming the peer address proves identity.** Verify the configured IKE identity and authentication method.
- **Publishing a preshared key in an incident ticket.** Record the secret reference or rotation event, not the secret itself.
- **Mixing IKEv1 mode language with IKEv2.** Record the negotiated version and use that version’s terms.
:::

:::predict Two gateways show an IKE SA up, but the branch subnet has no IPsec SA. The change record shows only the remote traffic selector changed yesterday. Should the administrator rotate the preshared key first?
No. An active IKE SA shows Phase 1 succeeded. Compare Phase 2 proposals, VPN references, and local and remote selectors on both peers, starting with the changed selector. Rotate authentication material only when evidence implicates peer authentication, and never place the secret in the ticket.
:::

:::exam-lens Exam focus
- Explain how IKE Phase 1 establishes a protected and authenticated channel.
- Recognize that Phase 2 negotiates the IPsec SAs for data traffic.
- Distinguish Phase 1 proposal attributes from Phase 2 protection parameters.
- Use separate IKE and IPsec association displays to locate the failed stage.
- Relate peer identity and traffic selectors to successful establishment.
:::

## Summary

- IKE negotiation establishes peer security state before IPsec protects application traffic.
- Phase 1 covers IKE peer authentication and channel parameters.
- Phase 2 negotiates IPsec SAs and traffic selectors for the data path.
- An active IKE SA does not prove that a usable IPsec SA exists.
- Check runtime state by stage, then compare the relevant settings on both peers.
