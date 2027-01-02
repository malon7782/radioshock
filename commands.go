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
		for _, s := range scanned {
			fmt.Printf("[%.1f] %.1fdB %.1f°\n", s.Frequency, s.Strength, s.Angle)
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
	if len(args) == 1 && args[0] == "msg" {
		fmt.Println("Your radio is a real clanker. You'll have to speak his language.")
		fmt.Println("But no worries. I'll walk you through this.")
		fmt.Println("The radio only accepts numbers. A single message includes zero or more groups, and each is a six digit group.")
		fmt.Println("The first digit of a group indicates the kind of the group, followed by four data digits, and finally a check digit.")
		fmt.Println("A check digit is the sum of the rest digits, modulo 10.")
		fmt.Println("For the correspondence of kind to format, refer to `help msg kind`.")
		fmt.Println("In it you will see terms like verb, hazard and item. Refer to `help msg <term>` for the correspondence of term to meaning.")
		fmt.Println("If you still feel confused, refer to `help msg example` for samples")
	} else if args[0] == "msg" {
		switch args[1] {
		case "kind":
			for i, s := range(MsgKind) {
				fmt.Printf("%d%s\n", i, s)
			}
		case "verb":
			fmt.Println("VV in a kind 1 group. a verb opens a clause.")
			for i, s := range(MsgVerb) {
				fmt.Printf("digits = %02d (%s): %s\n", i, s, VerbElb[i])
			}
		case "hazard":
			fmt.Println("HH in a kind 7 group.")
			for i, s := range(MsgHazard) {
				fmt.Printf("digit = %d: %s\n", i, s)
			}
		case "item":
			fmt.Println("CC in a kind 8 group.")
			for i, s := range(MsgItem) {
				fmt.Printf("digit = %d: %s\n", i, s)
			}
		case "sample":
			fmt.Println("settlement 01 (serial 05, day 4) proposes to settlement 07: 10 people for one generator upgrade.")
			fmt.Println("001056             102070       500106     101079        801010             904069")
			fmt.Println("from 01 serial 05  offer to 07  10 people  want from 07  item 01 amount 01  day 04 6 groups")
		}
	}
}

func cmdMove(w *World, args []string) {}

func cmdUpgradeGenerator(w *World) {}

func cmdDebug(w *World, args []string) {
	if len(args) == 0 {
		return
	}

	cmd := args[0]
	switch cmd {
	case "sig":
		for _, sig := range w.Signals {
			fmt.Printf("[DEBUG] raw at (%d,%d)",
				sig.Pos.X, sig.Pos.Y)
		}
	case "lvlup":
		if args[1] == "" {
			return
		}
		lvl, _ := strconv.Atoi(args[1])
		w.Player.Radio.Level += lvl
	}

}
