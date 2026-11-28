package port

import "context"

// Entity is anything that can be stored under a key.
type Entity interface {
	Key() string
}

// Repository reads entities from the GitHub repo, and builds the file changes to
// write them. It never commits: the blog publisher commits the files together with
// the rebuilt HTML, so each save is one commit.
type Repository[T Entity] interface {
	List(ctx context.Context) ([]T, error)
	Get(ctx context.Context, key string) (T, error)
	// FileFor returns the file that stores v.
	FileFor(v T) (File, error)
	// DeleteFileFor returns the file change that deletes the entity with this key.
	DeleteFileFor(key string) File
}
