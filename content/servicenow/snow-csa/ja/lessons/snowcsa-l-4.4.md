---
id: snowcsa-l-4.4
exam: snow-csa
exam_version: "CSA Mainline Exam Blueprint KB0011554, updated January 2026"
objective_ids: [snc-4.4]
lang: ja
title: "Virtual Agent トピックとチャネルの活用"
summary: "実タスクを完了できる Virtual Agent トピックを設計し、失敗時は人間のエージェントへ円滑に引き継ぎ、デフレクション（呼量削減）を誠実に計測する方法を説明します。"
origin: ai-draft
sources:
  - url: https://www.servicenow.com/docs/r/conversational-interfaces/virtual-agent/create-virtual-agent-topic.html
    title: "Creating a Virtual Agent topic (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["create and modify Virtual Agent topics"]
  - url: https://www.servicenow.com/docs/r/it-service-management/now-assist-for-it-service-management-itsm/itsm-va-prebuilt-topics.html
    title: "ITSM Virtual Agent prebuilt topics (ServiceNow Docs)"
    checked: 2026-12-11
    expect: ["Check the status of your IT ticket"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief セルフサービス エスカレーション: Virtual Agent のチケット状況チャットがユーザーを行き止まりループに閉じ込めている
パスワード リセット チャットは週に何十件もの電話を削減できている一方、「IT チケットの状況を確認したい」と尋ねたユーザーは検証ループに陥り、有人エージェントに繋がることなくチャットを離脱しています。会話型セルフサービスを修正するには、構造化された **Virtual Agent Topics**、**早期入力検証**、**文脈を引き継ぐ Live Agent ハンドオーバー**、**マルチチャネル ID テスト**、および**誠実なデフレクション分析**が必要です。
:::

## ServiceNow における Virtual Agent Topics の仕組み

**Virtual Agent** は、**Virtual Agent Designer / Assistant Designer** 上でモジュール式の **Topics**（たとえば *「IT チケットの状況を確認する（Check the status of your IT ticket）」* や *「パスワードをリセットする」* といった 1 つの明確なユーザー目的を完了させるガイド付き会話）を使って構築・保守されるエンタープライズ会話ボットです。ServiceNow はアップグレードを通じてクリーンに維持される事前構築済み ITSM、HRSD、CSM の **Topic テンプレート**を提供しています。保護された標準トピックを直接書き換えたりゼロから複雑な対話を作ったりするのではなく、管理者は事前構築済み Topic を複製し、元のトピックは参照用に非アクティブまたは手付かずで残したまま、コピー側でプロンプト、検索条件、引き継ぎルールを調整します。

委任管理によってガバナンスを限定でき、フル プラットフォームの `admin` 権限なしでも `virtual_agent_admin`（およびスコープ付きトピック作成ロール）が Topics、Topic Categories、Setup Topics、会話設定を管理できます。すべての Topic は共通のキャンバス ノード群で構成されます。

| Topic 構成ブロック | 役割 | 設計不良の症状 |
|---|---|---|
| **User Input Prompts** | 1 ターンにつき 1 つの明確な情報を収集する（Text、Static Choice、Reference Choice、Boolean、Date/Time） | 最初に 5 個もの質問を並べてから検証に入ると離脱を招きます |
| **Early Validation & Lookup** | 分岐に入る直前にチケット番号やレコード所有権を検証する | ユーザーが労力を払った後で失敗すると電話問い合わせが増えます |
| **Bot Responses** | 構造化された Card、Link、Knowledge スニペット、または簡潔な状況確認を返す | 曖昧な返答は「更新が保存されたのか」をユーザーに不安にさせます |
| **Topic Blocks** | 複数 Topic 間で共有される再利用可能なミニ会話ブロック（Subflow に相当） | 15 個の Topic に同じ認証や検索フローをコピー＆ペーストしてしまいます |
| **Fallback & Live Agent Handover** | **会話履歴全文と収集した入力変数**を引き継いだまま人間のキュー（Agent Chat / Workspace）へ円滑にエスカレーションする | 文脈を落とすと、苛立ったユーザーが有人担当者にもう一度チケット番号を言い直す羽目になります |

### Setup Topics、Topic Blocks、早期チェックによる会話設計

会話型インターフェースは、単に幅を狭めた Web フォームではありません。1 回のルックアップも実行しないまま社員へ 6 回連続で質問を投げかければ、最初の入力が誤っていたときに途中で離脱されてしまいます。Topic は **1 ターン 1 問**、**ガイド付き選択肢**（ユーザーに `INC0048219` を暗記させる代わりに、本人が持つ実際の未解決チケット一覧を Dynamic Reference で提示）、そして**早期検証**を中心に設計してください。

ユーザーがレコードを入力または選択した時点で、すぐに**レコードの存在**と**ユーザーの認可**の両方を検証します。コメントや割り当てグループ詳細を表示する前に、操作中のユーザーが `caller_id`、`opened_by`、または許可された Watch list メンバーであるか（標準 ACL 境界を尊重して）確認してください。営業時間の確認、ユーザー拠点の検証、構造化された確認応答といった反復的なサブ会話は **Topic Blocks** に切り出します。Workflow Studio の Subflow と同様に、Topic Block は Inputs と Outputs を公開するため、共通の認証やフィードバック ロジックを 1 か所直すだけで呼び出し元のすべての Topic へ修正が反映されます。

### System Topics、NLU インテント一致、円滑な Fallback

個々の Topic の背後には、挨拶、Topic Discovery、エラー処理、**Fallback** を司る **System Topics**（Setup Topics で設定）の枠組みがあります。**Natural Language Understanding（NLU）** または **Now Assist** の会話検索が有効な場合、*「ノート PC のチケットはどうなっているか」* といったユーザーの自然文が Topic のインテントとエンティティに照合され、適切な Topic を自動起動したうえでチケット カテゴリなどのスロットまで事前入力します。

NLU の信頼度がしきい値を下回った場合、ユーザーが想定外の入力を 2 回繰り返した場合、あるいは明示的に *「人間と話したい」* と入力した場合でも、**Fallback Topic** が「理解できませんでした」という出口のないループを返してはなりません。代わりに、簡潔な確認選択肢（*「IT チケット状況確認、ソフトウェア申請、有人チャットのうちどれをご希望ですか」*）を 1 回提示し、直後に **Transfer to Live Agent** アクションへ繋ぎます。ServiceNow は有人チャットを **Advanced Work Assignment（AWA）** と **Agent Chat** キュー経由で **Service Operations Workspace** へルーティングするため、ボットの会話ログと収集済み変数を引き継ぐことで、有人担当者がユーザーに同じ説明を繰り返させる手間を省けます。

## マルチチャネル配信と誠実なデフレクション計測

- **チャネル**: Virtual Agent は、組織のライセンスと Conversational Integration 設定に応じて、**Service Portal / Employee Center Web Chat**、**Now Mobile**、および企業メッセージング チャネル（**Microsoft Teams**、**Slack**）で利用できます。Web Chat でテストした Topic がどこでもまったく同じように動くと決めつけないでください。リッチな HTML リンク、複数行カード、埋め込みフォームは Web Chat ではきれいに描画されますが、Teams や Slack ではカード レイアウトや文字数制限が厳しくなります。さらに外部チャネルは Teams や Slack のユーザー アカウントを一致する `sys_user` レコードへ結びつける **ユーザー ID マッピング**に依存するため、全有効チャネルで一般社員アカウントを使ってテストしない限り、未リンクや重複メールアドレスによる検索失敗を見落とします。
- **インテント調整とナレッジ連携**: すでに良質な公開ナレッジ記事が存在する操作方法の質問に対して、Topics を **AI Search / Knowledge Management** フォールバックと組み合わせることで無用な行き止まりを防げます。インシデント起票やチャット転送を提示する前に、上位の簡潔な KB カードと *「これで解決しましたか」* というフィードバック ステップを挟んでください。
- **誠実なデフレクション（呼量削減）分析**:
  - **会話開始（Conversation Started）はデフレクションではない**: チャット アイコンをクリックしただけ、挨拶を読んだだけ、2 回質問に答えて途中離脱したケースは接触試行であり、**削減されたサポート業務ではありません**。
  - **真のデフレクション（True Deflection）**: セルフサービス Topic を最後まで完了し（パスワード リセット完了、ロックされたアカウントの解除、チケット状況確認など）、ユーザーが解決を確認または正常終了し、かつ**追跡期間内に同じ問題でインシデントを起票したりサービス デスクへ電話したりしなかった**件数です。経営向け Conversational Analytics ダッシュボードのすぐ横に *Started*、*Completed*、*Abandoned*、*Transferred to Live Agent*、*Confirmed Deflected* の厳密な定義を明示し、Knowledge Feedback Tasks と同様に上位の途中離脱ノードを毎週監査してください。

```text
固定Topicの要件: ITチケット状況の確認
  1. 質問: チケット番号を尋ねる（またはReference Choiceで本人の未解決Incident一覧を表示）。
  2. 検証: レコードの存在とユーザーのread権限を早い段階で確認する。
  3. 応答: State、Assignment group、利用者に見える最新コメントをCardで表示する。
  4. 操作/終了: "Add a comment"または"Transfer to Live Agent"を提示する（transcriptとticket numberを添付）。
  5. テスト: 非管理者の社員としてService Portal web chatとMicrosoft Teamsの両方で確認する。
```

新しい Topic や更新した Topic を更新セットで昇格させる前には、非本番 `TEST` 環境で非管理者社員になりすまして上記の検証チェックリストを実行してください。正常系（未解決インシデントを 3 件持つユーザーと 0 件持つユーザー）と異常系（無効なチケット ID、閲覧拒否レコード、即座の有人チャット要求）の双方を、Web Chat と有効な Teams/Slack チャネルの両方でテストし、エスカレーション時に Agent Chat へ会話履歴全文とチケット変数が渡ることを確認します。

:::predict サインオフする前にこのダッシュボードの主張を評価してください:
Virtual Agent レポートで、今週の「チケット状況」会話開始数が `1,200` 件、途中離脱が `450` 件、Live Agent 転送が `350` 件、後続チケットなしの完了が `400` 件だったとします。報告スライドでは「1,200 件のコールを削減（デフレクト）」と主張しています。誠実なデフレクション件数は何件でしょうか。
最大でも **`400` 件**（後続チケットなしで完了したセルフサービス解決件数）です。途中離脱チャット（`450` 件）や Live Agent 転送（`350` 件）はサポート業務を削減**していません**。総開始件数をデフレクションとして報告すると、有人デスクのキューが増え続ける裏で壊れた Topic の問題が隠されてしまいます。
:::

:::warning ServiceNow CSA における Virtual Agent のよくある落とし穴
- **チャット吹き出しの中に 10 問のフォームを詰め込む**: プロンプトは 1 回 1 問に絞り、エラーの起きやすい自由入力ではなくできる限り Choice や Reference リストを使ってください。
- **Live Agent ハンドオーバー経路を持たない（または転送時に会話履歴を落とす）Topic を設計する**: ユーザーを直ちに電話キューへ追い返す行き止まりを作ってしまいます。
- **Service Portal Web Chat だけで Topic をテストする**: Teams や Slack などのメッセージング チャネルはユーザー ID マッピングとカード描画の扱いが異なります。有効な全チャネルを非管理者アカウントでテストしてください。
- **Conversation Starts を Deflection として数える**: デフレクション ROI を提示する前に、サービス オーナーと完了およびフォールバックの明確な定義を合意・公開してください。
- **事前構築済み ITSM Topics と Topic Blocks を無視する**: 一般的な IT タスクをゼロから組むのではなく、標準提供されている事前構築済み Topic を複製して調整してください。
- **チケット詳細を見せる前の所有権チェックを省略する**: 会話検索から制限付きインシデントが漏洩しないよう、認証済みチャット ユーザーにそのレコードの閲覧権限があることを必ず検証してください。
:::

:::exam-lens ServiceNow CSA 試験目標 snc-4.4 Virtual Agent チェックリスト
- **Virtual Agent Designer / Assistant Designer** における **Virtual Agent Topics**、事前構築済み ITSM Topics、**System / Fallback Topics**、再利用可能な **Topic Blocks**、および段階的プロンプトと早期検証設計を説明できること。
- 会話履歴と変数を Agent Chat / Workspace キューへ保持したまま引き継ぐ円滑な **Fallback** と **Live Agent ハンドオーバー**を設定できること。
- ID マッピングを含め稼働中のすべての **Channel**（Service Portal Web Chat、Now Mobile、Microsoft Teams、Slack）で Topic をテストし、**Starts**、**Completions**、**Transfers**、**誠実な Deflection** を区別できること。
:::
