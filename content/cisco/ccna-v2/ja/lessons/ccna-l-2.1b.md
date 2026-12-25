---
id: ccna-l-2.1b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.1]
lang: ja
title: "802.1Q トランク：タギング、ネイティブ VLAN、許可 VLAN、DTP、Router-on-a-Stick"
summary: "1 本のリンクで複数の VLAN を運ぶトランクの仕組み、設定と検証コマンド、そしてネイティブ VLAN 不一致や許可 VLAN 削除で起きる障害を学びます。"
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3, Standard for Ethernet"
    checked: 2026-11-23
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief キャンパストランク障害：ネイティブ VLAN 不一致の syslog が出続ける中、VLAN 30 がアップリンクを越えられない
2 階スイッチ `SW-F2` をデータセンターのディストリビューションスイッチ `SW-DC` へ接続した直後、VLAN 10 と 20 は正常に通信できるのに VLAN 30 のユーザーだけサーバへ到達できず、syslog が `%CDP-4-NATIVE_VLAN_MISMATCH` で埋まっています。同時に、遠隔拠点では 3 つの VLAN 向けに Router-on-a-Stick サブインターフェイスを構成する必要があります。`show interfaces trunk` の 4 つの出力ブロックを読み解けば、すべての 802.1Q トランク障害を数秒で特定できます。
:::

## IEEE 802.1Q タギング、ネイティブ VLAN、許可 VLAN ルール

**IEEE 802.1Q トランク**は Ethernet フレームへ **4 バイトの 802.1Q ヘッダ**（`TPID 0x8100` ＋ 3 ビット 802.1p CoS 優先度 ＋ 1 ビット DEI ＋ **12 ビット VLAN ID**：利用可能 VLAN `1..4094`、通常範囲 `1..1005`、拡張範囲 `1006..4094`）を挿入することで、1 本の物理リンク上に複数の VLAN を通し、最大 Ethernet フレームサイズを `1518` バイトから `1522` バイトへ拡張します。

- **ネイティブ VLAN**：802.1Q トランク上で**タグなし（untagged）**のまま送信される単一の VLAN です（既定値は **VLAN 1**）。両端で**必ず一致**させる必要があります。不一致があると無音で **VLAN ホッピング／リーク**（VLAN 1 からタグなしで出たフレームが対向側では VLAN 999 に入ってしまう）が起き、`%CDP-4-NATIVE_VLAN_MISMATCH` や STP 不整合警告が繰り返されます。ベストプラクティスは未使用の専用ネイティブ VLAN（例：`999`）を両端で揃えて設定することです。
- **許可 VLAN リスト**：トランクは既定で VLAN `1..4094` すべてを許可します。`switchport trunk allowed vlan 10,20,30,999` で絞ると不要なブロードキャスト伝播を抑えられます。**最重要構文ルール**：稼働中のトランクへ新しい VLAN を追加するときは必ず **`add`** キーワード（`switchport trunk allowed vlan add 30`）を付けてください。`add` を省くと既存リスト全体が上書きされ、他のすべての VLAN が即座に遮断されます。

## DTP ネゴシエーション行列（Cisco Dynamic Trunking Protocol）

| スイッチ A のモード | スイッチ B `trunk` | スイッチ B `dynamic desirable` | スイッチ B `dynamic auto` | スイッチ B `access` |
|---|---|---|---|---|
| **`trunk`** | トランク | トランク | トランク | **不一致（通信不可）** |
| **`dynamic desirable`** | トランク | トランク | トランク | アクセス |
| **`dynamic auto`** | トランク | トランク | **アクセス（トランクにならない）** | アクセス |
| **`access`** | **不一致（通信不可）** | アクセス | アクセス | アクセス |

ハードニングのベストプラクティスとして DTP に頼らないでください。スイッチ間トランクには **`switchport mode trunk`** と **`switchport nonegotiate`** を明示し、ホストポートには **`switchport mode access`** を設定して不正端末がトランクを張れないようにします。（レガシ ISL 対応の旧型 Catalyst 機種では `switchport mode trunk` の前に `switchport trunk encapsulation dot1q` が必要です。）

### `show interfaces trunk` の 4 つのブロックを体系的に読む

