---
id: cks-l-027
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-4.1
lang: zh-hans
title: 选择并推出 Pod Security Standards
summary: 选择合适的 Pod Security Standard，并引入命名空间准入控制，避免让应用团队措手不及。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The Pod Security Standards define three different policies
  - Baseline
  - Restricted
- url: https://kubernetes.io/docs/concepts/security/pod-security-admission/
  title: Pod Security Admission (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Policy violations will cause the pod to be rejected
  - Policy violations will trigger a user-facing warning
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
某区域医疗服务团队正将两个应用命名空间迁移到一个共享 Kubernetes 集群上。一个命名空间运行普通 Web 服务，另一个包含由平台团队维护的可信节点集成组件。安全审查要求制定一致的最低策略，并规划迁移步骤，在开始强制执行之前识别需要修改的工作负载。
:::


:::predict 某命名空间的 Pod Security Admission 以 Restricted 级别运行在 warn 模式；警告指出使用 root 用户和 hostPath 卷，但没有 Pod 被拒绝，团队有两周整改窗口。应如何引入强制执行？
先记录具体发现并与负责人确认，在计划窗口内修复代表性工作负载模板；对模板进行准入验证并复查剩余警告后，再启用 Restricted 强制模式。
:::

## 需要了解的内容

### 三种策略级别

Pod Security Standards 定义了 `privileged`、`baseline` 和 `restricted` 配置文件。Privileged 有意保持开放，适用于需要广泛访问权限的可信系统和基础设施工作负载。Baseline 可防止已知的权限提升，同时保持与常见 Pod 配置的兼容性。Restricted 提出更严格的加固要求，但旧工作负载需要修改的可能性也更高。

这些级别是累积的。Restricted 包含 Baseline 的要求，并增加了其他控制措施。因此，Baseline 可作为通用工作负载的首个边界，而 Restricted 适用于能够满足其要求的安全敏感服务。配置文件是一组针对 Pod 字段的检查，并非完整的安全计划。它不能取代身份设计、网络控制、镜像审查、机密处理或监控。

### 准入模式和命名空间标签

Pod Security Admission 是 Kubernetes 内置的准入控制器，用于应用这些标准。命名空间标签为每种模式选择级别。`enforce` 会拒绝违规的 Pod。`warn` 会向用户返回警告，但仍允许请求。`audit` 会允许请求，并向审计事件添加注释。一个命名空间可以使用一种模式，也可以组合使用多种模式，还可以为不同模式选择不同级别。

例如，团队可以强制执行 Baseline，同时针对 Restricted 发出警告并进行审计。这样既能保护命名空间免受已知权限提升的影响，又能显示哪些工作负载无法通过更严格的目标级别。警告和审计是用于发现问题的工具，不会阻止违规 Pod。强制执行才会使所选级别成为创建 Pod 的要求。

模式标签对应一个级别标签，例如 `pod-security.kubernetes.io/enforce: baseline`。可选的版本标签可将评估固定到某个 Kubernetes 次要版本，例如 `pod-security.kubernetes.io/enforce-version: v1.37`。固定版本能让升级期间的策略解释更加可预测。如果团队使用 `latest`，要求可能会随着 Kubernetes 策略定义的演进而变化。应结合集群升级流程选择并记录版本策略。

### 工作负载对象和豁免

Deployment 或 Job 包含 Pod 模板，但最终的 Pod 由控制器创建。Pod Security Admission 会对工作负载资源执行警告和审计检查，让团队及早发现问题。强制执行针对的是生成的 Pod 对象，而不是 Deployment 或 Job 对象本身。工作负载控制器可能会接受模板，但随后在尝试创建 Pod 时失败。诊断这一过程时，应检查工作负载事件和 Pod 事件。

豁免可以绕过准入检查。例外应限定在狭窄范围内、有合理依据并经过审查。豁免不等于为命名空间选择 Privileged。范围过大的豁免可能会静默跳过所有三种模式。对于需要特殊访问权限的基础设施组件，应使用专门受控的命名空间和有记录的豁免流程，而不是降低通用应用命名空间的安全要求。

### 该标准并非自定义策略引擎

Pod Security Standards 会为选定的 Pod 字段规定允许或禁止的值，但不会编码组织的所有规则。例如，组织可能要求使用特定的镜像仓库或资源请求。这些控制需要单独的策略机制。此外，通过标准检查的 Pod 仍可能具有有风险的应用行为，或通过挂载卷获得广泛访问权限。应将准入结果作为分层安全设计中的一层。

## 实际运作方式

平台团队首先清点命名空间、工作负载所有者和已知例外。对于普通服务命名空间，团队先在强制执行 Baseline 的同时，以非阻断方式评估 Restricted。节点集成组件会被隔离并单独审查，因为其安全模型不同于普通应用 Pod。

命名空间清单可以表达这种分阶段策略：

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: patient-web
  labels:
    pod-security.kubernetes.io/enforce: baseline
    pod-security.kubernetes.io/enforce-version: v1.37
    pod-security.kubernetes.io/warn: restricted
    pod-security.kubernetes.io/warn-version: v1.37
    pod-security.kubernetes.io/audit: restricted
    pod-security.kubernetes.io/audit-version: v1.37
```

通过常规的审查变更流程应用清单。然后部署有代表性的工作负载并记录警告。团队按所属 Deployment、init 容器和发布版本对结果进行归类。工作负载对象上的警告有助于识别模板违规。强制执行后 Pod 被拒绝，则表明实际发生了准入拒绝。不要仅仅因为警告造成干扰就移除警告标签。应先判断这些发现是否需要采取行动，以及它们是否反映了真实的兼容性需求。

所有者修复 Restricted 相关问题后，团队可以通过计划内变更提升强制执行级别。在变更之前，应确认每个控制器都能创建符合要求的 Pod，并准备好回滚说明。即使现有 Pod 继续运行，滚动更新也可能拒绝替换 Pod。这可能导致 Deployment 仍使用旧 ReplicaSet，且没有新的就绪副本。应监控滚动更新状态和事件，并将策略变更与发布窗口协调安排。

进行快速运维审查时，应检查 Namespace 标签和准确的 Pod 规范。控制器清单并不能证明最终 Pod 已通过准入。控制器可能会添加字段，而准入评估的是提交用于创建 Pod 的对象。应将已批准的策略版本记录在部署记录附近，以便事件响应人员重现准入决定。

## 对比

| 级别或模式 | 结果 | 适用场景 |
|---|---|---|
| Privileged | 无标准限制 | 严格控制范围的平台工作负载 |
| Baseline | 阻止已知的权限提升模式 | 通用工作负载的兼容性边界 |
| Restricted | 应用更严格的加固要求 | 能够满足更严格基线要求的服务 |
| `warn` | 报告违规并允许请求 | 强制执行前发现兼容性问题 |
| `audit` | 记录注释并允许请求 | 集中审查尝试违规的请求 |
| `enforce` | 拒绝违规 Pod | 迁移完成后要求执行的策略边界 |

:::warning 常见误区
- **认为所有配置文件都可以互换。** 根据工作负载的可信程度和兼容性选择级别，然后用实际 Pod 模板进行测试。
- **认为警告会阻止创建。** 只有强制执行才会拒绝违规 Pod。应将警告作为迁移工作进行跟踪。
- **只检查 Deployment。** 强制执行针对 Pod。应检查控制器事件和生成的 Pod 事件。
- **使用 `latest` 却没有升级计划。** 当评估可预测性很重要时，应固定策略版本，并有计划地更新。
- **豁免整个应用命名空间。** 严格限定例外范围，并记录负责人和原因。
- **认为通过配置文件检查就意味着安全完整。** 应针对组织特定要求和运行时风险添加单独的控制措施。
:::

:::exam-lens 考试重点
- 区分宽松、注重兼容性和经过加固的配置文件。
- 根据目标是发现问题、记录日志还是阻止请求，选择 `warn`、`audit` 或 `enforce`。
- 说明为什么工作负载控制器可以接受模板，但随后创建 Pod 时可能失败。
- 了解策略版本固定和豁免带来的运维影响。
:::

```oca-lab
{
  "id": "cks-027-psa-rollout",
  "title": "分阶段启用命名空间准入强制",
  "type": "branch",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Restricted warn 模式报告了以 root 身份运行和使用 hostPath 的情况。没有工作负载被拒绝，负责人已安排修复窗口。下一步应做什么？",
      "choices": [
        {
          "label": "现在直接切换到 enforce，因为警告并未阻止工作负载运行。",
          "verdict": "avoid",
          "outcome": "暂缓立即切换，等待工作负载修复。",
          "explain": "warn 模式会报告违规，但不会阻止它们。强制执行可能会拒绝现有模板。"
        },
        {
          "label": "与负责人记录具体发现，并在启用强制前修复有代表性的工作负载模板。",
          "verdict": "best",
          "next": "gate",
          "outcome": "团队获得了明确的待办事项和验证目标。",
          "explain": "利用警告证据解决已知问题，并在更改准入行为前测试实际模板。"
        }
      ]
    },
    "gate": {
      "prompt": "负责人表示更改已准备就绪。在设置 Restricted enforce 模式之前，应先进行哪项检查？",
      "choices": [
        {
          "label": "使用命名空间策略验证有代表性的模板，审查剩余警告，然后在计划的窗口内启用强制。",
          "verdict": "best",
          "outcome": "已验证已知工作负载后，命名空间进入强制模式。",
          "explain": "模板准入测试会在阻止生产环境中的创建或更新之前，确认策略产生了预期效果。"
        },
        {
          "label": "删除所有现有 Pod，并在未检查控制器的情况下启用强制。",
          "verdict": "avoid",
          "outcome": "已叫停这种会造成中断的捷径。",
          "explain": "控制器可能会重新创建不合规的 Pod，而删除操作会增加服务中断风险，也无法证明模板已准备就绪。"
        }
      ]
    }
  }
}
```

## 总结

- Pod Security Standards 提供三个累积的策略级别。
- 命名空间标签可分别配置每种模式的准入级别和行为。
- 警告和审计支持分阶段迁移，而强制执行会拒绝违规 Pod。
- Pod 强制执行发生在创建 Pod 时，因此应检查控制器和 Pod 事件。
- 使用范围狭窄的豁免，并将这些标准与其他安全控制配合使用。
