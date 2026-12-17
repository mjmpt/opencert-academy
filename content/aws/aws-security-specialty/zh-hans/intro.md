---
exam: aws-security-specialty
lang: zh-hans
domain_names:
  awsscs-detect: "检测"
  awsscs-incident: "事件响应"
  awsscs-infra: "基础设施安全"
  awsscs-iam: "身份与访问管理"
  awsscs-data: "数据保护"
  awsscs-governance: "安全基础与治理"
level: 专业级
summary: 规划并运行 AWS 安全控制，涵盖检测、事件响应、基础设施、身份、数据保护和治理。
audience: 准备参加 AWS Certified Security Specialty (SCS-C03) 考试的安全工程师和云管理员。
goal: 选择、实施并排查六个考试领域中的 AWS 安全控制，涵盖从监控和响应到基础设施、身份、数据保护及治理的各项内容。
topics:
- 跨账户和区域的检测、日志记录、监控和告警
- 事件响应规划、测试、调查、遏制和恢复
- 边缘服务、计算工作负载和网络的基础设施安全
- 身份验证、授权、临时凭证和最小权限
- 加密、数据完整性、保留、备份、密钥和密钥管理
- 集中式账户治理、安全部署和合规性评估
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Design and implement monitoring and alerting solutions
- url: https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_findings_eventbridge.html
  title: Processing GuardDuty findings with Amazon EventBridge
  checked: '2026-12-13'
  expect:
  - GuardDuty automatically publishes (sends) findings as events to Amazon EventBridge
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain2.html
  title: 'Content Domain 2: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design and test an incident response plan
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain3.html
  title: 'Content Domain 3: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design, implement, and troubleshoot security controls for network edge services
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain4.html
  title: 'Content Domain 4: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design, implement, and troubleshoot authentication strategies
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain5.html
  title: 'Content Domain 5: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Design and implement controls for data in transit
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: 'Content Domain 6: AWS Certified Security Specialty'
  checked: '2026-12-13'
  expect:
  - Develop a strategy to centrally deploy and manage AWS accounts
---

本课程遵循 AWS Certified Security Specialty SCS-C03 的完整考试大纲。课程涵盖检测和日志记录、事件响应、基础设施安全、身份和访问管理、数据保护、安全基础和治理。课程将官方任务与运维决策联系起来，例如验证遥测数据、遏制受影响的工作负载、选择访问控制、保护密钥和机密，以及评估资源合规性。

使用练习题，将这些决策应用于账户、工作负载和事件场景。查阅所引用的 AWS 文档，了解服务行为和限制；在将更改应用于生产环境之前，先在非生产环境中进行验证。
