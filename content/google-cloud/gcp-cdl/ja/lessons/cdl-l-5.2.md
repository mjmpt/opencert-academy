---
id: cdl-l-5.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.2]
lang: ja
title: "セキュリティチームの一員としての Google: 多層防御、脅威インテリジェンス、AI のセキュリティ"
summary: "Google Cloud が AI スタックのすべての層をどのように保護するか、Google Threat Intelligence、Security Command Center、Google Security Operations が加える価値、設計段階からセキュアなインフラストラクチャの価値、そして Google Security Operations の Gemini、AI Protection、Model Armor などの AI セキュリティのツールを説明します。"
origin: ai-draft
sources:
  - url: https://cloud.google.com/security/products/threat-intelligence
    title: "Google Threat Intelligence (Google Cloud)"
    checked: 2026-11-24
    expect: ["Mandiant", "VirusTotal"]
  - url: https://cloud.google.com/security-command-center/docs/security-command-center-overview
    title: "Security Command Center overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Security Command Center"]
  - url: https://cloud.google.com/chronicle/docs/secops/secops-overview
    title: "Google Security Operations overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Google Security Operations"]
  - url: https://cloud.google.com/security-command-center/docs/model-armor-overview
    title: "Model Armor overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Model Armor", "prompt injection"]
  - url: https://cloud.google.com/docs/security/infrastructure/design
    title: "Google infrastructure security design overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["infrastructure", "Titan"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 医療AI startupのセキュリティを守る3人のエンジニア
急成長中の医療スタートアップにはセキュリティエンジニアが3人しかいませんが、機密性の高い診療記録と患者向けGemini chatbotを扱っています。毎週4,000件を超えるalertが届き、検証用Cloud Storage bucketが誤って24時間公開されました。CISOは取締役会に問います。「短期間でSOCを30人に増やすことはできません。Google Cloudの組み込み防御とsecurity platformは、少人数のチームをどう支援できますか。」
:::

## GoogleのinfrastructureとAI stackをdefense in depthで守る

**Defense in depth**は複数の独立した防御層を重ね、ある層の失敗だけで重要資産が露出しないようにします。Googleは**secure-by-design infrastructure**を設計、運用します。物理セキュリティを備えたデータセンター、自社設計のserverとnetwork機器、cryptographic boot integrityを検証する**Titan**などのcustom hardware security chipが含まれます。顧客はこの基盤を利用できます。

AI ワークロードでは、GoogleはAI stackの5層でdefense in depthを考えます。

- **Infrastructure**: Titanで検証されたhardware、TPU / GPU cluster、isolated ネットワーク。
- **Data**: default encryption、IAM least privilege、Sensitive Data ProtectionによるDLP masking。
- **Models**: tampering、モデル extraction、未承認fine-tuningから保護。
- **Platform**: **Gemini Enterprise Agent Platform**内のIAM、logging、VPC guardrail。
- **Agents**: 厳しいtool 権限とprompt / outputのruntime screening（**Model Armor**）。

```oca-walkthrough
{
  "id": "cdl-5-2-defense-in-depth-flow",
  "mode": "flow",
  "title": "Google Cloudのdefense-in-depthとAI保護layer",
  "caption": "Titan検証hardwareからposture scan、Model Armor、相関SecOps検出まで、脅威に対する独立guardrailをたどります。",
  "trademark": "Google Cloud Digital Leader向けsecurity architectureの概念図。Google Cloud、Titan、Security Command Center、Model Armor、Google Security OperationsはGoogle LLCの商標です。OpenCert AcademyはGoogleと提携していません。",
  "nodes": [
    { "id": "infra", "label": "Titan hardwareとinfra" },
    { "id": "posture", "label": "Security Command Center" },
    { "id": "ai", "label": "Model ArmorとAI保護" },
    { "id": "secops", "label": "Google SecOpsとGemini" }
  ],
  "steps": [
    { "label": "1. 設計段階から安全な基盤", "note": "独自data center、custom network、Titan security chipが各customer VMの下でcryptographic boot integrityを自動検証します。", "activeNodes": ["infra"], "badge": "継承する基礎" },
    { "label": "2. 事前のセキュリティ態勢管理", "note": "Security Command Centerがpublic storage bucketや広すぎるIAM roleなどのmisconfigurationを継続検出し、risk priorityを付けます。", "activeNodes": ["infra", "posture"], "activeEdge": "infra->posture", "badge": "posture（SCC）" },
    { "label": "3. AI実行時のguardrail", "note": "AI ProtectionがAI assetをinventoryし、Model Armorがchatbot promptとreplyを検査してprompt injectionやPII leakageをblockします。", "activeNodes": ["posture", "ai"], "activeEdge": "posture->ai", "badge": "AI安全性" },
    { "label": "4. 検出とresponseを統合", "note": "Google SecOpsがcloud、identity、endpoint logをGoogle Threat Intelligenceと相関させ、Geminiがanalystのtriageとsummaryを支援します。", "activeNodes": ["ai", "secops"], "activeEdge": "ai->secops", "badge": "SIEM / SOAR" }
  ]
}
```

