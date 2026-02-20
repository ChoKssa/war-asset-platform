package handlers

import (
	"net/http"
	"strings"

	"github.com/ChoKssa/war-asset/internal/services"
	"github.com/ChoKssa/war-asset/internal/xerrors"
	"github.com/gin-gonic/gin"
)

const maxUploadSize = 10 << 20 // 10 MB per file
const maxFiles = 10

// UploadImages uploads multipart form files to IPFS (Pinata) and returns their CIDs.
// Form key: "files" (multiple) or "file" (single).
func UploadImages(svc *services.Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		if svc.Tokenisation == nil || svc.Tokenisation.Pinata == nil {
			xerrors.RespondError(c, xerrors.New(xerrors.ServerErr, "upload not configured"))
			return
		}

		form, err := c.MultipartForm()
		if err != nil {
			xerrors.RespondError(c, xerrors.Wrap(xerrors.InvalidInput, "invalid multipart form", err))
			return
		}

		files := form.File["files"]
		if len(files) == 0 {
			files = form.File["file"]
		}
		if len(files) == 0 {
			xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "no files in form (use 'files' or 'file')"))
			return
		}
		if len(files) > maxFiles {
			xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "too many files"))
			return
		}

		ctx := c.Request.Context()
		cids := make([]string, 0, len(files))

		for _, fh := range files {
			if fh.Size > maxUploadSize {
				xerrors.RespondError(c, xerrors.New(xerrors.InvalidInput, "file too large: "+fh.Filename))
				return
			}
			f, err := fh.Open()
			if err != nil {
				xerrors.RespondError(c, xerrors.Wrap(xerrors.ServerErr, "open upload file", err))
				return
			}
			contentType := fh.Header.Get("Content-Type")
			if contentType == "" {
				contentType = "application/octet-stream"
			}
			name := fh.Filename
			if name == "" {
				name = "file"
			}
			cid, err := svc.Tokenisation.Pinata.UploadFile(ctx, name, contentType, f)
			_ = f.Close()
			if err != nil {
				xerrors.RespondError(c, xerrors.Wrap(xerrors.ServerErr, "upload to IPFS failed", err))
				return
			}
			cids = append(cids, cid)
		}

		c.JSON(http.StatusOK, gin.H{"cids": cids})
	}
}

// UploadImage reads a single file from the request body (raw binary) and uploads to Pinata.
// Content-Type header used for the file. Alternative to multipart if front sends one file per request.
func UploadImageBody(svc *services.Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		if svc.Tokenisation == nil || svc.Tokenisation.Pinata == nil {
			xerrors.RespondError(c, xerrors.New(xerrors.ServerErr, "upload not configured"))
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize)
		contentType := c.GetHeader("Content-Type")
		if contentType == "" || strings.HasPrefix(contentType, "application/json") {
			contentType = "application/octet-stream"
		}
		cid, err := svc.Tokenisation.Pinata.UploadFile(c.Request.Context(), "image", contentType, c.Request.Body)
		if err != nil {
			xerrors.RespondError(c, xerrors.Wrap(xerrors.ServerErr, "upload to IPFS failed", err))
			return
		}
		c.JSON(http.StatusOK, gin.H{"cid": cid})
	}
}
