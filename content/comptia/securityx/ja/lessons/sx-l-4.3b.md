---
id: sx-l-4.3b
exam: securityx
exam_version: V5 (CAS-005), exam objectives version 3.0
objective_ids:
- securityx-4.3
lang: ja
title: 脅威インテリジェンスのMITRE ATT&CK対応付けと防御統制の優先順位付け
summary: 脅威インテリジェンスを高レベルフレームワークのカバレッジマップへ変換し、テレメトリーと統制の死角を特定し、費用対効果の高い防御投資に優先順位を付けます。
origin: ai-draft
sources:
- url: https://www.comptia.org/en-us/certifications/securityx/
  title: CompTIA SecurityX certification page
  checked: 2026-12-22
  expect:
  - SecurityX (V5) exam objectives summary
- url: https://attack.mitre.org/
  title: MITRE ATT&CK
  checked: 2026-12-22
  expect:
  - ATT&CK
- url: https://attack.mitre.org/resources/
  title: MITRE ATT&CK Resources
  checked: 2026-12-22
  expect:
  - ATT&CK
- url: https://csrc.nist.gov/pubs/sp/800/150/final
  title: NIST SP 800-150, Guide to Cyber Threat Information Sharing
  checked: 2026-12-22
  expect:
  - cyber threat information sharing
- url: https://www.cisecurity.org/controls
  title: CIS Critical Security Controls
  checked: 2026-12-22
  expect:
  - controls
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
ある保険会社は十数個の重複したセキュリティツールを蓄積してきましたが、最近の予算増加が自業界を狙う脅威へ本当に対処しているのかと取締役会から問い続けられています。業界ブリーフィングでは、ID悪用を通じた初期侵入、無許可の永続化アカウント、クラウドストレージからのデータ持ち出しに関するリスク増加が報告されています。セキュリティアーキテクトは、ベンダーの宣伝だけで別の単機能製品を買い足すことを避けたいと考えています。検証済み脅威インテリジェンスを共通の防御フレームワークへ対応付け、既存のテレメトリーと統制カバレッジを客観的に採点し、費用あたりのリスク低減額で修正投資に優先順位を付ける必要があります。
:::

## 知っておくべきこと

### 静的指標より挙動マッピングが長持ちする理由

IPアドレス、ドメイン名、ファイルハッシュなどの静的指標は、インフラやビルドが絶えず変化するため急速に陳腐化します。指標リストだけに頼ると防御側は事後対応の循環に陥ります。挙動フレームワークは、ツールが変わっても安定して残る持続的な目的と観測可能パターンへ焦点を引き上げます。

MITRE ATT&CKは、エンタープライズ、クラウド、モバイル、産業環境にわたる高レベル戦術（Initial Access、Persistence、Exfiltrationなどの活動フェーズにおける攻撃者の目的）と関連挙動で整理された広く採用されている共通語彙を提供します。脅威インテリジェンス報告と内部防御能力の両方を同じ親戦術カテゴリへ対応付けることで、経営層、アーキテクト、SOCエンジニアはリスクとカバレッジを比較するための単一の説明可能な言語を共有できます。

### 可視性、検知、予防の分離

調達表計算シートに関連ツール名が載っているという理由だけでフレームワークカテゴリを「対応済み」としてはいけません。すべての高レベルカテゴリを3つの異なる成熟度軸で評価します。

1. **テレメトリー可視性:** 必要なログソースがすべての対象環境（子会社やクラウドアカウントを含む）から実際に収集、正規化、時刻同期され、SIEMへ保持されているか。
2. **検知能力:** そのカテゴリ内で異常挙動が起きた際にアナリストへ確実に通知する、有効かつ検証・チューニング済みのルールと対応プレイブックがあるか。
3. **予防的強化:** アラートを必要とする前に、MFA、最小権限、セグメンテーション、暗号化、アウトバウンドフィルタリングなどのアーキテクチャ統制がその活動を遮断または厳しく制約できているか。

これら3軸を分けて採点することで危険な過信を防げます。例えばEDRプラットフォームを導入していても、本番Linuxサーバーの半数にセンサーが未導入であったり、ポリシーアラートがサイレントログモードで動いていたりすればカバレッジは得られません。

