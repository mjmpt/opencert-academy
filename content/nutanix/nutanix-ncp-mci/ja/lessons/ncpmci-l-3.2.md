---
id: ncpmci-l-3.2
exam: nutanix-ncp-mci
exam_version: NCP-MCI 7.5
objective_ids:
- ncpmci-3.2
lang: ja
title: VM と Volumes 向けの Prism Central ベース DR を構成する
summary: Availability Zones、Protection Policies、Recovery Plans、RPO ティア、自動フェイルオーバーテストを使い、ポリシー駆動の Nutanix Disaster Recovery を設計・運用します。
scenario: Business continuity stakeholders mandate strict RPO and RTO targets for two mission-critical applications spanning primary and DR datacenters.
  You must build category-driven Protection Policies and sequenced Recovery Plans in Prism Central.
origin: ai-draft
sources:
- url: https://www.nutanix.com/products/prism
  title: Nutanix Prism
  checked: 2026-12-18
  expect:
  - multi-cluster management
  - single console
  - native encryption
- url: https://www.nutanix.com/library/datasheets/nci-edge
  title: Nutanix Cloud Infrastructure Edge
  checked: 2026-12-18
  expect:
  - built-in data replication and recovery
  - tunable redundancy factor with choice of rf2 or rf3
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
金融サービス企業が高速 WAN で結ばれた二つのデータセンターを運用しています。監査では主要決済アプリに 15 分以内の RPO、社内レポートシステムに 1 時間の RPO が求められ、さらにフェイルオーバー時は DB サーバーを Web サーバーより先に起動する自動化が必要です。個別 VM の手動リスト管理では新規サーバー追加時の漏れが起きていたため、Prism Central の Availability Zones、Category 駆動 Protection Policies、Recovery Plans を構築します。
:::

## 知っておくべきこと

### 2 階層 DR モデル: Protection Policies と Recovery Plans

Prism Central ベースの Nutanix Disaster Recovery は、*データレプリケーション* と *アプリ復旧オーケストレーション* を明確に分離します。

- **Protection Policies** は **RPO**（Recovery Point Objective）を制御します。Categories で対象を選び、スナップショット取得頻度、レプリケーション先（ローカル/リモート Availability Zones）、保持期間を定義します。
- **Recovery Plans** は **RTO**（Recovery Time Objective）を制御します。保護された VM と Volume Group を復旧先サイトでどの順番・遅延で起動するか、本番/テストネットワークマッピング、IP 再設定、フェイルオーバー後スクリプトを定義します。

まず Protection Policy を構成し正常にレプリケーションできていることを確認してください。Recovery Plan は有効なレプリケーション済みリカバリポイントがないエンティティを起動できません。

### Availability Zones（AZ）

サイト間ポリシーを作成する前に、プライマリと復旧先の Prism Central インスタンスを **Availability Zones** としてペアリングします。これによりサイト間の信頼された制御プレーン通信が確立され、ポリシー、Categories、リカバリポイント、フェイルオーバー制御が同期されます。各サイトには 1 つ以上の登録済み Prism Element クラスターを含められます。

### レプリケーションティアと RPO 選択肢

業務のデータ損失許容量と WAN 帯域/遅延に合わせてスケジュールを選択します。

- **Synchronous Replication（RPO 0 秒）:** 両サイトへ同時書込を行いデータ損失ゼロを実現します。非常に低い往復遅延（RTT）と整合した構成が必要です。
- **NearSync Replication（RPO 1〜15 分）:** 高頻度の軽量スナップショットを非同期複製します。ゼロ損失は不要または遅延が Sync 上限を超えるが、1 時間間隔では粗い場合に適しています。
- **Asynchronous Replication（RPO 1 時間以上）:** より広い WAN 距離や低ティアワークロード向けの標準スケジュールです。

リモートクラスターが古い日次スナップショットで埋まらないよう、リニアまたはロールアップの保持ポリシーを意図的に設定します。

### Category ベース保護と Consistency Groups

