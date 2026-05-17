# Copilot Instructions — game-maze

## プロジェクト概要

Go 製の迷路生成サーバー。ランダムウォーク方式で迷路を自動生成する。

## 技術スタック

- **言語**: Go 1.26
- **モジュール**: `github.com/rssh-jp/game-maze/server`

## ディレクトリ構成と責務

| パス | 役割 |
|------|------|
| `server/main.go` | エントリーポイント |
| `server/internal/maze/block.go` | マス種別の定数・型定義（`BlockWall`, `BlockRoad`） |
| `server/internal/maze/maze.go` | 迷路構造体 `Maze`、生成・表示ロジック |
| `server/internal/maze/maze/maze.go` | ランダムウォークによる迷路生成アルゴリズム本体 |

## コーディング規約

- エラーは呼び出し元に返す。エントリーポイント（`main.go`）近くでロギングする。
- `any` の使用は禁止。型安全性を維持する。
- パッケージ間の依存は `internal/maze` → `internal/maze/maze` の一方向のみ。
- 迷路サイズは `main.go` から `maze.New(w, h)` に渡す。ハードコードは避ける。

## 迷路生成アルゴリズム

- セルの値: `0`=壁、`1`=通路、`2`=スタート、`3`=ゴール
- ランダムウォークで通路を掘り進める
- 隣接する通路マスが2つ以上の場合、そのセルへの展開を抑制してループを防ぐ
- スタート・ゴールは生成後に通路マスからランダムに選択

## 検証コマンド

```bash
cd server
go build ./...
go test ./...
go run main.go
```
