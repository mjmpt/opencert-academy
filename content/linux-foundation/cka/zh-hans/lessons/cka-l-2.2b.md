---
id: cka-l-2.2b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.2]
lang: zh-hans
title: "Secret：处理敏感工作负载数据"
summary: "按类型创建和使用 Secret，结合 RBAC 与加密意识加以保护，并避免泄露敏感值。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/configuration/secret/
    title: "Secrets (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["unencrypted", "subPath", "imagePullSecrets"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/inject-data-application/distribute-credentials-secure/
    title: "Distribute credentials securely using Secrets (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["secretKeyRef", "defaultMode"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/configmap-secret/managing-secret-using-kubectl/
    title: "Managing Secrets using kubectl (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["--from-file", "create secret generic"]
---

:::brief 凭据轮换：工作进程仍在使用旧版本
一个报表工作进程从 Kubernetes Secret 读取凭据。凭据负责人在变更窗口前替换了值，但工作进程仍认证失败。事件记录需要证明工作进程引用了正确的对象与键、使用了替换后的值并恢复了访问。凭据本身不得出现在工单、终端记录或代码仓库中。
:::

## 选择合适的对象并限制使用范围

Secret 将敏感工作负载数据保存在独立的 Kubernetes API 对象中。应用专属值使用 Opaque Secret，仓库认证使用 `kubernetes.io/dockerconfigjson`，组件需要标准 TLS 证书和私钥字段时使用 `kubernetes.io/tls`。所选类型让 Kubernetes 或消费组件知道如何解释这些键，但它本身既不赋予工作负载访问权，也无法防止已有读权限的用户读取该 API 对象。

清单中 `data` 字段的值是 base64 编码，仅用于传输表示，因此编码后的值同样应视为敏感数据。`stringData` 允许提交明文字符串，但会把未编码值留在承载清单的文件或流水线载荷中。如果包含真实值，两种形式都不应提交进仓库。Kubernetes 支持为存储的 API 数据配置静态加密，请与集群负责人核实该配置，并在各命名空间围绕 Secret 访问设置最小权限 RBAC。存储保护与 API 授权同等重要，因为工作负载启动时仍需拿到可用凭据。

| 需求 | 引用或控制方式 | 运维影响 |
|---|---|---|
| 启动时向应用传入单个键 | `env[].valueFrom.secretKeyRef` | 注入更新后的环境变量值必须替换 Pod |
| 将单个键暴露为文件 | `volumes[].secret.items` 与只读挂载 | 文件投影可刷新，但进程必须重新打开或重读 |
| 为 kubelet 提供拉取镜像的仓库凭据 | `imagePullSecrets` | 与运行中容器内的应用认证相互独立 |
| 避免不必要的直接 API 读取 | 命名空间 RBAC 与工作负载隔离 | 仅消费投影卷的应用不需要 Secret 的 `get` 权限 |

除了谁能直接读取 Secret，还要审查谁能在命名空间内创建或修改 Pod。能够创建任意工作负载的运维人员对命名空间资源拥有较大访问权限。只给工作负载所需凭据，且只挂载到使用它的容器，辅助容器和调试访问也纳入同一审查范围。只读挂载控制的是写入，并不能阻止有权在容器内执行命令的人读取容器用户可访问的文件。

## 在不暴露敏感值的前提下改写官方文件示例

