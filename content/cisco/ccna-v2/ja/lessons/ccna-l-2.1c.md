---
id: ccna-l-2.1c
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.1]
lang: ja
title: "EtherChannel と LACP: リンク集約、モード、負荷分散、検証"
summary: "LACP でリンクを Port-Channel に集約し、設定の一致、フロー分散、show etherchannel summary の状態を確認します。"
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1AX/6768/
    title: "IEEE 802.1AX, Link Aggregation"
    checked: 2026-11-23
    expect: ["Link Aggregation"]
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief アップリンク容量の増強: 冗長リンクを 2 本追加し、STP に帯域の半分をブロックさせない
ディストリビューションスイッチ `DS1` と `CORE1` を結ぶ 1 Gbps アップリンクは、毎朝 09:00 に飽和します。2 本目のケーブルをそのまま接続すると、レイヤ2ループ防止のため Spanning Tree がリンクをブロックします。**EtherChannel (IEEE 802.1AX LACP)** で両方を 1 つの論理 **Port-Channel** にまとめると、STP には 1 本のリンクとして見え、複数フロー全体の集約容量が増え、リンク障害時も 1 秒未満で切り替わります。
:::

## EtherChannel プロトコルと有効なモードの組み合わせ

| プロトコル | 標準 | 形成できる組み合わせ | 形成できない組み合わせ |
|---|---|---|---|
| **LACP** | **IEEE 802.1AX** (ベンダー中立、推奨) | `active` + `active`、`active` + `passive` | `passive` + `passive` |
| **PAgP** | Cisco 独自 | `desirable` + `desirable`、`desirable` + `auto` | `auto` + `auto` |
| **Static** | なし (ネゴシエーションなし) | `on` + `on` | `on` + `active` / `passive` / `desirable` / `auto` |

`on` と LACP/PAgP を混在させないでください。`on` 側は無条件でまとめますが、動的プロトコル側には LACPDU が届かず、メンバーは単独 `(I)` になります。ループやトラフィックのブラックホールにつながることがあります。LACP ではアクティブなメンバーを最大 **8 本**、さらに hot-standby を最大 8 本使えます。

### メンバーインターフェイスで一致させる設定

`channel-group` 内のすべての物理インターフェイスを両端で一致させます。不一致があると IOS XE はメンバーを **suspended `(s)`** にします。

- 速度とデュプレックス。1G と 10G を混在させません。
- レイヤ2/レイヤ3モード。`switchport` と `no switchport` を一致させます。
- スイッチポートモード。すべて `access` またはすべて `trunk` にします。
- Access の場合は Access VLAN、trunk の場合は Native VLAN と許可 VLAN リストを一致させます。

物理ポートを `channel-group N` に追加した後は、VLAN、description、trunk の変更を **`interface Port-channelN`** に設定し、全メンバーを同期させます。

### フロー単位のハッシュ負荷分散

EtherChannel はフロー単位でフレームを分散します。たとえば `port-channel load-balance src-dst-ip` のようなグローバルハッシュを使うと、同じ TCP ストリームのパケットは同じ物理メンバーを通り、厳密な順序を保ちます。2 Gbps のバンドルでも、大きなバックアップが 1 本のフローなら最大 1 Gbps のリンクしか使いません。合計 2 Gbps は、異なる送信元/宛先の複数フローが同時にある場合に得られます。

## Cisco IOS XE CLI 演習: `show etherchannel summary` を確認

`DS1#` で Po1 (コア向け L2 trunk) と Po2 (L3 ルーテッドバンドル) を監査し、各バンドルとメンバーの状態フラグを読みます。

