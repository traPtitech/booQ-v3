package handler_test

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
	mock_domain "github.com/traPtitech/booQ-v3/internal/domain/mock"
	"github.com/traPtitech/booQ-v3/internal/handler"
	"github.com/traPtitech/booQ-v3/internal/handler/openapi"
	"github.com/traPtitech/booQ-v3/internal/middleware"
	"github.com/traPtitech/booQ-v3/internal/storage"
	"github.com/traPtitech/booQ-v3/internal/usecase"
	"go.uber.org/mock/gomock"
)

func TestPostFile(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var jpg, transparent bytes.Buffer
	require.NoError(t, jpeg.Encode(&jpg, img, nil))
	require.NoError(t, png.Encode(&transparent, img))

	id := uuid.New()
	wantFile := fmt.Sprintf(`{"id":"%s","url":"/api/files/%s"}`, id, id)

	tests := []struct {
		name        string
		disabled    bool
		contentType string
		data        []byte
		createErr   error
		wantStatus  int
		wantBody    string
	}{
		{
			name:        "success: upload JPEG",
			contentType: "image/jpeg",
			data:        jpg.Bytes(),
			wantStatus:  http.StatusCreated,
			wantBody:    wantFile,
		},
		{
			name:        "success: convert transparent PNG to JPEG",
			contentType: "image/png",
			data:        transparent.Bytes(),
			wantStatus:  http.StatusCreated,
			wantBody:    wantFile,
		},
		{
			name:        "failure: disabled storage with valid JPEG",
			disabled:    true,
			contentType: "image/jpeg",
			data:        jpg.Bytes(),
			wantStatus:  http.StatusServiceUnavailable,
			wantBody:    `"ファイル保存機能は使えません"`,
		},
		{
			name:       "failure: disabled storage before file validation",
			disabled:   true,
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   `"ファイル保存機能は使えません"`,
		},
		{
			name:       "failure: missing file",
			wantStatus: http.StatusBadRequest,
			wantBody:   `"ファイルを指定してください"`,
		},
		{
			name:        "failure: unsupported content type",
			contentType: "text/plain",
			data:        jpg.Bytes(),
			wantStatus:  http.StatusBadRequest,
			wantBody:    `"JPEGまたはPNG形式の画像を指定してください"`,
		},
		{
			name:        "failure: invalid image",
			contentType: "image/jpeg",
			data:        []byte("invalid"),
			wantStatus:  http.StatusBadRequest,
			wantBody:    `"JPEGまたはPNG形式の画像を指定してください"`,
		},
		{
			name:        "failure: too large",
			contentType: "image/jpeg",
			data:        make([]byte, 3*1024*1024+1),
			wantStatus:  http.StatusBadRequest,
			wantBody:    `"ファイルサイズは3MB以下にしてください"`,
		},
		{
			name:        "failure: metadata insert failed",
			contentType: "image/jpeg",
			data:        jpg.Bytes(),
			createErr:   errors.New("insert failed"),
			wantStatus:  http.StatusInternalServerError,
			wantBody:    `"ファイルのアップロードに失敗しました（insert failed）"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mock_domain.NewMockFileRepository(ctrl)
			store := storage.NewMemoryStorage()
			if tc.wantStatus == http.StatusCreated || tc.createErr != nil {
				repo.EXPECT().
					Create(gomock.Any()).
					DoAndReturn(func(file *domain.File) (*domain.File, error) {
						assert.Equal(t, "image/jpeg", file.MimeType)
						reader, err := store.Open(file.Name)
						require.NoError(t, err)
						defer reader.Close()

						decoded, err := jpeg.Decode(reader)
						require.NoError(t, err)
						assert.Equal(t, img.Bounds(), decoded.Bounds())

						if tc.createErr != nil {
							return nil, tc.createErr
						}

						return &domain.File{
							ID:       id,
							Name:     file.Name,
							MimeType: file.MimeType,
						}, nil
					})
			}

			var uc usecase.FileUseCase
			if !tc.disabled {
				uc = usecase.NewFileUseCase(repo, store)
			}

			e := echo.New()
			e.Use(middleware.AuthMiddleware)
			h := handler.NewHandler(nil, nil, nil, uc, nil)
			openapi.RegisterHandlers(e, h)

			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			if tc.contentType != "" {
				header := make(textproto.MIMEHeader)
				header.Set("Content-Disposition", `form-data; name="file"; filename="image"`)
				header.Set(echo.HeaderContentType, tc.contentType)

				part, err := writer.CreatePart(header)
				require.NoError(t, err)
				_, err = part.Write(tc.data)
				require.NoError(t, err)
			}
			require.NoError(t, writer.Close())

			req := httptest.NewRequest(http.MethodPost, "/files", &body)
			req.Header.Set("X-Forwarded-User", "alice")
			req.Header.Set(echo.HeaderContentType, writer.FormDataContentType())

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			require.Equal(t, tc.wantStatus, rec.Code)
			assert.JSONEq(t, tc.wantBody, rec.Body.String())
		})
	}
}

func TestGetFile(t *testing.T) {
	file := &domain.File{
		ID:       uuid.New(),
		Name:     "image.jpg",
		MimeType: "image/jpeg",
	}
	path := fmt.Sprintf("/files/%s", file.ID)
	var jpg bytes.Buffer
	require.NoError(t, jpeg.Encode(&jpg, image.NewRGBA(image.Rect(0, 0, 2, 2)), nil))

	tests := []struct {
		name       string
		path       string
		disabled   bool
		file       *domain.File
		getErr     error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "success: stream stored JPEG",
			path:       path,
			file:       file,
			wantStatus: http.StatusOK,
		},
		{
			name:       "failure: disabled storage",
			path:       path,
			disabled:   true,
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   `"ファイル保存機能は使えません"`,
		},
		{
			name:       "failure: disabled storage before UUID validation",
			path:       "/files/invalid",
			disabled:   true,
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   `"ファイル保存機能は使えません"`,
		},
		{
			name:       "failure: invalid UUID",
			path:       "/files/invalid",
			wantStatus: http.StatusBadRequest,
			wantBody:   `"不正なfileIdです"`,
		},
		{
			name:       "failure: unknown ID",
			path:       path,
			getErr:     domain.ErrNotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "failure: missing stored file",
			path:       path,
			file:       file,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "failure: metadata lookup failed",
			path:       path,
			getErr:     errors.New("query failed"),
			wantStatus: http.StatusInternalServerError,
			wantBody:   `"ファイルの取得に失敗しました（query failed）"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mock_domain.NewMockFileRepository(ctrl)
			store := storage.NewMemoryStorage()
			if tc.file != nil || tc.getErr != nil {
				repo.EXPECT().
					GetByID(file.ID).
					Return(tc.file, tc.getErr)
			}
			if tc.wantStatus == http.StatusOK {
				require.NoError(t, store.Save(file.Name, bytes.NewReader(jpg.Bytes())))
			}

			var uc usecase.FileUseCase
			if !tc.disabled {
				uc = usecase.NewFileUseCase(repo, store)
			}

			e := echo.New()
			e.Use(middleware.AuthMiddleware)
			h := handler.NewHandler(nil, nil, nil, uc, nil)
			openapi.RegisterHandlers(e, h)

			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("X-Forwarded-User", "alice")

			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			require.Equal(t, tc.wantStatus, rec.Code)
			switch tc.wantStatus {
			case http.StatusOK:
				assert.Equal(t, file.MimeType, rec.Header().Get(echo.HeaderContentType))
				assert.Equal(t, jpg.Bytes(), rec.Body.Bytes())
			case http.StatusNotFound:
				assert.Empty(t, rec.Body.String())
			default:
				assert.JSONEq(t, tc.wantBody, rec.Body.String())
			}
		})
	}
}
