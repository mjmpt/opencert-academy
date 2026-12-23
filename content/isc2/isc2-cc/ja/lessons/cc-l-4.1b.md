---
id: cc-l-4.1b
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-4.1]
lang: ja
title: "ネットワークの脅威と防御：DDoS、中間者攻撃、マルウェア、IDS、IPS"
summary: "ネットワークとホストに対する一般的な攻撃（サービス拒否、中間者攻撃、スプーフィング、マルウェア、サイドチャネル手法）と、それらを検知または阻止する防御策（IDS、IPS、アンチマルウェア、フィルタリング、監視）を解説します。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/intrusion_detection_system
    title: "Intrusion detection system (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["intrusion detection system"]
  - url: https://csrc.nist.gov/glossary/term/firewall
    title: "Firewall (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["firewall"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief IDSがポートスキャンと不審な外向き通信を検知する
ブラックフライデー当日、オンライン家電ショップの Web サイトが極端に遅くなりました。アクセス量は通常の 40 倍に達し、数千ものアドレスから送信されています。同じ週に、ホテルに滞在していた営業担当者が「Hotel_Guest_Free」という無料 Wi-Fi に接続したところ、後日メールのパスワードが変更されていることに気付きました。さらに倉庫の PC のエンドポイントツールが、共有ドライブを暗号化しているファイルを検知しました。セキュリティチームはそれぞれの攻撃について経営陣へ説明し、どの防御策があれば阻止または検知できたかを報告する必要があります。
:::

## DDoS、MitM、マルウェア、IDS、IPSの動作を区別する

### サービス拒否攻撃

**サービス拒否（DoS：Denial-of-service）**攻撃は、システムを過負荷にするか欠陥を悪用することで利用不能にしようとする攻撃です。**分散型サービス拒否（DDoS：Distributed denial-of-service）**攻撃は、多くの場合感染した端末で構成される**ボットネット（botnet）**を利用して多数の送信元から攻撃を行うため、アドレス単位での遮断が困難になります。主な種類は次のとおりです。

- **ボリューム攻撃（Volumetric）**：UDP フラッドや、公開 DNS・NTP サーバーを悪用した増幅（アンプリフィケーション）攻撃などで、ネットワーク回線をトラフィックで飽和させます。
- **プロトコル攻撃（Protocol）**：TCP ハンドシェイクを多数開始したまま完了させない **SYN フラッド**などで、サーバーやファイアウォールのリソースを枯渇させます。
- **アプリケーション層攻撃（Application layer）**：ショップの検索機能を連続実行するなど、正規に見えるリクエストを大量に送り、アプリケーションを過負荷にします。

防御策としては、トラフィックを吸収・フィルタリングするプロバイダーやクラウド基盤の **DDoS 対策サービス**、**コンテンツデリバリーネットワーク（CDN）**、レート制限、SYN クッキー、回線や処理能力の増強、ISP との事前対応計画などが挙げられます。

### 中間者攻撃とオンパス攻撃

**中間者攻撃（MITM：Man-in-the-middle）**または**オンパス（on-path）攻撃**では、攻撃者が密かに通信当事者 2 者の間に割り込み、通信を盗聴または改ざんします。代表的な例は次のとおりです。

- **Evil Twin（悪魔の双子）Wi-Fi**：正規に見える名前を使った偽のアクセスポイント。
- **ARP スプーフィング**（またはポイズニング）：ローカルネットワーク上で他のデバイスの IP アドレスになりすまし、通信を攻撃者経由に誘導します。
- **DNS スプーフィング**：偽の DNS 応答を送り、ユーザーを偽のサイトへ誘導します。
- **セッションハイジャック**：セッショントークンを盗み、ログイン済みセッションを乗っ取ります。

防御策は、認証を伴う暗号化（**TLS/HTTPS**、VPN）、証明書検証、Web サイトでの HSTS、利用可能な場所での **DNSSEC**、ARP スプーフィング対策となるスイッチ機能、公衆 Wi-Fi に関するユーザー教育です。

### スプーフィングとその他の攻撃

- **IP スプーフィング**：パケットの送信元アドレスを偽装する手法で、DDoS でよく使われます。
- **MAC スプーフィング**：デバイスのハードウェアアドレスを変更し、単純なネットワークアクセス制御を回避します。
- **リプレイ攻撃（Replay）**：認証メッセージなどの正当な通信を捕捉し、そのまま再送する攻撃です。タイムスタンプ、ノンス（nonce）、セッショントークンで防御します。
- **ネットワーク経由のパスワード攻撃**：総当たり攻撃（ブルートフォース）、漏洩パスワードを使うクレデンシャルスタッフィング、多数のアカウントに対してよくあるパスワードを試すパスワードスプレー攻撃などがあります。MFA、アカウントロックやスロットリング、監視によって防御します。

