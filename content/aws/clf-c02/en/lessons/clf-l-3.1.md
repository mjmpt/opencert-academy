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

## Scenario

A logistics company built its first AWS environment by clicking through the console. Six months later nobody can say why a third subnet exists, and rebuilding the test environment after a mistake took two weeks. The warehouses also need a private, steady link to AWS for the inventory system, which today runs over the public internet and drops during busy hours. The team lead gets two tickets in the same sprint: "Make environments repeatable" and "Decide how the warehouses connect to AWS".

## What you need to know

### Ways to access AWS

Every way of working with AWS ends in the same place: calls to the AWS APIs. The tools differ in who uses them and how repeatable the result is.

| Method | What it is | Best for |
|---|---|---|
| **AWS Management Console** | Web interface in a browser | Learning, one-off tasks, dashboards, visual checks |
| **AWS Console Mobile Application** | Phone app | Checking alarms and resources on the go |
| **AWS CLI** | Command line tool for Windows, macOS and Linux | Scripts and repeatable commands from a terminal |
| **AWS CloudShell** | Browser-based shell with the CLI already signed in | Quick commands without installing anything |
| **AWS SDKs** | Libraries for Python, Java, JavaScript, .NET, Go and others | Applications that call AWS from code |
| **Infrastructure as code** | Templates or code that describe resources | Repeatable environments under version control |

### One-time operations or repeatable processes

The exam asks you to tell these apart. A one-time task, such as looking at a bill or checking an alarm, fits the console. Anything you will do again, such as building an environment or applying a patch on 50 servers, should be scripted or described as code. Repeatable processes reduce human error, make changes reviewable and let you rebuild quickly.

### Infrastructure as code with AWS CloudFormation

**AWS CloudFormation** lets you create a **template**, in YAML or JSON, that describes the AWS resources you want. CloudFormation creates them as a **stack**, in the right order, and works out dependencies. Updating the template and the stack changes the resources; deleting the stack removes them. The same template builds test and production identically, and changes go through code review. **Change sets** show what an update will change before you apply it. The **AWS Cloud Development Kit (AWS CDK)** lets developers write the same infrastructure in a programming language, and it produces CloudFormation templates.

### Deployment models

The AWS overview whitepaper describes three cloud deployment models:

| Model | What it means | Example |
|---|---|---|
| **Cloud** | All parts of the application run in the cloud | A new startup app built only on AWS services |
| **Hybrid** | Cloud resources connected to existing on-premises systems | Warehouses on premises, inventory app on AWS |
| **On-premises (private cloud)** | Resources in your own datacenter, using virtualization and management tools | A private cloud for a regulator that forbids public cloud |

Hybrid is the most common model for established companies, because few move everything at once. Do not mix these with the service models IaaS, PaaS and SaaS, which describe how much the provider manages.

### Connectivity options

| Option | What it is | When to pick it |
|---|---|---|
| **AWS Site-to-Site VPN** | Encrypted IPsec tunnels over the internet between your network and AWS | Quick to set up, lower cost, performance depends on the internet |
| **AWS Direct Connect** | A dedicated private network connection from your site or a colocation facility to AWS | Consistent bandwidth and latency, large data volumes, traffic off the public internet |
| **AWS Client VPN** | A managed VPN for individual users on laptops | Staff working remotely who need private resources |

Many companies combine them: Direct Connect as the main path and Site-to-Site VPN as a backup. Direct Connect takes longer to set up, because a physical connection must be provisioned.

## How it works in practice

The team lead answers the first ticket with a CloudFormation template for the network. A shortened version:

```text
AWSTemplateFormatVersion: "2010-09-09"
Description: Test network for the inventory app
Parameters:
  EnvName:
    Type: String
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
      Tags:
        - Key: env
          Value: !Ref EnvName
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

Every subnet now exists for a reason that is written down. Deploying it is one command:

```text
aws cloudformation deploy --template-file network.yaml --stack-name inventory-test --parameter-overrides EnvName=test
```

The same command with another stack name and parameter builds a second, identical environment. The two-week rebuild becomes a few minutes.

### Choosing the warehouse connection

```text
Requirement                         VPN     Direct Connect
Live in two weeks                   yes     no (circuit lead time)
Steady latency at peak hours        no      yes
Traffic off the public internet     no      yes
Cost                                lower   higher
```

The decision: start with Site-to-Site VPN now so the warehouses improve at once, order Direct Connect for the main warehouse, and keep the VPN as backup when the circuit is live.

### Keeping operations repeatable

The team also moves routine tasks out of the console. Patching runs from AWS Systems Manager on a schedule, and the change log is the template history in git.

## Common pitfalls

- **Building production by hand in the console.** It works once, but nobody can rebuild it the same way. Use CloudFormation for anything you will need again.
- **Mixing deployment models and service models.** Cloud, hybrid and on-premises are deployment models. IaaS, PaaS and SaaS are service models.
- **Thinking Direct Connect is encrypted by default.** It is private and dedicated; teams add encryption, for example a VPN over it, when they need it.
- **Choosing Direct Connect when the deadline is next week.** It needs a physical circuit; VPN is faster to deploy.
- **Forgetting that the console, CLI and SDKs use the same APIs.** Permissions apply the same way whatever the tool.

## Exam focus

- Pick the console, CLI, SDK or infrastructure as code for a described task.
- Tell one-time operations from repeatable processes and favor automation for the latter.
- Identify cloud, hybrid and on-premises deployment models.
- Compare Site-to-Site VPN, Direct Connect and Client VPN by speed to deploy, consistency and use case.
- Recognize CloudFormation templates and stacks as the AWS service for infrastructure as code.

## Summary

- The console, CLI, CloudShell and SDKs all call the same AWS APIs.
- Repeatable work belongs in scripts or infrastructure as code, not in manual clicks.
- CloudFormation builds stacks from templates; deleting the stack removes the resources.
- Cloud, hybrid and on-premises are the three deployment models; hybrid is common for established companies.
- Site-to-Site VPN is fast and runs over the internet; Direct Connect is a dedicated private link.
