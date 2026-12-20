# booQ 期間予約モック

- [base](../base/README.md) に [期間予約の設計案](../_docs/reservation.md)（R01〜R05）を適用。
- 所有単位は `(ItemID, OwnerKind, OwnerID)`。同じ物品でも所有者ごとに空きを計算する。
- ユーザーは外部 ID で参照。認可は全許可。DB 接続・排他制御・テストは対象外。

## base からの変更点

| 対象 | base | 期間予約版 |
| --- | --- | --- |
| [申請・承認](domain/transaction_request.go) | 承認すると貸出開始 | `StartsAt` で申請を区別。通常申請は承認で貸出開始、予約申請は承認で予約確定 |
| [予約・受取](usecase/reservation.go) | 今すぐ借りる操作のみ | `Reservation` を追加。期間と数量を指定して確定し、受取時に貸出を作成。受取前は取消・失効が可能 |
| [在庫判定](domain/availability.go) | 現在の未返却数から残数を判定 | 直接貸出・通常申請の承認でも返却予定までの確定予約を考慮。受取時は手元数を確認 |
| [所有設定・削除](usecase/ownership.go) | 減数時は未返却数、削除時は未返却と申請中の有無を確認 | 減数時は将来の最大同時使用数も確認。確定予約があれば Policy 変更と削除を拒否 |
| [詳細・検索](domain/item.go) | 貸出中の借り手で検索 | 個々の Ownership に予約一覧を追加し、`ReservedBy` で予約者を検索可能に |
| [履歴の参照](schema.sql) | 申請経由の貸出は `RequestID` で申請を参照 | `reservations` テーブルを追加。予約経由の貸出は `ReservationID` で予約を参照 |

## モデルの関係

```mermaid
classDiagram
    Item "1" <-- "0..*" Ownership : ItemID
    Ownership *-- OwnerRef
    OwnerRef ..> User : kind=user
    OwnerRef ..> Group : kind=group
    Ownership "1" <-- "0..*" TransactionRequest : OwnershipKey
    Ownership "1" <-- "0..*" Reservation : OwnershipKey
    Ownership "1" <-- "0..*" Transaction : OwnershipKey
    TransactionRequest "0..1" <-- "0..1" Reservation : RequestID
    TransactionRequest "0..1" <-- "0..1" Transaction : RequestID
    Reservation "0..1" <-- "0..1" Transaction : ReservationID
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

- 承認した申請 1 件から、通常申請なら貸出 1 件、予約申請なら予約 1 件が生まれる。
- 予約経由の貸出は `ReservationID` だけを持ち、元の申請は `Reservation.RequestID` から辿る。
- 申請も予約も経ない直接貸出では、`RequestID` と `ReservationID` はどちらも未設定。

## 申請から返却まで

```mermaid
flowchart LR
    N[今借りる] -->|Immediate| T[Transaction / 貸出中]
    N -->|ApprovalRequired| Q[TransactionRequest / 通常申請]
    Q -->|承認| T
    F[期間を指定] -->|Immediate| R[Reservation / 確定]
    F -->|ApprovalRequired| P[TransactionRequest / 予約申請]
    P -->|開始前に承認| R
    R -->|期間内に受取| T
    R -->|取消・失効| X[予約枠を解放]
    T -->|全量返却| Y[返却済み]
```

- 申請中は数量を確保しない。未承認の予約申請は開始時、未受取の予約は終了時に失効する。
- 受取時に実物が不足した場合は予約を維持。終了時刻まで再試行できる。
- 有効な申請・確定予約がある間は Policy を変更できない。所有者移転後の履歴は未決。

## 在庫の判定

- 手元の数量は所有総数から未返却数を引く。受取時はこの数量を使う。
- 期間の空きは所有総数から `[開始, 終了)` の最大同時使用数を引く。延滞分は返却まで数える。
- 例として総数 3 台で 10〜11 時と 11〜12 時に各 2 台の予約があれば、10〜12 時に追加で貸せるのは 1 台。

## 実装の対応

```mermaid
flowchart TD
    L[LendingUseCase] --> I[Inventory]
    O[OwnershipUseCase] --> I
    R[ReservationUseCase] --> I
    I --> A[Ownership.AvailabilityForPeriod]
    I --> D[domain の Repository インターフェース]
    R --> Q[TransactionRequest]
    L --> Q
    Q -->|予約承認| B[Reservation]
    Q -->|通常承認| T[Transaction]
    B -->|受取| T
```

- [予約操作](usecase/reservation.go)・[通常貸出と共通の申請取消・拒否・返却](usecase/lending.go)
- [在庫照会と所有設定](usecase/ownership.go)・[期間の集計](domain/availability.go)・[予約の状態遷移](domain/reservation.go)
- [概念スキーマ](schema.sql) では通常申請を貸出から、予約申請を予約から参照する。
