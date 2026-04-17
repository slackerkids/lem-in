package model

type Input struct {
	Ants        int
	StartMarker string
	Rooms       []Room
	Comments    []string
	EndMarker   string
	Links       []Link
}

type Room struct {
	Number int
	X      int
	Y      int
}

type Link struct {
	Previous *Room
	Next     *Room
}
