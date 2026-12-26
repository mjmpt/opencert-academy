---
id: ccsp-l-5.5
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-5.5]
lang: en
title: "Managing communication with relevant parties"
summary: "How to manage security communication in cloud operations: communication with vendors and providers, customers, partners, regulators and other stakeholders, before, during and after incidents, with clear channels, timelines and content."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "NIST SP 800-61 Rev. 3, Incident Response Recommendations"
    checked: 2026-11-24
    expect: ["incident response"]
  - url: https://commission.europa.eu/law/law-topic/data-protection_en
    title: "Data protection (European Commission)"
    checked: 2026-11-24
    expect: ["data protection"]
  - url: https://www.iso.org/standard/27001
    title: "ISO/IEC 27001"
    checked: 2026-11-24
    expect: ["27001"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A SaaS provider for dental clinics suffers a ransomware attack on a supporting service. Within an hour, clinics are calling, the cloud provider's support asks for details, a journalist emails the CEO, the data protection authority's 72-hour clock may already be running, and the cyber insurer requires notification before engaging forensic firms. The communications in the first day go badly: different staff tell clinics different things, and a tweet from an engineer is quoted in the press. The security manager is asked to build a communication plan for the future.
:::

## What you need to know

### Who the relevant parties are

| Party | What they need | Typical channel |
|---|---|---|
| Customers | Impact on their service and data, actions they should take, updates | Status page, email, account managers |
| Cloud providers and vendors | Technical details to help, coordination on shared responsibilities | Support cases, technical account managers, security contacts |
| Partners | Impact on integrations and shared data | Partner managers, agreed security contacts |
| Regulators | Mandatory notifications with required content and deadlines | Official forms and portals |
| Law enforcement | Information for criminal investigation | Through legal |
| Insurers | Notification per policy terms, approval of response vendors | Broker or insurer hotline |
| Employees | What happened, what to say and not say | Internal channels |
| Media and public | Accurate statements | Communications team only |

### Communication before incidents

- **Contact lists** for all parties, kept outside the systems that may fail.
- **Contracts and SLAs** with notification obligations in both directions (provider to customer, customer to its own clients).
- **Templates** for common situations, reviewed by legal.
- **Roles**: who may speak externally (spokesperson), who approves messages, who handles regulators.
- **Exercises** that include communications.

### Communication during incidents

- Communicate **early, accurately and consistently**: what is known, what is not yet known, what is being done, what customers should do, when the next update will be.
- Use a **single source of truth** (status page or incident page) and keep it current.
- Avoid speculation and blame; do not disclose details that help attackers or harm investigations.
- Coordinate with providers on shared incidents, and respect confidentiality of other tenants.
- Meet **regulatory deadlines**: for example, the GDPR requires notifying the supervisory authority within 72 hours of becoming aware of a personal data breach, unless it is unlikely to result in risk, and informing individuals without undue delay when the risk is high. Sector and national rules add others.

### After incidents

Publish a post-incident summary appropriate for the audience, follow up on commitments, update contracts and templates, and include lessons learned in the plan.

### Communication in normal operations

Communication is also routine: change and maintenance notifications to customers, vulnerability disclosures and security advisories, transparency reports, and coordination with vendors on upcoming changes and end-of-life dates.

### Communication with providers during normal operations

Most communication with providers happens outside incidents: support cases, service health notices, change and deprecation announcements, account reviews and contract renewals. Assign owners for each provider relationship who read notices, attend reviews and escalate issues. Subscribe security and operations teams to provider security bulletins. During shared incidents (for example a provider outage that affects many customers), follow the provider's official status channels and avoid relying on rumors, while keeping your own customers informed about the impact on your services.

## How it works in practice

The manager's communication plan:

1. **Roles**: incident commander (operations), communications lead (marketing director), legal lead, customer lead (head of support), regulator liaison (DPO). Only the communications lead and CEO speak to media.
2. **Status page** hosted on a separate provider, updated every 30 minutes during major incidents.
3. **Templates** for initial notice, update and resolution, with placeholders for impact, actions and next update time.
4. **Regulatory matrix**: GDPR authority within 72 hours, health authority rules for clinics' patient data, notification to clinics (as controllers) without undue delay so they can meet their own obligations.
5. **Provider coordination**: the cloud provider's security contact and support plan details on the contact list; the contract states mutual notification timelines.
6. **Social media policy**: staff do not post about incidents; all external statements go through the communications lead.
7. **Exercises**: twice a year, including mock press questions and a regulator notification drill.

Initial customer notice template:

```
Subject: Service disruption affecting appointment scheduling - update 1 (10:30 UTC)
What happened: At 08:40 UTC we detected a security incident affecting a supporting service.
Impact: Appointment scheduling is unavailable. We have no evidence so far that patient records were accessed; we are investigating.
What we are doing: The affected service is isolated; external experts are assisting.
What you should do: Use the offline schedule export sent yesterday; do not reply to emails asking for credentials.
Next update: 12:00 UTC on status.example-dental.com
```

### Data controller and processor roles in communication

When a provider (processor) suffers a breach affecting customers' personal data, it must inform its customers (controllers) without undue delay so they can meet their own notification duties. Contracts should define timelines and the information the processor will provide.

:::predict Evidence check: A cloud service incident affects a shared platform, but only one tenant has confirmed possible exposure. The provider has a technical status update and the customer has a separate privacy contact. Who should communicate what next?

The incident coordinator should align the provider, customer security lead, privacy contact, and legal team on verified facts and the next update time. The provider can report platform scope and containment status. The customer decides its own obligations and approved messages using confirmed tenant impact. Keep technical findings, uncertainty, and pending decisions distinct. Do not promise that no data was affected while the evidence review is still open. Record the owner and audience for each message. Keep a time-stamped decision log so later updates can distinguish newly confirmed facts from earlier estimates. If the provider cannot yet establish tenant scope, state what evidence is being checked and when the customer will hear the result. This gives each party a clear next action without implying that an unresolved question has been answered.
:::

```oca-lab
{
  "id": "ccsp-5-5-incident-communications",
  "type": "branch",
  "title": "Coordinate incident updates",
  "start": "facts",
  "nodes": {
    "facts": {
      "prompt": "A provider confirms a platform fault, while tenant impact is still being assessed. What belongs in the first customer update?",
      "choices": [
        {
          "label": "State that no customer data was affected.",
          "verdict": "avoid",
          "outcome": "The message makes an unsupported assurance.",
          "explain": "Tenant impact is still under assessment."
        },
        {
          "label": "Confirmed platform facts, known uncertainty, owner, and next update time.",
          "verdict": "best",
          "outcome": "The customer receives a bounded and useful update.",
          "explain": "Clear uncertainty avoids presenting an unverified impact as fact.",
          "next": "audience"
        }
      ]
    },
    "audience": {
      "prompt": "The privacy contact asks whether the same technical notice can be sent to every audience. What is the right next step?",
      "choices": [
        {
          "label": "Reuse it unchanged for customers, regulators, and internal teams.",
          "verdict": "avoid",
          "outcome": "Different decisions and duties may be missed.",
          "explain": "Each audience needs approved, relevant information."
        },
        {
          "label": "Coordinate audience-specific messages with legal and privacy owners.",
          "verdict": "best",
          "outcome": "Messages follow the right approval path.",
          "explain": "Owners can validate scope, obligations, and timing."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Inconsistent messages from different staff.** Trust collapses. Use one source of truth and approved spokespeople.
- **Waiting for full facts before saying anything.** Customers hear from others first. Communicate early with what is known.
- **Missing regulatory deadlines.** Fines and reputational harm follow. Keep a regulatory matrix.
- **Contact lists stored only in affected systems.** Nobody can find them. Keep offline copies.
- **Over-sharing technical details publicly.** Attackers benefit. Share what customers need.
- **No post-incident follow-up.** Commitments are forgotten. Track and close them.

- **No owner for provider notices.** Important changes and security bulletins go unread. Assign a relationship owner per provider.
- **Promising timelines you cannot meet.** Missed commitments damage trust. Give realistic update times.
:::

:::exam-lens Exam focus
- Identify relevant parties and their information needs: customers, providers, vendors, partners, regulators.
- Plan communication before, during and after incidents with roles, channels and templates.
- Meet notification obligations, including controller and processor duties.
- Coordinate with providers and vendors on shared responsibilities.
:::

## Summary

- Many parties need different information through different channels.
- Prepare contacts, roles, templates and contract terms in advance.
- During incidents, communicate early, accurately, consistently and on schedule.
- Regulatory notifications have strict content and deadlines.
- Close the loop with post-incident communication and lessons learned.
- Assign provider relationship owners and follow official status channels during shared incidents.
- Keep contact lists offline.
