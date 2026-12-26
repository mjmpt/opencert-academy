---
id: awsdop-l-010
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-1-4
lang: zh-hans
title: 通过受控金丝雀发布 Lambda 版本
summary: 使用加权别名、CodeDeploy 流量转移、CloudWatch 警报和自动回滚来降低发布风险。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/us_en/lambda/latest/dg/configuring-alias-routing.html
  title: Implement Lambda canary deployments using a weighted alias
  checked: '2026-12-13'
  expect:
  - You can use a weighted alias to split traffic between two different versions
  - Both versions must be published
  - The weighted alias routing configuration is the underlying capability
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployment-configurations.html
  title: Working with deployment configurations in CodeDeploy
  checked: '2026-12-13'
  expect:
  - CodeDeployDefault.LambdaCanary10Percent5Minutes
  - Shifts 10 percent of traffic in the first increment
  - The remaining 90 percent is deployed five minutes later
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployment-groups-configure-advanced-options.html
  title: Configure advanced options for a deployment group
  checked: '2026-12-13'
  expect:
  - You can create an alarm for errors in a Lambda function
  - Roll back when alarm thresholds are met
  - CodeDeploy will redeploy the last known good revision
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
一家送餐公司运行一个用于计算配送费的 Lambda 函数。新版本改变了函数处理偏远郊区的方式，并增加了对定价表的查询。单元测试通过，暂存环境测试也成功，但生产流量包含不常见的地址格式，并且晚餐时段会出现流量突增。发布经理希望只让一小部分生产请求使用新代码，在变更窗口内监控错误信号，并在信号超过阈值时自动将流量切回稳定版本。

该函数已经发布了版本 42，并由 `live` 提供访问。发布流水线将发布版本 43，然后要求 CodeDeploy 以金丝雀方式转移流量。运维目标是为调用方保留一条稳定的调用路径，在真实负载下评估候选版本，并使回滚决策不依赖有人盯着仪表板。团队还必须了解警报状态的含义，以及 CodeDeploy 检测到该状态后会执行什么操作。
:::

## 需要了解的内容

### 已发布版本和别名

未限定版本的 Lambda 函数名称可能指向 `$LATEST`，其代码和配置都可能发生变化。已发布版本是不可变的快照。别名是一个有名称的指针，客户端可以调用它，例如 `live`。将 API Gateway、事件源或其他调用方指向别名后，部署就可以更改路由，而无需修改每个集成。别名是生产调用方使用的稳定契约；编号版本则用于标识正在比较的代码快照。

加权别名最多可以在同一函数的两个已发布版本之间分配调用流量。这两个版本必须使用相同的执行角色和相同的死信队列配置，或者都不配置死信队列。别名不能路由到 `$LATEST`。这些限制在发布准备期间很重要：候选版本和稳定版本之间的配置漂移可能导致无法路由，而测试可变的 `$LATEST` 并不能验证生产环境将收到的确切已发布构件。

权重表示概率分布，而不是精确的请求计数。在调用量较低时，短时间内观察到的流量占比可能与配置的百分之十明显不同。因此，小规模金丝雀可以限制影响范围，但提供的统计证据仍可能较弱。对于重要指标，应观察足够多的请求并选择合适的时间窗口，再判断图表平稳是否代表成功。Lambda 日志的每条 `START` 记录都包含被调用的版本；别名指标也可以按 `ExecutedVersion` 维度区分。这些信息有助于判断故障来自候选版本还是基线版本。

### CodeDeploy 控制流量转移

对于 Lambda 部署，CodeDeploy 会随着部署进度更改加权别名。金丝雀部署分两个流量阶段：先将初始比例的流量发送到候选版本，然后在配置的时间间隔后转移剩余流量。线性部署会以重复的等量增幅转移流量。一次性部署则立即将所有流量发送到更新后的版本。应根据团队需要多快获得信号，以及能够承受多大影响范围来选择模式。金丝雀部署提供明确的观察时段，但不能保证样本包含所有输入形式。

