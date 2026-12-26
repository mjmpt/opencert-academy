---
id: ckad-l-3.4
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-3.4
lang: zh-hans
title: 容器日志中的请求故障追踪
summary: 容器日志中的请求故障追踪。涵盖运维决策、命令使用、验证方法和常见故障模式。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/cluster-administration/logging/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - logs are particularly useful for debugging problems
- url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_logs/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - Print the logs for a container in a pod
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
某区域票务平台部署了一个新的支付适配器。其中一个副本间歇性返回 HTTP 500 响应，但由于其他副本继续处理流量，Deployment 仍保持可用。事件响应人员需要获取故障 Pod 的准确容器输出，包括重启后的上一个进程实例，同时避免将应用程序日志与 Kubernetes 事件混淆。
:::

## 您需要了解的内容

### kubectl logs 读取的内容
容器日志是通过容器运行时和节点日志路径提供的进程输出。`kubectl logs` 会向 API 服务器请求 Pod 的容器日志流。基本形式为 `kubectl logs POD -n NAMESPACE`。对于包含多个容器的 Pod，请指定 `-c CONTAINER`，否则客户端可能会要求您选择一个容器。`kubectl logs deployment/NAME` 可以通过工作负载资源选择一个 Pod，但在诊断时，如果各副本表现不同，您应确认具体的 Pod 和容器。

Pod 并非永久日志存档。容器重启后，当前日志流通常指向当前容器实例。`--previous` 选项会请求上一个已终止的容器实例的日志，前提是该日志仍然可用。如果新实例只输出了几行启动信息，这对排查崩溃循环很有帮助。如果 Pod 已被替换，或者上一个容器的日志已轮转或删除，节点可能无法再提供之前的输出。集群范围的保留、索引和长期存储需要依赖这条简单命令之外的日志架构。

## 实际工作方式

### 有针对性的调查
首先找到故障副本，并确认它的容器名称和重启次数：

```sh
kubectl get pods -n payments -l app=payment-adapter -o wide
kubectl describe pod payment-adapter-6dcf8d7f58-z8n6h -n payments
```

然后选择准确的应用程序容器：

```sh
kubectl logs payment-adapter-6dcf8d7f58-z8n6h -n payments -c adapter --since=20m --timestamps
```

`--since=20m` 会缩小返回的时间范围，`--timestamps` 会显示每行的时间戳。如果容器已重启，而当前输出只显示新实例的启动信息，请请求上一个实例的日志：

```sh
kubectl logs payment-adapter-6dcf8d7f58-z8n6h -n payments -c adapter --previous --timestamps
```

如果只需要最近几行，请使用 `--tail=100`。在安全地重现请求或观察启动过程时，可以使用 `-f` 持续查看实时日志流。持续查看会话会一直保持连接，直到您中断它。因此，如果尚未确定 Pod 和容器范围，在限时任务中通常不适合把它作为第一条命令。请谨慎组合筛选条件，过少的尾部行数可能会遗漏解释故障原因的异常信息。

如果 Pod 包含 sidecar，请分别请求其日志。例如，适配器 Pod 可能包含 `adapter` 和 `proxy`。应用程序错误可能出现在第一个容器中，而连接重置或 TLS 故障可能出现在 proxy 输出中。容器名称来自 Pod 规范，可以使用 `kubectl get pod NAME -o jsonpath='{.spec.containers[*].name}'` 检查。不要假定列表中的第一个容器就是工单中提到的容器。

### 区分日志、事件和状态
日志说明进程向标准输出或标准错误写入了什么。事件说明 Kubernetes 组件报告了哪些调度、镜像拉取、探针和对象变更情况。Pod 条件则概括了其状态。这些信息来源可以互相补充。`ImagePullBackOff` 可能没有应用程序日志，因为镜像根本没有启动。探针故障会出现在 Pod 事件中，同时应用程序也可能记录健康处理程序响应缓慢。容器退出代码和重启次数描述了生命周期行为，上一个实例的日志可能解释进程为何故障。

