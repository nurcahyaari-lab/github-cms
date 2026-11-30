package port

import "context"

// MaxVerificationSize is the biggest verification file that can be uploaded.
// Google's is one short line.
const MaxVerificationSize = 1 << 10

// VerificationService keeps the files that prove to search engines that you own
// the blog, like google1234abcd.html from Google Search Console. They are
// committed at the root of the repo, where the blog serves them as they are.
// Publishing the blog never removes them.
type VerificationService interface {
	// List returns the file names, like google1234abcd.html.
	List(ctx context.Context) ([]string, error)
	// Upload commits a verification file and returns its name. The name comes
	// from the file content, so a file the browser renamed still works.
	Upload(ctx context.Context, data []byte) (string, error)
	Delete(ctx context.Context, name string) error
}
