---
exam: istio-ica
lang: zh-hans
domain_names:
  istio-ica-domain-installation: "安装、升级与配置"
  istio-ica-domain-traffic: "流量管理"
  istio-ica-domain-security: "工作负载安全"
  istio-ica-domain-troubleshooting: "故障排除"
level: 助理级
summary: 准备并运行 Istio 网格，涵盖安装、工作负载接入、流量控制、安全、升级和故障排除。
audience: 准备部署、保护和排查 Istio 工作负载的 Kubernetes 管理员和平台工程师。
goal: 在 Istio 生命周期的各个阶段做出安全决策，从安装和工作负载接入到流量策略、安全和诊断。
topics:
- 使用 istioctl 和 Helm 进行安装、配置和升级
- Sidecar 和 ambient 数据平面、接入及工作负载连接
- 入口、请求路由、出口、重试、超时和故障控制
- 工作负载身份、双向 TLS、JWT 身份验证和授权策略
- 遥测、代理配置、控制平面状态和配置分析
sources:
- url: https://docs.linuxfoundation.org/tc-docs/certification/important-instructions-ica
  title: "Linux Foundation ICA candidate instructions"
  checked: 2026-12-13
  expect: ["Istio v1.31"]
- url: https://istio.io/latest/docs/ambient/overview/
  title: Ambient mode overview
  checked: '2026-12-13'
  expect:
  - secure overlay
  - L4 authorization
- url: https://istio.io/latest/docs/concepts/traffic-management/
  title: Traffic management concepts
  checked: '2026-12-13'
  expect:
  - Virtual services
  - Destination rules
- url: https://istio.io/latest/docs/concepts/security/
  title: Security concepts
  checked: '2026-12-13'
  expect:
  - mutual TLS
---

本课程帮助管理员在 Kubernetes 环境中安装和运行 Istio 服务网格。课程从集群上下文、`istioctl` 配置文件、Helm chart 顺序、配置审查和升级规划开始。随后比较 Sidecar 和 ambient 数据平面，并介绍工作负载接入和连接。

流量管理主题包括入口网关、主机和路径路由、子集、加权发布、外部服务、出口网关、重试、超时、断路和受控故障注入。安全课程涵盖工作负载双向 TLS、JWT 请求身份验证和授权策略。最后几个单元使用遥测、`istioctl` 和 Envoy 代理配置来跟踪请求并诊断配置问题。ICA 考试环境使用 Istio v1.31。本课程示例使用 v1.26。应用更改前，请检查所用版本对应的语法。