| 证据来源 | 通常回答的问题 | 示例命令 |
|---|---|---|
| 当前容器日志 | 当前运行的进程报告了什么？ | `kubectl logs POD -c CONTAINER` |
| 上一个容器的日志 | 上一个已终止实例报告了什么？ | `kubectl logs POD -c CONTAINER --previous` |
| Pod 事件 | Kubernetes 在调度或生命周期过程中报告了什么？ | `kubectl describe pod POD` |
| 对象状态 | Pod 是否就绪，已重启多少次？ | `kubectl get pod POD -o wide` |

### 多个副本和工作负载选择器
Deployment 可以有多个 Pod，各自的结果可能不同。针对 Deployment 执行命令可以从一个匹配的 Pod 获取日志，适合快速抽样，但可能会漏掉故障副本。请先列出 Pod，找出发生重启或未能就绪的副本，再按名称请求其日志。比较副本时，请保持命名空间、容器和时间范围一致。否则，观察到的差异可能来自选择范围不一致，而非实际行为差异。

容器日志可以分别写入 stdout 和 stderr，但 `kubectl logs` 会将容器输出流一起呈现。如果应用程序只写入内部文件，Kubernetes 不会自动让该文件出现在 `kubectl logs` 中。任务可能要求您使用 `kubectl exec` 检查文件，但这是另一种操作，只有在获准且确有必要时才应使用。标准应用程序模式是将运维输出写入容器流，以便运行时和集群日志路径收集。

### 输出卫生与安全处理
日志可能包含请求数据、标识符或意外泄露的机密信息。请根据事件需要限制命名空间、Pod、容器和时间范围。若工单中只需简短错误信息和时间戳，请避免复制整份日志。汇总多个 Pod 的日志流时，请使用 `--prefix`，让每行都标明来源。在运维团队之外分享终端输出时请谨慎。

命令返回空结果，并不能证明应用程序没有输出任何内容。请确认所选 Pod 存在、容器名称正确、命名空间正确，而且进程已经启动。对于 `--previous`，请确认存在上一个实例。如果已终止的 Pod 已被删除，普通 Pod 日志端点可能不再存在。若要在 Pod 被替换或节点丢失后仍能长期访问日志，就需要集中式日志系统。

### 重启事件的实用排查顺序
重启次数增加是线索，不是诊断结论。请将 Pod 的启动时间、上次终止原因、退出代码和近期事件与上一个实例的输出进行对照。如果进程退出前记录了配置解析错误，这可能指向启动配置问题。如果输出结束时没有应用程序错误，但 Pod 记录了探针故障，请检查健康端点和探针时间设置。如果镜像无法拉取而没有日志，事件就是有用的证据。

容器可能会随时间产生多个上一个实例，但基本的上一个日志请求只会显示节点上仍保留的上一个实例日志。它不是用于查询所有历史重启记录的接口。对于反复发生的故障，请及时收集相关输出，或使用集群的集中式日志系统。不要承诺在 Pod 已删除或节点本地文件已轮转后，`--previous` 仍能恢复输出。

实用的事件记录应包含集群上下文、命名空间、Pod 名称、容器名称、获取时间，以及是否使用了 `--previous`。这些简要信息有助于其他工程师区分不同副本或较新进程的日志。尽可能只包含简短的相关摘录，而不是完整日志流。请勿在共享记录中包含凭据和个人信息，因为应用程序输出中可能包含原本不打算广泛分发的字段。

如果日志流过大，请使用 `--since`、`--since-time` 或 `--tail` 缩小范围，同时保留报告故障时的时间戳。持续查看输出时，只需等待足以安全重现问题的时间，然后停止查看。长时间运行持续查看命令，并不能证明没有发生错误。它只表示在该时间段内，所选容器日志流没有打印新行。请根据 Pod 重启和事件时间线交叉核对日志时间范围。

