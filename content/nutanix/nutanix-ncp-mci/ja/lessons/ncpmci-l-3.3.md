---
id: ncpmci-l-3.3
exam: nutanix-ncp-mci
exam_version: NCP-MCI 7.5
objective_ids:
- ncpmci-3.3
lang: ja
title: Prism Element ベース DR を構成する
summary: Prism Element を使ってリモートサイト、Protection Domains、レプリケーションスケジュール、Metro Availability の概要、手動フェイルオーバー/フェイルバック手順を構成します。
scenario: A remote branch cluster needs direct asynchronous replication to a central datacenter cluster without relying on full Prism Central
  Recovery Plan orchestration. You must configure Prism Element remote sites and Protection Domains.
origin: ai-draft
sources:
- url: https://www.nutanix.com/library/datasheets/nutanix-prism
  title: Nutanix Prism Datasheet
  checked: 2026-12-18
  expect:
  - prism element is for single cluster operations
  - prism central management plane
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
地域倉庫の 3 ノード Nutanix クラスターがローカル在庫管理 VM を実行しています。社内規定により、帯域制限のある WAN リンク経由で本社クラスターへ毎時オフサイト複製する必要があります。複雑な多層起動ランブックは不要で直接的なクラスター間構成となるため、Prism Element ベースのデータ保護（Remote Sites と Protection Domains）を使用します。リモートサイト登録、VM/Volume Group 保護、スナップショット確認、フェイルバックチェックリストを整備します。
:::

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

:::predict 倉庫の Protection Domain は毎時実行に設定されています。13:00 に送信元スナップショットが開始し、リモート複製は 13:53 に完了しましたが、14:00 のタスクはすでにキューに入っています。WAN チームは障害がなかったと確認し、通常の平日 3 日間で同じ長時間転送が発生しています。スケジュールを変更する前に、管理者は何を確認すべきですか？
繰り返し発生する差分データ量と転送時間が利用可能な WAN スループットを超えているか確認し、実測したリモートスナップショットの経過時間を合意済み RPO と比較します。継続的なキュー滞留を示す証拠があるため、新しい間隔や帯域幅時間帯を決める前に、ワークロードの変更率とスロットリング設定を回線管理者と確認します。
:::

```oca-lab
{
  "id": "ncpmci-3-3-warehouse-replication-review",
  "type": "branch",
  "title": "倉庫のレプリケーションキューを確認する",
  "prompt": "記録された転送時間と復旧要件を使い、次に確認する管理項目を選んでください。",
  "start": "timing",
  "nodes": {
    "timing": {
      "prompt": "通常の平日 3 日間で、13:00 のスナップショット転送が 13:53 に完了し、14:00 の実行がキューに入っています。WAN チームから障害の報告はありません。次にどの証拠を確認しますか？",
      "choices": [
        {
          "label": "繰り返し発生する差分サイズと転送時間を、リンクのスループットおよび合意済み RPO と比較する。",
          "next": "membership",
          "verdict": "best",
          "outcome": "実際の復旧目標に照らして、継続的な容量不足を検証します。",
          "explain": "障害がないのに同じ長時間転送が繰り返されているため、キュー滞留が作業仮説として妥当です。差分量と利用可能なスループットを調べれば、スロットリング、ワークロード増加、実行間隔のどれに対応が必要か判断できます。"
        },
        {
          "label": "キューが発生した時点で毎時スケジュールが誤りだと判断し、ただちに間隔を延ばす。",
          "verdict": "avoid",
          "outcome": "変更によって復旧時点のデータ欠損幅が気付かないうちに広がる可能性があります。",
          "explain": "キューに入ったタスクは調査の根拠になりますが、差分量と合意済み RPO を測る前に間隔を変えると、転送速度の制約を解消できないまま復旧データが古くなる可能性があります。"
        }
      ]
    },
    "membership": {
      "prompt": "アプリケーション台帳には先週追加されたデータベース Volume Group がありますが、Protection Domain のエンティティ一覧にはありません。復旧対象がすべて保護されていると判断する前に、担当者は何をすべきですか？",
      "choices": [
        {
          "label": "承認済み変更に従って Volume Group を追加するか明示的に扱いを決め、その後、意図した復旧対象がリモートスナップショットに含まれることを確認する。",
          "verdict": "avoid",
          "outcome": "メンバー構成とスナップショットの証拠を確認するまで、保護範囲は未確定です。",
          "explain": "Volume Group が見つからないことは、保護の抜けを示す具体的な証拠です。VM の登録に別管理のデータも含まれると思い込まず、ドメイン変更手順に従い、生成後のリモート復旧点を確認します。"
        },
        {
          "label": "Volume Group が含まれることを確認するか、承認済みの除外を記録し、完了済みリモートスナップショットをアプリケーション復旧台帳と照合する。",
          "verdict": "best",
          "outcome": "明示的なドメインメンバー構成と復旧対象を照合できます。",
          "explain": "Protection Domain の対象エンティティは明示的に指定します。アプリケーション台帳と完了済みリモートスナップショットを照合すれば、新規データの構成と実際の復旧可能性の両方を確認できます。"
        }
      ]
    }
  },
  "trademark": "Nutanix クラスター保護の例示的な演習です。Nutanix は Nutanix, Inc. の商標です。OpenCert Academy は Nutanix と提携または推奨関係にありません。"
}
```

