package main

var dir4 = [4]Pos {
	{0, -1}, {0, 1}, {1, 0}, {-1, 0},
}

func blurMessage(s string) string {
	return s
}

func scanSignal(s *Signal) ScannedSignal {
	t := ScannedSignal {
		ID: s.ID,
		Frequency: s.Frequency,
		Message: blurMessage(s.Message),
		/*
		Angle: blurAngle(),
		Strength: blurStrength(),
		*/
	}
	return t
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
			scanned = append(scanned, scanSignal(e))
		}
	}
	
	carrier.ScannedSignals = scanned
	return scanned
}
