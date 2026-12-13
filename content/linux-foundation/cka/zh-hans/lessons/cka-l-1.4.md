---
id: cka-l-1.4
exam: cka
lang: zh-hans
title: "使用 Helm release 安装集群组件"
summary: "使用 Helm 以 chart 形式安装、配置、升级和回滚集群组件。"
---

## 场景

新集群需要 node exporter 和 ingress controller。手动安装原始清单会造成三个环境之间的配置偏差。管理员添加 chart 仓库，使用环境专属的 values 文件安装 release，修改 values 后升级，并回滚一次有问题的升级。当前课程把 Helm 和 Kustomize 都列为安装集群组件的工具。

## 需要了解的内容

### Chart 会打包参数化的 Kubernetes 清单

Helm chart 包含用于生成 Kubernetes 对象的模板，以及提供参数的 values 文件。安装 release 时，Helm 将 values 渲染进模板，通过 API 创建对象，并在集群存储中记录 release。仓库会索引可用的 chart。也可以直接从本地 chart 目录或压缩包安装，不必添加仓库。Values 可以把环境差异与 chart 逻辑分开，让同一 chart 同时用于 staging 和 production。运行 helm template 会在操作集群前显示最终 YAML，便于审查并避免意外创建对象。

安装前先渲染。模板输出才是可供审查的实际结果。

### Release revision 历史支持回滚

每次安装、升级或回滚都会增加 release revision。helm history 会列出 revision、状态和说明。helm rollback 会重新应用先前 revision 中记录的清单。由于使用已记录的清单，不必凭记忆重新构建模板，因此回滚很快。升级失败时，该 revision 会标记为失败，而之前可用的 revision 仍能回滚。场景中，错误的 values 变更破坏了 ingress controller，管理员用一条命令回滚并恢复服务。Release 历史也可作为审计证据，说明某个版本何时运行。

有历史记录，回滚只需执行命令，不必重建配置。回滚前检查 revision 状态。

### Values 文件表达环境差异

-f values 参数会在 chart 默认值上叠加 YAML 覆盖项。--set 可快速设置点分隔字段，并与文件值合并。将各环境的 values 文件纳入版本控制，可以让集群配置可重复。Secret 不应以明文 chart values 提交到 Git，应使用 ExternalSecrets 或 sealed values 等机制。升级时传入新 values，Helm 会计算清单差异并应用变更。考试任务会要求使用 values 安装、用新 values 升级并验证对象，这正是常见工作流程。

环境差异放在 values 文件中，不要复制分叉 chart。不要把 Secret 写入明文 values。

### 仓库可信度和维护方式也很重要

helm repo add 使用名称和 URL 注册 chart 仓库。helm repo update 会刷新索引。可以搜索候选 chart 和版本。自动化中应固定 chart 版本，避免浮动引用带来意外升级。仓库 URL 是供应链输入，应像容器镜像一样审查。场景中的团队为每个环境固定 exporter chart 版本，并将版本与 values 文件一并记录在 Git 中。Helm lint 可在 CI 打包前校验 chart。规范的打包方式能让平台安装可重复，而不是依赖工作站上的临时操作。

有意识地固定 chart 版本并刷新索引。浮动引用会带来意外变化。

验证时要用第二条命令读取集群当前状态，而不是只记得刚刚执行了什么 apply。演练 exporter release 回滚后，用 kubectl get 和 kubectl describe 检查对象，再查看任务要求的字段，例如 image、replicas、ready 数量、endpoint、binding 或 condition。要观察 rollout 和 readiness 是否收敛，不要把 API 接受请求当作集群已完成变更。控制器会异步协调，考试环境也会等待资源达到就绪状态。还要检查相邻对象：selector 错误的 Service、绑定到错误 PV 的 PVC、或选择错 Pod 的 NetworkPolicy，都可能成功 apply，却无法实现预期行为。将带时间戳的 kubectl 输出记录在工单中。性能考试中，控制器可见的状态才是有效证据，修复后的实际行为才是评分依据。

