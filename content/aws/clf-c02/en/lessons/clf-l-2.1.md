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
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/sec-shared-responsibility.html
    title: "The shared responsibility model for security (AWS Well-Architected)"
    checked: 2026-12-24
    expect: ["guest operating system", "database engine", "Customers are responsible for managing their data"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/runtime-management-configure-settings.html
    title: "Managing Lambda runtime updates (AWS Lambda Developer Guide)"
    checked: 2026-12-24
    expect: ["Auto runtime update mode", "publishing updated base images"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html
    title: "Backup retention period (Amazon RDS User Guide)"
    checked: 2026-12-24
    expect: ["backup retention period", "can't disable automated backups"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring default encryption (Amazon S3 User Guide)"
    checked: 2026-12-24
    expect: ["new objects are automatically encrypted", "AWS Key Management Service"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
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
      "note": "AWS operates engine updates and automated backups when enabled. The customer reviews the maintenance window and backup retention, tests restores, and owns database users, Security Groups, encryption settings, and data.",
      "activeNodes": ["ec2", "rds"],
      "activeEdge": "ec2->rds",
      "states": { "rds": "DB Engine = AWS" },
      "badge": "Customer still owns DB firewall rules, encryption, and users"
    },
    {
      "label": "3. AWS Lambda: AWS maintains the platform and managed runtimes",
      "note": "AWS operates the underlying hosts. This function uses a managed runtime in Auto mode. A container-based function owner rebuilds and redeploys from an updated image. Application code, dependencies, IAM and data remain customer responsibilities.",
      "activeNodes": ["rds", "lam"],
      "activeEdge": "rds->lam",
      "states": { "lam": "Code & IAM = Customer" },
      "badge": "No servers to patch, yet code and IAM permissions stay yours"
    },
    {
      "label": "4. Amazon S3: Customer owns Bucket Policies, Block Public Access, and Data",
      "note": "AWS runs storage and encrypts new objects at rest. The customer reviews S3 Block Public Access and bucket policies, selects any required AWS KMS keys, and classifies data.",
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


## Apply the responsibility boundary to four services

Use the workload and the service type to locate the boundary. The service name alone does not remove customer tasks.

| Audit item | AWS responsibility | Customer responsibility | Useful acceptance evidence |
|---|---|---|---|
| Amazon EC2 | Physical facilities, host hardware, network, and virtualization | Guest Linux or Windows patching, application packages, Security Group configuration, IAM access, and data | Current patch inventory, approved ingress, assigned workload role, and data encryption setting |
| Amazon RDS | Underlying infrastructure, host operating system, and managed database engine maintenance | Database users and grants, data, network rules, encryption choices, and selecting a maintenance window | Engine version and maintenance window, database principal review, security group scope, and encryption status |
| AWS Lambda | Underlying servers, operating system, and managed execution platform | Function code, trigger configuration, execution-role permissions, application data, and supported function settings | Trigger scope, role policy, code release record, and tested input/output |
| Amazon S3 | Storage service infrastructure and durability mechanisms | Data classification, object access, bucket policy, Block Public Access, and encryption configuration | Bucket policy and public-access review, encryption configuration, and owner-approved object access |

This table is a decision aid, not a transfer of liability. For RDS, AWS can manage the engine platform and maintenance process, but the customer still manages database-level users and the content of the database. A maintenance window is a customer scheduling choice; it is not permission to ignore an available update. With EC2, the customer manages the guest operating system even though AWS operates the hypervisor. Installing a monitoring agent or a package does not transfer guest maintenance to AWS.

Record the Lambda runtime update mode or container image digest alongside the code release. For Lambda, “serverless” describes the infrastructure operations AWS performs. It does not mean that customer code, the execution role, event source permissions, application dependencies, or output data become AWS responsibilities. An overly broad execution role can expose the same data even when the code runs on fully managed infrastructure. For S3, infrastructure durability does not decide whether a particular customer object should be public or who may read it. Access and data classification stay customer decisions.

Before the fintech audit, list each control by resource and owner. For an EC2 service, name the team that applies guest patches and the approver for inbound Security Group rules. For RDS, identify the engine maintenance window and the database administrator who reviews grants. For Lambda, record the code owner and execution-role owner. For S3, record the data owner and who reviews public access. A control marked “AWS” without a service-specific evidence path is not a sufficient audit answer.

Read-only inspection can support this review, but each result has a limited scope. The account-level S3 Block Public Access query already shown reports the account configuration, not every bucket policy, object access point, or workload identity. A successful response proves the caller could read that setting at that moment. It does not establish that every data path is private or that a user cannot access an object through another authorized path. Record the account and Region, compare resource-level settings, and keep the result with the correct control owner.

The shared model also includes shared controls. AWS patches and maintains its infrastructure; the customer applies guest updates to EC2. AWS configures its infrastructure; the customer configures its database and application. AWS trains its workforce; the customer trains its employees. These examples show a shared category with distinct implementation layers, not a single action performed jointly. When a question asks who does a specific task, identify the layer and service before choosing an owner.

### Review changes without claiming more than the evidence shows

For the next quarterly control review, the service owner exports the approved resource inventory and selects one example of each service. The infrastructure team signs the EC2 guest patch record and confirms that the Security Group has only the required application ingress. The database owner records the RDS engine version, approved maintenance window, database user review, and encryption choice. The application owner records which Lambda version is deployed, which events can invoke it, and which actions its execution role can perform. The data owner reviews the S3 bucket policy, Block Public Access posture, and a sample of approved data paths. Each piece of evidence names the account, Region, resource identifier, observation time, and reviewer.

If an EC2 patch is missing, the first follow-up is to the customer team that manages the guest operating system. If an RDS engine maintenance is pending, the service owner checks the maintenance schedule and any required restart with the database owner. If a Lambda role has an unexpected action, the function owner reviews the trust relationship and permission policy separately. If an S3 object is reachable unexpectedly, review the applicable IAM policy, bucket policy, access point, and public-access block settings rather than assuming AWS storage infrastructure can decide the customer's intended audience.

This evidence also helps the auditor distinguish an operational failure from a control ownership failure. AWS's facility and virtualization safeguards can be documented through AWS Artifact and service assurance materials. The customer's patch inventory, IAM review, encryption configuration, and data classification come from the customer's own accounts and procedures. A report that proves one side of the model does not close an open control on the other side. The accountable owner should accept each record only after its time period and resource scope match the stated audit question.
