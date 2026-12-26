---
id: sx-l-4.3
exam: securityx
exam_version: V5 (CAS-005), exam objectives version 3.0
objective_ids:
- securityx-4.3
lang: ja
title: 脅威インテリジェンスライフサイクル、STIX/TAXII標準、情報共有コミュニティ
summary: 標準化された交換形式、明確な共有マーキング、対象者別の報告を用いて、構造化された脅威インテリジェンスプログラムを運用します。
origin: ai-draft
sources:
- url: https://www.comptia.org/en-us/certifications/securityx/
  title: CompTIA SecurityX certification page
  checked: 2026-12-22
  expect:
  - SecurityX (V5) exam objectives summary
- url: https://csrc.nist.gov/pubs/sp/800/150/final
  title: NIST SP 800-150, Guide to Cyber Threat Information Sharing
  checked: 2026-12-22
  expect:
  - cyber threat information sharing
- url: https://www.first.org/tlp/
  title: Traffic Light Protocol (TLP) (FIRST)
  checked: 2026-12-22
  expect:
  - Traffic Light Protocol
- url: https://csrc.nist.gov/glossary/term/threat_intelligence
  title: Threat intelligence (NIST CSRC glossary)
  checked: 2026-12-22
  expect:
  - threat
- url: https://csrc.nist.gov/glossary/term/indicator_of_compromise
  title: Indicator of compromise (NIST CSRC glossary)
  checked: 2026-12-22
  expect:
  - indicator
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
あるエネルギー公益事業者は、5つの商用脅威フィードを購読し、業界ISAC（Information Sharing and Analysis Center）に参加しています。毎朝、数千件の生のIPアドレスやドメイン指標が精査も有効期限もないまま境界ファイアウォールの遮断リストへ直接流入しています。先週、未レビューのフィードに含まれた共有クラウドホスティングアドレスによりベンダーの請求連携が4時間停止した一方、経営陣からは月次の脅威ブリーフィングがリスク判断ではなく生ログのダンプのように見えるとの苦情が出ています。脅威インテリジェンスライフサイクルを正式化し、標準交換形式を採用し、取り扱いマーキングを強制し、パートナー間の共有信頼を統制する必要があります。
:::

## 知っておくべきこと

### 脅威インテリジェンスライフサイクルの6段階

生データはインテリジェンスではありません。脅威インテリジェンスは、特定の問いのために収集され、正規化・検証され、文脈に置かれ、行動できる受け手へ届けられて初めて価値を持ちます。標準的なインテリジェンスライフサイクルは6つの反復段階から成ります。

1. **計画と方向付け（Planning and direction）:** CISO、SOCマネージャー、脆弱性チーム、事業リーダーなどの利害関係者と具体的なPIR（Priority Intelligence Requirements: 優先インテリジェンス要件）を策定します。例えば、エネルギー公益事業者を狙う活動がどのソフトウェア製品を対象としているか、どの認証パターンを優先監視すべきかなどです。
2. **収集（Collection）:** 内部ソース（SIEMログ、インシデント記録、ヘルプデスクのフィッシング報告）と外部ソース（公開アドバイザリー、政府警告、商用フィード、ISAC交換）を集めます。
3. **処理（Processing）:** パース、重複排除、タイムスタンプ正規化、破損レコード除去、ソース信頼性スコア付与を行い、生文書を構造化された機械可読スキーマへ変換します。
4. **分析（Analysis）:** 内部露出と過去文脈を交えてアーティファクトを相関させ、関連性、確信度、運用影響を評価します。確認済み事実と分析上の判断を区別します。
5. **配布（Dissemination）:** 自動ファイアウォール/SIEMウォッチリストから簡潔な経営層リスク要約まで、各利用者が求める形式で最適化して届けます。
6. **フィードバック（Feedback）:** 配布したインテリジェンスが実際の防御変更、露出低減、あるいは誤遮断につながったかを測定し、PIRやフィード品質スコアを改善します。

### インテリジェンス階層と利用者の整合

