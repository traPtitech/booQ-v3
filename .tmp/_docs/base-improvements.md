# base の改善案と Ownership を中心にした貸出設計

[base](../base/README.md) の貸出フローを題材に、在庫と履歴の整合性をどこで守るかを比較する。以下は検討案で、[決定事項 D01〜D12](design-decisions.md) は変更していない。

**推奨案は ①〜④ を組み合わせた比較用モック**。①② は base にも個別に取り入れられる。③④ は `.tmp/aggregate/` で比較する候補とし、⑤〜⑦ は具体的な利用場面が生じたときに検討する。

| 案 | 規模 | 解決したいこと |
| --- | --- | --- |
| ① 申請と貸出の判定を分ける | 小 | 申請中に数量を確保しないルールを明示する |
| ② 参照用モデルを分ける | 小 | 画面ごとの表示項目を独立して変更できるようにする |
| ③ Ownership を集約ルートにする | 中 | 貸出の経路が増えても在庫超過を防ぐ |
| ④ 所有者変更を数量の移転として扱う | 中 | 移転前の貸出元を履歴に残す |
| ⑤ 所有と貸出条件を分ける | 大 | 同一所有者の在庫に複数の貸出条件を設定する |
| ⑥ 承認と受取を分ける | 大 | 承認後、まだ手元にある物品を区別する |
| ⑦ 個体ごとに管理する | 大 | どの個体を誰が借りたか追跡する |

## ① 申請と貸出の判定を分ける

[RequestBorrow](../base/usecase/lending.go) は `o.CheckQuantity(quantity, 0)` を呼ぶ。この 0 は実際の貸出中数量を表さない。申請時に残数を問わないというルール（D05）を、呼び出す側が引数で表現している。

[Ownership](../base/domain/ownership.go) に操作別の判定を置き、数量と Policy を合わせて確認する。

| 判定 | Policy | 数量の上限 |
| --- | --- | --- |
| `CanRequest(quantity int)` | ApprovalRequired | 所有総数 |
| `CanBorrowImmediately(quantity int, borrowed int)` | Immediate | 手元の残数 |
| `CanApprove(quantity int, borrowed int)` | ApprovalRequired | 手元の残数 |

- 全操作で数量は正とし、Disable なら拒否する。返却は Policy を問わない。
- 総数 3 台を全て貸出中でも、2 台の申請は可能。2 台が戻るまで承認はできず、申請は保留する。
- ③ も採用する場合、貸出中数量は集約内で求めるため `borrowed` 引数は不要になる。

## ② 参照用モデルを分ける

[ItemRepository](../base/domain/item.go) は更新用の Item と、検索・詳細表示用の ItemDetail を扱う。画面に必要な項目の組み立てを参照専用の窓口に移す。参照と更新で同じ DB を使える。

- **更新**　ItemRepository は Item の取得・作成・更新・削除を担当する。
- **参照**　`usecase/query` に ItemQueryService、ItemSearchQuery、ItemDetail、OwnershipDetail を置く。検索と詳細取得をここに集める。
- **表示例**　貸出可能数量、自分の Like、コメント数、申請状況をまとめて返す。貸出の確定時には最新の状態で再判定する。

## ③ Ownership を集約ルートにする

[現在の LendingUseCase](../base/usecase/lending.go) は、Policy と残数を調べてから貸出を生成する。別の経路から `NewTransaction` を直接呼ぶと、これらの検査を通らずに貸出を生成できる。

集約ルート案では、同じ所有キーの申請・貸出を変更する入口を Ownership に集める。申請と貸出は引き続き別モデルとして状態遷移を担当する（D02）。

```mermaid
flowchart TD
    L[LendingUseCase] --> O
    U[OwnershipUseCase] --> O
    subgraph Domain[Ownership 集約]
        O[Ownership] --> R[申請中の TransactionRequest]
        O --> T[貸出中の Transaction]
        O --> A[Availability]
    end
    L --> S[OwnershipRepository]
    U --> S
    S -->|復元・保存| O
    Q[ItemQueryService] --> D[ItemDetail / OwnershipDetail]
    D --> H[完了履歴を含む表示用データ]
```

| 責務 | base | 集約ルート案 |
| --- | --- | --- |
| 貸出中数量の取得 | usecase が Repository から合計を取得 | Ownership が貸出中の明細を合計 |
| 貸出の開始 | usecase が検査して生成、または申請を承認 | Ownership の Borrow / ApproveRequest を経由 |
| 残数の計算 | Ownership が外から受け取った数量を総数から引く | Ownership が自身の状態から計算 |
| 保存 | 操作に応じて複数の Repository を使う | OwnershipRepository が変更をまとめて保存 |
| 完了履歴 | 各 Repository から取得 | 参照系で取得 |

**承認の流れ**

1. usecase が申請 ID から対象の Ownership を取得する。Repository は申請中・貸出中の明細を復元する。
2. Ownership が対象申請、Policy、期限、残数を確認する。失敗時は申請を変更しない。
3. Ownership が申請の Approve を呼び、成立した貸出を追加する。申請は承認済みとして保存対象に残す。
4. Repository が申請の更新と貸出の作成を一括で保存する。次回の集約復元では承認済み申請を読み込まない。

