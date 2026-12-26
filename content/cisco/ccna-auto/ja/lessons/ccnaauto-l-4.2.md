---
id: ccnaauto-l-4.2
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-4.4
- ccnaauto-4.5
- ccnaauto-4.6
- ccnaauto-4.7
title: テストからデプロイまでの手順を組み立てる
summary: 単体テストとDockerイメージの作成をCI/CDに組み込み、検証済みの成果物を本番に移します。
scenario: A Python inventory service is ready for a change window. The team must run unit tests, build a container image, and promote the same
  tested artifact through a CI/CD pipeline.
sources:
- url: https://developer.cisco.com/docs/network-automation-delivery-model/cicd/
  title: CI/CD, Network Automation Delivery Model
  checked: 2026-12-19
  expect:
  - automated test and build system
  - version control system
- url: https://developer.cisco.com/codeexchange/github/repo/CiscoTestAutomation/pyats-docker/
  title: pyATS Dockerfile and Scripts
  checked: 2026-12-19
  expect:
  - Dockerfiles and scripts
  - specific version of pyATS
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
チームがCisco platformを照会し、変更window向け報告を作るPython inventory serviceを書きました。開発者PCでは動きますが、運用チームには再現可能なreleaseが必要です。pipelineでcodeを試験し、container imageをbuildし、同じartifactを対象環境へ昇格します。
:::

## 知っておくこと
### CI/CD pipelineは変更を反復可能にする
Continuous integration (CI)は共有version controlで変更を統合し、自動検査を実行します。Continuous deliveryまたはdeployment (CD)は検証済みartifactをrelease段階間で移動します。一般的なpipelineはrevision checkout、固定dependency install、styleとunit test、artifact build、scan、registry公開、testまたはproduction環境へのdeployを行います。

各段階の入力と出力を明確にします。source revision、dependency版、build設定、artifact digestを記録します。testとproductionで別々にbuildするとimageが異なる場合があります。検証済みartifactを昇格し、環境別設定はimageの外で変えます。組織が必要とする場合、本番前に承認またはchange window gateを設けます。

自動検査で全運用条件を証明できるわけではありません。Unit testは制御入力でcode動作を確認します。統合testはsandboxやlabでAPI契約を試します。deploy checkはprocess起動、必要serviceへの接続、health報告を確認します。本番展開にも範囲確認、監視、復旧計画が必要です。

### 小さなPython unit testを作る
Unit testは小さなcode部分を分離して確認します。API clientでは要求構築、応答解析、業務判断を分け、live controllerなしで試験できるようにします。mock transportやfixture応答を使います。正常な機器一覧、空一覧、field欠落、不正JSON、HTTP error、timeout、ページ境界を試します。

契約が分かるassertionを使います。device payload変換関数なら正規化IDとhostnameを検証します。要求builderならsecretを表示せずmethod、path、query、headerを確認します。期待動作と不正入力拒否の両方を試します。「例外が起きない」だけでは範囲やdataの誤りを見落とす場合があります。

Unit testは決定的にします。固定しない現在時刻、外部API、特定機器に依存させません。代表的data fixtureを使い、省略可能fieldも含めます。内部実装の細部を過剰にmockすると、小さなrefactorで全testが壊れます。統合testは別stageで承認labを使います。

### Dockerfileをimage構築指示として読む
Dockerfileはcontainer imageの構築方法を定義します。`FROM` はbase image、`WORKDIR` は作業directory、`COPY` はbuild context内fileを追加します。`RUN` はbuild時commandを実行します。`ENV` はimage内環境変数を定義します。`EXPOSE` はapplicationがlistenする可能性のあるportを文書化しますが、それだけではportを公開しません。`CMD` は既定command、`ENTRYPOINT` は実行動作を定めます。正確な動作はinstructionと `docker run` 上書きに依存します。

Build contextはimage buildから参照できるfile群です。`.dockerignore` でcontextを小さくし、secret、local virtual environment、cache、Git metadata、無関係なfileを除外します。image layerにコピーしたsecretは後のlayerで削除しても復元可能な場合があります。隠す目的でDockerfile `ENV` や `ARG` にruntime secretを渡さず、承認済みsecret方式を使います。

適切なversionまたはdigestにbase imageを固定し、発行元を確認してsecurity更新のため再buildします。可能ならroot以外のruntime userを使います。必要packageだけをinstallし、package cacheを残さず、設計が許せばbuild dependencyとruntime dependencyを分けます。imageサイズは転送と保存に影響しますが、縮小のため必要な証明書やruntime fileを削らないでください。

### Local開発loopでimageを使う
意図したcontextからimageをbuildし、意味のあるtagを付けます。必要な環境変数、port、mount、permissionだけでlocal起動します。bind mountは開発中のsource変更を反映できますが、本番では開発者directoryでなくbuild済みimageを使います。container logとexit statusを調べます。使い捨てcontainerは不要後に削除し、試験または昇格対象artifactは保持します。

application imageを再buildせず環境ごとに設定を変えます。endpointや非secret設定はdeployment configへ置きます。資格情報はruntimeでsecret storeから供給します。imageにproduction tokenや個人API keyを入れません。必須値がない時に設定検証で明確に失敗するか確認します。

resource上限とnetwork accessを試します。どのhostにも接続でき、privileged動作するcontainerは侵害時の影響が広くなります。必要portだけ公開し、必要volumeだけattachします。API hostnameを解決でき、TLS証明書を検証し、想定egress経路を使うか確認します。local成功は本番runnerにも同じDNS、firewall、proxyがある証明ではありません。

