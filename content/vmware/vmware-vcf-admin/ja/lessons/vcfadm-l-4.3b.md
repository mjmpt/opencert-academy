---
id: vcfadm-l-4.3b
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.3
title: Metric、Property、View、Report、Dashboard を解釈する
summary: Object の文脈と時間をそろえた証拠から、VCF Operations のデータを運用判断に結び付けます。
scenario: A service owner reports slow application response after a workload move. The operations team must determine whether host contention,
  datastore pressure, or a stale dashboard explains the symptoms.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
  title: 'Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud'
  checked: 2026-12-18
  expect:
  - a vcf fleet is a new vcf 9.0 term
  - multiple instances of vcf can be deployed
- url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
  title: Planning a Successful VMware Cloud Foundation 9.0 Deployment
  checked: 2026-12-18
  expect:
  - each workload domain is built with its own vcenter server
  - a single instance of vcf operations and a single instance of vcf automation
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
origin: ai-draft
---

:::brief シナリオ
Service Owner から、Workload を別の Workload Domain に移動した後に Application の応答が遅くなったと連絡がありました。Operations チームが開いた Dashboard には赤い指標がいくつか表示されていますが、Chart の時間範囲は申告された障害時刻より前に終わっています。Ticket では、Host の競合、Datastore の負荷、または古い Dashboard のどれが遅延を説明するか調べ、変更レビュー用の証拠を提示するよう求めています。

運用者は、監視対象 Object と時間が一致するデータから、説明を組み立てる必要があります。Metric は時間に沿った測定値です。Property は Object の現在または検出済みの特徴です。View は目的に合わせてデータを選択し提示します。Report は選択した情報を記録または配布します。Dashboard は複数の可視化をまとめ、状況をすばやく把握できるようにします。これらは関連しますが、答える質問は異なります。
:::

## 知っておくべきこと

### Metric を文脈に沿って読む

Metric は、使用率、Latency、使用可能容量など、時間の経過に伴う観測値です。1点だけでは十分な意味を持ちません。単位、収集間隔、Object、集計方法、時間範囲と組み合わせて解釈します。Host 平均は短い Spike や VM 間の偏りを隠すことがあります。割合が正常に見えても、Workload に必要な絶対容量が不足している場合があります。Threshold と比較する前に、Metric の測定対象と集計方法を確認します。

関連 Chart では同じインシデント時間帯を使います。Application の遅延が10:15に始まった場合、10:15前後の Host、VM、Datastore、Network の観測値を比較します。10:00で終わる Chart では事象を説明できません。収集データが最新かどうかも確認します。データの空白は Telemetry の欠落や Reporting 停止を示す場合があり、活動がなかった期間とは限りません。別の運用者が分析を再現できるよう、時間範囲と Object Scope を記録します。

### Property で識別と Scope を確かめる

Property は変動する性能ではなく Object を説明します。名前、親子関係、Cluster 所属、設定容量、Tag などが例です。選択した VM が想定する Workload Domain と Host Cluster に属するか確認できます。View でグループ化やフィルターを行う際にも利用できます。一方、Property を現在の使用率と混同してはいけません。設定 Memory は実際に消費中の Memory を証明せず、Discovery が終わっていない場合は親子関係が古いこともあります。

Chart を解釈する前に Object と関係性を確認します。Test と Production で似た VM 名を使っていると、調査対象の取り違えが起きます。Identifier と親 Object を確認し、Service Record と照合します。対象 Object が見当たらない場合は、Metric がないと結論する前に Inventory 登録と収集状態を確認します。

### 適切な表示形式を選ぶ

View は明確な問いに答えるため、Object Data を選択し整理します。Table View は多数の Object と Property の比較に、Chart View は時間変化の確認に役立ちます。Report は選択した情報をレビューや配布用にまとめます。Dashboard は複数 Widget を組み合わせ、運用者が関連シグナルを同時に見られるようにします。すべての Metric を表示することではなく、読者の判断に必要な情報から設計します。

Dashboard は状況をすばやく把握できますが、Widget ごとに Object Scope が異なる、時間範囲が古い、単位が不明確といった場合、誤解を招きます。Scope、時間範囲、単位を明記します。Service や運用 Role に合わせて焦点を絞ります。調査には Drill-down View を使い、再現可能な記録が必要なレビューには Report を作成します。Underlying Interval と Object Identity を示さない Dashboard Snapshot は、Incident Timeline や変更証拠の代用になりません。

