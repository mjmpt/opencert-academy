---
id: kcn-l-fund-1
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-1
lang: ja
title: Kubernetesオブジェクトは望ましいアプリケーション状態を記述する
summary: Deploymentのレプリカ数は要求された状態であり、statusはコントローラーの進捗を示す証拠です。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Working with Kubernetes Objects
  checked: '2026-12-12'
  expect:
  - Kubernetes objects
  - desired state
  - spec
- url: https://kubernetes.io/docs/concepts/overview/what-is-kubernetes/
  title: What is Kubernetes?
  checked: '2026-12-12'
  expect:
  - Kubernetes is a
  - declarative configuration
  - declarative configuration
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
ある地域の医療提供者が、予約サービスを手動管理の仮想マシンからKubernetesへ移行しています。最初のデプロイ中、オペレーターが稼働中のPodを手作業で変更しましたが、次のロールアウトでそのPodが置き換えられ、修正が失われました。プラットフォームチームは、実行すべき状態を確実に記述し、その状態を維持するKubernetesコンポーネントを理解する必要があります。
:::

## 知っておくべきこと


### オブジェクトはAPIの永続的な語彙です

Kubernetesオブジェクトは、意図と現在の状態を記録する永続的なレコードです。Pod、Service、Deployment、Namespace、ConfigMapには、それぞれ定義済みのkindと、APIが受け付けるフィールドがあります。API serverはリクエストを検証し、受理したオブジェクトを保存します。コントローラーはそれらのレコードを監視し、実際のクラスター状態を要求された状態に一致させるために動作します。そのため、オブジェクトは単なるコマンドの実行結果ではありません。オペレーター、コントローラー、クライアントが読み取れる共有レコードです。

多くのオブジェクト記述にはmetadataとspecがあります。metadataはオブジェクトを識別し、整理します。specは、そのkindに対する望ましい状態を表します。APIにstatusが用意されている場合は、観測された状態を報告します。Deploymentでは、spec内のreplicasが要求された数を示し、statusはコントローラーが使用可能または準備完了として観測したレプリカ数を報告します。不一致は運用上有用な証拠です。APIがリクエストを忘れたのではなく、状態の収束が完了していないことを示します。

マニフェストは、一般にYAMLでシリアライズされたオブジェクト記述です。`apiVersion`はAPIグループとバージョンを選択し、`kind`はリソース種別を選択し、`metadata`は名前とスコープを指定し、`spec`はkind固有の設定を含みます。スキーマと参照先リソースが受け入れられるかどうかは、引き続きAPI serverが判断します。ファイルが構文上正しいYAMLでも、API検証に失敗したり、準備完了になれないワークロードを表したりすることがあります。

ラベルとアノテーションはどちらもmetadataを付与しますが、用途が異なります。ラベルは検索可能で、オブジェクトを関連付けるselectorによく使われます。アノテーションは、ツールや人が利用する識別用ではない追加データを保持します。ServiceのselectorとPodのラベルの一致は、稼働中の関係であり、Deployment名への参照ではありません。ラベルが一致しなければ、Service自体は正常に存在していても、ルーティング先のPodがない場合があります。

### コントローラーは宣言された状態を調整します

コントローラーは観測された状態とオブジェクトの望ましい状態を繰り返し比較し、その差を縮めるために動作します。DeploymentコントローラーはReplicaSetを管理し、ReplicaSetコントローラーは要求された数のPodを維持します。この役割分担により、Deploymentはロールアウトの意図を表し、下位のコントローラーはレプリカの作成を担当できます。通常、オペレーターは生成されたPodを編集せず、Deploymentを変更します。コントローラーが親のテンプレートから管理対象のPodを再作成するためです。

調整は非同期です。`kubectl apply`が成功したということは、APIがリクエストを受理したという意味です。イメージが取得されたこと、プロセスが起動したこと、readiness probeに合格したこと、新しいPodにトラフィックが到達したことを意味するわけではありません。コントローラーやkubeletが動作する間、オブジェクトはいくつかの状態を経ることがあります。書き込み後は、該当するstatusとイベントを確認してください。Deploymentでは、ロールアウトのstatusと、そのDeploymentが所有するPodを確認します。Serviceでは、EndpointSliceまたはendpointsを確認し、適切なクライアントから名前解決をテストします。

