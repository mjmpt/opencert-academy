---
id: ncpmci-l-3.3
exam: nutanix-ncp-mci
lang: ja
title: "Prism Element ベース DR を構成する"
summary: "Prism Element を使ってリモートサイト、Protection Domains、レプリケーションスケジュール、Metro Availability の概要、手動フェイルオーバー/フェイルバック手順を構成します。"
---

## シナリオ

地域倉庫の 3 ノード Nutanix クラスターがローカル在庫管理 VM を実行しています。社内規定により、帯域制限のある WAN リンク経由で本社クラスターへ毎時オフサイト複製する必要があります。複雑な多層起動ランブックは不要で直接的なクラスター間構成となるため、Prism Element ベースのデータ保護（Remote Sites と Protection Domains）を使用します。リモートサイト登録、VM/Volume Group 保護、スナップショット確認、フェイルバックチェックリストを整備します。

## 知っておくべきこと

### Prism Element ベース DR と Prism Central ベース DR の違い

Prism Element ベースのデータ保護は、**Remote Sites** と **Protection Domains（PD）** を使って個別クラスター間で直接動作します。Categories、Availability Zones、自動 Recovery Plans を用いる Prism Central ベース DR とは異なり、Protection Domain ごとに保護対象の VM、Volume Group、Consistency Group を手動選択します。

この方式は、拠点/エッジ構成、シンプルなクラスター間複製、レガシー環境、Prism Central が停止中の復旧手順において引き続き重要です。一方、Prism Central Recovery Plans が提供する自動多段起動オーケストレーションや Category 自動割り当てはありません。

### Remote Site 構成

Protection Domain を作成する前に、送信元・受信先の両クラスターの Prism Element で **Remote Site** を構成します。リモートクラスターの VIP（必要に応じ CVM アドレス）、業務通信と共有する WAN の帯域制限スケジュール、レプリケーション先コンテナを決めるネットワーク/vStore マッピングを入力します。

疎通をテストし、両クラスター間で AOS レプリケーション通信ポートがファイアウォールで許可されていることを確認します。障害時に慌てて設定しないよう、将来のフェイルバック向けに必ず受信側にも逆方向の Remote Site を事前登録してください。

### Async DR Protection Domains と Consistency Groups

**Async DR Protection Domain** は、共通のスナップショット/複製スケジュール（例: 毎時取得、ローカル 24 世代、リモート 7 日分）を共有する VM と Volume Group をまとめます。内部で関連エンティティを **Consistency Group** に入れると、関連ディスク群のクラッシュ整合（NGT 併用なら VSS アプリ整合）スナップショットを同一時点で取得できます。

スケジュール間隔を決める際は WAN 帯域を意識してください。1 回の複製が間隔より長くかかると未処理複製が滞留し、実際の RPO が SLA を超えます。間隔の調整、必要に応じた通信圧縮、ピーク時間帯の帯域制限スケジュールを検討します。

### Metro Availability の概要

超低遅延サイト間でほぼゼロダウンタイムが求められる環境では、Nutanix **Metro Availability** が単一ストレージコンテナを 2 クラスター間で同期ストレッチします（コンテナごとにアクティブ/パッシブ書込）。リンク分断時のスプリットブレインを防ぐため、第 3 の独立障害ドメインに **Witness** サービスを配置します。厳格な低遅延ネットワークと構成前提が必要なため、リモート拠点へ提案する前にリリース要件を必ず確認してください。

### Activate、Migrate、Failback ワークフロー

実障害や計画保守では、Protection Domain に対して二つの主要切り替え操作を使います。

- **Migrate（計画的）:** 送信元で稼働中ワークロードを正常停止し、最終差分複製を実行してからリモートクラスターへ所有権を移します（データ損失ゼロ）。
- **Activate（非計画）:** 送信元クラスターが停止または到達不能な際、リモートクラスター上の最新複製スナップショットを即座に昇格します。

プライマリサイト復旧後、分断されたデータを整合確認せずに単純逆複製しないでください。通信を復旧し、アクティブな復旧先からプライマリ側へ変更ブロックを再同期したうえで、保守ウィンドウ内で計画的な **Migrate** により戻します。

| 機能 | Prism Element DR（Protection Domains） | Prism Central DR（Policies / RPs） |
|---|---|---|
| 管理プレーン | 個別 Prism Element クラスター UI | 統合 Prism Central UI |
| 対象選択 | PD ごとに VM/VG を手動選択 | Category ベースの動的自動割り当て |
| オーケストレーション | 手動アクティベートと VM 起動 | 自動 Recovery Plan ステージとスクリプト |
| サイトペアリング | 直接 Remote Site クラスターペア | Availability Zones（PC 間） |
| 主な用途 | シンプルなクラスター間/ROBO 非同期 DR | 厳格な RTO を持つマルチクラスター DR |

## 実務での動作

拠点クラスターと本社クラスター間で直接 Async DR を構成する手順です。

1. 両クラスターのデータ耐障害性、NTP 同期、ストレージ空き容量、レプリケーション用 FW ポートを確認します。
2. 拠点クラスターの Prism Element で **Data Protection > Remote Site** を開き、本社クラスターの VIP、コンテナマッピング、必要に応じ WAN 帯域制限を設定します。
3. 本社クラスター側にも拠点クラスターを指す逆方向 Remote Site を設定します。
4. 拠点クラスターで新しい **Async DR Protection Domain**（`pd-warehouse-core`）を作成します。
5. 在庫管理 VM と接続 Volume Group を追加し、依存関係のある DB/アプリ VM を Consistency Group にまとめます。
6. 複製スケジュール（例: 60 分間隔）とローカル/リモート保持世代数をコンテナ容量に合わせて設定します。
7. 初回複製完了を確認し、本社側に最新スナップショットが届いていることを確認します。拠点手順書に **Activate** と **Migrate** 切り戻し手順を記録します。

## よくある誤り

- **逆方向 Remote Site の設定を忘れる。** 片方向だけではフェイルバック時に障害対応中の手動設定が必要になります。
- **新規 VM を手動 Protection Domain に追加し忘れる。** Category ベースとは異なり、PD は新規 VM を自動保護しません。
- **WAN スループットに対する複製遅延を無視する。** 差分転送に 40 分かかるリンクで 15 分間隔を設定すると RPO が静かに破綻します。
- **外部 Witness なしで Metro Availability を構成する。** いずれかのサイト内に Witness を置くとスプリットブレイン防止になりません。
- **非計画 Activate 後に旧サイトで VM をそのまま起動する。** 旧サイトを適切に隔離・再同期する前に起動すると、競合書込や IP 重複が起きます。

## 試験で注目する点

- Prism Element Protection Domains と Prism Central Protection Policies / Recovery Plans の構造差を理解します。
- **Migrate**（計画的・最終同期・ゼロ損失）と **Activate**（非計画・最新リモートスナップショット昇格）を区別します。
- Remote Sites、コンテナマッピング、Consistency Groups、WAN 帯域制限の役割を把握します。
- Metro Availability における第 3 サイト Witness のスプリットブレイン防止目的を覚えます。

## まとめ

- Prism Element ベース DR は Remote Sites と Async DR Protection Domains でクラスター間を直接ペアリングします。
- Protection Domains には対象を明示追加し、複数 VM 時点整合には Consistency Groups を使います。
- 計画切替には **Migrate**、非計画障害には **Activate** を使います。
- 必ず逆方向 Remote Site を構成し、WAN 帯域とスケジュール RPO の整合を確認します。
- Metro Availability は低遅延サイト間で同期コンテナをストレッチし、第 3 サイト Witness でスプリットブレインを防ぎます。
