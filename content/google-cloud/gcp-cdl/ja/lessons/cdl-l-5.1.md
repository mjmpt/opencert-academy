---
id: cdl-l-5.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.1]
lang: ja
title: "クラウドセキュリティの基礎: 脅威、クラウドとオンプレミスのセキュリティの違い、CIA トライアド、暗号化"
summary: "よくある脅威とそのビジネスへの影響、クラウドでセキュリティの責任がどう変わるか、制御、コンプライアンス、機密性、完全性、可用性、主要なセキュリティ用語、保存時、転送時、使用中の暗号化を説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/security/encryption/default-encryption
    title: "Default encryption at rest (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["at rest"]
  - url: https://cloud.google.com/docs/security/encryption-in-transit
    title: "Encryption in transit (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["in transit"]
  - url: https://cloud.google.com/confidential-computing/docs/confidential-computing-overview
    title: "Confidential Computing overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["in use"]
  - url: https://cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
    title: "Sensitive Data Protection overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Sensitive Data Protection"]
  - url: https://cloud.google.com/learn/what-is-zero-trust
    title: "What is zero trust security? (Google Cloud)"
    checked: 2026-11-24
    expect: ["zero trust"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 薬局処方data移行を前にした取締役会のsecurity review
地域の薬局chainは昨年、phishing emailから支店workstationへransomwareが広がり、店舗が2日間停止しました。処方platformをGoogle Cloudへ移す前に、取締役会は新CISOへ問います。「事業に実害をもたらす脅威は何か。cloudは施錠したserver roomより本当に安全か。保存、転送、処理中の機密patient dataをどう守るのか。」
:::

## よくあるcloud threatと事業への実害

cloud leaderは攻撃用語だけでなく運用上の影響で脅威を評価します。

| Threat | 何が起こるか | 主な事業影響 |
|---|---|---|
| **DDoS** | 公開endpointへ偽requestを大量送信 | service停止、売上減、brandへの損害 |
| **Ransomware** | 重要file / systemを暗号化し金銭を要求 | 長期停止、復旧費、data漏えい |
| **Cryptomining** | 盗まれたcompute keyでcoinを採掘 | 想定外のcloud請求、app性能低下 |
| **Malware / virus** | 悪意ある実行物がdataを盗む・壊す | 詐欺、修復費、service停止 |
| **Phishing** | 偽の誘導でuser credentialを窃取 | account takeover、ransomware侵入口 |
| **Misconfiguration** | 過剰なACLや公開storage bucket | accidental breach、規制罰則 |
| **保護の弱いthird party** | supplier / partner portalを侵入口に再利用 | supply chain侵害 |
| **Physical damage** | 火災、洪水、停電、hardware盗難 | hardware停止、data破壊 |
| **LLM / AI attack** | prompt injection、data leakage、model abuse | PII露出、有害な自動response |

多くのcloud breachはGoogleのphysical data centerを破るのではなく、customer misconfigurationやcredential侵害に起因します。

## shared security、CIA triad、基本用語

オンプレミスでは組織が柵、発電機、switch、hypervisor、OS patch、app、user accessまで守ります。Google Cloudでは責任を**shared**します。境界は選んだserviceによって異なります。managed serviceでも顧客のuser、IAM binding、data classification、application behaviorへの責任は残ります。役割をRACIで具体化し、誰が設定を変更しfindingを修正するか決めておくと、incident中の責任の空白を減らせます。Googleはfacility、custom hardware、global fiber、managed service platformを保護し、customerは**identity、IAM permission、configuration、application code、data governance**を担います。software-defined guardrailで複数projectへ一貫したpolicyを適用し、監査記録を残せます。

securityの会話では次の5要素を区別します。

- **Control**: 誰がresourceへaccessし、recordをどこへ置き、encryption keyをどう管理するかを決める。
- **Compliance**: law、privacy mandate、industry standardを検証可能な証拠とともに満たす。
- **Confidentiality**: 許可された主体だけが機密recordを読めるようにする。
- **Integrity**: dataが正確で改変されない状態を保つ。処方量変更は患者に直接害を及ぼし得る。
- **Availability**: authorized staffやcustomerが必要時にserviceを使えるようにする。

**Data loss prevention（DLP）**はSensitive Data Protectionで機密patternを検出・保護します。**Privileged access**は監視が必要な高影響admin role、**least privilege**は仕事に必要な最小権限です。**Zero-trust architecture**はnetwork locationだけを信頼せず、requestごとにidentity、device、contextを検証します。その他の用語にはsecurity by default、security posture、cyber resilience、firewall、encryptionがあります。

## 3つのstateすべてでdataを保護する

| Data state | どこにあるか | Google Cloudの既定または追加保護 |
|---|---|---|
| **At rest** | Persistent Disk、Cloud Storage、BigQuery、Cloud SQL | 既定で自動encryption。任意でCloud KMSのcustomer-managed key |
| **In transit** | user、app、Google site間のnetwork上 | Google Cloud serviceへのHTTPSはTLS。applicationとbackend linkは別に制御 |
| **In use** | computation中にCPU / RAMへ読み込まれた状態 | Confidential Computingが対応VMのmemoryを保護するhardware機能を使う |

薬局portalでは各connectionを別々に確認します。public HTTPSがload balancerで終端しても、load balancerからapplicationへの経路にはそれ自体の保護と検証が必要です。TLSの終端点、backend protocol、certificate validation、service間のtrust boundaryをdiagramに記します。Google Cloud serviceへのTLSが使われることと、customer構成の全backend linkが自動的に暗号化・認証されることは同じではありません。endpoint、protocol、certificateのownerを記録し、public側TLSがbackend linkまで自動的に保護すると仮定しません。

## 薬局boardのrisk mapをGoogle Cloud safeguardへ対応づける

```text
Risk                         Primary Google Cloud safeguard              Owner
---------------------------  ------------------------------------------  -------------
Phishing -> ransomware       2-step verification, mail filtering, DR     IT / SecOps
Public storage bucket        Org Policy blocks public access + SCC       Cloud team
Cryptomining on leaked keys  Least privilege, no static keys, budgets    Cloud team
DDoS on patient portal       Cloud Armor at Google's global edge         Cloud team
Prescription data leakage    Sensitive Data Protection + default crypt   Data owner
Physical datacenter disaster Multi-zone HA + cross-region backups        Cloud team
Chatbot prompt injection     Model Armor prompt/output screening         AI team
```

CISOは、Google Cloudが地域server room単独より強いphysical security、速いpatch、既定encryptionを提供すると説明します。ただし薬局がidentity、MFA、configurationの役割を一貫して果たして初めて、移行後のsecurityは実際に強まります。

## security概念を日々の運用習慣にする

- **deploy前にmisconfigurationを防ぐ**: rootまたはfolderのOrganization Policyで公開Cloud Storage bucket、internal DBのexternal IP、許可外regionへのdeployを制限し、危険な操作を安全に失敗させます。
- **encryption keyを意図的に保護する**: at-rest encryptionはGoogle-managed keyで既定有効です。強い暗号制御や独立したkey revocationが必要な規制分野では、Cloud KMS内のCMEKまたはexternal key management（EKM）を選びます。
- **cryptominingとcredential窃取を防ぐ**: service accountへleast privilegeを適用し、長期JSON keyを避け、MFA / 2-step verificationを強制します。Cloud Billing budget alertでGPUやVM費用の急増を月末請求前に調査します。
- **generative AI workloadを守る**: promptとretrieved documentを信頼できないinputとして扱い、Model Armorでprompt injectionと機密data漏えいを検査します。connected AI agentには最小限のAPI scopeだけを付けます。model responseを確認する仕組みに加え、toolが実行できるoperationを限定し、重要な変更には承認を要求します。logには必要な監査情報を残しつつ、promptやpatient dataを不要に複製しないようretentionも決めます。

## control、compliance、cyber resilienceの均衡を取る

securityを「攻撃が一切ない」と主張せず、**cyber resilience**で評価します。anomalyを早期検出し、侵害されたidentityをlateral movement前に封じ、test済みのmulti-region immutable backupを保ち、合意した復旧目標内に薬局処方serviceを復旧できるか確認します。

executive RACIでshared responsibilityのownerを明確にします。ITはIAM privilege、developerはcontainer dependency scan、data ownerはregulated PII repository分類、leadershipは全店舗でのphishingとrecovery drillを担当します。encryptionとkey rotationの基準を文書化し、Security Command Center findingを毎週確認します。自動posture checkと定期的なtabletop復旧演習を組み合わせ、実際のincident時に迅速に動けるようにします。recovery targetを記録し、backupから実際に復元できるか定期的に試します。担当者と連絡経路を演習で確認し、復旧時に必要な手順へすぐアクセスできる状態を保ちます。

:::predict healthcare teamがCloud SQLのpatient recordをat restで暗号化し、in transitはTLSを使っています。規制担当者はVM memoryで分析処理中も保護を求めています。この3番目のstateを補うGoogle Cloud機能は何ですか？
**Confidential Computing**です。hardware-backed memory encryptionがCPUで処理中の**data in use**を保護し、computationを続けながらunderlying hostから隔離するのを支援します。
:::

:::warning at-rest encryptionだけではmisconfigured public bucketを防げない
既定encryptionは盗まれたphysical diskへの保護になりますが、IAM policyで `allUsers` にHTTPS経由のobject downloadを許す設定までは防ぎません。encryptionにleast privilege、Organization Policy、Security Command Center monitoringを組み合わせます。
:::

:::exam-lens cdl-5.1で問われること
cryptomining、misconfiguration、LLM attackを含むcloud threat、オンプレミスとshared cloud securityの責任差、confidentiality・integrity・availabilityを識別します。default encryption（at rest）、TLS（in transit）、Confidential Computing（in use）を対応づけます。
:::