各対象者がノイズなしに行動可能な詳細を受け取れるよう、出力を3つの主要階層に整理します。**戦略的（Strategic）インテリジェンス**は経営層、取締役会、リスク委員会向けであり、複数年の投資とレジリエンス計画を左右する広範な地政学的・業界的・ビジネスモデル動向を扱います。**運用的（Operational）インテリジェンス**はIR責任者、検知エンジニア、脅威ハンター向けであり、キャンペーン目的、反復挙動、インフラパターン、防御準備のギャップを要約します。**戦術的（Tactical）インテリジェンス**はSOCアナリストと自動セキュリティ統制向けであり、短い有効期限と確信度評価を伴うファイルハッシュ、ドメイン、IPアドレスなどの具体的なIOC（Indicators of Compromise）を提供します。

フィルタリングしていない戦術的指標リストを経営層へ送ってはならず、SIEMアラート設定を戦略的スライド資料だけに頼ってもいけません。形式、頻度、有効期間を利用者へ合わせることで、無駄な労力と意図しない障害を防げます。

### STIXとTAXIIによる標準交換

多様なツール間で一貫した自動化を行うには、データ形式とトランスポートプロトコルを分離する必要があります。**STIX（Structured Threat Information Expression）**は、脅威インテリジェンスオブジェクトとその関係性を表現するJSONベースの標準言語です。表計算シートで孤立したIPアドレスを共有する代わりに、STIXは指標、観測挙動、対象文脈、緩和策、来歴メタデータを一貫したグラフとして結び付けます。

**TAXII（Trusted Automated Exchange of Indicator Information）**は、サーバーとクライアント間でSTIXバンドルを転送するためだけに定義されたHTTPSベースのRESTfulアプリケーションプロトコルです。TAXIIは認証、認可、ポーリングまたはサブスクリプション制御を備えたコレクションとチャネルに交換を整理します。STIXとTAXIIを組み合わせることで、ISAC、ベンダー、内部セキュリティプラットフォームは、パートナーごとの脆いカスタムパーサーなしに精査済みインテリジェンスを確実に交換できます。

### 情報共有コミュニティとTLP（Traffic Light Protocol）

すべての新たな脅威を最初に観測できる単独の組織は存在しません。業界別ISAC、ISAO（Information Sharing and Analysis Organization）、ベンダー信頼グループ、政府アドバイザリーへ参加すれば、似た規制・運用環境にある仲間へ早期警戒を広げられます。効果的な共有には強固なガバナンスが必要です。外部公開前に内部ホスト名や顧客データをサニタイズし、法務・プライバシー承認を得て、標準化された取り扱い制限を適用します。

FIRSTの**TLP 2.0（Traffic Light Protocol）**は、共有情報の受け手範囲を4つの明確な区分で統制します。`TLP:RED`は特定の交換における指名された個人参加者にのみ厳格に制限します。`TLP:AMBER`は知る必要のある範囲で受信組織とその顧客に限定します（`TLP:AMBER+STRICT`は受信組織のみへさらに制限）。`TLP:GREEN`は一般公開を禁じつつ、より広いコミュニティや業界の同業者内での共有を許可します。`TLP:CLEAR`は著作権上問題ない場合に無制限の公開開示を許可します。TLPマーキングを遵守することで、情報源の信頼を守り、法的・評判上の損害を防げます。

### 脅威インテリジェンス階層と交換要素の比較

| 要素 | 主な対象者または役割 | 典型的な内容 | 有効期間とガバナンス |
|---|---|---|---|
| 戦略的インテリジェンス | 取締役会、CISO、リスク経営層 | 業界リスク動向、規制・業務影響 | 数か月から数年、四半期レビュー |
| 運用的インテリジェンス | IRリード、設計、検知チーム | キャンペーン傾向、標的像、統制優先度 | 数週間から数か月、稼働中評価と連携 |
| 戦術的インテリジェンス | SOC、SIEM、プロキシ、エンドポイント統制 | 文脈付き指標、ハッシュ、ドメイン、IP | 数時間から数日、自動TTL期限が必須 |
| STIX（version 2.1 JSON） | データ表現スキーマ | 構造化オブジェクト、関係性、確信度、ラベル | 自動取り込み向けのベンダー中立標準 |
| TAXII（version 2.1 HTTPS） | トランスポートプロトコル | STIXバンドルを交換する認証付きAPIコレクション | アクセス制御とポーリング頻度を強制 |

## 実務での進め方

