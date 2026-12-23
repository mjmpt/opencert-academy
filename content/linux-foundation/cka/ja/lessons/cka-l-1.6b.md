---
id: cka-l-1.6b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.6]
lang: ja
title: "Operator: カスタムリソースを調整するコントローラー"
summary: "Operator のインストールと設定を行い、コントローラーがカスタムリソースをクラスタ状態へ調整する仕組みを理解します。"
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/
    title: "Operator pattern (Kubernetes)"
    checked: 2026-12-23
    expect: ["operator"]
  - url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
    title: "CustomResourceDefinitions (Kubernetes)"
    checked: 2026-12-23
    expect: ["CustomResourceDefinition"]
  - url: https://postgres-operator.readthedocs.io/en/latest/reference/cluster_manifest/
    title: "Zalando Postgres Operator cluster manifest reference"
    checked: 2026-12-23
    expect: ["numberOfInstances", "Cluster manifest reference"]
  - url: https://helm.sh/docs/chart_best_practices/custom_resource_definitions/
    title: "Helm custom resource definition handling"
    checked: 2026-12-23
    expect: ["Custom Resource Definitions", "upgrading or deleting CRDs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ロールアウトチケット: データベース Operator の導入と停止インスタンスの調査
データプラットフォームチームは、毎回チケットを起票せずに YAML からセルフサービスで PostgreSQL データベースを構築したいと考えています。PostgreSQL Operator を Helm で `operators` Namespace に導入し、`databases` Namespace にサンプルのカスタムリソースを適用しましたが、数分経ってもデータベース Pod や PVC が現れません。Operator 導入の各レイヤーを確認し、コントローラーログと RBAC から調整ループを追跡してインスタンスを `Ready` にしてください。
:::

## Operator パターンはコントロールループ上に成り立つ

Kubernetes には、現在のクラスタ状態を観測し、`.spec` に宣言された望ましい状態と比較し、差分を埋める行動を取って結果を `.status` に書き込む組み込みコントローラー(Deployment や ReplicaSet コントローラーなど)があります。

**Operator** は、この同じコントロールループをステートフルまたは複雑なアプリケーションを表すカスタムリソースに適用します。Secret 作成、PVC の順次プロビジョニング、プライマリ/レプリカ Pod 初期化、Service 接続、自動バックアップ設定、マイナーアップグレード手順を毎回人手で実施する代わりに、Operator が `Postgresql` などのカスタムリソースを監視して自動実行します。

4 段階の調整ループ(reconcile loop)を理解しておけば、初めて触るベンダー Operator でも障害調査できます。

1. **Watch & fetch**: API サーバーからのイベントを受け取り、カスタムリソースインスタンスを読み取ります。
2. **Compare**: インスタンスが所有する子オブジェクト(StatefulSet、Service、PVC、Secret)を調べ、`.spec` と比較します。
3. **Act**: アプリケーションの順序制約を守りながら、望ましい状態へ近づけるため子リソースを作成、更新、削除します。
4. **Update status & requeue**: `Progressing`、`Ready`、`Degraded` などの状態を `.status` に書き込み、未収束またはエラー時は再キューします。

## Operator インストールが実際に導入するもの

Helm チャート、Kustomize バンドル、生 YAML のいずれであっても、Operator のインストールは次の 3 レイヤーをクラスタへ導入します。

| レイヤー | 導入される Kubernetes オブジェクト | 健全性の確認方法 |
|---|---|---|
| **API 拡張** | 1 つ以上の `CustomResourceDefinition` | `kubectl wait --for=condition=Established crd/postgresqls.acid.zalan.do --timeout=30s` で API の登録を確認 |
| **権限** | 専用の `ServiceAccount`、`Role`/`ClusterRole`、Binding | Operator ログに `forbidden` がない。`kubectl auth can-i` で確認 |
| **コントローラー** | Operator `Deployment`(複数レプリカ時は通常 leader election) | `kubectl get pods -n operators` で `Running` かつ `Ready` |

Helm で Operator を導入する場合、チャートによっては CRD 導入が分離されていたり `--set installCRDs=true` のようなフラグが必要だったりします。導入前に `helm template --include-crds` でレンダリング結果を確認し、どの CRD、ClusterRole、Namespace が管理対象になるかを把握してください。

## カスタムリソースの spec を通じてアプリを管理する

Operator コントローラー Pod が `Ready` になると、アプリチームは配下の Pod や StatefulSet を直接編集せず、カスタムリソースオブジェクトだけを通じてデータベースを操作します。

この確認例では、Zalando Postgres Operator がインストール済みで、`databases` の練習用クラスター `sample-db` を管理しているものとします。チーム ID は `sample` です。公式仕様の `spec.numberOfInstances` と `spec.volume.size` は Deployment のフィールドと異なります。変更を承認する前にリソースのスキーマと Operator のストレージおよびアップグレード手順を確認します。管理対象 StatefulSet を直接編集しても、次の調整で上書きされることがあります。

カスタムリソースを削除する際、多くの Operator は接続ドレイン、最終バックアップ取得、外部クラウドリソース解放などの後始末が完了するまで削除を一時停止するため、**finalizer**(`metadata.finalizers`)を付与します。Operator が後始末を終えて finalizer を外した後にのみ、etcd からオブジェクトが実際に削除されます。

:::warning 削除を強制するために finalizer を無暗に外さない
`kubectl patch` で `metadata.finalizers` を消すと etcd からの削除は進みますが、孤立したクラウドディスク、外部 DNS レコード、未管理の子ワークロードが残ります。まず Operator ログを確認し、何のクリーンアップを待っているか把握してください。
:::

## 停止したカスタムリソースを段階的にトラブルシューティングする

カスタムリソースが `Pending` のまま期待する Pod や PVC を作らない場合は、推測せず Operator 側から下へ向かって確認します。

```bash
kubectl api-resources | grep -i postgres
kubectl get pods -n operators
kubectl logs -n operators deploy/pg-operator --tail=50
kubectl describe postgresqls.acid.zalan.do sample-db -n databases
kubectl get events -n databases --sort-by='.lastTimestamp' | tail -20
```

ログやイベントで確認すべき代表的な 3 つの原因は次の通りです。

- **Operator ログの RBAC `forbidden` エラー**: Operator の ServiceAccount に必要な子リソース(`statefulsets`、`persistentvolumeclaims`、`events` など)の作成・監視権限が不足しています。Binding の Namespace と `apiGroups` を確認します。
- **`.spec` 内の無効または存在しない参照**: カスタムリソースがクラスタに存在しない `StorageClass`、`Secret`、バックアップバケットを参照しています。`.spec` を修正し次の調整パスを確認します。
- **コントローラー未起動または監視スコープ不一致**: 一部の Operator は全 Namespace 監視に設定しない限り単一 Namespace だけを監視します。新規 Namespace のインスタンスを無視する場合は環境変数やフラグを確認します。

:::predict Operator Pod は `Running` かつ `Ready` なのに、`databases` Namespace に作成した新規カスタムリソースから子 StatefulSet が作られず、ログに `cannot create resource "statefulsets" in API group "apps" in the namespace "databases"` と記録されています。何が問題ですか。
Operator の RBAC 権限が不足しています。Operator の ServiceAccount に対し、`apps` API グループの `statefulsets` への `create`(通常は `get`、`list`、`watch`、`update`、`patch` も含む)を許可する `Role`/`RoleBinding`(`databases` 内)または `ClusterRole`/`ClusterRoleBinding` が必要です。
:::

## 安全なアップグレードと退役

Operator には **Operator コントローラー自体**のアップグレードと、**管理対象ワークロードインスタンス**のアップグレードという 2 つのライフサイクルがあります。Operator のバージョンアップに伴い CRD スキーマ更新が必要になることもあります。`helm upgrade` はチャート内 `crds/` ディレクトリの CRD を自動更新しないため、アップグレード手順書をよく確認してください。

本番 Operator を更新する前は、新バージョンが既存の全カスタムリソース API バージョンに対応していること、ステートフルデータのバックアップが完了していること、ステージングで代表的なインスタンスを使って試験済みであることを確認します。ロールアウト直後は Operator ログを見て、スキーマ変換警告や不要な DB Pod 再起動が起きていないか監視してください。

Operator を退役させるときは、必ず**カスタムリソースインスタンスを先に削除**し、finalizer と子オブジェクトのクリーンアップを待ち、Operator の Deployment と RBAC をアンインストールし、最後にクラスタデータが依存していないことを確認したうえで CRD 削除を検討します。順序を逆にすると、コントローラー不在の子 StatefulSet や PVC が残ったり、正常終了処理の前に全インスタンスが消えたりします。

チャートバージョン、監視対象 Namespace スコープ、CRD バージョン、バックアップ先をチームの運用手順書に残しておけば、次のオンコール担当者が素早く調整停滞を調査できます。インシデント中は Operator Deployment をレプリカ 0 へスケールダウンすると、既存データベース Pod を削除せずに調整処理だけを安全に一時停止でき、調査時間を確保できます。

:::exam-lens CRD、RBAC、コントローラーログ、子オブジェクトの順に追う
Operator のトラブルシューティングは常に同じ順序です。CRD の存在確認(`kubectl get crd`)、コントローラー Pod の `Ready` 確認、ログの `forbidden` や調整エラー確認、カスタムリソースの `kubectl describe`、そして子オブジェクト(`StatefulSet`、`PVC`、`Service`)のイベント確認です。望ましい状態の変更は必ずカスタムリソースの `.spec` で行い、管理対象の子オブジェクトを手動編集しないでください。
:::
