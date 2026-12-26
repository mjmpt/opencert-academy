---
id: aplus-l-2-1.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.4]
lang: ja
title: "Windows 10および11におけるコントロールパネルユーティリティ"
summary: "現在もよく使われるコントロールパネルのアプレット（インターネットオプション、デバイスとプリンター、プログラムと機能、ネットワークと共有センター、システム、Windows Defenderファイアウォール、メール、サウンド、ユーザーアカウント、デバイスマネージャー、インデックスのオプション、管理ツール、エクスプローラーのオプション、電源オプション、コンピューターの簡単操作）とその役割を学びます。"
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/network-security/windows-firewall/
    title: "Windows Firewall overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows firewall"]
  - url: https://learn.microsoft.com/en-us/windows-server/storage/file-server/file-server-smb-overview
    title: "SMB overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["smb"]
  - url: https://www.comptia.org/en-us/certifications/a/core-2-v15/
    title: "CompTIA A+ Core 2 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1202"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief シナリオ
ヘルプデスク担当者が1時間の間に4件の問い合わせを受けました。怪しい「.pdf.exe」添付ファイルを見分けられるよう隠しファイル拡張子を表示したいユーザー、長時間のプレゼン中にノートPCがスリープしてしまうユーザー、古い会計用アドインをアンインストールしたいユーザー、メールが検索で見つからなくなったユーザーです。Microsoftは設定を徐々に設定アプリへ移行していますが、これらの作業の多くは依然として**コントロールパネル（Control Panel）**で行うのが最も速いか、コントロールパネルでしか行えません。
:::

## 押さえておくべきこと

### コントロールパネルを開く

ファイル名を指定して実行（Win + R）で`control`と入力するか、検索からControl Panelを開きます。**表示方法（View by）**を**大きいアイコン（Large icons）**に切り替えるとすべてのアプレットが表示されます。多くのアプレットは`appwiz.cpl`、`ncpa.cpl`、`powercfg.cpl`などのコマンドで直接起動できます。

### 主なアプレットと用途

| アプレット | コマンド | 主な作業 |
|---|---|---|
| Internet Options | `inetcpl.cpl` | プロキシ設定、セキュリティゾーン、キャッシュデータの削除、一部アプリが使う証明書 |
| Devices and Printers | `control printers` | プリンターの追加、既定プリンターの設定、プリンターのプロパティ |
| Programs and Features | `appwiz.cpl` | プログラムのアンインストールや修復、Windowsの機能の有効化または無効化 |
| Network and Sharing Center | `control /name Microsoft.NetworkAndSharingCenter` | ネットワークプロファイル確認、アダプター設定、共有オプション |
| Network Connections | `ncpa.cpl` | アダプターのプロパティ、静的IP、アダプターの無効化・有効化 |
| System | `sysdm.cpl`（システムのプロパティ） | コンピューター名、ドメイン参加、リモート設定、パフォーマンス、環境変数 |
| Windows Defender Firewall | `firewall.cpl` | アプリの許可、詳細ルール |
| Mail | （Mailアプレット） | Outlookプロファイルの管理 |
| Sound | `mmsys.cpl` | 再生・録音デバイスと既定デバイスの設定 |
| User Accounts | `control userpasswords2`または`netplwiz` | ローカルアカウント、自動サインイン設定 |
| Device Manager | `devmgmt.msc` | ドライバーとデバイスの管理 |
| Indexing Options | `control srchadmin.dll` | インデックス対象の場所の確認、インデックスの再構築 |
| Administrative Tools | （Windowsツール） | MMCツールへのショートカット |
| File Explorer Options | `control folders` | 隠しファイルやファイル拡張子の表示、プライバシー設定 |
| Power Options | `powercfg.cpl` | 電源プラン、スリープ、カバーを閉じたときの動作、休止状態 |
| Ease of Access / Accessibility | `control access.cpl` | ナレーター、拡大鏡、ハイコントラスト、キーボードオプション |

### File Explorer Options

**表示（View）**タブでは、**隠しファイル、隠しフォルダー、および隠しドライブを表示する**をオンにし、**登録されている拡張子は表示しない**のチェックを外します。拡張子を表示することで、危険な二重拡張子に気づきやすくなります。保護されたオペレーティングシステムファイルの表示は滅多に必要ないため、確認後はオフに戻しておくべきです。

### Power Options

電源プラン（バランス、省電力、一部機種では高パフォーマンス）では、ディスプレイの電源を切る時間とPCをスリープさせる時間を設定します。詳細な電源設定には**カバーを閉じたときの動作**、**USBのセレクティブサスペンド**、**ハードディスクの電源を切るまでの時間**、**電源ボタンの動作**があります。**休止状態（Hibernate）**はメモリ内容をディスクに保存して完全に電源を切るのに対し、**スリープ（Sleep）**はメモリへの通電を維持します。**高速スタートアップ（Fast Startup）**はシャットダウンと休止状態を組み合わせた仕組みで、完全な再起動を行うまで一部の変更が反映されないことがあります。

### Indexing Options

検索インデックスは選択した場所やメールなどのコンテンツを対象にします。検索結果が欠落している場合はインデックス対象の場所を確認し、**詳細設定 > 再構築（Advanced > Rebuild）**を実行します。再構築には時間がかかり、システムリソースを消費します。

### Programs and Features

