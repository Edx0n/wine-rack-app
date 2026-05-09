package models

type Wine struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Region    string  `json:"region"`
	Year      int     `json:"year"`
	Varietal  string  `json:"varietal"`
	Location  string  `json:"location"`
	Price     float64 `json:"price"`
}