---
id: cka-l-3.2b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-3.2]
lang: zh-hans
title: "使用受控客户端请求验证 NetworkPolicy 强制执行"
summary: "通过线上探针验证策略生效情况，排查被拦截的流量，并考虑多策略交互影响。"
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/
    title: "Declare Network Policy (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["Define access label and test again", "wget --spider"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/services-networking/network-policies/
    title: "Network Policies (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["implicitly allowed", "Existing connections", "Pod lifecycle"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/
    title: "Debugging DNS Resolution (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["nslookup kubernetes.default", "Check if the DNS pod is running"]
---

:::brief 策略变更已通过准入，还需要进行流量测试
预发环境的 reports API 应当接受带标签工作进程的请求，并拒绝不带标签诊断 Pod 的相同请求。API 仍有就绪后端。在另一次发布中，工作进程还被一条 egress 策略选中。请规划一组允许与拒绝的对比测试，将客户端 DNS 问题与目标侧 ingress 过滤区分开来。
:::

## 在变更前先定义预期观察结果

策略测试需要一个预期成功的客户端和一个预期失败的客户端。使用已知且获准的测试 Pod、由你控制的目标以及无害的应用端点。写明准确的命名空间、Pod 标签、地址、目标端口、协议和应用路径。两次探测请求的 Service 和路径应完全一致。如果负例客户端请求了不同端口或不同 Service，就改变了网络策略之外的输入变量。

如果测试环境是新建的，先捕获健康基线，确认后端就绪且应用端点正常。首次验证插件强制执行能力时，应使预期差异仅取决于文档化的选择器或获准标签。如果在应用策略之前两个源端都无法访问端点，就先恢复基线或更换合适的测试对象。如果同一个请求原本就超时，应用隔离规则后的超时就没有太大证明力。

