---
id: ccnaauto-l-6.2
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-6.6
- ccnaauto-6.7
- ccnaauto-6.8
- ccnaauto-6.9
title: ネットワークサービスとアプリケーションの接続障害を診断する
summary: DHCP、DNS、NAT、SNMP、NTPの役割を確認し、ポートやプロキシ、VPNの設定が通信に及ぼす影響を調べます。
scenario: A containerized automation service resolves its API hostname but times out during a change window. Operators have a firewall policy,
  NAT boundary, corporate proxy, and remote-access VPN in the path.
sources:
- url: https://www.cisco.com/c/en/us/td/docs/security/firepower/70/configuration/guide/fpmc-config-guide-v70/security_internet_access_and_communication_ports.pdf
  title: Security, Internet Access, and Communication Ports, Cisco
  checked: 2026-12-19
  expect:
  - Synchronize time
  - Allow access to MIBs via SNMP polling
- url: https://www.cisco.com/site/us/en/learn/topics/computing/what-is-edge-computing.html
  title: What Is Edge Computing? Cisco
  checked: 2026-12-19
  expect:
  - bandwidth and latency
  - reducing the volume of data
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
origin: ai-draft
status: draft
---
:::brief シナリオ
Container化した自動化serviceがAPI hostnameを解決できますが、変更window中にtimeoutします。経路にfirewall policy、NAT境界、企業proxy、remote access VPNがあります。
:::

## 知っておくこと
### 一般的なnetwork serviceがapplication動作を支える
DHCPはclientへIP address、prefix、gateway、DNS serverなどの設定を提供します。想定外leaseを得ると誤subnetやresolverを使う場合があります。lease、relay経路、address pool、option値を確認します。DHCPは一般にUDP 67と68を使いますが、relay動作とpolicyはnetwork設計に合わせます。

DNSはnameをrecordへ解決します。lookup成功はDNS応答を得た証拠であり、service到達性や応答の正しさは保証しません。A/AAAA結果、resolver、search suffix、TTL、split DNSを確認します。古いrecordが旧controllerを指す場合があります。proxyが独自に名前解決することもあるため、client側とproxy側を比較します。

NATはnetwork境界でIP addressやportを変換します。address再利用や内部address秘匿に役立ちますが、remote systemに見えるsourceを変えます。return trafficが正しいflowに対応し、security policyが変換前または後のaddressを意図どおり使うか確認します。NATはapplication認可ではありません。名前解決とroutingが成功してもtranslationやstate entry不足で失敗することがあります。

SNMPはmonitoringと管理情報交換に使います。pollingは一般にUDP 161、trapはUDP 162です。community stringまたは資格情報、送信元、viewを制限します。device対応のsecure versionと設定を優先します。NTPは一般にUDP 123でclockを同期します。時刻誤りは証明書検証、log相関、token有効性、schedule jobに影響します。到達性と時刻ずれの両方を確認します。

### よく使うtransport portを文脈で認識する
Portはtransport endpointを識別するだけで、application動作を保証しません。TCP 22は一般にSSH、TCP/UDP 53はDNS、UDP 67/68はDHCP、TCP 80はHTTP、UDP 123はNTP、UDP 161/162はSNMP poll/trap、TCP 443はHTTPSです。製品固有APIは別portを使う場合があります。serviceを非既定portに設定でき、port番号だけではlistener processを特定できません。

接続失敗ではsource/destination address、transport protocol、destination port、方向、policy適用機器を特定します。service listener、host firewall、network firewall、return pathを調べます。DNS解決とTCP/TLS確立を別々に示す接続試験を使います。ICMP ping失敗だけでapplication port遮断とは限りません。ICMPが別にfilterされる場合があります。

| Service | 一般的なportとtransport | 診断上の意味 |
| --- | --- | --- |
| SSH | TCP 22 | 有効時の安全な遠隔管理 |
| DNS | TCP/UDP 53 | 名前照会や大きなdata、zone transfer |
| DHCP | UDP 67/68 | address設定とclient-server交換 |
| HTTP | TCP 80 | TLSなしのweb通信 |
| NTP | UDP 123 | clock同期 |
| SNMP | UDP 161 poll、UDP 162 trap | 管理情報と通知 |
| HTTPS | TCP 443 | TLS保護web/API通信 |

これは一般値であり、全環境に使うfirewall ruleではありません。正確なAPI、方向、sourceは製品文書で確認します。必要flowだけ許可します。controllerから管理deviceへの接続と、自動化hostからcontrollerへのHTTPS開始では必要方向が異なります。

### NAT、blocked port、proxy、VPNを順序立てて診断する
Application hostから始めます。process稼働、宛先hostnameとport、deployment設計に合うproxy環境変数を確認します。このhostにproxyを使うかbypassするか調べます。HTTP libraryは環境proxy variableを自動的に使う場合があります。proxyは別認証を求め、宛先を制限し、TLSを終端することがあります。

process環境から名前解決を確認します。containerはhostと異なるDNS resolverを使う場合があります。route tableと接続に選ばれたsource addressを見ます。NATでは境界のtranslationとsession stateを調べます。remote serviceが許可済みsourceを認識するか確認します。stateful firewallでは往復が同じ許可flowの一部か確認します。

