---
id: saa-l-3.4b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: ja
title: "エッジとハイブリッド接続: CloudFront、Global Accelerator、ロードバランサー、VPN、Direct Connect"
summary: "エッジ配信とハイブリッド接続の経路を要件別に選び、通信、準備状態、フェイルオーバーを確認します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront?"
    checked: 2026-12-23
    expect: ["edge location", "origin"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator?"
    checked: 2026-12-23
    expect: ["static ip", "anycast"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/about-endpoint-groups-traffic-dial.html
    title: "Use traffic dials to adjust traffic flow to Regions"
    checked: 2026-12-23
    expect: ["traffic dial", "new connections"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html
    title: "Tunnel options for AWS Site-to-Site VPN"
    checked: 2026-12-23
    expect: ["1.25 gbps", "5 gbps", "transit gateway"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html
    title: "AWS Direct Connect Resiliency Toolkit"
    checked: 2026-12-23
    expect: ["maximum resiliency", "failover test"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/monitoring-cloudwatch.html
    title: "Monitor AWS Direct Connect with CloudWatch"
    checked: 2026-12-23
    expect: ["connectionstate", "connectionbpsingress"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html
    title: "AWS CLI reference: directconnect describe-connections"
    checked: 2026-12-23
    expect: ["connectionstate", "bandwidth"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
    title: "AWS PrivateLink concepts"
    checked: 2026-12-23
    expect: ["endpoint network interfaces", "endpoint policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 3つの通信経路にはそれぞれ異なる期限がある
部品サプライヤーが世界向けの商品カタログを公開し、販売代理店向けにTCP連携を提供しています。また、倉庫データを毎日5 decimal terabytes AWSへ送信します。顧客には画像を素早く表示する必要があります。販売代理店は固定の接続先アドレスを許可リストに登録しており、リージョン障害時には再接続したいと考えています。倉庫チームは通信障害時でも朝の処理時間までにデータを到着させる必要があります。
:::

## プロトコルと入口からエッジサービスを選ぶ

| 要件 | 選択肢 | 確認事項 |
|---|---|---|
| 再利用されるHTTPオブジェクトを閲覧者の近くへ配信する | Amazon CloudFront | cache behavior、originへの要求数、クライアント応答時間 |
| 対応アプリケーションに固定のグローバルIPアドレスを提供する | AWS Global Accelerator | 入口アドレス、エンドポイントの準備状態、フェイルオーバー後の新規接続成功 |
| リージョン内でhostnameやpathに基づいてHTTP要求を振り分ける | Application Load Balancer | 各pathのlistener ruleとtarget health |
| 固定アドレスが必要なTCP通信をリージョンのターゲットへ転送する | Network Load Balancer | listener protocol、アドレス、実クライアントからの接続 |
| 別のVPCへ1つのプライベートサービスを公開する | 要件に合うAWS PrivateLink endpoint | DNS解決、対応する場合はendpoint policy、許可されたサービス要求 |

CloudFrontは対象となるHTTP応答を閲覧者の近くにキャッシュします。URLにバージョンを含む商品画像には長いキャッシュ期間を設定できます。ログイン後の注文状況応答には適切なbehaviorと認可が必要です。キャッシュヒット率とorigin負荷は別々に測定します。1つのキャッシュ済みオブジェクトが速くても、未キャッシュ要求の性能は分からないためです。複数target groupへHTTPルーティングする必要があれば、edgeの背後でALBを使います。

Global Acceleratorのstandard acceleratorは固定のanycast入口アドレスを提供します。AWSネットワークは、endpointのhealth、クライアントの場所、acceleratorの設定に応じて対象リージョンのendpointへ通信を送ります。TCPの固定グローバルアドレスを求める代理店に適した場合があります。HTTP応答をキャッシュする機能はありません。代表的な代理店ネットワークから固定アドレスへ接続し、新しいクライアント接続の成功を試します。長時間継続するTCP接続は、endpointが使えなくなった後にクライアント側の再接続が必要な場合があります。所要時間の測定にこの動作も含めます。

traffic dialは、特定のリージョンendpoint groupへすでに送られるはずの通信の割合を調整します。accelerator全体に届くすべての要求の割合を表すものではありません。設定変更は新しい接続に適用され、既存接続を強制終了して移動させることはありません。サンドボックスで、新規接続の行き先と既存接続の継続先を比較します。endpoint healthとアプリケーション経路が一致することも確認します。必要なアプリケーションプロトコルをendpointが実装していない場合、traffic dialの変更では解決しません。

## 実効スループットを使ってハイブリッド接続を見積もる

1日に5 decimal terabytesを転送すると、24時間に均等配分したpayloadだけの平均通信量は約463 megabits per secondです。転送可能時間が6時間だけなら、overheadを含める前でも平均約1.85 gigabits per secondが必要です。倉庫の期限に関係するのは後者です。送信元ディスク、protocol overhead、再試行も観測します。同じ時間帯に接続を使う他のアプリケーションも帯域を消費します。障害後の追いつき転送に余裕を持たせ、実データで予備容量を試します。

AWS Site-to-Site VPNは、遅延と容量の要件に応じて主経路またはバックアップ経路として使えます。各接続には2つのtunnelがあります。個別に試験し、オンプレミス機器障害への耐性も要件に含む場合は、機器や接続回線が独立しているか確認します。[AWS VPN tunnelガイド](https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html)によると、標準tunnelは最大1.25 Gbps、Transit GatewayまたはCloud WANに接続された条件を満たすLarge Bandwidth Tunnelは最大5 Gbpsです。公表された最大値と実効転送速度は異なることがあります。選択したアタッチメント構成、利用可能帯域、ルーティングポリシーを使って、6時間以内に完了するバックアップ設計か確認します。

AWS Direct Connectは、ワークロードに合わせて容量を選べる専用接続を提供します。[Resiliency Toolkit](https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html)で接続の冗長化モデルを比較し、フェイルオーバーを練習します。2本の回線でも、同じ接続拠点、機器、provider経路を共有すれば同時に障害が起きる可能性があります。物理経路、virtual interface、routing状態を確認し、倉庫クライアントから冗長経路を試します。通常のインターネットVPNをDirect Connectへ置き換える場合、物理容量とは別に組織の通信保護要件を確認します。

## 変更時間帯に接続メタデータを確認する

[AWS CLI describe-connectionsリファレンス](https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html)には各接続の状態、port bandwidth、locationが記載されています。読み取り専用の例ではサンドボックスの接続を選びます。例示のIDを置き換え、管理リージョンを指定します。

```bash
aws directconnect describe-connections --region eu-west-1 \
  --connection-id dxcon-01234567 \
  --query 'connections[].{Id:connectionId,State:connectionState,PortBandwidth:bandwidth,Location:location}' \
  --output json
```

このシミュレーション結果は接続状態と公称port bandwidthを示します。locationは例示コードです。この結果だけでは倉庫転送の実効帯域やvirtual interfaceの状態は分かりません。

```json
[
  {"Id":"dxcon-01234567","State":"available","PortBandwidth":"10Gbps","Location":"example-dx-site"}
]
```

承認済みのフェイルオーバー練習を行う前に、2つの回線を比較します。物理経路ではCloudWatchの`ConnectionState`メトリクスが接続中に1、切断時に0になります。virtual interfaceのhealthと、オンプレミスrouterがAWS宛てに送受信するBGP routeも確認します。次に既知の倉庫データ一式を転送し、byte数、経過時間、完了データの検証結果を測定します。同じ転送を冗長経路でも実行するか、代表的なサンプルで追いつき時間を見積もります。選択されたrouteとアプリケーションが再び使えるまでの時間を記録します。

バックアップrouteが2分で使えるようになっても、実効速度が700 megabits per secondなら、毎日の全データ転送に15時間以上かかります。短いネットワーク復旧目標は満たしても、倉庫の朝の期限には間に合いません。重要データを先に送り、残りを容量に応じて転送する代替案を試します。継続計画では、各グループの完了時間を別々の結果として記録します。

## 広い経路を作らずにプライベートサービスへ接続する

別VPCのワークロードが代理店検証サービスだけを使う場合、適切なPrivateLink構成のinterface endpointを使えば、VPC全体の接続を開かずにサービスへアクセスできます。必要なサブネットにendpoint network interfaceを作成し、各ネットワークでアプリケーションが解決するDNS名を確認します。endpointの利用者と、サービス側で許可された呼び出し元をどのように識別するかも確認します。プライベートendpointへの応答と、Transit Gateway attachmentなど広い接続を通った応答を区別できるようにします。

edge経路と倉庫経路は別々に障害が起きます。endpointが使えない状態を再現し、新しい代理店接続が復旧リージョンへ届くことを確認して、代理店の要件と時間を比較します。ハイブリッド接続の練習では想定量の通信で予備経路を試します。チケットには実際のアプリケーション動作を記し、route切り替え、再接続、データ転送時間を分けて記録します。

:::exam-lens ボトルネックに合う経路を選ぶ
CloudFrontはHTTPコンテンツをキャッシュします。Global Acceleratorは固定の入口を提供し、新しい接続をリージョンのendpointへ転送します。Site-to-Site VPNとDirect Connectはネットワーク間を接続し、PrivateLinkは選択したサービスへのアクセスを提供します。期限付きの転送に予備回線を使う前に、実効スループットと経路の独立性を確認します。
:::
