package models

import (
	"errors"
)

type Movies struct {
	ID       string `json:"id"`
	Isbn     string `json:"isbn"`
	Title    string
	Director *Director
}

type Director struct {
	FirstName string
	LastName  string
}

var movie1 Movies = Movies{
	ID: "1", Isbn: "43833", Title: "first movie", Director: &Director{
		FirstName: "John",
		LastName:  "Doe",
	},
}

var movie2 Movies = Movies{
	ID: "2", Isbn: "4356", Title: "second movie", Director: &Director{
		FirstName: "john2",
		LastName:  "Ade",
	},
}

var movie3 Movies = Movies{
	ID: "3", Isbn: "54356", Title: "third movie", Director: &Director{
		FirstName: "john3",
		LastName:  "Ade2",
	},
}

var MoviesList = []Movies{movie1, movie2, movie3}

func GetMovie() []Movies {

	return MoviesList
}

func CreateMovie(m *Movies) {
	MoviesList = append(MoviesList, *m)
}

func GetMoviebyID(id string) (Movies, error) {
	for _, item := range MoviesList {
		if item.ID == id {

			return item, nil

		}
	}
	return Movies{}, errors.New("invalid id")
}

func (m *Movies) DeleteMovie() {

	for index, item := range MoviesList {
		if item.ID == m.ID {

			MoviesList = append(MoviesList[:index], MoviesList[index+1:]...)
			break

		}
	}
}

func (m *Movies) UpdateMovie() {

	for i := range MoviesList {
		if MoviesList[i].ID == m.ID {
			MoviesList[i].ID = m.ID
			MoviesList[i].Isbn = m.Isbn
			MoviesList[i].Title = m.Title
			MoviesList[i].Director = m.Director
		}
	}
}
