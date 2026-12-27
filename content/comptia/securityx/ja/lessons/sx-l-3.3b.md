---
id: sx-l-3.3b
exam: securityx
exam_version: V5 (CAS-005), exam objectives version 3.0
objective_ids:
- securityx-3.3
lang: ja
title: DNSSEC、802.1X/NAC、IDS/IPS、セキュアルーティングのトラブルシューティング
summary: DNSSEC検証、IEEE 802.1XとNACオンボーディング、インラインIDS/IPSチューニング、BGPルートセキュリティにわたるエンタープライズネットワーク信頼障害を診断します。
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/81/2/final
  title: NIST SP 800-81-2, Secure Domain Name System (DNS) Deployment Guide
  checked: 2026-12-22
  expect:
  - Secure Domain Name System
- url: https://www.rfc-editor.org/rfc/rfc9364.html
  title: RFC 9364, DNS Security Extensions (DNSSEC)
  checked: 2026-12-22
  expect:
  - DNSSEC
- url: https://csrc.nist.gov/pubs/sp/800/94/final
  title: NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems (IDPS)
  checked: 2026-12-22
  expect:
  - Intrusion Detection and Prevention
- url: https://csrc.nist.gov/pubs/sp/800/189/final
  title: 'NIST SP 800-189, Resilient Interdomain Traffic Exchange: BGP Security and DDoS Mitigation'
  checked: 2026-12-22
  expect:
  - Resilient Interdomain Traffic Exchange
- url: https://www.rfc-editor.org/rfc/rfc8210.html
  title: RFC 8210, The Resource Public Key Infrastructure (RPKI) to Router Protocol, Version 1
  checked: 2026-12-22
  expect:
  - The Resource Public Key Infrastructure (RPKI) to Router Protocol
  - trusted cache
- url: https://www.rfc-editor.org/rfc/rfc6811.html
  title: RFC 6811, BGP Prefix Origin Validation
  checked: 2026-12-22
  expect:
  - BGP Prefix Origin Validation
  - 'NotFound: No VRP Covers the Route Prefix'
  - 'Invalid: At least one VRP Covers the Route Prefix'
- url: https://www.rfc-editor.org/rfc/rfc8481.html
  title: RFC 8481, Clarifications to BGP Origin Validation Based on RPKI
  checked: 2026-12-22
  expect:
  - policy MUST NOT be applied
  - Set State, Don't Act
- url: https://www.rfc-editor.org/rfc/rfc3849.html
  title: RFC 3849, IPv6 Address Prefix Reserved for Documentation
  checked: 2026-12-22
  expect:
  - 2001:DB8::/32
  - reserved prefix for use in documentation
- url: https://www.rfc-editor.org/rfc/rfc9319.html
  title: "RFC 9319, The Use of maxLength in the Resource Public Key Infrastructure (RPKI)"
  checked: 2026-12-27
  expect: ["minimal ROAs"]
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
ある企業のキャンパスで、DNSSEC鍵ロールオーバーを完了し、2フロアでIEEE 802.1Xポート強制を有効化し、境界IPSを検知専用からインライン遮断へ切り替え、エッジBGPルーターにRPKI Route Origin Validationを展開しました。20分以内に、再帰リゾルバーが公開パートナードメインに `SERVFAIL` を返し、会議室の電話がネットワーク接続を失い、社内ERPのレポートジョブが転送途中で遮断され、1つの地域プレフィックスがルーティングテーブルから消えました。ネットワークセキュリティエンジニアは、暗号学的検証やネットワークアクセス制御を取り外さずに、各サービスをクリーンに復旧させる必要があります。
:::

## 知っておくべきこと

### DNSSEC検証チェーンのトラブルシューティング

DNSSEC（RFC 9364およびNIST SP 800-81-2）は、ルートゾーンから対象ドメインへの信頼チェーンを使い、DNS応答に暗号学的な発信元認証と完全性を追加します。検証リゾルバーは、Delegation Signer（`DS`）レコード経由で親ゾーンに結び付けられたゾーン鍵（`DNSKEY`）を使って署名（`RRSIG`）を検証します。

DNSSECが壊れると、検証リゾルバーは未検証レコードからクライアントを保護するために意図的に `SERVFAIL` を返します。よくある根本原因は次のとおりです。

- `DS` から `DNSKEY` へのチェーン破損: Key Signing Key（KSK）ロールオーバー中に、親レジストラが子ゾーンのアクティブな `DNSKEY` と一致しなくなった古い `DS` レコードを保持している。
- 期限切れの `RRSIG` 署名: ゾーンの自動再署名が失敗したか、時計が署名の有効期間を超えてずれている。
- 大容量ペイロード向けUDP/TCPポート53処理の欠落: DNSSEC応答は従来の512バイトDNS上限を超えます。ファイアウォールがEDNS0 UDPサイズやTCPポート53フォールバックを遮断すると検証タイムアウトが発生します。
- スプリットホライズンの設定ミス: 社内の未署名レコードが公開の署名済み委任キャッシュと競合する。

