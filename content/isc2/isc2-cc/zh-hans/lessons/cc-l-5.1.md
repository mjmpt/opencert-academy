---
id: cc-l-5.1
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-5.1]
lang: zh-hans
title: "数据安全：分类分级、加密、哈希、保留与销毁"
summary: "如何在数据全生命周期中实施保护：分类与标记、数据状态、对称与非对称加密、哈希与数字签名、数据防泄漏、保留策略以及介质的安全销毁。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/encryption
    title: "Encryption (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["encryption"]
  - url: https://csrc.nist.gov/glossary/term/hash_function
    title: "Hash function (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["hash function"]
  - url: https://csrc.nist.gov/glossary/term/digital_signature
    title: "Digital signature (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["private key", "public key"]
  - url: https://csrc.nist.gov/glossary/term/sanitization
    title: "Sanitization (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["sanitization"]
  - url: https://csrc.nist.gov/pubs/sp/800/88/r2/final
    title: "SP 800-88 Rev. 2, Guidelines for Media Sanitization (NIST)"
    checked: 2026-12-23
    expect: ["media sanitization"]
  - url: https://csrc.nist.gov/glossary/term/data_loss_prevention
    title: "Data loss prevention (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["data loss prevention"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 未加密备份盘导致财务记录暴露
一家律师事务所将 60 台旧办公 PC 出售给翻新商。一个月后，一名记者打来电话：其中一台 PC 仍存有客户案件文件，通过简单的恢复删除工具即可读取。同一季度内，一名律师助理以"在家办公"为由，将包含客户银行账户信息的电子表格发送至个人邮箱，而律所根本无法说清成千上万份文档中究竟哪些属于机密文件。管理合伙人要求 IT 安全负责人制定一套覆盖从创建到销毁的数据安全方案。
:::

## 在分类、加密、哈希与销毁各阶段保护数据

### 数据生命周期

数据会经历以下阶段：**创建（create）**、**存储（store）**、**使用（use）**、**共享（share）**、**归档（archive）**和**销毁（destroy）**。每个阶段都需要相应的控制措施。数据还存在三种**状态**：

- **静态数据（At rest）**：存储在磁盘、数据库、备份介质和 USB 驱动器上的数据。
- **传输中数据（In transit / in motion）**：在网络中传输的数据。
- **使用中数据（In use）**：正在被应用程序或用户在内存中处理的数据。

### 数据分类与标记

**数据分类分级（Data classification）**依据数据的敏感程度和价值对其进行分组，以便匹配恰当的控制措施。典型的企业分类方案包括：

- **公开（Public）**：批准向任何人披露的信息（如市场宣传资料）。
- **内部（Internal）**：面向员工使用，泄露后危害较低（如内部操作规程）。
- **机密（Confidential）**：泄露后会造成显著危害（如客户档案、合同）。
- **受限 / 高度机密（Restricted / highly confidential）**：泄露后会造成严重危害（如银行详细信息、健康数据、受律师保密特权保护的信息）。

政府机构的分类方案通常使用 Confidential、Secret 和 Top Secret 等密级。**数据所有者（Data owners）**决定数据的密级分类，**数据保管人（custodians）**（通常是 IT 部门）负责落实控制措施。**标签（Labels）**（嵌入页眉、文件元数据或文档标识中）使人员和工具都能识别数据密级。

### 加密

**加密（Encryption）**使用算法和密钥将可读数据（明文 plaintext）转换为不可读的密文（ciphertext），从而只有持有正确密钥的人员才能读取。

- **对称加密（Symmetric encryption）**使用**同一个共享密钥**进行加密和解密。它速度很快，适合处理大量数据，典型代表是 **AES**。其难点在于如何安全地分发密钥。
- **非对称加密（Asymmetric encryption）**使用一对**密钥对**：任何人都可以获取的**公钥（public key）**和所有者严格保密的**私钥（private key）**。使用公钥加密的数据只能用对应的私钥解密，典型代表包括 **RSA** 和椭圆曲线密码学（ECC）。其速度较慢，常用于密钥交换和数字签名。
- 实际系统通常将两者结合使用。例如 **TLS** 先使用非对称方式协商会话密钥，再使用对称加密保护后续传输的数据。

应对静态数据（全盘加密、数据库加密）和传输中数据（TLS、VPN）均实施加密。**密钥管理**（生成、存储、轮换、吊销）与算法本身同样重要。

### 哈希与数字签名

- **哈希函数（Hash function）**将任意大小的输入转换为固定长度的输出（称为摘要 digest）。输入的微小改动都会产生完全不同的摘要，且无法从摘要反推出原始输入。哈希用于保障**完整性（integrity）**：通过比对前后的摘要即可发现数据是否遭到篡改。常见算法有 SHA-256、SHA-3；MD5 和 SHA-1 已被认为不再安全。
- 密码应使用专门设计的慢速算法以**加盐哈希（salted hashes）**的形式存储，而不应采用可逆加密或明文保存。
- **数字签名（Digital signature）**是使用发送方**私钥**加密的消息摘要。任何拥有对应公钥的人都可以验证消息未被篡改（完整性）且确实来自该密钥所有者（真实性与**不可否认性 non-repudiation**）。

### 数据防泄漏

