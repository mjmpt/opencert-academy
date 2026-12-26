---
id: kcn-l-orch-3
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-3
lang: ja
title: Kubernetes ワークロード障害の診断
summary: Pod の状態、イベント、プローブ、コンテナログを使って、クラスターを変更する前にワークロード障害を切り分けます。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/debug/debug-application/
  title: Debugging Applications
  expect:
  - kubectl describe
  - kubectl logs
  - events
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/
  title: Debug Pods
  expect:
  - CrashLoopBackOff
  - exponential backoff delay
  - container in the Pod fails to start properly
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/tasks/debug/debug-application/debug-init-containers/
  title: Debug Init Containers
  expect:
  - CrashLoopBackOff
  - Init:CrashLoopBackOff
  - initContainerStatuses
  checked: '2026-12-12'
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
物流会社が、予定されたリリース中に新しい在庫 API をデプロイします。Deployment で利用可能なレプリカ数が目標を下回り、1 つの Pod は繰り返し再起動し、別の Pod は Pending のままです。オンコール担当者は、リソース制限を変更したり、namespace 全体を再起動したりする前に、API から得られる証拠を使って、スケジューリング、起動、ヘルスチェック、アプリケーションの各障害を区別する必要があります。
:::

## 知っておくべきこと

### オブジェクトと現在の状態から確認する

トラブルシューティングは、問題を絞り込むことから始まります。namespace、所有するワークロード、影響を受けている Pod、対象の時間帯を特定します。アラートに記載された名前が、すでに置き換えられた短命な Pod を指している場合があります。まず読み取り専用で一覧を確認し、操作する前に正確なオブジェクト名を記録します。`kubectl get` は API の現在の状態を表示します。これはスナップショットであり、イベント履歴ではありません。原因全体を推測するのではなく、調査対象を特定するために使います。

Deployment は ReplicaSet を管理し、ReplicaSet は Pod を管理します。スケジューリングや Ready 状態への移行が完了していない間は、Deployment が望むレプリカ数と利用可能なレプリカ数が異なることがあります。コントローラーの連鎖を調べます。rollout の状態からデプロイが完了したかを確認でき、Deployment または ReplicaSet に対する `kubectl describe` では、状態と最近のイベントを確認できます。次に、影響を受けている Pod を調べます。これにより、Pod を再作成するコントローラーと調査結果を結び付けておけます。

コマンドでは namespace を明示します。現在の context が、担当者の想定とは異なるクラスターや namespace を指している可能性があります。`kubectl config current-context` と `kubectl get pods -n inventory` を使えば、その前提を確認できます。接続先を確認せずに、インシデント中に context を変更しないでください。読み取り専用の調査は通常、影響が小さいものの、本番環境に誤ってコマンドを実行し、状態を変更すれば被害につながることがあります。

### Pod の phase、conditions、コンテナ状態を分けて確認する

Pod の phase は、ライフサイクルの大まかな概要です。`Pending` は Pod のスケジューリングまたはセットアップが完了していないことを示し、`Running` は少なくとも 1 つのコンテナが実行中または起動中であることを示します。`Succeeded` と `Failed` は、終了状態を表します。phase が `Running` でも、アプリケーションがトラフィックを受け付けられるとは限りません。Ready 状態は conditions とコンテナの readiness で別に表されます。この違いにより、Pod が Running に見えても、Service に利用可能なバックエンドがない場合があると分かります。

コンテナ状態からは、より具体的な手がかりを得られます。`Waiting` には、イメージの pull 失敗や次の起動までのバックオフなどの理由が含まれます。`Running` には開始時刻が含まれます。`Terminated` には終了コード、理由、タイムスタンプが含まれます。再起動回数は状況を把握するうえで役立ちますが、プロセスが終了した理由までは分かりません。`CrashLoopBackOff` の表示は、繰り返し起動する間の待機状態です。これは終了の詳細と前回のログを調べる手がかりであり、修復が必要な特別なリソースを示すものではありません。

望ましい状態と観測された状態が異なる理由は、複数考えられます。リソース要求、node selector、taint、affinity が原因で、スケジューラーが Pod を配置できない場合があります。スケジューリング後に kubelet がイメージを pull できなかったり、volume をマウントできなかったりする場合もあります。プロセスが起動して終了することもあります。プロセスが稼働し続けていても、readiness probe に失敗する場合があります。各段階で対処方法が異なるため、これらを区別して調査してください。

### イベントは単独で診断に使わず、時系列として読む

