---
id: ckad-l-4.6
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.6
lang: zh-hans
title: 创建和使用 Secret
summary: 用 Secret 表示敏感配置、限制访问，并规划安全的使用与轮换。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/secret/
  title: Secrets (Kubernetes)
  checked: '2026-12-12'
  expect:
  - contains a small amount of sensitive data
- url: https://kubernetes.io/docs/tasks/inject-data-application/distribute-credentials-secure/
  title: Distribute Credentials Securely Using Secrets
  checked: '2026-12-12'
  expect:
  - secretKeyRef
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
计费 API 在启动时读取数据库密码和签名令牌。首次部署将这两个值都放在 ConfigMap 中，开发人员通过常规配置访问权限就能读取它们。安全团队要求改用 Secret 引用、限制访问，并制定轮换流程，避免将编码数据误认为受保护的数据。
:::

## 需要了解的内容

### Secret 用于表示敏感值

Kubernetes Secret 用于存储少量敏感数据，例如密码、令牌或密钥。Pod 可以将 Secret 数据作为环境变量使用，也可以通过挂载卷访问。Kubernetes Secret 是命名空间范围的对象。Pod 和 Secret 必须位于同一命名空间。对象类型会说明预期用途，但它本身不能保证数据在静态存储时的机密性，也不会限制哪些人可以读取对象。

常见的 `Opaque` 类型用于存储任意的用户定义键值对。其他类型用于特定用途，包括服务账号令牌和容器注册表凭据。应优先选择符合工作流用途的类型。在 YAML 或 JSON 表示中，Secret 的 `data` 值采用 base64 编码。Base64 是编码方式，不是加密方式。任何能读取编码值的人都可以将其解码。不要将明文凭据放入命令历史记录、源代码管理、支持工单或终端记录中。

### 创建和检查时避免泄露值

在本地设置中，`kubectl create secret generic` 接受字面值、文件或环境文件。使用 `--from-literal=password=...` 的命令可能会通过 shell 历史记录或进程检查暴露该值，具体取决于环境。更安全的运维工作流会从获批的 Secret 管理器或经过严格控制的文件中获取值，并应用清单，同时不提交 Secret 内容。集群管理员可以配置 Kubernetes 在静态存储时加密数据。RBAC 应限制对 Secret 的 `get`、`list` 和 `watch` 访问，因为这些动词可能暴露 Secret 值。

以下清单仅用于展示结构，不包含真实凭据：

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: billing-credentials
type: Opaque
stringData:
  database-user: billing_app
  database-password: replace-through-approved-secret-workflow
```

`stringData` 接受未编码的字符串，可用于创建或更新对象。API 服务器会将这些字符串转换为 Secret 的 `data` 表示。示例中的值是占位符，不得用作真实密码。在受保护的工作流中，应在部署时渲染实际值，并将渲染后的文件保留在 Git 之外。读取 Secret 时可能会显示编码值，应将这类输出视为敏感信息。

### 将单个键作为环境变量使用

当应用需要特定变量时，请使用 `secretKeyRef`。`envFrom.secretRef` 会导入 Secret 中的所有键。显式键引用可以限制传递给容器的值。Secret 或必需键缺失时，容器可能无法启动。可选引用会改变这种行为，应与应用的默认设置相符。Secret 更新后，环境变量在进程环境中仍保持不变；要让进程接收新值，必须重启 Pod。

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: billing-api
spec:
  containers:
    - name: api
      image: example.invalid/billing/api:v4
      env:
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: billing-credentials
              key: database-password
```

在真实工作负载中，应使用获批的镜像和注册表。不要将密码直接写入 Pod 清单。此引用会让值保留在 Secret 对象中，并在容器启动时将其注入该容器。当某个容器只需要单个凭据时，应避免使用范围较广的 `envFrom`，因为它会扩大容器的环境变量范围。

### 将 Secret 数据挂载为文件

Secret 卷会将每个选定的键投射为一个文件。对于从文件读取凭据的软件，这种方式很合适，也可以避免将值直接放入命令行。对于容器，卷是只读的。应有意设置文件权限，并且只挂载所需的键。Secret 更改后，投射卷可以更新，但应用必须检测更新后的文件或重新打开文件。`subPath` 挂载不会自动接收 Secret 更新。运行中的进程所使用的环境变量也不会更新。

