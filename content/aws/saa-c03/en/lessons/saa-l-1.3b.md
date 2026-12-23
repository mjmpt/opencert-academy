---
id: saa-l-1.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: en
title: "Encrypting data in transit: TLS, ACM, key rotation and secrets"
summary: "Secure data in motion with TLS and AWS Certificate Manager, enforce HTTPS, and manage certificate renewal and secret rotation."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
    title: "What is AWS Certificate Manager?"
    checked: 2026-12-23
    expect: ["certificate"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["rotat"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager?"
    checked: 2026-12-23
    expect: ["secrets manager", "rotation"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
    title: "Blocking public access to your Amazon S3 storage"
    checked: 2026-12-23
    expect: ["block public access"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/acm/describe-certificate.html
    title: "Describe an ACM certificate with AWS CLI"
    checked: 2026-12-23
    expect: ["describe-certificate", "renewaleligibility"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/managed-renewal.html
    title: "Managed certificate renewal in AWS Certificate Manager"
    checked: 2026-12-23
    expect: ["managed renewal", "imported"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/export-public-certificate.html
    title: "Export an AWS Certificate Manager public certificate"
    checked: 2026-12-23
    expect: ["public certificate", "export"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/cnames-and-https-requirements.html
    title: "TLS certificate requirements for CloudFront"
    checked: 2026-12-23
    expect: ["us-east-1", "certificate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A SaaS vendor serves customers over HTTPS through an Application Load Balancer and CloudFront. Last quarter an expired certificate took the login page offline for three hours because a developer had uploaded it manually. The application also talks to an RDS database over an unencrypted connection, and database passwords have not changed since the system launched. The team wants certificates that renew themselves, encryption on every hop and secrets that rotate.

## What you need to know

### Encryption in transit

Data in transit crosses networks between users and your edge, between your tiers and between your site and AWS. TLS (Transport Layer Security) provides confidentiality, integrity and server authentication. Plan encryption on four paths:

1. **Client to edge**: HTTPS on CloudFront, ALB, NLB (TLS listener) or API Gateway.
2. **Edge to origin**: CloudFront to ALB or S3 over HTTPS. Set the origin protocol policy to HTTPS only.
3. **Between tiers**: application to database with TLS, application to SQS or S3 over HTTPS endpoints.
4. **Hybrid links**: Site-to-Site VPN (IPsec) encrypts traffic. Direct Connect is private but not encrypted by default, so add a VPN over it, or use MACsec on supported dedicated connections.

### AWS Certificate Manager

ACM provisions, stores and renews X.509 certificates for use with AWS services. Certificate options include these choices.

| Kind | Source | Renewal | Where you can use it |
|---|---|---|---|
| Public certificate issued by ACM | Amazon-trusted CA | Automatic for eligible DNS-validated certificates | CloudFront, ALB, NLB, API Gateway, App Runner and other integrated services |
| Imported certificate | Your own CA or vendor | You renew and re-import | Same services, but renewal is manual |
| Private certificate (AWS Private CA) | Your private CA hierarchy | Managed renewal for ACM-issued private certs | Internal workloads, devices, service meshes |

Public certificates from ACM are free for integrated services. Select the paid exportable public certificate option at request time when the certificate must be installed on customer-managed infrastructure. ACM can renew an eligible DNS-validated exportable certificate. Your deployment pipeline still needs to install the renewed certificate on the server. An imported certificate requires a separate renewal and reimport process. **DNS validation** with a CNAME record in Route 53 is preferred, since it lets ACM renew without human action. For CloudFront, the certificate must be requested in US East (N. Virginia). For a regional ALB, it must be in the same Region as the load balancer.

### Enforcing encryption

- **S3**: a bucket policy with `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` and an explicit Deny blocks plain HTTP.
- **CloudFront**: viewer protocol policy "Redirect HTTP to HTTPS" or "HTTPS only".
- **ALB**: an HTTP listener on port 80 that redirects to 443, and a security policy that disables old TLS versions.
- **RDS**: set the parameter that requires SSL (`rds.force_ssl` for PostgreSQL, `require_secure_transport` for MySQL) and download the Region's CA bundle so clients can verify the server.
- **API Gateway** and Lambda function URLs only accept HTTPS.

### Rotation of keys and certificates

For KMS customer managed keys, automatic rotation creates new key material on a schedule (the default is every year, and you can choose a period from 90 days to 2,560 days). The key ID and ARN stay the same and old material remains available for decrypting older data. Automatic rotation applies to symmetric keys with KMS-generated material. For asymmetric keys, rotate manually by creating a new key and updating callers or aliases as appropriate. Eligible symmetric keys with imported material support on-demand rotation after you import new material. AWS managed keys rotate automatically every year, AWS owned keys on AWS's schedule.

### Secrets: Secrets Manager and Parameter Store

Passwords and API keys do not belong in code, AMIs or environment files. **AWS Secrets Manager** stores secrets encrypted with KMS, controls access with IAM and resource policies, replicates secrets across Regions and rotates them on a schedule using supported managed rotation or a Lambda function. It has built-in rotation templates for Amazon RDS, Aurora, Redshift and DocumentDB. **Systems Manager Parameter Store** stores configuration and secrets as String, StringList or SecureString (KMS), with a free standard tier, but it has no native rotation. Pick Secrets Manager when rotation and cross-Region replication matter, and Parameter Store for simple configuration at lower cost.

## How it works in practice

Fix for the SaaS vendor:

1. Request a public certificate in ACM for `app.example.com` using DNS validation. In Route 53 choose "Create records in Route 53" so the validation record exists permanently.
2. Attach the certificate to the ALB HTTPS listener (and a second certificate in `us-east-1` to CloudFront).
3. Set the CloudFront viewer policy to redirect to HTTPS and the origin policy to HTTPS only.
4. Turn on SSL enforcement in the RDS parameter group and update the application's connection string to verify the server certificate.
5. Move the database password into Secrets Manager. Enable rotation every 30 days using the RDS template, and have the application refresh the secret as credentials change.
6. Add a CloudWatch alarm using the ACM `DaysToExpiry` metric for imported certificates. Assign ownership for the follow-up before the change window closes.

Adapted from the AWS CLI `describe-certificate` example. Substitute a certificate ARN from your training account and use a read-only role with `acm:DescribeCertificate` on that ARN. The query projects only certificate metadata.

```bash
aws acm describe-certificate \
  --region us-east-1 \
  --certificate-arn arn:aws:acm:us-east-1:111122223333:certificate/11111111-2222-4333-8444-555555555555 \
  --query 'Certificate.{Domain:DomainName,Type:Type,Status:Status,Expires:NotAfter,Renewal:RenewalEligibility}' \
  --output json
```

Record the expiry date and compare the certificate ARN against the one actually attached to the CloudFront distribution. Check the origin listener separately in its Region. A public certificate from another issuer can still show `ISSUED` in ACM while remaining ineligible for ACM managed renewal. A certificate inventory and an alert on time to expiry are useful for both cases.

In a training rehearsal, the public viewer check passes but the service-to-database probe reports that it cannot verify the server name. Keep the existing listener and adjust the database client with the correct RDS endpoint and trust bundle. Then repeat the probe from the application subnet before enabling mandatory TLS for the whole application fleet.

## Common pitfalls

- **Uploading certificates by hand.** They expire. Use ACM public certificates with DNS validation.
- **Requesting the CloudFront certificate in the wrong Region.** It must be in US East (N. Virginia).
- **Overlooking the export option at issuance.** Select an exportable certificate in advance for a self-managed server, or use an ACM-integrated listener.
- **Assuming Direct Connect is encrypted.** It is private, not encrypted.
- **Hardcoding database passwords.** They cannot rotate without redeploys. Use Secrets Manager.
- **Forgetting to update clients after rotation.** Applications must fetch the secret again and not cache it forever.

## Exam focus

- Choose ACM for managed certificates and know the Region rule for CloudFront.
- Enforce HTTPS at the edge, in S3 policies and in database connections.
- Add encryption to hybrid links (VPN over Direct Connect).
- Pick Secrets Manager for automatic rotation and Parameter Store for plain configuration.
- Distinguish automatic and manual KMS rotation.

## Summary

- Encrypt every hop: client to edge, edge to origin, tier to tier and hybrid links.
- ACM issues and renews certificates for integrated services. DNS validation keeps renewals automatic.
- Enforce TLS with listener rules, viewer policies, `aws:SecureTransport` and database parameters.
- KMS customer managed keys can rotate automatically. Asymmetric keys require manual replacement. Eligible imported symmetric material supports on-demand rotation.
- Secrets Manager rotates secrets and replicates them. Parameter Store is lighter and has no native rotation.
- Direct Connect needs an extra layer if encryption is required.
