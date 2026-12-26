package main

var dir4 = [4]Pos {
	{0, -1}, {0, 1}, {1, 0}, {-1, 0},
}

func ScanSignal(s *Signal) *Signal {
	t := *s
	t.RawMessage.Type = MsgTypeScanned
//	t.RawMessage.Msg = somehow distorted
	return &t
}

func RadioScan(w *World, carrier *Settlement) []*Signal {
	r := carrier.Radio.ScanRange
	p := carrier.Pos
	scanned := make([]*Signal, 0, 10)

	for _, e := range w.Signals {
		if e == nil {
			continue
		}
		dy := p.Y - e.Pos.Y
		dx := p.X - e.Pos.X
		if dy < 0 { dy *= -1 }
		if dx < 0 { dx *= -1 }
		if dx + dy <= r {
			scanned = append(scanned, ScanSignal(e))
		}
	}
	
	return scanned
}
