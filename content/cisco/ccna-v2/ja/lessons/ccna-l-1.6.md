---
id: ccna-l-1.6
exam: ccna-v2
lang: ja
title: "Windows、macOS、Linux でのクライアント接続のトラブルシューティング (有線と無線)"
summary: "IP 設定、ゲートウェイへの到達性、DNS、無線のセキュリティ設定を確認するための、階層化された方法と、Windows、macOS、Linux でのコマンドを説明します。"
---

## シナリオ

ユーザーからヘルプデスクに電話があります。「ネットワークが落ちています。」ノート PC は Wi-Fi に接続済みと表示されていて、ブラウザはページが見つからないと表示します。同じ SSID に接続している同僚は問題ありません。数分以内に、障害が無線リンク、IP 設定、ゲートウェイ、DNS、アプリケーションのどれにあるかを判断する必要があります。ユーザーは Windows、macOS、Linux のいずれかを使っている可能性があるため、3 つすべてのコマンドが必要です。

## 押さえておくべきこと

### 階層を順に確認する

一番下から始めて、最初に失敗したものでやめてください。

1. **リンク**: インターフェイスは起動していて接続されているか。正しい SSID とセキュリティで接続されているか。
2. **IP 設定**: アドレス、マスク、ゲートウェイ、DNS。DHCP から取得したものか、静的なものか。
3. **ローカルネットワーク**: ホストはゲートウェイに到達できるか。ARP でゲートウェイが解決されるか。
4. **リモートネットワーク**: インターネット上のアドレスに IP で到達できるか。
5. **名前解決**: 名前が解決されるか。
6. **アプリケーション**: 特定のサービスが応答するか。

順序の目的は、各ステップが、その下のステップを証明することです。IP での ping は通るのに名前が解決されない場合は、DNS の障害です。無線の作業をいくら行っても直りません。

### コマンドの対応表

| 作業 | Windows | macOS | Linux |
|---|---|---|---|
| IP 設定を表示 | `ipconfig /all` | `ifconfig` または `networksetup -getinfo Wi-Fi` | `ip address` または `nmcli device show` |
| DHCP を更新 | `ipconfig /release` の後に `/renew` | システム設定、または `sudo ipconfig set en0 DHCP` | `sudo dhclient -r` の後に `sudo dhclient`、または NetworkManager を再起動 |
| ルートとゲートウェイを表示 | `route print` | `netstat -rn` | `ip route` |
| DNS サーバ | `ipconfig /all` | `scutil --dns` | `resolvectl status` または `cat /etc/resolv.conf` |
| 名前をテスト | `nslookup name` | `dig name` または `nslookup name` | `dig name` または `host name` |
| 経路を追跡 | `tracert` | `traceroute` | `traceroute` または `tracepath` |
| ARP テーブル | `arp -a` | `arp -a` | `ip neighbor` |
| 無線の状態 | `netsh wlan show interfaces` | 無線診断、`wdutil info` | `iw dev wlan0 link` または `nmcli device wifi` |

インターフェイス名は異なります。Windows では Ethernet0 または Wi-Fi、macOS では en0、Linux では eth0、enp3s0 または wlan0 です。

### 各結果が示すこと

| 観察 | 意味 |
|---|---|
| アドレスが 169.254.x.x (または fe80 のみ) | DHCP が失敗したか、ルータが RA を送っていない |
| 有効なアドレスはあるがゲートウェイがない | デフォルトルートがない。ゲートウェイが提供されなかったか、誤って入力された |
| ゲートウェイがアドレスと同じサブネットにない | マスクまたはゲートウェイが誤っている |
| ゲートウェイへの ping が失敗 | レイヤ2の問題。VLAN、誤った SSID、ポートの問題。ARP を確認する |
| 8.8.8.8 への ping は通るが名前は失敗 | DNS の設定、または DNS サーバの障害 |
| 名前は解決されるがページが表示されない | ファイアウォール、プロキシ、またはアプリケーション |
| 重複アドレスの警告 | 別のホストがそのアドレスを使っている |

アプリケーションのレイヤを ping だけで確認しないでください。TCP のテストを使ってください。Windows では `Test-NetConnection host -Port 443`、macOS と Linux では `nc -vz host 443` です。

### クライアントの無線セキュリティのパラメータ

クライアントが参加できない場合は、次を確認します。

