---
id: kcn-l-fund-2c
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-2
lang: zh-hans
title: 资源配额、限制范围与管理防护措施
summary: ResourceQuota 限制命名空间的总资源消耗或对象数量。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Working with Kubernetes Objects
  checked: '2026-12-12'
  expect:
  - ResourceQuota
  - LimitRange
  - namespace
- url: https://kubernetes.io/docs/reference/kubectl/quick-reference/
  title: kubectl Quick Reference
  checked: '2026-12-12'
  expect:
  - kubectl describe
  - kubectl get
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
几个团队添加测试工作负载后，研究命名空间已无法再创建 Pod。集群仍有节点，因此首先应确认实际限制来自命名空间配额、单个资源请求，还是节点放置条件。管理员还需要确保修复措施始终限定在已批准的命名空间范围内。
:::

## 需要了解的内容


### 配额限制命名空间的总用量

ResourceQuota 限制命名空间内的资源总消耗或对象数量。根据配置，它可以限制 CPU 和内存的 requests 与 limits、存储请求，或 Pod、Service 等 API 对象的数量。配额作用于命名空间，而不是整个集群。如果创建或更新操作会超出硬性配额，系统就会拒绝该操作。

配额是管理防护措施，不是调度器预留。提高命名空间配额不会增加节点容量。工作负载可能通过配额准入，但仍因没有符合条件且可分配资源充足的节点，或因污点和亲和性规则排除了可用节点，而保持 Pending 状态。反过来，即使节点可用，对象也不能超出配额。请读取具体错误信息，并同时检查命名空间配额用量和节点状况。

当配额限制 CPU 或内存请求时，容器可能需要指定 requests 才能通过准入。这有助于明确资源规划。配额状态会显示硬性限额和当前用量。`kubectl describe quota` 很实用，因为它同时展示两者；`kubectl get resourcequota -o yaml` 则会显示已配置的详细信息。更改限额前，请将请求的对象与剩余配额进行比较。

对象数量配额可以防止测试循环无限制地创建 Pod 或 Service。这与资源消耗配额不同。命名空间可能有足够的 CPU 配额，却因对象数量达到上限而拒绝创建另一个 Pod。错误信息通常会指出超出限制的资源或数量。

### LimitRange 设置默认值和范围

LimitRange 可以为在命名空间中创建的容器设置默认 requests 或 limits，并限制最小值或最大值。它还可以约束 requests 与 limits 之间的关系。默认值适用于未指定资源值的工作负载；超出配置范围的值则会被拒绝。这些规则在对象准入时生效，与聚合配额不同。

如果清单中省略了 request，而命名空间提供了默认值，那么准入后的 Pod 中可能会出现文件里没有写明的值。调度行为令人意外时，请检查正在运行的 Pod 规范。较小的默认值可能导致工作负载无法调度或受到节流；意外偏高的 request 则可能消耗配额并减少可放置该工作负载的节点。默认值应符合平台的工作负载配置，并向团队说明。

LimitRange 不保证节点有足够容量。它确保提交的值符合命名空间规则。调度器仍会根据节点资源和约束评估放置条件。配额、LimitRange 和节点可分配容量回答的是相关但不同的问题：总量许可、单容器范围或默认值，以及实际放置容量。

更改配额或默认值时，应结合租户需求和集群余量进行审核。为消除准入错误而提高所有配额，可能会把故障转移到调度阶段，或导致集群过度分配。未经测试就降低默认值，可能造成资源压力和应用不稳定。应根据证据修复具体限制因素。

### 区分准入、调度和运行时故障

准入发生在 API 服务器评估请求能否被存储时。违反配额或架构错误都可能在 Pod 创建前拒绝对象。调度发生在 Pod 创建后，调度器会查找符合资源和放置约束的节点。分配节点后进入运行阶段，此时 kubelet 和容器运行时会启动容器。用户报告中的“部署失败”可能指上述任一阶段。

执行 apply 后立即返回配额错误，说明问题出在准入阶段。处于 Pending 状态且带有 `FailedScheduling` 事件的 Pod，问题指向调度阶段。已分配到节点但出现镜像拉取错误的 Pod，问题则指向运行时的前置条件。对应的修复措施各不相同：调整有效的配额或请求、解决节点容量或约束问题，或修复镜像访问。不要对每个 Pending Pod 都提高配额。

