---
id: ccnaauto-l-1.8
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-1.8
title: Gitで変更を提案、確認、統合する
summary: Gitの基本操作を使い、ネットワーク自動化変更を安全に共有し統合します。
scenario: An engineer must update a network automation repository for a branch rollout. The work needs a separate branch, a reviewable diff, a
  commit, and a safe way to share and integrate the result with a teammate's change.
sources:
- url: https://netascode.cisco.com/docs/labs/vxlan/reference/understanding-git
  title: A brief look at Git, Network as Code
  checked: 2026-12-19
  expect:
  - distributed version control system
  - changes can be merged together
- url: https://developer.cisco.com/docs/network-automation-delivery-model/cicd/
  title: CI/CD, Network Automation Delivery Model
  checked: 2026-12-19
  expect:
  - version control system
  - automated test and build system
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
origin: ai-draft
status: draft
---
:::brief シナリオ
エンジニアは、拠点展開に向けてネットワーク自動化リポジトリを更新します。作業用の独立ブランチ、レビュー可能なdiff、commit、同僚の変更と安全に共有して統合する方法が必要です。Git操作ごとの効果を説明できれば、未完了編集を承認済みデプロイと誤認しにくくなります。
:::

## 知っておくこと
### ローカルリポジトリとリモートの役割は異なる
`git clone` はリポジトリをローカル作業ディレクトリへ複製し、通常は `origin` というリモートを設定します。作業ディレクトリにはチェックアウトされたファイルがあります。ローカルリポジトリにはcommitとブランチ参照が保存されます。リモートはcommitを交換するために別の場所にあるリポジトリです。cloneしても、ファイル変更が自動で同期するわけではありません。

clone後に `git status` を実行すると、作業ツリー、ステージング領域、現在のcommit、設定されたupstreamブランチの関係が表示されます。ブランチ切り替えやファイル整理の前に確認します。未追跡、変更済み、ステージ済み、commit済みのどれかが分かります。clean statusは未commit変更がないことを示します。リモートと同期済み、レビュー合格済みという意味ではありません。

### 意図した変更をstage、確認、commitする
Gitでは、ファイル編集とcommit準備を分けます。`git add` は新規または変更済みの内容をstageします。追跡中のファイルなら、現在の内容を次のcommit対象にします。`git rm` は追跡ファイルの削除をstageし、作業ツリーからも削除します。`git rm --cached` は作業コピーをディスクに残したまま、Gitのインデックスから除外します。過去commitからファイルを消す操作ではありません。

stageすると、選んだ変更で焦点の絞られたcommitを作れます。`git diff` で未stage差分を、`git diff --cached` でstage済み差分を確認します。commitはstage済みスナップショットをローカル履歴に記録します。メッセージには変更理由を記します。commitしてもリモートへのpushや機器へのデプロイは自動で行われません。

commit前に生成物、認証情報、無関係な編集、予期しない削除を確認します。機密値をstageした場合、commit前にステージング領域から外し、露出済みならローテーションします。stageは選択機能であり、セキュリティ境界ではありません。後の整理commitで秘密を履歴から消せると考えてはいけません。

### ブランチで変更を分離し、mergeで統合する
`git switch -c` で新規ブランチを作り、切り替えます。ブランチ参照はcommitを指し、新しいcommitとともに進みます。直ちに他のブランチを変更せず作業できます。チケットや作業内容に関連する説明的な名前を使います。

統合するには、チームの手順に従い対象ブランチを更新して、レビュー済みの作業ブランチをmergeします。mergeは履歴をまとめ、merge commitを作る場合があります。変更行が重なるとGitは競合を示して停止することがあります。エンジニアは意図する結果を調べ、競合ファイルを編集し、解決内容をstageしてmergeを完了します。競合マーカーだけを消すと、構文は正しくても運用上誤った設定になり得ます。

Gitにはrebaseを使うワークフローもありますが、チームで決めた方法を使います。rebaseは作業commitを別の基点に再適用し、commit識別子を書き換えます。共有履歴を書き換えるときは、連携への影響を理解してください。試験では、ブランチが変更を分離し、mergeが統合し、競合は意図的に解決してからテストすることを理解します。

### pushとpullでリモートとcommitを交換する
`git push` はアクセス権とブランチ規則に従い、ローカルcommitをリモートブランチへ送ります。新しいローカルブランチでは初回push時にupstreamを設定することがあります。例は `git push -u origin feature/name` です。push成功はcommit共有を意味します。pull requestの承認やパイプラインによるデプロイを意味しません。

