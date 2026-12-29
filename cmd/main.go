package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/handler"
	"github.com/traPtitech/booQ-v3/internal/handler/openapi"
	"github.com/traPtitech/booQ-v3/internal/middleware"
	"github.com/traPtitech/booQ-v3/internal/repository"
	"github.com/traPtitech/booQ-v3/internal/storage"
	"github.com/traPtitech/booQ-v3/internal/usecase"
)

func main() {
	enableStorage, err := storageEnabled()
	if err != nil {
		log.Fatal(err)
	}

	db, err := repository.NewDB()
	if err != nil {
		log.Fatal(err)
	}

	e := echo.New()

	if os.Getenv("BOOQ_ENV") == "development" {
		e.Logger.SetLevel(log.INFO)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	e.Use(echomiddleware.RequestLoggerWithConfig(echomiddleware.RequestLoggerConfig{
		LogStatus:   true,
		LogURI:      true,
		LogError:    true,
		HandleError: true,
		LogValuesFunc: func(c echo.Context, v echomiddleware.RequestLoggerValues) error {
			if v.Error == nil {
				logger.LogAttrs(context.Background(), slog.LevelInfo, "REQUEST",
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
				)
			} else {
				logger.LogAttrs(context.Background(), slog.LevelError, "REQUEST_ERROR",
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
					slog.String("error", v.Error.Error()),
				)
			}

			return nil
		},
	}))
	e.Use(echomiddleware.Recover())
	e.Use(middleware.AuthMiddleware)

	groupRepo := repository.NewGroupRepository(db)
	authorizer := usecase.NewAuthorizer(groupRepo)

	ownershipRepo := repository.NewOwnershipRepository(db)

	itemTxManager := repository.NewTxManager(db, func(tx *sql.Tx) domain.ItemRepository {
		return repository.NewItemRepository(tx)
	})

	ownershipTxManager := repository.NewTxManager(db, func(tx *sql.Tx) usecase.OwnershipRepositories {
		return usecase.OwnershipRepositories{
			Item:        repository.NewItemRepository(tx),
			Ownership:   repository.NewTxOwnershipRepository(tx),
			Transaction: repository.NewTransactionRepository(tx),
			Request:     repository.NewRequestRepository(tx),
		}
	})

	lendingTxManager := repository.NewTxManager(db, func(tx *sql.Tx) usecase.LendingRepositories {
		return usecase.LendingRepositories{
			Ownership:   repository.NewTxOwnershipRepository(tx),
			Transaction: repository.NewTransactionRepository(tx),
			Request:     repository.NewRequestRepository(tx),
		}
	})

	itemUC := usecase.NewItemUseCase(itemTxManager)
	ownershipUC := usecase.NewOwnershipUseCase(ownershipRepo, ownershipTxManager, authorizer)

	transactionUC := usecase.NewTransactionUseCase(
		lendingTxManager,
		repository.NewRequestRepository(db),
		repository.NewTransactionRepository(db),
		authorizer,
	)

	var fileUC usecase.FileUseCase
	if enableStorage {
		fileUC = usecase.NewFileUseCase(repository.NewFileRepository(db), newFileStorage())
	}

	commentTxManager := repository.NewTxManager(db, func(tx *sql.Tx) domain.CommentRepository {
		return repository.NewCommentRepository(tx)
	})

	commentUC := usecase.NewCommentUseCase(commentTxManager)

	h := handler.NewHandler(itemUC, ownershipUC, transactionUC, fileUC, commentUC)
	openapi.RegisterHandlers(e, h)

	e.Logger.Fatal(e.Start(":3001"))
}

func storageEnabled() (bool, error) {
	value, ok := os.LookupEnv("ENABLE_STORAGE")
	if !ok {
		return true, nil
	}

	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid ENABLE_STORAGE value %q: %w", value, err)
	}
	return enabled, nil
}

func newFileStorage() domain.FileStorage {
	if os.Getenv("S3_BUCKET") != "" {
		// S3
		s, err := storage.NewS3Storage(
			os.Getenv("S3_BUCKET"),
			os.Getenv("S3_REGION"),
			os.Getenv("S3_ENDPOINT"),
			os.Getenv("S3_ACCESS_KEY"),
			os.Getenv("S3_SECRET_KEY"),
		)
		if err != nil {
			log.Fatal(err)
		}
		return s
	}

	// ローカルストレージ
	dir := os.Getenv("UPLOAD_DIR")
	if dir == "" {
		dir = "./uploads"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	s, err := storage.NewLocalStorage(dir)
	if err != nil {
		log.Fatal(err)
	}
	return s
}
