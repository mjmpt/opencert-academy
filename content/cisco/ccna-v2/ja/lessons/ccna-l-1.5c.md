---
id: ccna-l-1.5c
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.5]
lang: ja
title: "ワイヤレスセキュリティプロトコル：Open、WEP、WPA、WPA2、WPA3、802.1X、PMF"
summary: "Wi-Fi の認証と暗号化の仕組み、旧式プロトコルが危険な理由、および SSID ごとに Personal または Enterprise セキュリティを選ぶ基準を学びます。"
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.wi-fi.org/discover-wi-fi/security
    title: "Wi-Fi Alliance, Security"
    checked: 2026-11-23
    expect: ["WPA3"]
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN"
    checked: 2026-11-23
    expect: ["Wireless LAN"]
  - url: https://csrc.nist.gov/pubs/sp/800/153/final
    title: "NIST SP 800-153, Guidelines for Securing Wireless Local Area Networks"
    checked: 2026-11-23
    expect: ["wireless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief セキュリティ監査指摘：社員 300 人が 1 つの WPA2 パスフレーズを共有
コンプライアンス監査で 2 件の重大な指摘を受けました。社内 SSID が 300 人の社員で共有する WPA2-Personal パスフレーズ（退職者が出ても一度も変更なし）になっており、ゲスト SSID はロビーの壁に 4 年前の固定キーが貼られたままです。一方で倉庫では WPA2-AES にしか対応しない旧型ハンディスキャナがまだ稼働しています。WPA3-Enterprise（802.1X）、Enhanced Open（OWE）、および隔離されたレガシ VLAN を組み合わせて 3 つの SSID すべてを再設計する必要があります。
:::

## 無線世代ごとの認証と暗号化

すべての無線セキュリティプロファイルは、**認証**（誰が BSS に参加できるかを証明する）と**暗号化**（クライアントと AP 間の無線フレームを保護する）という 2 つの別個の機能を制御します。

| プロトコル | 暗号方式／暗号化 | 現状と試験ルール |
|---|---|---|
| **Open** | なし（平文の無線フレーム） | 誰でも通信を盗聴可能。キャプティブポータル専用でも **OWE** を優先 |
| **WEP** | 短い 24 ビット IV を使う RC4 | 数分で**完全に解読可能**。決して使用しない |
| **WPA** | TKIP（RC4 ラッパー） | **非推奨**。脆弱であり 802.11n/ac/ax の高速レートも無効化される |
| **WPA2** | **AES-CCMP** | 広く普及したベースライン。強力な PSK または 802.1X Enterprise で安全 |
| **WPA3** | **AES-CCMP / GCMP** ＋ **PMF 必須** | 現行標準。**6 GHz では必須** |

### 試験で問われる WPA3 の主な進化点

- **SAE（Simultaneous Authentication of Equals）**：WPA2-Personal の脆弱な 4-way PSK ハンドシェイクをドラゴンフライ鍵交換に置き換え、**オフライン辞書攻撃**を遮断するとともに**前方秘匿性（forward secrecy）**（後からパスフレーズが漏れても過去のパケットキャプチャを復号できない）を提供します。
- **PMF 必須化（Protected Management Frames、IEEE 802.11w）**：管理フレームを暗号保護し、偽装された Deauthentication／Disassociation フラッド攻撃を阻止します。
- **Enhanced Open（OWE：Opportunistic Wireless Encryption）**：オープンなゲストネットワーク上で共有パスワードを求めずに端末ごとの通信を自動暗号化します。
- **WPA3-Enterprise 192 ビットモード**：厳しい規制要件を持つ高セキュリティ環境向けに暗号強度を引き上げます。
- **Transition モード**：移行期間中に 1 つの SSID で WPA2 と WPA3 の両クライアントを収容できます（セキュリティ水準は WPA2 クライアントの上限に揃います）。

### 802.1X Enterprise における EAP 方式の比較

300 人の社員を共有パスフレーズから **WPA2/WPA3-Enterprise** へ移行する際は、サプリカントと RADIUS サーバの間で使う **EAP（Extensible Authentication Protocol）** 方式を選定します。
- **EAP-TLS**：**相互 X.509 デジタル証明書**（RADIUS サーバと全クライアント端末の双方が信頼できる証明書を保持）を使用します。フィッシングやシフト途中のパスワード期限切れが起きないため、NIST SP 800-153 や企業の CCNA 設計における最上位標準です。
- **PEAP（Protected EAP）** と **EAP-TTLS**：まず**サーバ側証明書**で暗号化 TLS トンネルを張り、そのトンネル内でユーザー名とパスワード（`MSCHAPv2`）を安全に送信します。クライアント PKI なしで導入しやすい反面、端末側で不正 AP を掴まないよう RADIUS サーバ証明書の検証を必須にする必要があります。
- **MAC 認証バイパス（MAB）／PSK 分離**：802.1X を動かせないヘッドレスプリンタや旧型倉庫スキャナは、WPA2-AES を使う別の制限付き SSID（`IOT-LAB`）へ隔離し、厳格なファイアウォール ACL を掛けて社内サブネットへ一切触れさせません。

## Personal（PSK/SAE）対 Enterprise（802.1X / RADIUS）構成

**Personal モード**では全クライアントが 1 つの鍵を共有するため、退職者 1 人を無効化するだけで全端末の鍵更新が必要になります。**Enterprise モード（IEEE 802.1X）** では、ユーザーまたは端末ごとに **EAP**（相互証明書の **EAP-TLS** が最も強力、**PEAP** はサーバ証明書 TLS トンネル内で ID／パスワードを保護）で個別認証を行います。

```oca-walkthrough
{
  "id": "ccna-l-1-5c-8021x-flow",
  "mode": "flow",
  "title": "IEEE 802.1X / RADIUS エンタープライズ無線認証フロー",
  "caption": "Supplicant、Authenticator（AP/WLC）、および Authentication Server（RADIUS）が EAP-TLS 資格情報を検証し、動的 VLAN を割り当て、セッション固有の暗号鍵を導出する流れ。",
  "trademark": "Original OpenCert Academy instructional diagram based on IEEE 802.11 / 802.1X wireless security standards. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "nodes": [
    { "id": "supp", "label": "Supplicant", "sub": "クライアント PC／スマホ" },
    { "id": "auth", "label": "Authenticator", "sub": "AP + WLC（ポート遮断中）" },
    { "id": "rad", "label": "Authentication Server", "sub": "RADIUS (UDP 1812/1813)" },
    { "id": "vlan", "label": "許可 VLAN", "sub": "セッション固有鍵が有効" }
  ],
  "edges": [
    { "from": "supp", "to": "auth" },
    { "from": "auth", "to": "rad" },
    { "from": "rad", "to": "auth" },
    { "from": "auth", "to": "vlan" }
  ],
  "steps": [
    {
      "active": ["supp", "auth"],
      "label": "ステップ 1：クライアントがアソシエートし EAP フレームのみ許可",
      "note": "クライアント（Supplicant）が CORP SSID へ接続します。AP/WLC（Authenticator）は通常の IP トラフィックに対して制御ポートを閉じ、EAPOL 認証フレームだけを通します。"
    },
    {
      "active": ["auth", "rad"],
      "label": "ステップ 2：Authenticator が EAP を RADIUS（UDP 1812）に封入して中継",
      "note": "WLC はクライアントの EAP ID と証明書／資格情報交換を RADIUS パケットへカプセル化し、UDP 1812 で Authentication Server へ送信します（アカウンティングは UDP 1813）。"
    },
    {
      "active": ["rad", "auth"],
      "label": "ステップ 3：RADIUS が資格情報を検証し Access-Accept を返送",
      "note": "EAP-TLS ではサーバとクライアント双方が証明書を検証します。成功すると RADIUS は Access-Accept とともに動的 VLAN 20 などの属性およびセッション鍵情報を返します。"
    },
    {
      "active": ["supp", "vlan"],
      "label": "ステップ 4：セッション固有の AES 鍵が導入されデータポートが開通",
      "note": "クライアントと AP がセッション単位の暗号鍵を導出し、VLAN 20 向けの通常 IP 通信を開放します。退職時はディレクトリアカウント停止または証明書失効だけで遮断できます。"
    }
  ]
}
```

## セグメント化された SSID 設計とスイッチポート設定

| SSID | 利用者 | 推奨セキュリティとセグメンテーション |
|---|---|---|
| **`CORP`** | 社員および管理対象ノート PC | **WPA3-Enterprise**（または WPA2-Enterprise AES）＋ 802.1X **EAP-TLS**、VLAN 20 |
| **`IOT-LAB`** | レガシ WPA2 専用スキャナ | 専用 SSID、**WPA2-Personal（AES-CCMP）** 強固なランダム鍵、隔離 VLAN 40＋厳格な FW ACL |
| **`GUEST`** | 来訪者 | **Enhanced Open（OWE）**＋キャプティブポータル、クライアント分離、インターネット専用 VLAN 99 |

複数の SSID を現地 VLAN へ直接スイッチングする FlexConnect や自律型 AP では、AP 管理 VLAN を**ネイティブ VLAN** とした **802.1Q トランク**をスイッチポートに設定します。

```text
SW1(config)# interface GigabitEthernet1/0/22
SW1(config-if)# description AP-FLEX-LOBBY
SW1(config-if)# switchport mode trunk
SW1(config-if)# switchport trunk native vlan 50
SW1(config-if)# switchport trunk allowed vlan 20,40,50,99
```

### 認証障害と DHCP／VLAN 障害の切り分け

- クライアントが**接続／アソシエーション自体を完了できない** -> 認証または暗号方式の障害（鍵誤り、信頼されない RADIUS 証明書、古い端末との WPA3 専用不一致、EAP タイムアウト）。まず **RADIUS サーバログ**を確認します。
- クライアントが **SSID への参加は成功したのに `169.254.x.x`（IP 未取得）になる** -> 無線セキュリティは**通過済み**。SSID 対 VLAN のマッピング、AP トランクの許可 VLAN、または DHCP リレーを確認します。

### 変更ウィンドウでの検証とレガシ端末移行計画

朝の始業時に 300 台のノート PC を締め出さずに WPA3 と 802.1X を展開するには、次の順序を守ります。
1. **サプリカントプロファイルと CA 信頼の事前配布**：`CORP` SSID を切り替える前に、MDM（Intune、Jamf、GPO）で社内 RADIUS ルート CA と EAP-TLS クライアント証明書を全端末へ配布します。
2. **先にパイロット SSID で試験**：対象パイロットグループの Windows、macOS、iOS 端末で RADIUS の `Access-Accept` ログ、動的 VLAN 20 割当、および `GUEST` のクライアント分離動作を確認します。
3. **`CORP` を弱体化させずレガシ IoT／スキャナを分離**：旧型倉庫スキャナは `IOT-LAB`（`WPA2-AES`、VLAN 40）へ収容し、社員用ノート PC は **PMF** 有効の **WPA3-Enterprise** または **WPA2/WPA3-Enterprise** に維持します。
4. **FlexConnect 対 Local AP の有線スイッチポート検証**：すべての FlexConnect AP 接続ポートで `show interfaces trunk` が `20,40,50,99` とネイティブ VLAN `50` を許可しており、RADIUS から返される動的 VLAN がトランクで遮断されないことを確認します。

### 試験選択肢の見極め：ワイヤレスセキュリティの罠

試験シナリオでは次の 4 つの区別を明確に保ってください。
- **Personal（SAE / PSK）対 Enterprise（802.1X）**：ユーザー単位の説明責任、退職時の自動アクセス剥奪、またはロールに応じた動的 VLAN 割当を求める問題では、必ず **802.1X Enterprise** を選び、WPA2/WPA3-Personal は除外します。
- **共有パスワードなしのゲスト Wi-Fi**：従来型 Open（平文）ではなく **Enhanced Open（OWE）** を選び、来訪者ごとの無線通信を自動暗号化します。
- **WEP と TKIP が監査で不合格になる理由**：WEP（RC4＋24 ビット IV）と WPA-TKIP は暗号学的に破綻／非推奨であるだけでなく、802.11n/ac/ax 無線機を低速な `54 Mbps` レガシレートへ強制フォールバックさせます。
- **RADIUS の UDP ポート**：認証／認可は **UDP 1812**（旧 1645）、アカウンティングは **UDP 1813**（旧 1646）であり、CAPWAP の **UDP 5246/5247** とは別です。

新入社員が `CORP`（WPA3-Enterprise）へ接続したところ「接続済み、インターネットなし」と表示され、IP が `169.254.18.92` になっています。RADIUS ログには `VLAN 20` を返す `Access-Accept` が記録されています。

:::predict 確認前の診断：RADIUS 障害とスイッチトランク障害のどちらでしょうか？
無線認証は**完全に成功**しています。障害は下流のレイヤ 2／レイヤ 3 にあり、FlexConnect AP スイッチトランク（または WLC インターフェイス）で VLAN 20 が許可されているか、および VLAN 20 の DHCP リレー／スコープが機能しているかを確認してください。
:::

:::warning ワイヤレスセキュリティのよくある落とし穴
- **レガシ端末 1 台のために社内 SSID で WEP や WPA-TKIP を残す**：SSID 全体の安全性と速度を損ないます。旧型機器は専用の WPA2-AES SSID とファイアウォール付き VLAN へ隔離してください。
- **802.1X の 3 つの役割を混同する**：クライアント＝**Supplicant**、AP/WLC＝**Authenticator**、RADIUS＝**Authentication Server** です。
- **「ステルス SSID（Hide SSID）」をセキュリティ対策と思い込む**：クライアントのプローブ要求や管理フレームを見れば、Wi-Fi スキャナで即座に露出します。
- **PEAP/EAP-TLS で RADIUS サーバ証明書の検証を省く**：悪意ある偽装 AP（Evil Twin）に資格情報を抜き取られる原因になります。
- **ゲスト Wi-Fi を社員用 VLAN に入れる**：ゲストは必ず専用 VLAN へ隔離し、クライアント間通信分離と RFC 1918 社内ネットワーク遮断ルールを適用してください。
:::

:::exam-lens CCNA 200-301 v2.0 試験範囲 1.5 ワイヤレスセキュリティチェックリスト
- Open、WEP（RC4、破綻済み）、WPA（TKIP、非推奨）、WPA2（AES-CCMP）、WPA3（SAE、PMF 802.11w 必須、前方秘匿性、OWE、192 ビット Enterprise）を比較する。
- 802.1X の 3 役割（Supplicant、Authenticator、Authentication Server／RADIUS UDP 1812/1813）と、EAP-TLS（相互証明書）対 PEAP を識別する。
- セグメント化された SSID（`CORP`、`IOT-LAB`、`GUEST`）を設計し、アソシエーション／EAP 失敗と認証後 VLAN／DHCP 失敗を切り分ける。
:::
