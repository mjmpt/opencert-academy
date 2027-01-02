---
id: cplus-l-4.5
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-4.5]
lang: ja
title: "ワークロードの前段に置くファイアウォール、WAF、DLP、DDoS 対策"
summary: "各クラウド セキュリティ統制を、それが実際に見られる層に配置します。ネットワーク ACL、セキュリティ グループ、Web アプリケーション ファイアウォール、DDoS 対策を比べ、データ損失防止とエンドポイント統制の位置を示します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/what-is-aws-waf.html
    title: "What is AWS WAF (AWS)"
    checked: 2027-01-02
    expect:
      - "aws waf is a web application firewall that lets you monitor the http and https requests that are forwarded to your protected web application resources."
      - "this lets you confirm your new configuration settings before you switch your rules to allow or block matching requests."
  - url: https://learn.microsoft.com/en-us/azure/ddos-protection/ddos-protection-overview
    title: "DDoS Protection overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "azure ddos protection, combined with application design best practices, provides enhanced ddos mitigation features to defend against ddos attacks."
      - "ddos mitigation occurs for an ip address under attack only when the policy threshold is exceeded."
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/security-overview
    title: "Azure network security overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "security admin rules always have a higher priority than network security group rules and thus are evaluated first."
      - "security rules a network security group contains network security rules as desired, within azure subscription limits ."
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Network ACLs (AWS)"
    checked: 2027-01-02
    expect:
      - "network acl associations each subnet in your vpc must be associated with a network acl."
      - "if you don't explicitly associate a subnet with a network acl, the subnet is automatically associated with the default network acl ."
  - url: https://learn.microsoft.com/en-us/purview/dlp-learn-about-dlp
    title: "Learn about data loss prevention (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "this helps to protect your organization's sensitive items from risky activities, even if your users are unaccustomed to data loss prevention thinking and practices."
  - url: https://owasp.org/www-project-modsecurity-core-rule-set/
    title: "OWASP ModSecurity Core Rule Set (OWASP)"
    checked: 2027-01-02
    expect:
      - "the crs aims to protect web applications from a wide range of attacks, including the owasp top ten, with a minimum of false alerts."
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Pergola Tickets と先行販売の殺到

Pergola Tickets は小さな音楽会場の席を売り、シーズン 1 度の先行販売では 10 分で 40,000 人がチェックアウト ページに集まります。前シーズン、ページは落ちませんでしたが、列に不要なものが詰まりました。ログイン フォームへの資格情報スタッフィング、座席表のスクレイピング、数千の IP アドレスからの洪水のようなトラフィックです。創業者は 1 つのファイアウォールで 3 つの問題を覆いたいと考えています。アーキテクトは、問題は層ごとに異なり、統制も分かれると知っています。変更ウィンドウは金曜の夜、次の先行販売の 2 日前です。

:::

## 4 つのフィルター、リクエストの 4 つの見え方

ワークロードの前にある各統制は、トラフィックの異なる部分を読みます。ネットワーク ACL はサブネットとパケットを見ます。ネットワーク セキュリティ グループはリソースと接続を見ます。Web アプリケーション ファイアウォールは HTTP リクエストとそのヘッダー、パス、本文を見ます。DDoS 対策は、ネットワーク エッジをまたぐトラフィックの量とパターンを見ます。1 つ買えば、1 つの見え方だけが得られます。

Pergola の 3 つの問題は異なる層に対応します。洪水は量の問題で、ネットワーク層で扱います。資格情報スタッフィングとスクレイピングは HTTP リクエストとして届きます。WAF はリクエストの詳細を検査し、適切な検知やレート制限を適用できますが、すべての悪意あるリクエストを購入者のリクエストと確実に区別できるとは限りません。

## セキュリティ グループとネットワーク ACL：ステートフルとステートレス

どちらもアドレスとポートでフィルターします。違うのは適用される場所と、何かを覚えているかどうかです。

