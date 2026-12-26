---
id: ccna-l-1.1
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.1]
lang: ja
title: "インターフェイスの障害切り分け：エラーカウンタ、デュプレックスとスピードの不一致、衝突、ケーブル障害"
summary: "Cisco スイッチでインターフェイスの状態とカウンタを読み取り、デュプレックス不一致とケーブル不良を見分け、代表的なレイヤ 1 およびレイヤ 2 障害を修復する方法を学びます。"
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3, Standard for Ethernet"
    checked: 2026-11-23
    expect: ["Ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-23
    expect: ["Address Resolution"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-18/configuration_guide/int_hw/b_1718_int_and_hw_9300_cg/configuring_interface_characteristics.html
    title: "Configuring Interface Characteristics (Cisco Catalyst 9300, IOS XE 17.18)"
    checked: 2026-12-25
    expect: ["show interfaces", "Displays speed and duplex on the interface"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 変更ウィンドウ中の障害対応：経理部プリンタが大容量 PDF 印刷時だけ停止する
経理部門から、1 ページの領収書は問題なく印刷できるのに、複数ページの PDF レポートになると停止またはタイムアウトするという報告が入りました。プリンタが接続されているスイッチポートはオートネゴシエーションのまま残されており、数か月前にプリンタ側の NIC だけ手動で `100 Mbps full duplex` に固定されていました。10 分間のメンテナンス時間内に Cisco IOS XE のインターフェイスカウンタを読み取り、原因がデュプレックス不一致なのかパッチケーブル不良なのかを証拠付きで切り分け、安全に復旧する必要があります。
:::

## インターフェイス状態の見方：レイヤ 1 ラインとレイヤ 2 プロトコル

すべての Cisco IOS XE インターフェイスは 2 つの状態（`GigabitEthernet1/0/5 is up, line protocol is up`）を報告します。**line 状態**はレイヤ 1 の物理キャリア／信号の有無を示し、**line protocol 状態**はレイヤ 2 のフレーミングやキープアライブの成立を示します。

| 状態の組み合わせ | 疑うべきレイヤ | 主な根本原因 |
|---|---|---|
| **`up / up`** | レイヤ 1・2 ともに正常 | リンクは稼働中（ただしカウンタにデュプレックスやケーブルエラーが隠れている場合があります） |
| **`up / down`** | レイヤ 2 プロトコル | カプセル化やクロック設定の不一致（シリアル）、キープアライブの欠落 |
| **`down / down`** | レイヤ 1 物理層 | パッチコード抜け、ケーブル断線、対向ポートの停止、非対応 SFP 光モジュール |
| **`administratively down / down`** | ローカル設定 | インターフェイス上で `shutdown` が設定されている |
| **`err-disabled`** | スイッチ保護機能 | ポートセキュリティ違反、BPDU Guard 発動、UDLD、ループバック、リンクフラップ |

Catalyst スイッチでは **`show interfaces status`** を使うと、ポート状態、VLAN、デュプレックス、スピード、トランシーバ種別を 1 ポート 1 行ですばやく確認できます（`a-half` や `a-100` はオートネゴシエーション結果、`a-` が付かない `full` や `100` は手動固定設定を意味します）。

## IEEE 802.3 オートネゴシエーションと高負荷時に通信が崩れる理由

- **1000BASE-T（ギガビット銅線）はオートネゴシエーションが必須です**：双方が対応能力を広告し、共通する最良の動作モードへ収束させます。
- **固定設定と自動設定の混在ルール**：片側を手動で `100 / full` に固定し、対向を `auto` のままにすると、auto 側は物理リンクパルスからのパラレル検出によって**スピード（`100`）**は認識できますが、**デュプレックス情報を受信できない**ため IEEE 802.3 の規定により **half duplex（`a-half`）** へフォールバックします。
- **典型的な症状**：軽い ping 応答は正常に見える一方、双方向の大量データ転送では通信が崩壊します。full-duplex 側が回線状態を気にせず送信するのに対し、half-duplex 側は同時送信を **late collisions** や **CRC** エラーとして処理するためです。
- **運用の鉄則**：**両端とも `auto`** に統一する（推奨）か、**両端とも同じスピードとデュプレックスを手動一致**させてください。片側固定と auto の混在は厳禁です。

## IOS XE エラーカウンタと根本原因の対応表

| `show interfaces` のカウンタ | 計測対象 | 主な障害シグネチャ |
|---|---|---|
| **CRC** | FCS チェックサムに失敗したフレーム | 不良ケーブル、EMI ノイズ、汚損／故障した光モジュール、デュプレックス不一致 |
| **runts** | 64 バイト未満のフレーム（かつ FCS 不正） | half-duplex リンク上の衝突、またはデュプレックス不一致 |
| **giants** | 1518 バイト超のフレーム（802.1Q タグ除く） | MTU／ジャンボフレーム設定の不一致、または NIC 故障 |
| **input errors** | runts、giants、CRC、frame、overrun、ignored の総和 | まず見る見出しカウンタ。続いて内訳の各サブカウンタを確認します |
| **collisions** | 最初の 512 ビット時間内の CSMA/CD 衝突 | 共有 half-duplex では通常動作。**full-duplex では決して発生しません** |
| **late collisions** | 512 ビット時間**経過後**の衝突 | **デュプレックス不一致**、または銅線長が **100 m 超過** |
| **output drops** | 送信キューが満杯で破棄されたフレーム | 出力インターフェイスの帯域輻輳またはマイクロバースト |
| **interface resets** | コントローラハードウェアの再初期化 | キャリアフラップ、トランシーバ不良、継続的なキープアライブ喪失 |

作業前には必ず、**何も消去する前の `show interfaces <id>` スナップショットをタイムスタンプ付きで保存**してください。半年前から残る大きな累積値だけでは現在の障害証明になりませんが、一方で **`clear counters <id>` を実行すると変更前のベースラインが消去**されます。また、CLI カウンタと **SNMP の `ifInErrors`／`ifOutErrors` カウンタ**（装置再起動時から単調増加を続ける）は別物です。先にチケットへ変更前数値を転記してから CLI カウンタをクリアし、制御されたテストトラフィックを流して時間差で再取得することで、CRC や late collisions が今も増加中であるかを立証します。

### 運用比較：CLI カウンタ、SNMP ポーリング、インターフェイス設定確認

10 分間の変更ウィンドウ中に断続的な遅延を切り分ける際は、次の 3 つの運用上の事実を混同しないようにしてください。
- **変更前ベースライン保全**：`clear counters Gi1/0/5` を打つ前に、入出力レート、CRC、runts、giants、collisions、および `Last clearing of "show interface" counters` の時刻を必ずチケットへ控えます。この事前記録がなければ、作業前後でのエラー増加率を比較できません。
- **CLI クリアと SNMP テレメトリの違い**：`clear counters` は IOS XE の CLI 表示用ベースラインだけをリセットし（`Last clearing` が `00:00:00` になります）、外部 NMS／SNMP ポーラーが読み取る起動時からの 32 ビット／64 ビットハードウェア MIB カウンタはゼロに戻りません。CLI がゼロでも NMS グラフが上昇し続ける動作は異常ではありません。
- **スピードとデュプレックスの手がかり**：`show interfaces status` で `a-` 接頭辞（`a-full`、`a-1000`）が表示されていれば IEEE 802.3 オートネゴシエーションが成立しています。ギガビット対応ポートで `a-100` と `a-half` が並んでいたら、スイッチ ASIC の故障ではなく対向側が `100/full` に手動固定されている可能性が極めて高いと判断できます。

## インタラクティブ Cisco IOS XE CLI コンソール：`Gi1/0/5` の診断と修復

プリンタ担当者は NIC が 100/full 固定であることを確認しました。`SW1#` で最初の測定値を記録してください。演習では次に、承認済みのスイッチ設定変更と大きな PDF の印刷テストを終えた時点の記録に進みます。表示コマンドで実機の設定は変わりません。カウンタを消去せずに前後の値を比較します。

```oca-lab
{
  "id": "ccna-l-1-1-ios-cli",
  "type": "terminal",
  "title": "SW1 での Cisco IOS XE インターフェイスカウンタ切り分け",
  "prompt": "SW1#",
  "welcome": "Catalyst 9300 IOS XE 17.9（ラボコンソール）\nチケット：Gi1/0/5 接続の経理プリンタが大容量 PDF 印刷時に停止。プリンタ側は 100/full に固定設定。\n実行できる IOS XE コマンド：show interfaces status, show interfaces Gi1/0/5, show interfaces status err-disabled",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show interfaces status err-disabled": "Port      Name               Status       Reason               Err-disabled Vlans\n(none currently err-disabled)",
    "show interfaces status": "Port      Name           Status       Vlan       Duplex  Speed Type\nGi1/0/4   ap-finance     connected    10         a-full a-1000 10/100/1000BaseTX\nGi1/0/5   printer-3F     connected    20         a-half  a-100 10/100/1000BaseTX\nGi1/0/6   workstation-8  connected    20         a-full a-1000 10/100/1000BaseTX",
    "show int status": "Port      Name           Status       Vlan       Duplex  Speed Type\nGi1/0/4   ap-finance     connected    10         a-full a-1000 10/100/1000BaseTX\nGi1/0/5   printer-3F     connected    20         a-half  a-100 10/100/1000BaseTX\nGi1/0/6   workstation-8  connected    20         a-full a-1000 10/100/1000BaseTX",
    "show interfaces GigabitEthernet1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Half-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     26400 packets output, 33260000 bytes, 0 underruns",
    "show interfaces Gi1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Half-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     26400 packets output, 33260000 bytes, 0 underruns",
    "show int Gi1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Half-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     26400 packets output, 33260000 bytes, 0 underruns",
    "show int GigabitEthernet1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Half-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     26400 packets output, 33260000 bytes, 0 underruns"
  },
  "tasks": [
    {
      "prompt": "show interfaces status でスイッチポートのスピードとデュプレックス一覧を確認してください",
      "accept": [
        "^show\\s+int(erfaces)?\\s+status$"
      ],
      "hint": "実行コマンド：show interfaces status",
      "success": "隣接ポートが a-full / a-1000 で動作する中、Gi1/0/5 だけが a-half / a-100 になっていることを確認しました。"
    },
    {
      "prompt": "show interfaces Gi1/0/5 で GigabitEthernet1/0/5 の詳細エラーカウンタを確認してください",
      "accept": [
        "^show\\s+int(erfaces)?\\s+(GigabitEthernet|Gi)1/0/5$"
      ],
      "hint": "実行コマンド：show interfaces Gi1/0/5",
      "success": "09:00 の基準値は送信 26,400 パケット、CRC 1,867 件、遅延衝突 812 件です。スイッチは半二重、プリンタは全二重です。担当者がスイッチを 100/full に変更し、PDF を印刷した 09:05 の記録に進みます。",
      "afterCommands": {
        "show interfaces status": "Port      Name           Status       Vlan       Duplex  Speed Type\nGi1/0/4   ap-finance     connected    10         a-full a-1000 10/100/1000BaseTX\nGi1/0/5   printer-3F     connected    20           full    100 10/100/1000BaseTX\nGi1/0/6   workstation-8  connected    20         a-full a-1000 10/100/1000BaseTX",
        "show int status": "Port      Name           Status       Vlan       Duplex  Speed Type\nGi1/0/4   ap-finance     connected    10         a-full a-1000 10/100/1000BaseTX\nGi1/0/5   printer-3F     connected    20           full    100 10/100/1000BaseTX\nGi1/0/6   workstation-8  connected    20         a-full a-1000 10/100/1000BaseTX",
        "show interfaces GigabitEthernet1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Full-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     28600 packets output, 36460000 bytes, 0 underruns",
        "show interfaces Gi1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Full-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     28600 packets output, 36460000 bytes, 0 underruns",
        "show int Gi1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Full-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     28600 packets output, 36460000 bytes, 0 underruns",
        "show int GigabitEthernet1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Full-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     28600 packets output, 36460000 bytes, 0 underruns"
      }
    },
    {
      "prompt": "スイッチ側もプリンタと同じ 100/full になったことを確認します。",
      "accept": [
        "^show\\s+int(erfaces)?\\s+status$"
      ],
      "hint": "実行コマンド：show interfaces status",
      "success": "Gi1/0/5 は全二重、100 Mb/s です。実際に通信があったか調べてください。"
    },
    {
      "prompt": "Gi1/0/5 を再度確認し、送信パケット数、CRC、遅延衝突を 09:00 の記録と比較します。",
      "accept": [
        "^show\\s+int(erfaces)?\\s+(GigabitEthernet|Gi)1/0/5$"
      ],
      "hint": "実行コマンド：show interfaces Gi1/0/5",
      "success": "送信パケットは 26,400 から 28,600 に 2,200 増えました。CRC は 1,867 件、遅延衝突は 812 件のままです。試験中にどちらのエラーも増えていません。"
    }
  ]
}
```

## 不一致の解消とエラー再発ゼロの検証

プリンタを 100/full 固定のまま使う場合は、作業時間帯を確認し、承認された対象ポートだけを変更します。印刷テスト後にパケット数が増え、CRC と遅延衝突の累積値が変わっていないことを確認します。

```text
SW1# configure terminal
SW1(config)# interface GigabitEthernet1/0/5
SW1(config-if)# speed 100
SW1(config-if)# duplex full
SW1(config-if)# end
SW1# show interfaces GigabitEthernet1/0/5
```

両端が full duplex で一致（かつ collisions がゼロ）になった**後でも** CRC エラーが増え続ける場合は、レイヤ 1 に降りて調査します。配線距離（`<= 100 m`）の点検、パッチケーブル交換、SFP トランシーバの清掃／交換、さらに `show logging` によるリンクフラップ確認を実施してください。`err-disabled` 状態のポートは、`shutdown` からの `no shutdown` で再起動する前に、必ず `show interfaces status err-disabled` で発動原因を特定して根本解消します。

### 試験選択肢の見極め：カウンタパターンと対処の対応付け

試験問題で `show interfaces` の出力が示され「**次に取るべき最善の対応**」を問われた場合は、次の 4 パターンを即座に切り分けてください。
- **`Half-duplex, 100Mb/s` のポートで `CRC`＋`late collisions`＋`runts` が増加**：デュプレックス不一致（通常は片側 auto、片側 `100/full` 固定）。両端を `auto` にする（推奨）か、両端とも `speed 100` および `duplex full` に揃えます。
- **`Full-duplex, 1000Mb/s` のポートで `CRC` のみ増加（`collisions = 0` かつ `late collisions = 0`）**：レイヤ 1 物理障害（破損ケーブル、100 m 超過の過長配線、モーター／安定器付近の EMI ノイズ、光コネクタ端面の汚れ、SFP 故障）。
- **`collisions = 0` のまま `giants` が増加**：スイッチトランク間またはルーテッドリンク間の MTU 不一致（例：片側が 9000 バイトのジャンボフレームを 1500 バイト設定のポートへ送信している）。
- **`input errors = 0` かつ `CRC = 0` のまま `output drops` が増加**：物理回線は健全ですが、出力ポートの帯域上限や QoS キュー容量を超える輻輳／マイクロバーストが発生しています。

あるポートで `Full-duplex, 1000Mb/s`、`0 collisions`、`0 late collisions`、`0 runts`、`0 giants`、そして `4,210 CRC` が毎分着実に増加しています。

:::predict 確認前の予測：これらのカウンタは何の障害を示していますか？
full-duplex リンク上で collisions と late collisions がともに **`0`** であるため、これはデュプレックス不一致**ではありません**。衝突ゼロで CRC だけが増加し続ける場合は、損傷した銅線ケーブルや 100 m 超過配線、EMI 干渉、光端面の汚れ、または SFP トランシーバ故障といった **レイヤ 1 物理障害**を直ちに示しています。
:::

:::warning レイヤ 1／レイヤ 2 インターフェイス切り分けのよくある落とし穴
- **片側だけスピード／デュプレックスを固定する**：auto 側がパラレル検出で `a-half` にフォールバックし、防ぎたかったはずのデュプレックス不一致を自ら作ってしまいます。
- **過去の累積値で現在の障害を判断する**：時刻を記録し、負荷をかけて前後の値を比較します。試験通信がなければ差分がゼロでも復旧の証拠にはなりません。
- **「CRC＋late collisions」と「CRC 単独」を混同する**：衝突を伴う場合はデュプレックス不一致または 100 m 超過、衝突ゼロの CRC は不良ケーブル・EMI・光モジュール故障です。
- **原因を直さずに `err-disabled` ポートをバウンスさせる**：根本原因がそのままでは、ポートセキュリティや BPDU Guard が直ちにポートを再度遮断します。
- **`giants` が MTU 不一致のサインであることを見落とす**：スイッチ間のジャンボフレーム設定不整合により giants カウンタが増加します。
:::

:::exam-lens CCNA 200-301 v2.0 試験範囲 1.1 インターフェイス診断チェックリスト
- レイヤ 1 およびレイヤ 2 における `up/up`、`up/down`、`down/down`、`administratively down`、`err-disabled` の各状態を正しく解釈する。
- `show interfaces status`（`a-half`、`a-100`）と `show interfaces <id>` のカウンタ（CRC、runts、giants、collisions、late collisions、output drops）を読み分け、デュプレックス不一致、物理ケーブル／光モジュール障害、MTU 不一致を特定する。
- 両端の設定を一致させ、変更前の値を保存して負荷試験中のエラー増分を確認します。
:::