```oca-lab
{
  "id": "ccna-l-2-1c-lacp-cli",
  "type": "terminal",
  "title": "DS1 で LACP Port-Channel の状態、メンバーフラグ、STP 連携を検証する",
  "prompt": "DS1#",
  "welcome": "Catalyst 9300 ディストリビューションスイッチ DS1（ラボコンソール）\nチケット: 新しい LACP trunk Po1 を検証し、Po2 の Gi1/0/46 がなぜバンドルされないか調べます。\nIOS XE コマンド: show etherchannel summary, show lacp neighbor, show spanning-tree interface Port-channel1, show etherchannel load-balance",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show etherchannel summary": "Flags:  D - down        P - bundled in port-channel\n        I - stand-alone s - suspended\n        H - Hot-standby (LACP only)\n        R - Layer3      S - Layer2\n        U - in use      f - failed to allocate aggregator\n\nGroup  Port-channel  Protocol    Ports\n------+-------------+-----------+----------------------------------------\n1      Po1(SU)         LACP      Gi1/0/47(P)    Gi1/0/48(P)\n2      Po2(RU)         LACP      Gi1/0/45(P)    Gi1/0/46(I)",
    "show etherchannel load-balance": "EtherChannel Load-Balancing Configuration:\n        src-dst-ip\n\nEtherChannel Load-Balancing Addresses Used Per-Protocol:\nNon-IP: Source XOR Destination MAC address\n  IPv4: Source XOR Destination IP address",
    "show lacp neighbor": "Flags:  S - Device is requesting Slow LACPDUs  F - Device is requesting Fast LACPDUs\n        A - Device is in Active mode            P - Device is in Passive mode\n\nChannel group 1 neighbors\n                  LACP port                        Admin  Oper   Port        Port\nPort      Flags   Priority  Dev ID          Age    key    Key    Number      State\nGi1/0/47  SA      32768     0050.56bb.0100   12s   0x0    0x1    0x12F       0x3D\nGi1/0/48  SA      32768     0050.56bb.0100   12s   0x0    0x1    0x130       0x3D\nChannel group 2 neighbors\nGi1/0/45  SA      32768     0050.56cc.0200    8s   0x0    0x2    0x12D       0x3D",
    "show spanning-tree interface Port-channel1": "Vlan                Role Sts Cost      Prio.Nbr Type\n------------------- ---- --- --------- -------- --------------------------------\nVLAN0010            Root FWD 3         128.1001 P2p\nVLAN0020            Root FWD 3         128.1001 P2p\nVLAN0030            Root FWD 3         128.1001 P2p",
    "show spanning-tree interface Po1": "Vlan                Role Sts Cost      Prio.Nbr Type\n------------------- ---- --- --------- -------- --------------------------------\nVLAN0010            Root FWD 3         128.1001 P2p\nVLAN0020            Root FWD 3         128.1001 P2p\nVLAN0030            Root FWD 3         128.1001 P2p"
  },
  "tasks": [
    {
      "prompt": "show etherchannel summary で全 Port-Channel のバンドルとメンバーのフラグを確認します。",
      "accept": [
        "^show\\s+etherchannel\\s+summary$"
      ],
      "hint": "実行: show etherchannel summary",
      "success": "Po1(SU) の L2 trunk では Gi1/0/47(P) と Gi1/0/48(P) の両方がバンドルされ、L3 の Po2 では Gi1/0/46(I) が単独状態であることを確認しました。"
    },
    {
      "prompt": "show lacp neighbor で LACP パートナーを調べ、Gi1/0/46 が単独状態 (I) の理由を確認します。",
      "accept": [
        "^show\\s+lacp\\s+neighbor$"
      ],
      "hint": "実行: show lacp neighbor",
      "success": "Gi1/0/46 は相手から LACPDU を受信していません。相手側に LACP 設定がない、静的 on に設定されている、または別スイッチに接続されている可能性があります。"
    },
    {
      "prompt": "show spanning-tree interface Port-channel1 で、STP が Po1 を 1 本の転送中論理リンクとして扱うことを確認します。",
      "accept": [
        "^show\\s+spanning-tree\\s+interface\\s+(Port-channel1|Po1)$"
      ],
      "hint": "実行: show spanning-tree interface Port-channel1",
      "success": "STP が Po1 を 1 本の FWD ポートとして扱い、単一の 1G リンクより集約コストが低い (3 対 4) ことを確認しました。"
    }
  ]
}
```

## `show etherchannel summary` のフラグ

| 表示 | 意味 | 調査する内容 |
|---|---|---|
| `Po1(SU)` | レイヤ2で使用中 | 正常な L2 EtherChannel |
| `Po2(RU)` | レイヤ3で使用中 | 正常なルーテッドバンドル (`no switchport`) |
| `Po1(SD)` | レイヤ2で停止 | 全メンバーが down、または未バンドル |
| `(P)` | バンドル済み | メンバー正常でトラフィックを運ぶ |
| `(s)` | suspended | VLAN、速度、デュプレックスなどのメンバー設定不一致 |
| `(I)` | stand-alone | LACPDU がない。相手未設定、passive/passive、`on` 不一致など |
| `(H)` | Hot-standby | LACP の 8 本アクティブ上限を超え、障害時の昇格を待機 |

