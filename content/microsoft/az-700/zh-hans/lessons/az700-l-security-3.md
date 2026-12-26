---
id: az700-l-security-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-3
lang: zh-hans
title: 设计和配置 Azure WAF 策略
summary: 将 WAF 策略放在正确的 HTTP 强制执行点，调整托管规则和自定义规则，并依据日志证据从检测模式切换到防护模式。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/networking/design-guide/web-application-firewall
  title: Web Application Firewall for Azure networks (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A WAF policy is a standalone Azure resource that contains
  - Deploy WAF as a policy attached to either Azure Application Gateway
  - WAF operates only at Layer 7 and understands HTTP semantics
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/afds/waf-front-door-policy-settings
  title: Policy settings for Web Application Firewall in Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - A web application firewall (WAF) policy allows you to control access
  - the WAF doesn't take any actions other than to monitor and log
  - the WAF takes the specified action if a request matches a rule
- url: https://learn.microsoft.com/en-us/azure/web-application-firewall/ag/create-waf-policy-ag
  title: Create Web Application Firewall policies for Application Gateway (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - All new Web Application Firewall's WAF settings
  - In Detection mode, WAF doesn't block any requests
  - matching rules defined in the Microsoft Managed Rulesets you selected are blocked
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
一家零售公司通过 Azure Front Door 运行公共店面，并在 Application Gateway 后运行区域订单应用程序。安全审查要求对常见 Web 攻击实施托管防护，但应用程序团队使用的自定义查询参数可能触发误报。团队必须选择合适的 WAF 部署位置，安全地调整策略行为，并将策略绑定到预期的侦听器或终结点。
:::

## 需要了解的内容

### WAF 检查什么

Web 应用程序防火墙会检查 HTTP 请求中与应用程序层攻击相关的模式。Azure WAF 策略包含运行模式、托管规则集、自定义规则和排除项。托管规则提供由供应商维护的检测逻辑，用于应对常见威胁。自定义规则用于表达特定于应用程序的条件，例如源 IP 限制或请求属性。如果确认误报影响了合法流量，排除项可防止特定请求组件受到指定托管规则的检查。

排除项是范围有限的例外，不是全局关闭防护的方法。应找出产生误报的确切规则、匹配变量和选择器。确认应用程序确实需要被排除的输入。将例外限制在适用范围最小的策略中，并记录其存在原因。宽泛的排除项可能会使仍需检查字段中的恶意内容逃过检测。

### Front Door 和 Application Gateway 的部署位置

Azure Front Door 是一项全球边缘服务，适用于需要全球 HTTP 入口和边缘传送的面向 Internet 的应用程序。其 WAF 策略根据策略范围与 Front Door 资源相关联，例如域或路由终结点。Application Gateway 是区域应用程序交付服务，其 WAF 会保护经过该网关的流量。其 WAF 策略可关联到网关、侦听器或基于路径的规则范围。范围决定哪些请求继承该策略。

选择与实际请求路径相符的 WAF 位置。如果用户通过 Front Door 进入，然后到达 Application Gateway 源站，这两项服务都可能位于请求路径中，但每项策略都只在自己的强制执行点保护流量。不要把 WAF 策略当作独立的网络筛选器，以为它能保护用户也可以通过其他未受保护路径访问的后端。若架构要求检查流量，请限制其他访问路径。

### 检测模式和防护模式

检测模式会评估请求并记录匹配项，但不会阻止请求。在初始调整期间或调查疑似误报时使用此模式。它不提供主动防护。防护模式会对匹配的请求执行已配置的操作，通常包括阻止并记录。应规划受控切换流程：观察真实流量、查看日志、仅调整有充分理由的排除项或规则设置，然后在启用防护模式时进行监控并准备回滚方案。

不要仅因策略存在就认定它正在保护流量。策略必须已启用、关联到正确的资源范围，并位于流量路径上。确认诊断设置，并检查正确的 WAF 日志目标。检测模式下的策略可以报告类似攻击的匹配项，同时允许请求到达应用程序。这种行为适用于策略调整阶段，但不能满足阻止这些请求的要求。

### 托管规则集和自定义规则

可用的托管规则集及其版本取决于 WAF 产品和层级。选择规则集之前，请查阅当前产品文档。较新的规则集可能提高覆盖范围，但也可能改变匹配结果并增加误报。在检测模式下分阶段更换规则集，检查日志，并测试具有代表性的应用程序行为，然后再切换到防护模式。

托管规则和自定义规则用途不同。托管规则会针对请求组件检测已知攻击模式。自定义规则则用于表达本地策略，例如允许已知合作伙伴的 IP 范围，或阻止不允许的方法。评估顺序和操作都很重要。根据产品和规则语义，自定义允许规则可能影响后续检查是否执行。请查阅特定于 Front Door 或 Application Gateway 的规则文档，不要假设两个产品中标签相同的规则行为也相同。

### 比较策略决策

| 需求 | Front Door WAF | Application Gateway WAF |
| --- | --- | --- |
| 保护全球 HTTP 入口点 | 将策略关联到接收该域或路由的 Front Door 范围 | 不是全球边缘强制执行点 |
| 保护区域网关侦听器 | 可在边缘提前检查，但不能取代网关范围 | 根据需要将策略关联到网关、侦听器或路径范围 |
| 观察可能的误报 | 检测模式会记录匹配项并允许请求 | 检测模式会记录匹配项并允许请求 |
| 阻止匹配的请求 | 防护模式会执行已配置的操作 | 防护模式会执行已配置的操作 |
| 豁免已确认的请求字段 | 在策略中配置范围有限的排除项 | 在策略中配置范围有限的排除项 |

## 实际工作方式

店面团队先创建一个处于检测模式的 Front Door WAF 策略。Application Gateway 后的订单 API 也有自己的策略，因为区域侦听器还是经批准的合作伙伴流量的直接入口点。安全团队发现名为 `searchText` 的查询参数会触发一条托管规则，该规则针对有文档记录的旧版查询格式。

使用门户为正确的产品创建策略，选择已部署层级支持的适当托管规则集，并从检测模式开始。将 Front Door 策略关联到预期的 Front Door 域或路由。对于 Application Gateway，请选择实际处理该请求的网关、侦听器或路径规则。如果某个无关主机的要求不同，请避免对其应用侦听器级策略。

安全的调整流程如下：

1. 通过 WAF 强制执行点发送正常的店面和 API 流量。确认无法通过非预期的公共路径访问源站。
2. 启用诊断日志，并记录每个报告事件的时间、请求路径、匹配规则、操作和策略范围。
3. 在测试环境中重现合法请求，并确认触发匹配的确切请求组件。
4. 仅当应用程序确实需要时，才为确切的变量和选择器添加范围有限的排除项。不要为了消除一条匹配记录而排除整个查询字符串。
5. 重新测试合法请求和具有代表性的攻击类请求。如果测试只验证了业务请求，可能会遗漏范围扩大的绕过漏洞。
6. 在负责人认可日志证据和排除项后，切换到防护模式。监控被阻止的请求，并保留回滚流程。

可以通过门户或 ARM/Bicep 资源创建 Application Gateway 策略。下面的简化资源声明展示了关联概念；规则集类型和版本等生产环境取值必须与已部署网关当前支持的值一致。

```bicep
resource wafPolicy 'Microsoft.Network/ApplicationGatewayWebApplicationFirewallPolicies@2023-09-01' = {
  name: 'storefront-waf'
  location: resourceGroup().location
  properties: {
    policySettings: {
      state: 'Enabled'
      mode: 'Detection'
    }
  }
}
```

此策略资源仍需配置托管规则，并关联到预期的 Application Gateway 范围。部署前，请查阅 Microsoft 当前文档中的 API 版本和架构。不完整的策略声明不能作为可用于生产环境的 WAF 配置。

切换到防护模式后，如果请求被阻止，请将客户端请求与 WAF 日志及匹配规则关联起来。如果事件对应合法请求，请确定范围最小且安全的调整方式。如果请求具有恶意，应保留阻止措施，并将日志用作事件证据。还应单独检查应用程序响应，因为 403 也可能来自应用程序授权或其他代理。

### WAF 规则调优审查示例

准确记录请求证据：产品、侦听器或路由、来源、时间戳、请求路径、匹配规则、操作，以及日志中指出的组件。Front Door 和 Application Gateway 都可能检查请求，因此要确认事件由哪个执行点生成。边缘节点成功响应不能证明区域网关也接受了同一请求，一个策略中的排除项也不会自动应用到另一个策略。

检测模式可帮助负责人观察匹配情况并进行调优，但不会阻止请求。预防模式下，托管规则可能会将应用专用字段判定为可疑，从而阻止合法请求。在测试环境中重现请求，确定应用是否需要该字段，并将任何例外限制在最小的选择器和策略范围内。然后测试正常业务请求和有代表性的攻击式请求。提升策略变更前，与应用和安全负责人一起审查结果。如果证据不足以确认误报，应保留保护措施并调查应用行为。
:::predict Application Gateway WAF 策略处于预防模式，阻止了合作伙伴 webhook，但访问 storefront 的 Front Door 请求仍成功。WAF 日志指出一条托管规则和一个具体请求字段。操作员在修改策略前应核实什么？
确认请求经过预期的 Application Gateway 侦听器，检查匹配规则和字段，并在受控环境中重现合法 webhook。如果应用确实需要该字段，只考虑针对已确认变量和选择器的狭窄排除项，然后重新测试合法请求和攻击式请求。Front Door 的证据应单独保存，因为两项策略保护不同的执行点。不要为了恢复一个请求而全局停用托管规则集。
:::

```oca-lab
{
  "id": "az700-waf-false-positive-scope",
  "type": "branch",
  "title": "调优一项 WAF 误报，同时避免削弱策略",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "在检测模式下，Application Gateway WAF 日志显示一条托管规则匹配了有效合作伙伴 webhook 中的 `searchText`。策略负责人在启用预防模式前应做什么？",
      "choices": [
        {
          "label": "重现有效请求，确认必需字段，并测试范围狭窄的排除项以及攻击式请求。",
          "verdict": "best",
          "outcome": "负责人可以调优已确认的应用冲突，同时检查恶意模式是否仍能被检测到。",
          "explain": "排除项应针对已确认变量和选择器中的最小范围。变更执行策略前，要验证业务流量和有代表性的攻击式输入。",
          "next": "second"
        },
        {
          "label": "停用托管规则集，因为一条有效请求与之匹配。",
          "verdict": "avoid",
          "outcome": "这项变更在没有证明所有匹配流量都安全的情况下移除了更广泛的保护。",
          "explain": "单次误报不足以成为停用无关托管检测规则的理由。先重现请求，并确定准确的规则和变量。"
        }
      ]
    },
    "second": {
      "prompt": "排除项已通过测试。在宣布 WAF 已保护 storefront 和合作伙伴路由前，必须检查什么？",
      "choices": [
        {
          "label": "仅凭策略资源名称和一次成功的 storefront 响应，就认定两条路由都受到保护。",
          "verdict": "avoid",
          "outcome": "即使 storefront 请求成功，合作伙伴路由仍可能未受保护。",
          "explain": "策略存在并不能证明它已关联，或已对每条路径执行检查。验证每种产品范围及相应请求证据。"
        },
        {
          "label": "核实策略在实际 Front Door 和 Application Gateway 范围内的关联情况，然后确认没有意外的直达路径绕过检查。",
          "verdict": "best",
          "outcome": "审查过程会确认每条请求路径都经过其执行点预期使用的策略。",
          "explain": "WAF 策略只保护到达其关联范围的流量。检查实际路由和侦听器，并测试任何备用源站路径。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **让生产策略一直处于检测模式。** 检测模式会报告匹配项，但允许请求通过。调整完成且阻止要求已生效后，应切换到防护模式。
- **创建策略却未关联。** 请在实际的 Front Door 终结点或 Application Gateway 侦听器和路由上验证策略范围。
- **假设边缘策略能保护直接访问源站的流量。** 检查其他公共路由，并关闭绕过预期强制执行点的访问路径。
- **为一条误报添加宽泛的排除项。** 仅排除经过验证的确切请求组件和规则。
- **未经支持情况核实就跨产品复制规则集选择。** 确认层级、产品和当前规则集版本。
- **把请求被阻止当作 WAF 导致阻止的证据。** 更改配置前，先关联时间戳、策略、规则和诊断日志。
:::

:::exam-lens 考试重点
- 根据流量架构选择 Front Door 或 Application Gateway WAF 部署位置。
- 区分检测模式和防护模式，并说明它们对请求的影响。
- 使用托管规则、自定义规则和范围有限的排除项配置策略。
- 为域、网关、侦听器或路径选择合适的策略关联范围。
- 调整策略前，先使用 WAF 日志诊断误报。
:::

## 总结

- WAF 策略包含运行模式、规则和排除项。
- 检测模式用于观察和记录。防护模式会执行已配置的操作。
- Front Door 和 Application Gateway 保护 HTTP 路径中的不同位置。
- 策略关联范围决定哪些请求受到保护。
- 根据证据使用范围有限的排除项调整误报。
- 确认直接访问源站的路径不会绕过预期的 WAF。
