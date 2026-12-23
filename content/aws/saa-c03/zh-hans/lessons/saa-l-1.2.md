---
id: saa-l-1.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: zh-hans
title: "安全 VPC 设计: 子网、安全组、网络 ACL、NAT 与终端节点"
summary: "设计三层 VPC，并将已批准的通信路径与应保持阻止的网络路径分开验证。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-table-options.html
    title: "Example VPC routing options"
    checked: 2026-12-23
    expect: ["internet gateway", "private subnet"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control AWS resource traffic using security groups"
    checked: 2026-12-23
    expect: ["stateful", "security group"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network ACLs"
    checked: 2026-12-23
    expect: ["stateless", "lowest numbered"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "availability zone"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["gateway endpoint", "dynamodb"]
  - url: https://docs.aws.amazon.com/vpc/latest/reachability/what-is-reachability-analyzer.html
    title: "What is Reachability Analyzer?"
    checked: 2026-12-23
    expect: ["reachability analyzer", "configuration analysis tool"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html
    title: "AWS CLI reference: describe-network-insights-analyses"
    checked: 2026-12-23
    expect: ["networkpathfound", "eni_sg_rules_mismatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 报告应用迁入私有子网
一家零售商正在将单台服务器替换为公有 Application Load Balancer、私有应用目标和隔离的 PostgreSQL 层。变更工单只允许客户访问负载均衡器。应用目标必须能够访问数据库和 S3。运维人员必须证明已批准的工作流正常运行，并且对私有应用和数据库资源的直接访问仍然受限。
:::

## 在编写规则之前先定义预期的网络路径

在满足可用性目标所需的多个 AZ 中，分别为负载均衡器、应用和数据库层创建独立子网。公有子网拥有指向 internet gateway 的路由以供互联网流量使用。互联网访问还取决于地址分配和网络规则。只将需要该公有路径的资源放在其中。应用目标可以在 ALB 后使用私有 IP 地址。当数据库子网仅需内部 VPC 连接而不需要常规互联网路径时，可以使用隔离路由表。

| 源 | 目标 | 设计允许的内容 |
|---|---|---|
| 客户客户端 | 公有 ALB 监听器 | HTTPS 应用入口 |
| ALB | 应用目标 | 预期的应用与健康检查流量 |
| 应用目标 | PostgreSQL 终端节点 | 来自已批准应用层的数据库监听访问 |
| 应用目标 | S3 | 通过预期终端节点并使用受限角色执行的必需对象操作 |
| 报告运维人员 | 管理接口 | 使用短期、可审计权限的已批准访问方法 |

使用 security group 描述层与层之间的预期流量。数据库 security group 可以允许来自应用 security group 的必需 PostgreSQL 监听器流量。这样在私有子网中的实例发生变化时无需反复更新数据库规则。添加规则前，请在工单中核实服务协议和端口。同时检查源端的出站规则。流量获允许后，security group 连接跟踪会自动允许对应的响应流量。对于子网 network ACL，由于它是无状态的，返回流量仍需在相应方向配置规则。

## 保持子网与资源执行角色相互独立

network ACL 在子网边界按顺序评估规则。对需要更早评估的情况使用较小的规则编号，并在两个方向上检查第一条匹配规则。对客户端连接的响应使用的端口与服务监听端口不同。如果使用自定义 ACL，请考虑客户端预期的响应路径。security group 会合并资源的适用允许规则并跟踪匹配流量。设计可以同时使用两者，结合一致的子网策略和组间精确的资源权限。

假设应用可以从一个 AZ 打开数据库连接，却无法从另一个 AZ 打开。请对比两个 AZ 的源 security group、子网 ACL 和路由关联。检查谁拥有数据库终端节点以及当前写入器位于哪个子网。如果拒绝源自已记录的数据库允许列表，请仅更新预期的应用组或子网策略。放宽所有入站规则可能会让请求通过，同时暴露无关服务。请清晰记录需要修正的具体路径。

## 选择私有服务路径或受控出站

gateway endpoint 可以将 VPC 流量路由至 S3 和 DynamoDB 等受支持服务，而无需为该流量使用 NAT gateway。请将其关联到相关子网路由表，并确认工作进程使用适用的区域和服务终端节点。工作负载仍需 IAM 和资源权限。对于其他服务，如果 interface endpoint 是受支持的私有访问方式，请使用它。确认终端节点的网络接口、DNS 行为、允许的调用方以及任何适用的终端节点策略。网络连通并不能证明拥有读取对象的权限。

对于前往互联网的出站 IPv4 连接，请评估可用区级 NAT gateway 设计或符合条件的 Regional NAT gateway。确保在发生故障时存活的 AZ 仍保留已批准的出站路径。这样私有实例即可向已批准的外部服务发起流量，而无需公有入站地址。对于仅需只出站 IPv6 访问的工作负载，请检查其 IPv6 子网的 egress-only internet gateway 路由和网络规则。不依赖互联网的数据库可保持隔离。只为每个应用层提供所需的具体出站路径并验证依赖服务，而不要自动添加宽泛的默认路由。

## 检查已批准的 Reachability Analyzer 结果

[AWS CLI Reachability Analyzer 示例](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html#examples)区分了已成功完成的分析与可达路径。当所选 security group 规则不允许指定端口时，其示例结果使用 `ENI_SG_RULES_MISMATCH`。下面的只读版本查询一条沙盒路径的分析结果，例如从测试应用接口到培训数据库接口。请替换示例分析 ID，并使用运行分析所在的区域。

```bash
aws ec2 describe-network-insights-analyses --region eu-west-1 \
  --network-insights-analysis-ids nia-02207aa13eb480c7a \
  --query 'NetworkInsightsAnalyses[0].{Status:Status,PathFound:NetworkPathFound,Explanations:Explanations[].ExplanationCode}' \
  --output json
```

此示例输出表明分析已完成且其建模路径被阻止。它不显示数据库监听器的状态或经过身份验证的 SQL 查询结果。

```json
{"Status":"succeeded","PathFound":false,"Explanations":["ENI_SG_RULES_MISMATCH"]}
```

接下来检查受影响的 security group 并与工单进行对比。Reachability Analyzer 建模的是已配置路径。策略变更后，请从已批准的测试目标执行单独的应用验证。成功连接同时需要网络路径和正常且已授权的服务。记录分析的源和目标、所选协议以及正常应用连接的结果。使用第二次已批准的反向测试确认公有子网无法直接打开数据库会话。测试两者时请保留预期的故障边界。

:::exam-lens 区分路由、流量过滤与应用访问
路由表选择下一跳。security group 和 network ACL 在不同范围内控制流量，并以不同方式处理返回流量。终端节点路径与 IAM 策略则分别处理如何到达服务，以及主体到达后可执行什么操作。
:::

## 在演练中测试返回路径

为每次正向测试记录源、目标、协议和目标端口。审查无状态子网控制时应包含客户端响应路径。去程正常但响应被丢弃在客户端看来就像服务不可达。即使私有终端节点和应用都在运行，子网控制仍可能阻止预期请求成功。

配置分析后，从所选应用实例测试连接。核实与预期服务主机名的 TLS 协商成功，并且应用收到来自受允许培训请求的预期响应。如果应用收到授权错误，请检查身份和终端节点策略。如果出现超时，请审查该源的 DNS 解析和记录的网络路径。在变更记录中保留对受阻边缘至数据库路由的测试。

部署时一次只变更一个层级，并保留此前已审查的规则。每次变更后检查请求和负载均衡器目标健康状态。在某个 AZ 中有效的配置，当请求由具有不同子网关联的另一个 AZ 处理时仍可能失败。
