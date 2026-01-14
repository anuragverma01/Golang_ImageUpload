package api

import (
	db "imageupload/db/sqlc"

	"github.com/gin-gonic/gin"
)

type Server struct {
	store  *db.Queries
	router *gin.Engine
}

func NewServer(store *db.Queries) *Server {
	server := &Server{store: store}
	router := gin.Default()
	router.Static("/uploads", "./uploads")

	router.POST("/images", server.uploadImage)
	router.GET("/images", server.listImages)
	router.GET("/images/:id", server.getImage)
	router.DELETE("/images/:id", server.deleteImage)


	server.router = router
	return server
}

func (server *Server) Start(address string) error {
	return server.router.Run(address)
}

func errorResponse(err error) gin.H {
	return gin.H{"error": err.Error()}
}
