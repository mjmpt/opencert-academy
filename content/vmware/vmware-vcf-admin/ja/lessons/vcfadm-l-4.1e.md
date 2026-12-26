---
id: vcfadm-l-4.1e
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.1
- vmware-vcf-admin-4.2
title: 既存vCenterデプロイメントを検証、インポートする
summary: インベントリ範囲、互換性を確認し、Workload Domainとして登録された結果を検証します。
scenario: A company has an existing vCenter with three clusters and wants to manage one VCF workload domain through its new VCF instance. The
  owner expects to select a single cluster, but the import workflow scope and network readiness have not been reviewed.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/07/03/vcf-9-0-deployment-pathways/
  title: Deployment Pathways for VMware Cloud Foundation 9
  checked: 2026-12-18
  expect:
  - all clusters within the vcenter server are imported
  - nsx is deployed as part of the conversion process if it is not already present
  - import a vcenter deployment into vcf
- url: https://blogs.vmware.com/cloud-foundation/2026/02/05/how-to-converge-a-vmware-vsphere-environment-to-vmware-cloud-foundation-9-0/
  title: How to Converge a VMware vSphere Environment to VMware Cloud Foundation 9.0
  checked: 2026-12-18
  expect:
  - the vcenter will be added as a workload domain
  - configuration changes to support the import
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
会社には3つのクラスタを管理する既存vCenterがあります。新しいVCFインスタンスで1つのVCF Workload Domainとして管理したいと考えています。所有者は1クラスタだけを選択できると想定していますが、Importの対象範囲とネットワーク準備状況はレビューされていません。

既存vCenterデプロイメントをVCFへImportすると、稼働中ワークロードを維持したまま環境をVCF管理下へ移行できます。インベントリ範囲が重要です。VCF 9 Deployment Pathwaysの記事は、vCenter内のすべてのクラスタがインポートされWorkload Domainの一部として構成されると記載します。Import前にそのvCenterが管理するすべてのクラスタとオブジェクトを確認し、結果のドメイン境界が組織の意図に合うか確認します。
:::

## 知っておくこと

### ImportとConvergeの到達先は異なる

Importは既存vCenter環境を、すでにあるVCFインスタンスのWorkload Domainとして追加します。Convergeは、まだ管理プレーンが構成されていない場合に既存vSphere環境を再利用し、VCFインスタンスのManagement Domainにします。両操作は到達先の境界が異なるため、同じ手段として置き換えられません。

開始前に現在インベントリと最終的な所有者を対応付けます。VCF Management Domainがすでにある場合、既存vCenterはWorkload Domain Importの候補になります。対象を管理基盤にする場合はConverge経路を評価します。対象vCenter、クラスタ、NSXコンポーネントを記録します。結果を既存Fleetの1ドメインとして管理するか、新VCFインスタンスとするかレビューします。

### インベントリ範囲にはvCenter上の全クラスタが含まれる

文書化されたVCF 9 Import経路は、選択したvCenter配下のすべてのクラスタをWorkload Domainへインポートします。影響範囲には本番、開発、Edge、特殊用途クラスタが含まれる場合があります。vCenterが管理するすべてのクラスタ、ホスト、データストア、ネットワーク構成、リソース予約、ワークロード重要度を棚卸しします。望む管理境界が1クラスタだけなら、標準vCenter Importがクラスタ単位の範囲だと思わないでください。

アプリケーション所有者とvCenter管理者に対象範囲を確認します。クラスタが同じWorkload Domainのライフサイクルと所有モデルを共有できるか判断します。異なる変更時間帯やセキュリティ境界のクラスタが混在する場合はImport前に対処します。各クラスタの名前と、結果ドメインに含める理由を示したドメイン対応表を用意します。

### 対応互換性と接続チェックを実施する

ホストモデル、ファームウェア、ESXバージョン、ストレージ、ネットワーク構成を、対応するVCFリリースと照合します。Deployment Pathways記事はvSphere、vSAN、NSXのさまざまな組み合わせに対する幅広い相互運用性を示しますが、個別環境は互換性と構成チェックに合格する必要があります。計画ガイドはデプロイ前の最終確認として構成、互換性、接続性チェックを挙げています。

