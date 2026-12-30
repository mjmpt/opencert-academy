---
id: oci-l-2.2f
exam: oracle-1z0-1072-26
lang: ja
title: "Network Command Center: Visualizer、Path Analyzer、Flow Logs、および VTAP"
summary: "OCI ネットワークトポロジを診断し、Network Path Analyzer でコントロールプレーンの到達可能性を検証し、VCN Flow Logs でトラフィックを監査し、VTAP と Capture Filter を使用してパケットをミラーリングします。"
---
:::brief ピアリングされた VCN 間での無言の接続タイムアウト
週末のルーティング変更後、`us-ashburn-1` にある `App-VCN` のアプリケーションノード (`10.20.4.15`) が、DRG 経由で Oracle データベース (`10.40.2.20`) の TCP ポート 1521 に到達できなくなりました。本番ホスト上でライブパケットをキャプチャする前に、クロス VCN トポロジを視覚化し、ルートテーブルや NSG がフローをドロップしているかどうかをテストし、拒否された接続試行がフローメタデータに記録されているかを監査し、不審なペイロードをセキュリティ検査アプライアンスへミラーリングする必要があります。
:::

## 適切な Network Command Center ツールの選択

OCI は、相互補完的な 4 つの可視化および診断ツールを **Network Command Center** にまとめています。各ツールはそれぞれ異なる運用上の疑問に答えます。

| ツール | 検査レイヤー | ライブパケットを送信するか | 最適な診断ユースケース |
|---|---|---|---|
| **Network Visualizer** | リージョナルコントロールプレーントポロジ | いいえ | VCN、サブネット、DRG、LPG、VPN、FastConnect、およびルーティング/セキュリティ構成の視覚的なマッピング |
| **Network Path Analyzer** | コントロールプレーンのルートおよびセキュリティシミュレーション | いいえ | フローをブロックしている正確な欠落ルートルール、DRG ルートテーブル、Security List、または NSG の特定 |
| **VCN Flow Logs** | データプレーンの 5 タプル接続メタデータ (`ACCEPT` / `REJECT`) | パッシブなログ記録 | サブネットまたは VNIC で実際にどの IP/ポートが経時的に許可または拒否されたかの監査 |
| **VTAP + Capture Filters** | 完全なデータプレーンのパケットミラーリング (ヘッダーとペイロード) | ライブフレームをミラーリング | VNIC/LB/DB から NLB 配下の IDS またはディープパケットアナライザーへの完全なパケットコピーの転送 |

### Network Visualizer

**Network Visualizer** は、テナンシ内のコンパートメントを横断してリージョナルネットワークアーキテクチャの対話的なダイアグラムを生成します。**Regional Network Topology** ビュー (VCN、DRG、LPG、FastConnect、Site-to-Site VPN、およびピアリングリンクを表示) と、**Virtual Cloud Network Topology** ビュー (サブネット、ルートテーブル、ゲートウェイ、Security List、および NSG へドリルダウン) を切り替えることができます。インシデントのトリアージ時やオンボーディング時には最初に Network Visualizer を使用して、DRG アタッチメントやピアリングリンクが設計どおりに実際に接続されているかを確認し、アーキテクチャレビューや変更管理の承認用にトポロジスナップショットをエクスポートします。

### Network Path Analyzer

**Network Path Analyzer** は、ネットワーク上に **ライブパケットを一切送信することなく**、VCN、DRG、LPG、ゲートウェイ、Security List、および NSG を横断して、指定された送信元と宛先 (VNIC、IP アドレス、サブネット、またはインターネットエンドポイント) 間の往路およびオプションの復路のネットワークパスをトレースします。

Network Path Analyzer の主な運用上の特徴は次のとおりです。

- **双方向分析**: 往路のみ、または **双方向** のパスをテストできます (復路における非対称ルーティングやステートレスセキュリティルールのギャップを見つけるうえで不可欠です)。
- **エージェント不要**: ゲスト VM 内の OS ファイアウォールや停止中のサービスがまだ起動していない場合でも、OCI コントロールプレーンの構成情報のみから完全に動作します。
- **正確なドロップ箇所の特定**: パスが失敗した場合、Path Analyzer はパケットをブロックしている正確なホップ (例: DRG インポートルート配布の欠落や NSG イングレスルールの不足) をハイライト表示します。
- **クロス VCN およびハイブリッドトレース**: VCN、LPG、DRG、FastConnect 回線、および IPSec トンネルにまたがるパスを評価し、ルート伝播がどこで止まっているかを特定します。

