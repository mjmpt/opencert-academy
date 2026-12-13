---
exam: aws-devops-pro
lang: en
level: Professional
summary: Prepare to design and operate secure, reliable, observable AWS delivery systems across the full DOP-C02 scope.
audience: Engineers and administrators preparing for AWS Certified DevOps Engineer Professional across delivery, infrastructure, resilience, operations, incident response, and security.
goal: Choose AWS services and operational controls for software delivery, infrastructure automation, resilient systems, monitoring, event response, and security governance.
topics:
- CI/CD pipelines, automated testing, artifact management, and deployment strategies
- Infrastructure as code, configuration management, account governance, and fleet automation
- High availability, scaling, backup, recovery, monitoring, logging, and troubleshooting
- Event-driven incident response, identity management, security controls, and audit evidence
origin: ai-draft
status: draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'Content Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - Implement CI/CD pipelines
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/pipeline-types.html
  title: Pipeline types
  checked: '2026-12-13'
  expect:
  - V2 type pipelines have the same structure as a V1 type
---

A failed release leaves one AWS Region running an older build. Start by tracing the commit through the pipeline, checking which artifact reached each account and which role authorized the deployment. Then use metrics, logs and deployment events to decide whether to roll back or continue.

The course follows that work across the DOP-C02 domains. You will compare deployment strategies, manage infrastructure as code, plan for failures and automate incident response. Review permissions and audit records at each step. Practice changes in a sandbox before applying them to a production environment.
