---
id: awsdop-l-005
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-1-2
lang: zh-hans
title: 配置 CodeBuild 测试报告并保留证据
summary: 在 CodeBuild 中连接测试执行、报告发现和结果保留。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'Content Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - automating unit tests and code coverage
  - measuring application health based on application exit codes
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/test-reporting.html
  title: Test reports in AWS CodeBuild
  checked: '2026-12-13'
  expect:
  - create reports in CodeBuild
  - A report expires 30 days after it was created
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
  title: Build specification reference for CodeBuild
  checked: '2026-12-13'
  expect:
  - report-group-name-or-arn
  - 'version: 0.2'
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
某医疗软件团队在每次合并后都会在 AWS CodeBuild 中运行单元测试。构建日志显示命令已完成，但审查人员无法查看哪些测试用例失败，也无法确认覆盖率是否发生变化。审计人员还需要在控制台报告过期后继续获取测试证据。平台工程师必须配置报告，在规定的保留期限内保存原始结果，并确保测试失败时构建状态仍能反映失败。
:::

## 需要了解的内容

### 报告是结构化测试证据

CodeBuild 可以创建报告，其中包含构建期间执行的测试详情。AWS 列举了单元测试、配置测试和功能测试作为示例。测试框架会创建报告文件，buildspec 则告知 CodeBuild 文件的位置及其格式。支持的格式包括 JUnit XML、NUnit XML、NUnit3 XML、TestNG XML、Cucumber JSON 和 Visual Studio TRX 格式。报告组会整理重复运行所生成的报告，帮助团队排查故障并查看失败率等趋势。

报告本身并不运行测试。构建命令仍需执行测试并生成受支持的结果文件。如果文件路径或报告格式有误，底层测试命令可能已经运行，但报告仍无法查看。应将报告发现作为一项独立的配置检查。在拉取请求中，确认失败的测试会导致构建失败，并且报告会显示具体的失败用例。

可以在 buildspec 中指定报告组名称；如果生成报告时该报告组尚不存在，CodeBuild 会创建它。buildspec 也可以通过 ARN 指定现有报告组。报告有助于诊断单次执行情况，一系列报告则可以显示趋势。对于逻辑上的同一测试套件，应保持报告名称稳定。每次提交都创建不同的报告组会分散证据，使比较更加困难。

### 保留期限和原始结果导出

CodeBuild 测试报告的查看期限为 30 天。如果组织必须将测试结果保留更长时间，文档介绍了将原始结果文件导出到 Amazon S3 存储桶的方法。报告组会指定该导出的存储桶信息，CodeBuild 服务角色需要拥有向该存储桶上传文件的权限。这与开发人员能否在控制台中查看报告是不同的访问权限决策。

保留要求应区分短期报告查看期限和需要保留的原始文件。请根据组织的记录政策确认存储桶、生命周期策略、加密控制和访问权限。对于日常诊断，在文档规定的期限后让报告过期可能是合适的，但这本身无法满足更长期的证据保留要求。保留原始文件也不会自动让它们便于搜索，因此应制定命名和索引方案，将输出与项目、修订版本和构建运行关联起来。

### buildspec 的职责

buildspec 是一组 YAML 格式的构建命令和相关设置。默认的源代码控制文件名是在源代码根目录下的 `buildspec.yml`，不过项目和操作配置可以指定其他位置。buildspec 包含用于执行命令的阶段，也可以包含用于描述报告文件的 `reports` 部分。`version` 字段用于标识 buildspec 格式；AWS 建议尽可能使用版本 `0.2`。

命令会向构建环境返回退出代码。如果测试框架报告了失败却仍成功退出，就可能造成构建显示绿色的误导性结果。请验证框架的退出行为，尤其是在通过 shell 管道或脚本包装测试时。必需检查失败时，构建应当失败；同时，后续步骤应尽可能收集日志或报告文件。请确保清理和证据收集不会意外掩盖原始失败。

CodePipeline 的 CodeBuild 操作会在 CodeBuild 容器中运行 buildspec 命令。输入构件可供这些命令使用，输出构件则可以传递给后续操作。可以为某次操作执行配置备用 buildspec，这意味着管道配置本身可以改变运行的命令。应限制能够修改管道或覆盖 buildspec 的人员，并将预期的 buildspec 存放在可信且可审查的位置。

## 实际工作方式

某 Java 服务使用测试运行器，将 JUnit XML 写入 `target/surefire-reports/`。buildspec 会调用测试命令，并将报告组指向 XML 文件。以下代码是一种模式；请根据实际测试运行器的输出和代码库布局调整报告文件路径。

```yaml
version: 0.2
phases:
  build:
    commands:
      - mvn test
reports:
  unit-tests:
    files:
      - target/surefire-reports/TEST-*.xml
    file-format: JUNITXML
```

