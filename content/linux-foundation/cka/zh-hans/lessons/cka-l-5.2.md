---
id: cka-l-5.2
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.2]
lang: zh-hans
title: "排查集群组件：控制平面健康状况"
summary: "检查 API server、scheduler、controller manager 和 etcd 的健康状况，并定位组件故障。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/reference/using-api/health-checks/
    title: "Kubernetes API health endpoints (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["readyz?verbose", "livez"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/static-pod/
    title: "Create static Pods (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["mirror Pod", "crictl ps"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Troubleshooting Clusters (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["kube-scheduler", "journalctl"]
---

:::brief 发布在到达任何工作节点之前就已停滞
报表应用的 Deployment 已有三个旧副本正在提供流量。新的 ReplicaSet 已创建新 Pod，但它们尚未被分配到节点。部分运维人员可以读取其他 API 对象，而同事则看到响应缓慢。需要判断故障位于客户端连接、API 就绪状态、调度、调谐控制还是后端数据存储。在修改任何控制平面组件之前先记录证据。
:::

## 首先测试 API 入口

检查当前 context 和确切症状。传输超时、认证错误、拒绝响应和 API 就绪失败对应不同的排查方向。如果失败命令指向的是目标集群，就使用相同的 context。如果结果不一致，再用第二个获准的客户端进行对比。HTTP 授权错误说明服务器作出了响应，但并不代表 API 已准备好用当前账号处理目标操作。请通过正常的授权途径解决主机地址或凭据问题。

