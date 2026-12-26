---
id: ckad-l-4.5
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.5
lang: zh-hans
title: ConfigMaps 用于应用程序配置
summary: 在 ConfigMaps 中存储非机密设置，并将所选值作为环境变量或文件供容器使用。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/configmap/
  title: ConfigMaps (Kubernetes)
  checked: '2026-12-12'
  expect:
  - store non-confidential data in key-value pairs
- url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-pod-configmap/
  title: Configure a Pod to Use a ConfigMap
  checked: '2026-12-12'
  expect:
  - Configure a Pod to Use a ConfigMap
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
一家地区新闻服务将编辑端点和缓存时长保存在镜像文件中。当前，常规配置变更需要重新构建并推广应用程序镜像，导致无害的更改也要延迟。平台团队希望使用一个有版本记录的配置对象，让指定容器能够使用它，并在发布期间验证配置。
:::

## 您需要了解的内容

### ConfigMaps 保存非机密配置

ConfigMap 将非机密数据存储为键值对。它将设置与容器镜像分离，使同一个镜像能够在开发和生产环境中使用不同的端点或功能设置。ConfigMap 属于命名空间，因此 Pod 可以引用其所在命名空间中的 ConfigMap。ConfigMap 不是安全存储。请勿在其中放入凭据、私钥或令牌。

data 字段包含 UTF-8 字符串。binaryData 字段用于存储经过 base64 编码的二进制值。一个键可以通过多种方式提供给容器：作为单个环境变量、作为一组环境变量、作为挂载卷，或作为根据某个值组装的命令参数。请选择进程所需的提供方式。读取配置文件的进程不会自动解析环境变量，而读取环境变量的进程也不会检查任意挂载文件。

### 以声明式方式创建 ConfigMap

如果配置需要纳入经过审查的源代码管理，请使用清单。对于简单值，也可以使用 `kubectl create configmap` 导入字面值或文件。`--from-file` 形式默认使用文件名作为键，除非指定了显式键。将对象连接到工作负载之前，请检查生成的对象。避免将私密内容放入命令历史记录或提交到公共仓库的清单中。

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: newsroom-settings
data:
  EDITION: regional
  CACHE_SECONDS: "45"
  application.yaml: |
    endpoint: https://api.example.invalid
    retries: 3
```

此示例包含三个键。`application.yaml` 是一个包含多行内容的字符串值。将看起来像数字的缓存时长加上引号，可以使其保持为字符串，这与环境变量和文本配置的使用方式一致。此处的主机名仅用于示例。生产清单应包含经该环境批准的真实服务端点。

### 将所选键作为环境变量使用

使用 `env` 和 `valueFrom.configMapKeyRef`，可以控制容器接收哪些键，以及这些键对应的变量名称。`envFrom.configMapRef` 会从所引用的 ConfigMap 导入所有符合条件的键。第一种方式更明确，可在 ConfigMap 增长时限制意外暴露。第二种方式适用于专为单个进程创建的 ConfigMap。如果缺少必需的键，容器将无法成功启动；`optional: true` 会改变缺少对象或键时的处理方式，应谨慎决定是否使用。

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: edition-preview
spec:
  containers:
    - name: web
      image: nginx:1.27
      env:
        - name: EDITION
          valueFrom:
            configMapKeyRef:
              name: newsroom-settings
              key: EDITION
        - name: CACHE_SECONDS
          valueFrom:
            configMapKeyRef:
              name: newsroom-settings
              key: CACHE_SECONDS
```

容器可以在其进程环境中看到这些值。修改 ConfigMap 不会改变已经运行的进程中的环境变量。请替换或重启 Pod，使新创建的容器获得更新后的值。通常，Deployment 发布比逐个手动删除 Pod 更安全，因为其控制器会维持期望的副本数。

### 将 ConfigMap 挂载为文件

如果软件需要文件，请使用 `configMap.name` 定义卷，然后将其挂载到应用程序配置目录。默认情况下，每个键都会成为一个文件，文件名为键名，文件内容为对应的值。`items` 可以选择键并将它们映射到特定路径。`defaultMode` 用于控制文件权限。卷挂载可能会遮住挂载路径下已有的文件，因此请选用专用目录，或谨慎规划 subPath 挂载。

```yaml
spec:
  containers:
    - name: web
      image: nginx:1.27
      volumeMounts:
        - name: settings
          mountPath: /etc/newsroom
          readOnly: true
  volumes:
    - name: settings
      configMap:
        name: newsroom-settings
        items:
          - key: application.yaml
            path: app.yaml
```

此处 `/etc/newsroom/app.yaml` 会接收 `application.yaml` 的值。容器以只读方式挂载该文件。更新 ConfigMap 后，kubelet 最终会更新投射的 ConfigMap 卷数据，但应用程序可能需要重新打开或重新加载文件。`subPath` 挂载不会自动接收更新。为了获得可预测的发布行为，请对 ConfigMap 名称进行版本管理，或在配置更改时触发 Deployment 发布。

### 安全地更新和验证配置

配置更改应有可审查的来源、明确的目标工作负载以及运行时检查。更新清单并应用后，检查对象和 Pod 模板。使用 `kubectl describe configmap newsroom-settings` 查看键和元数据，并使用 `kubectl get pod edition-preview -o yaml` 查看引用和挂载。虽然 ConfigMap 明确用于存储非机密数据，但仍应避免在共享终端中打印敏感值。

