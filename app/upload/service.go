package upload

import (
	"context"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	bizerr "nova-api/pkg/errors"
)

type UploadService struct{}

func (s UploadService) Upload(ctx context.Context, file *multipart.FileHeader) (*UploadResult, error) {
	if file == nil {
		return nil, bizerr.New("请选择文件")
	}

	dir := filepath.Join("runtime", "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	ext := filepath.Ext(file.Filename)
	name := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	dst := filepath.Join(dir, name)

	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		return nil, err
	}
	defer out.Close()

	if _, err = out.ReadFrom(src); err != nil {
		return nil, err
	}

	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	return &UploadResult{
		Name: file.Filename,
		Size: file.Size,
		Type: contentType,
		URL:  "/uploads/" + name,
	}, nil
}