## L2/L3 LACP の設定例

```text
! Layer 2 LACP Trunk Bundle
DS1(config)# interface range GigabitEthernet1/0/47 - 48
DS1(config-if-range)# switchport mode trunk
DS1(config-if-range)# switchport trunk allowed vlan 10,20,30
DS1(config-if-range)# channel-group 1 mode active
DS1(config-if-range)# exit
DS1(config)# interface Port-channel1
DS1(config-if)# switchport trunk native vlan 999

! Layer 3 Routed LACP Bundle
DS1(config)# interface Port-channel2
DS1(config-if)# no switchport
DS1(config-if)# ip address 10.1.255.5 255.255.255.252
DS1(config)# interface range GigabitEthernet1/0/45 - 46
DS1(config-if-range)# no switchport
DS1(config-if-range)# channel-group 2 mode active
```

### タイマー、スタンバイ、負荷分散の調整

- LACP の既定 rate は slow/normal で 30 秒ごとに 1 フレームを送り、タイムアウトは 90 秒です。重要なコア接続には `lacp rate fast` を設定できます。1 秒ごとに送信され、タイムアウトは 3 秒です。両端の rate は一致しなくてもよく、`show lacp neighbor` の `S`/`F` は各パートナーの要求を示します。
- 10 ポートのバンドルでも同時に `(P)` で転送できるのは 8 本です。低い `lacp system-priority` の側が選択を決め、数値が小さい `lacp port-priority` のポートを優先します。既定値はいずれも `32768` です。優先リンクには `lacp port-priority 16384` を設定できます。
- 多くの Catalyst の既定は `src-mac` または `src-dst-ip` です。単一の firewall MAC や NAT gateway IP の背後で `src-mac` を使うと、全セッションが同じ物理メンバーに割り当てられる場合があります。対応機種では `port-channel load-balance src-dst-mixed-ip-port`、または L4 ポートを含めた `src-dst-ip` を検討します。`test etherchannel load-balance interface port-channel 1 ip <src> <dst>` でフローが選ぶメンバーを確認します。

### 変更時間帯の確認

`Gi1/0/47` と `Gi1/0/48` を `Po1` にまとめる前に、物理ポートを shutdown するか保守時間帯に Port-Channel を準備します。トランクの native と許可 VLAN は `interface Port-channel1` に設定し、両方のメンバーを一緒に起動します。チケットを閉じる前に、`show etherchannel summary` の `Po1(SU)` と全メンバーの `(P)`、`show lacp neighbor` の各メンバーにある Device ID、`show spanning-tree interface Port-channel1` の単一転送ポート表示を確認します。

:::predict 確認前に診断する: `Gi1/0/48` は `(s)` suspended、`Gi1/0/47` は `(P)` です。なぜですか？
両端は `channel-group 1 mode active` ですが、`Gi1/0/48` だけ `switchport trunk native vlan 1` で、`Po1` は native VLAN `999` を使います。
メンバーは速度、デュプレックス、trunk モード、native VLAN、許可 VLAN リストが同一でなければなりません。このため IOS XE は `Gi1/0/48` を **`(s)` suspended** にします。`Port-channel1` と一致させてください。
:::

:::warning よくある EtherChannel/LACP の誤り
- 両端を `passive` (PAgP では `auto` + `auto`) にする: どちらも開始しないためバンドルされません。
- `mode on` と `mode active` を混在させる: 非互換です。`on` は `on` とだけ組み合わせます。
- `(s)` suspended と `(I)` stand-alone を混同する: `(s)` は設定不一致、`(I)` は LACP パートナー不在です。
- バンドル後に物理メンバーを編集する: trunk/VLAN の変更は `interface Port-channelN` に設定します。
- 2 本の 1G リンクで 1 本の TCP 転送が 2 Gbps になると期待する: フローハッシュは順序維持のため 1 メンバーを選びます。
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.1 EtherChannel チェックリスト
- LACP (IEEE 802.1AX: `active`/`passive`)、PAgP (Cisco: `desirable`/`auto`)、Static (`on`) の有効/無効な組み合わせを識別します。
- L2/L3 Port-Channel を設定し、一致必須の全パラメーターとグローバルなフロー単位 `port-channel load-balance` を説明します。
- `show etherchannel summary` の `SU`、`RU`、`SD`、`P`、`s`、`I`、`H` と `show lacp neighbor` を読みます。
:::