対象全クラスタのストレージ方式と健全性を確認します。記事はvSAN設計や、NFS、VMFS on FC、iSCSIなど外部ストレージのImport対応を説明します。実際のリリース要件、ホスト数、データストアパス、ポリシー準備状態を検証します。物理ネットワーク、vDS/VLAN対応、NSX状態、IP割当、DNS、NTP、必要ポートを確認します。「対応ストレージ形式」と「このインベントリが検証済み」を同一視しないでください。

VCF 9経路の説明によると、既存環境にNSXがない場合、Import処理でNSXをデプロイすることがあります。ホスト準備、ネットワーク設計、運用責任への影響を確認します。すでにNSXがあれば、バージョンと構成がImport経路でサポートされているか検証します。操作前後に予想されるネットワーク状態を記録します。

### 変更前の状態と変更記録を保存する

開始前に現在のvCenterインベントリ、クラスタ所属、ホスト状態、ストレージ構成、ネットワーク構成、アラームを記録します。公式検証ワークフローを実行し、出力を保存します。阻害要因を解決し、残る警告があれば理由を記録します。変更時間帯、関係者連絡先、バックアップ/復旧計画、処理停止基準を確認します。

Import経路は既存インフラをVCF管理下へ取り込むことを目的としますが、構成変更がないという意味ではありません。処理でホストを準備したり、管理コンポーネントを展開したりする場合があります。自動化される作業と、vSphere、ストレージ、ネットワークチームが所有する前提条件を運用チームに共有します。ワークロード所有者へ予定する保守影響を伝えます。

| 確認項目 | 重要な理由 | 判断の証拠 |
|---|---|---|
| ImportまたはConvergeの到達先 | 管理対象ドメインと所有者が異なる | ソースvCenterとVCFインスタンス/ドメイン対応表 |
| vCenter上の全クラスタ | Import範囲が依頼対象より広い場合がある | 照合済みインベントリと所有者承認 |
| ホスト/ソフトウェア互換性 | 非対応バージョンや構成が管理を阻害し得る | 互換性/構成レポート |
| ストレージとネットワーク | 全クラスタに利用可能で対応構成の経路が必要 | データストア健全性、VLAN/NSX計画、DNS/NTP、ポート確認 |
| NSX状態 | 処理中にNSXを展開または構成する場合がある | 対応バージョンと操作前後のネットワーク設計 |
| 復旧と停止条件 | ワークロード保護とインシデント切り分け | 承認済み変更計画と検証チェックポイント |

## 実務での手順

既存vCenterは本番、開発、Edgeクラスタを管理しています。VCFチームはWorkload Domainとしてインポートしたいと考えています。

1. 対象VCF Management Domainがすでに存在し、Importが意図した到達先であることを確認します。
2. vCenterインベントリを記録し、ワークフローに含まれる全クラスタを特定します。
3. 各クラスタ所有者から、共有Workload Domainのライフサイクルと保守モデルについて承認を得ます。
4. ホスト/ソフトウェア互換性、ストレージ形式と健全性、NSX状態、ネットワーク、DNS、NTP、ファイアウォールポートを検証します。
5. 対応事前確認ワークフローを実行し、失敗/警告をレビューします。阻害項目を解決し、許容した残存リスクを記録します。
6. バックアップ/復旧対応と停止条件を確認します。予定する管理変更と検証をアプリケーション所有者へ共有します。
7. 対応VCFワークフローからImportを開始し、ホスト準備とドメイン登録を監視します。
8. 想定クラスタすべてが新Workload Domainに表示され、ホスト/ストレージが正常で、VCF Operationsにドメインが見えることを検証します。
9. ワークロード健全性を確認し、ライフサイクル、ネットワーク、ストレージ、vCenter運用の新しい責任者を特定します。

インベントリ範囲が広すぎる場合はImport前に停止し、対応する方法でvCenterまたはドメイン境界を再設計します。Importウィザードがクラスタを暗黙に除外すると思って続けないでください。検証でネットワークまたはホストの問題が報告されたら、ソース環境で修正してから再実行します。並行する手動構成は作成しません。

