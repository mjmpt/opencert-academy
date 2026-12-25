---
id: ccna-l-2.4c
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.4]
lang: ja
title: "パケットキャプチャの出力: tcpdump と Wireshark のデータを読み、ネットワークの動作を確認する"
summary: "適切な場所でトラフィックをキャプチャする方法、フレーム、IP、TCP の詳細を読む方法、そして ARP、DHCP、DNS、TCP のハンドシェイク、リセット、再送を見分ける方法を説明します。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol (TCP)"
    checked: 2026-11-23
    expect: ["Transmission Control Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-23
    expect: ["Address Resolution"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-23
    expect: ["DHCPDISCOVER"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 障害の責任を押し付け合う状況: server team は firewall を疑う
Web アプリケーションが、一部のユーザーでタイムアウトしています。サーバチームはサーバに問題はないと主張し、ファイアウォールチームはファイアウォールに問題はないと主張しています。あなたは、クライアント側で取ったキャプチャと、サーバ側で取ったキャプチャを入手しました。それらを読むと、SYN パケットはクライアントを出てサーバに届いていますが、SYN-ACK はファイアウォールを通って戻ってきていないことが分かります。キャプチャが、証拠によって議論に決着をつけます。
:::


## キャプチャの目的と証拠の読み方

### どこで、どのようにキャプチャするか

キャプチャは、ある 1 点を通過するフレームを記録します。方法は次のとおりです。

- **ホスト上**: PC またはサーバで、Wireshark (グラフィカル) または `tcpdump` (コマンドライン)。
- **スイッチ上**: SPAN (**モニタセッション**) を使い、ポートや VLAN のトラフィックを、アナライザが接続されたポートにコピーします。`monitor session 1 source interface Gi1/0/14 both`、`monitor session 1 destination interface Gi1/0/40`。
- **ルータまたはファイアウォール上**: 一部のプラットフォームには組み込みのパケットキャプチャツールがあり、エクスポートできるバッファに書き込みます。

可能であれば、常に 2 点でキャプチャしてください。疑わしい機器の前と後です。違いが、どこでパケットが失われたか、または変更されたかを示します。

### キャプチャフィルタと表示フィルタ

**キャプチャフィルタ**は、記録される内容を制限し、ファイルを小さく保ちます。例: `host 10.40.0.114 and port 443`。**表示フィルタ**は、後で表示される内容を制限します。Wireshark の `tcp.port == 443` や `dns` などです。混雑したリンクではキャプチャフィルタを使ってください。

### フレームで読むべきもの

| レイヤ | 確認するフィールド |
|---|---|
| Ethernet | 送信元と宛先の MAC、VLAN タグがあればそれ、タイプ |
| IP | 送信元と宛先のアドレス、TTL、プロトコル、フラグメントのフラグ |
| TCP | ポート、フラグ (SYN、ACK、FIN、RST)、シーケンス番号と確認応答番号、ウィンドウ |
| UDP | ポート、長さ |
| アプリケーション | DNS の問い合わせと応答、DHCP のメッセージの種類、HTTP のリクエスト |

### 見分けるべきパターン

| パターン | 意味 |
|---|---|
| ARP のリクエスト (ブロードキャスト) の後に ARP の応答 (ユニキャスト) | 通常のアドレス解決 (RFC 826)。応答のないリクエストは、ホストが存在しないか、別の VLAN にある |
| DHCP の Discover、Offer、Request、ACK | 通常のリース。Discover だけが繰り返される: どのサーバにも到達できない |
| TCP の SYN、SYN-ACK、ACK | 通常の 3 ウェイハンドシェイク。応答のない SYN が繰り返される: サーバまたはファイアウォールが破棄している |
| SYN への応答としての TCP RST | ポートが閉じている、またはある機器が接続を拒否している |
| 遅延が増えていく再送 | 経路上でのパケットの損失 |
| 重複 ACK | パケットが失われ、後のパケットが届いている |
| ICMP の宛先到達不能、フラグメント化が必要 | 経路上の MTU の問題 |
| 応答のない DNS の問い合わせ | DNS サーバに到達できないか、ブロックされている |
| TCP ゼロウィンドウ | 受信側が過負荷になっている |

### 機器自身でのキャプチャ

ノート PC のための空きポートがない場合、多くの IOS XE のスイッチやルータは、組み込みパケットキャプチャ (Embedded Packet Capture) を使って自分でパケットをキャプチャできます。一般的な手順は、インターフェイスと方向でキャプチャポイントを定義し、一致フィルタを追加し、開始し、停止し、バッファを表示またはエクスポートすることです。たとえば、`monitor capture CAP interface GigabitEthernet1/0/5 both`、`monitor capture CAP match any`、`monitor capture CAP start`、後で `show monitor capture CAP buffer brief` です。正確なオプションはプラットフォームやリリースによって異なるため、特定のキーワードに頼る前に、機器の設定ガイドを確認してください。バッファは pcap ファイルとしてエクスポートでき、他のキャプチャと同じように Wireshark で開けます。

## 現場でのキャプチャ手順

クライアント側のキャプチャです。`tcpdump` 形式です。



クライアントは、間隔を広げながら SYN を 3 回送信し、何も返ってきません。次にサーバ側のキャプチャです。



server capture では client の SYN が `seq 1021`、server の返答が `seq 7731, ack 1022` です。TCP ACK は受信 sequence number に 1 を加えるため、`ack 1022` は SYN (`seq 1021`) を受け取った証拠です。server は 0 ms 内に SYN-ACK を返しています。client 側に戻らないため、firewall の inside/outside 両 interface で同じ 5-tuple を追います。応答はクライアントに届いていないため、その間の何かが破棄しています。ファイアウォールのルール、非対称な経路、または戻りのルートの欠落です。次の手順は、ファイアウォールの各インターフェイスでキャプチャすることです。SYN-ACK がサーバ側のインターフェイスには現れるのに、クライアント側には現れなければ、ファイアウォールが破棄しています。ファイアウォールのログとポリシーが、理由を示します。

### スイッチのポートをミラーリングする

Catalyst スイッチで、プリンタのトラフィックをキャプチャするには次のとおりです。



セッションが動いている間、宛先ポートは通常のポートとしては動作しなくなります。後で `no monitor session 1` を使ってセッションを削除してください。

### フラグメント化の問題を読む



経路上のルータが、次のリンクの MTU は 1400 だと報告しています。このメッセージをファイアウォールがブロックしていると、送信側は制限を知ることができず、転送が止まります。解決策は、より小さい MSS を使うか、これらの ICMP メッセージを通過させることです。

## client と server の tcpdump 証拠を比較

```text
$ tcpdump -n -i eth0 host 10.40.0.114 and port 443
10:02:11.100 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
10:02:12.101 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
10:02:14.103 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
```

```text
$ tcpdump -n -i ens192 port 443 and host 10.40.0.114
10:02:11.102 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
10:02:11.102 IP 10.100.5.20.443 > 10.40.0.114.51522: Flags [S.], seq 7731, ack 1022, win 65535, length 0
```

:::predict この capture exchange が証明することは何ですか？
Client `10.10.1.50.54102 > 10.20.5.10.22: Flags [S]` の 1 ms 後に、`10.20.5.10.22 > 10.10.1.50.54102: Flags [R.], ack 1` が返っています。reply が戻るため L3 routing は双方向に動作しています。TCP port 22 が閉じている (例: `sshd` 停止または別 port で listen) か、inline firewall が TCP Reset (`RST`) を送っています。SYN 再送の silent drop と異なり、RST は応答可能な stack に packet が届いた証拠です。
:::

:::warning キャプチャを読むときの注意
- capture filter は収集対象を限定します。条件を誤ると必要な packet を記録できないため、短時間の広い capture を先に取り、必要に応じて絞ります。
- SPAN の出力先が混雑すると packet が落ちることがあります。capture にないことだけで、実ネットワークでも packet が存在しなかったとは結論しません。
- TCP checksum が不正に見える場合、checksum offload により NIC 送信前の capture で未計算の値が見えることがあります。
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.4 packet capture
- Ethernet、IP、TCP の header と SYN、ACK、FIN、RST を読みます。
- ARP、DHCP、DNS、TCP retransmission、duplicate ACK、ICMP unreachable の意味を識別します。
- capture point と表示 filter を選び、2 点の時刻・address・port を照合して故障範囲を示します。
:::
