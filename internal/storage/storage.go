package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"
)

type ObjectStorage interface {
	Upload(ctx context.Context, key string, contentType string, body io.Reader, size int64) error
	Delete(ctx context.Context, key string) error
}

// BuildDocumentKey menghasilkan S3 object key yang terisolasi per organisasi.
func BuildDocumentKey(orgID, docID uuid.UUID, fileExt string) string {
	return fmt.Sprintf("orgs/%s/docs/%s.%s", orgID.String(), docID.String(), fileExt)
}