**`show interfaces trunk`** の各セクションが何を証明しているかを知っておけば、VLAN 障害時に当て推量をせずに済みます。
1. **第 1 ブロック（`Mode`、`Encapsulation`、`Status`、`Native vlan`）**：`802.1q` トランクが確立されているか、また自装置の **Native VLAN** が対向スイッチと一致しているかを確認します。
2. **第 2 ブロック（`Vlans allowed on trunk`）**：ポート上に手動設定された `switchport trunk allowed vlan` フィルタ（既定は `1..4094`）を示します。ここに VLAN 30 がなければ `add` で追加します。
3. **第 3 ブロック（`Vlans allowed and active in management domain`）**：第 2 ブロックと、スイッチのローカル VLAN データベース（`show vlan brief`）に**実在して active** な VLAN との積集合です。第 2 ブロックに VLAN 30 があるのに第 3 ブロックから消えている場合、ローカルにその VLAN が未作成（`vlan 30` 未投入）か shutdown されています。
4. **第 4 ブロック（`Vlans in spanning tree forwarding state and not pruned`）**：許可済みかつ active な VLAN のうち、VTP プルーニングやポート不整合で止められず STP 上で現在 **forwarding** 状態になっているものを示します。4 つすべてのブロックを通過した VLAN だけが実際のユーザートラフィックを運べます。

## インタラクティブ Cisco IOS XE CLI コンソール：`show interfaces trunk` の 4 ブロック診断

`SW-F2#` 上で `Gi1/0/49` のトランク動作状態、ネイティブ VLAN の整合性、許可済み対 active な VLAN、および STP forwarding 状態を検証してください。

```oca-lab
{
  "id": "ccna-l-2-1b-trunk-cli",
  "type": "terminal",
  "title": "SW-F2 で 802.1Q トランクを越えられない VLAN 30 の原因を診断する",
  "prompt": "SW-F2#",
  "welcome": "Catalyst 9200 IOS XE スイッチ SW-F2（ラボコンソール）\nチケット：アップリンク Gi1/0/49 越しに VLAN 30 ユーザーがサーバへ到達不能。CDP ログにネイティブ VLAN 不一致あり。\n実行できる IOS XE コマンド：show interfaces trunk, show interfaces Gi1/0/49 switchport, show vlan brief",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show interfaces trunk": "Port        Mode         Encapsulation  Status        Native vlan\nGi1/0/49    on           802.1q         trunking      1\n\nPort        Vlans allowed on trunk\nGi1/0/49    10,20,30,999\n\nPort        Vlans allowed and active in management domain\nGi1/0/49    10,20,999\n\nPort        Vlans in spanning tree forwarding state and not pruned\nGi1/0/49    10,20,999",
    "show int trunk": "Port        Mode         Encapsulation  Status        Native vlan\nGi1/0/49    on           802.1q         trunking      1\n\nPort        Vlans allowed on trunk\nGi1/0/49    10,20,30,999\n\nPort        Vlans allowed and active in management domain\nGi1/0/49    10,20,999\n\nPort        Vlans in spanning tree forwarding state and not pruned\nGi1/0/49    10,20,999",
    "show interfaces Gi1/0/49 switchport": "Name: Gi1/0/49\nSwitchport: Enabled\nAdministrative Mode: trunk\nOperational Mode: trunk\nAdministrative Trunking Encapsulation: dot1q\nOperational Trunking Encapsulation: dot1q\nNegotiation of Trunking: Off\nTrunking Native Mode VLAN: 1 (default)\nTrunking VLANs Enabled: 10,20,30,999",
    "show interfaces GigabitEthernet1/0/49 switchport": "Name: Gi1/0/49\nSwitchport: Enabled\nAdministrative Mode: trunk\nOperational Mode: trunk\nAdministrative Trunking Encapsulation: dot1q\nOperational Trunking Encapsulation: dot1q\nNegotiation of Trunking: Off\nTrunking Native Mode VLAN: 1 (default)\nTrunking VLANs Enabled: 10,20,30,999",
    "show vlan brief": "VLAN Name                             Status    Ports\n---- -------------------------------- --------- -------------------------------\n1    default                          active    \n10   STAFF                            active    Gi1/0/1, Gi1/0/2\n20   VOICE                            active    Gi1/0/3\n999  NATIVE-UNUSED                    active",
    "show int Gi1/0/49 switchport": "Name: Gi1/0/49\nSwitchport: Enabled\nAdministrative Mode: trunk\nOperational Mode: trunk\nAdministrative Trunking Encapsulation: dot1q\nOperational Trunking Encapsulation: dot1q\nNegotiation of Trunking: Off\nTrunking Native Mode VLAN: 1 (default)\nTrunking VLANs Enabled: 10,20,30,999",
    "show int GigabitEthernet1/0/49 switchport": "Name: Gi1/0/49\nSwitchport: Enabled\nAdministrative Mode: trunk\nOperational Mode: trunk\nAdministrative Trunking Encapsulation: dot1q\nOperational Trunking Encapsulation: dot1q\nNegotiation of Trunking: Off\nTrunking Native Mode VLAN: 1 (default)\nTrunking VLANs Enabled: 10,20,30,999"
  },
  "tasks": [
    {
      "prompt": "show interfaces trunk で 802.1Q トランク確認の 4 つのテーブルを表示してください",
      "accept": [
        "^show\\s+int(erfaces)?\\s+trunk$"
      ],
      "hint": "実行コマンド：show interfaces trunk",
      "success": "2 つの障害を即座に発見しました：Native vlan が 1（対向 SW-DC は 999）であり、さらに VLAN 30 は 'Vlans allowed' にはあるのに 'Vlans allowed and active' から欠落しています！"
    },
    {
      "prompt": "show vlan brief でローカル VLAN データベースを確認し、なぜ VLAN 30 が active ブロックに出ないのか確かめてください",
      "accept": [
        "^show\\s+vlan\\s+brief$"
      ],
      "hint": "実行コマンド：show vlan brief",
      "success": "SW-F2 のローカル VLAN データベースに VLAN 30 が作成されていなかったことを確認しました（'vlan 30' を作成すると active および forwarding ブロックに現れます）。"
    },
    {
      "prompt": "show interfaces Gi1/0/49 switchport で Gi1/0/49 の DTP ネゴシエーション状態とネイティブ VLAN を検証してください",
      "accept": [
        "^show\\s+int(erfaces)?\\s+(GigabitEthernet|Gi)1/0/49\\s+switchport$"
      ],
      "hint": "実行コマンド：show interfaces Gi1/0/49 switchport",
      "success": "Negotiation of Trunking: Off（nonegotiate 設定済み）と Native Mode VLAN: 1 を確認しました。switchport trunk native vlan 999 で修正できます。"
    }
  ]
}
```

