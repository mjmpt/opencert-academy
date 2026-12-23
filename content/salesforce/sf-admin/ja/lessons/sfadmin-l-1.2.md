---
id: sfadmin-l-1.2
exam: sf-admin
exam_version: "Exam guide aligned to the Summer '25 release (read 2026-12-11)"
objective_ids: [sf-1.2]
lang: ja
title: "ユーザー、List View、Homepage レイアウトの構成"
summary: "最小権限の User License、Profile、Permission Set 設計と、List View および Lightning Home Page の構成を学びます。"
origin: ai-draft
sources:
  - url: https://trailhead.salesforce.com/content/learn/modules/administrator-certification-prep-setup-and-objects/get-started-with-administrator-certification-prep
    title: "Get Started with Administrator Certification Prep (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Platform Administrator Certification", "Configuration and setup"]
  - url: https://trailhead.salesforce.com/credentials/administrator
    title: "Salesforce Certified Platform Administrator (Trailhead)"
    checked: 2026-12-11
    expect: ["Salesforce Certified Platform Administrator", "Certified Platform Administrators are Salesforce pros"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief プロビジョニングチケット: 最小権限で 12 名の新規サポートエージェントを追加する
月曜日の朝に、繁忙期対応のサポートエージェント 12 名が着任します。サポートマネージャーからは、Case の閲覧、Account の電話番号編集、週次 SLA ダッシュボードの実行ができるよう「Sarah のユーザーレコードをコピーしてほしい」と依頼されました。しかし Sarah はチームリードであり、Permission Set によって Case の `Modify All` と `Export Reports` が付与されているため、そのまま複製するのは危険です。12 名全員に対して適切な Salesforce User License を割り当て、最小限のベース Profile を設定し、追加業務は Permission Set および Permission Set Group で付与したうえで、ログイン情報を渡す前に実効アクセスを検証する必要があります。
:::

## User License、Profile、Permission Set は階層で機能する

Salesforce のすべてのユーザーレコードには、**User License を必ず 1 つ**(例: `Salesforce`、`Salesforce Platform`、`Identity`)と、**Profile を必ず 1 つ**割り当てる必要があります。User License は契約上そのユーザーがアクセスできる標準アプリケーションやオブジェクトを決定します。Profile はログイン時間、ログイン IP 範囲、デフォルトアプリケーション、Page Layout 割り当て、Record Type アクセスといったベースラインの既定値を定義します。

現代の Salesforce 管理におけるベストプラクティスは、**最小限の Profile と Permission Set の組み合わせ**です。Profile は数が少なく広い役割ベース(例: `Standard Support Base`)に保ち、具体的な機能権限は **Permission Set** と **Permission Set Group** で付与します。Permission Set は常に加算的に機能するため、似たような Profile を大量に作る(Profile sprawl)ことなく、1 人のユーザーへ複数の Permission Set を重ねて割り当てられます。もし繁忙期のメンバーだけに 1 四半期限定で Account の電話番号編集を許可したい場合、専用の Permission Set を割り当てれば他のユーザーに影響せず安全に付与と回収ができます。

| アクセス層 | ユーザーあたりの数 | 主な用途 |
|---|---|---|
| **User License** | 必ず 1 つ | 利用可能な Salesforce 機能(Sales、Service、Platform)の決定 |
| **Profile** | 必ず 1 つ | ログイン時間、IP 範囲、デフォルトの Record Type、Page Layout、基本アプリ |
| **Permission Set** | 0 個以上(加算) | 個別のオブジェクト CRUD、FLS、システム権限、アプリ例外 |
| **Permission Set Group** | 0 個以上 | 複数の Permission Set を再利用可能な職務ペルソナへ束ねる |
| **Muting Permission Set** | Permission Set Group 内 | 束ねた Permission Set から継承した特定権限を除外する |

冒頭のシナリオにおける典型的な落とし穴が、チームリードのアカウントをそのまま複製してしまうことです。Sarah の Permission Set 割り当てまでコピーすると、12 名の臨時エージェントに Case の `Modify All` と `Export Reports` が渡ってしまい、業務範囲を大きく超えて顧客データが露出します。

## Permission Set で最小権限アクセスを評価する

12 名のサポートエージェントをオンボードする前に、加算的な Permission Set がオブジェクト権限とどのように作用するか確認しましょう。削除権限や大量レポートエクスポート権限を与えずに、Case の閲覧と Account 電話番号の更新だけを許可する最小ルールを有効にします。

```oca-lab
{
  "id": "sfadmin-l-1-2-user-license-access",
  "type": "policy",
  "title": "季節サポート担当者の最小権限ポリシー監査",
  "prompt": "季節サポート担当者が Case を参照し Account.Phone を編集でき、Case 削除とレポート一括エクスポートを拒否する最小ルールだけを有効にしてください。",
  "trademark": "Illustrative workflow schematic based on Salesforce documentation. Salesforce is a trademark of Salesforce, Inc. OpenCert Academy is not affiliated with or endorsed by Salesforce.",
  "rules": [
    {
      "id": "base-read-cases",
      "effect": "ALLOW",
      "subject": "seasonal_agent",
      "action": "case:Read",
      "resource": "Case",
      "enabled": true
    },
    {
      "id": "ps-edit-account-phone",
      "effect": "ALLOW",
      "subject": "seasonal_agent",
      "action": "account:Edit",
      "resource": "Account.Phone",
      "enabled": false
    },
    {
      "id": "lead-delete-case",
      "effect": "ALLOW",
      "subject": "seasonal_agent",
      "action": "case:Delete",
      "resource": "Case",
      "enabled": true
    },
    {
      "id": "ps-deny-export-reports",
      "effect": "DENY",
      "subject": "seasonal_agent",
      "action": "report:Export",
      "resource": "Reports",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "担当者が割当済みサポート Case を参照する",
      "subject": "seasonal_agent",
      "action": "case:Read",
      "resource": "Case",
      "expect": "ALLOW",
      "explain": "ベースサポート Permission Set が Case の Read 権限を付与します。"
    },
    {
      "label": "確認中に担当者が Account.Phone を更新する",
      "subject": "seasonal_agent",
      "action": "account:Edit",
      "resource": "Account.Phone",
      "expect": "ALLOW",
      "explain": "限定スコープの Account.Phone Edit Permission Set ルールを有効化します。"
    },
    {
      "label": "担当者が Case レコードを削除しようとする",
      "subject": "seasonal_agent",
      "action": "case:Delete",
      "resource": "Case",
      "expect": "DENY",
      "explain": "最小権限を徹底するため、クローンしたチームリードの Delete ルールを無効化します。"
    },
    {
      "label": "担当者がレポート CSV データをエクスポートしようとする",
      "subject": "seasonal_agent",
      "action": "report:Export",
      "resource": "Reports",
      "expect": "DENY",
      "explain": "顧客データの一括ダウンロードを防ぐため Export Reports を拒否します。"
    }
  ]
}
```

## ログインセキュリティ、Username の一意性、Password Policy を管理する

Salesforce の **Username** は、自社組織内だけでなく**すべての Salesforce 本番組織全体でグローバルに一意**である必要があり、メールアドレス形式に従わなければなりません(Sandbox では実際のメールアドレスと一致していなくても構いません)。パスワードリセットや確認コード、各種通知はユーザーの **Email** 項目宛てに送信されます。

アクセスセキュリティは Profile の **Login IP Ranges** と **Login Hours** で制御します。Profile レベルで Login IP Ranges を設定すると、指定範囲内の認証では確認チャレンジを省略でき、範囲外からのログインは完全に拒否されます。これと混同しやすいのが Setup の **Network Access(Trusted IP Ranges)** です。Trusted IP Ranges は組織全体に適用され、既知 IP からの多要素認証や確認コードを省略する機能にすぎず、範囲外 IP からのログインをブロックすることはありません。

## 整理された List View と Home Page レイアウトを設計する

新規エージェントの業務の大半は **List View** と **Home Page** から始まります。`My Open Priority Cases` のように目的を絞ったチーム専用 List View を作成し、公開範囲を慎重に設定しましょう。作成中は **Only I can see this list view** を選び、全社共通のものだけ **All users can see this list view** にし、特定チーム向けは **Share list view with groups of users** で Role や Public Group を指定します。**Manage Public List Views** 権限を絞ることで、List View 一覧が雑然とするのを防げます。

ここで見落としやすい仕様として、List View に表示されるのは共有モデル上で既にアクセス権を持つレコードだけである点を押さえてください。List View を共有するのは**フィルター条件と列レイアウト**だけであり、元レコードのアクセス権そのものを広げるわけではありません。

**Home Page** については、Lightning App Builder で App と Profile ごとに最適な Lightning Home Page レイアウトを割り当てます。これにより、サポートエージェントはアクセス権のない営業パイプラインではなく、担当 Case チャートや最近の項目、SLA アラートにログイン直後から到達できます。

:::warning Profile の Login Hours は稼働中セッションも即座に遮断する
Profile の Login Hours は単なる目安ではなく厳密に強制されます。ピーク対応や深夜跨ぎのシフトで許可時間帯を外れると、新規ログインが拒否されるだけでなく、次のページ更新時に操作がブロックされます。
:::

:::predict 新規オンボードのサポートエージェントが、オフィス外のカフェからログインを試みました。会社は Setup の **Trusted IP Ranges** にオフィス VPN だけを設定しています。何が起きますか。
ログインはブロックされません。Trusted IP Ranges は既知 IP での本人確認チャレンジを省略するだけです。信頼されていない IP からは MFA や確認コードによる本人確認を求められ、確認を通過すればログインできます。
:::

## 月曜日の朝までに準備完了を確認する

サポートマネージャーへプロビジョニング完了を報告する前に、**Company Information** でライセンス残数を確認し、予備バッファを割り込まずに 12 ライセンスを確保できたことを確かめてください。Setup で有効化されている場合は、新しく作成したユーザーの 1 人に対して **Login As** を実行し、意図した Home Page、タブ、List View が正しく表示されることと、Delete ボタンや Export Reports 操作が見えないことを確認します。今後の繁忙期メンバーも同じ手順で追加できるよう、割り当てた Permission Set Group と Role を記録して残してください。

## 拡張性のために Permission Set Group と Muting Permission Set を使う

チーム規模が 1 グループを超えると、入社手続きのたびに 5 つも 6 つも個別の Permission Set を割り当てる運用はミスを招きます。**Permission Set Group** を使えば、関連する Permission Set(例: `Case_Base`、`Account_Phone_Edit`、`SLA_Dashboard_Viewer`)を `Support_Agent_PSG` のような 1 つの職務ペルソナへまとめられます。グループを 1 つ割り当てるだけで、含まれるすべての権限が自動的に付与されます。

ある特定の役割に Permission Set Group の 95% の権限が必要だが、カスタムオブジェクトの `Delete` や `Export Reports` のような機密操作 1 つだけは除外したい場合、グループを解体して似たような Permission Set を作り直す必要はありません。そのグループ内に **Muting Permission Set** を追加すれば、グループ割り当て対象ユーザーについて該当権限だけを抑止でき、元の Permission Set は他チーム向けにきれいなまま再利用できます。

各 Permission Set Group について、担当業務チーム、四半期レビュー日、内包する Permission Set の一覧を組織のガバナンス表に記録しておきましょう。監査時に 20 個もの Setup 画面を行き来することなく、どのユーザーがなぜその権限を持つのか即座に追跡できます。

次回以降のメンバー受け入れ前に Sandbox でリハーサルする際は、本番とまったく同じ License、Profile、Permission Set Group を割り当てたテストユーザーを 1 名作成します。そのユーザーでログインし、List View、Lightning Home Page、Report Folder、Case 編集が問題なく動作する一方で、削除アクション、レポートの一括エクスポート、Setup 画面が露出していないことを最後まで確認してください。

:::exam-lens License、Profile、Permission Set、Trusted IP の違いを押さえる
ユーザーごとに License と Profile は各 1 つです。Permission Set は加算式であり、Profile の複製よりも優先されます。**Muting Permission Set** は Permission Set Group 内で不要な継承権限を取り除きます。**Trusted IP Ranges** は確認チャレンジを省略するだけであり、範囲外ログインを完全に拒否するのは **Profile Login IP Ranges** です。
:::