宣言的管理では、望ましい設定を記録し、Kubernetesにその状態を実現するよう求めます。命令的なコマンドでもオブジェクトを作成または変更でき、短時間の調査やマニフェストの生成に役立ちます。違いは運用方法にあります。記述された宣言はレビューや差分確認ができ、アプリケーションコードと一緒に保存して繰り返し適用できます。一度だけ実行するコマンドでは、稼働状態が意図した状態と異なる理由を示す永続的な説明が残らないことがあります。チームでは、命令的な方法でひな型を生成し、内容を確認してから、できあがったマニフェストを宣言的に管理することがよくあります。

`kubectl apply`はファイルからリソースを作成または更新します。`kubectl diff`は、クライアントと設定が対応している場合、ライブオブジェクトとの差分を適用前に表示します。`kubectl get -o yaml`は、デフォルト値やstatusを含め、保存されているオブジェクトを表示します。これらの表示は、それぞれ異なる問いに答えます。ローカルのマニフェストは提案内容、ライブspecはAPIが保持している内容、statusはコントローラーが観測したと報告する内容です。

### 名前、namespace、ラベル、selector

名前は、オブジェクトのスコープ内でそのオブジェクトを識別します。namespaceスコープのオブジェクトは、異なるnamespaceに同じ名前で存在できます。一方、Nodeなどのクラスター全体に適用されるリソースはnamespace内に配置されません。namespaceはnamespaceスコープのリソースを分割し、整理やポリシー適用に役立つ境界を提供します。それだけでネットワーク分離が保証されたり、アクセスが防止されたりするわけではありません。アクセス制御とネットワークポリシーは、それぞれ別途設定する必要があります。

ラベルを使うと、オブジェクトの集合を指定できます。DeploymentのPod templateに設定したラベルはPodにコピーされ、Serviceのselectorは生成されたPodを選択できます。ラベルには、アプリケーション名やコンポーネントなど、安定した属性を記述してください。ラベルを秘密情報や長い説明の保存場所として使わないでください。変更チケットの参照など、selectorに使わないmetadataにはアノテーションが適しています。

selectorは、実際に機能するオブジェクト間の関係です。オペレーターがPod templateの`app: booking`を`app: appointments`に変更し、Serviceのselectorを更新しなければ、Deploymentは正常でもServiceにバックエンドがなくなることがあります。ラベルを変更する前に、すべての利用側を確認してください。`kubectl get pods --show-labels`と`kubectl get service -o yaml`で両側を確認できます。`kubectl get endpointslice -l kubernetes.io/service-name=booking`を実行すると、エンドポイント検出で一致するバックエンドが見つかったかどうかを確認できます。

PodによるConfigMapの使用や、DeploymentのselectorによるReplicaSetの特定など、オブジェクト参照によってリソース同士がつながることもあります。参照は通常、参照先のデータをコピーしません。参照先のConfigMapにキーがない場合、両方のオブジェクトが存在していてもPodが起動に失敗することがあります。利用側から参照をたどり、同じnamespaceにある参照先オブジェクトを確認して、関係を診断してください。

### 変更管理で重要な理由

医療提供者にとって、正しい信頼できる情報源はバージョン管理されたDeploymentマニフェストです。オンコールのオペレーターは、管理対象のPodへのパッチ適用を最終的な修正にすべきではありません。管理対象Podへの直接のパッチは、不変フィールドでは失敗するか、所有者がPodを置き換えると上書きされます。代わりにDeploymentのPod templateを更新し、差分をレビューしてロールアウトを確認します。この手順なら監査可能な記録が残り、コントローラーが置き換えを実行できます。

変更前に、オブジェクトのkindと所有者を特定してください。`kubectl get pod appointment-api-... -n production -o yaml`には、存在する場合はowner referencesが含まれます。`kubectl describe`はイベントと読みやすい概要を追加します。次に、所有者であるDeploymentとそのtemplateを確認してください。Podが上位のコントローラーなしに直接作成されている場合は、その事実を記録してください。削除しても置き換えられないためです。この所有関係の確認により、親が古い設定を再作成し続けているのに子だけを変更するという、インシデント対応でよくある誤りを防げます。

