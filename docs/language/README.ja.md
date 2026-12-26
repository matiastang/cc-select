# cc-select

**[English](../../README.md) | [中文](./README.zh.md) | [日本語](./README.ja.md)**

Claude Code 向けのシェルレベル AI プロバイダー分離 —— 各ターミナルウィンドウが独自のプロバイダーを選択。

`cc-select` を使うと、同じマシン上の異なるターミナルウィンドウで、Claude Code と共に異なる AI モデルプロバイダーを使用できます。これは [cc-switch](https://github.com/farion1231/cc-switch) のシェルスコープ版です。cc-switch は `~/.claude/settings.json` を書き換えてグローバルにプロバイダーを切り替えますが、`cc-select` は現在のターミナルとその子プロセスにのみ影響します。

## インストール

### macOS / Linux（Homebrew）

ワンライナーでインストール（`brew tap` は不要）：

```bash
brew install matiastang/cc-select/cc-select
```

または tap を明示的に追加してからインストール：

```bash
brew tap matiastang/cc-select
brew install cc-select
```

### Windows（Scoop）

ワンライナーでインストール（`scoop bucket add` は不要）：

```powershell
scoop install https://raw.githubusercontent.com/matiastang/scoop-cc-select/main/cc-select.json
```

または bucket を明示的に追加してからインストール：

```powershell
scoop bucket add cc-select https://github.com/matiastang/scoop-cc-select
scoop install cc-select
```

### macOS / Linux（インストールスクリプト）

Homebrew を使わない場合は、公式スクリプトでインストールまたは更新できます：

```bash
curl -fsSL https://raw.githubusercontent.com/matiastang/cc-select/main/scripts/install.sh | sh
```

特定のディレクトリにインストールする場合：

```bash
curl -fsSL https://raw.githubusercontent.com/matiastang/cc-select/main/scripts/install.sh | sh -s -- --dir /usr/local/bin
```

スクリプトは既存インストールの場所を検出してそのバイナリを置き換え、なければ `~/.local/bin`（必要に応じて `/usr/local/bin`）にインストールします。

### Windows（インストールスクリプト）

Scoop を使わない場合は、公式 PowerShell スクリプトでインストールまたは更新できます：

```powershell
irm https://raw.githubusercontent.com/matiastang/cc-select/main/scripts/install.ps1 | iex
```

スクリプトは `%LOCALAPPDATA%\cc-select` にインストールし、そのディレクトリをユーザーの PATH に追加して、既存のインストールをその場で更新します。

> 注意: Windows ARM64 はまだサポートされていません。公開されているのは Windows amd64 ビルドのみです。

### 手動インストール

[GitHub Releases](https://github.com/matiastang/cc-select/releases) からプラットフォームに応じたアーカイブをダウンロードし、`cc-select`（Windows の場合は `cc-select.exe`）を `PATH` の通ったディレクトリに展開してから、以下の shell 統合手順を実行してください。

## アップデート

更新方法はインストール方法によって異なります：

| インストール方法 | 更新コマンド |
|---|---|
| Homebrew | `brew upgrade cc-select` |
| Scoop | `scoop update cc-select` |
| インストールスクリプト / 手動 | `cc-select update` |

`cc-select update` は GitHub Releases を確認し、プラットフォームに応じたアーカイブをダウンロードして、`checksums.txt` で SHA-256 を検証した上でバイナリをその場で置き換えます（置き換え前に現在のバイナリをバックアップします）。Homebrew/Scoop でインストールされたものと dev ビルドはセルフアップデートを拒否します——その場合はパッケージマネージャーのコマンドまたはインストールスクリプトを使ってください。

便利なフラグ：

```bash
cc-select update --check    # 新しいバージョンの確認のみ
cc-select update --dry-run  # ダウンロードと検証のみ（バイナリは置き換えない）
```

アップデート後、すでに起動しているプロセス（実行中の `cc-select gui` を含む）は古いバージョンのままです——新しいバージョンを使うには再起動してください。新しいバージョンがある場合、Web GUI のヘッダーにも更新ボタンが表示されます。

## デスクトップアプリ

[Wails v3](https://v3.wails.io) 製のデスクトップアプリは [GitHub Releases](https://github.com/matiastang/cc-select/releases) からダウンロードできます。

| プラットフォーム | ダウンロードするファイル |
|---|---|
| macOS（Apple Silicon） | `cc-select-desktop_<version>_darwin_arm64.zip` に `CC Select.app` が含まれます。 |
| Windows x64 | `cc-select-desktop_<version>_windows_x64.zip` の中身は `CC Select.exe` のみです。インストーラーが必要な場合は `cc-select-desktop_<version>_windows_x64-installer.exe` を別途ダウンロードしてください。 |
| Linux x64 | `cc-select-desktop_<version>_linux_x64.AppImage` に実行権限を付けてから起動してください。 |

デスクトップアプリは Web GUI と同じ画面を使い、CLI と `~/.cc-select/` のデータと言語設定を共有します。「Desktop」でログイン時の起動とウィンドウを閉じた後のトレイ常駐を設定できます。トレイでプロバイダーを選ぶと `ccs use <id>` がコピーされます。切り替えたいターミナルでこのコマンドを実行してください。

- 「Check for updates on launch」をオフにすると定期確認も停止します。手動で確認するにはヘッダーの「Check for updates」を選びます。「Update now」でダウンロードと検証が終わったら、「Restart and apply」で更新を適用してください。再起動に失敗しても再ダウンロードせずに再試行できます。
- 「Install ccs to PATH」で同梱の `cc-select` をインストールできます。`ccs` を使うには以下のシェル統合も行ってください。アプリは、同梱版より新しい CLI、シンボリックリンク、パッケージ管理下と判定した CLI を上書きしません。Homebrew や Scoop でインストールした場合は元のパッケージマネージャーで更新してください。識別できない同名の実行ファイルを置き換えるには確認が必要です。

ソースからは `make desktop-build` でビルドし、`./bin/cc-select-desktop` で起動します。パッケージの作成には `make desktop-package` を使います。詳しくは [desktop/README.md](../../desktop/README.md) を参照してください。

## クイックスタート

### 1. shell 統合

`cc-select init` は `ccs` に必要な shell ラッパーを出力します。お使いの shell の起動ファイルに追記してから再読み込みしてください：

```bash
# macOS / Linux — zsh
cc-select init >> ~/.zshrc && source ~/.zshrc

# macOS / Linux — bash
cc-select init >> ~/.bashrc && source ~/.bashrc
```

```powershell
# Windows — PowerShell
if (!(Test-Path $PROFILE)) { New-Item -Path $PROFILE -ItemType File -Force }
cc-select init >> $PROFILE
. $PROFILE
```

> 対応済み shell：**zsh / bash / PowerShell**。Windows の CMD は非対応です。fish はまだ対応していません。
>
> 起動ファイルを手動で編集したくない場合は、`cc-select gui` を実行し、Web UI の「ワンクリックインストール」ボタンを使ってください。起動ファイルを自動で書き込みます（Windows では `$PROFILE` の作成やエンコーディングも自動処理します）。

### 2. プロバイダーを追加

最も簡単な方法は Web 設定 UI から行うことです：

```bash
cc-select gui
```

CLI から追加することもできます：

```bash
cc-select add glm
```

別のウィンドウで同じプロバイダーが先に保存されると、編集中の内容を残したまま競合が通知されます。変更内容をコピーし、プロバイダーを開き直して最新の設定に反映してください。キー認証を使う場合は、接続先の URL や認証フィールドを変更した後、接続テストや保存の前に、その接続先のキーを再入力してください。

### 3. プロバイダー一覧を表示

```bash
ccs list
```

### 4. 現在の shell のみでプロバイダーを切り替え

```bash
ccs use glm
```

## Windows での初回実行（SmartScreen / Smart App Control）

cc-select は**未署名のオープンソース**バイナリです。Windows では：

- **SmartScreen**（すべてのユーザー）：初回実行時に「Windows によって PC は保護されました」と表示されることがあります——「詳細情報」→「実行」をクリック。
- **Smart App Control (SAC)**（有効にしている場合のみ）：SAC は未署名・不明な exe をブロックし、「実行」オプションは**ありません**。有効な場合は、SAC をオフにする（永続的・元に戻せない）か、SAC が無効な環境で実行してください。詳細は [docs/windows-support.md §7](../windows-support.md#7-smart-app-control-与未签名可执行文件) を参照。

## 仕組み

子プロセスは親 shell の環境変数を変更できません。そのため `cc-select` は 2 つの層に分かれています：

1. `cc-select` バイナリは shell 文（主に `export CLAUDE_CONFIG_DIR=...`）を**表示するだけ**です。
2. `ccs()` shell 関数（`cc-select init` によって `~/.zshrc` などに注入されます）は、これらの文を現在の shell で `eval` します。

カスタムプロバイダーを選ぶと、`ccs use <provider>` は選択したモードの設定ディレクトリを `CLAUDE_CONFIG_DIR` に設定します。Claude Code は起動時にそのディレクトリの `settings.json` を読み込みます。

## 分離モード

- **Mode B — `settings-only`（デフォルト）**: 各プロバイダーごとに `settings.json` のみ分離します。履歴・プラグイン・commands などは `~/.claude` へのリンクで共有されます。
- **Mode A — `full`**: profile ディレクトリ全体を完全に分離します。
- **Mode P — `proxy`**（v0.0.6、オプトイン）: ローカルルーティング daemon によるセッション内ホットスイッチ——現在のプロバイダーがレート制限に達したら、実行中の Claude Code セッション内で `cc-select route switch <provider>` を実行するだけです。詳細は [docs/isolation-modes.md §10](../isolation-modes.md)。

v0.0.7 から（Claude Code ≥ 2.1.242 が必要）：新規セッションの `/model` にはアクティブなプロバイダーの実モデルが表示されます——設定済みの `ANTHROPIC_MODEL` / `ANTHROPIC_DEFAULT_*_MODEL` から派生し、内蔵の Anthropic カタログは非表示——すべての分離モードでセッション開始時に有効です。Mode P ではリストが `route switch` にセッション内で追従し（再起動不要）、ピッカーでの選択はルーターがそのまま適用されます。古い Claude Code では `use` が一行の更新ヒントを表示します（注入は無害ですが効果はありません）。既知の制限：「現在のモデル」マーカーは Claude Code の起動時フィールドのため、ホットスイッチ後は `/model` で選択するかセッションを再起動するまで表示が遅れます。

グローバル既定は `cc-select mode` で確認・設定できます。per-provider 上書きや一度きりの上書きには `cc-select edit <id> --mode ...` または `ccs use <id> --mode ...` を使ってください。詳細は [docs/isolation-modes.md](../isolation-modes.md) を参照。

## レート制限に達したら？切り替えて続行

実行中の Claude Code セッションのプロバイダーが使えなくなった（例：GLM の 5 時間ウィンドウ消費済み）場合、別のプロバイダーに切り替えて**同じ会話を続行**できます。デフォルトの Mode B ではセッション履歴がプロバイダー間で共有されます：

```bash
# 実行中のセッション内で：Ctrl+D（または /exit）で終了——履歴は自動保存済み
ccs use minimax        # このターミナルを別のプロバイダーへ切り替え
claude --continue      # 完全なコンテキストで直近のセッションを再開
```

これがドキュメント化された「クォータ救済」ワークフローです。注意：Mode B の履歴共有に依存します。Mode A（`full`）ではプロバイダーごとに履歴が分離されるため、プロバイダー横断の再開は適用されません。

**Mode P では終了すら不要です**：実行中のセッション内で `cc-select route switch <provider>` を実行するだけ（Claude Code 内では `!` プレフィックス）——以降のリクエストは新しいプロバイダー経由で、v0.0.7 からは `/model` リストも再起動なしで追従します。

## Claude Code の `!` 内で `ccs` が使えないのはなぜ？

`ccs` は `cc-select init` がシェルの起動ファイル（`.zshrc` / `.bashrc` / `$PROFILE`）に注入する**シェル関数**であり、それを読み込んだ対話シェルにしか存在しません。Claude Code の `!` プレフィックスのコマンドは**非対話の bash**（Windows では Git Bash）で実行され、起動ファイルを読み込みません。そのため `ccs: command not found` になります。これは本プロジェクトが wrapper 設計を採る理由と同じ Unix の制約です：子プロセスからシェルに関数を注入することはできません。

Claude Code 内（および非対話シェル / スクリプト）では、バイナリを直接呼び出してください：

```bash
! cc-select route switch glm
```

`route` 系サブコマンドは wrapper なしでの動作を前提に設計されており、ルーティングテーブルを書き換えるだけで eval 文は出力しません。なお、この文脈では `cc-select use <id>` は export 文を表示するだけで効果がありません——起動済みの Claude Code プロセスの環境を後から変えることは設計上不可能です。セッション内での切り替えには Mode P の `route switch` を使ってください。

## セキュリティに関する注意

システムのキーチェーンは**初期設定ではオフ**のため、`~/.cc-select/providers.json` にキーが平文で保存されることがあります。Web GUI またはデスクトップアプリの「Security」で有効にすると、このファイルの `ANTHROPIC_API_KEY` と `ANTHROPIC_AUTH_TOKEN` だけがキーチェーンに移行されます。有効な間、新規保存または移行したキーは一覧にバージョン付きの `$keychain:` 参照として記録されます。オフにしても既存の参照は残り、キーが自動で平文に戻ることはありません。

`full` と `settings-only` では、Claude Code が直接読み込む `settings.json` に**平文のキー**が必要です。`proxy` ではローカルルーターが実際のキーを使い、このモードの実行用ファイルにキーを書き込みません。旧形式の `settings.json` にしか環境変数がない場合、初めて `proxy` に切り替えたときに、現在のキーチェーン設定に従ってその変数がプロバイダーの一覧に取り込まれます。

## ビルド

```bash
make all      # フロントエンド + バイナリをビルド → ./bin/cc-select
make test     # Go ユニットテストを実行
make vet      # go vet を実行
make e2e      # Playwright エンドツーエンドテストを実行
make check    # すべての静的チェック（フォーマット、型、Lint、スクリプト、mod tidy）を実行
make quality-coverage       # Go の内部パッケージとフロントエンドのカバレッジ
go test -race -cover ./desktop  # デスクトップのテストにはネイティブビルド環境が必要
```

## ローカル開発

リポジトリルートで1回実行すれば、依存関係のインストールと git hooks の登録が完了します：

```bash
npm install
```

すべての静的チェックをローカルで実行：

```bash
make check
```

すべてのコードを自動フォーマット：

```bash
make fmt
```

`git commit` 実行時に pre-commit hook が自動で検証し、静的チェックが失敗するとコミットをブロックします。

## ライセンス

Apache License 2.0