Kubernetes [kubectl Secret 指南](https://v1-37.docs.kubernetes.io/docs/tasks/configmap-secret/managing-secret-using-kubectl/#create-a-secret)演示了从文件创建 Secret，[安全凭据教程](https://v1-37.docs.kubernetes.io/docs/tasks/inject-data-application/distribute-credentials-secure/#set-posix-permissions-for-secret-keys)演示了投影 Secret 卷。下方示例针对训练工作负载更改了命名空间、对象名称和键名。请使用获准凭据渠道提供的临时文件，并在获准沙盒中已存在的 `stage` 命名空间运行，切勿将真实凭据复制到示例文件。

```bash
kubectl -n stage create secret generic report-credentials \
  --from-file=api-token=/path/to/training-token
kubectl -n stage describe secret report-credentials
```

无论源文件基名如何，`--from-file` 参数都会将其赋给键 `api-token`。命令返回创建结果，随后的 `describe` 仅列出标签、注解、类型及数据键名与长度。避免添加敏感注解。常规排查中不要以 YAML 或 JSON 形式请求完整对象。检查键名与长度只能说明键存在，不能证明消费进程已认证成功。

下方测试 Pod 仅确认预期文件可读。官方示例在 YAML 中使用八进制文件模式，本示例改用与八进制 `0400` 权限位相同的十进制 `256`，并在沙盒中以文件所有者身份运行临时 shell。在真实部署中，请选择与获准运行身份匹配的权限和属主；即使挂载路径正确，以不同 UID 运行的读者仍可能无法读取。

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: report-secret-check
  namespace: stage
spec:
  restartPolicy: Never
  containers:
    - name: check
      image: registry.k8s.io/busybox:1.27.2
      command: ["/bin/sh", "-c", "test -r /var/run/report-auth/token && echo mounted"]
      volumeMounts:
        - name: credentials
          mountPath: /var/run/report-auth
          readOnly: true
  volumes:
    - name: credentials
      secret:
        secretName: report-credentials
        defaultMode: 256
        items:
          - key: api-token
            path: token
```

将清单保存为 `report-secret-check.yaml`，应用后仅检查测试结果。该 Pod 在启动时验证可读性后立即退出，不会报告后续轮换事件。

```bash
kubectl apply -f report-secret-check.yaml
kubectl -n stage get pod report-secret-check
kubectl -n stage logs pod/report-secret-check
```

## 通过常规应用请求确认轮换生效

已挂载 Secret 更新后，常规卷投影会最终刷新，但单文件 `subPath` 挂载不会接收此类更新。将文件读入内存的运行中进程在重载前可能仍保留旧凭据。如果容器使用环境变量引用，则必须替换 Pod 才能注入新值。选择修复动作前先核实投递方式。协调轮换时，先让上游服务接受新值，再切换消费方、测试认证成功，最后按提供商流程吊销旧值。

如果容器无法启动，查看 Pod 事件。默认引用为必选，Secret 缺失或键名不匹配会阻止启动。镜像仓库认证失败通常与镜像拉取凭据有关，发生在应用启动前。容器运行后若文件缺失或不可读，检查所选键、目录路径和运行身份。应用认证还取决于上游服务中凭据是否处于激活状态。调用上游服务的获准健康检查可以区分挂载正常与认证正常。

:::predict 常规 Secret 卷已经包含了轮换后的值，但工作进程只在启动时读取凭据。工作进程是否已切换？
不一定。卷投影与进程是分开的。请使用应用的重载流程或替换其 Pod，然后在不记录敏感值的前提下验证认证。
:::

将认证失败报告视为症状证据，而不是 Kubernetes 移除了权限的证据。先从 Pod 模板引用和当前 Secret 元数据查起，对比 Pod 创建时间与轮换窗口，核实进程读取的是文件还是环境变量。如果上游认证测试仅在重启单个新副本后才成功，先将该副本与仍在失败的副本对比再滚动更新其余副本。这样可以在不记录 Secret 或放大权限的情况下定位启动缓存问题。

如果部署方式采用新的 Secret 名称，请在同一变更窗口内更新 Pod 模板引用，并记录所选名称或外部版本标识。删除旧对象前需确认哪些进程仍在引用它以及是否仍需保留回滚能力。不要把完整 Secret 对象复制到故障附件来证明新版本存在，时间戳、获准版本标识和成功的服务请求记录已经足够。

:::exam-lens 在不读出凭据值的前提下验证引用和结果
确认 Secret 类型、名称、键和命名空间。根据工作负载接口选择文件引用或环境变量引用，并通过事件或常规应用操作确认结果。
:::
