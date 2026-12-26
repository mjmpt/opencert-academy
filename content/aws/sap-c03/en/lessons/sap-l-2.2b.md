---
id: sap-l-2.2b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-2.2]
lang: en
title: "Certificates, secrets and encryption in transit: ACM, Secrets Manager and TLS"
summary: "ACM removes manual certificate renewal on AWS resources. Secrets Manager rotates credentials and applications fetch them at runtime. Rotation only works when clients refresh credentials reliably. Encryption in transit must cover internal segments, not only the edge. Parameter Store suits configuration, Secrets Manager suits rotating credentials."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
    title: "What is AWS Certificate Manager (AWS)"
    checked: 2026-12-10
    expect: ["certificate manager"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager (AWS)"
    checked: 2026-12-10
    expect: ["secrets manager"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS)"
    checked: 2026-12-10
    expect: ["aws key management service", "aws kms"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront (AWS)"
    checked: 2026-12-10
    expect: ["cloudfront"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS)"
    checked: 2026-12-10
    expect: ["aws waf", "firewall manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A customer portal terminates TLS with a certificate file copied onto each web server. An expired certificate caused an outage last quarter, database passwords sit in a properties file in the deployment package, and an internal API still accepts HTTP calls between services. You need certificate lifecycle, secret rotation and transit encryption designs that remove manual file handling.
:::

## What you need to know

### Certificate management with ACM

AWS Certificate Manager provisions, manages and renews public TLS certificates for AWS resources such as load balancers and CloudFront distributions. Domain validation proves control of the domain, after which ACM renews automatically while validation remains in place. Private certificates can be issued from an ACM private certificate authority for internal PKI needs. Imported certificates remain an option for cases ACM cannot satisfy. The operational win is removal of per server certificate files: attach the managed certificate to the load balancer listener once, and renewal happens without redeploying the fleet. Expiry alarms on unmanaged certificates still belong in monitoring for any imported or on premises endpoints.

TLS design extends beyond certificate possession. Listeners choose minimum protocol versions and cipher policies, redirect HTTP to HTTPS where appropriate, and terminate at the load balancer or pass through depending on inspection needs. WAF and CloudFront integrations assume TLS terminates at managed edge points with ACM certificates in the same Region for load balancers or in us-east-1 for CloudFront. Hybrid designs may need ACM Private CA issuance to on premises servers so internal names also get managed lifecycles. The exam answer pairs ACM managed renewal with listener security policy, rather than prescribing manual certificate handling on instances.

Certificate and secret operations fail most often at their edges rather than in the core service. A managed ACM certificate renews automatically only while domain validation remains satisfied, so a DNS change that removes the validation record during a migration can break renewal months later without any immediate alarm unless expiry monitoring covers imported and managed certificates alike. Internal certificates behave differently again, because private CA issuance and installation on servers remain operational steps that need ownership and inventory. Secret rotation edge cases mirror this pattern: a rotation Lambda that updates the database password but cannot update a second consumer such as a reporting tool leaves that tool failing authentication on schedule, which looks like an application bug until rotation logs are read. Both patterns argue for treating lifecycle automation as a monitored production system with dashboards for renewal approaching, rotation failures and retrieval anomalies, tested in staging with the same clients that production uses. The exam rewards answers that name the monitoring and test path around the automation, not merely the purchase of the managed service.

### Secrets management and rotation

Secrets Manager stores credentials such as database passwords, API keys and OAuth tokens as encrypted secret objects under KMS, with rotation policies that update the secret on a schedule and can run a Lambda rotation function to change the underlying credential and test the new one. Applications retrieve secrets at runtime with a scoped IAM role, so passwords leave deployment packages, container images and wikis. Parameter Store in Systems Manager is the sibling service for configuration values and secure strings, which suits settings that are not rotated credentials. The design choice is credential lifecycle: rotating secrets with service integration favour Secrets Manager, plain configuration with hierarchy and versioning can favour Parameter Store.

Rotation design must include clients. A rotated database password helps only if every consumer retrieves the new value or the rotation Lambda updates clients in a coordinated way. Connections pooled with the old password fail after rotation unless the application refreshes credentials on schedule or on authentication failure. Secrets need access policies per application role, audit of retrieval in CloudTrail, and version staging labels while rotation completes. Storing a production password in a CloudFormation template, a container environment file or a Git repository defeats the service entirely, however strong the encryption at the store is.

### Encryption in transit as an end to end property

Encryption in transit protects data between endpoints. TLS with validated certificates covers client to load balancer and service to service HTTPS. Internal calls between tiers should use HTTPS with verified certificates where the threat model includes network observation inside the VPC, such as shared VPCs and inspection bypass concerns. VPC endpoints keep AWS service traffic on the AWS network, and PrivateLink adds endpoint policy control. Direct Connect and VPN paths protect hybrid links by privacy or IPsec respectively. The design states where plaintext exists, even briefly, such as after TLS termination at a load balancer before a backend call, because a compliance reviewer will ask exactly that.

A practical pattern terminates TLS at the Application Load Balancer, then uses HTTPS from load balancer to targets with certificates issued for internal names, or restricts target groups so the plaintext segment is inside the private tier security perimeter with documented acceptance. For data movement, DataSync and Storage Gateway encrypt transfers, S3 presigned URLs protect object access, and KMS envelope encryption covers storage. Monitoring watches certificate expiry for imported certs, TLS handshake errors, and secrets retrieval anomalies. The professional point is layering: ACM removes certificate operations pain, Secrets Manager removes credential files, and TLS policy makes transit encryption verifiable rather than assumed.

## How it works in practice

Move portal certificates into ACM on the load balancer and database passwords into Secrets Manager with rotation. The command block creates a rotation enabled secret for the finance database user.

```bash
aws secretsmanager create-secret --name finance/prod/db --description "Finance production database credential" --generate-string IncludeSpace=false,SecretStringTemplate='{"username":"finance_app"}' --region us-east-1
```

Step 1: request managed certificates in ACM for the portal domains, complete domain validation through DNS, and attach the certificate to the load balancer HTTPS listener with a modern TLS policy and HTTP to HTTPS redirect.

Step 2: move the database password into Secrets Manager under the finance KMS key. Grant the application role secretsmanager:GetSecretValue on that secret only, remove the properties file password from the deployment package, and rotate the exposed credential.

Step 3: configure rotation with its Lambda function for RDS integration, test application credential refresh behaviour, and alarm on rotation failures and unusual retrieval volume.

Step 4: close the plaintext internal path. Internal service calls move to HTTPS with verified internal certificates, and the remaining termination segment is documented with its network controls, so the transit encryption story is complete.

### Comparison

| Need | Managed pattern | Avoid |
| --- | --- | --- |
| Public TLS certificate lifecycle | ACM certificate on the load balancer listener | Certificate files copied per server |
| Database credential storage | Secrets Manager with scheduled rotation | Passwords in deployment packages or code |
| Configuration values | Systems Manager Parameter Store secure strings | Secrets reused as plain configuration dumps |
| Internal service encryption | HTTPS with validated certificates and tight policies | Assumed safety of plaintext inside the VPC |
| Hybrid link protection | VPN IPsec or private Direct Connect path | Sensitive traffic over plaintext internet paths |

:::predict The central egress inspection account reports healthy appliances, but a workload subnet’s route table sends new traffic directly to a NAT gateway. Where should the operator begin?
Begin with the workload route table and trace the actual path for the destination. Appliance health does not prove that the subnet uses the inspection path. Compare the route table, gateway or transit attachment, and return route, then make a controlled routing correction with an approved rollback. Confirm symmetric return traffic and inspect flow records after the change. Keep the NAT gateway only where its documented function is required, and ensure it cannot bypass the intended inspection boundary. The evidence should identify the source subnet, destination class, next hop and observed path, so the team can show that the architecture enforces the approved egress design.
:::

:::warning Common pitfalls
- Renewing certificates by hand on each server until one expiry causes an outage.
- Keeping database passwords in deployment packages after introducing a secrets store.
- Rotating a secret without designing how pooled client connections learn the new value.
- Terminating TLS at the edge and calling the whole path encrypted while internal calls remain plaintext.
- Granting broad secretsmanager:GetSecretValue on all secrets to every application role.
:::

:::exam-lens Exam focus
- Use ACM managed certificates on load balancers and distributions, with modern TLS policies.
- Store credentials in Secrets Manager with KMS protection and tested rotation.
- Scope secret retrieval by IAM role to one secret per application.
- Design encryption in transit for every segment, including internal calls.
- Monitor imported certificate expiry and rotation failures.
:::

## Summary

- ACM removes manual certificate renewal on AWS resources.
- Secrets Manager rotates credentials and applications fetch them at runtime.
- Rotation only works when clients refresh credentials reliably.
- Encryption in transit must cover internal segments, not only the edge.
- Parameter Store suits configuration, Secrets Manager suits rotating credentials.