VPNはtunnelとrouting policyを追加します。full tunnelでは全traffic、split tunnelでは選択prefixだけをVPN経由にします。controller subnetが含まれるか、local/remote prefixが重複するか、VPNからDNSが配布されるか確認します。VPN接続成功でも特定routeやpolicyが誤っている場合があります。tunnel内API通信がsecurity postureで遮断されていないか確認します。

TLS errorはnetwork到達後、application要求が信頼される前に起きます。証明書名、trust chain、有効期限、system timeを確認します。TLS検査する企業proxyはenterprise CA証明書を提示する場合があります。検証無効化でなく承認済みtrust chainを設定します。peer identityを検証できない接続に資格情報を送らないでください。

### Network制約がapplication動作を形作る
Latencyは同期API call時間とpoll間隔に影響します。高遅延WAN越しserviceには長めのread timeoutと非同期task処理が必要な場合があります。Bandwidth制限はpayload size、並行数、bulk転送に影響します。対応していれば必要fieldだけ要求し、同じinventoryを繰り返し送らないでください。

Lossや断続接続はretry、重複write、結果不明を起こします。過渡失敗では上限付きbackoffを使います。write再送前に冪等性を確認します。server適用後にtimeoutする場合もあるため、task IDやrequest IDを記録し、再送前に状態を照会します。

Network MTUは大きなpacketやtunnelに影響します。TCP接続は確立しても、path MTU discoveryやfragmentationがblockされ、大きなpayloadで停止することがあります。小さな例と代表payloadを試します。短い応答のAPIが巨大inventory pageで失敗する場合もあります。文書化paginationを使いpayloadを制限します。

開発とproductionではDNS、proxy、NAT、VPN、firewall policyが異なる場合があります。local試験だけでは本番経路の根拠になりません。resolver、解決address、proxy選択、source interface、destination port、TLS結果、request IDなど安全な接続情報を記録します。tokenや機密request bodyは含めません。

### 失敗層で診断する
DNS失敗ならresolverとrecordを調べます。DNS成功後にTCP接続できないならroute、listener、firewall、NAT、proxy、VPN経路を調べます。TCP接続後のTLS失敗なら証明書trust、hostname、protocol、時刻を確認します。TLS成功後にHTTP errorならAPI認証、認可、rate制限、要求契約を調べます。HTTP成功後にdataが想定外ならresponse schema、filter、scope、paginationを調べます。

この層別方法で無関係な変更を防ぎます。token更新でroute欠落は直りません。firewall port開放で資格情報期限切れは直りません。timeout延長で誤DNSは直りません。根拠に基づき一層だけ変更して同じ操作を再試験します。

## 実務での手順
timeoutするcontainer内からhostnameを解決し、proxy環境を確認します。文書化controller portへのTCP接続を試し、TLSとsystem timeを検証します。container routeとsource addressを確認し、実際のegress経路にfirewall policyを照合します。proxy必須ならAPI hostを許可し期待証明書chainを通すか確認します。HTTP要求がAPIまで届いた後でtoken権限やschemaを調べます。

:::warning よくある誤り
- DNS成功をservice port到達の証明にする。
- すべての製品と展開で標準portが使われると思う。
- containerやservice manager内のproxy variableを無視する。
- proxy証明書問題の回避にTLS検証を無効化する。
- 外向きrouteだけ調べ、return routeやNAT stateを見ない。
- VPN tunnel接続で全remote prefixへ届くと考える。
- 完了確認せずtimeoutしたwriteを再試行する。
- 失敗network層の特定よりtimeoutや並行数を増やす。
:::

:::exam-lens 試験で確認すること
- DHCP、DNS、NAT、SNMP、NTP機能と一般transportを説明する。
- 一般portを認識しつつ製品固有要件を確認する。
- NAT、firewall、proxy、VPN越しの接続を診断する。
- Latency、bandwidth、loss、MTUとapplication動作を関連付ける。
- DNS、transport、TLS、HTTP、response schemaの失敗を分ける。
:::

:::predict コンテナは api.example.test を 192.0.2.44 に名前解決し、TLS ハンドシェイクも完了しますが、POST リクエストは 30 秒後にタイムアウトします。プロキシのアクセスログには POST と 31 秒後の 504 が記録されています。同じコンテナから API 状態エンドポイントへはすぐに応答があります。アプリケーション チームは DNS を疑い、ネットワーク チームはポート遮断を疑っています。運用担当者は次に何を調べるべきですか？
状態確認リクエストの成功と記録された POST から、DNS 解決、TCP 接続、TLS、プロキシ転送は確認できています。プロキシのタイムアウト後に返る 504 は、API 処理の遅延、上流依存先、またはリクエスト固有のペイロード経路を示唆します。リクエスト ID を API ログと照合し、再試行前にタイムアウトした書き込みが完了していないか確認します。証拠なしに DNS を変更したり、別のポートを開いたりしないでください。
:::

## まとめ
- Network serviceはaddress、name、translation、monitoring、時刻を提供します。
- Portは一般既定値であり、protocol、方向、製品資料を確認します。
- Application環境からproxy、NAT、firewall、VPN経路を追います。
- 遅延とlossはtimeout、retry、polling、payload設計に影響します。
- 資格情報やapplication logicを変える前に失敗層を特定します。