### マルウェア

**マルウェア（Malware）**は危害を加える目的で作られたソフトウェアです。主な種類は次のとおりです。

- **ウイルス（Virus）**：ファイルに付着し、そのファイルが実行されることで拡散します。
- **ワーム（Worm）**：ユーザーの操作なしに、ネットワーク経由で自律的に拡散します。
- **トロイの木馬（Trojan）**：有用なソフトウェアを装いますが、内部に悪意ある機能を含んでいます。
- **ランサムウェア（Ransomware）**：データを暗号化または窃取し、金銭を要求します。
- **スパイウェア（Spyware）**と**キーロガー（Keyloggers）**：密かに情報を収集します。
- **ルートキット（Rootkit）**：システムの深部に潜伏し、特権アクセスを維持します。
- **ボットネットエージェント**：デバイスをグループの一部として遠隔操作できるようにします。
- **ファイルレスマルウェア**：OS 標準のツールを使ってメモリ上で動作し、ファイルをほとんど残しません。

防御策としては、アンチマルウェアおよび **EDR（Endpoint Detection and Response）**、パッチ適用、最小権限、アプリケーション許可リスト、メールおよび Web フィルタリング、ネットワークセグメンテーション、ランサムウェア対策としてのオフラインバックアップが挙げられます。

### 侵入検知と侵入防御

- **侵入検知システム（IDS：Intrusion detection system）**は、トラフィックやホストの活動を監視し、不審な挙動に対して**アラートを発報**します。これは**検知的（detective）**な仕組みであり、通常はトラフィックのコピーを監視する形で配置されます。
- **侵入防御システム（IPS：Intrusion prevention system）**は通信経路上の**インライン（inline）**に配置され、悪意のあるトラフィックをリアルタイムで**遮断（block）**できます。**予防的（preventive）**ですが、誤検知（フォールスポジティブ）によって正規の通信を止めてしまうリスクがあります。
- **ネットワークベース（NIDS/NIPS）**はネットワークトラフィックを監視し、**ホストベース（HIDS/HIPS）**は個々のシステム上で動作します。
- 検知手法には、既知のパターンを用いる**シグネチャベース**（誤検知は少ないが未知の攻撃を見逃す）と、ベースラインからの逸脱を見る**アノマリ（振る舞い）ベース**（未知の攻撃を発見できるが誤検知が増えやすい）があります。

### 監視とロギング

ファイアウォール、IDS/IPS、サーバー、エンドポイントはログを出力します。**SIEM** はそれらを収集して相関分析するため、複数回のログイン失敗の後に新しい国からログイン成功があった、といった複数システムにまたがるパターンを 1 つのアラートとして把握できます。

### ネットワーク攻撃と防御における AI

攻撃者は説得力のあるフィッシングメールの作成やスキャンの自動化に AI を利用します。防御側も異常検知や EDR に機械学習を活用します。AI ベースの検知も引き続きチューニングと人間によるレビューが必要です。

### サイドチャネルと物理的なネットワーク攻撃

マルウェアを必要としない攻撃もあります。攻撃者が会議室の空きネットワークポートに小型デバイスを接続したり、不正な Wi-Fi アクセスポイントを設置したりするケースです。ポートセキュリティ、NAC、定期的な無線スキャンによってこれらを検知または阻止します。

