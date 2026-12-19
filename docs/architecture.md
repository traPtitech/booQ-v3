# booQ-v3 開発ガイド

## パッケージ構成

- domain
  - アプリケーションのコアとなる構造体を定義
  - データの永続化のためにrepositoryインターフェースを定義する
- usecase
  - domainの構造体を操作するロジックを定義
- repository
  - データベースとの接続を実装
  - domainで定義されたrepositoryインターフェースを実装
- handler
  - リクエストを受け取り、usecaseを呼び出す
  - oapi-codegenで生成されたコードを配置
- storage

### 依存関係

```mermaid
classDiagram
    Item "1" <-- "0..*" Ownership : item
    Ownership *-- OwnerRef
    OwnerRef ..> User : kind=user
    OwnerRef ..> Group : kind=group
    Ownership "1" <-- "0..*" TransactionRequest : source
    Ownership "1" <-- "0..*" Transaction : source
    TransactionRequest "0..1" <-- "0..1" Transaction : request
    Item "1" <-- "0..*" Like : target
    Item "1" <-- "0..*" Comment : target
    Item "1" <-- "0..*" Tag : target
    class File {
        ID
        Name
        MimeType
        CreatedAt
    }
```

- Ownership: itemに対する所有権
    - これを持つのは，GroupかUser
        - Userは，そのままtraQのユーザー
        - Groupは，たとえば"traP"グループの持ち物は備品を表すようにする，など（このほか，プロジェクトの所有物などを想定している）
    - itemId, ownerKind(user or group), ownerIdでPRIMARY KEYとなる
- Transaction: 実際の貸し借り
- TransactionRequest: 実際に貸し借りする前の，貸出許可の申請を表す


## 例

/get/itemsを実装する場合を考えます。

まず、/get/itemsではItemという構造体を使用するので、これをdomainパッケージに定義します。
ここでは、簡単のために以下のように定義します。

```go
package domain

type Item struct {
    ID          int
    Name        string
}
```

次に、このItem構造体を永続化させるためのrepositoryインターフェースをdomainパッケージに定義します。

```go
type ItemRepository interface {
    GetAllItems() ([]Item, error)
	// ... (Delete, Update, Createなど他のメソッドも定義)
}
```

usecaseパッケージにGetItemsというユースケースを定義します。
このusecaseは、ItemRepositoryにのみ依存し、実際のデータベースの実装には依存しません。

```go
package usecase

type ItemUsecase struct {
    itemRepo domain.ItemRepository
}

func NewItemUsecase(itemRepo domain.ItemRepository) *ItemUsecase {
    return &ItemUsecase{itemRepo: itemRepo}
}

func (u *ItemUsecase) GetItems() ([]domain.Item, error) {
    return u.itemRepo.GetAllItems()
}
```

最後に、handlerパッケージにGetItemsを定義します。
このhandlerは、HTTPリクエストを受け取り、usecaseを呼び出します。handlerはusecaseにのみ依存し、データベースの実装には依存しません。

実際には、このHandler構造体がoapi-codegenで生成されたServerInterfaceを実装します。

```go
package handler

type Handler struct {
    itemUsecase *usecase.ItemUsecase
}

func NewHandler(itemUsecase *usecase.ItemUsecase) *Handler {
    return &Handler{itemUsecase: itemUsecase}
}

func (h *Handler) GetItems(c echo.Context) error {
    items, err := h.itemUsecase.GetItems()
    if err != nil {
        return c.JSON(500, map[string]string{"error": "Internal Server Error"})
    }
    return c.JSON(200, items)
}
```

また、repositoryパッケージに、ItemRepositoryインターフェースの実装を定義します。(ここではsqlxを使用していますが、実際の実装はsqlcです。db/queriesにクエリを書き、mise gen-sqlcでコードを生成し、利用するという流れです)

```go
package repository

type ItemRepositoryImpl struct {
    db *sqlx.DB
}

func NewItemRepositoryImpl(db *sqlx.DB) *ItemRepositoryImpl {
    return &ItemRepositoryImpl{db: db}
}

func (r *ItemRepositoryImpl) GetAllItems() ([]domain.Item, error) {
    var items []domain.Item
    err := r.db.Select(&items, "SELECT id, name FROM items")
    if err != nil {
        return nil, err
    }
    return items, nil
}
```