把 exporter release 回滚演练视为收敛过程，而不是单条命令。API server 接受清单只是开始。控制器、kubelet 和云集成组件都要完成协调，期望状态才会成为可观察行为。按对象类型构建第二来源验证：Deployment 查看 ReplicaSet 数量和 rollout 状态；Service 检查 DNS 响应和 EndpointSlice，不要只看 Service YAML；存储声明检查 Bound 状态，并确认 Pod 能成功挂载；Node 检查 condition 是否恢复为 Ready，以及 kubelet 日志是否不再出现原故障。如果来源之间的结果不一致，应以控制器可见的运行时状态为准，并在产生错误状态的配置源处修复。把命令输出和时间写入工单，让同事不依赖你的口头说明也能复现检查，再宣布完成。这样可以避免误把偶然成功的 apply 当作可靠操作。在限时考试中，先做最快的只读验证，再观察较慢的收敛过程。即使时间不够，也能先保存已取得的证据。

## 实际操作

安装监控 exporter release，升级它，再回滚一次错误变更。

1. 添加并更新 chart 仓库，然后搜索 exporter chart。
2. 使用环境 values 渲染 chart，并审查生成的清单。
3. 将 release 安装到 monitoring 命名空间并验证 Pod。
4. 使用新 values 升级，在 staging 中故意破坏一项设置并观察故障。
5. 回滚到之前的 revision，并验证服务恢复。

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update
helm template node-exporter prometheus-community/prometheus-node-exporter -f values-prod.yaml | head -40
helm install node-exporter prometheus-community/prometheus-node-exporter -n monitoring -f values-prod.yaml
helm history node-exporter -n monitoring
helm upgrade node-exporter prometheus-community/prometheus-node-exporter -n monitoring -f values-staging.yaml
helm rollback node-exporter 1 -n monitoring
```

先注册仓库，再搜索 chart；先渲染并检查对象，再安装。Values 文件承载不同环境的配置，无需复制 chart。History 记录 revision，可用于审计和回滚。通过 staging 中故意失败的升级验证回滚操作，重新应用已记录的正确 revision 并恢复服务。

| 命令 | 用途 | 验证方式 |
|---|---|---|
| helm template | 在本地渲染清单 | 审查 YAML 输出 |
| helm install | 创建 release | helm list，Pod 正常运行 |
| helm upgrade -f | 应用新 values | 新 revision 已部署 |
| helm rollback | 返回先前 revision | 查看历史并确认服务恢复 |

## 常见错误

- **不渲染 chart 就直接安装。** 意外对象发现得太晚。先渲染。
- **自动化中使用浮动 chart 版本。** 新版本可能突然安装。将版本固定在 Git 配置中。
- **把 Secret 放进明文 values 文件。** Git 历史会一直保留内容。使用外部 Secret 机制。
- **直接编辑 Helm 管理的线上对象。** 下一次升级可能覆盖或冲突。修改 values 后再升级。
- **从未演练回滚。** 凌晨也可能发生升级故障。先在 staging 练习回滚。

## 考试重点

- 使用 values 文件从 chart 安装集群组件。
- 升级 release 并管理 revision 历史。
- 将失败的 release 回滚到已记录的 revision。
- 固定 chart 版本并验证渲染后的清单。

## 小结

- 演练 exporter release 回滚前，先读取当前集群状态，再做变更。
- **Chart 会打包参数化的 Kubernetes 清单：** Helm chart 包含生成 Kubernetes 对象的模板和提供参数的 values 文件。
- **Release revision 历史支持回滚：** 每次安装、升级或回滚都会增加 release revision。
- **Values 文件表达环境差异：** -f 参数会在 chart 默认值上叠加 YAML 覆盖项。
- **仓库可信度和维护方式也很重要：** helm repo add 使用名称和 URL 注册 chart 仓库。
- 使用 describe 输出和就绪数量证明控制器可见的状态，不要只凭 apply 成功判断完成。
