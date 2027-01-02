---
id: cplus-l-4.3
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-4.3]
lang: ja
title: "コントロール プレーンとデータ プレーンの ID"
summary: "管理アクセスとリソース アクセスを分け、認証と承認のモデルを比べ、踏み台ホスト、スコープしたロール、監査証跡が共有の管理者資格情報をどう置き換えるかを示します。"
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/entra/fundamentals/what-is-entra
    title: "What is Microsoft Entra (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "a cloud-based identity and access management service"
      - "provides authentication, policy enforcement, and protection"
      - "provides managed domain services like group policy"
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/introduction.html
    title: "What is IAM (AWS)"
    checked: 2027-01-02
    expect:
      - "securely control access to aws resources"
      - "control who is authenticated (signed in) and authorized"
  - url: https://learn.microsoft.com/en-us/entra/identity/authentication/concept-mfa-howitworks
    title: "How Microsoft Entra multifactor authentication works (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "prompt users and groups for additional verification"
      - "biometrics like a fingerprint or face scan"
  - url: https://www.rfc-editor.org/rfc/rfc6749
    title: "RFC 6749, The OAuth 2.0 Authorization Framework (IETF)"
    checked: 2027-01-02
    expect:
      - "access tokens are issued to third-party clients"
      - "requests a new access token"
  - url: https://learn.microsoft.com/en-us/azure/bastion/bastion-overview
    title: "What is Azure Bastion (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "secure connectivity over tls"
      - "using rdp/ssh over tls on port 443"
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_elements.html
    title: "IAM JSON policy elements reference (AWS)"
    checked: 2027-01-02
    expect:
      - "the order of the elements doesn't matter"
      - "can come before the action element"
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Oakhurst Community College の共有管理者アカウント

Oakhurst Community College は学生記録プラットフォームを 1 つのクラウド サブスクリプションで動かしています。9 月に請負業者のノート PC が失われました。セキュリティ チームはその後、4 人の管理者が 1 つの緊急用アカウントを共有していたこと、2 台の仮想マシンが踏み台セッションが遅いために SSH を開いた公開アドレスを持っていたこと、ビルド パイプラインがサブスクリプションの完全な権限を持つ長期キーをまだ持っていたことを見つけます。教務の監査人は 1 つを問います。環境を変えられるのは誰か、記録を読めるのは誰か、両方のログを示せるか。大学にはポータル、コマンドライン ツール、API があり、9 月までは 3 つとも同じ扉として扱っていました。

:::

## 2 つのプレーンとアカウントへの 4 つの扉

クラウド アカウントにはコントロール プレーンとデータ プレーンがあり、失敗の仕方が違います。コントロール プレーンは環境の形を変えます。ネットワーク、仮想マシン、ポリシー、ロールの割り当てです。データ プレーンは環境が持つものを読み書きします。コントロール プレーンに届いた攻撃者は自分にデータ プレーンを与えられるので、通常はコントロール プレーンに厳しいルールが必要で、緩い方ではありません。

| 扉 | プレーン | 使う資格情報 | 届く範囲 |
|---|---|---|---|
| Web ポータル | コントロール | ユーザーのサインイン、多くの場合 MFA 付き | サインインしたロールが許すすべて |
| ワークステーションの CLI | コントロール | ユーザー トークンかアクセス キー | 資格情報の背後のロールと同じ |
| パイプラインからの API と SDK | コントロール | サービス資格情報かワークロード ID | パイプラインのロールが許すすべて |
| VM への SSH | データ | ゲストのキー ペアかパスワード | ホスト、そのファイル、ネットワーク上の位置 |
| 仮想マシンへの RDP | データ | ゲスト アカウントとパスワード | デスクトップ セッションと開けるものすべて |
| 踏み台セッション | データ、仲介 | ユーザーのサインイン、次に TLS 上の RDP か SSH | 1 度に 1 台の VM、セッション記録に残る |

大学の 4 人の共有管理者は 1 つのポータル ID を使ったので、証跡はアカウントが何かを変えたとしか言えません。2 台の公開 SSH ホストは、コントロール プレーンが許したために開いたままのデータ プレーンの扉でした。どちらの問題も、扉を人として扱うことから始まります。

## 認証は誰を問い、承認は何を問う

認証は、呼び出し元が名乗るとおりの者であることを証明します。承認は、その呼び出し元が何をしてよいかを決めます。AWS の Identity and Access Management は、AWS リソースへのアクセスを制御するウェブ サービスで、ユーザーが到達できるリソースを決める権限を管理しつつ、誰が認証され承認されるかを制御します。Microsoft Entra ID は ID およびアクセス管理のホスト型サービスで、ユーザー、デバイス、アプリ、リソースをまたぐ認証、ポリシーの強制、保護を扱います。どちらも同じ分離を述べます。まず検証された ID、次に権限の判断です。