**トレードオフ**　検査の呼び忘れを防ぎやすい一方、明細の読み込みと保存が複雑になる。返却済み・承認済みなどの履歴は集約から外しても永続化先に残す。同じ残り 1 台を同時に貸し出す競合には、保存時のバージョン照合などが別途必要になる。

## ④ 所有者変更を数量の移転として扱う

Ownership の複合キー `(ItemID, OwnerKind, OwnerID)` を保ち、所有者ごとの数量を増減する。過去の申請・貸出は当時のキーを参照し続ける。

```mermaid
flowchart LR
    A[A の所有分 3 冊] -->|移転後も所有| C[A の所有分 1 冊]
    A -->|2 冊を移転| D[B の所有分 3 冊]
    B[B の所有分 1 冊] -->|既存分に加算| D
```

- `UpdateOwnership` は数量・Policy・Memo の更新を担当する。所有者変更を独立した `TransferOwnership` に分ける点は D01 の見直しになる。
- 移転先の所有関係があれば加算し、なければ作成する。移転元が 0 冊になっても履歴参照のため行を残す。
- 移転元と移転先の変更を一括で保存する。③ の場合も移転は二つの集約にまたがる。移転前後の合計数量は変わらない。
- [base のスキーマ](../base/schema.sql) では完了済みの履歴からも外部キーで参照される。数量 0 の行と廃止した所有関係を区別するかは要検討。

## ⑤ 所有と貸出条件を分ける

同じ Group が所有する HDMI ケーブル 10 本のうち、5 本は自由貸出、3 本は要承認、2 本は貸出対象外とする例を考える。現在の Ownership には Policy を一つしか設定できない。

```mermaid
classDiagram
    Item "1" <-- "0..*" Ownership
    Ownership "1" <-- "0..*" LendingOffer
    LendingOffer "1" <-- "0..*" TransactionRequest
    LendingOffer "1" <-- "0..*" Transaction
```

- Ownership は所有総数、LendingOffer は条件ごとの数量・Policy・Memo を持つ。
- 各条件の割当数の合計は所有総数以下とする。条件間で数量を移すときも貸出中の数量を下回れない。
- 同じ所有者が同じ物品を常に同じ条件で貸すなら、現在の構造の方が簡潔。

## ⑥ 承認と受取を分ける

D06 の「承認＝貸出開始」を見直し、承認時に数量を確保し、受取時に貸出を作る。

```mermaid
flowchart LR
    Q[TransactionRequest / 申請中] -->|承認| A[Allocation / 受取待ち]
    A -->|受取| T[Transaction / 貸出中]
    A -->|取消・失効| X[確保分を解放]
    T -->|返却| Y[返却済み]
```

- 最後の 1 台が受取待ちなら、手元には 1 台あり、新たに貸せる数量は 0 台。受取後は貸出分だけを数える。
- [期間予約版](reservation.md) では将来の利用期間を指定して数量を確保する。通常貸出でも受取待ちが必要なら、確保と受取のルールを共通化できる。
- 受取操作が増える。未受取のまま枠を占有し続けないよう、受取期限と失効条件を決める必要がある。

## ⑦ 個体ごとに管理する

別案として、[現物ごとに Ownership を作る実装計画](individual-ownership-plan.md) では、申請・貸出から個体を直接参照する。

D03 の数量管理を見直し、所有する現物ごとに ItemUnit を作る。

```mermaid
classDiagram
    Item "1" <-- "0..*" Ownership
    Ownership "1" <-- "0..*" ItemUnit
    ItemUnit "1" <-- "0..*" Transaction
    class ItemUnit {
        ID
        SerialNumber
        Condition
        Location
    }
```

- 図は 1 個体につき 1 件ずつ貸出を記録する案。個体別の故障・紛失・保管場所・貸出履歴を追跡できる。
- 同一備品の一括登録や複数個の貸出に手間がかかる。複数個を一つの申請で扱う場合は申請と貸出の対応も見直す。

## 比較用モックを作る前に判断すること

| 論点 | ①〜④ を組み合わせる場合の提案 |
| --- | --- |
| 集約の範囲 | 申請中・貸出中の明細のみ復元し、完了履歴は参照系に任せる |
| 申請中の Policy 変更 | 有効な申請がある間は変更を拒否する |
| 移転できる数量 | 移転元の手元数量までとし、申請中の扱いは別途決める |
| 移転先の貸出条件 | 既存なら移転先の設定を維持し、新規なら Disable で作成する |
| 数量 0 と廃止 | 数量 0 は再利用可能とし、廃止は論理削除で区別する |

比較時は「全数貸出中に申請できる」「残り 1 台に対する 2 件の承認は片方だけ成立する」「移転後も過去の貸出元が変わらない」の 3 場面を追うと、各設計でどこがルールを保証するかを確認できる。
