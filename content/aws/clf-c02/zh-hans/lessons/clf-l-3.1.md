---
id: clf-l-3.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.1]
lang: zh-hans
title: "在 AWS 上部署与运维的方式：控制台、CLI、SDK、CloudFormation 与连接方案"
summary: "人员与程序如何访问 AWS、为何基础设施即代码优于手动点击、云端/混合/本地三种部署模型以及将站点连接到 AWS 的网络选项。"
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
:::brief 冲刺优先级：可重复构建与仓库网络连接
一家物流公司在控制台手动点击搭建了首个 AWS 环境；半年后没人知道第三个子网为何存在，重建测试环境花了两周。与此同时，各仓库需要稳定的私有链路连接到 AWS 库存系统，因为公网抖动影响了高峰拣货。解决这两个工单需要引入**基础设施即代码（AWS CloudFormation）**，并在 **AWS Site-to-Site VPN** 与 **AWS Direct Connect** 之间做出清晰选择。
:::

## 与 AWS API 交互的方式

控制台、CLI 和 SDK 都会向 AWS API 发送经过身份验证的请求，授权取决于当前主体与 API 操作。CloudFormation 在操作堆栈资源时也可使用配置好的服务角色。

| 访问工具 | 交互界面 | 最佳适用场景 |
|---|---|---|
| **AWS Management Console** | 浏览器图形界面（另含 **AWS Console Mobile App** 供值班检查） | 学习、探索、仪表板、一次性可视化检查 |
| **AWS CLI** 与 **AWS CloudShell** | 命令行工具（`aws ...`）；**CloudShell** 在浏览器内预认证运行，零本地安装 | 可重复的管理脚本与快速终端任务 |
| **AWS SDKs** | 多语言开发库（Python、Java、JS、Go、.NET） | 在应用代码中直接调用 AWS 服务 |
| **AWS CloudFormation** 与 **AWS CDK** | 声明式 YAML/JSON **模板**以 **stack** 部署（含 **Change Sets** 预览更新）；**CDK** 用常见编程语言生成模板 | 用于测试和生产的可重复、版本受控的**基础设施即代码（IaC）** |

**一次性操作**可选用控制台；**可重复流程**请优先使用 CLI 脚本、**AWS Systems Manager** 或 **CloudFormation**，确保环境一致且可审计。

## 在 AWS CloudShell 中读取身份与受限清单

AWS CloudShell 是从已登录控制台启动的浏览器托管 shell，它会转发控制台会话凭证给 AWS CLI，无需把长期密钥复制到终端。CloudShell 具有 Region 属性，`AWS_REGION` 设置默认 Region，而 `--region` 可在单条命令中覆盖默认值。

本练习保持只读：先用 STS 核对账号是否为 `111122223333` 且角色包含 `TrainingReadOnly`，若不符请立即停止；切勿尝试切换其他配置文件、Region 或角色来强行匹配。验证通过后，再带显式 `eu-west-1` 和 `Environment=training` 标签过滤器调用 `describe-instances`。JMESPath 会将返回的预订缩减为实例 ID、状态和可用区。模拟返回的一台实例处于 `stopped` 状态。请注意已停止并不意味着零费用，关联的 EBS 存储及其他保留资源仍可能产生费用，而普通已停止实例通常仅停止计算费用。遇到空列表时不要删掉过滤条件去扩大读取范围：在 fixture 中，将标签改为 `production` 刻意返回 `[]`，正确的做法是如实报告未找到匹配记录。

CloudShell 的主目录存储按 Region 隔离且容量有限，同一主目录不会随您切换到其他 Region。临时位置会在会话结束时被回收。请将需要保留的文件保存在受支持的主目录中，不要把临时文件当作持久证据，也切勿在课程输出中保存凭据。CloudShell 的可用性同样不能替代账号访问控制：AWS 仍会基于当前主体与策略授权每一次 API 请求。身份查询成功并不证明后续 EC2 查询一定获批；如果清单调用被拒绝，请保留错误信息并请沙箱负责人检查角色权限，切勿在基础练习中自行提权。

