---
id: netp-l-2.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.2]
lang: ja
title: "スイッチング技術: VLAN、トランク、スパニングツリー、およびポート設定"
summary: "スイッチがフレームを転送する仕組み、VLAN と 802.1Q トランクがトラフィックを分離する方法、スパニングツリーがループを防ぐ仕組み、そして実際の導入で重要となるポート設定（速度、デュプレックス、MTU、リンクアグリゲーション、PoE）を解説します。"
origin: ai-draft
sources:
  - url: https://www.ieee802.org/1/pages/802.1Q.html
    title: "IEEE 802.1Q Bridges and Bridged Networks (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["802.1q"]
  - url: https://www.ieee802.org/1/pages/802.1w.html
    title: "IEEE 802.1w Rapid Reconfiguration of Spanning Tree (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["spanning tree"]
  - url: https://csrc.nist.gov/glossary/term/vlan
    title: "VLAN (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["virtual local area network"]
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ネイティブVLAN不一致により新トランクでSTPブロックが発生
学校のネットワークチームは月曜日の朝、「2 階全体がオフラインになり、スイッチのランプが激しく点滅している」というチケットを受け取りました。週末に、ある教員が「速度を上げるため」に小型の卓上スイッチを壁の 2 つのポートに接続したのです。同時に、IT 責任者は生徒が職員用ファイルサーバーに到達できないよう生徒用ノート PC、職員用 PC、IP 電話を分離したいと考えていますが、各教室には 1 本しかケーブルが敷設されていません。どちらの課題もスイッチングに関するものです。一方はスパニングツリーが防ぐべきだったループであり、もう一方は VLAN とトランクの必要性です。
:::

## VLAN、802.1Qトランク、STP、LACP、ポートセキュリティを設定する

### スイッチがフレームを転送する仕組み

レイヤー 2 スイッチは、すべてのフレームの送信元アドレスを読み取って **MAC アドレステーブル**（CAM テーブルとも呼ばれます）に保存することで、どの **MAC アドレス**がどのポートの先に存在するかを学習します。既知の宛先へのフレームが到着すると、スイッチはそのフレームを該当ポートのみへ送信します。未知の宛先へのフレームや、ARP リクエストなどの**ブロードキャスト**は、同じ VLAN 内のすべてのポートへ**フラッディング**されます。エントリは数分間通信がないとエージアウト（削除）されます。スイッチの各ポートは独立した**コリジョンドメイン**であり、1 つの VLAN 内のすべてのポートが 1 つの**ブロードキャストドメイン**を形成します。

### VLAN

**仮想 LAN（VLAN）**は、1 台の物理スイッチ（またはスイッチ群）を複数の独立したブロードキャストドメインに分割します。VLAN 10 のデバイスはレイヤー 2 で VLAN 20 のデバイスと通信できず、それらの間のトラフィックはルーターまたはレイヤー 3 スイッチを経由する必要があり、そこでフィルタリングを行えます。一般的な設計では、音声、データ、ゲスト、管理、プリンターそれぞれに専用の VLAN を割り当てます。**SVI（Switched Virtual Interface）**は、レイヤー 3 スイッチ上で VLAN のデフォルトゲートウェイとして機能する仮想インターフェースです。

### アクセスポート、トランク、および 802.1Q

- **アクセスポート**は 1 つの VLAN に属し、タグなしフレームを伝送します。エンドデバイスをここに接続します。
- **トランクポート**は、スイッチ間や、ルーター、アクセスポイント、ハイパーバイザーとの間で複数の VLAN を伝送します。**IEEE 802.1Q** はトランク上の各フレームに 12 ビットの VLAN ID（1 から 4094 が使用可能）を含む 4 バイトのタグを付加します。
- **ネイティブ VLAN** は、トランク上をタグなしで通過する 1 つの VLAN です。両端で一致している必要があります。これを VLAN 1 から未使用の VLAN へ変更し、すべてのトラフィックにタグを付けることは一般的なハードニング手順です。
- **音声 VLAN（Voice VLAN）**: 多くのスイッチでは、1 つのアクセスポートで PC 用のタグなしデータと IP 電話用のタグ付き音声の両方を運べるため、1 本のケーブルで両方に対応できます。

### スパニングツリー