**数据防泄漏（DLP）**工具用于检测并阻断敏感数据向不应去往的位置流出，例如将含银行卡号的邮件发往外部邮箱、上传至个人云盘或复制到 USB 驱动器。DLP 借助模式匹配、分类标签和上下文规则运作，在数据分类完善的情况下效果最佳。

### 数据保留

**保留策略（Retention policy）**依据法律法规、合同约定和业务需求，规定各类数据的保存期限。保存时间过短会违反法定义务，保存时间过长则会增加泄露风险与存储成本。**法律保全（Legal hold）**用于暂停删除与未决或潜在诉讼相关的数据。

### 安全销毁

仅仅删除文件或格式化驱动器通常仍可通过工具恢复数据。**介质清理（Media sanitization）**则使数据无法被恢复。NIST SP 800-88 定义了三个清理级别：

- **清除（Clear）**：使用标准读写指令覆写数据，可防御简单的恢复工具。
- **彻底清除（Purge）**：采用更强的技术，例如加密擦除（cryptographic erase）或基于固件的安全擦除，可防御实验室级别的恢复手段。
- **销毁（Destroy）**：物理破坏介质，例如粉碎、解体或焚烧，此后介质无法再次使用。

其他方法还包括对磁性介质进行**消磁（degaussing）**（对 SSD 无效）。纸质文件则进行碎纸或制浆处理。组织应保留**介质清理或销毁证明（certificate of sanitization or destruction）**作为合规凭证。

### 密钥与证书生命周期

加密密钥和数字证书会过期、可能遭到泄露，因此必须及时更换。**公钥基础设施（PKI）**通过**证书颁发机构（CA）**签发证书并支持证书吊销。证书过期会导致业务中断，而密钥丢失则可能使数据永久无法恢复。

## 根据要求选择哈希或加密

IT 安全负责人的方案如下：

```text
Classification: Public / Internal / Confidential / Restricted
  Client files = Confidential; bank and ID data = Restricted
  Labels applied in the document system; defaults to Confidential
Encryption
  At rest: full-disk encryption on all laptops and PCs (AES)
  In transit: TLS for email between firms; secure client portal
  Keys: escrowed recovery keys in the directory, access restricted
Integrity: signed PDFs for court filings (digital signatures)
DLP: block Restricted data to external email and USB; warn on Confidential
Retention: client matters 10 years after closure; then delete; legal hold
  process owned by the records manager
Disposal: drives purged (cryptographic erase) or shredded by a certified
  vendor; certificate per device recorded in the asset register
```

### 旧 PC 出售为何失控

交付给翻新商的 PC 此前仅经过重新格式化。如果当时已经启用全盘加密并执行加密擦除，即使不粉碎硬盘，数据也同样无法读取，因为销毁密钥后密文便毫无用处。

### DLP 的拦截效果

在启用后的第一个月，DLP 拦截了 11 次试图将 Restricted 级别电子表格通过外部邮件发出的操作。其中大多数属于无心之失，员工收到系统提示后改为使用安全客户门户进行传输。

淘汰笔记本电脑时，资产责任人应先确认数据分类、是否处于法律保全状态、介质类型，以及设备将被重复使用、退还供应商还是销毁。记录管理人员随后依据组织的介质清理规程和设备制造商说明，选择获批的 Clear、Purge 或 Destroy 方法。重新格式化磁盘不能证明数据已不可恢复。只有在相关数据写入前已受到加密保护、加密实现符合要求，并且所有相关密钥副本都能可靠清理时，密码学擦除才适用。无法确认这些条件时，应使用其他获批方法或销毁介质。第二人应依据规程复核完成情况，并记录资产标识、方法、结果、日期、服务提供方或证明文件。NIST SP 800-88 Rev. 2 将验证和确认视为清理计划的一部分，因此设备离开保管链之前，工单应关联审批和完成证据。

:::predict 团队需要保存用户密码以便验证登录且不能反向解密。应使用加密还是哈希？
应使用带盐强哈希函数，因为验证只需单向匹配而不需要可逆解密。
:::

:::warning 避免在需要恢复原始数据时使用哈希
- **以为删除文件或格式化就能彻底清除数据。**
- **混淆哈希与加密。**哈希是单向的，用于验证完整性；加密则是可逆的，持有密钥即可解密。
- **对密码进行加密存储**，而不是存储加盐哈希。
- **对 SSD 使用消磁处理。**
- **对数据进行了分类，却没有对不同级别施加差异化控制。**
:::

:::exam-lens 针对静态、传输中与使用中的数据匹配保护措施
- 描述数据分类级别以及数据所有者和保管人的职责。
- 区分静态数据、传输中数据和使用中数据。
- 比较对称加密与非对称加密，并掌握各自的应用场景。
- 解释哈希、加盐密码存储和数字签名的原理。
- 描述 DLP、数据保留策略，以及 Clear、Purge 和 Destroy 三种清理级别。

核心要点:

- 对数据进行分类分级，使安全控制与数据敏感度相匹配。
- 对称加密速度更快且使用单一密钥；非对称加密使用公钥和私钥对。
- 哈希用于检测篡改，数字签名在此基础上增加真实性与不可否认性。
- DLP 阻止敏感数据外流，保留策略明确数据留存期限。
- 通过 Clear、Purge 或 Destroy 清理介质，并保留操作凭证。
:::
