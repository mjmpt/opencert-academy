---
id: ghs-l-2.3
exam: github-advanced-security
lang: ja
title: "Secret Protection アラートのライフサイクル、修復、および却下ワークフロー"
summary: "資格情報の失効から Git 履歴クリーンアップまでエンドツーエンドのシークレットインシデント対応を実行し、正確なアラート解決理由を選択して、Security campaigns でバックログのクローズを推進します。"
---

:::brief 月曜朝の資格情報漏洩エスカレーション
セキュリティ運用エンジニアが、共有分析リポジトリ内で 2 件のオープンな secret scanning アラートを発見しました。アラート #41 は 4 か月前に `main` にコミットされ、現在も 3 つのリリースブランチに残っている `active` な AWS IAM アクセスキーをフラグしています。アラート #42 は `tests/fixtures/oauth_sample.json` 内のサンプル OAuth クライアントシークレットをフラグしています。開発リードから、新しいプルリクエストで両方のファイルを削除すれば両方のアラートが自動的にクリアされ、監査要件を満たせるか質問されました。
:::

## シークレット修復が Git コミットではなく失効から始まる理由

シークレットがリモート Git リポジトリに入った後は、後続のコミットで行を削除しても漏洩は無力化**されません**。リポジトリへの読み取り権限を持つすべてのユーザー (またはブランチをフェッチした CI ランナー、フォーク、ミラー、ローカルの開発者クローン) は、すでに平文の資格情報を含むコミットオブジェクトを保有しています。`git filter-repo` で Git 履歴を書き換えたとしても、すでにワークステーションへクローンされたコピーやプルリクエストのキャッシュに取り込まれたコピーまで消去することはできません。

そのため、Secret Protection のインシデント対応は厳格な運用手順に従います。

1. **有効性を確認し、すべてのロケーションを検査する**: アラートを開いて **有効性ステータス** (`active`、`inactive`、または `unknown`) を確認し、**locations** を展開して資格情報を含むすべてのコミット SHA、ブランチ、Issue、プルリクエスト、Wiki ページを確認します。
2. **まず発行元プロバイダーで失効・ローテーションする**: AWS IAM、Azure、GitHub、Stripe、または社内認証サーバーで漏洩したキーを無効化または削除し、シークレットマネージャーや **GitHub Actions secrets** に格納する代替資格情報を発行します。
3. **プロバイダーのアクセスログを監査する**: 露出期間中に、想定外の IP アドレスやユーザーエージェントから漏洩資格情報が使用されていないか確認します。
4. **現在のコードから削除し、必要に応じて Git 履歴をパージする**: アクティブなブランチから残存参照をすべて削除します。コンプライアンスや社内ポリシー上、リポジトリ履歴から BLOB を削除する必要がある場合は、`git filter-repo` を実行して書き換えたブランチを強制プッシュし、チームでの再クローンを調整するとともに、キャッシュされたプルリクエスト参照を消去する必要があれば GitHub サポートへ連絡します。
5. **正確な理由で GitHub アラートを解決する**: 一致する解決理由 (`revoked`、`false_positive`、`wont_fix`、または `used_in_tests`) を指定してアラートの状態を `resolved` に更新します。

## 正しい解決状態と却下理由の選択

GitHub は Secret Protection アラートについて **`open`** と **`resolved`** の 2 つの状態を追跡します。Dependabot や code scanning アラートとは異なり、Secret Protection アラートは `main` 上のコードが変更されても自動的に `fixed` へ遷移することはありません。解決されたすべてのアラートには 4 つの解決理由のいずれかが記録され、リポジトリのタイムラインと Organization の監査ログに恒久的に残ります。

| 解決理由 | 意味と正当なユースケース | 監査および運用上のフォローアップ |
|---|---|---|
| **`revoked`** | シークレットは本物であり、発行元プロバイダー側で無効化またはローテーション済み | (サポート対象の場合) 有効性が `inactive` になったことと、ログ調査が完了したことを確認する |
| **`used_in_tests`** | 検出された文字列は本番環境へのアクセス権を一切持たない合成モック、ダミー資格情報、またはテスト専用フィクスチャ | フィクスチャが明確に非本番値を使用していることを保証し、`secret_scanning.yml` によるフィクスチャフォルダの除外を検討する |
| **`false_positive`** | 文字列が偶然正規表現パターンに一致しただけで (ハッシュ値、UUID、ドキュメントの例など)、シークレットではない | カスタムパターンや除外設定を改善できるようパターン所有者へフィードバックする |
| **`wont_fix`** | Organization がリスクを受容する、またはレガシーな静的識別子をローテーションできない | 文書化された例外承認が必要。アクティブな資格情報に対して使用してはならない |

