---
id: saa-l-1.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: zh-hans
title: "静态数据加密: AWS KMS、密钥策略与存储加密"
summary: "选择 AWS 托管的加密配置，验证应用与密钥权限，并演练数据恢复。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
    title: "Key policies in AWS KMS"
    checked: 2026-12-23
    expect: ["key policy", "iam policies", "grants"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["key material", "logical resource"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring S3 default encryption"
    checked: 2026-12-23
    expect: ["existing objects", "sse-kms"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingKMSEncryption.html
    title: "Using server-side encryption with AWS KMS keys in Amazon S3"
    checked: 2026-12-23
    expect: ["kms:generatedatakey", "kms:decrypt", "same region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html
    title: "AWS CLI reference: get-bucket-encryption"
    checked: 2026-12-23
    expect: ["bucketkeyenabled", "kmsmasterkeyid"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-encryption.html
    title: "Amazon EBS encryption"
    checked: 2026-12-23
    expect: ["snapshot", "aws kms"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Overview.Encryption.html
    title: "Encrypting Amazon RDS resources"
    checked: 2026-12-23
    expect: ["snapshot", "kms key"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 团队能看到存储桶但无法打开培训报告
某财务团队将传入报告对象的默认加密更改为已批准的客户托管 KMS 密钥。其只读对账作业仍能列出对象名称，但在打开新报告时收到访问错误。上一周的对象仍可打开。工单要求证明新旧对象所用的加密方式、作业权限，以及在恢复账户中还原副本的能力。
:::

## 定义团队需要控制的内容

使用服务器端加密时，AWS 存储服务会在正常服务操作中自动加密和解密数据。除非适用其他受支持配置，否则 Amazon S3 默认使用由 S3 托管的密钥对新上传对象进行服务器端加密。如果要求控制谁可使用特定 KMS 密钥以及记录哪些使用情况，请考虑使用客户托管密钥的 SSE-KMS 配置。如果应用需要在上传前自行加密，那属于另一种客户端设计，应用必须承担密钥管理与恢复责任。请根据策略要求和运维流程选择受支持的存储配置。

KMS 密钥策略是决定谁可以管理和使用 KMS 密钥的主要控制手段。当密钥策略允许时，IAM 策略可以提供访问权限。AWS 服务可对受支持操作使用 KMS 授权（grants）。为密钥管理员、存储管理员和应用身份划分不同职责。读取方仅需其工作流所需的资源与操作，不需要对密钥生命周期拥有宽泛控制权。记录已批准的密钥 ARN、区域以及必须能够使用它的恢复账户或角色。

| 存储操作 | 需要检查的配置 | 证据 |
|---|---|---|
| 使用 SSE-KMS 接收新上传的 S3 报告 | 存储桶默认设置与任何请求级加密设置 | 合成新上传对象的实际加密元数据 |
| 读取 SSE-KMS 对象 | S3 对象访问权限及所用密钥的 KMS 解密权限 | 经授权客户端成功打开对象 |
| 创建加密 EBS 快照并恢复卷 | 卷与快照的密钥设置以及预期恢复权限 | 在已批准环境中还原并挂载测试卷 |
| 恢复加密 RDS 备份 | 快照加密与受支持的目标账户及区域工作流 | 使用合成记录验证已还原的数据库 |

## 分开调查存储权限与密钥权限

S3 对象列出和读取是不同操作。某个身份可能拥有列出名称的权限，但仍无法读取对象。对于 SSE-KMS 对象，请检查精确的对象 ARN 和其密钥 ARN。下载需要读取对象权限以及对应密钥的 `kms:Decrypt` 权限。使用 SSE-KMS 上传需要 `kms:GenerateDataKey`。分段 SSE-KMS 上传同时涉及文档化的数据密钥与解密要求。检查发出请求的主体，并核实其策略及 KMS 密钥策略。从实际工作流所需的最小权限开始。

Amazon S3 使用与存储桶位于同一区域的 KMS 密钥。配置默认密钥不会改变已用于加密旧对象的密钥。如果团队仅复制或重新加密了部分对象，同一存储桶中的两份文档可能具有不同的密钥或加密元数据。请将变更前的已知对象与新的合成上传进行对比。如果恢复团队也需要旧对象，请将其加密配置和密钥纳入访问审查。

## 使用厂商示例检查加密设置

[AWS CLI get-bucket-encryption 示例](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html#examples)可读取存储桶的服务器端加密配置。此调整版本仅输出加密设置与存储桶密钥标志。请将示例存储桶和区域替换为您的沙盒值。测试调用方必须拥有读取加密配置的权限。

```bash
aws s3api get-bucket-encryption --region eu-west-1 \
  --bucket finance-reports-training \
  --query 'ServerSideEncryptionConfiguration.Rules[].{Algorithm:ApplyServerSideEncryptionByDefault.SSEAlgorithm,Key:ApplyServerSideEncryptionByDefault.KMSMasterKeyID,BucketKey:BucketKeyEnabled}' \
  --output json
```

下面的模拟输出投影了一个 SSE-KMS 存储桶默认配置。ARN 标识示例 KMS 密钥，不含秘密密钥材料。S3 对象元数据是另一项检查。对于测试对象，请使用经授权的 S3 对象元数据操作或对象属性视图来核实该已存储对象使用的加密与密钥。

```json
[
  {
    "Algorithm": "aws:kms",
    "Key": "arn:aws:kms:eu-west-1:111122223333:key/11111111-2222-4333-8444-555555555555",
    "BucketKey": true
  }
]
```

当传输流程需要重新加密现有数据时，请使用受支持的复制或重新加密工作流，并在变更前评估对象版本、大小、元数据和保留期。核实新版本并保留恢复或保留策略所需的任何版本。使用合成对象和预期读取角色重复测试。将谁能读取存储测试数据的验证与加密配置的验证分开进行。

## 证明恢复与轮换路径

密钥轮换会更换受支持 KMS 密钥的密钥材料，同时保留逻辑密钥。AWS KMS 会保留解密此前版本所加密数据所需的密钥材料。将别名切换到另一个密钥是不同操作。已经与旧密钥关联的旧对象仍需要该密钥。在任何删除或策略变更之前，记录已保留对象或快照仍需哪些密钥 ID。如果旧密钥不再可用，即使备份存在，已批准的恢复角色也无法读取它。

对于跨账户还原，请核实存储服务是否需要共享、复制源快照或对象或用目标密钥重新加密，以及接收方在两把密钥上各自需要哪些权限。针对特定存储服务和密钥类型遵循厂商步骤。恢复团队应使用其预期的短期会话还原隔离的合成样本以证明访问能力。确认它能挂载测试卷或查询预期行，而另一角色仍被排除在授权之外。将应用超时和恢复时间戳随结果一并保留。

:::exam-lens 沿存储策略与密钥策略追踪所需数据
检查每个已存储对象适用哪把密钥、谁可使用它以及适用哪种受支持恢复流程。存储桶默认设置依文档化规则约束新操作。轮换与更改所选密钥对现有密文的影响不同。
:::

## 验证目标副本上的加密

在恢复演练中，选择一个使用主密钥加密的培训对象并追踪到目标存储桶。记录已批准的恢复角色、预期密钥 ARN 和对象版本。存储桶级设置证明新接受的上传默认将如何加密。单独检查所选对象的元数据以确定该版本如何加密，随后使用预期恢复角色读取它。

测试第二个无权访问数据的角色。部署管理员成功读取并不能证明恢复角色拥有全部所需权限。无关角色读取被拒绝则有助于证明职责分离。将这些结果与测试环境及时间一起保存，以便下次密钥或存储桶策略变更可对照同一恢复证据进行核查。
