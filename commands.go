// handles player cli command parsing and radio/shelter actions
package main

import (
	"fmt"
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
	/*
	   scanned := RadioScan(w, w.Player)

	   	if len(scanned) == 0 {
	   		fmt.Println("No signals detected")
	   	} else {

	   		for i, s := range(scanned) {
	   			fmt.Print("%d: %s\n", i, s.RawMessage.Msg)
	   		}
	   	}
	*/
}

func cmdDecode(w *World, args []string) {}

func cmdSend(w *World, args []string) {}

func cmdMove(w *World, args []string) {}

func cmdUpgradeGenerator(w *World) {}
