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
	Level int
	Cost  int
}

// objective
type Signal struct {
	ID        string
	Pos       Pos
	Frequency float64
	Power     float64
	Angle     float64
	BeamWidth float64 //fixed 45 degrees for the player
	Message   Msg
}

// subjective
// ---
// note: i'm seperating these two type of signals
// because the way that a scanning process and a decoding
// process distort the same piece of message are different.
// this is for clarification.
type ScannedSignal struct {
	ID        string
	Frequency float64
	Angle     float64
	Strength  float64
	Message   Msg
}

type DecodedSignal struct {
	ID        string
	Frequency float64
	Message   Msg
}

//---

type Settlement struct {
	ID        string
	Pos       Pos
	Frequency float64

	Population int
	SettledPop float64 // gradually approach Pop
	Supplies   int
	Unrest     int

	Radio     *Radio
	Genarator *Genarator
	PowerUsed int
	Stamina   int

	ScannedSignals []ScannedSignal
	DecodedSignals []DecodedSignal
}

type World struct {
	Day           int
	Width, Height int
	Grid          [][]Tile

	Player   *Settlement
	Entities []*Settlement // including the player
	Signals  []*Signal

	CAActived bool // CA for central antenna

	Score    int
	GameOver bool
}
