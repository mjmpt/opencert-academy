---
id: ccnaauto-l-4.1
exam: ccna-auto
exam_version: v1.1
lang: ja
objective_ids:
- ccnaauto-4.1
- ccnaauto-4.2
- ccnaauto-4.3
title: アプリケーションの配置先と実行環境を選ぶ
summary: エッジとクラウドの違いを整理し、ベアメタル、仮想マシン、コンテナを比較します。
scenario: A monitoring application must continue to collect data during a WAN interruption and send only summaries to a central service. The team
  is comparing edge, private cloud, public cloud, hybrid cloud, virtual machine, bare metal, and container deployments.
sources:
- url: https://www.cisco.com/site/us/en/learn/topics/computing/what-is-edge-computing.html
  title: What Is Edge Computing? Cisco
  checked: 2026-12-19
  expect:
  - Benefits of edge computing
  - reduces latency
- url: https://developer.cisco.com/docs/intersight/
  title: Intersight API Overview
  checked: 2026-12-19
  expect:
  - physical and virtual infrastructure
  - Cisco UCS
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
監視アプリケーションはWAN停止中もデータ収集を続け、中央serviceへ要約だけを送る必要があります。チームはedge、private cloud、public cloud、hybrid cloudと、virtual machine、bare metal、containerでの展開を比較します。
:::

## 知っておくこと
### Edge computingはデータ源の近くで処理する
Edge computingはデータ生成場所や利用場所の近くにcomputeとstorageを置きます。遠隔データセンターへ全eventを送る前にlocal applicationがsensorや設備へ応答できます。latencyとWAN通信量を減らし、回線停止中も選択機能を使える場合があります。Ciscoは高速なlocal判断と常時高帯域接続への依存低減をedgeの利点として説明しています。

Edgeはcloudを使わないという意味ではありません。latencyに敏感な収集とfilterをlocalで行い、cloud serviceで全体分析、報告、model更新を扱う構成があります。切断中の動作、buffer対象、保存期間、再接続後の同期を定義します。重複event、時計ずれ、local disk制限、policy更新遅延を明示的に扱います。

Local配置は運用責任を増やします。遠隔拠点の電源、冷却、物理アクセス、支援は制限される場合があります。中央監視、認証付き遠隔管理、一貫したpatch適用、検証済み復旧手順を用意します。大量dataを扱うだけでedgeを選ばず、latency要件、転送費用、privacy、停止影響を測定します。

### Cloud配置モデルは所有と場所を示す
Public cloud serviceはcloud providerが運用する基盤上で動き、service interfaceから利用します。providerはservice modelに基づいて施設と管理componentを運用します。利用者側にはworkload設定、identity、data扱い、application securityの責任が残ります。

Private cloudは一組織専用の基盤などで、cloud形式のresource poolingとself-serviceを提供します。配置、network統合、data localityを制御できますが、基盤運用を組織が多く担う場合があります。データセンターというだけでprivate cloudではありません。自動化、pooling、service管理が関係します。

Hybrid cloudはprivateとpublic cloudを接続し、双方のworkloadやdataを利用します。local制御とpublic側の弾力性を組み合わせられますが、identity、network、data移動、可観測性、policy調整が必要です。どこが状態の正本か、片方から他方へ接続できない時どうするかを計画します。

Edgeはdata源近くに置く配置パターンであり、所有方式と排他的ではありません。edge nodeは企業所有、private cloud拡張、public cloud接続のどれでもあり得ます。同じapplicationにedge側と中央側のcomponentを持つ場合もあります。応答時間、接続性、data residency、費用、運用で各componentの場所を選びます。

| モデル | 一般的な場所と所有者 | 設計時の確認 |
| --- | --- | --- |
| Public cloud | provider運用環境 | service、region、identity、data制御は何か |
| Private cloud | 組織専用環境 | capacity、ライフサイクル、復旧を誰が運用するか |
| Hybrid cloud | 接続されたprivateとpublic環境 | identity、data、network障害をどう扱うか |
| Edge | user、device、data源の近く | WAN停止中に何をlocalで続けるか |

### Bare metal、VM、containerは異なる実行形態である
Bare-metal展開はhypervisor guest layerなしで、物理serverのOS上にapplicationを直接動かします。hardwareへ直接アクセスでき、割当を予測しやすい場合がありますが、実行環境はhostと密接です。容量拡張、分離、交換にはserver計画が必要です。一つのOSに独立applicationを複数入れるとdependency競合も起き得ます。

Virtual machineはhypervisor上のguest OSで動きます。OS環境を分離し、共有物理基盤上で異なるguest OSを実行できます。VM imageを単位として配置やbackupが可能です。guest patch、image容量、hypervisor capacity、VMライフサイクルを管理します。特別なhardware、network接続、環境別設定に依存するVMは自動的にportableではありません。

