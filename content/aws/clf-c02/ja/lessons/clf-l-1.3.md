---
id: clf-l-1.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.3]
lang: ja
title: "移行の計画: AWS CAF と移行戦略"
summary: "AWS への移行による利点、AWS CAF の 6 つのパースペクティブ、7 つの主要な移行戦略、およびサーバー・データベース・大容量データを移行するサービスを解説します。"
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/overview-aws-cloud-adoption-framework/welcome.html
    title: "An Overview of the AWS Cloud Adoption Framework (AWS whitepaper)"
    checked: 2026-11-24
    expect: ["AWS Cloud Adoption Framework (AWS CAF)"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html
    title: "Migration strategies (AWS Prescriptive Guidance)"
    checked: 2026-11-24
    expect: ["Rehost", "Replatform", "Refactor", "Retire", "Retain", "Relocate", "Repurchase"]
  - url: https://docs.aws.amazon.com/mgn/latest/ug/what-is-application-migration-service.html
    title: "What is AWS Transform MGN? (AWS documentation)"
    checked: 2026-12-24
    expect: ["continuous block-level replication"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/transitioning-from-vmware-to-the-aws-cloud/introduction.html
    title: "Transitioning from VMware to the AWS Cloud (AWS Prescriptive Guidance)"
    checked: 2026-12-24
    expect: ["no longer resold by AWS", "available through Broadcom"]
---

:::brief 18 か月でデータセンターを撤退する計画

ある病院グループは、18 か月後に契約が終了する古いデータセンターに 220 台のサーバーを置いています。一部は年間ライセンスのベンダー製品、一部は Linux 上の自社開発 Java アプリケーションです。さらに VMware クラスター上で約 60 台の小型仮想マシンが稼働しており、数年間ログインされていないシステムもいくつかあります。CIO は、サーバーだけでなく人材、予算、リスクも網羅した移行計画を求め、来月の運営委員会までに各アプリケーションを明確な区分に振り分けるよう指示しました。

:::

## AWS Cloud Adoption Framework（AWS CAF）の 6 つのパースペクティブ

### 移行する理由

試験では、移行の仕組みだけでなく AWS へ移行する利点そのものも問われます。AWS はクラウド導入の利点として、ビジネスリスクの低減、環境・社会・ガバナンス（ESG）パフォーマンスの向上、収益の増加、運用効率の向上などを挙げています。この病院の例では、データセンター契約の終了がきっかけですが、ビジネス上の目的は新しい患者向けサービスの迅速な提供、障害の減少、ハードウェア対応工数の削減にあります。

### AWS Cloud Adoption Framework（AWS CAF）

**AWS CAF** は、クラウド変革のための AWS ガイダンスを **6 つのパースペクティブ** に整理したフレームワークです。各パースペクティブには関連するケイパビリティとステークホルダーが定義されています。技術面だけを計画した移行は、予算、スキル、ガバナンスの壁で行き詰まりがちです。

| パースペクティブ | ステークホルダー | 主な関心事の例 |
|---|---|---|
| **ビジネス** | CEO、CFO、ビジネスオーナー | クラウド支出とビジネス成果の結び付け |
| **ピープル** | 人事、チームリーダー、スタッフ | トレーニング、新しい役割、文化と変更管理 |
| **ガバナンス** | CIO、プログラムマネージャー、リスク担当者 | ポートフォリオ、予算、効果測定、リスクとコンプライアンス |
| **プラットフォーム** | アーキテクト、エンジニア | ランディングゾーン、ネットワーク、環境、設計パターン |
| **セキュリティ** | CISO、セキュリティチーム | ID、検知、データ保護、インシデント対応 |
| **オペレーション** | 運用およびサポートチーム | 監視、インシデント処理、パッチ適用、キャパシティ管理 |

ビジネス、ピープル、ガバナンスはビジネス系ケイパビリティです。プラットフォーム、セキュリティ、オペレーションは技術系ケイパビリティです。また、AWS CAF では変革ドメイン（テクノロジー、プロセス、組織、製品）と、構想（envision）、調整（align）、起動（launch）、スケール（scale）の各フェーズも示されています。

## 7 つの移行戦略（7 Rs）

AWS Prescriptive Guidance では、一般に「7 つの R（7 Rs）」と呼ばれる 7 つの主要な移行戦略が示されています。価値、コスト、リスクを評価したうえで、アプリケーションごとに 1 つを選びます。

| 戦略 | 内容 | 一般的な作業量 |
|---|---|---|
| **Rehost**（リフトアンドシフト） | サーバーをそのまま Amazon EC2 へ移行する | 低。最も速い方法 |
| **Relocate** | VM を変更せず、サポート対象の移行先に VMware 環境全体を移す | 低 |
| **Replatform**（リフトアンドリシェイプ） | Amazon RDS のようなマネージドサービスを使うため小規模な変更を行う | 中 |
| **Refactor**（リアーキテクト） | サーバーレスやコンテナなどクラウドネイティブ機能を使うよう再設計する | 高。長期的な効果は最大 |
| **Repurchase**（ドロップアンドショップ） | 既存アプリを SaaS 製品に置き換える | 中。ライセンスとデータを移行 |
| **Retain**（リビジット） | 依存関係や最近の投資などの理由で当面は現行環境に維持する | 現時点ではなし |
| **Retire** | 所有者と依存関係を確認し、保存要件を満たしたうえで不要なシステムを廃止する | アプリ変更は不要だが、廃止前の確認が必要 |

## ワークロードに AWS 移行サービスを対応付ける

- **AWS Transform MGN**（旧称 AWS Application Migration Service）は、ソースサーバーを AWS へ継続的にブロックレベルでレプリケーションします。テストインスタンスを起動して確認した後、カットオーバーします。Rehost の主要サービスです。古い学習教材では旧称が使われています。
- **AWS Database Migration Service（AWS DMS）** は、同一エンジン間または異なるエンジン間で、最小限のダウンタイムでデータベースを移行します。移行中もソースデータベースはオンラインのまま維持されます。
- **AWS DataSync** は、オンプレミスのストレージから Amazon S3 や Amazon EFS などの AWS ストレージサービスへ、ネットワーク経由でファイルデータをコピーします。

## 測定可能な証拠で最初のウェーブを安全に切り替える

VMware の台数は Relocate の候補を示しますが、移行日程に入れる前に対応する移行先を確認します。AWS は VMware Cloud on AWS の新規契約と AWS 経由の更新販売を停止しています。既存のサポート対象契約では、ベンダー条件、移行先容量、接続性を確認します。移行先が使えない場合は、各 VM の Rehost または別の適切な戦略を評価してください。

最初のアプリケーションは、移行手順を学べる程度に重要でありながら、リスクを管理できる規模を選びます。病院では、廃止候補でないことを所有者が確認したうえで、92 台の Linux Java サーバーの中から影響の小さい院内レポートを選べます。AWS Transform MGN は対応するソースサーバーを Rehost 用に継続レプリケーションできますが、ネットワーク、Security Group、ID、ライセンス、DNS、アプリ依存関係の評価は別途必要です。

変更前に通常の要求量、エラー率、応答時間、必要ならデータベース遅延、最後に成功したバックアップを記録します。対象の正常性、代表的な読み取り、テストレコードへの承認済み書き込み、下流連携を確認するチェックリストを決めます。切替後の安定稼働 30 分、95 パーセンタイル 500 ミリ秒未満、エラー率上昇 0.5 ポイント未満、テスト取引成功などはシナリオ固有の合格基準であり、AWS の保証値ではありません。

基準を満たさない場合は本番トラフィックの追加を止め、ログとレプリケーション状態を保存し、承認済み手順に従って DNS またはルーティングを元へ戻します。ターゲットで書き込みを始めた後の単純な DNS 差し戻しでは、2 つのシステムでデータが分岐する場合があります。書き込み停止、テストデータの照合または破棄、正本の特定を計画に明記します。切替後はバックアップの成功、監視通知、最小権限アクセス、運用手順を確認し、観察期間と復旧確認が終わるまで元環境を急いで廃止しません。


移行リーダーはディスカバリーを実施し、220 台のサーバーをポートフォリオ一覧に分類しました。

```text
アプリケーションポートフォリオ（220 台のサーバー）

区分         台数  対象例                                ツール
Retire         18  ログイン実績のない古いレポートサーバー  なし（依存関係と保存要件を確認し、所有者が承認した場合）
Retain          6  院内機器に依存する検査システム          維持（2 年目に再評価）
Relocate       60  VMware クラスター（小型 VM、移行先の対応確認後） VMware Cloud on AWS または代替戦略
Rehost         92  Linux 上の自社 Java アプリ              AWS Transform MGN
Replatform     24  自社管理の PostgreSQL サーバー          Amazon RDS、AWS DMS
Repurchase     12  古いメール・人事パッケージ              SaaS 製品
Refactor        8  予約管理 API                            フェーズ 2 でサーバーレス再設計

ウェーブ計画
  Wave 1: Retire（承認後に対象を廃止し、契約の解約可否を確認）
  Wave 2: Rehost と、対応する移行先を確認できた Relocate
  Wave 3: Replatform と Repurchase
  Wave 4: データセンター撤退後に Refactor
```

### Rehost 対象サーバーのカットオーバー

各 Java サーバーにレプリケーションエージェントをインストールすると、AWS Transform MGN が移行先アカウントのステージング領域へディスクを継続的にコピーします。チームはテストインスタンスを起動してアプリを確認し、変更ウィンドウ内でカットオーバーを計画します。カットオーバー時にはレプリケーションの差分を同期し、本番インスタンスを起動して DNS を切り替えます。元のサーバーは停止しますが、ロールバック期間中はそのまま保持します。

### 人材・ガバナンス面の対応

ピープルパースペクティブに基づき、人事とチームリーダーは Wave 2 の前に運用スタッフ向けトレーニングを計画します。ガバナンスパースペクティブでは、ウェーブごとの予算とパッチ適用工数の削減といった追跡指標を定めます。セキュリティパースペクティブでは、最初のサーバーを動かす前にアカウント構成とログ記録を定義します。これが、CIO の言う「サーバーだけではない計画」の中身です。

:::predict 確認する前に考えましょう。移行責任者は移行先のサポート条件を確認したうえで、60 台の VMware クラスターをゲスト OS やアプリを変更せず VMware Cloud on AWS へ移し、自己管理 MySQL はコアアプリコードを書き換えず Amazon RDS に移す計画です。両方の 7 R 戦略は何ですか。
VMware クラスター全体をハイパーバイザーレベルで移すのは **Relocate** です。自己管理データベースを Amazon RDS へ移し、コアアプリを再設計しないのは **Replatform** です。
:::

:::warning 移行戦略でよくある誤解

- **すべてを無条件に Rehost すること。** Rehost は迅速ですが、廃止（Retire）や置換（Repurchase）の方が大きなコスト削減になるアプリもあります。
- **Relocate と Rehost を混同すること。** Relocate は VM に手を加えず VMware 環境全体を VMware Cloud on AWS に移す戦略、Rehost は個々のサーバーを EC2 へ移す戦略です。
- **技術系パースペクティブだけを計画すること。** トレーニング不足や予算責任者の不在は、技術的な問題と同じくらい移行を止める原因になります。
- **移行サービスを取り違えること。** サーバーのレプリケーションは AWS Transform MGN、データベースは AWS DMS、ネットワーク経由のファイルデータ移行は AWS DataSync です。
- **Retain を忘れること。** 当面はオンプレミスに残すという判断も、文書化された妥当な選択肢の 1 つです。

:::

:::exam-lens CLF-C02 Domain 1 (clf-1.3) の確認点

- AWS CAF の 6 つのパースペクティブを挙げ、ビジネス系と技術系を区別できるようにする。
- 短い説明文を 7 つの移行戦略のいずれかに正しく結び付ける。
- ビジネスリスク低減や運用効率向上など、AWS が示すクラウド導入の利点を理解する。
- サーバー、データベース、ファイルデータの移行に適したサービスを選べるようにする。
- ピープルパースペクティブがトレーニング、役割、変更管理を扱うことを押さえる。


- AWS CAF はクラウド導入ガイダンスを、ビジネス、ピープル、ガバナンス、プラットフォーム、セキュリティ、オペレーションの 6 つのパースペクティブに分類します。
- 7 つの移行戦略は Rehost、Relocate、Replatform、Refactor、Repurchase、Retain、Retire です。
- 価値、作業量、リスクを踏まえ、アプリケーションごとに最適な戦略を選びます。
- AWS Transform MGN は継続的なブロックレベルレプリケーションでサーバーを Rehost し、AWS DMS は最小限のダウンタイムでデータベースを移行します。
- 移行計画には、サーバーだけでなく人材、予算、ガバナンスも含める必要があります。
:::
