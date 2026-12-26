---
id: ckad-l-3.1
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-3.1
lang: zh-hans
title: 在升级前替换已移除的 API 版本
summary: 在升级前替换已移除的 API 版本。采用有计划的变更，检查生成的资源，并验证结果。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/using-api/deprecation-guide/
  title: Deprecated API migration guide
  checked: '2026-12-12'
  expect:
  - the old API is deprecated and eventually removed
- url: https://kubernetes.io/docs/concepts/overview/kubernetes-api/
  title: The Kubernetes API
  checked: '2026-12-12'
  expect:
  - The Kubernetes API lets you query and manipulate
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
一家零售公司的预生产集群在 Kubernetes 升级后拒绝了一个清单。该清单仍声明了旧集群曾接受的 API 版本。运维工单要求您找出受支持的版本，迁移对象字段，并检查已存储的资源，避免同样的版本移除影响生产环境。
:::

## 您需要了解的内容

Kubernetes 提供带版本的 API。API 版本用于标识创建或读取资源时使用的组和架构。在弃用期间，旧版本可能会继续提供一段时间，以便客户端迁移到较新版本。之后，已弃用的版本可能停止提供。即使某个版本被移除，资源类型本身仍可能存在。因此，错误消息提到不受支持的 apiVersion，并不能直接证明该资源类型已被删除。

弃用指南会记录哪些 API 版本已弃用，以及它们何时被移除。请查看与目标集群版本对应的 Kubernetes 发布文档。不要根据在较早版本集群上成功运行过的清单来推断当前支持情况。客户端也可能使用生成的 API 客户端、Helm 模板或会生成旧版本的运算符。请搜索源代码仓库和渲染后的清单，而不只检查在线对象。

发现端点会描述当前 API 服务器提供的 API 资源。kubectl api-versions 会列出已提供的组/版本值。kubectl api-resources 会列出资源类型及其简称、作用域和 API 组。这些命令显示当前集群的支持情况，而弃用指南说明迁移时机和字段变化。两者都要使用。替代 API 的架构可能不同，因此只修改 apiVersion 行可能会丢失字段或错误解读字段。

API 服务器可以在某项资源的已提供版本之间进行转换。转换并不会让客户端能够访问未提供的旧端点。已存储对象使用的存储版本，可能不同于客户端使用的版本。运算符和准入 Webhook 也可能影响 API 行为。对于应用开发者任务，请重点检查清单和客户端输出。对于集群管理员任务，请将存储迁移和扩展兼容性也纳入计划。

如果集群支持，请在变更窗口前使用服务器端验证。kubectl apply --dry-run=server 会向 API 服务器发送验证请求，但不会持久化对象。这样可以发现目标 API 服务器上的架构错误。本地试运行无法根据服务器上已安装的 API 发现信息或准入配置进行验证。替换已弃用的 API 版本后，服务器端检查尤其有用。

## 实际操作方式

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: storefront
  namespace: web
spec:
  rules:
    - host: shop.example.test
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: storefront
                port:
                  number: 80