在将该阶段设为合并门禁之前，请在非生产分支中运行已知通过的测试和受控的失败测试。验证两种构建最终都具有预期状态。打开报告，确认其中显示了测试用例名称和失败详情。仅将 XML 归档为通用构件的配置虽然可以保留文件内容，但不会创建结构化的 CodeBuild 报告视图。如果报告没有出现，请检查构建日志、工作目录、测试输出路径和报告格式配置。

如需将结果保留超过报告的查看期限，请使用经批准的 S3 目标配置报告组，并允许 CodeBuild 服务角色向其中写入。在策略设计允许的情况下，将该角色的权限限制在相应存储桶或前缀内。运行测试构建，然后验证导出的原始文件确实存在，且预期的证据审查人员能够读取。不要为了解决访问问题而向构建角色授予对无关存储桶的广泛访问权限。

创建一条运行记录，记下 Git 修订版本、管道执行、测试报告组和输出构件标识符。缺少源代码上下文的报告很难与其验证的变更关联起来。如果管道有多个输入构件，请设置预期的主要源代码，以便 CodeBuild 读取正确的 buildspec 和源代码目录。验证输出构件标识符与后续管道操作中声明的标识符一致。

团队还要处理部分测试失败的情况。当必需断言失败时，测试命令应以非零状态退出。`finally` 命令或后续诊断流程可以上传日志，但不得将必需测试的失败转变为成功。将可选诊断与必需门禁分开，并明确标记。这样就能保持简单的操作规则：绿色门禁表示必需检查已完成且通过，而诊断信息则为失败的运行提供更多上下文。

## 比较

| 证据机制 | 提供的内容 | 保留期限或用途 |
|---|---|---|
| 构建日志 | 命令输出和执行上下文 | 适用于即时故障排查 |
| CodeBuild 测试报告 | 结构化测试用例、状态和失败详情 | 报告视图会在 30 天后过期 |
| 导出的原始结果文件 | 原始的机器可读结果数据 | 可保留在 S3 中，不受报告过期影响 |
| 管道构件 | 传递给后续操作的文件 | 适用于经过测试的软件包和下游阶段 |

### 沿一条报告路径追溯到源头

构建会运行一个单元测试命令，该命令写入 `reports/unit.xml`。buildspec 报告组必须指向生成的文件，并使用预期报告格式。操作员检查命令退出状态、报告路径、CodeBuild 报告结果以及保留的构建日志。如果命令通过但报告不存在，团队应先修复报告发现配置，再将报告作为审计证据。测试命令与报告配置承担不同职责：一个生成结果，另一个告诉 CodeBuild 如何查找并发布结果。测试执行失败时，流水线应失败；报告则帮助审查人员检查单个案例和趋势。保留期限也很重要。如果 CodeBuild 报告的生命周期无法满足审计窗口，团队会将较长期证据导出到已批准的记录系统。

:::predict 证据：CodeBuild 运行成功退出，但报告组没有新测试报告。buildspec 指向的报告路径与生成的文件名不同。流水线应将其视为已验证的测试证据吗？
不应。修正报告发现路径并重新运行构建。命令成功并不能证明已找到或保留配置的报告。
:::

:::warning 常见陷阱
- **认为测试命令会自动创建 CodeBuild 报告。** 请在 buildspec 中配置报告文件和格式。
- **使用过时或错误的输出路径。** 确认运行器的实际工作目录和生成的文件名。
- **长期审计期间只保留控制台报告。** 如需更长的保留期限，请将原始结果文件导出到经批准的 S3 存储桶。
- **忘记服务角色的上传权限。** 使用项目角色测试报告导出，并将权限范围限制在经批准的目标位置。
- **允许包装脚本掩盖失败的退出状态。** 在强制执行门禁前，测试通过和失败两种情况。
- **通过未经审查的覆盖配置更改 buildspec。** 限制管道配置变更，并使用可信的源代码位置。
:::

:::exam-lens 考试重点
- 将受支持的测试结果格式和文件路径与 CodeBuild 报告配置相匹配。
- 区分报告生成、测试运行器和通用构件存储。
- 考虑 30 天的报告查看期限，并使用 S3 导出来长期保留原始结果。
- 收集有用诊断信息的同时保留失败状态。
- 了解 CodeBuild 管道操作会在其容器中执行 buildspec 命令。
:::

## 总结

- CodeBuild 报告会为构建执行证据添加结构化测试详情。
- buildspec 指定报告文件和格式，测试运行器负责生成这些文件。
- 测试报告可查看 30 天；如需更长时间保留数据，请将原始数据导出到 S3。
- CodeBuild 服务角色需要拥有执行已配置 S3 导出的权限。
- 使用通过和失败两种测试运行来验证退出状态和报告发现。
