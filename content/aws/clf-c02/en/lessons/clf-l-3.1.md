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
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html
    title: "AWS::EC2::Subnet resource reference and IPv4 subnet sample"
    checked: 2026-12-23
    expect: ["subnet with an ipv4 cidr", "vpcid", "availabilityzone"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-vpc.html
    title: "AWS::EC2::VPC resource reference"
    checked: 2026-12-23
    expect: ["aws::ec2::vpc", "cidrblock"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html
    title: "AWS CLI command reference: cloudformation deploy"
    checked: 2026-12-23
    expect: ["change set", "--no-execute-changeset"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Sprint Priorities: Repeatable Builds & Warehouse Connectivity
A logistics firm built its first AWS environment by hand in the console; six months later nobody knows why a third subnet exists, and rebuilding test took two weeks. At the same time, warehouses need a steady private link to the AWS inventory system because public internet drops disrupt peak picking hours. Solving both tickets requires **Infrastructure as Code (AWS CloudFormation)** plus picking cleanly between **AWS Site-to-Site VPN** and **AWS Direct Connect**.
:::

## Ways to interact with AWS APIs

The console, CLI and SDKs send authenticated requests to AWS APIs. Authorization depends on the active principal and the API action. A console workflow can call several APIs on the operator’s behalf. CloudFormation can also use a configured service role when it operates on stack resources.

| Access tool | Interface | Best-fit use |
|---|---|---|
| **AWS Management Console** | Browser GUI (+ **AWS Console Mobile App** for on-call checks) | Learning, exploring, dashboards, one-off visual inspections |
| **AWS CLI** & **AWS CloudShell** | Command-line tool (`aws ...`); **CloudShell** runs pre-authenticated in the browser with zero local setup | Repeatable admin scripts and quick terminal tasks |
| **AWS SDKs** | Language libraries (Python, Java, JS, Go, .NET) | Calling AWS services directly inside application code |
| **AWS CloudFormation** & **AWS CDK** | Declarative YAML/JSON **templates** deployed as **stacks** (with **Change Sets** to preview updates); **CDK** writes templates using familiar programming languages | Repeatable, version-controlled **Infrastructure as Code (IaC)** for test and production environments |

Favor the console for **one-time operations**, and use CLI scripts, **AWS Systems Manager**, or **CloudFormation** for **repeatable processes** so environments stay identical and auditable.

## Interactive lab: complete a declarative CloudFormation YAML template

This exercise adapts the official [CloudFormation IPv4 subnet example](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html#aws-resource-ec2-subnet--examples). The vendor sample shows a subnet referencing a VPC defined elsewhere in the template. Here the network team controls both resources in one file and uses a different address range and Availability Zone.

Complete `network.yaml` by linking `AppSubnetA` to the `Vpc` logical ID and choosing `10.20.1.0/24` within the VPC's `10.20.0.0/16` range. Keep the subnet properties indented beneath `AppSubnetA`. Selecting `eu-west-1a` places this subnet in one Availability Zone in `eu-west-1`. This page checks the example's values locally. The exercise requires no AWS account and sends no deployment requests.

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

## Review a change set before applying it

In an authorized AWS test account, adapt the [AWS CLI deploy example](https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html) to preview the inventory stack. The `--no-execute-changeset` option creates a change set and stops before applying the resources. The reported change set can be examined on the stack's Change sets tab. Check the account, Region and stack name first. A change set on an existing stack might include replacements or deletions as well as additions.

```bash
aws cloudformation deploy --template-file network.yaml \
  --stack-name inventory-test --region eu-west-1 --no-execute-changeset
```

The stack groups related resources. `Vpc` and `AppSubnetA` are logical IDs within the template. `!Ref Vpc` resolves to the actual VPC ID in the target account. You can reuse the template for another account without copying a physical VPC ID from the first deployment. CloudFormation uses the reference to determine that the VPC must exist before creating the subnet. That dependency saves the operator from having to coordinate the creation order by hand.

Check the change set for the intended VPC and subnet. If the preview identifies a replacement of an existing subnet, inspect what uses that subnet and arrange a migration window before applying it. Even when a change set looks correct, deployment can fail because of quotas or permissions. Follow the stack events to identify the resource that failed and the service response. Keep manual emergency changes recorded and reconcile the template afterward so the next deployment matches the intended state.

## Deployment models and hybrid connectivity options

Keep **deployment models** (**Cloud**, **Hybrid**, **On-premises / Private Cloud**) separate from **service models** (IaaS, PaaS, SaaS):
- **Cloud**: all application components run natively in AWS.
- **Hybrid**: connects existing on-premises systems (like warehouses) to AWS workloads.
- **On-premises (Private Cloud)**: resources deployed inside your own datacenter using virtualization and resource management tools.

| Hybrid connectivity option | Path & encryption | Deployment speed | Best-fit scenario |
|---|---|---|---|
| **AWS Site-to-Site VPN** | Encrypted **IPsec** tunnel over the public internet (common setup) | Depends on readiness of the customer gateway | Quick site connection, lower cost, or **backup path** for Direct Connect |
| **AWS Direct Connect** | Dedicated connectivity to an AWS Direct Connect location, with separate encryption options | Depends on circuit provisioning | Steady, predictable bandwidth and latency for heavy warehouse/datacenter traffic |
| **AWS Client VPN** | Managed VPN for individual laptops | Fast | Remote employees connecting securely to private VPC resources |

The logistics team can test a **Site-to-Site VPN** first if the existing warehouse gateway supports it. A VPN still needs an underlying network path. If the warehouse's only ISP link goes down, the VPN using that link also goes down. To improve resilience, the network team needs to review the last mile and the equipment as well as the AWS side of the connection. For individual staff working remotely, the requirement is different. **AWS Client VPN** can connect users rather than joining a whole warehouse network.

Before ordering **Direct Connect**, identify the handoff location, eligible circuit, account and networks that must be reachable. Examine the existing VPN as a backup path. Once both routes are in service, test failover under a scheduled change window and confirm that the inventory clients can still reach their application. Verify the return route as well as the path from the warehouse. Connectivity that passes a router test might still leave the application unusable if return traffic follows a different path or a firewall blocks the application port.

:::predict Predict before checking: a warehouse needs private connectivity to AWS **within 48 hours**, and also needs guaranteed non-internet bandwidth six months from now. Which connectivity path should go live this week, and which should be ordered for six months out?
Deploy **AWS Site-to-Site VPN** this week (encrypted IPsec over the internet sets up quickly), and order **AWS Direct Connect** for six months out (requires provisioning a dedicated private physical circuit), keeping the VPN as a backup path.
:::

:::warning Common deployment and connectivity traps
- **Thinking AWS Direct Connect encrypts traffic by default**: Direct Connect is a dedicated private circuit off the public internet, not automatically encrypted; layer VPN or MACsec over it when encryption is required.
- **Mixing deployment models with service models**: Cloud/Hybrid/On-premises are **deployment models**; IaaS/PaaS/SaaS are **service models**.
- **Overlooking resource retention when deleting a stack**. Check any `DeletionPolicy` and service-specific constraints before treating deletion as a cleanup plan.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.1) checkpoints
- Match access methods: **Console** (one-off visual), **CLI/CloudShell** (terminal scripts), **SDKs** (application code), **CloudFormation/CDK** (repeatable IaC templates, stacks, change sets).
- Separate the three **deployment models**: **Cloud**, **Hybrid**, and **On-premises (Private Cloud)**.
- Contrast **AWS Site-to-Site VPN** (fast IPsec over internet), **AWS Direct Connect** (dedicated private circuit, consistent latency, longer lead time), and **AWS Client VPN** (individual remote laptops).
:::
