package storage

import (
	"context"
	"io/fs"
)

type InvoiceStorage struct {
	Files fs.FS
}

func (s InvoiceStorage) Read(ctx context.Context, filename string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if filename != "invoice-demo.pdf" {
		return nil, fs.ErrNotExist
	}
	return fs.ReadFile(s.Files, filename)
}
