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

:::brief Fintech Security Audit Kickoff
An external auditor asks a fintech startup three sharp questions: *Who patches the Linux OS on your Amazon EC2 web servers? Who patches the PostgreSQL engine on Amazon RDS? Who controls whether your customer-statements Amazon S3 bucket is public?* Answering "AWS handles security" fails immediately; every answer flows directly from the **AWS Shared Responsibility Model**.
:::

## Security OF the Cloud (AWS) versus Security IN the Cloud (Customer)

AWS divides cloud security cleanly into two halves:
- **AWS owns Security OF the Cloud**: physical datacenter guards and environmental controls, hardware servers/disks/routers, global infrastructure (Regions, AZs, Edge locations), virtualization hypervisors, and managed-service software layers.
- **The Customer owns Security IN the Cloud**: customer data classification and encryption choices, **IAM** users/roles/MFA, network firewall rules (Security Groups and Network ACLs), guest operating systems on EC2, application code, and public-access settings.

```oca-walkthrough
{
  "id": "clf-l-2-1-shared-resp-flow",
  "mode": "flow",
  "platform": "AWS Shared Responsibility Model",
  "title": "How Security OF the Cloud vs Security IN the Cloud shifts across AWS services",
  "caption": "As you move from Amazon EC2 to RDS to Lambda and S3, AWS manages more of the stack, yet Customer Data, IAM Access, and Encryption choices ALWAYS remain the customer's responsibility.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "ec2", "role": "Infrastructure (IaaS)", "label": "Amazon EC2" },
    { "id": "rds", "role": "Managed DB", "label": "Amazon RDS" },
    { "id": "lam", "role": "Serverless", "label": "AWS Lambda" },
    { "id": "s3", "role": "Abstracted Storage", "label": "Amazon S3" }
  ],
  "edges": [
    { "from": "ec2", "to": "rds", "label": "AWS takes OS + DB engine" },
    { "from": "rds", "to": "lam", "label": "AWS takes runtime + scaling" },
    { "from": "lam", "to": "s3", "label": "AWS takes storage layer" }
  ],
  "steps": [
    {
      "label": "1. Amazon EC2: Customer patches the guest OS and configures Security Groups",
      "note": "AWS secures the physical datacenter, host hardware, and hypervisor. The customer patches the Linux/Windows guest OS, configures Security Groups, manages IAM, and encrypts data.",
      "activeNodes": ["ec2"],
      "states": { "ec2": "Guest OS = Customer" },
      "badge": "Most flexible, highest customer operational share"
    },
    {
      "label": "2. Amazon RDS: AWS patches host OS and DB engine inside your window",
      "note": "AWS manages host OS, database engine patching, and automated backups. The customer chooses the maintenance window, manages DB users, Security Groups, encryption settings, and data.",
      "activeNodes": ["ec2", "rds"],
      "activeEdge": "ec2->rds",
      "states": { "rds": "DB Engine = AWS" },
      "badge": "Customer still owns DB firewall rules, encryption, and users"
    },
    {
      "label": "3. AWS Lambda: AWS runs servers, OS, and runtime patching",
      "note": "For serverless functions, AWS patches the underlying OS and execution runtime. The customer secures application code, least-privilege IAM execution roles, and processed data.",
      "activeNodes": ["rds", "lam"],
      "activeEdge": "rds->lam",
      "states": { "lam": "Code & IAM = Customer" },
      "badge": "No servers to patch, yet code and IAM permissions stay yours"
    },
    {
      "label": "4. Amazon S3: Customer owns Bucket Policies, Block Public Access, and Data",
      "note": "AWS provides underlying storage durability. The customer configures S3 Block Public Access, bucket policies, encryption choices, and data classification.",
      "activeNodes": ["lam", "s3"],
      "activeEdge": "lam->s3",
      "states": { "s3": "Data & Access = ALWAYS Customer" },
      "badge": "Data, Access (IAM), and Encryption choices NEVER transfer to AWS"
    }
  ]
}
```

## Inherited, Shared, and Customer-Specific controls

| Control category | Meaning | Concrete AWS exam examples |
|---|---|---|
| **Inherited controls** | Controls the customer inherits 100% from AWS (evidenced via **AWS Artifact** reports) | Physical datacenter access badges, guards, HVAC, physical media disposal |
| **Shared controls** | Both AWS and the customer apply the control at their respective layers | **Patch management** (AWS patches hosts; you patch EC2 guest OS), **Configuration management**, **Awareness & training** |
| **Customer-specific controls** | Owned solely by the customer inside their application and account | Service-specific data classification, S3 Block Public Access, IAM policies, application code security |

Verify account-level S3 public access protection cleanly for audit evidence:

```bash
aws s3control get-public-access-block --account-id 111122223333
```

:::predict Predict before checking: an engineer deploys an **Amazon EC2** instance running Ubuntu and an **Amazon RDS** instance running PostgreSQL. Who is responsible for applying Linux security patches to the EC2 instance, and who applies PostgreSQL engine patches to the RDS instance?
**1. Customer** patches the Ubuntu guest OS on **Amazon EC2** (Security *in* the Cloud). **2. AWS** applies PostgreSQL engine patches on **Amazon RDS** during the customer-selected maintenance window (Security *of* the Cloud).
:::

:::warning Shared Responsibility Model exam traps
- **Thinking AWS patches EC2 guest operating systems**: AWS stops at the hypervisor on EC2; guest OS patching is always customer-owned.
- **Assuming S3 public access defaults are AWS's liability**: bucket policies and Block Public Access settings are strictly customer configuration.
- **Forgetting Shared Controls**: **Patch management**, **Configuration management**, and **Awareness & training** always span both AWS and the customer.
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.1) checkpoints
- Use exact phrases: **AWS = Security OF the Cloud** (physical, hardware, global infra, hypervisor, managed service layer); **Customer = Security IN the Cloud** (data, IAM, guest OS, Security Groups/NACLs, encryption choices).
- Know the **three shared controls**: **Patch management**, **Configuration management**, and **Awareness and training**.
- Remember **Customer Data**, **IAM Access**, and **Encryption choices** remain customer responsibilities across every AWS service.
:::
