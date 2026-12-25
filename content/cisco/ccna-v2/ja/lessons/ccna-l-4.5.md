---
id: ccna-l-4.5
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.5]
lang: ja
title: "IPsec VPN: サイト間とリモート アクセス、IKE、ESP と AH、トンネル モードとトランスポート モード"
summary: "IPsec が拠点間とリモート ユーザーのトラフィックをどのように保護するか、IKE、ESP、AH がそれぞれ何をするか、トンネル モードとトランスポート モードをいつ使うか、IOS で IPsec の状態を読む方法を扱います。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc4301
    title: "RFC 4301, Security Architecture for the Internet Protocol (IETF)"
    checked: 2026-11-25
    expect: ["IPsec"]
  - url: https://www.rfc-editor.org/rfc/rfc4303
    title: "RFC 4303, IP Encapsulating Security Payload (ESP) (IETF)"
    checked: 2026-11-25
    expect: ["Encapsulating Security Payload", "transport mode", "tunnel mode"]
  - url: https://www.rfc-editor.org/rfc/rfc7296
    title: "RFC 7296, Internet Key Exchange Protocol Version 2 (IKEv2) (IETF)"
    checked: 2026-11-25
    expect: ["Internet Key Exchange"]
  - url: https://csrc.nist.gov/pubs/sp/800/77/r1/final
    title: "SP 800-77 Rev. 1, Guide to IPsec VPNs (NIST)"
    checked: 2026-11-25
    expect: ["IPsec"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 小売拠点の WAN 再設計: 20 店舗の専用線を置き換え、営業 laptop の通信を保護する
ある小売業者は、20 店舗を本社に接続したいと考えています。高価な専用線ではなく、一般的なインターネット回線を使う計画です。営業担当者も、ホテルや顧客先から注文システムに安全にアクセスする必要があります。CFO は予算を承認しました。セキュリティ責任者からは 1 つ条件が出ています。暗号化されていないトラフィックをインターネットに流してはならず、設計を監査人に説明できなければなりません。ネットワーク リーダーは、設計書の VPN の章を書くよう依頼してきました。どの用途にどの VPN 種別を使うか、どのプロトコルが処理を担うか、そしてトンネルが正常かどうかをチームがどう確認するかを記載します。
:::

## 拠点間 VPN とリモートアクセス VPN の選択

### VPN が提供するもの

VPN は、管理できないネットワーク上に、プライベートで保護された経路を作ります。IP のセキュリティ アーキテクチャーである IPsec は、次の機能を提供できます。

- **機密性**: 第三者がデータを読めないように暗号化します。
- **完全性**: 転送中にデータが変更されていないことを証明します。
- **認証**: 通信相手が誰であるかを証明します。
- **リプレイ防止**: 盗み取ったパケットを再送されることを防ぎます。

### 2 種類の VPN

| | サイト間 VPN | リモート アクセス VPN |
|---|---|---|
| エンドポイント | 2 つのゲートウェイ (ルーターまたはファイアウォール) | ユーザー端末上のクライアントと VPN ヘッドエンド |
| VPN ソフトウェアの実行場所 | ゲートウェイだけ。その背後のホストは何も必要ありません | ユーザーごとの端末で VPN クライアントを実行 |
| 稼働期間 | 常時稼働、またはトラフィックによって起動 | 必要なときにユーザーが開始 |
| 一般的なプロトコル | IKEv2 を使う IPsec | IKEv2 を使う IPsec、または TLS ベースの VPN クライアント |
| 小売業者での用途 | 店舗から本社 | 外出中の営業担当者 |

リモート アクセス VPN では、TLS ベースのクライアントがよく使われます。TLS はほぼすべてのファイアウォールやホテルのネットワークを通過できるためです。IKEv2 を使う IPsec のリモート アクセスも一般的です。どちらも、ユーザーのトラフィックをヘッドエンドまで保護します。

### IPsec の構成要素

| 構成要素 | プロトコル | 役割 |
|---|---|---|
| **IKE** (Internet Key Exchange) | UDP 500。NAT トラバーサルを使う場合は UDP 4500 | 事前共有キーまたは証明書で通信相手を認証し、アルゴリズムと鍵をネゴシエートする |
| **ESP** (Encapsulating Security Payload) | IP プロトコル 50 | ペイロードを暗号化し、認証する。通常の選択肢 |
| **AH** (Authentication Header) | IP プロトコル 51 | 認証と完全性の保護を行うが、暗号化は**しない**。NAT がヘッダーを変更すると動作しない |

**IKEv2** が現在のバージョンです。まず通信相手の間で保護されたチャネルを確立し、その後、ユーザーのトラフィックを運ぶ IPsec セキュリティ アソシエーションを作成します。IKEv1 も同じことを 2 つのフェーズで行いました。一般的にフェーズ 1 とフェーズ 2 と呼ばれます。古い設計ではこの用語に今でも出会います。

### セキュリティ アソシエーション

**セキュリティ アソシエーション (SA)** は、トラフィックを保護するために使うアルゴリズム、鍵、有効期間について、2 つの通信相手が交わす一方向の取り決めです。双方向の通信には、IPsec SA が 1 組必要です。SA は期限切れになると再ネゴシエートされるため、鍵は定期的に変わります。

### トンネル モードとトランスポート モード

| モード | 保護される対象 | 新しい IP ヘッダー | 一般的な用途 |
|---|---|---|---|
| **トンネル モード** | 元の IP パケット全体 | あり。ゲートウェイのアドレスを使う | サイト間と、ほとんどのリモート アクセス |
| **トランスポート モード** | ペイロードだけ。元の IP ヘッダーは残る | なし | ホスト間通信、または IPsec 上の GRE |

トンネル モードでは、店舗の PC から 10.0.0.50 宛てのパケットが、店舗ルーターのパブリック アドレスから本社ルーターのパブリック アドレスへの新しいパケットの中にカプセル化されます。インターネットから見えるのは 2 つのゲートウェイのアドレスだけです。

### アルゴリズム

現在の設計では、暗号化に AES を使います。完全性も提供する AES-GCM を使う場合が多く、または完全性に SHA-2 を組み合わせた AES を使います。Diffie-Hellman グループを使うと、通信相手は鍵を送らずに共有鍵を作成できます。DES、3DES、MD5 などの古いアルゴリズムは使用すべきではありません。

### 関連する設計

- **IPsec 上の GRE** は、ルーティング プロトコルの Hello のようなマルチキャストを、IPsec で保護されたトンネルの中に通します。
- **仮想トンネル インターフェイス** は IPsec トンネルをルーテッド インターフェイスとして扱うため、通常のルーティングで通過させるトラフィックを決められます。
- **DMVPN** は、スポーク間の直接トンネルを含め、多数の拠点の間で動的なトンネルを構築します。

## IPsec tunnel の状態と packet counter を読む

小売業者の設計書の章は次のとおりです。



### IOS でのトンネル インターフェイス

IOS 上のルートベースのサイト間トンネルは、IPsec で保護されたトンネル インターフェイスを使います。IKEv2 のプロポーザル、ポリシー、キーリング、IPsec プロファイルは別々に定義され、名前で参照されます。トンネル部分を簡略化すると次のとおりです。



IKEv2 の完全な設定にはいくつかの部分があり、正確なオプションは IOS XE のリリースによって異なります。そのため、チームはプラットフォームの設定ガイドに従い、最初の店舗を展開する前にラボでテンプレートを検証します。

### トンネルの状態の確認



- IKEv2 の状態が READY であれば、通信相手が認証され、鍵について合意したことを意味します。
- 暗号化と復号のカウンターが両方増えていれば、双方向にトラフィックが流れています。
- 暗号化は増えているのに復号が 0 のままであれば、パケットは出ていくものの戻ってきていません。ルーティングまたは相手側を確認してください。
- IKE SA がまったくない場合は、UDP 500 または 4500 への到達性、鍵または証明書の不一致、またはプロポーザルの不一致が疑われます。



## GRE over IPsec と MTU/MSS の調整

GRE は multicast routing protocol や複数の network-layer protocol を運ぶ tunnel を作りますが、単体では暗号化しません。GRE packet を IPsec で保護する構成では GRE payload を保護し、元の外側 IP header を保持する transport mode を使う場合があります。通常の site-to-site VPN は tunnel mode で元の inner IP packet 全体を保護し、新しい outer header を付けます。

IPsec overhead で実効 MTU が小さくなると、大きな packet は fragmentation または drop の対象になります。DF-bit test、IPsec counter、ICMP Fragmentation Needed を確認し、必要なら tunnel MTU と TCP MSS を調整します。small ping 成功だけでは大きな application transfer の正常性は証明できません。

:::predict `show crypto ipsec sa` で `#pkts encaps` が増える一方、`#pkts decaps` が 0 のままです。何を調べますか？
対向 gateway から ESP traffic が戻っているか、remote selector/ACL、route、NAT、UDP 4500 NAT-T、peer policy を両端で確認します。SA が存在しても双方向の data-plane packet delivery は保証されません。
:::

:::warning IPsec VPN の注意
- IKE SA は control plane の peer negotiation、ESP SA は data plane の保護です。IKE が確立しても selector/route/ACL の不一致で data が流れない場合があります。
- ESP は confidentiality と integrity/authentication を提供できます。AH は payload encryption を行わず、NAT とも相性がよくありません。
- Tunnel mode は元の IP packet 全体を包んで新しい outer IP header を付けます。transport mode は元の outer IP header を残します。
- SA up の表示だけで完了とせず、packet counter と実 application path を両方向で確認します。
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.5 IPsec VPN
- site-to-site と remote-access VPN を区別し、IKE/ESP/AH の役割を説明します。
- tunnel/transport mode の packet header の違いを判断します。
- IKEv2 negotiation、ESP SA、encaps/decaps counters、MTU/MSS 問題を確認します。
:::

## IOS XE IPsec status output

```oca-walkthrough
{
  "id": "ccna-l-4-5-ipsec-flow",
  "mode": "flow",
  "title": "拠点間 IPsec の IKEv2 交渉と ESP tunnel mode",
  "caption": "Store と HQ gateway が IKEv2 control channel (UDP 500/4500) を確立し、ESP SA を交渉して private packet を保護します。",
  "trademark": "Original OpenCert Academy instructional diagram based on RFC 4301/4303/7296 IPsec and Cisco IOS XE VTI architecture. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "nodes": [
    {
      "id": "pos",
      "label": "Store の POS 端末",
      "sub": "10.20.1.50 -> 10.0.0.50"
    },
    {
      "id": "st",
      "label": "Store router",
      "sub": "198.51.100.20 (VTI Tunnel10)"
    },
    {
      "id": "inet",
      "label": "Public Internet",
      "sub": "UDP 500/4500 + IP protocol 50"
    },
    {
      "id": "hq",
      "label": "HQ router",
      "sub": "203.0.113.10 (SA ready)"
    },
    {
      "id": "srv",
      "label": "HQ order server",
      "sub": "10.0.0.50 (LAN 内の平文)"
    }
  ],
  "edges": [
    {
      "from": "pos",
      "to": "st"
    },
    {
      "from": "st",
      "to": "inet"
    },
    {
      "from": "inet",
      "to": "hq"
    },
    {
      "from": "hq",
      "to": "srv"
    }
  ],
  "steps": [
    {
      "active": [
        "st",
        "inet",
        "hq"
      ],
      "label": "Step 1: IKEv2 が UDP 500 (NAT-T は UDP 4500) で peer を認証",
      "note": "Store (198.51.100.20) と HQ (203.0.113.10) は CA certificate を検証し、Diffie-Hellman で鍵を共有します。IKEv2 SA が READY になってから inbound/outbound の ESP SA を対で交渉します。"
    },
    {
      "active": [
        "pos",
        "st"
      ],
      "label": "Step 2: POS が private packet を route-based Tunnel10 に送る",
      "note": "POS は VPN client なしで 10.20.1.50 -> 10.0.0.50 を送ります。Store router は 10.0.0.0/24 を IPsec profile STORE-VPN で保護された VTI Tunnel10 に route します。"
    },
    {
      "active": [
        "st",
        "inet"
      ],
      "label": "Step 3: ESP Tunnel Mode が packet 全体を暗号化し outer IP header を追加",
      "note": "Store router は inner IP packet 全体を AES-GCM で暗号化し、ESP IP protocol 50 と outer header (src 198.51.100.20 -> dst 203.0.113.10) を付けます。Internet から見えるのは gateway IP だけです。"
    },
    {
      "active": [
        "hq",
        "srv"
      ],
      "label": "Step 4: HQ が復号・完全性検証し 10.0.0.50 へ届ける",
      "note": "HQ は #pkts decaps と #pkts decrypt を増やし、outer ESP tunnel header を外して元の private packet を HQ order server 10.0.0.50 に転送します。"
    }
  ]
}
```

```text
interface Tunnel10
 ip address 172.31.10.1 255.255.255.252
 tunnel source GigabitEthernet0/0/0
 tunnel destination 198.51.100.20
 tunnel mode ipsec ipv4
 tunnel protection ipsec profile STORE-VPN
```

```text
HQ# show crypto ikev2 sa
 Tunnel-id Local             Remote            Status
 1         203.0.113.10/500  198.51.100.20/500 READY

HQ# show crypto ipsec sa peer 198.51.100.20
    #pkts encaps: 15420, #pkts encrypt: 15420
    #pkts decaps: 15391, #pkts decrypt: 15391
```