```yaml
spec:
  containers:
    - name: api
      image: example.invalid/billing/api:v4
      volumeMounts:
        - name: credential-files
          mountPath: /var/run/billing
          readOnly: true
  volumes:
    - name: credential-files
      secret:
        secretName: billing-credentials
        items:
          - key: database-password
            path: db-password
        defaultMode: 0400
```

容器读取 `/var/run/billing/db-password`。Pod 规范会指定 Secret 和确切的键。不要将 Secret 挂载到多容器 Pod 中的每个容器。每个接收凭据的容器都会成为该凭据信任边界的一部分。为选定的每个容器分别设置 `volumeMount`，可以让审查人员清楚看到这个边界。

### 保护访问并规划轮换

使用最小权限 RBAC。工作负载通常只需要引用某个 Secret，不需要具备列出命名空间中所有 Secret 的权限。也要限制人员访问，并在可用时通过集群配置启用静态存储加密。应用日志绝不能输出密码或令牌。备份和诊断包可能包含 Secret 数据，因此需要采取同等的保护措施。

轮换分为两个阶段：更新 Secret，然后确保应用使用新值。对于通过环境变量使用 Secret 的情况，更新 Secret 后应推出替换 Pod。对于挂载卷，应等待投射数据更新，并确保应用可以重新加载数据，或者重启 Pod。凭据变更应与验证该凭据的外部系统协调。如果应用先更改，而数据库尚未接受新密码，请求可能会失败。如果外部服务支持分阶段双凭据流程，则可以减少停机时间。

## 示例

计费团队在维护窗口期间轮换数据库密码。当前 Deployment 通过 `secretKeyRef` 引用 `billing-credentials`。运维人员首先确认 Secret 名称、键、命名空间和 Deployment 引用，且不打印值。获批的 Secret 交付流程会更新 Secret。随后，运维人员触发受控的 Deployment 滚动更新，并等待所有副本进入 Ready 状态。合成健康检查确认应用已通过数据库身份验证。如果滚动更新失败，运维人员会遵循事件处理流程恢复服务并联系数据库负责人，而不是反复解码和复制密码。

对于从密码文件读取密码的应用，运维人员会将 `database-password` 单独挂载到 `/var/run/billing` 下。应用文档说明应用会在每次建立新连接时重新打开文件，因此无需重启即可使用投射更新。运维人员仍需确认观察到文件更新，并验证新连接成功。如果挂载使用 `subPath`，文件不会自动接收更新。在这种设计中，Secret 更新后重启 Pod 是更安全的做法。

轮换之前，集群管理员会检查静态存储加密和 RBAC。工作负载身份没有列出 Secret 的广泛权限。支持团队的日志会隐藏凭据值。这些控制措施很重要，因为 base64 输出可以还原，而读取权限会暴露底层值。Secret 对象是 Kubernetes API 中处理敏感配置的一种机制，它本身并不是完整的 Secret 管理方案。

## 比较：Secret 和 ConfigMap

| 关注点 | Secret | ConfigMap |
| --- | --- | --- |
| 预期内容 | 密码等敏感数据 | 非机密配置 |
| Pod 使用方式 | 环境变量引用或卷文件 | 环境变量引用或卷文件 |
| `data` 中的编码 | Base64 表示，不是加密 | 文本值或 binaryData |
| 访问控制 | RBAC 和加密设置至关重要 | 仍受命名空间访问控制约束 |
| 如何采用更新 | 环境变量需要替换 Pod；卷的行为取决于挂载方式和应用 | 同样需要考虑环境变量和投射文件 |