`git pull` はリモート変更をfetchし、設定された方式で現在のブランチに統合します。方式は通常mergeまたはrebaseです。実行前にリポジトリの方針を確認します。ローカル変更とリモート変更が競合したら、statusとdiffを確認し、競合を解決してテストします。fetchだけならリモート追跡参照が更新され、現在ブランチには統合されません。取り込む前に変更を確認したい場合に、この違いが役立ちます。

| 操作 | 主な効果 | 通常の確認 |
| --- | --- | --- |
| `clone` | リモート参照付きローカルコピーを作る | `git remote -v` と `git status` を確認する |
| `add` または `rm` | 次commitの内容や追跡ファイル削除を選ぶ | `git diff --cached` を確認する |
| `commit` | stage済み内容をローカル履歴に記録する | メッセージとcommit差分を読む |
| `push` | ローカルcommitをリモートブランチへ共有する | リモートブランチと状態を確認する |
| `pull` | リモートcommitを取得して現在ブランチに統合する | 統合方式、競合、テストを確認する |
| `branch` と `switch` | 作業の流れを作成、一覧表示、切り替える | ブランチ名と未commit変更を確認する |
| `merge` | 別ブランチの履歴を統合する | 競合を解決し、組み合わせた結果をテストする |
| `diff` | 作業ツリー、stage、commit、ブランチ間の差を表示する | 比較対象を明示してから確認する |

### diffは指定した比較を表示する
通常の `git diff` は作業ツリーとステージング領域を比較します。`git diff --cached` はstage済み内容と現在commitを比較します。`git diff main...feature/name` は、ブランチや意図する比較に応じて共通祖先以後の変更確認に使えます。diffはテキスト変更を表示しますが、ネットワークプレフィックスの有効性やサービス停止の許容可否は判断できません。ドメインレビューと自動検証を併用します。

## 実務での手順
エンジニアはcloneし、焦点を絞ったブランチを作り、編集前に状態を確認します。

```bash
git clone "$REPO_URL"
cd network-automation
git status
git switch -c change/branch-onboarding-validation
```

テンプレートとテストを編集したら、stage前に差分を確認し、stage対象も確認します。

```bash
git diff
git add templates/branch.yaml tests/test_branch.py
git diff --cached
git status --short
git commit -m "Validate branch onboarding data"
git push -u origin change/branch-onboarding-validation
```

エンジニアはチームのレビューリクエストを出し、必要な承認と検証を待ちます。同僚が対象ブランチを更新している場合、リポジトリ方針に従ってfetchまたはpullします。競合は片側の変更をすべて選ぶのではなく、望ましい設定に基づいて解決します。最終diffを確認し、統合後のブランチでテストします。承認済みデプロイ手順だけが、統合結果を機器へ適用します。

:::warning よくある誤り
- `clone` がファイルを継続同期すると考える。commitを明示的に交換する必要があるローカルコピーです。
- statusを見ずに `git add .` ですべてをstageする。生成物や秘密情報がcommitに入る場合があります。
- `git rm --cached` で履歴全体から削除できると考える。新しい改訂でインデックスを変えるだけです。
- `push` を承認やデプロイと混同する。リモートへのcommit共有です。
- mergeとrebaseの方針を知らずに `pull` する。チームの手順に従い、状態を確認します。
- 結果のネットワーク意図を検証せず、競合マーカーだけを消す。統合内容をレビューしてテストします。
:::

:::exam-lens 試験で確認すること
- ワークフローの段階に応じ、clone、add、remove、commit、push、pull、branch、merge、diffを選ぶ。
- 作業ツリー、ステージング領域、ローカルcommit、リモートブランチを区別する。
- 競合に手動解決と後続検証が必要な理由を説明する。
- Git操作は変更を整理するが、本番承認や機器デプロイを自動では行わないと理解する。
:::

:::predict エンジニアは拠点オンボーディング用テンプレートとテストをstageしました。一方、`git status` には無関係な生成レポートも表示され、同僚は対象ブランチへ変更をpush済みです。レビュー範囲と統合を適切に保つ手順は何ですか？
stage済みdiffとstatusを確認し、意図したファイルだけをcommitします。その後、リポジトリ方針に従ってfetchし、同僚の変更を統合します。競合があれば、統合後に意図する設定に基づいて解決し、最終diffをレビューして必要なチェックを実行してから統合を依頼します。push成功が意味するのはcommitの共有だけです。
:::

## まとめ
- cloneはローカルコピーを作り、ブランチは作業の流れを分けます。
- addとremoveは内容をstageし、diffは未stageまたはstage済み変更を確認します。
- commitはstage済み内容をローカルに記録し、pushはリモートへ共有します。
- pullは設定方針に従ってリモート作業を取得し統合します。
- merge競合は意図を確認して解決し、デプロイ前にレビューとテストを行います。
