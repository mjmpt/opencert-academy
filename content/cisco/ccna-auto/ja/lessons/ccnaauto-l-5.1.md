---
id: ccnaauto-l-5.1
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-5.1
- ccnaauto-5.2
- ccnaauto-5.3
- ccnaauto-5.4
- ccnaauto-5.5
- ccnaauto-5.6
- ccnaauto-5.7
title: インフラの自動化をコードで管理する
summary: 構成管理の範囲とテスト方法を決め、Infrastructure as CodeとCiscoの自動化ツールの使い分けを考えます。
scenario: An engineering team must roll out a routing policy across several sites. It needs to choose controller or device management, simulate
  and test the change, review infrastructure code, and use the right automation tool for each step.
sources:
- url: https://developer.cisco.com/docs/pyats/introduction/
  title: Cisco pyATS and Genie
  checked: 2026-12-19
  expect:
  - data-driven and reusable testing
  - YAML-driven test runner engine
- url: https://developer.cisco.com/docs/network-automation-delivery-model/cicd/
  title: CI/CD, Network Automation Delivery Model
  checked: 2026-12-19
  expect:
  - automated test and build system
  - version control system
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
エンジニアチームが複数siteへrouting policyを展開します。controllerかdevice管理か、simulationと試験方法、infrastructure codeのreview、各段階に合うtoolを選ぶ必要があります。
:::

## 知っておくこと
### Model-driven automationは意図とdevice commandを分離する
Model-driven programmabilityは構造化dataでdesired configurationと観測stateを表します。YANGはnetwork設定と運用dataのschemaを定義できます。controllerやdevice interfaceがmodel dataを受け取り、対応protocolで適用します。CLI文字列を並べ、terminal出力を解析する方式とは異なります。

Intent modelはprefix policyやinterface roleなどの望ましい結果を検証済み値で表します。automation layerがその意図をdeviceまたはcontroller操作へ変換します。複数siteでpolicyを再利用し、展開前に意味をreviewしやすくなります。ただしplatform差、model版、機能実装を理解する必要は残ります。

Model-driven automationはdesired stateとobserved stateを比較し、driftを報告して修正できます。modelが誤っている場合や所有権が不明な場合には危険です。resourceごとの正本systemを決めます。手動と自動化の管理境界を明確にします。device変更がcontroller reconcilerで上書きされる場合があります。controller変更が多数deviceに及ぶこともあります。

### Controllerとdevice管理では範囲が異なる
Controllerはdevice群を管理し、inventoryを保ち、policyやworkflowを調整します。一貫したAPIとtask追跡を提供できます。platform objectやintentとして要求を表し、controllerが対象設定を所有する場合に有用です。

Device-level管理はNETCONF、RESTCONF、NX-API、SSH、device SDKなどの対応interfaceでswitch、router、firewall、serverへ直接通信します。device固有の詳細へアクセスでき、controllerがresourceを管理しない場合にも使えます。一方、deviceごとの到達性、platform差、順序、部分失敗をautomation側が処理します。

controllerがsource of truthで結果を調整するならcontroller管理を使います。deviceが対象設定の権威で直接アクセスが許可されるならdevice管理を使います。両方を組み合わせるworkflowでは、各propertyのownerとdrift防止方法を定義します。所有規則なしで同じfieldを両層から変更しないでください。

### 適用前にsimulationと試験を行う
Cisco Modeling Labsはvirtual network deviceでtopologyを構成できます。protocol動作を調べ、制御されたtopologyで自動化を試す用途に有用です。simulationがproduction全hardware feature、scale上限、license、時間動作を再現するとは限りません。使用node imageと機能を確認し、simulation成功だけで本番互換性を証明したと思わないでください。

Cisco pyATSとGenieはnetwork testとautomation toolを提供します。pyATSはdata-drivenで再利用可能な試験を支援し、Genieはnetwork device libraryとparserを加えます。試験で変更前状態を取得し、変更後を比較できます。neighbor state、route存在、interface状態、policy出力など、意図した挙動をassertします。commandが何かを返しただけでなく、必要状態がない時に失敗する試験にします。

