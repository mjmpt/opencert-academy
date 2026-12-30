---
id: ocif-l-4.2
exam: oracle-1z0-1085-26
lang: ja
title: "Cost Analysis、Budgets、Cost Reports、および Cost Estimator"
summary: "OCI Cost Analysis、アラートルール付き Budgets、ダウンロード可能な Usage and Cost Reports、および OCI Cost Estimator を使用して、クラウド支出の予測、監視、監査を行います。"
---

:::brief FinOps 月次締めミーティング
新しい分析クラスタを起動してから 2 週間後、財務管理者が日次の OCI 請求額の急増に気付き、ただちに 3 つの機能を求めました。どのコンパートメントとサービスが急増を引き起こしたかを示す対話型の視覚的ブレイクダウン、サンドボックスコンパートメントが月間予算枠の 80 パーセントに近づいた際の自動メールアラート、そして社内のチャージバック用スプレッドシート向けの生明細 CSV ファイルです。OCI のネイティブコスト管理スイートは、それぞれの要望に対応する専用のツールを提供しています。
:::

## デプロイ前の予測: OCI Cost Estimator

サーバーやデータベースを 1 台もプロビジョニングする前に、アーキテクトは **OCI Cost Estimator** (サインインなしで公開利用可能であり、OCI コンソールからも直接リンクされている) を使用して想定月額コストを見積もります。

**OCI Cost Estimator** を使用すると、次のことができます。

- 対象サービス (Compute フレキシブルシェイプ、Block Volume、Object Storage、Autonomous Database、Load Balancer、FastConnect、データ転送) を選択する。
- 見積もり OCPU 数、メモリ GB、ストレージ GB、バックアップ保持期間、および 1 日あたりの稼働時間 (例: 平日のみの開発環境なら 10 時間/日、24 時間 365 日の本番環境なら 744 時間/月) を入力する。
- プロジェクト承認用に明細付きの月額コスト見積もりをエクスポートまたは共有する。

境界を覚えておいてください。**Cost Estimator はデプロイ前の計画計算ツール**であり、稼働中リソースのリアルタイム課金トラッカーではありません。

## 対話型の支出追跡: OCI Cost Analysis

テナンシ内でリソースが稼働し始めると、**OCI Cost Analysis** がコンソール内の対話型可視化ダッシュボード (`Billing & Cost Management -> Cost Analysis`) として機能します。

Cost Analysis を使用すると、財務チームとエンジニアリングチームは次の操作を行えます。

- **日付範囲**、**サービス** (Compute、Block Volume、Object Storage、Autonomous Database)、**コンパートメント**、**リージョン**、**リソース OCID**、または **Cost-Tracking Tags** で**ライブ支出をフィルタリングおよびグループ化する**。
- **Cost ビューと Usage ビューを切り替える**: 金額 (`Cost`) または生の消費単位 (`Usage`、OCPU 時間や GB 時間など) を検査できます。
- **異常を素早く特定する**: テナンシ全体の急増から昨日の増加を招いた正確なコンパートメントとサービスへドリルダウンし、フィルタ済みビューを保存したり、マネジメントレビュー用にサマリーテーブルをエクスポートしたりできます。

## 事前の支出アラート: OCI Budgets

月末を過ぎてから Cost Analysis で急増を視覚化するのは事後対応になります。**OCI Budgets** は、次のいずれかをスコープとするソフトな月間支出のしきい値を定義できるようにすることで、事前自動アラートを追加します。

- 特定の **コンパートメント** (その子コンパートメントを含む)、または
- 特定の **Cost-Tracking Tag** (例: `Finance.CostCenter = Analytics`)、または
- **テナンシ**全体 (ルートコンパートメント)。

各 Budget に対して、以下を設定します。

1. **月間予算額** (および任意の予算処理スケジュール / 開始月・終了月)。
2. **Actual Spend** (今月すでに発生した請求額) または **Forecasted Spend** (現在の消費ペースに基づく月末予測総額) のいずれかに対してトリガーされる**アラートルール**。
3. **しきい値タイプ**: 予算に対する割合 (`80%` や `100%` など) または絶対金額。
4. **通知先**: しきい値を超えた際に自動送信されるメールアドレスとメッセージ本文。

重要な点として、**OCI Budgets は通知専用のツールです**。Budget の 100 パーセントを超えても管理者へ警告通知が送信されるだけで、**Compute インスタンスを自動シャットダウンしたり API プロビジョニングをブロックしたりすることはありません** (偶発的な本番停止を防ぐため)。ハードなリソース上限を強制するには、Budgets と **Compartment Quotas** (`ocif-l-4.2b` で解説) を組み合わせてください。

| FinOps ツール | タイミング / 目的 | 出力形式 | リソース作成をブロックするか |
|---|---|---|---|
| **OCI Cost Estimator** | デプロイ前の計画計算ツール | Web 見積もり / エクスポート可能な予測 | いいえ (オフライン計画ツール) |
| **OCI Cost Analysis** | コンソール内の対話型支出・使用量エクスプローラ | チャート、テーブル、フィルタ済み内訳 | いいえ (可視化ダッシュボード) |
| **OCI Budgets** | Actual または Forecasted 支出に対するしきい値アラート | 設定した % または金額ルールでのメールアラート | **いいえ** (アラートのみ、ブロックには Quotas を使用) |
| **Cost and Usage Reports** | 詳細な時間単位・明細単位の監査およびチャージバックデータ | Oracle 管理 Object Storage に保存される自動 CSV ファイル | いいえ (FinOps/BI ツール向けデータエクスポート) |

