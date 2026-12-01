package handler

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestValidateCompanyLogo(t *testing.T) {
	imageData := image.NewRGBA(image.Rect(0, 0, 2, 2))
	imageData.Set(0, 0, color.White)

	var pngData bytes.Buffer
	if err := png.Encode(&pngData, imageData); err != nil {
		t.Fatal(err)
	}
	var jpegData bytes.Buffer
	if err := jpeg.Encode(&jpegData, imageData, nil); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name        string
		filename    string
		contentType string
		content     []byte
		wantExt     string
		wantErr     bool
	}{
		{"png", "logo.png", "image/png", pngData.Bytes(), ".png", false},
		{"jpeg", "logo.jpeg", "image/jpeg", jpegData.Bytes(), ".jpg", false},
		{"extension mismatch", "logo.jpg", "image/png", pngData.Bytes(), "", true},
		{"mime mismatch", "logo.png", "image/jpeg", pngData.Bytes(), "", true},
		{"invalid image", "logo.png", "image/png", []byte("not an image"), "", true},
		{"oversized", "logo.png", "image/png", bytes.Repeat([]byte{0}, companyLogoMaxBytes+1), "", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := validateCompanyLogo(test.filename, test.contentType, test.content)
			if (err != nil) != test.wantErr {
				t.Fatalf("validateCompanyLogo() error = %v, wantErr %v", err, test.wantErr)
			}
			if got != test.wantExt {
				t.Fatalf("extension = %q, want %q", got, test.wantExt)
			}
		})
	}
}