通常の検証クエリと検証無効化（`+cd`）クエリを比較し、DNSSECチェーンエラーと一般的なDNS到達障害を区別します。壊れたドメインを回避するために企業リゾルバーのDNSSEC検証を無効化したままにしてはいけません。

### IEEE 802.1XとNetwork Access Control（NAC）のトラブルシューティング

IEEE 802.1Xは、サプリカント（エンドポイント）、オーセンティケーター（スイッチまたはワイヤレスコントローラー）、認証サーバー（通常はRADIUS）の3つの役割を用いてスイッチポートと企業Wi-Fiへのアクセスを制限します。

代表的な展開障害は次のとおりです。

- サプリカントや証明書の問題: 端末に有効なクライアント証明書がない場合、誤ったRADIUSサーバーCAを信頼している場合、ネットワークアクセス許可前にCRL/OCSP確認へ到達できない場合、EAP-TLSが失敗します。
- RADIUS到達性と共有シークレットの不一致: 共有シークレットの入力ミス、誤ったNAS IP送信元アドレス、UDPポート1812/1813の遮断により、認証が静かに停止します。
- 動的VLANまたはACL割り当てエラー: RADIUSがユーザーを認証しても誤った、または未定義のVLAN IDを返すと、端末が隔離されたりDHCPリースを取得できなかったりします。
- エージェント不可およびレガシー周辺機器: 会議室電話、プリンター、入退室リーダーには802.1Xサプリカントがないことが多くあります。未承認端末が成りすませないよう、狭いVLAN、ポートセキュリティ上限、明示的ACLに制約された厳格なMAC Authentication Bypass（MAB）プロファイルへ配置します。

ポートを監視モードからクローズド強制モードへ移す前に、スイッチがEAPOLトラフィックと必要なDHCP/修復ポータルアクセスを許可していることを必ず確認します。

### インラインIDSおよびIPSシステムのトラブルシューティング

NIST SP 800-94は、Intrusion Detection System（IDS、受動的アラート）とIntrusion Prevention System（IPS、インライン遮断）を区別しています。IPSをインライン展開すると、誤検知が正規の企業トラフィックに一致した際に可用性リスクが生じます。

よくある運用課題は次のとおりです。

- 独自プロトコルでの誤検知: 社内ERPエクスポート、バックアップジョブ、データベースレプリケーションが汎用的なプロトコル異常シグネチャに反応します。ルールカテゴリ全体を無効化するのではなく、送信元、宛先、シグネチャIDで狭い例外をチューニングします。
- フェイルオープン対フェイルクローズ: インラインIPSハードウェア障害時に、通信を通過させる（フェイルオープン、稼働時間優先）か、通信を落とす（フェイルクローズ、厳格な機密性優先）かをセグメントごとに明示的に決めます。
- 暗号化または非対称トラフィックによる盲点: TCPフローの片方向しか見えないIDS/IPSは、複数パケットにわたる異常を見逃し、誤アラートを生みます。
- バースト負荷時の性能低下とパケットロス: インライン検査バッファのサイズが不足していると、バックアップやパッチウィンドウ中にレイテンシ急増やTCP再送が発生します。

### BGPルーティングの保護とトラブルシューティング

ドメイン間ルーティングはBGPに依存していますが、BGPは歴史的に暗号学的な発信元検証なしにピアを信頼してきました。NIST SP 800-189は、偶発的な経路リークやプレフィックスハイジャックを防ぐため、ルートフィルタリング、プレフィックス上限、RPKI Route Origin Validation（ROV）、コントロールプレーン保護を推奨しています。

RPKIでは、リソース保有者が署名済みのRoute Origin Authorization（ROA）を公開します。Relying Partyソフトウェアが署名済みオブジェクトを検証し、Validated ROA Payload（VRP）のローカルセットを作成します。RFC 8210 version 1は、ルーターが信頼できるキャッシュからプレフィックス発信元データを受け取る方法を定義しています。少なくとも1つのVRPがルートのプレフィックスをカバーし、`maxLength` で許可されたプレフィックス長に収まり、ルートの発信元Autonomous System Number（ASN）と一致する場合、ルートは `Valid` です。どのVRPもルートプレフィックスをカバーしない場合は `NotFound` です。1つ以上のVRPがプレフィックスをカバーしても、プレフィックス長と発信元ASNが一致しない場合は `Invalid` です。

