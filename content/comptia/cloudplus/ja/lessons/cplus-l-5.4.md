---
id: cplus-l-5.4
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-5.4]
lang: ja
title: "各 DevOps ツールが何のためのものか"
summary: "Ansible、Docker、ELK スタック、Git、GitHub Actions、Grafana、Jenkins、Kubernetes、Terraform を、果たす役割と残す出力に対応付けます。"
origin: ai-draft
sources:
  - url: https://docs.ansible.com/ansible/latest/getting_started/introduction.html
    title: "Ansible introduction (Ansible)"
    checked: 2027-01-02
    expect:
      - "idempotence and predictability when the system is in the state your playbook describes, ansible does not change anything, even if the playbook runs multiple times."
      - "you declare the desired state of a local or remote system in your playbook."
  - url: https://docs.opensearch.org/latest/
    title: "OpenSearch documentation (OpenSearch)"
    checked: 2027-01-02
    expect:
      - "documentation → opensearch dashboards explore and visualize your data using interactive dashboards."
      - "get started opensearch and opensearch dashboards all documentation build your opensearch solution using core tooling and visualizations."
  - url: https://developer.hashicorp.com/terraform/docs
    title: "Terraform documentation (HashiCorp)"
    checked: 2027-01-02
    expect:
      - "terraform cli use the terraform cli to manage configuration, plugins, infrastructure, and state."
      - "use cases popular use cases and related documentation you can use to create terraform configurations and workflows."
  - url: https://www.jenkins.io/doc/
    title: "Jenkins documentation (Jenkins)"
    checked: 2027-01-02
    expect:
      - "jenkins is a highly extensible product whose functionality can be extended through the installation of plugins."
  - url: https://git-scm.com/book/en/v2/Getting-Started-What-is-Git%3F
    title: "What is Git (Git SCM)"
    checked: 2027-01-02
    expect:
      - "a series of snapshots of a miniature filesystem"
  - url: https://docs.github.com/en/actions/get-started/understand-github-actions
    title: "Understanding GitHub Actions (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "continuous integration and continuous delivery (ci/cd) platform"
      - "a workflow is a configurable automated process"
  - url: https://docs.docker.com/learn/content/what-is-a-container/
    title: "What is a container? (Docker Docs)"
    checked: 2027-01-02
    expect:
      - "a container is an ordinary process on your computer"
      - "a registry, a repository, and a tag"
  - url: https://kubernetes.io/docs/concepts/overview/what-is-kubernetes/
    title: "Overview (Kubernetes)"
    checked: 2027-01-02
    expect:
      - "platform for managing containerized workloads and services"
      - "takes care of scaling and failover"
  - url: https://grafana.com/docs/grafana/latest/introduction/
    title: "About Grafana (Grafana)"
    checked: 2027-01-02
    expect:
      - "query, visualize, alert on, and explore your metrics, logs, and traces"
      - "wherever they are stored"
review:
  expert: { by: "Hermes Japanese translation AI", date: "2027-01-02" }
  second: { by: "Hermes Japanese editorial AI", date: "2027-01-02" }
status: published
---

:::brief Harlan 水道局のツール引き継ぎ

Harlan 水道局は、表計算の 9 つのツールで顧客請求ポータルを動かしています。Git、Jenkins、Ansible、Terraform、Docker、Kubernetes、ELK スタック、Grafana、そして小さな 1 サービス用の GitHub Actions による CI/CD です。去るプラットフォーム責任者は 2 週間で退職します。着任するマネージャーは各行に同じ質問をします。このツールは何を決め、何を変え、外すと何が壊れるのか。9 つのうち 3 つは誰も答えられません。引き継ぎ文書は、最終日までにすべてのツールを担う役割へ対応付けます。

:::

## バージョン管理と自動化サーバー: Git と Jenkins

