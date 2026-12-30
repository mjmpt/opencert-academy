---
id: ghs-l-2.4
exam: github-advanced-security
lang: ja
title: "委任バイパスポリシー、アラート受信者、およびパス除外設定"
summary: "push protection のロールベースおよび委任バイパスポリシーを構成し、追加のセキュリティ受信者へアラートをルーティングして、.github/secret_scanning.yml でノイズの多いテストディレクトリを除外します。"
---

:::brief コンプライアンス監査とノイズの多い CI モノレポのチケット
同じ日の午後に、2 つのチームからプラットフォームセキュリティ窓口へ依頼が届きました。コンプライアンス部門は、`core-banking` リポジトリの一般開発者がセキュリティ担当者の承認なしに push protection をバイパスできないようにすることを求める一方で、夜間のデータ移行 Bot は停止させてはならないと主張しています。同時に、別の `e2e-suite` モノレポの QA チームは、結合テスト仕様が `fixtures/mock-keys/` に合成モックトークンをコミットするたびにシークレットアラートが大量発生することに悩まされています。どちらのチームも、Secret Protection を無効化せずにピンポイントの統制を必要としています。
:::

## 委任バイパスによる push protection のガバナンス

デフォルトでは、push protection は書き込み権限を持つすべてのコラボレーターに対し、ブロック解除 URL をクリックして理由を選択することでブロックをバイパスすることを許可しています。規制対象の Organization では、1 人の担当者がシークレットを導入しつつガードを解除できるため、自己バイパスはコンプライアンス上のギャップを生みます。

**push protection の委任バイパス (Delegated bypass for push protection)** (GitHub Secret Protection が有効な GitHub Team または Enterprise の Organization 所有リポジトリで利用可能) は、セルフサービスによる上書きを承認ワークフローへ置き換えます。

- **直接バイパスリスト (Direct bypass list)**: リクエストを承認し、ブロックを直接バイパスする権限を保持する対象を指定します。**Organization Owner** と **security manager** は常にバイパスグループに属し、これに加えてバイパスリストに追加されたチーム、デフォルトロール、またはカスタムロール (ならびに `"Review and manage secret scanning bypass requests"` 権限を持つカスタムロールが割り当てられたユーザー) が含まれます。
- **それ以外の全員に対するレビューサイクル**: バイパスリスト外のコントリビューターが `GH013` ブロックを受けると、正当な理由 (`false_positive`、`used_in_tests`、または `will_fix_later` と補足メモ) を添えてバイパスリクエストを送信できます。指定されたレビュアーはリポジトリの Security 設定またはアラートレビューキューでリクエストを検査し、承認または拒否します。未処理のバイパスリクエストは **7 日後に期限切れ** となり、引き続き例外が必要な場合は再リクエストが必要になります。
- **信頼された自動化向けの免除 (Exemptions)**: リポジトリミラー Bot、移行パイプライン、リリース自動化アカウントなどの高頻度な人間以外のアクターを **免除リスト (exemption list)** に追加すると、自動実行をブロックする代わりにそのコミットが push protection を完全にスキップします。

| バイパス統制モデル | 即座にバイパスできる対象 | 非特権コントリビューターの進め方 | 最適なユースケース |
|---|---|---|---|
| **標準の push protection (委任なし)** | `Write` 権限を持つ任意のユーザー | バイパスリンクをクリックして理由を即時選択 | ベースの誤検知メトリクスを収集する初期導入フェーズ |
| **委任バイパス (バイパスリスト + レビュー)** | Org Owner、security manager、リスト登録ロール/チーム | バイパスリクエストを送信。未承認のまま 7 日経過すると期限切れ | 職務分掌が必要な本番および規制対象リポジトリ |
| **委任バイパス免除 (Exemptions)** | 免除された Bot またはサービスアカウントは評価をスキップ | N/A (指名された人間以外・自動化アクターにのみ適用) | 自動移行ツールまたは検証済みサービスアカウント |

:::exam-lens 委任バイパスは Web 編集にも適用される
委任バイパスはターミナルからの `git push` だけに適用されるのではない点を覚えておいてください。**GitHub Web インターフェースを通じて作成、編集、またはアップロードされたファイル** に対しても、まったく同じレビューワークフローを強制します。また、保留中のバイパスリクエストの **7 日間の有効期限** と、**バイパスリスト** (承認/バイパスが可能) および **免除 (exemptions)** (push protection を完全にスキップ) の違いにも注意してください。
:::

## 追加のアラート受信者への通知ルーティング

デフォルトでは、secret scanning がアラートを発生させると GitHub はリポジトリ管理者、Organization Owner、および security manager に通知します。しかし大規模な開発組織では、プラットフォームリポジトリ管理者がどのマイクロサービスチームがパートナートークンを管理しているか把握していない場合や、専用の SOC メールボックチームが完全な Repository Admin 権限を持たずに即時通知を受け取る必要がある場合があります。

Secret Protection はリポジトリごとに **追加のアラート受信者 (additional alert recipients)** の設定をサポートしています (リポジトリ設定の **Advanced Security** > **Secret Protection** でリポジトリあたり最大 5 名のユーザーまたはチームを指定可能)。

- チームまたはユーザーをアラート受信者として追加すると、完全な Repository Admin へ昇格させることなく、そのリポジトリのシークレットアラートに関する通知と可視性を付与できます。
- 受信者チームがリポジトリのブランチルールや Webhook を変更せずに UI 上でアラートロケーションを検査できるようにしたい場合は、アラート受信者設定に `View secret scanning alerts` を付与するカスタムリポジトリロールを組み合わせてください。

