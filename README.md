# Designdoc Helper 📝

Model Context Protocol (MCP) を使った設計文書テンプレート生成ツール

## これは何？

プロジェクト名、タイプ、説明を入力するだけで、AIが設計文書のテンプレートを生成するMCPサーバーです。

## 使い方

### ビルド

```bash
go build -o designdoc-helper .
```

### 設定

ビルド後、お使いのエディタやAIアシスタントのMCP設定ファイルを更新してください。

#### VS Code形式

`.vscode/mcp.json`などに以下を追加：
```json
{
  "servers": {
    "designdoc-helper": {
      "type": "stdio",
      "command": "<path-to>/designdoc-helper",
      "description": "設計文書作成支援",
      "enabled": true
    }
  }
}
```

#### その他のMCP対応エディタ/アシスタント

`mcp.json`または設定画面で以下のような形式を追加（エディタによって形式が異なります）：
```json
{
  "mcpServers": {
    "designdoc-helper": {
      "command": "<path-to>/designdoc-helper",
      "description": "設計文書作成/Design Doc をサポートするMCPプロンプト"
    }
  }
}
```

### 実行例

AIアシスタントに「プロジェクト○○の設計文書を作成して」などと指示すると、designdocプロンプトが使用されます。

### パラメータ

| パラメータ | 説明 |
|------------|------|
| project_name | プロジェクト名 |
| project_type | プロジェクトタイプ (web, mobile, library, api, cli, other) |
| description | プロジェクト説明 |

### 技術

- Go言語
- [MCP-Go](https://github.com/mark3labs/mcp-go)

## ライセンス

MITライセンス 