デスクトッププログラムのアンインストールや修復を行います。**Windowsの機能の有効化または無効化（Turn Windows features on or off）**では、Hyper-V、Windows Sandbox、SMB 1.0（レガシーで安全ではないため無効のままにします）、.NET Frameworkの各バージョン、Telnetクライアントなどのコンポーネントを切り替えられます。

### システムのプロパティの詳細

`sysdm.cpl`は技術者が頻繁に使用する**システムのプロパティ（System Properties）**を開きます。**コンピューター名**タブではPC名の変更やドメイン・ワークグループへの参加を行います。**ハードウェア**タブはDevice Managerやデバイスのインストール設定へつながっています。**詳細設定**タブには**パフォーマンス**（視覚効果や仮想メモリサイズ）、**ユーザープロファイル**（プロファイルのコピーや削除）、**起動と回復**（既定のOS、障害時の自動再起動、メモリダンプ設定）、PATHやTEMPなどの**環境変数**が含まれます。**システムの保護**タブではドライブごとに復元ポイントを有効化して作成・復元でき、**リモート**タブではリモートアシスタンスやリモートデスクトップの有効化と接続許可ユーザーを設定します。これらのタブ構成を押さえておくと、「どこで設定を変更するか」という質問に素早く答えられます。

## 実際の仕組み

```text
依頼1: ファイル拡張子を表示する
  control folders > View > 「登録されている拡張子は表示しない」のチェックを外す > OK
  添付ファイルが「invoice.pdf.exe」であることをユーザーに示し、フィッシングとして報告

依頼2: プレゼン中にノートPCがスリープしてしまう
  powercfg.cpl > プラン設定の変更 > コンピューターをスリープ状態にする: なし（電源に接続時）
  詳細設定: カバーを閉じたときの動作（電源に接続時）: 何もしない
  利用可能な場合はプレゼンテーション設定を使用する方法もある

依頼3: 古いアドインを削除する
  appwiz.cpl > 「Ledger Add-in 2016」を選択 > アンインストール
  その後Outlook/Excelのアドイン一覧を確認し、アプリを再起動

依頼4: 検索でメールが見つからない
  Indexing Options > 変更: Outlookにチェックが入っていることを確認 > 詳細設定 > 再構築
  インデックス作成中は検索結果が不完全になることをユーザーへ案内
```

コマンドラインからも電源設定を確認できます。

```text
C:\> powercfg /list
Power Scheme GUID: 381b4222-...  (Balanced) *
C:\> powercfg /a
The following sleep states are available on this system:
    Standby (S0 Low Power Idle) Network Connected
    Hibernate
```

### コントロールパネルと設定アプリの使い分け

多くの設定項目は両方に存在します。長期的には設定アプリが中心であり、現在では一部のコントロールパネルアプレットを開くと対応する設定アプリ画面へ遷移するものもあります。手順書や試験問題でアプレット名が挙げられたときは、両方のどこに位置づけられているか把握しておくことが重要です。管理対象PCでは、ポリシーによって一部のアプレットが非表示またはロックされている場合がありますが、これは正常な動作です。

変更した内容は、アプレット名と変更前後の値を必ずチケットに記録し、後から副作用が出た場合でもユーザーや別の技術者が元に戻せるようにします。

:::warning よくある落とし穴
- **隠しファイルや保護されたシステムファイルを表示したままにすること。** ユーザーが誤って削除または移動する恐れがあります。
- **古い機器を動かすためにSMB 1.0を有効にすること。** 安全ではないため、機器を交換または更新してください。
- **ユーザーの最も忙しい時間帯にインデックスを再構築すること。** 時間を調整するか、事前にユーザーへ案内してください。
- **バッテリー駆動時間や発熱を考慮せずノートPCを高パフォーマンスプランに変更すること。**
- **他チームが使っているアドインなどの依存関係を確認せずにプログラムをアンインストールすること。**
:::

:::predict 特定の利用者のOutlookメールが検索に出なくなりました。インデックスのオプションではOutlookが対象の場所に選択されていませんが、他のインデックス対象ファイルは検索できます。すぐにインデックス全体を再構築すべきでしょうか？
まずサポート対象のOutlookの場所を選択し、その利用者のメールプロファイルをWindows Searchが利用できることを確認します。インデックスが壊れている場合や、場所を修正しても結果が欠ける場合は再構築が有効なことがありますが、時間がかかり、その間は検索結果が不完全になる可能性があります。再構築後に既知のメッセージを検索し、変更内容を記録します。
:::

:::exam-lens 試験のポイント
- タスクに応じた適切なコントロールパネルアプレットの選択。
- File Explorer Options（隠しファイル、拡張子）、Power Options（スリープ、休止状態、カバー動作、USBサスペンド、高速スタートアップ）、Indexing Optionsの設定。
- Programs and Featuresを使ったプログラムのアンインストールとWindows機能のオン・オフ切り替え。
- Internet Options、Network and Sharing Center、Sound、Mail、User Accounts、Ease of Accessの用途理解。
:::

## まとめ

- コントロールパネルには現在も多くの詳細設定が残っており、大きいアイコン表示にすると探しやすいです。
- File Explorer Optionsで拡張子や隠しファイルを表示できます。
- Power Optionsでスリープ、休止状態、カバーを閉じたときの動作を制御します。
- Programs and Featuresでアプリを削除し、Windows機能の有効・無効を切り替えます。
- Indexing Optionsで検索結果の欠落を修復します。