## トランクの修正と Router-on-a-Stick（ROAS）の設定

```text
! ハードニング済み Catalyst スイッチトランク（両端でネイティブ VLAN と許可 VLAN を一致）
SW-F2(config)# vlan 30
SW-F2(config-vlan)# name SERVERS
SW-F2(config-vlan)# exit
SW-F2(config)# interface GigabitEthernet1/0/49
SW-F2(config-if)# switchport mode trunk
SW-F2(config-if)# switchport nonegotiate
SW-F2(config-if)# switchport trunk native vlan 999
SW-F2(config-if)# switchport trunk allowed vlan 10,20,30,999
```

マルチレイヤスイッチのない小規模拠点では、1 本の物理トランクリンク上に 802.1Q サブインターフェイスを作成する **Router-on-a-Stick（ROAS）** を構成します（親となる物理インターフェイスは **IP アドレスを設定せず** `no shutdown` にします）。

```text
BR1(config)# interface GigabitEthernet0/0/1
BR1(config-if)# no shutdown
BR1(config-if)# interface GigabitEthernet0/0/1.10
BR1(config-subif)# encapsulation dot1Q 10
BR1(config-subif)# ip address 10.2.10.1 255.255.255.0
BR1(config-subif)# interface GigabitEthernet0/0/1.20
BR1(config-subif)# encapsulation dot1Q 20
BR1(config-subif)# ip address 10.2.20.1 255.255.255.0
BR1(config-subif)# interface GigabitEthernet0/0/1.99
BR1(config-subif)# encapsulation dot1Q 99 native
BR1(config-subif)# ip address 10.2.99.1 255.255.255.0
```

ROAS のゲートウェイは `show ip interface brief` と `show vlans` で検証します。なお VLAN 間パケットはすべて単一の物理リンクを 2 回（入力＋出力）往復するため、横方向（East-West）のトラフィックが多い環境では帯域がボトルネックになります。

### 変更ウィンドウでの予防策と ROAS 対スイッチトランクの確認

