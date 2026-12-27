// handles player cli command parsing and radio/shelter actions
package main

import (
	"fmt"
	"math"
	"strings"
)

func HandleCommand(w *World, input string) {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return
	}

	cmd := fields[0]
	args := fields[1:]

	switch cmd {
	case "scan":
		cmdScan(w)
	case "decode":
		cmdDecode(w, args)
	case "send":
		cmdSend(w, args)
	case "end":
		w.NextDay()
		fmt.Printf("Day %d.\n", w.Day)
	case "debug":
		cmdDebug(w, args)
	default:
		fmt.Println("scan | decode <idx> | send <freq> <msg> | end")
	}
}

// ------SCAN---------

func cmdScan(w *World) {
	if w.Player.Stamina < 1 {
		fmt.Println("You've run out of stamina.")
		return
	}

	scanned := radioScan(w, w.Player)
	w.Player.Stamina -= 1

	if len(scanned) == 0 {
		fmt.Println("No signals detected.")
	} else {
		for i, s := range scanned {
			fmt.Printf("[%d] freq: %.1f\n", i, s.Frequency)
		}
	}
}

func radioScan(w *World, s *Settlement) []ScannedSignal {
	var res []ScannedSignal
	for _, sig := range w.Signals {
		dx := float64(sig.Pos.X - s.Pos.X)
		dy := float64(sig.Pos.Y - s.Pos.Y)
		if math.Hypot(dx, dy) >= float64(s.Radio.ScanRange) {
			continue
		}
		res = append(res, ScannedSignal{
			ID:        sig.ID,
			Frequency: sig.Frequency,
			/*
				Angle: blurAngle(),
				Strength: blurStrength(),
				Message: blurMessage(), 这个函数应该是多功能的
			*/
		})
	}
	s.ScannedSignals = res
	return res
}

// ---------------------

func cmdDecode(w *World, args []string) {}

func cmdSend(w *World, args []string) {}

func cmdMove(w *World, args []string) {}

func cmdUpgradeGenerator(w *World) {}

func cmdDebug(w *World, args []string) {
	if len(args) != 0 && args[0] == "sig" {
		for _, sig := range w.Signals {
			fmt.Printf("[DEBUG] raw at (%d,%d): %s\n",
				sig.Pos.X, sig.Pos.Y,
				sig.RawMessage.Msg)
		}
	}
}
