# zulip-mcp

学習メモを Zulip に保存・検索するための、最小構成の MCP サーバー（Go 製）。

## ツール

| ツール | 内容 |
|---|---|
| `post_note` | チャンネルとトピックを指定してメモを投稿（Markdown、10000文字まで） |
| `search_notes` | キーワードで検索（チャンネルで絞り込み可） |
| `list_topics` | チャンネルのトピック一覧（新しい順） |
| `get_topic` | 1トピックのメモを全文で取得 |

誤ってメモを失わないよう、編集・削除のツールは意図的に用意していません。

## 設定

認証情報は環境変数だけで渡します。コードやリポジトリには含めません。

| 変数 | 例 |
|---|---|
| `ZULIP_SITE` | `https://your-org.zulipchat.com` |
| `ZULIP_EMAIL` | ボットのメールアドレス |
| `ZULIP_API_KEY` | ボットの API キー |

Zulip の「設定 → ボット」で汎用ボットを作成すると、メールアドレスと API キーが得られます。

## ビルドと登録

```bash
go build -o zulip-mcp .
claude mcp add zulip-notes \
  --env ZULIP_SITE=https://your-org.zulipchat.com \
  --env ZULIP_EMAIL=bot@your-org.zulipchat.com \
  --env ZULIP_API_KEY=... \
  -- /path/to/zulip-mcp
```

## テスト

```bash
go test ./...
```

## ライセンス

MIT License（[LICENSE](./LICENSE) を参照）