メンテナンス作業中に稼働トランクを変更する際は、SSH 管理接続の切断を防ぎ、対向との対称性を確認してください。
1. **編集前に必ず `switchport trunk allowed vlan` を確認する**：`switchport trunk allowed vlan add 30` と打つべきところを `switchport trunk allowed vlan 30` と打つと、既存の全 VLAN（管理 VLAN を含む）が即座に消え、コンソール復旧か `reload in` ロールバックまでリモートスイッチから締め出されます。
2. **ネイティブ VLAN 変更時は両端を揃えて確認する**：稼働トランクをネイティブ VLAN `1` から `999` へ変えると、対向スイッチ側も `999` に合わせるまで一時的に `%CDP-4-NATIVE_VLAN_MISMATCH` や STP ポート不整合ログが出ます。両側を更新後、`show interfaces trunk` と `show cdp neighbors detail` で一致を確認します。
3. **ROAS のネイティブサブインターフェイスタギングを確認する**：Router-on-a-Stick（`BR1`）では、スイッチのネイティブ VLAN に対応するサブインターフェイスに **`encapsulation dot1Q 99 native`** を付け（通常のタグ付き VLAN では `native` を付けない）、親インターフェイス `Gi0/0/1` は IP アドレスなしで `no shutdown` に保ちます。

### 試験選択肢の見極め：トランク障害 対 DTP 対 ROAS

次の 3 つの試験の罠を切り分けてください。
- **DTP 組み合わせ `dynamic auto` ＋ `dynamic auto`**：双方とも受動待機して DTP 開始フレームを出さないため、リンクはトランクではなく**アクセスポート**になります。少なくとも片側を `trunk` または `dynamic desirable` に変更します（推奨は両側 `trunk`＋`nonegotiate` 固定）。
- **DTP 組み合わせ `trunk` ＋ `access`**：片側が 802.1Q タグを付け、もう片側がタグなしアクセストラフィックを期待するハード不一致となり、通信が壊れます。
- **第 2 ブロック（`allowed`）にあるのに第 3 ブロック（`allowed and active`）に VLAN がない**：まず STP を疑うのではなく、スイッチのローカル VLAN データベースに **`vlan <id>`** を作成し、`show vlan brief` で `active` になることを確認します。

:::predict 確認前の診断：VLAN 10, 20, 30 を運ぶトランクで `switchport trunk allowed vlan 40` を打つと何が壊れるでしょうか？
**`add`** を省くと、既存の許可リスト全体が VLAN `40` 単独で**即座に上書き**され、トランク上の VLAN `10`、`20`、`30` が遮断されます（自身の SSH 管理セッションも切れる恐れがあります）。必ず **`switchport trunk allowed vlan add 40`** と入力してください。
:::

:::warning CCNA 200-301 v2.0 における 802.1Q トランクと ROAS のよくある落とし穴
- **`switchport trunk allowed vlan add <id>` の `add` を忘れる**：トランク上の既存 VLAN がすべて消えます。
- **`dynamic auto` 同士でトランクが張れると期待する**：双方とも受動的に待つため、リンクは**アクセス**ポートのままになります。
- **ローカル VLAN データベースに `vlan <id>` を作り忘れる**：`Vlans allowed on trunk` に表示されても `Vlans allowed and active` から欠落し、通信が落ちます。
- **ROAS で親物理インターフェイスへの `no shutdown` を忘れる**：親インターフェイスを有効化するまで、すべてのサブインターフェイスが `administratively down` のままになります。
- **対応する ROAS サブインターフェイスで `native` を付け忘れる（`encapsulation dot1Q 99 native`）**：ネイティブ VLAN のタグなしフレームがルータ側で破棄されます。
:::

:::exam-lens CCNA 200-301 v2.0 試験範囲 2.1 802.1Q トランキングチェックリスト
- 802.1Q トランク（`switchport mode trunk`、`switchport nonegotiate`、`switchport trunk native vlan`、`switchport trunk allowed vlan [add|remove]`）を設定し、DTP モードの組み合わせ結果を予測する。
- `show interfaces trunk` の 4 つすべての出力ブロックを読み、許可 VLAN 欠落、未作成 VLAN、STP ブロック済み VLAN を見分ける。
- Router-on-a-Stick サブインターフェイス（`encapsulation dot1Q <id> [native]`、親の `no shutdown`）を設定して切り分ける。
:::
