---
id: sp8-l-4.1
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.1]
lang: en
title: "Mitigating controls: secure baselines, hardening, wireless, firewalls, IDS/IPS, filtering and NAC"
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

:::brief Standardizing 40 inherited veterinary clinic branches
After acquiring a smaller competitor, a chain of veterinary clinics inherits 40 branch offices. An audit of the first ten locations finds identical hygiene failures across the board: switches still use factory admin passwords, staff Wi-Fi relies on a shared WPA2 passphrase taped to the breakroom wall, workstations run Telnet and SMBv1, branch firewalls end with a temporary `allow any any` rule, and an aging IDS sensor has gone unreviewed for a full year. Security engineering must establish one repeatable baseline and deploy it across all 40 branches within one quarter.
:::

## Secure baselines and target-specific hardening

A **secure baseline** captures the approved, hardened state for each asset class. It operates as a continuous lifecycle rather than a one-time checklist:

1. **Establish**: derive settings from vendor hardening guides or industry benchmarks (aligned with NIST SP 800-53 CM controls).
2. **Deploy**: push configurations automatically via Group Policy, MDM, Ansible, or cloud templates so every host matches identically.
3. **Maintain**: monitor continuously for configuration drift and refresh baselines whenever operating systems, firmware, or threats evolve.

Common hardening actions apply everywhere: replace **default credentials**, disable legacy plaintext services (**Telnet**, **FTP**, **SMBv1**), shut unused switch ports, remove unneeded software, enable host firewalls and full-disk encryption, and deploy EDR agents. Where devices cannot run agents (**ICS/SCADA**, **IoT**, **RTOS**, **embedded controllers**), shift protection to network segmentation, VLAN isolation, and strict firewall filtering.

### Wireless security: surveys, WPA3, and RADIUS

A wireless **site survey** and RF **heat map** ensure coverage serves clinic exam rooms without spilling unnecessarily into public parking lots, while exposing rogue access points. Modern deployments enforce **WPA3**:

- **WPA3-Personal (SAE)**: replaces legacy WPA2 pre-shared key handshakes with **Simultaneous Authentication of Equals (SAE)**, resisting offline dictionary attacks on guest networks.
- **WPA3-Enterprise (802.1X + RADIUS)**: authenticates each employee or managed laptop individually via unique credentials or device certificates so one leaked passphrase never compromises the entire branch.

## Firewalls, IDS/IPS, filtering, and NAC

**NIST SP 800-41 Rev. 1** recommends explicit **default-deny firewall policies**. Firewalls evaluate ACL rules top to bottom using **first-match** order: the first matching rule decides allow or deny immediately, and remaining rules below it are ignored. Placing a broad `allow any any` rule above a specific `deny` rule silently disables the block.

**NIST SP 800-94** distinguishes intrusion monitoring modes: **IDS** monitors passively and raises alerts without interrupting traffic; **IPS** sits inline and drops matching packets immediately. **Signature-based** engines match known attack patterns accurately yet miss novel zero-days; **anomaly-based** engines learn baseline behavior to catch unknown threats at the cost of higher false positives requiring tuning.

| Mitigating control | Mode | Primary operational strength |
|---|---|---|
| Host firewall | Preventive | Blocks unauthorized inbound/outbound ports on a single endpoint |
| Network firewall | Preventive | Enforces ordered, default-deny rules between security zones |
| IDS sensor | Detective | Alerts on attacks without risking accidental outage to live traffic |
| IPS appliance | Preventive | Drops malicious packets inline at zone boundaries |
| Web / DNS filtering | Preventive | Blocks malicious URLs or refuses to resolve known bad domains |
| NAC (802.1X / agent) | Preventive | Quarantines unknown or unpatched devices before granting LAN access |

## Hardening workflows across diverse infrastructure targets

Applying a single generic checklist fails because workstations, cloud accounts, and industrial controllers expose completely different attack surfaces:

- **Workstations and servers**: deploy CIS-aligned OS baselines via Group Policy or Ansible, remove unused administrative tools and compilers, enforce Windows LAPS or rotated root credentials, require BitLocker/LUKS full-disk encryption, enable host firewalls restricting east-west SMB/RDP/SSH, and forward security event logs centrally.
- **Network switches and routers**: disable HTTP/Telnet/SNMPv1/SNMPv2c, enable SSHv2 and SNMPv3 with strong authentication, assign unused switch ports to a dead-end parking VLAN (`shut` and unassigned), restrict management plane access to an isolated VLAN via ACLs, and back up running configurations nightly into version control.
- **Mobile devices**: require MDM enrollment, enforce device encryption, strong screen locks, OS version floors, and block unknown-source app installation (sideloading). Configure remote wipe capabilities for lost corporate endpoints.
- **Cloud infrastructure**: enforce MFA on all root and IAM users, disable public object storage access by default at the organization level, restrict security groups to specific source CIDRs rather than `0.0.0.0/0`, and enable immutable cloud audit trails across every region.
- **OT, ICS, IoT, and embedded hardware**: because agents often cannot run on RTOS firmware, place devices inside isolated VLANs with strict egress filtering, rotate factory credentials, disable unnecessary web/remote-support services, and apply vendor-certified firmware updates during planned plant shutdowns.

## Tuning IDS/IPS and layering DNS and web filtering

