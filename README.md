# booQ

management tool for equipment and book rental

## 開発環境

必要なもの
- mise
- docker (+ docker compose)

インストール
```bash
mise install
```

### サーバー立ち上げ
```bash
docker compose up -d --build
```

### mise tasks

- `mise test`: テスト実行
- `mise test -- --cover`: カバレッジありでテスト実行 プロジェクトルート下にcover.htmlが生成されます
- `mise gen-oapi`: OpenAPIのコード生成
- `mise gen-mock`: gomockのコード生成
- `mise gen-sqlc`: sqlcのコード生成
- `mise lint`
- `mise fmt`
- `mise build`

なお，テスト実行時にはDockerが使えるようにしておく必要があります（Docker Desktopを起動しておくなど）