Git は何が変わったかの記録です。スナップショットを親へのポインター、作者、メッセージ、時刻とともに保存し、ブランチは主線を離れて作業するポインターです。Git が請求アプリのソース、パイプライン定義、他のツールが読む設定ファイルを持ちます。Git を外すとポータルは止まりませんが、履歴とレビューの記録が消え、他のツールの前提が崩れます。

Jenkins は自動化サーバーです。コードをチェックアウトし、ビルドし、テストし、結果を公開するパイプライン ジョブを動かします。プラグイン システムで機能を拡張できますが、導入したプラグインごとに保守と更新の対象が増えます。その柔軟性や既存の統合が、Jenkins を自分たちで運用する負担に見合うかをチームが判断します。

GitHub Actions は、リポジトリのワークフローを自動化する CI/CD プラットフォームです。ワークフローは YAML で定義し、プッシュやプル リクエストなどのイベント、スケジュール、手動実行で動かせます。ジョブは GitHub ホストまたはセルフホストのランナーで動きます。Jenkins と同じビルドやテスト作業を担えますが、単に Jenkins をホスト型にしたものではありません。水道局の例のように、データセンターの従来パイプラインに Jenkins、新しいサービスに GitHub Actions を併用できます。

## Ansible による構成管理

Ansible は既にあるマシンを構成します。プレイブックはホストのあるべき姿を述べ、Ansible はタスクでホストをその状態に近づけます。定期実行を安全にする性質が冪等性です。ホストが既に一致していれば、Ansible は 2 回目の実行でも何も変えません。

```yaml
- name: Ensure billing agent is running
  hosts: billing_servers
  tasks:
    - name: Install the agent package
      ansible.builtin.package:
        name: billing-agent
        state: present
    - name: Start and enable the service
      ansible.builtin.service:
        name: billing-agent
        state: started
        enabled: true
```

プレイブックはコマンドの並びではなく状態の宣言です。最初のタスクはパッケージがあるべきだと述べ、既にあれば何も起きません。2 番目はサービスが動き、起動時に有効であるべきだと述べます。Ansible は、OS の設定、パッケージ、サービスの状態、ユーザー、既存ホスト上のファイルに適し、別のツールが作った VM やクラウド インスタンスも扱えます。

## Terraform によるコードとしてのインフラ

Terraform はインフラそのものを作り、変えます。設定ファイルがリソースを記述し、Terraform CLI が設定、プラグイン、インフラ、状態を管理し、状態ファイルが宣言した各リソースをプロバイダー内の実物に結び付けます。その結び付きで、Terraform は設定と現実を比べ、適用前に計画を示せます。

```hcl
resource "aws_vpc" "billing" {
  cidr_block = "10.40.0.0/16"
}

resource "aws_subnet" "private" {
  vpc_id     = aws_vpc.billing.id
  cidr_block = "10.40.10.0/24"
}
```

役割分担が要点です。Terraform はネットワーク、サブネット、データベースがあると決め、その ID を状態に記録します。Ansible はサーバーができた後に中で何が動くかを決めます。Ansible でクラウドのネットワークを作るチームは状態の追跡を作り直し、Terraform でサーバー内のパッケージ版を管理するチームはリソース モデルと戦います。

## コンテナーとオーケストレーション: Docker と Kubernetes

Docker はアプリケーションを依存関係とともにイメージへ包み、コンテナーとして動かします。Dockerfile がビルドを記述し、レジストリがイメージを保存し、コンテナーは 1 つのイメージの動いている実例です。水道局にとって、請求アプリのイメージはビルド パイプラインからテスト環境、本番へ移る単位です。

Kubernetes はコンテナーを VM や物理マシンのクラスター全体で動かします。コンテナーをノードへ配置し、失敗したら再起動し、安定した名前のサービスで公開し、新版を段階的に出します。インターフェースは宣言的です。操作者は望むオブジェクトを API に書き、クラスターがそれに合わせます。Docker は 1 ホストの 1 コンテナーをビルドし動かすのに優れます。Kubernetes は、コンテナーが多く、ホストが多く、失敗したものを人が見ていなくても置き換える必要がある場合に答えます。

