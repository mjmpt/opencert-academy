---
id: ghs-l-2.2
exam: github-advanced-security
lang: ja
title: "push protection と有効性チェックによるシークレット露出の防止"
summary: "push protection を使用してハードコードされた資格情報がリモートリポジトリへ到達する前にブロックし、CLI や Web 編集でブロックが発動する仕組みを理解して、パートナー有効性チェックでアクティブな漏洩を優先対応します。"
---

:::brief リリースブランチでの午後のプッシュ拒否
15:10 にバックエンドエンジニアが `git push origin feature/webhook-sync` を実行したところ、GitHub が `GH013: Repository rule violations found` と、`config/webhooks.json` 内で検出されたシークレットを指す URL を出力してプッシュを拒否しました。エンジニアは早くリリースするためにバイパスリンクをクリックしようか迷い、一方でセキュリティリードは同じリポジトリにある 2 件の古いシークレットアラートがそれぞれ `active` と `inactive` になっていることに気づきました。push protection がいつブロックし、バイパスがいつアラートを作成し、有効性チェックが何を証明するのかを正確に理解することで、資格情報を Git 履歴へ入れずに済みます。
:::

## push protection が着地前に漏洩を止める仕組み

**push protection** はシークレット検出をマージ後のアラート通知から、受信前 (pre-receive) の予防へと前倒しします。リポジトリで有効化されている場合 (またはパブリックリポジトリへのプッシュに対してユーザーレベルで有効化されている場合)、GitHub はブランチやタグの参照を更新する前に受信するすべてのプッシュオブジェクトを検査します。コミットにサポート対象のシークレットが含まれている場合、GitHub はプッシュを中断して以下を出力します。

- **シークレットの種類** (GitHub パーソナルアクセストークン、AWS アクセスキー、Stripe キーなど)。
- プッシュペイロード内の正確な **コミット SHA**、**ファイルパス**、および **行番号**。
- シークレットを削除してコミットを amend または rebase する方法を説明する修復手順と、一意の **バイパス URL** (リポジトリのバイパスルールまたは委任バイパスによって制御)。

push protection は次の 3 つの入り口にわたってコミットを評価します。

1. HTTPS または SSH 経由の **Git CLI / IDE プッシュ** (`git push`)。
2. **GitHub Web インターフェースでの編集**、ファイル作成、ファイルアップロード。
3. アクターが明示的な委任バイパス免除を保持していない限り、**API 駆動のコミット** および自動ツールのプッシュ。

拒否されたコミットはリモート参照を更新しないため、開発者がローカルでトークンを削除して再プッシュした場合、secret scanning アラートは生成されません。プッシュ前に単一コミットからトークンを取り除くか `HEAD` を amend すれば、鍵ローテーションの手間自体がなくなります。

## push protection がブロックできるパターン

すべてのシークレットパターンがデフォルトで push protection で動作するわけではありません。プッシュのブロックは開発者の作業を即座に中断させるため、GitHub は push protection の対象を精度が高く誤検知率の低いパターン、またはブロック対象として明示的に有効化されたパターンに限定しています。

| 統制 | タイミング | 評価対象のシークレット種別 | シークレット一致時の動作 |
|---|---|---|---|
| **push protection (パートナーパターン)** | Pre-receive (プッシュ完了前) | GitHub パートナープログラム内のサポート対象パートナートークン | プッシュをブロック。ユーザーはシークレットを削除するか、バイパスを実行・リクエストする必要がある |
| **push protection (汎用パターン)** | Pre-receive (汎用スキャンと push protection が有効な場合) | 構造化された non-provider シークレット (秘密鍵、DB 接続文字列) | リポジトリ/Organization 構成で有効な場合にプッシュをブロック |
| **push protection (カスタムパターン)** | Pre-receive (カスタムパターンごとに明示的に有効化したときのみ) | Organization/リポジトリ/Enterprise の正規表現パターン | デフォルトはアラートのみ。作成者がパターンを push protection へ昇格させるとプッシュをブロック |
| **履歴 secret scanning** | 非同期 (プッシュ後 / 再スキャン) | 有効なすべてのパートナー、汎用、AI、カスタムパターン | Security タブにオープンなアラートを生成。プッシュの取り消しは行わない |
| **有効性チェック (Validity checks)** | オンデマンドまたは自動パートナーチェック | サポート対象パートナートークン (GitHub、AWS、Azure、Slack、Google など) | パートナー API に問い合わせて `active`、`inactive`、または `unknown` ステータスを報告 |

:::exam-lens 複数コミットのプッシュにおける非 HEAD コミットの扱い
開発者がコミット `A` で Stripe シークレットキーをコミットし、ミスに気づいてコミット `B` でそのキーを削除したあと、`git push` を実行して `A` と `B` の両方をまとめて送信したとします。push protection は `B` の最終ツリーだけでなく、**プッシュに含まれるすべてのコミット** をスキャンします。コミット `A` がリポジトリの Git 履歴へ入ってしまうため、GitHub はプッシュ全体をブロックします。開発者はプッシュする前にスカッシュするかインタラクティブリベース (`git rebase -i`) を行ってコミット `A` からシークレットを除去する必要があります。
:::

## より迅速なトリアージのための有効性チェックの理解

履歴の secret scanning で数十件のアラートが検出された場合、チームは現在も生きている本番資格情報と 3 年前にローテーション済みのキーを見分けるのに苦労します。**有効性チェック (Validity checks)** は、開発者が本番スクリプトで手動テストを行うことなく、発行元プロバイダーの検証エンドポイントに対して検出されたパートナー資格情報がまだ有効かを確認することで、この優先順位付けの問題を解決します。