| 統制 | 範囲 | 状態 | ルールの評価 | 典型的な用途 |
|---|---|---|---|---|
| ネットワーク ACL | サブネットの境界 | ステートレス | 番号付きルール。番号の小さい順 | サブネットの粗い防御、範囲の拒否 |
| ネットワーク セキュリティ グループ | リソースまたはインターフェイス | ステートフル | 優先度順。番号の小さい順 | ワークロードごとのポートと送信元のルール |
| Web アプリケーション ファイアウォール | HTTP と HTTPS のリクエスト | リクエストを認識 | ルール、管理ルール グループ、カウント モード | インジェクション、スクレイピング、悪意あるボットの遮断 |
| DDoS 対策 | エッジのパブリック IP | 適応プロファイル | トラフィックから学習したしきい値 | 量による洪水の吸収 |

ネットワーク ACL はステートレスです。AWS が説明する帰結は、インバウンドを許可しても応答のアウトバウンドが自動では許可されないことです。方向ごとにルールが必要です。クライアント 203.0.113.24 が送信元ポート 49152 を使い、チェックアウト サービスの TCP 443 へ接続するケースを考えます。インバウンド ルールは宛先ポート 443 に一致します。サービスの応答は、ポート 443 からクライアントの宛先ポート 49152 へアウトバウンドで流れるため、アウトバウンド ルールはその宛先ポートをクライアント アドレスへ許可する必要があります。エフェメラル ポートの範囲はクライアント OS と構成に依存します。この例が直すのは観測した 1 つのフローです。狭い範囲をすべてのクライアントに共通する範囲としてコピーしないでください。各サブネットには 1 つのネットワーク ACL があり、割り当てのないサブネットは既定の ACL に関連付けられます。AWS ACL のルール番号は 1 から 32766 で、小さい番号から評価されるため、後の変更に備えて 100、110、120 のように間隔を空けます。

ネットワーク セキュリティ グループはステートフルです。インバウンド接続を許可すれば、一致するアウトバウンド ルールがなくても応答は許可されます。ルールは優先度順に評価され、最初に一致したところで終わります。接続を許可したルールを削除しても、開いているセッションは切れません。遮断した攻撃者が確立済みのセッションを保てるのはこのためです。Azure では、Virtual Network Manager のセキュリティ管理者ルールがネットワーク セキュリティ グループのルールより先に評価されるので、中央のチームはローカルのルールで上書きされない拒否を強制できます。

```text
observed client: 203.0.113.24, TCP source port 49152
service: checkout, TCP port 443
subnet acl, inbound, evaluated lowest number first
  100  allow tcp 443 from 203.0.113.24/32       # request to service
subnet acl, outbound, evaluated lowest number first
  100  allow tcp 49152 to 203.0.113.24/32       # reply to this observed client port
```

Pergola のインシデント記録では、インバウンド 443 のルールはありましたが、アウトバウンド ACL に応答の宛先ポートへ一致するルールがありませんでした。要求はサービスに届きましたが、応答はサブネット境界で破棄されました。ACL を変更する前に、パケットの流れから両方向を確認します。実際のクライアント群では広いエフェメラル ポート範囲が必要な場合があります。その範囲は対応対象のクライアントから決め、可能な限り宛先アドレスも絞ります。

## Web アプリケーション ファイアウォールはリクエストを読む

AWS WAF は保護されたリソースに転送される HTTP と HTTPS のリクエストを監視し、リクエストごとに許可するか、403 で遮断するか、カスタム応答を返すかを決めます。ルールは IP アドレス、国、ヘッダー値、文字列、正規表現、リクエスト長、SQL インジェクションやクロスサイト スクリプティングに見えるパターンに一致させられます。管理ルール グループは構築済みのルール セットを提供し、レートベースのルールは、1 分または 5 分のウィンドウでリクエスト数が上限を超えた送信元を遮断します。

アクションにはカウント モードがあります。カウント モードのルールは、リクエストの扱いを変えずに一致したトラフィックを記録します。新しい設定を確かめてからルールを許可か遮断に切り替えるのはこの方法です。Pergola は木曜日に座席表スクレイパーのルールを配備し、1 日分のカウントを読んでから、金曜の先行販売の前に遮断へ切り替えます。

