---
id: ica-l-027
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-troubleshooting-2
lang: zh-hans
title: 追踪控制平面配置从源头到代理的过程
summary: 诊断 Istiod 是否健康、是否接受了网格资源，以及代理是否收到了预期配置。
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/ops/diagnostic-tools/istioctl-analyze/
  title: Diagnose your Configuration with Istioctl Analyze (Istio)
  checked: '2026-12-13'
  expect:
  - istioctl analyze
- url: https://istio.io/latest/docs/ops/diagnostic-tools/proxy-cmd/
  title: Debugging Envoy and Istiod (Istio)
  checked: '2026-12-13'
  expect:
  - SYNCED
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
一家区域性支付公司报告，生产环境的请求中缺少一条新的 `VirtualService` 规则。Kubernetes 资源确实存在，但变更窗口结束后，仍有一个副本将流量路由到之前的子集。平台运维人员必须确定清单是否无效、Istiod 是否尚未分发更新，或者受影响的代理是否存在单独的连接问题。
:::

## 需要了解的内容

### 控制平面的职责

Istiod 会监视 Kubernetes 资源和网格配置，验证并转换相关配置，然后将代理配置分发给已连接的数据平面代理。Kubernetes API 对象健康，并不能证明每个代理都已接受当前配置。同样，已连接到 Istiod 的代理仍可能收到与运维人员意图不符的配置。因此，故障排查要分别检查源配置、控制平面分析、分发状态以及代理已安装的配置视图。

从事件涉及的确切对象、命名空间、标签和代次开始检查。确认资源位于预期的命名空间中，并且其主机和选择器指向实际存在的服务或网关工作负载。在更改任何内容之前，检查近期发布事件和 Istiod Pod。重启控制平面可能会掩盖症状，却无法修正无效的主机、选择器或引用。保留观察到的状态和时间戳，以便将后续检查结果与首次检查进行比较。

### 在追踪分发之前分析配置

`istioctl analyze` 可针对在线集群、本地 YAML 文件或两者组合运行分析器。它可以识别诸如网关选择器未匹配任何工作负载，或路由资源引用了网格中不存在的主机等问题。针对在线集群运行分析，可以让分析器读取相关的当前资源。仅分析本地文件适用于部署前检查，但提供的文件集应当是自包含的。本地分析结果干净，并不能证明集群依赖项确实存在。

分析器消息是证据，但不能完全证明运行时行为。分析器只能推理其知道如何检查的条件以及能够读取的资源。即使请求碰巧通过其他路由成功，未匹配主机的警告也值得调查。反过来，分析器可能无法检测应用协议或外部网络问题。在源头修复报告的配置错误，重新运行分析，然后检查受影响的代理。

### 检查同步状态和范围

`istioctl proxy-status` 提供 Istiod 的代理同步情况全网格视图。使用它来识别过期、断开连接或处于其他非预期同步状态的代理。只有一行显示过期时，问题范围就缩小到某个工作负载或其连接。如果许多代理同时过期，应先调查控制平面、连接状况或大范围分发事件，再逐个编辑工作负载。将代理名称和命名空间与处理失败请求的具体部署副本进行比较。

`SYNCED` 状态表示代理已确认 Istiod 分发的配置版本。这并不能证明该配置适用于当前事件且内容正确。已同步的代理仍可能没有匹配路由，因为预期资源选择了不同的网关或服务。同步状态只是分发信号。要确认配置正确，仍需检查相关资源和代理生成的状态。

### 控制平面健康状态和日志

检查 Istiod 部署、Pod 就绪状态、近期重启情况，以及变更应用时间段内的日志。Kubernetes 就绪检查回答的是 Pod 是否通过其配置的探针，并不会告诉你某个特定代理是否接受了所有资源。关联变更时间、分析器输出、代理状态和 Istiod 日志中的时间戳。尽可能按受影响的代理或资源缩小筛选范围；范围过广的日志可能会掩盖事件顺序。

管理或诊断生产控制平面时，应使用与网格版本兼容的客户端和 `istioctl` 版本。下方的操作示例假定使用与 Istio v1.26 匹配的客户端。较新的分析器有时能提供有用的向后兼容反馈，但随意混用工具版本可能导致结果难以解释。在事件记录中记下二进制文件版本，不要仅为运行诊断而安装不同版本的控制平面。

## 实际操作

服务团队更改了命名空间 `shop` 中的 `reviews` 路由。首先确认命名空间，并针对在线集群运行分析：

```sh
kubectl get virtualservice reviews -n shop -o yaml
istioctl analyze --namespace shop
istioctl proxy-status
```

假设分析未报告该命名空间存在问题，而 `proxy-status` 显示一个 `reviews-v2` sidecar 过期，其同级副本则已同步。检查该代理 Pod 的运行时长和近期事件。确认它能够连接 Istiod，并且其 sidecar 已连接。避免重启所有 Istiod 副本：其他代理已经收到变更，因此全网格重启只会扩大影响，无法解释这一个过期连接。

如果代理已同步，则检查配置资源的选择器、主机和命名空间范围。确认预期的网关或服务确实匹配。然后在配套的数据平面工作流中检查相关代理配置。如果分析发现引用错误，则修复清单，通过常规变更流程应用，然后重新运行这两项检查。保存修正前后的命令输出及时间戳。这有助于记录问题究竟出在接受配置、分发配置，还是预期配置本身有误。

