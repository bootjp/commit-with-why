# Commit With Why

差分を言い換える代わりに、**この変更が必要になった理由**を Git 履歴に残す、小さな対話型 CLI です。Go 標準ライブラリだけで構成され、Git のフックや署名設定をそのまま使います。

## 使い方

Git と Go 1.21 以降を用意します。macOS または Linux のシェルで、ソースのディレクトリから実行します。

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

作業リポジトリで実行します。ステージ済みの変更があれば、それだけが対象です。ステージが空なら、ステージ候補の選択画面を開きます。

```sh
git add -p                              # 任意：差分単位で選ぶ場合
git commit-with-why                     # Codex CLI
git commit-with-why --provider=claude   # Claude Code CLI
git commit-with-why --provider=manual   # 外部送信なし
git commit-with-why --dry-run           # コミットしない。AI送信は同意時のみ
git commit-with-why --provider=manual --dry-run # 外部送信なしのプレビュー
```

端末のテキスト対話です（OS のポップアップではありません）。既存の `git commit` は置き換えません。オプションの透過転送、amend、push は行いません。

## ステージ候補の選択

↑↓ で移動、←→ で親フォルダの折りたたみ・展開、Space でチェック、Enter で選択内容の確認、`q` で取り消しです。親フォルダにチェックすると配下の変更ファイルを一括で選べます。親を展開するだけなら何も選ばず、子ファイルだけをチェックできます。一括選択した後に個別に外すこともでき、部分選択は `[-]` で表示します。パイプ入力など、ツリーを表示できない場合は従来どおり番号（例：`1,4,6`）で選びます。未追跡（無視されていないもの）・変更・削除を扱い、無視対象やサブモジュールの内部変更は入れません。展開後のファイルを表示し、同意したときだけステージします。ステージ後にコミットを取り消しても、選んだ項目はステージに残ります。

ステージが空の状態で `--dry-run` を使うと、選択したファイルを表示するだけで、ステージ・AI送信・コミットはしません。すでにステージしている場合の `--dry-run` はコミットをしない設定で、AI送信に同意すれば通常どおり送信します。通信も避けるには `--provider=manual --dry-run` を使ってください。

## 任意の短縮形：`git w commit`

設定前に、作業リポジトリで `git config --show-origin --get alias.w` を実行して既存のエイリアスがないか確認してください。空いていれば、次のように設定できます。

```sh
git config --global alias.w '!f() { if [ "${1-}" != commit ]; then printf "%s\n" "Usage: git w commit [options]" >&2; return 2; fi; shift; git commit-with-why "$@"; }; f'
git w commit --provider=manual --dry-run
```

`--global` の代わりに `--local` を使うと、現在のリポジトリだけに設定できます。通常のコマンドと同様、空白を含むオプション値は引用符で囲んでください。

## 出力言語

`en` では画面と最終コミット文を英語にします。日本語などで理由を入力すると、Codex / Claude への送信に別途同意した場合だけ、**入力した理由だけ**を英訳して確認画面に出します。差分・設計書は英訳に渡しません。同意しない場合や `--provider=manual` では、AI を呼ばずに英語で入力し直せます。判定は文字種による簡易チェックです。`ja` ではAIの提案は日本語、手入力は原文のままです。

根拠として表示する引用は原文のままです。

上ほど優先されます。

1. **個人のリポジトリ別設定**：作業リポジトリ内で `git config --local commit-with-why.language en`。通常は `.git/config` に入り、コミットされません。解除は `git config --local --unset commit-with-why.language`。
2. **チームで共有するリポジトリ設定**：Gitルートの `.commit-with-why.json`。このプロジェクトには `{"language":"en"}` を同梱しています。
3. **ユーザー全体の設定**：`${XDG_CONFIG_HOME}/commit-with-why/config.json`。未設定なら `~/.config/commit-with-why/config.json`。例は `{"language":"ja"}`。
4. **既定値**：`ja`。

