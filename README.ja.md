# Commit With Why

Commit With Why は、差分だけでは分からない変更理由をコミットメッセージに残す小さな対話型 CLI です。実装には Go の標準ライブラリだけを使い、コミット時には Git のフックと署名設定が適用されます。

[English](README.md)

## 使い方

Git と Go 1.21 以降が必要です。macOS または Linux のシェルで、ソースのディレクトリから次のコマンドを実行してください。

```sh
mkdir -p "$HOME/.local/bin"
GOBIN="$HOME/.local/bin" go install -trimpath .
export PATH="$HOME/.local/bin:$PATH"
git commit-with-why -h
```

Go モジュール名は `commit-with-why` です。従来の `git whycommit` もローカルで使い続けたい場合は、同じバイナリを互換名で追加できます。

```sh
install -m 755 "$HOME/.local/bin/git-commit-with-why" "$HOME/.local/bin/git-whycommit"
```

コミットしたいリポジトリで使います。ステージ済みの変更があれば、その変更だけを対象にします。ステージ済みの変更がなければ、ファイルの選択画面が開きます。

```sh
git add -p                              # 任意：差分単位で選ぶ場合
git commit-with-why                     # Codex CLI
git commit-with-why --provider=claude   # Claude Code CLI
git commit-with-why --provider=manual   # 外部送信なし
git commit-with-why --dry-run           # コミットしない。AI送信は同意時のみ
git commit-with-why --provider=manual --dry-run # 外部送信なしのプレビュー
```

入力と確認は端末で行います。この CLI は新規コミットを作成します。`git commit` のオプションを指定する場合や、既存コミットの変更（amend）、push には Git を直接使ってください。

## ステージ候補の選択

↑↓ で移動し、←→ でフォルダを折りたたむか展開します。Space でチェックを切り替え、Enter で選択内容を確認できます。`q` で取り消します。

フォルダにチェックを入れると、配下の変更ファイルを一括で選べます。展開しただけでは選択されないので、必要なファイルだけにチェックを入れることもできます。一括選択した後に個別のチェックを外せます。一部だけを選んだフォルダには `[-]` が付きます。パイプ入力などでツリーを表示できない場合は、`1,4,6` のように番号で選びます。

対象は変更・削除されたファイルと、Git の無視対象に含まれない未追跡ファイルです。サブモジュール内部の変更は対象外です。CLI は選んだファイルの一覧を表示し、ユーザーが同意したときだけステージします。その後コミットを取り消しても、選んだファイルはステージに残ります。

`--dry-run` はコミットを作成する前のプレビューです。ステージ済みの変更がなければ選んだファイルの一覧だけを表示します。変更をすでにステージしている場合は、`--dry-run` でも同意すれば AI に送信します。AI と通信せずにプレビューするには `--provider=manual --dry-run` を使ってください。

## エイリアス `git w commit`

作業リポジトリで `git config --show-origin --get alias.w` を実行し、エイリアス `w` が設定済みか確認してください。未設定なら、次の例のように追加できます。

```sh
git config --global alias.w '!f() { if [ "${1-}" != commit ]; then printf "%s\n" "Usage: git w commit [options]" >&2; return 2; fi; shift; git commit-with-why "$@"; }; f'
git w commit --provider=manual --dry-run
```

`--global` の代わりに `--local` を使うと、現在のリポジトリだけに設定できます。通常のコマンドと同様、空白を含むオプション値は引用符で囲んでください。

## 出力言語

`en` では操作案内と最終的なコミットメッセージを英語にします。日本語などで理由を入力した場合、Codex または Claude Code への送信に別途同意すると英訳を確認できます。英訳に渡すのは入力した理由だけです。同意しない場合や `--provider=manual` を使う場合は AI を呼ばずに英語で入力し直せます。入力は文字種で簡易的に判定します。

`ja` では AI が日本語で理由を提案し、手入力した理由はそのまま使います。根拠として表示する引用はどちらの設定でも原文のままです。

上ほど優先されます。

1. 個人のリポジトリ別設定は、作業リポジトリ内で `git config --local commit-with-why.language en` を実行します。設定は通常 `.git/config` に入り、コミットされません。解除するには `git config --local --unset commit-with-why.language` を実行します。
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

## 対話例

設計文書がない場合は、変更理由を手入力します。次は日本語設定での例です。

```text
なぜこの変更が必要ですか？（困っていたこと・守りたい条件など。空欄で取消）
> タイムアウト後の再試行で二重請求しないため

コミットメッセージ案:
タイムアウト後の再試行で二重請求しないため

この内容でコミットしますか？ [y 実行 / e 書き直す / Enter 取消]
```

ADR、RFC、design、spec、設計書などが一緒にステージされている場合は、AI に送ってよいか毎回確認します。`y` と答えると、選んだ CLI に **ステージ済みの差分と該当するステージ済み文書の全文** を渡します。AI は差分と文書を照合し、変更理由、根拠となるファイル、原文の引用を返します。

Commit With Why は、返されたファイルのステージ済みの内容に引用が含まれることを確認できた場合にだけ「採用／自分で記入／取消」を表示します。引用が変更の理由を説明しているかはユーザーが判断します。採用後もコミットには最終確認が必要です。手入力した理由を AI に送るのは、英訳に別途同意した場合だけです。

AI を利用できない場合、根拠が返らない場合、文書が大きすぎる場合、送信に同意しない場合は手入力できます。AI を使わない場合は `--provider=manual` を指定してください。差分に秘密や外部に出せない情報がないか自分で確認し、含まれている場合は送信しないでください。

## 実装・制約

- 根拠文書の例は `docs/adr/retry.md`、`docs/design/cache.md`、`RFC-storage.md`、`設計.md` です。対象パスの判定は [`git.go`](git.go) の `designDoc` を参照してください。根拠に使うのは変更をステージ済みの文書です。
- 差分と文書は Git のインデックスとオブジェクトから取得します。文書は通常ファイルに限ります。差分が大きすぎる場合や文書を読み取れない場合、AI の出力に根拠がないか出力形式が正しくない場合は手入力に戻ります。インデックスが上限を超えるなど、対象全体を検証できない場合は停止します。
- モデルの出力をシェル、Git 引数、操作指示として実行しません。CLI にはログイン済みの Codex または Claude Code を使用します。サービスとの通信・課金・情報保持は各 CLI / アカウントの設定に従います。
- 最終確認時に HEAD・ブランチ・インデックスを再照合し、食い違えば中止します。Git がインデックスをロックするのは再照合の後です。同じ作業ツリーで並行してステージやコミットをしないでください。
- コミットには `git commit --cleanup=verbatim -F -` を使います。フックが拒否した場合はエラーで終了し、フックのスキップや再試行はしません。フックによる変更は通常の Git と同様です。

## 開発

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
