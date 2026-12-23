---
id: cdl-l-5.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.2]
lang: ja
title: "ネットワークとデータ保護のプロダクト、そして Google Cloud が信頼を得る方法"
summary: "Cloud VPC、ファイアウォール、Cloud VPN、Cloud Interconnect、Cloud Armor、Identity-Aware Proxy、Certificate Manager、Cloud Logging、IAM、Sensitive Data Protection、Confidential Computing の役割と、透明性、監査、主権、データの所在地がどのように信頼を築くかを説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["VPC network", "firewall"]
  - url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
    title: "Cloud VPN overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud VPN", "IPsec"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Dedicated Interconnect", "Partner Interconnect"]
  - url: https://cloud.google.com/armor/docs/cloud-armor-overview
    title: "Cloud Armor overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["DDoS", "WAF"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Identity-Aware Proxy"]
  - url: https://cloud.google.com/certificate-manager/docs/overview
    title: "Certificate Manager overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Certificate Manager"]
  - url: https://cloud.google.com/security/compliance
    title: "Compliance resource center (Google Cloud)"
    checked: 2026-11-24
    expect: ["compliance", "Compliance Reports Manager"]
  - url: https://cloud.google.com/assured-workloads/docs/overview
    title: "Assured Workloads overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Assured Workloads", "data residency"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ドイツの保険会社を移行する前に規制担当者とDPOが確認する
ドイツの保険会社が保険契約管理platformをGoogle Cloudへ移す準備をしています。従業員代表、Data Protection Officer（DPO）、金融規制当局は、複数の要件を挙げます。本社への高速なprivate link、公開portalを守るDDoS / web attack対策、損害調査員がVPNなしで使うremote access、EU域内のdata boundary、Googleのsecurity約束が守られていることを確認できる証拠です。
:::

## network securityとhybrid接続のproduct

Google Cloudはsoftware-defined isolationとedge / identityの防御を組み合わせます。

| 事業要件 | Google Cloud product | 主な運用特性 |
|---|---|---|
| 分離されたprivate cloud network | **Cloud VPC** | regionごとのsubnetを持つglobal software-defined network |
| IP、port、tag単位の通信許可・拒否 | **VPC Firewall rule / policy** | ingressはdefault-deny。statefulで最小権限のfiltering |
| internet経由の暗号化office link | **Cloud VPN** | **IPsec** tunnel。短期間で構築でき、中程度の帯域 |
| privateで広帯域なdata center link | **Cloud Interconnect** | **Dedicated**は物理直結、**Partner**はcarrier経由。public internetを通らない |
| edgeでDDoS、SQLi、XSSを防ぐ | **Cloud Armor** | global DDoS protectionとload balancer背後の**WAF** |
| 社内appへのzero-trust access | **Identity-Aware Proxy（IAP）** | identityとdevice contextを確認し、広範なVPN accessを置き換える |
| TLS certificateの自動管理 | **Certificate Manager** | HTTPS certificateのprovisioningとrenewalを自動化 |

network productに加えて、4つのidentity / data safeguardを使います。**IAM**はleast-privilege access binding、**Cloud Logging**は監査履歴、**Sensitive Data Protection**はPIIを発見・分類してmask / de-identify、**Confidential Computing**はmemory内で処理中のdataを保護します。

## Google Cloudが顧客の信頼を得て証明する方法

企業の信頼はmarketing promiseだけでなく**独立した証拠**に基づきます。

| DPO / 規制担当者の質問 | Google Cloudで確認する方法 |
|---|---|
| 厳格なsecurity controlに従っているか | **third-party audit**（ISO/IEC 27001、SOC 1/2/3、PCI DSS） |
| 監査人は署名済みreportをどこから取得するか | Compliance Resource Center内の**Compliance Reports Manager** |
| 政府からのdata requestをどう扱うか | 公開**Transparency Report**と厳密なlegal review policy |
| resourceをEU域内に限定できるか | **Assured Workloads**で強制する**data residency**境界 |
| 顧客がkeyとaccessを管理できるか | customer-managed keyやregional accessなどの**digital sovereignty** control |

**Data residency**はdataが物理的に存在する場所を定めます。regionを選ぶだけで法令上のcomplianceが自動的に満たされるわけではありません。契約、対象data、運用者の所在地も規制要件と照合します。保存対象、処理場所、複製先、利用者のaccess経路を要件ごとに確認し、Assured Workloadsの対応範囲も照合します。**Digital sovereignty**はdata access、運用担当者、暗号key、software controlまで含む、より広い管理権限です。

## Cloud VPNとCloud Interconnectを選ぶ

officeやlegacy data centerを**Cloud VPC**へつなぐ方法は、必要帯域、latency、compliance ruleで決めます。

- **Cloud VPN**はpublic internetを通る暗号化**IPsec** tunnelです。branch office、短期proof of concept、backup failover、変動する中程度の帯域に向き、物理cross-connectを要さず導入を早く始められます。
- **Dedicated Interconnect**は対応colocation facility内でcustomer routerとGoogle networkを物理fiberで直結します。10 Gbpsまたは100 Gbps linkを使え、trafficはpublic internetを通りません。低latency、高throughput、egress料金の低減に適します。
- **Partner Interconnect**は承認済みtelecom carrierを通じたprivate high-bandwidth接続です。Google colocation外のdata centerや10 Gbps未満のcapacity tierが必要な場合に使います。

規制業界では、冗長なPartner / Dedicated Interconnectをprimary transportにし、Cloud VPNを低費用のsecondary failoverとして組み合わせる構成もあります。暗号化や経路の要件は個別に確認します。

