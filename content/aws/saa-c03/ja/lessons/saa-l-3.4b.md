---
id: saa-l-3.4b
exam: saa-c03
lang: ja
title: "エッジとハイブリッドネットワーキング: CloudFront、Global Accelerator、ロードバランサーの選択、VPN、Direct Connect"
summary: "エッジサービス、ロードバランサー、ハイブリッド接続を選択してレイテンシを削減し、ネットワークアクセスを拡張します。"
---

## シナリオ

あるマルチプレイヤーゲームスタジオが、フランクフルトとバージニアでサーバーをホストしています。アジアのプレイヤーはパブリックインターネット経由で250 msのレイテンシと散発的なパケットロスを経験しています。スタジオのマーケティングサイトは静的コンテンツと動的コンテンツが混在しており、単一リージョンから配信されています。また、オフィスからAWS VPCへ毎日数テラバイトのビルドアーティファクトを転送するため、安定した高速なプライベート接続も必要です。適切なエッジ、ロードバランシング、ハイブリッド接続の選択肢を選ぶ必要があります。

## 押さえておくべきこと

### Amazon CloudFront

CloudFrontは数百のエッジロケーションを備えたコンテンツ配信ネットワーク（CDN）です。HTTPおよびHTTPSコンテンツをキャッシュするだけでなく、近くのエッジでビューワー接続を終端し、オリジンまでAWSネットワークを使うことで動的リクエストも高速化します。ウェブサイト、API、動画ストリーミング、ソフトウェアダウンロード、S3の静的コンテンツに使用します。主な機能には、キャッシュポリシーとオリジンリクエストポリシー、TTL、無効化（Invalidation）、署名付きURLと署名付きCookie、フィールドレベル暗号化、フェイルオーバー用オリジングループ、WebSocketサポート、Lambda@EdgeとCloudFront Functions、WAFとShield連携、S3向けオリジンアクセスコントロール（OAC）があります。HTTPレイテンシの改善とオリジン負荷の軽減に有効な選択肢です。

### AWS Global Accelerator

Global Acceleratorは、アプリケーションの前面に立つ2つの固定**エニーキャスト**IPアドレスを提供します。トラフィックは最寄りのエッジロケーションからAWSグローバルネットワークに入り、バックボーン経由で複数リージョンにある正常なエンドポイント（ALB、NLB、EC2インスタンス、Elastic IP）へ届きます。TCPとUDPをサポートするため、ゲーム、VoIP、IoTに適しています。ヘルスチェックと**トラフィックダイヤル**により、DNSキャッシュの遅延なしに数秒でリージョン間のトラフィックを切り替えられます。非HTTP通信や、固定IPが必要なHTTP通信のパフォーマンスと高速フェイルオーバーを向上させます。

| 要件 | CloudFront | Global Accelerator |
|---|---|---|
| 静的・動的HTTPコンテンツのキャッシュ | 対応 | キャッシュなし |
| プロトコル | HTTP、HTTPS、WebSocket | TCP、UDP |
| 固定エニーキャストIP | なし（DNS名） | あり（2つ） |
| DNS TTLに依存しない高速なリージョン間フェイルオーバー | オリジングループ | あり（標準機能） |
| 主な用途 | ウェブサイト、メディア、API | ゲーム、VoIP、非HTTP、固定IP許可リスト |

### ロードバランサーの選択

マーケティングサイトのバックエンドには、パスベースルーティングを備えたALBが適しています。固定IPを持つゲームサーバーのUDP・TCPトラフィックには、NLB（必要に応じてGlobal Acceleratorの配下）を使用します。Gateway Load Balancerは検査用アプライアンスに適しています。ロードバランサーはインターネット向けならパブリックサブネット、内部向けならプライベートサブネットに配置します。複数AZの有効化、適切な箇所でのクロスゾーン負荷分散、ACM証明書によるTLS終端を設定します。ブルー/グリーンデプロイやカナリアリリースには加重ターゲットグループを使用します。

### Site-to-Site VPN

AWS Site-to-Site VPNは、自社ネットワークと仮想プライベートゲートウェイまたはTransit Gatewayの間にインターネット経由のIPsecトンネルを作成します。各接続には冗長性のために異なるAZに2本のトンネルがあります。迅速かつ低コストで構築できます。トンネルあたりのスループットには上限（標準トンネルで最大約1.25 Gbps）があり、品質はインターネットに依存します。Transit Gatewayを使用する場合、**Equal Cost Multipath (ECMP)** によって複数トンネルを集約し帯域幅を増やせます。ルーティングにはBGP（動的）または静的ルートを使用します。**Accelerated VPN**はGlobal Acceleratorのエッジロケーション経由でトンネルを送信しパフォーマンスを向上させます。**AWS Client VPN**は個人ユーザー向けのマネージドVPNです。 Transit GatewayまたはAWS Cloud WANに接続する対応のLarge Bandwidth Tunnelは最大5 Gbpsです。実効速度を測定してください。

### AWS Direct Connect

Direct Connectは、自社拠点（またはパートナーロケーション）からAWSへの専用プライベートネットワーク接続を提供し、一貫したレイテンシと帯域幅を実現します。専用接続は1、10、100 Gbps（提供地域ではそれ以上）、パートナー経由のホスト型接続はより低速な帯域を選択できます。仮想インターフェイス（VIF）を使用します。