test pyramidを使います。Unit testはfixtureでmodel変換と判断logicを確認します。Lab testはdevice接続とprotocol動作を試します。段階的本番展開で対象を絞り広範囲展開前に検証します。再現可能なよう、testbed定義、software版、topology、入力、結果を保存します。

### Infrastructure CI/CDはnetwork変更へdelivery制御を適用する
Infrastructure pipelineはformatとschemaを検証し、unit test、artifact作成、lab展開、network test、承認、段階適用を行えます。Version controlがdesired stateとreview履歴を記録します。pipelineは対象fileとdeviceを明示します。対象範囲の拡大がchange planで見えるようにします。

toolが対応する場合planとapplyを分けます。書き込み前にdiffやexecution planを確認します。artifactと入力revisionを保持します。health checkと停止条件を持つ段階展開を行います。site検証に失敗したら後続siteを止め、証拠を保存します。復旧はrollback、修正変更、手動介入の場合があります。依存関係があり、盲目的なrevertが危険なinfrastructure変更もあります。

### Infrastructure as codeはdesired stateを記録する
Infrastructure as code (IaC)は機械可読fileとsoftware workflowで基盤定義を管理します。変更をreview、反復、試験、追跡しやすくします。Declarative IaCはdesired stateを記述し、toolが操作を決定します。Imperative automationは実行する順序付き操作を記述します。一つのworkflowで両方を使えます。

IaC repositoryにはvariable、module版、環境境界、適用方法を含めます。secretはcodeから分離します。生成state fileや資格情報を制限のないrepositoryへ置かないでください。共有state fileが必要なtoolではremote state lockingとaccess controlを使います。apply前に意図しないreplace、delete、広範囲変更をplanで確認します。

### 操作に応じてAnsible、Terraform、NSO、Pythonを選ぶ
Ansibleはplaybookで記述したtaskを実行し、moduleやnetwork collectionでsystemを管理します。configuration workflowとorchestrationに有用です。playbookにはhost、variable、task、privilege、期待結果を定義します。冪等moduleは再実行時の収束に役立ちますが、raw command taskが冪等とは限りません。

Terraformはproviderと宣言的設定でresourceを管理し、設定とstateを比較します。API-backed resourceのprovisioningとライフサイクルに広く使います。適用前にplan、provider版、state、resource依存を確認します。stateに機密属性が入る場合があり、保護が必要です。

Cisco NSOはservice orchestrationを提供し、packageとmodelを使ってservice意図をdevice設定へ変換できます。複数network deviceを調整するservice変更に適します。service mapping、device owner、transaction動作、rollback対応を理解します。NSOでも最終device state検証は必要です。

Cisco APIを使うPython scriptは、既存toolが適合しない場合の独自workflow、data変換、検証、統合に使えます。module化し試験可能にします。SDKが操作に対応するなら優先します。承認済みcontrollerやorchestration platformが提供する機能を要件の根拠なくPython loopで再実装しないでください。

| Toolまたは層 | 典型的役割 | 実行前の確認 |
| --- | --- | --- |
| Controller API | platform意図と複数device workflow | 対象範囲、task状態、owner |
| Device API | 直接modelまたはdevice操作 | capability、release、device別結果 |
| Ansible | task型設定とorchestration | host、variable、冪等性、privilege |
| Terraform | 宣言的resource構築とライフサイクル | plan、provider、state、破壊的変更 |
| Cisco NSO | network device向けservice orchestration | service model、mapping、transaction、rollback |
| Cisco APIを使うPython | 独自統合と検証 | SDK版、schema、error、test |

## 実務での手順
teamはrouting意図とtest入力をversion controlへ保存します。CIでmodelを検証し、Python unit testを実行し、CMLにtopologyをdeployします。pyATSで変更前check、候補変更、変更後assertionを行います。pipelineは影響siteのplanを作ります。運用者がdiffをreviewし、canary siteを承認します。health check後、制限付きbatchで続行し、最初の失敗で停止します。

controllerがrouting policyを所有してtask stateを報告できるため、teamはcontroller APIを選びます。controllerに表現されないresourceは別device operationと所有者をchange planに記載します。最終報告はrevision、対象ID、task reference、試験結果、rollback案を保管し、資格情報は含めません。

