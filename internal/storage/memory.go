package storage

import (
	"FoodSpots/internal/models"
	"sync"
)

type Storage struct {
	mu sync.RWMutex

	users  map[string]*models.User
	places map[string]*models.Place
	dishes map[string]*models.Dish

	userPlaces  map[string][]string // userID -> []placeID
	placeDishes map[string][]string // placeID -> []dishID

	idCounter int
}

func NewStorage() *Storage {
	return &Storage{
		users:       make(map[string]*models.User),
		places:      make(map[string]*models.Place),
		dishes:      make(map[string]*models.Dish),
		userPlaces:  make(map[string][]string),
		placeDishes: make(map[string][]string),
		idCounter:   1,
	}
}