同じ優先順位では新しい名前が優先されます。新しい設定がなければ、その順位で旧キー `whycommit.language`、リポジトリの `.whycommit.json`、ユーザー設定の `${XDG_CONFIG_HOME}/whycommit/config.json`（未設定時は `~/.config/whycommit/config.json`）も確認します。個人のリポジトリ別設定を完全に解除するには、旧キーを設定していた場合はそちらも解除してください。

個人設定の例：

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

ADR、RFC、design、spec、設計書などが一緒にステージされている場合、AI に送ってよいか毎回確認します。`y` なら選んだ CLI に **ステージ済み差分と、該当するステージ済み文書の全文** を渡します。AI は「何を変えたか」と文書の理由を照合し、理由・根拠ファイル・原文を返します。ファイルと引用文をステージした内容と照合できた場合だけ、「採用／自分で記入／取消」を表示します。引用は存在を検証しますが、変更との意味上の関連を保証するものではありません。候補を採用しても最終確認が必要です。英訳に別途同意しない限り、手入力した理由を AI に送りません。

AI が使えない、根拠を返さない、文書が大きすぎる、同意しない場合は手入力できます。AI 自体が不要なら `--provider=manual` を使ってください。シークレット検出器ではありません。差分に秘密や外部に出せない情報がある場合は送信しないでください。

## 実装・制約

- 根拠文書の例: `docs/adr/retry.md`、`docs/design/cache.md`、`RFC-storage.md`、`設計.md`。対象パス判定は git.go の designDoc を参照。変更されていない文書や、未ステージ・未追跡のファイルは根拠に使用しません。
- ステージした構成・Git オブジェクトから入力を取得します。文書は通常ファイルのみ。大きな差分、読めない文書、根拠のない／壊れたモデル出力は手入力に戻します。上限超過のインデックス等で対象全体を検証できない場合は停止します。
- モデルの出力をシェル、Git 引数、操作指示として実行しません。CLI にはログイン済みの Codex または Claude Code を使用します。サービスとの通信・課金・情報保持は各 CLI / アカウントの設定に従います。
- 最終確認時に HEAD・ブランチ・インデックスを再照合し、食い違えば中止します。チェックから Git 自身がインデックスをロックするまでの間の並行書き換えまでは排他しないので、同じ作業ツリーで並行してステージ／コミットしないでください。
- 実行するのは通常の `git commit --cleanup=verbatim -F -`。フックが拒否したら失敗として終了し、スキップや自動再試行はしません。フック自体が行う変更は通常の Git と同様です。

## 開発

```sh
go test ./...
go vet ./...
```

ステージ選択とコミットは macOS でテスト済みです。Linux と Windows はクロスビルドまで確認しています。プロバイダー応答にはモックを使うため、テストに外部サービスへの通信・認証は不要です。CLI の仕様: [Codex CLI](https://developers.openai.com/codex/cli/reference/)、[Claude Code CLI](https://code.claude.com/docs/en/cli-reference)。

## 関連ツールとの比較

- [smartcommit](https://github.com/arpxspace/smartcommit)：ステージ済み差分についてユーザーに質問し、Conventional Commits を生成します。こちらは、同時にステージした設計書の原文を提示して採用可否を聞く点を重視します。
- [aic](https://www.ai-commit.dev/docs/usage/) と [git-ai-commit](https://github.com/takai/git-ai-commit)：対話的なステージ選択や既存のAI CLI連携などが重なります。こちらはコミット理由を推測だけで補わず、根拠がなければ人に聞きます。
- [git why](https://github.com/maledadams/git-why)：理由やプロンプトを Git trailer として残し、履歴から取り出すツールです。こちらはコミット前に本人の確認を取る段階に焦点を当てます。
- [groktools/whycommit](https://github.com/groktools/whycommit)：別プロジェクトです。Gitのテンプレートとフックで Why 欄の記入を促します。

## ライセンス

[MIT](LICENSE)
