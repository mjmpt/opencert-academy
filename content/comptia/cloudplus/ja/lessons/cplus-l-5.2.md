---
id: cplus-l-5.2
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-5.2]
lang: ja
title: "コミットから成果物とパッケージまでの CI/CD パイプライン"
summary: "パイプラインがコミットをテスト済みの成果物とパッケージに変える流れ、ジョブとランナーの位置、パブリックとプライベートのリポジトリが結果を取得できる人をどう変えるかを示します。"
origin: ai-draft
sources:
  - url: https://docs.github.com/en/actions/get-started/understanding-github-actions
    title: "Understanding GitHub Actions (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "jobs a job is a set of steps in a workflow that is executed on the same runner ."
      - "github provides linux, windows, and macos virtual machines to run your workflows, or you can host your own self-hosted runners in your own data center or cloud infrastructure."
  - url: https://docs.gitlab.com/ci/
    title: "GitLab CI/CD (GitLab Docs)"
    checked: 2027-01-02
    expect:
      - "the .gitlab-ci.yml file defines the stages, jobs, and scripts that make up your ci/cd pipeline, including variables, job dependencies, and when and how each job runs."
      - "a runner then executes the pipeline's jobs."
  - url: https://docs.gitlab.com/ci/pipelines/merge_request_pipelines/
    title: "Merge request pipelines (GitLab Docs)"
    checked: 2027-01-02
    expect:
      - "run on the contents of the source branch only"
      - "tests the result of merging the source and target branches together"
  - url: https://docs.github.com/en/actions/using-workflows/storing-workflow-data-as-artifacts
    title: "Store and share data with workflow artifacts (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "passing data between jobs in a workflow"
      - "upload-artifact and download-artifact actions"
  - url: https://docs.gitlab.com/ci/jobs/job_artifacts/
    title: "Job artifacts (GitLab Docs)"
    checked: 2027-01-02
    expect:
      - "report artifacts (for example, junit test results) are not included in the artifacts archive downloaded by job name and branch."
  - url: https://docs.github.com/en/actions/security-for-github-actions/security-guides/automatic-token-authentication
    title: "Use GITHUB_TOKEN for authentication in workflows (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "permissions:"
      - "contents: read"
  - url: https://docs.gitlab.com/ci/variables/
    title: "CI/CD variables (GitLab Docs)"
    checked: 2027-01-02
    expect:
      - "code pushed to the .gitlab-ci.yml file could compromise your variables."
      - "connect with an external secrets management provider"
  - url: https://www.debian.org/doc/manuals/debian-faq/pkg-basics.en.html
    title: "Package management basics (Debian)"
    checked: 2027-01-02
    expect:
      - "if you do a default debian installation all the packages of priority standard or higher will be installed in your system."
      - "debian provides a mechanism so that, if more than one package which provide the same virtual package is installed on a system, then system administrators can set one as the preferred package."
  - url: https://rpm.org/
    title: "RPM Package Manager (rpm.org)"
    checked: 2027-01-02
    expect:
      - "changes to rpm version semantics and release cycle (may 11 2026) the major version number has always meant the rpm package format it produces, but the minor and micro versions have been less clear, to say the least."
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Skylark Tickets のリリース監査

Skylark Tickets はチケット販売アプリを開発者のノート PC から出荷しています。ビルド スクリプトは wiki にあり、直近 3 回のリリースは手でコンパイルされ、前の土曜に動いた版の唯一のコピーは誰かのダウンロード フォルダーの tar ファイルです。顧客が請求書エクスポートの不具合を報告しても、どのコミットが動いているビルドを作ったか、自信を持って作り直せるかを誰も言えません。CTO はプラットフォーム チームに 1 四半期を与え、すべてのリリースを、コミットごとに名前の付いた成果物をビルド、テスト、公開するパイプラインへ移します。

:::

## 継続的インテグレーションは各プッシュをビルドとテストに変える

継続的インテグレーションは、小さな変更を頻繁にマージし、自動システムにきれいなマシンで 1 つずつ検証させる習慣です。パイプラインはコミットをチェックアウトし、依存関係を入れ、コンパイルし、テストを実行して結果を報告します。赤なら作者はマージ前にブランチを直します。価値はタイミングです。金曜のリリースで表面化する統合の問題が、プッシュから数分で表面化します。

自動化がループを頼れるものにします。1 台のノート PC でだけ動くビルドには隠れた入力があります。ツールの版、環境変数、前の実験の残りファイルです。ランナーは既知のイメージから始まるので、隠れた入力はパイプライン定義に宣言します。その宣言がドキュメントにもなります。次のエンジニアはランナーと同じファイルを読むからです。