```

旧的 beta 架构以不同方式表示后端。当前架构将 Service 名称和端口嵌套在 `service` 下，并要求为每条路径指定路径类型。此示例仅用于说明结构，并不表示 Ingress 控制器或 DNS 记录确实存在。请分别确认这些依赖项。若要针对已连接的集群验证文件但不保存文件，请使用 `kubectl apply --dry-run=server -f ingress.yaml`。如果验证通过，请按照获批的变更流程应用，并检查生成的对象和控制器状态。

若要发现 API，请运行 `kubectl api-versions` 和 `kubectl api-resources --api-group=networking.k8s.io`。这些命令会报告当前 API 服务器提供的内容。然后将结果与目标版本的弃用指南进行比较。如果缺少某种资源类型，请确认它是内置资源，还是依赖已安装的扩展。

| 症状 | 可能的层级 | 首要证据 |
|---|---|---|
| 请求的版本未提供 | API 生命周期或缺少扩展 | API 发现信息和弃用指南 |
| 资源类型存在，但字段被拒绝 | 架构不匹配 | 验证错误和当前架构 |
| 请求被禁止 | 授权 | 身份、角色和绑定 |
| 对象被接受，但路由失败 | 控制器或应用行为 | 事件、控制器状态、功能测试 |

在这个演示示例中，Ingress 清单使用 networking.k8s.io/v1beta1。当前受支持的清单使用 networking.k8s.io/v1。这不仅是文本替换，后端字段也有所不同。请检查迁移指南，更新结构，并针对目标集群进行验证。此示例明确指定了 Service 和端口。

编辑前，请记录失败资源的名称和命名空间。如果旧 API 仍可读取，请使用 kubectl get ingress storefront -n web -o yaml 查询其当前定义。使用 ripgrep 搜索清单中的旧组/版本。也要检查 Helm 渲染输出和自动化模板。如果 API 已停止提供，请通过当前仍提供的版本读取对象（如有），或者从权威仓库恢复对象。

先在非生产命名空间或集群中应用转换后的清单。运行服务器端试运行，然后在获批的变更窗口内应用。使用新的 apiVersion 检查对象，并测试路由。应用成功只能证明架构已被接受，并不能证明 Ingress 控制器会实现所请求的行为。请检查控制器事件以及生成的地址或应用路径。

API 版本移除对客户端的影响各不相同。仍监视旧版本的控制器可能无法列出资源。直接提交的清单可能会被拒绝。已存储对象可能仍可通过较新的已提供版本读取。日志通常会指出请求的组/版本，从而更容易定位客户端或组件。升级兼容性测试应涵盖每个与 API 服务器通信的控制器和部署工具。

通过比较可以区分不同的故障类型。版本已弃用属于 API 生命周期问题。缺少资源类型可能意味着 API 未安装或缺少 CRD。字段无效属于架构不匹配。授权拒绝属于访问控制问题。每种问题都有不同的解决方法，因此在修改清单前，请检查具体的 API 错误。

考试任务可能会要求您识别已弃用的 API，或为较新版本的 Kubernetes 更新资源。首先识别组、版本和资源类型。查阅对应发布版本的弃用指南。检查目标集群提供的资源。一起更新版本和架构，然后进行验证。不要根据当前日期或其他集群的 API 列表来猜测。

弃用迁移计划应同时盘点资源的生成方和使用方。搜索 YAML、Chart 模板、CI 输出、控制器日志，以及可用的 API 审计记录。优先处理自动化部署使用的资源。添加验证，在发布前发现旧版本。集群升级期间请重复进行发现检查，因为已安装 API 会因扩展和启用的功能而异。

API 消失后，只编辑在线对象可能不够。下一次部署可能会从源代码管理中恢复过时版本。请通过常规交付流程修复源模板和在线资源。记录检查过的 Kubernetes 版本、替代版本以及任何字段转换。这样，下一位升级审查人员就能确认迁移涵盖当前状态和未来发布。

规划 Kubernetes 次要版本升级时，请在维护窗口前建立清单。列出源清单和生成输出中使用的每个 API 版本。针对升级跨越的每个版本，将清单与相应的弃用指南进行比较。集群是否可以跳过多个次要版本，取决于其受支持的升级策略，因此审查时应纳入每个相关版本的 API 变更。

API 发现视图因集群而异。CRD 可以添加自定义组和版本，聚合 API 服务器也可以提供其他 API 组。它们的存在并不意味着它们属于 Kubernetes 内置 API，也不意味着所有集群都支持它们。如果 api-resources 中缺少某种资源类型，请先检查是否已安装对应的 CRD 或扩展，再判断是否是内置 API 被移除。

客户端兼容性不只涉及 YAML。控制器可能使用某个客户端库编译，而该库已不再提供某个 API。Shell 脚本可能会直接调用端点。Chart 可能会根据旧模板渲染出已弃用的资源类型。请搜索 apiVersion 字符串、检查部署输出，并查看组件发布说明。应在生成过时请求的位置进行修复。

更改 API 版本可能会改变默认值和验证规则。请比较新旧架构，检查字段是否移动、类型是否改变，或是否变成必填字段。保留预期行为，而不是机械地保留所有旧字段。服务器端试运行可以发现许多架构问题，但无法证明控制器特定语义或端到端应用行为。请同时进行 API 验证和功能测试。

请将错误作为证据。“no matches for kind”可能表示未提供该组/版本，或缺少扩展。“unknown field”指向架构不匹配。“forbidden”指向授权问题。超时可能涉及连接或 API 可用性。编辑前，请记录完整错误消息并确认请求的组/版本。正确的最简修复取决于故障类型。

迁移资源后，请验证新的源文件和当前提供的在线对象。再次搜索仓库，确认没有残留已移除版本。检查渲染后的 Chart，并确认工作负载控制器接受该资源。在更大的集群组中，请针对每个集群版本和扩展集合重复进行发现检查。维护一份简明的兼容性矩阵，明确列出清单支持的版本范围。

:::predict 应用清单时报告 networking.k8s.io/v1beta1 未提供。当前 API 发现信息显示 Ingress 类型仍以 networking.k8s.io/v1 提供。重试前应检查什么？
比较旧版与当前 Ingress 架构，更新 backend 和 path 字段，然后对目标集群执行服务端 dry run。API 发现信息表明该资源类型仍可用，只是版本不同。迁移必须考虑架构变化，服务端验证可在持久化前检查目标 API 是否接受对象。
:::

```oca-lab
{
  "id": "ckad-3-1-ingress-api-migration-triage",
  "type": "branch",
  "title": "排查 Ingress 迁移故障",
  "prompt": "根据 API 和控制器证据，选择下一步安全的迁移操作。",
  "start": "api-error",
  "nodes": {
    "api-error": {
      "prompt": "应用清单时报告 networking.k8s.io/v1beta1 未提供。当前 API 发现信息显示 networking.k8s.io/v1 下存在 Ingress 类型。重试前应检查什么？",
      "choices": [
        {"label": "比较旧版和当前 Ingress 架构，更新 backend 和 path 字段，然后在目标集群上执行服务端 dry run。", "next": "runtime", "verdict": "best", "outcome": "同时迁移 API 端点和架构", "explain": "发现信息表明该资源类型仍可用，只是 API 版本不同。迁移时必须考虑架构变化，服务端验证可以在持久化对象之前检查目标 API。"},
        {"label": "只更改 apiVersion 字符串，然后立即应用到生产环境。", "verdict": "avoid", "outcome": "字段兼容性和目标行为仍未经检查", "explain": "替代版本可能采用不同的字段结构。应先根据目标 API 验证转换后的对象，再通过变更流程应用。"}
      ]
    },
    "runtime": {
      "prompt": "转换后的资源通过服务端 dry run 并已应用。控制器事件指出其 IngressClass 未被处理。下一步应依据哪些证据？",
      "choices": [
        {"label": "检查预期的 IngressClass 和已安装的控制器配置，然后验证控制器状态及路由行为。", "verdict": "best", "outcome": "在控制器选择层排查问题", "explain": "API 接受对象只能证明架构验证通过，不能证明有控制器负责处理该对象。事件指出了 class 处理边界，因此应检查相关配置，并验证最终路由。"},
        {"label": "由于路由没有地址，恢复已移除的 beta apiVersion。", "verdict": "avoid", "outcome": "把独立的运行时症状误判为 API 生命周期问题", "explain": "目标 API 已接受转换后的对象。恢复到不再提供的版本会重现原始故障，也不会配置控制器来处理该资源。"}
      ]
    }
  }
}
```

:::warning 常见陷阱
- 替换 apiVersion，却没有迁移已变更的替代架构。请根据当前架构迁移字段。
- 假设所有集群提供相同的 API。请在目标集群上查询发现信息。
- 将缺少 CRD 误认为内置 API 被移除。请确认已安装的扩展。
- 混淆架构错误和授权拒绝。请阅读完整的 API 错误。
- 修复了在线对象，却在部署自动化中保留过时的源模板。
:::

:::exam-lens 考试重点
- 识别清单或错误中提到的 API 组、版本和资源类型。
- 根据任务中的 Kubernetes 版本，比较受支持的 API 版本。
- 如果字段有变化，同时更新架构和版本。
- 区分 API 移除、缺少扩展、字段无效和授权失败。
:::

## 总结

- Kubernetes API 版本的演进独立于资源名称。
- 已弃用的端点之后可能停止提供。
- 发现信息描述当前集群，迁移指南说明兼容性变化。
- 针对目标 API 服务器进行验证，并在应用后测试行为。
