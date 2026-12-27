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
	default:
		fmt.Println("scan | decode <idx> | send <freq> <msg> | end")
	}
}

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
		for _, s := range scanned {
			fmt.Printf("at (%d,%d): %s\n", s.Pos.X, s.Pos.Y, s.RawMessage.Msg)
		}
	}
}

func radioScan(w *World, s *Settlement) []*Signal {
	var res []*Signal
	for _, sig := range w.Signals {
		dx := float64(sig.Pos.X - s.Pos.X)
		dy := float64(sig.Pos.Y - s.Pos.Y)
		if math.Hypot(dx, dy) <= float64(s.Radio.ScanRange) {
			res = append(res, sig)
		}
	}
	return res
}

func cmdDecode(w *World, args []string) {}

func cmdSend(w *World, args []string) {}

func cmdMove(w *World, args []string) {}

func cmdUpgradeGenerator(w *World) {}
