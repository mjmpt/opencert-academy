---
id: clf-l-3.1
exam: clf-c02
lang: zh-hans
title: "在 AWS 上部署与运营的方式：控制台、CLI、SDK、CloudFormation 与网络连接"
summary: "人员与程序如何访问 AWS、为何基础设施即代码胜过一次性点击、云端、混合与本地部署模型，以及将站点连接到 AWS 的选项。"
---

## 场景

一家物流公司最初通过在控制台中手动点击搭建了首个 AWS 环境。六个月后，没人说得清第三个子网为何存在，而且在一次误操作后重建测试环境耗时两周。此外，各仓库需要一条私密且稳定的链路连接到 AWS 以访问库存系统，而目前该系统走公共互联网，在业务高峰期经常中断。团队负责人在同一个迭代中收到了两张工单：“让环境可重复构建”以及“确定仓库连接到 AWS 的方式”。

## 核心知识

### 访问 AWS 的方式

使用 AWS 的每一种方式最终都会落到同一个地方：调用 AWS API。不同工具的区别在于使用者是谁，以及结果的可重复性如何。

| 方式 | 含义 | 最适用于 |
|---|---|---|
| **AWS Management Console** | 浏览器中的 Web 界面 | 学习、一次性任务、仪表板、可视化检查 |
| **AWS Console Mobile Application** | 手机应用 | 随时随地查看告警和资源状态 |
| **AWS CLI** | 适用于 Windows、macOS 和 Linux 的命令行工具 | 终端中的脚本和可重复命令 |
| **AWS CloudShell** | 已自动登录 CLI 的浏览器内置 Shell | 无需安装任何软件即可快速运行命令 |
| **AWS SDKs** | 适用于 Python、Java、JavaScript、.NET、Go 等语言的开发库 | 从代码中调用 AWS 的应用程序 |
| **基础设施即代码（IaC）** | 描述资源的模板或代码 | 受版本控制的可重复环境 |

### 一次性操作与可重复流程

考试要求您区分这两类操作。查看账单或检查告警这类一次性任务适合用控制台完成。凡是需要重复执行的操作（例如构建环境或为 50 台服务器打补丁），都应编写脚本或用代码描述。可重复流程能够减少人为错误、使变更可审查，并支持快速重建。

### 使用 AWS CloudFormation 实现基础设施即代码

**AWS CloudFormation** 允许您用 YAML 或 JSON 创建**模板（template）**来描述所需的 AWS 资源。CloudFormation 将其作为一个**堆栈（stack）**按正确顺序创建，并自动处理依赖关系。更新模板和堆栈即可变更资源；删除堆栈即可移除所有资源。同一份模板可以构建出完全一致的测试环境和生产环境，且每次变更都经过代码审查。**Change sets** 会在应用更新之前展示将要发生的变更。**AWS Cloud Development Kit (AWS CDK)** 允许开发人员使用编程语言编写相同的基础设施，并生成 CloudFormation 模板。

### 部署模型

AWS 概述白皮书介绍了三种云部署模型：

| 模型 | 含义 | 示例 |
|---|---|---|
| **云端（Cloud）** | 应用程序的所有部分均在云中运行 | 完全基于 AWS 服务构建的新初创应用 |
| **混合（Hybrid）** | 云资源与现有本地系统相连 | 本地仓库与 AWS 上的库存应用协同运行 |
| **本地部署（私有云）** | 资源运行在您自己的数据中心，使用虚拟化与管理工具 | 因监管禁止使用公有云而自建的私有云 |

混合部署是成熟企业最常见的模型，因为很少有企业能一次性迁移全部系统。请勿将这些部署模型与服务模型（IaaS、PaaS、SaaS）混淆，后者描述的是提供商托管的程度。

### 网络连接选项

| 选项 | 含义 | 何时选择 |
|---|---|---|
| **AWS Site-to-Site VPN** | 通过互联网在您的网络与 AWS 之间建立加密 IPsec 隧道 | 部署快速、成本较低，性能受互联网影响 |
| **AWS Direct Connect** | 从您的站点或主机托管设施连接到 AWS 的专用私有网络链路 | 带宽与延迟稳定、数据量大、流量不走公共互联网 |
| **AWS Client VPN** | 面向个人笔记本电脑用户的托管 VPN | 需要访问私有资源的远程办公员工 |

许多企业会将两者结合：以 Direct Connect 作为主路径，以 Site-to-Site VPN 作为备份。Direct Connect 部署周期更长，因为需要开通物理电路。

## 实践运作方式

团队负责人用一份网络 CloudFormation 模板回应第一张工单。精简版示例如下：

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

现在每个子网的存在都有书面依据。部署只需一条命令：

```text
aws cloudformation deploy --template-file network.yaml --stack-name inventory-test --parameter-overrides EnvName=test
```

只需更换堆栈名称和参数，同一条命令就能构建第二套完全相同的环境。原本耗时两周的重建缩短至几分钟。

### 选择仓库连接方案

```text
Requirement                         VPN     Direct Connect
Live in two weeks                   yes     no (circuit lead time)
Steady latency at peak hours        no      yes
Traffic off the public internet     no      yes
Cost                                lower   higher
```

最终决策：立即启用 Site-to-Site VPN 以迅速改善仓库连接，同时为主仓库订购 Direct Connect，待专线开通后保留 VPN 作为备份。

### 保持运维操作的可重复性

团队还将日常运维移出控制台。补丁管理通过 AWS Systems Manager 按计划自动运行，变更记录即保存在 git 中的模板提交历史。

## 常见误区

- **在控制台中手动搭建生产环境。** 这样只能搭建一次，没人能以完全相同的方式重建。凡是需要复用的环境都应使用 CloudFormation。
- **混淆部署模型与服务模型。** 云端、混合和本地部署属于部署模型。IaaS、PaaS 和 SaaS 属于服务模型。
- **以为 Direct Connect 默认加密。** 它是专用私有链路；若需加密，团队通常会叠加其他加密方式（例如在专线上运行 VPN）。
- **在截止日期只有一周时选择 Direct Connect。** 它需要开通物理专线；VPN 部署更快。
- **忘记控制台、CLI 和 SDK 调用的是同一套 API。** 无论使用哪种工具，权限控制规则完全一致。

## 考试重点

- 根据场景描述选择控制台、CLI、SDK 或基础设施即代码。
- 区分一次性操作与可重复流程，并对后者优先采用自动化。
- 识别云端、混合和本地部署模型。
- 从部署速度、稳定性和适用场景对比 Site-to-Site VPN、Direct Connect 与 Client VPN。
- 识别 CloudFormation 模板和堆栈是 AWS 的基础设施即代码服务。

## 总结

- 控制台、CLI、CloudShell 和 SDK 最终都调用相同的 AWS API。
- 可重复工作应纳入脚本或基础设施即代码，而非手动点击。
- CloudFormation 根据模板构建堆栈；删除堆栈即可移除全部资源。
- 云端、混合和本地部署是三种部署模型；混合模式在成熟企业中最为常见。
- Site-to-Site VPN 部署快但走互联网；Direct Connect 是专用私有链路。
