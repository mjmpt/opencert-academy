---
id: ccnaauto-l-4.2
exam: ccna-auto
lang: ja
title: "テストからデプロイまでの手順を組み立てる"
summary: "単体テストとDockerイメージの作成をCI/CDに組み込み、検証済みの成果物を本番に移します。"
---
## シナリオ
チームがCisco platformを照会し、変更window向け報告を作るPython inventory serviceを書きました。開発者PCでは動きますが、運用チームには再現可能なreleaseが必要です。pipelineでcodeを試験し、container imageをbuildし、同じartifactを対象環境へ昇格します。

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

## よくある誤り
- 開発PCだけで試験しpipelineと同じ環境だと思う。
- 一つのartifactを昇格せず環境ごとに別imageをbuildする。
- Dockerfileやbuild contextへ資格情報をコピーする。
- `EXPOSE` でport公開される、containerに独自kernelがあると考える。
- API応答の空、malformed、timeoutを試さず正常pathだけ検証する。
- 不変digestを記録せずmutable tagを使う。
- image rollbackで既実行network変更も戻ると考える。

## 試験で確認すること
- CI/CD pipelineの主なstageとartifactを特定する。
- 制御入力と意味あるassertionでunit testを構成する。
- Dockerfile instructionとbuild contextを解釈する。
- runtime設定と限定accessでlocal Docker imageを使う。
- 試験済みartifactを昇格しdeploy healthを確認する。

## まとめ
- CI/CDは検査を自動化し、既知artifactをrelease stage間で動かします。
- Unit testはcodeを分離し、統合とdeploy testは別境界を検証します。
- Dockerfileがimage buildを定義し、runtime設定は後から渡します。
- secretをimage外に置き、権限を絞り、dependencyとimageを固定します。
- 試験済みimageをdigestで昇格し、展開後のserviceを検証します。
