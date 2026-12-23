---
id: netp-l-1.7b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.7]
lang: ja
title: "実践的な IPv4: NAT、サブネット計画、および IPv6 アドレッシング"
summary: "NAT と経路集約を用いた実践的なアドレス計画と、試験で求められる IPv6 アドレスの種類、表記法、および自動構成について解説します。"
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture (IETF)"
    checked: 2026-11-23
    expect: ["link-local"]
  - url: https://www.rfc-editor.org/rfc/rfc4862
    title: "RFC 4862, IPv6 Stateless Address Autoconfiguration (IETF)"
    checked: 2026-11-23
    expect: ["stateless address autoconfiguration"]
  - url: https://www.rfc-editor.org/rfc/rfc3022
    title: "RFC 3022, Traditional IP Network Address Translator (IETF)"
    checked: 2026-11-23
    expect: ["network address translator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 買収統合でRFC 1918サブネットの重複が発生
前のレッスンの企業は、ISP が IPv6 の提供を開始したこと、および取引先が IPv6 でのみ接続を受け付けることを知らされました。エンジニアは既存の IPv4 設計と並行して IPv6 計画を策定し、プライベートアドレスを持つ IPv4 ホストがなぜインターネットに到達できるのかを説明し、ホストがどのように IPv6 アドレスを取得するかを決定しなければなりません。その過程で、同僚から「なぜ 2 つの支店を接続できないのか」という質問を受けます。原因は、両方の支店が `192.168.1.0/24` を使用しているためでした。
:::

## VLSM設計、NAT変換、IPv6アドレッシングを計画する

### NAT と PAT

Network Address Translation（RFC 3022）は、パケットが境界デバイスを通過する際にヘッダー内のアドレスを書き換えることで、プライベートホストがより少ない数のパブリックアドレスを利用できるようにする技術です。

| 種類 | マッピング | 用途 |
|---|---|---|
| スタティック NAT | 1 つのプライベートアドレスと 1 つのパブリックアドレスの恒久的な対応付け | 内部サーバーの公開 |
| ダイナミック NAT | プライベートアドレスをパブリックアドレスのプールへ動的に変換 | 現在ではまれ |
| PAT（NAT オーバーロード） | 多数のプライベートアドレスをポート番号で区別して 1 つのパブリックアドレスへ変換 | ほとんどの家庭やオフィスのインターネット接続 |
| ポートフォワーディング | パブリックポートを内部ホストおよびポートへ転送 | PAT 配下のサービス公開 |

PAT の変換テーブルは次のようになります。

```
Router# show ip nat translations
Pro  Inside global         Inside local          Outside global
tcp  203.0.113.5:40001     192.168.10.37:51514   93.184.216.34:443
tcp  203.0.113.5:40002     192.168.10.40:49722   93.184.216.34:443
```

両方の内部ホストは外部から `203.0.113.5` として見えますが、送信元ポートが異なります。NAT は真のエンドツーエンドアドレッシングを損ない、ペイロード内にアドレスを埋め込むプロトコルを複雑にしますが、内部構造を隠蔽する効果もあります。ただし、NAT 自体はセキュリティ制御ではありません。

### 計画と経路集約

- 拠点間または合併した企業間でプライベートアドレス範囲が重複している場合は、リナンバリングまたは拠点間での NAT が必要です。最初から拠点ごとに RFC 1918 空間の異なる範囲を選択してください（たとえば拠点 1 に `10.1.0.0/16`、拠点 2 に `10.2.0.0/16` など）。
- **経路集約**（スーパーネッティング）は、複数の連続したサブネットを 1 つのプレフィックスで表現します。`192.168.4.0/24` から `192.168.7.0/24` までの 4 つのネットワークは、先頭 22 ビットが共通しているため `192.168.4.0/22` に集約されます。集約によりルーティングテーブルが縮小し、経路の不安定さが隠蔽されます。
- ポイントツーポイントリンクでは **/31** が許可されており（RFC 3021）、**/32** はループバックなどの単一ホストを識別します。
- 例示用の**ドキュメント用範囲**は `192.0.2.0/24`、`198.51.100.0/24`、および `203.0.113.0/24` です。

### IPv6 の基本

IPv6 は 128 ビットのアドレスを使用し、`2001:0db8:0000:0000:0000:ff00:0042:8329` のように 4 桁の 16 進数からなる 8 つのグループで表記されます。次の 2 つの省略ルールが適用されます。

1. 各グループ内の先頭のゼロは省略できます: `2001:db8:0:0:0:ff00:42:8329`。
2. すべてゼロが連続するグループのかたまりは、1 回に限り `::` に置き換えられます: `2001:db8::ff00:42:8329`。

IPv6 のプレフィックス長は `2001:db8:1::/48` のように CIDR と同様に機能します。通常の LAN サブネットは `/64` であり、64 ビットのネットワークプレフィックスと 64 ビットのインターフェース識別子で構成されます。ブロードキャストは存在せず、サブネット内でアドレスを節約する必要もありません。

### IPv6 アドレスの種類

| 種類 | プレフィックス | 用途 |
|---|---|---|
| グローバルユニキャスト | `2000::/3` | インターネット上でルーティング可能 |
| ユニークローカル（ULA） | `fc00::/7`（`fd00::/8` として使用） | RFC 1918 のようなプライベートアドレス |
| リンクローカル | `fe80::/10` | 単一リンク内でのみ有効。常に存在し、近隣探索やルーティングプロトコルのネクストホップに使用 |
| ループバック | `::1/128` | ローカルホスト自身 |
| 未指定 | `::/128` | まだアドレスがない状態 |
| マルチキャスト | `ff00::/8` | 1 対多の通信（例: 全ノードを表す `ff02::1`） |
| エニーキャスト | ユニキャスト空間から割り当て | 複数のうち最も近いノード |

ドキュメント用プレフィックスは `2001:db8::/32` です。

### ホストが IPv6 アドレスを取得する方法

- **SLAAC**（ステートレスアドレス自動構成、RFC 4862）: ルーターがプレフィックスを含むルーター広告（Router Advertisement）を送信し、ホストは MAC アドレス（EUI-64）またはプライバシー保護のためのランダム値から自身のインターフェース識別子を生成します。
- **ステートフル DHCPv6**: サーバーがアドレスとオプションを割り当てます。
- **ステートレス DHCPv6**: アドレス取得に SLAAC を使用し、DNS などのオプション取得に DHCPv6 を使用します。
- サーバーおよびルーター向けの**静的設定**。

Neighbor Discovery（ICMPv6 を使用）が ARP を置き換えます。Neighbor Solicitation が「このアドレスを持っているのは誰か」を問い合わせ、Neighbor Advertisement が応答します。

### 共存メカニズム

| メカニズム | 概要 |
|---|---|
| デュアルスタック | ホストが IPv4 と IPv6 を同時に実行する |
| トンネリング | IPv4 のみの経路を通過させるため IPv6 パケットを IPv4 内にカプセル化する |
| NAT64 / DNS64 | IPv6 のみのクライアントが IPv4 のみのサーバーへ到達できるようにする |

```oca-lab
{
  "id": "netp-l-1-7b-subnet-28",
  "type": "subnet",
  "title": "VLSM /28サーバーブロックを計算する",
  "prompt": "NAT設定前に14ホスト規模のDMZサブネット境界を確認してください。",
  "trademark": "CompTIA Network+ (N10-009) 試験領域のトピックに基づくブラウザシミュレーションラボです。CompTIA および Network+ は CompTIA, Inc. の登録商標です。OpenCert Academy は CompTIA と提携していません。",
  "cidr": "10.20.30.16/28",
  "questions": [
    {
      "field": "mask",
      "label": "サブネットマスク（ドット区切り10進）",
      "answer": "255.255.255.240",
      "explain": "ホスト部4ビット(ブロック16): 256から16を引き240。"
    },
    {
      "field": "first",
      "label": "最初の利用可能ホストIP",
      "answer": "10.20.30.17",
      "explain": "ネットワークID 10.20.30.16 の次です。"
    },
    {
      "field": "last",
      "label": "最後の利用可能ホストIP",
      "answer": "10.20.30.30",
      "explain": "ブロードキャスト 10.20.30.31 の手前です。"
    },
    {
      "field": "broadcast",
      "label": "ブロードキャストアドレス",
      "answer": "10.20.30.31",
      "explain": "次の/28ブロックは.32から始まります。"
    }
  ]
}
```

## Compare private ranges, PAT, and IPv6 prefix structure

**Solving the overlap.** Both branches use `192.168.1.0/24`. The permanent fix is to renumber one branch to `192.168.2.0/24`. If renumbering is not possible, the head office can run NAT between them, so branch B appears as `10.99.2.0/24` to branch A. The engineer picks renumbering and plans a change window.

**Showing IPv6 on a client.** After the ISP delegates `2001:db8:a100::/48`, the engineer assigns `2001:db8:a100:10::/64` to the staff VLAN. A host on that VLAN shows:

```
C:\> ipconfig
Ethernet adapter Ethernet:
   IPv6 Address. . . . . . . . . . . : 2001:db8:a100:10:5c3f:1b2a:9e44:7d10
   Temporary IPv6 Address. . . . . . : 2001:db8:a100:10:a1b2:c3d4:e5f6:0718
   Link-local IPv6 Address . . . . . : fe80::5c3f:1b2a:9e44:7d10%7
   Default Gateway . . . . . . . . . : fe80::1%7
```

Observations. The global address shares the `/64` prefix. The temporary address is a privacy address that changes and is used for outgoing connections. The link-local address begins with `fe80` and the zone `%7` identifies the interface. The default gateway is a link-local address, which is normal.

On Linux:

```
$ ip -6 addr show dev eth0
inet6 2001:db8:a100:10:5c3f:1b2a:9e44:7d10/64 scope global dynamic mngtmpaddr
inet6 fe80::5c3f:1b2a:9e44:7d10/64 scope link
$ ping -6 -c 2 2001:db8:a100:10::1
```

**経路集約の確認**: サブネット `10.1.0.0/24`、`10.1.1.0/24`、`10.1.2.0/24`、`10.1.3.0/24` は `10.1.0.0/22` に集約されます。256 アドレスのサブネット 4 つで 1024 アドレスとなり、1024 は 10 ホストビットに相当するため、32 マイナス 10 で /22 となるためです。支店ルーターは 4 つの経路ではなく 1 つの経路のみを広告します。

### IPv4 と IPv6 の比較

| 機能 | IPv4 | IPv6 |
|---|---|---|
| アドレス長 | 32 ビット | 128 ビット |
| 表記法 | ドット付き 10 進数 | 16 進数、コロン区切り |
| ブロードキャスト | あり | なし（代わりにマルチキャスト） |
| アドレス解決 | ARP | Neighbor Discovery |
| 構成方法 | DHCP、静的 | SLAAC、DHCPv6、静的 |
| ヘッダー | 可変長、チェックサムあり | 固定 40 バイト、チェックサムなし |
| NAT の必要性 | 高い | 不要 |

すべてのCIDR割り当て、予約、NATプールを単一のIPAM台帳で一元管理してください。

:::predict IPv6アドレス `2001:0db8:0000:0000:0000:ff00:0042:8329` の最短圧縮表記は何ですか。
先頭ゼロを省き最長の連続ゼロを1回だけ圧縮すると `2001:db8::ff00:42:8329` になります。
:::

:::warning 同じIPv6アドレス内で `::` を2回使わない
- **`::` を 2 回使用すること**: 1 つのアドレス内で `::` を使用できるのは 1 回だけです。
- **LAN で /64 以外のプレフィックスを使用すること**: SLAAC には /64 が必要です。
- **NAT をファイアウォールだと思い込むこと**: ホストがグローバルアドレスを取得するため、IPv6 でもステートフルファイアウォールを導入してください。
- **リンクローカルアドレスにゾーンが必要なことを忘れること**: マルチインターフェースホストでは、インターフェース（`%7`、`%eth0`）を指定してください。
- **問題を「修正」するために IPv6 を無効化すること**: 機能が壊れたり、本来の障害原因が隠れたりします。適切にトラブルシューティングを行ってください。
- **拠点間でのアドレス範囲の重複**: 割り当て済みのすべてのプレフィックスを記録する IP アドレス管理（IPAM）台帳を維持してください。
:::

:::exam-lens VLSM、NAT/PAT、IPv6表記ルールを確実に適用する
- プレフィックスから IPv6 アドレスの種類を識別できるようにしてください。
- IPv6 アドレスを正しく省略または展開できるようにしてください。
- SLAAC、DHCPv6、および Router Advertisement の役割を説明できるようにしてください。
- スタティック NAT、ダイナミック NAT、および PAT を区別できるようにしてください。
- 連続したサブネットを集約し、デュアルスタック、トンネリング、および NAT64 を認識できるようにしてください。

主なポイント:

- PAT により、多数のプライベートホストが異なる送信元ポートを使用して 1 つのパブリックアドレスを共有できます。
- 連続したサブネットを集約すると、ルーティングテーブルが小さくなります。
- IPv6 は 128 ビットアドレスを持ち、ブロードキャストがなく、通常のサブネットとして /64 を使用します。
- リンクローカル、ユニークローカル、およびグローバルユニキャストが覚えておくべきアドレス種別です。
- ホストは SLAAC または DHCPv6 で構成され、Neighbor Discovery が ARP を置き換えます。
:::