VM と Volume Group に Prism Central Categories（例: `DRTier:Gold`、`AppType:Payments`）を付与します。Protection Policy が Category を指定していれば、新規作成した VM や Volume Group に同じ Category を付けるだけで自動保護されます。

複数 VM 構成や外部 Volume Group と組み合わせたアプリで、取得時点の書込整合性が必要な場合は、関連エンティティを **Consistency Group** へまとめて単一時点スナップショットを取得します。

### Recovery Plan のステージ、ネットワーク、テスト

Recovery Plans では起動順序をステージとステージ間遅延で構成できます。たとえば Stage 1 で Active Directory と DNS、Stage 2 で DB VM と Volume Group、Stage 3 でアプリ/Web サーバーを起動します。

Recovery Plan 内に **本番用（Production）** と **テスト用（Test）** のネットワークマッピングを別々に定義します。テスト用を分離ネットワークに割り当てれば、本番 IP と衝突せずに業務時間中でも **非破壊の Test Failover** を実行できます。フェイルオーバー後にサブネットが変わる VM では、自動 IP リマッピングを設定し、Nutanix Guest Tools（NGT）を導入します。

| DR コンポーネント | 主な役割 | 主な設定要素 |
|---|---|---|
| Availability Zone（AZ） | サイト間 Prism Central ペアリング | プライマリ/復旧先 PC の信頼と到達性 |
| Protection Policy | データ複製と RPO | Categories、Sync/NearSync/Async、保持期間 |
| Consistency Group | 時点整合の保証 | 関連 VM と Volume Group の同時スナップショット |
| Recovery Plan | オーケストレーションと RTO | 起動ステージ、遅延、NW マップ、IP リマップ、NGT スクリプト |
| Test Failover | 非破壊 DR 検証 | 分離テストネットワーク上で本番無影響実行 |
| Planned / Unplanned Failover | 本番切替実行 | 計画的（逆方向複製）または非計画（最新 RP 起動） |

## 実務での動作

決済アプリ向けに Prism Central ベース DR を構築・検証する手順です。

1. 両サイトの Prism Central が健全でライセンス済みであり、WAN 帯域と FW を確認のうえ Availability Zones としてペアリングされていることを確認します。
2. 自動 IP リマッピングやゲストスクリプトが必要な全 VM に Nutanix Guest Tools（NGT）が導入されていることを確認します。
3. 全決済 VM と関連 Volume Group に Categories（`DRTier:Gold`、`AppType:Payments`）を付与します。
4. `DRTier:Gold` を対象とする Protection Policy を作成し、実測 WAN RTT に基づき NearSync（15 分 RPO）または Sync（0 秒 RPO）を選択し、リモート AZ と保持数を設定します。
5. 初回シーディング完了を待ち、復旧先で最新リカバリポイントと緑色の複製健全性を確認します。
6. 保護対象 Category を参照する Recovery Plan を作成し、Stage 1 に DB、Stage 2 にミドルウェア、Stage 3 に Web を遅延付きで配置し、Production と分離 Test ネットワークを設定します。
7. 業務時間中に分離テストネットワークへ **Test Failover** を実行し、起動順、DB 接続、実測 RTO を記録し、終了後にテスト VM をクリーンアップします。

### ポリシーの動作を復旧目標に合わせる

RPO と RTO は異なる業務成果を表します。複製ポリシーが復旧点のスケジュールを満たしていても、Recovery Plan が依存先を正しい順序で起動するまでに時間がかかることがあります。逆に、起動順序が効率的でも、複製されていないデータや許容範囲より古いデータは復旧できません。アプリ所有者と両方を確認し、最新復旧点の経過時間と、合意した検証にサービスが合格するまでの時間を記録します。

決済とレポートのワークロードは別々に計画します。決済サービスは厳しい復旧点要件を持つため、選ぶ複製方式は実測サイト遅延と十分な WAN 容量に支えられている必要があります。レポート群は 1 時間間隔を許容でき、別スケジュールを選べる場合があります。同期複製が最も強そうだという理由だけで選ぶのは危険です。遅延が不適切なら書き込みが遅れるか、構成できないことがあります。方式を決める前に実測往復遅延と文書化された要件を比較し、初回シーディング後に復旧先で最新点が表示されることを確認します。

