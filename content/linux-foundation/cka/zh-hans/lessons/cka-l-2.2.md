---
id: cka-l-2.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.2]
lang: zh-hans
title: "ConfigMap：为工作负载提供外部配置"
summary: "从字面值和文件创建 ConfigMap，将其作为卷或环境变量挂载，并安全更新使用方。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/configuration/configmap/
    title: "ConfigMaps (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["subPath", "environment variables", "immutable"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/configure-pod-configmap/
    title: "Configure a Pod to use a ConfigMap (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Add ConfigMap data to a specific path", "ConfigMapKeyRef"]
---

:::brief 变更窗口：保持镜像不变，调整报表间隔
库存报表服务读取 `/etc/report-config` 下的配置文件。同一个工作负载中的另一个容器从环境读取 `REPORT_LEVEL`。两项设置都来自同一命名空间中的 ConfigMap。故障记录显示文件已经更新，可环境变量仍是旧值。需要区分两种配置交付方式，并验证哪些进程确实采用了新配置。
:::

## 根据应用的输入方式选择 ConfigMap 引用

ConfigMap 是命名空间级 API 对象，用来保存无需按机密管理的配置。`data` 存放 UTF-8 字符串，`binaryData` 存放二进制值。值既可以是直接填写的内容，也可以来自文件。使用卷时，一个键可以包含带换行的完整应用配置文件。`data` 中的值是字符串，即使应用会按秒数解析，也应在 YAML 中把 `"30"` 写为字符串。

Pod 可以通过 `env[].valueFrom.configMapKeyRef` 读取单项设置，指定 ConfigMap 键和应用所需的环境变量名。`envFrom` 可以批量导入整个 ConfigMap，仍然受环境变量名称和重名处理规则约束。应用只需一两项，或者已经定义了预期名称时，使用单项引用。应用需要读取文件，或者需要独立验证文件是否投影到 Pod 时，使用卷。

| 消费方式 | 合适的场景 | 原地更新 ConfigMap 的效果 |
|---|---|---|
| `configMapKeyRef` | 把一个值对应到指定环境变量 | 正在运行的进程继续使用启动时读取的值 |
| `envFrom` | 多项设置的键已经符合应用的环境变量名 | 替换 Pod 后才注入新值 |
| 将 ConfigMap 卷挂载为目录 | 一个或多个配置文件 | kubelet 会更新投影文件，应用是否重新读取需另行确认 |
| 使用 `subPath` 挂载 ConfigMap 卷的一部分 | 保留目标目录其余内容，提供一个固定文件 | ConfigMap 后续更新不会反映到该挂载文件 |

具有相应授权的程序也可以通过 API 直接读取 ConfigMap，这属于另一种集成。对于普通的卷或环境引用，对象必须与 Pod 位于同一命名空间。若配置是必需的，在创建 Pod 前先创建对象。可选引用允许缺少配置时继续启动，启用前要确认应用能安全使用默认值。

## 按照上游卷示例投影指定的键

