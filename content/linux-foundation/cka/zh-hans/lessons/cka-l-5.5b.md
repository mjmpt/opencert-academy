---
id: cka-l-5.5b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.5]
lang: zh-hans
title: "网络排障综合实践：结合 DNS、策略与路径"
summary: "结合 DNS、NetworkPolicy、端点和路由证据，解决多原因叠加的网络故障。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/
    title: "Debugging DNS Resolution (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["nslookup kubernetes.default", "Check if the DNS pod is running"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["implicitly allowed", "both the egress policy"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/
    title: "Debug Services (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Does the Service have any EndpointSlices?", "Does the Service work by IP?"]
---

:::brief 维护窗口后两个调用方出现不同故障
发布完成后，定时报表客户端无法解析任何内部名称。发票客户端可以解析其 API 名称，但仍遭遇连接失败。此次发布修改了报表命名空间的 egress 策略，并滚动更新了新的发票 Pod。需要确定每个现象说明了什么，以及哪些检查可以区分这两处故障。
:::

## 为每个客户端保留独立基线

在每次配置修复前后，测量相同的目标、端口和协议。先记录客户端 Pod 身份、命名空间、标签、节点、DNS 策略和目标 Service。如果容器具备所需工具且已获授权，优先从受影响的工作负载执行测试。调试 Pod 的标签、DNS 设置、命名空间或节点位置可能不同；用作对比时请记录这些差异。如果调试 Pod 能通而工作负载不能通，找出两者流量路径的差异环节。