[官方策略练习](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/declare-network-policy/#test-the-service-by-accessing-it-from-another-pod)使用 BusyBox 的 `wget` 请求 `nginx`，应用策略后再修改客户端标签并重试同一目标。下方示例假设两个探测 Pod 已存在于专用预发命名空间中，且 BusyBox 镜像包含 `wget` 和 `nslookup`。请替换为你的实际 Service 名称、确认后的集群域名和标签。这些命令不会修改资源定义。

```bash
kubectl -n reports-test get pods --show-labels -o wide
kubectl -n reports-test get networkpolicies -o yaml
kubectl -n reports-test get endpointslices -l kubernetes.io/service-name=nginx
kubectl -n reports-test exec probe-allowed -- wget --spider --timeout=2 http://nginx/
kubectl -n reports-test exec probe-denied -- wget --spider --timeout=2 http://nginx/
```

较短的超时适合该预发目标；若预期服务延迟较高可适当增加。记录每条命令的退出状态和输出消息。正常的 HTTP 响应说明传输连接已到达 HTTP 应用或代理。403 状态码同样已经是应用返回的响应，可能来自应用授权检查，不能证明 NetworkPolicy 拦截了传输连接。连接被拒的具体表现因实现而异，应将探测结果与观测到的策略以及网络插件获准的诊断输出相互印证。

如果发布期间工作负载正在迁移，应在探测前后记录客户端身份和标签。仅凭 Kubernetes API 名称不能证明两次测试由同一个 Pod 处理，而且部分实现会区别对待节点本地或 `hostNetwork` 流量。在共享预发集群中，当标签是待测变量时，请使用位于同一命名空间且放置方式可比的测试 Pod。如果目标规则使用命名空间对端，则使用真实的合作方命名空间以及除了预期对端选择外配置可比的负例命名空间。

探测要到达应用，需经过发现、传输和应用处理三个环节。测试期间端点就绪状态可能变化，因此请把选中的后端集合与命令记录一并保存。一次超时而下一次成功，可能源自后端可用性波动或副本差异。在把差异归因于标签之前，应在稳定窗口内重复两次请求并保留后端证据。请测试实际的目标 TCP 连接。ICMP 在 Kubernetes NetworkPolicy 下的行为取决于实现，ping 是另一类测试。

当 Service 前置多个监听器时，应使用获准的应用路径。访问独立端口上的健康监听器成功，并不能验证应用端口可达。

## 将 DNS 可达性与应用端口访问隔离开来

如果获准探测无法再解析名称，先从该 Pod 测试一个已知内部名称。[DNS 排障任务](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/dns-debugging-resolution/#check-the-local-dns-configuration-first)分别将调用方的解析器配置和 `nslookup kubernetes.default` 作为独立证据。主机名测试失败同时包含解析依赖和连接依赖。对于不依赖主机名路由的获准测试对象，直接检查 Service IP 可以将两者分开。

```bash
kubectl -n reports-test exec probe-allowed -- cat /etc/resolv.conf
kubectl -n reports-test exec probe-allowed -- nslookup kubernetes.default
kubectl -n reports-test get service nginx
```

如果客户端能访问实际 Service 地址和端口而名称解析超时，则排查该 Pod 的 DNS 可达性，对比其生效 egress 规则与发往配置解析器的流量，以及插件围绕解析器实际目标的行为。如果 Service 测试只有使用目标主机名或 TLS 服务器名称才生效，请在测试中保留该应用要求，因为裸 IP 请求虽然能到达监听器，却可能因其他原因未能通过应用路由检查。如需恢复获准 DNS 连通性，请将规则限定在已部署的 DNS 路径及必要传输协议范围内，修复后重复两次应用探测。

| 观察结果 | 后续需要核查的证据 |
|---|---|
| DNS 已知正常时，预期调用方成功且受限调用方失败 | 核查所有适用策略的对端和端口，并使用新连接复测 |
| 双方都能解析目标地址但都访问失败 | 检查端点、端口和应用，再检查源 egress 与目标 ingress 的组合 |
| 预期调用方无法解析任何已知名称 | 检查分配的解析器和选中的 egress 策略 |
| 受限调用方依然成功 | 检查是否存在重叠的允许规则以及强制执行前提 |

## 考虑策略变更与连接生命周期

每个被选方向反映的是允许规则的并集。一条看起来更严格的新策略无法覆盖已放行该连接的另一条策略。请读取全部适用规则，包括命名空间级别的允许规则。检查两端线上的实时标签。名称正确的测试 Pod 可能缺少预期访问标签，而新的 Deployment 修订版也可能在 Service 名称不变的情况下改变标签或命名空间。

策略控制器和网络插件异步应用变更。在获得实现已处理变更的获准证据后，再从稳定 Pod 重复探测。变更过程中已有连接的行为在 Kubernetes 规范中取决于实现。每次测试都应建立新连接，对维护长连接池的应用尤为如此。记录受影响客户端身份、策略修订版、测试时间和应用结果，以便第二位运维人员复现测试。

任一端的版本或标签变更时都应运行同一测试。即使策略对象依然存在，只要实时选择器不再匹配，Pod 的生效约束就可能在没有新策略修订的情况下发生变化。核查选中的后端标签、是否覆盖了所有预期副本、以及非预期客户端是否仍匹配其他备选对端条目。如果预期拒绝未能生效，请先恢复该实验作用域下经过评审的配置并重测，再宣布修订策略已生效。

```oca-lab
{
  "id":"cka-l-3-2b-policy-verification",
  "type":"branch",
  "title":"验证策略变更的两侧影响",
  "prompt":"允许的测试客户端可以访问预发 Service IP。同一个客户端在查询已知内部名称时超时。",
  "trademark":"基于 Kubernetes 官方文档的浏览器模拟。Kubernetes 是 The Linux Foundation 的商标。OpenCert Academy 与 The Linux Foundation 无隶属关系。",
  "start":"resolve",
  "nodes":{
    "resolve":{
      "prompt":"应该根据什么观察结果指导下一步限定检查？",
      "choices":[
        {"label":"检查受影响 Pod 配置的解析器及其 egress 规则","verdict":"best","next":"verify","outcome":"模拟工作进程的 egress 策略遗漏了所需的 DNS 流量","explain":"Service IP 结果与 DNS 结果将这两项依赖分离开来。"},
        {"label":"在目标 ingress 策略上把所有客户端标记为允许","verdict":"avoid","outcome":"受限的 DNS 路径仍未得到验证","explain":"放宽应用 ingress 无法测试 Pod 的解析器。"}
      ]
    },
    "verify":{
      "prompt":"限定范围的 DNS 修复恢复了已知内部名称解析。如何验证原始访问要求？",
      "choices":[
        {"label":"从两个客户端使用新连接重复同一个应用请求","verdict":"best","outcome":"允许的请求成功，受限的请求仍然失败","explain":"保持目标与请求不变，才能清晰看出策略差异。"},
        {"label":"第一次 DNS 查询成功后就结束测试","verdict":"avoid","outcome":"应用访问和预期拒绝仍未测量","explain":"DNS 响应不能测试到应用的传输层访问。"}
      ]
    }
  }
}
```

:::exam-lens 从两侧验证实际约束
对允许客户端和受限客户端使用同一个稳定请求。在解读超时之前，分别独立验证 DNS、端点就绪状态和策略选择。
:::