- **Private VIF**: 仮想プライベートゲートウェイまたはDirect Connectゲートウェイ経由でVPCへ接続します。
- **Transit VIF**: Direct Connectゲートウェイ経由でTransit Gatewayへ接続します。
- **Public VIF**: パブリックIPを持つS3などのAWSパブリックサービスへ接続します。

**Direct Connectゲートウェイ**は複数リージョンのVPCに接続できます。Direct Connectは**デフォルトでは暗号化されません**。暗号化するには、その上でVPNを動かすか、対応する専用接続でMACsecを使用します。耐障害性のため、AWSは異なるロケーションでの冗長接続と、バックアップとしてのVPNを推奨しています。新規回線の開通には数週間かかる場合があります。

| オプション | 構築時間 | 帯域幅 | 一貫性 | 暗号化 |
|---|---|---|---|---|
| Site-to-Site VPN | 数分から数時間 | 標準トンネルは最大1.25 Gbps、対応するLarge Bandwidth Tunnelは最大5 Gbps | 変動あり（インターネット） | IPsec |
| Direct Connect | 数週間 | 接続あたり1から100 Gbps | 一貫している | オプション（MACsecまたはVPN） |
| Direct Connect上のVPN | 数週間 | トンネル上限に従う | 一貫している | IPsec |

### AWS PrivateLinkとエンドポイント

PrivateLinkは、インターフェイスエンドポイント経由でVPCからAWSサービス、自社サービス、SaaSへのプライベートアクセスを提供し、トラフィックをインターネットに出さず、エンドポイント以外のルートテーブル変更も不要です。プロバイダーVPC側のフロントエンドにはNLB（またはGWLB）を組み合わせます。

## 実際の仕組み

ゲームスタジオ向けの構成は次のとおりです。

1. 2つのリスナー（UDP 7777とTCP 443）を持つGlobal Acceleratorを作成し、フランクフルトとバージニアのNLBを指すエンドポイントグループにそれぞれトラフィックダイヤル100%を設定します。プレイヤーは2つの固定IPを使用します。
2. マーケティングサイトの前面にCloudFrontを配置し、静的アセット用にS3オリジン、動的ページ用にALBオリジンを設定します。WAFウェブACLを追加します。
3. オフィス向けには、最寄りのロケーションで10 GbpsのDirect Connect専用接続を発注し、Transit Gatewayに関連付けたDirect ConnectゲートウェイへTransit VIFを設定します。
4. バックアップ経路として同じTransit GatewayへBGPを使ったSite-to-Site VPNを作成し、Direct Connect経路のローカルプリファレンスを高く設定します。
5. CloudWatchで `ConnectionState` とトンネル状態を監視します。

```bash
aws globalaccelerator create-accelerator --name game-accel --ip-address-type IPV4 --enabled
aws ec2 create-vpn-connection --type ipsec.1 --customer-gateway-id cgw-0abc --transit-gateway-id tgw-0abc
```

転送量の見積もり: 1日5 TBは 40 x 10^12 ビットであり、86,400秒で割ると持続平均約460 Mbpsです。単一の1 Gbps Direct Connectリンクでも平均的には足りますが余裕がほとんどないため、10 Gbpsを使用します。

## よくある落とし穴

- **UDPゲームトラフィックにCloudFrontを使うこと。** CloudFrontが扱うのはHTTPとHTTPSです。Global AcceleratorとNLBを使用してください。
- **Direct Connectが暗号化されていると思い込むこと。** 必要であればMACsecまたはVPNを追加してください。
- **単一のDirect Connectリンクだけで運用すること。** 異なるロケーションで冗長化し、VPNバックアップを用意してください。
- **高速な切り替えをDNSフェイルオーバーに頼ること。** リゾルバーがキャッシュします。Global Acceleratorなら待たずに切り替えられます。
- **数ギガビットの定常スループットにVPNを使うこと。** Direct Connectを使用するか、少なくとも複数トンネル間でECMPを利用してください。
- **BGPの経路優先度設定を忘れること。** 両方の経路が同じプレフィックスを広報すると、意図しない経路を通るおそれがあります。

## 試験のポイント

- プロトコル、キャッシュ、固定IPの要件に応じてCloudFrontとGlobal Acceleratorを使い分けます。
- レイヤー7ルーティング、レイヤー4、固定IPに応じて適切なロードバランサーを選択します。
- 速度、コスト、構築時間、暗号化に応じてVPN、Direct Connect、およびその併用を選択します。
- プライベートなサービスアクセスにはPrivateLinkを使用します。
- ユーザー数と帯域幅の増加に合わせてスケールするよう設計します。

## まとめ

- CloudFrontはエッジロケーションからHTTPコンテンツをキャッシュおよび高速化します。
- Global AcceleratorはTCPとUDP向けに固定エニーキャストIPと高速フェイルオーバーを提供します。
- レイヤー7にはALB、レイヤー4と固定IPにはNLB、アプライアンスにはGWLBを使用します。
- Site-to-Site VPNは迅速で暗号化されています。Direct Connectはプライベートで一貫性がありますがデフォルトでは暗号化されません。
- バックアップや暗号化のためにDirect ConnectとVPNを組み合わせます。
- PrivateLinkはネットワーク全体の接続なしにサービスをプライベートに公開します。
