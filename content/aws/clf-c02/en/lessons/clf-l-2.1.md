---
id: clf-l-2.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.1]
lang: en
title: "The AWS shared responsibility model: security of the cloud, security in the cloud"
summary: "What AWS secures, what the customer secures, how the line moves between Amazon EC2, Amazon RDS, AWS Lambda and Amazon S3, and which controls are shared."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-risk-and-compliance/shared-responsibility-model.html
    title: "Shared responsibility model (AWS Risk and Compliance whitepaper)"
    checked: 2026-11-24
    expect: ["security of the cloud", "security in the cloud"]
  - url: https://aws.amazon.com/compliance/shared-responsibility-model/
    title: "Shared Responsibility Model (AWS compliance page)"
    checked: 2026-11-24
    expect: ["Security in the Cloud"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An auditor reviewing a fintech startup asks three questions in the kickoff meeting. Who patches the operating system on your EC2 web servers? Who patches the database engine behind your Amazon RDS instance? Who decides whether the S3 bucket with customer statements is public? The startup's security lead has a week to send written answers, and the auditor has made clear that "AWS handles security" is not an answer. The lead needs to draw the line between AWS and the startup for each service the company uses.

## What you need to know

### Two sides of one model

AWS splits security and compliance into two parts:

- **AWS is responsible for security of the cloud.** That covers the infrastructure that runs all AWS services: the facilities, the physical hosts, the network, the virtualization layer, and the software that runs the managed parts of each service.
- **The customer is responsible for security in the cloud.** That covers what you put on AWS and how you configure it: your data, identity and access settings, operating systems you manage, network rules, application code and encryption choices.

The model reduces the work of the customer, because AWS takes on the physical and infrastructure layers. It does not remove the customer's work. A misconfigured bucket is a customer problem even though it runs on AWS hardware.

### What AWS covers

- **Physical security** of datacenters: access control, guards, cameras, environmental controls.
- **Hardware and infrastructure**: servers, storage devices, network equipment, and their maintenance and disposal.
- **Global infrastructure**: Regions, Availability Zones and edge locations.
- **Virtualization layer**: the hypervisor that separates one customer's instances from another's.
- **Managed service software**: for example the database engine patching on Amazon RDS or the runtime on AWS Lambda.

### What the customer covers

- **Customer data**: what is stored, who can read it, and whether it is encrypted.
- **Identity and access management**: users, roles, policies, MFA.
- **Guest operating systems** and software on instances you manage, including patches.
- **Network and firewall configuration**: security groups, network ACLs, routes.
- **Client-side and server-side encryption choices**, and protection of network traffic.

### The line moves with the service

The more AWS manages, the more of the stack it takes on. The customer side never shrinks to zero.

| Service | AWS handles | Customer handles |
|---|---|---|
| **Amazon EC2** (infrastructure as a service) | Physical host, hypervisor, network | Guest OS patches, installed software, security groups, IAM, data |
| **Amazon RDS** (managed database) | Host, OS, database engine patching, automated backups | Database users and permissions, network access, encryption settings, data |
| **AWS Lambda** (serverless) | Servers, OS, runtime patching, scaling | Function code, function permissions, the data it handles |
| **Amazon S3** (object storage) | Storage infrastructure, durability | Bucket policies, Block Public Access settings, encryption choice, data |

### Shared controls

Some controls have a part on each side. AWS calls these shared controls:

- **Patch management**: AWS patches the infrastructure; you patch your guest operating systems and applications.
- **Configuration management**: AWS configures its infrastructure devices; you configure your operating systems, databases and applications.
- **Awareness and training**: AWS trains its employees; you train yours.

There are also **inherited controls**, which the customer takes over fully from AWS, such as physical and environmental controls. The customer does not test datacenter door locks; it relies on AWS compliance reports for those.

### Always the customer's

Whatever the service, three things stay with the customer: the **data**, who has **access** to it, and the decision to **encrypt** it when the service offers the choice. This is the shortest way to remember the model.

## How it works in practice

The security lead writes the answers for the auditor as a responsibility matrix.

```text
Responsibility matrix: statements platform

Control                         EC2 web tier   RDS database   S3 statements
Physical datacenter security    AWS            AWS            AWS
Host hardware and hypervisor    AWS            AWS            AWS
Operating system patching       Startup        AWS            n/a
Database engine patching        n/a            AWS            n/a
Maintenance window choice       n/a            Startup        n/a
Network rules (security groups) Startup        Startup        n/a
Public access to data           Startup        Startup        Startup
Encryption at rest setting      Startup        Startup        Startup
IAM users, roles, MFA           Startup        Startup        Startup
Data classification             Startup        Startup        Startup
```

### Answering the three questions

1. **EC2 operating system patches**: the startup. It uses an automated patch baseline and a weekly change window, and keeps the report as evidence.
2. **RDS engine patches**: AWS applies them inside the maintenance window that the startup chooses. The startup's part is picking the window and keeping the engine version supported.
3. **S3 bucket access**: the startup. Block Public Access is on at the account level, and the bucket policy allows reads only from the statements application role.

### Checking the S3 setting

The S3 console shows Block Public Access at account and bucket level. From the CLI the lead captures the account setting for the evidence folder:

```text
aws s3control get-public-access-block --account-id 111122223333
```

The output shows four settings, all set to true. Turning them on is a customer decision, which is the shared responsibility model in one command.

### Using AWS evidence for AWS controls

For the AWS side of the matrix, the lead downloads the relevant AWS compliance reports from AWS Artifact and attaches them. The auditor accepts these for physical and infrastructure controls, which are inherited from AWS.

## Common pitfalls

- **Thinking AWS patches EC2 guest operating systems.** On EC2, the OS is yours. AWS patches only the host and hypervisor.
- **Thinking a managed service moves data responsibility to AWS.** Data, access and encryption choices stay with the customer in every service.
- **Treating S3 public access as an AWS setting.** Bucket policies and Block Public Access are customer configuration.
- **Forgetting shared controls.** Patching, configuration and training each have an AWS part and a customer part.
- **Assuming the split is the same for every service.** It moves: EC2 leaves more to you than RDS, and RDS more than Lambda.

## Exam focus

- Assign a task to AWS or to the customer, for example physical security to AWS and security group rules to the customer.
- Explain how responsibility shifts between EC2, RDS, Lambda and S3.
- Recognize shared controls such as patch management and configuration management.
- Know that customer data, IAM and encryption choices always remain with the customer.
- Use the phrases security of the cloud and security in the cloud correctly.

## Summary

- AWS secures the cloud: facilities, hardware, network, hypervisor and managed service software.
- The customer secures what it puts in the cloud: data, identities, configuration, guest OS and code.
- The more managed the service, the more AWS takes on, but never the customer's data or access decisions.
- Patch management, configuration management and training are shared controls.
- AWS compliance reports in AWS Artifact cover the controls customers inherit from AWS.
