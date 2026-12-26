---
id: vcfadm-l-2.5d
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-2.5
title: SupervisorとVKSサービスを運用、トラブルシューティングする
summary: 症状からSupervisor、名前空間、クラスタ、ネットワーク、ストレージの各層を調査します。
scenario: After a routine change, a VKS application cannot mount its persistent volume and the Kubernetes API responds slowly. The vSphere administrator
  sees the Supervisor as Running. The operations team must identify the failing layer and restore service without making unrelated platform changes.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2026/08/13/operationalizing-vmware-cloud-foundation-control-plane-for-kubernetes-workloads/
  title: Operationalizing VMware Cloud Foundation Control Plane for Kubernetes Workloads
  checked: 2026-12-18
  expect:
  - dual-perspective visibility
  - pods, services, and deployments using kubectl
  - storage policies
- url: https://blogs.vmware.com/cloud-foundation/2025/07/16/vmware-cloud-foundation-9-0-purpose-built-for-app-modernization/
  title: 'VMware Cloud Foundation 9.0: Purpose-Built for App Modernization'
  checked: 2026-12-18
  expect:
  - cloud-native storage (cns)
  - persistent volumes
  - csi (container storage interface)
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
origin: ai-draft
---

:::brief シナリオ
定例変更後、VKSアプリケーションが永続ボリュームをマウントできず、Kubernetes APIの応答も遅くなりました。vSphere管理者にはSupervisorがRunningと表示されます。運用チームは無関係な変更を避けて障害層を特定し、サービスを復旧させます。

Supervisor、VKS、アプリケーションの健全性は関連しますが、それぞれ別の状態です。SupervisorがRunningならプラットフォーム制御プレーンが動作していることを示します。しかし各VKSクラスタ、名前空間リソース、ストレージClaim、ネットワーク経路、アプリケーションが正常とは限りません。症状を適切な層までたどり、vSphere側とKubernetes側の状態を照合します。
:::

## 知っておくこと

### 2つの運用ビューを使う

vSphere管理者はSupervisor健全性、基盤VMオブジェクト、名前空間リソース使用量、インフラ条件を監視します。Kubernetes担当者は`kubectl`などの承認済みインターフェイスを使い、クラスタノード、Pod、Service、イベント、PersistentVolumeClaimを調べます。2つのビューで確認できる内容は異なります。基盤VMが正常でもノードがKubernetesへ参加した証拠にはなりません。Kubernetes Podのエラーだけではデータストア障害と断定できません。

最初に影響を受ける名前空間、VKSクラスタ、ノード、ワークロード、症状が始まった時刻を記録します。その時刻をプラットフォーム変更、クラスタアップグレード、ストレージポリシー変更、ネットワーク変更、アプリケーションリリースと比較します。複数サブシステムを一度に変更せず、症状に応じて調査層を選びます。

### APIとノード準備状態を調べる

Kubernetes APIが遅い、または利用できない場合、1つのワークロードクラスタだけか複数クラスタに影響するか確認します。Supervisor状態と対象VKS制御プレーンを調べ、続けてワーカーノード準備状態と最近のクラスタイベントを確認します。vSphereでは各対象ノードをVM健全性、ホスト配置、リソース状態と照合します。CPU/メモリ競合、データストア遅延、ホストネットワーク接続性、最近の配置またはメンテナンスイベントを調べます。

制御プレーンが正常でワーカー1台だけがNotReadyなら、クラスタ全体を再起動する前に該当VMとホスト経路を調査します。ノードがReadyでもアプリケーション要求が失敗する場合は、Pod状態、Serviceエンドポイント、DNS、ポリシー、アプリケーションを調べます。影響範囲の最小層へ絞ることで、不要な停止を抑えます。

### ストレージClaimとマウントを調べる

Kubernetes PersistentVolumeClaimは、KubernetesとvSphereのストレージ統合を通じて提供されます。Cloud Native Storage（CNS）とCSIはKubernetesストレージ要求をvSphereストレージへ接続します。StorageClassやポリシーが利用できない、名前空間にポリシーアクセスがない、容量不足、基盤データストア不健全などの理由でClaimがPendingのままになることがあります。

KubernetesからPVC状態とイベントを確認します。StorageClass、要求サイズ、名前空間権限、ストレージポリシー対応を検証します。vSphereでポリシー準拠、データストア健全性、使用可能容量を確認します。ボリュームがBind済みでもマウントに失敗する場合は、ノード接続、VM/ホストイベント、CSIコンポーネント状態を調べます。データ保持と復旧への影響を理解せずClaimやボリュームを削除しないでください。

