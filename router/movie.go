package router

import (
	"movie-server/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func getMovies(c *gin.Context) {
	movies := models.GetMovie()

	c.JSON(http.StatusOK, movies)
}
func getMovie(c *gin.Context) {
	id := c.Param("id")
	movie, err := models.GetMoviebyID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cant get movie"})
		return
	}
	c.JSON(http.StatusOK, movie)
}

func createMovie(c *gin.Context) {
	var movie models.Movies

	err := c.ShouldBindJSON(&movie)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cant post data"})
		return
	}
	models.CreateMovie(&movie)
	c.JSON(http.StatusOK, gin.H{"message": "movie posted successfully"})
}

func deleteMovie(c *gin.Context) {

	id := c.Param("id")
	movie, err := models.GetMoviebyID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cant get movie"})
		return
	}
	movie.DeleteMovie()
	c.JSON(http.StatusOK, gin.H{"message": "movie deleted successfully"})
}

func updateMovie(c *gin.Context) {
	id := c.Param("id")
	_, err := models.GetMoviebyID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cant get movie"})
		return
	}
	var updatedMovie models.Movies

	updatedMovie.ID = id

	err = c.ShouldBindJSON(&updatedMovie)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cant get movie id"})
		return
	}
	updatedMovie.UpdateMovie()
	c.JSON(http.StatusOK, gin.H{"message": "movie updated successfully"})

}
