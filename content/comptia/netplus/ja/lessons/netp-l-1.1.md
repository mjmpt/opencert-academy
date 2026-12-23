---
id: netp-l-1.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.1]
lang: ja
title: "OSI モデルをレイヤーごとに理解する"
summary: "7 つの各レイヤーの役割、そこに位置する機器やプロトコル、および障害箇所を特定するためのモデルの使い方を解説します。"
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["internet protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol (IETF)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol (IETF)"
    checked: 2026-11-23
    expect: ["transmission control protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief チケット: リンクLEDが緑なのにファイル転送がタイムアウトする
午前 9 時 10 分、ある支社から「インターネットがダウンしている」と報告が入りました。ヘルプデスクには 3 件の異なる症状を整理する任務が課せられています。1 人目のユーザーはノート PC のリンクランプが点灯していません。2 人目は `https://10.20.0.5` は開けますが `https://intranet` が開けません。3 人目はゲートウェイへの ping は通りますが、Web アプリがタイムアウトします。3 つの異なる症状は、3 つの異なるレイヤーの問題を示しています。Open Systems Interconnection (OSI) 参照モデルは、チームが「それはレイヤー 1 の問題だ」「レイヤー 7 らしい」と共通の語彙で会話し、1 分以内に適切なツールへ移るための枠組みを提供します。
:::

## OSI参照モデル7層それぞれの責務を追跡する

### 階層モデルが存在する理由

ネットワークは、銅線、光ファイバー、無線を通じてビットを転送し、デバイスにアドレスを割り当て、経路を選択し、データを確実に届けてアプリケーションへ渡す必要があります。単一のソフトウェアでこれらすべてをこなすことはできません。OSI モデルは処理を 7 つのレイヤーに分割します。各レイヤーは上下のレイヤーおよび相手ホストの同じレイヤーと通信します。各レイヤーが知っておくべきなのは隣接するレイヤーとのインターフェースだけであるため、レイヤー 7 の Web ブラウザを変更せずにレイヤー 1 とレイヤー 2 で Wi-Fi を Ethernet に置き換えることができます。

このモデルは学習やトラブルシューティングのための参照モデルです。TCP/IP のような実際のプロトコルスタックは完全には一致しませんが、試験でも各ベンダーの現場でも、引き続き OSI のレイヤー番号が使われています。

### 7 つのレイヤー

| レイヤー | 名称 | 役割 | データ単位 (PDU) | 代表的な例 |
|---|---|---|---|---|
| 7 | アプリケーション | アプリケーションが利用するネットワークサービス | Data | HTTP、DNS、SMTP、SSH |
| 6 | プレゼンテーション | エンコーディング、圧縮、暗号化形式 | Data | TLS フォーマット、JPEG、ASCII/Unicode |
| 5 | セッション | 対話の開始、管理、終了 | Data | RPC、NetBIOS セッション、SQL セッション |
| 4 | トランスポート | エンドツーエンドの配送、ポート、信頼性 | Segment (TCP) / Datagram (UDP) | TCP、UDP |
| 3 | ネットワーク | 論理アドレス指定とルーティング | Packet | IPv4、IPv6、ICMP、ルーター |
| 2 | データリンク | MAC アドレスによるローカル配送、フレーム化、誤り検出 | Frame | Ethernet、802.11、スイッチ、ARP |
| 1 | 物理 | 媒体上の信号 | Bits | ケーブル、光ファイバー、無線、ハブ、コネクタ |

一般的な覚え方として、下から上へ頭文字をとった「Please Do Not Throw Sausage Pizza Away」、上から下への「All People Seem To Need Data Processing」がよく使われます。覚えやすい方を使いつつ、名称だけでなく番号も言えるようにしておいてください。

### レイヤー 1: 物理層

レイヤー 1 は電圧、光パルス、無線周波数、ピン配列、コネクタ、ケーブル長を定義します。アドレスやデータの内容は理解しません。ハブ、リピータ、メディアコンバータ、パッチパネル、ケーブル類はレイヤー 1 に該当します。ここでの障害は最も基本的なもので、ケーブルが抜けている、光ファイバーが急角度に曲がっている、ポートに電源が入っていないといった原因が挙げられます。症状はほとんどの場合「リンクなし (no link)」です。

### レイヤー 2: データリンク層

レイヤー 2 は同じローカルネットワーク内のデバイス間でフレームを転送します。`00:1A:2B:3C:4D:5E` のように表記される 48 ビットの Media Access Control (MAC) アドレスを使用します。Ethernet (IEEE 802.3) と Wi-Fi (IEEE 802.11) はどちらもこの層で動作します。レイヤー 2 は送信元と宛先の MAC アドレスを含むヘッダーと、破損を検出するためのフレームチェックシーケンス (FCS) を含むトレーラーを付加します。スイッチとブリッジはレイヤー 2 の機器です。Address Resolution Protocol (ARP、RFC 826) はレイヤー 3 とレイヤー 2 を結びつけるプロトコルで、「192.168.1.1 を持っているのは誰か」を問い合わせ、応答した機器の MAC アドレスを学習します。

データリンク層は多くの場合、ネットワーク層側の Logical Link Control (LLC) サブレイヤーと、物理媒体側の Media Access Control (MAC) サブレイヤーの 2 つに分けられます。

### レイヤー 3: ネットワーク層

レイヤー 3 はすべてのホストに論理アドレスを与え、複数のネットワークをまたぐ経路を選択します。IPv4 (RFC 791) と IPv6 はネットワーク単位に集約可能なアドレスを使用します。ルーターはルーティングテーブルを使ってネットワーク間でパケットを転送します。`ping` や `traceroute` の基盤である ICMP もこの層に位置します。ルーティングを行うマルチレイヤースイッチはレイヤー 3 の機器です。

### レイヤー 4: トランスポート層

レイヤー 4 は 2 つのホスト上のアプリケーション間でデータを配送します。ポート番号がアプリケーションを識別します。TCP (RFC 9293) はコネクション型であり、3 ウェイハンドシェイク、シーケンス番号、確認応答 (ACK)、再送、フロー制御を備えています。UDP はコネクションレスでオーバーヘッドが小さく、DNS クエリ、音声、動画に使用されます。ポート番号でフィルタリングを行うファイアウォールはレイヤー 4 で動作します。

### レイヤー 5、6、7

レイヤー 5 はチェックポイントを含め、セッションの確立、維持、切断を行います。レイヤー 6 はアプリケーションのデータ形式とネットワーク上を流れる形式との間を変換します。文字コード、圧縮、暗号化形式 (たとえば TLS レコード形式) が該当します。レイヤー 7 はネットワークサービスがユーザーのソフトウェアと接する場所であり、Web の HTTP、メールの SMTP、名前解決の DNS、リモートシェルの SSH などが含まれます。レイヤー 7 は「アプリケーションそのもの」ではなく、アプリケーションがネットワーク越しに通信するために使うプロトコルを指します。

実務では上位 3 層を 1 つのブロックとして扱うことがよくあります。それでも試験では各プロトコルを適切な層に分類できる必要があるため、TLS は通常レイヤー 6 (場合によっては 5)、DNS と HTTP はレイヤー 7 であると覚えておいてください。

### ピア通信と PDU

送信側の各レイヤーはプロトコルデータ単位 (PDU) を組み立て、受信側の対向するレイヤーがそれを読み取ります。レイヤー 4 の PDU はセグメント (TCP) またはデータグラム (UDP)、レイヤー 3 ではパケット、レイヤー 2 ではフレーム、レイヤー 1 ではビットです。次のレッスンでは、ヘッダーが付加および除去される仕組み (カプセル化と非カプセル化) を扱います。

```oca-walkthrough
{
  "id": "netp-l-1-1-osi-encap",
  "mode": "flow",
  "platform": "OSI 7層スタック",
  "title": "アプリケーションデータから物理ビットまでのカプセル化",
  "caption": "各層が上位データに自身のヘッダー（第2層ではトレーラーも）を付加して送信します。",
  "trademark": "CompTIA Network+ (N10-009) 試験領域のトピックに基づく図解です。CompTIA および Network+ は CompTIA, Inc. の登録商標です。OpenCert Academy は CompTIA と提携していません。",
  "nodes": [
    {
      "id": "l7",
      "label": "L7〜L5 データ",
      "sub": "HTTP / DNS ペイロード"
    },
    {
      "id": "l4",
      "label": "L4 セグメント",
      "sub": "TCP / UDP ポート"
    },
    {
      "id": "l3",
      "label": "L3 パケット",
      "sub": "送信元/宛先IP"
    },
    {
      "id": "l2",
      "label": "L2 フレーム",
      "sub": "MAC + FCS"
    },
    {
      "id": "l1",
      "label": "L1 ビット",
      "sub": "銅線 / 光 / 無線"
    }
  ],
  "steps": [
    {
      "label": "1. アプリケーションデータ作成",
      "note": "第7〜5層が転送用のユーザーデータを準備します。",
      "activeNodes": [
        "l7"
      ]
    },
    {
      "label": "2. L4トランスポートヘッダー付加",
      "note": "TCP/UDPが送信元・宛先ポートを付けます。",
      "activeNodes": [
        "l4"
      ]
    },
    {
      "label": "3. L3 IPヘッダー付加",
      "note": "ネットワーク層が経路制御用の論理IPを付加します。",
      "activeNodes": [
        "l3"
      ]
    },
    {
      "label": "4. ローカルリンク用フレーム化",
      "note": "データリンク層がMAC、VLANタグ、FCSを付加します。",
      "activeNodes": [
        "l2"
      ]
    },
    {
      "label": "5. 信号として送出",
      "note": "物理層が電気パルス、光、電波へ変換します。",
      "activeNodes": [
        "l1"
      ]
    }
  ]
}
```

## Isolate faults layer by layer during an outage

Use the model as a bottom-up checklist. Start with the branch office from the scenario.

1. **User 1: no link light.** Check Layer 1. Swap the patch cable, try another wall port, look at the switch port LED. A replaced cable restores link.
2. **User 2: `https://10.20.0.5` works, `https://intranet` does not.** The IP path (Layers 1 to 4) clearly works, because the page loads by address. The failure is name resolution at Layer 7. Confirm with:

```
C:\> nslookup intranet
Server:  UnKnown
Address:  10.20.0.2

*** UnKnown can't find intranet: Non-existent domain
```

The internal DNS server has no record, or the client has the wrong DNS suffix. The fix is a DNS record, not a cable.

3. **User 3: can ping the gateway, web app times out.** Layers 1 to 3 work as far as the gateway. Test the transport port directly:

```
PS C:\> Test-NetConnection app.example.internal -Port 443
ComputerName     : app.example.internal
RemoteAddress    : 10.30.4.20
RemotePort       : 443
TcpTestSucceeded : False
```

`TcpTestSucceeded : False` はレイヤー 4 の問題、つまりファイアウォールルールによる遮断またはサービスが待機していないことを示しています。こうして 3 件のチケットを推測に頼らず 3 つのレイヤーに分類できました。

2 つ目の習慣として、エラーを報告したツールからレイヤーを読み取る方法があります。ローカルルーターからの「Destination host unreachable」はレイヤー 3 です。「Connection refused」は待機中のプロセスがないホストからのレイヤー 4 のリセットです。HTTP 503 はレイヤー 7 であり、サーバーエラーを返せる程度にはネットワークが正常に動いています。

### レイヤー別の機器

| 機器 | レイヤー | 判断基準 |
|---|---|---|
| ハブ、リピータ、メディアコンバータ | 1 | なし (信号を複製) |
| ブリッジ、レイヤー 2 スイッチ、無線アクセスポイント | 2 | 宛先 MAC アドレス |
| ルーター、レイヤー 3 スイッチ | 3 | 宛先 IP アドレス |
| ステートフルファイアウォール、ロードバランサー (ポートベース) | 4 | IP アドレスとポート |
| プロキシ、Web アプリケーションファイアウォール、コンテンツフィルタ | 7 | URL、ヘッダー、コンテンツ |

障害対応会議では層番号とPDU（bits、frames、packets、segments、data）の両方を明示し、配線チームとアプリチームの認識を揃えてください。

:::predict ポートが誤ったVLANにあるためスイッチがフレームを破棄しました。この判断を行うのはどのOSI層ですか。
第2層（データリンク層）がEthernetフレーム、MACアドレス、802.1Q VLANタグを扱います。
:::

:::warning トランスポート層のポートとネットワークアドレスを混同しない
- **OSI モデルと TCP/IP モデルを混同すること。** OSI は 7 層、TCP/IP は 4 層または 5 層です。試験で「レイヤー 3」と出題された場合は、常に OSI の番号を指します。
- **スイッチをレイヤー 3 に分類すること。** 基本的なスイッチは MAC アドレスで転送するためレイヤー 2 です。ルーティングを行うのはマルチレイヤー (レイヤー 3) スイッチだけです。
- **「アプリケーション」をレイヤー 7 として扱うこと。** ブラウザ自体はレイヤー 7 ではありません。ブラウザがやり取りする HTTP プロトコルがレイヤー 7 です。
- **レイヤー 1 を飛ばすこと。** 実際の障害の多くはケーブル、SFP モジュール、電源に起因します。設定を変更する前に物理経路を確認してください。
- **PDU の名称を混同すること。** TCP セグメントは IP パケットの中に入り、IP パケットは Ethernet フレームの中に入ります。レイヤー 2 の単位を問われているときにすべてをパケットと呼んではいけません。
- **レイヤー 7 のエラーをネットワークのせいにすること。** HTTP エラーコードが返ってきているならパケットは流れています。サーバーやアプリケーション側を調べてください。
:::

:::exam-lens 症状、PDU、機器を正確なOSI層へ対応付ける
- 各レイヤーの番号、役割、PDU の名称を答えられるようにする。
- 機器 (ハブ、スイッチ、ルーター、ファイアウォール、プロキシ) やプロトコル (ARP、IP、ICMP、TCP、UDP、TLS、HTTP) を正しいレイヤーに配置できるようにする。
- 症状からどのレイヤーに障害がある可能性が最も高いか判断できるようにする。
- MAC アドレス (レイヤー 2)、IP アドレス (レイヤー 3)、ポート番号 (レイヤー 4) を区別する。
- カプセル化は送信側でスタックを下り、非カプセル化は受信側でスタックを上ることを理解する。

主なポイント:

- OSI は物理、データリンク、ネットワーク、トランスポート、セッション、プレゼンテーション、アプリケーションの 7 層で構成されます。
- レイヤー 1 は信号、レイヤー 2 はローカルフレームと MAC アドレス、レイヤー 3 は IP アドレスとルーティング、レイヤー 4 はポートと信頼性を扱います。
- PDU はビット、フレーム、パケット、セグメントまたはデータグラム、データの順に変わります。
- ハブはレイヤー 1、スイッチはレイヤー 2、ルーターはレイヤー 3、プロキシと Web ファイアウォールはレイヤー 7 です。
- 下層から順、または症状から切り分けを行い、エラーメッセージから該当レイヤーを読み取ることが重要です。
:::
