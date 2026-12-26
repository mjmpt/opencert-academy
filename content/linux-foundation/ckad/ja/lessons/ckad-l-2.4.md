---
id: ckad-l-2.4
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-2.4
lang: ja
title: Kustomizeによる環境ごとの差分の重ね合わせ
summary: Kustomizeによる環境ごとの差分の重ね合わせ。意図した変更を加え、生成されたリソースを確認し、結果を検証します。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/
  title: Declarative management with Kustomize
  checked: '2026-12-12'
  expect:
  - kubectl apply with --kustomize or -k flag
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Kubernetes objects
  checked: '2026-12-12'
  expect:
  - Kubernetes objects are persistent entities in the Kubernetes system
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
医療ソフトウェアチームが、同じWebサービスをテスト環境と本番環境にデプロイしています。ベースのマニフェストは共通のままにし、本番環境ではレプリカ数、イメージタグ、公開ホスト名を変更する必要があります。デプロイチケットでは、環境固有の変更をレビュー可能な状態に保ち、マニフェスト一式を丸ごと分岐させないよう、Kustomizeを使うことが求められています。
:::

## 知っておくべきこと

Kustomizeはテンプレート言語を必要とせず、YAMLからKubernetesオブジェクトをカスタマイズします。kustomization.yamlファイルでは、リソースを指定し、変換やパッチを定義します。ベースには共通のリソースを置きます。オーバーレイはベースを参照し、環境固有の変更を加えます。この構成では、本番環境が同じアプリケーション定義を基に、明示された少数の差分を加えて構築されることが分かります。

kubectlコマンドはKustomizeを直接サポートしています。kubectl kustomizeはディレクトリをレンダリングしますが、適用はしません。kubectl apply -kはディレクトリをビルドして適用します。レビュー時には、先にレンダリングすると、パッチ、名前プレフィックス、ラベル、イメージの置換後にできる最終オブジェクトを確認できるため有用です。出力は通常のKubernetes YAMLであり、送信時にAPIサーバーによって検証されます。

リソースの項目には、マニフェストファイル、または独自のkustomizationファイルを含む別のディレクトリを指定できます。ベースには再利用可能なリソースを記述し、本番環境だけに適用する判断は含めないようにします。オーバーレイでは、namespaceを設定したり、共通ラベルを追加したり、イメージを変更したり、strategic merge patchやJSON patchを適用したりできます。意図するフィールドだけを変更できる、最も範囲の狭いパッチを選びます。オブジェクト全体をコピーする大きなパッチはベースを見えにくくし、ベースの更新時に差異が生じる原因になります。

Kustomizeの変換は、構造化されたKubernetesのフィールドを対象にします。images変換を使うと、元のDeploymentを編集せずにイメージ参照を更新できます。パッチでレプリカ数やServiceのフィールドを変更できます。namePrefixを使うとリソース名を区別できますが、オブジェクト間の参照の整合性を保つ必要があります。Kustomizeは多くの組み込みAPI kindを理解します。カスタムリソースのスキーマでは、マージの動作がリソース構造に依存するため、パッチの動作設定が必要になる場合があります。

Kustomizeはパッケージリポジトリをインストールしたり、Helm形式のリリース履歴を管理したりしません。ディレクトリ内のファイルから、適用するマニフェスト一式をビルドします。その後、Kubernetesコントローラーがそれらのオブジェクトを調整します。このため、Kustomizeは宣言型の環境オーバーレイに適しています。また、通常のロールバックには、Kustomizeのリリースロールバックコマンドではなく、バージョン管理や以前にレンダリングした構成を使います。

## 実際の動作

```text
apps/catalog/base/kustomization.yaml
apps/catalog/base/deployment.yaml
apps/catalog/base/service.yaml
apps/catalog/overlays/production/kustomization.yaml
apps/catalog/overlays/production/replicas-patch.yaml
```

ベースのkustomizationには共通リソースを列挙します。本番環境のオーバーレイでは、`../../base`を参照し、namespaceを設定し、イメージを変更して、レプリカ数のパッチを適用できます。例を示します。

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: production
bases:
  - ../../base
images:
  - name: example.invalid/catalog
    newTag: "2.8.4"
patches:
  - path: replicas-patch.yaml
