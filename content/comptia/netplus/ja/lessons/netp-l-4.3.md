---
id: netp-l-4.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-4.3]
lang: ja
title: "ネットワークセキュリティ機能と防御手法"
summary: "ネットワーク防御の適用方法：デバイスのハードニング、ACLとファイアウォールルール、NACと802.1X、ポートセキュリティ、スクリーンドサブネット、IDSとIPS、コンテンツフィルタリング、VPNと無線セキュリティ、安全な管理について学びます。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/hardening
    title: "Hardening (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["hardening"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy"
    checked: 2026-11-24
    expect: ["firewall"]
  - url: https://csrc.nist.gov/glossary/term/network_access_control
    title: "Network access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["network access control"]
  - url: https://www.ieee802.org/1/pages/802.1x-2010.html
    title: "IEEE 802.1X Port-Based Network Access Control (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["port-based network access control"]
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems"
    checked: 2026-11-24
    expect: ["intrusion detection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ACL順序ミスでpermit行より先にHTTPSが遮断される
4つのクリニックを運営する医療法人がリスクアセスメントを受けたところ、いくつかの指摘事項が出ました。スイッチがいまだにデフォルトパスワードを使用し不要なサービスを動かしていること、壁のポートに接続したあらゆる機器がネットワークへアクセスできること、患者向け公開ポータルサーバーが社内ネットワーク上に置かれていること、侵入検知が存在しないこと、そしてスタッフが任意のサイトを閲覧できることです。IT業者は、診療業務を止めることなく、これらの指摘を具体的な防御策へと落とし込む必要があります。
:::

## ファイアウォール、ACL、IDS/IPS、NAC、VPN、ハニーポットを適用する

### デバイスのハードニング

- **デフォルト認証情報を変更**し、中央AAA（RADIUSまたはTACACS+）を備えた個人アカウントを使用し、対応している場合は強力なパスワードとMFAを強制します。
- **不要なサービスとポートを無効化**します（Telnet、HTTP管理、不要なプロトコル）。未使用のスイッチポートはシャットダウンし、未使用VLANに割り当てます。
- **ファームウェアにパッチを適用**し、ベンダーのセキュリティアドバイザリを追跡します。
- **安全なプロトコル**を使用します（SSH、HTTPS、SNMPv3、SFTP）。
- **ログインバナー**、セッションタイムアウト、中央サーバーへのログ送信を設定します。
- **ハードニング済みベースライン構成**を保持し、機器の設定をそれと比較します。

### アクセス制御リストとファイアウォールルール

**ACL**はインターフェースまたはVLANに適用されるpermit（許可）とdeny（拒否）文の順序付きリストです。ルールは上から順に評価され、最初に一致したものが適用され、末尾の**暗黙の拒否（implicit deny）**が許可されなかったすべての通信を破棄します。ファイアウォールはさらに**ステートフルインスペクション**（接続を追跡し戻り通信を自動許可する機能）、**次世代ファイアウォール（NGFW）**におけるアプリケーション認識機能、ユーザーID連携、脅威フィードを加えます。ルールは具体的なものから一般的なものへと記述し、各ルールの目的を文書化して定期的に見直してください。

### ネットワークアクセス制御

**NAC（Network Access Control）**は、ネットワークアクセスを許可する前に端末とユーザーを検証します。

- **IEEE 802.1X**ポートベースアクセス制御：**サプリカント**（端末）が**オーセンティケーター**（スイッチまたはAP）に対して認証を行い、オーセンティケーターは認証情報を**認証サーバー**（RADIUS）へ渡します。認証が成功するまで、そのポートは認証トラフィックのみを通過させます。
- **MAC認証バイパス（MAB）**：802.1Xに対応できない機器（プリンターや一部の医療機器）向けに使いますが、MACアドレスは偽装可能なため注意が必要です。
- **ポスチャー評価（Posture assessment）**：パッチ適用状況、ウイルス対策、暗号化状態を確認し、準拠していない端末を検疫VLANへ隔離できます。
- **ポートセキュリティ**：1つのポートで使用できるMACアドレスの数やアドレス自体を制限します。

### ゾーンとスクリーンドサブネット

**スクリーンドサブネット**（歴史的にはDMZと呼ばれます）は、Webポータルやメールゲートウェイなどインターネットから到達可能である必要があるサービスを、外部と内部ネットワークの間に配置する領域です。ファイアウォールルールにより、インターネットからはそれらのサービスのみへ到達でき、スクリーンドサブネットから内部ネットワークへは特定の要件に限って到達できるようにします。**セグメンテーション**と**マイクロセグメンテーション**は、同じ考え方をネットワーク内部にも適用するものです。

### 検知と防御

- **IDS**（侵入検知システム）はトラフィックを監視して警告を発し、**IPS**（侵入防止システム）はインラインに配置されて通信を遮断できます。検知手法には**シグネチャベース**（既知のパターン）と**アノマリベース**（異常な振る舞い）があります。配置形態にはネットワークベース（NIDS/NIPS）とホストベース（HIDS/HIPS）があります。
- **ハニーポット**は、正規ユーザーがアクセスしない場所を探索する攻撃者を検知します。

### コンテンツフィルタリングとその他の制御

- **URLおよびDNSフィルタリング**は、悪意のあるカテゴリや不適切なカテゴリをブロックします。
- **メールセキュリティゲートウェイ**は、フィッシングやマルウェアをフィルタリングします。
- **データ損失防止（DLP）**は、機密データがネットワーク外へ持ち出されるのを検知します。
- **ジオフェンシング**は、地理的な位置に基づいてアクセスを制限します。

### 無線およびVPNセキュリティ

802.1Xを用いたWPA3またはWPA2-Enterprise、ゲスト分離、不正AP検知、そして強力な暗号化とMFAを備えたVPNを組み合わせます（リモートアクセスのレッスンも参照してください）。

| 指摘事項 | 対策 |
|---|---|
| デフォルトパスワード、不要サービス | ハードニングベースライン、AAA、サービス無効化 |
| あらゆる機器が接続可能 | 例外向けMABを併用した802.1X、ポスチャーチェック |
| 内部ネットワーク上の公開サーバー | 厳格なファイアウォールルールを伴うスクリーンドサブネット |
| 検知手段の欠如 | IDS/IPSと中央ログ集約 |
| 無制限のWeb閲覧 | DNSまたはURLフィルタリング |

### ルールの見直しと最小権限

ファイアウォールのルールベースは年月とともに肥大化します。少なくとも年に1回は見直しを行い、ヒット数がゼロのルールを削除し、広範なルール（任意の送信元、任意のポート）を具体的なルールへ置き換え、各ルールに責任者とチケット番号があるか確認し、拒否されたトラフィックのログ記録が有効になっていることを確認してください。管理アクセスにも最小権限を適用し、エンジニアには各機器クラスで必要最小限のロールのみを与えます。

```oca-lab
{
  "id": "netp-l-4-3-acl-first-match",
  "type": "policy",
  "evaluation": "first-match",
  "title": "DMZ境界のACL first-match隠蔽を修正する",
  "prompt": "dmz/webのHTTPS(443)を外部へ許可し、SSH(22)とDB(5432)を遮断してください。",
  "trademark": "CompTIA Network+ (N10-009) 試験領域のトピックに基づくブラウザシミュレーションラボです。CompTIA および Network+ は CompTIA, Inc. の登録商標です。OpenCert Academy は CompTIA と提携していません。",
  "rules": [
    {
      "id": "deny-all-shadow",
      "effect": "DENY",
      "subject": "internet",
      "action": "*",
      "resource": "dmz/web",
      "enabled": true
    },
    {
      "id": "allow-web-https",
      "effect": "ALLOW",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "dmz/web",
      "enabled": true
    },
    {
      "id": "deny-ssh-dmz",
      "effect": "DENY",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "dmz/web",
      "enabled": true
    },
    {
      "id": "deny-db-direct",
      "effect": "DENY",
      "subject": "internet",
      "action": "tcp:5432",
      "resource": "internal/db",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "外部ユーザーがdmz/webのHTTPSへ接続",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "dmz/web",
      "expect": "ALLOW",
      "explain": "allow-web-https より上の deny-all-shadow を無効化してください。"
    },
    {
      "label": "外部ユーザーがdmz/webへSSH試行",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "dmz/web",
      "expect": "DENY",
      "explain": "deny-ssh-dmz によりSSHは遮断されます。"
    },
    {
      "label": "外部ユーザーがinternal/dbのPostgreSQL試行",
      "subject": "internet",
      "action": "tcp:5432",
      "resource": "internal/db",
      "expect": "DENY",
      "explain": "deny-db-direct によりDB直接接続は遮断されます。"
    }
  ]
}
```

## Evaluate first-match rules and explicit deny placement

The provider's rollout, clinic by clinic:

1. **Hardening**: new baseline for switches and firewalls, local admin accounts removed except one emergency account in a vault, TACACS+ for engineers, SSH only, SNMPv3, unused ports shut and moved to VLAN 999.
2. **802.1X on wall ports** with RADIUS, in **monitor mode** for two weeks to see which devices fail, then enforcement. Medical devices that cannot do 802.1X use MAB with profiling and land in a restricted VLAN.

```
aaa new-model
aaa authentication dot1x default group radius
dot1x system-auth-control
interface range GigabitEthernet1/0/1 - 40
 switchport mode access
 authentication port-control auto
 mab
 dot1x pae authenticator
```

3. **Screened subnet**: the patient portal moves to a separate firewall zone. Rules:

```
Allow  INTERNET -> PORTAL     TCP 443
Allow  PORTAL   -> APP-DB     TCP 5432 (one database host only)
Deny   PORTAL   -> INTERNAL   any (log)
Deny   INTERNET -> INTERNAL   any (log)
```

4. **IPS**：ポータルを発着するトラフィックに対してNGFW上でIPSを有効化し、アラートをSIEMへ送信します。
5. **DNSフィルタリング**：全クリニックに導入し、マルウェア、フィッシング、アダルトカテゴリをブロックしつつ、例外申請プロセスを設けます。

事後評価によって5つの指摘事項すべてがクローズされます。

ACLは必ず具体的ルールから一般的ルールへ並べ、適用前に隔離端末から検証してください。

:::predict 上から評価するACLで広い `DENY ANY` が狭い `PERMIT HTTPS` より上にあるとどうなりますか。
最初の一致で評価が止まるため、狭いPERMITに到達する前にすべての通信がDENYで破棄されます。
:::

:::warning 広いdeny文を特定のallow例外より前に置かない
- **初日から802.1Xを強制モードにすること。** プリンターや医療機器が通信不能になります。モニターモードから開始して例外を整理してください。
- **permit文より上にdenyルールを置くACL。** 最初に一致したルールが適用されるため、意図せずトラフィックが遮断されます。ルールの順序を慎重に設定してください。
- **「any any」の一時的なルール。** そのまま恒久化しがちです。期限と見直しを伴う具体的なルールを使ってください。
- **内部向けアクセスが広すぎるスクリーンドサブネット上のホスト。** ポータルが侵害されるとおおよそすべてに到達できてしまいます。必要な通信フローのみを許可してください。
- **チューニングなしでIPSを遮断モードにすること。** 誤検知によってクリニックのシステムが止まります。まず検知モードで調整してください。
- **一度ハードニングしたら終わりとすること。** 設定は徐々に逸脱します。ベースラインと継続的に比較してください。
- **MAC認証バイパスを過信すること。** MACアドレスは容易にコピーできます。MAB対象の機器は必要な通信のみを許可する制限VLANに置き、プリンターになりすましたノートPCを見抜くためにデバイスプロファイリングを併用してください。
:::

:::exam-lens ACLルール順序を正し多層防御技術を選ぶ
- 認証情報、サービス、パッチ適用、安全なプロトコルといったデバイスハードニングを適用できること。
- 暗黙の拒否を含め、ACLおよびファイアウォールルールを読み解き順序立てられること。
- NAC、802.1Xの役割、MAB、ポスチャーチェック、ポートセキュリティを説明できること。
- スクリーンドサブネットとセグメンテーションを設計できること。
- IDSとIPS、シグネチャ検知とアノマリ検知、およびコンテンツフィルタリングを選択できること。

主なポイント:

- ハードニングされた機器にはデフォルト設定や不要なサービスがなく、安全なプロトコルのみが動いています。
- ACLとファイアウォールは記載順にトラフィックをフィルタリングし、末尾に暗黙の拒否を持ちます。
- 802.1XとNACは、どの端末とユーザーにアクセスを許可するかを決定します。
- スクリーンドサブネットは公開サービスを内部ネットワークから隔離します。
- IDS、IPS、コンテンツフィルタリングが脅威を検知および遮断します。
:::
