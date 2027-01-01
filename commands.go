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
	if (args[0] == "msg") {
		fmt.Println(`a message includes two or more sections, HEAD + BODY groups (1 or more)
e.g. HEAD BODY1 BODY2 ...
every section is a 5-digit code, their meaning listed below:

HEAD
	format: KIISS
	meaning: K = kind, II = sender ID, 01-99, 00 means anonymous, SS = 00-99, counts up per sender modulo 100
K
	1 = status
	2 = trade
	3 = request
	4 = reply
	5 = warning

BODY
	format: DDDDC
	meaning: D = data digits, C = check digit, sum of four data digits modulo 10
	DDDD hols one of the meanings:
		quantity, 0000-9999
		position, XXYY, each 00-99
		reference, IISS, the sender id and the serial number of an earlier message
		code, a value from the code table below
	DDDD=XXXX means withheld by sender

BODY layout per kind
	kind       body 1       body 2       body 3  body 4
	1 status   supplies     population   power   position
	2 trade    item code    amount       bid
	3 reply    reference    answer code  n/a
	4 warning  hazard code  location     days until impact  

CODE table
	item code
		0000 supplies
		0001 people
		0002 power
	answer code
		0000 yes
		0001 no
		0002 say again
	hazard code
		0000 cannonball
		0001 war declaration

SAMPLE
	settlement 01 sent the second message about status
	10102 01001 00516 XXXXX 10202
	this message says they have 100 amount of supplies, 51 people of popluation, would
	not disclose power amount and are at position (10,20)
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
