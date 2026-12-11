package cloudinary

import (
	"bytes"
	"context"
	"fmt"
	"os"

	cld "github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

type Service struct {
	client *cld.Cloudinary
}

func NewService() (*Service, error) {
	cloudinaryURL := os.Getenv("CLOUDINARY_URL")

	if cloudinaryURL == "" {
		return nil, fmt.Errorf("CLOUDINARY_URL environment variable is not set")
	}

	client, err := cld.NewFromURL(cloudinaryURL)
	if err != nil {
		return nil, fmt.Errorf("initialize cloudinary: %w", err)
	}

	return &Service{
		client: client,
	}, nil
}

func (s *Service) UploadImage(ctx context.Context, image []byte) (string, error) {
	result, err := s.client.Upload.Upload(
		ctx,
		bytes.NewReader(image),
		uploader.UploadParams{
			Folder: "bouwtje-lopen/notities",
		},
	)
	if err != nil {
		return "", fmt.Errorf("upload image to cloudinary: %w", err)
	}

	return result.SecureURL, nil
}
