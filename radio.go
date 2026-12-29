package main

import "math"

var dir4 = [4]Pos{
	{0, -1}, {0, 1}, {1, 0}, {-1, 0},
}

func blurMessage(s Msg) Msg {
	return s
}

// depending on its level, radio can tell signal strength and direction
// with varying degrees of accuracy!
func blurAngle(to Pos, sig *Signal, level int) float64 {
	if sig.Pos == to {
		return 0
	}
	deg := math.Mod(math.Atan2(float64(to.Y-sig.Pos.Y),
		float64(to.X-sig.Pos.X))*180/math.Pi+360, 360)
	if sig.BeamWidth < 360 {
		if diff := math.Abs(deg - sig.Angle); math.Min(diff, 360-diff) >
			sig.BeamWidth/2 {
			return -1
		}
	}
	step := 45.0 / float64(level)
	return math.Mod(math.Round(math.Mod(deg+180, 360)/step)*step, 360)
}

func blurStrength(to Pos, sig *Signal, level int) float64 {
	l := float64(level)
	s := sig.Power / math.Max(1, math.Hypot(float64(to.X-sig.Pos.X), float64(to.Y-sig.Pos.Y)))
	if s < 1.0/l {
		return -1
	}

	return math.Round(s*l) / l
}

func radioScan(w *World, carrier *Settlement) []ScannedSignal {
	scanned := make([]ScannedSignal, 0, 10)

	for _, e := range w.Signals {
		if e == nil {
			continue
		}

		angle := blurAngle(carrier.Pos, e, carrier.Radio.Level)
		strength := blurStrength(carrier.Pos, e, carrier.Radio.Level)
		if angle < 0 || strength < 0 {
			continue
		}

		t := ScannedSignal{
			ID:        e.ID,
			Frequency: e.Frequency,
			Message:   blurMessage(e.Message),
			Angle:     angle,
			Strength:  strength,
		}
		scanned = append(scanned, t)
	}

	carrier.ScannedSignals = scanned
	return scanned
}