## マージ対象になるコミットを確認する

ソース ブランチへのプッシュで起動したパイプラインは、そのブランチのコミットを確認します。これは早いフィードバックとして役立ちますが、ターゲット ブランチの変更後も通ることを証明しません。GitLab は違いを明示しています。マージ リクエスト パイプラインはソース ブランチの内容で動き、ターゲット ブランチの内容を無視します。一方、merged results pipeline はソースとターゲットを一時的にマージした結果をテストします。後者は設定で有効にする選択肢であり、すべてのマージ リクエスト パイプラインが自動でそうなるわけではありません。GitHub Actions は pull request イベントでワークフローを実行できますが、トリガーだけではチェック対象のコミットやマージ結果は決まりません。緑の結果をマージ候補の証拠として扱う前に、イベントとチェックアウトされた ref を確認します。

それぞれのテストに通った 2 つのブランチでも、結合時に衝突することがあります。ターゲット ブランチの変更が、ソース ブランチの前提を無効にすることもあります。プラットフォームとプロジェクト設定が対応していれば、マージ結果のチェックを選び、そのステータスが現在の候補に対応することを確かめます。ソース ブランチの実行は早いフィードバックとして残しますが、マージ結果をテストしたものとは説明しません。

## ジョブ、ランナー、定義の場所

パイプライン定義はリポジトリ内のファイルです。GitHub Actions では、ファイルは workflows フォルダーにあり、トリガー、ジョブ、ステップを宣言します。各ジョブは同じランナーで動くステップの集合です。ランナーは GitHub がホストする Linux、Windows、macOS の仮想マシンか、プライベート ネットワーク内のセルフホスト マシンです。GitLab ではルートの単一ファイルが、ステージ、ジョブ、各ジョブのスクリプトを、変数とジョブ間の依存関係とともに宣言し、ランナーがジョブを実行します。

```yaml
name: build
on:
  push:
    branches: [main]
  pull_request:
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make test
  build:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make build
```

```yaml
stages: [test, build]
test:
  stage: test
  script:
    - make test
build:
  stage: build
  script:
    - make build
  artifacts:
    paths:
      - dist/
```

2 つのスニペットは違う構文で同じ考えを記述します。トリガーがパイプラインを始め、ステージやジョブ依存関係が順序を制御します。`needs: test` のような依存関係は `build` が `test` を待つようにしますが、両方のジョブが同じランナーやファイル システムを使う意味ではありません。GitHub-hosted job は通常それぞれ別のランナー インスタンスで動きます。ジョブ間でファイルを渡すには、生成側のジョブで成果物としてアップロードし、受け取り側のジョブでダウンロードします。GitLab では生成ジョブに `artifacts:paths` を宣言し、利用側のジョブに依存関係または `needs` を設定して成果物を利用できるようにします。パスと生成元を明記します。単に後で実行されるジョブが、前のジョブの作業領域を使えるとは限りません。

ホスト型ランナーが既定なのは、保守が要らないからです。セルフホストは、ジョブがプライベート ネットワークの経路、ライセンスのあるツール、ホストを超えるメモリを要するときに意味を持ちます。代償は運用です。チームがパッチを当て、規模を変え、守るマシンになり、侵害されればネットワークが許すものに届きます。

## デプロイをゲートするステージ

ほとんどのパイプラインは同じ順序に従い、名前はツールで変わります。lint やフォーマットのステージはスタイルの失敗を安く捕まえます。単体テストは部品ごとに速いテストを走らせます。統合のステージは依存関係を起動して部品をまとめて試します。セキュリティのステージは依存関係をスキャンし、コミットされたシークレットを検査し、スキャンできるようイメージをビルドします。パッケージのステージはインストール可能な形式を作ります。公開のステージは成果物をリポジトリへプッシュします。デプロイのステージは成果物を環境へ渡し、多くはその前に手動の承認があります。

各ステージは、所見を許容できる理由を文書化していない限り、警告ではなくパイプラインを失敗させるべきです。報告して続けるスキャンは無視を教えます。緑になるまで再試行するテストは、リリース中に落ちる不安定なテストを隠します。

## 成果物は出力、パッケージはインストール可能な形式

成果物は、ジョブの後に保つあらゆるファイルです。コンパイル済みバイナリ、コンテナー イメージ、仮想マシン イメージ、テスト レポート、アーカイブです。後のステージは作り直さずにダウンロードし、テストしたものがデプロイされるものだとパイプラインが保証します。パッケージはより具体的な出力で、パッケージ マネージャーが対象システムにインストールできる定義済みの束です。

