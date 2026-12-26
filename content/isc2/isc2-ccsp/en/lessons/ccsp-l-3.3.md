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

:::brief Scenario
An online retailer's risk committee asks for a risk assessment of its cloud platform before peak season. The previous assessment was a spreadsheet of generic risks copied from a template. The new CISO wants an assessment that identifies the cloud-specific threats that matter for this company, estimates their likelihood and impact, and recommends treatments with owners and costs. The cloud security lead must run it.
:::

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

### Worked example: risk decision

A cloud risk entry should describe a plausible event in the context of a particular asset and business process. For example, an overly broad role may allow a routine operator account to change a production storage policy. The assessment records the exposed data, existing safeguards, likelihood reasoning, and operational or regulatory impact. It should distinguish confirmed facts from assumptions. A severity score from a technical source can inform the analysis, but it does not determine the organization’s business risk by itself. The owner compares treatment options, estimates residual risk, and obtains acceptance from a person with suitable authority when accepting is appropriate. Treatment work needs a deadline and a measure that can show whether exposure fell. The register is revisited after architecture changes, incidents, or material provider changes. This makes the assessment a decision record that supports funding and accountability instead of a static catalog of generic threats.

:::predict A storage operator can change a production access policy even though the role only needs inventory access. Which risk belongs in the register?
Record the possibility of an unauthorized policy change exposing customer data. Identify the affected business process, current approval controls, plausible impact and accountable owner. Test a narrower role against the inventory workflow, then reassess the exposure and document who can approve any remaining risk.
:::

```oca-lab
{
  "id": "ccsp-3-3-review",
  "type": "branch",
  "title": "Treat excessive storage permissions",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "An inventory role can edit a production storage policy. Which treatment directly reduces this exposure?",
      "choices": [
        {
          "label": "Test a read-only role against the required inventory tasks.",
          "verdict": "best",
          "outcome": "The unnecessary change permission can be removed.",
          "explain": "A successful inventory test supports narrowing access while preserving the job.",
          "next": "second"
        },
        {
          "label": "Raise the risk score and leave the permission in place.",
          "verdict": "avoid",
          "outcome": "The ability to change policy remains.",
          "explain": "A score records an assessment without changing the access grant."
        }
      ]
    },
    "second": {
      "prompt": "After the role change, a support exception still permits edits for a limited period. Who should decide whether the remaining exposure is acceptable?",
      "choices": [
        {
          "label": "Let the engineer who filed the request approve permanent access.",
          "verdict": "avoid",
          "outcome": "The temporary scope and accountability are lost.",
          "explain": "Requesting an exception does not confer authority to accept the risk."
        },
        {
          "label": "Submit the scope, expiry and control evidence to the authorized risk owner.",
          "verdict": "best",
          "outcome": "A bounded decision can be recorded.",
          "explain": "The accountable owner needs the residual impact and duration to judge the exception."
        }
      ]
    }
  },
  "prompt": "A storage operator can change a production access policy even though the role only needs inventory access. Which risk belongs in the register?"
}
```

:::warning Common pitfalls
- **Generic risk lists.** They miss what matters for the company. Base risks on actual assets and threats.
- **Ignoring the management plane and identity.** They are the most common attack paths. Assess them first.
- **CVSS as the only measure.** Severity is not risk. Include exposure and business impact.
- **Accepting risk without an authorized owner.** Nobody is accountable. Record who accepted and why.
- **No review.** The register becomes outdated. Review regularly and after changes.
- **Treating insurance as a replacement for controls.** Insurance covers money, not reputation or data. Combine with mitigation.
:::

:::exam-lens Exam focus
- Conduct risk identification and analysis, qualitatively and quantitatively (SLE, ARO, ALE).
- Recognize cloud-specific vulnerabilities, threats and attacks.
- Choose risk treatment: avoid, mitigate, transfer or share, accept.
- Maintain the risk register with owners and reviews.
:::

## Summary

- Risk assessment identifies assets, threats and vulnerabilities, then estimates likelihood and impact.
- Cloud risks center on misconfiguration, identity, APIs, visibility and supply chain.
- ALE = SLE x ARO supports cost-benefit decisions.
- Treat risks by avoiding, mitigating, transferring or accepting them.
- Keep the assessment current as the cloud estate changes.