これらのラベルは検証状態を示すもので、ルートを受け入れるか拒否するかは決めません。RFC 8481は、運用者が明示的に構成しない限り、状態に基づくルートポリシーを適用してはならないと説明しています。構成済みのローカルポリシーが `Invalid` ルートを拒否する場合、ROAが広報プレフィックス長またはASNを許可していないために正規の広報が消えることがあります。ROAを変更する前に、意図したプレフィックスと発信元を確認します。`maxLength` は計画済みの広報に限定し、キャッシュの鮮度を監視します。

### ネットワーク信頼統制のトラブルシューティング比較

| 統制 | 正常な保護的失敗 | よくある根本原因 | 安全な診断手順 |
|---|---|---|---|
| DNSSEC | リゾルバーが `SERVFAIL` を返す | `DS`/`DNSKEY` 不一致、期限切れ `RRSIG`、TCP/53遮断 | `dig +dnssec` と `dig +cd` を比較する |
| 802.1X / NAC | ポート未認証または誤VLAN | RADIUSシークレット不一致、証明書期限切れ、MABプロファイル欠落 | RADIUS拒否コードとポート認証状態を検査する |
| インラインIPS | 正規業務転送のドロップ | 広すぎるシグネチャ、非対称フロー、バッファ飽和 | IPSシグネチャIDとセッション時刻を相関分析する |
| BGP / RPKI ROV | 構成済みルートポリシーが正規プレフィックスを拒否 | VRPの発信元または `maxLength` 不一致、古いキャッシュ、想定外のローカルポリシー | 検証状態、ROA/VRP、発信元ASN、キャッシュの鮮度、ルートポリシーを確認する |

## 実務での進め方

エンジニアは標的を絞った診断で4件のキャンパス障害を解決します。まずDNSSECテストで、検証クエリと検証無効化クエリを比較し、ネットワーク断ではなく `DS` チェーン破損であることを確認します。

```sh
# Standard validating query (returns SERVFAIL when chain is broken)
dig +dnssec +multi partner.example.org A

# Diagnostic comparison disabling validation locally for this single query only
dig +cd +dnssec partner.example.org A

# Verify parent DS records match the child zone DNSKEY
dig +short partner.example.org DS
dig +short partner.example.org DNSKEY
```

子ゾーンがすでに古いKSKを廃止している一方、親レジストラが廃止済み `DS` キータグを保持しています。パートナーDNS運用者へ連絡して一致する `DS` レコードを公開してもらえば、企業リゾルバー上のDNSSECを無効化せずに `NOERROR` 検証が復旧します。

次に、アクセススイッチとRADIUSログ上で、会議室電話がクライアント証明書を持たないためにEAP-TLSへ失敗していることが分かります。承認済みの電話OU/ハードウェアプロファイルをMAC Authentication Bypassと制限ACL経由で専用音声VLANへ割り当てると、任意のノートPCを遮断しつつ通話が復旧します。

3つ目に、IPSアラート相関分析により、2つの社内アプリホスト間の正規ERPバッチエクスポートに単一のシグネチャが反応していることが判明します。エンジニアはルールセット全体をオフにするのではなく、その正確な送信元IP、宛先IP、ポート、シグネチャIDだけに限定した抑制ルールを追加します。

4つ目に、文書用プレフィックスで広報が拒否される例を調べます。カバーする唯一のVRPは `2001:db8:1200::/40` で `maxLength: 40` です。正しい発信元ASNでも `2001:db8:1234::/48` は `Invalid` となり、ローカルポリシーが拒否します。RFC 3849の文書用アドレスをインターネットに広報してはいけません。実際の変更では承認済みのプレフィックスと発信元ASNを確認します。より具体的な広報がこの1つだけなら、その `/48` とASNを指定したROAを公開します。集約経路の上限を48に広げると、予定外のプレフィックスも許可してしまいます。キャッシュ更新後に判定が `Valid` となり、設定済みポリシーが経路を受け入れることを確認します。

:::predict 検証リゾルバーは1つのパートナーゾーンに `SERVFAIL` を返しますが、検証を無効にした診断クエリではアドレスが返ります。親のDSキータグは子ゾーンの有効なDNSKEYと異なり、ほかのドメインは通常どおり名前解決できます。運用者はどうすべきですか？
親のDSレコードが有効なDNSKEYと一致するよう、パートナーゾーンの所有者に修正を依頼し、通常の検証が復旧したことを確認します。証拠から、このゾーン固有のDNSSECチェーン破損と判断できます。リゾルバーの検証は有効なままにし、全体ポリシーの変更で不一致を隠さないでください。
:::