预定义的 `CodeDeployDefault.LambdaCanary10Percent5Minutes` 配置先发送百分之十的流量，五分钟后再发送剩余的百分之九十。其他预定义选项会使用不同的初始比例或时间间隔。部署组将 Lambda 应用和部署配置关联到警报及回滚行为等运维设置。在 AWS SAM 部署中，`AutoPublishAlias` 会在函数代码发生变化时创建并更新指定别名，而 `DeploymentPreference` 会选择 CodeDeploy 流量转移策略。也可以通过其他受支持的部署工具配置部署，但别名和部署组仍必须指向预期的函数和别名。

### 警报将观测结果转化为部署决策

CodeDeploy 可以监控与部署组关联的 CloudWatch 警报。对于 Lambda 部署，警报可以监控函数错误。将警报关联到部署组之前，必须先在 CloudWatch 中创建该警报。应根据服务配置有意义的指标、阈值、评估窗口和缺失数据处理方式，然后在关联时使用准确的警报名称。阈值应反映不可接受的影响，而不是服务中已知的后台故障所产生的任何错误。

受监控的警报变为活动状态时，CodeDeploy 可以停止部署。应启用针对警报阈值的回滚条件，以便将最后一个已知良好修订版作为新部署重新部署。停止部署和执行回滚相关，但属于不同操作：监控可以停止流量转移进度，而回滚设置会请求部署最后一个已知良好修订版。启用其中一项并不表示另一项也已配置。还应决定在无法获取警报状态时部署应如何处理。如果警报不可用仍继续部署，部署可能会在缺少预期安全信号的情况下继续，因此这一选择应遵循明确的可靠性策略。

| 发布控制 | 变更内容 | 最适用的情况 | 需要记住的限制 |
|---|---|---|---|
| 加权别名 | 在两个已发布版本之间分配调用流量 | 通过稳定的函数别名逐步扩大影响范围 | 观察到的流量占比会变化，尤其是在调用量较低时 |
| 金丝雀 | 先转移一部分流量，再稍后转移剩余流量 | 在全面推广前设置明确的观察期 | 短时间间隔可能无法发现延迟发生或罕见的故障 |
| 线性 | 通过多次等量增幅转移流量 | 在影响范围扩大时设置多个检查点 | 每个阶段都需要有效的警报和足够的信号 |
| 一次性 | 一次变更就转移所有流量 | 风险较低或变更受到严格控制，且可接受立即切换的情况 | 无法在生产环境中进行部分流量观察 |
| 警报回滚 | 满足配置的条件时停止部署进度并部署已知良好修订版 | 自动应对可测量的回归问题 | 依赖警报质量、权限和正确的回滚设置 |

## 实际工作方式

配送费函数的别名 `live` 当前指向版本 42。流水线使用上述 Lambda 金丝雀配置部署版本 43。团队已创建名为 `delivery-fee-candidate-errors` 的 CloudWatch 警报，并将其关联到 CodeDeploy 部署组。该警报评估函数错误指标，并在超过配置阈值时转换为 `ALARM`。部署组已启用针对警报阈值的回滚。

变更的第一阶段如下：

1. 构建流程将候选代码和配置发布为版本 43。部署使用 `live` 别名和预期的 CodeDeploy 部署组。调用方继续调用 `live`；它们不需要新的函数名称。
2. CodeDeploy 更新别名路由，将百分之十的流量发送到版本 43，其余流量仍发送到版本 42。这就是金丝雀观察期。团队通过检查按版本区分的指标或 `START` 日志条目，确认版本 43 正在接收请求。
3. 在此期间，运维人员监控警报状态和有用的应用程序信号，包括验证失败情况，以及单独检测的延迟信号。警报是自动化的关卡。仪表板可以提供背景信息，但让人员点击回滚按钮并不是安全机制。
4. 如果警报进入 `ALARM`，CodeDeploy 会停止部署。由于已启用警报回滚，CodeDeploy 会启动新的部署以恢复最后一个已知良好修订版，并将别名路由切回。团队记录这两个部署 ID，并检查回滚后警报是否恢复到正常状态。
5. 如果警报在整个观察期内都未触发，CodeDeploy 会将剩余流量转移到版本 43。随后，团队验证部署是否完成，并在全面推广后继续监控。部署完成只表示流量转移已结束，并不表示所有可能的输入都已测试。

