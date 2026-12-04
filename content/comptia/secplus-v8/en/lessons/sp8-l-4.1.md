---
id: sp8-l-4.1
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.1]
lang: en
title: "\"Mitigating controls: secure baselines, hardening, wireless, firewalls, IDS/IPS, filtering and NAC\""
summary: "How to build and keep secure baselines, harden each kind of device, secure wireless networks, and tune firewalls, intrusion detection, web and DNS filtering and network access control."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "SP 800-94, Guide to Intrusion Detection and Prevention Systems (NIST)"
    checked: 2026-11-24
    expect: ["intrusion detection"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)"
    checked: 2026-11-24
    expect: ["firewall"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-11-24
    expect: ["controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A chain of veterinary clinics merged with a smaller competitor and inherited 40 branch offices. An internal audit of ten branches finds the same problems everywhere: switches with default admin passwords, Wi-Fi using a shared WPA2 password that was printed on a poster, Windows PCs with Telnet and SMBv1 enabled, firewalls with an "any to any" rule at the bottom, and an intrusion detection sensor that nobody has looked at in a year. The security engineer gets a ticket: "Define one baseline for every device type and roll it out to all 40 branches by the end of the quarter."

## What you need to know

### Secure baselines

A **secure baseline** is the approved, hardened configuration for a type of system. It has a life of its own:

1. **Establish**: start from a trusted reference, such as a vendor security guide or a public benchmark, and adapt it to your needs.
2. **Deploy**: push it with automation (group policy, MDM, configuration management, templates), not by hand.
3. **Maintain**: review it when the vendor releases new versions or when threats change, and monitor systems for drift from it.

SP 800-53 includes baseline configuration and configuration settings controls (the CM family) that describe this idea for federal systems.

### Hardening targets

Each device type has its own priorities:

- **Workstations and servers**: remove unneeded software and services, disable old protocols, enforce disk encryption, install EDR, enable the host firewall, apply patches.
- **Mobile devices**: enroll in MDM, enforce screen lock and encryption, block side loading.
- **Switches and routers**: change default credentials, disable unused ports, use SSH instead of Telnet, restrict management to a management VLAN, back up configurations.
- **Cloud infrastructure**: least privilege roles, no public storage by default, logging on, security groups that allow only needed ports.
- **ICS/SCADA, embedded systems, RTOS and IoT**: often cannot run agents. Segment them, change defaults, disable remote services, and apply vendor-tested updates.

### Common hardening techniques

- Change **default passwords** on every device.
- **Disable ports and protocols** that are not used: Telnet, FTP, SMBv1, unused switch ports.
- **Remove unnecessary software**, which also removes its vulnerabilities.
- Install **endpoint protection** and a **host-based firewall**.
- **Encrypt** disks and management traffic.

### Wireless security

- **Site survey** and **heat maps**: measure where the signal reaches, so access points cover the building without leaking far into the parking lot, and to find rogue access points.
- **WPA3**: the current Wi-Fi security standard. WPA3-Personal uses **Simultaneous Authentication of Equals (SAE)**, which resists offline password guessing better than the WPA2 pre-shared key handshake.
- **Enterprise mode** with **RADIUS** and 802.1X: each user or device authenticates with its own credentials or certificate, so one leaked password does not open the network.
- Separate guest Wi-Fi from staff networks.

### Firewalls

NIST SP 800-41 recommends a policy that denies by default and allows only traffic that is needed. Rules are read in order, and the first match wins. Good rules name a specific source, destination, port and protocol, and each has an owner and a reason. An "any to any allow" rule at the end turns the firewall into a router.

### IDS and IPS

NIST SP 800-94 describes intrusion detection and prevention systems:

- **IDS** detects and alerts. **IPS** sits inline and can block.
- **Signature-based** detection matches known patterns. It is precise but misses new attacks.
- **Anomaly-based** detection learns normal behavior and flags deviations. It can find new attacks but produces more false positives.
- Sensors must be tuned and their alerts reviewed, or they add cost without protection.

### Web and DNS filtering

- **Web filtering** blocks categories of sites, known bad URLs and risky downloads. It can be agent-based on the device or centralized through a proxy.
- **DNS filtering** refuses to resolve known malicious or unwanted domains. It is light and works for every application that uses DNS.

### Network access control

**NAC** checks a device before it joins the network: is it known, patched, running EDR? Non-compliant devices go to a quarantine VLAN for remediation. NAC can use 802.1X, agents, or agentless checks.

| Control | Prevents or detects | Best for |
|---|---|---|
| Host firewall | Prevents | Blocking inbound traffic to a single machine |
| Network firewall | Prevents | Enforcing rules between zones |
| IDS | Detects | Visibility without risk of blocking good traffic |
| IPS | Prevents | Blocking known attacks inline |
| DNS filtering | Prevents | Stopping access to malicious domains for all apps |
| NAC | Prevents | Keeping unknown or unhealthy devices off the network |

## How it works in practice

The engineer writes a branch baseline and the rollout steps.

```text
Branch baseline v1.0 (all 40 branches)
Switches:   unique admin passwords from vault; SSH only; unused ports shut and in
            VLAN 999; management via VLAN 10 only; config backup nightly
Wi-Fi:      Staff SSID WPA3-Enterprise, RADIUS with device certificates
            Guest SSID WPA3-Personal (SAE), internet only, rotated monthly
PCs:        GPO: disable SMBv1 and Telnet client; host firewall on; BitLocker;
            EDR installed; local admin password managed by LAPS
Firewall:   default deny; rules per service with ticket ID; remove any/any
IPS:        inline at branch edge, vendor signature set "balanced",
            alerts to central SIEM
DNS:        all clients use filtering resolver; block malware and newly
            registered domains
NAC:        unknown devices -> VLAN 50 (quarantine, portal only)
```

### A firewall rule review

Before removing the "any to any" rule, the engineer turns on logging for it for two weeks and lists what traffic actually matched. Three needed flows appear (the practice software update server, the lab results portal and the card terminal provider). Each gets its own rule. Then the broad rule is removed in a change window.

```text
#  Src           Dst                Port      Action  Ticket
1  VLAN20 PCs    10.0.0.15 (update) TCP 443   allow   CHG-311
2  VLAN20 PCs    lab-portal.example TCP 443   allow   CHG-312
3  VLAN30 POS    pay-provider range TCP 443   allow   CHG-313
99 any           any                any       deny    default
```

### Measuring drift

A weekly job compares each branch's configuration with the baseline and reports any difference. In the first month, two branches had a technician re-enable Telnet for a printer. The fix was to update the printer, not the baseline.

## Common pitfalls

- **Hardening by hand.** Manual changes drift. Deploy baselines with automation and monitor them.
- **Leaving an allow-all rule "just in case".** Log first, write specific rules, then remove it.
- **Deploying an IDS and never tuning it.** Untuned alerts get ignored.
- **Using a shared Wi-Fi password for staff.** Use enterprise mode with individual credentials or certificates.
- **Forgetting devices that cannot run agents.** Protect them with segmentation and network controls.
- **Confusing IDS and IPS.** IDS alerts. IPS blocks and must sit inline.

## Exam focus

- Explain the baseline life cycle: establish, deploy, maintain.
- Choose hardening steps for a device type: workstation, server, switch, router, mobile, cloud, ICS, IoT.
- Select wireless controls: WPA3, SAE, RADIUS, site surveys, heat maps.
- Compare signature and anomaly detection, IDS and IPS, and web versus DNS filtering.
- Explain how NAC handles non-compliant devices.

## Summary

- A secure baseline is established, deployed with automation and maintained over time.
- Hardening removes what is not needed and protects what remains.
- WPA3 with SAE and enterprise authentication with RADIUS secure wireless.
- Firewalls should deny by default with specific, owned rules.
- IDS detects, IPS blocks. Signatures find known attacks, anomaly detection finds unusual behavior.
- DNS filtering and NAC stop bad destinations and unhealthy devices.
