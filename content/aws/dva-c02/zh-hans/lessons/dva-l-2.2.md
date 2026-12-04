---
id: dva-l-2.2
exam: dva-c02
lang: zh-hans
title: "AWS KMS：密钥、信封加密与密钥策略"
summary: "KMS 密钥类型、密钥策略与授权、Encrypt 与 GenerateDataKey 调用、信封加密、加密上下文以及轮换。"
---

## 场景

一个医疗科技应用将患者文档存储在 S3 中，并在 DynamoDB 中存储少量小型令牌。审计人员提出了三个问题：谁可以解密这些数据、您能否证明每次解密都是由授权服务执行的，以及密钥轮换时会发生什么？一名开发人员尝试直接调用 KMS `Encrypt` API 来加密一个 2 MB 的文件，结果收到报错。您将学习 KMS 密钥的工作原理、为什么大型数据需要信封加密，以及密钥策略如何决定访问权限。

## 核心知识

### KMS 密钥

AWS Key Management Service (KMS) 用于创建和控制加密密钥。核心资源是 **KMS 密钥**（以前称为客户主密钥，CMK）。密钥材料绝不会以未加密形式离开 KMS：您将数据发送给 KMS 进行加密或解密，KMS 会检查权限并将调用记录到 CloudTrail 中。

| 类型 | 管理者 | 说明 |
|---|---|---|
| **AWS 自有密钥** | AWS，跨账户共享 | 对您不可见、免费、无审计控制 |
| **AWS 托管密钥**（`aws/s3`、`aws/dynamodb`） | AWS，位于您的账户中 | 在您首次使用加密时由服务创建，由 AWS 按固定计划轮换，密钥策略不可编辑 |
| **客户托管密钥** | 您 | 您控制密钥策略、轮换、启用和禁用、别名以及删除。产生少量月费加请求费用 |

密钥类型：**对称密钥**（AES-256-GCM，默认，大多数服务使用，同一密钥用于加密和解密）和**非对称密钥**（用于签名和验证或在 AWS 外部加密的 RSA 或椭圆曲线密钥对，其中公钥可下载）。密钥也可以是 **HMAC** 密钥。您可以通过 ARN、密钥 ID 或**别名**（`alias/app-data`）引用密钥，而别名使您无需修改代码即可切换底层密钥。

### 直接加密与 4 KB 限制

`kms:Encrypt` 最多只能直接加密 **4,096 字节**的明文。这适用于密码或小型令牌，而不适用于文档。对于更大型的数据，您需要使用信封加密。

### 信封加密

**信封加密**使用**数据密钥**加密您的数据，然后使用 KMS 密钥加密该数据密钥。步骤如下：

1. 使用 KMS 密钥 ID 调用 `GenerateDataKey`。KMS 会返回**两份**数据密钥：一份**明文**副本，以及一份**在 KMS 密钥下加密**的副本。
2. 在本地使用明文数据密钥加密您的数据（例如 AES-256）。
3. 从内存中**丢弃**明文密钥。将**加密的数据密钥**保存在密文旁边。
4. 解密时：将加密的数据密钥发送给 `Decrypt`，获取明文密钥，然后在本地解密数据。

为什么这很重要：大型数据从不传输到 KMS、性能良好、每个对象都可以拥有自己的密钥，并且只有小巧的数据密钥由 KMS 保护。AWS 服务会自动为您执行此操作（S3 SSE-KMS、EBS、RDS、DynamoDB）。**AWS Encryption SDK** 和 AWS Database Encryption SDK 可在您的应用程序中实现该机制。`GenerateDataKeyWithoutPlaintext` 仅返回加密副本，适用于您稍后才会用到的密钥。

### 密钥策略与访问控制

每个 KMS 密钥都有且仅有一个**密钥策略**，这是一种基于资源的策略。对 KMS 密钥的访问**主要由密钥策略控制**。IAM 策略**仅在密钥策略允许的情况下**才能授予 KMS 权限，通常是通过一条向账户根主体授予访问权限的语句实现的（这使 IAM 策略能够生效）。在语句中指定特定主体则是更严格的做法。因此，即使某角色在其 IAM 策略中拥有 `kms:Decrypt`，如果密钥策略未允许该账户或角色使用 IAM 策略，或者未在其中点名该角色，调用仍会以 `AccessDeniedException` 失败。典型的职责分离：密钥管理员（创建、轮换、禁用）与密钥用户（`Encrypt`、`Decrypt`、`GenerateDataKey`）相互分离。

**授权**（Grants）是一种以编程方式、临时且精细地将密钥使用权委托给某个主体的方法（AWS 服务会使用授权，例如 EBS 挂载加密卷）。授权可以被停用或撤销。

**条件键**例如 `kms:ViaService`（仅允许通过指定服务使用密钥，例如某个区域中的 S3）以及 `kms:EncryptionContext:*` 可进一步限制使用方式。

### 加密上下文

**加密上下文**是您在调用 `Encrypt` 和 `Decrypt` 时传入的一组非机密键值对。它会以密码学方式绑定到密文（作为附加验证数据），因此除非提供**完全相同**的上下文，否则解密将会失败。它会出现在 CloudTrail 日志中，并可用于策略条件。使用它将密文与其用途绑定，例如 `{"tenant":"acme","table":"patients"}`，这样从一条记录或租户复制的密文就无法为另一条记录或租户解密。

