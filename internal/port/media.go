package port

import "context"

// UploadsDir is the folder of the blog repo that holds uploaded images.
// The blog serves it at /uploads/.
const UploadsDir = "uploads"

// MaxUploadSize is the biggest image that can be uploaded.
const MaxUploadSize = 10 << 20

// MediaService stores images in the blog repo.
type MediaService interface {
	// Upload commits the image and returns its URL on the blog, like
	// /uploads/2026/11/1764316800123.png. The name is the upload time in Unix
	// milliseconds; the type comes from the file content, not its name.
	Upload(ctx context.Context, data []byte) (string, error)
	// File returns an uploaded image. p is its path in the repo, like uploads/2026/11/1764316800123.png.
	File(ctx context.Context, p string) ([]byte, error)
}