:::warning 常见陷阱
- 故障发生在上一个实例中，却只读取当前容器输出。确认发生重启后，请使用 `--previous`。
- 多容器 Pod 中省略 `-c`，导致检查了 sidecar 或错误的容器。
- 从 Deployment 获取日志后就认定选中的副本是故障副本。请先确认具体 Pod。
- 使用 `kubectl logs` 查找调度或镜像拉取事件。请检查 Pod 状态和事件，以查看 Kubernetes 生命周期消息。
- 以为 Kubernetes 会自动读取应用程序的私有日志文件。常规日志路径只会捕获容器输出流。
- 把节点本地日志当作 Pod 或节点消失后仍可使用的历史记录。请使用集中式日志系统进行保留。
:::

:::exam-lens 考试重点
选择正确的 Pod 和容器，然后根据任务选择当前输出、上一个实例的输出、时间范围、时间戳或持续查看模式。Kubernetes 报告的生命周期问题应查看事件，进程输出应查看日志。多容器 Pod 和容器重启经常导致目标诊断错误。请准确限定命令范围，并确认所查看的证据确实属于故障副本。
:::

:::predict Pod `payment-adapter-6dcf8d7f58-z8n6h` 已重启两次，当前输出只有启动横幅，且 `lastState.terminated` 记录了非零退出码。运维人员接下来应检查哪类日志？
('为容器 `adapter` 查看带时间戳的上一个实例日志，并将末尾输出与终止时间及 Pod 事件进行关联。', 'payment-adapter-6dcf8d7f58-z8n6h')
:::

```oca-lab
{
  "id": "ckad-34-restart-log-triage",
  "type": "branch",
  "title": "排查反复重启的 payment adapter",
  "start": "evidence",
  "nodes": {
    "evidence": {"prompt": "当前 adapter 输出只有启动横幅。Pod 报告已重启两次，且此前以非零退出码结束。首先检查什么？", "choices": [
      {"label": "读取带时间戳的上一个 adapter 日志，并与 Pod 事件进行比较", "verdict": "best", "outcome": "你获得了已终止实例的进程证据。", "explain": "当前进程尚未重现故障。关联上一个实例的输出和事件时间，可以区分应用退出与生命周期或探针问题。", "next": "interpret"},
      {"label": "删除 Pod，强制创建一个干净的替代实例", "verdict": "avoid", "outcome": "相同模板可能再次失败，而且可能丢失保留的上下文。", "explain": "删除 Pod 无法找出或纠正原因。应先保留状态和可用的上一个实例输出。"}
    ]},
    "interpret": {"prompt": "上一个实例的输出以配置解析错误结束。卷已挂载，其键名为 `settings.yaml`，而进程需要 `config.yaml`。工单应提出什么？", "choices": [
      {"label": "提高 CPU 限制，因为容器已经退出", "verdict": "avoid", "outcome": "该建议没有处理已观察到的解析失败。", "explain": "最后一行日志指出配置路径不匹配。没有资源证据支持修改 CPU。"},
      {"label": "按常规变更审查流程修正键到路径的映射或应用路径，然后验证 rollout 和日志", "verdict": "best", "outcome": "建议针对不匹配问题，并包含恢复验证步骤。", "explain": "挂载成功说明这不是广泛的卷可用性故障。应使挂载后的文件名与进程预期一致，并验证新实例。"}
    ]}
  }
}
```

## 总结

`kubectl logs` 用于检查 Pod 的容器输出。请有意选择命名空间、Pod 和容器。使用 `--previous` 查看已终止实例的输出，并使用时间或尾部选项缩小输出范围。日志可以补充 Pod 状态和事件信息，节点本地日志不提供长期保留。

- 使用 `kubectl logs`，并明确指定命名空间、Pod 和容器。
- 使用 `--previous` 检查仍保留的上一个容器实例的输出。
- 将时间戳和错误输出与 Pod 状态、终止详情及事件关联起来。
- 使用选择器和受控循环检查副本，避免混淆不同副本的输出。
- 诊断时避免泄露凭据或收集范围过广且没有限制的日志。