```oca-lab
{
  "id": "cc-l-4-1b-firewall-policy",
  "type": "policy",
  "title": "境界ファイアウォールルール評価",
  "prompt": "外部クライアントがWebゲートウェイのHTTPS(443)へ接続でき、レガシーTelnet(23)とDB直接アクセス(5432)を遮断するよう最小ルールを有効化してください。",
  "trademark": "ISC2 Certified in Cybersecurity (CC) 試験概要に基づくブラウザシミュレーションです。ISC2 および Certified in Cybersecurity は ISC2, Inc. の商標です。OpenCert Academy は ISC2 と提携していません。",
  "rules": [
    {
      "id": "allow-https-web",
      "effect": "ALLOW",
      "subject": "internet_client",
      "action": "tcp:443",
      "resource": "dmz/web-gateway",
      "enabled": true
    },
    {
      "id": "allow-telnet-legacy",
      "effect": "ALLOW",
      "subject": "internet_client",
      "action": "tcp:23",
      "resource": "dmz/web-gateway",
      "enabled": true
    },
    {
      "id": "deny-telnet-edge",
      "effect": "DENY",
      "subject": "internet_client",
      "action": "tcp:23",
      "resource": "dmz/web-gateway",
      "enabled": false
    },
    {
      "id": "deny-direct-db",
      "effect": "DENY",
      "subject": "internet_client",
      "action": "tcp:5432",
      "resource": "internal/customer-db",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "外部クライアントがTCP 443でWebゲートウェイへ接続する",
      "subject": "internet_client",
      "action": "tcp:443",
      "resource": "dmz/web-gateway",
      "expect": "ALLOW",
      "explain": "DMZ WebゲートウェイへのHTTPS通信は明示的に許可されています。"
    },
    {
      "label": "外部クライアントがTCP 23でTelnetを試みる",
      "subject": "internet_client",
      "action": "tcp:23",
      "resource": "dmz/web-gateway",
      "expect": "DENY",
      "explain": "平文管理を遮断するため deny-telnet-edge を有効化（または allow-telnet-legacy を無効化）してください。"
    },
    {
      "label": "外部クライアントがTCP 5432でDBへ直接アクセスを試みる",
      "subject": "internet_client",
      "action": "tcp:5432",
      "resource": "internal/customer-db",
      "expect": "DENY",
      "explain": "インターネットから内部DBへの直接通信は拒否し続ける必要があります。"
    }
  ]
}
```

## Tune detection and blocking rules at the network edge

The team's explanation to management:

```text
Black Friday slowdown: application-layer DDoS from a botnet
  Would have helped: cloud DDoS protection + CDN, rate limits on search,
                     WAF rules, prearranged plan with ISP
Hotel Wi-Fi: evil twin MITM; rep logged in to a fake webmail page
  Would have helped: always-on VPN on laptops, MFA on email, training
Warehouse PC: ransomware (trojan from a fake invoice attachment)
  Detected by: EDR (encryption behaviour), contained by isolating the PC
  Would have helped more: email attachment filtering, no admin rights,
                          segmented file shares, offline backups
Monitoring: IDS on the internet edge, IPS mode after tuning; SIEM rules
```

### IPS のチューニング

ネットワークチームはまず、新しいシステムを IDS モードで 1 か月間稼働させました。データ持ち出しのように見えるバックアップツールなど、誤検知の原因を取り除いた上で、初めてインラインで既知の攻撃シグネチャを遮断する IPS モードへ切り替えました。

### DDoS 対応計画のテスト

また、DDoS 対策プロバイダーと計画的なテストを実施し、トラフィックが数分以内にスクラビングサービスへ切り替わり、ショップへのアクセスが維持されることを確認しました。

:::predict IDSとIPSの運用上の主な違いは何ですか。
IDSは受動的に監視して警告を発し、IPSはインラインに配置されて悪意ある通信を能動的に遮断または破棄できます。
:::

:::warning 受動的な検知と能動的な防御を混同しない
- **IDS と IPS を混同すること。** IDS はアラートを出し、IPS はインラインで遮断します。
- **ファイアウォールだけで DDoS を防げると思うこと。** 大規模なフラッド攻撃は、ファイアウォールに届く前に回線を飽和させます。
- **すべてのマルウェアを「ウイルス」と呼んでしまうこと。** ワーム、トロイの木馬、ランサムウェア、ルートキットの違いを押さえる必要があります。
- **HTTPS のサイトなら常に安全だと思い込むこと。** フィッシングサイトでも有効な証明書を取得している場合があります。
- **シグネチャだけに頼ること。** 未知の新しい攻撃を見逃します。
:::

:::exam-lens 各ネットワーク攻撃パターンに適切な防御を選ぶ
- DoS と DDoS 攻撃の種類と防御策を説明する。
- Evil Twin、ARP スプーフィング、DNS スプーフィングなどの MITM 攻撃を説明する。
- 振る舞いからマルウェアの種類を識別する。
- IDS と IPS、ネットワークベースとホストベース、シグネチャ検知とアノマリ検知を区別する。

主なポイント:

- DDoS は多数の送信元を使って可用性を損ないます。クラウド DDoS 対策や CDN が有効です。
- MITM 攻撃者は通信当事者の間に割り込みます。暗号化と認証で防御します。
- マルウェアは拡散方法や動作によって種類が異なります。
- IDS は検知し、IPS はインラインで防御します。シグネチャ方式とアノマリ方式は互いに補完し合います。
- SIEM は多くのソースからログを相関分析し、実用的なアラートを生成します。
:::
