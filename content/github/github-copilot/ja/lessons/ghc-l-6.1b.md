---
id: ghc-l-6.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.1
lang: ja
title: 出力の所有権、契約上の保護、および制限
summary: GitHub Copilot の提案の所有権、生成コードに対する顧客の責任、Copilot Copyright Commitment の適用要件を理解します。
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/github-copilot-management-and-customizations/
  title: Management and customization considerations with GitHub Copilot (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - contractual protections in github copilot
  - disabling matching public code
  - github copilot plans
- url: https://docs.github.com/en/site-policy/github-terms/github-terms-for-additional-products-and-features
  title: GitHub Terms for Additional Products and Features (GitHub Docs)
  checked: 2026-12-18
  expect:
  - github generative ai services terms
  - microsoft's product terms
  - section j
- url: https://docs.github.com/en/copilot/responsible-use/inline-suggestions
  title: 'Application card: GitHub Copilot inline suggestions (GitHub Docs)'
  checked: 2026-12-18
  expect:
  - public code matching
  - limitations
  - human review
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief シナリオ
企業向けソフトウェアベンダーの法務顧問が、全社利用を承認する前に Copilot Business の導入を審査しています。顧問から、次の3つの直接的な質問を受けました。GitHub は Copilot の提案を使って作成されたコードの著作権やライセンス上の所有権を主張するのか、オープンソースの作者が Copilot の生成コードは自分のリポジトリに似ていると主張した場合、どうなるのか、組織が契約上の IP 保護を維持するには、どの技術設定を有効にしておく必要があるのか、という質問です。出力の所有権、顧客の責任、契約上の保護について、正確に説明する必要があります。
:::

## 知っておくべきこと

### Copilot の出力に関する所有権と責任

GitHub Copilot の各プランにおいて、GitHub の規約は次の2つの基本原則に基づいています。

1. **自分のコードと採用した提案の所有権は保持されます**: GitHub は、Copilot の提案や、リポジトリ内に作成されるその結果のコードの所有権を主張しません。プロンプトへの応答として生成され、プロジェクトに組み込まれた出力は、該当する GitHub Generative AI Services Terms、Microsoft 経由で購入した場合の Microsoft Product Terms、または個人プランに適用される GitHub Terms of Service の Section J に従い、あなたに帰属します。
2. **リリースする内容に対する責任は引き続き負います**: 生成 AI の出力は確率的であり、最終的なコードベースはあなたが所有するため、マージやソフトウェアの配布前に、コードの正確性、セキュリティ、ライセンスとの適合性、プロジェクト要件への準拠を確認する全責任は、**引き続きあなたにあります**。

### 契約上の保護と Copilot Copyright Commitment

Microsoft と GitHub の **Copilot Copyright Commitment**（商用 Copilot サービスに対する契約上の IP 補償保護の一部）に基づき、次のように定められています。

- **対象となるもの**: GitHub Copilot の使用またはその生成出力に基づく著作権侵害（または対象となる IP 侵害）を理由として、第三者が適格な商用顧客を提訴した場合、GitHub/Microsoft は、適用される商用規約に基づいて顧客を弁護し、その結果生じた不利な判決または和解にかかる費用を負担します。
- **適用対象者**: 保護の対象は、商用の生成 AI / 製品規約が適用される**有料の商用プランおよびエンタープライズプラン**（**Copilot Business** や **Copilot Enterprise** など）です。Copilot Free などの無料プランや、商用規約の適用外となる管理されていない個人利用は対象外です。
- **必須の緩和策（ガードレールを有効にしておく必要があります）**: IP 補償の対象であり続けるには、顧客は**組み込みの安全フィルターと必須の緩和策を無効にしてはなりません**。具体的には、**Suggestions matching public code** フィルターを有効（`Block`）に保ち、コンテンツフィルターを順守し、著作権で保護された第三者の著作物や侵害にあたる著作物を Copilot に意図的に再現させるプロンプトを入力しないこと、また、使用権のない入力を提供しないことが必要です。

### 出力に関する実務上の制限と法的保護策

商用プランに契約上の IP 保護があっても、エンジニアリングチームは出力の実務上の境界を理解する必要があります。

- **短いコード片の独自性は保証されません**: 標準的なイディオム（5行の `for` ループや一般的なソート用比較関数など）は、何千ものプロジェクトで自然に同一の形で使われています。約150文字の重複フィルターは、些細な表現ではなく、実質的に逐語的またはほぼ逐語的な一致を対象とします。
- **フィルターが適用されないサーフェス、またはブロックが無効な場合**: 組織が `Suggestions matching public code` を `Allow` に切り替えた場合や、`Block` モードが適用されないサーフェスやツールを使用する場合、開発者は `[Public Code References]` の引用を確認し、一致したコードブロックを採用する前にライセンスとの適合性（たとえば GPL と MIT/Apache）を検証する必要があります。
- **著作権法は法域によって異なります**: GitHub は出力に対する権利を主張しませんが、人間による十分な創作的関与を伴わない純粋な AI 生成テキストについては、著作権登録に関する法域ごとの違いが生じる可能性があります。人間によるエンジニアリング設計、編集、選別が引き続き重要です。

| トピック | 商用 Business / Enterprise | 個人 Free / Pro | 運用上の要件 |
| --- | --- | --- | --- |
| GitHub は Copilot の出力を所有するか | いいえ。顧客が「Your Code」を所有 | いいえ。ユーザーが「Your Code」を所有 | ユーザー / 組織はレビューと QA に引き続き責任を負う |
| Copilot Copyright Commitment / IP 補償 | 商用規約に基づき対象 | 商用エンタープライズ補償の対象外 | Business/Enterprise の商用契約を通じて購入する |
| 公開コード一致フィルター（`Block`） | 補償の必須緩和策 | ユーザーが設定可能（プロプライエタリな作業では `Block` を推奨） | エンタープライズ / 組織ポリシーレベルで `Block` に設定しておく |
| 意図的な侵害 / 悪意ある入力 | 保護対象外 | Acceptable Use / Terms で禁止 | 著作権で保護されたコードを逐語的に求めるプロンプトを決して入力しないよう、開発者をトレーニングする |

## 実務での仕組み

次の4つの具体的なガバナンス手順により、組織が契約上の保護を完全に維持し、所有権の記録を明確に保てるようにします。

1. **エンタープライズレベルで `Suggestions matching public code` を `Blocked` に固定する**: **Enterprise > AI controls > Copilot > Policies** を開き、**Disabled** を選択します（これは一致する公開コードがブロックされ、個々の組織が許可できないことを意味します）。これにより、すべてのライセンスで必須の緩和策が有効な状態に保たれます。
2. **安全フィルターとコンテンツフィルターをそのまま維持する**: プロキシフィルターや有害コンテンツフィルターを回避しようとしないでください。また、GitHub が管理する Copilot の保護策の外部にプロンプトを転送する、未承認のサードパーティ製ラッパーを有効にしないでください。
3. **許容されるプロンプトの入力方法について開発者をトレーニングする**: 社内のエンジニアリングガイドラインに、エンジニアは使用許諾を得ていない第三者の専有コードを決して貼り付けてはならず、Copilot に「library X を逐語的に再現して」と依頼してはならないことを明記します。
4. **オープンソースのサンドボックスで `Allow` をテストする場合、ライセンス上のリスクを確認する**: 独立したオープンソースのラボ組織で意図的に `Allow` モードを使用する場合は、提案されたコードブロックをコミットする前に、エンジニアに `[Public Code References]` のログを確認させ、ライセンスとの適合性を確かめるよう求めます。

これら4つの管理策を、セキュリティおよび法務の承認メモに記録してください。請求経路に応じた正確な適用規約へのリンク（`GitHub Generative AI Services Terms` または `Microsoft Product Terms`）と、エンタープライズポリシーの監査スナップショット（`action:copilot`）も併記します。

### 実例診断: 出力の所有とレビュー責任を分ける

Copilotが変更に関与した場合、チームは2つの点を明記すべきです。適用される規約のもとで受け入れたコードの所有者は誰か、リリース前の確認責任者は誰かです。出力の所有と開発者の責任は別の原則です。ユーザーが出力を所有するという主張から、コードの正しさ、安全性、プロジェクトライセンスとの互換性、リリース適格性は証明できません。ツールにレビュー責任が移ることもありません。

商用プランに関する質問では、Copyright Commitmentを適用する前にプランと適用規約を確認します。必要な公開コード一致の緩和策や、明示されたその他の保護策が有効であることを確認し、法的解釈は指定された法務担当者に回します。コミットメントがすべての出力、プラン、法域、紛争を対象にすると約束してはいけません。運用メモにはプラン種別、ポリシー状態、レビュー証拠、規約の参照先など事実を記録します。契約上の保証として推測を記録しないでください。

その後のコードレビューでは成果物に焦点を当てます。差分、生成されたテスト、依存関係、利用可能な公開コード参照、セキュリティ上の指摘を確認します。テストで裏付けられない動作は作成者に説明を求めます。チームが別のオープンソースサンドボックスで Allow を意図的に試す場合は、その作業を独自コードの作業と分け、ライセンスレビューの手順に従います。契約上の制御と人による技術確認を結び付けますが、どちらか一方を他方の代わりにしてはいけません。

:::predict 証拠: 商用ライセンスでは公開コードフィルターがブロックされていますが、差分には認可分岐のテストがなく、作成者は会社がコードを所有するからリリース可能だと言っています。どの結論が証拠に基づいていますか。
ポリシーの証拠は明示された緩和策を示しますが、コードの正しさやリリース準備完了は証明しません。マージ前に認可動作とそのテストをレビューします。所有権や契約上の保護策は、コードを検証する開発者の責任に代わるものではありません。
:::

:::warning よくある落とし穴
- **商用の Business/Enterprise 組織で `Suggestions matching public code` を `Allow` に設定しながら、IP 補償が無条件に適用されると思い込むこと**: 必須の公開コードフィルターを無効にすると、Copilot Copyright Commitment の重要な適用条件が満たされなくなります。
- **商用製品の作業に Copilot Free や個人用 Pro ライセンスを使用すること**: 無料プランやコンシューマープランには、エンタープライズ向けの管理者コントロールや、商用の契約上の IP 補償がありません。
- **GitHub が Copilot によって生成されたコードを所有すると考えること**: GitHub は、生成された提案の所有権を明示的に否定しています。テスト、ライセンス、リリースに対する責任は顧客にあります。
- **Copilot Copyright Commitment が意図的な侵害も対象にすると考えること**: Copilot に特定の著作権保護対象コードベースを複製させるプロンプトを入力したり、ライセンスのない入力を与えたりすると、保護の対象外になります。
- **`Allow` が有効なサーフェスでライセンスの引用を無視すること**: 警告された GPL-3.0 の一致コードをプロプライエタリなクローズドソースリポジトリに採用すると、回避可能なライセンス汚染を招きます。
:::

:::exam-lens 試験の重点
- **顧客は** Copilot 生成コードの**所有権を保持し**、その検証、テスト、リリースに対する**全責任を負う**ことを理解します。
- **Copilot Copyright Commitment** / 契約上の IP 保護について理解します。有料の商用プラン（**Copilot Business** と **Copilot Enterprise**）に適用され、無料プラン / コンシューマープランには適用されません。また、意図的な不正使用を避け、**組み込みの安全緩和策**（特に公開コードと一致する提案のブロック）を有効にしておくことが条件です。
- 各プランに適用される規約（`GitHub Generative AI Services Terms`、`Microsoft Product Terms`、GitHub Terms of Service の `Section J`）を特定します。
:::

## まとめ

- GitHub は Copilot の提案や、それによって作成されたコードの所有権を主張しません。開発者と組織は、リリースするすべてのコードに引き続き責任を負います。
- 商用プラン（Copilot Business と Enterprise）には、必須のガードレールが有効な場合、Copilot Copyright Commitment に基づく契約上の IP 保護が含まれます。
- 公開コード一致を `Block` に設定しておき、意図的な侵害を避けることは、補償の対象となるための必須条件です。
- 契約上の保護には、コンテンツ除外、CodeQL、依存関係レビュー、人間によるピアレビューなどの技術的管理策を必ず組み合わせてください。
