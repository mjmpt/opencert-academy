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
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cloudshell/latest/userguide/working-with-aws-cloudshell.html
    title: "AWS CloudShell concepts (AWS documentation)"
    checked: 2026-12-24
    expect: ["Working in AWS Regions", "AWS_REGION", "persistent storage"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instances.html
    title: "describe-instances (AWS CLI v2 command reference)"
    checked: 2026-12-24
    expect: ["--filters", "--query", "--region"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/cfn-lint.html
    title: "Validate templates with cfn-lint (AWS documentation)"
    checked: 2026-12-24
    expect: ["resource provider schemas", "before you send a template"]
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

## Read identity and a scoped inventory in AWS CloudShell

AWS CloudShell is a browser-managed shell launched from the signed-in AWS Management Console. It forwards the console session credentials to AWS CLI, so the operator does not copy long-lived keys into the terminal. The CloudShell environment is Region-aware: selecting a Region starts a shell environment in that Region, and the `AWS_REGION` environment variable sets the CLI default. A command-level `--region` overrides that default for that command. The console selector and an explicit CLI override are related context controls, not proof that the active role can access the intended account.

The operator request is deliberately read-only. First use STS to identify the account and principal; the expected fixture is account `111122223333` and an assumed `TrainingReadOnly` role. If either differs, stop. Do not try another profile, region, or role to force a match. Only after identity passes, use EC2 `describe-instances` with an explicit `eu-west-1` Region and `Environment=training` tag filter. JMESPath narrows the returned reservations to instance ID, state, and Availability Zone. The local fixture's one result is stopped in `eu-west-1a`. Stopped does not mean cost-free: attached EBS storage and other retained resources can still incur charges, while instance compute charges generally stop for an ordinary stopped instance. The query proves only the fields returned by this response.

A common unsafe shortcut is to remove the filter after an empty response. In the fixture, changing the requested tag to `production` intentionally returns `[]`; the correct response is to report that no matching training record exists, not broaden the read. A wrong Region also returns no matching sample. The environment badge states that this is a local simulation. It does not create an AWS connection or prove that a real user's permissions are sufficient. In a real training account, use an approved read-only role and the required account boundary.

CloudShell home storage is Region-specific and limited; the same home directory does not follow the user into a different Region. Temporary locations are recycled when a session ends. Keep files that need to persist in the supported home directory, avoid treating scratch files as durable evidence, and never store credentials in lesson output. CloudShell availability also does not replace account access control. AWS authorizes each API request using the current principal and its policies. A successful identity call does not prove that the later EC2 action is authorized. If the inventory call is denied, preserve the error and ask the sandbox owner to review the role; do not escalate permissions as part of a fundamentals exercise.

The exercise reflects the exam's interface-selection objective: the console is useful for visual exploration, CloudShell for an interactive CLI without local installation, a local CLI for scripted administration, SDKs for application code, and CloudFormation for declarative, repeatable resource management. It does not ask a learner to modify infrastructure.

```oca-lab
{
  "id": "clf-l-3-1-awscli-terminal",
  "type": "terminal",
  "title": "Inspect a read-only training account in AWS CloudShell",
  "prompt": "First confirm the training account and role. Only then inspect training-tagged instances in eu-west-1. Stop if the identity is unexpected.",
  "trademark": "Illustrative local AWS CLI fixture based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "cloudshell$",
  "hostTitle": "AWS CloudShell read-only check",
  "envBadge": "Local AWS CLI fixture",
  "welcome": "Training sandbox: expected account 111122223333 and role TrainingReadOnly. The fixture runs locally and sends no AWS requests.",
  "helpText": "Task 1 is identity. Task 2 is the inventory and returns its fixture output only after the exact scoped command passes. The production-tag command is an optional negative check, not a required task.",
  "commands": {
    "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]",
    "aws ec2 describe-instances --region eu-west-2 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]"
  },
  "tasks": [
    {
      "id": "identity",
      "prompt": "Task 1: run the exact identity query. Confirm the account is 111122223333 and the ARN contains assumed-role/TrainingReadOnly/. Stop if either check fails.",
      "hint": "aws sts get-caller-identity --query '{Account:Account,Arn:Arn}' --output json",
      "accept": [
        "^aws sts get-caller-identity --query '\\{Account:Account,Arn:Arn\\}' --output json$"
      ],
      "output": "{\n  \"Account\": \"111122223333\",\n  \"Arn\": \"arn:aws:sts::111122223333:assumed-role/TrainingReadOnly/student\"\n}",
      "success": "Identity matches the training account and read-only role. The inventory task is now available.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances",
          "why": "Run and verify the STS identity check before requesting any EC2 inventory."
        },
        {
          "match": "^aws sts get-caller-identity",
          "why": "Keep the exact Account and Arn query and JSON output so both identity fields can be checked."
        }
      ]
    },
    {
      "id": "inventory",
      "prompt": "Task 2: after identity is confirmed, list only training-tagged instances in eu-west-1 and return the three requested fields.",
      "hint": "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json",
      "accept": [
        "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations\\[\\]\\.Instances\\[\\]\\.\\{InstanceId:InstanceId,State:State\\.Name,AZ:Placement\\.AvailabilityZone\\}' --output json$"
      ],
      "output": "[\n  {\n    \"InstanceId\": \"i-0123456789abcdef0\",\n    \"State\": \"stopped\",\n    \"AZ\": \"eu-west-1a\"\n  }\n]",
      "success": "The exact scoped read returned one stopped training instance in eu-west-1a. Describe operations read state; they do not start or change an instance.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances --region eu-west-2",
          "why": "This ticket is scoped to eu-west-1. The empty eu-west-2 response is an intentional negative check, not task completion."
        },
        {
          "match": "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production'",
          "why": "This optional production-tag negative check returns an empty list. It is not required for the training inventory task."
        },
        {
          "match": "^aws ec2 describe-instances",
          "why": "Keep the exact Region, Environment=training filter, three-field query, and JSON output from the task hint."
        }
      ]
    }
  ]
}
```

## Interactive lab: complete a declarative CloudFormation YAML template

This exercise adapts the official [CloudFormation IPv4 subnet example](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html#aws-resource-ec2-subnet--examples). The vendor sample shows a subnet referencing a VPC defined elsewhere in the template. Here the network team controls both resources in one file and uses a different address range and Availability Zone.

Complete `network.yaml` by linking `AppSubnetA` to the `Vpc` logical ID and choosing `10.20.1.0/24` within the VPC's `10.20.0.0/16` range. Keep the subnet properties indented beneath `AppSubnetA`. Selecting `eu-west-1a` places this subnet in one Availability Zone in `eu-west-1`. This page checks the example's values locally. The exercise requires no AWS account and sends no deployment requests.

```oca-lab
{
  "id": "clf-l-3-1-cfn-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "network.yaml",
  "title": "Complete and validate a CloudFormation VPC and subnet",
  "prompt": "Complete network.yaml so Resources contains a Vpc resource and an AppSubnetA resource. The subnet must use Type AWS::EC2::Subnet, a Properties block, VpcId: !Ref Vpc, CidrBlock 10.20.1.0/24, and AvailabilityZone eu-west-1a. Do not use comments as substitutes for YAML properties.",
  "trademark": "Simulated AWS CloudFormation Infrastructure-as-Code exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "starter": "AWSTemplateFormatVersion: \"2010-09-09\"\nDescription: Repeatable inventory network\nResources:\n  Vpc:\n    Type: AWS::EC2::VPC\n    Properties:\n      CidrBlock: 10.20.0.0/16\n  AppSubnetA:\n    Type: AWS::EC2::Subnet\n    Properties:\n      VpcId: TODO\n      CidrBlock: TODO\n      AvailabilityZone: TODO\n",
  "hint": "Inside Resources > AppSubnetA, use Type: AWS::EC2::Subnet and indent Properties with VpcId: !Ref Vpc, CidrBlock: 10.20.1.0/24, AvailabilityZone: eu-west-1a.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Replace every placeholder in the actual YAML mapping."
    }
  ],
  "tests": [
    {
      "name": "Declares AppSubnetA as an EC2 subnet under Resources",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*$",
      "okMsg": "AppSubnetA is a real resource mapping with the required resource type.",
      "failMsg": "Put AppSubnetA under Resources and set its Type to AWS::EC2::Subnet."
    },
    {
      "name": "Declares Vpc as an EC2 VPC with the required CIDR",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*$",
      "okMsg": "The declared Vpc resource has the expected type and parent range.",
      "failMsg": "Under Resources, declare Vpc as AWS::EC2::VPC with CidrBlock 10.20.0.0/16 before referencing it."
    },
    {
      "name": "Places the required properties inside AppSubnetA Properties",
      "mustMatch": "^  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      VpcId:[ \\t]*!Ref[ \\t]+Vpc[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*(?:10\\.20\\.1\\.0/24|\"10\\.20\\.1\\.0/24\"|'10\\.20\\.1\\.0/24')[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      AvailabilityZone:[ \\t]*(?:eu-west-1a|\"eu-west-1a\"|'eu-west-1a')[ \\t]*$",
      "okMsg": "The three values are nested under the subnet Properties mapping.",
      "failMsg": "Keep all three values indented under AppSubnetA > Properties, in the requested structure."
    },
    {
      "name": "References the declared VPC instead of copying a physical ID",
      "mustMatch": "^      VpcId:\\s*!Ref\\s+Vpc\\s*$",
      "okMsg": "!Ref connects the subnet to the VPC logical ID and declares a dependency.",
      "failMsg": "Use VpcId: !Ref Vpc inside the actual Properties mapping."
    },
    {
      "name": "Uses the requested subnet CIDR inside the VPC range",
      "mustMatch": "^      CidrBlock:\\s*[\\\"\\']?10\\.20\\.1\\.0/24[\\\"\\']?\\s*$",
      "okMsg": "10.20.1.0/24 is within the declared 10.20.0.0/16 VPC range.",
      "failMsg": "Set the actual CidrBlock property to 10.20.1.0/24."
    },
    {
      "name": "Pins the example subnet to eu-west-1a",
      "mustMatch": "^      AvailabilityZone:\\s*[\\\"\\']?eu-west-1a[\\\"\\']?\\s*$",
      "okMsg": "The training example is explicitly placed in eu-west-1a.",
      "failMsg": "Set the actual AvailabilityZone property to eu-west-1a."
    }
  ]
}
```

### Local validation and a known-good reference

Before a template is uploaded, a local linter can catch schema errors that the text editor cannot. The official `cfn-lint` guidance describes checks against CloudFormation resource provider schemas and additional rules, while also making clear that local validation is not a deployment. In the sandbox used to verify this lesson, `cfn-lint` 1.64.0 accepts the valid reference below with a single W3010 notice: the training case names `eu-west-1a` explicitly to teach an AZ property, while a production template may prefer an AZ-independent design. The notice is expected for this fixed example, not a syntax failure.

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Description: Repeatable inventory network
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

A syntactically valid YAML document can still be an invalid CloudFormation template. `VpcId` belongs inside `AppSubnetA.Properties`; the VPC reference must name the logical ID exactly; and the subnet CIDR must fit within the VPC CIDR without overlapping another subnet. A comment beginning with `#` is not a property, and a plausible-looking line at the wrong indentation level is not part of the subnet resource. The lab tests those structural relationships rather than merely searching for words. The reference does not include a route table, internet gateway, or public route, so it describes subnet address allocation only, not internet reachability.

After local validation, use a change set to inspect the proposed impact before execution. A successful `cfn-lint` run does not check account permissions, quotas, live service availability, or the safety of replacing an existing resource. Review the target account and Region, stack name, proposed additions, replacements, and deletions. If a replacement affects an in-use subnet, stop and plan a migration. If the resource fails during deployment, read stack events and preserve the template as the source of truth; manually changing the resource without reconciling IaC makes later review and repeat deployments unreliable.

## Validate the template, then review a change set before applying it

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
