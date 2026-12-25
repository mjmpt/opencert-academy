---
id: ccna-l-1.2
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.2]
lang: ja
title: "ハイパーバイザ、仮想マシン、コンテナ：役割、違い、そしてネットワークへの影響"
summary: "ハイパーバイザの仕組み、仮想マシンとコンテナの違い、そして仮想スイッチとホストネットワーキングが物理ネットワークとどう接続するかを学びます。"
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://csrc.nist.gov/glossary/term/hypervisor
    title: "NIST glossary, hypervisor"
    checked: 2026-11-23
    expect: ["hypervisor"]
  - url: https://csrc.nist.gov/glossary/term/virtual_machine
    title: "NIST glossary, virtual machine"
    checked: 2026-11-23
    expect: ["virtual machine"]
  - url: https://csrc.nist.gov/pubs/sp/800/190/final
    title: "NIST SP 800-190, Application Container Security Guide"
    checked: 2026-11-23
    expect: ["container"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief データセンター構築依頼：仮想化・コンテナクラスタ 4 台用のスイッチポート設計
サーバチームが物理サーバ 4 台をラックマウントし、60 台の仮想マシンとコンテナ化された Web 層を稼働させる予定です。ネットワークエンジニアとしてトップオブラック（ToR）スイッチのポートを設定するとともに、3 つの運用上の疑問に答える必要があります。ポートはアクセスと 802.1Q トランクのどちらにすべきか、なぜ 1 本のポートに異なる VLAN の数十個の MAC アドレスが学習されるのか、そしてトランクの許可 VLAN リストがホスト間で食い違った状態でライブマイグレーションが起きると何が壊れるのかを説明します。
:::

## ハイパーバイザ：タイプ 1（ベアメタル）とタイプ 2（ホスト型）

**ハイパーバイザ**（仮想マシンモニタ）は、物理 CPU、メモリ、ストレージ、NIC を抽象化し、1 台の物理サーバ上で複数の独立したゲスト仮想マシンを動かせるようにするソフトウェア層です。

| ハイパーバイザ分類 | 動作基盤 | 代表的な製品例 | 主な用途 |
|---|---|---|---|
| **タイプ 1（ベアメタル）** | 物理ハードウェア上で直接稼働（下に汎用ホスト OS を置かない） | VMware ESXi、Microsoft Hyper-V、Linux KVM | 本番データセンター、プライベートクラウド、高密度クラスタ |
| **タイプ 2（ホスト型）** | 既存のホスト OS（Windows/macOS/Linux）上にアプリケーションとして導入 | Oracle VirtualBox、VMware Workstation/Fusion | 開発者ノート PC、デスクトップ検証、CCNA 自宅ラボ |

## 仮想マシンとコンテナの違い

**仮想マシン（VM）** はハードウェアを仮想化するため、各ゲストが完全な独自の OS カーネル、ドライバ、仮想デバイスを起動します。一方、**コンテナ**は OS レベルの仮想化（NIST SP 800-190 で定義）を実現し、アプリケーションのバイナリとライブラリのみをパッケージ化して**ホスト OS のカーネルを共有**します。

| 比較項目 | 仮想マシン（VM） | コンテナ |
|---|---|---|
| 仮想化レイヤ | ハイパーバイザによるハードウェア層 | コンテナランタイムによる OS 層 |
| カーネル | **専用のゲスト OS カーネル**（1 台上で Windows と Linux が混在可能） | **ホスト OS カーネルを共有**（ホストと同じカーネル系のみ稼働） |
| 分離境界 | 強固なハードウェア／ハイパーバイザ境界 | プロセス／名前空間／cgroup 境界（カーネル脆弱性が全コンテナに影響し得る） |
| 容量と起動速度 | ギガバイト単位、起動に数十秒から数分 | メガバイト単位、起動にミリ秒から数秒 |
| ホストあたり集約密度 | 数十台の VM | 数百個のコンテナ |
| ライフサイクルモデル | 長期稼働させながらパッチ適用・スナップショット・ライブマイグレーション | 不変イメージをその場更新ではなく丸ごと差し替え |

コンテナは単一カーネルを共有するため、NIST SP 800-190 ではイメージの脆弱性スキャン、非 root による最小権限実行、およびコンテナ層間の厳格なネットワーク分離を重視しています。

### 仮想スイッチの挙動：vSwitch、分散仮想スイッチ、Linux Bridge

物理スイッチから見ると、ハイパーバイザは下流のレイヤ 2 集約スイッチのように振る舞いますが、明示的に構成しない限り**キャンパスのスパニングツリープロトコル（STP）には参加しません**。ホスト内部の注意点を確認しましょう。
- **標準 vSwitch／Linux Bridge**：物理サーバ単位で設定されます。ホスト 1、2、4 には `VLAN 130` のポートグループがあるのにホスト 3 にだけ追加し忘れると、自動負荷分散（vMotion / Live Migration）で VM がホスト 3 へ移動した瞬間に通信が途絶えます。
- **NIC チーミング／LACP（`802.3ad`）と Active-Standby**：サーバが 2 本の 10G アップリンクを **LACP（`channel-group <id> mode active`）** で Catalyst スタックへ接続する場合は、両リンクが同時に負荷分散転送を行います。一方、サーバが LACP なしの **Active-Standby NIC チーミング**を使う場合は、Catalyst 側を強制的に EtherChannel に束ねず**独立した 2 本の 802.1Q トランクポート**として残してください。そうしないと障害切替時に待機側リンクが正常に動きません。

## 仮想ワークロードが物理ネットワークへ出る仕組み

仮想化ホスト内部では、各 VM が **仮想 NIC（vNIC）** 経由でソフトウェアのレイヤ 2 **仮想スイッチ（vSwitch）** に接続し、vSwitch が 1 本または複数の物理**アップリンク NIC**（多くの場合 Port-Channel / LACP で束ねられる）を通してトップオブラック物理スイッチへフレームを送り出します。

CCNA エンジニアが必ず設計へ織り込むべき物理スイッチ側の 4 つの影響は次のとおりです。
1. **1 物理ポートあたりの多数 MAC 学習**：1 本の物理スイッチポートには、そのホスト上の vSwitch 配下で動く**すべてのアクティブ VM の MAC アドレス**が現れます。アクセス層と同じ感覚で **ポートセキュリティ `maximum 1`** を有効にすると、直ちにホストアップリンクが `err-disabled` になります。
2. **ホスト向け 802.1Q トランク化**：同じ物理サーバ上の VM が異なる VLAN（`VM-WEB`、`VM-APP`、`VM-MGMT`）へ属するため、ホスト接続スイッチポートは通常、必要な全 VLAN を通す **802.1Q トランク**として設定し、vSwitch 側のポートグループで各 VM 向けのタグ付け／解除を行います。
3. **ライブマイグレーションとトランク許可リストの一致**：VM がホスト 1 からホスト 2 へ無停止移動すると MAC と IP も移動し、ハイパーバイザが **Gratuitous ARP / RARP** フレームを送出して物理スイッチの MAC アドレステーブルを即座に更新させます。ホスト 2 側のスイッチポートで `switchport trunk allowed vlan` にその VLAN が抜けていれば、移行完了の瞬間に通信が遮断されます。
4. **コンテナネットワークと IP 設計**：コンテナランタイムは通常、ホスト内部ブリッジ（ホスト NAT や TCP 443 ポート公開の背後）または VXLAN などのソフトウェアオーバーレイネットワークへコンテナを収容します。ポッド／コンテナ用の CIDR 範囲は社内既存の RFC 1918 サブネットと重複しないようキャンパス IP 設計と必ず調整してください。

## 仮想化ホスト向けトップオブラック Catalyst ポートの準備

```text
SW-DC1(config)# vlan 110
SW-DC1(config-vlan)# name VM-WEB
SW-DC1(config-vlan)# vlan 120
SW-DC1(config-vlan)# name VM-APP
SW-DC1(config-vlan)# vlan 130
SW-DC1(config-vlan)# name VM-MGMT
SW-DC1(config-vlan)# exit
SW-DC1(config)# interface range GigabitEthernet1/0/1 - 2
SW-DC1(config-if-range)# switchport mode trunk
SW-DC1(config-if-range)# switchport trunk allowed vlan 110,120,130
SW-DC1(config-if-range)# spanning-tree portfast trunk
SW-DC1(config-if-range)# end
```

**`spanning-tree portfast trunk`** に注目してください。これは**エンドホスト／ハイパーバイザ接続専用のトランクポート**で 30 秒の STP listening/learning 遅延をスキップさせます（スイッチ対スイッチのトランクには決して PortFast を設定しないでください）。学習された VM の MAC は VLAN ごとに確認します。

```text
SW-DC1# show mac address-table interface GigabitEthernet1/0/1
          Mac Address Table
Vlan    Mac Address       Type        Ports
110     0050.56a1.0001    DYNAMIC     Gi1/0/1
110     0050.56a1.0002    DYNAMIC     Gi1/0/1
120     0050.56a1.0010    DYNAMIC     Gi1/0/1
130     0050.56a1.0020    DYNAMIC     Gi1/0/1
```

単一ポート（`Gi1/0/1`）上で VLAN 110、120、130 にまたがる複数の MAC アドレスが見えている状態は、ハイパーバイザ vSwitch のトランク接続が正常に機能している証拠です。

### 変更ウィンドウでの検証と試験選択肢の見極め

新しいサーバクラスタやコンテナノード向けに ToR ポートを引き渡す前に、すべてのホストポートで次の 3 点を検証してください。
1. クラスタを収容するすべてのスイッチで `show interfaces trunk` を実行し、全 4 ホストの **`switchport trunk allowed vlan`** と **ネイティブ VLAN** が完全一致していることを確認します。これによりライブマイグレーション途中のパケット欠損を防ぎます。
2. `show spanning-tree interface Gi1/0/1 detail` で、ホスト側アップリンクにだけ **`portfast trunk`** が有効になっており、スイッチ間リンクは通常の STP 収束と BPDU 保護ポリシーを維持していることを確認します。
3. **VM とコンテナ**を比較する CCNA 問題では、「コンテナがそれぞれ独立した OS カーネルを持つ」とする選択肢（それは **VM** です）や、「タイプ 2 ハイパーバイザ（VirtualBox、VMware Workstation）がホスト OS なしでベアメタル上に直接起動する」とする選択肢（それは **タイプ 1** の ESXi、Hyper-V、KVM です）を即座に除外してください。

あるエンジニアが、VLAN 110 と 120 にまたがる 15 台の VM を動かす ESXi ホスト向けの `Gi1/0/1` に `switchport port-security`（デフォルト `maximum 1`）を設定しました。

:::predict 設定投入前の予測：何が起きるでしょうか？
vSwitch 越しに 2 台目の VM がフレームを送信した瞬間、`Gi1/0/1` はポートセキュリティ違反を起こして **`err-disabled`** へ移行し、そのホスト上の **15 台すべての VM** が同時に切断されます。仮想化ホストのアップリンクにデフォルトの 1-MAC 制限ポートセキュリティを適用してはいけません。
:::

:::warning 仮想化およびコンテナネットワーキングの落とし穴
- **クラスタ内ホスト間で `switchport trunk allowed vlan` が一致していない**：ホスト 1 上では正常に動く VM が、ライブマイグレーションでホスト 2 に移った瞬間に無音で通信不能になります。
- **STP を喋るソフトウェアブリッジを動かすホストに無確認で BPDU Guard を入れる**：1 個の BPDU を受け取っただけでアップリンクが `err-disabled` になります。vSwitch 側が BPDU を送出しないか先に確かめてください。
- **コンテナを固定 IP のステートフル VM のように扱う**：コンテナは短命で頻繁に作り直され、ホストのポートマッピングやサービスプロキシの背後で新しい内部 IP が割り当てられます。
- **Docker／Kubernetes の初期ブリッジ CIDR（`172.17.0.0/16`、`10.244.0.0/16`）を社内の RFC 1918 サブネットと重複させる**：該当アドレス帯の社内ユーザーと通信経路が衝突し、通信不能になります。
- **タイプ 1 とタイプ 2 のハイパーバイザを取り違える**：ESXi、Hyper-V、KVM はタイプ 1（ベアメタル）、VirtualBox と VMware Workstation はタイプ 2（ホスト型）です。
:::

:::exam-lens CCNA 200-301 v2.0 試験範囲 1.2 仮想化チェックリスト
- タイプ 1（ベアメタル）とタイプ 2（ホスト型）ハイパーバイザを比較し、代表製品を正しく分類する。
- 仮想マシン（独自 OS カーネル、ハードウェア分離、GB 単位、起動遅め）とコンテナ（ホストカーネル共有、プロセス分離、MB 単位、ミリ秒〜秒起動、NIST SP 800-190 セキュリティ要点）の違いを説明する。
- vNIC -> vSwitch -> 物理アップリンクの接続経路、同一 802.1Q トランク VLAN リストと `spanning-tree portfast trunk` を使う理由、およびライブマイグレーション時のスイッチ MAC テーブル更新を理解する。
:::