:::predict 事前チェックで1つのクラスタに互換性警告が出ていますが、チケットには対象クラスタが1つだけ記載されています。インポートを進められるかどうかは、どの証拠で判断しますか？
ソースvCenter上の全クラスタを含む実際のインポート範囲を確認し、警告対象が範囲内か、対応互換性要件を満たすかを検証します。チケットの記載だけでは範囲を限定できません。照合済みインベントリ、互換性レポート、所有者の承認を根拠に判断します。
:::

```oca-lab
{
  "id": "vcfadm-41e-import-scope-branch",
  "title": "Importの境界を明確にする",
  "type": "branch",
  "start": "boundary",
  "nodes": {
    "boundary": {
      "prompt": "事前チェックでは、vCenter vc-prod-02 に3つのクラスタが表示されています。承認済み変更にはC1だけが記載され、インベントリにはC2とC3もあります。最初に何をしますか？",
      "choices": [
        {
          "label": "変更依頼にC1とあるので、そのまま進める。",
          "verdict": "avoid",
          "outcome": "未確認のインベントリに影響する可能性があります。",
          "explain": "チケットの記述が限定的でも、事前チェックで報告された広いインベントリ範囲は変わりません。"
        },
        {
          "label": "完全なインベントリ範囲と承認済みImportの境界を、責任者の記録と照合してから進める。",
          "verdict": "best",
          "outcome": "Importを判断する前に対象範囲が明確になります。",
          "explain": "事前チェックは3クラスタすべてを対象にしています。チケットだけでは、C2とC3が除外対象なのか、意図せず含まれているのか判断できません。",
          "next": "compatibility"
        }
      ]
    },
    "compatibility": {
      "prompt": "範囲を確認した後、C1に互換性の警告があります。他のクラスタは対象外と確認済みです。判断を確定するには、どの証拠が必要ですか？",
      "choices": [
        {
          "label": "C2とC3が対象外なので、警告は問題ないと判断する。",
          "verdict": "avoid",
          "outcome": "C1に関する未解決の指摘が残ります。",
          "explain": "無関係なクラスタを除外すれば範囲は狭まりますが、C1の警告は解消されません。"
        },
        {
          "label": "警告の正確な内容を記録し、責任者とともに対応する互換性判定と必要な修正を確認する。",
          "verdict": "best",
          "outcome": "影響を受けるクラスタと記録されたチェックに基づいて判断できます。",
          "explain": "警告は対象オブジェクトごとに評価する必要があります。範囲が明確でも、警告が解消するわけではありません。"
        }
      ]
    }
  }
}
```

:::warning よくある誤り
- ImportとConvergeが同じ種類の到達先を作ると思う。
- 複数クラスタのvCenterで標準Importが1クラスタだけを選択すると期待する。
- 1クラスタでワークロードが稼働済みという理由で互換性チェックを省く。
- vSAN、NFS、FC、iSCSI環境はすべて自動的に互換性があると思う。
- VCF Import処理中にNSXが展開または準備される可能性を無視する。
- 各クラスタ所有者が共有ドメインのライフサイクルと変更時間帯を承認する前に開始する。
- Importをインフラ準備のないインベントリ登録だけと考える。
:::

:::exam-lens 試験で確認する点
- vCenterをWorkload DomainにImportする経路とManagement DomainへConvergeする経路を区別する。
- VCF 9 Importは選択vCenterが管理する全クラスタを対象にすることを理解する。
- Import前の互換性、ストレージ、ネットワーク、DNS/NTP、NSX確認を選択する。
- 登録後に全クラスタとコンポーネントをVCFインスタンスで検証する。
:::

## まとめ

- Importは既存vCenterを確立済みVCFインスタンスのWorkload Domainとして追加します。
- 文書化されたImport範囲にはそのvCenter内の全クラスタが含まれます。
- 開始前にソースインベントリ、ホスト互換性、ストレージ、ネットワーク、NSX状態を確認します。
- 事前確認結果、所有者承認、復旧基準、変更前インベントリを保存します。
- Import後は全クラスタ、健全性、VCF Operationsインベントリ、運用責任を検証します。