新しい AWS アカウントの最初の ID は root ユーザーで、すべてのサービスとリソースに完全にアクセスできます。AWS は日常の作業にそれを使わないよう勧めます。その勧告が 1 行の教訓です。最も強力な資格情報は最も使わないものにし、必要とする少数の作業のために保ち、MFA で守ります。

| モデル | リソースが信頼するもの | パスワードや鍵の置き場所 | 向く用途 |
|---|---|---|---|
| ローカル ユーザー | リソース自身の上の記録 | ホストかサービス上 | 緊急用アカウント、アプライアンス、小さい孤立したシステム |
| ディレクトリ ベース | リソースが問い合わせられるディレクトリ | ディレクトリ内 | 1 組織のスタッフ アカウント |
| SAML によるフェデレーション | ID プロバイダーからの署名された表明 | プロバイダー上、リソースには決して置かない | 多くの SaaS 製品をまたぐシングル サインオン |
| OpenID Connect | OAuth 2.0 のフローの後に発行される ID トークン | プロバイダー上 | 現代の Web とモバイル アプリケーション |
| トークン ベース | 呼び出しごとに提示するベアラー トークンか API キー | クライアント内、またはシークレット ストア | サービス間の呼び出し、自動化 |
| 多要素 | パスワードに加える第 2 の要素 | ユーザーのデバイス上 | すべての人間のサインイン、特にリモート |

多要素認証はこれらのモデルを置き換えるのではなく、横に並びます。Entra の多要素認証はサインイン時に第 2 の識別方法を求め、3 つのカテゴリから取ります。ユーザーが知っているもの、ユーザーが持っているもの、指紋や顔スキャンのような生体です。盗まれたパスワードだけでは足りなくなります。Entra はユーザーとグループにその追加の検証を求められ、条件付きアクセス ポリシーがプロンプトの出る場面を絞るので、登録済みの社用デバイスは静かにサインインし、個人のノート PC は第 2 の要素を提示する必要があります。

## フェデレーションはパスワードをプロバイダーに置く

フェデレーションは、リソースがパスワードを決して見ないことを意味します。ユーザーは ID プロバイダーで認証し、プロバイダーが表明に署名するかトークンを発行し、リソースはそのプロバイダーを信頼するので受け入れます。SAML はその交換の古い形です。OpenID Connect は新しい形で、OAuth 2.0 のフローの上に作られ、ID トークンを必要とするアプリケーションに適します。

Microsoft の ID のファミリーは、境界が対象者に応じてどう動くかを示します。Entra ID はスタッフとそのアプリに仕えます。External ID は顧客とビジネス ゲストを扱います。Workload ID は独自の ID を必要とするアプリケーション、サービス、コンテナーを覆います。GitHub Actions のワークフローが保存されたシークレットなしでサブスクリプションに届けるのはこの経路です。大学のパイプライン キーはまさにその場合です。パイプラインは実行時に自分が何者かを証明し、期限のないキーの代わりに短命の資格情報を受け取ります。

## ロール、グループ、委任するトークン

