---
id: netp-l-5.5
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.5]
lang: ja
title: "ネットワークトラブルシューティングのツールとコマンド"
summary: "問題ごとに適切なツールを選ぶ方法：ping、traceroute、nslookupとdig、ipconfigとip、arp、netstatとss、tcpdumpとWireshark、nmap、iperf、Wi-Fiアナライザー、ケーブルおよびスペクトラムツール、機器のshowコマンドを解説します。"
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
    title: "ping (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ping"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/tracert
    title: "tracert (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["tracert"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/netstat
    title: "netstat (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["netstat"]
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip(8), Linux manual page"
    checked: 2026-11-24
    expect: ["ip"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "ss(8), Linux manual page"
    checked: 2026-11-24
    expect: ["socket"]
  - url: https://man7.org/linux/man-pages/man8/traceroute.8.html
    title: "traceroute(8), Linux manual page"
    checked: 2026-11-24
    expect: ["traceroute"]
  - url: https://learn.microsoft.com/en-us/powershell/module/nettcpip/test-netconnection?view=windowsserver2025-ps
    title: "Test-NetConnection (NetTCPIP) (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["TcpTestSucceeded"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 断続的パケットロスでホップごとのCLI検証が必要になる
新しい若手ネットワーク技術者がマネージドサービスプロバイダー（MSP）に入社しました。最初の週に、「サーバーが遅い」「パートナー拠点に到達できない」「新しいファイアウォールでポート443は開いているか」「倉庫でWi-Fiが切れる」といったチケットを受け取りました。彼女はコマンドの名前は知っていますが、どれがどの疑問に答えるのか分かりません。メンターは彼女に1つのルールを教えました。まず確認したい疑問を言語化し、その疑問にピンポイントで答えるツールを選ぶことです。このレッスンはそのツールキットを扱います。
:::

## ping、traceroute、dig、arp、ss、tcpdump、nmapを使い分ける

### コマンドラインツール

| 確認したい疑問 | Windows | Linux / macOS |
|---|---|---|
| 自分のIPアドレス、マスク、ゲートウェイ、DNSは？ | `ipconfig /all` | `ip addr`、`ip route`、`resolvectl status`（古い環境では`ifconfig`） |
| そのホストに到達できるか？ | `ping` | `ping` |
| パケットはどの経路を通り、どこで止まるか？ | `tracert`、`pathping`（ホップごとの損失率も表示） | `traceroute`、`mtr` |
| 名前解決できるか、どのIPになるか？ | `nslookup` | `dig`、`nslookup`、`host` |
| 同じセグメント上のそのIPのMACアドレスは？ | `arp -a` | `ip neigh` |
| このホストが持つ接続と待ち受けポートは？ | `netstat -ano` | `ss -tulpn`、`netstat` |
| リモートホストのTCPポートは開いているか？ | `Test-NetConnection host -Port 443` | `nc -zv host 443`、`nmap -p 443 host` |
| ホスト名とMACアドレスは？ | `hostname`、`getmac` | `hostname`、`ip link` |
| DHCPの解放・更新、DNSキャッシュのクリア | `ipconfig /release`、`/renew`、`/flushdns` | `dhclient`、`resolvectl flush-caches` |

### 分析および検出ツール

- **プロトコルアナライザー**（Wireshark、tcpdump）はパケットをキャプチャしてデコードし、TCPハンドシェイク、再送、DNS応答、TLSエラーなどを確認します。`tcp.analysis.retransmission`や`dns`などのディスプレイフィルターを使用します。
- **ポートスキャナー**（nmap）は開いているポートとサービスを発見します。スキャンを許可されたシステムに対してのみ使用してください。
- **スループット測定ツール**（iperf3）は2つのエンドポイント間の実効帯域を測定します。
- **Wi-Fiアナライザー**はSSID、チャネル、信号強度、干渉を表示し、**スペクトラムアナライザー**はWi-Fi以外の電波干渉を表示します。
- **帯域幅スピードテスター**はインターネットのスループットを測定しますが、結果はテストサーバーに依存します。
- **NetFlow/IPFIXコレクター**、**SNMPモニター**、**syslogサーバー**は履歴の確認に使用します（監視のレッスンも参照してください）。

### ハードウェアツール

ケーブルテスターおよびサーティファイア、トーンジェネレーターとプローブ、TDRおよびOTDR、光パワーメーター、光ファイバー検査スコープ、ループバックプラグ、マルチメーター、および修復用の圧着工具やパンチダウンツールがあります（ケーブル配線のレッスンも参照してください）。

### ネットワーク機器のコマンド

ほとんどのスイッチやルーターには類似の「show」コマンドがあります。名称はベンダーによって異なりますが、Cisco系CLIでよく使われるコマンドは次のとおりです。

| コマンド | 表示内容 |
|---|---|
| `show interfaces` / `show interfaces status` | リンク状態、速度、デュプレックス、エラー |
| `show ip interface brief` | インターフェースのアドレスとup/down状態 |
| `show mac address-table` | どのMACアドレスがどのポートにあるか |
| `show vlan brief`、`show interfaces trunk` | VLAN所属とトランク状態 |
| `show ip route` | ルーティングテーブル |
| `show arp` | IPとMACの対応表 |
| `show cdp neighbors` / `show lldp neighbors` | 直接接続されている隣接機器 |
| `show spanning-tree` | ルートブリッジ、ポートの役割と状態 |
| `show logging` | 最近のイベント |
| `show power inline` | PoEの状態 |
| `show running-config` | 現在の動作設定 |

**LLDP**（IEEE 802.1AB）と**CDP**（Cisco）を使うと、機器が自身の名前、ポート、機能を隣接機器へ通知するため、ケーブルの接続先を特定するのに役立ちます。

### 習慣として身につけること

よく使うコマンドと健全なネットワークでの出力例を自分用のリストとして保管しておきましょう。自分のネットワークにおける正常な`traceroute`、`show interfaces`、または`ss`の出力がどう見えるかを知っていれば、インシデント発生時に異常な1行を素早く見抜けます。

```oca-lab
{
  "id": "netp-l-5-5-tools-terminal",
  "type": "terminal",
  "title": "複数レイヤーのCLI診断を実行する",
  "prompt": "ARP近隣キャッシュ、待ち受け中のソケット、DNS応答を確認します。出力はシミュレーションであり、設定変更もDNS照会も行いません。",
  "trademark": "CompTIA Network+（N10-009）試験のトピックに沿ったブラウザー内シミュレーションラボです。CompTIAおよびNetwork+はCompTIA, Inc.の登録商標です。OpenCert AcademyはCompTIAと提携していません。",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "arp",
      "prompt": "eth0上のレイヤー2 IPからMACへの近隣情報を表示する。",
      "hint": "ip neigh show dev eth0",
      "accept": [
        "^ip\\s+neigh\\s+show\\s+dev\\s+eth0\\s*$"
      ],
      "output": "192.0.2.1 dev eth0 lladdr 00:1a:2b:3c:4d:5e REACHABLE"
    },
    {
      "id": "ss",
      "prompt": "待ち受け中のTCPとUDPソケットを数値ポートで一覧表示する。",
      "hint": "ss -tuln",
      "accept": [
        "^ss\\s+-tuln\\s*$"
      ],
      "output": "Netid State  Recv-Q Send-Q Local Address:Port Peer Address:Port\\nudp   UNCONN 0      0      0.0.0.0:68       0.0.0.0:*\\ntcp   LISTEN 0      128    0.0.0.0:22       0.0.0.0:*\\ntcp   LISTEN 0      128    0.0.0.0:443      0.0.0.0:*"
    },
    {
      "id": "dig",
      "prompt": "app.example.comのAレコードを照会し、応答だけを表示する。",
      "hint": "dig app.example.com A +noall +answer",
      "accept": [
        "^dig\\s+app\\.example\\.com\\s+A\\s+\\+noall\\s+\\+answer\\s*$"
      ],
      "output": "app.example.com. 300 IN A 203.0.113.25"
    }
  ],
  "hostTitle": "netops@diag-lab:~ - bash (SSH)",
  "promptText": "[netops@diag-lab ~]$",
  "envBadge": "RHEL 9 | simulated read-only CLI"
}
```

## Interpret CLI outputs accurately during active incidents

The junior technician's first tickets, solved with the right tool:

1. **"Can't reach the partner site"**:

```
C:\> tracert -d 198.51.100.20
  1    1 ms  10.0.0.1
  2    9 ms  203.0.113.1
  3   10 ms  192.0.2.45
  4    *        *        *     Request timed out.
```

The path stops after the provider's router. `pathping` confirms 100 percent loss at hop 4. She opens a ticket with the provider, with the traceroute attached.

2. **"Is port 443 open on the new firewall?"**:

```
PS> Test-NetConnection portal.example.com -Port 443
TcpTestSucceeded : True
```

コマンド1つで完了し、推測の余地はありません。

3. **「サーバーが遅い」**：Linuxサーバー上で`ss -tn state established | wc -l`を実行すると4,800件の接続があり、`ss -tnp`を見るとそのほとんどが1つのクライアントIPからのものでした。Wiresharkでキャプチャすると、そのクライアントが失敗したAPI呼び出しを短い間隔で延々と再試行していることが判明します。アプリケーションチームがクライアントを修正します。
4. **「倉庫でWi-Fiが切れる」**：Wi-Fiアナライザーで棚の近くが-80 dBmであり、隣接事業者のAPが同じチャネルを使っていることを確認します。スクリーンショットを添えて無線チームへ引き継ぎます。
5. **「ラベルプリンターはどのポートにつながっているか」**：プリンターの設定ページからMACアドレスを確認し、`show mac address-table address 0011.2233.4455`で`Gi1/0/17`を特定し、`show lldp neighbors`でアップリンク経路を確認します。

後続ホップが正常なら途中のICMP応答レート制限の可能性も確認してください。

Webポータルを利用できないというWindowsのチケットでは、影響を受けている端末から宛先とTCPポートを指定して確認します。

```
PS C:\> Test-NetConnection portal.example.com -Port 443
ComputerName     : portal.example.com
RemoteAddress    : 203.0.113.25
RemotePort       : 443
TcpTestSucceeded : False
```

これはシミュレーション例です。`TcpTestSucceeded : False` は、その送信元からその時刻にTCP接続が完了しなかったことを示しますが、ファイアウォールが原因だとは特定できません。名前解決、経路、選択された送信元インターフェース、待ち受けサービス、各境界のポリシーを確認します。DNSの応答がアプリケーションチームの想定と異なる場合は、まずDNSを解決します。DNSが正しくても経路がバックアップVPNを通る場合は、正常な端末と比較し、ファイアウォールチームへログ確認を依頼する前に送信元アドレスを記録します。ポートテストが成功してもTCPハンドシェイクが完了しただけで、TLS、認証、Webアプリの健全性までは証明しません。ハンドシェイクが成功してもポータルが失敗する場合は、承認済みのブラウザーまたはアプリケーションヘルスチェックを使い、状態と時刻をチケットに保存します。

スイッチを確認する場合も、承認された作業範囲で変更前の状態を記録します。デバイスのプロンプトと権限レベルを記録し、該当する読み取り専用の `show interfaces status` と `show logging` を実行して、関連行を変更チケットへ貼り付けます。Linuxの `ss -tuln` は待ち受け中のソケットを表示しますが、リモートファイアウォールが接続を許可している証明にはなりません。`ip neigh` が示すのは同じリンク上の近隣情報です。`dig app.example.com A` はAレコードを照会し、`dig app.example.com AAAA` はIPv6アドレスを照会します。DNSの応答が正しくても、サービスへの到達性までは証明されません。各ツールが示す範囲を超えて証拠を解釈しないことが大切です。

:::predict インターフェース上で生パケットをキャプチャしヘッダー解析するツールはどれですか。
`tcpdump` で生パケットを収集し、ヘッダー、フラグ、再送を確認します。
:::

:::warning tracerouteの1ホップICMPタイムアウトだけでパケットロスと断定しない
- **pingだけをテストに使うこと。** アプリケーション通信とは異なりICMPだけが遮断または許可されている場合があります。実際のポートをテストしてください。
- **tracerouteのタイムアウトをすべて障害と解釈すること。** 一部のルーターはtracerouteのプローブに応答しないだけで、通常のトラフィックは転送しています。本当に経路がどこで止まっているかを見極めてください。
- **許可なくスキャンすること。** ポートスキャンは社内規定や法律に違反する可能性があります。事前に承認を得てください。
- **誤ったインターフェース、またはSPANなしでキャプチャすること。** トラフィックの一部しか見えなくなります。
- **ランダムなサーバーへのスピードテスト。** 結果は変動します。実測値を得るには管理下の2拠点間でiperf3を使用してください。
- **出力結果を保存しないこと。** コマンド出力はチケットに貼り付けてください。それが証拠になります。
- **誤った機器上でコマンドを実行すること。** 忙しいインシデント対応中は別のSSHウィンドウに誤入力しがちです。すべての機器に分かりやすいホスト名とプロンプトを設定し、カウンターのクリアやインターフェースのシャットダウンなど状態を変える操作の前には必ずプロンプトを確認してください。
:::

:::exam-lens 診断コマンドをOSI層と症状証拠へ対応付ける
- 疑問に対して適切なコマンドを選べること：`ipconfig`または`ip`、`ping`、`tracert`または`traceroute`、`pathping`または`mtr`、`nslookup`または`dig`、`arp`、`netstat`または`ss`。
- 分析ツールを選択できること：プロトコルアナライザー、ポートスキャナー、iperf、Wi-Fiアナライザー、スペクトラムアナライザー。
- 一般的な機器のshowコマンドと、LLDPおよびCDPで何が分かるかを知っていること。
- 物理的な問題に対して適切なハードウェアツールを対応付けられること。

主なポイント:

- まず確認したい疑問を明確にし、それに答えるツールを選びます。
- アドレス確認は`ipconfig`または`ip`、疎通は`ping`、経路は`traceroute`、名前解決は`nslookup`または`dig`を使います。
- 接続とポートの確認には`netstat`または`ss`、`Test-NetConnection`、`nc`、`nmap`を使います。
- パケットキャプチャは回線上で実際に何が起きているかを示します。
- 機器のshowコマンドとLLDPまたはCDPは、ポート、VLAN、ルート、隣接機器を明らかにします。
- 次に作業を引き継ぐ人のための証拠となるため、コマンド出力をチケットに貼り付けておきます。
:::
