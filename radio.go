package main

var dir4 = [4]Pos {
	{0, -1}, {0, 1}, {1, 0}, {-1, 0},
}

func blurMessage(s Msg) Msg {
	return s
}

func radioScan(w *World, carrier *Settlement) []ScannedSignal {
	r := carrier.Radio.ScanRange
	p := carrier.Pos
	scanned := make([]ScannedSignal, 0, 10)

	for _, e := range w.Signals {
		if e == nil {
			continue
		}
		dy := p.Y - e.Pos.Y
		dx := p.X - e.Pos.X
		if dy < 0 { dy *= -1 }
		if dx < 0 { dx *= -1 }
		if dx + dy <= r {
			t := ScannedSignal {
				ID: e.ID,
				Frequency: e.Frequency,
				Message: blurMessage(e.Message),
				/*
				Angle: blurAngle(),
				Strength: blurStrength(),
				*/
			}
			scanned = append(scanned, t)
		}
	}

	carrier.ScannedSignals = scanned
	return scanned
}
