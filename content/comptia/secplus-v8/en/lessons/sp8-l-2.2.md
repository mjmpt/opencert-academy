---
id: sp8-l-2.2
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-2.2]
lang: en
title: "Threat actors and motivations"
summary: "Who attacks organizations, why, and how resources, sophistication and insider access change the defense."
origin: ai-draft
sources:
  - url: https://attack.mitre.org/
    title: "MITRE ATT&CK"
    checked: 2026-11-24
    expect: ["ATT&CK"]
  - url: https://www.cisa.gov/stopransomware
    title: "StopRansomware (CISA)"
    checked: 2026-11-24
    expect: ["ransomware"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Three incidents in one month at an engineering supplier
A mid-sized engineering firm that designs components for wind turbines and defense contractors is refreshing its annual risk register. The board asks: "Who would actually target us, and what do they want?" Within a single month, three distinct events occur. An unknown teenager defaces an unmaintained marketing subdomain using a public exploit kit. An engineer passed over for promotion copies CAD blueprints to a personal cloud drive. Meanwhile, the sector ISAC reports that a state-backed espionage group is sending tailored phishing lures to energy suppliers. The security manager must translate these three incidents into clear defense priorities for the board.
:::

## Profiling threat actors by capability and access

Defense planning starts with realistic adversary modeling. Basic patching and hardening neutralize opportunistic scripts, whereas a patient, well-funded espionage team tests segmentation, identity controls, and detection engineering over months. Security analysts classify actors across three core attributes:

- **Internal or external**: insiders start behind the perimeter with legitimate credentials and business knowledge; external actors must gain initial access first.
- **Resources and funding**: determines whether the actor buys zero-day exploits, rents bullet-proof infrastructure, and sustains long campaigns.
- **Sophistication and capability**: spans from copying public exploit scripts to writing custom malware and living off native administrative tools.

| Actor type | Location | Resources | Sophistication | Typical objectives |
|---|---|---|---|---|
| Nation-state (APT) | External | Very high | Very high | Espionage, IP theft, critical infrastructure disruption |
| Organized crime | External | High | Medium to high | Ransomware, fraud, data extortion |
| Hacktivist | External | Low to medium | Low to medium | Defacement, leaks, publicity for a cause |
| Unskilled attacker | External | Low | Low | Curiosity, notoriety, opportunistic chaos |
| Insider threat | Internal | Varies | Varies (has access) | Revenge, financial gain, convenience, or honest error |
| Shadow IT | Internal | Low | Low | Workarounds to move faster without IT approval |

**Nation-state** actors often run **advanced persistent threats (APTs)**: multi-stage intrusions optimized for stealth and long-term persistence. **Organized crime** syndicates increasingly operate like businesses using **ransomware-as-a-service (RaaS)**, splitting profits among malware developers, **initial access brokers** who sell stolen footholds, and affiliates who deploy encryption. Many crews practice **double extortion**: encrypting production systems while threatening to leak stolen files publicly if unpaid. That is why backups alone cannot completely neutralize ransomware risk.

**Shadow IT** is not a malicious adversary, yet it introduces serious risk. Employees signing up for unapproved SaaS note apps, file-sharing services, or AI tools place regulated data outside monitoring, DLP, and offboarding controls.

## Common motivations behind security events

Understanding motivation helps investigators anticipate what an attacker will do next once inside:

- **Financial gain and extortion**: wire fraud, credential resale, ransomware payments, and blackmail.
- **Espionage and IP theft**: stealing defense specifications, source code, or M&A plans quietly without causing disruption.
- **Service disruption and war**: taking utilities, logistics, or government portals offline during geopolitical conflict.
- **Philosophical, political, or social beliefs**: motivating hacktivists to deface websites or dump internal emails.
- **Revenge**: frequently linked to a disgruntled employee or contractor.
- **Disruption and chaos**: damage or notoriety with no direct financial payoff.
- **Ethical research**: independent researchers probing systems to report flaws responsibly through coordinated disclosure programs.

:::predict A legitimate employee downloads 40 GB of engineering blueprints at 02:00 local time two days after giving notice. Which actor attribute makes perimeter firewalls miss this?
**Internal access.** Because the employee authenticates with valid corporate credentials and authorized network reach, traditional perimeter controls treat the session as normal. Detecting malicious insiders requires **data loss prevention (DLP)**, **user and entity behavior analytics (UEBA)**, tight least-privilege permissions, and fast coordination between HR and IAM during offboarding.
:::

## Watching for insider threats and mapping ATT&CK

Insiders fall into two buckets: **malicious** (deliberate theft or sabotage) and **unintentional** (misdirected emails, falling for phishing, weak configurations). Operational signals that justify closer monitoring include bulk downloads outside normal job duties, off-hours access to unrelated repositories, uploads to personal cloud drives, or attempts to disable endpoint agents. HR milestones such as resignations, restructurings, and disciplinary reviews warrant timely access reviews and same-day revocation upon departure.

To make external actor intelligence actionable, defenders use **MITRE ATT&CK**, a public knowledge base cataloging real-world adversary tactics, techniques, and known threat groups. Rather than guessing where to invest, the SOC looks up a sector-relevant group's documented techniques (for example, spearphishing attachments, valid accounts, and remote services) and verifies whether logs and alert rules actually cover each technique. Mapping existing defenses against ATT&CK turns abstract fear of "nation-states" into concrete detection engineering tickets.

## How different actors shape defensive investment

Security budgets are finite, so defenders prioritize controls that disrupt the most probable and most damaging adversaries simultaneously:

- **Against unskilled attackers and opportunistic scanners**: automated external vulnerability scanning, timely edge patching, disabling default credentials, and enforcing MFA stop the vast majority of automated compromise attempts before a human ever touches your environment.
- **Against hacktivists**: web application firewalls (WAFs), upstream DDoS scrubbing capacity, hardened CMS platforms, and decommissioning forgotten public subdomains eliminate easy defacement and disruption targets.
- **Against organized crime and RaaS crews**: phishing-resistant MFA, network segmentation, EDR behavioral blocking, offline immutable backups with separated credentials, and rehearsed ransomware playbooks neutralize both encryption and extortion leverage.
- **Against nation-state APTs**: defense-in-depth architecture, privileged access isolation, continuous threat hunting for living-off-the-land binaries (LOLBins), tight vendor supply-chain governance, and long-term log retention give responders visibility into patient, multi-month campaigns.
- **Against insider threats and shadow IT**: least-privilege role design, separation of duties, cloud access security brokers (CASBs), DLP monitoring on egress channels, and rapid HR-synchronized offboarding limit damage from authorized accounts.

Notice how **ransomware-as-a-service (RaaS)** blurs older lines between sophistication tiers. An operator with moderate technical skill can now rent turnkey encryption payloads and negotiation portals from experienced developers, or purchase pre-compromised VPN credentials from an **initial access broker (IAB)** on criminal forums. Consequently, even mid-sized regional firms face tooling formerly associated only with advanced crews.

## Translating the three incidents into board priorities

The security manager presents the month's incidents side by side with the controls that reduce risk most efficiently:

```text
Actor            Observed signal                   Primary goal       Priority controls
---------------  --------------------------------  -----------------  -------------------------------
Unskilled        Defaced old marketing subdomain   Notoriety          Decommission legacy site, WAF,
                 with public exploit kit                              monthly external scanning
Insider          CAD files copied to personal      IP theft, revenge  Cloud upload DLP, access review,
                 cloud storage                                        same-day HR offboarding workflow
Nation-state     ISAC alert: targeted phishing     IP espionage       Phishing-resistant MFA, EDR,
                 against energy suppliers                             segmented CAD vault
Organized crime  Peer sector ransomware reports    Extortion          Immutable backups, edge patching,
                                                                      tested IR playbook
```

Even though the state-backed group has not breached the firm yet, its targeting of energy and defense suppliers poses the highest strategic risk. The board approves phishing-resistant MFA and tighter segmentation around the CAD vault. Meanwhile, cloud upload DLP and automated offboarding close the active insider gap quickly, and retiring forgotten marketing subdomains eliminates easy opportunistic targets.

:::warning Never assume your organization is too small to be targeted
Automated scanners owned by organized crime groups sweep the entire public internet continuously for exposed services and default passwords. Smaller suppliers are also targeted specifically as stepping stones into larger defense, healthcare, or energy customers.
:::

:::exam-lens What SY0-801 tests on sp8-2.2
Match short incident descriptions to the right **actor type** (nation-state, organized crime, hacktivist, unskilled attacker, insider, or shadow IT) using clues about **resources**, **sophistication**, **internal vs. external access**, and **motivation**. Distinguish hacktivists (ideological cause) from nation-states (government espionage or disruption) and remember that insiders can be careless as well as malicious.
:::