### VCN Flow Logs

**VCN Flow Logs** は、VCN 内の VNIC に入出力する IP トラフィックに関するメタデータを記録し、そのログを **OCI Logging** に送信します (OCI Logging では検索、アラームの作成、あるいは OCI Connector Hub や SIEM プラットフォームへのストリーミングが可能です)。パケットキャプチャとは異なり、フローログにはパケットペイロードは一切保存されません。各レコードには、`sourceAddress`、`destinationAddress`、`sourcePort`、`destinationPort`、`protocol`、`bytesOut` / `bytesIn`、`packets`、`startTime`、`endTime`、およびセキュリティ **アクション** (`ACCEPT` または `REJECT`) などの構造化された JSON フィールドが記録されます。

フローログは、**サブネット** 上のサービスログとして有効化するか (そのサブネット内の現在および将来のすべての VNIC に自動適用されます)、またはサブネット全体を記録せずにピンポイントのトラブルシューティングを行いたい場合に個別の **VNIC** 上で有効化します。また、**`FLOWLOG` Capture Filter** をアタッチして一致するトラフィックのみを記録することもできます (たとえば、`REJECT` パケットのみを記録する、ノイズの多いヘルスチェックトラフィックを除外する、あるいは特定の CIDR ブロックとポートをフィルタリングするなど)。これにより、セキュリティチームはログ保持クォータを圧迫せずに異常を迅速に調査できます。

### Virtual Test Access Points (VTAPs) と Capture Filters

VCN Flow Logs の 5 タプルメタデータだけでは不十分であり、セキュリティチームが **完全なパケットペイロード** を必要とする場合は、**Virtual Test Access Point (VTAP)** をデプロイします。VTAP は、**ソース** (Compute インスタンスの VNIC、Load Balancer、またはデータベースシステムなど) を通過するトラフィックを **ターゲット** (パケット検査、IDS、またはトラフィック分析インスタンスの前段に配置された OCI **Network Load Balancer**) へミラーリングします。その後、NLB は VXLAN カプセル化 (`VXLAN` UDP ポート 4789) 内でパケットの詳細を保持したまま、検査バックエンドセット全体にミラーリングされたフレームを分散するため、検査アプライアンスは VXLAN カプセル化解除をサポートしている必要があります。

VTAP の運用に関する 3 つの重要なルールを押さえておいてください。

- **Capture Filter が必須**: すべての VTAP は、ミラーリングする方向 (`INGRESS` または `EGRESS`)、プロトコル、送信元/宛先 CIDR、およびポート範囲を指定する順序付きルール (`INCLUDE` または `EXCLUDE`) を含む **Capture Filter** (`filterType: "VTAP"`) にリンクされます。一致するルールがなければ、何もミラーリングされません。
- **最大パケットサイズオプション**: アプライアンスがアプリケーションの完全なペイロードではなくパケットヘッダーのみを必要とする場合、`maxPacketSize` を使用してミラーリングされたパケットをオプションで切り詰めることができます。
- **`STOPPED` 状態で開始される**: VTAP を作成すると、デフォルトでは `STOPPED` 状態になります。ミラーリングされたトラフィックがターゲット NLB へ流れるようにするには、明示的に VTAP を **開始** (`oci network vtap update --is-vtap-enabled true` またはコンソールから操作) する必要があります。

:::warning Path Analyzer が検証するのは OCI 構成であり、ゲスト OS ファイアウォールではない
すべての VCN ルートテーブル、DRG、Security List、および NSG 全体で Network Path Analyzer が `Reachable` と報告したにもかかわらず TCP 接続がタイムアウトする場合は、ゲスト OS のファイアウォール (`iptables`、`nftables`、`firewalld`) を確認し、アプリケーションデーモンがターゲットの IP とポートで実際にリッスンしていることを確認してください。
:::

:::predict コンプライアンスチームが、本番の遅延に影響を与えることなく、決済 API インスタンスに到達するすべての TCP ポート 443 トラフィックの完全なペイロード検査を求めています。どの OCI 機能を設定すべきですか。
TCP ポート 443 に一致する **Capture Filter (`VTAP`)** を設定し、パケット検査アプライアンスに接続された **Network Load Balancer** をターゲットとして決済 API の VNIC に **VTAP** をアタッチしたうえで、その VTAP を有効化します。VCN Flow Logs が記録するのは 5 タプルのメタデータのみであり、パケットペイロードは記録しません。
:::