GitHub はサポート対象のシークレットアラートについて 3 つの有効性状態を報告します。

- **`active`**: プロバイダーが資格情報の現在有効かつ利用可能な状態を確認済みです。`active` アラートは直ちに鍵の失効とアクセスログ調査が必要な P0/P1 インシデントとして扱ってください。
- **`inactive`**: プロバイダーが資格情報の失効、期限切れ、または無効化を確認済みです。同一パターンを共有する代替キーが存在しないことを確認した上で (通常は `revoked` として) アラートの記録とクローズを行いますが、inactive なキーには現在進行中の悪用リスクはありません。
- **`unknown`**: パートナーがまだ有効性チェックに参加していない、パターンが検証エンドポイントを持たない汎用パターンやカスタムパターンである、またはプロバイダー側の一時的なエラーが発生したなどの理由で、GitHub が有効性を確認できませんでした。

管理者はリポジトリまたは Organization レベルで **自動有効性チェック (automatic validity checks)** を有効にでき (検出時に GitHub がサポート対象トークンを自動チェック)、クラウドプロバイダー側でシークレットをローテーションした後に **Check validity** をクリック (または REST API を呼び出し) してオンデマンド再チェックを実行することもできます。

:::warning `unknown` を安全と思い込むことや安易な push protection バイパスの危険性
`unknown` の有効性ステータスは、決してシークレットが無害であることを意味しません。社内のカスタムトークンや汎用データベースパスワードには、GitHub が検証できる外部エンドポイントが存在しないため常に `unknown` と表示されます。同様に、開発者が **"It's used in tests"** または **"I'll fix it later"** を選んで push protection をバイパスすると、GitHub はプッシュを通過させると同時に **即座にアラートを作成** (または Security Overview と監査ログにバイパスイベントを記録) し、セキュリティチームが可視性を維持できるようにします。
:::

## ブロックされたプッシュの適切な修正と CLI での有効性確認

ローカルのプッシュが push protection にブロックされたときは、2 分を惜しんでバイパスを使ってはいけません。代わりに、該当コミットから資格情報を削除し、値を環境変数または GitHub Actions シークレットへ移してから再プッシュします。以下のターミナル手順は、実際の `GH013` ブロック、未プッシュコミットでの履歴クリーンアップ、`gh api` 経由の有効性照会を示しています。

```text
remote: error: GH013: Repository rule violations found for refs/heads/feature/webhook-sync.
remote: Review all findings at https://github.com/octo-fintech/billing/security/secret-scanning/unblock-secret/...
remote:
remote:       [GitHub Personal Access Token]
remote:        locations:
remote:          - commit: 9f4c21a8e7b1d302...
remote:            path: config/webhooks.json:14
```

シークレットが GitHub に到達する前にローカルで修復するには次のようにします。

```bash
# 1. config/webhooks.json からシークレットを削除する (代わりに環境変数参照を使用する)
# 2. 最新の未プッシュコミット内であれば amend し、それ以前であればインタラクティブリベースを行う
git add config/webhooks.json
git commit --amend --no-edit
git push origin feature/webhook-sync

# 3. 有効性チェックを有効化した後、active と確認されたオープンなアラートを一覧表示する
gh api "repos/octo-fintech/billing/secret-scanning/alerts?state=open&validity=active" \
  --jq '.[] | {number: .number, type: .secret_type_display_name, validity: .validity, created: .created_at}'

# 4. 特定アラートのトークンをローテーションした後、API 経由でオンデマンド有効性チェックを実行する
gh api --method POST repos/octo-fintech/billing/secret-scanning/alerts/18/check-validity
```

`git commit --amend` が機能するのは、シークレットが直近の未プッシュコミットに存在する場合のみである点に注意してください。未プッシュの連続 3 コミットのうち 2 つ前のコミットにシークレットが含まれている場合は、`git rebase -i origin/main` を使用してその特定コミットを `edit` し、シークレットを削除してから残りのコミットをクリーンに再適用します。

:::predict 確認前に予測してみましょう: `tests/mock_auth.py` 内のシークレットを含むプッシュが push protection によってブロックされました。開発者がバイパス URL をクリックし、**It's used in tests** を選択しました。GitHub は secret scanning アラートを作成しますか、それとも抑止しますか。
GitHub は **secret scanning アラートを作成** (バイパス理由とリポジトリ設定に応じてクローズ/解決済みまたは追跡状態として記録) し、さらにそのバイパスを **監査ログ** と Security Overview のバイパス指標に記録します。**"I'll fix it later"** を選択した場合は、セキュリティレビュアーが修復を追跡できるよう直ちに **オープン** な secret scanning アラートが開かれます。Git 履歴にシークレット記録を残さない唯一の方法は、プッシュ前にシークレットを除去することです。
:::

## 午後のプッシュインシデントの解決

`feature/webhook-sync` ブランチでは、バックエンドエンジニアは本物の Webhook トークンに対してバイパスリンクをクリックすべきでは**ありません**。

- **ローカルで amend または rebase する**: `config/webhooks.json` からトークンを削除してランタイム環境変数へ置き換え、コミット `9f4c21a8e7b1d302` を amend してクリーンにプッシュします。資格情報が GitHub に一切入らないため、ローテーションは不要です。
- **既存の 2 件のアラートを有効性でトリアージする**: リポジトリの古いアラートに対してオンデマンドまたは自動の有効性チェックを実行します。`active` な資格情報は直ちにプロバイダー側で失効させ、`inactive` アラートがすでに無効化済みであることを確認した上で、正確なクローズ理由を付けて両方のアラートを解決します。
