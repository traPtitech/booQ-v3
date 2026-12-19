package usecase_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traPtitech/booQ-v3/internal/domain"
	mock_domain "github.com/traPtitech/booQ-v3/internal/domain/mock"
	"github.com/traPtitech/booQ-v3/internal/usecase"
	"go.uber.org/mock/gomock"
)

func TestUpload(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 4))
	var transparentPNG, blackJPEG bytes.Buffer
	require.NoError(t, png.Encode(&transparentPNG, img))
	require.NoError(t, jpeg.Encode(&blackJPEG, img, nil))

	const limit = 3 * 1024 * 1024
	atLimit := make([]byte, limit)
	copy(atLimit, blackJPEG.Bytes())

	errSave := errors.New("save failed")
	errCreate := errors.New("create failed")

	tests := []struct {
		name        string
		data        []byte
		contentType string
		wantColor   color.Gray
		saveErr     error
		createErr   error
		wantErr     error
	}{
		{
			name:        "success: upload JPEG at the 3 MB limit",
			data:        atLimit,
			contentType: "image/jpeg",
			wantColor:   color.Gray{Y: 0},
		},
		{
			name:        "success: flatten transparent PNG onto white JPEG background",
			data:        transparentPNG.Bytes(),
			contentType: "image/png",
			wantColor:   color.Gray{Y: 255},
		},
		{
			name:        "failure: one byte over the limit",
			data:        make([]byte, limit+1),
			contentType: "image/jpeg",
			wantErr:     domain.ErrFileTooLarge,
		},
		{
			name:        "failure: unsupported MIME type",
			data:        blackJPEG.Bytes(),
			contentType: "image/gif",
			wantErr:     domain.ErrInvalidFileType,
		},
		{
			name:        "failure: invalid image data",
			data:        []byte("invalid"),
			contentType: "image/png",
			wantErr:     domain.ErrInvalidFileType,
		},
		{
			name:        "failure: storage write failed",
			data:        blackJPEG.Bytes(),
			contentType: "image/jpeg",
			saveErr:     errSave,
			wantErr:     errSave,
		},
		{
			name:        "failure: metadata insert failed",
			data:        blackJPEG.Bytes(),
			contentType: "image/jpeg",
			createErr:   errCreate,
			wantErr:     errCreate,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mock_domain.NewMockFileRepository(ctrl)
			storage := mock_domain.NewMockFileStorage(ctrl)

			var want *domain.File
			if tc.wantErr == nil || tc.saveErr != nil || tc.createErr != nil {
				var filename string
				save := storage.EXPECT().
					Save(gomock.Any(), gomock.Any()).
					DoAndReturn(func(name string, src io.Reader) error {
						filename = name
						base, ok := strings.CutSuffix(name, ".jpg")
						require.True(t, ok)
						id, err := uuid.Parse(base)
						require.NoError(t, err)
						assert.NotEqual(t, uuid.Nil, id)

						decoded, err := jpeg.Decode(src)
						require.NoError(t, err)
						assert.Equal(t, img.Bounds(), decoded.Bounds())
						assert.Equal(t, tc.wantColor, color.GrayModel.Convert(decoded.At(0, 0)))

						return tc.saveErr
					})

				if tc.saveErr == nil {
					repo.EXPECT().
						Create(gomock.Any()).
						After(save).
						DoAndReturn(func(file *domain.File) (*domain.File, error) {
							assert.Equal(t, filename, file.Name)
							assert.Equal(t, "image/jpeg", file.MimeType)
							if tc.createErr != nil {
								return nil, tc.createErr
							}

							want = &domain.File{
								ID:        uuid.New(),
								Name:      filename,
								MimeType:  "image/jpeg",
								CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
							}
							return want, nil
						})
				}
			}

			uc := usecase.NewFileUseCase(repo, storage)
			got, err := uc.Upload(bytes.NewReader(tc.data), tc.contentType, int64(len(tc.data)))

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, want, got)
		})
	}
}

func TestGetFile(t *testing.T) {
	file := &domain.File{
		ID:        uuid.New(),
		Name:      "image.jpg",
		MimeType:  "image/jpeg",
		CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	errGet := errors.New("lookup failed")
	errOpen := errors.New("open failed")

	tests := []struct {
		name    string
		getErr  error
		openErr error
		wantErr error
	}{
		{
			name: "success: return file contents and metadata",
		},
		{
			name:    "failure: metadata not found",
			getErr:  domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
		{
			name:    "failure: repository error",
			getErr:  errGet,
			wantErr: errGet,
		},
		{
			name:    "failure: stored file not found",
			openErr: domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
		{
			name:    "failure: storage error",
			openErr: errOpen,
			wantErr: errOpen,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repo := mock_domain.NewMockFileRepository(ctrl)
			storage := mock_domain.NewMockFileStorage(ctrl)

			if tc.getErr != nil {
				repo.EXPECT().
					GetByID(file.ID).
					Return(nil, tc.getErr)
			} else {
				repo.EXPECT().
					GetByID(file.ID).
					Return(file, nil)

				var src io.ReadCloser
				if tc.openErr == nil {
					src = io.NopCloser(strings.NewReader("file contents"))
				}

				storage.EXPECT().
					Open(file.Name).
					Return(src, tc.openErr)
			}

			uc := usecase.NewFileUseCase(repo, storage)
			reader, got, err := uc.GetFile(file.ID)

			require.ErrorIs(t, err, tc.wantErr)
			if tc.wantErr != nil {
				assert.Nil(t, reader)
				assert.Nil(t, got)
				return
			}

			require.NotNil(t, reader)
			defer reader.Close()

			assert.Equal(t, file, got)
			data, err := io.ReadAll(reader)
			require.NoError(t, err)
			assert.Equal(t, "file contents", string(data))
		})
	}
}