:::warning 常见问题
- **把 base64 当作加密。** 它是可逆编码。应保护 API 访问权限并启用静态存储加密。
- **将凭据放入源代码管理。** 使用获批的 Secret 交付流程，并将渲染后的值保留在 Git 之外。
- **认为 Secret 类型本身会限制访问。** RBAC 决定谁可以读取对象。
- **不必要地使用范围较广的 `envFrom`。** 显式键引用只会暴露所需的值。
- **认为环境变量可以原地轮换。** 应替换 Pod，让进程接收新值。
- **使用 `subPath`，却期待文件自动更新。** 这种挂载不会自动接收投射更新。
- **将凭据挂载到每个 sidecar。** 每个容器只能获得其所需的凭据访问权限。
- **只检查滚动更新状态，不检查身份验证。** 应确认应用能够使用轮换后的凭据。
:::

:::exam-lens 考试重点
创建通用 Secret，并通过环境变量引用或卷使用选定的键。根据预期敏感程度区分 Secret 和 ConfigMap。请记住，base64 不会加密数据，而且 Secret 访问仍受 RBAC 和集群加密配置控制。遇到轮换任务时，应判断应用如何接收值，以及需要重启或重新加载什么。确保被引用的对象和键存在于 Pod 所在的命名空间中，并避免在清单或诊断输出中暴露值。

Secret 用于表示敏感配置，但安全处理还需要最小权限访问、受保护的交付流程以及适当的静态存储加密。只通过环境变量或挂载文件传递所需的键。轮换后，环境变量需要替换 Pod；投射文件能否生效则取决于挂载类型和应用的重新加载行为。应同时验证滚动更新和真实的身份验证操作。
:::

## 总结

- Secret 用于表示敏感值，但 base64 编码不会加密数据。
- 使用最小权限 RBAC 和集群静态存储加密设置限制 Secret 访问。
- 通过 `secretKeyRef` 传递所需的键，或将选定的键挂载为文件。
- 轮换后，环境变量需要替换 Pod；投射卷能否更新取决于重新加载行为。
- 工作负载采用轮换后的凭据后，应确认真实的身份验证操作成功。

```oca-lab
{
  "id": "ckad-secret-rotation-triage",
  "type": "branch",
  "title": "追查凭据轮换故障",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Secret 和 Deployment 引用都正确，但新 Pod 仍无法通过身份验证。选择下一项检查，以区分进程配置过期和授权问题。",
      "choices": [
        {
          "label": "授予应用 cluster-admin 权限，使其能够读取所有 Secret。",
          "verdict": "avoid",
          "outcome": "应用获得了不必要的集群权限。",
          "explain": "这会扩大访问范围，也无法确认应用是否已加载轮换后的凭据。"
        },
        {
          "label": "比较当前 Pod 的启动时间和环境变量引用与滚动更新情况，然后在不暴露值的前提下测试一个新 Pod。",
          "verdict": "best",
          "outcome": "可确认轮换后进程是否已重启。",
          "explain": "检查基于环境变量的配置是否仍由旧进程持有。如果 Pod 是新建的，继续到第二个节点并验证已授权的操作。",
          "next": "resolution"
        }
      ]
    },
    "resolution": {
      "prompt": "确认工作负载是新建的之后，身份验证仍然失败。事件中没有挂载错误。下一项范围最小的检查是什么？",
      "choices": [
        {
          "label": "在共享的事件频道中打印 Secret 值以便比较。",
          "verdict": "avoid",
          "outcome": "事件频道中暴露了凭据。",
          "explain": "避免泄露。比较引用，并在不显示凭据内容的情况下执行真实身份验证检查。"
        },
        {
          "label": "验证应用引用的 Secret 键，并使用重启后的进程执行身份验证检查。",
          "verdict": "best",
          "outcome": "可验证运行中的应用实际使用的键。",
          "explain": "确认应用使用了预期的键并能够完成身份验证，同时确保值不会进入日志。"
        }
      ]
    }
  }
}
```

:::predict 数据库凭据轮换后，新建的 Pod 能够启动，但身份验证失败。Secret 对象已有新值，Deployment 也引用了正确的 Secret 名称。首先应检查哪种潜在原因，哪些证据可以确认？

检查 Pod 是否确实已替换，以及应用是否重新加载了凭据。环境变量在容器启动时固定。比较当前 Pod 的创建时间和引用，然后使用新启动的进程验证身份验证，不要打印凭据。
:::
