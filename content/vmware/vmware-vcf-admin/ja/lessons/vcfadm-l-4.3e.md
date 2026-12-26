---
id: vcfadm-l-4.3e
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.3
title: VCF Network を運用、トラブルシューティングする
summary: VCF Operations の可視性と段階的な障害調査で Network Service Incident を解決します。
scenario: An application team reports intermittent access to an internal service after a network change.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2026/02/06/why-vcf-9-0-improves-it-operations-and-management/
  title: Why VCF 9.0 Improves IT Operations and Management
  checked: 2026-12-18
  expect:
  - network operations
  - transport nodes
  - network metrics and properties
- url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modernize-networking-in-vcf-9-0/
  title: VMware Cloud Foundation 9.0 Networking Re-imagines the Cloud Operating Model for Private Clouds
  checked: 2026-12-18
  expect:
  - agile operations and monitoring
  - troubleshooting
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
Service Desk に、アプリケーション VM が内部 API に断続的に接続できないという Ticket が届きました。Application Owner は Network Change の後に発生したと報告しましたが、VM、Virtual Network、NSX Transport Path、Physical Uplink のどこが影響したか分かりません。当番管理者は VCF Operations の Network View を活用し、次の変更を行う前に根拠を集める必要があります。
:::

## 知っておくべきこと

### 各層の Network Observability

VCF Operations では、NSX Instance、Transport Node、Edge Cluster などの Network Component を確認できます。VCF 9 では、従来は複数の画面に分かれていた Network Metric と Property を、統合された運用ビューで確認しやすくなりました。アラートやワークロードの症状を、関連するインフラ Object に結び付ける際に役立ちます。ただし Dashboard は調査の手掛かりです。特定の Packet がある経路を通ったことや、アプリケーション Request が成功したことを証明するわけではありません。

トラブルシューティングでは層を順に調査します。ワークロードの Interface、Address、Route、名前解決から始めます。次に Logical Segment または VPC、Distributed Firewall と Routing、Transport Node、必要に応じ Edge Service、Physical Uplink、宛先 Service を確認します。該当する層は Topology によって異なります。Host から Fabric へ直接接続する構成と、Edge Node を通る Overlay Path では経路が異なる場合があります。欠落した Component を障害と判断する前に、導入済み Network Design を把握します。

| 層 | 収集する根拠 | 主な確認事項 |
|---|---|---|
| Workload | Interface 状態、Address、Route、DNS 結果 | VM のローカル構成は想定どおりか |
| Logical Network | Segment または VPC の接続と Policy | VM は正しい Network に接続しているか |
| NSX Datapath | Transport Node の健全性と関連 Counter | Host は想定経路に参加しているか |
| Edge Service | Edge Cluster の健全性と Service 状態 | この通信は Edge 機能に依存するか |
| Physical Network | Uplink 状態と上流経路の根拠 | Traffic は Host から次の Hop に到達するか |
| Destination | Service の健全性と応答根拠 | 対象が Listen し応答しているか |

### Metric と症状

Network Metric と Property は状況把握に役立ちます。Error Counter の増加、Node の健全性低下、Edge Alert によって調査対象を絞り込めます。Incident と Change Ticket の時刻を照合します。同じ Segment や経路上の正常な Peer と比較します。両方に障害があるなら共有要素が疑われます。1台だけなら、まず VM 構成と Policy Association を確認します。

Latency、Loss、Reachability は異なる症状です。Latency 増加は Congestion、遅い Endpoint、アプリケーション処理のいずれでも起きます。Packet Loss は Host Interface、Uplink、Destination などで発生します。名前解決失敗は、宛先に Application Packet が送信される前に起きることがあります。すべての Timeout を Routing Failure と判断しないでください。Source、Destination、Protocol、Port、時間帯、期待する応答を収集します。

VCF Operations Dashboard から関連 NSX Object を見つけ、状態を確認できます。詳細な Flow 調査には、適切な製品画面と対応診断も使います。全体の Health Tile が正常だからといって Flow の許可を推定しないでください。Transport Node が正常でも、Firewall Rule がアプリケーション Traffic を拒否することがあります。

### 安全な Incident 対応

Network Incident では迅速な変更を求められます。まず現状を記録し、最後に正常だった時刻を確認します。変更内容を該当 Route、Policy、Service と照合します。一度に1つの制御された変更を行い、Rollback 条件を決めます。Security Policy が疑われる場合、承認済み手順で Rule と Scope を検証します。限定された Flow を試すために、広範な Firewall Control を無効にしてはいけません。

復旧後は元の Source からアプリケーション Transaction を確認し、影響のない Peer からも同じ試験を繰り返します。根拠、変更、結果を Ticket に記録します。Incident で依存関係や担当者が曖昧だと分かったら運用文書を更新します。

## 実務での進め方

`10.24.8.15` の Application VM が TCP Port `8443` で API Host `10.40.2.20` に断続的に接続できません。同じ時間帯に Network Change がありました。管理者は次のように障害箇所を分離します。

