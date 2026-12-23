---
id: saa-l-1.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: zh-hans
title: "边缘应用保护: AWS WAF、Shield、CloudFront 与 API 授权"
summary: "选择合适的边缘控制，验证分阶段 AWS WAF 发布，并保持应用授权与调用方权限绑定。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html
    title: "Testing and tuning AWS WAF protections"
    checked: 2026-12-23
    expect: ["count mode", "web acl"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-rule-statement-type-rate-based.html
    title: "Using rate-based rule statements in AWS WAF"
    checked: 2026-12-23
    expect: ["evaluation window", "aggregate"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html
    title: "AWS CLI reference: wafv2 get-web-acl"
    checked: 2026-12-23
    expect: ["cloudfront", "us-east-1", "webacl"]
  - url: https://aws.amazon.com/shield/faqs/
    title: "AWS Shield frequently asked questions"
    checked: 2026-12-23
    expect: ["shield standard", "shield advanced"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
    title: "Control access to HTTP APIs with JWT authorizers"
    checked: 2026-12-23
    expect: ["issuer", "audience", "scope"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/restrict-access-to-load-balancer.html
    title: "Restrict access to an Application Load Balancer"
    checked: 2026-12-23
    expect: ["cloudfront", "origin"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 结账保护变更阻止了合法客户
一家票务公司在下次售票前添加了 AWS WAF 规则组。预发布测试标记了一条合法的结账请求。公有 CloudFront 入口应继续路由有效请求，而私有订单详情必须仅对正确的已登录客户开放。变更工单需要分别为过滤、源站路径和客户授权提供证据。
:::

## 决定由哪个控制处理哪类请求

| 需求 | 服务或控制 | 验证 |
|---|---|---|
| 检查 HTTP 请求并应用策略 | AWS WAF 保护包，也称为 web ACL | 观察到的规则、范围、优先级、操作及预期的关联资源 |
| 缓解分布式拒绝服务事件 | AWS Shield | 受保护端点的覆盖范围以及所选的任何 Advanced 保护范围 |
| 缓存可复用内容并路由源站请求 | CloudFront | 行为、源站访问限制和客户端响应 |
| 验证用户身份并签发应用令牌 | Amazon Cognito user pool 或其他兼容身份提供商 | 登录、签发者、受众和预期的令牌范围 |
| 针对特定订单执行调用方权限 | API Gateway 授权方与应用授权 | 受保护操作的正面与负面测试 |

AWS WAF 评估发送到所关联受支持资源的 Web 请求。保护包可以包含 AWS Managed Rules、自定义规则和基于速率的规则。规则优先级和操作会影响结果。如果团队同时拥有 CloudFront 分配和单独的区域端点，请确认哪个资源关联到了预期的保护包。测试实际请求路径。CloudFront 源站访问限制和边缘 WAF 规则属于不同控制。请配置源站以仅接受预期连接路径，并在发布过程中予以验证。对于 ALB 源站，请使用适合该架构的 AWS 文档化源站限制，而不要假设客户端总是使用 CloudFront 地址。

AWS Shield Standard 为受支持的 AWS 服务提供自动基线保护。AWS Shield Advanced 在正确配置时满足受覆盖资源的额外 DDoS 保护需求。在依赖任何特定保护或响应能力之前，请核实服务条件和实际受保护资产。分布式流量型事件与配置错误的 API 授权规则需要不同的证据与负责人。

## 分阶段引入过滤

先使用代表结账、登录、目录搜索和预期合作伙伴请求的常规有效预发布流量。参考 [AWS WAF 测试指南](https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html)，在强制执行之前先以计数（count）模式检查新规则。理解预发布行为后，请纳入 AWS 推荐的生产发布审查。count 模式会显示匹配情况但不触发该规则的阻止操作。另一条终止规则仍可能决定该请求。在启用阻止操作前，请审查匹配数、状态码、延迟以及变更的精确影响。

基于速率的规则根据配置的标准、评估窗口、请求限制和操作来聚合请求。确定聚合对该站点代表什么。例如，许多真实客户可能共享企业互联网地址，因此在单个浏览器测试中看似合理的仅按地址阈值可能会误伤企业客户。根据已批准样本统计典型购买窗口的请求数，检查是否会超过拟议阈值。选择满足部署需求的保护组合并记录原因。

保留受控回滚至上一个已批准规则集的能力，并核实回滚后仍应生效的现有规则。仅检查预期状态码的测试可能会漏掉源站返回的重定向或失败。记录响应来自边缘控制、API 授权方还是业务服务。将客户侧结果与其对应的可观测性信号进行比对。

## 使用文档化的 AWS CLI 检查分阶段配置

[AWS CLI get-web-acl 参考](https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html)使用名称、ID、范围和区域来定位 WAF 保护包。对于 CloudFront 范围的保护包，请在 CLI 调用中使用 `CLOUDFRONT` 和 `us-east-1`。对于区域关联，请使用其区域和 `REGIONAL`。此只读版本假设已存在培训保护包，请替换示例名称和 ID。

```bash
aws wafv2 get-web-acl --scope CLOUDFRONT --region us-east-1 \
  --name checkout-training --id 11111111-2222-4333-8444-555555555555 \
  --query 'WebACL.{Name:Name,DefaultAction:DefaultAction,Rules:Rules[].{Name:Name,Priority:Priority,Action:Action,Override:OverrideAction}}' \
  --output json
```

记录目标规则使用的是 count 操作还是强制操作。检查托管规则组时，请在完整配置中同时检查组覆盖和单个规则操作覆盖。上述投影显示组级设置。确认是哪个分配或区域资源使用所检查的保护包。如果保护包正确但目标关联指向了另一个保护包，则预期发布阶段在受测路径上并未生效。使用 WAF 指标与受保护服务的匹配时间戳来比对变更。

## 将客户授权与请求过滤分开处理

对于 API Gateway HTTP API，JWT 授权方可以检查身份提供商的签发者、受众和相关令牌声明。在适用处为受保护路由配置所需的授权范围。对于订单详情 API，即使客户已正确通过身份验证，也只能读取自己的订单。应用必须执行这一针对特定资源的所有权决策。请测试有效客户读取自己的合成订单、已登录测试客户请求不属于自己的订单，以及缺少必需身份验证的请求。保存测试结果时不要记录令牌或敏感订单数据。

明确区分结账、目录和受保护账户行为。在合适处缓存带版本的公有资源，并将私有响应配置为避免共享特定客户的数据。当涉及缓存行为和源站请求选项时，测试预期的授权状态是否能到达应用。正面测试是在更新后的控制下执行真实的合成购买和账户查看。负面测试用于确认范围外的测试身份无法查看数据。在启用阻止规则之前和下次配置调整之后，都在受控发布演练中执行这两项测试。

:::exam-lens 选择作出所需决策的控制
WAF 过滤 Web 请求，Shield 处理 DDoS 保护，CloudFront 负责边缘和源站路径。令牌授权方检查对 API 路由的访问权限，而应用仍需决定已认证客户可访问哪些记录。
:::

## 选择提升阈值与回滚触发条件

引入新 WAF 规则前，先记录每条路由的允许请求数、响应状态和 WAF 匹配数。在观察与强制阶段保持相同的区域或 CloudFront 范围。分别在繁忙时段和安静时段审查匹配项。纳入浏览器结账请求和使用已批准客户端的服务间请求。即使整体错误率保持平稳，订单确认路径上的误报仍可能构成严重业务事件。

向变更所有者提供简短检查清单。确认规则名称和优先级，在落实敏感数据处理的前提下审查抽样请求，记录发布时间，并确定谁能恢复经审查的 count 行为。提升后，将 WAF 计数与边缘响应和应用日志进行对比。如果有效请求开始失败，先确定是哪一层拒绝了它。在培训环境中复现后收窄规则范围，并重复允许请求测试后再重新提升。