```oca-lab
{
  "id": "clf-l-3-1-awscli-terminal",
  "type": "terminal",
  "title": "在 AWS CloudShell 中检查只读训练账号",
  "prompt": "先确认训练账号与角色。仅在此之后再检查 eu-west-1 中带 training 标签的实例。若身份异常请立即停止。",
  "trademark": "基于 AWS 文档的本地说明性 AWS CLI fixture。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 Amazon Web Services 无关，亦未获其背书。",
  "promptText": "cloudshell$",
  "hostTitle": "AWS CloudShell 只读检查",
  "envBadge": "本地 AWS CLI fixture",
  "welcome": "训练沙箱：预期账号 111122223333 与角色 TrainingReadOnly。此 fixture 本地运行，不发送任何 AWS 请求。",
  "helpText": "任务 1 为身份核对。任务 2 为清单查询，仅在精确匹配的受限命令通过后返回模拟输出。带 production 标签的命令为可选负向验证。",
  "commands": {
    "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]",
    "aws ec2 describe-instances --region eu-west-2 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]"
  },
  "tasks": [
    {
      "id": "identity",
      "prompt": "任务 1：运行精确的身份查询命令，确认账号为 111122223333 且 ARN 包含 assumed-role/TrainingReadOnly/。任一检查失败请立即停止。",
      "hint": "aws sts get-caller-identity --query '{Account:Account,Arn:Arn}' --output json",
      "accept": [
        "^aws sts get-caller-identity --query '\\{Account:Account,Arn:Arn\\}' --output json$"
      ],
      "output": "{\n  \"Account\": \"111122223333\",\n  \"Arn\": \"arn:aws:sts::111122223333:assumed-role/TrainingReadOnly/student\"\n}",
      "success": "身份与训练账号及只读角色匹配，清单任务现已解锁。",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances",
          "why": "请先运行并验证 STS 身份检查，再请求任何 EC2 清单。"
        },
        {
          "match": "^aws sts get-caller-identity",
          "why": "请保持精确的 Account 与 Arn 查询及 JSON 输出格式，以便核对两个身份字段。"
        }
      ]
    },
    {
      "id": "inventory",
      "prompt": "任务 2：确认身份后，仅列出 eu-west-1 中带 training 标签的实例并返回指定的三个字段。",
      "hint": "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json",
      "accept": [
        "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations\\[\\]\\.Instances\\[\\]\\.\\{InstanceId:InstanceId,State:State\\.Name,AZ:Placement\\.AvailabilityZone\\}' --output json$"
      ],
      "output": "[\n  {\n    \"InstanceId\": \"i-0123456789abcdef0\",\n    \"State\": \"stopped\",\n    \"AZ\": \"eu-west-1a\"\n  }\n]",
      "success": "精确的受限读取返回了一台位于 eu-west-1a 的已停止训练实例。describe 操作仅读取状态，不会启动或修改实例。",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances --region eu-west-2",
          "why": "本工单限定在 eu-west-1。eu-west-2 的空响应是刻意设计的负向验证，不代表任务完成。"
        },
        {
          "match": "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production'",
          "why": "此可选的 production 标签负向验证返回空列表，不是训练清单任务的必做步骤。"
        },
        {
          "match": "^aws ec2 describe-instances",
          "why": "请保持提示中的精确 Region、Environment=training 过滤器、三字段查询和 JSON 输出。"
        }
      ]
    }
  ]
}
```

## 交互实验：补全声明式 CloudFormation YAML 模板