1. Request 時刻、Source VM、Destination、Protocol、Port、Error、期待する Application Response を記録します。Application Owner に再現を依頼します。
2. VM Interface、Address、Default Route、DNS Lookup を確認します。古い Alias ではなく意図した宛先 Address を使っていることを確認します。
3. VCF Operations で関連 NSX Instance、Transport Node、Edge Cluster、時間帯の Network View を確認します。Alert や変更を記録しますが、調査の手掛かりとして扱います。
4. VM の Logical Network Attachment と Source、Destination に適用される Policy を確認します。直近の Change で Route、Firewall Rule、Network Assignment が変更されたか調べます。
5. 経路が Edge Service を通るか Host Uplink から直接出るか判断します。Edge が関係すると決めつけず、該当する状態と Counter を確認します。
6. 影響 VM と正常な Peer を比較します。同じ Route と Policy の Peer が正常なら、VM 構成や Group Membership の差が疑われます。
7. 対応する Flow 診断または承認済み Packet 根拠を使い、Traffic が Source を出るか、次の Hop に届くか、Reply が戻るか確認します。無関係なテナント Traffic を取得しません。
8. Change が原因なら通常の Change Process で限定修正します。Application Transaction を再テストし、再発を監視します。
9. 根拠、修正、検証を Incident Ticket に記録します。同じ障害で手動調査が繰り返されるなら Alert や Runbook を追加します。

この方法は観測と結論を分けます。Dashboard Alert は疑わしい Component の特定に役立ちます。Workload Test は Service が復旧したかを確認します。運用者は障害経路を説明し、修正が妥当な理由を提示できます。

失敗した接続の送信元、宛先、ポート、時刻を記録し、拒否カウンターが増えた通信と照合します。同じ規則が複数のアプリケーションに適用される場合があるため、合計値の増加だけでは失敗した要求を特定できません。

:::predict Network 変更後、1つの Project で Deployment Probe が失敗します。DNS は正しい Address を返し、Gateway は応答し、宛先の Policy Counter は Deny を記録しています。Policy Match を確認する前に Route を広げるべきですか？
いいえ。根拠は宛先での Enforcement を示しています。意図した Project Rule と記録された Match を比較し、不一致を確認してから承認済みの範囲限定修正を行います。
:::

```oca-lab
{
  "id": "vcfadm-l-4-3e-network-path",
  "type": "branch",
  "title": "ネットワーク障害の切り分け",
  "prompt": "記録されたケースの根拠を使い、次に行う管理操作を選択してください。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "障害が発生したクライアントは想定どおりのアドレスを解決し、承認済みのネットワーク変更後に宛先の Policy が拒否を記録しています。管理者は何を行うべきですか？",
      "choices": [
        {
          "label": "Probe を成功させるために Route を拡張し、宛先の制御を無効にする。",
          "verdict": "avoid",
          "outcome": "原因が不明なまま宛先の保護が失われます。",
          "explain": "意図しないポリシーの一致は経路変更では直りません。制御を外すとテスト条件も変わります。"
        },
        {
          "label": "Policy の Match を意図した Project Rule と比較し、不一致を確認してから Scope を限定して変更する。",
          "verdict": "best",
          "next": "second",
          "outcome": "拒否と対象プロジェクトの規則が対応付けられます。",
          "explain": "宛先で記録された拒否は、Route に関する仮説より強い根拠です。広範な変更は制御境界を失わせます。"
        }
      ]
    },
    "second": {
      "prompt": "新しい根拠：Rule は意図した Project に一致していますが、宛先 Service のローカル Health Check も失敗しています。次に何をするのが適切ですか？",
      "choices": [
        {
          "label": "Network 構成を維持し、拒否の根拠を保全したうえで、Service Owner にローカル Health Check の調査を依頼する。",
          "verdict": "best",
          "outcome": "ローカルサービスの障害が担当者に引き継がれます。",
          "explain": "Route と Policy の根拠は、さらなる Network 変更を正当化しません。ローカル Service の兆候はその Owner が調査する必要があります。"
        },
        {
          "label": "Application Probe が成功するまで Network の編集を繰り返す。",
          "verdict": "avoid",
          "outcome": "ローカルの確認は失敗したままです。",
          "explain": "ローカルの障害はプロジェクトネットワークを通らずに発生します。再度ネットワークを変更する前にサービスを調査します。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- Dashboard が正常なら Application Flow も動くと考える。実際の Source から Destination への Transaction を試します。
- すべての Traffic が Edge Cluster を通ると思う。導入済み Topology に沿って経路を確認します。
- Source、Destination、Protocol、Scope を特定する前に Firewall Rule を変更する。先に Flow 情報を集めます。
- DNS または Destination Service の停止を Network のせいにする。各層を個別に試します。
- 複数の変更を同時に行う。原因を切り分け、Rollback 手段を残します。
- トラブルシューティングで広範な Traffic を取得する。Incident に必要な承認済み根拠のみを収集します。
:::

:::exam-lens 試験のポイント
- VCF Operations View で Network Component と Metric を見つけます。
- Workload、Logical Network、NSX、Edge、Physical Uplink、Destination の各層で障害を追います。
- Monitoring Signal を Change と Application Evidence に関連付けます。
- 制御された変更を行い、End-to-End で復旧を確認します。
:::

## まとめ

- VCF Operations は Network Infrastructure と Metric の統合可視性を提供します。
- Dashboard は調査を支援しますが Workload 検証の代わりにはなりません。
- Topology に沿って Source から Destination へ診断します。
- Flow の詳細を記録し Alert や Change と照合します。
- 限定修正の後に Application Transaction を確認し、結果を記録します。