:::warning よくある誤り
- **逆方向 Remote Site の設定を忘れる。** 片方向だけではフェイルバック時に障害対応中の手動設定が必要になります。
- **新規 VM を手動 Protection Domain に追加し忘れる。** Category ベースとは異なり、PD は新規 VM を自動保護しません。
- **WAN スループットに対する複製遅延を無視する。** 差分転送に 40 分かかるリンクで 15 分間隔を設定すると RPO が静かに破綻します。
- **外部 Witness なしで Metro Availability を構成する。** いずれかのサイト内に Witness を置くとスプリットブレイン防止になりません。
- **非計画 Activate 後に旧サイトで VM をそのまま起動する。** 旧サイトを適切に隔離・再同期する前に起動すると、競合書込や IP 重複が起きます。
:::

:::exam-lens 試験で注目する点
- Prism Element Protection Domains と Prism Central Protection Policies / Recovery Plans の構造差を理解します。
- **Migrate**（計画的・最終同期・ゼロ損失）と **Activate**（非計画・最新リモートスナップショット昇格）を区別します。
- Remote Sites、コンテナマッピング、Consistency Groups、WAN 帯域制限の役割を把握します。
- Metro Availability における第 3 サイト Witness のスプリットブレイン防止目的を覚えます。
:::

### 保護設定を変更する前にレプリケーション証跡を読む

Protection Domain の状態が正常でも、倉庫が目標復旧時点を満たす証明にはなりません。スケジュール、最新リモートスナップショットの経過時間、レプリケーションタスクの完了時刻を比較します。スケジュールは処理の開始予定を示し、完了したリモートスナップショットは宛先で実際に利用できるデータを示します。次の間隔が始まってもタスクが実行中なら、表示上はスケジュールどおりでも、復旧可能な時点は古くなります。設計を承認する前に、繁忙時間帯を含む複数サイクルを確認します。

たとえば、拠点で 13:00 にローカルスナップショットを記録し、13:04 に転送を開始して 13:53 に完了したとします。14:00 の次回実行まで余裕はほとんどなく、差分の増加や短時間の WAN 中断にも耐えにくい状態です。間隔が短すぎる可能性はありますが、初回の大規模同期が継続中、または一度限りのバックアップで変更量が増えた可能性もあります。定期スケジュールを変える前に、初期同期と後続差分を比較し、タスク所要時間を調べます。後続差分が一貫して短時間で終わるなら、初回同期を通常時の挙動と誤認しないでください。各差分が毎回ほぼ間隔いっぱいかかるなら、RPO 目標と利用可能なスループットが合っていません。

計測結果に基づいて対応します。保護対象と変更率を確認し、レプリケーション履歴を調べてから、回線管理者と調整し、合意がある場合にのみ帯域時間帯やスロットリングを変更します。間隔を延ばすとキュー滞留は減ることがありますが、障害時に失うデータ量の上限も増えます。転送能力を上げずに間隔だけ短くすると、キューが悪化することがあります。想定するリモートスナップショットの経過時間、実測した最悪値、そのデータ欠損幅を承認する担当者を記録します。

保護対象のメンバーも定期的に見直します。明示的なメンバー構成のため、前回の確認後に作成された VM は保護されていない可能性があります。現在のアプリケーション台帳と Protection Domain のエンティティを照合し、関連する Volume Group も確認します。データ用 Volume Group を伴わない新しいデータベース VM は、起動しても利用できない復旧につながります。レポート用 VM を意図的に除外する場合は、その判断をアプリケーション復旧記録に残します。保護構成が業務上の所有関係に自動追従すると考えず、移行、名称変更、アプリケーション変更後に再確認します。

復旧時は、計画移行と計画外 Activate の判断基準を記録します。計画作業では送信元を正常停止して最終差分を送れます。障害時は最終転送ができないことがあり、Activate は利用可能な最新リモート時点を使います。Activate 後に元のサイトを再起動する前に、どちらを正とするか決め、両方が書き込みを受け付けないようにします。ネットワーク分断中に旧サイトが処理を続けていた可能性があります。サービスを戻す前に、承認済み復旧手順でその書き込みを調整します。逆方向 Remote Site は転送経路を用意しますが、どちらのデータが業務上正しいかは判断しません。

## まとめ

- Prism Element ベース DR は Remote Sites と Async DR Protection Domains でクラスター間を直接ペアリングします。
- Protection Domains には対象を明示追加し、複数 VM 時点整合には Consistency Groups を使います。
- 計画切替には **Migrate**、非計画障害には **Activate** を使います。
- 必ず逆方向 Remote Site を構成し、WAN 帯域とスケジュール RPO の整合を確認します。
- Metro Availability は低遅延サイト間で同期コンテナをストレッチし、第 3 サイト Witness でスプリットブレインを防ぎます。
