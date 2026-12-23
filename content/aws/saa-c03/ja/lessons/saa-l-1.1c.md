---
id: saa-l-1.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: ja
title: "マルチアカウントセキュリティ: Organizations、SCP、Control Tower、Identity Center、フェデレーション"
summary: "アカウントのガードレールとユーザーアクセスを分離し、AWS Organizations 階層に沿って継承されたコントロールを検証します。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "AWS Organizations service control policies"
    checked: 2026-12-23
    expect: ["management account", "service control policies"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_rcps.html
    title: "AWS Organizations resource control policies"
    checked: 2026-12-23
    expect: ["maximum available permissions", "never grants permissions"]
  - url: https://docs.aws.amazon.com/controltower/latest/userguide/how-controls-work.html
    title: "How AWS Control Tower controls work"
    checked: 2026-12-23
    expect: ["detective", "proactive", "cloudformation hooks"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/permissionsetsconcept.html
    title: "Manage AWS accounts with IAM Identity Center permission sets"
    checked: 2026-12-23
    expect: ["permission set", "collection"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html
    title: "AWS CLI reference: list-policies-for-target"
    checked: 2026-12-23
    expect: ["attached directly", "service_control_policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 買収した 2 つの AWS アカウントを本番ガードレールに従わせる必要がある
ある企業が 2 つの AWS アカウントを使うサービスを買収しました。本番リソースは既存のログ記録とアクセスの設計に組み込む必要があります。開発者には専用サンドボックスでより広い実験用権限が必要です。監査人は、制限が組織単位（OU）から継承されているかどうか、適切なエンジニアがアカウントへアクセスできるか、そしてデプロイがブロックされたのか単に検出されただけなのかをどう見分けるかを尋ねています。
:::

## アカウントの境界と責任を定義する

AWS Organizations はアカウントを組織単位（OU）にグループ化します。まずは本番やサンドボックスといった共通要件でグループ化します。アカウントはリソース所有権を分離し、多くのサービスクォータと権限の境界を作ります。OU は共通ポリシー管理のためにアカウントをまとめます。異なる運用担当者やより強い分離が必要な場合は、ログアーカイブや監査などの責任ごとに別アカウントを維持します。アカウント作成、ポリシー変更、委任管理をどこで行うか定めてください。

マネージドなランディングゾーン構築と反復可能なアカウント登録が必要な場合は AWS Control Tower を使用します。Account Factory は標準化されたアカウントプロビジョニングを支援します。チームがアカウントを受け取る前に必要なベースラインリソース、認可済みロール、ログ設定を定義します。既存アカウントを登録する際は、既存リソースと設定をランディングゾーン要件と比較して互換性を確認します。移動前に正確な OU とガードレールを記録してください。アプリケーションによってはある OU で許可された権限が別の OU では制限されるため、先に文書化された経路をテストします。

| 質問 | 仕組み | 証跡 |
|---|---|---|
| このメンバーアカウント内の対象プリンシパルが最大で試行できる操作は何か | Service control policy | 直接および継承された SCP と、意図したプリンシパルでの検証済みリクエスト |
| 組織内の対象リソースで利用可能な権限は何か | Resource control policy | 対応サービス範囲とリソース側のガードレール |
| 割り当て済みロールでアカウントセッションを開始できる従業員は誰か | IAM Identity Center permission set と割り当て | グループ所属、アカウント割り当て、期待どおりのサインイン成功 |
| テンプレートでプロビジョニングする対応リソースが作成前にベースラインを満たすか | Control Tower のプロアクティブコントロール | テスト済みテンプレートの CloudFormation プロビジョニング結果 |
| すでにデプロイされたリソースがルールに準拠しているか | ディテクティブコントロール | 対応担当者が記録された検出結果またはコンプライアンス結果 |

## ガードレールと実際の権限付与を分離する

SCP はメンバーアカウント内の対象プリンシパルの最大権限を制限します。権限を付与するわけではありません。たとえば Identity Center の permission set が EC2 インスタンスの記述権限を与えても、OU ポリシーは承認済みデプロイ設計外のアクションを制限できます。Organizations の管理アカウント内のユーザーやロールは SCP の影響を受けません。ガードレールのテストにはメンバーアカウントで慎重に絞った練習用アイデンティティを使い、管理アカウントは必要な組織作業用に残してください。

RCP は組織内の対応リソースで利用可能な最大権限を設定します。RCP はアクセスにおけるリソース側の別ポリシータイプです。依存する前に現在の対応サービス一覧を確認してください。RCP 単体ではエンジニアにアクセス権を付与しません。リソース認可の変更は、権限を付与する IAM ポリシーや適用可能なアカウントレベルコントロールと一緒にレビューします。広いリソース範囲を持つコピー済みポリシーは、元の変更チケットに記載のないアプリケーションに影響する場合があります。サンドボックス OU から始め、承認済みアプリ経路と拒否されるリクエストをテストしてください。

IAM Identity Center の permission set は、割り当て済み AWS アカウントへアクセスするための再利用可能なポリシーの集合です。関連する permission set を用いて特定の業務グループを対象アカウントへ割り当てます。買収案件では、運用チームの本番読み取りアクセスとサンドボックスでのデプロイを分けて割り当てます。シングルサインオン成功はアイデンティティプロバイダーがユーザーを許可した証明にすぎません。割り当てセッションが対象アカウントで利用可能であり、別アカウントは割り当て外であることを確認してください。アイデンティティプロバイダーのグループ同期と MFA の状態を承認済みログイン手順に照らして確認します。

## 移動中に直接および継承されたポリシーを調べる

[Organizations の AWS CLI リファレンス](https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html#examples)には、アカウントに直接アタッチされた SCP を取得するサンプルがあります。この読み取り専用版は例示のメンバーアカウント ID を使い、識別子と名前を選びます。サンドボックス内の認可された組織管理セッションから実行してください。

```bash
aws organizations list-policies-for-target \
  --target-id 111122223333 --filter SERVICE_CONTROL_POLICY \
  --query 'Policies[].{PolicyId:Id,Name:Name}' --output json
```

直接アタッチ一覧は空かベースラインポリシーのみでも、さらに多くの制限が継承されていることがあります。アカウントの親 OU と組織ルートまでの各上位階層を調べてください。OU またはルート ID で同じコマンドを使い、各階層の直接アタッチを確認します。各ポリシーの適用ルールと条件を読んでください。アタッチ済みポリシー名だけではどの操作が許可されるか分かりません。階層、直接ポリシー ID、検証済みの正確な操作を変更記録に保持します。

たとえば本番 OU が承認済みリージョンでの読み取り専用監査ワークフローを許可し、サンドボックス OU には別のベースラインがあるとします。買収アカウントを移動する際はどの親ポリシーが変わるか確認し、その後そのアカウント内で承認済みの合成デプロイまたは読み取りを使って結果を検証します。ユーザーが使った permission set とリクエスト記録内のロールセッション ID を比較してください。操作が拒否された場合は、IAM 許可ステートメントと適用可能な組織ポリシー参照の両方をレビューに残します。メンバーアカウントの SCP が適用されるか判断するために管理アカウントからの再現に頼らないでください。

## 保証要件に合わせて Control Tower の動作を選ぶ

予防的コントロールは選択した操作を制限します。ディテクティブコントロールはルール違反の設定を持つデプロイ済みリソースを特定し、チームへ調査用の証跡を提供します。プロアクティブコントロールは CloudFormation によるプロビジョニング前に、対応リソース宣言を確認できます。選択した特定のコントロールの実装方法と、対象アカウントおよびリージョンを確認してください。エンジニアが別の経路でリソースを作成する場合、CloudFormation 向けプロアクティブコントロール単体ではそのデプロイ経路を検証できません。

アカウントの最初の本番デプロイをログ記録し、想定した中央ログ出力先がレコードを受信したことを確認します。ディテクティブ結果に対応する担当者と、一時例外を承認する担当者を割り当ててください。登録や OU 移動で必要権限が予期せず変わった場合に、アカウントを以前の承認済み状態へ戻す手順をリハーサルします。正しいラベルの付いたアカウントでもドリフトやグループ割り当て漏れが起こり得ます。観察されたアプリ動作とアカウントコントロールを添えてチケットを閉じます。

:::exam-lens 権限付与と組織レベルの制限を特定する
Organizations が階層を提供します。SCP と RCP が対応範囲で制限を設定し、Identity Center がユーザーとグループを permission set に割り当て、Control Tower がランディングゾーンのコントロールを提供します。結果のアクセスを判断する前に、継承ポリシー経路と実際のアカウントセッションを確認してください。
:::

## 移動を変更として記録する

移動前にアカウントのインベントリを取得し、両方の OU 経路でのポリシーアタッチを記録します。ワークロード所有者に、本番での読み取り専用確認と適切なテストアカウントでの通常のテストデプロイを実行してもらってください。他のアカウントが同じ経路へ進む前に、アプリ所有者が新しいガードレールによる失敗を特定できます。