Readiness 和 liveness 探针的运行效果也不同。Readiness 用于报告容器是否应接收服务流量。Liveness 在进程被判定为不健康时可以触发重启。Readiness 探针失败可能会让 Pod 从服务端点中移除，但不会重启它。Liveness 探针失败则可能导致反复重启。探针设计应符合应用语义和启动行为；检查过于激进时，健康检查机制本身就可能引发中断。

管理防护措施包括限定范围的权限、明确指定命名空间、审核变更，以及在变更后观察运行情况。配额保护共享容量，而 RBAC 限制哪些人可以更改这项保护。能够编辑 ResourceQuota 的用户可能绕过命名空间防护，因此必须仔细审核管理资源的权限。

### 根据测量证据进行诊断

从具体命令错误开始。如果对象创建遭到拒绝，先检查配额和 LimitRange，再查看节点。如果 Deployment 已存在，但 Pod 数量少于期望值，请检查 ReplicaSet 状态和命名空间事件。如果 Pod 处于 Pending 状态，请检查调度器事件、资源请求、节点可分配资源、污点和亲和性。如果 Pod 正在运行但不可用，请检查就绪状态、探针配置、日志和端点。

资源请求应根据已观察到的工作负载行为和容量计划确定。指标可以为 requests 和 limits 的设置提供依据，但单个低负载时段不足以代表峰值需求。请遵循组织的资源审核流程，并考虑相邻工作负载。Kubernetes 中的值描述调度和强制执行决策，不能取代容量规划。

命名空间由多个团队共享时，更改配额前应确认其负责人。调整配额可能影响该命名空间中的每个团队。如果不同团队需要独立的限制和权限，单独使用命名空间可以明确管理范围，但应符合集群隔离策略。创建命名空间属于设计决策，不是解决单个对象遭拒的自动方法。

研究命名空间工单关闭时，应记录具体限制因素和观察到的结果。例如：Pod 数量配额已用尽，经批准清理了一个过时的测试工作负载，随后新测试 Pod 通过了准入和调度。这比“提高配额后就好了”更有力，因为它说明了受限的资源以及发生的变化。

## 实际工作方式

管理员在更改配额或 LimitRange 之前，先检查它们的状态。以下命令用于检查命名空间边界和近期 Pod 事件，不会显示 Secret 值，也不会更改工作负载。

```bash
kubectl describe resourcequota -n research
kubectl get limitrange -n research -o yaml
kubectl get pods -n research -o wide
kubectl get events -n research --sort-by=.metadata.creationTimestamp
kubectl describe pod analysis-worker-6c8c4f5c5b-rx9kn -n research
kubectl describe node worker-07
```

根据最早出现的故障判断问题。API 拒绝信息若指出某项配额资源，说明对象未通过准入。带有调度事件的 Pending Pod 已经存在，需要诊断放置问题。Pod 分配到节点后又出现镜像或挂载错误，说明故障发生在生命周期的后续阶段。正确的管理调整取决于失败发生在哪个阶段。

| 机制 | 约束范围 | 诊断问题 |
|---|---|---|
| ResourceQuota | 命名空间的资源总用量或对象数量 | 命名空间是否已达到配置的硬性限额？ |
| LimitRange | 单个对象的默认值或取值范围 | 请求是否被设置了默认值，或因超出范围而遭到拒绝？ |
| Scheduler | 在符合条件的节点上放置 Pod | 是否有节点满足资源和约束条件？ |
| Readiness probe | 是否符合接收服务流量的条件 | 这个正在运行的容器是否应接收流量？ |
| Liveness probe | 是否重启容器 | 进程是否未通过配置的健康检查？ |

## 对比