## Google Threat Intelligence、SCC、SecOps、AI セキュリティ tool

| 事業上の要件 | Google Cloudのproduct | 主な価値 |
|---|---|---|
| 攻撃前にactive attackerを知る | **Google Threat Intelligence** | **Google visibility**、**Mandiant** インシデント 応答、**VirusTotal** community データを統合 |
| クラウド misconfigurationを発見し順位付け | **Security Command Center（SCC）** | public bucket、広いIAM、software flaw、risk pathを検出 |
| telemetryを相関しIRを自動化 | **Google Security Operations** | クラウド、ID、エンドポイント、ネットワーク ログを扱う統合SIEM + SOAR |
| 小さなセキュリティ チームを支援 | **Gemini in Google SecOps** | 自然言語ログ search、case summary、応答 stepの案内 |
| AI ワークロードを発見・govern | **AI Protection** | モデル / dataset inventoryとAI固有のposture riskを可視化 |
| prompt injectionとleakをblock | **Model Armor** | LLM input / outputのjailbreak、injection、PIIを検査 |

posture 検出事項、threat intelligence、ログ detectionを統合consoleで接続すると、別々のtoolを行き来する時間を減らし、小規模チームがrisk判断を早められます。

## Googleのsecure-by-design hardwareと運用基盤

市販serverを借りたroomに並べる方式と異なり、Googleは計算環境を設計、製造、運用します。

- **Physical データ center セキュリティ**: 多層perimeter fence、生体認証アクセス、継続監視、laser-based intrusion detection、visitor escort。
- **Custom siliconとTitan boot integrity**: **Titan** hardware セキュリティ chipがcryptographic root of trustを確立し、server、router、firmwareがGoogle署名済みで改変されていないcodeから起動することを検証します。
- **Private global ネットワークとservice間encryption**: データ center間trafficは専用private fiberを通り、複数層のencryptionとcryptographic service ID verificationで保護されます。
- **自動software patchとrapid recovery**: fleet-wide automationがkernel / hypervisor セキュリティ fixをrunning customer ワークロードへの影響を抑えながら展開します。

customerは初日からこのengineering investmentを継承し、データ center guard採用、hardware supply chain検証、独自firmware integrity監視を一から行わずに済みます。customer側のIAM、ポリシー、application、データ保護責任は残ります。

## Mandiant、VirusTotal、GoogleをThreat Intelligenceで組み合わせる

実用的な**threat intelligence**は侵害前に3つの問いへ答えます。どのattackerが業界を狙うか。どのtacticやindicatorを再利用するか。自組織は今露出しているか。**Google Threat Intelligence**は次の情報源を組み合わせます。

- **Google global visibility**: global DNS、web browsing safety、Gmail spam / phishing telemetry、クラウド abuse monitoringのsignal。
- **Mandiant frontline expertise**: 多数のactive breach investigationで得たattacker tactic、nation-state profile、zero-day research。
- **VirusTotal community dataset**: suspicious file hash、URL、domain、malware behaviorの大規模community dataset。