## 対話型ラボ: OCI CLI による読み取り専用ネットワーク診断

このシミュレートされた OCI Cloud Shell セッションで読み取り専用の `oci network` 診断コマンドを実行し、VCN インベントリの確認、`VTAP` キャプチャフィルタの一覧表示、および検査用 VTAP が実行中か停止中かの検証を行ってください。

```oca-lab
{
  "id": "oci-l-2-2f-ncc-cli",
  "type": "terminal",
  "guidedCLI": true,
  "title": "読み取り専用の OCI Network Command Center CLI 診断",
  "prompt": "3 つの読み取り専用 OCI CLI チェックを実行して、VCN ID の確認、VTAP キャプチャフィルタの一覧表示、および VTAP の動作状態の確認を行ってください。",
  "trademark": "Oracle Cloud Infrastructure のドキュメントに基づくシミュレートされた OCI CLI セッションです。Oracle および Oracle Cloud Infrastructure は、Oracle および/またはその関連会社の商標または登録商標です。OpenCert Academy は Oracle と提携しておらず、Oracle による承認も受けていません。",
  "hostTitle": "operator@oci-cloudshell: ~ (us-ashburn-1 シミュレーション)",
  "envBadge": "シミュレートされた OCI CLI (読み取り専用)",
  "promptText": "operator@oci-cloudshell:~$",
  "inputLabel": "OCI CLI コマンド入力",
  "placeholder": "oci network コマンドを入力して Enter を押してください",
  "welcome": "シミュレートされた OCI Cloud Shell (us-ashburn-1) です。すべての応答はローカルのフィクスチャであり、クラウド API 呼び出しは実行されません。",
  "helpText": "現在のステップに対応する正確な読み取り専用 oci network コマンドを確認するには「ヒント」を使用してください。",
  "tasks": [
    {
      "id": "oci-ncc-list-vcns",
      "prompt": "タスク 1: コンパートメント ocid1.compartment.oc1..prod 内の VCN をテーブル出力形式で一覧表示してください。",
      "promptText": "operator@oci-cloudshell:~$",
      "hint": "oci network vcn list --compartment-id ocid1.compartment.oc1..prod --output table",
      "accept": [
        "^oci\\s+network\\s+vcn\\s+list\\s+--compartment-id\\s+ocid1\\.compartment\\.oc1\\.\\.prod\\s+--output\\s+table$"
      ],
      "output": "+--------------------+----------------+------------------------------+-----------------+\n| cidr-block         | display-name   | id                           | lifecycle-state |\n+--------------------+----------------+------------------------------+-----------------+\n| 10.20.0.0/16       | app-prod-vcn   | ocid1.vcn.oc1.iad.appprod01  | AVAILABLE       |\n| 10.40.0.0/16       | db-prod-vcn    | ocid1.vcn.oc1.iad.dbprod02   | AVAILABLE       |\n+--------------------+----------------+------------------------------+-----------------+",
      "success": "app-prod-vcn (ocid1.vcn.oc1.iad.appprod01) と db-prod-vcn を確認しました。",
      "diagnostics": [
        { "match": "^oci\\s+network\\s+vcn\\s+(create|update|delete)", "why": "ここでは読み取り専用の list コマンドを使用してください。VCN リソースは変更しないでください。" },
        { "match": "^oci\\s+network\\s+vcn\\s+list\\s+--compartment-id\\s+[^\\s]+$", "why": "指定されたとおりコンパートメントの VCN テーブルを整形するため、--output table を含めてください。" }
      ]
    },
    {
      "id": "oci-ncc-list-capture-filters",
      "prompt": "タスク 2: コンパートメント ocid1.compartment.oc1..prod 内のキャプチャフィルタを一覧表示してください。",
      "promptText": "operator@oci-cloudshell:~$",
      "hint": "oci network capture-filter list --compartment-id ocid1.compartment.oc1..prod",
      "accept": [
        "^oci\\s+network\\s+capture-filter\\s+list\\s+--compartment-id\\s+ocid1\\.compartment\\.oc1\\.\\.prod(\\s+--output\\s+(json|table))?$"
      ],
      "output": "{\n  \"data\": [\n    {\n      \"display-name\": \"vtap-tcp-1521-filter\",\n      \"filter-type\": \"VTAP\",\n      \"id\": \"ocid1.capturefilter.oc1.iad.cf1521\",\n      \"lifecycle-state\": \"AVAILABLE\"\n    }\n  ]\n}",
      "success": "filter-type が VTAP のキャプチャフィルタ vtap-tcp-1521-filter を確認しました。",
      "diagnostics": [
        { "match": "^oci\\s+network\\s+capture-filter\\s+(create|delete|update)", "why": "このステップでは capture-filter list を使用して読み取り専用に保ってください。" }
      ]
    },
    {
      "id": "oci-ncc-get-vtap",
      "prompt": "タスク 3: VTAP ocid1.vtap.oc1.iad.appvtap01 を検査し、パケットミラーリングが有効になっているか確認してください。",
      "promptText": "operator@oci-cloudshell:~$",
      "hint": "oci network vtap get --vtap-id ocid1.vtap.oc1.iad.appvtap01",
      "accept": [
        "^oci\\s+network\\s+vtap\\s+get\\s+--vtap-id\\s+ocid1\\.vtap\\.oc1\\.iad\\.appvtap01$"
      ],
      "output": "{\n  \"data\": {\n    \"capture-filter-id\": \"ocid1.capturefilter.oc1.iad.cf1521\",\n    \"display-name\": \"app-to-db-vtap\",\n    \"id\": \"ocid1.vtap.oc1.iad.appvtap01\",\n    \"is-vtap-enabled\": false,\n    \"lifecycle-state\": \"AVAILABLE\",\n    \"lifecycle-state-details\": \"STOPPED\",\n    \"source-id\": \"ocid1.vnic.oc1.iad.appvnic01\",\n    \"target-id\": \"ocid1.networkloadbalancer.oc1.iad.idsnlb01\"\n  }\n}",
      "success": "ミラーリングされたフレームが idsnlb01 に到達しなかった原因を特定しました。VTAP がまだ STOPPED 状態 (is-vtap-enabled: false) のままです。",
      "diagnostics": [
        { "match": "^oci\\s+network\\s+vtap\\s+list", "why": "特定の VTAP の状態を検査するため、--vtap-id ocid1.vtap.oc1.iad.appvtap01 を指定して vtap get を使用してください。" },
        { "match": "^oci\\s+network\\s+vtap\\s+update", "why": "ミラーリングを有効化する変更をスケジュールする前に、まず読み取り専用で STOPPED 状態を診断してください。" }
      ]
    }
  ]
}
```