Kubernetes 的 [ConfigMap 卷教程](https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/configure-pod-configmap/#add-configmap-data-to-a-specific-path-in-the-volume)使用 `items` 将键映射到文件名。本示例把该方法用于报表工作负载，并将另一个键注入环境变量。测试 Pod 只打印两项非敏感设置并退出。请使用具有 `stage` 命名空间的授权沙箱。为挂载单独预留一个目录，因为挂载卷会遮盖镜像原本在该目录中的文件。

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: report-settings
  namespace: stage
data:
  log-level: info
  report.ini: |
    interval=30
---
apiVersion: v1
kind: Pod
metadata:
  name: report-config-check
  namespace: stage
spec:
  restartPolicy: Never
  containers:
    - name: check
      image: registry.k8s.io/busybox:1.27.2
      command: ["/bin/sh", "-c", "printf 'REPORT_LEVEL=%s\\n' \"$REPORT_LEVEL\"; cat /etc/report-config/worker.ini"]
      env:
        - name: REPORT_LEVEL
          valueFrom:
            configMapKeyRef:
              name: report-settings
              key: log-level
      volumeMounts:
        - name: config
          mountPath: /etc/report-config
          readOnly: true
  volumes:
    - name: config
      configMap:
        name: report-settings
        items:
          - key: report.ini
            path: worker.ini
```

将两份 YAML 文档保存为 `report-config-check.yaml`。数据键名为 `report.ini`，容器在挂载目录中看到的文件名是 `worker.ini`。由于 `items` 只选择这一项，Kubernetes 不会在目录中另建 `log-level` 文件。Pod 通过单独的环境变量引用读取该值。对容器来说，投影文件是只读的。应在 ConfigMap 中修改配置，或者新建一版 ConfigMap 并更改引用。

```bash
kubectl apply -f report-config-check.yaml
kubectl -n stage get pod report-config-check
kubectl -n stage logs pod/report-config-check
```

预期输出包含 `REPORT_LEVEL=info` 和 `interval=30`。这个一次性 Pod 只提供当时的证据，已经结束的 Pod 不会报告后续修改。对于正在运行的服务，检查运行中 Pod 的文件，或者执行受支持的重新加载后观察应用结果。某些应用只在启动时读取文件，即使文件已经变化也需要更新 Pod。API 显示的状态可以和已有进程使用的配置不同。

## 从应用侧验证更新是否生效

应用变更后，在正确的命名空间重新读取 ConfigMap。目录挂载需要经过 kubelet 同步和缓存传播，更新并非即时生效。确认预期文件出现在正确的容器中，再排查应用行为。如果文件值已变，报表间隔却没有改变，检查应用能否重新加载配置。对于只能在启动时读取配置的程序，按批准流程执行 Deployment 重启。

对于环境变量引用，修改 Pod 模板或按批准的重启流程创建替换 Pod。`kubectl rollout restart deployment/<name>` 可以触发替换，同时保持当前对象引用。声明式流水线也可以采用带版本名的新 ConfigMap，例如 `report-settings-v2`，再更新 Deployment 引用。这样可以把配置对象与模板修订版本关联。保留之前的版本，直到确认引用方和回滚要求都允许删除。

不可变 ConfigMap 的数据不能原地编辑。需要改变内容时，创建另一个 ConfigMap，再修改使用方的引用。工作负载仍在引用旧名称时，删除并用同名对象重建可能造成中断。采用带版本的对象名，还可以在替换 Pod 前并列核对新旧配置。

如果测试 Pod 没有启动，查看 `kubectl -n stage describe pod report-config-check` 的事件。区分找不到对象、缺少非可选键与镜像问题。对象只存在于另一个命名空间时，现象可能与名称拼写错误相同。逐项核对命名空间、对象名称和键名。如果来源正确，运行中的 Pod 却继续看到旧文件，先检查卷是否使用 `subPath`，再调查缓存传播。

如果团队在一次滚动更新期间原地修改共享 ConfigMap，两台在不同时刻启动的副本可能读取不同的值，即使镜像和模板相同。若配置必须在所有副本中一致，应把它纳入发布流程。核对新修订版本每个 Pod 的配置版本，并在宣布配置一致前确认旧端点已退出服务。

:::predict API 显示新的 `log-level`，容器在变更前已经启动，并通过 `configMapKeyRef` 获取 `REPORT_LEVEL`。不替换 Pod 时，哪一部分发生变化？
API 中的 ConfigMap 已更新。已传给容器进程的环境变量保持原值。替换 Pod 后才会在启动时获取新值。
:::

:::exam-lens 先确认应用需要什么接口，再选择注入方式
核对命名空间、键和目标路径。环境引用提供启动时配置。目录挂载可以更新文件，进程还需要自行读取刷新后的内容。
:::