イベントは、API オブジェクトに関連付けられた短期間のみ保持されるレポートです。スケジューリングの失敗、イメージの pull エラー、マウントの失敗、probe の失敗、コントローラーの動作を示すことがよくあります。`kubectl describe pod` の下部には関連イベントが表示されるため、最初の確認に便利です。繰り返し調査する場合は、イベントをタイムスタンプ順に並べ、namespace とオブジェクトで絞り込みます。イベントは期限切れになることがあり、無関係な複数のオブジェクトから似たメッセージが出る場合もあります。対象のオブジェクト名と時刻を記録してください。

警告イベントは、ある時点で症状が発生したことを示す証拠です。その根本原因まで説明するとは限りません。たとえば、イメージの pull エラーは、イメージ参照の誤り、レジストリの停止、認証情報の不足、Pod 外部のネットワークポリシーなどが原因で発生します。イベントの内容を Pod の仕様や直近のデプロイ変更と照らし合わせます。イベントに readiness probe の失敗が記録されている場合は、単に probe を削除するのではなく、probe の path、port、タイミング、アプリケーションの listener を調べます。

イベントは永続的な監査記録ではありません。クラスターがイベントを集約または期限切れにすることがあり、イベントメッセージがレート制限されることもあります。本番インシデントの対応では、関連するイベント出力が参照できるうちに記録し、長期的な履歴には組織の一元管理されたログと監視を使います。イベントが見つからないことを、操作が成功した証拠とみなさないでください。

### startup、liveness、readiness の動作を区別する

startup probe は、起動に時間がかかるコンテナが初期化を終えるまでの時間を確保し、その後 liveness と readiness のチェックに引き継ぎます。liveness probe は、コンテナを再起動すべきかどうかを確認します。readiness probe は、Service のトラフィックを受け付けるべきかどうかを確認します。それぞれ目的が異なります。readiness probe の失敗は通常、Pod を Ready なエンドポイントから除外しますが、それ自体でコンテナを再起動することはありません。liveness probe の失敗は再起動を引き起こすことがあります。startup probe の失敗は、アプリケーションの起動が完了する前に再起動を引き起こす場合があります。

probe の設定は、実際のアプリケーションの動作に合わせる必要があります。HTTP probe は Pod 上の endpoint を確認します。TCP probe は接続を確立できるか確認します。exec probe はコンテナ内でコマンドを実行します。トランスポート層で成功しても、すべての業務処理が機能するとは限りません。また、単純な endpoint が正常を報告していても、依存先が利用できない場合があります。一時的な下流障害によって再起動が連鎖しないよう、ヘルスチェック用 endpoint は意図した状態を表すように設計します。

タイミングのフィールドは、チェックの頻度、待機時間、許容する失敗回数を制御します。既知の起動特性に合わせてしきい値を増やすのが適切な場合もありますが、障害の検出も遅れます。失敗する probe を削除すると、壊れたプロセスにトラフィックを送ったり、デッドロックを隠したりする可能性があります。設定されたしきい値を、実測した起動時間やアプリケーションログと比較し、制御された rollout で関連するフィールドを 1 つ変更します。

### ログでプロセスの動作を把握する

コンテナログには、プロセスが標準出力と標準エラーに書き込んだ内容が記録されます。`kubectl logs` は現在のコンテナの出力を取得します。コンテナが再起動している場合、`kubectl logs --previous` を使うと、まだ利用可能であれば前のインスタンスの出力を取得できます。複数のコンテナがある Pod では、`-c` でコンテナを指定します。指定しない場合、デフォルトのコンテナが選ばれたり、対象が曖昧になったりすることがあります。ログを確認すれば、終了イベントとアプリケーション例外、設定エラー、依存先への呼び出し失敗を素早く結び付けられることがよくあります。

ログには限界があります。コンテナのログファイルは kubelet が管理し、ローカルでの保持期間には上限があります。置き換えられた Pod は参照できなくなっている場合があり、前のコンテナの出力も、再起動やノードのクリーンアップ後に消えることがあります。設定されている場合、クラスターのログシステムが別途ログを収集し、保持します。アプリケーションは、認証情報や機密データを含めず、構造化された有用な記録を出力する必要があります。短い伏字処理済みの抜粋とタイムスタンプで足りる場合は、ログ全体をアクセス制限のないチケットに貼り付けないでください。

ログのタイムスタンプを Pod のイベントや rollout 履歴と照合します。終了直前の起動時例外は、プロセスが正常に稼働しているのに readiness に失敗する場合とは異なる調査経路を示します。プロセスが有用なログを出力しない場合は、command、arguments、環境変数の参照、マウントされた設定、終了ステータスを調べます。出力がないことから得られる証拠にも限界があります。アプリケーションが別の場所にログを出している場合、logger の初期化前に失敗した場合、出力を flush する前に終了させられた場合があります。

### 証拠が示す段階に応じて、設定やリソースを確認する

