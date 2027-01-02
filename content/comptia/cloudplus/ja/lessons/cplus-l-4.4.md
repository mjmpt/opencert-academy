---
id: cplus-l-4.4
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-4.4]
lang: ja
title: "ゼロ トラスト、最小権限、コードに置かないシークレット"
summary: "漏えいした資格情報にセキュリティのベスト プラクティスを適用します。リクエストごとのゼロ トラスト判断、ベンチマークによるハードニング、管理された鍵階層、シークレットをソース ファイルから遠ざける最小権限ポリシーを扱います。"
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "Zero Trust Architecture (NIST SP 800-207)"
    checked: 2027-01-02
    expect:
      - "zero trust (zt) is the term for an evolving set of cybersecurity paradigms that move defenses from static, network-based perimeters to focus on users, assets, and resources."
      - "zero trust is a response to enterprise network trends that include remote users, bring your own device (byod), and cloud-based assets that are not located within an enterprise-owned network boundary."
  - url: https://www.cisecurity.org/cis-benchmarks
    title: "CIS Benchmarks (CIS)"
    checked: 2027-01-02
    expect:
      - "learn more want to learn more about how the cis benchmarks can help you harden your systems?"
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "What is AWS KMS (AWS)"
    checked: 2027-01-02
    expect:
      - "when you encrypt data, you need to protect your encryption key."
      - "if you encrypt your key, you need to protect its encryption key."
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html
    title: "AWS KMS keys (AWS)"
    checked: 2027-01-02
    expect:
      - "customer managed keys"
      - "a kms key represents a container for top-level key material"
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS)"
    checked: 2027-01-02
    expect:
      - "apply least-privilege permissions"
      - "use iam access analyzer to generate least-privilege policies based on access activity"
  - url: https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository
    title: "Removing sensitive data from a repository (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "first revoke or rotate the secret"
      - "you generally don't need to rewrite repository history"
  - url: https://kubernetes.io/docs/concepts/security/overview/
    title: "Overview of Cloud Native Security (Kubernetes)"
    checked: 2027-01-02
    expect:
      - "workload protection enforce pod security standards to ensure that pods and their containers are isolated appropriately."
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Cartwell Logistics とビルド ログに残った鍵

Cartwell Logistics は 3 か国で貨物を輸送し、2 人のプラットフォーム チームが管理された Kubernetes クラスターで追跡 API を運用しています。月曜日、継続的インテグレーション (CI) のログを対象にしたセキュリティ スキャンが、ストレージ アカウントのアクセス キーを見つけました。8 か月前に請負業者が構成ファイルに貼り付けたものです。キーは今も有効です。インシデント責任者は木曜日の変更ウィンドウに向けて 3 つの問いを持っています。バケットへのアクセスをネットワークごとではなくリクエストごとに決められるか、停止を伴わずにキーを交換する方法は何か、次の請負業者が同じことをしないようにするには何が必要か。答えはどれも製品の購入からではなく、セキュリティの実践から得られます。

:::

## 信頼はネットワークではなくリクエストごとに決まる

Cartwell の追跡 API は、内部サブネットが 1 つだけのフラットな仮想ネットワークにあります。チームの習慣は境界の考え方でした。ネットワークの内側は同僚、外側は同僚ではないというものです。NIST SP 800-207 はその代案を説明しています。ゼロ トラストは、静的なネットワーク境界から守りを離し、ユーザー、アセット、リソースに向けます。リクエストが内部アドレスから届いた、または会社の端末から届いたという理由だけで信頼は与えられません。リソースへのセッションが始まる前に、ユーザーとデバイスの認証と承認が行われます。

古い習慣が失敗する理由は構造にあります。リモート スタッフ、個人のデバイス、企業ネットワークの境界の外にあるクラウド アセットによって、境界の内側に重要なものが残らなくなりました。ゼロ トラストが守るのはリソースです。アカウント、サービス、ワークフロー、データです。リソースのセキュリティ態勢の主たる部分は、もはやネットワーク上の場所ではありません。