从受影响的报表客户端检查已知内部名称。[Kubernetes DNS 排查指南](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/#check-the-local-dns-configuration-first)会测试 `kubernetes.default` 并读取诊断 Pod 的解析器配置。以下只读命令将其改写用于现有的报表客户端。已知测试名称的解析结果同样取决于客户端的集群 DNS 搜索配置。

```bash
kubectl -n reports exec report-client -- cat /etc/resolv.conf
kubectl -n reports exec report-client -- nslookup kubernetes.default
kubectl -n kube-system get service kube-dns
kubectl -n kube-system get pods -l k8s-app=kube-dns -o wide
```

DNS 指南使用 `kube-dns` Service 名称和 `k8s-app=kube-dns` 标签检查 CoreDNS。读取 Pod 解析器配置中的实际地址。部分部署使用节点本地缓存或自定义 DNS 路径，应查询该部署对应的 Service 和 Pod。对于已知健康的对比客户端，确认相同的内部名称是否经由预期服务器解析。记录响应是超时、否定 DNS 响应，还是有效但非预期的地址。不同模式对应不同的下一步检查。

如果测试集群名称有 DNS 响应但应用名称失败，对比查询名称、搜索后缀和预期记录。从其他命名空间测试可能在其搜索后缀下解析同一个短名称。工单中应各保留一次成功查询和一次失败查询，并附带服务器和名称。如果该 Pod 的任何查询都收不到回复，在修改全局 DNS 设置前先与健康客户端对比解析器可达性。仅在上游解析时失败是另一类问题；内部名称可解析而转发的外部查询失败也很常见，因此不要草率把问题归咎于内部 DNS。

## 对比已生效的标签与 egress、ingress 策略

NetworkPolicy 依赖支持它的网络插件。检查选择源端的 egress 策略和选择目标端的 ingress 策略。两个方向的隔离彼此独立。在某个被隔离的方向上，所有适用的策略允许规则共同组成允许集合。如果客户端 egress 和后端 ingress 都被隔离，两侧都必须允许发起目标连接。对已允许连接的回复会被隐式允许，而在相反方向发起的新连接则需要独立的策略判定。

```bash
kubectl get namespaces reports invoices kube-system --show-labels
kubectl -n reports get pods --show-labels -o wide
kubectl -n invoices get pods --show-labels -o wide
kubectl -n reports get networkpolicies -o yaml
kubectl -n invoices get networkpolicies -o yaml
```

对于 DNS，检查源端实际使用路径的目标。仅放行 TCP 53 端口会遗漏许多客户端的常规 UDP 查询。应根据集群 DNS 部署及其获准策略同时考虑 UDP 和 TCP，并按需核查目标侧策略。围绕转换后 Service 地址的策略执行可能取决于插件和流量路径，因此需核实实际配置并验证获准请求。仅修改工作负载授权范围内的策略，然后从原工作负载确认名称解析，并验证刻意受限的路径仍符合约定策略。

阅读选择器时，注意已生效策略中的缩进。同一个 peer 条目内同时写 namespace 选择器和 Pod 选择器表示两者必须同时满足；拆成独立列表项则表示备选关系，会扩大允许集合。对比选择目标命名空间的标签与 Pod 的实际标签。如果源 Pod 标签未匹配 egress 策略的顶层选择器，该策略不会对其生效。流量超时的报告是执行这些检查和查看网络实现授权遥测的线索，它本身并不能直接指认某条策略规则。

在报表工单中，获准的 DNS 流量属于工作负载的运行契约。编辑单个清单之前先检查所有现有有效允许规则。可能已有另一条选择该源端的策略放行了解析器，此时仅凭一条规则缺失还不足以解释超时。如果同一节点上有另一个客户端使用预期解析器，精确对比两者的命名空间标签和选择器匹配情况，从而在控制节点位置变量的同时定位策略差异。

## 针对第二个症状检查 Service 端点

发票客户端 DNS 成功缩小了故障范围。确认返回 IP 匹配目标发票 Service，再检查 Service 选择器、匹配的 Pod 和 EndpointSlices。[Debug Services 排查流程](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-application/debug-service/#does-the-service-have-any-endpointslices)使用 Service 标签查找 slice。按如下方式调整标签和命名空间。

```bash
kubectl -n invoices get service invoice-api -o yaml
kubectl -n invoices get pods --show-labels -o wide
kubectl -n invoices get endpointslices -l kubernetes.io/service-name=invoice-api -o yaml
```

| 观测客户端 | DNS 结果 | Service 证据 | 下一步验证 |
|---|---|---|---|
| 报表客户端 | 已知内部名称超时 | 与发票 slice 无关 | 确认解析器目标及适用于该客户端的策略 |
| 发票客户端 | 名称解析为目标地址 | 发布后没有合格成员 | 对比生效的 Service 选择器与线上 Pod 标签及端口名称 |
| 另一节点上的对比客户端 | 相同的解析器与适用策略 | 相同的当前 slice 数据 | 若仅一个客户端仍失败，对比该节点的 Service 路径 |

即使另一处 DNS 故障仍未解决，slice 数据也能定位选择器错误。修改选择器前先确认哪个发布拥有各个标签。禁用宽泛策略或回滚无关工作负载后症状消失，可能影响多条路径，证据效力较弱。精准且经评审的修复，加上对两个原客户端的重复验证，才能更清楚地证明是什么恢复了服务。

如果发票 Pod 已被正确选中但其 slice 条目未就绪，请检查受影响副本的就绪证据。在把选择器当作原因前，核查探针失败原因及其底层依赖。同时确认发布状态是否包含旧副本，以及对应 slice 在更新期间是否仍有就绪后端。记录每次探测时的地址和条件，有助于区分短暂的就绪切换与持续的选择器漂移。

## 判断两项观察结果分别证明了什么

```oca-lab
{
  "id":"cka-l-5-5b-network-evidence",
  "type":"branch",
  "title":"区分 DNS 可达性与后端缺失",
  "prompt":"报表 Pod 在文档示例的 DNS 探测中超时。发票 Pod 可以解析目标名称，但发票 Service 的合格端点为零。",
  "trademark":"基于 Kubernetes 官方文档的浏览器模拟。Kubernetes 是 The Linux Foundation 的商标。OpenCert Academy 与 The Linux Foundation 无隶属关系。",
  "start":"dns",
  "nodes":{
    "dns":{
      "prompt":"一个可比对的报表 Pod 可以访问解析器，而受影响的报表 Pod 刚被一条 egress 策略选中。应该对比什么？",
      "choices":[
        {"label":"检查受影响 Pod 的 DNS 目标和适用的 egress 规则","verdict":"best","next":"invoice","outcome":"模拟策略遗漏了报表客户端配置的解析器","explain":"在为所需 DNS 流量准备规则前，先核查实际 Pod 和目标地址。"},
        {"label":"重命名发票 Service 以同时修复两个客户端","verdict":"avoid","outcome":"报表客户端的已知 DNS 查询仍然超时","explain":"修改另一个 Service 的名称无法衡量报表客户端的 DNS 可达性。"}
      ]
    },
    "invoice":{
      "prompt":"发票 Service 选择 app=invoice-api，但新 Pod 只带有 app=billing-api 标签。如何验证预期恢复？",
      "choices":[
        {"label":"在源清单中修正选择器或标签，并验证 slice 与原始请求","verdict":"best","outcome":"正确的 Pod 出现在端点中，原始发票请求成功","explain":"EndpointSlices 确认了选择结果，原始请求确认了客户端流量路径。"},
        {"label":"报表客户端首次解析成功后就关闭两个工单","verdict":"avoid","outcome":"发票客户端仍然没有合格后端","explain":"DNS 变更不能说明发票 Service 的成员选择是否正常。"}
      ]
    }
  }
}
```

在确认客户端策略、后端成员和流量策略均可比之后，再把随节点位置变化的差异留给节点级排查。节点对比能识别局部症状，但具体负责组件取决于集群如何实现 DNS、Pod 网络和 Service。分别记录两项修复配置。从报表客户端重复已知 DNS 检查和原始应用请求，并重复发票 DNS 查询、slice 检查和原始应用请求。将结果与相同客户端绑定，才能让恢复评审可复现。

:::exam-lens 独立跟踪两条客户端路径
DNS 成功与端点合格性回答的是不同的问题。用线上选择器核实策略，并从发生故障的工作负载自身验证每项结果。
:::