スイッチ間の冗長リンクは**ループ**を生み出します。イーサネットフレームにはホップ数制限がないため、ブロードキャストが永久に回り続け、MAC テーブルがフラッピングしてネットワークが崩壊します（**ブロードキャストストーム**）。**スパニングツリープロトコル（STP、IEEE 802.1D）**はこれを防ぎます。スイッチは**ルートブリッジ**（最も低いブリッジ ID）を選出し、各スイッチはルートへの最適経路（**ルートポート**）を選択し、各セグメントに 1 つの**指定ポート（Designated Port）**を割り当て、残りのポートを**ブロッキング**状態にします。アクティブなリンクが故障すると、ブロックされていたポートが引き継ぎます。**ラピッドスパニングツリー（RSTP、802.1w）**は 30 から 50 秒ではなく数秒で収束します。**MSTP（802.1s）**は VLAN のグループごとに別々のツリーを実行します。エンドデバイスに面したエッジポートは即座にリンクアップするよう **PortFast** またはエッジポートとして設定し、**BPDU ガード**を設定してそこにスイッチが接続された場合にポートをシャットダウンします。

### トラブルの原因となるポート設定

| 設定 | 制御内容 | 典型的な問題 |
|---|---|---|
| 速度とデュプレックス | 10/100/1000 Mbps 以上、半二重または全二重 | デュプレックスの不一致によりレイトコリジョンと低速転送が発生 |
| MTU とジャンボフレーム | 最大フレームペイロード（標準 1500 バイト、ジャンボは約 9000 バイト） | MTU の不一致により大きなパケットが破棄される（ストレージネットワークで一般的） |
| リンクアグリゲーション（LACP、IEEE 802.1AX） | 複数リンクを 1 つの論理リンクに束ねる | 片側のみ束ねてもう片側が未設定だとループやパケット破棄が発生 |
| Power over Ethernet（802.3af、at、bt） | 電話、AP、カメラへの給電 | 給電電力バジェットの超過によりデバイスが再起動 |
| ポートセキュリティ | ポートあたりの MAC アドレス数を制限 | ノート PC のドック交換後に正規デバイスがブロックされる |

```oca-lab
{
  "id": "netp-l-2-2-vlan-triage",
  "type": "branch",
  "title": "2台のスイッチ間のVLANトランク障害を診断する",
  "prompt": "移動後のVLAN 20端末がアップリンクトランク経由でゲートウェイへ到達できません。",
  "trademark": "CompTIA Network+ (N10-009) 試験領域のトピックに基づくブラウザシミュレーションラボです。CompTIA および Network+ は CompTIA, Inc. の登録商標です。OpenCert Academy は CompTIA と提携していません。",
  "start": "trunk",
  "nodes": {
    "trunk": {
      "prompt": "ログにネイティブVLAN不一致とVLAN 20欠落が出ています。最初に何を確認しますか。",
      "choices": [
        {
          "label": "802.1Qトランク両端の許可VLANリストとネイティブVLAN IDを確認する",
          "next": "stp",
          "verdict": "best",
          "outcome": "ネイティブVLAN不一致とVLAN 20除外を特定できた",
          "explain": "両端でネイティブVLANと許可VLANを一致させる必要があります。"
        },
        {
          "label": "両スイッチでSpanning Treeを無効化する",
          "verdict": "avoid",
          "outcome": "L2ループでブロードキャストストームが起きる恐れ",
          "explain": "トランク調査でSTPを止めてはいけません。"
        }
      ]
    },
    "stp": {
      "prompt": "両端でVLAN 20を許可しネイティブVLANも揃いました。正常確認は何ですか。",
      "choices": [
        {
          "label": "STP転送状態とトランク越しのVLAN 20 MAC学習を確認する",
          "verdict": "best",
          "outcome": "ループなく通信できゲートウェイ到達が回復した",
          "explain": "STP状態とMAC学習で正常なトランク疎通を確認できます。"
        },
        {
          "label": "両トランクポートをアクセスVLAN 1へ変更する",
          "verdict": "avoid",
          "outcome": "セグメント分離が壊れ他VLANも切断される",
          "explain": "複数VLANのアップリンクは802.1Qトランクのまま維持します。"
        }
      ]
    }
  }
}
```

## Prevent switching loops and unauthorized access-port swaps