設定がアプリケーションと一致しないことで、Pod が失敗する場合があります。ConfigMap と Secret への参照、マウント先のファイルパス、環境変数名、command arguments を調べます。オブジェクトの manifest には参照先が表示されますが、Secret の値そのものが表示されるとは限りません。トラブルシューティングの出力に認証情報を含めないでください。参照先のオブジェクトが存在しないと、コンテナの起動を妨げることがあります。値が正しくない場合、起動には成功しても、後からアプリケーションが失敗することがあります。現在の Pod template を正常に動作していたリビジョンや変更記録と比較します。

リソース要求はスケジューリングに影響します。利用可能な node に収まらない要求は、Pod が Pending のままになる原因になり得ます。limit は、コンテナが利用できる CPU またはメモリの上限に影響します。CPU throttling によって応答時間が遅くなることがあります。プロセスが利用可能なメモリを超えると、memory limit によって終了させられることがあり、終了理由に `OOMKilled` と表示される場合があります。使用量を測定せずに limit を引き上げても、障害を別の形に変えたり、他のワークロードに負荷を与えたりする可能性があります。まず実際の状態、イベント、node conditions を確認します。

順序立てた調査を行うことで、根拠のない変更を防げます。観測した症状を記録し、コントローラーと Pod の状態を集め、イベントを調べ、現在と前回のログを確認し、Pod template を比較してから、仮説を 1 つ検証します。変更を加える場合は、その仮説を裏付ける観測結果を明確にします。証拠がコードの不具合を示している場合は、クラスター全体のポリシーを変更するのではなく、関連する時系列とともにアプリケーションの担当者へ引き継ぎます。

## 実際の動作

在庫 API の rollout は、`inventory` namespace にある `inventory-api` という名前の Deployment が管理しています。担当者はまず context を確認してコントローラーの状態を記録し、次に Pending の Pod と再起動中の Pod を 1 つずつ調べます。以下のコマンドはクラスターのリソースを変更しません。

```sh
kubectl config current-context
kubectl get deployment,replicaset,pods -n inventory -o wide
kubectl rollout status deployment/inventory-api -n inventory
kubectl describe pod inventory-api-7c9f8d6b7f-k2m4p -n inventory
kubectl get events -n inventory --sort-by=.metadata.creationTimestamp
```

Pending の Pod のイベントには、要求された CPU が対象 node に収まらないと記録されています。再起動中の Pod には、前のコンテナの終了と probe の失敗が表示されています。担当者は前回の出力と、コンテナの正確な状態を取得します。

```sh
kubectl get pod inventory-api-7c9f8d6b7f-r8v2q -n inventory \
  -o jsonpath='{range .status.containerStatuses[*]}{.name}{" restarts="}{.restartCount}{" last="}{.lastState.terminated.reason}{" exit="}{.lastState.terminated.exitCode}{"\n"}{end}'
kubectl logs inventory-api-7c9f8d6b7f-r8v2q -n inventory -c api --previous
kubectl get pod inventory-api-7c9f8d6b7f-r8v2q -n inventory -o yaml
```

前回のログに設定の解析エラーが記録され、プロセスが listener を開けなかったため、その後に probe のイベントが始まったとします。適切な仮説は、設定参照または設定値の誤りです。担当者は template と ConfigMap のリビジョンを比較し、Secret の値を出力せずに、変更されたキーを修正するようサービスの担当者に依頼します。一方、Pending の Pod については、要求と node の容量およびスケジューリング制約を比較します。これは別々の障害であり、1 つのリソース limit の変更ではどちらも解決できません。

承認された範囲の狭い修正を行った後、新しい ReplicaSet と Pod conditions を確認します。アプリケーションが Ready であることを確かめ、Service に Ready なエンドポイントがあることを確認します。以前の証拠をデプロイのリビジョンと時刻とともに保存します。修正後のプロセスが Ready になってもリクエストが失敗する場合、ワークロードの調査でエンドツーエンドの接続性まで確認できたと決めつけず、Service とネットワークの調査を続けます。

## 比較

| 証拠 | 確認できること | 単独では確認できないこと |
|---|---|---|
| Pod phase | ライフサイクルの大まかな段階 | アプリケーションの正常性やトラフィックを受け付けられる状態 |
| コンテナの状態と終了の詳細 | 現在または直前のプロセスの結果 | プロセスがその結果に至った理由 |
| イベント | API と node が最近報告した症状 | 永続的な履歴や根本原因の全容 |
| 現在または前回のログ | 利用可能なコンテナインスタンスのプロセス出力 | ローテーション済みの出力や、出力されなかった内容 |
| Readiness condition | Kubernetes が現在 Pod を Ready とみなしているかどうか | すべてのユーザーリクエストが成功するかどうか |
| 再起動回数 | コンテナが繰り返し起動したこと | probe、アプリケーションの終了、node イベントのどれが原因か |