| 观察结果 | 所处边界 | 下一步检查 |
|---|---|---|
| 创建操作因配额信息被拒绝 | 准入 | 配额硬性值和当前用量 |
| Pod 存在但尚未分配节点 | 调度 | Requests、可分配容量、污点、亲和性 |
| Pod 已分配节点，但镜像不可用 | 节点运行时前置条件 | 镜像名称、镜像仓库访问、凭据 |
| Pod 正在运行但未 Ready | 应用健康状况和就绪状态 | 探针路径、容器状态、日志 |
| Ready Pod 未出现在端点中 | Service 选择或端点条件 | 标签、选择器、就绪状态、EndpointSlice |

:::warning 常见误区
- **调度器找不到合适节点时提高配额。** 分别诊断准入和调度。
- **把 LimitRange 当成总容量控制。** 它为对象设置默认值和范围。
- **因为 CPU 仍有余量而忽略对象数量配额。** 检查错误信息中指出的配额资源。
- **未确认受影响的负责人就修改命名空间级配额。**
- **把 Readiness 和 liveness 探针视为同义词。** 一个控制是否符合接收流量的条件，另一个可以重启容器。
- **根据低负载时段设置资源值，却不检查有代表性的需求和集群余量。**
:::

:::predict 某命名空间团队报告，新 Pod 被拒绝创建，尽管 YAML 有效。该命名空间已设置 ResourceQuota，此次请求会增加一个 Pod，并申请 CPU 和内存。哪些证据可以区分配额拒绝与资源语法错误？
读取 API 响应和命名空间事件，并使用 `kubectl describe quota` 检查 ResourceQuota 的用量和硬限制。若准入错误指出 Pod 数量或请求资源已耗尽，说明解析后因配额而被拒绝。如果 API 报告 schema 或数量格式错误，则应修正清单。不要为了让请求通过而移除配额。
:::

```oca-lab
{
  "id": "kcna-fund-2c-quota-review",
  "type": "branch",
  "title": "处理命名空间配额拒绝",
  "prompt": "部署请求在准入阶段因配额耗尽而被拒绝。请收集准确的限制证据，然后选择范围受控的处理方式。",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "命名空间事件指出 requests.cpu 超出配额。配额显示 hard 为 4，used 为 4。一份草案建议删除 ResourceQuota。下一步应采取什么行动？",
      "choices": [
        {
          "label": "删除配额，然后重试部署。",
          "verdict": "avoid",
          "outcome": "未经审查就移除了准入控制",
          "explain": "删除配额绕过了命名空间防护措施，也无法证明该请求是否合理。"
        },
        {
          "label": "与命名空间负责人一起审查工作负载请求和配额用量，然后提交合理调整后的请求，或申请获批的配额变更。",
          "next": "review",
          "verdict": "best",
          "outcome": "限制值和用量指出了受约束的资源",
          "explain": "事件和配额状态提供了具体证据。经过衡量的请求调整或经授权的配额调整能够保留控制措施，并解决明确指出的资源限制。"
        }
      ]
    },
    "review": {
      "prompt": "负责人确认，可以在变更窗口内缩减一个已废弃工作负载。调整后应验证什么？",
      "choices": [
        {
          "label": "确认配额用量和新 Pod 请求，然后观察准入及就绪状态，再关闭变更。",
          "verdict": "best",
          "outcome": "在准入和运行阶段都检查了容量变更",
          "explain": "配额可用量决定能否准入，而就绪状态确认工作负载是否实际启动。应将两项结果都记录在变更工单中。"
        },
        {
          "label": "假设 YAML 应用成功就代表问题已解决。",
          "verdict": "avoid",
          "outcome": "把 API 接受请求误当成服务健康",
          "explain": "准入成功并不能证明 Pod 已成功调度或应用已就绪。"
        }
      ]
    }
  }
}
```

:::exam-lens 考试重点
- 说明 ResourceQuota 与 LimitRange 的区别。
- 区分准入拒绝、Pending 调度和运行时故障。
- 利用事件、配额状态、Pod 条件和节点信息确定故障边界。
- 说明 Readiness 和 liveness 探针的结果与流量处理、容器重启之间的关系。
:::

## 总结

- ResourceQuota 限制命名空间的总资源消耗或对象数量。
- LimitRange 为单个对象或容器应用默认值和范围限制。
- 通过准入并不能证明 Pod 可以完成调度或运行。
- Readiness 和 liveness 探针会触发不同的运行操作。