:::exam-lens 再オープン挙動と却下ガバナンス
GH-500 では、解決済みアラートに関する 2 つの細かな仕様を押さえておいてください。第 1 に、Organization が **alert dismissal requests (アラート却下リクエスト)** を有効化しているか、きめ細かい権限 (`Dismiss secret scanning alerts`) で却下を制限している場合、一般の開発者は一方的にアラートをクローズできず、security manager または指定承認者によるレビューのために却下リクエストを送信する必要があります。第 2 に、誰かが時期尚早にアラートを解決したあとに、まったく同じシークレットが除外設定されないまま **新しい** コミットやロケーションで再度プッシュされた場合、チームは設定に応じてアラートを再オープンするか新しく記録されたロケーションを確認でき、既存の `revoked` アラートは Security Overview で監査可能なまま維持されます。
:::

## Security campaigns によるアラート消化の調整

大規模な Organization が数百の既存リポジトリで Secret Protection を有効にすると、チームは初期段階で何百件もの過去アラートのバックログに直面しがちです。スプレッドシートを使ってリポジトリごとにアラートを修正するのは遅く、追跡も困難です。**Security campaigns (セキュリティキャンペーン)** を使用すると、security manager は関連するアラート (code scanning アラートまたは secret scanning アラート) を明確な期限付きの集中修復イニシアチブへまとめられます。

- **キャンペーンの焦点**: Security campaigns は、**コードキャンペーン** (CodeQL アラートをルールや深刻度でグループ化) と **シークレットキャンペーン** (露出した資格情報を SLA 内にローテーションするよう secret scanning アラートをグループ化) を分けて管理します。
- **開発者の可視性**: キャンペーンを作成するとリポジトリメンテナーへ通知が届き、リポジトリの **Security** タブおよびアラート画面内にキャンペーンバナーが直接表示され、キャンペーン期限に向けた進捗状況が示されます。
- **ロール境界**: Organization Owner と **security manager** がリポジトリ横断でキャンペーンを作成・管理し、リポジトリチームが修正を実行して割り当てられたアラートのクローズまたは解決リクエストの送信を行います。

:::warning ローテーション前に Git 履歴書き換えを行わない
プロバイダー側でキーを失効させる前に `git filter-repo` と強制プッシュを実行すると、漏洩したキーがまだ悪用可能な状態で貴重な初動対応時間を浪費するだけでなく、攻撃者が古いトークンで認証できるまま、分散した開発者クローン間のオープンなプルリクエストを壊すリスクがあります。必ず **最初に失効** させ、新しい資格情報でのサービス継続性を確認した上で、必要な場合のみ Git 履歴をスクラブしてください。
:::

## GitHub CLI を通じたシークレットアラートの管理

セキュリティ自動化パイプラインは、資格情報ローテーションワークフローが完了した後に `gh api` を用いてアラートの詳細を検査し、有効性を確認して、プログラムからアラートをクローズします。

```bash
# シークレット種別、有効性、解決状態を含むアラート #41 の詳細を検査する
gh api repos/octo-analytics/etl-core/secret-scanning/alerts/41 \
  --jq '{number: .number, state: .state, validity: .validity, type: .secret_type, push_protection_bypassed: .push_protection_bypassed}'

# AWS IAM キー無効化後、アラート #41 を revoked として解決する
gh api --method PATCH repos/octo-analytics/etl-core/secret-scanning/alerts/41 \
  -f state=resolved \
  -f resolution=revoked \
  -f 'resolution_comment=IAM access key deactivated in AWS account 111122223333; CloudTrail verified clean.'

# 合成 OAuth フィクスチャについてアラート #42 を used_in_tests として解決する
gh api --method PATCH repos/octo-analytics/etl-core/secret-scanning/alerts/42 \
  -f state=resolved \
  -f resolution=used_in_tests \
  -f 'resolution_comment=Verified synthetic fixture in tests/fixtures/oauth_sample.json; never issued in IdP.'
```

`resolution_comment` フィールドに注目してください。チケット ID、クラウドアカウントの確認メモ、ローテーションタイムスタンプを追加しておくと、クローズ済みアラートを検査する SOC 2 や ISO 27001 の監査人に対して明確な証跡を残せます。

