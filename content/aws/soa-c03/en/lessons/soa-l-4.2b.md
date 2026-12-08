---
id: soa-l-4.2b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-4.2]
lang: en
title: "Encrypting data in transit with AWS Certificate Manager and storing secrets in Secrets Manager"
summary: "Issue and renew TLS certificates with ACM, attach them to load balancers and CloudFront, and store and rotate credentials in Secrets Manager instead of in code."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
    title: "What is AWS Certificate Manager?"
    checked: 2026-12-08
    expect: ["AWS Certificate Manager", "TLS"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/managed-renewal.html
    title: "Managed certificate renewal in AWS Certificate Manager"
    checked: 2026-12-08
    expect: ["Managed certificate renewal", "renew"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
    title: "Rotate AWS Secrets Manager secrets"
    checked: 2026-12-08
    expect: ["Managed rotation", "automatic rotation"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager?"
    checked: 2026-12-08
    expect: ["Secrets Manager", "Encryption keys"]
review:
  expert: { by: "", date: "" }
status: draft
---

## Scenario

A web team serves its shop over HTTPS from an Application Load Balancer. The certificate expires on a Friday evening, and the site shows a browser warning for ninety minutes before the on-call engineer finds the renewal email. The same week, a developer finds a database password written in a configuration file in the Git history. Your change window is the following Tuesday. You must put the certificate under managed renewal, move the database password into a managed secret, and make the application read the secret at run time.

This lesson covers two parts of Domain 4.2. AWS Certificate Manager (ACM) protects data in transit with TLS certificates. AWS Secrets Manager protects credentials, which are often the weakest link when an attacker reads code or logs. The exam expects you to choose the managed option that removes manual renewal and manual rotation, and to explain what the service still needs you to do.

## What you need to know

### ACM and TLS certificates

AWS Certificate Manager handles the creation, storage, and renewal of public and private SSL/TLS X.509 certificates and keys. You use the certificates to protect AWS websites and applications. You can attach an ACM certificate to supported integrated services, such as an Application Load Balancer or a CloudFront distribution. The integrated service uses the certificate, and you do not manage a certificate file on a web server.

ACM-issued certificates are renewed by the service when they are eligible. The managed renewal page says that ACM renews certificates automatically when you use DNS validation. With other validation methods, ACM sends email notices as expiration approaches. The DNS validation record must stay in place, because renewal depends on it. If the record is removed, the automatic renewal cannot run, and the certificate can expire.

The managed renewal page lists imported certificates as not eligible for managed renewal. You must import a new certificate and attach it, so import is a common source of expiry incidents.

### Renewal failure and the expiry alarm

The exam often gives a symptom such as a certificate that did not renew. Check the validation record first. A DNS validation record removed by a cleanup script is the most common cause. Read the expiration email notices, and check the certificate status in ACM each week. Early notice gives you time to fix the record before a browser shows a warning.

### Secrets Manager and rotation

AWS Secrets Manager stores secrets such as database credentials and API keys, and it encrypts them with KMS. The introduction lists the kinds of secrets that teams keep, and it recommends other services for some of them. Use Secrets Manager for credentials that an application reads at run time, so you do not place them in code or in environment files.

Secrets Manager supports automatic rotation. The rotation page describes two forms. Managed rotation is used for most managed secrets. The service configures and manages rotation for you, and it does not use a Lambda function. Other rotation uses a rotation function that you configure, which suits custom secrets. Choose managed rotation where the service supports it, because it has fewer moving parts.

### Comparison

| Need | Service | Where the secret or key lives | What you still do |
|---|---|---|---|
| TLS on a load balancer | ACM | Certificate managed by ACM and used by the integrated service | Keep the validation record in place |
| Certificate you bring from elsewhere | ACM import | Imported key stored in ACM | Import the renewed certificate yourself |
| Database password read by an app | Secrets Manager | Encrypted with KMS | Grant the role read access to the secret |
| Password that must change on a schedule | Secrets Manager rotation | Rotated value stored in the secret | Test that the app reads the new value |

## How it works in practice

Request a public certificate with DNS validation. The domain name below is an example.

```bash
aws acm request-certificate \
  --domain-name shop.example.com \
  --subject-alternative-names www.shop.example.com \
  --validation-method DNS

aws acm describe-certificate \
  --certificate-arn arn:aws:acm:us-east-1:111122223333:certificate/example-id
```

The `describe-certificate` output lists a DNS record to create in the hosted zone. Keep that record in place for the life of the certificate. It is what lets ACM renew the certificate without a manual step.

Next, move the database password into Secrets Manager. The command below creates a secret from a JSON document that holds the username and password. It uses a value that you pass from a secure source, not a value written in a script.

```bash
aws secretsmanager create-secret \
  --name prod/shop/database \
  --description "Shop database credentials" \
  --secret-string file://db-credentials.json
```

Turn on managed rotation with a rotation schedule. The rotation interval below is thirty days.

```bash
aws secretsmanager rotate-secret \
  --secret-id prod/shop/database \
  --rotation-rules AutomaticallyAfterDays=30
```

The application reads the secret at start-up with its own role. The role needs `secretsmanager:GetSecretValue` on that secret, and nothing else. A simple test run shows the value is read without printing it to the log.

```bash
aws secretsmanager get-secret-value \
  --secret-id prod/shop/database \
  --query SecretString --output text > /dev/null && echo "read ok"
```

Finally, check the certificate status and the rotation status on a weekly schedule, and record both in the operations log. Never paste the secret value or the private key into a ticket.

## Common pitfalls

- **Removing the DNS validation record after issue.** Renewal fails silently until the certificate expires. Keep the record and add an expiry alarm.
- **Treating an imported certificate as managed.** ACM does not renew imported certificates. Track their expiry dates yourself.
- **Hard-coding the database password in code or in a container image.** Read it from Secrets Manager at run time, with a role that has the minimum access.
- **Choosing a custom rotation function for a supported managed secret.** Managed rotation has fewer moving parts. Use the custom form only when managed rotation does not fit.
- **Rotating the secret without updating the application.** A rotated password breaks the app if the app caches the old value. Test the read after each rotation.
- **Printing the secret in a debug log.** A value in a log is a leak. Redirect the output in tests, as the example shows.

## Exam focus

- Choose ACM for TLS certificates on supported AWS services, and know that ACM-issued certificates renew automatically when validation still works.
- Recognize that imported certificates are not renewed by ACM.
- Choose Secrets Manager for credentials that an application reads at run time, and know that Secrets Manager encrypts secrets with KMS.
- Choose managed rotation for supported secrets, and know that a custom rotation function is a separate choice.
- Troubleshoot an expired certificate by checking the validation record first.

## Summary

- ACM issues and renews TLS certificates for supported integrated services, and keeps the private key in the service.
- DNS validation with its record in place lets ACM renew certificates without manual steps.
- Imported certificates are not renewed by ACM, so their expiry must be tracked.
- Secrets Manager stores credentials, encrypts them with KMS, and supports automatic rotation.
- Managed rotation fits most managed secrets. Applications must read the current value at run time.
