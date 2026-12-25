package main

func NewWorld() *World {
	p := Settlement {
		ID: "player",
		Pos: Pos{100, 20},
		Radio: &Radio {
			ScanRange: 2,
		},
	}
	return &World{
		Day: 0,
		Width: 200,
		Height: 200,
		Player: &p,
	}
}

func (w *World) NextDay() { w.Day += 1 }