承認には 4 つの一般的な形があります。ロール ベースのアクセス制御はロールに権限を与え、人をそれに割り当てます。グループ ベースの制御はグループに与え、メンバーシップを管理します。裁量的な制御は、リソースの所有者が他の者にアクセスを許すものです。OAuth 2.0 はロール モデルではなく委任のフレームワークです。リソース所有者が承認し、認可サーバーがクライアントにアクセス トークンを発行し、クライアントがそのトークンをリソース サーバーに提示します。RFC 6749 は 4 つのロールを名指しし、アクセス トークンがリソース所有者の承認のもと第三者クライアントに発行され得ると記し、クライアントが認可サーバーに身元を証明した後に新しいアクセス トークンを求めるリフレッシュ トークンを説明します。

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "RegistrarReadsStudentRecords",
      "Effect": "Allow",
      "Action": ["s3:GetObject"],
      "Resource": "arn:aws:s3:::oakhurst-records/registrar/*",
      "Condition": {
        "StringEquals": { "aws:PrincipalTag/team": "registrar" }
      }
    }
  ]
}
```

そうしたポリシーは要素から作る JSON 文書です。AWS は version、id、statement、effect、principal、action、resource、condition を並べ、要素の順序は重要でないと記します。sid は文の ID です。1 つの文の中で一緒に現れない組があります。action と notaction、principal と notprincipal、resource と notresource です。サービスはポリシーの構文を検証でき、別のアナライザーが意図より広く届く権限を検査します。

午前 3 時に効く運用の細部が 2 つあります。IAM は結果整合です。新しいロールや編集したポリシーのような変更は複製に時間がかかるので、権限が即座にあると期待する重要な経路に置くべきではありません。またグループに与えた権限は、グループを見るまでコンソールに見えないので、レビューは継承されたアクセスで失敗します。

## 踏み台ホストが公開の管理ポートを置き換える

Azure Bastion は、仮想ネットワーク内の VM へ RDP と SSH のセッションを仲介するマネージド プラットフォーム サービスです。ポータルから、または管理者のコンピューター上のネイティブ SSH や RDP クライアントから、ポート 443 の TLS で接続し、届く VM は公開アドレス、エージェント、追加のクライアント ソフトウェアを必要としません。ホストに公開アドレスがないので、インターネットからのポート スキャンに露出しません。サービスは専用のサブネットを必要とし、3 つの層があります。Basic、Standard、Premium です。上位 2 層はネイティブ クライアント接続と共有可能リンクを加え、最上位の層ではコンプライアンス向けのセッション記録も使えます。

| 方法 | ホストの公開アドレス | ホストの資格情報 | セッション記録 |
|---|---|---|---|
| インターネットから VM への直接の RDP か SSH | あり | ゲストのパスワードか鍵、しばしば共有 | 既定ではなし |
| VPN、次に SSH か RDP | なし | ゲストのパスワードか鍵 | VPN による |
| ネットワーク内の踏み台ホスト | なし | ユーザーのサインイン、次にゲストの資格情報 | 上位層で利用可能 |
| セッション記録付きの踏み台 | なし | ユーザーのサインイン、次にゲストの資格情報 | レビューのために記録 |

大学は記録サブネットに最後の行を選び、公開アドレスを外しました。その変更はそれ自体で誰かを認証しません。扉を ID の確認の後ろへ移すだけで、監査人がログで読むのはその部分です。

## 監査証跡と、その後のレビュー

会計は 3 本目の脚です。誰が何を、いつ、どこからしたかです。コントロール プレーンの操作はプロバイダーの管理ログに、サインインは ID プロバイダーのサインイン ログに、特権のゲスト セッションはセッション記録か転送されたホスト ログに入ります。記述するホストの上にだけ存在する証跡は、侵害後の証拠になりません。そのホストの root が編集できるからです。

レビューは証跡を判断に変えます。大学は最初のレビューの前に割り当てを数えました。

```text
accounts with a role assignment = 1,200
average assignments per account = 3
total assignments = 1,200 x 3 = 3,600
review time per assignment = 20 seconds
total review time = 3,600 x 20 = 72,000 seconds = 20 hours
annual effort at one review per quarter = 20 x 4 = 80 hours
```

四半期に 20 時間は許容でき、割り当てをレビュー中ではなく前に減らす理由になります。設計時に外したロールは、年 4 回誰も議論しない行です。最初のレビューは、離職や異動のあったアカウントへの 214 の割り当てを見つけました。

:::exam-lens ID の質問を 3 つに分ける

目標 4.3 は、認証、承認、会計を分け、コントロール プレーンとデータ プレーンを離して保てるかを問います。呼び出し元が何を証明し、何をしてよく、どんな記録がセッションを生き延びるかを問います。OAuth 2.0 では認可サーバーがトークンを発行し、リソース所有者が承認します。クライアントが自分を認可するのではありません。踏み台ホストは扉の場所を変えるのであり、誰が通れるかを変えません。MFA は権限ではなく認証です。よくある誤りは、グループのメンバーシップがユーザーを認証すると答えること、セッション記録が承認の代わりになると答えることです。

:::

## 大学が 9 月のチケットで変えたこと

4 つの変更が指摘を閉じました。共有アカウントは MFA 付きの名前付きアカウントと、封をした緊急用アカウント 2 つになりました。パイプラインは長期キーを、1 つのサブスクリプションと 1 つのストレージ プレフィックスにスコープしたワークロード ID に交換しました。2 つの公開アドレスを外し、SSH を踏み台の後ろへ移し、記録サブネットでセッション記録を有効にしました。管理、サインイン、踏み台の記録は、管理者が書き込めないアカウントへエクスポートされました。

各変更は判断を共有シークレットから名前のある ID へ移し、監査人が読める記録を残します。
