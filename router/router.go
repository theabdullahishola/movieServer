package router

import "github.com/gin-gonic/gin"

func RegisterRoute(s *gin.Engine) {
	s.GET("/movies", getMovies)
	
	s.GET("/movies/:id", getMovie)
	s.POST("/movies", createMovie)
	s.PUT("/movies/:id", updateMovie)
	s.DELETE("/movies/:id", deleteMovie)
}