:::warning よくある誤り
- 同じ設定をcontrollerとdeviceの両方から所有する。
- lab simulationでhardwareやscale互換性まで証明されたと思う。
- 期待stateでなくcommand成功だけを確認するnetwork testを書く。
- planや対象をreviewせずinfrastructure codeをapplyする。
- 制御なしでIaC、Terraform state、test出力にsecretを保存する。
- imperativeなAnsible command taskが冪等と思う。
- 承認済みorchestration toolを使わずPythonで重複実装する。
- 部分完了と依存を考えず自動rollbackする。
:::

:::exam-lens 試験で確認すること
- model-driven programmabilityとIaCを説明する。
- controllerとdevice-level管理を比較する。
- simulationとnetwork testにおけるCMLとpyATSの役割を選ぶ。
- infrastructure変更のCI/CD gateを特定する。
- Ansible、Terraform、NSO、Python API scriptの役割を比較する。
- 自動化向けCisco API workflowと必要checkを認識する。
:::

:::predict ネットワーク チームは 24 台のルーターに対する、レビュー済みプレフィックス ポリシー更新を提案しています。ドライラン レポートには、対象 24 台とモデル検証エラー 4 件が記載されています。サービス担当者は、ラボのルーター 1 台で同じテキストが動作したことを理由に、検証を迂回しようとしています。別のレビュー担当者は、ラボのモデル リビジョンが新しく、ソフトウェア リリースも異なると指摘します。展開を適切に制御する方法は何ですか。次の段階へ進む根拠として何が必要ですか？
単一のラボ結果を根拠に検証を迂回してはいけません。モデル リビジョンとソフトウェア リリースが異なるため、そのラボでは本番対象全体との互換性を証明できません。対応モデルとプラットフォーム バージョンに照らして 4 件の検証エラーを解消し、対象リリース群から代表的なデバイスを試験します。差分をレビューし、事前チェックとロールバック基準に合意した後、範囲を限定した段階で進めます。
:::

## 判断ラボ

```oca-lab
{
  "id": "ccnaauto-5-1-policy-rollout-branch",
  "type": "branch",
  "title": "モデルに基づくポリシー展開を段階化する",
  "start": "validation",
  "nodes": {
    "validation": {
      "prompt": "24 台のルーターを対象とするドライランでモデル エラーが 4 件報告されました。ラボ ルーターはより新しいリリースです。次に何を行いますか？",
      "choices": [
        {
          "label": "各対象のモデルとリリースにエラーを対応付け、代表的な群で検証する",
          "verdict": "best",
          "outcome": "互換性の証拠を収集",
          "explain": "モデル対応の判断基準は、新しいラボだけでなく本番対象のバージョンです。",
          "next": "cohort"
        },
        {
          "label": "ラボのデバイス 1 台がペイロードを受け付けたため、モデル検証を無効にする",
          "verdict": "avoid",
          "outcome": "対象リスクが未解決",
          "explain": "新しいデバイス 1 台では本番ルーター 24 台で安全に使える根拠になりません。"
        }
      ]
    },
    "cohort": {
      "prompt": "代表的なデバイスは検証に合格し、提案差分は承認済みプレフィックス ポリシーと一致しました。統制された次の手順は何ですか？",
      "choices": [
        {
          "label": "24 台すべてに一度に適用し、利用者から問題報告があった場合だけ調べる",
          "verdict": "avoid",
          "outcome": "影響範囲が未制限",
          "explain": "段階的な観測を省き、リリース固有の動作検知も遅らせます。"
        },
        {
          "label": "範囲を限定した最初の段階に適用し、運用状態を検証してから承認済み基準に沿って続行する",
          "verdict": "best",
          "outcome": "段階的な展開",
          "explain": "最初の段階で本番の証拠を得てから、対象を広げられます。"
        }
      ]
    }
  }
}
```

## まとめ
- 基盤のdesired stateをreview可能なdataにし、resource ownerを明確にします。
- Controller APIとdevice APIでは範囲、調整、責任が異なります。
- CMLは制御環境、pyATSは再利用可能なnetwork testを提供します。
- IaCとCI/CDでnetwork変更を追跡、試験、段階適用できます。
- resourceとworkflowに合わせてAnsible、Terraform、NSO、Pythonを選びます。
