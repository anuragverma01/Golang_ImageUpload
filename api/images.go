package api

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	db "imageupload/db/sqlc"

	"github.com/gin-gonic/gin"
)

const maxUploadSize = 5 << 20 // 5 MB

// Image upload api
 func (s *Server) uploadImage(ctx *gin.Context) {
	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, maxUploadSize)

	file, err := ctx.FormFile("image")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "image is required"})
		return
	}

	ext := filepath.Ext(file.Filename)
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "only jpg, jpeg, png allowed"})
		return
	}

	path, err := saveFile(ctx, file)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}


	arg := db.CreateImageParams{
		Filename: file.Filename,
		Path:     path,
		Size:     file.Size,
	}

	img, err := s.store.CreateImage(ctx, arg)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, img)
}

// List image api
func (s *Server) listImages(ctx *gin.Context) {
	images, err := s.store.ListImages(ctx)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, images)
}

// Get sinngle image api
func (s *Server) getImage(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(400, gin.H{"error": "invalid id"})
		return
	}

	img, err := s.store.GetImage(ctx, id)
	if err != nil {
		ctx.JSON(404, gin.H{"error": "image not found"})
		return
	}

	ctx.JSON(200, img)
}

// Delete image api
func (s *Server) deleteImage(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(400, gin.H{"error": "invalid id"})
		return
	}

	err = s.store.DeleteImage(ctx, id)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{"message": "image deleted successfully"})
}

// FILE SAVE HELPER
func saveFile(ctx *gin.Context, file *multipart.FileHeader) (string, error) {
	os.MkdirAll("uploads", 0755)

	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	path := filepath.Join("uploads", filename)

	if err := ctx.SaveUploadedFile(file, path); err != nil {
		return "", err
	}
	return path, nil
}