:::warning よくある落とし穴
- `Running` を、Pod がリクエストを処理できる証拠とみなすこと。readiness と Service のバックエンド状態を別々に確認します。
- `CrashLoopBackOff` に対し、前回のログや終了の詳細を記録する前に Pod を削除すること。
- requests、使用量、終了理由、node 容量を確認せずに、メモリや CPU の limit を引き上げること。
- rollout を正常に見せるために、失敗しているヘルスチェック用 probe を削除すること。probe が何を確認し、なぜ失敗するのかを調べます。
- イベントが無期限に保持されると思い込むこと。インシデント中に関連する出力を記録し、長期保持には一元管理された履歴を使います。
- Secret の値や機密ログ全体をチャットやチケットに貼り付けること。認証情報を伏字にし、必要な証拠だけを残します。
:::

:::exam-lens 試験のポイント
- Pod phase とコンテナ状態、readiness の違いを見分けます。
- コントローラーの状態、Pod の詳細、イベント、現在または前回のログを順序立てて使います。
- startup、liveness、readiness probe がワークロードにどう影響するか説明します。
- スケジューリング、イメージ、マウント、設定、プロセスの障害が、それぞれ異なる段階で発生することを認識します。
- 広範囲なクラスター変更ではなく、証拠に合致した限定的な是正措置を選びます。
:::

```oca-lab
{
  "id": "kcna-orch-3-init-config-triage",
  "type": "branch",
  "title": "init containerの障害を追跡する",
  "start": "stage",
  "nodes": {
    "stage": {
      "prompt": "新しいPodは`Init:CrashLoopBackOff`です。init containerは終了コード1で終了し、ログには`/etc/task/input.yaml`がないと記録されています。application containerはまだ起動していません。最初に何を調べますか？",
      "choices": [
        {
          "label": "init containerが想定するパスと、宣言されたvolume mountおよび設定ソースを照合する",
          "verdict": "best",
          "next": "source",
          "outcome": "ファイルソースが存在しないのか、別のパスにマウントされているのかを特定できます。",
          "explain": "init containerのログとPod phaseから、application起動前の障害箇所を絞り込めます。"
        },
        {
          "label": "application containerのreadiness probeのdelayを延ばす",
          "verdict": "avoid",
          "outcome": "applicationの起動前にinit containerが引き続き終了します。",
          "explain": "readiness probeではinit入力の欠落を修復できません。application containerはまだ実行を開始していません。"
        }
      ]
    },
    "source": {
      "prompt": "manifestはConfigMap `task-settings`を`/etc/task/config`にマウントしますが、init commandは`/etc/task/input.yaml`を参照します。ConfigMapのkeyは`settings.yaml`です。証拠に基づく最小の修正は何ですか？",
      "choices": [
        {
          "label": "既存の設定で起動するまでPodを繰り返し削除する",
          "verdict": "avoid",
          "outcome": "置き換えられたPodにも同じ不整合な設定が渡され、障害が繰り返されます。",
          "explain": "再試行しても宣言されたkeyや想定パスは変わりません。"
        },
        {
          "label": "commandまたはitem pathを既存のkeyとmountに合わせ、その後、新しいPodのeventsを確認する",
          "verdict": "best",
          "outcome": "宣言されたソースとinit processが一致し、次の起動段階を評価できます。",
          "explain": "ファイルパスの不一致はmanifestとConfigMapの内容から直接確認できます。"
        }
      ]
    }
  }
}
```

:::predict リリースPodは`Init:CrashLoopBackOff`のままです。eventsではapplication containerが未起動で、init containerがstatus 1で終了し、そのログには必要な設定ファイルがないとあります。古いReplicaSetでは別のreadiness probe failureも記録されています。このリリースで最初に調査すべき証拠はどれですか？
現在のPodのinit container command、マウントされた設定ソース、init containerのログを調べます。現在の状態から初期化がブロッカーだと分かります。古いReplicaSetのprobe eventは競合するものの古い説明であり、application readiness probeを変更してもファイルの欠落は解消しません。
:::

## まとめ

- Pod phase は概要です。詳細は conditions とコンテナ状態を確認します。
- イベントは最近の手がかりを示し、ログは保持されていればプロセスの出力を示します。
- readiness はトラフィックを受け付ける条件を制御し、liveness は再起動を引き起こすことがあります。
- 再起動や rollout によって影響を受けたコンテナが置き換えられる前に、証拠を保存します。
- 証拠に基づく仮説を 1 つ検証し、その結果としての Pod とコントローラーの状態を確認します。