2 つの点が WAF の役に立つかどうかを決めます。1 つ目はルール セットの品質です。OWASP Core Rule Set は、ModSecurity や互換ファイアウォール向けの汎用的な攻撃検知ルール セットで、IP アドレスではなくリクエストの中身を見て OWASP Top Ten を狙い、SQL インジェクション、クロスサイト スクリプティング、ローカル ファイル インクルージョンを覆いつつ誤検知を抑えるよう、メンテナーが調整しています。2 つ目は調整です。単一引用符を含むリクエストをすべて遮断するルールは、O'Brien という購入者を遮断します。カウント モードはそのためにあります。

## 列に届く前に洪水を吸収する

量による攻撃は、アプリケーションのリソースを使い切ろうとし、実際のユーザーが到達できなくなります。Azure DDoS Protection は仮想ネットワーク内のリソースに合わせて調整され、層 3 と層 4 で動作します。パブリック IP ごとに TCP SYN、TCP、UDP の緩和ポリシーを適用し、しきい値はトラフィック プロファイリングから学習します。攻撃を受けている IP アドレスへの緩和は、ポリシーのしきい値を超えたときだけ行われます。層 7 の保護はこのサービスの範囲外です。アプリケーション層については、ドキュメントは Web アプリケーション ファイアウォールを指し、2 つは一緒に動くよう設計されています。エッジでネットワーク層、サイトの前でリクエスト検査です。

Pergola にとって、この重ね方が創業者の問いへの答えです。DDoS の統制は洪水のあいだ経路を開き、WAF は不要なリクエストを列に入れず、セキュリティ グループは 443 以外をインスタンスに届かせません。1 つの購入で 3 つすべては覆えません。

## エンドポイント保護、侵入検知、DLP の位置

さらに 2 つの統制が全体像を完成させます。どちらも上のネットワーク フィルターと混同されがちです。

エンドポイント保護はサーバーとノート PC の上で動きます。エージェント ベースのマルウェア対策、ファイル整合性監視、ホスト レベルの検知です。侵入検知は既知の攻撃のパターンを見張ってアラートを上げ、侵入防止は同じことをしてトラフィックを破棄します。どちらもファイアウォールの隣に置かれる検知または防止の統制で、代わりではありません。

データ損失防止は別の問いに向きます。誰が攻撃しているかではなく、機密データがどこへ行ってよいかです。DLP ポリシーは、カード番号、健康記録、財務データなどを、電子メール、ファイル共有、エンドポイント端末、クラウド アプリケーション全体で識別し、監視し、保護します。ポリシーはヒントで警告し、共有を遮断し、項目を隔離でき、まずシミュレーション モードで動くので、チームは適用前に誤検知を測れます。サポート担当者が購入者のカード番号の表をメールで送るのを止める DLP ルールは、Pergola の洪水とは無関係で、同じプロジェクトに置くべきではありません。

IAM ポリシーもこの一覧に属します。権限が過剰なロールの前のファイアウォールはほとんど守りません。上の統制はすべて、サービスを呼ぶ ID が必要な範囲に限定されていることを前提にします。スクレイピングを遮断する WAF は、すべてのバケットを読めるストレージ ロールには何もしません。

パケット キャプチャから障害を正確に説明できます。クライアント 203.0.113.24 は TCP 送信元ポート 49152 からサービスのポート 443 へ送信しました。インバウンド ACL は要求を許可しました。サービスのポート 443 からクライアントのポート 49152 へ戻る応答には、一致するアウトバウンド許可がありませんでした。観測したフローと広い本番用ルールを混同しないでください。まずクライアント群とエフェメラル ポート範囲を確認し、変更後に両方向を試します。

:::brief 対話型 ACL フロー レビュー

Pergola で HTTPS フローが 1 つ失敗しました。パケットの事実を使い、ACL の原因を調べて対象を絞った修正を選びます。これはルールのレビューをシミュレーションする演習であり、実際のファイアウォールではありません。クラウド ネットワークを構成しません。

:::

