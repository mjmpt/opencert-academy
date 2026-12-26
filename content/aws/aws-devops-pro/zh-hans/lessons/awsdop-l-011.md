---
id: awsdop-l-011
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-2-1
lang: zh-hans
title: 构建可复用的基础设施并管理其生命周期
summary: 组合已版本化的基础设施组件，审查堆栈变更，并为生命周期任务选择 AWS 配置服务。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain2.html
  title: DOP-C02 Domain 2 task statements
  checked: '2026-12-13'
  expect:
  - Define cloud infrastructure and reusable components
  - Composing and deploying IaC templates
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/modules.html
  title: CloudFormation modules
  checked: '2026-12-13'
  expect:
  - CloudFormation modules
  - reusable resource configurations
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
  title: CloudFormation change sets
  checked: '2026-12-13'
  expect:
  - change sets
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
一家区域性支付公司拥有六个 AWS 账户，每个团队都构建了自己的 VPC、日志记录和部署角色。安全审查发现，流日志保留期限和公有子网默认设置不一致。平台团队需要提供团队可使用的可复用基础设施，同时确保变更在资源生命周期内可供审查和恢复。
:::

## 需要了解的内容

### 复用有多种含义

基础设施即代码（IaC）通过已版本化的文件描述所需基础设施，使操作人员能够审查和重现变更。AWS 工具包括 CloudFormation 模板、可合成 CloudFormation 的 AWS CDK 应用，以及用于无服务器应用的 AWS SAM。根据团队的编写需求和部署模型选择工具，并确保已部署的构件及其参数可追溯到源代码修订版本。

可复用组件应公开经过审慎设计的输入和输出。CloudFormation 嵌套堆栈可将父堆栈与单独维护的模板组合起来。CloudFormation 模块通过类型化接口封装资源模式，以便在模板中使用。CDK 构造是代码级抽象，可合成一个或多个资源。这些机制处于不同的编写层。它们不能取代对最终资源、权限和生命周期行为的检查。

复用应统一安全默认设置，同时不隐藏因环境而异的决策。例如，网络组件可以要求将 CIDR 范围和经批准的子网数量作为参数，同时始终启用必需的日志记录。避免使用范围过广的参数，以免调用方能够禁用基本控制措施。为参数设置有用的约束和说明，并仅通过输出提供使用者确实需要的值。包含数十个开关的组件会变成另一种编程语言，也比几个目标明确的组件更难验证。

### 生命周期和变更控制

堆栈是由模板和参数组成的受管理单元。其生命周期包括初始创建、更新、偏差审查，以及最终删除或保留。更新之前，应创建并审查变更集，以了解拟议的新增、修改和移除操作。变更集只是预览，并不能证明更新一定会成功。它不会验证每种运行时情况，资源提供程序仍可能拒绝某项操作。

某些属性变更需要替换资源。替换可能会中断服务，或创建暂时重复的资源。保留策略和删除策略可以保护选定的含数据资源，但必须与预期的停用流程保持一致。将逻辑 ID 视为模板中的稳定标识符。重命名逻辑 ID 后，系统可能会将其视为移除一个资源并创建另一个资源，即使新定义与旧定义相似。

配置管理是资源预置的补充。Systems Manager State Manager 可以维护受管节点配置，AWS Config 可以根据规则评估资源配置，AppConfig 可以管理应用配置和渐进式部署。应根据变更对象进行选择：基础设施资源、操作系统状态、合规性评估或应用设置。CloudFormation 模板本身并不能持续监控所有手动变更或外部变更的合规性。

### 可复用的治理

组件可以编码安全标准，例如加密设置、私有网络、最小权限角色和必需标签。通过受控的存储库或目录发布版本。使用者应了解自己使用的版本，平台团队应先在有代表性的环境中测试升级，再广泛采用。AWS Service Catalog 可向内部使用者提供受治理的产品；仅有模板存储库并不能限制谁可以启动产品。

| 机制 | 复用层 | 典型适用场景 | 审查关注点 |
|---|---|---|---|
| 嵌套堆栈 | CloudFormation 模板组合 | 将大型堆栈拆分为分别维护的部分 | 父堆栈和子堆栈的更新依赖关系 |
| CloudFormation 模块 | 类型化模板抽象 | 在多个模板间共享资源模式 | 版本和输入约定 |
| CDK 构造 | 编程模型 | 使用受支持的语言构建抽象 | 合成的模板和依赖行为 |
| Service Catalog 产品 | 受治理的使用者产品 | 让团队预置经批准的配置 | 产品组合访问权限和产品版本 |

## 实际工作方式

