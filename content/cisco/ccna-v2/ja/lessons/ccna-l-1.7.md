---
id: ccna-l-1.7
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.7]
lang: ja
title: "IOS における DHCPv4：DORA、サーバプール、リレーエージェント、トラブルシューティング"
summary: "クライアントが IPv4 アドレスを取得する流れ、IOS DHCP サーバとリレーの設定方法、そしてリースが取得できない原因の切り分け手順を学びます。"
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-23
    expect: ["DHCPDISCOVER"]
  - url: https://www.rfc-editor.org/rfc/rfc2132
    title: "RFC 2132, DHCP Options and BOOTP Vendor Extensions"
    checked: 2026-11-23
    expect: ["DHCP Options"]
  - url: https://www.rfc-editor.org/rfc/rfc3046
    title: "RFC 3046, DHCP Relay Agent Information Option"
    checked: 2026-11-23
    expect: ["Relay Agent Information"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 倉庫切替アラート：新設 VLAN 40 のスキャナがすべて `169.254.x.x` のまま
倉庫 VLAN 40（`10.40.0.0/24`）を開通させた直後、すべてのバーコードスキャナが `169.254.x.x` の APIPA アドレスで起動してしまいました。企業の DHCP サーバ（`10.10.10.5`）はレイヤ 3 ルータ境界を越えた中央データセンターにあり、`Vlan40` にはリレー設定が入っていません。一方、自身の DHCP サーバを動かしている小規模拠点ルータでは、誰かが動的プール内の IP をプリンタに静的設定したため IP 競合が報告されています。
:::

## 4 ステップ DORA 交換とサブネット間 DHCP リレー（`giaddr`）

DHCPv4（RFC 2131）は **UDP ポート 67**（サーバおよびリレー）と **UDP ポート 68**（クライアント）を使用します。起動直後のクライアントは `DHCPDISCOVER` を `255.255.255.255` 宛てブロードキャストで送信し、**ルータはレイヤ 3 ブロードキャストを転送しない**ため、別サブネットにある DHCP サーバを使うにはクライアント側ゲートウェイインターフェイス上に **DHCP リレーエージェント（`ip helper-address`）** が不可欠です。

```oca-walkthrough
{
  "id": "ccna-l-1-7-dhcp-dora-flow",
  "mode": "flow",
  "title": "レイヤ 3 ルータを越えるリレー付き DHCPv4 DORA 交換",
  "caption": "Vlan40 上の ip helper-address がローカルブロードキャスト DHCPDISCOVER を giaddr=10.40.0.1 付きのユニキャストへ変換し、遠隔サーバが正しい 10.40.0.0/24 スコープを選択する流れ。",
  "trademark": "Original OpenCert Academy instructional diagram based on RFC 2131 DHCPv4 and Cisco IOS XE relay behavior. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "nodes": [
    { "id": "cli", "label": "スキャナ (VLAN 40)", "sub": "0.0.0.0 -> UDP 68" },
    { "id": "rel", "label": "SW-CORE SVI Vlan40", "sub": "10.40.0.1 + helper-address" },
    { "id": "srv", "label": "DHCP サーバ", "sub": "10.10.10.5 (UDP 67)" },
    { "id": "lease", "label": "有効なリース", "sub": "10.40.0.37/24 + GW + DNS" }
  ],
  "edges": [
    { "from": "cli", "to": "rel" },
    { "from": "rel", "to": "srv" },
    { "from": "srv", "to": "rel" },
    { "from": "rel", "to": "lease" }
  ],
  "steps": [
    {
      "active": ["cli", "rel"],
      "label": "1. D - Discover（VLAN 40 上のブロードキャスト）",
      "note": "クライアントは 0.0.0.0（UDP 68）から 255.255.255.255（UDP 67）へ DHCPDISCOVER を送ります。リレーがなければルータ SVI はこのブロードキャストを破棄します。"
    },
    {
      "active": ["rel", "srv"],
      "label": "2. リレーがユニキャストへ変換し giaddr = 10.40.0.1 を刻印",
      "note": "ip helper-address 10.10.10.5 が宛先 IP を 10.10.10.5 へ書き換え、送信元 IP と giaddr フィールドに 10.40.0.1 をセットするため、サーバは 10.40.0.0/24 プールから払い出すべきと判断できます。"
    },
    {
      "active": ["srv", "rel"],
      "label": "3. O - Offer をリレー（10.40.0.1）へ返送",
      "note": "DHCP サーバは giaddr を確認して空きアドレス 10.40.0.37 と各種オプション（Option 3 GW、Option 6 DNS、Option 51 リース時間）を選び、10.40.0.1 宛てユニキャストで DHCPOFFER を返して VLAN 40 へ届けます。"
    },
    {
      "active": ["cli", "lease"],
      "label": "4. R & A - Request（ブロードキャスト）-> Acknowledge（リース確定）",
      "note": "クライアントは 10.40.0.37 を受諾する DHCPREQUEST をブロードキャストし（他の DHCP サーバの提案を辞退）、サーバが DHCPACK で確定します。更新はリース期間の 50%（T1）、再バインドは 87.5%（T2）で始まります。"
    }
  ]
}
```

CCNA で押さえるべき主要 DHCPv4 オプション：
- **Option 3**：デフォルトルータ（ゲートウェイ）
- **Option 6**：DNS サーバ
- **Option 15**：DNS ドメイン名
- **Option 43**：無線 AP による WLC IP の検出
- **Option 51**：リース時間（Cisco IOS の既定値は **1 日**、T1 更新 = **50%**、T2 再バインド = **87.5%**）
- **Option 82**（RFC 3046）：リレーエージェント情報（スイッチポート／サーキット ID）
- **Option 150**：Cisco IP 電話向け TFTP サーバ IP

## リレー、サーバ、クライアントとしての Cisco IOS XE 設定

### 1. DHCP リレー（クライアント側 SVI への `ip helper-address` 設定）

```text
SW-CORE(config)# interface Vlan40
SW-CORE(config-if)# ip address 10.40.0.1 255.255.255.0
SW-CORE(config-if)# ip helper-address 10.10.10.5
SW-CORE(config-if)# no shutdown
```

`ip helper-address` は既定で DHCP 67/68、TFTP 69、DNS 53、NetBIOS 137/138、TACACS 49、Time 37 など **8 種類の UDP ブロードキャストサービス**を転送する点に注意してください。セキュリティ方針上 DHCP のみに絞る場合は `no ip forward-protocol udp <port>` で不要ポートを遮断します。

### リレーエージェントの `giaddr`、複数スコープ、DHCP スヌーピングとの連携

大規模キャンパスでサブネット間 DHCP が確実に動く背景には、2 つの設計上の仕組みがあります。
- **`giaddr` が正確なプールを選ぶ仕組み**：1 台の中央 DHCP サーバ（`10.10.10.5`）で数十の VLAN（`10.20.0.0/24`、`10.30.0.0/24`、`10.40.0.0/24`）を同時に収容できるのは、リレールータが受信元クライアント SVI のアドレス（`10.40.0.1`）を中継後の `DHCPDISCOVER` の **`giaddr`（Gateway IP Address）** フィールドへ刻印するためです。サーバは `10.40.0.1` に合致するスコープを選び、`10.40.0.37/24` を確保して `10.40.0.1` へ `DHCPOFFER` をユニキャスト返送します。
- **除外設定とプール作成の順序**：IOS XE ルータをローカル DHCP サーバとして使う場合は、必ず `ip dhcp pool` の `network` 範囲を定義する**前に** **`ip dhcp excluded-address`** を設定してください（または後から競合バインディングをクリアします）。そうしないと、ルータが自身の SVI ゲートウェイ `.1` や静的サーバ `.10` を起動直後に誤って払い出してしまいます。
- **DHCP スヌーピングの信頼境界**：`ip dhcp snooping` が動くアクセススイッチはクライアントポートを **untrusted（非信頼）** として扱い、untrusted ポートから届く `DHCPOFFER` や `DHCPACK` を不正 DHCP サーバ対策としてすべて破棄します。`ip helper-address` が正しくても、`SW-CORE` 側のアップリンクポートで **`ip dhcp snooping trust`** を忘れると正規リースも通らなくなります。

### 2. IOS XE ローカル DHCP サーバ（先に除外設定、次にプール）

```text
BR1(config)# ip dhcp excluded-address 192.168.40.1 192.168.40.20
BR1(config)# ip dhcp pool USERS
BR1(dhcp-config)# network 192.168.40.0 255.255.255.0
BR1(dhcp-config)# default-router 192.168.40.1
BR1(dhcp-config)# dns-server 10.10.10.53 10.10.10.54
BR1(dhcp-config)# domain-name corp.example
BR1(dhcp-config)# lease 3
```

プール競合の恐れなく静的プリンタ用予約を行うには、**手動ホストバインディング**（`host 192.168.40.15 255.255.255.0` ＋ `hardware-address` または `client-identifier`）を作成します。ルータの WAN インターフェイス自身を DHCP クライアントにして IP を取得させるには、そのインターフェイス上で **`ip address dhcp`** を設定します。

### 3. 必須の検証コマンドと IP 競合診断

```text
BR1# show ip dhcp binding
IP address      Client-ID/Hardware address   Lease expiration        Type
192.168.40.21   0100.1a2b.3c4d.5e            Dec 02 2026 08:14 AM    Automatic

BR1# show ip dhcp pool USERS
 Total addresses : 254   Leased : 2   Excluded : 20

BR1# show ip dhcp conflict
```

IOS DHCP サーバは IP を提案する前にそのアドレスへ ping を打ち、静的設定された機器から応答があると **`show ip dhcp conflict`** に記録してその IP の払い出しを停止します。競合復旧では 2 点に留意してください。まず静的プリンタを動的プールの外へ移す（または明示的な `ip dhcp excluded-address` とホスト予約を設定する）こと、そして重複機器を撤去した後に特権 EXEC モードで **`clear ip dhcp conflict *`**（または特定 IP 指定）を実行して健全なアドレスをプールへ戻すことです。

### リース更新タイマー（`T1` と `T2`）およびオプション検証

通常運用では、クライアントは毎回ブロードキャスト `DHCPDISCOVER` を流さずに 2 段階の更新タイマーでリースを延長します。
- **リース期間の 50%（`T1`）時点**：クライアントは現在のリースを発行した DHCP サーバ IP 宛てに**ユニキャストの `DHCPREQUEST`** を送り、静かにリース期間を延長します。
- **リース期間の 87.5%（`T2`）時点**：`T1` に対して応答が得られない場合（例：プライマリ DHCP サーバ停止）、クライアントは残存する同期済みサーバを探すため **`DHCPREQUEST` をブロードキャスト**し、100% 期限切れになる前に更新を試みます。

### 試験選択肢の見極め：DORA のどこが壊れているか切り分ける

CCNA の問題文で「ある VLAN では正常なのに別の VLAN の端末だけ `169.254.x.x` になる」とあったら、次の選択肢の差異を確認してください。
- **VLAN 10 のローカルサーバ配下では動くのに L3 境界を越えた VLAN 40 で失敗する**：`interface Vlan40` 上の **`ip helper-address`** 欠落（またはクライアント側 SVI ではなくサーバ側アップリンクに誤配置）。
- **クライアントは IP を受け取りローカル端末へ ping できるがリモートサブネットへ届かない**：DHCP プール内の **`default-router`**（Option 3）欠落。
- **社内サーバではなく不正なノート PC から IP を受け取る**：アクセス VLAN 上の **`ip dhcp snooping`** 欠落（逆に正規オファーが消える場合はサーバ／リレー側アップリンクの **`ip dhcp snooping trust`** 欠落）。
- **プールが `254` 中 `Leased = 234`、`Excluded = 20`、さらに `show ip dhcp conflict` に 5 件記録**：スコープ枯渇または競合枯渇。期限切れリースや競合を回収するかサブネットを拡張します。

## 体系的な 5 項目 DHCP 障害チェックリスト

1. **アクセス VLAN とトランク経路**：`show vlan brief`、`show interfaces trunk`（そもそも `DHCPDISCOVER` が SVI まで届いているか）。
2. **リレーの配置**：`show running-config interface Vlan40`（`ip helper-address` がアップリンクではなく**クライアント側**インターフェイスにあるか）。
3. **サーバ側スコープと枯渇**：`show ip dhcp pool`（`giaddr` に合致するスコープがあるか、空きアドレスは残っているか、`show ip dhcp conflict` はどうか）。
4. **`giaddr` への戻り経路**：遠隔 DHCP サーバ側に `10.40.0.1` への戻りルートがあるか。
5. **隠れた L2 遮断（DHCP スヌーピング）**：アクセススイッチで DHCP スヌーピングが有効になっていて DHCP サーバ／リレー側アップリンクに **`ip dhcp snooping trust`** が付いていない場合、スイッチはすべての `DHCPOFFER` と `DHCPACK` を無音で破棄します。

`SW-CORE` のデータセンター側アップリンク `Gi1/0/48` に `ip helper-address 10.10.10.5` を設定してしまい、`interface Vlan40` には入れていません。

:::predict 確認前の診断：`ip helper-address` を入れたのに、なぜスキャナがまだ `169.254.x.x` のままなのでしょうか？
`DHCPDISCOVER` ブロードキャストは **`Vlan40`** に到着し、`Gi1/0/48` へ届く前にその場で破棄されます。**`ip helper-address`** は必ず**クライアント側**のルータインターフェイスまたは SVI（`interface Vlan40`）に設定してください。
:::

:::warning DHCPv4 のよくある落とし穴
- **サーバ側アップリンクに `ip helper-address` を設定する**：ブロードキャストが着信する**クライアント側**のインターフェイス／SVI に置く必要があります。
- **ゲートウェイや静的サーバ用に `ip dhcp excluded-address` を入れ忘れる**：IP 重複障害を起こし、`show ip dhcp conflict` を埋め尽くします。
- **IOS DHCP プールで `default-router` を省く**：クライアントは有効な IP を得てローカル通信はできますが、リモートサブネットへ一切出られません。
- **DHCP スヌーピング下の非信頼アップリンクを見落とす**：非信頼のままのトランクは正規の `DHCPOFFER` パケットも黙って落とします。
- **UDP 67 と UDP 68 を取り違える**：**サーバ = UDP 67**、**クライアント = UDP 68** です。
:::

:::exam-lens CCNA 200-301 v2.0 試験範囲 1.7 DHCPv4 チェックリスト
- 4 ステップの **DORA** シーケンス（Discover ブロードキャスト、Offer、Request ブロードキャスト、Ack）、UDP ポート（サーバ `67` / クライアント `68`）、リースタイマー（`T1=50%`, `T2=87.5%`）、主要オプション（`3, 6, 15, 43, 51, 82, 150`）を辿る。
- IOS XE DHCP サーバ（`ip dhcp excluded-address`、`ip dhcp pool`、`network`、`default-router`、`dns-server`）、リレー（`ip helper-address`＋`giaddr` の役割）、クライアント（`ip address dhcp`）を設定する。
- `show ip dhcp binding`、`show ip dhcp pool`、`show ip dhcp conflict`、トランク確認、DHCP スヌーピングの trust 検証を用いて障害を切り分ける。
:::