Cartwell にとってこれは木曜日の議題を変えます。どのサブネットが安全かを論じる代わりに、チームはどのサービスがどのサービスを呼ぶか、それぞれがどの ID を提示するか、リクエストが何を証明しなければならないかを列挙します。配送スキャナー、パートナー連携、倉庫のノート PC は、同じアドレス範囲から届くとしても、それぞれ別の答えを得ます。

## ベンチマークがハードニングをチェックリストに変える

ハードニングは、既定の設定を閉じる作業です。未使用のサービス、緩い共有、弱い暗号の選択、欠けたログなどです。記憶を頼りにこれを続けると、人の入れ替わりで失われます。CIS Benchmarks は 25 を超えるベンダー製品ファミリの構成に関する助言を、セキュリティ専門家の合意でまとめたもので、オペレーティング システム、クラウド プロバイダー、ネットワーク機器を対象にします。各クラウド プラットフォームも、自社サービス固有のベンチマーク ガイダンスを公開しています。

2 人チームで実行できる手順は次のとおりです。

```text
quarterly hardening cycle
  1. pick the benchmark that matches each platform (OS, cloud account, cluster)
  2. score the current state against it, one control at a time
  3. schedule the failing controls into change windows, highest risk first
  4. re-score after the window and record what moved
```

パッチ適用も同じサイクルに入ります。昨年のベンチマーク スコアは、もう存在しない環境を表しています。スコアとパッチの適用状況は一緒に動きます。

## KMS キーの鍵素材は管理サービス内に保持される

バケットでは保存時の暗号化が有効でしたが、それで露出したアクセス キーが無害になるわけではありません。そのキーは ID に許可された操作を実行でき、オブジェクトの読み取りも可能な場合があります。AWS KMS ではデータ キーと KMS キーを分けます。KMS キーでデータ キーを保護し、KMS キーの鍵素材はサービス内に保持されます。これは、すべてのアプリケーションが保持すべき汎用の「ルート キー」ではありません。どの主体が暗号処理を要求できるかは、引き続きアクセス ポリシーで決まります。

この例では、ストレージ連携の方式に応じて、バケットに暗号化済みオブジェクトと、復号に必要な暗号化済みデータ キーまたはサービス メタデータを保存します。アプリケーションは KMS キーの鍵素材を取り出すのではなく、必要な処理を KMS に要求します。IAM ポリシーとキー ポリシーで、その要求を許可する主体を決めます。保存時の暗号化があっても、過剰な権限を持つストレージ ID は安全になりません。

## 最小権限は約束ではなくポリシー ファイルである

最小権限は、タスクが必要とする権限だけを、特定の条件下で特定のリソースに対する特定のアクションとして与えることです。AWS IAM のベスト プラクティスは、ワークロードが新しいうちは広いポリシーから始め、アクセス実績を使って最小権限へ絞り込み、誰も使わなくなったユーザー、ロール、権限、資格情報を見直して削除することを勧めています。

Cartwell の配送取り込みロールはこの差を示します。そのロールに付いたポリシーは 46 の個別アクションを許可しています。プラットフォーム チームが直近 30 日のアクセス実績からポリシーを生成すると、実際に呼ばれたのは 9 個でした。

```text
permissions_granted  = 46
permissions_used_30d = 9
reduction            = 46 minus 9 = 37 actions to review and remove
```

条件はさらに絞り込みます。書き直したポリシーはレビュー済みの 9 個のアクションを残し、リクエストに TLS を使うよう条件を加えます。下の JSON はそのうち 2 個を示す抜粋で、9 個すべてを含む完全なポリシーではありません。

```json
{
  "Effect": "Allow",
  "Action": ["s3:GetObject", "s3:PutObject"],
  "Resource": "arn:aws:s3:::cartwell-manifests/ingest/*",
  "Condition": { "Bool": { "aws:SecureTransport": "true" } }
}
```

:::warning 修正をすり抜けるハードコードされたフォールバック

