---
id: ccsp-l-3.3
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-3.3]
lang: en
title: "Analyzing risks to cloud infrastructure and platforms"
summary: "How to assess cloud infrastructure risk: risk identification and analysis, cloud-specific vulnerabilities, threats and attacks such as misconfiguration, account hijacking and insecure APIs, and risk treatment strategies."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "NIST SP 800-30 Rev. 1, Guide for Conducting Risk Assessments"
    checked: 2026-11-24
    expect: ["risk assessment"]
  - url: https://attack.mitre.org/matrices/enterprise/cloud/
    title: "MITRE ATT&CK Cloud Matrix"
    checked: 2026-11-24
    expect: ["cloud"]
  - url: https://www.first.org/cvss/
    title: "FIRST CVSS"
    checked: 2026-11-24
    expect: ["common vulnerability scoring system"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An online retailer's risk committee asks for a risk assessment of its cloud platform before peak season. The previous assessment was a spreadsheet of generic risks copied from a template. The new CISO wants an assessment that identifies the cloud-specific threats that matter for this company, estimates their likelihood and impact, and recommends treatments with owners and costs. The cloud security lead must run it.

## What you need to know

### Risk assessment steps

NIST SP 800-30 describes risk assessment: prepare (scope, assumptions, sources), conduct (identify threat sources and events, identify vulnerabilities and predisposing conditions, determine likelihood, determine impact, determine risk), communicate results, and maintain the assessment over time.

- **Risk identification**: list assets (data, services, identities), threats (who or what could cause harm), and vulnerabilities (weaknesses they could exploit).
- **Risk analysis**: estimate likelihood and impact, **qualitatively** (high, medium, low) or **quantitatively** (single loss expectancy, annualized rate of occurrence, annualized loss expectancy: ALE = SLE x ARO).

### Cloud vulnerabilities, threats and attacks

| Category | Examples | Typical attack |
|---|---|---|
| Misconfiguration | Public storage, open security groups, disabled logging | Data exposure, unauthorized access |
| Identity weaknesses | No MFA, overprivileged roles, long-lived keys | Account hijacking, privilege escalation |
| Insecure interfaces and APIs | Weak authentication, missing rate limits | Data scraping, abuse |
| Insufficient visibility | Missing logs or alerts | Undetected intrusion |
| Shared technology issues | Hypervisor or CPU vulnerabilities | Cross-tenant attacks (rare) |
| Supply chain | Compromised images, libraries, SaaS integrations | Malware in deployments |
| Insider threats | Customer or provider staff misuse | Data theft |
| Denial of service | Volumetric or application floods; also cost exhaustion | Outage, financial loss |
| Resource abuse | Crypto-mining in compromised accounts | Unexpected costs |

The MITRE ATT&CK cloud matrix documents real attacker techniques against cloud platforms (for example valid accounts, modifying cloud compute infrastructure, data from cloud storage), useful for scenario-based analysis. **CVSS** scores help rate technical vulnerability severity, but risk also depends on exposure and business impact.

### Risk treatment strategies

- **Avoid**: stop the risky activity (do not store card numbers).
- **Mitigate (reduce)**: add controls to lower likelihood or impact.
- **Transfer or share**: move financial impact to another party (insurance, contracts with providers).
- **Accept**: knowingly accept the risk within appetite, documented by an owner with authority.

The choice depends on risk appetite, cost of controls and residual risk. Every treatment has an owner and a due date, and accepted risks are reviewed.

### Threat modeling the cloud estate

A structured way to identify risks is to model attacks against the estate. Start from what attackers want (customer data, payment flows, compute for mining, disruption) and list how they could get there: phishing an administrator, finding a leaked API key, exploiting a public application, abusing a SaaS integration, or compromising a CI pipeline. For each path, note which controls would stop or detect it and how confident you are that they work. MITRE ATT&CK techniques give a checklist of real methods. This approach produces risks specific to the company and highlights single points of failure, such as one administrator group that can disable all logging.

### Communicating risk

Risk committees decide on money and priorities. Present each top risk with a short scenario, its rating, the proposed treatment, the cost, the residual risk and the owner. Use the same scale over time, so members can see whether risk is falling.

## How it works in practice

The lead's assessment for the retailer (extract):

| Risk | Likelihood | Impact | Rating | Treatment | Owner |
|---|---|---|---|---|---|
| Stolen admin credential used against management plane | Medium | Very high | High | Mitigate: phishing-resistant MFA, JIT admin, alerting | CISO |
| Public exposure of customer exports in object storage | Medium | High | High | Mitigate: block public access by policy, posture monitoring | Cloud platform lead |
| DDoS during peak season | Medium | High | High | Mitigate and transfer: provider DDoS protection, CDN, cyber insurance | Head of e-commerce |
| Compromised third-party JavaScript on checkout | Low | Very high | Medium | Mitigate: subresource integrity, content security policy, vendor review | Web lead |
| Provider regional outage | Low | High | Medium | Mitigate: multi-region for checkout; accept for analytics | CTO |
| Crypto-mining via leaked API key | Medium | Medium | Medium | Mitigate: no long-lived keys, budget anomaly alerts | Platform lead |

Quantitative example for the storage exposure risk:

```
SLE (cost per exposure: notification, fines, response) = 400,000 EUR
ARO (estimated exposures per year without new controls) = 0.3
ALE = 400,000 x 0.3 = 120,000 EUR per year
Cost of controls (policy, monitoring tool, staff time) = 35,000 EUR per year
ALE after controls (ARO 0.03) = 12,000 EUR -> net benefit about 73,000 EUR per year
```

The committee approves the mitigations, buys additional cyber insurance for DDoS-related losses, and accepts single-region analytics with a review date.

### Keeping the assessment alive

Cloud environments change weekly. Update the risk register when major architecture changes, new services, new threats (such as a newly exploited vulnerability class) or incidents occur, and review it at least quarterly. Link risks to the controls and monitoring that track them, so the committee sees whether risk is going up or down.

## Common pitfalls

- **Generic risk lists.** They miss what matters for the company. Base risks on actual assets and threats.
- **Ignoring the management plane and identity.** They are the most common attack paths. Assess them first.
- **CVSS as the only measure.** Severity is not risk. Include exposure and business impact.
- **Accepting risk without an authorized owner.** Nobody is accountable. Record who accepted and why.
- **No review.** The register becomes outdated. Review regularly and after changes.
- **Treating insurance as a replacement for controls.** Insurance covers money, not reputation or data. Combine with mitigation.

## Exam focus

- Conduct risk identification and analysis, qualitatively and quantitatively (SLE, ARO, ALE).
- Recognize cloud-specific vulnerabilities, threats and attacks.
- Choose risk treatment: avoid, mitigate, transfer or share, accept.
- Maintain the risk register with owners and reviews.

## Summary

- Risk assessment identifies assets, threats and vulnerabilities, then estimates likelihood and impact.
- Cloud risks center on misconfiguration, identity, APIs, visibility and supply chain.
- ALE = SLE x ARO supports cost-benefit decisions.
- Treat risks by avoiding, mitigating, transferring or accepting them.
- Keep the assessment current as the cloud estate changes.