## テスト

このアーキテクチャでは各パッケージが分離されているため、独立してテストができます。
テストでは、モックを使用してパッケージ単体でテストを行います。

### usecase, handlerのテスト

モックには[gomock](https://github.com/uber-go/mock)を使用します。

#### モックの生成

`mock_generate.go`に以下のように記述します。

```go
//go:generate mockgen -source=item.go -destination=./mock/mock_item_repository.go -package=mock_domain
```

これで、`ItemRepository`インターフェースを実装した構造体を（実際にデータベースを使用することなく）テストで利用できるようになります。

#### テストを書く

モックは、例えば以下のように使用します。

```go
ctrl := gomock.NewController(t)
defer ctrl.Finish()

repo := mock_domain.NewMockItemRepository(ctrl)
repo.EXPECT().
    GetByID(2).
    Return(nil, domain.ErrNotFound).
    Times(1)
```

これは、`ItemRepository`のモックの振る舞いについて「`GetByID`メソッドが引数2で呼び出された場合に、`ErrNotFound`エラーを返す」と定義しています。

これを利用すると、例えば

```go
item, err := usecase.GetItemByID(2)
assert.Nil(t, item)
assert.Equal(t, domain.ErrNotFound, err)
```

のように実際のデータベースを使わずにテストできます。

### repositoryのテスト

repositoryのテストでは、[testcontainers](https://golang.testcontainers.org/)を使用します。

`testcontainers`の初期化は`db_test.go`で行われているので、その中にある`setupTestDB`関数を呼び出すことでテスト用のデータベースを利用できます。


## 貸出・申請のトランザクション

わりと非自明な部分なので解説します。

貸出処理では競合が起こりえます。
例えば残り1個の物品に対して2件の貸出処理が同時に残数を確認すると、どちらも数量チェックを通過するので、1個の物品に対し2個分の貸出が成立してしまいます。

### 例

所有数量が1個、貸出中数量が0個で、その物品が申請なしで借りられるときに、AとBがそれぞれ1個ずつ借りようとします。

| 順序 | Aの `Borrow` | Bの `Borrow` |
| --- | --- | --- |
| 1 | 貸出中数量を集計し、0個と確認する | |
| 2 | | 貸出中数量を集計し、0個と確認する |
| 3 | 残り1個なので数量チェックを通過する | |
| 4 | | 残り1個なので数量チェックを通過する |
| 5 | 1個の貸出を登録してコミットする | |
| 6 | | 1個の貸出を登録してコミットする |

同様の競合が
- 貸出-貸出競合（上の場合）
- 承認-承認競合（上とほぼ同じ、申請が必要な物品の場合）
- 貸出/承認-ownership変更競合
    - 最初所有2/貸出中1だったとして、1つ借りようとすると数量チェックが通る。その後貸出処理を完了する前に所有が2から1に変更されると、所有1/貸出中2の状態が発生する
- 申請-policy変更競合
    - transaction request作成時に、policyチェック時はapproval_requiredだったが、申請作成処理の完了前にpolicyがdisableになった場合

に発生するので、これらをロックして回避する必要があります。

### ロックによる回避

#### TxManager

トランザクション処理のために [TxManager](../internal/domain/tx.go) を使います。`WithinTx`のfnで指定された処理は1つのトランザクションとなります。`WithinReadOnlyTx`は読み取り専用のトランザクションです。実際にはrepositoryでトランザクションが実装されます。

ジェネリクスの引数`T`はトランザクションの対象とするrepositoryを表します。たとえばここに`ItemRepository`と`OwnershipRepository`からなる構造体を指定した場合、この2つのテーブルをトランザクションの対象とします。

```go
type TxManager[T any] interface {
    // WithinTx はfnが成功したらコミットし、エラーを返したらロールバックする
    WithinTx(ctx context.Context, fn func(T) error) error

    // WithinReadOnlyTx は複数の読み取りで同じスナップショットを使用する
    WithinReadOnlyTx(ctx context.Context, fn func(T) error) error
}
```

トランザクションは、すべてusecaseで管理します。usecaseの依存に含まれる`TxManager`を使い、トランザクションの範囲を指定します。
repositoryではトランザクションを作りません。

TxManagerの簡単な例:
```go
// usecase/item.go
err := u.txManager.WithinTx(ctx, func(items domain.ItemRepository) error {
	updated, err := items.Update(ctx, item)
	return err
})
```

#### ロック

ロックするには、対象のテーブルが含まれているトランザクションで`FOR UPDATE`などのSQLを実行します。`TxOwnershipRepository.GetForUpdate`は、Ownershipの取得と同時にitemとownershipをロックします。

```go
// repository/ownership.go
func (r *ownershipRepository) GetForUpdate(ctx context.Context, key domain.OwnershipKey) (*domain.Ownership, error) {
    if _, err := r.q.LockItemForShare(ctx, int64(key.ItemID)); err != nil {
		...
    }

    row, err := r.q.LockOwnership(ctx, sqlc.LockOwnershipParams{
        ItemID:    int64(key.ItemID),
        OwnerKind: sqlc.OwnershipsOwnerKind(key.OwnerKind),
        OwnerID:   key.OwnerID,
    })
    if err != nil {
        return nil, err
    }

    return toDomainOwnership(row), nil
}
```

#### 貸出-貸出競合の回避

Aが先にownershipをロックすれば、以下のように回避できます

| 順序 | Aの `Borrow` | Bの `Borrow` |
| --- | --- | --- |
| 1 | `GetForUpdate` で所有情報をロックする | |
| 2 | | 同じ所有情報のロック取得を待つ |
| 3 | 貸出中数量は0個なので、1個の貸出を登録する | 待機中 |
| 4 | コミットしてロックを解放する | 待機中 |
| 5 | | ロックを取得し、Aの貸出を含めて貸出中数量を1個と集計する |
| 6 | | 残り0個なので `domain.ErrInsufficientQuantity` を返す |

同じ所有情報に対する**異なる申請**を同時に承認する場合も、所有情報のロックによって数量の確認と貸出の登録を順番に行います。
残数不足で承認できなかった申請は `pending` のまま残ります。

#### 貸出/承認-ownership変更競合の回避

所有数量が2個、貸出中数量が1個のときに、残り1個の貸出を承認する操作と、所有数量を1個に減らす操作が重なったとします。

| 順序 | `ApproveRequest` | `UpdateOwnership` |
| --- | --- | --- |
| 1 | 申請を取得し、対象の所有情報をロックする | |
| 2 | | 同じ所有情報のロック取得を待つ |
| 3 | 残り1個なので、申請を承認して1個の貸出を登録する | 待機中 |
| 4 | コミットしてロックを解放する | 待機中 |
| 5 | | ロックを取得し、貸出中数量を2個と集計する |
| 6 | | 所有数量を1個に減らすと貸出中数量を下回るため、変更を拒否する |

逆に所有数量の削減が先にコミットされた場合、承認側は所有数量1個、貸出中数量1個として残数を計算するため、貸出を登録できません。

### 同じ申請への承認・却下・取消が競合した場合

別のケースとして、同一のtransaction requestに対し、同時に複数から承認や却下が送信される可能性があります。ただし、これはrepositoryにおいて`status = pending`のものしか更新しないようにすることで、回避できます。

cancelが先に確定した場合の例:

| 順序 | `ApproveRequest` | `CancelRequest` |
| --- | --- | --- |
| 1 | 申請を取得し、`pending` であることを確認する | |
| 2 | 所有情報をロックし、貸出方針と残数を確認する | |
| 3 | | 申請を取得し、`pending` から `cancelled` に更新して確定する |
| 4 | `Request.Save` で承認を試みるが、更新条件に一致する申請は0件 | |
| 5 | `domain.ErrInvalidState` を返し、貸出を登録せずにロールバックする | |

承認時は `Request.Save` が成功してから `Transaction.Create` を呼びます。
貸出の登録に失敗した場合は承認もロールバックし、申請だけが承認済みになるのを防ぎます。

### テスト

[tx_test.go](../internal/repository/tx_test.go)で競合時のテストをしています。goroutineを使って競合を再現しています。

```go
go func() {
    <-start
    var err error
    if tc.policy == domain.ApprovalRequired {
        _, err = uc.ApproveRequest(ctx, "alice", id, "")
    } else {
        _, err = uc.Borrow(ctx, key, "bob", 1, "読書", due, false)
    }
    results <- err
}()
```