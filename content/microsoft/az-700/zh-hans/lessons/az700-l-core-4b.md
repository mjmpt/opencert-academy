---
id: az700-l-core-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-4
lang: zh-hans
title: 应用 DDoS 防护并评估网络安全发现
summary: 验证 DDoS 防护范围，并区分攻击遥测、Defender for Cloud 安全态势建议和建模攻击路径。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/ddos-protection/ddos-protection-overview
  title: Azure DDoS Protection overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - provides enhanced DDoS mitigation features to defend against DDoS attacks
- url: https://learn.microsoft.com/en-us/azure/defender-for-cloud/secure-score-security-controls
  title: Secure score and security controls (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - The secure score aggregates security findings into a single score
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
某公共票务服务在预定活动期间遭遇大量入站流量。网络团队需要确认是否已配置 DDoS 防护、在哪里查看攻击遥测，以及如何优先处理 Defender for Cloud 中有关暴露网络资源的独立发现。安全经理希望获得证据，以区分攻击缓解与安全态势建议。
:::

## 需要了解的内容

### DDoS 防护是一种可用性控制

Azure DDoS Protection 有助于保护虚拟网络中面向公共访问的资源，防范分布式拒绝服务攻击。DDoS Network Protection 与虚拟网络关联，并保护该网络中符合条件的公共 IP 资源。防护计划和网络关联必须纳入设计。仅有公共终结点并不能证明预期防护已启用。

DDoS 防护侧重于网络层攻击期间的可用性。它不是应用程序防火墙、身份控制，也不能替代安全的应用程序设计。Web 应用程序防火墙通过自身的策略和规则应对 HTTP 应用程序层威胁。网络安全组根据配置的规则筛选流量。这些服务针对不同的威胁层，可以结合使用。

启用防护后，Azure 会监视流量模式，并在检测到攻击时应用缓解措施。运维人员应了解哪些虚拟网络和公共 IP 资源在防护范围内、如何查看攻击遥测和缓解报告，以及谁会收到警报。桌面演练应验证事件联系人和应用程序团队的响应步骤。不要把已配置防护计划等同于已测试的事件处理流程。

### 将 Defender for Cloud 发现视为安全态势证据

Microsoft Defender for Cloud 提供跨云资源的建议和安全态势背景信息。安全分数根据建议和安全控制概述安全态势。网络相关建议指出配置缺口或改进机会，并不表示正在发生 DDoS 攻击。应根据暴露程度、业务关键性、可利用性和修复影响确定建议的优先级，然后分配负责人和截止日期。

攻击路径分析通过组合相关安全条件，识别攻击者可能借此访问高价值资源的路径。该路径有助于团队了解配置问题如何造成风险。检查路径中的节点和边，确认资源及其关系仍然有效，并找出能够切断该路径的具体修复措施。攻击路径是风险分析结果，并非攻击者已经沿此路径行动的证据。

Cloud Security Explorer 让安全团队能够查询和调查云安全态势及资源关系。可以用它查找符合风险问题的资源，例如与敏感数据相连的公共暴露资产。它通过支持资源发现和调查，与建议和攻击路径分析相辅相成。在把空结果解释为没有资源暴露的证据之前，请先确认范围、订阅选择和权限。

### 分开处理运维信号

DDoS 遥测回答防护是否检测或缓解了攻击，以及受保护资源的运行情况。Defender 建议回答资源配置是否符合安全控制或最佳实践。攻击路径显示可能增加风险的条件所构成的建模路径。Cloud Security Explorer 支持针对安全态势关系进行查询。这些安全视图彼此相关，但其证据和响应措施各不相同。

稳健的运维流程会为每项发现指定控制负责人。网络运维负责防护范围、遥测和可用性响应。云安全团队负责安全态势分流和风险优先级排序。应用程序负责人负责验证用户影响和恢复情况。各团队应使用时间戳、资源标识符和事件引用来关联证据，不要把分数变化当作服务中断警报。

## 实际运作方式

在票务活动上线前，公司会盘点为应用程序提供入口的公共 IP 资源。网络工程师会验证相关 VNet 是否已关联到预期的 DDoS Network Protection 配置，以及公共 IP 资源是否在防护范围内。团队会确认能够访问监视视图，并通过非生产环境通知测试警报路由。活动运行手册会列出负责检查攻击遥测并与应用程序团队沟通的人员。

流量事件期间，运维人员会检查受保护资源的 DDoS 监视数据和服务运行状况信号。如果报告了缓解措施，事件记录会记录受影响的公共 IP、开始和结束时间、观察到的影响以及缓解详情。应用程序日志和 WAF 自身的遥测有助于判断合法请求是否也受到影响。网络 DDoS 防护无法解释所有 5xx 响应或应用程序变慢的情况。

在单独的安全态势审查中，Defender for Cloud 显示某个管理终结点的网络建议，指出其暴露范围超出所需范围。审查人员会检查其范围、负责人和修复路径。一条攻击路径通过身份或网络关系将该终结点连接到敏感工作负载。团队会移除不必要的暴露，验证该路径已不再显示，并记录建议状态。将修复部署到生产环境之前，应先测试其对运维的影响。

为开展更广泛的搜索，安全分析师会使用 Cloud Security Explorer 查询符合指定暴露条件的资源。分析师会记录查询条件和订阅范围，然后根据资源配置验证具有代表性的结果。这可以避免因查询遗漏某个订阅或条件过于狭窄而夸大结论。

| 证据来源 | 可证明的内容 | 响应负责人 |
| --- | --- | --- |
| DDoS 监视和缓解报告 | 事件期间的防护活动及受影响的公共资源 | 网络运维 |
| Defender for Cloud 安全分数 | 安全态势建议和安全控制状态 | 云安全团队和资源负责人 |
| 攻击路径分析 | 增加资源风险的建模路径 | 安全架构团队及路径上的负责人 |
| Cloud Security Explorer | 与调查查询匹配的资源及其关系 | 云安全分析师 |
| WAF 日志 | 应用程序层请求检查和规则结果 | 应用程序安全团队 |

:::predict 某个公共应用程序 IP 属于已关联 DDoS Network Protection 的 VNet，但 Defender for Cloud 还显示一项建议以及一条指向敏感工作负载的攻击路径。这是否能证明正在遭受攻击？各团队应分别检查什么？
不能。实时网络层事件的证据应来自 DDoS 监控和缓解遥测数据。该建议描述的是安全状况缺口，而攻击路径则对可能增加风险的关联条件进行建模。网络运维团队应确认受保护 VNet 和公共资源的范围，并检查事件时段的遥测数据。云安全团队应核实该建议、路径节点、资源关系和订阅范围，然后分派有针对性的修复工作。应用程序负责人应将服务影响与应用程序及 WAF 日志关联起来。即使没有正在发生的攻击，安全状况发现也可能需要尽快修复，但不能把它报告为已遭入侵的证据。完成受控配置更改后，应检查建模路径是否已消失，以及服务运行是否仍然正常。
:::
```oca-lab
{
  "id": "az700-core4b-risk-triage-v1",
  "type": "branch",
  "title": "排查网络风险证据",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Defender for Cloud 的一条攻击路径列出了公共管理终结点和敏感工作负载。在将其认定为事件之前，应核实什么？",
      "choices": [
        {
          "label": "仅凭路径结果就宣布已遭入侵。",
          "verdict": "avoid",
          "outcome": "运行时证据不足以支持事件结论。",
          "explain": "建模得出的关系不能证明攻击者曾利用该关系。"
        },
        {
          "label": "核实当前资源、资源关系和订阅范围。",
          "verdict": "best",
          "outcome": "团队能够确认建模路径是否仍然适用。",
          "explain": "攻击路径分析用于建立风险条件模型，不能证明攻击者实际经过该路径。",
          "next": "signal"
        }
      ]
    },
    "signal": {
      "prompt": "路径已确认，且服务报告流量激增。网络运维团队应使用哪些证据评估 DDoS 缓解活动？",
      "choices": [
        {
          "label": "检查受保护公共 IP 在相关时段内的 DDoS 监控和缓解遥测数据。",
          "verdict": "best",
          "outcome": "团队能够评估防护活动及其对资源的影响。",
          "explain": "DDoS 遥测数据会报告范围内资源的网络层检测和缓解情况。"
        },
        {
          "label": "把 Secure Score 当作实时攻击信号。",
          "verdict": "avoid",
          "outcome": "把安全状况证据误当成运行时遥测数据。",
          "explain": "Secure Score 汇总建议和控制状态。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- 把 DDoS 防护当作 Web 应用程序防火墙。两者针对不同的流量层和信号。
- 假设订阅中的每个公共 IP 都受到保护。应验证 VNet 关联和资源范围。
- 把 Defender 建议当作正在发生攻击的证据。它报告的是安全态势，而非实时攻击流量。
- 把攻击路径当作已遭入侵的证明。它建模风险关系，需要验证并修复。
- 把更高的安全分数当作服务运行正常的证明。安全态势和运行时可用性是不同的衡量指标。
- 不检查查询范围和权限，就相信 Cloud Security Explorer 的空结果。
:::

:::exam-lens 考试重点
- 选择 DDoS Network Protection，为范围内的公共资源提供网络层可用性防护。
- 区分 DDoS 缓解、WAF 检查和 NSG 流量筛选。
- 将安全分数和建议解读为安全态势证据。
- 使用攻击路径分析了解相关联的风险条件，而不是断言发生了入侵。
- 使用 Cloud Security Explorer 查询资源关系，并验证搜索范围。
:::

## 总结

- DDoS 防护针对范围内资源的网络层可用性攻击。
- WAF、NSG 和 DDoS 防护涵盖不同的控制和证据。
- Defender for Cloud 建议和安全分数描述安全态势。
- 攻击路径为风险关系建模，并指导有针对性的修复。
- Cloud Security Explorer 支持按范围调查资源及其关系。