**Fixing the loop.** The desk switch connected two wall ports, which created a loop through the floor switch. The floor switch had spanning tree disabled "to save time at boot". The team enables RSTP on all switches, sets the core switch as root, and turns on PortFast and BPDU guard on classroom ports:

```
spanning-tree mode rapid-pvst
spanning-tree vlan 10,20,30 root primary
interface range GigabitEthernet1/0/1 - 44
 spanning-tree portfast
 spanning-tree bpduguard enable
```

If anyone plugs in a switch again, the port goes into an error-disabled state instead of taking down the floor.

**Separating traffic with VLANs.** The plan: VLAN 10 staff, VLAN 20 students, VLAN 30 voice, VLAN 99 management. Classroom ports become access ports with a voice VLAN; the uplink becomes a trunk:

```
vlan 10
 name STAFF
vlan 20
 name STUDENTS
vlan 30
 name VOICE
interface GigabitEthernet1/0/5
 switchport mode access
 switchport access vlan 20
 switchport voice vlan 30
interface GigabitEthernet1/0/48
 switchport mode trunk
 switchport trunk allowed vlan 10,20,30,99
 switchport trunk native vlan 999
```

コアのレイヤー 3 スイッチには各 VLAN 用の SVI と、VLAN 20 から職員用ファイルサーバーのサブネットへの到達をブロックするアクセスリストが設定されています。チームは `show vlan brief`、`show interfaces trunk`、`show spanning-tree` で確認し、その後生徒用ノート PC からファイルサーバーが応答しないことをテストします。

未使用ポートを停止し、ネイティブVLANをVLAN 1から変更し、端末ポートでBPDU Guardを有効化してください。

:::predict STPが冗長なスイッチ間リンクをブロックするのはなぜですか。
STPがないとレイヤー2の冗長経路がブロードキャストストームやMACフラップを起こすため、ルートブリッジを選出してループを遮断します。
:::

:::warning 未使用アクセスポートを本番VLANのまま有効にしない
- **スパニングツリーの無効化**: 誰かがループを作るまでは無害に見えます。RSTP を有効のままにし、BPDU ガードでエッジポートを保護してください。
- **ネイティブ VLAN の不一致**: フレームが誤った VLAN に流れ、スイッチがエラーを出力します。両端のネイティブ VLAN を一致させてください。
- **すべてのトランクですべての VLAN を許可すること**: ブロードキャストとリスクが必要以上に広がります。トランクで使用する VLAN のみを許可するよう制限（プルーニング）してください。
- **VLAN だけでサブネット間の通信が止まると期待すること**: レイヤー 3 スイッチはデフォルトで SVI 間のルーティングを行います。通すべきでない通信を止めるにはアクセスリストを追加してください。
- **片側のみで速度とデュプレックスを固定設定すること**: 反対側が半二重にフォールバックする場合があります。両側でオートネゴシエーションを使用するか、両側を固定してください。
- **PoE バジェットの超過**: カメラやアクセスポイントを追加する前に、スイッチの総給電能力と各デバイスのクラスを確認してください。
:::

:::exam-lens VLANタグ、トランクプルーニング、STP役割、LACPを診断する
- MAC 学習、フラッディング、ブロードキャストドメイン、およびコリジョンドメインを説明できるようにしてください。
- シナリオに応じてアクセスポート、トランク、ネイティブ VLAN、音声 VLAN、および 802.1Q タグ付けを設定できるようにしてください。
- スパニングツリーの役割、ポート状態、RSTP、および BPDU ガードなどの保護機能を説明できるようにしてください。
- 速度、デュプレックス、MTU、リンクアグリゲーション、PoE、およびポートセキュリティなどのポート設定を適切に選択できるようにしてください。

主なポイント:

- スイッチは MAC アドレスを学習し、未知の宛先フレームやブロードキャストを同じ VLAN 内にフラッディングします。
- VLAN はブロードキャストドメインを分離し、トランクは 802.1Q タグを使って複数の VLAN を伝送します。
- スパニングツリーは冗長経路をブロックしてループを防ぎ、RSTP は高速に収束します。
- エッジポート機能（PortFast、BPDU ガード）はアクセスポートを保護します。
- 速度、デュプレックス、MTU、リンクアグリゲーション、および PoE の設定は接続先デバイスと一致させる必要があります。
:::
