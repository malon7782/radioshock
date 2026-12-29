package main

func NewWorld() *World {
	//temporary
	//for end-to-end demo
	p := Settlement{
		ID:         "player",
		Pos:        Pos{20, 30},
		Population: 100,
		Supplies:   100,
		Stamina:    2,
		Radio: &Radio{
			Level: 2,
		},
	}
	g := make([][]Tile, 100)
	for i := range g {
		g[i] = make([]Tile, 100)
	}
	return &World{
		Day:      0,
		Width:    100,
		Height:   100,
		Player:   &p,
		Entities: []*Settlement{&p},
		Grid:     g,
		Signals: []*Signal{
			&Signal{
				Pos:       Pos{22, 31},
				Power:     5.0,
				BeamWidth: 60.0,
				Angle:     225.0,
				Frequency: 1026,
			},
			&Signal{
				Pos:       Pos{0, 0},
				Power:     20.0,
				BeamWidth: 360.0,
				Angle:     0.0,
				Frequency: 1032,
			},
		},
	}
}

func (w *World) NextDay() {
	w.Day += 1

	for _, s := range w.Entities {
		tile := w.Grid[s.Pos.Y][s.Pos.X]
		w.refreshSignal(s)
		w.settlePopulation(s)
		w.updateSupplies(s, tile)
		w.updatePowerAndUnrest(s)
		w.resetRadio(s)
	}

	w.checkGameOver()
}

func (w *World) refreshSignal(s *Settlement) {
	w.Signals = []*Signal{}
}

func (w *World) settlePopulation(s *Settlement) {}

func (w *World) updateSupplies(s *Settlement, t Tile) {}

func (w *World) updatePowerAndUnrest(s *Settlement) {}

func (w *World) resetRadio(s *Settlement) {
	s.PowerUsed = 0
	s.Stamina = 2
}

func (w *World) checkGameOver() {
	if w.Player.Supplies <= 0 || w.Player.Population <= 0 {
		w.GameOver = true
	}
}