```oca-lab
{
  "id": "cplus-acl-return-flow",
  "type": "branch",
  "title": "ステートレス ACL の戻り経路を追う",
  "start": "trace",
  "nodes": {
    "trace": {
      "prompt": "クライアント 203.0.113.24:49152 がポート 443 のサービスへ TCP を送りました。インバウンドのポート 443 は許可されていますが、応答は破棄されます。次にどの証拠を調べますか。",
      "choices": [
        {"label": "クライアントのポート 49152 とアドレスへのアウトバウンド許可を調べる", "verdict": "best", "outcome": "応答経路を確認します。", "explain": "ステートレス ACL は応答を別に評価します。応答の宛先はクライアントのエフェメラル ポートです。", "next": "change"},
        {"label": "同じクライアントから TCP 443 へのインバウンド許可を追加する", "verdict": "error", "outcome": "不足している方向は変わりません。", "explain": "要求は既にインバウンド ルールを通過します。観測した障害はアウトバウンドの応答です。", "next": "change"},
        {"label": "ACL が許可済み接続の状態を保持するか確認する", "verdict": "error", "outcome": "状態モデルが正しくありません。", "explain": "ネットワーク ACL はステートレスです。応答には一致するアウトバウンド ルールが必要です。", "next": "change"}
      ]
    },
    "change": {
      "prompt": "アウトバウンド ルールがありません。この観測済みクライアントに対する妥当な修正は何ですか。",
      "choices": [
        {"label": "すべての宛先アドレスへの全アウトバウンド ポートを許可する", "verdict": "error", "outcome": "証拠より広いルールです。", "explain": "全許可ルールは無関係な宛先とポートを露出させます。実際に対応する範囲を定めてください。", "next": "verify"},
        {"label": "TCP 宛先ポート 443 をクライアント アドレスへ戻す", "verdict": "error", "outcome": "応答の宛先ポートがまだ誤っています。", "explain": "ポート 443 は要求先のサービス ポートです。応答はクライアントのエフェメラル ポートへ向かいます。", "next": "verify"},
        {"label": "TCP 宛先ポート 49152 を 203.0.113.24/32 のクライアントへ許可する", "verdict": "best", "outcome": "観測済みの応答を狭く許可します。", "explain": "応答の宛先はクライアントの送信元ポートです。/32 により、この例を観測したクライアントに限定します。", "next": "verify"}
      ]
    },
    "verify": {
      "prompt": "すべてのクライアントが同じ範囲を使うと仮定せず、ルール変更を何で確認しますか。",
      "choices": [
        {"label": "この接続が動いたので、ポート 49152 をすべてのクライアントに使う", "verdict": "error", "outcome": "観測した 1 つのポートを全体に当てはめます。", "explain": "1 つのフローだけでは、対応する全クライアントのエフェメラル ポート範囲は分かりません。"},
        {"label": "両方向を再試験し、対応するクライアントから本番範囲を決める", "verdict": "best", "outcome": "ルールと本番で使う範囲を確認します。", "explain": "要求と応答を検証し、対応するクライアントの構成から範囲を定めます。"},
        {"label": "全宛先への全アウトバウンド ポートを許可し、再試験はしない", "verdict": "error", "outcome": "ルールが広く、未検証のままです。", "explain": "全許可は証拠の範囲を超え、意図したフローの確認にもなりません。"}
      ]
    }
  }
}
```

クライアント 1 台でのテスト成功が証明するのは、そのフローだけです。本番 ACL では対応する OS と構成済みエフェメラル範囲を特定し、必要な他のアウトバウンド通信を調べ、宛先を実際のクライアントに限定します。その後、通常の接続を試し、無関係な通信が拒否されることも確認します。

:::exam-lens 適切な層に統制を置く

目標 4.5 は、症状に合う統制を選べるかを試します。症状をトラフィックの種類として読み、それを見られる統制を選んでください。ポート範囲に対するサブネット全体の遮断はネットワーク ACL です。戻りトラフィックも要るインスタンスごとのポート ルールは、セキュリティ グループまたはネットワーク セキュリティ グループです。インジェクションやスクレイピングのように、正当な HTTP リクエストとして届く攻撃には Web アプリケーション ファイアウォールが必要で、量による洪水には層 3 と層 4 の DDoS 対策と層 7 の WAF が必要です。よくある誤りは、ネットワーク ACL がステートフルだと答えること、ネットワーク層の DDoS サービスがリクエスト本文を検査すると思うことです。

:::
