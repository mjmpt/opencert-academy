---
exam: aws-security-specialty
lang: en
level: Specialty
summary: Plan and operate AWS security controls for detection, incident response,
  infrastructure, identity, data protection, and governance.
audience: Security engineers and cloud administrators preparing for AWS Certified
  Security Specialty (SCS-C03).
goal: Select, implement, and troubleshoot AWS security controls across the six exam
  domains, from monitoring and response through infrastructure, identity, data protection,
  and governance.
topics:
- Detection, logging, monitoring, and alerting across accounts and Regions
- Incident response planning, testing, investigation, containment, and recovery
- Infrastructure security for edge services, compute workloads, and networks
- Authentication, authorization, temporary credentials, and least privilege
- Encryption, data integrity, retention, backup, secrets, and key management
- Central account governance, secure deployment, and compliance evaluation
origin: ai-draft
status: draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Design and implement monitoring and alerting solutions
- url: https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_findings_eventbridge.html
  title: Processing GuardDuty findings with Amazon EventBridge
  checked: '2026-12-13'
  expect:
  - GuardDuty automatically publishes (sends) findings as events to Amazon EventBridge
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain2.html
  title: 'Content Domain 2: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design and test an incident response plan
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design, implement, and troubleshoot security controls for network edge services
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain4.html
  title: 'Content Domain 4: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design, implement, and troubleshoot authentication strategies
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain5.html
  title: 'Content Domain 5: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design and implement controls for data in transit
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: 'Content Domain 6: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Develop a strategy to centrally deploy and manage AWS accounts
---

The course follows the full AWS Certified Security Specialty SCS-C03 outline. It covers detection and logging, incident response, infrastructure security, identity and access management, data protection, and security foundations and governance. Lessons connect the official tasks to operational decisions such as validating telemetry, containing an affected workload, selecting access controls, protecting keys and secrets, and evaluating resource compliance.

Use the practice questions to apply those decisions to account, workload, and incident scenarios. Review the cited AWS documentation for service behavior and limits, and validate changes in a non-production environment before applying them to production.