### ギャップマトリクスによる防御投資の優先順位付け

すべてのカテゴリで完璧なカバレッジを達成することは実現不可能であり、経済的でもありません。3つの要素が重なるギャップを優先します。業界脅威インテリジェンスでの関連性が高いこと、重要業務資産に対する露出が大きいこと、そして現在の予防または検知成熟度が低いことです。

まずは早期段階での遮断とチョークポイントへ集中します。Initial Access（フィッシング耐性認証、公開サービス削除、パッチ衛生）やID/Persistenceガバナンス（条件付きアクセス、特権アクセス管理、ライフサイクル失効）の統制強化は、複数の無関係な脅威シナリオにまたがる下流リスクを同時に下げます。逆に、基本的な資産台帳やMFAの穴を放置したまま、発生頻度が低く関連性の薄いニッチな検知へ多額の投資をしてもセキュリティ対効果は低くなります。

運用の持続可能性も評価します。採用できない3名の専任エンジニアを必要とする高度な分析プラットフォームよりも、規律あるハードニングベースラインとよくチューニングされた既存SIEMルールの組み合わせの方が、現実世界で高い保護を生みます。

### 防御演習による前提の検証

環境が進化し、ログが壊れ、構成がドリフトするにつれて、机上のカバレッジスコアは時間とともに劣化します。机上演習、パープルチーム協業、または特定のテレメトリーイベントが届き、アラートを発報し、目標時間内に正しいSOCキューへ届くことを確かめる安全な自動統制検証チェックを通じて、対応付け済み防御を定期的に検証します。失敗した検査はすべて、楽観的な年次成熟度スコアの陰に隠すのではなく、具体的なエンジニアリングバックログ項目として文書化します。

### インテリジェンス駆動型防御フレームワークの比較

| フレームワーク / 視点 | 主な整理単位 | 中心的な防御上の問い | 最適な補完対象 |
|---|---|---|---|
| MITRE ATT&CK | 高レベル戦術と挙動 | どの攻撃者目的に対して可視性や予防が欠けているか | 業界脅威インテリジェンスと統制検証 |
| CIS Controls | 優先順位付き安全策実装グループ | どの基本衛生統制が最も広い影響を生むか | 資産インベントリと構成管理 |
| NIST CSF / SP 800-53 | ガバナンス機能と統制ファミリ | プログラムは方針・リスク・監査義務を満たすか | 経営層リスク台帳とSLA指標 |
| 指標駆動フィード | 期限付きIOC（ハッシュ、ドメイン、IP） | 既知の不正アーティファクトが今見えているか | 戦術的SIEM相関と自動TTL |

## 実務での進め方

保険会社のアーキテクトは、過去12か月の検証済み業界脅威インテリジェンスをInitial Access、Persistence、Exfiltrationの3つの優先高レベル戦術カテゴリへ集約します。バージョン管理に置いた構造化YAMLカバレッジ台帳を使い、チームは可視性、検知、予防を独立に0から3の尺度（0: 未整備、1: 部分的、2: 主要範囲で一貫、3: 全社で検証済み）で採点し、最も効果的なリスク低減機会を特定します。

```yaml
assessment_cycle: "2026-Q4"
sector_profile: "regulated-insurance"
priority_categories:
  - tactic: "Initial Access"
    intel_relevance: "high"
    business_exposure: "high"
    scores:
      telemetry_visibility: 2
      detection_capability: 2
      preventive_hardening: 1
    identified_gap: "Legacy partner portals still permit password-only sign-in"
    planned_action: "Enforce phishing-resistant MFA and remove direct public admin routes"
    estimated_effort: "medium"
    owner: "iam-engineering"

  - tactic: "Persistence"
    intel_relevance: "high"
    business_exposure: "medium"
    scores:
      telemetry_visibility: 2
      detection_capability: 1
      preventive_hardening: 2
    identified_gap: "Service account role additions lack automated anomaly alerts"
    planned_action: "Deploy correlation rule monitoring unexpected privileged group grants"
    estimated_effort: "low"
    owner: "soc-detection-engineering"

  - tactic: "Exfiltration"
    intel_relevance: "medium"
    business_exposure: "high"
    scores:
      telemetry_visibility: 1
      detection_capability: 1
      preventive_hardening: 1
    identified_gap: "Cloud object storage data-plane read logs disabled in two regions"
    planned_action: "Enable data-plane audit logging and restrict egress to approved endpoints"
    estimated_effort: "low"
    owner: "cloud-platform-security"
```