### 轮换、禁用与删除

- 对客户托管对称密钥进行**自动轮换**会按计划（轮换周期，默认为一年且可配置）创建新的密钥材料，同时保持相同的密钥 ID 和 ARN。旧密钥材料会保留下来以解密旧数据，因此您**无需**重新加密。此外还提供**按需轮换**。AWS 托管密钥会按 AWS 的计划自动轮换。
- 非对称密钥、HMAC 密钥以及使用导入材料的密钥不支持自动轮换。
- **禁用**密钥会立即阻止其使用，且该操作可逆。**删除**则会安排 7 至 30 天的等待期，等待期满后操作不可逆，该密钥下的所有数据都将无法读取。请先使用禁用。

### 多区域密钥

多区域密钥在多个区域拥有相同的密钥 ID 和密钥材料，因此在一个区域加密的数据可以在另一个区域解密（全局表、灾难恢复）。它们以主密钥和副本密钥的形式进行管理。

## 实践运作方式

使用 AWS CLI v2 创建一个客户托管密钥和别名，然后使用它：

```bash
KEY=$(aws kms create-key --description "patient docs" \
  --query KeyMetadata.KeyId --output text)
aws kms create-alias --alias-name alias/patient-docs --target-key-id "$KEY"
aws kms enable-key-rotation --key-id "$KEY"

# small secret, direct encrypt (max 4,096 bytes)
aws kms encrypt --key-id alias/patient-docs \
  --plaintext fileb://token.txt \
  --encryption-context tenant=acme \
  --query CiphertextBlob --output text | base64 --decode > token.enc
```

在 Python 中对大型文件执行信封加密，使用 `cryptography` 完成本地 AES 步骤：

```python
import os, boto3
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

kms = boto3.client("kms")
ctx = {"tenant": "acme", "doc": "contract-7"}

# encrypt
dk = kms.generate_data_key(KeyId="alias/patient-docs", KeySpec="AES_256",
                           EncryptionContext=ctx)
nonce = os.urandom(12)
ciphertext = AESGCM(dk["Plaintext"]).encrypt(nonce, open("big.pdf", "rb").read(), None)
blob = {"edk": dk["CiphertextBlob"], "nonce": nonce, "data": ciphertext}
del dk["Plaintext"]                                   # drop the plaintext key

# decrypt
key = kms.decrypt(CiphertextBlob=blob["edk"], EncryptionContext=ctx)["Plaintext"]
plain = AESGCM(key).decrypt(blob["nonce"], blob["data"], None)
```

如果第二次 `decrypt` 调用使用了不同的 `EncryptionContext`，KMS 会以 `InvalidCiphertextException` 拒绝它。用于应用程序角色且仅限 S3 使用的密钥策略语句：

```json
{
  "Sid": "AllowAppUse",
  "Effect": "Allow",
  "Principal": {"AWS": "arn:aws:iam::111122223333:role/patient-api"},
  "Action": ["kms:Decrypt", "kms:GenerateDataKey"],
  "Resource": "*",
  "Condition": {"StringEquals": {"kms:ViaService": "s3.eu-west-1.amazonaws.com"}}
}
```

审计人员问题的答案：谁可以解密可在密钥策略加 IAM 中查看，每次调用都会连同主体和加密上下文一起记录在 CloudTrail 中，并且轮换仅更改密钥材料，因此无需重新加密任何数据。

## 常见误区

- **对大型载荷调用 `Encrypt`。** 上限为 4,096 字节。请使用 `GenerateDataKey` 和信封加密。
- **保留明文数据密钥。** 使用后请立即丢弃。仅存储加密密钥。
- **IAM 允许，但密钥策略未允许。** KMS 会先评估密钥策略。请添加该主体或根账户语句。
- **删除仍在保护数据的密钥。** 数据将无法恢复。请先禁用、等待，然后再删除。
- **解密时使用不同的加密上下文。** 这会按设计失败。请存储或重建完全相同的上下文。
- **认为轮换会重新加密数据。** 不会。旧密钥材料会保留下来用于解密。
- **高并发直接调用 KMS 时遇到限流。** 请缓存数据密钥，或为 SSE-KMS 使用 S3 存储桶密钥以减少请求量。

## 考试重点

- 根据控制和审计需求，在 AWS 自有密钥、AWS 托管密钥和客户托管密钥之间做出选择。
- 解释信封加密，并识别何时需要 `GenerateDataKey`（数据超过 4 KB）。
- 排查 IAM 策略与密钥策略之间的 `AccessDeniedException`。
- 正确使用加密上下文将密文与用途绑定，以及正确使用轮换、禁用和计划删除。
- 使用 `kms:ViaService` 和授权来限制密钥使用。

## 总结

- KMS 将密钥材料保留在服务内部。客户托管密钥提供最大的控制权。
- `Encrypt` 最多处理 4,096 字节。更大型的数据使用带数据密钥的信封加密。
- 密钥策略是主要的访问控制手段，在使用 IAM 策略时必须允许基于 IAM 的访问。
- 加密上下文会添加经过身份验证且被记录的元数据，解密时必须匹配。
- 轮换会保留密钥 ID 和旧密钥材料。删除具有 7 至 30 天的等待期。
