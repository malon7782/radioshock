// handles player cli command parsing and radio/shelter actions
package main

import (
	"fmt"
	"strconv"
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
	case "help":
		cmdHelp(args)
	default:
		fmt.Println("scan | decode <idx> | send <freq> <msg> | end | help")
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
			fmt.Printf("[%.1f #%d] %.1fdB %.1f°\n", s.Frequency, i, s.Strength, s.Angle)
		}
	}
}

// ---------------------

func cmdDecode(w *World, args []string) {}

func cmdSend(w *World, args []string) {}

func cmdHelp(args []string) {
	if len(args) < 1 {
		return
	}
	if args[0] == "msg" {
		fmt.Println(`a message includes a head, zero or more sections of body, and a tail.
every section is a 5-digit code, their meaning listed below:
HEAD
	KIISS
	K = kind, II = sender ID, 01-99, 00 means anonymous, SS = 00-99, counts up per sender modulo 100
K
	1 = status
	2 = trade
	3 = request
	4 = reply
	5 = warning
BODY
	DDDDC
	D = data digits, C = check digit, sum of four data digits modulo 10
	DDDD hols one of the meanings:
		quantity, 0000-9998, 9999 means withheld by sender
		position, XXYY, each 00-99
		reference, IISS, the sender id and the serial number of an earlier message
		code, a value from the code table below
BODY layout per kind
	kind       group 1   group2    group3
	1 status   supplies  position
	2 trade
	3 request
	4 reply
	5 warning
		`)
	}
}

func cmdMove(w *World, args []string) {}

func cmdUpgradeGenerator(w *World) {}

func cmdDebug(w *World, args []string) {
	if len(args) == 0 {
		return
	}
	if args[0] == "sig" {
		for _, sig := range w.Signals {
			fmt.Printf("[DEBUG] raw at (%d,%d): %s\n",
				sig.Pos.X, sig.Pos.Y,
				sig.Message)
		}
	}
	if args[0] == "lvlup" {
		if args[1] == "" {
			return
		} else {
			lvl, _ := strconv.Atoi(args[1])
			w.Player.Radio.Level += lvl
		}
	}
}
