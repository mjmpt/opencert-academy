---
id: vcfadm-l-4.1b
exam: vmware-vcf-admin
exam_version: 2V0-17.25 Exam Guide, November 2026
lang: ja
objective_ids:
- vmware-vcf-admin-4.1
title: VCF向けにサイトとデプロイ入力を準備する
summary: VCF Installerの実行前にハードウェア、ネットワーク、DNS、NTP、ソフトウェア入力を検証します。
scenario: A deployment team has a change window to create a VCF 9 instance. The host list is complete, but the network worksheet has two unresolved
  VLAN assignments and no confirmed DNS records. The team must decide whether the environment is ready to deploy.
sources:
- url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
  title: Planning a Successful VMware Cloud Foundation 9.0 Deployment
  checked: 2026-12-18
  expect:
  - planning and preparation
  - configuration, compatibility and connectivity checks
  - choose the most suitable deployment pathway
- url: https://blogs.vmware.com/cloud-foundation/2025/07/03/vcf-9-0-deployment-pathways/
  title: Deployment Pathways for VMware Cloud Foundation 9
  checked: 2026-12-18
  expect:
  - vcf installer appliance
  - minimum of 4 hosts for the management cluster
  - management domain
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
デプロイチームはVCF 9を新規作成する変更時間帯を確保しました。ホスト一覧は完成していますが、ネットワークワークシートに未確定のVLANが2つあり、DNSレコードも確認されていません。環境がデプロイ可能か判断する必要があります。

VCFのデプロイは物理ホスト、vSphere、ストレージ、ネットワーク、ID、管理コンポーネントを連携するワークフローです。Installerは物理接続の欠落やホストデータの不整合を補正しません。デプロイ時間帯の前に設計上の疑問を解決し、入力を検証します。準備状況を適切にレビューすると、保守時間帯を消費する再試行やインベントリの部分的な状態を減らせます。
:::

## 知っておくこと

### 入力を確定する前にデプロイ経路を選ぶ

VCF 9には、新規VCFインスタンスのデプロイ、既存Fleetの拡張、既存vCenterのConverge、vCenterデプロイメントのImportという経路があります。選択した経路によって、管理対象と既存vSphere環境の状態が決まります。新規デプロイはManagement Domainを作成します。Convergeは既存環境をManagement Domainとして再利用します。Importは既存環境をすでにあるインスタンスのWorkload Domainとして追加します。Fleet拡張では共通Fleet管理の下に別のVCFインスタンスを追加します。

これらを互換性のあるInstaller選択肢として扱わないでください。現在のvCenter所有者、すでにVCFが存在するか、対象クラスタ、変更後に管理する環境を確認します。変更記録には対象VCFインスタンス、ManagementまたはWorkload Domain、vCenter、クラスタ、ロールバック範囲を記載します。

### 物理ホストと互換性を検証する

各ホストのモデル、プロセッサ、メモリ、ネットワークアダプター、ストレージアダプター、ファームウェア、ESXバージョンを棚卸しします。Broadcom Compatibility Guideと対応VCF部品表に照らします。同一クラスタのホストは選択設計を満たし、ファームウェアとアダプター構成が一貫している必要があります。ESXが起動できたことだけを、VCFスタック全体のサポート証明にしないでください。

新規VCF 9インスタンスのManagement Clusterには、文書化された最小ホスト数要件があります。Deployment Pathwaysの記事は新規Management Clusterに最低4ホストと記載しています。別の経路やストレージトポロジーには個別のホスト要件があります。ある設計の最小値を別の設計に流用せず、選択モデルの現行ガイドを確認します。管理アプライアンスと障害復旧のための容量も確保します。

### アドレスと名前解決を設計する

必要に応じてESX管理、vMotion、ストレージ、ホストオーバーレイ/トランスポート、アプライアンス管理、ワークロード接続のアドレス計画を作成します。VLANまたはネットワークをトラフィック種別へ割り当て、MTUを経路全体で確認します。スイッチポート、アップリンク、LACP設定、物理ルーティングが設計と一致することを確認します。管理、既存ワークロード、ルーティングネットワークと重複する範囲を使わないでください。

