---
id: netp-l-5.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.2]
lang: ja
title: "ケーブル配線と物理インターフェースのトラブルシューティング"
summary: "レイヤー1の問題を発見して解決する方法：ケーブル障害とカテゴリ、減衰、クロストークと干渉、光ファイバーの問題、トランシーバーの不一致、インターフェースカウンター（CRC、ラント、ジャイアント）、PoEの問題、ポート状態を解説します。"
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3 Standard for Ethernet"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://www.ieee802.org/3/bt/
    title: "IEEE 802.3bt DTE Power via MDI over 4-Pair (IEEE 802.3 WG)"
    checked: 2026-11-24
    expect: ["4-pair"]
  - url: https://www.man7.org/linux/man-pages/man8/ethtool.8.html
    title: "ethtool(8), Linux manual page"
    checked: 2026-12-23
    expect: ["ethtool"]
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip(8), Linux manual page"
    checked: 2026-12-23
    expect: ["statistics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 端末が100Mbps半二重に落ちCRCエラーが増加する
倉庫のオフィスから、荷積みドック近くの3台のPCが日中に「ネットワークから頻繁に切断される」、そしてドックの壁に新しく設置した防犯カメラがまったく起動しないという報告が上がりました。スイッチを見ると、それらPCのポートがupとdownを繰り返しています。倉庫管理者は「ケーブルは何年も問題なく動いていた」と言いますが、先月フォークリフトの動線が変更され、新しいコンベア用モーターが設置されました。技術者は物理層の問題を疑い、それを証明する必要があります。
:::

## 断線、短絡、減衰、デュプレックス不一致、クロストークを診断する

### レイヤー1問題の兆候

- リンクランプの消灯、オレンジ点灯、または点滅（フラッピング）。
- スイッチのログにおけるインターフェースの**up/down**の繰り返し。
- 想定より低い速度でのネゴシエーション（1 Gbpsではなく100 Mbpsなど）。
- インターフェース上の**エラーカウンター**の増加。
- 時間帯、天候、振動、または近隣の機械の稼働に依存して発生する問題。

### インターフェースカウンター

| カウンター | 意味 | 主な原因 |
|---|---|---|
| CRCエラー / FCSエラー | 破損した状態で到着したフレーム | 不良ケーブル、干渉、コネクタ不良、デュプレックス不一致 |
| ラント（Runts） | 64バイト未満のフレーム | コリジョン、デュプレックス不一致、NIC故障 |
| ジャイアント（Giants） | 許容サイズを超えるフレーム | MTU不一致、片側のみのジャンボフレーム設定 |
| レイトコリジョン | 先頭64バイト以降での衝突 | デュプレックス不一致、ケーブル長超過 |
| 入力/出力ドロップ（Discards） | バッファーで破棄されたフレーム | 輻輳（物理層ではない）、QoS |
| リンクフラップ | ポート状態が繰り返し変化 | コネクタの緩み、ケーブル損傷、相手機器の電源問題 |

過去のイベントで蓄積された古いエラーに惑わされないよう、カウンターをクリアして少し待ってから再度確認してください。

### メタル（銅線）ケーブルの問題

- **カテゴリの誤り**：Cat 5eは最大100 mで1 Gbpsに対応し、Cat 6は約55 mまで10 Gbpsに対応し、Cat 6Aは最大100 mで10 Gbpsに対応します。
- **100 mを超える長さ**：ツイストペアEthernetでは距離超過によりエラーやリンク断が発生します。
- **減衰（Attenuation）**：距離とともに信号が弱くなります。
- **クロストーク（Crosstalk）**：あるペアの信号が別のペアへ漏洩する現象（近端漏話NEXT、遠端漏話FEXT）で、終端処理でペアの撚りを戻しすぎた場合によく起きます。
- **EMIと干渉**：データケーブルの近くにあるモーター、蛍光灯、電源ケーブルが信号を破壊します。距離を離すか、適切に接地されたシールドケーブル（STP）を使用してください。
- **終端不良**：ピン配列の誤り（片側がT568A、もう片側がT568Bでクロスオーバーになる）、スプリットペア、ピンの損傷。
- **物理的損傷**：押し潰れ、折れ曲がり、断線、浸水。

### 光ファイバーの問題

- **汚れたコネクタ**：最も多い光ファイバー障害の原因です。他の作業を行う前にまず点検と清掃を行ってください。
- **曲げ半径（Bend radius）**の超過：光が外部へ漏れます。
- **種類の誤り**：シングルモードとマルチモードは混在できません。またマルチモードのOM3とOM4では到達距離が異なります。
- **TX/RXの逆接続**：片側の送信（TX）が相手側の送信に接続されている状態です。
- **トランシーバーの不一致**：両端で波長や規格が異なるSFPモジュールを使用している状態（例：片側が10GBASE-SRで反対側がLR）、または未サポートのサードパーティ製光モジュール。
- **信号損失**：**dB損失**のバジェットと光レベル（`show interfaces transceiver`のDOM値）を確認してください。

### PoEの問題

- **電力バジェット超過**：スイッチがすべての機器に給電しきれない状態です。
- **規格の不一致**：802.3at（PoE+、給電側最大約30 W）や802.3bt（4ペア、さらに高電力）を必要とするカメラを、802.3afしか供給できないポートに接続している状態です。
- **長すぎる、または品質の低いケーブル**：電圧降下が大きくなります。

### ツール

ケーブルテスターおよび**ケーブルサーティファイア**（ワイヤーマップ、長さ、NEXT、カテゴリ基準に対する合否判定）、ケーブルを追跡する**トーンジェネレーターとプローブ**、障害点までの距離を測る**タイムドメインリフレクトメーター（TDR）**、光ファイバー用の**光TDR（OTDR）**、**光パワーメーター（ライトメーター）**および**光ファイバー検査スコープ**、**ループバックプラグ**、およびスイッチ内蔵のケーブル診断機能などがあります。

### レイヤー1のチェックリスト

詳しいテストに進む前に、次の点を確認します。リンクランプとポート状態の確認、両端の挿し直し、正常と分かっているパッチコードへの交換、別スイッチポートでの試行、速度とデュプレックスの確認、エラーカウンターの読み取りとクリア、光ファイバーの場合は両端コネクタの点検・清掃とトランシーバー種別の一致確認です。これらの確認は数分で終わり、物理層の問題の大部分を解決します。

```oca-lab
{
  "id": "netp-l-5-2-phy-terminal",
  "type": "terminal",
  "title": "物理インターフェースの劣化を切り分ける",
  "prompt": "eth0のリンク速度、duplex、インターフェースエラーカウンターを確認し、ケーブルまたはduplexの不一致を切り分けます。出力はシミュレーションです。これらのコマンドはインターフェース状態を読み取るだけで、リンク設定は変更しません。",
  "trademark": "CompTIA Network+（N10-009）試験のトピックに沿ったブラウザー内シミュレーションラボです。CompTIAおよびNetwork+はCompTIA, Inc.の登録商標です。OpenCert AcademyはCompTIAと提携していません。",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "ethtool",
      "prompt": "eth0でネゴシエーションされた速度、duplex、リンク検出状態を確認する。",
      "hint": "ethtool eth0",
      "accept": [
        "^ethtool\\s+eth0\\s*$"
      ],
      "output": "Settings for eth0:\n  Speed: 100Mb/s\n  Duplex: Half\n  Auto-negotiation: off\n  Link detected: yes",
      "diagnostics": [
        {
          "match": "ping",
          "why": "レイヤー3のpingより先に、ethtool eth0で物理リンク設定を確認します。"
        }
      ]
    },
    {
      "id": "iplink",
      "prompt": "eth0のRX/TXエラーとコリジョンの集計カウンターを確認する。",
      "hint": "ip -s link show eth0",
      "accept": [
        "^ip\\s+-s\\s+link\\s+show\\s+eth0\\s*$"
      ],
      "output": "2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500\n    RX: bytes packets errors dropped missed mcast\n    9482100 10122 412 0 0 0\n    TX: bytes packets errors dropped carrier collsns\n    4819900 9911 0 0 0 289",
      "diagnostics": [
        {
          "match": "^ip\\s+addr",
          "why": "レイヤー3のpingより先に、ethtool eth0で物理リンク設定を確認します。"
        }
      ]
    }
  ],
  "hostTitle": "netops@phy-lab:~ - bash (SSH)",
  "promptText": "[netops@phy-lab ~]$",
  "envBadge": "RHEL 9 | simulated read-only CLI"
}
```

## Use cable testers, OTDRs, loopbacks, and interface counters

The technician's investigation:

1. **Interface counters** on the three PC ports:

```
switch# show interfaces GigabitEthernet1/0/14 counters errors
Port    Align-Err  FCS-Err  Xmit-Err  Rcv-Err  UnderSize
Gi1/0/14     212     4180         0     4392        37
switch# show logging | include 1/0/14
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to down
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to up
```

High FCS errors and flaps on all three ports, which share one cable tray.

2. **Walk the path**: the tray now runs alongside the new conveyor motor's power cable for 8 meters. The cables are unshielded Cat 5e.
3. **Test**: a cable certifier shows failing NEXT values on two of the three runs. A TDR test on the third shows a fault at 63 m, where a forklift crushed the tray.
4. **Fix**: reroute the cables in a separate tray at least 30 cm from the motor power line, replace the damaged run with Cat 6A, re-terminate following T568B at both ends, then recertify all three.
5. **Camera**: `show power inline` shows the port giving 15.4 W (802.3af class), but the camera needs PoE+ at about 25 W. The port is moved to a PoE+ capable switch.

```
switch# show power inline GigabitEthernet1/0/22
Interface Admin  Oper   Power  Device  Class  Max
Gi1/0/22  auto   faulty 0.0    n/a     n/a    15.4
```

6. **確認**：カウンターをクリアし、丸1日の稼働後に新しいエラーが出ていないこと、およびカメラが映像配信できていることを確認します。

必ず両端の速度、デュプレックス、オートネゴシエーション、光受信レベルを突き合わせてください。

Linuxエンドポイントでは、最初の2つの確認は読み取り専用であり、ケーブルを抜き差ししたり機器を交換したりする前の基準値になります。

```
$ ethtool eth0
Speed: 100Mb/s
Duplex: Half
Auto-negotiation: off
Link detected: yes
$ ip -s link show dev eth0
RX: bytes packets errors dropped missed mcast
   9482100 10122 412 0 0 0
TX: bytes packets errors dropped carrier collsns
   4819900 9911 0 0 0 289
```

これはシミュレーション上のチケット例であり、すべてのドライバーで同じ形式になるとは限りません。物理リンクは有効ですが、half-duplexと増加するエラー、コリジョンカウンターがあるため、スイッチポートとケーブルチャネル全体を確認します。両端もLinuxホストなら、それぞれで `ethtool eth0` を比較し、スイッチ側のネゴシエーション結果とカウンターも確認します。片側だけをfull-duplexに固定してはいけません。設定が一致しないとコリジョンが増えることがあります。両端のネゴシエーションが正常でもエラーが続く場合は、パッチケーブルと壁内配線をケーブル認証器で試験し、損傷やEMIも調べます。開始時の値を記録して新しい時間帯の値と比較し、過去の累積値を現在の障害と誤認しないようにします。

:::predict 銅線Ethernetで遅延コリジョンとFCS/CRCエラーが増え続ける主因は何ですか。
デュプレックス不一致（全二重と半二重）や物理ケーブル損傷/EMIによるフレーム破損です。
:::

:::warning 稼働中リンクのCRC・入力エラー増加を無視しない
- **ケーブルをテストする前にスイッチを交換すること。** フラッピングするリンクの多くはケーブルやコネクタの問題です。
- **古いカウンターをそのまま見ること。** クリアしてから新しいエラーを測定してください。
- **電源ケーブルやモーターの隣にデータケーブルを通すこと。** 距離を離すか、正しく接地したシールドケーブルを使用してください。
- **光ファイバーを清掃しないこと。** 汚れたコネクタは一見きれいに見えても通信に失敗します。まず点検と清掃を行ってください。
- **トランシーバーの種類を混在させること。** 光リンクの両端は一致する光モジュールとファイバー種別を使用する必要があります。
- **電力不足のPoEポート。** デバイスのクラスとポートのPoE規格を確認してください。
- **パッチコードと端末側を見落とすこと。** 技術者は壁内の恒久配線だけをテストし、短いパッチコードや端末側のNICを省いてしまいがちです。スイッチポートから端末までのチャネル全体をテストし、最も故障しやすいパッチコードから交換してください。
:::

:::exam-lens 物理層症状をケーブル、光モジュール、測定器へ対応付ける
- インターフェース状態とカウンター（CRC、ラント、ジャイアント、レイトコリジョン、ドロップ、フラップ）を読み取れること。
- メタルケーブルの問題（カテゴリと距離上限、減衰、クロストーク、EMI、ピン配列誤り、損傷）を特定できること。
- 光ファイバーの問題（汚れたコネクタ、曲げ半径、TX/RX逆接続、トランシーバーやファイバー種別の不一致）を特定できること。
- PoEバジェットと規格の不一致を診断できること。
- サーティファイア、テスター、トーンプローブ、TDR、OTDR、ライトメーターから適切なツールを選べること。

主なポイント:

- レイヤー1の問題はリンクのフラッピング、低速ネゴシエーション、エラーカウンターとして現れます。
- メタルケーブルは距離、カテゴリ、クロストーク、干渉、終端不良によって失敗します。
- 光ファイバーは汚れ、曲げ、芯線入れ替わり、光モジュールの不一致によって失敗します。
- PoEの問題は電力バジェットと規格の違いから生じます。
- ハードウェアを交換する前に、適切なツールでテストしてください。
:::
