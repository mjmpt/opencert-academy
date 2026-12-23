---
id: cka-l-1.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.4]
lang: zh-hans
title: "使用 Helm 管理集群组件发布"
summary: "使用 Helm 安装、配置、升级和回滚以 Chart 形式打包的集群组件。"
origin: ai-draft
sources:
  - url: https://helm.sh/docs/intro/using_helm/
    title: "Using Helm (Helm)"
    checked: 2026-12-23
    expect: ["To install a new package, use the helm install command"]
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-23
    expect: ["Create a Deployment to rollout a ReplicaSet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 变更工单: 使用 Helm 部署并恢复监控组件发布
平台团队需要在开发、预发和生产集群上一致地部署 node exporter 与指标采集组件。过去在各环境间复制原始 YAML 清单已经引发了资源限制不一致和抓取注解缺失。你需要注册 Chart 仓库、在安装前检查渲染后的清单、向 `monitoring` 部署锁定版本的发布、练习使用环境 values 文件升级，并在错误配置落地时完成快速回滚。
:::

## Chart、Values 与 Release

Helm 是 Kubernetes 的包管理器。**Chart** 是包含参数化 YAML 模板(`templates/`)、元数据(`Chart.yaml`)和默认配置(`values.yaml`)的版本化软件包。**Release** 是 Chart 部署在指定命名空间中的运行实例。只要发布名称唯一(或位于不同命名空间)，同一个 Chart 可以在同一集群中多次安装。

Values 将环境差异与上游 Chart 逻辑解耦。不要为了修改副本数、镜像标签或 Service 类型而分叉维护 Chart，而是把每套环境的小型 YAML 覆盖文件(`values-dev.yaml`、`values-staging.yaml`、`values-prod.yaml`)纳入版本控制，用 `-f` 传入。临时测试可用 `--set key=value` 覆盖。传入多个 `-f` 文件时后方文件覆盖前方文件，`--set` 优先级最高。

默认情况下，Helm 将发布元数据与修订历史作为压缩 Secret(`sh.helm.release.v1.<release>.v<revision>`)保存在目标命名空间中。这份集群端记录使 Helm 能够追踪升级差异、彻底卸载关联对象，并在本地没有原始 Chart 包时回滚到历史修订版本。

## 仓库管理与安装前渲染检查

安装任何第三方 Chart 前，先注册仓库、刷新本地索引，并通过 `--version` 显式锁定 Chart 版本。不锁定版本会导致自动化流水线静默拉取新版 Chart，可能引入破坏性模板变更或意外的 CRD 升级。

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update
helm search repo prometheus-community/prometheus-node-exporter --versions | head -10
helm template node-exporter prometheus-community/prometheus-node-exporter \
  --version 4.49.0 \
  -n monitoring \
  -f values-prod.yaml | head -60
```

`helm template` 在本地渲染 Chart 并向标准输出打印最终 Kubernetes YAML，不会连接 API 服务器。创建集群对象前，务必审查渲染结果(或运行 `helm install --dry-run`)，确认命名空间、镜像标签、RBAC 权限和资源限制符合预期。注意 Helm 在省略 `-n <namespace>` 时会安装到当前 kubectl context 的 `default` 命名空间；部署到新命名空间时可配合 `-n monitoring --create-namespace`。

| 命令 | 是否访问集群 | 主要用途 |
|---|---|---|
| `helm repo add` / `update` | 否 | 注册 Chart 仓库并刷新本地索引 |
| `helm template` | 否 | 本地渲染最终 YAML 供审查 |
| `helm install --dry-run` | 服务端校验 | 渲染并校验模式与 API 兼容性而不持久化 |
| `helm upgrade --install` | 是 | 不存在则安装，已存在则升级 |
| `helm history` | 只读 | 查看修订号、状态、Chart 版本与说明 |
| `helm rollback` | 是 | 将历史修订版本作为新修订重新应用 |

:::warning 不要把明文密钥提交到 Git 中的 values 文件
Values 文件适合放进源码仓库以便评审与复现，但 Git 历史会永久保留明文凭据。敏感数据应通过外部密钥控制器或 KMS 工具注入，或在 values 中按名称引用预先创建的 Kubernetes Secret(`existingSecret`)。
:::

## 升级、修订历史与回滚

每次执行 `helm install`、`helm upgrade` 或 `helm rollback` 都会生成递增的新修订号。升级成功后新修订状态变为 `deployed`，前一修订变为 `superseded`；若升级失败，该修订被标记为 `failed`，前一健康修订仍保留在历史中。

关键点在于 `helm rollback <release> <revision>` **不会**抹除历史。从故障的修订 2 回滚到健康的修订 1 时，会新建**修订 3**，其清单内容与修订 1 相同，从而保留完整的审计链。升级时若希望资源未能在 `--timeout` 内就绪时自动回滚，可加上 `--atomic`。

```oca-lab
{
  "id": "cka-l-1-4-helm-rollback",
  "type": "terminal",
  "title": "检查并回滚失败的 Helm 发布",
  "prompt": "列出 monitoring 命名空间的 Helm 发布，检查 node-exporter 的修订历史，回滚到修订 1，并确认修订 3 已处于 deployed 状态。",
  "trademark": "Browser simulation based on Helm documentation. Helm and Kubernetes are trademarks of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "promptText": "ops$",
  "hostTitle": "Helm release recovery lab",
  "envBadge": "helm v3 simulation",
  "welcome": "错误的 values 覆盖导致 monitoring 命名空间中的 node-exporter 升级失败。请检查发布状态并回滚至上一个健康修订版本。",
  "helpText": "请查看 Hint 获取此控制台支持的精确 helm 命令。",
  "commands": {
    "helm list -n monitoring": "NAME           NAMESPACE   REVISION  UPDATED                  STATUS  CHART\nnode-exporter  monitoring  2         2026-12-23 14:12:08 UTC  failed  prometheus-node-exporter-4.49.0",
    "helm history node-exporter -n monitoring": "REVISION  UPDATED                  STATUS      DESCRIPTION\n1         2026-12-23 13:40:11 UTC  superseded  Install complete\n2         2026-12-23 14:12:08 UTC  failed      Upgrade \"node-exporter\" failed: invalid port",
    "helm rollback node-exporter 1 -n monitoring": "Rollback was a success! Happy Helming!",
    "helm history node-exporter -n monitoring --max 3": "REVISION  UPDATED                  STATUS      DESCRIPTION\n1         2026-12-23 13:40:11 UTC  superseded  Install complete\n2         2026-12-23 14:12:08 UTC  failed      Upgrade \"node-exporter\" failed: invalid port\n3         2026-12-23 14:15:22 UTC  deployed    Rollback to 1"
  },
  "tasks": [
    {
      "id": "list",
      "prompt": "列出 monitoring 命名空间中的 Helm 发布。",
      "hint": "helm list -n monitoring",
      "accept": ["^helm list -n monitoring$"],
      "success": "发布 node-exporter 当前处于修订 2，状态为 failed。"
    },
    {
      "id": "history",
      "prompt": "查看 monitoring 中 node-exporter 的完整修订历史。",
      "hint": "helm history node-exporter -n monitoring",
      "accept": ["^helm history node-exporter -n monitoring$"],
      "success": "修订 1 是上一个健康安装，修订 2 因无效端口失败。"
    },
    {
      "id": "rollback",
      "prompt": "将 monitoring 中的 node-exporter 回滚到修订 1。",
      "hint": "helm rollback node-exporter 1 -n monitoring",
      "accept": ["^helm rollback node-exporter 1 -n monitoring$"],
      "success": "Helm 已恢复修订 1 的清单。"
    },
    {
      "id": "verify",
      "prompt": "使用 --max 3 重新查看历史，验证回滚修订已变为 deployed。",
      "hint": "helm history node-exporter -n monitoring --max 3",
      "accept": ["^helm history node-exporter -n monitoring --max 3$"],
      "success": "验证完成。修订 3 已部署，说明为 Rollback to 1。"
    }
  ]
}
```

:::predict 在修订 2 失败后执行 `helm rollback web 1 -n apps`，之后 `helm list -n apps` 会显示哪个修订号？
会显示修订 `3`。Helm 回滚时不会改写或删除修订 2，而是始终追加一条新修订记录以保持完整的审计历史。
:::

## 避免 Helm 与手动编辑产生漂移

破坏 Helm 托管发布的常见操作是用 `kubectl edit` 或 `kubectl patch` 直接修改线上对象。Helm 会跟踪上次成功发布的渲染清单，带外手动修改在下一次 `helm upgrade` 时可能被静默覆盖，或引起三路策略合并异常。所有配置变更都应写入 values 文件并通过 `helm upgrade` 发布。

同时注意，`helm uninstall <release> -n <namespace>` 会删除由模板渲染出的对象，但**默认不会自动删除来自 Chart `crds/` 目录的 CustomResourceDefinition(CRD)**。这是防止误删 Operator 或平台控制器所有自定义资源实例的安全机制。如果确实需要下线这些 CRD，请先核查剩余实例，再作为独立步骤显式删除。

每次 Helm 操作都要在两个层面核验: Helm 状态(`helm status` 或 `helm history`)和 Kubernetes 工作负载健康状态(`kubectl get pods,svc -n monitoring`)。`deployed` 说明 Helm 已应用清单，而 Pod 就绪与 Service EndpointSlice 才能证明应用真正可用。

## 实用的日常排查命令

排查在 CI 中失败或处于 `pending-upgrade`、`pending-install` 状态的发布时，先读取 Helm 保存的记录，不要盲目重试升级:

- `helm get values <release> -n <ns>` 仅打印用户传入的覆盖值；加上 `--all` 可查看合并 Chart 默认值后的完整配置。
- `helm get manifest <release> -n <ns>` 输出当前修订保存的精确 Kubernetes YAML，可与本地 `helm template` 结果对比。
- `helm list -A --all` 在所有命名空间中列出默认视图隐藏的 `failed`、`pending-upgrade`、`uninstalling` 发布。
- `helm show values <chart> --version <ver>` 在编写环境 values 文件前查看支持的全部配置键与默认值。

如果此前的 Helm CLI 进程崩溃或断网导致发布卡在 `pending-upgrade`，请先确认无其他 Helm 进程仍在运行，查看 `helm history` 并回滚至上一个 `deployed` 修订，再使用干净的 values 文件重新尝试。

## 同时管理传统仓库与 OCI Chart

越来越多现代 Chart 直接以 OCI 格式(`oci://registry.example.com/charts/mychart`)发布到容器镜像仓库。OCI 仓库不使用 `helm repo add`，需要认证时执行 `helm registry login`，然后将完整 `oci://` 地址和 `--version` 直接传给 `helm template`、`helm pull` 或 `helm upgrade --install`。无论是 HTTP 仓库还是 OCI 仓库，核心规范一致: 显式锁定版本、应用前审查渲染 YAML、将覆盖配置纳入版本控制并在预发演练回滚。

:::exam-lens 留意 pending 发布与命名空间参数
在每条 `helm list`、`helm install`、`helm upgrade`、`helm history` 和 `helm rollback` 命令中都记得加上 `-n <namespace>`，或用 `-A` 跨命名空间查找(`helm list -A --pending`)。掌握用 `helm get values <release> -n <ns>` 检查已生效配置，以及 `helm template` 在不修改集群的情况下渲染 YAML。
:::