```

インストール済みのkubectlバージョンと、最新のKustomizeドキュメントでサポートされているAPIバージョンとフィールドを使います。まず、`kubectl kustomize apps/catalog/overlays/production`でレンダリングします。名前、namespace、selectorラベル、レプリカ数、イメージタグを確認します。レビュー後、`kubectl apply -k apps/catalog/overlays/production`を実行します。対象のcontextを確認してから、ロールアウトの状態を調べます。レンダリングではAPIへの書き込みは発生しませんが、適用では発生します。

小さなパッチで、Deploymentの`spec.replicas: 4`を設定できます。パッチを正しいkindとリソース名に結び付けます。ディレクトリに有効なkustomizationファイルがない場合、ビルド対象のリソースを特定できません。ベースファイルを本番環境用のコピーで置き換えないでください。共有元との関係が失われます。

| 方法 | 主な入力 | 適している場合 |
|---|---|---|
| Kustomizeのベースとオーバーレイ | YAMLリソースとkustomizationファイル | 環境間でリソースを共有し、差分が少ない場合 |
| Helmリリース | Chartテンプレートとvalues | 既存のパッケージ化されたChartにライフサイクルがある場合 |
| マニフェストの直接適用 | 個別のYAMLファイル | カスタマイズしていない小規模なオブジェクト一式で十分な場合 |

この例では、共有ベースと本番環境のオーバーレイを使います。ディレクトリ構成をバージョン管理に含めます。ベースにはDeploymentとServiceが含まれます。オーバーレイではレプリカ数を増やし、イメージタグを変更し、本番環境用のラベルを設定します。オーバーレイのレンダリングは読み取り専用の手順です。本番環境のcontextに適用する前に、レンダリング結果をレビューします。

kubectl config current-contextとkubectl config view --minifyを使い、どのクラスターとnamespaceが対象か確認します。Kustomizeの構成でnamespaceを指定できますが、対象クラスターは引き続きkubeconfigのcontextで決まります。kubectl kustomize overlays/productionでレンダリングし、最終的なmetadata、selector、コンテナイメージ、ポート、レプリカ数を確認します。その後、kubectl apply -k overlays/productionで適用します。

適用後、kubectl rollout status deployment/webとkubectl get servicesを使い、収束状態を確認します。パッチでselectorを変更した場合は、Podテンプレートのラベルと一致することを確認します。イメージタグが誤っている場合、APIリクエストを送る前にレンダリング済みマニフェストで検出できます。サービスのホスト名を別のコントローラーが管理している場合、Kustomizeが設定するのはオブジェクトのフィールドだけです。外部DNSの伝播までは保証しません。

比較表は、Kustomizeと関連するワークフローの違いを示しています。Kustomizeはパッケージマネージャーではなく、コントローラーの代わりにもなりません。ベースとオーバーレイはソースの整理方法です。レンダリングされたYAMLはAPIに送信する目標構成です。コントローラーの状態は実行時の結果です。これらの層を分けておくと、トラブルシューティングを迅速に進められます。

一般的なタスクの文言には、customize、overlay、patch、ディレクトリをapplyするといった表現があります。こうした手掛かりは、kubectl -kまたはkubectl kustomizeを使うことを示しています。クラスターを変更せずに確認するよう求められた場合は、レンダリングだけを行います。デプロイするよう求められた場合は、オーバーレイを適用します。パスには有効なkustomizationファイルが必要です。-kを付けてkubectlに無作為なYAMLファイルを指定すると、このフラグがKustomizeのディレクトリを想定しているため失敗します。

パッチの適用範囲に意図しない広がりがないか確認します。共通ラベルの変換でselectorフィールドへの適用を有効にすると、selectorにも影響することがあります。Deploymentのselectorの変更は不変フィールドとして拒否される場合があります。namespace変換によって、クラスター範囲のリソースがnamespace内に移動することはありません。リソースジェネレーターはConfigMapやSecretを作成することがあるため、最終出力で生成された名前と参照を確認します。

安全なワークフローは決定的です。環境のディレクトリを選び、レンダリングし、最終オブジェクトをレビューし、同じディレクトリを適用して、コントローラーの状態を確認します。レビュー担当者が差分をすぐ特定できるよう、オーバーレイを小さく保ちます。本番環境専用の値が共通になった場合は、意図を明確にしてベースへ移し、重複するパッチを削除します。これにより、真実の情報源が二つに分かれるのを防げます。

Kustomizeのジェネレーターは、リテラル値やファイルからConfigMapやSecretを作成できます。生成名にコンテンツハッシュが含まれる場合があり、更新後の構成参照の変更をワークロードが検知するのに役立ちます。タスクでオブジェクト名が指定されている場合は、ジェネレーターのオプションとレンダリング結果を確認します。生成されたオブジェクトもKubernetes APIオブジェクトであるため、RBACとnamespaceのルールが引き続き適用されます。

パッチの選び方は保守性に影響します。strategic merge patchでは部分的なオブジェクトを記述し、組み込みkindについてはKubernetesのスキーマ動作に従ってリストをマージします。JSON patchでは、パスに対して明示的な操作を適用します。単純なイメージ変更には、コンテナリスト全体を置き換えるより、imagesフィールドを使う方が明確です。特定のフィールドを更新する場合は、小さなパッチの方が意図をレビューしやすくなります。必ずレンダリングして最終結果を確認します。

Kustomizeのベースはネストできますが、最終構成を追いにくくする深い連鎖は避けます。オーバーレイでは、値が異なる理由を説明します。テスト環境と本番環境の差がイメージとレプリカ数だけなら、その変更を直接表現します。根本的に異なるアーキテクチャが必要な場合は、複雑なパッチ一式より、リソース定義を分ける方が明確です。

Kustomizeの適用では、kubectlの通常の認証、context、admission、API検証の動作が使われます。ビルドによってポリシーを回避することはできません。特権Podを作成するパッチは、admissionによって拒否される場合があります。namespaceの不一致によって、namespace内リソースが意図しない対象に向けられることもあります。適用前に、変換後のYAMLと現在のkubeconfig contextの両方を確認します。

ロールバックするには、オーバーレイを既知の以前のコミットに戻して再適用するか、デプロイシステムで定められたリビジョン管理方法を使います。Kustomize自体はリリース履歴を保存しません。チームが生成物を意図的にレビューする場合を除き、生成出力をソース管理に含めないようにします。真実の情報源は、出力を再生成するベース、オーバーレイ、参照先のパッチです。

applyで変更なしと報告された場合、操作の対象となったAPI状態と目標オブジェクト表現が一致していたことを意味します。アプリケーションが正常である証明にはなりません。Deploymentのconditions、Podイベント、Serviceのエンドポイントを確認します。レンダリング済みマニフェストが正しいのに実行時の動作が誤っている場合は、オーバーレイを繰り返し編集するのではなく、スケジューリング、イメージの可用性、構成、readinessを調べます。

:::predict staging の overlay は期待したレプリカ数を出力しますが、出力先の namespace も本番環境に変更しています。レプリカ数が正しいので、この overlay を適用すべきですか。
いいえ。レンダリング結果の namespace から、overlay の対象環境が誤っていることが分かります。base と overlay の変換を確認し、staging を再レンダリングしてから、namespace と変更対象のすべてのフィールドを適用前に確認します。レプリカ数が正しくても、対象の誤りは安全になりません。
:::

:::warning よくある落とし穴
- 変更が必要なのが一つの環境だけなのに、ベースを編集する。対象を絞ったオーバーレイを使います。
- レンダリング結果をレビューする前に適用する。対象ディレクトリをレンダリングし、最終オブジェクトを確認します。
- レンダリングをデプロイとみなす。クラスターを変更するタスクでのみ適用します。
- オーバーレイがクラスターを選択すると考える。kubectlのcontextとnamespaceを確認します。
- 小さな変更のためにオブジェクト全体を置き換える。パッチの範囲を絞り、selectorを確認します。
:::

:::exam-lens 試験のポイント
- kustomizationディレクトリを見分け、kubectl kustomizeまたはkubectl apply -kを選ぶ。
- 再利用可能なベースと環境オーバーレイの関係を説明する。
- 適用前に最終マニフェストをレンダリングしてレビューする。
- APIがオブジェクトを受け付けた後、コントローラーの収束を検証する。
:::

## まとめ

- KustomizeはYAMLからカスタマイズしたKubernetesオブジェクトをビルドします。
- ベースには共有リソースを置き、オーバーレイには環境ごとの差分を置きます。
- レンダリングは読み取り専用です。適用すると、レンダリングされたオブジェクトが送信されます。
- KustomizeにはHelm形式のリリース履歴がありません。
