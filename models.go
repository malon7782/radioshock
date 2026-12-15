package main

type Pos struct {
	Y, X int
}

type Tile struct {
	Richness       int
	UnderArtillery bool
}

type Genarator struct {
	Level       int
	PowerOutput int
}

type Radio struct {
	Level     int
	ScanRange int
	SendRange int
	Cost      int
}

// objective
type Signal struct {
	ID         string
	Frequency  float64
	RawMessage *Message
}

// subjective
// im confused by the IDs lol
// ---
// note: i'm seperating these two type of signals
// because the way that a scanning process and a decoding
// process distort the same piece of message are different.
// this is for clarification.
type ScannedSignal struct {
	ID        string
	Frequency float64
	Message   *Message
}

type DecodedSignal struct {
	ID        string
	Frequency float64
	Message   *Message
}

//---

type Settlement struct {
	ID        string
	Pos       Pos
	Frequency float64

	Population int
	SettledPop float64 // gradually appraoch Pop

	Supplies int
	Unrest   int

	Radio     *Radio
	Genarator *Genarator
}

type World struct {
	Day           int
	Width, Height int
	Grid          [][]Tile

	Player   *Settlement
	Entities []*Settlement

	CAActived bool // CA for central antenna

	Score    int
	GameOver bool
}
