---
id: saa-l-3.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: ja
title: "ネットワーク設計: VPC、IPアドレス、ルーティング、ピアリング、Transit Gateway"
summary: "接続するネットワークのアドレス範囲を計画し、VPCピアリングまたはTransit Gateway経由の往復経路を確認します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-cidr-blocks.html
    title: "VPC CIDR blocks"
    checked: 2026-12-23
    expect: ["cidr block", "overlap"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html
    title: "Subnet CIDR blocks"
    checked: 2026-12-23
    expect: ["first four ip addresses", "last ip address"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-tables-priority.html
    title: "How VPC route priority works"
    checked: 2026-12-23
    expect: ["longest prefix match", "static routes"]
  - url: https://docs.aws.amazon.com/vpc/latest/peering/vpc-peering-basics.html
    title: "How VPC peering connections work"
    checked: 2026-12-23
    expect: ["transitive peering", "limitations"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-transit-gateways.html
    title: "Transit gateways in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["route table", "route propagation"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-vpc-attachments.html
    title: "Amazon VPC attachments in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["availability zone", "attachment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html
    title: "AWS CLI reference: ec2 describe-route-tables"
    checked: 2026-12-23
    expect: ["--filters", "destinationcidrblock"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 共有サービスが一方のVPCから使えても、もう一方からは失敗する
小売企業が新しいアプリケーション環境とテスト環境のVPCを追加します。どちらも既存の社内請求サービスへ接続する必要がありますが、2つの環境同士は分離したままにします。テストアプリを新しいサブネットへ移した後も請求サービスのDNS名は解決しますが、要求は完了しません。変更チケットでは、拡張できる接続設計と、戻りの通信がアプリケーションへ届く証拠が求められています。
:::

## アタッチメントを作る前にアドレス範囲を確保する

接続するVPC同士、および経路を広告するオンプレミスネットワーク間でCIDRブロックが重ならないようにします。Amazon VPC IP Address Managerまたは一元管理された計画表で、割り当てと今後の拡張を追跡します。サブネットは1つのAZに属します。AZ障害時にもサービスを継続する必要がある階層は、複数AZに分けて配置します。拡張用の余白に加え、ロードバランサーのインターフェイス、VPCエンドポイント、一時的に2バージョンを並行稼働させるリリース分も確保します。各階層に必要なプライベートサブネットを記録し、適用するルートテーブルを明確にします。

パブリックサブネットには、インターネット向け通信のためのインターネットゲートウェイへのルートがあります。インスタンスが外部と通信するには、適切なアドレスとネットワーク制御も必要です。プライベートサブネットでは、経路と送信先の設計に応じてNAT gateway経由で許可された外向きIPv4通信を行えます。データベース用サブネットには、必要なネットワークだけを許可する別のルートテーブルを使えます。標準的なAWS IPv4サブネットでは、AWSは先頭の4アドレスと末尾の1アドレスを予約します。IPv4の`/26`には64アドレスあり、割り当て可能なのは59です。インスタンスのクォータに余裕があっても、インターフェイス用アドレスが足りずに展開できないことがあります。

この小売企業では、アプリケーションVPCに`10.40.0.0/16`、請求VPCに`10.60.0.0/16`を割り当て、テスト用には別の範囲を確保します。将来の階層を追加できるようにアプリケーションサブネットを切り分けます。各範囲の管理者と、共有ルーティングハブへ広告される範囲を記録します。2つのVPCが分離されている間はCIDRの重複が問題にならない場合もあります。しかし接続すると、重複先のどちらが宛先なのかルートで特定できません。ハブへアタッチする前に、アドレスの再割り当てまたはサービス単位のアクセス方式を計画します。

演習では[AWSのサブネットサイズガイド](https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html)にある予約アドレスの規則を使います。プライベートサブネットとリリース計画は例示です。AWSリソースは作成しません。

```oca-lab
{
  "id": "saa-l-3-4-vpc-addresses",
  "type": "subnet",
  "title": "AWSサブネットのアドレス容量を確認する",
  "prompt": "リリースで標準的なAWS IPv4サブネット10.40.10.0/26を使います。割り当て可能なアドレス数と使用可能範囲を計算してください。",
  "trademark": "Amazon VPC and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "cidr": "10.40.10.0/26",
  "questions": [
    {"field":"usable","label":"割り当て可能なIPv4アドレス数","answer":"59","explain":"/26には64アドレスがあります。AWSは先頭4つと末尾1つを予約するため、59個が残ります。"},
    {"field":"first","label":"最初の割り当て可能なIPv4アドレス","answer":"10.40.10.4","explain":"このサブネットでは末尾が.0、.1、.2、.3のアドレスが予約されています。"},
    {"field":"last","label":"最後の割り当て可能なIPv4アドレス","answer":"10.40.10.62","explain":"サブネットは10.40.10.63で終わります。AWSは最後のアドレスを予約するため、割り当て可能な最後のアドレスは.62です。"}
  ]
}
```

あるAZのサブネットで現在44個のインターフェイスがアドレスを使っているなら、残り15個で新しいサーバー群と同時に作成するインターフェイスの両方をまかないます。旧環境を削除する前に18個のインターフェイスを追加する変更では、3個不足します。変更時間帯の前に配置先または段階的な展開手順を調整します。検証記録には、実際のサブネット空き数と展開順序を記載します。

## トポロジーに合う接続方式を選ぶ

| 要件 | 設計 | 確認事項 |
|---|---|---|
| 2つのVPC間で直接プライベート通信する | VPC peering | ピアリングが承認済みで、両側のルートテーブルに相互の経路がある |
| 多数のVPCをリージョン内のルーティングハブへ接続する | AWS Transit Gateway | VPCサブネットからハブへのルート、およびハブ側の正しいルートテーブルとアタッチメント |
| ネットワークを分けたまま、各アプリチームに共有サービスを使わせる | AWS PrivateLinkを検討 | アプリケーションVPC全体のCIDRを相互ルーティングせず、エンドポイントとサービスを設定できる |
| 1つのVPCから2つのピアへ接続する | 個別のピアリングを2本、または推移ルーティングに対応する設計 | ピアを中継する場合など、実際に存在する経路を確認する |

VPC peeringは1対1の接続です。アプリケーションVPCが請求VPCとピアリングし、請求VPCがテストVPCとピアリングしても、アプリケーションVPCから請求VPCを中継してテストVPCへは到達できません。ハブを使う場合、アタッチメントはTransit Gatewayルートテーブルに関連付けます。関連付け先のテーブルが、そのアタッチメントから入る通信の転送先を決めます。ルート伝播は、そのアタッチメントの経路をどのTransit Gatewayルートテーブルへ広告するかを制御します。この2つの設定は別々にできます。本番とテストで一部のサービスを共有しつつ相互の一般経路を禁止するには、テーブルを分けます。

VPCアタッチメントではTransit Gatewayへ接続する必要があるAZのサブネットを選びます。送信元VPCのサブネットルート、送信元アタッチメントに関連付けられたTransit Gatewayルートテーブル、受信側VPCのサブネットにある戻り経路を確認します。送信元サブネットに宛先へのルートがあっても、それだけでは不十分です。戻り通信に別のTransit Gatewayルートテーブルが使われるなら、そちらにも逆方向の宛先経路が必要です。VPCのmain route tableにあるルートが特定サブネットに適用されるとは限らないため、想定する各サブネットから試験します。

## サブネットのルートを変更せずに確認する

[AWS CLIのroute table例](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html#examples)では、`describe-route-tables`でルート情報を参照します。次の読み取り専用コマンドは、サンドボックスにあるルートテーブルを1つ選び、ルートとサブネットの関連付けを表示します。例示のルートテーブルIDとリージョンを置き換えてください。

```bash
aws ec2 describe-route-tables --region eu-west-1 \
  --route-table-ids rtb-0123456789abcdef0 \
  --query 'RouteTables[0].{VPC:VpcId,Subnets:Associations[].SubnetId,IPv4:Routes[?DestinationCidrBlock!=null].{Destination:DestinationCidrBlock,TransitGateway:TransitGatewayId,State:State}}' \
  --output json
```

シミュレーションでは、アプリケーションサブネットのテーブルにTransit Gateway経由の`10.60.0.0/16`ルートと、一般的な外向き通信の`0.0.0.0/0`ルートがあるとします。`10.60.20.15`宛てのパケットはより具体的な`/16`に一致します。AWSは通常、最長プレフィックス一致のルートを選びます。さらに具体的な`10.60.20.0/24`のルートがあれば、そちらが優先され、請求サービス宛ての通信が別の経路へ向かう可能性があります。ルートの状態とターゲットを確認します。サブネットに明示的な関連付けがなければ、VPCのmain route tableも確認します。別サブネットに関連付けられたテーブルが正しく見えても、試験対象のエンドポイントが別のテーブルを使っている場合があります。

送信元サブネットから請求VPCへ送信できても、請求サブネットに`10.40.0.0/16`への戻り経路がなければ、片方向の経路一覧だけでは正常に見えても接続はタイムアウトします。請求VPCのルートテーブルと、そのアタッチメントに関連付けられたTransit Gatewayテーブルを調べます。往復それぞれの経路を書き出し、ハブへ入る際にどの関連付けが使われるかを確認します。経路を確定してから、アプリケーション通信に必要なセキュリティルールを確認します。サービス名が複数のアドレスを返す場合は、到達性の確認も別に行います。

想定する各アプリケーションサブネットのクライアントから受け入れ試験を開始します。サービス名を解決し、宛先とルートを照合して、期待する請求要求が成功するか確認します。テストサブネットだけ失敗する場合は、動作するアプリケーションサブネットとルートテーブルの実際の関連付け、戻り経路を比較します。その後で、必要なアプリケーション通信に対するsecurity groupとサブネットのnetwork ACLを確認します。送信元サブネット、宛先アドレス、インターフェイスまたはアタッチメント、アプリケーション応答を記録します。変更を完了する前に、承認された通信経路だけが使えることを検証します。

:::exam-lens 往路と復路の両方でルート選択を追う
アドレス計画によって接続できるネットワークが決まります。ピアリングはVPCのペアを接続し、Transit Gatewayはセグメント分け可能なルーティングハブを提供します。対象サブネットの関連付けから宛先ごとのルートをたどり、クライアントまで戻る経路も確認します。サブネット容量とネットワーク経路の到達性は分けて検証します。
:::
