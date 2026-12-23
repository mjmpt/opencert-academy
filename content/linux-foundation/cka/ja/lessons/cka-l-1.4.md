---
id: cka-l-1.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.4]
lang: ja
title: "クラスタコンポーネント向け Helm リリース管理"
summary: "Helm を使い、チャートとしてパッケージ化されたクラスタコンポーネントのインストール、設定、アップグレード、ロールバックを行います。"
origin: ai-draft
sources:
  - url: https://helm.sh/docs/intro/using_helm/
    title: "Using Helm (Helm)"
    checked: 2026-12-23
    expect: ["To install a new package, use the helm install command"]
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-23
    expect: ["Create a Deployment to rollout a ReplicaSet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 変更チケット: Helm を使った監視リリースのデプロイと復旧
プラットフォームチームは、開発、ステージング、本番クラスタへ一貫して node exporter とメトリクススタックを展開する必要があります。生の YAML マニフェストを手作業で環境間にコピーした結果、リソース制限の不一致やスクレイプアノテーション漏れがすでに発生しています。チャートリポジトリの登録、導入前のレンダリング確認、バージョンを固定した `monitoring` へのリリース導入、環境別 values ファイルによるアップグレード、そして誤設定発生時の迅速なロールバックを検証してください。
:::

## Chart、Values、および Release

Helm は Kubernetes 向けのパッケージマネージャーです。**chart** はパラメータ化された YAML テンプレート(`templates/`)、メタデータ(`Chart.yaml`)、既定設定(`values.yaml`)をまとめたバージョン付きパッケージです。**release** は特定 Namespace にデプロイされた chart の稼働インスタンスです。リリース名が一意(または別 Namespace)であれば、同じ chart を 1 つのクラスタに複数回インストールできます。

values により、環境差分を上流 chart のロジックから分離できます。レプリカ数、イメージタグ、Service タイプを変えるために chart をフォークするのではなく、環境ごとの小さな YAML 上書きファイル(`values-dev.yaml`、`values-staging.yaml`、`values-prod.yaml`)をバージョン管理し、`-f` で渡します。一時テストには `--set key=value` が便利です。複数の `-f` を渡した場合は後のファイルが優先され、`--set` が最優先されます。

既定では Helm はリリースメタデータとリビジョン履歴を圧縮 Secret(`sh.helm.release.v1.<release>.v<revision>`)として対象 Namespace に保存します。このクラスタ側の記録により、アップグレード差分の追跡、リリース配下全オブジェクトの削除、そして元の chart アーカイブなしでの過去リビジョンへのロールバックが可能になります。

## リポジトリ衛生管理と導入前レンダリング

サードパーティ chart を導入する前に、リポジトリを登録してローカルインデックスを更新し、`--version` で chart バージョンを明示的に固定します。バージョン未指定の参照は自動パイプライン実行時に新しい chart を取り込み、破壊的テンプレート変更や想定外の CRD 更新を招くことがあります。

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update
helm search repo prometheus-community/prometheus-node-exporter --versions | head -10
helm template node-exporter prometheus-community/prometheus-node-exporter \
  --version 4.49.0 \
  -n monitoring \
  -f values-prod.yaml | head -60
```

`helm template` は API サーバーに接続せずにローカルで chart をレンダリングし、最終的な Kubernetes YAML を標準出力へ表示します。クラスタへオブジェクトを作成する前に、Namespace、イメージタグ、RBAC 権限、リソース制限を必ず確認してください。Helm は `-n <namespace>` を省略すると現在の kubectl context の `default` Namespace に導入します。新規 Namespace に展開する場合は `-n monitoring --create-namespace` を併用します。

| コマンド | クラスタ接続 | 主な用途 |
|---|---|---|
| `helm repo add` / `update` | なし | チャートリポジトリの登録とローカルインデックス更新 |
| `helm template` | なし | 確認用に最終 YAML をローカルレンダリング |
| `helm install --dry-run` | サーバー検証 | 永続化せずにスキーマと API 互換性を検証 |
| `helm upgrade --install` | あり | 未導入なら新規作成、既存ならアップグレード |
| `helm history` | 読み取り専用 | リビジョン、状態、チャートバージョン、説明の確認 |
| `helm rollback` | あり | 過去リビジョンを新リビジョンとして再適用 |

:::warning Git 管理の values ファイルに平文シークレットを書かない
values ファイルはレビューと再現性のためソース管理しますが、Git 履歴には平文の認証情報が永続的に残ります。機密情報は外部シークレットコントローラーや KMS 連携ツールで注入するか、事前作成した Kubernetes Secret を `existingSecret` などで名前参照してください。
:::

## アップグレード、リビジョン履歴、およびロールバック

`helm install`、`helm upgrade`、`helm rollback` のたびに、単調増加する新しいリビジョン番号が発行されます。アップグレード成功時は新リビジョンが `deployed`、前リビジョンが `superseded` になります。失敗した場合はそのリビジョンが `failed` と記録され、直前の正常リビジョンが履歴に保持されます。

重要な点として、`helm rollback <release> <revision>` は履歴を消去**しません**。壊れたリビジョン 2 から正常なリビジョン 1 へ戻すと、リビジョン 1 と同じマニフェストを持つ**リビジョン 3**が新規追加されます。これにより完全な監査履歴が保たれます。`--timeout` 内に準備完了にならない場合へ備えて自動切り戻ししたいときは `--atomic` を指定します。

```oca-lab
{
  "id": "cka-l-1-4-helm-rollback",
  "type": "terminal",
  "title": "失敗した Helm リリースを確認してロールバックする",
  "prompt": "monitoring Namespace の Helm リリースを一覧表示し、node-exporter のリビジョン履歴を確認し、リビジョン 1 へロールバックして、リビジョン 3 が deployed になったことを検証してください。",
  "trademark": "Browser simulation based on Helm documentation. Helm and Kubernetes are trademarks of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "promptText": "ops$",
  "hostTitle": "Helm release recovery lab",
  "envBadge": "helm v3 simulation",
  "welcome": "誤った values 上書きにより monitoring Namespace の node-exporter アップグレードが失敗しました。リリース状態を確認し、最後の正常リビジョンへロールバックしてください。",
  "helpText": "このコンソールでサポートされている helm コマンドは Hint を参照してください。",
  "commands": {
    "helm list -n monitoring": "NAME           NAMESPACE   REVISION  UPDATED                  STATUS  CHART\nnode-exporter  monitoring  2         2026-12-23 14:12:08 UTC  failed  prometheus-node-exporter-4.49.0",
    "helm history node-exporter -n monitoring": "REVISION  UPDATED                  STATUS      DESCRIPTION\n1         2026-12-23 13:40:11 UTC  superseded  Install complete\n2         2026-12-23 14:12:08 UTC  failed      Upgrade \"node-exporter\" failed: invalid port",
    "helm rollback node-exporter 1 -n monitoring": "Rollback was a success! Happy Helming!",
    "helm history node-exporter -n monitoring --max 3": "REVISION  UPDATED                  STATUS      DESCRIPTION\n1         2026-12-23 13:40:11 UTC  superseded  Install complete\n2         2026-12-23 14:12:08 UTC  failed      Upgrade \"node-exporter\" failed: invalid port\n3         2026-12-23 14:15:22 UTC  deployed    Rollback to 1"
  },
  "tasks": [
    {
      "id": "list",
      "prompt": "monitoring Namespace の Helm リリースを一覧表示します。",
      "hint": "helm list -n monitoring",
      "accept": ["^helm list -n monitoring$"],
      "success": "リリース node-exporter はリビジョン 2 でステータスが failed です。"
    },
    {
      "id": "history",
      "prompt": "monitoring の node-exporter のリビジョン履歴を確認します。",
      "hint": "helm history node-exporter -n monitoring",
      "accept": ["^helm history node-exporter -n monitoring$"],
      "success": "リビジョン 1 が最後の正常なインストールです。リビジョン 2 は無効なポートで失敗しました。"
    },
    {
      "id": "rollback",
      "prompt": "monitoring の node-exporter をリビジョン 1 にロールバックします。",
      "hint": "helm rollback node-exporter 1 -n monitoring",
      "accept": ["^helm rollback node-exporter 1 -n monitoring$"],
      "success": "Helm がリビジョン 1 のマニフェストを復元しました。"
    },
    {
      "id": "verify",
      "prompt": "--max 3 を付けて履歴を再確認し、ロールバックリビジョンが deployed か検証します。",
      "hint": "helm history node-exporter -n monitoring --max 3",
      "accept": ["^helm history node-exporter -n monitoring --max 3$"],
      "success": "確認完了です。リビジョン 3 が Rollback to 1 として deployed になっています。"
    }
  ]
}
```

:::predict リビジョン 2 が壊れた後に `helm rollback web 1 -n apps` を実行しました。その後の `helm list -n apps` に表示されるリビジョン番号はいくつでしょうか。
リビジョン `3` と表示されます。Helm はロールバック時にリビジョン 2 を書き換えたり削除したりせず、常に新しいリビジョン記録を追加して監査履歴を保持します。
:::

## Helm と手動編集のドリフトを避ける

Helm 管理下のリリースを壊す典型的な原因は、`kubectl edit` や `kubectl patch` で稼働中オブジェクトを直接書き換えることです。Helm は前回の成功リリースのレンダリング結果を追跡しているため、帯域外の変更は次の `helm upgrade` で上書きされるか、3-way strategic merge の予期しない差分を生みます。設定変更は必ず values ファイルに行い、`helm upgrade` で反映してください。

また、`helm uninstall <release> -n <namespace>` はテンプレートからレンダリングされたオブジェクトを削除しますが、**既定では chart の `crds/` ディレクトリから導入された CustomResourceDefinition (CRD) を自動削除しません**。これは Operator やコントローラーに属する全カスタムリソースインスタンスの誤削除を防ぐ安全機構です。CRD も退役させる場合は、残存インスタンスを確認したうえで別手順として明示的に削除してください。

すべての Helm 操作は 2 層で検証します。Helm 側の状態(`helm status` または `helm history`)と、Kubernetes ワークロードの健全性(`kubectl get pods,svc -n monitoring`)です。`deployed` は Helm がマニフェストを適用したことを示し、Pod の Ready 状態と Service EndpointSlice が実際のアプリケーション健全性を示します。

## 実務で役立つ Day-2 確認コマンド

CI で失敗したリリースや `pending-upgrade`、`pending-install` 状態のリリースを調査する際は、むやみに再アップグレードする前に Helm が保存した内容を読み取ります。

- `helm get values <release> -n <ns>` はユーザー指定の上書き値だけを表示します。chart 既定値を含めた全設定は `--all` を付けます。
- `helm get manifest <release> -n <ns>` は現在のリビジョンに保存されている正確な Kubernetes YAML を出力するため、ローカルの `helm template` 結果と比較できます。
- `helm list -A --all` は単一 Namespace の既定表示では隠れる `failed`、`pending-upgrade`、`uninstalling` 状態のリリースを全 Namespace で一覧表示します。
- `helm show values <chart> --version <ver>` は環境用 values ファイルを書く前に、サポートされる設定キーと既定値を確認します。

前回の Helm CLI プロセスが途中終了または通信断を起こして `pending-upgrade` で停滞した場合は、実行中の Helm プロセスが残っていないことを確認し、`helm history` を点検して最後の `deployed` リビジョンへロールバックしたうえで再試行します。

## 従来型リポジトリと OCI チャートの管理

近年ではコンテナレジストリに OCI 形式(`oci://registry.example.com/charts/mychart`)で直接公開される chart が増えています。OCI リポジトリには `helm repo add` を使いません。必要なら `helm registry login` で認証し、完全な `oci://` 参照と `--version` を `helm template`、`helm pull`、`helm upgrade --install` に直接渡します。HTTP リポジトリでも OCI レジストリでも原則は同じです。バージョンの明示固定、適用前レンダリング確認、Git 管理の values ファイル、ステージングでのロールバック訓練です。

:::exam-lens pending リリースと Namespace フラグに注意する
`helm list`、`helm install`、`helm upgrade`、`helm history`、`helm rollback` では必ず `-n <namespace>` を指定するか、全 Namespace 横断では `-A`(`helm list -A --pending`)を使ってください。現在適用されている values を `helm get values <release> -n <ns>` で確認する方法と、`helm template` がクラスタを変更せず YAML を出力する点も押さえましょう。
:::
