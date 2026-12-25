---
id: ccna-l-5.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.4]
lang: ja
title: "ネットワーク運用における SNMP: マネージャー、エージェント、MIB、ポーリング、トラップ、バージョン"
summary: "SNMP がデバイスのデータを収集し、アラートを送る仕組み、マネージャー、エージェント、MIB、OID の役割、操作とポート、SNMPv2c と SNMPv3 のセキュリティの違い、安全な IOS の設定を扱います。"
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc3411
    title: "RFC 3411, An Architecture for Describing SNMP Management Frameworks (IETF)"
    checked: 2026-11-25
    expect: ["SNMP"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-17/configuration_guide/nmgmt/b_1717_nmgmt_9300_cg/configuring_simple_network_management_protocol.html
    title: "Network Management Configuration Guide, Cisco IOS XE 17.17.x (Catalyst 9300 Switches), Configuring Simple Network Management Protocol [Cisco Catalyst 9300 Series Switches]"
    checked: 2026-12-25
    expect: ["SNMP agent", "authPriv", "informs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 監視セキュリティ監査: 200 台の平文 `public` SNMPv2c と不安定な trap 通知を廃止
ある会社の監視システムは、すべての WAN リンクの帯域幅をグラフ化し、インターフェイスがダウンするとアラートを出します。200 台すべてのデバイスで、コミュニティ文字列 "public" を使った SNMPv2c を利用しています。セキュリティ監査では 3 つの問題が指摘されました。コミュニティは既定値であること、平文で送られること、そしてネットワーク上のどのホストからでもデバイスに問い合わせられることです。監査ではさらに、先月の障害時に、インターフェイス ダウンのアラートの一部が監視サーバーに届かなかったことも指摘されています。ネットワーク チームは、SNMPv3 に移行し、アクセスを制限し、アラートの信頼性を高め、グラフが引き続き機能することを示さなければなりません。
:::

## SNMP の構成と version の選択

### SNMP の用途

Simple Network Management Protocol (SNMP) を使うと、中央のシステムからデバイスの値を読み取れます。値には、インターフェイスのカウンター、CPU 負荷、温度などがあります。また、何かが起きたときにアラートを受け取れます。SNMP はネットワーク監視の古典的な基盤であり、ストリーミング テレメトリや API が広がった今でも、多くのツールが依然として SNMP に依存しています。

### 構成要素

| 構成要素 | 役割 |
|---|---|
| **SNMP マネージャー** (NMS) | デバイスをポーリングし、通知を受け取る監視サーバー |
| **SNMP エージェント** | 問い合わせに応答し、通知を送る、デバイス上のソフトウェア |
| **MIB** (Management Information Base) | デバイスが公開する変数を構造化して集めたもの |
| **OID** (オブジェクト識別子) | MIB ツリー内の各変数の一意な数値アドレス |

たとえば、インターフェイスのカウンターは標準の IF-MIB で定義されています。マネージャーは OID を要求し、エージェントが値を返します。

### 操作

| 操作 | 方向 | ポート | 用途 |
|---|---|---|---|
| **Get**、**GetNext**、**GetBulk** | マネージャーからエージェント | UDP 161 | 値を読み取る。GetBulk は多数の値を一度に読み取る (v2c と v3) |
| **Set** | マネージャーからエージェント | UDP 161 | 値を変更する。実際にはほとんど許可されない |
| **Trap** | エージェントからマネージャー | UDP 162 | 確認応答のない通知。リンク ダウンなど |
| **Inform** | エージェントからマネージャー | UDP 162 | 確認応答のある通知。確認されるまでエージェントが再送する |

**ポーリング** は、グラフとトレンドを作ります。マネージャーが数分ごとに問い合わせます。**通知** は素早いアラートを提供します。デバイスがすぐに報告します。混雑している、または故障しているネットワークでは、トラップが失われることがあり、そのことは誰にもわかりません。インフォームはマネージャーが確認するため、重要なアラートには、インフォームのほうが信頼できます。

### バージョン

| バージョン | セキュリティ | 補足 |
|---|---|---|
| SNMPv1 | コミュニティ文字列、平文 | レガシー |
| SNMPv2c | コミュニティ文字列、平文 | GetBulk とインフォームを追加 |
| **SNMPv3** | 認証と暗号化を備えたユーザー | 推奨 |

コミュニティ文字列は、平文で送られる共有パスワードのように機能します。それを取得した者は、読み取りのみのコミュニティであればデバイスを読み取れ、読み書きのコミュニティであればデバイスを変更できます。

SNMPv3 は **セキュリティ レベル** を定義します。

| レベル | 認証 | 暗号化 |
|---|---|---|
| noAuthNoPriv | なし (ユーザー名のみ) | なし |
| authNoPriv | あり。たとえば SHA | なし |
| **authPriv** | あり | あり。たとえば AES |

**authPriv** を使い、ACL で各デバイスに問い合わせできるマネージャーのアドレスを制限してください。

### ポーリング間隔とカウンターのラップ

グラフは、インターフェイスで受信したオクテット数のように、増加し続けるカウンターを繰り返しポーリングして作られます。マネージャーは、次の値から前の値を引き、その間の時間で割って、レートを求めます。古い 32 ビットのカウンターは、高速なリンクでは急速に一周 (ラップ) してしまいます。そのため、5 分ごとにポーリングされたギガビット インターフェイスは、ポーリングの間に一周してしまい、誤ったグラフを生じさせることがあります。この理由から、IF-MIB では 64 ビットの大容量カウンターが定義されており、SNMPv2c と SNMPv3 はこれを読み取れます。ポーリング間隔を短くすると、グラフは細かくなりますが、デバイスとマネージャーの負荷が増えます。そのためチームは、デバイスの役割ごとに間隔を選びます。

## 安全な SNMP 運用の設定

### 古い設定



ACL がなく、既定のコミュニティを使い、平文で、確認応答のないトラップを送っています。

### 新しい SNMPv3 の設定



- **ビュー** は、グループが見られる MIB の範囲を定義します。`iso included` はすべてを意味します。
- **グループ** は、セキュリティ レベル (`priv` は authPriv を意味する)、読み取りビュー、ACL を設定します。
- **ユーザー** はグループに所属し、独自の認証パスワードとプライバシー パスワードを持ちます。
- **host** の行は、SNMPv3 authPriv を使って、通知をインフォームとして送ります。

SNMPv3 のユーザーは、鍵が別に保存されるため、`show running-config` には表示されません。次のコマンドで確認します。



`show snmp` には、パケットのカウンターが表示されます。これには、不正なコミュニティ名や不明なユーザーのカウントも含まれます。マネージャーがタイムアウトを報告したときに役立ちます。

### マネージャーの更新

監視サーバーでは、各デバイスのエントリを SNMPv3 に変更します。同じユーザー名、認証プロトコルとパスワード、プライバシー プロトコルとパスワードを設定します。チームはまず 1 つの拠点を移行し、グラフに欠けがなく継続していることを確認してから、自動化ツールで変更を展開します。

### アラートのテスト

メンテナンス時間帯に、チームはラボ ルーターのテスト用インターフェイスを shutdown します。マネージャーはインフォームを受信し、ルーターのカウンターには、インフォームが確認応答されたことが示されます。インフォームを使うと、短時間のネットワーク問題の間に送られた通知は、失われるのではなく再送されます。

:::predict NMS はポーリングで値を取得できますが、回線障害の trap が届きません。どの通信経路を分けて確認しますか？
manager と agent 間のポーリング要求/応答と、agent から manager への通知経路を分けて検証します。SNMPv3 user/group/view、trap host、UDP 162、source interface、ACL/firewall、engine/user 設定、NTP、受信側のログを照合します。
:::

:::warning SNMP 运用の注意
- SNMPv2c community は平文 credential として扱い、Internet や untrusted management segment に露出させません。
- SNMPv3 は auth と privacy を設定し、read-only view と least-privilege group を使います。
- trap storm は manager と network を圧迫します。必要な notification を選び、rate/receiver capacity を確認します。
- UDP 161 は polling、UDP 162 は notification receiver の基本 port です。
:::

:::exam-lens CCNA 200-301 v2.0 objective 5.4 SNMP
- manager、agent、MIB、OID、poll、trap/inform の役割を説明します。
- SNMPv2c と SNMPv3 authNoPriv/authPriv の security を比較します。
- device/manager の port、ACL、trap destination、NTP を検証します。
:::

## SNMPv3 の設定と確認

```text
no snmp-server community public RO
access-list 20 remark NMS monitoring server only
access-list 20 permit host 10.0.0.70

snmp-server view ALL iso included
snmp-server group MON v3 priv read ALL access 20
snmp-server user nms MON v3 auth sha <auth-pass> priv aes 128 <priv-pass>
snmp-server trap-source Loopback0
snmp-server host 10.0.0.70 informs version 3 priv nms
snmp-server enable traps snmp linkdown linkup
```

```text
core-sw1# show snmp user
core-sw1# show snmp group
core-sw1# show snmp engineID
core-sw1# show snmp
```