適用後は、望ましい値と観測された値を分けて確認してください。Deploymentが意図したレプリカ数を報告していても、使用可能な数がそれより少ないことがあります。スケジューリング、イメージ取得の失敗、設定不足が原因で、Podがpendingになっている場合があります。2回目の変更を行う前に、イベントとPod conditionsを確認してください。失敗した条件を理解せずにマニフェストを繰り返し適用すると、ノイズが増え、元の原因が見えにくくなります。

レビュー済みのマニフェストは、ロールバック計画にも役立ちます。以前の正常なバージョンを保持するか、Deploymentのロールアウト履歴を使って、管理されたロールバックを行ってください。ロールバックしても、新しいリビジョンが失敗した理由を確認する必要はなくなりません。根本原因のConfigMapやイメージタグに問題が残っていれば、別のリビジョンを作成するだけで障害が再発する可能性があります。変更チケットに正確なリビジョンと証拠を記録してください。

## 実際の動作

サービス変更チケットに対し、チームはnamespace `clinic-prod`で3つのレプリカを持つDeploymentを管理しています。以下のマニフェストは、ワークロードと、そのPodを選択するServiceを定義します。レビューしやすいようにイメージタグを固定し、Pod templateとService selectorでラベルを一貫して繰り返しています。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: appointment-api
  namespace: clinic-prod
spec:
  replicas: 3
  selector:
    matchLabels:
      app: appointment-api
  template:
    metadata:
      labels:
        app: appointment-api
    spec:
      containers:
        - name: api
          image: registry.example.org/clinic/appointment-api:2.4.1
          ports:
            - containerPort: 8080
---
apiVersion: v1
kind: Service
metadata:
  name: appointment-api
  namespace: clinic-prod
spec:
  selector:
    app: appointment-api
  ports:
    - name: http
      port: 80
      targetPort: 8080