| Artifact | 適する問い | 信頼する前の確認事項 |
|---|---|---|
| Metric Chart | 測定値は時間とともにどう変化したか | 単位、集計、Interval、Object、時間範囲、収集の新しさ |
| Object Property | この Object は何で、何と関連するか | Identity、親 Scope、Discovery の新しさ、設定値と観測値の違い |
| View | この調査に一致する Object や値はどれか | Filter、Grouping、Column、Scope、除外対象 |
| Report | 再現可能な記録として何を共有、保存するか | 作成時刻、Parameter、対象 Object、読者、保持期間 |
| Dashboard | 運用者が最初に何に気付くべきか | Widget Scope、時間の整合、Label、Threshold、担当者 |

### 推測を避けてシグナルを比較する

1つの Metric だけでは、通常、根本原因を証明できません。Host CPU の上昇と Application Latency が同時に発生しても、それだけで Host が原因とは言えません。時系列が重なるか、影響を受けた VM がその Host 上にあるか、仮説を支持する別の証拠があるかを確認します。Datastore Latency の変化は複数 VM に影響することがあります。Network の問題は VM 側に見え、Host や Storage の Metric が安定している場合もあります。Property と Object 関係を使い、共通の親または経路を探します。

証拠から次の調査行動を絞ります。同一 Host 上の複数 VM で Ready Time が同時に上がり、別 Host では安定していれば、Host 競合と配置を調べます。異なる Host 上の VM でも同じ Datastore を使用し、Latency 上昇が一致するなら Storage を調べます。1台だけ影響を受ける場合は、共有 Infrastructure を変更する前に VM Property、Guest の観測値、Application 依存関係を検証します。これは調査パターンであり、自動診断ではありません。該当 Component のデータと Service Owner で確認します。

### 再現可能な運用を設計する

運用 View は、別の認可済み運用者が再現できる必要があります。Filter、Object Scope、時間範囲、目的を記録します。Report 名に Service とレビュー期間を含めます。Dashboard では Threshold の所有者と Warning への対応者を定めます。担当者のいない Threshold は Noise になります。Report を意図した対象者以外に配布すると、Infrastructure の詳細が漏れる可能性があります。Access と情報取扱いの規則に従います。

複数 Instance の環境では Fleet も考慮します。Fleet 全体の Dashboard は比較を容易にしますが、各 Object がどの Instance と Workload Domain に属するか判別できる必要があります。Label や Column にその情報を残します。リージョン間を比較する場合、容量基準や運用時間の違いを考慮します。すべての Component に単一の Global Threshold が適切とは限りません。

## 実践での進め方

障害は10:15に始まりました。チームは影響 VM と、同じ Application Group 内の正常な比較対象 VM を調べます。

1. Property から VM Identity、親 Workload Domain、Cluster、Host、Datastore、リージョンを確認し、Service Ticket の識別情報と比較します。
2. 報告された開始時刻と復旧を含む時間範囲を設定します。Chart が最新データを持ち、比較可能な集計を使うことを確認します。
3. VM の症状を Host CPU と Memory、Datastore Latency と容量、関連 Network 指標と比較します。単位を表示し、割合と絶対値を混ぜないようにします。
4. 正常な比較対象 VM と、同じ Host または Datastore 上の別 Workload を加えます。共有 Component の問題か VM 固有の問題かを分けます。
5. 影響 Object、親 Scope、仮説に関連する測定値を一覧表示する View を作成します。Filter が比較対象を除外していないか確認します。
6. 主要な時系列 Widget を、Scope と時間を明記した障害専用 Dashboard に配置します。状況把握には使い、その後 Underlying Data に Drill-down します。
7. 影響 Object、選択時間範囲、結果を含む Report を変更レビュー用に作ります。作成時刻と取得担当者を記録します。
8. 証拠が支持する強さで結論を記述します。例えば「障害時間帯に Datastore D を使用する VM で Latency が上昇した」は、「Datastore が停止の原因だった」より根拠に沿った表現です。

