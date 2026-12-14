# booQ 個体管理モック

- [実装計画](../_docs/individual-ownership-plan.md) の I01〜I05 を採用。現物 1 個に Ownership を 1 件作り、ID を現物に貼る想定。
- [base](../base/README.md) と同じく、Item に共通情報を持たせる。所有者が同じでも個体ごとに Policy と Memo を設定できる。

## base からの変更点

| 対象 | base | 個体管理版 |
| --- | --- | --- |
| [Ownership](domain/ownership.go) | 同じ Item・所有者の現物を 1 件にまとめ、`Quantity` で管理 | 現物ごとに 1 件作り、固定の `ID` で識別。複合主キーと `Quantity` を廃止 |
| [申請・貸出](usecase/lending.go) | `OwnershipKey` と数量を指定 | `OwnershipID` で 1 個体を指定。複数個は個別に申請・貸出 |
| [在庫照会](usecase/ownership.go) | 所有総数から貸出中の数量を引く | 所有者別に有効な個体と貸出中の個体を数え、手元数を算出。即時貸出の可否は個体ごとに判定 |
| 所有者変更 | 複合主キーが変わるため履歴の扱いは未決 | 個体 ID を維持し、申請時と貸出時の所有者をそれぞれ記録 |
| [削除](usecase/item.go) | 完了履歴の保持方法は未決 | 個体を論理削除し、履歴を保持。Item 削除時は配下の個体も一括で論理削除 |
| [二重貸出の防止](schema.sql) | 貸出中の合計数量を業務処理で検査 | 未返却の貸出を 1 個体につき最大 1 件に制限する UNIQUE 制約を追加 |

## モデルの関係

```mermaid
classDiagram
    Item "1" <-- "0..*" Ownership : ItemID
    Ownership *-- OwnerRef
    OwnerRef ..> User : kind=user
    OwnerRef ..> Group : kind=group
    Ownership "1" <-- "0..*" TransactionRequest : OwnershipID
    Ownership "1" <-- "0..*" Transaction : OwnershipID
    TransactionRequest "0..1" <-- "0..1" Transaction : RequestID
    Item "1" <-- "0..*" Like : ItemID
    Item "1" <-- "0..*" Comment : ItemID
    Item "1" <-- "0..*" Tag : ItemID
    class File {
        ID
        Name
        MimeType
        CreatedAt
    }
```

- 過去の所有者は申請の `OwnerAtRequest` と貸出の `OwnerAtCheckout` から辿る。
- 貸出中・申請中は所有者と Policy の変更、個体と親 Item の削除を拒否する。Memo は編集できる。

## 貸出フロー

```mermaid
flowchart LR
    O[個体を指定] -->|Immediate| C{未貸出か}
    O -->|ApprovalRequired| R[申請中]
    O -->|Disable| X[貸出不可]
    R -->|承認時に確認| C
    R -->|拒否・取消| E[申請終了]
    C -->|はい| T[貸出中]
    C -->|いいえ| N[貸出失敗・申請は保留]
    T -->|貸出 ID で返却| F[返却済み]
```

- 申請中は個体を確保しない。承認時に返却予定が未来であることを再確認し、承認と貸出を一括で保存する。
- 個体の確認と保存を一つの操作として扱う。競合で貸出に失敗した場合、申請の承認も確定しない。

## 同じ Item #10 を 3 冊登録した例

| 個体 ID | 所有者 | Policy | 状況 | 即時貸出 |
| --- | --- | --- | --- | --- |
| 101 | User A | Immediate | 貸出中 | 不可 |
| 102 | User A | ApprovalRequired | 未貸出・申請 2 件 | 不可 |
| 103 | Group B | Disable | 未貸出 | 不可 |

- A は総数 2 冊、手元 1 冊。#102 の申請を 1 件承認すると手元は 0 冊。#101 が戻っても #102 の申請には充てない。
- B は手元 1 冊。手元数には Disable の個体も含む。

## 実装

- [domain](domain/ownership.go) が個体の貸出可否を判定し、[usecase](usecase/ownership.go) が所有者別の在庫を集計する。
- [貸出操作](usecase/lending.go) は個体・申請・貸出の Repository を利用する。ユーザーは外部 ID で参照し、認可は全許可。
- 概念説明のため、DB 接続・排他制御・テスト実装は省略。
