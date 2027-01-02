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
  - url: https://docs.gitlab.com/ci/jobs/job_artifacts/
    title: "Job artifacts (GitLab Docs)"
    checked: 2027-01-02
    expect:
      - "report artifacts (for example, junit test results) are not included in the artifacts archive downloaded by job name and branch."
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

コード統合は接続点も覆います。各自のテストに通る 2 ブランチでも、組み合わせると衝突し得ます。パイプラインはブランチ単体でなくマージ結果をビルドすべきです。GitHub と GitLab では、プル リクエストやマージ リクエストが開いたとき、更新されたときに起きます。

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

2 つのスニペットは違う構文で同じ考えを記述します。トリガーがパイプラインを始め、ステージが作業を順序付け、各ジョブは依存関係を宣言しない限り新しい環境で動きます。ビルド ジョブは願いではなく、宣言した依存関係でテスト ジョブを待ちます。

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

可視性は唯一の統制ではありません。パイプラインに与えるアクセス トークンは、通常そのジョブのリポジトリへのプッシュだけに限定され、短命です。コミット ID に結び付いた不変のタグはデプロイが特定のビルドを指せるようにし、latest のような動くタグはテストとデプロイの間に別のイメージを指せます。パブリック リポジトリは公開した層をすべて見せるので、イメージに焼き込まれたシークレットは内部の誤りではなく公開の開示です。

:::exam-lens パイプラインの部品とその名前

目標 5.2 は、ワークフロー定義と実行するもの、成果物とパッケージを切り分けます。ワークフロー ファイルはトリガー、ジョブ、ステップを宣言し、ランナーが実行します。成果物はジョブが保つあらゆる出力で、コンテナー イメージ、仮想マシン イメージ、テスト レポートを含みます。パッケージは RPM、Debian、ZIP、tar のような定義された形式のインストール可能な束です。よくある誤りは、すべての出力をパッケージと呼ぶこと、パイプラインにはセルフホストのランナーが要ると答えることです。GitHub Actions ではホスト型ランナーが既定で、セルフホストはプライベート ネットワークや特殊なハードウェア向けの選択肢です。もう 1 つの誤りは、資格情報をシークレット ストアではなくワークフロー ファイルに保存することです。

:::