```

まずローカルでファイルの形式を検証し、次にAPI serverに差分を表示させてから適用します。以下のコマンドでは同じnamespaceを使うため、リソースとselectorの関係を確認しやすくなっています。

```bash
kubectl diff -f appointment-api.yaml
kubectl apply -f appointment-api.yaml
kubectl rollout status deployment/appointment-api -n clinic-prod
kubectl get deployment,pods,service -n clinic-prod -l app=appointment-api
kubectl get endpointslice -n clinic-prod -l kubernetes.io/service-name=appointment-api
kubectl get deployment appointment-api -n clinic-prod -o yaml
```

Serviceは、エンドポイントが検出された後にのみ、選択されたPodへルーティングすることが期待されます。エンドポイント一覧が空の場合は、ポートを変更する前にselectorと準備完了Podのラベルを比較してください。一致するselectorは所属関係を定めます。ポート設定は、選択されたトラフィックの送信先を制御します。Deploymentのロールアウトstatusはコントローラーの進捗を確認し、EndpointSliceの確認はサービス検出の結果を調べます。稼働中のアプリケーションと到達可能なアプリケーションを区別するには、両方を確認する必要があります。

## 比較

| 項目 | 記録する内容 | 確認方法 |
|---|---|---|
| マニフェスト | 提案するオブジェクト設定 | ファイルと`kubectl diff`を確認 |
| ライブspec | APIが受理した望ましいフィールド | `kubectl get ... -o yaml` |
| Status | コントローラーが観測した進捗 | `kubectl get`とロールアウトstatus |
| ラベル | 検索可能なオブジェクト属性 | `kubectl get --show-labels` |
| Selector | オブジェクト間の所属ルール | selectorとラベルを比較し、endpointsを確認 |

```oca-lab
{
  "id": "kcna-fund1-appointment-state-branch",
  "type": "branch",
  "title": "予約システムのDeployment状態をたどる",
  "prompt": "手作業で編集したPodとコントローラーの意図を区別し、ロールアウトの進行を確認します。",
  "start": "template",
  "nodes": {
    "template": {
      "prompt": "手作業で編集したPodのイメージが調整後に元に戻りました。意図したイメージを維持するには、どの定義を変更すべきですか。",
      "choices": [
        {
          "label": "承認済みの宣言的な変更を通じてDeploymentテンプレートを確認、更新し、その後ロールアウトを観察する。",
          "verdict": "best",
          "next": "health",
          "outcome": "永続するワークロード仕様を変更対象にする",
          "explain": "コントローラーはDeploymentテンプレートからPodを作成します。個々のPodを編集しても希望テンプレートは更新されず、Podの置き換え時に変更が失われることがあります。"
        },
        {
          "label": "現在の各Podを再度編集し、その変更が調整後も残ることを期待する。",
          "verdict": "avoid",
          "outcome": "Pod単体への変更は置き換えで失われる可能性がある",
          "explain": "管理対象のPodはコントローラー仕様から再作成されることがあります。手作業で繰り返し編集しても、永続する希望状態にはなりません。"
        }
      ]
    },
    "health": {
      "prompt": "Deploymentは3つのレプリカを要求していますが、Readyなのは2つだけです。正常なロールアウトと報告する前に、どの証拠が必要ですか。",
      "choices": [
        {
          "label": "ロールアウト状態、現在のReplicaSet、すべてのPodの状態とイベント、意図したリビジョンを確認し、3つのレプリカがReadyになるまで観察する。",
          "verdict": "best",
          "outcome": "観測されたコントローラーの進行に基づいて正常性を報告する",
          "explain": "要求数は希望状態です。Podのreadinessとリビジョン状態から、コントローラーがその状態に到達したか、どこで進行が止まっているかを確認できます。"
        },
        {
          "label": "Deploymentのspecにレプリカ数3とあるため、成功と報告する。",
          "verdict": "avoid",
          "outcome": "要求された状態を観測された正常性と取り違える",
          "explain": "specは意図を記録し、statusとPodの状態は観測された進行を記録します。Readyなレプリカが2つでは、要求された3つを満たしません。"
        }
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **コントローラーが所有するPodを最終修正として編集する。** 所有するワークロードのtemplateを変更してください。
- **APIによる受理を準備完了とみなす。** conditions、ロールアウトstatus、イベントを確認してください。
- **namespaceだけでネットワークやアクセスが分離されると思い込む。** 該当するポリシーを別途設定してください。
- **selectorを確認せずにラベルを変更する。** ロールアウト前にServiceなどの利用側を確認してください。
- **アノテーションとラベルを混同する。** selectorが照合するのはラベルであり、任意のアノテーション値ではありません。
:::

:::predict 予約プラットフォームの稼働中Podを手作業で編集しましたが、その後の調整でDeploymentテンプレートに記録されたイメージに戻りました。チケットには希望レプリカ数が3で、ReadyなPodは2つだけとあります。オペレーターは何を望ましい状態として扱うべきですか。また、ロールアウトを正常と判断するには、ほかにどの証拠が必要ですか。
Deploymentに宣言されたテンプレートとレプリカ設定を望ましい状態として扱い、稼働中のDeployment、ReplicaSet、Podの条件、ロールアウト状態と照合します。手作業によるPodの編集は個別のインスタンスを変更しただけで、コントローラーが保持するテンプレートは変わらないため、調整によってその変更が置き換えられました。希望レプリカ数が3でも、利用可能なレプリカが3つある証拠にはなりません。3つ目がReadyでない理由を調べ、成功と報告する前にコントローラーが意図したリビジョンを認識したことを確認します。
:::

:::exam-lens 試験のポイント
- spec、status、metadata、コントローラーの調整ループを説明する。
- 変更にレビューと再現性が必要な場合に、宣言的なマニフェストを選ぶ。
- Podを編集または削除する前に、所有関係をたどる。
- ラベルとselectorを使って、オブジェクト間の関係とServiceのバックエンドを説明する。
:::

## まとめ

- Deploymentのレプリカ数は要求された状態であり、statusはコントローラーの進捗を示す証拠です。
- Podを選択しないServiceはAPI上有効な状態でも、アプリケーションへの経路として機能しないことがあります。
- 再現可能な変更には、レビュー済みのマニフェストと適用後の観測状態の確認が含まれます。
- オブジェクトの所有関係から、永続的なワークロード変更を適用すべきリソースが分かります。