Category による選択で手作業の一覧ずれを減らせるのは、Category の管理が確実な場合です。新規 VM と接続 Volume Group を含め、所属を最新のアプリ台帳と照合します。ポリシーが決済 Category を対象にしていても、DB VM 一台に Category がなければ正常なポリシー状態でもその VM は保護されません。無関係なワークロードに Category を付ければ容量を消費したり、不適切な復旧順に入ったりします。Category 変更の担当者を決め、計画演習の前に所属を照合します。

Recovery Plan の順序は実際の依存関係の証拠に基づけます。Web 層より先に DB を起動するのが妥当でも、DB が名前解決、ディレクトリサービス、先行して必要なストレージ接続に依存する場合があります。サービス所有者と起動要件を確認し、分離ネットワークでステージを試験します。VM の電源が入った時刻だけでなく、サービス利用可能時刻を測ります。VM が稼働中でも DB の復旧中やアプリの接続先が到達不能な場合があります。

Test Failover は制御された検証です。選択したテストマッピングが本番から分離され、複製 VM が本番へ書き込めず、結果記録後のクリーンアップで一時 VM が削除されることを確認します。テストで依存先に接続できない場合、計画のネットワーク割り当て、本番専用サービスの意図的な不在、複製対象の不足のどれが原因か特定します。該当条件を記録し、変更後に再試験します。テストを通すために分離を黙って弱めないでください。

:::predict Recovery Plan は設定済みのステージ順ですべての VM を起動しますが、DB の Volume Group が復旧対象に含まれず、アプリ検証に失敗しました。ステージ間の待ち時間を延ばせば、証拠で特定された問題は解決しますか？
いいえ。証拠が示すのは時間の問題ではなく、保護対象リソースの欠落です。該当 Volume Group が適用される Protection Policy と Consistency Group に含まれることを確認し、最新復旧点を待ってから、ステージ遅延を変える前に分離テストを再実施します。
:::

:::warning よくある誤り
- **高遅延 WAN リンクで Synchronous Replication を選ぶ。** Sync は非常に低い RTT が必要で、過大遅延は本番書込性能劣化や作成不可を招きます。
- **Test Failover を本番 VLAN にマッピングする。** クローンテスト VM を本番サブネットで起動すると即座に IP 競合と障害が発生します。
- **多層 Protection Policy で Volume Group を含め忘れる。** DB VM だけ復旧して Volume Group が抜けると起動時にデータ欠損します。
- **自動 IP 変更が必要な VM で NGT を省略する。** NGT がないと切替後の VM が到達不能な旧サイト IP を保持する場合があります。
- **一度も Test Failover を実行しない。** 未検証の Recovery Plan は実災害まで DNS、起動順、FW の不備を隠します。
:::

:::exam-lens 試験で注目する点
- Protection Policies（RPO、複製、保持）と Recovery Plans（RTO、ステージ、NW マップ、スクリプト）を区別します。
- Synchronous（0 秒）、NearSync（1〜15 分）、Asynchronous（1 時間以上）の要件を比較します。
- Availability Zones、Categories、Consistency Groups が VM と Volume Group の拡張可能な DR をどう支えるか説明します。
- Test Failover、Planned Failover、Unplanned Failover の違いを理解します。
:::

## まとめ

- Prism Central ベース DR は Availability Zones をペアリングしてサイト間複製と自動フェイルオーバーを統合管理します。
- Protection Policies は Category 駆動で VM と Volume Group の RPO スケジュールと保持を自動化します。
- Recovery Plans は起動順序、ネットワークマッピング、IP リマップ、NGT スクリプトで RTO を満たします。
- 時点整合が必要な複数 VM や Volume Group 構成では Consistency Groups を使用します。
- 定期的な非破壊 Test Failover を分離ネットワークで実行し、真の復旧準備を検証します。