:::predict 確認前に予測してみましょう: 開発者が UI から GitHub 上のアラート #41 (`active` な AWS IAM キー) を `revoked` としてクローズしましたが、AWS IAM 内でキーを無効化するのを忘れました。自動有効性チェックが再実行されるか、対応者が **Check validity** をクリックすると、GitHub は何を報告しますか。
GitHub は AWS パートナー検証エンドポイントに問い合わせ、引き続き **`active`** と報告します。GitHub 上でアラートを `revoked` としてマークしても、(パートナー通知を通じてプロバイダーがパブリックリポジトリの漏洩資格情報を自動失効させるケースを除き) AWS IAM 内の資格情報自体は失効**されない**ためです。チームは AWS 内部で直接キーを無効化する必要があります。
:::

## 判断ラボ: 混在した secret scanning アラートのトリアージ

資格情報を露出したままにしたり検出結果を誤分類したりせずに、正しい順序でアラート #41 とアラート #42 の両方を処理するため、以下のインシデント決定ツリーを進めてください。

```oca-lab
{
  "id": "ghs-l-2-3-secret-incident",
  "type": "branch",
  "title": "secret scanning インシデント対応トリアージ",
  "prompt": "Git 履歴内のアクティブな AWS キーと、テストフィクスチャ内の合成 OAuth シークレットに対する適切な対応順序を決定してください。",
  "trademark": "GitHub のドキュメントに基づくインシデント対応ワークフローの例です。GitHub は GitHub, Inc. の商標です。OpenCert Academy は GitHub と提携しておらず、GitHub による承認も受けていません。",
  "start": "alert-41-first",
  "nodes": {
    "alert-41-first": {
      "prompt": "アラート #41 は 4 か月前に 3 つのブランチへコミットされたアクティブな AWS IAM キーを報告しています。最初のアクションは何ですか。",
      "choices": [
        {
          "label": "AWS IAM に触れる前に git filter-repo を実行して main と 3 つのリリースブランチからコミットをパージする。",
          "verdict": "avoid",
          "outcome": "履歴書き換え中もアクティブな資格情報が悪用可能なまま残る",
          "explain": "クローンやキャッシュにコピーがすでに存在している可能性があり、履歴の書き換えには時間がかかるため、その間も AWS 上でキーが有効なままとなります。"
        },
        {
          "label": "AWS IAM でキーを無効化・ローテーションし、CloudTrail ログを調査してから参照を削除し、アラート #41 を revoked として解決する。",
          "verdict": "best",
          "outcome": "露出を即座に無力化",
          "explain": "プロバイダー側で失効させることで不正アクセスを即座に遮断でき、その後にコードや履歴をクリーンアップしてアラートを revoked としてクローズします。",
          "next": "alert-42-next"
        }
      ]
    },
    "alert-42-next": {
      "prompt": "アラート #42 は tests/fixtures/oauth_sample.json 内のダミー OAuth シークレットをフラグしており、どの ID プロバイダーにも該当エントリが存在しません。アラート #42 はどのように処理すべきですか。",
      "choices": [
        {
          "label": "厳密に合成値であることを確認し、コメント付きでアラート #42 を used_in_tests として解決した上で、フィクスチャが繰り返される場合は .github/secret_scanning.yml での tests/fixtures/ 除外を検討する。",
          "verdict": "best",
          "outcome": "正確な分類とノイズ削減を実現",
          "explain": "used_in_tests として解決することで監査上の正確性が保たれ、secret_scanning.yml により承認済みのモックフィクスチャパスでの反復ノイズを防止できます。"
        },
        {
          "label": "セキュリティダッシュボードの件数をゼロにするため、アラートを false_positive として削除する。",
          "verdict": "avoid",
          "outcome": "不正確な監査記録が残る",
          "explain": "パターンはシークレットではない文字列ではなく、有効な形式に見えるテスト用資格情報に一致しているため、正確な解決理由は used_in_tests です。"
        }
      ]
    }
  }
}
```

## 月曜のエスカレーションへの回答

開発リードへの明確な回答は次のとおりです。

- **新しい PR でファイルを削除してもアラート #41 やアラート #42 はクローズされない**: 過去のコミットに値が残っているため、GitHub は secret scanning アラートをオープンのまま保持します。
- **アラート #41 (`active` な AWS キー)**: まず AWS IAM 内でキーをローテーションおよび無効化し、CloudTrail ログを確認してから、シークレットを環境変数または Actions シークレットへ置き換え、社内ポリシーで必要な場合は Git 履歴をスクラブした上で、アラートを **`revoked`** として解決します。
- **アラート #42 (テストフィクスチャ)**: 値が厳密に合成データであることを確認してアラートを **`used_in_tests`** として解決し、チームが意図的に非本番テストフィクスチャを保持し続ける場合は `.github/secret_scanning.yml` で `tests/fixtures/**` を除外します。
