---
id: cka-l-1.4b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.4]
lang: zh-hans
title: "用 Kustomize overlay 管理环境差异"
summary: "不使用 Helm Chart，通过 Kustomize 的 base 与 overlay 渲染环境专属清单。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/
    title: "Declarative Management of Kubernetes Objects Using Kustomize (Kubernetes)"
    checked: 2026-12-23
    expect: ["Declarative Management of Kubernetes Objects Using Kustomize"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_diff/
    title: "kubectl diff (Kubernetes)"
    checked: 2026-12-23
    expect: ["kubectl diff", "kustomize"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 变更工单: 消除三套环境间的 YAML 复制漂移
某应用团队为 `dev`、`staging` 和 `production` 分别维护独立的原始 Kubernetes YAML 目录。每次在 `staging` 修改容器端口、存活探针或安全上下文时，都要手动同步到另外两个目录。上季度已发生两次生产环境遗漏探针路径更新。请将公共清单整合到单个 Kustomize `base/` 目录，仅在小型 overlay 中保留环境差异(命名空间、副本数、镜像标签与资源限制)。
:::

## Base 保存与环境无关的公共定义

Kustomize 直接内置于 `kubectl` 中(通过 `-k` 与 `kubectl kustomize`)，因此在 CKA 考试环境或精简跳板机上无需安装额外二进制。与在 YAML 中插入 `{{ .Values.replicas }}` 占位符的模板工具不同，Kustomize 处理的是**合法的纯 Kubernetes 清单**。每个 base 文件都可以独立校验、阅读和应用。

标准目录结构将公共资源与环境专属覆盖分离开:

```text
app/
├── base/
│   ├── kustomization.yaml
│   ├── deployment.yaml
│   ├── service.yaml
│   └── configmap.yaml
└── overlays/
    ├── staging/
    │   ├── kustomization.yaml
    │   └── patch-replicas.yaml
    └── production/
        ├── kustomization.yaml
        └── patch-replicas.yaml
```

`base/kustomization.yaml` 在 `resources:` 下声明公共清单。保持 base 严格环境中立，不要在 base 中硬编码生产副本数、预发域名或客户专属密钥。修改应用行为的 Pull Request 只需改一次 `base/`，所有 overlay 会自动继承变更。

## Overlay 叠加命名空间、转换器与补丁

overlay 目录包含自己的 `kustomization.yaml`，通过 `resources:` 引用 `../../base`，并仅声明该环境的差异项。无需编写完整补丁文件，以下内置转换器即可覆盖大多数日常调整:

- `namespace`: 将从 base 渲染出的所有命名空间级对象放入目标命名空间(例如 `staging` 或 `production`)。
- `namePrefix` 与 `nameSuffix`: 为资源名称添加前缀或后缀，适合在同一命名空间部署两套实例。
- `labels`(旧称 `commonLabels`): 为资源统一添加环境标签。注意修改现有 Deployment 的选择器标签会触发不可变字段报错。
- `images`: 集中替换容器镜像仓库地址、标签或摘要，无需直接编辑 Deployment YAML。
- `replicas`: 覆盖指定 Deployment 或 StatefulSet 的 `spec.replicas`。

需要精细修改资源请求、环境变量或探针参数时，使用 `patches:` 列表。Kustomize 同时支持 **strategic merge patch**(匹配目标 `apiVersion`、`kind`、`metadata.name` 的局部 YAML)与 **JSON 6902 patch**(基于 JSON Pointer 路径的显式 `op: replace`、`add`、`remove` 操作)。

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: staging
resources:
  - ../../base
images:
  - name: registry.example.com/payments/api
    newTag: v2.4.1-rc2
replicas:
  - name: payments-api
    count: 2
patches:
  - path: patch-resources.yaml
```

保持 `patch-resources.yaml` 精简，使评审者一眼就能看清与 base 的差异。差异越小，评审越快，也越容易在进入生产前发现误改。

## Generator 生成带内容哈希的 ConfigMap 与 Secret

普通 `ConfigMap` 的一个常见运维问题是，原地修改数据后，挂载该 ConfigMap 的 Pod 不会自动重启。Kustomize 通过 `configMapGenerator` 和 `secretGenerator` 解决这一问题。

用 `configMapGenerator` 定义 ConfigMap 时，Kustomize 会根据内容计算短哈希并追加到资源名后(例如 `app-config-8k2m9f4t7b`)，同时自动更新 Deployment 和 Pod 中的引用。Git 中的值变化后，下次 `kubectl apply -k` 会创建新哈希命名的 ConfigMap 并更新 Deployment 的 Pod 模板，自动触发滚动更新。

:::warning 注意 namePrefix 对硬编码 DNS 或脚本的影响
启用 `namePrefix: staging-` 会将 Service 名从 `payments-api` 改为 `staging-payments-api`。Kustomize 会更新它能识别的清单内部引用，但外部 Ingress 注解、应用配置字符串和监控查询中写死的 `payments-api` 不会自动改写。在现有工作负载启用前缀前请仔细核查渲染输出。
:::

## 应用前先渲染并对比差异

Kustomize 同样需要遵循“先渲染审查”的规范。在未查看渲染结果和线上差异前，不要直接对生产 overlay 执行 `kubectl apply -k`:

```bash
kubectl kustomize overlays/staging/ | head -60
kubectl diff -k overlays/staging/
kubectl apply -k overlays/staging/
kubectl rollout status deployment/payments-api -n staging
```

`kubectl kustomize` 在本地输出完整清单而不访问 API 服务器；`kubectl diff -k` 向目标集群发起服务端 dry-run 并展示逐行 unified diff。若补丁引用了 base 中不存在的 Deployment 名称，Kustomize 会在渲染阶段直接报错，避免静默创建不完整对象。

| 对比维度 | Helm | Kustomize |
|---|---|---|
| 编写模型 | Go 模板 + `values.yaml` | 纯 YAML base + overlay 补丁 |
| 是否内置于 `kubectl` | 否(需独立 `helm` CLI) | 是(`kubectl apply -k`、`kubectl kustomize`) |
| 集群内发布历史 | 有(支撑 `helm rollback` 的 Secret) | 无(回滚依赖 Git/CI 历史) |
| 主要优势 | 打包复杂第三方应用与 Operator | 定制自有清单与 GitOps 多环境管理 |

:::predict 你修改了由 `configMapGenerator` 管理的 ConfigMap 中的一个键，并运行 `kubectl apply -k overlays/staging/`。为何 `deployment.yaml` 未修改却立刻触发了滚动更新？
Kustomize 对更新后的 ConfigMap 内容重新计算哈希并生成了新名称，同时重写了 Deployment Pod 模板里的引用。Pod 模板变化后，Deployment 控制器自动启动滚动更新。
:::

## 有意识地选择 Helm 或 Kustomize

生产平台通常会同时使用两者，因此它们归属同一 CKA 考核目标。安装提供参数化 Chart 且需要集群内版本记录和 `helm rollback` 的第三方组件(如 Ingress 控制器、监控组件、Operator)时，优先选择 **Helm**。管理自有应用清单跨环境差异且不想引入模板语言时，选择 **Kustomize**。

避免对同一个线上对象混用手动 `kubectl edit`、Helm 升级和 Kustomize 应用。为每个对象确定唯一真实来源，防止控制器与流水线互相覆盖字段。

## 常见 overlay 与补丁错误排查

`kubectl kustomize` 渲染失败时会直接拒绝有歧义或缺失的目标，请逐行阅读报错:

- **No resource matches patch target**: 检查 strategic merge patch 的 `apiVersion`、`kind`、`metadata.name` 是否与 base 对象完全一致(包括父级 kustomization 附加的 `namePrefix`)。
- **应用时提示 selector 不可变**: 使用 `commonLabels` 或改动选择器标签会修改现有 Deployment 的 `spec.selector.matchLabels`，被 Kubernetes 拒绝。仅追加元数据标签时使用 `labels` 配合 `includeSelectors: false`。
- **找不到 base 路径**: `resources:` 中的路径相对于当前 `kustomization.yaml` 所在目录。确认 `../../base` 指向含有合法 `kustomization.yaml` 的目录。
- **修改源文件后 ConfigMap 未触发重启**: 若 ConfigMap 放在普通 `resources:` 而非 `configMapGenerator` 中，改动不会重启 Pod。需要内容哈希滚动更新时请迁移到 `configMapGenerator`。

在 CI 中校验 overlay 时，可将 `kubectl kustomize <overlay>` 的输出通过管道传给 `kubectl apply --dry-run=server -f -`，或直接对目标集群执行 `kubectl diff -k <overlay>`，在 PR 评审阶段提前拦截模式错误。

:::exam-lens 熟悉 -k 参数与 kustomization.yaml 字段
考试时记住 `kubectl apply -k <dir>`、`kubectl delete -k <dir>`、`kubectl diff -k <dir>` 和 `kubectl kustomize <dir>`。能够手写包含 `resources`、`namespace`、`images`、`replicas`、`patches` 或 `configMapGenerator` 的小型 `kustomization.yaml`，应用前先渲染查看，最后确认 Pod 就绪状态与命名空间位置。
:::