必要なコンポーネントのDNSレコードと逆引きを作成します。Installerまたはデプロイネットワークから正引きと逆引きを確認します。NTPソースと時刻同期も検証します。名前解決の不一致や大きな時刻ずれは証明書発行、認証、コンポーネント通信に失敗を起こします。各エンドポイントの承認済みFQDN、IP、ゲートウェイ、DNS、NTPを管理された1つのワークシートへ記録します。

### ストレージとソフトウェアの準備を確認する

選択したハードウェアと経路でサポートされるManagement Domainストレージ方式を選びます。VCF 9デプロイガイダンスは、対応構成を条件にManagement ClusterでvSAN、NFS、VMFS on Fibre Channelを示しています。変更前に必要ストレージデバイス、パス、ゾーニング、データストア容量、互換性を確認します。選択ストレージ設計は耐障害性と今後のライフサイクル操作にも影響します。

必要なVCFソフトウェアを取得し、公式情報に基づいてバージョンとチェックサムを確認します。Installerと各コンポーネントのバージョン互換性、ライセンス、資格情報、証明書、パスワード要件を確認します。既存vCenterインベントリを使う経路では構成情報を収集し、変更前に対応する検証ワークフローを実行します。指摘事項を解消まで追跡し、生成レポートを保存します。

| 準備領域 | デプロイ前に検証 | 保存する証拠 |
|---|---|---|
| 経路と範囲 | 新規、Converge、Import、Fleet拡張 | インスタンス、ドメイン、vCenter、クラスタを記した承認設計 |
| ホスト | ハードウェア、ファームウェア、アダプター、ESX、台数 | 互換性レビューと整合済みホスト一覧 |
| ネットワーク | VLAN、MTU、アップリンク、IP範囲、経路 | レビュー済みネットワークワークシートとスイッチ準備状況 |
| サービス | DNS、逆引き、NTP、証明書、資格情報 | デプロイネットワークからの名前解決と時刻検証 |
| ストレージ | 対応トポロジー、デバイス、パス、容量 | 互換性とデータストア準備状況のレビュー |
| ソフトウェア | Installerとコンポーネントのバージョン、ライセンス | 検証済みパッケージ一覧とチェックサム |

## 実務での手順

チームは4ホストのManagement Clusterを持つ新規VCFインスタンスをデプロイします。2ホストの管理アドレスがDNSに登録されておらず、ストレージチームはNFSエクスポート経路を確認していません。

1. 新規VCFデプロイであることを確認し、Management Domainと初期Workload Domain計画を記録します。
2. 各ホストのモデル、ファームウェア、アダプター、ESXビルドを現行互換性要件と照合します。
3. ネットワークチームに管理/ストレージVLAN、スイッチポート、MTU、アップリンク、ゲートウェイ、必要経路を確認してもらいます。
4. デプロイネットワークからホストとアプライアンスの正引き/逆引きDNSを作成、試験します。NTP到達性と時刻一致を確認します。
5. ストレージ担当者にNFSエクスポート準備、ネットワーク経路、権限、容量を確認してもらいます。未検証のデータストア経路で開始しません。
6. VCF Installerとコンポーネントのバージョン、ライセンス、資格情報、証明書を確認します。パッケージ検証証拠を保存します。
7. ホスト、ネットワーク、DNS、NTP、ストレージ、ID担当者とパラメータシートを確認します。未解決依存項目は変更時間帯の開始阻害要因として明示します。
8. 準備記録が完成してからInstallerを開始し、ワークフロー出力を監視して保存します。

DNSとストレージが未確定のまま変更時間帯になった場合、本番設計に一時値を入れず、デプロイを延期します。計画外の値は後続ライフサイクル操作で維持すべき記録と依存関係を作ります。再現可能なデプロイはウィザード内の即興ではなく、管理された入力から始まります。

:::predict ホスト一覧は完成していますが、2つのVLAN割り当てとDNSレコードが未確認です。保守時間帯を守るため、仮の値を使うべきですか？
いいえ。ネットワークとDNSの入力を確定し、デプロイネットワークから検証するまでデプロイを保留します。仮の値はホストやアプライアンスに永続的な依存関係を作る可能性があります。作業票と検証記録を保存し、物理接続と名前解決に合った値をInstallerへ渡します。
:::

