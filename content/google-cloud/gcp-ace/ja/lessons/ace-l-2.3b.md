---
id: ace-l-2.3b
exam: gcp-ace
lang: ja
title: "ファイアウォール ルール、ルート、Cloud NAT"
summary: "VPC ファイアウォール ルールとタグまたはサービス アカウントを使用してトラフィックを制御し、ルーティングを理解し、Cloud NAT を使用してプライベート VM に送信アクセスを提供します。"
---

## シナリオ

`app-eu4` の Web 層はロード バランサーを介してインターネットから HTTPS を受け入れる必要があり、データベース層は Web 層からの接続のみを受け入れる必要があり、管理者はパブリック IP なしで VM にアクセスできる必要があります。プライベート VM も OS アップデートをダウンロードする必要があります。セキュリティ レビューで `0.0.0.0/0` からの SSH を許可するルールが見つかりました。ルールを再構築し、送信アクセスを追加します。

## 押さえておくべきこと

### VPC ファイアウォール ルール

VPC ファイアウォール ルールは、VM インターフェイスとの間のトラフィックを許可または拒否します。ルールは **ステートフル** であり、一方向の接続が許可されると応答は自動的に許可されます。各ルールには、方向 (上りまたは下り)、0 ～ 65535 の優先度 (小さい数値が優先)、アクション (許可または拒否)、ターゲット (ルールが適用される VM)、送信元または送信先、およびプロトコルとポートがあります。

すべての VPC には、削除できない 2 つの **暗黙のルール** (すべての下り/egress を許可、すべてのを上り/ingress を拒否) があり、どちらも最低優先度 (65535) です。そのため、デフォルトでは VM は外部へ通信できますが、許可ルールを追加するまで外部からの通信は一切到達できません。`default` ネットワークを持つ新しいプロジェクトには `default-allow-ssh` や `default-allow-icmp` などのルールも含まれますが、ほとんどのチームはこれらを削除します。

**ターゲット**は、ネットワーク内のすべてのインスタンス、特定の **ネットワーク タグ** を持つインスタンス、または特定の **サービス アカウント** として実行されているインスタンスを指定できます。VM を編集できる人なら誰でもタグを変更できるのに対し、VM が使用するサービス アカウントを変更できるのは適切な IAM 権限を持つ人だけであるため、サービス アカウントの方がタグよりも堅牢です。送信元には IP 範囲、タグ、またはサービス アカウントを指定できます。

ファイアウォール ルールは VPC 内の VM レベルで適用されます。多くのプロジェクト間で共有されるルールには、組織やフォルダーにアタッチする階層型の **ファイアウォール ポリシー** や VPC にアタッチするネットワーク ポリシーがあり、セキュア タグも使用できます。ルールの評価順序は、階層ポリシー、設定された VPC ルールおよびネットワーク ポリシー、最後に暗黙のルールです。

### ルート

**ルート**は宛先範囲に対するパケットの転送先を指定します。すべての VPC には、インターネット ゲートウェイ (`0.0.0.0/0`) への **システム生成のデフォルト ルート** と、内部通信を機能させる各サブネットの **サブネット ルート** があります。ネットワーク仮想アプライアンスにトラフィックを送る **カスタム静的ルート** や、VPN や Interconnect から Cloud Router と BGP を介して学習する **動的ルート** を追加できます。最も具体的な宛先が優先され、同じ場合は優先度で決まります。デフォルト ルートを削除すると、それを使用する VM のインターネット アクセスが失われ、これはネットワークを分離する公式の方法の 1 つです。

### Cloud NAT

外部 IP のない VM は、アップデートや外部 API のためにインターネットに接続できません。**Cloud NAT** はデータ パスに VM を置かずに **Cloud Router** を介して送信用のネットワーク アドレス変換を提供します。プライベート VM や GKE ノードが外部向けの接続を開始できるようになりますが、インターネットからの一方的な受信接続は許可しません。Cloud NAT はリージョン リソースであり、選択したサブネットまたはすべてのサブネットに適用できます。限定公開の Google アクセスが有効な場合、Google API へのトラフィックは内部ルートを使うため Cloud NAT は通過しません。