- **SSID** が、大文字と小文字を含めて正確に一致しているか。
- **セキュリティの種類**と暗号方式が SSID に一致しているか (WPA2 または WPA3、個人向けまたは企業向け)。
- **パスフレーズ**が正しいか。企業向けの場合は、正しい認証情報と証明書の信頼設定か。
- **帯域**をアダプタがサポートしているか (一部のクライアントは 6 GHz や特定の DFS チャネルを使えません)。
- **保存されたプロファイル**が古くないか。SSID が WPA2 から WPA3 に変わった場合、古いプロファイルを削除する必要があるかもしれません。
- クライアントの**時刻と日付**が正しいか。時計が狂っていると、証明書の検証が失敗します。

## 実際の仕組み

Windows のノート PC は Wi-Fi に接続されていますが、ページが読み込まれません。

```
C:\> ipconfig /all
Wireless LAN adapter Wi-Fi:
   DHCP Enabled. . . . . . . . . . . : Yes
   IPv4 Address. . . . . . . . . . . : 10.20.8.77(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.255.0
   Default Gateway . . . . . . . . . : 10.20.8.1
   DNS Servers . . . . . . . . . . . : 10.20.30.53

C:\> ping 10.20.8.1
Reply from 10.20.8.1: bytes=32 time=3ms TTL=255

C:\> ping 1.1.1.1
Reply from 1.1.1.1: bytes=32 time=18ms TTL=57

C:\> nslookup www.example.com
DNS request timed out.
    timeout was 2 seconds.
*** Request to UnKnown timed out
```

ゲートウェイとインターネットが応答しているので、レイヤ1から4は正常です。DNS が失敗しています。別のホストから DNS サーバを確認し、DHCP の DNS サーバが誤っている場合は、確実に動く別のサーバをテストしてください。

```
C:\> nslookup www.example.com 10.20.30.54
Name:    www.example.com
Address: 93.184.216.34
```

2 番目のサーバが応答したので、1 番目のサーバは停止しているか、到達できません。DHCP のオプションを変更するか、DHCP サーバに両方を配布するよう設定してください。Linux での同等の確認は次のとおりです。

```
$ ip -brief address
wlan0   UP   10.20.8.91/24
$ ip route
default via 10.20.8.1 dev wlan0
$ resolvectl status wlan0 | grep 'DNS Servers'
         DNS Servers: 10.20.30.53
$ dig +short www.example.com @10.20.30.54
```

macOS では次のとおりです。

```
% networksetup -getinfo Wi-Fi
DHCP Configuration
IP address: 10.20.8.62
Subnet mask: 255.255.255.0
Router: 10.20.8.1
% scutil --dns | grep nameserver
  nameserver[0] : 10.20.30.53
```

### 有線ポートに問題がある場合

ホストが Ethernet に接続されていて、ゲートウェイに到達できない場合は、スイッチを確認します。

```
SW1# show interfaces status | include Gi1/0/8
Gi1/0/8   user-205    connected    20         a-full a-1000 10/100/1000BaseTX
SW1# show mac address-table interface Gi1/0/8
SW1# show ip dhcp snooping binding
```

MAC テーブルが空なら、フレームが届いていません。ケーブルとポートを確認してください。MAC が誤った VLAN にあるなら、アクセス VLAN が誤っています。

## よくある落とし穴

- **ブラウザから始める。** 失敗しているレイヤについて、何も分かりません。
- **名前だけでテストする。** DNS の障害は、全面的な停止のように見えます。必ず IP アドレスにも ping してください。
- **アドレスを読む前に更新する。** まず古いアドレス、ゲートウェイ、DNS を書き留めてから更新してください。
- **VPN とプロキシの設定を忘れる。** フルトンネルの VPN クライアントは、デフォルトルートと DNS を変えることがあります。
- **無線の障害を無線の電波の問題だと考える。** クライアントに IP アドレスがあるなら、認証と無線は動いています。
- **OS が違うのに同じコマンドを使い、その結果を読み違える。** Linux では `ifconfig` が入っていないことがあるため、`ip` を使ってください。

## 試験のポイント

- 階層的な方法で次のコマンドを選び、その出力を読む。
- `ipconfig /all`、`ip address`、`ifconfig` 形式の出力を解釈し、ゲートウェイの欠落、誤ったマスク、DNS の障害、169.254 のアドレスを見つける。
- セキュリティのパラメータから、無線の参加失敗に対する適切な修正を選ぶ。
- Windows、macOS、Linux で同等のコマンドを認識する。

## まとめ

- リンク、IP 設定、ゲートウェイ、リモートの IP、DNS、アプリケーションの順で、下から上へトラブルシューティングします。
- 169.254.x.x は、DHCP が失敗したことを意味します。
- IP と名前の両方で別々に ping して、ルーティングと DNS を切り分けます。
- Windows、macOS、Linux には同等のツールがあります: ipconfig、ifconfig または networksetup、ip。
- IP アドレスを持つクライアントは、無線の認証を通過しています。