## ログ、メトリクス、ダッシュボード: ELK スタックと Grafana

可観測性のログ側がこのスタックです。Elasticsearch はログ レコードを保存し索引付けして検索できるようにし、Logstash は取り込みの途中で集めて解析し、Kibana がダッシュボードを描きます。OpenSearch と OpenSearch Dashboards は多くの環境で同じ役割を果たし、ドキュメントはデータを探索し可視化するダッシュボードと検索の解を作るツールを説明します。水道局にとって、このスタックは 1 つのリクエストに関する問いに答えます。どのエラーが、どのホストで、何時に出たかです。

Grafana はメトリクスや他の時系列のダッシュボード層です。データ ソースに問い合わせ、パネル、アラート、共有ビューを描きます。メトリクス自体は保存しないので、保持と収集はデータを持つ側に属します。この区別は障害で重要です。ダッシュボードは 14:05 にエラー率が上がったと示し、ログ スタックは理由を説明するメッセージを示します。

## ツールを担う役割へ対応付ける

| ツール | 分類 | 担う役割 | 出力 |
|---|---|---|
| Git | バージョン管理 | コードと設定のスナップショット、ブランチ、履歴を記録 | リポジトリの履歴 |
| GitHub Actions | CI/CD プラットフォーム | 設定したリポジトリ イベント、スケジュール、または手動実行で、ホストまたはセルフホストのランナーがワークフローを実行 | ビルドとテストの結果 |
| Jenkins | 自動化サーバー | 統合用のプラグインとともにパイプライン ジョブを実行 | ビルドとテストの結果 |
| Ansible | 構成管理 | 宣言した状態を既存のホストへ適用 | 構成されたホスト |
| Terraform | コードとしてのインフラ | 設定ファイルからクラウドとオンプレのリソースを作り変える | 管理されたインフラと状態 |
| Docker | コンテナーのビルドと実行 | アプリケーションのイメージを依存関係とともにビルドし実行 | コンテナー イメージ |
| Kubernetes | オーケストレーション | クラスター全体でコンテナーを配置し規模を変える | 動いているワークロード |
| ELK スタック | ログの保存と検索 | ログを集め、保存し、検索し、表示 | 検索できるログ索引 |
| Grafana | 可視化 | データ ソースに問い合わせ、ダッシュボードとアラートを描く | ダッシュボード |

短い判断規則が表を役立つものに保ちます。ツールが何を変えるかを尋ねます。Terraform はインフラを変え、Ansible はホストを変え、Docker はイメージをビルドし、Kubernetes はワークロードを動かし、Jenkins と GitHub Actions は CI/CD のパイプライン ジョブを動かし、ELK スタックはログを保存し検索し、Grafana は別の場所のデータから絵を描きます。Git はそのすべてを記録します。

:::exam-lens 各ツールの背後にある役割を名付ける

目標 5.4 は、製品の標語ではなく、各ツールの役割を名付けられるかを試します。ツールが何を変えるかを尋ねます。Terraform は設定ファイルからインフラを作り変え、実物のリソースを結び付ける状態を持ちます。Ansible は既存のホストへ宣言した状態を適用し、一致していれば何も変えません。Jenkins と GitHub Actions は CI/CD のパイプライン ジョブを動かします。Jenkins はプラグインで拡張し、GitHub Actions はホストまたはセルフホストのランナーでワークフローを定義します。Docker はイメージをビルドし実行し、Kubernetes はコンテナーを配置し、ELK スタックはログを保存し検索し、Grafana はデータ ソースからダッシュボードを描きます。よくある誤りは Terraform と Ansible を取り違えること、Grafana が表示するメトリクスを保存すると答えることです。

:::