平台团队首先确定重复出现的基线，并将固定控制措施与因环境而异的输入分开。团队构建可复用的日志记录组件，在开发账户中进行测试，然后发布不可变的模板版本。以下模板展示了 CloudFormation 约定的一小部分。它要求提供存储桶名称前缀，并启用加密；生产策略可以增加组织特有的控制措施。

```yaml
Parameters:
  LogBucketName:
    Type: String
    AllowedPattern: '^[a-z0-9][a-z0-9-]{2,40}$'
Resources:
  AuditBucket:
    Type: AWS::S3::Bucket
    Properties:
      BucketName: !Ref LogBucketName
      BucketEncryption:
        ServerSideEncryptionConfiguration:
          - ServerSideEncryptionByDefault:
              SSEAlgorithm: AES256
      PublicAccessBlockConfiguration:
        BlockPublicAcls: true
        IgnorePublicAcls: true
        BlockPublicPolicy: true
        RestrictPublicBuckets: true
```

审查流程有明确步骤。首先，验证模板并运行组织使用的策略检查。其次，使用有代表性的参数部署到非生产堆栈。第三，检查变更集中的资源替换、删除和权限变更。第四，通过常规变更记录审批变更。第五，执行更新并验证堆栈状态和服务运行状况。最后，记录已部署的模板版本，以及任何有意保留的偏差或例外。

CLI 工作流可以将预览与执行分开。将模板构件和变更集名称关联到经过审查的提交。以下示例使用了一个命名堆栈和一个本地模板文件：

```sh
aws cloudformation validate-template --template-body file://baseline.yaml
aws cloudformation create-change-set \
  --stack-name platform-audit \
  --change-set-name review-2026-12-13 \
  --template-body file://baseline.yaml \
  --change-set-type UPDATE
aws cloudformation describe-change-set \
  --stack-name platform-audit \
  --change-set-name review-2026-12-13
```

执行之前，确认目标账户和区域，将拟议操作与变更请求进行比较，并验证模板版本就是已测试的版本。如果堆栈报告存在偏差，应确定差异是经批准的、意外的，还是由 CloudFormation 无法完全跟踪的资源属性造成的。应有意地协调处理。盲目覆盖手动变更可能会移除必要的紧急修复，而接受所有偏差则可能使受管理配置失去价值。

对于共享组件，应建立发布流程。所有者测试新的模块或嵌套模板版本，记录输入和输出，并发布新版本。使用方团队通过代码审查更新其引用。如果之前的更新更改了数据或替换了资源，回滚就不能简单地理解为“使用旧版本”。制定回滚计划之前，应检查资源是否可逆以及保留设置。

:::predict 变更集拟替换共享日志存储桶，而六个账户正在使用该组件。平台审查人员在执行前应做什么？
将替换视为数据和连续性风险。检查存储桶的保留与删除策略、使用者引用和拟议替换的详细信息。确认现有日志仍可用，并已使用有代表性的参数测试替换方案。如果变更无法保留所需数据或服务连续性，请修改组件或制定分阶段迁移计划，然后创建并审查绑定到已批准版本的新变更集。
:::

:::warning 常见陷阱
- **将模板验证成功视为部署成功的保证。** 验证会检查模板结构，但权限、配额、服务限制和运行时情况仍可能导致失败。
- **将基线中的所有行为都设为可选。** 不应通过随意设置参数就轻易禁用必需控制措施。
- **假定变更集能提供完整的安全保证。** 它会预览操作，但无法预测每一种服务端故障。
- **重构时更改逻辑 ID，却不检查生命周期影响。** 重命名可能导致资源替换，或删除后重新创建。
- **仅使用 IaC 作为配置控制手段。** 节点状态、应用设置和偏差检测可能需要使用 Systems Manager、AppConfig 或 AWS Config。
- **发布可变构件。** 经过审查的部署应明确标识所用模板或软件包的确切版本。
:::

:::exam-lens 考试重点
- 根据所需工作，在 CloudFormation、CDK、SAM、嵌套堆栈、模块和配置服务之间进行选择。
- 说明可复用组件如何编码标准，同时允许受控输入。
- 检查变更集操作，并识别资源替换、删除和生命周期风险。
- 区分资源预置与持续配置强制执行和合规性评估。
- 保持经过审查的源代码、已部署构件和最终堆栈状态之间的可追溯性。
:::

## 总结

- 控制好构件和参数后，IaC 可使基础设施变更可审查、可重复。
- 模块、嵌套堆栈、构造和目录产品提供了不同形式的复用。
- 变更集可预览堆栈操作，但不能保证部署成功。
- 更新和重构时，资源标识和替换行为很重要。
- 针对基础设施、节点配置、应用设置或合规性检查，使用适当的 AWS 服务。
- 在向使用团队分发共享组件之前，先对其进行测试和版本管理。
