package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/traPtitech/booQ-v3/internal/domain"
	"github.com/traPtitech/booQ-v3/internal/handler/openapi"
)

func (h *handler) PostFile(ctx echo.Context) error {
	if h.fileUseCase == nil {
		return ctx.JSON(http.StatusServiceUnavailable, "ファイル保存機能は使えません")
	}

	file, err := ctx.FormFile("file")
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, "ファイルを指定してください")
	}

	// ファイルを開く
	src, err := file.Open()
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, fmt.Sprintf("ファイルを開けませんでした（%v）", err))
	}
	defer src.Close()

	// Content-Type 取得
	contentType := file.Header.Get("Content-Type")

	// Content-Type ヘッダーのバリデーション
	if contentType != "image/jpeg" && contentType != "image/png" {
		return ctx.JSON(http.StatusBadRequest, "JPEGまたはPNG形式の画像を指定してください")
	}

	// UseCase 呼び出し
	uploadedFile, err := h.fileUseCase.Upload(src, contentType, file.Size)
	if err != nil {
		if errors.Is(err, domain.ErrFileTooLarge) {
			return ctx.JSON(http.StatusBadRequest, "ファイルサイズは3MB以下にしてください")
		}
		if errors.Is(err, domain.ErrInvalidFileType) {
			return ctx.JSON(http.StatusBadRequest, "JPEGまたはPNG形式の画像を指定してください")
		}
		return ctx.JSON(http.StatusInternalServerError, fmt.Sprintf("ファイルのアップロードに失敗しました（%v）", err))
	}

	// レスポンス
	url := fmt.Sprintf("/api/files/%s", uploadedFile.ID)
	return ctx.JSON(http.StatusCreated, openapi.File{
		Id:  &uploadedFile.ID,
		Url: &url,
	})
}

func (h *handler) GetFile(ctx echo.Context, fileId string) error {
	if h.fileUseCase == nil {
		return ctx.JSON(http.StatusServiceUnavailable, "ファイル保存機能は使えません")
	}

	id, err := uuid.Parse(fileId)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, "不正なfileIdです")
	}

	// UseCase 呼び出し
	reader, file, err := h.fileUseCase.GetFile(id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return ctx.NoContent(http.StatusNotFound)
		}
		return ctx.JSON(http.StatusInternalServerError, fmt.Sprintf("ファイルの取得に失敗しました（%v）", err))
	}
	defer reader.Close()

	// ファイルをストリームで返す
	return ctx.Stream(http.StatusOK, file.MimeType, reader)
}
