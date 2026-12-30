package costnative

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
)

// UploadFile is one file of an upload. Its name says what it is, such as costs.csv.gz.
type UploadFile struct {
	Name    string
	Content io.Reader
}

// UploadCustomCosts sends the files of one FOCUS export run to the custom connection it names: .csv or
// .csv.gz files with one header, up to 90 MB together, or one e-invoice where the connection takes
// invoices. The files are read into memory first. The API accepts them as pending and answers before it
// has read the rows, so read the upload again until its status says it is done. An upload is not sent
// again after a lost connection, because it may have arrived.
func (c *Client) UploadCustomCosts(ctx context.Context, connectionID string, files []UploadFile, opts ...RequestOption) (*CustomCostUpload, error) {
	if len(files) == 0 {
		return nil, errors.New("costnative: an upload needs at least one file")
	}
	var form bytes.Buffer
	parts := multipart.NewWriter(&form)
	for _, file := range files {
		if file.Name == "" || file.Content == nil {
			return nil, errors.New("costnative: each file of an upload needs its name, such as costs.csv, and its content")
		}
		part, err := parts.CreateFormFile("file", file.Name)
		if err != nil {
			return nil, fmt.Errorf("costnative: adding %s to the upload: %w", file.Name, err)
		}
		if _, err := io.Copy(part, file.Content); err != nil {
			return nil, fmt.Errorf("costnative: reading %s: %w", file.Name, err)
		}
	}
	if err := parts.Close(); err != nil {
		return nil, fmt.Errorf("costnative: closing the upload: %w", err)
	}
	args := call{ids: []string{connectionID}, raw: form.Bytes(), contentType: parts.FormDataContentType()}
	return send[CustomCostUpload](ctx, c, opUploadCustomCosts, args, opts)
}