データ経路はアプリケーションPod、PVC、CSI要求、CNSプロビジョニング、vSphereストレージポリシー、データストアの層を通ります。Pending Claimはプロビジョニング、ポリシー、容量を示す場合があります。Bind済みClaimのマウントエラーは接続、ノード、ストレージ経路を示す場合があります。変更前にイベント詳細で区別します。

### ネットワークとサービス接続を調べる

接続症状では送信元、宛先、プロトコル、ポート、期待経路を特定します。Podとノードが意図したネットワーク構成を持つことを確認します。ワークロードクラスタのネットワークコンポーネントとSupervisorで選択したネットワークスタックを調べます。VPC接続では必要に応じてVPCサブネット、VPCゲートウェイ、Transit Gateway、外部接続をたどります。VDS設計ではポートグループ、VLAN、ホストアップリンク、上流スイッチ経路を検証します。

APIまたはIngress接続ではロードバランサーエンドポイント、アドレスプール、サービス健全性、経路広告を調べます。Kubernetes APIへ到達できてもアプリケーションIngressが正常とは限りません。反対に、ノードがReadyでもIngressコントローラーやバックエンドエンドポイントだけが原因でサービスに失敗する場合があります。Serviceエンドポイントとロードバランサー状態をネットワークポリシーやファイアウォールの証拠と比較します。

### リソース境界と変更を監視する

名前空間クォータによって新しいノード、Pod、ボリュームを作成できないことがあります。スケジューリング失敗をプラットフォーム障害と決めつける前に、実際の使用量とクォータ状態を確認します。CPUとメモリに余裕があっても、ストレージクォータやポリシーが永続Claimに影響する場合があります。名前空間上限、クラスタ容量、物理リソースの空き容量を区別して監視します。

計画アップグレードではSupervisor、VKSクラスタ、ノード、ストレージClaim、アプリケーションの基準状態を記録します。変更反映中は各層を監視します。ノードがReadyへ戻らない、またはClaimがBindされなくなった場合は、次の操作を止め、具体的なイベントと基盤リソースを調査します。状態を理解してサービス健全性が回復してから再開します。

| 症状 | 最初に確認する証拠 | 調査する可能性の高い層 |
|---|---|---|
| SupervisorがRunningではない | Supervisor状態と有効化条件 | クラスタ前提またはSupervisor基盤 |
| VKS APIが遅い | 制御プレーンとノード条件、リソース競合 | VKS制御プレーン、ホスト、ネットワーク |
| WorkerがNotReady | Kubernetesノード条件と基盤VM健全性 | ノードVM、ホスト、ネットワーク、容量 |
| PVCがPending | Claimイベント、StorageClass、クォータ、ポリシー準拠 | 名前空間ストレージ、CSI/CNS、容量 |
| PVCはBind済みだがマウント失敗 | Podイベント、CSI状態、ノード接続 | CSI、ノード、ホスト、データストア経路 |
| APIは動くがアプリIngress失敗 | Serviceエンドポイント、ロードバランサー、経路/Firewall | Ingress、Service、ネットワークポリシー、バックエンド |

## 実務での手順

アプリケーションチームから、ClaimがBindされずデータベースPodがPendingになると連絡がありました。他のワークロードは利用でき、SupervisorはRunningと表示されます。

1. 対象vSphere Namespace、VKSクラスタ、PVC、StorageClass、要求サイズ、最初の失敗時刻を記録します。
2. Kubernetesイベントから、Claimがプロビジョニング、ポリシー、クォータ、容量のどれを待っているか判断します。
3. vSphere Namespaceに意図したストレージポリシーが割り当てられ、要求ボリューム用のクォータがあることを確認します。
4. ポリシー準拠、データストア容量、健全性を検証します。
5. CSI状態を確認し、PVC要求をCNSおよびvSphereストレージ記録と比較します。
6. 名前空間への正しいポリシー割り当てや承認済み容量の確保など、確認済みの問題だけを修正します。
7. ClaimがBindされ、Podがボリュームをマウントし、データベースが正常になることを確認してからインシデントを閉じます。
8. 根本原因と証拠を記録し、次回変更レビューで同じ前提漏れを検出できるようにします。

ClaimがBind済みでもPodがマウントできない場合は、Pending時と同じプロビジョニング確認を繰り返さず、ノード接続とCSIイベントを調べます。マウント成功後もデータベース要求が失敗する場合は、Pod準備状態、Serviceエンドポイント、アプリケーションログを調査します。リソース経路を一層ずつ進めます。

