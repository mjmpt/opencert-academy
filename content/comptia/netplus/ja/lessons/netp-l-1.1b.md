---
id: netp-l-1.1b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.1]
lang: ja
title: "TCP/IP モデル、カプセル化、および通信フォーマット"
summary: "スタックを下る際にデータがどのように包まれるか、TCP/IP モデルが OSI とどう対応するか、そしてキャプチャしたフレームのヘッダーに何が含まれるかを解説します。"
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["fragment"]
  - url: https://www.rfc-editor.org/rfc/rfc768
    title: "RFC 768, User Datagram Protocol (IETF)"
    checked: 2026-11-23
    expect: ["datagram"]
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol (IETF)"
    checked: 2026-11-23
    expect: ["handshake"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief パケットキャプチャでMTUフラグメンテーションとRSTフラグが判明
セキュリティエンジニアがジュニア技術者に対し、「ポート 445」をブロックするファイアウォールルールが、技術者には「単なる IP」に見えていた通信にも影響している理由を尋ねました。技術者がパケットキャプチャを開くと、Ethernet フレームの中に IPv4 パケットが入り、その中に TCP セグメントが入り、さらにその中に SMB メッセージが入っているのが確認できました。ファイアウォールの挙動を説明するには、外側から内側へと入れ子構造を読み解く必要があります。このレッスンでは、その入れ子構造がどのように作られるか、そして TCP/IP モデルが OSI の 7 層とどう関係するかを学びます。
:::

## 4層のTCP/IPスタックに沿ってカプセル化を追う

### TCP/IP モデル

TCP/IP は OSI が完成する前に設計されたものであり、現在のインターネットはこれで動いています。通常は 4 層で示されます (書籍によっては最下層を分けて 5 層とすることもあります)。

| TCP/IP レイヤー | 対応する OSI レイヤー | 例 |
|---|---|---|
| アプリケーション | 5, 6, 7 | HTTP、DNS、SMTP、SSH、DHCP |
| トランスポート | 4 | TCP、UDP |
| インターネット | 3 | IPv4、IPv6、ICMP |
| リンク (ネットワークアクセス) | 1, 2 | Ethernet、Wi-Fi、ARP |

問題文で「インターネット層」とあれば OSI レイヤー 3 を意味します。「リンク層」とあればレイヤー 1 と 2 を合わせたものを意味します。

### カプセル化

アプリケーションがデータを送信するとき、各レイヤーは上位層から受け取ったデータの周囲に独自のヘッダー (場合によってはトレーラーも) を付加します。これがカプセル化です。

1. アプリケーションが HTTP リクエストなどのデータを生成します。
2. TCP が送信元および宛先ポート、シーケンス番号、確認応答番号、フラグ、ウィンドウサイズを含むヘッダーを付加します。データと TCP ヘッダーを合わせたものが **セグメント** です。
3. IP が送信元および宛先 IP アドレス、TTL、プロトコル番号を含むヘッダーを付加します。その結果が **パケット** です。
4. Ethernet が宛先および送信元 MAC アドレスと EtherType を含むヘッダー、さらにフレームチェックシーケンスを含むトレーラーを付加します。その結果が **フレーム** です。
5. 物理層がフレームを **ビット** として送出します。

受信側は逆のプロセス (非カプセル化) を行います。FCS を検査して Ethernet ヘッダーを外し、IP ヘッダーを読んで外し、TCP ヘッダーを読んで適切なポートのアプリケーションへデータを渡します。

### 重要なヘッダー

**Ethernet II フレーム**

| フィールド | サイズ | 役割 |
|---|---|---|
| 宛先 MAC | 6 バイト | ローカルリンク上の次のホップ |
| 送信元 MAC | 6 バイト | このフレームの送信元 |
| EtherType | 2 バイト | ペイロードの種類: `0x0800` (IPv4)、`0x86DD` (IPv6)、`0x0806` (ARP) |
| ペイロード | 46 から 1500 バイト | パケット本体 |
| FCS | 4 バイト | 破損を検出 |

標準的な Ethernet の最大ペイロードサイズは 1500 バイトです。この値は Maximum Transmission Unit (MTU) と呼ばれます。

**IPv4 ヘッダー** (RFC 791) は最小 20 バイトです。覚えておくべきフィールドは、バージョン、ヘッダー長、DSCP/ECN (優先度)、全長、識別子、フラグとフラグメントオフセット (パケット分割時に使用)、TTL、プロトコル (1 が ICMP、6 が TCP、17 が UDP)、ヘッダーチェックサム、送信元および宛先アドレスです。

**TCP ヘッダー** (RFC 9293) は最小 20 バイトで、送信元ポート、宛先ポート、シーケンス番号、確認応答番号、フラグ (SYN、ACK、FIN、RST、PSH、URG)、ウィンドウサイズ、チェックサムを含みます。**UDP** (RFC 768) はわずか 8 バイトで、送信元ポート、宛先ポート、長さ、チェックサムのみです。

### MAC アドレスはホップごとに変わり、IP アドレスは変わらない

ホストが別ネットワークの宛先へパケットを送るとき、宛先 IP アドレスは全経路を通じて同じままです。一方、宛先 MAC アドレスはルーターを通過するたびに変わります。ホストはまずデフォルトゲートウェイの MAC アドレス宛てにフレームを送り、ゲートウェイは次のリンク用にフレームを書き換えて送り出します。スイッチがローカルの MAC だけを学習すればよく、ルーターがネットワークだけを把握すればよいのはこのためです。

### フラグメンテーションと MTU

パケットがリンクの MTU より大きい場合、IPv4 ではパケットを分割 (フラグメンテーション) できます (RFC 791 はフラグメントオフセットと「分割禁止 (Don't Fragment)」フラグを定義しています)。IPv6 ではルーターによるフラグメンテーションが許可されていないため、送信側がパス MTU に合わせてパケットサイズを調整する必要があります。VPN などのトンネルはヘッダーを追加するため、実効 MTU が小さくなります。MTU が大きすぎる場合の典型的な症状は、小さな ping は通るのに大きなファイル転送がハングすることです。

### 3 ウェイハンドシェイク

TCP は SYN、SYN-ACK、ACK で接続を開始します。クライアントは初期シーケンス番号を添えて SYN を送信します。サーバーは SYN-ACK を返します。クライアントが ACK を送るとデータをやり取りできるようになります。接続の終了は双方向から FIN と ACK を送り合い、RST は接続を即座にリセットします。UDP にはハンドシェイクがありません。

```oca-walkthrough
{
  "id": "netp-l-1-1b-tcp-handshake",
  "mode": "flow",
  "platform": "TCP/IPトランスポート層",
  "title": "データ転送前のTCP 3ウェイハンドシェイク",
  "caption": "シーケンス番号を同期して信頼性ある順序保証通信を開始します。",
  "trademark": "CompTIA Network+ (N10-009) 試験領域のトピックに基づく図解です。CompTIA および Network+ は CompTIA, Inc. の登録商標です。OpenCert Academy は CompTIA と提携していません。",
  "nodes": [
    {
      "id": "syn",
      "label": "1. SYN",
      "sub": "クライアント -> サーバー"
    },
    {
      "id": "synack",
      "label": "2. SYN-ACK",
      "sub": "サーバー -> クライアント"
    },
    {
      "id": "ack",
      "label": "3. ACK",
      "sub": "クライアント -> サーバー"
    },
    {
      "id": "est",
      "label": "ESTABLISHED",
      "sub": "データ通信開始"
    }
  ],
  "steps": [
    {
      "label": "1. SYN送信",
      "note": "クライアントが接続要求と初期シーケンス番号(ISN)を送信します。",
      "activeNodes": [
        "syn"
      ]
    },
    {
      "label": "2. SYN-ACK応答",
      "note": "サーバーがISN+1を確認し自身のISNを返します。",
      "activeNodes": [
        "synack"
      ]
    },
    {
      "label": "3. ACK送信",
      "note": "クライアントがサーバーISN+1を確認し確立完了です。",
      "activeNodes": [
        "ack"
      ]
    },
    {
      "label": "4. ESTABLISHED",
      "note": "双方向でバイト数、ウィンドウ、再送を管理します。",
      "activeNodes": [
        "est"
      ]
    }
  ]
}
```

## Inspect headers, flags, and MTU boundaries on the wire

Here is a simplified capture of a client opening a web page, shown the way a tool such as `tcpdump` prints it:

```
10:02:11.104 IP 192.168.1.50.51514 > 93.184.216.34.443: Flags [S],  seq 1000, win 64240, length 0
10:02:11.131 IP 93.184.216.34.443 > 192.168.1.50.51514: Flags [S.], seq 7000, ack 1001, win 65535, length 0
10:02:11.131 IP 192.168.1.50.51514 > 93.184.216.34.443: Flags [.],  ack 7001, win 64240, length 0
```

Reading it: the client uses an ephemeral source port (51514) and the well-known destination port 443. `[S]` is SYN, `[S.]` is SYN-ACK and `[.]` is ACK. The client's ACK number is the server's sequence number plus one.

To see the encapsulation on a Windows host you can use `pktmon`, or in Wireshark expand the packet tree. It lists Frame, Ethernet II, Internet Protocol Version 4, Transmission Control Protocol and then the application protocol, exactly in encapsulation order.

To check the MTU on the path, use a do-not-fragment ping. On Windows the payload is 28 bytes smaller than the MTU (20 IP plus 8 ICMP):

```
C:\> ping -f -l 1472 www.example.com
Pinging www.example.com [93.184.216.34] with 1472 bytes of data:
Reply from 93.184.216.34: bytes=1472 time=24ms TTL=56
C:\> ping -f -l 1473 www.example.com
Packet needs to be fragmented but DF set.
```

したがって、パス MTU は 1500 (1472 + 28) です。Linux で同等のコマンドは `ping -M do -s 1472 www.example.com` です。

### OSI と TCP/IP の比較一覧

| 比較項目 | OSI | TCP/IP |
|---|---|---|
| レイヤー数 | 7 | 4 (または 5) |
| 起源 | ISO 参照モデル | 実運用されているインターネットプロトコル |
| セッション層とプレゼンテーション層 | 独立したレイヤー | アプリケーション層に含まれる |
| 用途 | 教育、レイヤーの命名 | 実際のプロトコルスイート |

VPNトンネルで断続的な遅延が出た場合は、Don't FragmentビットとICMP Packet Too Bigを確認してください。

:::predict TCPの3ウェイハンドシェイクで、2番目のパケットとしてサーバーからクライアントへ返るフラグは何ですか。
サーバーはSYNとACKを立てたSYN-ACKを返し、クライアントのシーケンス番号+1を確認しつつ自身の初期シーケンス番号を送ります。
:::

:::warning TCPの信頼性とUDPの低オーバーヘッドを混同しない
- **宛先 MAC アドレスが宛先ホストのものと一致すると思い込むこと。** リモートホスト宛ての場合、フレームの宛先 MAC はゲートウェイのものです。
- **ヘッダーのオーバーヘッドを忘れること。** 1500 バイトの MTU の場合、20 バイトずつのヘッダーを差し引くと IP ペイロードは 1480 バイト、TCP データは 1460 バイトになります。VPN やトンネルヘッダーがあるとさらに小さくなります。
- **すべてのデータ単位をパケットと呼ぶこと。** 試験では具体的に「セグメント」「フレーム」「データグラム」を問われることがあります。
- **UDP は実用に耐えないと思い込むこと。** DNS、DHCP、音声、NTP、ストリーミングは UDP に依存しています。高速であり、欠損はアプリケーション側で処理します。
- **ACK 番号を「最後に受信したバイト」と読み違えること。** ACK 番号は受信側が「次に期待しているバイト番号」です。
- **すべての場所で ICMP を遮断すること。** 「フラグメンテーションが必要 (fragmentation needed)」という ICMP メッセージをブロックすると、パス MTU 探索が機能せず通信がハングします。
:::

:::exam-lens カプセル化、ヘッダー項目、ハンドシェイク状態を追跡する
- OSI の各レイヤーを TCP/IP の 4 層に対応付けられるようにする。
- カプセル化を説明し、各段階の PDU の名称を答えられるようにする。
- どのヘッダーフィールドが MAC、IP、ポート情報を保持し、どれがホップごとに変化するかを特定する。
- TCP の 3 ウェイハンドシェイクと UDP との違いを説明する。
- 症状から MTU の問題を特定できるようにする。

主なポイント:

- TCP/IP はアプリケーション、トランスポート、インターネット、リンクの 4 層を持ち、OSI の 7 層を統合しています。
- データは送信時にセグメント、パケット、フレーム、ビットの順に包まれ、受信時に逆順で展開されます。
- MAC アドレスはルーターのホップごとに書き換えられますが、IP アドレスはエンドツーエンドで変わりません。
- Ethernet の標準 MTU は 1500 バイトであり、トンネルや VPN を使うと利用可能なサイズが小さくなります。
- TCP は SYN、SYN-ACK、ACK で接続を開始し、UDP はハンドシェイクがなくヘッダーもわずか 8 バイトです。
:::