エネルギー公益事業者は、直接のファイアウォール自動遮断を、フィード確信度スコアリング、共有インフラ許可リスト確認、`TLP`取り扱いタグ付与、指標自動期限切れを行うSTIX/TAXII取り込みパイプラインへ置き換えます。

以下は、精査済み防御指標が単なる裸のIPアドレスではなく、明示的な有効期限タイムスタンプ、確信度スコア、取り扱いマーキング、関連する緩和メモを持つことを示すサニタイズ済みSTIX 2.1 JSONバンドルです。

```json
{
  "type": "bundle",
  "id": "bundle--c0e6c7b4-8a1f-4e82-9a10-2b3d4e5f6a70",
  "objects": [
    {
      "type": "marking-definition",
      "spec_version": "2.1",
      "id": "marking-definition--f88d31f6-486f-44da-b317-01333bde0b82",
      "name": "TLP:AMBER",
      "definition_type": "tlp",
      "definition": { "tlp": "amber" }
    },
    {
      "type": "indicator",
      "spec_version": "2.1",
      "id": "indicator--12a3b4c5-d6e7-4f80-9a1b-2c3d4e5f6071",
      "created": "2026-12-22T09:00:00Z",
      "modified": "2026-12-22T09:00:00Z",
      "name": "Suspicious external callback domain",
      "description": "Shared via sector ISAC following confirmed phishing campaign",
      "pattern": "[domain-name:value = 'untrusted-example.invalid']",
      "pattern_type": "stix",
      "valid_from": "2026-12-22T09:00:00Z",
      "valid_until": "2027-01-05T09:00:00Z",
      "confidence": 80,
      "object_marking_refs": ["marking-definition--f88d31f6-486f-44da-b317-01333bde0b82"]
    }
  ]
}
```

次に、受信したTAXII指標をアクティブな遮断統制へ送る前に、階層型ポリシー設定を強制します。

```yaml
ti_ingestion_policy:
  source_name: energy-sector-isac
  transport: taxii-2.1-https
  require_tls_verify: true
  default_action: monitor_only
  auto_block_requirements:
    min_confidence: 85
    allowed_types: ["file-hash", "domain-name"]
    exclude_shared_cdn_and_cloud_ips: true
    max_ttl_days: 14
    require_change_safelist_check: true
  handling_rules:
    tlp_red: "restrict-to-ir-named-leads"
    tlp_amber_strict: "internal-security-only-no-vendor-forwarding"
    tlp_amber: "internal-and-contracted-mssp-only"
    tlp_green: "sector-peers-no-public-posting"
```

このポリシー展開後、生指標は確信度、セーフリスト確認、業務サービス衝突検査を通過するまでアラート専用モードで始まります。四半期ごとのフィードバック会議で、独自の検知を一切生まないフィードや誤検知率の高いフィードを退役させ、ライセンス費用を下げながらアラート品質を高めます。

:::predict パートナーがTLP:AMBERと表示されたインジケーターを共有しました。これは4か月前のもので、信頼度や有効期限のフィールドはありません。昨日のローカルプロキシ記録には同じ値があります。アナリストはまず何をすべきですか？
公開告知へ転用せず、共有条件を確認して許可された受信者の範囲を守ります。情報源と時刻、観測文脈、信頼度の不明点、古さを記録し、パートナーに確認して最新性と取り扱い条件を確かめます。内部で利用する場合も、根拠を評価し、期限付きで限定的に扱い、誤検知や共有インフラへの影響を確認します。単一の古いインジケーターだけでキャンペーンを断定しません。
:::