| Pipelineまたはcontainer要素 | 目的 | 確認事項 |
| --- | --- | --- |
| version管理revision | 入力codeの特定 | commitなど不変revisionを記録 |
| unit test stage | 分離動作の確認 | error、空結果、境界値を含める |
| image build | runtimeのpackage | base、context、dependency、userを確認 |
| registry artifact | version付きimage保存 | 不変digestで昇格 |
| runtime設定 | endpointとsecretを供給 | image外にsecretを保持 |
| deploy検証 | 対象環境の動作を確認 | health、log、network、rollbackを確認 |

### 根拠を持って環境間で昇格する
pipelineでtest環境へimageをdeployし、読取専用API操作を試します。logの秘匿とhealth checkの意味を確認し、digest、環境、試験結果、時刻を記録します。承認後、同じdigestをproduction固有設定と共にdeployします。stageごとに変化する `latest` tagから再buildしないでください。

rollbackでは既知の正常artifactと設定復旧手順を指定します。imageを戻してもapplicationがAPIで実行済みのnetwork変更は取り消されません。application release復旧とAPIによる変更を分けます。feature flagやdry-run stageが制御に役立つ場合は使いますが、必要な認可を迂回しないようにします。

## 実務での手順
pipelineはreview済みcommitを取得し、Python requirementを固定installし、mock Cisco応答でunit testを行ってrevision tagのimageをbuildします。labで読取専用tokenを使って起動し、inventory reportを確認します。artifactをdigestでregistryへpushします。承認windowでは同じdigestをruntime secretとともにproductionへdeployします。deploy後health checkで動作を確認してからchangeを完了します。

:::warning よくある誤り
- 開発PCだけで試験しpipelineと同じ環境だと思う。
- 一つのartifactを昇格せず環境ごとに別imageをbuildする。
- Dockerfileやbuild contextへ資格情報をコピーする。
- `EXPOSE` でport公開される、containerに独自kernelがあると考える。
- API応答の空、malformed、timeoutを試さず正常pathだけ検証する。
- 不変digestを記録せずmutable tagを使う。
- image rollbackで既実行network変更も戻ると考える。
:::

:::exam-lens 試験で確認すること
- CI/CD pipelineの主なstageとartifactを特定する。
- 制御入力と意味あるassertionでunit testを構成する。
- Dockerfile instructionとbuild contextを解釈する。
- runtime設定と限定accessでlocal Docker imageを使う。
- 試験済みartifactを昇格しdeploy healthを確認する。
:::

:::predict レビュー済みのデプロイで、ラッパーは「request accepted」と表示し、終了コード 0 で終了します。シーケンス図にはコントローラーへの POST、202 応答、その後のタスク状態 GET が示されています。ラッパーは GET を実行しません。同僚の一人は HTTP 成功ステータスで構成の有効化が証明されたと言い、別の同僚は 6 分後もデバイス差分が変わらないと指摘します。コントローラーログにはキューに入ったタスク ID がありますが、完了記録はありません。変更完了の判断に使う証拠は何ですか。意見の違いを解消するには何を確認しますか？
HTTP 202 とキューに入ったタスク ID が示すのは、非同期処理の受付であり、完了ではありません。デバイス差分が変わっていない状態は、タスクが保留中または失敗した可能性と整合しますが、それだけでは原因を特定できません。返されたタスク ID を文書化された状態確認操作でポーリングし、終端状態とコントローラーの詳細を確認してから、デバイスの状態と比較します。タスク結果と観測した構成が一致した場合に限り、完了と報告します。
:::

## 判断ラボ

```oca-lab
{
  "id": "ccnaauto-4-2-async-verify-branch",
  "type": "branch",
  "title": "非同期変更を検証する",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "コントローラーは HTTP 202 とタスク ID T-884 を返しました。デバイス差分に変化はありません。次に何を確認しますか？",
      "choices": [
        {
          "label": "文書化されたタスク状態確認操作で T-884 をポーリングする",
          "verdict": "best",
          "outcome": "タスクの状態を取得",
          "explain": "応答は処理がキューに入ったことを示すため、タスク状態が不足している完了証拠です。",
          "next": "result"
        },
        {
          "label": "202 応答を根拠に変更完了とする",
          "verdict": "avoid",
          "outcome": "完了は未証明",
          "explain": "受付はタスクの終端結果ではなく、デバイス差分も変化していません。"
        }
      ]
    },
    "result": {
      "prompt": "T-884 は、コントローラーが未対応フィールドを拒否したため失敗と報告しました。変更担当者はどうすべきですか？",
      "choices": [
        {
          "label": "対象モデルを確認してから未対応フィールドだけを削除し、レビュー済みペイロードを改訂する",
          "verdict": "avoid",
          "outcome": "レビューが必要",
          "explain": "根拠のないペイロード編集は意図を変える可能性があります。対応スキーマを確認し、必要なレビューを受けてください。"
        },
        {
          "label": "失敗を記録し、対象モデルに合わせてペイロードを修正して再検証し、レビュー済みの再試行を行う",
          "verdict": "best",
          "outcome": "統制された再試行を準備",
          "explain": "コントローラーが示した明示的な失敗とスキーマの証拠を使い、変更意図を維持できます。"
        }
      ]
    }
  }
}
```

## まとめ
- CI/CDは検査を自動化し、既知artifactをrelease stage間で動かします。
- Unit testはcodeを分離し、統合とdeploy testは別境界を検証します。
- Dockerfileがimage buildを定義し、runtime設定は後から渡します。
- secretをimage外に置き、権限を絞り、dependencyとimageを固定します。
- 試験済みimageをdigestで昇格し、展開後のserviceを検証します。
