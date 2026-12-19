# 個体ごとに Ownership を作るモックの実装計画

**現物 1 個につき Ownership を 1 件作る。** 同じ人が同じ本を 2 冊持っていれば、Item は 1 件、Ownership は 2 件になる。申請と貸出は対象の Ownership を直接参照する。ItemUnit は追加しない。

- [改善案⑦](base-improvements.md#⑦-個体ごとに管理する) の比較用に、[base](../base/README.md) から `.tmp/individual/` を作る。base と reservation は変更しない。
- [決定事項](design-decisions.md) のうち、数量管理（D03）と複合主キー（D09）を個体版に限って変更する。集約ルート化・期間予約・受取待ちは含めない。
- 成果物は `domain/`、`usecase/`、Mermaid 図付きの `README.md`、MariaDB 向けの概念スキーマ `schema.sql`。DB 接続、移行、認可、テスト実装は対象外。

## 1. 同じ本を 2 冊持つ場合

| Item | Ownership.ID | 所有者 | Policy | 現在の状況 |
| --- | --- | --- | --- | --- |
| #10 | 101 | User A | Immediate | 貸出中 |
| #10 | 102 | User A | ApprovalRequired | 申請 2 件、未貸出 |
| #10 | 103 | Group B | Disable | 未貸出 |

- A の所有数は 2 冊、手元にあるのは 1 冊。#102 の申請を 1 件承認すると、A の手元は 0 冊になる。
- #101 が返却されても #102 のもう一方の申請には充てない。申請先の個体は固定する。
- #103 は手元にあるが貸出不可。所有者と Item が同じでも、各個体に別の Policy やメモを設定できる。

```mermaid
classDiagram
    Item "1" <-- "0..*" Ownership : ItemID
    Ownership *-- OwnerRef
    OwnerRef ..> User : kind=user
    OwnerRef ..> Group : kind=group
    Ownership "1" <-- "0..*" TransactionRequest : OwnershipID
    Ownership "1" <-- "0..*" Transaction : OwnershipID
    TransactionRequest "0..1" <-- "0..1" Transaction : RequestID
    class Ownership {
        ID
        ItemID
        Owner
        Policy
        Memo
        DeletedAt
    }
```

図の多重度は履歴を含む。**同じ OwnershipID の未返却の Transaction は常に 0 件か 1 件**。申請中の TransactionRequest は複数件あってよい。

## 2. モデルと参照の変更

| 対象 | base からの変更 |
| --- | --- |
| [Ownership](../base/domain/ownership.go) | `Key` を `ID int`、`ItemID int`、`Owner OwnerRef` に分ける。`Quantity` を削除し、`DeletedAt *time.Time` を追加。ID と ItemID は登録後に変更しない |
| [TransactionRequest](../base/domain/transaction_request.go) | `OwnershipKey` と `Quantity` を外し、`OwnershipID int` と申請時の `OwnerAtRequest OwnerRef` を保持する |
| [Transaction](../base/domain/transaction.go) | 同様に `OwnershipID int` と貸出時の `OwnerAtCheckout OwnerRef` を保持する。申請経由のときだけ `RequestID` を設定する |
| [ItemDetail](../base/domain/item.go) | 同一所有者の個体をまとめず、個体ごとに OwnershipDetail を返す。所有者検索は現在の Owner、借り手検索は未返却の貸出を使う |

- 個体識別にはまず Ownership.ID を使う。利用者が現物と照合できるよう、一覧・履歴に ID を表示し、同じ番号を現物に貼る運用を想定する。
- 所有者変更後も同じ ID で個体の履歴を辿る。過去の所有者は申請・貸出の作成時に取得した OwnerRef から表示する。所有者変更そのものの履歴は記録しない。
- Item の共通情報、Like・Comment・Tag の参照先、File、外部ユーザー ID は base と同じ。借り手は User のみ。

## 3. 貸出と在庫照会

[LendingUseCase](../base/usecase/lending.go) の Borrow と RequestBorrow は `ownershipID int` を受け取り、数量引数を削除する。承認・拒否・取消は申請 ID、返却は貸出 ID で対象を特定する。

| 操作 | 条件と結果 |
| --- | --- |
| 直接貸出 | Immediate で未貸出なら、対象個体の貸出を 1 件作る |
| 申請 | ApprovalRequired なら貸出中でも申請可。個体を指定しても確保はしない |
| 承認 | Pending、ApprovalRequired、未貸出、返却予定が未来であることを再確認。承認と同じ個体への貸出作成を一括で確定する |
| 拒否・取消 | Pending の申請だけを終了する。貸出は作らない |
| 返却 | Borrowed の貸出だけを Returned にする。延滞中でも受け付け、他の個体や保留中の申請は変更しない |

- 登録済みで有効な個体だけが新規申請・貸出の対象。Disable ではどちらも拒否する。直接貸出・申請の時点でも返却予定が未来であることを確認する。
- 同じ個体への複数申請には、先に承認された 1 件だけが貸出中になる。貸出中の承認は失敗し、申請は Pending のまま残る。返却後に再度承認できる。期限を過ぎた申請は base と同様に承認できず、拒否・取消で終了する。

### Availability の扱い

- **個体の判定**　usecase が `HasBorrowed(ownershipID int) (bool, error)` で未返却の有無を取得する。domain はその結果と Policy から直接貸出・申請・承認の可否を別々に判定する。`CheckQuantity` と `SumBorrowedQuantity` は廃止する。
- **所有者別の集計**　`GetAvailability(itemID int, owner domain.OwnerRef)` は usecase の参照処理とする。削除されていない個体を ItemID・OwnerKind・OwnerID で絞り、総数、貸出中数、手元数を返す。手元数は総数から貸出中数を引く。Disable も手元数に含むため、即時貸出の可否は個体ごとに表示する。
- 貸出中フラグや残数は Ownership に保存しない。申請や履歴が何件あっても同じ個体は 1 回だけ数える。

## 4. 登録・所有者変更・削除

[OwnershipUseCase](../base/usecase/ownership.go) の操作を個体単位にする。

- **登録**　Item の存在、OwnerRef、Policy を確認して新しい ID を発行する。同じ Item と所有者の組み合わせがあっても新規登録する。個体を増やすときも同じ操作を使う。
- **更新**　UpdateOwnership の変更対象は Owner・Policy・Memo。貸出中または申請中なら Owner と Policy の変更を拒否し、Memo の編集だけを許可する。所有者を変更しても移転先の他の個体と統合しない。
- **削除**　貸出中または申請中なら拒否する。完了履歴だけなら論理削除し、通常の一覧・集計から外す。履歴からの ID 参照は維持し、ID を再利用しない。
- **Item 削除**　配下の全個体を確認し、1 件でも貸出中・申請中なら全体を拒否する。可能なら Item と配下の有効な個体を一括で論理削除する。

## 5. 実装順と完了条件

1. base の構成を複製し、全 usecase の import を `github.com/traPtitech/booQ-v3/.tmp/individual/domain` に揃える。新しい型と生成処理から数量引数と複合キーを外す。
2. Repository の個体取得・履歴一覧・HasPending を OwnershipID 指定に変更する。未返却の存在確認と所有者別集計を追加する。interface の引数名・型、構造体の各フィールドは省略しない。
3. 所有管理、貸出、申請、返却、Item 詳細・検索・削除を上記の流れに変更する。承認・拒否・取消は個別のメソッドを維持する。空き確認から保存までを同じ個体単位で一体として扱う契約を明記する。
4. [概念スキーマ](../base/schema.sql) を更新する。`ownerships.id` を主キーとし、旧複合キーは非一意の検索用インデックスにする。申請と貸出の外部キーを `ownership_id` に変更し、当時の所有者の種類と ID を別列に保存する。3 表の `quantity` を削除し、`ownerships.deleted_at` を追加する。
5. `transactions.request_id` は NULL 許可・一意を維持する。未返却時のみ `ownership_id`、返却済みなら NULL となる生成列に UNIQUE 制約を置く。これにより、同じ個体の二重貸出を防ぎつつ複数回の返却履歴を保存できる。承認失敗時は申請更新も取り消す契約とする。
6. README にモデル図・貸出フロー・冒頭の例を載せる。以下の場面で Go の概念コード、図、DDL が同じ結果を表すことを読み合わせる。

| 確認する場面 | 期待する結果 |
| --- | --- |
| 同じ Item・所有者で 2 冊登録し、片方を貸す | ID が異なり、もう片方は独立して貸し出せる |
| 1 個体への 2 件の承認が競合 | 未返却は 1 件だけ。失敗した申請は保留される |
| 返却後に同じ個体を再貸出 | 以前の貸出履歴が残る。以前の貸出 ID で再返却しても新しい貸出は終了しない |
| 返却・申請終了後に A から B へ移転 | 現在の所有者は B。過去の貸出元は A。個体 ID は不変 |
| 1 個体に申請が残る状態で親 Item を削除 | 親も他の個体も削除されない |

## 6. 判断が必要な点

以下は比較用モックの仮定。base の決定事項には反映しない。

| ID | この計画での提案 | 別の選択による影響 |
| --- | --- | --- |
| I01 | Ownership.ID を現物に固定し、移転時も維持する | 所有関係ごとに ID を発行する場合、同じ現物の履歴をつなぐ仕組みが必要 |
| I02 | 申請時に個体を指定する | 「どれでも 1 冊」と申請する場合、承認時の個体選択と Policy の絞り込みが必要 |
| I03 | 1 件の申請・貸出が対象とする個体はそれぞれ 1 個。複数個なら個別に処理する | 複数個の一括申請では申請と貸出の多重度、部分承認や一括失敗の扱いを決める |
| I04 | ID の表示と貼付で現物を区別する | 既存の管理番号を使う場合、番号の重複を許す範囲と変更ルールを決める |
| I05 | 貸出中・申請中は所有者と Policy を変更できない | 変更を許すなら、既存申請の扱いと返却先を決める |
