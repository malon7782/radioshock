package main

import "strings"

var MsgKind = [...]string{
	"(IISS)C: from sender II, serial SS; always first",
	"(VVAA)C: verb VV, addressed to AA", // verb, hazard, item code table below
	"(IISS)C: reference to an earlier message from sender II, serial SS",
	"(XXYY)C: position, each 00-99",
	"(QQQQ)C: supplies",
	"(QQQQ)C: people",
	"(QQQQ)C: power",
	"(HHDD)C: hazard HH, in DD days",
	"(CCQQ)C: other item CC, amount QQ",
	"(DDNN)C: end: day sent mod 100, total group count NN; always last",
}

var MsgVerb = [...]string{
	"have", "want", "offer", "warn", "yes", "no", "say again",
	"wait", "peace", "join us", "demand", "war",
}
var VerbElb = [...]string{ // elaboration of verb, by order
	"status, usually followed by an item clause",
	"request, usually followed by an item clause",
	"trade, usually followed by a want clause",
	"followed by hazard and position groups",
	"followed by a reference group",
	"followed by a reference group",
	"followed by a reference group",
	"followed by a reference group",
	"show goodwill",
	"recruit",
	"threat",
	"declaration of war",
}

// HH in a tag 7 group.
var MsgHazard = [...]string{
	"artillery",
	"raid",
	"central antenna activity",
}

// CC in a tag 8 group. supplies, people and power have their own tags.
var MsgItem = [...]string{
	"generator upgrade",
	"radio upgrade",
}

type Msg struct {
	Groups []string
}

func parseMsg(s string) *Msg {
	parts := strings.Split(s, " ")
	for _, p := range(parts) {
		if len(p) != 6 { return nil }
		for _, c := range(p) {
			if (c < '0' || c > '9') && c != '#' { return nil }
		}
	}
	return &Msg{Groups: parts}
}

/*
 * type message?
 * Parse()?
 * Encode()?
 * ApplyNoise()?
 */
