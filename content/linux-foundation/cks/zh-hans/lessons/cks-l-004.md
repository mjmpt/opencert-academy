---
id: cks-l-004
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.2
lang: zh-hans
title: 修复基准检查发现的问题，同时保留配置
summary: 追溯发现项对应的权威配置，进行受控更改，并验证维护后配置仍然保留。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/setup-tools/kubeadm/implementation-details/
  title: kubeadm implementation details (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Kubeadm writes static Pod manifest files for control plane components
  - Most kubeadm commands support a --config flag
- url: https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/kubeadm-reconfigure/
  title: Reconfiguring a kubeadm cluster (Kubernetes)
  checked: '2026-12-13'
  expect:
  - main source of control plane configuration is the ClusterConfiguration object
  - Any changes to the KubeletConfiguration stored in /var/lib/kubelet/config.yaml will be overwritten on kubeadm upgrade
- url: https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/kubeadm-upgrade/
  title: Upgrading kubeadm clusters (Kubernetes)
  checked: '2026-12-13'
  expect:
  - kubeadm-backup-manifests contains a backup of the static Pod manifest files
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
某大学的平台团队运行 kubeadm 控制平面，并收到一项有关控制平面参数的 CIS 检查发现。工程师确认，实时静态 Pod 清单与团队记录的集群配置不一致。此前的一次手动编辑修正了该值，但后续维护操作又恢复了旧设置。变更经理要求建立持久的事实来源、安全地推出更改，并提供证据证明该值在维护后仍然保留。
:::

## 需要了解的内容

### 首先找到权威配置层

Kubernetes 组件的配置可能来自命令行标志、组件配置文件、kubeadm 配置、服务参数以及特定发行版的管理系统。基准检查会指出期望状态，但不一定会说明团队应该编辑哪个文件。在更改任何内容之前，先确定哪个组件负责该设置，以及集群的管理方式。

在 kubeadm 集群中，控制平面组件通常以静态 Pod 的形式运行。kubeadm 会将其清单写入 `/etc/kubernetes/manifests`，kubelet 会监视该目录中的更改。这些清单是运维生成的文件，直接编辑其中一个文件可能会迅速生效，但这并不意味着该编辑可以持久保留。升级或其他阶段可能会使用 kubeadm 配置和补丁文件重新生成这些清单，因此它们可能才是事实来源。

kubelet 设置也存在类似的持久性问题。kubeadm 将集群范围的 `KubeletConfiguration` 数据存储在 ConfigMap 中，并将节点本地配置写入 `/var/lib/kubelet/config.yaml`。Kubernetes 文档提醒，kubeadm upgrade 可能会用 ConfigMap 的内容替换该本地文件。重新配置指南介绍了持久保留节点特定设置的方法，包括在 `/var/lib/kubelet/kubeadm-flags.env` 中设置标志，或在升级后更新本地文件。正确方法取决于具体设置和运维模式。操作前，请查阅适用于集群版本的当前指南。

托管 Kubernetes 服务还增加了一层边界。对于控制平面值，提供商 API 或设置页面可能是唯一受支持的配置接口。租户不应尝试修改由提供商管理的主机。请确定基准检查涉及的是由提供商管理、由客户配置，还是双方共同管理的设置。使用提供商支持的修复和升级处理流程。

### 规划控制平面可用性

控制平面静态 Pod 与普通 Deployment 不同。kubelet 根据本地清单直接管理它，因此更改文件可能会重启组件。语法错误、无效标志、不正确的证书路径或不兼容的选项，都可能导致组件无法启动。更改 API 服务器可能会影响所有 API 客户端。更改 etcd 可能会影响集群数据的可用性。每项修复都应视为可能影响服务的操作。

更改前，请确认集群运行状况、冗余能力、对受影响节点的访问权限、恢复流程和当前备份。检查组件的确切版本及其接受的标志或配置字段。在受保护的变更记录中保存现有配置。如果文件中包含凭据或私钥，请勿公开该文件。对于多控制平面集群，请遵循该发行版记录的推出顺序和运行状况检查流程。

回滚计划必须能够恢复已知良好的配置，并说明如何确认组件已恢复。对于 kubeadm 升级，Kubernetes 文档介绍了在 kubeadm 备份目录中备份静态 Pod 清单的方法。这些文件可作为有用的恢复材料，但不能替代独立的备份策略或经过测试的恢复流程。计划执行高影响更改前，请确认备份存在且可读取。

### 使用能够关联证据与状态的变更记录

良好的修复应将基准检查发现的问题与源文件或提供商设置、变更请求、审核批准、执行记录和变更后评估关联起来。保持发现项标识符稳定，以便后续报告显示问题已修复、已通过补偿措施接受，还是仍未解决。记录受影响的组件和节点，因为名称相似的设置可能会因节点角色或版本而不同。

避免一次批量执行多个无关的加固更改。如果同时更改 API 服务器设置、kubelet 配置和 etcd 访问控制，出现故障后会更难诊断。请根据依赖关系和回滚路径对更改分组。每次受控更改后，先检查组件运行状况和面向用户的行为，再处理下一项。

### 比较配置路径

| 配置路径 | 适用场景 | 持久性方面的注意事项 |
|---|---|---|
| 直接编辑静态 Pod 清单 | 紧急修复或经过严格控制的即时修复 | kubeadm 重新生成文件时可能会覆盖编辑内容 |
| kubeadm 配置和补丁文件 | 持久化 kubeadm 管理的控制平面自定义设置 | 后续升级操作需要保留补丁文件 |
| kubelet 本地配置或标志 | 节点特定的 kubelet 行为 | 升级可能恢复集群范围的配置；请遵循当前指南 |
| 提供商配置接口 | 托管控制平面设置 | 只有受支持的提供商控制项才能更改由提供商管理的组件 |

## 实际操作方式

团队确认受影响的集群使用 kubeadm，记录其版本和当前运行状况，并确定具体的基准检查项。他们检查当前 kubeadm 配置和生成的清单，然后将其中标记的参数与组件受支持的文档进行比较。他们还会检查是否有其他自动化系统负责管理该文件。如果有，就必须在此次变更中同时修正该系统的事实来源。

变更请求包含范围明确的补丁、维护时段、同行审核人员、预期的组件行为以及回滚步骤。工程师会保护配置，因为清单或 kubeconfig 可能包含敏感路径或内嵌的身份验证材料。对于由 kubeadm 管理的控制平面调整，团队会更新持久配置及相关补丁源，然后按照适用于该集群版本的文档流程执行。

```sh
# On a kubeadm control-plane node, inspect the generated component manifest.
sudo ls -l /etc/kubernetes/manifests
sudo sed -n '1,200p' /etc/kubernetes/manifests/kube-apiserver.yaml

# Inspect kubeadm's stored cluster configuration without changing it.
kubectl -n kube-system get configmap kubeadm-config -o yaml
```

这些命令是只读检查示例。请限制对其输出的访问权限，并在将摘录附加到工单前删去敏感值。实际更改应使用集群既定的配置管理方式，并遵循当前 kubeadm 文档。未确认某个示例标志受该 Kubernetes 版本支持前，请勿将其粘贴到清单中。

在维护时段内，工程师一次应用一项更改，并监视组件状态、节点状况和相关控制平面日志。他们会验证 API 仍能通过获准的管理路径访问，并检查依赖的控制平面组件。如果运行状况检查失败，他们会遵循回滚计划并停止后续更改。集群稳定后，他们会重新运行具体的基准检查项并检查其证据，而不只依赖绿色汇总结果。

团队随后会安排在下一次维护演练中检查持久性。他们会确认持久 kubeadm 配置仍包含获批的值，并确认升级演练会保留该值。由于 kubeadm 可能覆盖某些节点本地设置，团队会在演练后明确检查本地文件和标志。最终的变更记录包含变更后报告、配置修订版本、审核人员以及任何尚未解决的例外情况。

:::warning 常见陷阱
- **将编辑生成的清单作为最终修复。** 更新持久配置来源，并确认发行版如何重新生成文件。
- **使用不熟悉的标志。** 推出更改前，先根据已部署组件版本的文档进行验证。
- **在一个维护时段内更改多个控制项。** 分开执行更改，以便诊断故障并干净地回滚。
- **认为重启成功就说明设置正确。** 重新检查运行时行为和基准检查证据。
- **忽略升级行为。** 测试维护操作是否会覆盖获批的本地设置。
- **在工单中暴露配置。** 安全存储敏感文件，并仅附上必要且已删去敏感信息的证据。
:::

:::exam-lens 考试重点
- 将组件检查失败追溯到实际控制该组件的配置层。
- 区分持久的 kubeadm 输入与生成的静态 Pod 清单。
- 说明组件配置更改为何会影响集群可用性。
- 验证即时结果以及维护后的持久性。
:::

## 案例证据与处理

修复工单应注明发现项、预期安全状态、配置负责人、维护窗口、验证方法和回退点。编辑 kubeadm 管理的配置前，安全保存当前文件，并确认清单或配置源是否会重新生成它。直接编辑可能暂时成功，但控制器、软件包更新或节点替换可能恢复旧状态。实施范围最小且受支持的更改，然后检查活动进程配置和持久化事实来源。重新运行产生该发现的基准检查，同时执行服务健康检查，确保控制平面组件仍可用。如果结果与目标状态不同，应停止并比较渲染后的配置与获批输入。这些证据有助于区分编辑失败和扫描结果过期，并使回退有计划可循。

:::predict 文件编辑后控制平面设置立即通过检查，但在下一维护周期后恢复原值。管理员应调查什么？
追踪该设置对应的持久化 kubeadm 或配置管理来源，通过变更控制更新权威输入，并在协调完成后验证渲染状态。一次性的文件编辑不能证明修复持久有效。
:::

```oca-lab
{
  "id": "cks-l-004-benchmark-remediation-branch",
  "type": "branch",
  "title": "确保基准修复持久生效",
  "prompt": "根据案例证据选择受控的管理响应。",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "维护后再次出现 kubeadm 基准检查发现项。最初的修复直接编辑了运行中的配置文件。",
      "choices": [
        {
          "label": "重复修改运行中的配置，并隐藏扫描器结果。",
          "verdict": "avoid",
          "outcome": "下次维护可能覆盖本地修改。",
          "explain": "屏蔽发现项会隐藏复发情况，而受管配置值仍未改变。"
        },
        {
          "label": "追溯该设置到获批的持久化配置源，并通过变更控制更新该配置。",
          "next": "verify",
          "verdict": "best",
          "outcome": "修正可在调谐后保留。",
          "explain": "维护过程可能重新生成文件。批准变更前先查明配置来源。"
        }
      ]
    },
    "verify": {
      "prompt": "持久化配置源已更改。哪些证据可以作为关闭变更的依据？",
      "choices": [
        {
          "label": "配置管理任务报告成功后立即关闭。",
          "verdict": "avoid",
          "outcome": "实际生效的值仍不明确。",
          "explain": "作业可能针对错误的清单成功完成，或留下旧文件。应检查受影响的节点。"
        },
        {
          "label": "在协调完成后验证渲染状态，重新运行相关基准检查，并检查控制平面运行状况。",
          "verdict": "best",
          "outcome": "记录同时涵盖合规性与可用性。",
          "explain": "对照基准核查生成值，并确认调谐后控制平面仍可响应。"
        }
      ]
    }
  },
  "trademark": "Kubernetes is a registered trademark of The Linux Foundation in the United States and other countries. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

## 总结

- 更改失败的基准检查项前，先确定谁负责该设置。
- kubeadm 生成的清单和 kubelet 本地设置可能会在维护期间被替换。
- 采用经过审核且范围明确的变更，并制定明确的运行状况检查和回滚步骤。
- 重新运行相关评估，并保留运行时状态和持久状态的证据。
- 托管服务控制项必须遵循提供商支持的配置路径。