:::warning アラート受信者とバイパス承認者を混同しない
**additional alert recipients** にチームを追加するとアラート発生時に通知が届くようになりますが、**委任バイパスリクエストを承認する権限までは自動的に付与されません**。バイパス承認には **バイパスリスト** への登録 (または Organization Owner、Security Manager、あるいは `"Review and manage secret scanning bypass requests"` を持つカスタムロール) が必要です。
:::

## `.github/secret_scanning.yml` によるフォルダとファイルの除外

自動テスト専用に使用される合成キー、モックペイロード、サードパーティベンダーのフィクスチャがリポジトリに正当に含まれている場合、繰り返されるアラートのトリアージはセキュリティ工数を浪費します。リポジトリ全体の Secret Protection をオフにする代わりに、**デフォルトブランチ** に `.github/secret_scanning.yml` ファイルを追加します。

```yaml
# .github/secret_scanning.yml
paths-ignore:
  - "fixtures/mock-keys/**"
  - "docs/examples/*.md"
  - "tests/testdata/synthetic_*.json"
```

`.github/secret_scanning.yml` の挙動を理解しておくと設定ミスを防げます。

1. **デフォルトブランチ配置**: GitHub は未マージのフィーチャーブランチではなく、リポジトリの **デフォルトブランチ** (`main` など) から `.github/secret_scanning.yml` を読み取ります。
2. **自動クローズ状態**: 無視対象パス内で一致したシークレットは、オープンなアラートとして残るのではなく、**自動的に `ignored by configuration` としてクローズ** されます。
3. **Webhook の抑止**: `paths-ignore` によってクローズされたアラートは `secret_scanning_alert` または `secret_scanning_alert_location` Webhook イベントを発火**しない**ため、下流の SIEM や Slack でのアラートノイズを防げます。
4. **push protection との連動**: デフォルトブランチに設定されると、`secret_scanning.yml` で除外されたディレクトリは push protection チェックからも除外されるため、QA エンジニアは `GH013` ブロックに引っかかることなく承認済みモックフィクスチャをコミットできます。
5. **ワイルドカードの過剰適用を避ける**: `**/*.json` や `src/**` のような広範なパターンを `paths-ignore` に含めないでください。広すぎる除外設定は、設定ファイルと一緒にコミットされた本物の本番シークレットを黙って隠してしまいます。

:::predict 確認前に予測してみましょう: 開発者が `feature/qa-tests` ブランチで PR を作成し、`tests/mocks/**` を無視する `.github/secret_scanning.yml` の追加 **と**、`tests/mocks/sample.env` へのモック AWS キーの追加を同じ PR で行いました。その `git push` の際、push protection はモックキーを無視しますか。
いいえ。GitHub はリポジトリの **デフォルトブランチ** (`main`) から `.github/secret_scanning.yml` を読み取ります。先に `.github/secret_scanning.yml` がデフォルトブランチへマージされるまでは、`feature/qa-tests` 上の push protection は引き続き `tests/mocks/sample.env` を評価してプッシュをブロックします。モックフィクスチャをプッシュする前に `.github/secret_scanning.yml` をデフォルトブランチへマージしてください。
:::

## GitHub CLI による除外設定とバイパス状況の検証

管理者はリポジトリ横断で `.github/secret_scanning.yml` の存在を監査し、クローズされたアラートが設定によるクローズか人間による却下かを検査します。

```bash
# e2e-suite のデフォルトブランチに .github/secret_scanning.yml が存在することを確認する
gh api repos/octo-qa/e2e-suite/contents/.github/secret_scanning.yml \
  --jq '{name: .name, path: .path, sha: .sha}'

# 解決済みの secret scanning アラートを検査し、解決理由別に集計する
gh api --paginate "repos/octo-qa/e2e-suite/secret-scanning/alerts?state=resolved" \
  --jq 'group_by(.resolution) | map({resolution: .[0].resolution, count: length})'

# Organization 内の push protection バイパスイベントに関する監査ログエントリを確認する
gh api "orgs/octo-banking/audit-log?phrase=action:secret_scanning_push_protection" \
  --jq '.[] | {actor: .actor, action: .action, repo: .repo, reason: .bypass_reason, created_at: .created_at}'
```

Organization 監査ログで `secret_scanning_push_protection` イベントを確認すると、誰がバイパスを承認したか、どの免除済みサービスアカウントがチェックをスキップしたか、あるいは `will_fix_later` を過剰利用しているチームがないかを把握できます。

## 午後の 2 件の依頼への対応

どちらのチームも、シークレット衛生を弱めることなく狭く監査可能なガバナンスを実現できます。

- **`core-banking` のコンプライアンスルール**: push protection で **委任バイパス** を有効化し、バイパスリストを Security Manager と AppSec リードチームに制限し、すべての機能開発者にバイパスリクエスト (7 日間期限) の送信を必須とした上で、検証済みの `nightly-migration-bot` アカウントのみを **免除 (exemptions)** リストに追加します。さらに Core Banking オンコールチームを **追加のアラート受信者** に設定し、アラートが即座に担当者へ届くようにします。
- **`e2e-suite` のノイズが多いフィクスチャ**: まず `"fixtures/mock-keys/**"` に対する厳密にスコープされた `paths-ignore` エントリを含む `.github/secret_scanning.yml` を `main` にマージします。これにより、リポジトリの残りの部分を保護したまま、そのディレクトリ内の今後のモックフィクスチャは Webhook を発火させたり QA のプッシュをブロックしたりせず `ignored by configuration` として静かにクローズされます。
