---
id: ghc-l-3.1
exam: github-copilot
lang: ja
title: Copilot プラン間のデータの取り扱い、フロー、共有
summary: 個人向け、Business、Enterprise の各プランにおいて、GitHub Copilot がプロンプト、コードコンテキスト、セッション履歴をどのように送信、保存、保持するかを追跡します。
---

## シナリオ

欧州の医療機関でデータ保護レビューを行う際、Data Protection Officer は GitHub Copilot Business の承認前に3つの質問をします。VS Code から送信された独自のソースコード断片を、GitHub は将来の基盤モデルのトレーニング用に保持するのか。IDE の補完候補が数日間表示されない一方で、GitHub.com のチャットスレッドは表示され続けるのはなぜか。Copilot CLI は開発者のノート PC のどこにローカルセッション記録を保存するのか。各プランと利用環境を横断した、明確なデータフローと保持期間の全体像が必要です。

## 知っておくべきこと

### Copilot の各利用環境間でデータがどのように移動、共有されるか

すべての Copilot のやり取りは、クライアント（IDE extension、Copilot CLI、Copilot app、GitHub.com、または GitHub Mobile）から GitHub が管理する Copilot サービスおよびホスト型 LLM エンドポイントへの、暗号化された **HTTPS** 通信で始まります。その後のプロンプト、コード断片、提案の取り扱いは、**利用している Copilot プラン**と**利用している環境**の2つの軸によって異なります。

- **IDE のインラインコード候補**: Copilot Business と Copilot Enterprise では、（Individual の加入者がテレメトリやトレーニング目的の共有をオプトアウトしている場合も含め）インライン補完の生成に使われたプロンプトとコードコンテキストは、候補が返されると**直ちに破棄**されます。これらが**GitHub の基盤モデルのトレーニングに使われることはありません**。
- **IDE Copilot Chat と Copilot CLI（Business と Enterprise）**: Copilot Business と Copilot Enterprise では、デフォルトで、補完が返された後に GitHub がプロンプトや応答をサーバー上に**保持することはありません**。
- **GitHub.com と GitHub Mobile の Copilot**: Web とモバイルのチャット会話はデバイスやセッションをまたいで保持されるため、Copilot Business と Copilot Enterprise では、GitHub はデフォルトでプロンプトと提案を**最大28日間**保持します（Enterprise と trust center のポリシーが適用されます）。
- **Individual プラン（Free、Student、Pro、Pro+、Max）**: Individual の加入者は、個人の GitHub Copilot 設定で、モデル改善のためにプロンプトやコード断片を GitHub と共有することをオプトアウトできます。Individual ユーザーが Copilot Business または Copilot Enterprise の組織に参加すると、個人向けサブスクリプションはキャンセルされ、そのユーザーのシートには組織のデータ取り扱い保護が自動的に適用されます。

### ローカルセッションストレージとクラウドセッションストレージ

最新の Copilot ワークフローでは、開発者がタスク間で作業を再開、分岐、巻き戻し、確認できるように、**セッションデータ**（プロンプト、応答、ツール呼び出し、ファイル差分）が記録されます。

- **ローカルの CLI と Copilot app のセッション**: Copilot CLI と GitHub Copilot app は、完全なローカルセッションログを `~/.copilot/session-state/` に書き込みます。また、セッション履歴の検索と `/chronicle` を支えるローカル SQLite セッションストアも使用します。IDE のチャット拡張機能は、エディター固有のワークスペースストレージにローカル会話履歴を保存します。デフォルトでは、ローカルの CLI/app セッションを個人の継続利用のために GitHub アカウントと同期できます。同期しても、セッションが他のユーザーと共有されることはありません。
- **GitHub Actions 上のクラウドセッション**: issue の割り当てや PR での `@Copilot` メンションを通じて起動されたクラウドセッションは、GitHub がホストする**一時的な環境**で実行されます。タスクが完了すると実行環境は破棄されますが、セッションログはリポジトリへのアクセス権を持つユーザーが GitHub.com で引き続き確認できます。
- **クラウドサンドボックス内のクラウドセッション**: 対話型のクラウドサンドボックスセッションは、GitHub がホストする分離環境で実行されます。停止時には状態のスナップショットが保持されるため、ファイルをそのままにして再開できます。クラウドサンドボックスのセッションは、デフォルトで共有されません。

### テレメトリとユーザーエンゲージメントのシグナル

プロンプトコードの保持とは別に、Copilot は信頼性と利用状況を測定するため、限定的な運用テレメトリ（提案が採用、編集、または却下されたかどうか、レイテンシ指標、エラー診断情報）を収集します。Copilot Business と Enterprise でユーザーに**Opt in to user feedback collection** のプロンプトを表示するかどうかは、組織のオーナーが管理します。

