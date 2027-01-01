package main


// i have no idea about this.

type Msg struct {
	Kind   int
	Sender int
	Serial int
	Day    int
	Fields [30]int
}

/*
func Parse(s string) [Msg, error] {
	parts = strings.Split(s, " ")
	if len(parts) < 2 {
		return Msg{}, errors.New("a message includes at least two parts")
	}
	body := parts[1:len(parts)-1]
	head := parts[0]
	tail := parts[len(parts)-1]
	msg := Msg {
		Kind: strconv.Atoi(head[0:1]),
		Sender: strconv.Atoi(head[1:3]),
		Serial: strconv.Atoi(head[3:5]),
		Day: strconv.Atoi(tail[]),
	}
}
*/
/*
 * type message?
 * Parse()?
 * Encode()?
 * ApplyNoise()?
 */
