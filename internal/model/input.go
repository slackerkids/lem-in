package model

type Input struct {
	Ants      int
	StartRoom *Room
	Rooms     []Room
	Comments  []string
	EndRoom   *Room
	Links     []Link
}

type Room struct {
	Name string
	X    int
	Y    int
}

type Link struct {
	Previous *Room
	Next     *Room
}
