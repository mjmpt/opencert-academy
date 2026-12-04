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

## Scenario

A mid-sized engineering firm that designs parts for wind turbines and defense suppliers is updating its risk register. The board asks a simple question: "Who would attack us, and what would they want?" In the same month, three events happen. A teenager defaces the firm's old marketing site with a public exploit kit. An engineer who was passed over for promotion copies design files to a personal cloud drive. And the firm's threat feed reports that a state-backed group is targeting suppliers in the energy sector with tailored phishing. The security manager must explain the difference between these actors and what each means for the defense budget.

## What you need to know

### Why actors matter

Knowing the likely attacker tells you what to defend and how hard. An unskilled attacker with a public tool is stopped by patching and basic hardening. A well-funded state group may spend months on one target and use custom tools. Planning for the wrong actor wastes money or leaves gaps.

### Types of threat actors

- **Nation-state**: groups working for or sponsored by a government. They have large budgets, skilled staff and patience. Goals include espionage, theft of intellectual property, and preparing to disrupt critical infrastructure in a conflict. Their long campaigns are often called **advanced persistent threats (APTs)**.
- **Unskilled attacker**: someone who uses tools and exploits written by others. Low sophistication, but the tools can still do real damage to unpatched systems.
- **Hacktivist**: attacks to promote a political, social or ideological cause. Typical actions are website defacement, data leaks and denial of service against organizations they oppose.
- **Insider threat**: a current or former employee, contractor or partner with legitimate access. Insiders can be malicious (theft, sabotage) or careless (sending data to the wrong person). Their access lets them skip many perimeter controls.
- **Organized crime**: criminal groups running attacks as a business. Ransomware, extortion and fraud are the main income. Many operate like companies, with affiliates, help desks and payment portals. CISA's StopRansomware resources track how these groups operate.
- **Shadow IT**: not an attacker, but a source of risk. Staff use unapproved apps or cloud services that security cannot see or protect.

### Attributes of actors

Three attributes help compare them:

- **Internal or external**: inside actors have access and knowledge. Outside actors must first get in.
- **Resources and funding**: money buys tools, infrastructure, time and people.
- **Level of sophistication and capability**: from copying a public script to writing new exploits for unknown flaws.

| Actor | Location | Resources | Sophistication | Typical goal |
|---|---|---|---|---|
| Nation-state | External | Very high | Very high | Espionage, disruption, IP theft |
| Organized crime | External | High | Medium to high | Financial gain through ransomware or fraud |
| Hacktivist | External | Low to medium | Low to medium | Publicity for a cause |
| Unskilled attacker | External | Low | Low | Notoriety, curiosity, chaos |
| Insider | Internal | Varies | Varies, but has access | Revenge, money, convenience |
| Shadow IT | Internal | Low | Low | Getting work done faster |

### Motivations

Common reasons behind attacks:

- **Data exfiltration**: stealing data to sell, use or leak.
- **Espionage**: gathering secrets for a government or a competitor.
- **Service disruption**: taking systems offline.
- **Blackmail and extortion**: ransomware and threats to publish stolen data.
- **Financial gain**: fraud, theft, ransomware payments.
- **Philosophical or political beliefs**: the hacktivist's cause.
- **Ethical**: researchers who look for flaws to report them, ideally under a disclosure program.
- **Revenge**: often an unhappy insider.
- **Disruption and chaos**: damage for its own sake.
- **War**: attacks that support military aims.

### Signs of an insider threat

Insiders are hard to spot because their access is legitimate. Watch for behavior that does not fit the role: downloading far more files than usual, logging in at odd hours, accessing projects the person does not work on, copying data to personal storage, or trying to turn off monitoring tools. HR events matter too. A resignation, a failed promotion or a disciplinary process raises the risk window. Good practice links HR and security, so access is reviewed when such events happen and removed on the last day, not a week later.

### How ransomware crews work as a business

Many organized crime groups use a ransomware-as-a-service model. Developers build the malware and the payment site. Affiliates break into victims and share the ransom. Initial access brokers sell footholds they have already gained. Double extortion is common: the group encrypts systems and also threatens to publish stolen data. This is why backups alone do not end the threat.

### Using MITRE ATT&CK for actors

MITRE ATT&CK is a public knowledge base of adversary tactics and techniques based on real observations. It also lists known **groups** and the techniques each has used. Defenders use it to ask: "If this group targets us, which techniques will it use, and can we detect them?"

## How it works in practice

The security manager maps each recent event and the board's question into a short threat profile.

```text
Actor            Event seen                    Likely goal        Key controls
---------------  ----------------------------  -----------------  ------------------------------
Unskilled        Defaced old marketing site    Notoriety          Retire or patch old sites,
                 with public exploit kit                          WAF, external scan monthly
Insider          Design files to personal      IP theft, revenge  DLP on cloud uploads, access
                 cloud drive                                      review, offboarding checklist
Nation-state     Sector feed: tailored         Espionage on       Phishing-resistant MFA, EDR,
                 phishing of energy suppliers  energy designs     segmentation of design vault
Organized crime  (not yet seen)                Ransom             Immutable backups, patching
                                                                  of edge devices, IR plan
```

### Prioritizing the budget

The firm's designs feed energy and defense customers, so nation-state espionage is the most dangerous scenario even though nothing has happened yet. The manager asks for phishing-resistant MFA and separation of the design vault. The insider event shows a gap that costs little to close: data loss prevention on uploads and a faster offboarding process. The defacement shows old sites nobody owns, so those get retired.

### Checking techniques against detection

For the state group the feed names, the team looks up the group in ATT&CK and lists its known techniques: spearphishing attachments, valid accounts, remote services. For each technique they ask whether a log source and an alert exist. Two have no detection, so they become tickets for the SOC.

## Common pitfalls

- **Assuming "we are too small to be a target".** Criminal groups scan the whole internet for weak systems. Suppliers are targeted to reach bigger customers.
- **Ignoring insiders because they are trusted.** Least privilege and monitoring apply to staff too.
- **Treating shadow IT as harmless.** Unapproved services hold data that security cannot protect or find.
- **Planning only for the most advanced actor.** Most incidents still start with basic gaps. Fix the basics first.
- **Mixing up hacktivist and nation-state.** Look at the motivation: a public cause versus a government's goals.

## Exam focus

- Identify an actor type from a description of resources, sophistication and goal.
- Distinguish internal from external actors and explain why insiders are hard to detect.
- Match a motivation to a scenario: espionage, financial gain, revenge, political beliefs, disruption.
- Recognize shadow IT as a risk from unapproved technology.

## Summary

- Nation-states have the most resources and patience. Organized crime is driven by money.
- Hacktivists act for a cause. Unskilled attackers rely on other people's tools.
- Insiders already have access, so least privilege and monitoring matter.
- Shadow IT creates blind spots.
- Motivations range from espionage and money to revenge and chaos.
- MITRE ATT&CK links groups to techniques so you can test your detection.
