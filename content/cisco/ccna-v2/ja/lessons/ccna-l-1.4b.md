---
id: ccna-l-1.4b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.4]
lang: ja
title: "IPv6 アドレス割当：SLAAC、修正 EUI-64、DHCPv6、およびトラブルシューティング"
summary: "ホストが SLAAC や DHCPv6 で IPv6 アドレスを取得する仕組み、MAC アドレスから修正 EUI-64 でインターフェイス ID を作る方法、利用可能なアドレスがないホストの診断手順を学びます。"
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture"
    checked: 2026-11-23
    expect: ["Modified EUI-64"]
  - url: https://www.rfc-editor.org/rfc/rfc4862
    title: "RFC 4862, IPv6 Stateless Address Autoconfiguration"
    checked: 2026-11-23
    expect: ["Stateless Address Autoconfiguration"]
  - url: https://www.rfc-editor.org/rfc/rfc8415
    title: "RFC 8415, Dynamic Host Configuration Protocol for IPv6 (DHCPv6)"
    checked: 2026-11-23
    expect: ["Dynamic Host Configuration Protocol for IPv6"]
  - url: https://www.rfc-editor.org/rfc/rfc4861
    title: "RFC 4861, Neighbor Discovery for IP version 6"
    checked: 2026-11-23
    expect: ["Neighbor Discovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief キャンパス IPv6 チケット：ノート PC はグローバルアドレスを取得したのに、Linux サーバだけリンクローカル止まり
VLAN 10 で IPv6 を有効化した直後、Windows と macOS のノート PC は `2001:db8:acad:10::` のグローバルアドレスを取得して IPv6 サイトへすぐ接続できましたが、新しい Linux サーバは `FE80::` リンクローカルアドレスしか持っていません。一方でセキュリティ部門からは、なぜノート PC の IPv6 アドレスが定期的に変わるのか、集中管理型 DHCPv6 リースへ強制するにはどうすればよいかと質問されています。SLAAC、修正 EUI-64 のビット反転、Router Advertisement（RA）フラグ、および重複アドレス検出（DAD）を押さえればすべて解決できます。
:::

## 3 つの動的／静的 IPv6 アドレッシングモデル

| 割当モデル | GUA を生成する主体 | DNS／ドメインを提供する主体 | デフォルトゲートウェイの取得元 |
|---|---|---|---|
| **静的設定（Static）** | 管理者が手動設定 | 管理者が手動設定 | 手動設定（または RA） |
| **SLAAC のみ**（RFC 4862） | ホストが `/64` RA プレフィックス＋64 ビット IID を結合 | RA 内の RDNSS オプション（または手動） | **RA に含まれるルータの `FE80::` リンクローカルアドレス** |
| **ステートレス DHCPv6** | ホストが **SLAAC** で生成（`A=1, M=0, O=1`） | **DHCPv6 サーバ**（DNS、ドメイン、NTP） | **RA に含まれるルータの `FE80::` リンクローカルアドレス** |
| **ステートフル DHCPv6**（RFC 8415） | **DHCPv6 サーバ**が払い出し・追跡（`M=1`） | **DHCPv6 サーバ** | **RA に含まれるルータの `FE80::` リンクローカルアドレス** |

**最重要 CCNA 知識**：**DHCPv6 は決してデフォルトゲートウェイを配布しません**。SLAAC、ステートレス DHCPv6、ステートフル DHCPv6 のいずれを使う場合でも、クライアントは常にルータの **ICMPv6 Router Advertisement（RA）** からデフォルトルータを学習し、そのゲートウェイアドレスはルータの **`FE80::` リンクローカルアドレス**になります。

### 運用比較：ステートレス対ステートフル対リレースコープ

どの動的 IPv6 モデルを選ぶかは、監査要件と運用管理のニーズで決まります。
- **SLAAC のみ**は、RA 内の RDNSS で DNS リゾルバを配れれば十分な管理対象外 IoT やゲストセグメントに適しています（集中リース管理台帳は不要）。
- **ステートレス DHCPv6（`A=1, M=0, O=1`）** は、クライアント自身の SLAAC による高速なアドレス生成を残しつつ、集中管理された DNS サフィックス、NTP サーバ、VoIP オプションを DHCPv6 サーバから取得します。
- **ステートフル DHCPv6（`M=1`、SLAAC を止める場合はプレフィックスに `no-autoconfig` を併用）** は、企業 DHCPv4 と同様に MAC／DUID 識別子と払い出しアドレスを紐づけた明示的なリースバインディング表（`show ipv6 dhcp binding`）をセキュリティ部門へ提供します。なお `ipv6 nd prefix` で `no-autoconfig` を付けないと、多くのクライアントは `A=1` のまま動作して SLAAC アドレスとステートフル DHCPv6 リースの*両方*を同時に取得します。

## SLAAC の動作と修正 EUI-64 による 64 ビット IID 生成

1. ホストは自身の `FE80::` リンクローカルアドレスを生成し、自身の仮 IP 宛てに ICMPv6 Neighbor Solicitation を送る**重複アドレス検出（DAD）**で一意性を確認します。
2. ホストは `FF02::2`（全ルータ）へ **Router Solicitation（RS）** を送信するか、定期的な **Router Advertisement（RA）**（IOS XE の既定値は 200 秒間隔）を待ちます。
3. ルータは **`/64` プレフィックス**とともに **A（Autonomous）**、**M（Managed）**、**O（Other）** フラグを含む RA を返します。
4. ホストは 64 ビットの**インターフェイス識別子（IID）**（**修正 EUI-64** またはランダム化された **RFC 4941/8981 プライバシーアドレス**。これがノート PC の発信 IPv6 アドレスが定期的に変わる理由です）を付与し、DAD を通した上でルータのリンクローカル IP をデフォルトゲートウェイとして登録します。

### 修正 EUI-64 の 3 ステップ機械的計算

48 ビット MAC アドレス `00:1A:2B:3C:4D:5E` を例に計算します。
1. **半分に分割する**：`001A2B` と `3C4D5E`。
2. **中央に `FFFE` を挿入する**：`001A:2BFF:FE3C:4D5E`。
3. **第 7 ビット（U/L ビット、第 1 バイトの 2 桁目の重み `2`）を反転する**：
   - 第 1 バイト = `00`（`0000 0000`） -> 第 7 ビットを反転 -> `0000 0010` = **`02`**（2 番目の 16 進ニブルに **`XOR 2`** するだけ！）。
   - 生成された IID：`021A:2BFF:FE3C:4D5E` -> `2001:db8:acad:10::/64` と結合すると **`2001:db8:acad:10:21a:2bff:fe3c:4d5e`** になります。
   - ニブル早見ショートカット（`XOR 2`）：`0<->2`、`1<->3`、`4<->6`、`5<->7`、`8<->A`、`9<->B`、`C<->E`、`D<->F`（たとえば `A4` はそのまま `A6` へ反転します）。

IOS XE では `ipv6 address 2001:db8:acad:10::/64 eui-64` を使うと、ルータインターフェイス自身の IID も修正 EUI-64 で生成できます。

## IOS XE での RA フラグ、DHCPv6 プール、リレー設定

```text
! ステートレス DHCPv6（IP は SLAAC、DNS は DHCPv6）
R1(config)# ipv6 dhcp pool USERS-V6
R1(config-dhcpv6)# dns-server 2001:db8:acad:30::53
R1(config-dhcpv6)# domain-name corp.example
R1(config-dhcpv6)# exit
R1(config)# interface Vlan10
R1(config-if)# ipv6 address 2001:db8:acad:10::1/64
R1(config-if)# ipv6 nd other-config-flag          ! O=1 を設定（ステートレス DHCPv6）
R1(config-if)# ipv6 dhcp server USERS-V6
```

- **ステートフル DHCPv6（`M=1`）** には **`ipv6 nd managed-config-flag`** を設定し（必要なら `ipv6 nd prefix <prefix> no-autoconfig` で SLAAC を抑止）、プール内に `address prefix` を指定します。
- DHCPv6 サーバが別サブネットにある場合、クライアントが **`FF02::1:2`** へ送る DHCPv6 メッセージを届けるためクライアント側 SVI にリレーを設定します：**`ipv6 dhcp relay destination 2001:db8:acad:30::67`**。

### RA フラグの確認と Linux サーバチケットの解決

```text
R1# show ipv6 interface Vlan10
  Hosts use stateless autoconfig for addresses.
  Hosts use DHCP to obtain other configuration.
  ND router advertisements are sent every 200 seconds
```

ホストが `FE80::` しか持たない場合のチェックリスト：
1. ルータで **`ipv6 unicast-routing`** が有効になっており、該当 SVI から RA が送信されているか（`show ipv6 interface Vlan10`）。
2. 広告されているプレフィックス長が正確に **`/64`** で、**A フラグ**が立っているか。
3. ホスト OS の設定：サーバ向け Linux イメージではパケット転送や静的設定を想定して RA 受信（`net.ipv6.conf.eth0.accept_ra = 0`）を無効化しているケースがよくあります。
4. **DAD 失敗**（`show ipv6 interface` やホストログの `DUPLICATE` 状態）が起きていないか。重複した静的 IP は無効化されます。

### 変更ウィンドウでの検証と試験選択肢の見極め

IPv6 VLAN を本番展開する前に、`show ipv6 interface Vlan10` で RA の送信間隔と広告フラグ（`Hosts use stateless autoconfig` か、`M=1` 時の `Hosts use DHCP to obtain addresses` か）を必ず確認してください。クライアントが中央 DHCPv6 サーバと別 VLAN にある場合は、`ipv6 dhcp relay destination` が到達可能なサーバ IPv6 アドレスを指し、サーバ側にもリレー元サブネットへの戻り経路があることを確かめます。

CCNA 試験では、次の 3 つの定番ひっかけ選択肢を即座に切り分けてください。
- **EUI-64 のビット反転位置**：反転するのは常に**第 7 ビット**（第 1 バイト 2 桁目への `XOR 2`）であり、第 8 ビット（`XOR 1`）ではありません。
- **ゲートウェイの配布元**：DHCPv6 Option 3 が IPv6 デフォルトゲートウェイを配るとする選択肢は誤りです。常に Router Advertisement がルータの **`FE80::`** リンクローカルゲートウェイを供給します。
- **プライバシーアドレスと DHCPv6 リースの誤認**：Windows や macOS で一時 IPv6 アドレスが回転するのは短い DHCPv6 リース時間ではなく、SLAAC と併用される **RFC 4941 / 8981 プライバシー拡張**の仕様です。

プレフィックス `2001:db8:10:20::/64`、MAC アドレス `A4:11:22:33:44:55`。

:::predict 確認前の計算：修正 EUI-64 アドレスを求めてください
分割して `FFFE` を挿入すると `A411:22FF:FE33:4455`。第 7 ビット反転（`4 XOR 2 = 6`）により `A611:22FF:FE33:4455`。完全な短縮形 IPv6 アドレスは **`2001:db8:10:20:a611:22ff:fe33:4455`** となります。
:::

:::warning IPv6 SLAAC と DHCPv6 のよくある落とし穴
- **DHCPv6 がデフォルトゲートウェイを配ると期待する**：クライアントは常にルータの **ICMPv6 RA** からゲートウェイ（`FE80::`）を学習します。
- **EUI-64 で第 7 ビットではなく第 8 ビットを反転させる**：第 7 ビット反転は 2 桁目への **`XOR 2`**（`00 -> 02`、`A4 -> A6`）であり、`1` ではありません。
- **M フラグと O フラグを取り違える**：**`M=1`**（`managed-config-flag`）＝ステートフル DHCPv6（IP＋オプション）、**`O=1, M=0`**（`other-config-flag`）＝ステートレス DHCPv6（IP は SLAAC＋DNS 等は DHCPv6）。
- **`/48` や `/80` の LAN プレフィックスを広告して SLAAC を動かそうとする**：SLAAC には厳密に **`/64`** が必要です。
- **ノート PC の IPv6 アドレス変化を DHCP バグと誤認する**：現代の OS は発信通信用にランダム化された一時プライバシー IID を意図的に生成します。
:::

:::exam-lens CCNA 200-301 v2.0 試験範囲 1.4 IPv6 アドレス割当チェックリスト
- 任意の 48 ビット MAC アドレスから修正 EUI-64 インターフェイス ID（`FFFE` 挿入＋第 7 ビット U/L 反転）を正確に算出する。
- RA フラグ（`A`、`M`、`O`）を SLAAC のみ、ステートレス DHCPv6（`ipv6 nd other-config-flag`）、ステートフル DHCPv6（`ipv6 nd managed-config-flag`）に対応付け、ゲートウェイは常に RA の `FE80::` であることを押さえる。
- リンクローカル止まりのホスト（`ipv6 unicast-routing`、`/64` プレフィックス、ホスト側 `accept_ra`、DAD `DUPLICATE`、`ipv6 dhcp relay destination`）を診断する。
:::