この手順は、広範な監視データを追跡可能な調査に変えます。また、データ品質の問題を早く発見できます。Object の取り違え、古い収集、Chart Scope の不一致があれば、診断を一時停止し、修復を提案する前に証拠を整えます。

:::predict 10時15分に1台のVMで遅延が増加しました。ホスト全体の平均値は変わらず、同じデータストア上の別VMでも同様の遅延増加が見られます。証拠から最も妥当に導ける次の手順は何ですか？
両VMとデータストアに共通する経路やリソースを調べ、同じ時間帯の詳細メトリック、プロパティ、イベントを照合します。ホスト平均が安定していることだけで問題を否定せず、共通依存先に原因を絞れる証拠を集めてから変更します。
:::

```oca-lab
{
  "id": "vcfadm-43b-metric-triage-branch",
  "title": "共有Latencyの仮説を検証する",
  "type": "branch",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "10:15にVM app-17のLatencyが上昇しました。同じDatastore ds-04上のPeer VMでも同時に上昇し、Hostの平均値は安定しています。次に何を比較しますか？",
      "choices": [
        {
          "label": "Hostが原因とみなして、直ちにapp-17を別のHostへ移動する。",
          "verdict": "avoid",
          "outcome": "Host平均が安定している中で、証拠確認を省いて対応します。",
          "explain": "現在の観測ではHostに原因を特定できません。原因を確認せず配置を変更するとリスクが増します。"
        },
        {
          "label": "両方のVMの識別情報を検証し、同じ時間範囲と集計方法でds-04のLatencyと容量を比較する。",
          "verdict": "best",
          "outcome": "証拠の条件をそろえて共有依存関係の仮説を検証できます。",
          "explain": "Peerにも同じ傾向があるため、次の確認範囲としてDatastoreが有用です。識別情報と時間をそろえ、誤解を招く比較を防ぎます。",
          "next": "conclusion"
        }
      ]
    },
    "conclusion": {
      "prompt": "条件をそろえたChartでは、両方のVMでds-04のLatencyが上昇し、他のDatastoreは安定しています。障害記録にはどのような結論を記載しますか？",
      "choices": [
        {
          "label": "障害時間帯にds-04を使用するVMでLatencyが上昇したと記録し、原因を調べるため該当パスを調査する。",
          "verdict": "best",
          "outcome": "証拠の強さに沿った記述で、焦点を絞った次の手順を示します。",
          "explain": "この傾向は共有パスの調査を支持しますが、ds-04がアプリケーションLatencyの原因だとは証明しません。"
        },
        {
          "label": "ds-04が障害を引き起こしたと断定し、調査を終了する。",
          "verdict": "avoid",
          "outcome": "相関を因果関係として過大に解釈しています。",
          "explain": "Chartが示すのは時間的な一致と関連性です。原因を確定するには、他のComponentに関する証拠が必要です。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- 単位、集計、Scope、時間範囲を確認せず Metric を読む。比較前にそろえます。
- 構成 Property を現在の測定値として扱う。構成情報と時系列観測を区別します。
- Scope の混在や古い Widget を含む Dashboard を使う。Label と時間をそろえてから詳細へ進みます。
- 相関だけで根本原因を断定する。比較対象と関連 Component を確認し、証拠が支持する範囲で述べます。
- Filter が対象 Object を黙って除外する View を作る。既知のテスト Object で除外を検証します。
- 配布先と情報取扱いを確かめず Report を送る。配布範囲を限定し、Parameter を記録します。
:::

:::exam-lens 試験のポイント
- Metric と Object Property を区別し、どちらも選択した Inventory Scope に対応付けます。
- 運用上の問いに応じて View、Report、Dashboard を選びます。
- 結論を出す前に Timestamp、単位、集計、Filter、Object 関係を確認します。
- 相関した観測値を調査に利用しつつ、因果関係を誇張しません。
:::

## まとめ

- Metric は時間に沿う観測値であり、Property は Object の識別情報または構成を表します。
- View はデータを選択し、Report は再現可能な表示を記録し、Dashboard は状況把握のためのシグナルをまとめます。
- 信頼できる比較には、そろった時間範囲と Scope、明確な単位、新しい収集データが必要です。
- Fleet と Instance の文脈を運用レポートに残します。
- 証拠を超える断定を避け、次の対応を裏付ける結論を示します。
