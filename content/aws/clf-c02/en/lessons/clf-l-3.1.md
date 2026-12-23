---
id: clf-l-3.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.1]
lang: en
title: "Ways to deploy and operate on AWS: console, CLI, SDKs, CloudFormation and connectivity"
summary: "How people and programs reach AWS, why infrastructure as code beats one-off clicks, the cloud, hybrid and on-premises deployment models, and the options for connecting a site to AWS."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is CloudFormation? (AWS documentation)"
    checked: 2026-11-24
    expect: ["you create a template that describes all the aws resources that you want"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli-chap-welcome.html
    title: "What is the AWS CLI? (AWS documentation)"
    checked: 2026-11-24
    expect: ["command line"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/types-of-cloud-computing.html
    title: "Types of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["hybrid deployment", "private cloud"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is AWS Direct Connect? (AWS documentation)"
    checked: 2026-11-24
    expect: ["dedicated"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
    title: "What is AWS Site-to-Site VPN? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Site-to-Site VPN"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Sprint Priorities: Repeatable Builds & Warehouse Connectivity
A logistics firm built its first AWS environment by hand in the console; six months later nobody knows why a third subnet exists, and rebuilding test took two weeks. At the same time, warehouses need a steady private link to the AWS inventory system because public internet drops disrupt peak picking hours. Solving both tickets requires **Infrastructure as Code (AWS CloudFormation)** plus picking cleanly between **AWS Site-to-Site VPN** and **AWS Direct Connect**.
:::

## Ways to interact with AWS APIs

Every AWS management tool sends authenticated calls to the exact same **AWS APIs** under the exact same IAM permissions:

| Access tool | Interface | Best-fit use |
|---|---|---|
| **AWS Management Console** | Browser GUI (+ **AWS Console Mobile App** for on-call checks) | Learning, exploring, dashboards, one-off visual inspections |
| **AWS CLI** & **AWS CloudShell** | Command-line tool (`aws ...`); **CloudShell** runs pre-authenticated in the browser with zero local setup | Repeatable admin scripts and quick terminal tasks |
| **AWS SDKs** | Language libraries (Python, Java, JS, Go, .NET) | Calling AWS services directly inside application code |
| **AWS CloudFormation** & **AWS CDK** | Declarative YAML/JSON **templates** deployed as **stacks** (with **Change Sets** to preview updates); **CDK** writes templates using familiar programming languages | Repeatable, version-controlled **Infrastructure as Code (IaC)** for test and production environments |

Favor the console for **one-time operations**, and use CLI scripts, **AWS Systems Manager**, or **CloudFormation** for **repeatable processes** so environments stay identical and auditable.

## Interactive lab: complete a declarative CloudFormation YAML template

Complete `network.yaml` below so **AWS CloudFormation** creates the `inventory` VPC (`10.20.0.0/16`) and a subnet `AppSubnetA` (`10.20.1.0/24`) in `eu-west-1a` referencing the VPC via `!Ref Vpc`.

```oca-lab
{
  "id": "clf-l-3-1-cfn-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "network.yaml",
  "title": "Complete an AWS CloudFormation VPC and Subnet Template",
  "prompt": "Update network.yaml so AppSubnetA has Type: AWS::EC2::Subnet, references VpcId: !Ref Vpc, sets CidrBlock: 10.20.1.0/24, and places it in AvailabilityZone: eu-west-1a.",
  "trademark": "Simulated AWS CloudFormation Infrastructure-as-Code exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "starter": "AWSTemplateFormatVersion: \"2010-09-09\"\nDescription: Repeatable inventory network\nResources:\n  Vpc:\n    Type: AWS::EC2::VPC\n    Properties:\n      CidrBlock: 10.20.0.0/16\n  AppSubnetA:\n    Type: AWS::EC2::Subnet\n    Properties:\n      VpcId: TODO\n      CidrBlock: TODO\n      AvailabilityZone: TODO\n",
  "hint": "Replace the three TODO lines with: VpcId: !Ref Vpc, CidrBlock: 10.20.1.0/24, AvailabilityZone: eu-west-1a",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Replace every TODO placeholder with the exact CloudFormation property value (!Ref Vpc, 10.20.1.0/24, eu-west-1a)."
    }
  ],
  "tests": [
    {
      "name": "Links subnet to Vpc using !Ref Vpc",
      "mustMatch": "VpcId:\\s*!Ref\\s+Vpc",
      "okMsg": "CloudFormation resolves VPC creation order automatically via !Ref Vpc.",
      "failMsg": "Set VpcId: !Ref Vpc so CloudFormation attaches the subnet to the declared VPC."
    },
    {
      "name": "Assigns subnet CIDR 10.20.1.0/24",
      "mustMatch": "CidrBlock:\\s*['\"]?10\\.20\\.1\\.0/24['\"]?",
      "okMsg": "Subnet CIDR carved cleanly inside the 10.20.0.0/16 VPC range.",
      "failMsg": "Set CidrBlock: 10.20.1.0/24 inside AppSubnetA."
    },
    {
      "name": "Pins subnet to AvailabilityZone eu-west-1a",
      "mustMatch": "AvailabilityZone:\\s*['\"]?eu-west-1a['\"]?",
      "okMsg": "Subnet mapped explicitly to a single Availability Zone (eu-west-1a).",
      "failMsg": "Set AvailabilityZone: eu-west-1a inside AppSubnetA."
    }
  ]
}
```

Deploy identical environments cleanly from the CLI:

```bash
aws cloudformation deploy --template-file network.yaml --stack-name inventory-test
```

## Deployment models and hybrid connectivity options

Keep **deployment models** (**Cloud**, **Hybrid**, **On-premises / Private Cloud**) separate from **service models** (IaaS, PaaS, SaaS):
- **Cloud**: all application components run natively in AWS.
- **Hybrid**: connects existing on-premises systems (like warehouses) to AWS workloads.
- **On-premises (Private Cloud)**: resources deployed inside your own datacenter using virtualization and resource management tools.

| Hybrid connectivity option | Path & encryption | Deployment speed | Best-fit scenario |
|---|---|---|---|
| **AWS Site-to-Site VPN** | Encrypted **IPsec** tunnel over the public internet | Fast (minutes to hours) | Quick site connection, lower cost, or **backup path** for Direct Connect |
| **AWS Direct Connect** | **Dedicated private** physical network circuit (off the public internet; add IPsec/MACsec if encryption needed) | Weeks/months (physical circuit provisioning) | Steady, predictable bandwidth and latency for heavy warehouse/datacenter traffic |
| **AWS Client VPN** | Managed VPN for individual laptops | Fast | Remote employees connecting securely to private VPC resources |

The logistics team deploys **Site-to-Site VPN** immediately to stabilize warehouses within days, orders **Direct Connect** for long-term consistent latency, and retains the VPN as a redundant backup link.

:::predict Predict before checking: a warehouse needs private connectivity to AWS **within 48 hours**, and also needs guaranteed non-internet bandwidth six months from now. Which connectivity path should go live this week, and which should be ordered for six months out?
Deploy **AWS Site-to-Site VPN** this week (encrypted IPsec over the internet sets up quickly), and order **AWS Direct Connect** for six months out (requires provisioning a dedicated private physical circuit), keeping the VPN as a backup path.
:::

:::warning Common deployment and connectivity traps
- **Thinking AWS Direct Connect encrypts traffic by default**: Direct Connect is a dedicated private circuit off the public internet, not automatically encrypted; layer VPN or MACsec over it when encryption is required.
- **Mixing deployment models with service models**: Cloud/Hybrid/On-premises are **deployment models**; IaaS/PaaS/SaaS are **service models**.
- **Forgetting that deleting a CloudFormation stack removes its resources**: ideal for tearing down temporary test environments cleanly, dangerous if done casually on production.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.1) checkpoints
- Match access methods: **Console** (one-off visual), **CLI/CloudShell** (terminal scripts), **SDKs** (application code), **CloudFormation/CDK** (repeatable IaC templates, stacks, change sets).
- Separate the three **deployment models**: **Cloud**, **Hybrid**, and **On-premises (Private Cloud)**.
- Contrast **AWS Site-to-Site VPN** (fast IPsec over internet), **AWS Direct Connect** (dedicated private circuit, consistent latency, longer lead time), and **AWS Client VPN** (individual remote laptops).
:::
