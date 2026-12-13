---
id: cka-l-5.3
exam: cka
lang: zh-hans
title: "使用 metrics 与 top 监控资源用量"
summary: "通过 metrics server、kubectl top 和 describe 中的已分配资源信息监控节点及 Pod 用量。"
---

## 场景

用户反映系统变慢，但没人能判断原因是 CPU 饱和、内存增长，还是某个 Pod 独占资源。管理员通过 kubectl top nodes 和 pods 获取 metrics，并结合 requests 和 limits 分析，最终发现一个 Pod 的用量达到其 request 的四倍。资源监控是明确的排障考点，包括 metrics server 的运行情况。

## 需要了解的内容

### Metrics server 提供资源 metrics

Metrics server 会将 kubelet 汇总数据聚合到 metrics.k8s.io API，为 kubectl top 和 HPA 利用率指标提供数据。它会定期抓取 kubelet，因此数值可能滞后几秒到一分钟。若 metrics 不可用，top 命令会报错。通常在 kube-system 中 apply 标准 manifest 安装，并设置抓取 kubelet 所需的 TLS 参数。场景中，管理员先确认 metrics server Pod 为 Ready，再信任 top 输出。资源监控首先要确认数据链路存在，并了解其新鲜度限制。

Top 数据的新鲜度取决于 metrics 链路。先检查链路状态。

### Kubectl top 可快速排列资源消耗者

kubectl top nodes 会按节点 CPU 和内存相对于容量的用量排列节点。kubectl top pods -n namespace 可排列 Pod 用量，并通过 --sort-by 按命名空间中的指标排序。场景中管理员对 production 命名空间排序，发现一个噪声 Pod 长期超过自身 requests。与 requests 比较可发现资源竞争风险；与 limits 比较则能发现节流或被终止的风险。结合 top 输出和节点 describe 中的已分配资源信息，可以同时查看需求和预留情况。考试会检查 top 的读数和资源字段解释。

先排序，再结合 requests 解读，最后采取行动。

### Describe 中的已分配资源显示预留量

kubectl describe node 的末尾会列出 Pod 的 requests 和 limits 总和，并与节点 allocatable 对比。即使当前用量平稳，也能据此发现超额分配风险。调度课程中的 ResourceQuota 和 LimitRange 知识，在这里也会用于诊断。管理员在压力事件发生前发现节点预留量已经超过合理水平。监控需要将实时用量与预留容量结合起来，它们是观察同一组节点的两种风险视角。

用量代表当前消耗。预留量预示未来压力。两者都要看。

### 监控结论应推动有针对性的操作

对于噪声 Pod，应根据实际情况调整 requests 或 CPU limits。节点饱和时，应决定增加容量还是重新调度。内存持续增长可能意味着内存泄漏，需要检查日志和 heap profile。场景中管理员根据测量结果调整噪声 Pod 的 requests，并观察 top 数值相对于新预留量恢复正常。只监控不行动等于收集无用信息。CKA 任务会模拟资源用量状态，要求识别消耗最多的对象并修正资源设置，最终根据集群状态评分。

发现必须落实到 requests、limits 或调度位置的调整上。否则，监控只是装饰。

验证时，应通过第二条命令重新读取集群状态，而不是只凭记忆判断刚才执行的 apply。对于原因不明的变慢，使用 kubectl get 和 kubectl describe 查看对象，再检查评分所需字段：image、replicas、就绪数量、endpoints、binding 或 condition。观察 rollout 和 readiness 直到状态收敛，不要假设 API 接受请求就代表集群已经收敛，因为控制器会异步协调，考试环境也会等待就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC，或选择了错误 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见状态才是有效证据，评分器模拟的是修复后的实际行为。应把原因不明的变慢当作收敛问题，而不是单条命令的问题：API server 接受清单只是起点，控制器、kubelet 和云集成组件都需要分别完成协调，期望状态才会成为可观察行为。按对象类型设计第二来源验证。Deployment 通过 ReplicaSet 数量和 rollout 状态收敛。Service 要用 DNS 查询和 EndpointSlice 验证，不能只看 Service YAML。存储 claim 要检查 Bound 状态，并依次确认 Pod 挂载成功。Node 要检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果两个来源结果不一致，应以控制器可见的运行时状态为准，并在产生错误视图的配置源处修复。把命令输出和时间戳写入工单，让同事无需听你讲解也能复现检查，然后再宣布完成。这样可以将偶然成功的 apply 变成有依据的运维操作；在限时性能考试中，也能避免代价最高的失误：上一项任务始终没有收敛，你却已经转去做下一项。时间紧迫时，先运行最快的只读验证，再观察较慢的收敛过程，这样即使时钟迫使你重新分配精力，也能先保存已取得的证据。

## 实际操作

根据实时用量排名找出并修正资源消耗最大的工作负载。

1. 使用 kubectl top nodes 确认 metrics server 健康。
2. 按 CPU 和内存对 production 命名空间中的 Pod 排序。
3. 将资源消耗最大的对象与其 requests 和 limits 比较。
4. 调整噪声 Pod 的资源设置，并观察调度是否重新评估。
5. 确认节点已分配的预留量恢复到合理水平。

```bash
kubectl top nodes
kubectl top pods -n production --sort-by=cpu
kubectl top pods -n production --sort-by=memory
kubectl describe node node2 | grep -A8 "Allocated resources"
```

先通过节点排名了解整个节点组的饱和情况，再判断具体 Pod。排序后的 Pod 列表可直接指出资源消耗最大的对象。describe 中的已分配资源能显示各节点的预留压力，帮助预判当前用量之外的调度问题。调整资源设置后，预留量会更贴近实测用量，监控闭环也以评分器可观察的状态变更收尾。

| 视图 | 可回答的问题 | 盲点 |
|---|---|---|
| top nodes | 节点组饱和度排名 | 单个工作负载的原因 |
| top pods | 资源消耗者排名 | 预留量总和 |
| describe allocated | 预留量与 allocatable 的对比 | 实时用量峰值 |
| HPA metrics | 扩缩容输入 | 历史趋势 |

## 常见错误

- **相信过时的 top 输出。** 数据链路滞后会误导对峰值的判断。检查数据新鲜度。
- **仅凭单次采样调整规格。** 峰值会造成偏差。应使用持续读数。
- **忽略预留量。** 当前用量平稳也可能隐藏超额分配。查看 describe 输出末尾。
- **监控后不采取行动。** 排名结果必须推动规格调整。根据发现调整资源。
- **把 Pod 噪声归咎于节点。** 排名能定位资源消耗者。先修正工作负载。

## 考试重点

- 使用 metrics server 和 kubectl top 视图。
- 按资源用量排列节点和 Pod。
- 将用量与 requests 和 limits 对照解读。
- 根据测量结果调整工作负载规格。

## 小结

- 优先调查原因不明的变慢：变更前读取当前集群状态。
- **Metrics server 提供资源 metrics：** Metrics server 会将 kubelet 汇总数据聚合到 metrics API。
- **Kubectl top 可快速排列资源消耗者：** kubectl top nodes 会按节点 CPU 和内存相对于容量的用量排列节点。
- **Describe 中的已分配资源显示预留量：** kubectl describe node 末尾会列出 Pod 的 requests 和 limits 总和，并与节点 allocatable 对比，即使当前用量平稳也能发现超额分配风险。
- **监控结论应推动有针对性的操作：** 根据需要调整噪声 Pod 的 requests 或 CPU limits。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不能只凭 apply 成功判断。