| 出力 | 中身 | 使われ方 | 作るステージ |
|---|---|---|---|
| コンテナー イメージ | アプリケーション ファイルとランタイム層 | コンテナー ランタイムまたはオーケストレーター | テスト後のビルド ステージ |
| 仮想マシン イメージ | OS とアプリケーションを含む起動可能なディスク | ハイパーバイザーまたはクラウドの計算 | イメージ ビルド ステージ |
| RPM パッケージ | rpm 系 OS 向けのファイルとメタデータ | 対象ホストのパッケージ マネージャー | パッケージ ステージ |
| Debian パッケージ | dpkg 系 OS 向けのファイルと制御メタデータ | 対象ホストのパッケージ マネージャー | パッケージ ステージ |
| tar または ZIP アーカイブ | ディレクトリ ツリー、多くはソースかバイナリ | スクリプトやインストーラーが展開 | アーカイブのステップ |
| フラット ファイル | 1 つの設定ファイルかデータ ファイル | デプロイ ジョブが所定の場所へコピー | エクスポートのステップ |

パッケージ マネージャーは独自の規則を持ち、公開するパイプラインはそれを引き継ぎます。Debian 系 OS では既定のインストールが優先度 standard 以上のパッケージを取り込み、管理者は同じ仮想パッケージを提供する複数から 1 つを優先に指定できます。RPM 側では、プロジェクトのニュース ページが、rpm のメジャー バージョンは常にそれが作る形式を意味してきたと記しています。成果物を作った rpm の版は、その横に記録する価値があります。パッケージを作るチームは、ビルド ランナーだけでなく対象ディストリビューションごとのきれいなホストでインストールを試すべきです。

成果物はストレージも使います。Skylark の CI パイプラインは 1 日に約 24 回ビルドし、各ビルドが 420 MB のイメージと 90 MB のアーカイブを保つので、1 日で 24 かける 510 MB です。

```text
daily_artifact_mb = builds_per_day x (image_mb + archive_mb)
                  = 24 x (420 + 90)
                  = 24 x 510
                  = 12,240 MB  (about 12.2 GB per day)

retention_30_days = 12,240 x 30
                  = 367,200 MB  (about 367 GB)
```

その計算が、保持の設定を設計に入れる理由です。支えるリリースを再デプロイできるだけ成果物を保ち、残りを期限切れにし、テスト レポートは短命に保ちます。JUnit の結果のようなレポート成果物はテスト ビュー用に保存されることが多く、ジョブ名とブランチでダウンロードするアーカイブには含まれません。ダウンロードした束に XML ファイルがない理由を尋ねられたときに役立ちます。

## パブリックとプライベートのリポジトリ

成果物とパッケージを保つレジストリには可視性の設定があり、誰が取得できるかを決めます。パブリック リポジトリは誰でも読め、オープンソース プロジェクトと基本イメージに向きます。プライベート リポジトリは資格情報を要求し、内部のビルドや顧客データ、独自コードを含むものに向きます。

可視性だけが統制ではありません。ワークフローのトークンにはジョブが必要とする権限だけを与え、資格情報はワークフロー ファイルではなく保護されたシークレットか外部のシークレット ストアに置きます。GitHub Actions ではトークン権限を明示できます。GitLab は `.gitlab-ci.yml` の変更で変数が漏れる可能性を警告し、外部シークレット プロバイダーを案内しています。資格情報の有効期間と範囲はプロバイダーと設定によって異なるため、短命または狭い範囲だと決めつけず確認します。不変のタグをコミット ID に結び付ければ、デプロイが特定のビルドを曖昧さなく参照できます。一方、latest のような可変タグはテストとデプロイの間に別のイメージを指すことがあります。パブリック リポジトリでは公開した層がすべて見えるため、イメージに埋め込まれたシークレットは内部の誤りではなく公開情報の漏えいです。

