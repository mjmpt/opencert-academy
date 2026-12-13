---
id: cka-l-3.6
exam: cka
lang: zh-hans
title: "CoreDNS：集群名称解析服务"
summary: "运行 CoreDNS、检查配置并排查 Service DNS 解析故障。"
---

## 场景

Pod 突然无法解析任何 Service 名称，但外部域名仍能解析。CoreDNS Pod 在一次配置修改后进入 CrashLoop。管理员检查 CoreDNS ConfigMap，修复错误的 server block，并观察整个集群的名称解析恢复。CoreDNS 是 CKA 的指定能力目标，因为 DNS 故障会表现为应用中断。

## 需要了解的内容

### CoreDNS 提供集群发现记录

CoreDNS 在 kube-system 中以 Deployment 运行，并通过 kube-dns Service 暴露。它会监视 Kubernetes API 对象，并在 cluster.local 下提供 Service、endpoint、headless per-pod 名称和命名空间记录。外部名称会按配置转发到上游。Pod 的 resolv.conf 模板会指向集群 DNS IP，ndots 和 search domain 影响短名称解析。场景中的错误 Corefile 修改就是此次中断的起因。DNS 是集群关键基础设施，平时看似后台配套，故障时影响面却很大。

CoreDNS 是服务发现基础设施。应按 production 配置管理它的文件。

### 记录会根据 Service 和 endpoint 状态更新

Service DNS 答案会根据 Service 和 endpoint 对象持续更新，因此 selector 或 readiness 变化通常不需要重启 DNS。NXDOMAIN 表示名称或命名空间不存在。NODATA 或空答案表示该名称存在，但没有匹配记录，例如缺少端口记录或 headless 记录。SERVFAIL 表示上游解析失败或内部解析器故障。管理员排查时区分 NXDOMAIN 和超时，因为原因完全不同：一个可能是 Service 不存在，另一个可能是解析器不可用。

NXDOMAIN、空答案和 SERVFAIL 是不同故障，应准确说明。

### 配置保存在 Corefile ConfigMap 中

coredns ConfigMap 保存 Corefile server block，其中可配置 kubernetes zone、forward upstream、cache、health、reload 和 metrics 等插件。更新 ConfigMap 后，可由 reload 插件载入新配置，或按版本行为滚动重启 Pod。语法错误会导致 Pod CrashLoop，日志会指出解析失败。场景中的错误修改破坏了 server block 大括号，一分钟内即可从 Pod 日志看到问题。CoreDNS 配置变更也应遵循 production 变更流程。

Corefile 语法错误会导致 DNS Pod CrashLoop。日志会指出解析失败。

### 从客户端开始逐层排查

先在受影响 Pod 中使用 nslookup 或 dig 查询 FQDN，再直接对 CoreDNS Service IP 执行 dig，接着检查 CoreDNS Pod、日志和 Corefile。主机 resolv.conf 问题与集群 DNS 故障的范围不同。管理员对比节点上的正常解析和 Pod 内解析，缩小故障范围。考试可能会模拟 DNS 中断，要求按此顺序排查。CoreDNS metrics 和 health endpoint 也可用于判断恢复情况。

按 Pod、Service IP、Pod 状态、日志、Corefile 顺序逐层检查。每一层都能缩小范围。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。修复集群 DNS 故障后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把集群范围 DNS 故障修复视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

修复 CoreDNS 配置，并从 Pod 验证名称解析。

1. 从应用 Pod 用 nslookup 重现故障。
2. 检查 CoreDNS Pod、日志和 coredns ConfigMap 中的 Corefile。
3. 经审查后修复语法错误。
4. 重新加载或滚动更新 CoreDNS，并等待 Pod Ready。
5. 从 Pod 验证 Service FQDN 和外部域名转发。

```bash
kubectl exec deploy/api -n production -- nslookup api.production.svc.cluster.local
kubectl get pods -n kube-system | grep coredns
kubectl logs -n kube-system -l k8s-app=kube-dns --tail=30
kubectl get configmap coredns -n kube-system -o yaml | head -60
```

客户端 nslookup 会在应用层重现用户可见故障。检查 CoreDNS Pod 状态和日志，可将 CrashLoop 定位到配置解析错误。修改前查看 ConfigMap 中错误的 Corefile server block。恢复后用相同客户端查询再测一次，验证实际结果，而不是只期待重启生效。

| 症状 | 故障层 | 操作 |
|---|---|---|
| Service FQDN 返回 NXDOMAIN | 对象不存在 | 检查 Service 和命名空间名称 |
| 所有查询超时 | Resolver 故障 | 检查 CoreDNS Pod 和日志 |
| 仅外部名称失败 | Forward 插件或上游 | 检查 Corefile forward block |
| 仅短名称失败 | Search domain | 检查 Pod resolv.conf 模板 |

## 常见错误

- **不备份就修改 CoreDNS。** 错误 server block 会使 DNS 中断。保存可用 Corefile。
- **盲目重启 CoreDNS。** 语法错误不会因重启消失。先读日志。
- **NXDOMAIN 时责怪 Service。** 权威返回通常表示对象不存在。先检查名称。
- **忽视 ndots 搜索行为。** 短名称可能被意外扩展。诊断时测试 FQDN。
- **单副本 CoreDNS 修改。** 更新期间没有冗余。保持多个副本健康。

## 考试重点

- 管理 kube-system 中的 CoreDNS Deployment 和 Service。
- 安全读取和修复 Corefile 配置。
- 区分 NXDOMAIN、空答案和 SERVFAIL。
- 从 Pod 开始逐层排查解析问题。

## 小结

- 修复集群 DNS 故障前，先读取当前集群状态，再做变更。
- **CoreDNS 提供集群发现记录：** CoreDNS 在 kube-system 中以 Deployment 运行，并通过 kube-dns Service 暴露。
- **记录会根据 Service 和 endpoint 状态更新：** Service DNS 答案会随 Service 和 endpoint 对象变化，不需手动重启 DNS。
- **配置保存在 Corefile ConfigMap 中：** coredns ConfigMap 保存包含 kubernetes zone、forward、cache、health、reload 和 metrics 等插件的 Corefile。
- **从客户端开始逐层排查：** 先从 Pod 查询 FQDN，再查询 CoreDNS Service IP，最后检查 Pod、日志和 Corefile。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
