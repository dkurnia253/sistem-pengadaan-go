package handler

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const companyLogoMaxBytes = 2 * 1024 * 1024

var errInvalidCompanyLogo = errors.New("logo harus berupa JPG atau PNG yang valid, maksimal 2 MB")

func validateCompanyLogo(filename, declaredType string, content []byte) (string, error) {
	if len(content) == 0 || len(content) > companyLogoMaxBytes {
		return "", errInvalidCompanyLogo
	}
	extension := strings.ToLower(filepath.Ext(filename))
	contentType := http.DetectContentType(content)
	_, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return "", errInvalidCompanyLogo
	}
	switch {
	case format == "jpeg" && contentType == "image/jpeg" && declaredType == "image/jpeg" && (extension == ".jpg" || extension == ".jpeg"):
		return ".jpg", nil
	case format == "png" && contentType == "image/png" && declaredType == "image/png" && extension == ".png":
		return ".png", nil
	default:
		return "", errInvalidCompanyLogo
	}
}

func storeCompanyLogo(upload multipart.File, filename, declaredType string) (string, error) {
	content, err := io.ReadAll(io.LimitReader(upload, companyLogoMaxBytes+1))
	if err != nil {
		return "", fmt.Errorf("read logo upload: %w", err)
	}
	extension, err := validateCompanyLogo(filename, declaredType, content)
	if err != nil {
		return "", err
	}
	randomName := make([]byte, 16)
	if _, err := rand.Read(randomName); err != nil {
		return "", fmt.Errorf("generate logo filename: %w", err)
	}
	filename = hex.EncodeToString(randomName) + extension
	directory := filepath.Join("uploads", "company")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return "", fmt.Errorf("create company logo directory: %w", err)
	}
	localPath := filepath.Join(directory, filename)
	file, err := os.OpenFile(localPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", fmt.Errorf("create company logo file: %w", err)
	}
	if written, err := file.Write(content); err != nil || written != len(content) {
		_ = file.Close()
		_ = os.Remove(localPath)
		if err == nil {
			err = io.ErrShortWrite
		}
		return "", fmt.Errorf("write company logo file: %w", err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(localPath)
		return "", fmt.Errorf("close company logo file: %w", err)
	}
	return "/uploads/company/" + filename, nil
}

func removeCompanyLogo(path string) error {
	const prefix = "/uploads/company/"
	filename := strings.TrimPrefix(path, prefix)
	if filename == path || filename == "" || filepath.Base(filename) != filename {
		return nil
	}
	return os.Remove(filepath.Join("uploads", "company", filename))
}