An untuned IDS or IPS rapidly destroys SOC credibility. Start inline IPS appliances in **detection-only (IDS)** mode for two to four weeks, reviewing high-volume signatures against legitimate business protocols (such as backup agents or vulnerability scanners). Disable noisy false-positive signatures only after verifying benign traffic, never globally across unrelated subnets. Pair host and network firewalls with **DNS filtering** (blocking command-and-control and newly registered domains at resolution time across every application, even non-browser utilities) and **web filtering** (inspecting URLs, categories, and risky downloads). **NAC** completes the perimeter by checking device identity, patch level, and active EDR health before assigning the switch port to a production VLAN, placing non-compliant machines in a restricted remediation network.

During mergers or multi-branch rollouts, standardize naming conventions and **configuration drift reporting** early. Automated weekly diffs comparing live switch configs, GPO settings, and firewall exports against Git-stored baseline templates reveal unauthorized technician workarounds within days rather than waiting for an annual external audit to uncover reopened Telnet ports or forgotten guest Wi-Fi bridges.

```oca-lab
{
  "id": "sp8-4-1-firewall-acl-policy",
  "type": "policy",
  "evaluation": "first-match",
  "title": "Firewall ACL rule order lab (first-match)",
  "prompt": "Toggle or inspect these branch firewall rules evaluated in FIRST-MATCH order (top to bottom). Verify why placing a broad allow rule above a deny breaks protection.",
  "trademark": "Simulated firewall ACL evaluation modeled on NIST SP 800-41 Rev. 1 guidance. OpenCert Academy is independent and not affiliated with NIST or CompTIA.",
  "rules": [
    { "id": "R1-LEGACY-ANY", "effect": "ALLOW", "subject": "VLAN20-PCs", "action": "TCP-23-TELNET", "resource": "*", "enabled": true },
    { "id": "R2-UPDATE-HTTPS", "effect": "ALLOW", "subject": "VLAN20-PCs", "action": "TCP-443", "resource": "update-server", "enabled": true },
    { "id": "R3-DENY-TELNET", "effect": "DENY", "subject": "VLAN20-PCs", "action": "TCP-23-TELNET", "resource": "*", "enabled": true },
    { "id": "R4-POS-PAYMENT", "effect": "ALLOW", "subject": "VLAN30-POS", "action": "TCP-443", "resource": "payment-gw", "enabled": true },
    { "id": "R5-DEFAULT-DENY", "effect": "DENY", "subject": "*", "action": "*", "resource": "*", "enabled": true }
  ],
  "requests": [
    { "label": "Workstation Telnet to branch switch (disable R1 to fix)", "subject": "VLAN20-PCs", "action": "TCP-23-TELNET", "resource": "switch-mgmt", "expect": "DENY", "explain": "First-match order hits R1 first. Disabling R1 lets traffic reach R3-DENY-TELNET." },
    { "label": "Workstation HTTPS to software update server", "subject": "VLAN20-PCs", "action": "TCP-443", "resource": "update-server", "expect": "ALLOW", "explain": "R2 explicitly allows authorized HTTPS patching traffic." },
    { "label": "POS terminal HTTPS to payment gateway", "subject": "VLAN30-POS", "action": "TCP-443", "resource": "payment-gw", "expect": "ALLOW", "explain": "R4 allows only payment traffic from the POS VLAN." },
    { "label": "POS terminal trying to reach internal update server", "subject": "VLAN30-POS", "action": "TCP-443", "resource": "update-server", "expect": "DENY", "explain": "No rule matches VLAN30-POS -> update-server, so R5 default-deny drops it." }
  ]
}
```

## Branch baseline v1.0 rollout across 40 clinics

Before deleting each branch's legacy `allow any any` rule, engineering enables hit logging for 14 days to capture every legitimate workflow (software updates, lab results portal, payment terminal gateway), writes narrow ticketed allow rules, and only then enforces default deny:

```text
Branch baseline v1.0
Switches:   vaulted unique passwords; SSH only; unused ports shut (VLAN 999);
            management locked to VLAN 10; automated nightly config backup
Wi-Fi:      Staff SSID -> WPA3-Enterprise (RADIUS + machine certificates)
            Guest SSID -> WPA3-Personal (SAE), client isolation, internet only
PCs:        GPO disables SMBv1 and Telnet; host firewall + BitLocker + EDR + LAPS
Firewall:   first-match default-deny policy; every allow rule cites a ticket ID
IPS:        inline at branch edge forwarding tuned alerts to central SIEM
DNS:        filtering resolver blocks known malware and newly registered domains
NAC:        non-compliant or unknown endpoints routed to VLAN 50 (quarantine)
```

Weekly automated drift checks caught two clinics where a technician re-enabled Telnet to accommodate an aging receipt printer. Engineering replaced the printer firmware rather than loosening the baseline.

:::predict A branch firewall has `ALLOW any -> any` on line 1 and `DENY VLAN20 -> TCP 23` on line 5. What happens when a PC opens Telnet?
It is **allowed**. Under **first-match** evaluation, the firewall stops evaluating at line 1 and never reaches the explicit deny rule on line 5. Always place specific rules above broader rules and finish with a default-deny catch-all.
:::

:::warning Never harden manually or ignore untuned IDS alerts
Manual hardening guarantees configuration drift across dozens of branches. Automate deployment via GPO/MDM/templates. Likewise, an untuned IDS flooding analysts with false positives gets ignored completely during a real intrusion.
:::

:::exam-lens What SY0-801 tests on sp8-4.1
Recall the **establish, deploy, maintain** baseline cycle, target-specific hardening steps, **WPA3-Personal (SAE)** vs. **WPA3-Enterprise (802.1X/RADIUS)**, **first-match default-deny** firewall policy order, **IDS vs. IPS**, **signature vs. anomaly** detection, and **NAC quarantine VLANs**.
:::