对于尚未应用的拟议清单，同时分析文件和在线状态：

```sh
istioctl analyze ./manifests/shop-routing.yaml
```

除非选择仅本地模式，否则该命令会将提供的资源与在线集群上下文结合分析。如果资源包设计为自包含，请使用 `--use-kube=false`；不要把不完整文件集产生的依赖项缺失警告解读为集群缺陷。请加入本地文件集引用的资源，或针对有代表性的集群进行分析。

### 诊断信号对比

| 信号 | 它能回答什么 | 它不能证明什么 |
|---|---|---|
| `istioctl analyze` | 已知配置关系是否存在问题？ | 所有运行时请求都会成功 |
| `istioctl proxy-status` | 代理是否已与 Istiod 同步？ | 收到的路由就是预期路由 |
| Istiod Pod 就绪状态和日志 | 控制平面进程是否就绪，以及它报告了什么？ | 每个数据平面代理都接受了特定更新 |
| Kubernetes 对象检查 | API 中存储了哪些预期资源？ | Istiod 已转换并分发这些资源 |

```oca-lab
{
  "id": "ica-l-027-proxy-sync-branch",
  "type": "branch",
  "title": "安全追踪过期代理",
  "prompt": "根据已保存的代次和代理证据，定位控制平面的配置分发问题。",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "代次 18 已存储，分析未发现问题，两个代理在 v2 上处于 SYNCED 状态，一个代理在 v1 上处于 STALE 状态。",
      "choices": [
        {
          "label": "将 VirtualService 改回 v1，让所有副本看起来一致。",
          "verdict": "avoid",
          "outcome": "两个已同步的代理也会失去目标路由。",
          "explain": "回退共享路由会掩盖单个代理的同步问题。先比较连接状态与实际配置。"
        },
        {
          "label": "保存状态详情，并将过期 Pod 的路由和控制平面连接证据与一个已同步的同级代理进行比较。",
          "verdict": "best",
          "outcome": "差异已定位到一个代理。",
          "explain": "为了适应一个过期实例而更改预期路由，会推翻对健康同级代理已审核的意图。与同级代理比较可以在保留已批准资源的同时检查分发情况。",
          "next": "recheck"
        }
      ]
    },
    "recheck": {
      "prompt": "过期 Pod 重新连接，现在显示 v2。需要做什么才能结束事件？",
      "choices": [
        {
          "label": "在该 Pod 上重新运行 proxy-status 和 proxy-config，发送受控请求，并附上带时间戳的前后证据。",
          "verdict": "best",
          "outcome": "受影响代理已收敛，请求路径也已验证。",
          "explain": "现已验证具体代理和请求。没有共享控制平面故障的证据时，重启整个网格只会扩大影响。"
        },
        {
          "label": "重启每个 Istiod Pod，以证明控制平面健康。",
          "verdict": "avoid",
          "outcome": "所有代理都需要进行不必要的重连。",
          "explain": "受影响的 Pod 已重新连接。采取更大范围的措施前，先发送请求验证其 v2 路由。"
        }
      ]
    }
  },
  "trademark": "Istio 是 Linux Foundation 的商标。OpenCert Academy 与 Linux Foundation 无关联，也未获其认可。"
}
```

:::warning 常见误区
- **将已存储的资源视为已生效的配置。** 应用资源后，确认分析结果和代理同步状态。
- **未收集证据就重启 Istiod。** 先收集状态和日志，确保原始故障仍可诊断。
- **将 `SYNCED` 视为路由正确的证明。** 还要检查选定的主机、网关和生成的代理路由。
- **对不完整的资源包运行仅本地分析。** 加入被引用的资源，或针对在线集群进行分析。
- **使用来自无关版本的客户端。** 记录版本，并使用适合该发行版本的诊断二进制文件。
:::

:::exam-lens 考试重点
- 区分 Kubernetes 中的预期资源与分发给代理的配置。
- 对已知配置验证问题，选择 `istioctl analyze`。
- 使用 `istioctl proxy-status` 定位代理同步问题。
- 结合受影响的命名空间和变更时间，关联 Istiod 健康状态与日志。
:::

:::predict Generation 18 已存储，实时 istioctl analyze 没有报告问题。两个 shop 代理处于 SYNCED 状态并路由到子集 v2。代理 shop/reviews-6c8d9f-7m2kq 处于 STALE 状态，仍路由到 v1；其他副本正常提供请求。证据支持哪个故障阶段？编辑 VirtualService 或重启 Istiod 前应比较什么？
证据指向单个过期代理的配置分发或确认阶段，而非普遍的验证失败。已存储的 generation 和干净的分析结果确立了期望状态及已知检查结果，而旧的已安装路由表明数据平面存在差异。比较该 Pod 的身份、代理状态详情、其路由与健康对等代理的差异，以及控制平面连接和 Istiod 日志。保留时间戳。在隔离的分发原因查明前，不要更改有效路由，也不要重启所有 Istiod 副本。
:::

## 总结

- Istiod 转换网格资源，并向代理分发配置。
- `istioctl analyze` 针对文件、集群或两者检查已知配置关系。
- `istioctl proxy-status` 用于识别需要关注同步状态的代理。
- 已同步的代理仍可能具有错误路由，因此应检查其已安装的配置。
- 在重启组件或更改资源之前，收集时间相关的证据。