如果通过 Deployment 提供更改，请修改其 Pod 模板或使用团队的发布机制。`kubectl rollout status deployment/newsroom` 会报告控制器的进度。确认新 Pod 已就绪，并确认应用程序报告了预期版本。API 接受 ConfigMap 更新，并不能证明进程已重新加载配置。请检查实际使用方的行为，并保留之前配置的回滚点。

## 示例

在一次计划中的地区发布期间，团队将 `EDITION` 从 `global` 改为 `regional`，并缩短缓存时长。当前 Pod 通过环境变量使用 `EDITION`。操作人员更新并应用 ConfigMap，但现有进程仍报告 `global`。这是预期行为，因为环境变量是在容器启动时设置的。操作人员更新 Deployment 模板或启动受控发布，等待副本可用，然后检查应用程序端点是否返回地区版本的响应。

对于基于文件的设置，应用程序会在启动时读取 `/etc/newsroom/app.yaml`。团队在 `/etc/newsroom` 挂载 ConfigMap 卷。如果将整个目录挂载到镜像提供的默认文件所在目录之上，这些已有文件会从容器视图中被遮住。使用专用目录可以避免这个意外。如果只需替换一个文件，`items` 可以映射特定键。subPath 挂载可以避免遮住整个目录，但 ConfigMap 更改时它不会刷新。因此，操作人员会在更新该文件时重启工作负载。

团队也会处理回滚。他们将清单存储在版本控制中，并在应用前审查差异。如果新端点导致错误，他们会恢复先前的数据、滚动更新 Deployment，并确认先前的端点能够正常工作。这是配置回滚，而不是镜像回滚，因为镜像本身没有变化。将这两个发布维度分开，可以更清楚地判断原因和恢复路径。

## 比较：环境变量和卷文件

| 方式 | 最适用的情况 | 更新行为 | 常见问题 |
| --- | --- | --- | --- |
| `configMapKeyRef` | 进程需要一个指定名称的环境变量 | 现有进程的环境保持不变 | 值更改后需要重新创建 Pod |
| `envFrom` | 进程需要专用 ConfigMap 中的大多数键 | 现有进程的环境保持不变 | 导入的键可能超出预期 |
| ConfigMap 卷 | 应用程序读取配置文件 | 投射的文件最终会更新 | 应用程序可能不会重新加载；挂载可能遮住文件 |
| ConfigMap `subPath` 挂载 | 必须让单个文件出现在确切路径 | 不会自动接收更新 | 更改后需要重启 Pod |

:::warning 常见问题
- **将凭据放入 ConfigMap。** ConfigMap 用于存储非机密数据。敏感值应使用 Secret。
- **期望环境变量自动刷新。** 环境变量在容器启动时固定。请滚动更新 Pod 以使用新值。
- **挂载到已有内容的目录上。** 挂载可能会遮住镜像中的文件。请选择专用路径。
- **假设 subPath 会更新。** subPath 挂载不会自动接收投射数据更新。更改后请重启 Pod。
- **将 `envFrom` 用于包含无关键的 ConfigMap。** 所有符合条件的键都会被导入。如果 ConfigMap 由多个用途共享，请优先使用显式引用。
- **将 API 接受更新与应用程序采用配置混为一谈。** 请验证 Pod 和应用程序状态，而不只是检查 ConfigMap 对象。
- **键名含义模糊。** 请保持名称稳定且含义明确，尤其是在多个团队共同负责相邻设置时。
:::

:::exam-lens 考试重点
要识别 ConfigMap 如何将非机密配置与镜像内容分离。给定一个清单时，判断数据是通过环境变量还是文件传递给容器。明确选择键，将 ConfigMap 挂载为卷，并理解为什么更新 ConfigMap 后现有环境不会改变。检查 ConfigMap 是否位于 Pod 所在的命名空间中，并确认引用的键名完全匹配。对于文件更新，请考虑应用程序是否会重新加载数据，以及 subPath 是否会阻止投射数据更新。

ConfigMap 用于存储非机密字符串配置。Pod 可以将键作为环境变量使用，也可以将其作为文件放在挂载卷中。要更改环境变量值，需要使用新的容器；subPath 挂载的文件不会自动接收投射数据更新。请让 ConfigMap 专用于特定用途，在适当路径挂载，并验证发布和应用程序行为。
:::

## 总结

- ConfigMap 将非机密配置存储为键值对。
- 使用 `configMapKeyRef` 设置所选环境变量，使用 `envFrom` 导入专用 ConfigMap 中的键。
- ConfigMap 卷会将键投射为文件，而挂载可能会遮住镜像中的现有文件。
- 要更改环境变量，需要替换 Pod；`subPath` 文件不会自动更新。
- 更改配置后，请验证发布和应用程序行为。

:::predict Deployment 在 ConfigMap 更新后仍显示 Ready，但诊断端点显示旧的功能模式，Pod 环境中仍有 `MODE=legacy`。现在 ConfigMap 中是 `MODE=stable`。哪种机制能解释这些证据，管理员接下来应验证什么？

进程环境是在容器启动时设置的，因此更新 ConfigMap 不会改变现有环境。确认 Pod 使用了预期的 ConfigMap 键，然后滚动更新以替换 Pod，并验证新进程环境和应用响应。
:::
