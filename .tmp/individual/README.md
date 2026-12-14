# booQ 個体管理モック

- [実装計画](../_docs/individual-ownership-plan.md) の I01〜I05 を採用。現物 1 個に Ownership を 1 件作り、ID を現物に貼る想定。
- [base](../base/README.md) と同じく、Item に共通情報を持たせる。所有者が同じでも個体ごとに Policy と Memo を設定できる。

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

- 同じ個体の未返却の貸出は最大 1 件。[schema.sql](schema.sql) の生成列で、貸出中の OwnershipID だけを一意にする。
- 所有者が変わっても個体 ID は固定。申請時の OwnerAtRequest と貸出時の OwnerAtCheckout を履歴に残す。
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