Containerはapplicationとuser-space dependencyをpackageし、host OS kernelを共有します。起動が速く、再現可能なimageにできます。full VMと同じように独立kernelを持つわけではありません。hostに対応runtimeとkernel機能が必要です。imageの出所、patch、resource上限、secret、network policy、永続storageを管理します。

Imageはpackageされたtemplateです。起動containerはimageから作成されるinstanceです。実行中instanceを手作業で変更するとimageとの差分になり、再作成時に消える場合があります。開発pipelineで新しい版のimageを作り、設定を使って展開します。永続dataをcontainerの書き込み層だけに保存しません。設計に応じてvolumeまたは外部serviceを使います。

### application要件に実行形態を合わせる
特定OSやkernel extensionが必要なlegacy applicationにはVMまたはbare metalが適する場合があります。stateless API workerはcontainer向きの場合があります。大量packet処理は直接hardwareを要する可能性がありますが、既定ではなく測定で判断します。遠隔sensor collectorは、小型VMまたはedge containerで動かし、local diskかserviceで有界bufferを保存できます。

運用所有者を確認します。誰がimageやVM templateを作るか、誰がsecurity更新するか、誰がrestartやrestoreできるか、site切断中の監視方法、資格情報更新、data複製や削除方法を定義します。package形式だけでは運用設計になりません。

通常起動だけでなく障害時も試験します。WANを切る、hostを再起動する、local diskを満杯にする、資格情報を期限切れにする、新版をlabへ展開します。起動時間、復旧、重複data処理、安全なrollbackを調べます。edgeでは技術者不在時の遠隔復旧も含めます。cloudではregion障害とaccess controlを確認します。containerではorchestrator再起動設定により制御不能なcrash loopにならないか確認します。

## 実務での手順
遠隔監視では、収集処理と上限付きlocal bufferを拠点に置きます。再接続後はevent timestampと一意key付きの冪等batchを送信し、中央serviceが重複を検出できるようにします。中央dashboardsとfleet管理は選定cloud環境に置けます。collectorがcontainerなら明示volumeにbufferを保存し、必要portだけ公開します。機器hardwareやlocal OS要件で隔離が必要ならVMにします。流行ではなく応答性と停止要件に基づいてedgeを選びます。

:::warning よくある誤り
- Edge、private、public cloudを互いに排他的な分類と考える。
- Edgeではcloud接続や中央運用が不要と思う。
- WAN停止時の挙動を試さず配置モデルを決める。
- Container imageと起動container instanceを混同する。
- container書き込み層だけに永続dataを置く。
- VMやcontainerならpatchとsecurity責任がなくなると思う。
- workloadを測定せず性能目的でbare metalを選ぶ。
:::

:::exam-lens 試験で確認すること
- local処理がlatencyとWAN依存をどう減らすか説明する。
- 所有と接続性に基づきprivate、public、hybrid、edgeを比較する。
- bare metal、VM、containerの分離とpackageの違いを区別する。
- workload要件に配置形態と場所を対応させる。
- buffer、永続性、ライフサイクル、復旧の懸念を特定する。
:::

:::predict 風力発電所のテレメトリー収集装置は、WAN が 3 時間停止している間、測定値をバッファーに蓄積します。サービス担当者は、ダッシュボードがすでに中央のパブリック クラウドにあることを理由に、すべての処理をそこへ移す案を出しています。現地ログではローカル アラームが継続しましたが、クラウドのみを使うプロトタイプでは接続が戻るまでアラームを検知できませんでした。プライベート クラウド チームによると、クラスターはローカル応答目標を満たすには遠すぎます。フィールド デバイスのストレージは限られ、現在のエッジ ホストには永続ディスクと定期パッチ適用の時間枠があります。証拠に合う配置判断は何ですか。また、何を中央に残すべきですか？
応答時間が重要な収集、アラーム判定、上限付きのバッファーはエッジに置き、ディスク上限と復旧試験を明確にします。WAN 復旧後にサマリーとフリート全体のレポートを中央サービスへ送ります。プロトタイプの結果から、クラウドのみではローカル応答要件を満たせず、プライベート クラスターも提示された遅延目標を満たさないことが分かります。エッジ配置でもパッチ適用と容量管理は必要です。計画したパッチ適用時間枠を維持し、バッファー使用量を監視します。
:::

## まとめ
- Edgeはdata近くで処理し、接続停止中のlocal応答を支援します。
- Public、private、hybrid cloudは所有と接続環境を示します。
- Bare metal、VM、containerは分離とライフサイクルの特性が異なります。
- hardware、OS、永続性、運用要件に実行形態を合わせます。
- 展開環境で停止、復旧、更新、rollbackを試験します。