### パブリック IP を使わない管理者アクセス

**Identity-Aware Proxy (IAP) TCP 転送** を使用すると、IAP が ID を検証した後に管理者がプライベート VM の SSH や RDP へアクセスできます。ファイアウォールでは IAP 範囲 `35.235.240.0/20` から対象ポートへの上り通信を許可する必要があります。OS Login は、手動管理の SSH 鍵の代わりに SSH アクセスを IAM ロールに結び付けます。

## 実際の仕組み

危険なルールを削除し、対象となるルールを作成します。

```bash
gcloud compute firewall-rules delete allow-ssh-anywhere -q

# HTTPS from Google Front Ends and health check ranges to web VMs (load balancer ranges)
gcloud compute firewall-rules create allow-lb-to-web \
  --network=retail-vpc --direction=INGRESS --action=ALLOW --rules=tcp:443 \
  --source-ranges=130.211.0.0/22,35.191.0.0/16 \
  --target-service-accounts=web-sa@ecom-web-prod-4821.iam.gserviceaccount.com

# Web tier to database tier only
gcloud compute firewall-rules create allow-web-to-db \
  --network=retail-vpc --direction=INGRESS --action=ALLOW --rules=tcp:5432 \
  --source-service-accounts=web-sa@ecom-web-prod-4821.iam.gserviceaccount.com \
  --target-service-accounts=db-sa@ecom-web-prod-4821.iam.gserviceaccount.com

# Admin access through IAP
gcloud compute firewall-rules create allow-iap-ssh \
  --network=retail-vpc --direction=INGRESS --action=ALLOW --rules=tcp:22 \
  --source-ranges=35.235.240.0/20 --target-tags=admin-ssh
```

IAP 経由で接続します。

```bash
gcloud compute ssh web-tool --zone=europe-west4-a --tunnel-through-iap
```

ルーターと NAT ゲートウェイを使用して、プライベート VM に送信アクセスを許可します。

```bash
gcloud compute routers create nat-router --network=retail-vpc --region=europe-west4
gcloud compute routers nats create nat-eu4 --router=nat-router --region=europe-west4 \
  --auto-allocate-nat-external-ips --nat-all-subnet-ip-ranges --enable-logging
```

テストとデバッグを行います。**Connectivity Tests** ツールはパケットを送信せずに構成から到達可能性を分析し、ファイアウォール ルールのロギングは一致した通信を記録します。

```bash
gcloud compute firewall-rules update allow-web-to-db --enable-logging
gcloud network-management connectivity-tests create web-to-db \
  --source-instance=projects/ecom-web-prod-4821/zones/europe-west4-a/instances/web-1 \
  --destination-instance=projects/ecom-web-prod-4821/zones/europe-west4-a/instances/db-1 \
  --destination-port=5432 --protocol=TCP
```

### ルールの優先度の例

| 優先度 | 方向 | アクション | 一致条件 | 結果 |
|---|---|---|---|---|
| 1000 | 上り (Ingress) | 許可 (Allow) | LB 範囲からの tcp:443 | Web VM へ到達可能 |
| 900 | 上り (Ingress) | 拒否 (Deny) | 203.0.113.0/24 からの tcp:443 | ブロックされ、優先度 1000 を上書き |
| 65535 | 上り (Ingress) | 拒否 (Deny) | すべて (暗黙) | その他すべてをブロック |

小さい数値が優先されるため、その IP 範囲では優先度 900 の拒否が優先度 1000 の許可を上回ります。

Terraform で 1 つのルールに相当するのは `google_compute_firewall` であり、`allow { protocol = "tcp" ports = ["5432"] }`、`source_service_accounts`、および `target_service_accounts` を指定します。

### ブロックされた接続を診断する