本练习改编自官方 [CloudFormation IPv4 子网示例](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html#aws-resource-ec2-subnet--examples)。请补全 `network.yaml`，将 `AppSubnetA` 关联到逻辑 ID `Vpc`，在 `10.20.0.0/16` 范围内选用 `10.20.1.0/24` 并部署到 `eu-west-1a`。本页面仅在本地检查模板结构，不发送任何部署请求。

```oca-lab
{
  "id": "clf-l-3-1-cfn-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "network.yaml",
  "title": "补全并验证 CloudFormation VPC 与子网",
  "prompt": "补全 network.yaml，使 Resources 包含 Vpc 与 AppSubnetA 两个资源。子网必须使用 Type AWS::EC2::Subnet、Properties 代码块、VpcId: !Ref Vpc、CidrBlock 10.20.1.0/24 与 AvailabilityZone eu-west-1a。请勿用注释代替 YAML 属性。",
  "trademark": "模拟 AWS CloudFormation 基础设施即代码练习。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 Amazon Web Services 无关，亦未获其背书。",
  "starter": "AWSTemplateFormatVersion: \"2010-09-09\"\nDescription: Repeatable inventory network\nResources:\n  Vpc:\n    Type: AWS::EC2::VPC\n    Properties:\n      CidrBlock: 10.20.0.0/16\n  AppSubnetA:\n    Type: AWS::EC2::Subnet\n    Properties:\n      VpcId: TODO\n      CidrBlock: TODO\n      AvailabilityZone: TODO\n",
  "hint": "在 Resources > AppSubnetA 下使用 Type: AWS::EC2::Subnet，并在缩进的 Properties 中填入 VpcId: !Ref Vpc、CidrBlock: 10.20.1.0/24 和 AvailabilityZone: eu-west-1a。",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "请在实际 YAML 映射中替换所有占位符。"
    }
  ],
  "tests": [
    {
      "name": "在 Resources 下将 AppSubnetA 声明为 EC2 子网",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*$",
      "okMsg": "AppSubnetA 是具有所需资源类型的真实资源映射。",
      "failMsg": "请将 AppSubnetA 置于 Resources 下并将 Type 设为 AWS::EC2::Subnet。"
    },
    {
      "name": "将 Vpc 声明为具有指定 CIDR 的 EC2 VPC",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*$",
      "okMsg": "声明的 Vpc 资源具有预期的类型与父网段。",
      "failMsg": "请在引用前于 Resources 下将 Vpc 声明为 AWS::EC2::VPC 且 CidrBlock 为 10.20.0.0/16。"
    },
    {
      "name": "将所需属性置于 AppSubnetA 的 Properties 内",
      "mustMatch": "^  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      VpcId:[ \\t]*!Ref[ \\t]+Vpc[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*(?:10\\.20\\.1\\.0/24|\"10\\.20\\.1\\.0/24\"|'10\\.20\\.1\\.0/24')[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      AvailabilityZone:[ \\t]*(?:eu-west-1a|\"eu-west-1a\"|'eu-west-1a')[ \\t]*$",
      "okMsg": "三个值均正确嵌套在子网的 Properties 映射下。",
      "failMsg": "请保持三个值按要求结构缩进在 AppSubnetA > Properties 下。"
    },
    {
      "name": "引用已声明的 VPC 而非复制物理 ID",
      "mustMatch": "^      VpcId:\\s*!Ref\\s+Vpc\\s*$",
      "okMsg": "!Ref 将子网关联至 VPC 逻辑 ID 并自动建立依赖关系。",
      "failMsg": "请在实际 Properties 映射中使用 VpcId: !Ref Vpc。"
    },
    {
      "name": "在 VPC 范围内使用要求的子网 CIDR",
      "mustMatch": "^      CidrBlock:\\s*[\\\"\\']?10\\.20\\.1\\.0/24[\\\"\\']?\\s*$",
      "okMsg": "10.20.1.0/24 位于已声明的 10.20.0.0/16 VPC 网段内。",
      "failMsg": "请将实际 CidrBlock 属性设为 10.20.1.0/24。"
    },
    {
      "name": "将示例子网固定在 eu-west-1a",
      "mustMatch": "^      AvailabilityZone:\\s*[\\\"\\']?eu-west-1a[\\\"\\']?\\s*$",
      "okMsg": "训练示例已明确放置在 eu-west-1a。",
      "failMsg": "请将实际 AvailabilityZone 属性设为 eu-west-1a。"
    }
  ]
}
```

### 本地验证与已知良好参考

在上传模板前，可使用 `cfn-lint` 根据资源 schema 检查错误。在验证本课的沙箱中，`cfn-lint` 1.64.0 对下方参考模板给出单条预期提示 W3010（因教学目的显式指定了 `eu-west-1a`）：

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

## 先验证模板，再在应用前审查变更集

在获批的 AWS 测试账号中，参考官方 [AWS CLI deploy 示例](https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html)，使用 `--no-execute-changeset` 创建变更集并在应用前先行预览：

```bash
aws cloudformation deploy --template-file network.yaml \
  --stack-name inventory-test --region eu-west-1 --no-execute-changeset
```

堆栈将相关资源作为整体管理。`!Ref Vpc` 会在目标账号解析为真实的 VPC ID，并自动保证先创建 VPC 再创建子网。若变更集提示需要替换在用子网，请先停下来安排迁移窗口。

## 部署模型与混合连接选项

请将**部署模型**（**Cloud、Hybrid、On-premises / Private Cloud**）与**服务模型**（IaaS、PaaS、SaaS）严格区分：
- **Cloud**：所有应用组件原生运行于 AWS。
- **Hybrid**：将现有本地系统（如仓库）与 AWS 工作负载连接。
- **On-premises（Private Cloud）**：使用虚拟化与管理工具部署在自有数据中心内。

| 混合连接选项 | 路径与加密 | 部署速度 | 最佳适用场景 |
|---|---|---|---|
| **AWS Site-to-Site VPN** | 通过公网建立加密 **IPsec** 隧道 | 取决于客户网关准备情况 | 快速连接站点、低成本或作为 Direct Connect 的**备用路径** |
| **AWS Direct Connect** | 连接至 AWS Direct Connect 站点的专用物理链路，可另行叠加加密 | 取决于专线开通周期 | 为重度仓库/数据中心流量提供稳定可预测的带宽与延迟 |
| **AWS Client VPN** | 面向个人笔记本电脑的托管 VPN | 快 | 远程员工安全接入私有 VPC 资源 |

在订购 **Direct Connect** 前，请确认交接站点、合规专线、目标账号以及需互通的网络，并将原有 VPN 保留为备用路径进行双向故障转移测试。

:::predict 先预测再查看：仓库需要在 **48 小时内**建立到 AWS 的私有连接，同时计划在六个月后拥有不经过公网的稳定带宽。本周应上线哪条路径？六个月后应提前订购哪条路径？
本周部署 **AWS Site-to-Site VPN**（基于公网的加密 IPsec 开通迅速），同时为六个月后订购 **AWS Direct Connect**（需要开通专用物理专线），并保留 VPN 作为备用路径。
:::

:::warning 常见部署与连接陷阱
- **认为 AWS Direct Connect 默认加密流量**：Direct Connect 是绕开公网的专用私有电路，并不默认加密；需要加密时请在上方叠加 VPN 或 MACsec。
- **混淆部署模型与服务模型**：Cloud/Hybrid/On-premises 是**部署模型**；IaaS/PaaS/SaaS 是**服务模型**。
- **删除堆栈时忽略资源保留策略**：把删除当作清理手段前，请先检查 `DeletionPolicy` 及特定服务限制。
:::

:::exam-lens CLF-C02 第 3 域（clf-3.1）检查点
- 匹配访问方式：**Console**（一次性可视化）、**CLI/CloudShell**（终端脚本）、**SDKs**（应用代码）、**CloudFormation/CDK**（可重复的 IaC 模板、堆栈和变更集）。
- 区分三种**部署模型**：**Cloud**、**Hybrid** 和 **On-premises（Private Cloud）**。
- 对比 **AWS Site-to-Site VPN**（公网 IPsec、上线快）、**AWS Direct Connect**（专用物理专线、延迟稳定、周期长）和 **AWS Client VPN**（个人远程笔记本）。
:::
