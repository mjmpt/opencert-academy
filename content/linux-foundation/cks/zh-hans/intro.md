---
exam: cks
lang: zh-hans
domain_names:
  cks-1: "集群设置"
  cks-2: "集群加固"
  cks-3: "系统加固"
  cks-4: "减少微服务漏洞"
  cks-5: "供应链安全"
  cks-6: "监控、日志记录与运行时安全"
level: 专家级
summary: 学习如何保护 Kubernetes，涵盖集群设置和主机加固、工作负载保护、制品验证以及运行时调查。
audience: 准备参加 CKS 考试的 Kubernetes 管理员，能够使用 kubectl 并了解 Pod 网络。
goal: 配置并验证控制措施，减少对 Kubernetes 工作负载和基础设施的未授权访问。
topics:
- 通过 NetworkPolicy、CIS 审查、Ingress TLS、元数据保护和已验证的平台二进制文件来保护集群设置
- 通过范围受限的 RBAC、专用服务账户、API 控制和安全升级来加固集群访问
- 通过最小权限、出口控制、AppArmor 和 seccomp 来减少节点和工作负载的暴露
- 通过 Pod 安全标准、Secret 控制、租户隔离和加密的 Pod 流量来保护工作负载
- 通过更小的镜像、SBOM、可信注册表、签名和静态分析来保护软件供应链
- 通过 Falco、持久日志、审计记录和事件证据来检测和调查运行时行为
sources:
- url: https://training.linuxfoundation.org/certification/certified-kubernetes-security-specialist/
  title: CKS domains and competencies
  checked: '2026-12-13'
  expect:
  - Domains & Competencies
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - NetworkPolicies are an application-centric construct
---

Kubernetes 安全审查涵盖集群、主机、工作负载、软件供应链和运行时运维。本课程遵循 CKS 的全部六个领域，从网络边界、CIS 审查、Ingress TLS、元数据保护和已验证的二进制文件，到访问控制、节点加固、Pod 安全、Secrets、租户隔离和加密流量。课程还涵盖更小且经过验证的制品、软件清单、工作负载分析、运行时检测、审计日志和事件调查。

配置练习请使用一次性集群或经批准的测试环境。将每项控制措施与有文档记录的要求关联起来，验证预期行为及其失效模式，并保留支持维护和事件响应的证据。课程内容对应已发布的 CKS 考试目标，并使用 Kubernetes、Linux Foundation 和相关工具的公开文档。