```oca-lab
{
  "id": "cplus-l-5.2-pipeline-check",
  "type": "branch",
  "title": "パイプラインの証拠を追う",
  "prompt": "表示されたパイプライン結果をたどり、それぞれが何を証明し、何を証明しないかを確認します。",
  "trademark": "公開製品ドキュメントに基づく GitHub Actions と GitLab CI/CD の例題です。OpenCert Academy は各ベンダーから独立しています。",
  "start": "source",
  "nodes": {
    "source": {
      "prompt": "ソース ブランチのパイプラインは緑です。その実行後にターゲット ブランチが変更されました。マージを承認する前に、どの証拠を確認しますか？",
      "choices": [
        {
          "label": "両ブランチが別々に合格したので、結合後のリビジョンを確認せずにソース ブランチの結果を証明として扱う。",
          "verdict": "avoid",
          "outcome": "それぞれの実行では、結合された候補はテストされていません。",
          "explain": "各コミットが単独で通っても、組み合わせが通るとは限りません。"
        },
        {
          "label": "現在のマージ結果パイプラインが、ソースと変更後のターゲットを合わせてテストしたか確認する。",
          "verdict": "best",
          "outcome": "現在のマージ候補に対する証拠を確認しています。",
          "explain": "ソース ブランチの結果だけでは、その後のターゲット ブランチの変更は含まれません。",
          "next": "result"
        },
        {
          "label": "最終ステータスが分かる前でも、プル リクエストが開いてパイプラインが始まったので承認する。",
          "verdict": "avoid",
          "outcome": "開始された実行は、現在の候補を確認した成功済みチェックではありません。",
          "explain": "最終ステータスと、実行が評価したリビジョンの両方を確認します。"
        }
      ]
    },
    "result": {
      "prompt": "プロジェクトは GitLab を使っています。緑のマージ リクエスト パイプラインはソース ブランチの内容だけで動きました。何が確認できましたか？",
      "choices": [
        {
          "label": "チェックが緑なので、デプロイ ジョブが動いていなくても本番へのデプロイが成功したことです。",
          "verdict": "avoid",
          "outcome": "テスト パイプラインの成功は、デプロイが実行または成功した証拠ではありません。",
          "explain": "ビルド、テスト、公開、デプロイはそれぞれ異なるパイプライン作業です。"
        },
        {
          "label": "マージ リクエストに属するため、パイプラインの種類に関係なくターゲット ブランチも含まれたことです。",
          "verdict": "avoid",
          "outcome": "テスト対象はマージ リクエストという表示ではなく、パイプラインの種類で決まります。",
          "explain": "ソース ブランチのマージ リクエスト パイプラインはターゲット ブランチの内容を無視します。"
        },
        {
          "label": "このソース ブランチのリビジョンが設定されたジョブに通ったことです。ソースとターゲットのマージ結果が通ったことではありません。",
          "verdict": "best",
          "outcome": "結論を、実際にパイプラインが実行したリビジョンに限定しています。",
          "explain": "一時的なマージ結果をテストするには、別途 merged results pipeline を設定します。",
          "next": "handoff"
        }
      ]
    },
    "handoff": {
      "prompt": "テスト ジョブが `dist/app.tar` を作ります。後続の build ジョブには `needs: test` があり、別のランナーで動きます。ファイルをどう渡しますか？",
      "choices": [
        {
          "label": "テスト ジョブで `dist/app.tar` を成果物としてアップロードし、後続ジョブがそれをダウンロードするよう設定する。",
          "verdict": "best",
          "outcome": "必要なファイル転送が明示され、パイプライン定義で確認できます。",
          "explain": "ジョブの順序制御は、ランナーのローカル作業領域を転送しません。"
        },
        {
          "label": "`needs: test` があるので、後続ジョブは先行ジョブの後に動き、別ランナーでも同じ作業領域を読めると考える。",
          "verdict": "avoid",
          "outcome": "依存関係はジョブの順序を制御しますが、ランナーの作業領域を共有しません。",
          "explain": "成果物のパスと生成元のジョブを宣言します。"
        },
        {
          "label": "後続ジョブで同じ名前のファイルを作り直し、内容の一致を確かめずにテスト済みと呼ぶ。",
          "verdict": "avoid",
          "outcome": "2 回目の出力は、先にテストしたファイルと異なる場合があります。",
          "explain": "デプロイで同じ成果物を使う必要があるなら、テスト済みの出力を転送します。"
        }
      ]
    }
  }
}
```

:::exam-lens パイプラインの部品とその名前

目標 5.2 は、ワークフロー定義と実行するもの、成果物とパッケージを切り分けます。ワークフロー ファイルはトリガー、ジョブ、ステップを宣言し、ランナーが実行します。成果物はジョブが保つあらゆる出力で、コンテナー イメージ、仮想マシン イメージ、テスト レポートを含みます。パッケージは RPM、Debian、ZIP、tar のような定義された形式のインストール可能な束です。よくある誤りは、すべての出力をパッケージと呼ぶこと、パイプラインにはセルフホストのランナーが要ると答えることです。GitHub Actions ではホスト型ランナーが既定で、セルフホストはプライベート ネットワークや特殊なハードウェア向けの選択肢です。もう 1 つの誤りは、資格情報をシークレット ストアではなくワークフロー ファイルに保存することです。

:::
