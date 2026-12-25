---
id: ccna-l-1.6
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.6]
lang: ja
title: "Windows、macOS、Linux におけるクライアント接続障害のトラブルシューティング（有線および無線）"
summary: "Windows、macOS、Linux で IP 設定、ゲートウェイ到達性、DNS、ワイヤレスセキュリティ設定を確認するための階層的診断手順とコマンドを学びます。"
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "Microsoft Learn, ipconfig"
    checked: 2026-11-23
    expect: ["ipconfig"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-23
    expect: ["DHCPDISCOVER"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-23
    expect: ["Address Resolution"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ヘルプデスク接続障害アラート
遠隔拠点のユーザーから「ネットワークが落ちている」と連絡が入りました。ノート PC は社内 Wi-Fi に接続済みと表示されているものの Web サイトが開けず、同じ SSID を使っている隣の席の同僚は正常に通信できています。Windows、macOS、Linux のいずれであっても、数分以内に原因が無線認証、DHCP／サブネット設定、ゲートウェイ到達性、DNS 名前解決、あるいはリモートアプリケーションのいずれにあるかを切り分ける必要があります。
:::

## ボトムアップ切り分け：次へ進む前に各レイヤを証明する

階層的なトラブルシューティングは、1 つのテストに成功するたびにその下位のレイヤすべてを無実と確定できるため、大幅な時間短縮になります。

1. **物理リンクおよび無線リンク（L1/L2）**：インターフェイスが UP であること、正しい SSID であること、WPA2/WPA3 のセキュリティ種別と暗号方式が一致していること、802.1X 証明書用に端末時刻が正しいこと。
2. **IP アドレッシング（L3 ローカル）**：有効な IPv4／IPv6 アドレス、サブネットマスク、同一サブネット内のデフォルトゲートウェイ、および DNS サーバアドレス（DHCP または静的設定）。
3. **ゲートウェイ到達性（ARP＋ローカル ICMP）**：ARP でゲートウェイの MAC アドレスが解決でき、ゲートウェイへの ping が通ること。
4. **リモート IP 到達性（L3 ルーティング）**：外部 IP（`1.1.1.1` など）への ping が成功し、ルーティングと NAT が正常に動いていること。
5. **名前解決（DNS）**：`nslookup` または `dig` でホスト名が IP アドレスへ変換できること。
6. **アプリケーション／TCP ポート（L4 から L7）**：`Test-NetConnection host -Port 443`（Windows）または `nc -vz host 443`（macOS/Linux）でサービスポートが開いていること。

```oca-walkthrough
{
  "id": "ccna-l-1-6-flow",
  "mode": "flow",
  "platform": "Cisco CCNA Client Connectivity Triage",
  "title": "Wi-Fi リンクから DNS 障害まで実際のクライアント障害を追跡する",
  "caption": "1.1.1.1 への ping 成功によって L1 から L3 の健全性を証明し、DNS を根本原因として特定する階層的診断手順。",
  "trademark": "Illustrative network troubleshooting diagram. Cisco and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "nodes": [
    { "id": "l2", "role": "レイヤ 1-2", "label": "Wi-Fi／Ethernet リンク" },
    { "id": "ip", "role": "レイヤ 3", "label": "IP＋マスク＋ゲートウェイ" },
    { "id": "gw", "role": "ローカルホップ", "label": "ARP とゲートウェイ Ping" },
    { "id": "dns", "role": "名前解決サービス", "label": "DNS 照会 (UDP/53)" }
  ],
  "edges": [
    { "from": "l2", "to": "ip", "label": "DHCP リース" },
    { "from": "ip", "to": "gw", "label": "10.20.8.1" },
    { "from": "gw", "to": "dns", "label": "10.20.30.53" }
  ],
  "steps": [
    {
      "label": "1. リンクと DHCP リースを確認",
      "note": "ipconfig /all が 10.20.8.77 / 255.255.255.0 とゲートウェイ 10.20.8.1 を示しています。169.254.x.x APIPA アドレスではないため、Wi-Fi 接続と DHCP は成功しています。",
      "activeNodes": ["l2", "ip"],
      "activeEdge": "l2->ip",
      "states": { "l2": "Wi-Fi UP", "ip": "10.20.8.77/24" },
      "badge": "DHCP リース有効 -> 無線・ケーブル確認はスキップ"
    },
    {
      "label": "2. ゲートウェイと外部 IP を確認",
      "note": "ping 10.20.8.1（3 ms）と ping 1.1.1.1（18 ms）の両方が応答しており、ARP、デフォルトルート、上流ルーティングはすべて正常です。",
      "activeNodes": ["ip", "gw"],
      "activeEdge": "ip->gw",
      "states": { "gw": "Reply 3 ms" },
      "badge": "L1 から L3 までエンドツーエンドで確認完了"
    },
    {
      "label": "3. DNS サーバのタイムアウトを切り分け",
      "note": "nslookup www.example.com は 10.20.30.53 に対してタイムアウトしますが、セカンダリサーバ 10.20.30.54 を直接指定すると即座に応答します。",
      "activeNodes": ["gw", "dns"],
      "activeEdge": "gw->dns",
      "states": { "dns": "10.20.30.53 TIMEOUT" },
      "badge": "根本原因確定：プライマリ DNS サーバ到達不可"
    }
  ]
}
```

## クロスプラットフォームコマンド対応表（Windows、macOS、Linux）

| 診断作業 | Windows | macOS | Linux |
|---|---|---|---|
| IP 設定を表示する | `ipconfig /all` | `ifconfig` または `networksetup -getinfo Wi-Fi` | `ip address` または `nmcli device show` |
| DHCP リースを更新する | `ipconfig /release` のあと `ipconfig /renew` | `sudo ipconfig set en0 DHCP` | `sudo dhclient -r && sudo dhclient` または NetworkManager 再起動 |
| ルーティングテーブルを表示する | `route print` | `netstat -rn` | `ip route` |
| DNS サーバを確認する | `ipconfig /all` | `scutil --dns` | `resolvectl status` または `cat /etc/resolv.conf` |
| DNS 名を照会する | `nslookup name` | `dig name` または `nslookup name` | `dig name` または `host name` |
| 経路ホップを追跡する | `tracert` | `traceroute` | `traceroute` または `tracepath` |
| ARP キャッシュを確認する | `arp -a` | `arp -a` | `ip neighbor` |
| Wi-Fi リンク状態を確認する | `netsh wlan show interfaces` | `wdutil info` | `iw dev wlan0 link` または `nmcli device wifi` |

### 症状の正確な読み解き

| 観測された手がかり | 最も可能性の高い障害 |
|---|---|
| IPv4 が `169.254.x.x`（またはリンクローカル `fe80::` のみ） | DHCP 検出失敗または Router Advertisement 不在 |
| IP は有効だがデフォルトゲートウェイが欠落 | DHCP Option 3 の欠落または静的設定の入力漏れ |
| ゲートウェイがホストのサブネット外にある | サブネットマスク誤りまたはゲートウェイ IP 誤り |
| ゲートウェイへの ping が失敗 | L2 障害：誤った VLAN、ケーブル不良、ポート停止、または ARP 異常 |
| `ping 1.1.1.1` は通るのにドメイン名が失敗 | DNS サーバ誤設定または DNS サーバ到達不可 |
| DNS は解決するのに HTTPS が失敗 | ファイアウォールルール、プロキシ設定、VPN スプリットトンネル、またはアプリ停止 |

### クライアント無線プロファイル、証明書時刻ずれ、VPN 干渉の点検

隣の席の同僚は正常なのに**特定の 1 台だけ**通信できないヘルプデスクチケットでは、スイッチや AP ではなくホスト側のプロファイルやトンネル状態が原因であるケースが多く見られます。
- **802.1X 証明書の時刻ずれ**：EAP-TLS と PEAP は X.509 証明書の `Not Before`／`Not After` タイムスタンプを検証します。CMOS 時刻が `2020` 年へ戻ってしまったノート PC は、`2026` 年の正規 RADIUS 証明書を即座に拒否してアソシエートできなくなります。
- **キャッシュされた WPA2 対 WPA3 プロファイルの競合**：SSID が WPA2-Personal から WPA3-SAE や 802.1X へアップグレードされた後、Windows や macOS が旧暗号方式の保存済みプロファイルに固執し、ユーザーが**ネットワークの削除（Forget Network）**を実行して再接続するまで繋がらないことがあります。
- **クライアント VPN、スプリットトンネル DNS、企業プロキシ**：`ping 10.20.8.1` と `ping 1.1.1.1` が成功するのに社内イントラネットがタイムアウトする（または外部サイトの名前解決だけ失敗する）場合は、`route print`／`ip route` や `scutil --dns`／`resolvectl status` を確認し、VPN トンネルインターフェイスがデフォルトゲートウェイを上書きしたり、到達不能な社内リゾルバへクエリを強制したりしていないか点検してください。

## サブネットとゲートウェイ整合性の検証（インタラクティブラボ）

ルータやスイッチを疑う前に、ホスト自身の IP アドレスとデフォルトゲートウェイが本当に同じサブネット内にあるかを確かめましょう。`10.20.8.77/26` を設定されたクライアントについて計算を完了してください。

```oca-lab
{
  "id": "ccna-l-1-6-subnet",
  "type": "subnet",
  "title": "クライアントのゲートウェイが /26 サブネット内にあるかを確認する",
  "prompt": "あるワークステーションに 10.20.8.77/26 とデフォルトゲートウェイ 10.20.8.1 が静的に設定されています。サブネット境界を計算し、なぜゲートウェイへ到達できないのかを証明してください。",
  "trademark": "Illustrative IPv4 subnetting drill. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "cidr": "10.20.8.77/26",
  "questions": [
    { "field": "mask", "label": "サブネットマスク（ドット区切り 10 進）", "answer": "255.255.255.192", "explain": "/26 は第 4 オクテットで 2 ビットを使用するため（128 + 64 = 192）、ブロックサイズは 64 になります。" },
    { "field": "network", "label": "ネットワークアドレス", "answer": "10.20.8.64", "explain": "77 は 2 番目の /26 ブロック（64 から 127）に含まれるため、ネットワーク ID は 10.20.8.64 です。" },
    { "field": "broadcast", "label": "ブロードキャストアドレス", "answer": "10.20.8.127", "explain": "64 + 63 = 127 がブロードキャストアドレスであり、利用可能ホストは .65 から .126 までです。" },
    { "field": "same", "label": "10.20.8.1 はこのサブネット内ですか？ (yes/no)", "answer": "no", "explain": "10.20.8.1 は 10.20.8.0/26 に属し、10.20.8.64/26 の外側にあるため、ホストはゲートウェイを ARP で解決できません。" }
  ]
}
```

## 各 OS での実際のコマンド出力とスイッチ側検証

プライマリ DNS サーバが故障している Windows ワークステーションの出力例：

```text
C:\> ipconfig /all
   IPv4 Address . . . . . . : 10.20.8.77(Preferred)
   Subnet Mask  . . . . . . : 255.255.255.0
   Default Gateway  . . . . : 10.20.8.1
   DNS Servers  . . . . . . : 10.20.30.53

C:\> ping 1.1.1.1
Reply from 1.1.1.1: bytes=32 time=18ms TTL=57

C:\> nslookup www.example.com 10.20.30.54
Name:    www.example.com
Address: 93.184.216.34
```

Linux および macOS では、OS 標準コマンドでインターフェイス、経路、リゾルバを確認します。

```bash
ip -brief address
ip route
resolvectl status wlan0 | grep 'DNS Servers'
dig +short www.example.com @10.20.30.54
```

有線クライアントがゲートウェイへまったく ping できない場合は、アクセススイッチのポート、MAC テーブル、DHCP スヌーピングバインディングを確認してください。

```text
SW1# show interfaces status | include Gi1/0/8
Gi1/0/8   user-205    connected    20         a-full a-1000 10/100/1000BaseTX
SW1# show mac address-table interface Gi1/0/8
SW1# show ip dhcp snooping binding
```

MAC テーブルが空であればケーブル、NIC、またはポート状態の問題であり、想定外の VLAN に MAC が学習されていればアクセス VLAN の設定誤りを示します。

### 証拠保全と試験選択肢の見極め

遠隔ユーザーから「インターネットが壊れた」と報告を受けた際は、`ipconfig /release` や NetworkManager 再起動といった破壊的リセットを行う**前に**必ず現在の設定状態を保全してください。
1. Windows では `ipconfig /all`、macOS では `ifconfig`＋`scutil --dns`、Linux では `ip -brief address`＋`ip route`＋`resolvectl status` を実行し、現在の IP、マスク、ゲートウェイ、DNS サーバを記録します。
2. ping ラダーを厳密にボトムアップで辿ります：ループバック -> 自 NIC IP -> デフォルトゲートウェイ（`10.20.8.1`） -> 外部 IP（`1.1.1.1`） -> DNS 名前解決（`nslookup`/`dig`） -> TCP ポート疎通（`Test-NetConnection -Port 443` または `nc -vz`）。
3. CCNA のシナリオ問題では症状を正確に結び付けてください：**`169.254.x.x`** ＝ L2 接続後の DHCP 失敗、**サブネット整合があるのにゲートウェイ ping 失敗** ＝ `arp -a`/`ip neighbor`、アクセス VLAN（`show interfaces status`）、ケーブルを確認、**外部 IP ping 成功でホスト名解決失敗** ＝ DNS サーバ到達不可または誤設定、**DNS 解決成功でブラウザ停止** ＝ ファイアウォール ACL、プロキシ、または TCP 443 遮断。Linux／macOS では上流ルーティングチームへエスカレーションする前に **`ip neighbor`** と **`arp -a`** でローカルゲートウェイの L2 MAC 解決を確かめ、無線チャネル・帯域・暗号方式の一致は **`netsh wlan show interfaces`**（Windows）、**`wdutil info`**（macOS）、**`iw dev wlan0 link`**（Linux）で証明します。

:::predict 確認前の予測：社内 Wi-Fi でユーザーが IP `169.254.44.12` を取得しました。どのレイヤが失敗したのでしょうか？
無線リンクのアソシエーション成功後に **DHCP が失敗**しました。ホストがリンクローカル APIPA アドレス（`169.254.0.0/16`）を持っているということは Wi-Fi 接続自体は成功しているため、WLAN／スイッチポートの VLAN マッピング、DHCP リレー（`ip helper-address`）、または DHCP プール枯渇を確認してください。
:::

:::warning 時間を浪費するトラブルシューティング習慣
- **ブラウザから調査を始める**：ブラウザのエラー画面は DNS、ルーティング、Wi-Fi のどれが壊れたかを隠してしまいます。まず IP 到達性を確認してください。
- **現在のリースを確認する前に `ipconfig /release` を実行する**：更新前に現在の IP、マスク、ゲートウェイ、DNS を控えて証拠を残してください。
- **クライアント VPN やプロキシを見落とす**：ローカル Wi-Fi が正常でも、フルトンネル VPN がデフォルトルートと DNS サーバを上書きすることがあります。
- **すでに有効な IP を持っているのに Wi-Fi 電波のせいにする**：DHCP リースを受け取れている時点で L1/L2 の無線アソシエーションと認証は成功しています。
- **無線クライアント側のセキュリティ不一致を忘れる**：大文字小文字を区別する SSID、WPA2 対 WPA3 の保存プロファイル競合、6 GHz 非対応端末、時刻ずれもエンタープライズ Wi-Fi 接続を阻みます。
:::

:::exam-lens CCNA 200-301 試験範囲 ccna2-1.6 評価基準
- ボトムアップ手順で次に打つべき診断コマンドを選び、`ipconfig /all`、`ip address`、`ip route`、`nslookup`/`dig`、`arp -a`/`ip neighbor` の出力を解釈する。
- APIPA（`169.254.x.x`）、デフォルトゲートウェイ欠落、サブネット／ゲートウェイマスク不一致、DNS 単独障害を即座に見抜く。
- Windows、macOS、Linux 間で同等の診断コマンドを対応付ける。
- 無線クライアント側のパラメータ不一致（SSID、WPA2/WPA3 暗号方式、証明書時刻ずれ、保存プロファイル競合）を特定する。
:::