[Kubernetes API 健康检查参考](https://v1-37.docs.kubernetes.io/docs/reference/using-api/health-checks/)记录了 liveness 和 readiness 两个路径。liveness 指示 API server 是否处于可能需要重启的状态，readiness 指示 API server 当前能否接收流量。在启动阶段或数据存储依赖异常时，进程可能仍处于 live，但 readiness 已失败。从 verbose 输出中读取失败的检查名称。由于 verbose 中的检查名称和文本仅用于诊断且可能变化，程序化判断应使用端点状态码。

```bash
kubectl config current-context
kubectl --request-timeout=8s get --raw='/livez'
kubectl --request-timeout=8s get --raw='/readyz?verbose'
kubectl --request-timeout=8s get nodes
```

这些只读命令改写自官方经过身份验证的 `kubectl get --raw` 示例。请根据环境运行约束调整请求超时时间。如果 context 使用的是代理多个 API 实例的虚拟端点，一次成功请求只证明该请求所经路径健康，并不能验证每个后端实例。遇到部分故障时，请通过云厂商或负载均衡器支持的诊断方式逐个比较控制平面实例的健康证据。

## 定位工作停止推进的环节

| 可以观察到的现象 | 应重点检查的组件 | 需要收集的证据 |
|---|---|---|
| 客户端无法建立 API 连接 | 客户端配置、端点、API server 进程或负载均衡器 | 具体错误、时间以及服务器或云厂商状态 |
| verbose readiness 报告 etcd 检查失败 | API server 和数据存储路径 | API server 就绪状态及 etcd 成员的连通性与健康状况 |
| 新 Pod 对象已存在但没有节点分配 | scheduler 或调度约束 | Pod 事件和 scheduler 可用性 |
| 工作负载规格已保存但缺少预期子资源 | 调谐控制器 | Deployment 或控制器事件及相关组件状态 |
| 已分配到节点的 Pod 启动失败 | kubelet、运行时、数据卷或节点网络 | Pod 事件和目标节点日志 |

Deployment 控制器监听 Deployment 并协调 ReplicaSet。scheduler 将未调度的 Pod 绑定到可行的 Node。当负责创建新工作的组件暂时不可用时，现有 Pod 仍可继续服务。停滞的发布会同时在两层留下证据。如果 ReplicaSet 已经创建了 Pod，就不要先假定 Deployment 控制器没有运行，应先检查这些 Pod。指出缺少可用节点或请求内存不足的 `FailedScheduling` 事件，证明 scheduler 已经评估过该 Pod。在把某个放置约束当作控制平面故障前，先用另一个获准的测试工作负载进行对比。

如果终端仍可访问 API，读取工作负载状态以及某个本应已分配节点的 Pod。若集群使用多个 scheduler，还要检查 `spec.nodeName`、Pod 事件以及工作负载引用的 scheduler 名称。

```bash
kubectl -n reports get deployments,replicasets,pods -o wide
kubectl -n reports describe pod report-worker-6f7d
kubectl -n kube-system get pods -o wide
```

示例中的名称对应故障工单。读取日志前请替换为当前环境的实际名称，并选择与证据对应的组件。在高可用部署中，通常只有一个 scheduler 或 controller-manager 实例持有活跃的 leader Lease，另一个实例即使显示 Running 也可能处于备用状态。在部署环境暴露领导者信息的地方核对状态，并对比 API 和数据存储的健康度。不要仅因某个组件 Pod 存在就认为整体推进正常。

在分批发布期间，事件的时间很关键。症状出现前十五分钟创建的 Pod 可能已成功调度，而较新的兄弟 Pod 仍未调度。应从故障开始后创建的 Pod 着手，记录其所有者、创建时间和节点分配。如果已调度但 kubelet 报告数据卷或镜像问题，就顺着该节点或依赖排查。如果新模板完全没有产生近期 Pod，则在排查 scheduler 之前先检查 Deployment 和 ReplicaSet 的状态、条件与相关事件。

## Kubernetes API 不可用时使用节点本地证据

在以 static Pod 运行控制平面组件的部署中，kubelet 根据本地配置管理各个组件。kubelet 能够向 API 创建对象时，Kubernetes 会显示 mirror Pod。mirror 对象仅用于提供可见性。决定 static Pod 状态的是本地清单和运行时，而不是删除 mirror 对象。[static Pod 指南](https://v1-37.docs.kubernetes.io/docs/tasks/configure-pod-container/static-pod/#observe-static-pod-behavior)演示了如何在所属节点上检查实际容器。

如果您拥有自建 systemd 主机的授权访问权限，可检查 kubelet 日志，并向配置的 CRI 端点查询运行中和已退出的容器。对于托管 Kubernetes，请使用提供商的控制平面日志和状态渠道，不要假定存在 SSH 访问。下方第一条命令读取 systemd 管理的 kubelet 在限定时间窗口内的日志，第二条使用官方的 CRI 列表形式。

```bash
sudo journalctl -u kubelet --since '15 minutes ago' --no-pager
sudo crictl ps -a
```

检查容器是否反复退出，以及名称是否对应故障的 API、scheduler 或控制器。static Pod 文档展示了如何用 `crictl logs` 读取指定容器日志。请使用该节点上的目标容器 ID，并将其退出时间与故障时间对比。仅采集诊断所需的证据。如果 etcd readiness 失败，在尝试任何成员变更或数据卷恢复前先核对获准的数据存储运行手册。API server 的 readiness 失败提供的是依赖线索，不能作为重建数据存储的依据。

## 通过恢复后的 API 路径验证原始操作

使用同一个获准客户端重新执行原先失败的 readiness 检查，并验证原本的 API 操作类型。如果此前请求会经过多个后端路径，请验证所有应接收流量的配置后端都已通过 readiness 探针。对于报表发布，接下来的可观测结果包括节点分配、Pod 就绪以及 Deployment 发布达到预期副本数。确认应用的实际请求成功，并同时记录组件修复时间与工作负载首次健康响应时间。该时间顺序有助于区分 API 已恢复与端到端发布已恢复。

:::exam-lens 将每个症状关联到负责的组件
利用 API 健康端点、Pod 放置情况和控制器证据定位故障。如果 API 不可达，请使用环境支持的节点本地或托管控制平面诊断路径。
:::