```oca-lab
{
  "id": "vcfadm-41b-deployment-readiness-branch",
  "title": "デプロイ入力の準備状況を判断する",
  "prompt": "未確認のVLANとDNSの証拠を使い、変更時間帯の扱いを決定します。",
  "start": "readiness-gate",
  "nodes": {
    "readiness-gate": {
      "prompt": "新しいVCFホスト一覧は完成していますが、2つのVLAN割り当てと必要なDNSレコードが未確認です。安全な準備判断は何ですか？",
      "choices": [
        {
          "label": "未解決のネットワークとDNS入力を阻害要因として記録し、担当者に確認してから、Installerの実行前にデプロイネットワーク上で名前解決を試験する。",
          "verdict": "best",
          "outcome": "実際の依存関係を反映したゲートになる",
          "explain": "ホスト一覧だけでは物理接続や名前解決の準備状況は分かりません。デプロイ指針では計画と構成の確認が求められるため、未確認の値は重大な阻害要因です。",
          "next": "evidence-review"
        },
        {
          "label": "予約した時間帯にInstallerを開始できるよう、一時的なVLAN IDとホスト名を入力する。",
          "verdict": "avoid",
          "outcome": "一時値がプラットフォームの依存関係になり得る",
          "explain": "Installerが進行しても、物理スイッチの設定やDNSが正しいとは確認できません。代替値がアプライアンスやホストの設定に残り、後続作業を複雑にする可能性があります。"
        }
      ]
    },
    "evidence-review": {
      "prompt": "ネットワーク担当者がVLANの対応関係とDNSレコードを確認しました。デプロイ前に変更記録へどの証拠を残すべきですか？",
      "choices": [
        {
          "label": "入力済みInstallerパラメータ画面のスクリーンショットだけを保存する。",
          "verdict": "avoid",
          "outcome": "パラメータ画面だけでは依存関係の準備を証明できない",
          "explain": "入力値が誤っている場合や到達不能な場合があります。スクリーンショットではDNS応答も、物理VLAN割り当てが設計と一致することも証明できません。"
        },
        {
          "label": "レビュー済みネットワーク作業票、デプロイネットワークからの正引きと逆引きの結果、他の準備確認と合わせた担当者の承認記録を保存する。",
          "verdict": "best",
          "outcome": "入力値を追跡し、再確認できる",
          "explain": "作業票には意図した値を記録し、名前解決の試験ではInstallerが使う経路を確認します。担当者の確認記録により、論理上の割り当てを物理環境と結び付けられます。"
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning よくある誤り
- 対象が新規インスタンス、既存環境の変換、Import済みWorkload Domainのどれか確認せずInstaller経路を選ぶ。
- ESXをインストールできたことだけでハードウェア互換性があると思う。
- 別の経路要件を確認せず、新規Management Domainの4ホスト最小値を流用する。
- デプロイ開始までDNS、逆引き、NTP、MTU、VLAN割当を未解決のままにする。
- パス、権限、容量、対応トポロジーを確認していないストレージを使う。
- ソフトウェアのバージョンを混在させたり、未検証メディアを保管したりする。
- ワークシート完成を物理ネットワーク/ストレージチームの作業完了証明とみなす。
:::

:::exam-lens 試験で確認する点
- 現在環境と目標VCF所有権に合わせてデプロイ経路を選ぶ。
- ホスト、ストレージ、ネットワーク、名前解決、ソフトウェアの準備確認を特定する。
- Management Domainの最小要件と経路固有の要件を選択設計ごとに確認する理由を理解する。
- 承認済みパラメータシートと検証結果をデプロイ前に使う。
:::

## まとめ

- VCF経路ごとに管理範囲とインベントリ所有者が異なります。
- デプロイワークフロー開始前にハードウェアとソフトウェア互換性を検証します。
- 物理ネットワーク、DNS、NTP、証明書、ストレージ準備を各担当者と確認します。
- ホスト台数は経路固有の要件として扱い、対象設計のガイドを確認します。
- 完成したワークシートと検証証拠を運用、ライフサイクル作業に引き継ぎます。