:::predict 定例変更の後、API応答遅延とボリュームのマウント失敗が同時に発生しました。SupervisorはRunningです。最初にSupervisorサービスを再起動すべきですか？
いいえ。現在の状態を記録し、Kubernetes APIとワークロードのイベントをVKSクラスタ、名前空間、ストレージの証拠と照合します。マウント失敗はストレージ経路またはClaimを示しますが、API遅延には別の原因があり得ます。共有制御プレーンを広範囲に変更する前に、発生時刻と各層の健全性を比較します。
:::

```oca-lab
{
  "id": "vcfadm-25d-layer-health-branch",
  "title": "API遅延とマウント失敗を切り分ける",
  "prompt": "無関係なプラットフォームサービスを変更せず、同時に発生した症状を照合します。",
  "start": "symptom-scope",
  "nodes": {
    "symptom-scope": {
      "prompt": "定例変更後、VKSアプリケーションで永続ボリュームのマウント失敗とKubernetes APIの応答遅延が報告されました。SupervisorはRunningと表示されています。最初の診断では何を行いますか？",
      "choices": [
        {
          "label": "発生時刻を記録し、Kubernetesイベント、対象Claim、VKSの状態を調べ、SupervisorとvSphereストレージの証拠と照合する。",
          "verdict": "best",
          "outcome": "症状を層と発生時刻で切り分けられる",
          "explain": "SupervisorがRunningであることは、健全性を示す指標の一つにすぎません。Claimとイベントの証拠からマウント経路を絞り込み、時刻を照合してAPI遅延と同じ原因か判断できます。",
          "next": "storage-followup"
        },
        {
          "label": "2つの症状が同時に発生したため、Supervisorサービスをすぐに再起動する。",
          "verdict": "avoid",
          "outcome": "広範囲の再起動で証拠が不明瞭になる",
          "explain": "2つの症状は別々の原因である可能性があり、現在の状態はSupervisorの障害を示していません。共有制御プレーンを変更する前に証拠を保全し、関連する層を確認します。"
        }
      ]
    },
    "storage-followup": {
      "prompt": "KubernetesイベントではClaimがボリュームを待機中ですが、他の名前空間ではAPI応答時間は正常です。管理者は次に何を調べるべきですか？",
      "choices": [
        {
          "label": "SupervisorがRunningなので、すべての名前空間のストレージポリシーを変更し、APIの問題も解決済みとして閉じる。",
          "verdict": "avoid",
          "outcome": "証拠が示す範囲を超えている",
          "explain": "単一のClaimだけでは、すべての名前空間を変更する根拠になりません。Supervisorの状態でもAPI遅延は説明できないため、別の証拠を集めて解決する必要があります。"
        },
        {
          "label": "対象名前空間のストレージポリシーとClaimの対応関係を、基盤となるvSphereの容量と経路の健全性まで追跡し、API症状は別件として記録する。",
          "verdict": "best",
          "outcome": "ボリュームの証拠から範囲を絞ったストレージ経路が分かる",
          "explain": "待機中のClaimはマウント問題を直接示す証拠です。他の場所でAPI応答が正常なら、プラットフォーム全体のAPI障害という説明は弱まります。名前空間のストレージ経路を調べ、遅延は別に調査します。"
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning よくある誤り
- SupervisorがRunningであることを、すべてのVKSクラスタやアプリケーションが正常な証拠とする。
- 対象ノード、Claim、イベントを確認する前にSupervisorやクラスタ全体を再起動する。
- データ保持と復旧への影響を確認せずPVCやボリュームを削除する。
- CPUに空きがあればストレージクォータとデータストア容量も足りると思う。
- ノード状態またはKubernetes APIだけでアプリケーションIngressを調査する。
- ネットワーク、ストレージ、ロールを同時に変更し、原因を不明確にする。
- ノードやストレージClaimに未解決エラーがあるままアップグレードを続ける。
:::

:::exam-lens 試験で確認する点
- Supervisor、vSphere、Kubernetesビューを使って障害層を切り分ける。
- PVCプロビジョニングをStorageClass、CSI/CNS、ポリシー、データストアに沿って追跡する。
- 制御プレーン、ノード準備状態、アプリケーションサービス健全性を区別する。
- クラスタまたは名前空間設定を変更する前にクォータと容量を検証する。
:::

## まとめ

- Supervisor健全性はすべてのVKSクラスタやアプリケーションの正常性を保証しません。
- KubernetesイベントをvSphere VM、ホスト、ポリシー、データストアの証拠と照合します。
- PVCプロビジョニング失敗とボリュームマウント失敗はストレージ経路の異なる段階で起きます。
- 選択したSupervisorネットワークスタックに沿ってネットワークとIngress症状を追跡します。
- 影響層が不明な場合は変更を止め、復旧を確認してから完了します。