如果要在托管部署之外手动进行加权别名试验，可以使用 AWS CLI 设置候选版本的权重。这展示了路由配置，但手动更改别名本身不会配置 CodeDeploy 警报监控或回滚。在生产自动化中，应使用负责流量转移的部署组和部署首选项，避免单独的脚本与 CodeDeploy 同时修改路由。

```bash
aws lambda update-alias \
  --function-name delivery-fee \
  --name live \
  --routing-config 'AdditionalVersionWeights={"43"=0.10}'
```

如果别名的主版本是 42，这会将额外的百分之十流量路由到 43，其余流量仍发送到 42。在 CodeDeploy 部署期间，应让 CodeDeploy 管理此状态。要检查别名配置的路由行为，请查询别名并确认主版本和路由权重：

```bash
aws lambda get-alias \
  --function-name delivery-fee \
  --name live
```

团队应提前商定什么程度的金丝雀证据才算充分。对于流量量大的同步 API，且错误指标能快速反映问题时，五分钟的观察期可能合适；对于低调用量函数或处理过程有延迟的异步工作负载，五分钟可能太短。部署配置决定何时转移流量；警报的指标周期和评估逻辑决定信号何时触发。应协调这两个时间安排，以便系统能在下一次流量转移前检测到故障。如果警报需要多个周期才能完成评估，五分钟的金丝雀部署可能在警报变得有意义之前就已完成。

回滚是一次新部署，因此警报触发后应检查回滚状态和别名路由。确认先前版本正在接收流量、候选版本不再接收预期的生产流量占比，并检查重试或排队事件是否造成了第二种症状。保留日志、警报历史记录和两次部署记录，以便诊断。修复缺陷后，应发布修正版本并运行新的受控部署，而不是尝试编辑旧的已发布版本，因为它无法更改。

:::predict 证据：Lambda 金丝雀发布期间，配置的告警在五分钟间隔结束前进入 ALARM。部署组已启用告警监控和阈值回滚。操作员下一步应验证什么？
验证 CodeDeploy 已停止发布推进并启动回滚，然后检查回滚部署和别名路由，确认版本 42 正在为预期流量提供服务。
:::

:::warning 常见问题
- **将别名路由到 `$LATEST`。** 先发布两个版本。加权路由要求使用已发布版本，不能使用 `$LATEST`。
- **期望样本流量恰好为百分之十。** 流量分配是概率性的。应使用足够的流量和观察时间来判断候选版本的信号。
- **添加警报却遗漏回滚。** 确认部署组同时启用了警报监控和针对警报阈值的回滚条件。
- **使用无法反映候选版本健康状况的警报。** 选择与不可接受的服务影响相关的指标和阈值，并验证其维度和评估窗口。
- **允许第二个流程在 CodeDeploy 部署期间更新别名。** 让一个部署控制器负责管理流量权重，避免更新冲突。
- **把部署停止当成服务已恢复的证明。** 检查回滚部署，并确认别名现在将流量路由到已知良好版本。
:::

:::exam-lens 考试重点
- 当 Lambda 发布需要在已发布版本之间进行部分生产流量曝光时，选择加权别名路由。
- 根据流量转移进度和观察点，区分金丝雀、线性和一次性流量模式。
- 理解 CloudWatch 警报状态如何导致 CodeDeploy 停止部署，以及自动回滚行为需要单独配置。
- 了解别名的前提条件，包括两个已发布版本，以及兼容的执行角色和死信队列配置。
- 评估金丝雀时，要考虑路由的概率性，以及对充足流量和观察时间的需求。
:::

## 总结

- 稳定别名让调用方继续使用同一个函数目标，同时允许更改版本路由。
- 加权别名会在最多两个兼容的已发布版本之间分配流量，而不能使用 `$LATEST`。
- CodeDeploy 可以使用金丝雀、线性或一次性部署配置转移 Lambda 流量。
- CloudWatch 警报提供可测量的部署信号，必须启用针对警报阈值的自动回滚。
- 回滚是一次新部署；关闭事件前，应验证其状态和最终的别名路由。
- 根据实际流量和检测需求，调整金丝雀观察期和警报评估窗口。
