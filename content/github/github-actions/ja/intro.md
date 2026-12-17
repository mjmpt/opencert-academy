---
exam: github-actions
lang: ja
domain_names:
  gha-author: "ワークフローの作成と管理"
  gha-consume: "ワークフローの利用と障害対応"
  gha-actions: "アクションの作成と保守"
  gha-enterprise: "企業での GitHub Actions 管理"
  gha-secure: "自動化の保護と最適化"
level: アソシエイト
summary: リポジトリ間で GitHub Actions のワークフローと再利用可能なアクションを構築、トラブルシューティング、保護します。
audience: YAML を読み、リポジトリの変更をレビューでき、GitHub Actions Certification の取得を目指す管理者と開発者。
goal: トリガーから成果物まで実行を追跡し、共有ランナー、認証情報、リリースを保護する制御を選択します。
topics:
- イベント、ワークフロー構文、ジョブ、再利用可能なワークフロー
- 実行ログ、成果物、トラブルシューティング
- アクションのメタデータ、入力、出力、バージョン管理
- 組織のポリシーとランナーの管理
- トークンの権限、サプライチェーンの制御、ワークフローの効率化
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Workflow triggers are events that cause a workflow to run
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
  title: Reuse workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Learn how to avoid duplication when creating a workflow by reusing existing workflows
---

あるリポジトリではリリースワークフローが成功しますが、別のリポジトリでは失敗します。どちらも同じアクションを使用しています。まずトリガーとなるイベントを確認し、入力とトークンの権限を比較して、ランナーのログを調べ、最初の失敗箇所を特定します。

ワークフローを作成し、実行されなかったり失敗したりした実行を診断し、繰り返し使用するステップをアクションとしてパッケージ化するタイミングを判断します。このコースでは、共有ランナーの管理、組織のポリシー、ビルド成果物、リリース制御についても扱います。テスト用リポジトリで権限を限定して変更を確認してから、チーム全体に展開してください。