## Network Command Center 全体を通じたトラブルシューティングワークフロー

インシデントチケットが届いたら、影響ゼロのコントロールプレーン検査からより詳細なデータプレーンテレメトリへと、秩序立てた手順で進めます。各段階で本番帯域幅を保護し不要なホスト再起動を回避しながら、根本原因を絞り込んでいきます。

1. **トポロジをマッピングする**: **Network Visualizer** を使用して、アタッチメント、DRG、およびサブネットが設計図と一致していることを確認します。
2. **フローをトレースする**: **Network Path Analyzer** (双方向) を使用して、本番パケットに触れることなく、VCN ルートの欠落、DRG ルート配布のギャップ、またはブロックしている Security List/NSG ルールを特定します。
3. **実際のトラフィック判定を監査する**: **VCN Flow Logs** (必要に応じて `FLOWLOG` Capture Filter でフィルタリング) で、OCI がライブの 5 タプル接続を許可したか拒否したかを検証します。
4. **パケットをミラーリングする**: ペイロードレベルの検査や IDS 分析が必要な場合にのみ、**VTAP** と `VTAP` **Capture Filter** を使用して NLB 検査フリートへ完全なパケットをミラーリングし、作成後に `is-vtap-enabled: true` になっていることを必ず確認します。

:::exam-lens 1Z0-1072-26 における Network Command Center の出題ポイント
各トラブルシューティング目的に対して正確なサービスを対応付けてください。リージョナルトポロジ図には **Network Visualizer**、コントロールプレーンの到達可能性検証 (パケットを送信せず、往路と復路のルートおよびセキュリティをチェック) には **Network Path Analyzer**、OCI Logging 内での 5 タプル `ACCEPT`/`REJECT` 接続メタデータには **VCN Flow Logs**、そして Network Load Balancer への完全パケットミラーリングには **VTAP と Capture Filter** (作成直後の VTAP はデフォルトで `STOPPED` である点に注意) を使用します。
:::