## 公開app、社内console、機密datasetを保護する

perimeter securityでは、脅威の層に合う制御を分けます。

- **Cloud Armor**はGoogle Cloud external load balancerの前段に置き、Googleのglobal edgeでvolume型**DDoS**を吸収します。**WAF rule**でSQL injection、XSS、remote file inclusionなどOWASP Top Ten attackを防ぎ、地域別IP allow / denyも適用できます。
- **Identity-Aware Proxy（IAP）**は社内appやadmin SSH / RDP consoleへ**zero-trust access**を適用します。VPNで広いLAN accessを渡す代わりに、sessionごとにidentity、group membership、managed deviceの状態を検証します。IAPを使っても任意のnetwork trafficが許可されるわけではなく、protected applicationへのaccessを制御する仕組みです。経路も確認します。
- **Certificate Manager**はload balancerとglobal regionのTLS certificate発行、配置、rotation、renewalを自動化し、期限切れによる停止を防ぎます。
- **Sensitive Data Protection**はCloud Storage、BigQuery、live API streamをscanしてcard number、national ID、medical numberなどを検出します。analyticsやdeveloper testへdataを渡す前に機密fieldをde-identify、redact、tokenizeできます。Cloud Armorをload balancerに設置しても、通過しない通信やapp内部の認可欠陥まで直るわけではありません。防御層ごとの責任範囲を確認し、IAPとfirewallも個別に設定します。
- **Confidential Computing**は保存時のdefault encryptionと転送中TLSを補い、financial / healthcare処理中の**data in use**をhardware-encrypted CPU memory enclave内で分離します。

## Assured Workloadsとtransparencyで監査人の信頼を得る

規制対象のboardはcontrolがあるかだけでなく、外部監査人へすぐ証明できるかも確認します。**Assured Workloads**は選択folderへcompliance guardrailを適用し、regional **data residency**、access transparency、承認済みcryptographic standardを強制します。承認外regionへ誤ってresourceをdeployすることを防ぐ助けになります。

権限を持つ担当者は**Compliance Reports Manager**から現行のISO/IEC 27001、SOC 1/2/3、PCI DSS audit reportを取得できます。公開**Transparency Report**はGoogleがlegal / government data requestをどのように扱うかを示します。検証可能なcontrolと公開情報により、vendor security questionnaireのやりとりを短縮し、規制対象cloudの承認を進めやすくします。

## change windowでもtrust checkを運用する

complianceはmigration開始時に一度checkして終わりではありません。developerが `0.0.0.0/0` の広すぎるVPC firewall ruleを追加したとき、公開load balancerの**Cloud Armor** WAF policyを無効にしたとき、test bucketの**Sensitive Data Protection** scan templateを外したとき、Cloud MonitoringとSecurity Command Centerで直ちにalertを出します。**Assured Workloads**のpreventive guardrailと、四半期ごとのCompliance Reports Manager reviewを組み合わせ、実際のtechnical settingと署名済みaudit documentの整合を保ちます。

四半期に一度、Cloud VPN / Cloud Interconnectのcapacity metricとCloud Armorのblocked-traffic dashboardを確認します。これによりhybrid linkの性能、DDoS対策、TLS certificateの状態を継続確認し、予期しない停止や監査例外を避けます。

## ドイツ保険会社のlanding zoneを設計する

```text
Connectivity:
  HQ datacenter   -> Partner Interconnect (redundant dual links to europe-west3)
  Branch offices  -> Cloud VPN (IPsec failover path)

Perimeter & networking:
  1 global VPC; regional subnets strictly inside europe-west3 and europe-west4
  Ingress firewall: deny all except HTTPS 443 from load balancer ranges
  Public portal:    Application Load Balancer + Cloud Armor (DDoS + WAF)
  TLS certs:        Certificate Manager with automated renewal

Workforce & data:
  Adjuster app:     Identity-Aware Proxy (managed devices + claims-adjusters group)
  Non-prod data:    Sensitive Data Protection masks real policyholder PII
  Audit & EU zone:  Cloud Logging (1-year archive) + Assured Workloads EU boundary
                    ISO 27001 / SOC 2 reports pulled from Compliance Reports Manager
```

損害調査員はVPN clientをinstallせずbrowserから社内web appを使えます。EU residency boundaryにより、engineerがEurope外へbucketを誤作成することも防ぎます。

:::predict 2つのdata centerを接続し、public internetを通らない保証付き20 Gbps private throughputが必要です。Cloud VPNとCloud Interconnectのどちらを選びますか？
**Cloud Interconnect**（**Dedicated**または**Partner Interconnect**）です。**Cloud VPN**はpublic internet上でIPsec暗号化し、中程度の帯域に向きます。**Cloud Interconnect**はprivateで広帯域なlinkを提供します。
:::

:::warning network firewallだけではSQL injectionやXSSを防げない
Layer 3 / 4の**VPC firewall rule**はIP address、port、protocolをfilterします。公開web appを**DDoS floodとOWASP web attack**から守るには、external load balancerへ**Cloud Armor**（WAF）をattachします。
:::

:::exam-lens cdl-5.2bで問われること
**Cloud VPC**、**firewall**、**Cloud VPN（IPsec）**、**Cloud Interconnect（DedicatedとPartner）**、**Cloud Armor（DDoS / WAF）**、**IAP（VPNなしのzero trust）**、**Certificate Manager**を要件に合わせます。**Data residency**（場所）と**digital sovereignty**（より広い管理権限）を区別し、Transparency Reports、Compliance Reports Manager、third-party audit、Assured Workloadsの役割を説明します。
:::