:::exam-lens 1Z0-1085-26 における適切な OCI コストツールの選択
各 FinOps 要件を対応する OCI ツールに直接結び付けてください。
- 新しいアーキテクチャをデプロイする*前*に月額支出を見積もる → **OCI Cost Estimator**。
- コンソール内で現在の支出をサービス、コンパートメント、またはタグ別に視覚的に切り分ける → **OCI Cost Analysis**。
- **予測 (forecasted)** または **実績 (actual)** のコンパートメント支出が 80% に達したときにメールアラートを発生させる → **OCI Budgets**。
- 外部の ERP チャージバックや BI パイプライン向けに詳細な時間別明細 CSV をダウンロードする → **Cost and Usage Reports** (`Cost Reports`)。
:::

## 詳細な課金データ: Cost and Usage Reports

コンソール上のチャートを超える生データレベルの監査粒度 (たとえば、個々のリソース OCID、1 時間単位の間隔、タグキー単位で社内部門へチャージバックするなど) が必要な場合、OCI は毎日自動的に **Cost Reports** と **Usage Reports** を生成します。

- **形式と配信**: 日次で生成される圧縮済み **CSV ファイル**であり、テナンシの請求管理者が (コンソールダウンロード、OCI CLI、または自動 ETL スクリプト経由で) アクセスできる Oracle 所有の Object Storage バケット内に保存されます。
- **Usage Reports**: 時間単位、リソース OCID、リージョン、コンパートメントごとの生のリソース消費数量を詳述します。
- **Cost Reports**: 正確な単価、通貨、明細ごとの算出コスト、適用されたクレジットおよび Universal Credits の取り崩し額、タグ列を追加するため、FinOps チームは Excel、Power BI、Oracle Analytics Cloud、またはサードパーティ製 FinOps プラットフォームへ直接取り込めます。

## OCI における月次 FinOps ワークフローの構築

4 つのコストツールをすべて反復可能な月次リズムに組み込むことで、デプロイ速度を落とすことなくエンジニアリングと財務の間で可視性を共有できます。

1. **ローンチ前 (`Cost Estimator`)**: すべてのプロジェクトアーキテクトが、24 時間 365 日の本番シェイプに加え、スケジュールされた開発・テストの停止時間および予測インターネットエグレスをモデル化したベースライン見積もりを作成します。
2. **コンパートメント作成時 (`Budgets`)**: クラウド運用チームはコンパートメントまたはコスト追跡タグに 2 つのアラートルールを持つ Budget を設定します。1 つは **Forecasted Spend の 75%** での早期警告 (月半ばの暴走スクリプトを検知するため)、もう 1 つは **Actual Spend の 95%** でのエスカレーションです。
3. **週次エンジニアリングレビュー (`Cost Analysis`)**: チームリーダーは**サービス**および**タグ**でグループ化した Cost Analysis を検査し、請求確定前に未使用の未アタッチ Block Volume、過剰サイズのシェイプ、または想定外の Object Storage 取得料金を特定します。
4. **月末会計処理 (`Cost Reports`)**: 財務部門は Oracle 管理 Object Storage ネームスペース (`bling`) から Cost Report CSV の日次または月次ダウンロードを自動化し、Universal Credits の取り崩しを照合して部門別チャージバックを正確に分割します。

```bash
# OCI 課金ネームスペース (bling) 内で利用可能な日次 Cost Report CSV を一覧表示する
oci os object list \
  --namespace-name bling \
  --bucket-name ocid1.tenancy.oc1..exampletenancy \
  --prefix FOCUS_REPORTS/
```

:::predict 財務マネージャーが `DevSandbox` コンパートメントに月額 $2,000 の Budget を設定し、Actual Spend の 100 パーセントでアラートルールを設定しました。月の 18 日目に開発者が追加の GPU インスタンスを起動し、実績支出が $2,150 に達しました。OCI は GPU インスタンスを自動的に終了したり、以降の起動を防止したりしますか。
いいえ。**OCI Budgets** は Actual または Forecasted 支出が設定されたしきい値を超えた際にアラート通知を送信するだけであり、**稼働中のインスタンスを停止したり新規リソースの作成をブロックしたりすることは一切ありません**。`DevSandbox` での GPU 起動を防ぐハードな上限を強制するには、管理者が **Compartment Quotas** を構成する必要があります。
:::

:::warning よくあるコストツールに関する誤解
- **Budgets と Compartment Quotas の混同**: Budgets は**金額**を監視してアラートを送信し、Quotas は API 作成時に**ハードなリソース数の上限** (開発環境での GPU ゼロなど) を強制します。
- **課金用 IAM ポリシーなしで Cost Analysis へアクセスしようとすること**: 非管理者グループは、ルートコンパートメント内の課金リソース (`usage-budgets`、`cost-management`) に対して `read usage-reports` または `inspect/manage` 権限を付与する IAM ポリシーがない限り、Cost Analysis、Budgets、または Cost Reports を閲覧できません。
- **Cost Estimator がテナンシのライブ使用量を取得すると期待すること**: Cost Estimator はライブのコンパートメントメトリクスを読み取るのではなく、標準価格表から仮想構成をモデル化します。
:::

FinOps 月次締めミーティングに立ち返ると、**Cost Analysis** が昨日の急増の背後にあるコンパートメントとサービスをピンポイントで特定し、**Budgets** が 80 パーセント到達時に予測超過をオーナーへ通知し、**Cost Reports** が全社チャージバック用の日次 CSV 明細を提供します。