```oca-lab
{
  "id": "securityx-43-partner-indicator-handling",
  "type": "branch",
  "title": "脅威情報の共有境界を確認する",
  "start": "assess",
  "nodes": {
    "assess": {
      "prompt": "業界のパートナーから TLP:AMBER の表示がある 4 か月前のインジケーターが届きました。確信度と有効期限の記載がなく、昨日のプロキシ記録に同じ値があります。最初に何をしますか。",
      "choices": [
        {
          "label": "自組織で 1 回観測したので一般公開する。",
          "verdict": "avoid",
          "outcome": "共有可能な範囲を超えます。",
          "explain": "値の一致だけでパートナーの取り扱い条件は変わりません。"
        },
        {
          "label": "共有制限を守り、情報源と自組織の記録を確認し、承認された経路で確信度と鮮度を問い合わせる。",
          "verdict": "best",
          "outcome": "公開せずに照合を進められます。",
          "explain": "過去の値が一致しても現在の有効性や今回の事象との関連は未確認です。",
          "next": "share"
        }
      ]
    },
    "share": {
      "prompt": "パートナーはインジケーターが引き続きレビュー中で、指定されたコミュニティメンバーとのみ共有できると確認しました。自組織のプロキシイベントでは一致が確認されましたが、他の情報源による裏付けはありません。適切な情報成果物はどれですか？",
      "choices": [
        {
          "label": "パートナーへの言及を省き、確認済みキャンペーンのシグネチャーとして公開告知する。",
          "verdict": "avoid",
          "outcome": "証拠を超える主張となり、合意した共有範囲にも違反する",
          "explain": "ローカルでの一致1件とパートナーによる確認だけではキャンペーンを立証できません。情報源を伏せても共有制限はなくならず、確信度も高まりません。"
        },
        {
          "label": "許可されたコミュニティ参加者に限定した内部メモを送り、情報源、時刻、一致の文脈、不確実性、取り扱い表示を記載する。",
          "verdict": "best",
          "outcome": "受信者が証拠と限界を理解できる",
          "explain": "広範な活動が確定したと表現せず、観測された一致を共有します。パートナーとの共有条件を守り、受信者が関連性を判断できる文脈も伝えます。"
        }
      ]
    }
  }
}
```

:::warning よくある誤り
- 未精査の外部IP指標をインラインファイアウォール遮断リストへ直接投入し、共有クラウド、CDN、パートナーインフラと重複して障害を起こすこと。遮断前に確信度スコアリングと業務セーフリスト確認を行います。
- 脅威指標を有効期限なしの恒久ルールとして扱うこと。インフラは急速に変わるため、TTL期限と定期再検証を強制します。
- STIXとTAXIIの役割を混同すること。STIXは構造化JSONデータ表現を定義し、TAXIIはHTTPSトランスポートサービスを提供します。
- インテリジェンスライフサイクルの計画段階とフィードバック段階を飛ばすこと。PIRと利用者フィードバックがないと、現実のリスク質問に答えない重複フィードを購入してしまいます。
- 法務確認、顧客データサニタイズ、明示的なTLPマーキングなしに内部インシデントデータを外部共有すること。1度の不注意な開示がパートナー信頼を損ない、プライバシー義務に違反しかねません。
- フィード件数の多さをプログラム成熟度の証とみなすこと。防げたインシデント、更新した検知、改善されたリスク判断で価値を測ります。
:::

:::exam-lens 試験のポイント
- 特にPIRとフィードバックループを重視しつつ、脅威インテリジェンスライフサイクルの6段階を順序立てて説明します。
- 戦略的、運用的、戦術的インテリジェンス成果物を適切な利害関係者と意思決定期間へ対応付けます。
- 脅威交換アーキテクチャでSTIX（構造化表現）とTAXII（自動転送プロトコル）を区別します。
- パートナー、MSSP、コミュニティ間の共有時にTLP 2.0取り扱いラベル（`TLP:RED`、`TLP:AMBER`、`TLP:AMBER+STRICT`、`TLP:GREEN`、`TLP:CLEAR`）を正確に適用します。
- 情報源信頼性、サニタイズ、確信度しきい値、セーフリスト、指標期限など、外部フィードおよびISAC参加のガバナンス統制を評価します。
:::

## まとめ

- 脅威インテリジェンスは、計画、収集、処理、分析、配布、フィードバックを通じて内外の生観測値を実行可能な判断へ変換します。
- 戦略的・運用的・戦術的の各出力は、それぞれ経営層、防御設計者、SOC自動化に役立ちます。
- STIXは構造化関係性の機械可読JSONスキーマを提供し、TAXIIは認証付きHTTPS APIでSTIXバンドルを転送します。
- 業界ISACや共有グループは、法務精査、サニタイズ、厳格なTLP 2.0取り扱い指定の下で早期警戒効果を高めます。
- 戦術的指標を遮断統制へ昇格させる前に、確信度スコアリング、セーフリスト検証、自動期限切れを必須とします。