| プラン / 環境 | プロンプトと提案の保持（デフォルト） | 基盤モデルのトレーニングに使用されるか | セッションの永続化モデル |
| --- | --- | --- | --- |
| Business / Enterprise: IDE のインライン候補 | 応答後、直ちに破棄 | いいえ | サーバー上にはなし。メモリ内の一時データのみ |
| Business / Enterprise: IDE Chat とローカル CLI | デフォルトでは GitHub が保持しない | いいえ | ローカルストレージ（CLI/app は `~/.copilot/session-state/`） |
| Business / Enterprise: GitHub.com と Mobile | デフォルトで最大 `28` 日間保持 | いいえ | クラウドセッション履歴またはサンドボックスのスナップショット |
| GitHub Actions 上のクラウドエージェント | リポジトリの PR / セッション画面にセッションログを保持 | いいえ | 実行後に一時 runner を破棄。リポジトリの閲覧権限を持つユーザーと共有 |
| Individual（Free / Pro / Pro+ / Max） | 個人のプライバシー設定に準拠 | 個人のオプトアウト設定で変更可能 | ローカル IDE/CLI と個人アカウント設定 |

## 実際の仕組み

ロールアウト前に、組織設定と開発者のワークステーションの両方で、データ共有とセッションストレージの状態を確認、設定します。

まず、GitHub.com で組織のデータ管理を確認します。

1. **Enterprise > AI controls** または **Organization Settings > Copilot > Policies** を開きます。
2. すべての開発者が **Copilot Business** または **Copilot Enterprise** でプロビジョニングされたシートを使用していることを確認します（管理対象ノート PC で個人アカウントの使用をポリシーで禁止している場合は、企業の proxy/firewall で個人向け Copilot エンドポイントをブロックします）。
3. コンプライアンス要件で明示的な高評価 / 低評価の会話サンプル送信が禁止されている場合は、**Opt in to user feedback collection** を無効にしたままにします。また、規制対象チームでは **Editor preview features** も無効にしておきます。

次に、Linux または macOS の開発者ワークステーションで、ローカルセッションストレージと CLI の設定を調べます。

```sh
# Inspect local Copilot CLI session-state directory and permissions
ls -la ~/.copilot/session-state/

# Verify which Copilot CLI configuration keys are set
copilot config
```

3番目に、企業ネットワーク上でエンドポイントが分離されていることを確認します。Copilot は SKU ごとにエンドポイントを分けているため、ネットワーク管理者は Copilot の許可リストを参照し、企業の firewall が個人アカウントではなく Enterprise のガバナンス下にあるシートの通信だけを許可するよう設定できます。

## よくある落とし穴

- **IDE のインライン補完が28日間保存されると思い込む**: インライン候補は返された後に破棄されます。デフォルトの28日間の保持期間が適用されるのは、Business / Enterprise における GitHub.com と GitHub Mobile のチャット履歴です。
- **ローカルの `~/.copilot/session-state/` ファイルが Enterprise の監査ログで確認できると思い込む**: ローカルの CLI および IDE のセッションファイルは開発者のワークステーション（または個人の同期ストレージ）に保存され、Enterprise の監査ログには表示されません。
- **開発者が会社のリポジトリで個人の Copilot Free/Pro アカウントを使うことを許可する**: 個人アカウントには、Business または Enterprise のシートに置き換えられない限り、企業のゼロトレーニング保証、コンテンツ除外、ポリシー制限は適用されません。
- **クラウドサンドボックスのセッションと GitHub Actions のセッションを混同する**: Actions を利用するクラウドセッションはデフォルトでリポジトリの共同作業者と共有されますが、クラウドサンドボックスのセッションはデフォルトで共有されません。
- **プレビュー機能を有効にしても GA と同じ SLA が適用されると思い込む**: プレビュー機能には異なる条件や挙動が適用される場合があります。組織全体で有効にする前に評価してください。

## 試験のポイント

- **Copilot Business** と **Copilot Enterprise** で、環境ごとのデータ保持を比較します。IDE の候補は直ちに破棄、IDE Chat と CLI はデフォルトで保持されず、GitHub.com と Mobile はデフォルトで最大 **28日間**保持されます。
- Business と Enterprise のプロンプトやコード断片は GitHub の基盤モデルのトレーニングに**使用されない**ことと、Individual の加入者は個人のオプトアウト設定で共有を管理することを把握します。
- セッションデータの保存先を区別します（ローカルの `~/.copilot/session-state/`、一時的な Actions runner、再開可能なクラウドサンドボックス）。
- 企業のガバナンスに、Business / Enterprise のシートとネットワーク / firewall による管理されていない個人向け Copilot プランのブロックが必要な理由を理解します。

## まとめ

- Copilot のトラフィックはすべて HTTPS で送信されます。保持とトレーニングの規則はプランと利用環境によって異なります。
- Business と Enterprise では、IDE の補完候補は直ちに破棄され、IDE/CLI のチャットはデフォルトで GitHub に保持されません。Web / モバイルのチャットは、基盤モデルのトレーニングには使用されず、デフォルトで最大28日間保持されます。
- ローカルの CLI/app セッション記録は `~/.copilot/session-state/` に保存されます。クラウドセッションは、一時的な Actions 環境または再開可能な分離サンドボックスで実行されます。
- 開発者を Individual から Business / Enterprise のシートに移行すると、企業のプライバシー保護とポリシーの適用を一貫させることができます。