feedを**Google Security Operations**へ統合すると、小規模SOCがIOC spreadsheetをappliance間で手動copyせず、過去のクラウド、エンドポイント、ID telemetryに新campaignを照合できます。

## generative AIとagentic workflowを全体で保護する

customer向けchatbotやautonomous agentには従来のweb vulnerability以外のriskもあります。**AI Protection**はdeployed モデル、dataset、notebook、training pipelineのinventoryを継続し、public モデル エンドポイントや過剰権限サービスアカウントなどのmisconfigurationを明らかにします。**Model Armor**はruntime firewallとして**incoming prompt**のprompt injection、jailbreak、悪意あるURLを検査し、**outgoing 応答**からPII、secret、toxic hallucinationが漏れないようscreeningします。**Gemini in Google Security Operations**は自然言語の質問をthreat hunting クエリへ変換し、インシデント summaryを作る支援をします。人のセキュリティ エンジニアは結果を検証し、判断責任を持ちます。

## セキュリティ プラットフォーム統合のreturnを測る

posture、intelligence、SIEM / SOAR、AI安全性をまとめると、mean time to detect（MTTD）、mean time to respond（MTTR）、重複vendor license、analyst burnoutを改善できる場合があります。10個のdashboardを個別に運用する代わりに、チームは実際のrisk 検出事項修正とインシデント playbookの訓練へ注力します。効果は導入前後のmetricで確認し、toolを統合しただけで自動的に改善すると決めつけず、実際のmetricで効果を確かめます。

## 小さなセキュリティ チーム向けの導入roadmap

最初の月はorganization rootで**Security Command Center**を有効にし、public bucket、2SV未設定、過剰権限サービスアカウントを含む重大misconfigurationを直します。次にクラウド、ID、エンドポイント ログを**Google Security Operations**へrouteし、**Google Threat Intelligence** feedを加えます。最後にproduction Gemini chatbotやagentic workflowの前段に**Model Armor**と**AI Protection**を配置し、セキュリティ headcountをすぐ3倍にしなくてもAI initiativeを既存標準で管理できるようにします。

四半期の**threat-informed 確認**ではGoogle Threat Intelligence advisoryをactive SCC 検出事項と照合します。attackerが試す前に発生可能性の高いmisconfigurationを閉じれば、Googleのglobal visibility、Mandiant expertise、VirusTotal intelligenceを事業risk低減につなげられます。

## layered healthcare planの導入から1週間後

```text
月曜     SCCが新しい公開test bucketを数分で検出。担当者が同日修正
火曜     red-team promptがpatient botに別recordを要求。Model Armorがblock
金曜     Google SecOpsが4,000件のraw alertを12件の相関caseへ整理
         Geminiが各caseを要約し、3人のengineer全員が昼前にreview
```

Googleをセキュリティ チームの一員として活用すると、**scale、intelligence、tooling**を得られます。ただしcustomerのポリシー、IAM 確認、修正責任を手放すことではありません。

:::predict executiveがSecurity Command CenterとGoogle Security Operationsの違いを一文で尋ねました。どう答えますか？
**Security Command Center**はGoogle Cloud内のクラウド posture riskとmisconfigurationを継続検出・優先付けし、**Google Security Operations**はクラウド、エンドポイント、ID、ネットワーク ログを横断するSIEM / SOARの脅威検出と応答を提供します。
:::

:::warning AI assistantはanalystを速めるが、人の判断を置き換えない
**Gemini in Google SecOps**はアラート summaryやsearch クエリ草案を速く作れますが、containment判断と影響の大きいインシデント escalationの検証責任は人のセキュリティ エンジニアにあります。
:::

:::exam-lens cdl-5.2で問われること
**Google Threat Intelligence**の3本柱（Google visibility、Mandiant、VirusTotal）、AI stackの5 セキュリティ 層、secure-by-design hardwareの**Titan**を理解します。**Security Command Center**、**Google Security Operations**、**Gemini in SecOps**、**AI Protection**、**Model Armor**の違いを正確に説明します。
:::