交換後、開発者が「シークレット サービスが停止した場合に備えて」旧キーをフォールバックとしてコードに残します。フォールバックは交換を無効にします。保管庫にも置き換え後のキーを保存していても、公開された値はプロバイダーが失効させるまで使えます。公開を資格情報の侵害として扱います。公開されたキーを失効または交換し、旧値が使えなくなるようにします。依存するすべてのジョブやサービスを置き換え後のキーに更新し、旧値で制御されたリクエストを行って認証に失敗することを確認します。公開期間中に使われたかログを調べ、不審な呼び出しを調査します。資格情報を追跡対象ファイルから削除し、必要なら失効後にリポジトリ履歴からも除去します。履歴の掃除は失効の代わりになりません。パイプラインにシークレット スキャンを追加し、コミットが資格情報を含むときはビルドを失敗させます。有効なキーをフォールバックとして残しません。有効な資格情報を含む復旧用コードは、今も露出した状態です。

:::

## 漏えいではなく期限切れになる資格情報

請負業者のキーは長期間有効でした。一度発行され、誰かが交換するまで有効で、リポジトリの中で忘れられていました。代わりになるのは、自ら期限切れになる資格情報です。

| 資格情報の種類 | 発行方法 | 無効になる仕組み | 向く用途 |
|---|---|---|---|
| 長期間有効なアクセス キー | ユーザーまたはスクリプト用に一度作成 | 手動の交換。多くの場合行われない | ロールを引き受けられないシステム。交換を予定できる場合 |
| 一時的なロール資格情報 | ワークロードまたは人がセッション用に引き受ける | 自動で期限切れ。交換の手順なし | クラウド コンピュート上のワークロードと CI ジョブ |
| フェデレーティッド ID | ID プロバイダーがユーザーの本人性を表明する | セッションが終了し、プロバイダーが取り消せる | 人によるアクセス。リクエストごと |

フェデレーションできない場合も含め、人のサインインにはポリシーに従って多要素認証を使います。特に特権アクセスやリモート アクセスで重要です。クラウド プラットフォームのルート アカウントは、マスター キーのように安全に保管し、めったに使わず、監視します。API セキュリティも同じ設計に従います。管理 API へのリクエストは資格情報を運ぶため、短命のトークン、最小権限のスコープ、呼び出しの監査証跡が重要な統制です。API ごとに承認と公開範囲も確認します。

## コンテナーとバケットも同じ規則を引き継ぐ

追跡 API はコンテナーとして動き、クラスターはこのレッスンの他の箇所と同じ 2 つの選択肢を Cartwell に与えます。Kubernetes は、ポッドとそのコンテナーが適切に分離されることを確かめる手段としてポッド セキュリティ標準を文書化しています。クラスター ポリシーは、ワークロードが必要とする以上の権限で動くイメージを拒否できます。既定で非特権のコンテナーを動かし、ファイル アクセス権限をホスト全体ではなく特定のボリュームに与えることは、実行環境に適用した最小権限です。

オブジェクト ストレージは、前述のポリシー ファイルの考え方を取ります。データ分類ごとに 1 つのバケット、どのロールが読みどのロールが書くかを列挙したポリシー、削除されたオブジェクトを復元できるバージョニングです。ファイル ストレージにはもう 1 つの罠があります。広い権限で多くのコンテナーにマウントされたファイル共有は、静かに新しいフラット ネットワークになります。マウントできるワークロードはすべての内容を読めます。マウントの範囲と ID の範囲を限定し、ベンチマークと同じ四半期サイクルで両方を見直してください。

:::exam-lens 問いに答える実践の選び方

目標 4.4 は、シナリオをそれを直すセキュリティの実践に結び付けられるかを試します。判断の規則は、何が悪かったかを特定し、それを扱う統制を選ぶことです。ソース コードに資格情報があれば、まず公開された値を失効または交換し、その後で置き換え後の値を管理された方法で保管し使います。ネットワーク上の場所を理由にアクセスを許すなら、ゼロ トラストの考え方を適用し、リクエストごとの認証と承認で対処します。広い権限には最小権限を適用します。利用状況のデータを担当者の確認と組み合わせてポリシーを絞り、不要なアクセスを減らします。よくある誤りは、鍵の扱いの問題に暗号化の統制を選ぶこと、ID の問題にネットワークの統制を選ぶことです。攻撃者が有効な鍵を持っているとき、保存時の暗号化は役に立ちません。

:::
