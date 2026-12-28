# Commit With Why

Commit With Why はコミット前に変更理由を尋ね、確認した理由をコミットメッセージに残す対話型 CLI です。

```text
なぜこの変更が必要ですか？（困っていたこと・守りたい条件など。空欄で取消）
> タイムアウト後の再試行で二重請求しないため

コミットメッセージ案:
タイムアウト後の再試行で二重請求しないため
```

[English](README.md)

## まず試す

### インストール

#### macOS で Homebrew を使う

Homebrew を使っている場合は、次のコマンドを実行します。Homebrew が Apple シリコンまたは Intel 用のビルド済みバイナリを選びます。CLI の実行には Git が必要です。

```sh
brew tap bootjp/commit-with-why https://github.com/bootjp/commit-with-why.git
brew install bootjp/commit-with-why/commit-with-why
git commit-with-why -h
```

#### macOS または Linux でバイナリをダウンロードする

Git と端末が必要です。[GitHub の最新リリース](https://github.com/bootjp/commit-with-why/releases/latest)から、お使いの環境に合うファイルをダウンロードします。ビルド済みのバイナリなので Go は不要です。

| 環境 | ダウンロードするファイル |
| --- | --- |
| macOS（Apple シリコン） | `commit-with-why-macos-arm64.tar.gz` |
| macOS（Intel） | `commit-with-why-macos-amd64.tar.gz` |
| Linux（ARM64、aarch64） | `commit-with-why-linux-arm64.tar.gz` |
| Linux（x86-64） | `commit-with-why-linux-amd64.tar.gz` |

ダウンロードしたディレクトリで次のコマンドを実行します。例は Apple シリコン搭載 Mac の場合です。環境に合わせてファイル名を差し替えてください。

```sh
mkdir -p "$HOME/.local/bin"
tar -xzf commit-with-why-macos-arm64.tar.gz -C "$HOME/.local/bin" git-commit-with-why
export PATH="$HOME/.local/bin:$PATH"
git commit-with-why -h
```

端末を開き直したときにコマンドが見つからなければ、`export PATH` の行をシェルの起動時に読み込む設定ファイルに追加してください。

### 変更理由をプレビューする

理由案を受け取るには、Codex CLI または Claude Code にログインします。コミットする変更をステージします。変更に設計文書が含まれる場合は、一緒にステージすると、プロバイダーがその文書から変更理由の根拠を引用できます。

```sh
git commit-with-why --provider=codex --dry-run
```

Claude Code を使う場合は `--provider=claude` を指定します。`--dry-run` でも送信に同意すると、ステージ済みの差分と該当する設計文書の全文をプロバイダーに渡します。[引用と理由案を確認](#ai-で設計文書を参照する)してから採用してください。対象の文書がない場合は、理由の入力を求められます。ステージ済みの変更がない場合は、ファイルの選択結果を表示して終了します。

コミットするには、同じコマンドから `--dry-run` を外して実行します。改めて理由案を確認し、コミットの最終確認で `y` を入力します。書き直すには `e`、取り消すには何も入力せずに Enter を押します。

### コミットにサインオフを付ける

Developer Certificate of Origin（DCO）への同意が必要なプロジェクトでは、内容を読んでからサインオフしてください。`--signoff` または `-s` を付けると、変更理由と一緒に `Signed-off-by` をプレビューできます。

```sh
git commit-with-why --provider=codex --signoff --dry-run
git commit-with-why --provider=codex -s
```

確定する前に氏名とメールアドレスを確認してください。Git はサインオフにコミッターの情報を使います。作者とコミッターが異なる場合は注意してください。サインオフと GPG や SSH による署名は別の仕組みです。`git commit-with-why -h` に `-signoff` がなければ、対応する版を[ソースからビルド](#ソースからビルドする)してください。

既定ではサインオフを付けません。このリポジトリで毎回付けるには、次のコマンドを実行します。

```sh
git config --local commit-with-why.signoff true
```

ユーザー全体の既定値には `--global` を使います。リポジトリごとの真偽値はユーザー全体の設定より優先され、実行時のオプションが最優先です。サインオフが任意のプロジェクトでは、`--no-signoff` または `--signoff=false` でその回だけ省略できます。

## エージェント向けスキル

[commit-with-why スキル](skills/commit-with-why/SKILL.md) は、エージェントがステージ内容とプロバイダーの引用を確認し、作成したコミットを検証する手順をまとめたものです。設計書を先にコミットした場合は、エージェントがその内容をもとに理由を入力します。`skills/commit-with-why` ディレクトリを、利用するエージェントのスキル用ディレクトリにコピーしてください。CLI は別途インストールし、エージェントのシェルで `git commit-with-why -h` を実行できることを確認します。

依頼例：「`$commit-with-why` でステージ済みの変更理由をプレビューし、DCO のサインオフを確認してください。コミットはまだ作成しないでください。」

## AI で設計文書を参照する

変更と一緒に `docs/adr/retry.md` などの設計文書をステージします。Codex を使うには、Codex CLI にログインして次のコマンドを実行します。

```sh
git commit-with-why --provider=codex
```

Claude Code を使う場合は、ログインしてから `git commit-with-why --provider=claude` を実行します。毎回同じプロバイダーを使うなら、[既定値を設定](#既定のプロバイダー)できます。

送信の確認で `y` を選ぶと、ステージ済みの差分と該当するステージ済み文書の全文を選んだプロバイダーに渡します。`--dry-run` でも同意すれば送信します。改名したファイルは削除と追加に展開され、通常の差分表示では省略される本文も含まれます。承認前に[送信対象を確認](skills/commit-with-why/SKILL.md#inspect-the-provider-input)してください。

送信内容は確認画面を出す前に読み込みます。確認中に HEAD やステージ内容が変わったら、送信を断って終了し、新しい内容を確認してから起動し直してください。設計書用のディレクトリ以外でも、`docs/architecture_overview.md` などは全文を送る対象になります。対象パスの判定条件は [git.go](git.go) の `designDoc` を参照してください。

CLI は引用がステージ済みの文書に含まれているか確認します。照合できた場合は、理由案と引用を確認して「採用」「自分で記入」「取消」から選びます。引用が変更理由を説明しているかは自分で判断してください。理由案を採用した場合も、コミットするには最終確認が必要です。

送信を断った場合は手入力に進みます。AI が使えない場合、根拠が得られない場合、文書が大きすぎる場合も同様です。英語設定で手入力した理由の英訳には、別の同意が必要です。英訳に送るのは入力した理由だけです。

## ステージ候補の選択

すでに変更をステージしている場合、CLI はその変更だけを対象にします。差分の一部を選ぶには、先に `git add -p` でステージしてください。ステージ済みの変更がなければ、ファイルの選択画面が開きます。

↑↓ で移動し、←→ でフォルダを折りたたむか展開します。Space でチェックを切り替え、Enter で選択内容を確認できます。`q` で取り消します。

フォルダにチェックを入れると、配下の変更ファイルを一括で選べます。展開しただけでは選択されないので、必要なファイルだけにチェックを入れることもできます。一括選択した後に個別のチェックを外せます。一部だけを選んだフォルダには `[-]` が付きます。パイプ入力などでツリーを表示できない場合は、`1,4,6` のように番号で選びます。

対象は変更・削除されたファイルと、Git の無視対象に含まれない未追跡ファイルです。サブモジュール内部の変更は対象外です。CLI は選んだファイルの一覧を表示し、ユーザーが同意したときだけステージします。その後コミットを取り消しても、選んだファイルはステージに残ります。

## エイリアスと旧コマンド名

作業リポジトリで `git config --show-origin --get alias.w` を実行し、エイリアス `w` が設定済みか確認してください。未設定なら、次の例のように追加できます。

```sh
git config --global alias.w '!f() { if [ "${1-}" != commit ]; then printf "%s\n" "Usage: git w commit [options]" >&2; return 2; fi; shift; git commit-with-why "$@"; }; f'
git w commit --provider=codex --dry-run
```

`--global` の代わりに `--local` を使うと、現在のリポジトリだけに設定できます。通常のコマンドと同様、空白を含むオプション値は引用符で囲んでください。

従来の `git whycommit` も使い続けたい場合は、インストールしたバイナリを互換名で追加できます。

```sh
install -m 755 "$HOME/.local/bin/git-commit-with-why" "$HOME/.local/bin/git-whycommit"
```

## 既定のプロバイダー

v0.1.1 から Git の `commit-with-why.provider` で既定値を選べます。v0.1.0 で切り替えるときは、実行ごとに `--provider` を指定します。

すべてのリポジトリで Claude Code を使う例です。

```sh
git config --global commit-with-why.provider claude
```

特定のリポジトリで Codex を使うには、そのリポジトリで次のコマンドを実行します。

```sh
git config --local commit-with-why.provider codex
```

指定できる値は `codex`、`claude`、`manual` です。リポジトリの設定はユーザー全体の設定より優先されます。実行時に `--provider` を指定すると、その回だけ Git の設定より優先されます。どれも指定していなければ `codex` を使います。Git の設定でプロバイダーを選んだ場合も、AI に送る前に同意を求めます。

## 出力言語

`en` では操作案内と最終的なコミットメッセージを英語にします。日本語などで理由を入力した場合、Codex または Claude Code への送信に別途同意すると英訳を確認できます。英訳に渡すのは入力した理由だけです。同意しない場合や `--provider=manual` を使う場合は AI を呼ばずに英語で入力し直せます。入力は文字種で簡易的に判定します。

`ja` では AI が日本語で理由を提案し、手入力した理由はそのまま使います。根拠として表示する引用はどちらの設定でも原文のままです。

上ほど優先されます。

1. リポジトリごとに自分の設定を選ぶには、作業リポジトリで `git config --local commit-with-why.language en` を実行します。設定は通常 `.git/config` に入り、コミットされません。解除するには `git config --local --unset commit-with-why.language` を実行します。
2. チームで共有するリポジトリ設定は、リポジトリのルートにある `.commit-with-why.json` に書きます。このプロジェクトでの設定は `{"language":"en"}` です。
3. ユーザー全体の設定は `${XDG_CONFIG_HOME}/commit-with-why/config.json` に書きます。`XDG_CONFIG_HOME` が未設定なら `~/.config/commit-with-why/config.json` を使います。設定の例は `{"language":"ja"}` です。
4. 既定値は `ja` です。

同じ優先順位では新しい名前が優先されます。新しい設定がなければ、その順位で旧キー `whycommit.language`、リポジトリの `.whycommit.json`、ユーザー設定の `${XDG_CONFIG_HOME}/whycommit/config.json`（未設定時は `~/.config/whycommit/config.json`）も確認します。個人のリポジトリ別設定を完全に解除するには、旧キーを設定していた場合はそちらも解除してください。

次の例ではユーザー全体の設定ファイルを作ります。

```sh
config_dir="${XDG_CONFIG_HOME:-$HOME/.config}/commit-with-why"
mkdir -p "$config_dir"
# 新規作成時のみ。既存設定があればエディターで language を変更する。
(set -C; printf '%s\n' '{"language":"ja"}' > "$config_dir/config.json")
```

## 実装・制約

- Go モジュール名は `commit-with-why` です。実装には Go の標準ライブラリだけを使います。
- 新規コミットには Git のフックと署名設定が適用されます。既存コミットの変更（amend）、push、`git commit-with-why -h` にないオプションの指定には Git を直接使ってください。
- 根拠文書の例は `docs/adr/retry.md`、`docs/design/cache.md`、`RFC-storage.md`、`設計.md` です。対象パスの判定は [`git.go`](git.go) の `designDoc` を参照してください。根拠に使うのは変更をステージ済みの文書です。
- 差分と文書は Git のインデックスとオブジェクトから取得します。文書は通常ファイルに限ります。差分が大きすぎる場合や文書を読み取れない場合、AI の出力に根拠がないか出力形式が正しくない場合は手入力に戻ります。インデックスが上限を超えるなど、対象全体を検証できない場合は停止します。
- モデルの出力をシェル、Git 引数、操作指示として実行しません。CLI にはログイン済みの Codex または Claude Code を使用します。サービスとの通信・課金・情報保持は各 CLI / アカウントの設定に従います。
- 最終確認時に HEAD・ブランチ・インデックスを再照合し、食い違えば中止します。Git がインデックスをロックするのは再照合の後です。同じ作業ツリーで並行してステージやコミットをしないでください。
- コミットには `git commit --cleanup=verbatim -F -` を使います。サインオフが有効な場合、プレビュー時の名義を再確認し、Git に `--signoff` を渡します。フックが拒否した場合はエラーで終了し、フックのスキップや再試行はしません。フックによる変更は通常の Git と同様です。

## 開発

### ソースからビルドする

Git と Go 1.21 以降を用意し、ソースのディレクトリから実行します。

```sh
mkdir -p "$HOME/.local/bin"
go build -trimpath -o "$HOME/.local/bin/git-commit-with-why" .
export PATH="$HOME/.local/bin:$PATH"
git commit-with-why -h
```

### テスト

```sh
go test ./...
go vet ./...
```

ステージするファイルの選択とコミットは macOS でテスト済みです。Linux と Windows はクロスビルドまで確認しています。テストではプロバイダーの応答をモックに差し替えるため、外部サービスへの通信や認証は不要です。各 CLI の仕様は [Codex CLI](https://developers.openai.com/codex/cli/reference/) と [Claude Code CLI](https://code.claude.com/docs/en/cli-reference) のリファレンスを参照してください。

## 関連ツールとの比較

- [smartcommit](https://github.com/arpxspace/smartcommit)：ステージ済み差分についてユーザーに質問し、Conventional Commits を生成します。こちらは、同時にステージした設計書の原文を提示して採用可否を聞く点を重視します。
- [aic](https://www.ai-commit.dev/docs/usage/) と [git-ai-commit](https://github.com/takai/git-ai-commit)：対話的なステージ選択や既存のAI CLI連携などが重なります。こちらはコミット理由を推測だけで補わず、根拠がなければ人に聞きます。
- [git why](https://github.com/maledadams/git-why)：理由やプロンプトを Git trailer として残し、履歴から取り出すツールです。こちらはコミット前に本人の確認を取る段階に焦点を当てます。
- [groktools/whycommit](https://github.com/groktools/whycommit)：別プロジェクトです。Gitのテンプレートとフックで Why 欄の記入を促します。

## ライセンス

[MIT](LICENSE)