Web 層がデータベースに到達できない場合は、パケットの視点から順に確認します。まず、両方の VM が同じ VPC 内にありルートが存在することを確認します (同じ VPC 内のサブネット間では自動です)。次に、データベースをターゲットとする上りルールを一覧表示し、Web 層の送信元 (IP 範囲、タグ、またはサービス アカウント) からの tcp:5432 を許可しているか確認します。3 番目に、優先度を確認します。許可より小さい数値の拒否が優先されます。4 番目に、宛先 VM が実際にそのポートで待ち受けているか確認します。ファイアウォールが許可していても、サービスが起動していなければ接続できません。Connectivity Tests は最初の 3 つをカバーしてパケットを破棄した正確なルールを報告し、ファイアウォール ルール ロギングは Cloud Logging の `compute.googleapis.com/firewall` ログに実際の一致記録を表示します。

下り (Egress) にも同様の注意が必要です。規制された環境では、暗黙の全下り許可の代わりに、低い優先度で明示的な全下り拒否ルールを置き、Google API 範囲や NAT 経路など限定的な許可ルールのみを追加することがあります。下り拒否を追加する場合は、限定公開の Google アクセスの宛先、169.254.169.254 のメタデータ サーバー、および DNS を許可することを忘れないでください。そうしないと VM が正常に起動しなくなります。VM が「パッケージをダウンロードできない」という試験シナリオでは、まず Cloud NAT または外部 IP の不足を疑い、次に下りルール、次に DNS を確認します。

階層型ファイアウォール ポリシーは、セキュリティ チームに 2 つ目の防御層を提供します。組織レベルのポリシーで全社的に IAP 範囲を許可し既知の不正範囲を拒否したうえで、`goto_next` アクションを使って残りのトラフィックを VPC ルールへ渡せます。これにより管理者は全プロジェクトのルールを個別に編集することなくベースラインを強制でき、各プロジェクト チームはその範囲内でアプリケーション ルールを管理できます。

## よくある落とし穴

- **VPC がデフォルトですべての内部トラフィックを許可すると思い込むこと。** そのようなルールが最初からあるのは `default` ネットワークだけです。カスタム VPC は上り全拒否から始まります。
- **セキュリティ境界にネットワーク タグを使うこと。** インスタンスを編集できる人なら誰でもタグを追加できます。機密性の高い層にはサービス アカウントを使用してください。
- **ヘルスチェック範囲を忘れること。** `130.211.0.0/22` および `35.191.0.0/16` からのプローブがブロックされると、ロード バランサーはバックエンドを異常と判定します。
- **インターネットからの SSH を許可すること。** IAP 転送と OS Login を使用してください。
- **Cloud NAT が受信トラフィックも許可すると期待すること。** Cloud NAT は送信開始のフローのみを処理します。
- **許可と拒否に同じ優先度を使うこと。** 同じ優先度では拒否が優先されるため、意図的に間隔を空けて設定してください。

## 試験のポイント

- 要件 (方向、優先度、ターゲット、送信元、ポート) からルールを作成します。
- 暗黙のルールと優先度の影響を理解します。
- タグより強固な分離を実現するために、サービス アカウントをターゲットに選択します。
- プライベート VM の送信アクセスには Cloud NAT、管理者アクセスには IAP を提供します。
- Connectivity Tests とファイアウォール ログを使用して、ブロックされたトラフィックを診断します。

## まとめ

- ファイアウォール ルールはステートフルで優先度順に評価され、デフォルトは上り拒否・下り許可です。
- サービス アカウントによるターゲット指定は、ネットワーク タグよりも改ざんされにくくなります。
- ルートは経路を決定し、最も具体的な宛先が優先されます。
- Cloud NAT は、パブリック IP なしで送信専用のインターネット アクセスを提供します。
- IAP TCP 転送と OS Login は、インターネットに開いた SSH を置き換えます。
- アプリケーションの問題と決めつける前に、ルールをログ記録およびテストして確認します。
