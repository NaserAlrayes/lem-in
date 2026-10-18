package main

import (
	"errors"
	"strconv"
	"strings"
)

// Colony holds everything read from the input file.
type Colony struct {
	Ants  int
	Start string
	End   string
	Rooms map[string]bool     // room name -> exists
	Links map[string][]string // adjacency list (graph)
	Raw   string              // original file text, printed in the output
	Order []string            // room names in file order
	Pairs [][2]string         // links in file order
}

func fail(msg string) error {
	_ = msg // the reason is kept in the code for readability only
	return errors.New("ERROR: invalid data format, " + msg)
}

// ParseColony reads the file line by line and validates it.
func ParseColony(text string) (*Colony, error) {
	c := &Colony{Rooms: map[string]bool{}, Links: map[string][]string{}}
	lines := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")

	// Drop trailing empty lines.
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return nil, fail("empty file")
	}
	c.Raw = strings.Join(lines, "\n")

	// First line: number of ants.
	ants, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil || ants <= 0 {
		return nil, fail("invalid number of ants")
	}
	c.Ants = ants

	pending := "" // "start" or "end" if the next room is special
	linksStarted := false
	seenLink := map[string]bool{}
	coords := map[string]bool{}

	for _, raw := range lines[1:] {
		line := strings.TrimSpace(raw)

		switch {
		case line == "":
			return nil, fail("empty line")

		case line == "##start" || line == "##end":
			if pending != "" {
				return nil, fail("command not followed by a room")
			}
			if (line == "##start" && c.Start != "") || (line == "##end" && c.End != "") {
				return nil, fail("duplicate " + line)
			}
			pending = strings.TrimPrefix(line, "##")

		case strings.HasPrefix(line, "#"):
			// Comment or unknown command: ignore.

		case len(strings.Fields(line)) == 3:
			if linksStarted {
				return nil, fail("room defined after links")
			}
			p := strings.Fields(line)
			name := p[0]
			if strings.HasPrefix(name, "L") || strings.Contains(name, "-") {
				return nil, fail("invalid room name " + name)
			}
			if c.Rooms[name] {
				return nil, fail("duplicate room " + name)
			}
			_, err1 := strconv.Atoi(p[1])
			_, err2 := strconv.Atoi(p[2])
			if err1 != nil || err2 != nil {
				return nil, fail("invalid coordinates for room " + name)
			}
			key := p[1] + " " + p[2]
			if coords[key] {
				return nil, fail("two rooms share coordinates")
			}
			coords[key] = true
			c.Rooms[name] = true
			c.Order = append(c.Order, name)
			if pending == "start" {
				c.Start = name
			} else if pending == "end" {
				c.End = name
			}
			pending = ""

		case strings.Count(line, "-") == 1 && !strings.Contains(line, " "):
			if pending != "" {
				return nil, fail("##" + pending + " not followed by a room")
			}
			linksStarted = true
			p := strings.Split(line, "-")
			a, b := p[0], p[1]
			if !c.Rooms[a] || !c.Rooms[b] {
				return nil, fail("link to unknown room in " + line)
			}
			if a == b {
				return nil, fail("room linked to itself: " + line)
			}
			key := a + "-" + b
			if a > b {
				key = b + "-" + a
			}
			if seenLink[key] {
				return nil, fail("duplicate link " + line)
			}
			seenLink[key] = true
			c.Pairs = append(c.Pairs, [2]string{a, b})
			c.Links[a] = append(c.Links[a], b)
			c.Links[b] = append(c.Links[b], a)

		default:
			return nil, fail("bad line: " + line)
		}
	}

	if pending != "" {
		return nil, fail("##" + pending + " not followed by a room")
	}
	if c.Start == "" {
		return nil, fail("no start room found")
	}
	if c.End == "" {
		return nil, fail("no end room found")
	}
	if c.Start == c.End {
		return nil, fail("start and end are the same room")
	}
	return c, nil
}