次にチームは、ギャップ深刻度、コスト、実装期間を組み合わせたガバナンスレビュー表で修正案を順位付けします。クラウドストレージのデータプレーンログ有効化とアウトバウンド制限は、最小限のエンジニアリングコストで機微な契約者記録の深刻な可視性欠落を閉じるためSprint 1に入ります。レガシーなパートナーポータルへのフィッシング耐性MFA強制は、当四半期の主要アーキテクチャ施策として続きます。優先カテゴリ全体で既存のテレメトリーとハードニングのギャップが少なくともレベル2に達するまで、新しいベンダー製品は購入しません。

四半期ごとの展開後、防御側はテストログが取り込みパイプラインを通過して想定SOCチケットを生成する机上検証を実行し、日付付き証拠とともにバージョン管理されたカバレッジ台帳を更新します。

:::predict 四半期ごとのATT&CKカバレッジレビューで、3つのテクニックにエンドポイントアラートがないと分かりました。しかし対象サーバーはプロセステレメトリーをSIEMへ送っています。最近の机上演習では、対応者が旧式ファイルサーバーの所有者を特定できませんでした。直ちに新しいエンドポイント製品を購入すべきですか？
この証拠だけでは購入を決められません。プロセステレメトリーがあることは一定の可視性を示しますが、有用な検知が存在することや対応者が行動できることまでは示しません。データフィールドと保持期間を確認し、観測可能な防御動作を記録し、代表的な記録で承認済み検知をテストし、旧式サーバーの所有者を割り当てます。その後、残るギャップをリスク、既存制御、運用コスト、対応能力と比較します。マップは計画支援であり、製品購入でギャップが埋まる証明ではありません。
:::

:::warning よくある誤り
- 実際のエージェント展開、ログ取り込み、有効なアラートを確認せずに、ベンダー資料が対応をうたっているだけでフレームワークカテゴリを完全保護済みと記録すること。
- 静的指標リストを挙動マッピングや基礎的予防統制の代替として扱うこと。
- 脅威関連性、資産露出、修正コストでギャップを順位付けせず、全カテゴリを同時に直そうとすること。
- 可視性、検知精度、予防的強化を分離せず、アラート件数やルール件数だけでセキュリティ成熟度を測ること。
- クラウド移行、買収、ログパイプライン更新後の再検証を怠り、カバレッジスコアを現実離れした古い数値のままにすること。
- 組織が既に保有するプラットフォーム内のテレメトリー、構成ベースライン、IAM保護を最大化する前に新しいツールを購入すること。
:::

:::exam-lens 試験のポイント
- 静的指標リストのみの場合に比べ、挙動マッピング（高レベルMITRE ATT&CK戦術など）がなぜ長持ちする防御計画につながるかを説明します。
- 統制カバレッジ監査時に、テレメトリー可視性、検知能力、予防的強化を区別します。
- 業界脅威関連性、業務資産重要度、現在ギャップの深刻度、コスト/工数を交差させて防御投資に優先順位を付けます。
- 死角を防ぐためにATT&CKのような脅威ベースフレームワークとCIS Controlsなどの基礎安全策カタログを組み合わせます。
- 定期的な机上演習や統制検証演習が、文書化されたカバレッジと実運用状況の一致をどう確かめるかを説明します。
:::

## まとめ

- 挙動フレームワークは脅威インテリジェンスを高レベル戦術カテゴリにわたる持続的でベンダー中立な防御優先順位へ変換します。
- 隠れたギャップを見つけるため、優先カテゴリごとにテレメトリー可視性、検知能力、予防的強化を個別に評価します。
- 高い脅威関連性、高い資産露出、低い現行統制成熟度が重なる領域へ資源を集中させます。
- 早期のチョークポイント対策と低コストのテレメトリー修正は、重複ツールの購入よりも大きなリスク低減を生むことがよくあります。
- 現実的な演習でカバレッジスコアを継続検証し、ギャップ台帳をバージョン管理内に維持します。
