---
id: clf-l-2.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.4]
lang: en
title: "Security services: Shield, WAF, GuardDuty, Inspector, Security Hub and where to find help"
summary: "Which AWS service blocks attacks, which one detects threats, which one finds vulnerabilities or sensitive data, how network controls fit, and where security advice and products live."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield (AWS documentation)"
    checked: 2026-11-24
    expect: ["DDoS"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS documentation)"
    checked: 2026-11-24
    expect: ["web application firewall"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty? (AWS documentation)"
    checked: 2026-11-24
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (AWS documentation)"
    checked: 2026-11-24
    expect: ["vulnerability", "Amazon EC2 instances", "container images in Amazon ECR", "Lambda functions"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub? (AWS documentation)"
    checked: 2026-11-24
    expect: ["security posture"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["close security gaps"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-are-securityhub-services.html
    title: "What are Security Hub and Security Hub CSPM?"
    checked: 2026-12-24
    expect: ["Security Hub CSPM", "Security Hub", "GuardDuty", "Inspector"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-24
    expect: ["sensitive data", "Amazon S3"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Bad-Week Incident Response Plan
An online ticket seller gets hammered across three consecutive days: Tuesday brings a volumetric DDoS flood during a concert sale, Wednesday logs reveal leaked credentials called from a malicious IP address, and Thursday surfaces an unpatched library CVE on two EC2 web servers. Mapping each threat to the exact **AWS protection, detection, scanning, and aggregation service** gives the ops team one unified defense.
:::

## How AWS security services layer from edge protection to central visibility

```oca-walkthrough
{
  "id": "clf-l-2-4-security-pipeline",
  "mode": "flow",
  "platform": "AWS Layered Security Architecture",
  "title": "Mapping DDoS, web attacks, active threats, and CVEs to the right AWS security services",
  "caption": "Shield absorbs DDoS floods, WAF filters malicious HTTP traffic, GuardDuty detects active threats from logs, Inspector scans software vulnerabilities, and Security Hub aggregates every finding.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "sh", "role": "DDoS Defense", "label": "AWS Shield" },
    { "id": "waf", "role": "L7 HTTP Filter", "label": "AWS WAF" },
    { "id": "gd", "role": "Threat Detection", "label": "Amazon GuardDuty" },
    { "id": "insp", "role": "CVE Scanning", "label": "Amazon Inspector" },
    { "id": "hub", "role": "Single Pane", "label": "AWS Security Hub" }
  ],
  "edges": [
    { "from": "sh", "to": "waf", "label": "clean L3/L4 traffic" },
    { "from": "waf", "to": "gd", "label": "runtime logs" },
    { "from": "gd", "to": "hub", "label": "threat findings" },
    { "from": "insp", "to": "hub", "label": "CVE findings" }
  ],
  "steps": [
    {
      "label": "1. Absorb volumetric DDoS floods at the edge (AWS Shield)",
      "note": "Shield Standard is automatic and free for all AWS accounts (L3/L4 protection on CloudFront/Route 53). Paid Shield Advanced adds enhanced mitigation, Shield Response Team (SRT) access, and DDoS scaling cost protection.",
      "activeNodes": ["sh"],
      "states": { "sh": "DDoS mitigated" },
      "badge": "Shield stops floods; WAF inspects HTTP payloads"
    },
    {
      "label": "2. Filter malicious HTTP requests & bots (AWS WAF)",
      "note": "Attached to CloudFront, Application Load Balancers, or API Gateway, AWS WAF blocks SQL injection, XSS, bad bots, geo-blocked traffic, and high-rate scraping IPs.",
      "activeNodes": ["sh", "waf"],
      "activeEdge": "sh->waf",
      "states": { "waf": "SQLi / Rate rules" },
      "badge": "Use AWS Firewall Manager to enforce WAF/Shield rules across Organizations"
    },
    {
      "label": "3. Detect active compromises from logs (Amazon GuardDuty)",
      "note": "GuardDuty analyzes CloudTrail, VPC Flow Logs, and DNS logs using threat intelligence and ML with zero agents to flag compromised keys, crypto-mining, or malicious IPs.",
      "activeNodes": ["gd"],
      "states": { "gd": "Stolen key flagged" },
      "badge": "Regional service: enable GuardDuty in every active Region"
    },
    {
      "label": "4. Scan EC2, ECR images, and Lambda for CVEs (Amazon Inspector)",
      "note": "Inspector continuously scans EC2 instances, ECR container images, and Lambda functions for known software vulnerabilities and unintended network exposure, rescanning whenever new CVEs publish.",
      "activeNodes": ["insp"],
      "states": { "insp": "Outdated lib CVE" },
      "badge": "Need sensitive PII discovery in S3? Pair with Amazon Macie"
    },
    {
      "label": "5. Aggregate every finding and posture score (AWS Security Hub)",
      "note": "Security Hub collects findings from GuardDuty, Inspector, Macie, and partner tools into one cross-account dashboard checked against security standards (and Amazon Detective investigates root cause).",
      "activeNodes": ["gd", "insp", "hub"],
      "activeEdge": "insp->hub",
      "states": { "hub": "Unified posture view" },
      "badge": "Turns scattered alerts into one prioritized action queue"
    }
  ]
}
```

## Quick-reference matrix of AWS security and guidance services

| Security need | Exact AWS Service | Distinguishing exam keyword |
|---|---|---|
| **DDoS protection** | **AWS Shield** (**Standard** = free automatic; **Advanced** = paid + SRT + cost protection) | DDoS flood, L3/L4, Shield Response Team |
| **Web request filtering** | **AWS WAF** (on CloudFront, ALB, API Gateway) | SQL injection, XSS, rate-based IP blocking, bot control |
| **Multi-account firewall rules** | **AWS Firewall Manager** | Centrally manage WAF, Shield Advanced, Security Groups across AWS Organizations |
| **Active threat detection** | **Amazon GuardDuty** | Analyzes CloudTrail, VPC Flow Logs, DNS logs with ML/threat intel |
| **Software vulnerability scanning** | **Amazon Inspector** | Automated CVE & network exposure scans on **EC2, ECR, Lambda** |
| **Sensitive data discovery in S3** | **Amazon Macie** | Discovers PII/credit cards & exposed buckets in **Amazon S3** |
| **Root-cause investigation** | **Amazon Detective** | Visualizes activity graph to investigate *why* a security finding occurred |
| **Central findings & posture** | **AWS Security Hub** | Aggregates GuardDuty/Inspector/Macie findings & checks security standards |
| **Instance & subnet firewalls** | **Security Groups** (stateful, allow-only) & **Network ACLs** (stateless, allow + deny) | VPC network controls |
| **Configuration guidance & third-party tools** | **AWS Trusted Advisor** (security checks), **AWS Marketplace** (3rd-party firewalls), **AWS Knowledge Center / Security Center / Docs** | Closing open ports / missing root MFA; buying partner security appliances |

Enable GuardDuty quickly in your active Region:

```bash
aws guardduty create-detector --enable --region eu-west-1
```

:::predict Predict before checking: an engineer wants to (1) automatically find outdated software libraries with known CVEs on EC2 and ECR container images, and (2) automatically detect buckets containing exposed customer Social Security Numbers in Amazon S3. Which two distinct AWS services solve these two tasks?
**1. Amazon Inspector** scans EC2, ECR, and Lambda for software vulnerabilities (CVEs) and unintended network exposure. **2. Amazon Macie** discovers sensitive data (PII) and misconfigured public/unencrypted buckets inside **Amazon S3**.
:::

:::warning Common AWS security service mix-ups
- **Picking WAF for volumetric DDoS instead of Shield**: **Shield** mitigates DDoS floods; **WAF** filters HTTP/HTTPS request content (SQLi, XSS, rate limits).
- **Confusing GuardDuty with Inspector**: **GuardDuty** detects *active threats* in logs (malicious IPs, stolen keys); **Inspector** scans for *software vulnerabilities (CVEs)*.
- **Thinking Shield Standard requires a paid subscription**: Shield Standard is **free and automatic** for every AWS account; **Shield Advanced** is the paid tier.
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.4) checkpoints
- Match threats fast: DDoS -> **Shield** (Standard free vs Advanced paid/SRT); SQLi/XSS/rate limit -> **WAF**; active log threat detection -> **GuardDuty**; EC2/ECR/Lambda CVEs -> **Inspector**; S3 sensitive data -> **Macie**; root-cause graph -> **Detective**; central dashboard -> **Security Hub**.
- Remember **Trusted Advisor** recommends closing security gaps (open ports, missing root MFA), while **AWS Marketplace** supplies third-party security appliances.
:::


## Triage the incident by the question the evidence must answer

For Tuesday's high traffic, first separate availability protection from web request rules. AWS Shield Standard is automatic DDoS protection; AWS WAF is a configurable web ACL that can match HTTP and HTTPS request characteristics and apply allow, block, count, or rate-based rules. A WAF rule is not a replacement for network and transport DDoS mitigation. If the requirement asks about a paid Shield Advanced feature or a response team, verify the current contract and resource eligibility rather than assuming it is included in Standard. The operator's evidence is the protected resource, current service coverage, and the relevant dashboard or event record, not a test that intentionally floods production.

Wednesday's leaked credential alert is a detection and response ticket. Amazon GuardDuty analyzes security signals and produces findings about suspicious activity; it does not patch the credential-using application or automatically prove which employee owned the key. Preserve the finding ID, account, Region, affected principal or resource, first-seen time, and severity, then use an approved response process to identify the principal and contain access. Do not paste credentials into the ticket or reproduce the suspicious activity. If the question is instead whether a package has a known software vulnerability, Amazon Inspector is the more relevant scanner.

Thursday's outdated-library report also maps to Inspector. Inspector continuously discovers supported EC2 instances, ECR container images, and Lambda functions and reports vulnerability or unintended network exposure findings. The team must verify whether the affected asset is in scope, identify the installed package and remediation owner, and confirm the finding after an approved patch. Inspector is not a log-based threat detector, and a “no finding” response is not evidence that every package, unsupported asset, or application dependency has been assessed.

The privacy question about customer identifiers in S3 maps to Amazon Macie. Macie helps discover sensitive data in S3 and evaluates bucket security and access posture. A finding requires an authorized data owner to assess the object, expected use, and access path. A sensitive-data classification is not the same as a vulnerability scan or a block rule. Avoid copying real customer data into a training exercise; use a fictitious finding record with a bucket name, Region, discovery time, and owner.

AWS Security Hub and AWS Security Hub CSPM have related but distinct roles in current AWS documentation. Security Hub gives teams a unified experience for prioritizing and responding to findings, while Security Hub CSPM evaluates security posture against standards and best practices. GuardDuty and Inspector findings can flow into the broader Security Hub experience. The foundational exam may use the familiar term AWS Security Hub for central findings, but an operational ticket should name the exact console service or feature that produced the finding. Do not confuse a central findings view with the tool that detected the threat, scanned the software, or checked a configuration.

A short triage record should state: what happened, which service provides the first evidence, what it can establish, and what it cannot establish. For a DDoS symptom, note resource and availability before choosing Shield/WAF evidence. For an IAM anomaly, preserve GuardDuty finding context and CloudTrail activity. For a CVE, inspect the Inspector asset and package evidence. For sensitive S3 data, route the Macie finding to the data owner. Security Hub can help prioritize across those records; Trusted Advisor offers account recommendations and AWS Marketplace lists partner products. Neither substitutes for investigating the primary finding.

Keep this lesson defensive and service-selection focused. The correct response to an alert is to preserve authorized evidence, follow the incident plan, and ask the service owner to approve containment. A classroom example should not provide attack traffic, exploit code, credential harvesting steps, or instructions to probe a real endpoint. A named finding, a harmless log excerpt, and a before/after status are enough to teach how to select a service and evaluate ownership.
