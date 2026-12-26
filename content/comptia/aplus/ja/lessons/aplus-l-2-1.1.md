---
id: aplus-l-2-1.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.1]
lang: ja
title: "Windows エディション比較: Home、Pro、Enterprise、Education"
summary: "Windows 10 と 11 のエディションの違い、Pro 以上が必要な機能（ドメイン参加、BitLocker、グループポリシー、リモートデスクトップホスト、Hyper-V）、および法人向けのアップグレードとライセンス計画を解説します。"
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/whats-new/windows-11-requirements
    title: "Windows 11 requirements (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows 11"]
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/data-protection/bitlocker/
    title: "BitLocker overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["bitlocker"]
  - url: https://www.microsoft.com/en-us/licensing/default
    title: "Microsoft Licensing"
    checked: 2026-11-24
    expect: ["licensing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief シナリオ
ある小規模な保険代理店が、コストを抑えるために家電量販店でノート PC を 5 台購入しました。セットアップ当日、IT 担当者はそれらの PC を社内ドメインに参加させることができず、通常のメニューから BitLocker を有効にできず、リモートデスクトップで接続することもできません。5 台とも Windows 11 Home が搭載されていました。経営者は「同じ Windows なのになぜできないのか」「解決にいくらかかるのか」と尋ねています。このレッスンでは各エディションの違いと選び方を解説します。
:::

## 押さえておくべきこと

### 主なエディション

- **Home**: 一般消費者向け。基本的なデスクトップ機能、Microsoft Defender、Windows Hello、対応ハードウェアでのデバイス暗号化を含みます。ドメイン参加、グループポリシーエディタ、BitLocker の管理機能はなく、リモートデスクトップのホストにもなれません。
- **Pro**: 中小企業やパワーユーザー向け。Active Directory ドメイン参加および Microsoft Entra ID 参加、管理オプション付きの **BitLocker**、**グループポリシー**エディタ、**リモートデスクトップホスト**、**Hyper-V**、Windows サンドボックス、各種管理ツールのサポートが追加されます。
- **Pro for Workstations**: Pro に加え、より多くの CPU とメモリへの対応や ReFS ファイルシステムなど、ハイエンドハードウェア向け機能を備えます。
- **Enterprise**: ボリュームライセンス契約のある組織向け。アップデート制御やアプリケーション制御などの高度なセキュリティと管理機能、長期サービスオプションが追加されます。
- **Education**: Enterprise と同等の機能を、教育機関向けライセンスで提供します。

### 機能比較

| 機能 | Home | Pro | Enterprise / Education |
|---|---|---|---|
| Active Directory ドメイン参加 | 不可 | 可 | 可 |
| グループポリシーエディタ (`gpedit.msc`) | 不可 | 可 | 可 |
| BitLocker ドライブ暗号化（完全な管理） | 不可（対応機器でのデバイス暗号化のみ） | 可 | 可 |
| リモートデスクトップホスト（接続の受け入れ） | 不可 | 可 | 可 |
| Hyper-V | 不可 | 可 | 可 |
| Windows サンドボックス | 不可 | 可 | 可 |
| 高度なアップデートおよびアプリ制御ポリシー | 限定的 | 一部対応 | 完全対応 |

すべてのエディションがリモートデスクトップの**クライアント**（他の PC への接続元）にはなれます。**ホスト**（接続先）になれるのは Pro 以上のみです。

### 32 ビットと 64 ビット

Windows 11 は 64 ビット版のみです。Windows 10 には 32 ビット版がありましたが、使用できる RAM は約 4 GB までに制限されます。32 ビットから 64 ビットへの移行にはクリーンインストールが必要です。

### アップグレードパス

- **Home から Pro**: **設定 > システム > ライセンス認証** で Pro のプロダクトキーを入力するかアップグレードを購入することで、インプレースアップグレードが可能です。再インストールは不要で、アプリやデータも保持されます。
- **Windows 10 から Windows 11**: ハードウェア要件（TPM 2.0、Secure Boot 対応の UEFI、サポート対象 CPU、4 GB RAM、64 GB ストレージ）を満たしていればインプレースアップグレードが可能です。
- **Pro から Enterprise**: ボリュームライセンスまたはサブスクリプション認証によって切り替えます。

### ライセンス形態

Windows ライセンスには、**リテール版**（別の PC へ移行可能）、**OEM 版**（出荷された機器に紐づく）、および組織向けの**ボリュームライセンス**があります。企業はライセンスの購入証明を保管しておく必要があります。ライセンス未認証のコピーは認証を求める警告を表示し、個人用設定が制限されます。

### 機能更新プログラムとサービス期間

Windows には毎月の品質（セキュリティ）更新プログラムと、定期的な機能更新プログラムが提供されます。各バージョンにはサービス終了日（End of Servicing）があります。サポート終了日を過ぎたバージョンを使い続けると、セキュリティ更新を受け取れません。

### エディションとバージョンをすばやく確認する方法

どの PC でも `winver` を実行するとエディション、バージョン、ビルド番号を示すダイアログが表示され、**設定 > システム > バージョン情報**でも確認できます。ビルド番号からどの機能更新プログラムが適用されているかが分かり、Microsoft は各バージョンのサービス期間スケジュールを公開しています。PC 台数が多い場合は、管理ツールや `Get-ComputerInfo` の出力を収集する短い PowerShell スクリプトを使えば、1 台ずつ机を回って確認する何時間もの作業を省けます。

## 実際の仕組み

保険代理店の 5 台のノート PC への対応手順は次のとおりです。

```text
1. Check edition: Settings > System > About -> "Windows 11 Home"
   or: winver
2. Buy Windows 11 Pro upgrade licenses (or use volume licensing)
3. Settings > System > Activation > Change product key -> enter Pro key
4. Restart; confirm "Windows 11 Pro" in Settings > System > About
5. Join the domain: Settings > Accounts > Access work or school > Connect,
   or System Properties (sysdm.cpl) > Computer Name > Change
6. Enable BitLocker; store recovery keys in the directory
7. Enable Remote Desktop for IT support where policy allows
```

PowerShell からエディションを確認するコマンドは次のとおりです。

```text
PS> Get-ComputerInfo | Select WindowsProductName, WindowsVersion, OsArchitecture
WindowsProductName  WindowsVersion  OsArchitecture
Windows 11 Pro      2009            64-bit
```

購買プロセスには「業務用の PC は最初から Pro 搭載モデルを選ぶか、法人向けチャネルを通じて購入すること」という注意書きを追加します。

### 用途別のエディション選定

| 利用者 | 適したエディション | 理由 |
|---|---|---|
| 家庭ユーザー、家族用 PC | Home | シンプルで低コスト |
| ドメイン参加する中小企業の社員 | Pro | ドメイン参加、BitLocker、グループポリシー |
| 大規模組織 | Enterprise | 高度なセキュリティと集中管理 |
| 学校や大学 | Education | 教育機関向けの Enterprise 相当機能 |
| 多コア搭載のエンジニアリングワークステーション | Pro for Workstations | 拡張ハードウェアと ReFS への対応 |

新しい顧客環境を引き継ぐ際は、すべての PC のエディションとバージョンを棚卸しします。エディションが混在していると見落とされがちな隠れたコストになります。Home 端末は他の端末と同じ方法では管理できず、バックアップやセキュリティポリシーの適用から漏れやすいためです。

さらに、アップグレード計画はサポート終了後ではなく終了前に立てます。次のサポート対象バージョンを動かせないハードウェアの PC を一覧化し、買い替え予算を組み、業務側と入れ替え時期を合意します。サポート対象とサポート切れの PC が混在する環境は保護もサポートも難しく、監査担当者やサイバー保険会社からも、すべてのエンドポイントがセキュリティ更新を受けている証拠を求められることが増えています。

その買い替え対象リストは資産管理システムに保管し、対象がゼロになるまで四半期ごとに経営者と見直します。

### 作業例：5台のノートPCでエディションの不足を解消する

保険代理店の依頼には、ドメイン参加、BitLockerの管理、Remote Desktopのホストとしてのサポート受け入れという3つの要件があります。アップグレードを見積もる前に、それぞれを確認します。まず5台すべてについて、設定 > システム > バージョン情報または`winver`でエディションとバージョンを記録します。各端末の現状はWindows 11 Homeです。この証拠が重要なのは、Remote Desktopクライアントによる外向き接続だけが必要なら、それだけでホスト機能が必要とは限らないためです。今回は代理店がドメイン参加、BitLocker管理、外部からのサポート受け入れを明確に求めています。これらは上記のPro機能に該当します。

次に購入記録を確認します。プロダクトキーだけではライセンスの購入形態を証明できません。OEMライセンスは出荷されたデバイスに紐づきます。アップグレードライセンスについてオーナーまたは販売元に確認し、領収書やボリュームライセンスの記録を資産情報とともに保管します。Retail版Proのキーだけを根拠に、Enterpriseの機能やボリュームライセンスの権利を約束してはいけません。Enterpriseレベルの制御が必要なら、変更を計画する前に組織に適用されるライセンス経路を確認します。この5台で示された要件はProで満たせるため、5台分の適用可能なProアップグレードを購入し、それぞれの証拠を保管する計画にします。

まず1台をパイロットにします。現在のエディション、ユーザー、資産タグ、重要な業務データを記録します。設定 > システム > ライセンス認証 > プロダクトキーの変更からProキーを適用し、再起動後に設定 > システム > バージョン情報でWindows 11 Proを確認します。次にドメイン参加、承認されたBitLocker設定、許可されたRemote Desktopホスト設定を検証します。復旧キーは運用手順に従ってディレクトリに保管します。オーナーがパイロットを承認した後で、残り4台にも同じ手順を計画します。ライセンス認証や必要な機能が失敗した場合、全端末に同じキー入力を繰り返さず、ライセンス記録、エディション、端末ポリシーを照合します。

引き継ぎでは、資産記録にアップグレード前後のエディション、ライセンス証拠、日付、担当者、テスト結果を記録します。Remote Desktopクライアントで外部に接続できるかだけでなく、ホストとして接続を受け付けられるかも記録してください。`winver`またはバージョン情報の画面を証拠として保管しますが、プロダクトキーやBitLocker復旧キーを通常のチケットに記載してはいけません。これにより、オーナーは費用、5台の展開状況、未対応端末を確認できます。

:::predict パイロット端末にWindows 11 Proが表示されましたが、ドメイン参加とRemote Desktopホスト接続はまだテストされていません。残り4台のアップグレードをオーナーが承認する前に、どの証拠が不足していますか？
ドメイン参加の成功、承認された受信Remote Desktopホストテスト、必要なBitLocker管理の確認、パイロット端末のライセンス証拠を記録します。エディション名が表示されただけでは業務要件の完了を証明できません。
:::

```oca-lab
{
  "id": "aplus-l-2-1-1-edition-decision",
  "type": "branch",
  "title": "チケットの証拠からエディションを選ぶ",
  "prompt": "ユーザーが示した要件に合うエディションと次の確認を選択してください。",
  "trademark": "WindowsはMicrosoft Corporationの商標です。OpenCert AcademyはMicrosoftから独立しています。",
  "start": "requirements",
  "nodes": {
    "requirements": {
      "prompt": "業務用ノートPCに会社ドメインへの参加、BitLockerによる管理、Remote Desktopサポートの受け入れが必要です。現在はWindows 11 Homeです。技術者は何を推奨すべきですか？",
      "choices": [
        {"label": "適用可能なWindows 11 Proへのインプレースアップグレードを計画し、ライセンス記録を確認してからパイロットで必要機能をテストする。", "verdict": "best", "outcome": "推奨内容がProの機能要件に一致し、証拠確認も含まれます。", "explain": "このレッスンでは、ドメイン参加、BitLocker管理、Remote DesktopホストをProの機能として説明しています。アップグレードライセンスを確認し、残りの端末を計画する前にパイロットをテストします。"},
        {"label": "すべてのWindowsエディションがRemote DesktopホストになれるのでHomeを使い続ける。", "verdict": "avoid", "outcome": "選択したエディションはホスト要件を満たしません。", "explain": "HomeはRemote Desktopクライアントとして外向きに接続できますが、ホスト接続を受け付けられません。また、ここで挙げたドメイン参加と完全なBitLocker管理機能も備えていません。"},
        {"label": "組織のライセンス経路を確認せず、すぐEnterpriseを購入する。", "verdict": "avoid", "outcome": "必要なライセンス証拠の確認を省略しています。", "explain": "Enterpriseには組織向けのライセンス経路があります。エディションを見積もる前に、その経路と実際に必要な機能を確認します。"}
      ]
    }
  }
}
```

:::warning よくある落とし穴
- **業務ドメイン用に Home 搭載の一般向け PC を購入すること。** ドメインに参加できず、追加費用でアップグレードが必要になります。
- **リモートデスクトップのクライアントとホストを混同すること。** Home は外部へ接続はできますが、接続を受け入れることはできません。
- **32 ビットから 64 ビットへのインプレースアップグレードを試みること。** クリーンインストールが必要です。
- **サポート終了日を無視すること。** サポート外のバージョンにはセキュリティパッチが提供されません。
- **ライセンス記録を紛失すること。** 購入証明とプロダクトキーを安全なシステムに保管してください。
:::

:::exam-lens 試験のポイント
- Home、Pro、Pro for Workstations、Enterprise、Education にそれぞれどの機能が含まれるかを識別できるようにする。
- ビジネスシナリオ（ドメイン参加、BitLocker、グループポリシー、RDP ホスト）に適したエディションを選定する。
- アップグレードパスとライセンス形態（リテール、OEM、ボリューム）を説明できるようにする。
- 32 ビットと 64 ビットの制限および Windows 11 のシステム要件を把握する。
:::

## まとめ

- Home にはドメイン参加、グループポリシー、完全な BitLocker 管理、RDP ホスト機能がありません。
- ほとんどの企業環境では Pro が最小要件になります。
- Home から Pro へはプロダクトキーによるインプレースアップグレードが可能です。
- Windows 11 は 64 ビット、TPM 2.0、UEFI Secure Boot 対応が必要です。
- ライセンスと各バージョンのサポート終了日を一元的に追跡します。