```oca-lab
{
  "id": "sx33b-dnssec-nac",
  "type": "branch",
  "title": "キャンパスの信頼性アラート2件を切り分ける",
  "prompt": "リゾルバーとアクセス制御の証拠を使い、範囲を限定した修正を特定します。",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "パートナーの1つのドメインで検証に失敗します。検証を無効にしたクエリではデータが返り、親のDSが子のDNSKEYと一致しません。次の対応は何ですか？",
      "choices": [
        {
          "label": "検証を有効なまま維持し、不一致の証拠をパートナーのDNS所有者に提示して、DS修正後に再テストする。",
          "verdict": "best",
          "outcome": "証拠に基づく管理された判断",
          "explain": "証拠はゾーン固有のチェーン不一致を示しており、所有者主導の修正を支持します。",
          "next": "release"
        },
        {
          "label": "パートナーから回答があるまで、すべての社内リゾルバーでDNSSEC検証を無効にする。",
          "verdict": "avoid",
          "outcome": "制御上のギャップが残る",
          "explain": "すべてのドメインの検証失敗が見えなくなり、保護制御が弱まります。"
        }
      ]
    },
    "release": {
      "prompt": "会議用電話機で802.1X認証に失敗します。RADIUSログには該当機器のクライアント証明書がありません。同じスイッチ上のノートPCは正常に認証されています。何をレビューすべきですか？",
      "choices": [
        {
          "label": "承認済み電話機プロファイルを必要なACLとともに制限付き音声VLANで使用し、その後ポート状態を確認する。",
          "verdict": "best",
          "outcome": "証拠に基づく管理された判断",
          "explain": "証拠から旧式機器の認証上のギャップが特定され、制約を設けた文書化済みプロファイルが妥当と判断できます。"
        },
        {
          "label": "未認証の機器をすべて本番ユーザーVLANへ移動する。",
          "verdict": "avoid",
          "outcome": "制御上のギャップが残る",
          "explain": "これでは認証されていない機器に対するアクセス境界がなくなります。"
        }
      ]
    }
  },
  "trademark": "防御的な管理業務を題材にした演習です。CompTIAおよびSecurityXはCompTIA, Inc.の商標です。OpenCert AcademyはCompTIAと提携または推薦関係にありません。"
}
```

:::warning よくある誤り
- 単一のパートナードメインが `SERVFAIL` を返したたびに、リゾルバー全体でDNSSEC検証を無効化すること。破損した `DS` や期限切れ `RRSIG` を確認し、権威ゾーン側を修正します。
- プリンター、VoIP電話、レガシーIoT機器を事前調査せずに企業スイッチポートをいきなりクローズド802.1X強制へ切り替えること。
- 承認済みの広報計画と一致しない `maxLength` を設定すること。狭すぎると正規ルートが一致しません。広すぎると、記載されたASNに計画以上の細分化広報を許可します。
- 1つの社内ジョブが誤検知を起こしたときにIPSシグネチャカテゴリ全体を無効化すること。代わりに狭く、文書化された期限付き例外を作成します。
- 送信ファイアウォールでTCPポート53を遮断すること。DNSSECの大容量応答フォールバックが壊れ、断続的な検証失敗の原因になります。
- RPKI-to-Routerキャッシュの鮮度やRADIUSサーバーのフェイルオーバーペアを見落とし、コアキャンパス接続性の単一障害点を作ること。
:::

:::exam-lens 試験のポイント
- `DS`、`DNSKEY`、`RRSIG` 有効期限、時刻同期、TCP/53フォールバックを確認し、DNSSECの `SERVFAIL` をトラブルシューティングします。
- サプリカント証明書、RADIUS共有シークレット、動的VLAN割り当て、レガシー機器向けMAB隔離にわたってIEEE 802.1X認証障害を診断します。
- 誤検知チューニング、フェイルオープン対フェイルクローズ設計、フロー対称性、スループットボトルネックを含むインラインIDS/IPSのトレードオフを管理します。
- カバーするVRP、発信元ASN、`maxLength` に基づいてRPKI Route Origin Validation状態を解釈し、運用者が構成したルートポリシーを適用します。
- 標的を絞った構成変更を行う前に、読み取り専用のプロトコル診断を使って暗号学的またはポリシー上の障害を切り分けます。
:::

## まとめ

- DNSSECは名前解決の完全性を保護します。`SERVFAIL` は `DS`/`DNSKEY` チェーン破損、期限切れ署名、遮断されたTCP/53フォールバックを切り分ける手がかりになります。
- 802.1X/NACのトラブルシューティングでは、サプリカント証明書、RADIUSトランスポート、動的VLAN属性、制約付きMABプロファイルを分けて確認します。
- インラインIPSには、段階的な監視から遮断への展開、狭い例外チューニング、対称トラフィック可視化、明確な障害モードが必要です。
- RPKIは検証済みVRPから発信元検証状態を割り当てます。状態をどう扱うかは運用者が構成したルーティングポリシーで決まります。
- 標的を絞った可逆的な構成修正で正確な根本原因を診断しながら、中核の信頼統制を維持します。
