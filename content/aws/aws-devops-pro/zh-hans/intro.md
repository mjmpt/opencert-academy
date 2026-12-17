---
exam: aws-devops-pro
lang: zh-hans
domain_names:
  awsdop-1: "SDLC 自动化"
  awsdop-2: "配置管理与 IaC"
  awsdop-3: "弹性云解决方案"
  awsdop-4: "监控与日志记录"
  awsdop-5: "事件与事故响应"
  awsdop-6: "安全与合规"
level: 专业级
summary: 准备好设计和运维安全、可靠且可观测的 AWS 交付系统，覆盖 DOP-C02 的全部考试范围。
audience: 面向准备参加 AWS Certified DevOps Engineer Professional 认证考试的工程师和管理员，涵盖交付、基础设施、弹性、运维、事件响应和安全。
goal: 为软件交付、基础设施自动化、弹性系统、监控、事件响应和安全治理选择 AWS 服务与运维控制措施。
topics:
- CI/CD 流水线、自动化测试、构件管理和部署策略
- 基础设施即代码、配置管理、账户治理和资源组自动化
- 高可用性、扩展、备份、恢复、监控、日志记录和故障排查
- 事件驱动的事件响应、身份管理、安全控制和审计证据
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'Content Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - Implement CI/CD pipelines
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/pipeline-types.html
  title: Pipeline types
  checked: '2026-12-13'
  expect:
  - V2 type pipelines have the same structure as a V1 type
---

一次失败的发布导致一个 AWS 区域仍在运行旧版本构建。首先沿着流水线追踪提交，检查每个账户中部署的构件，以及授权部署的角色。然后使用指标、日志和部署事件，决定是回滚还是继续。

本课程将围绕 DOP-C02 考试领域讲解这项工作。你将比较部署策略、管理基础设施即代码、规划故障应对并自动化事件响应。每个步骤都要检查权限和审计记录。在沙盒中练习变更，然后再将其应用到生产环境。
