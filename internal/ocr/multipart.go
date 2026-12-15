package ocr

import (
	"io"
	"mime/multipart"
	"strings"

	"github.com/gin-gonic/gin"
)

const maxImageBytes = 8 << 20 // 8MiB

// ReadUploadImage reads multipart file from field "file" or "image".
func ReadUploadImage(c *gin.Context) ([]byte, string, error) {
	fh, err := c.FormFile("file")
	if err != nil {
		fh, err = c.FormFile("image")
	}
	if err != nil {
		return nil, "", ErrInvalidImage
	}
	return readFileHeader(fh)
}

func readFileHeader(fh *multipart.FileHeader) ([]byte, string, error) {
	if fh == nil || fh.Size == 0 {
		return nil, "", ErrInvalidImage
	}
	if fh.Size > maxImageBytes {
		return nil, "", ErrInvalidImage
	}
	f, err := fh.Open()
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxImageBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) == 0 || len(data) > maxImageBytes {
		return nil, "", ErrInvalidImage
	}
	return data, fh.Filename, nil
}

// SideFromRequest reads id-card side from form or query.
func SideFromRequest(c *gin.Context) string {
	side := strings.TrimSpace(c.PostForm("side"))
	if side == "" {
		side = strings.TrimSpace(c.PostForm("id_card_side"))
	}
	if side == "" {
		side = strings.TrimSpace(c.Query("side"))
	}
	if side == "" {
		side = strings.TrimSpace(c.Query("id_card_side"))
	}
	return normalizeSide(side)
}
