// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 Robin Jarry <robin@jarry.cc>

package config

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/alecthomas/kong"
)

func bashComplete(app *kong.Kong) bool {
	compLine := os.Getenv("COMP_LINE")
	if compLine == "" {
		return false
	}
	compPoint, err := strconv.Atoi(os.Getenv("COMP_POINT"))
	if err != nil || compPoint > len(compLine) {
		compPoint = len(compLine)
	}
	line := compLine[:compPoint]

	words := strings.Fields(line)
	if len(words) > 0 {
		words = words[1:]
	}
	trailing := strings.HasSuffix(line, " ")

	node := app.Model.Node
	prefix := ""

	seen := make(map[string]bool)
	for _, w := range words {
		seen[w] = true
	}

	var prevFlag *kong.Flag
	for len(words) > 0 {
		w := words[0]
		if strings.HasPrefix(w, "-") {
			if len(words) == 1 && !trailing {
				break
			}
			words = words[1:]
			f := findFlag(node, w)
			if f != nil && !f.IsBool() && !f.IsCounter() {
				prevFlag = f
				if len(words) == 0 {
					break
				}
				if len(words) == 1 && !trailing {
					break
				}
				words = words[1:]
			}
			prevFlag = nil
			continue
		}
		child := findChild(node, w)
		if child == nil {
			break
		}
		prevFlag = nil
		node = child
		words = words[1:]
	}

	if len(words) > 0 && !trailing {
		prefix = words[len(words)-1]
	}

	maxWidth := 0
	type candidate struct {
		value, help string
	}
	var candidates []candidate

	add := func(value, help string) {
		if !strings.HasPrefix(value, prefix) {
			return
		}
		if seen[value] {
			return
		}
		candidates = append(candidates, candidate{value, help})
		if len(value) > maxWidth {
			maxWidth = len(value)
		}
	}

	if prevFlag != nil && !prevFlag.IsBool() && !prevFlag.IsCounter() {
		for _, v := range flagValueHints(prevFlag) {
			add(v, "")
		}
		goto print
	}

	for _, child := range node.Children {
		if child.Hidden {
			continue
		}
		add(child.Name, child.Help)
	}

	for n := node; n != nil; n = n.Parent {
		for _, flag := range n.Flags {
			if flag.Hidden || flag.Name == "help" {
				continue
			}
			long := "--" + flag.Name
			short := ""
			if flag.Short != 0 {
				short = "-" + string(flag.Short)
			}
			if seen[long] || seen[short] {
				continue
			}
			add(long, flag.Help)
		}
	}

print:
	for _, c := range candidates {
		if len(candidates) > 1 && c.help != "" {
			fmt.Printf("%-*s    (%s)\n", maxWidth, c.value, c.help)
		} else {
			fmt.Println(c.value)
		}
	}

	return true
}

func flagValueHints(flag *kong.Flag) []string {
	if flag.Enum != "" {
		return strings.Split(flag.Enum, ",")
	}
	if c := flag.Tag.Get("completion"); c != "" {
		return strings.Split(c, ",")
	}
	return nil
}

func findFlag(node *kong.Node, name string) *kong.Flag {
	name = strings.TrimLeft(name, "-")
	name, _, _ = strings.Cut(name, "=")
	for n := node; n != nil; n = n.Parent {
		for _, f := range n.Flags {
			if f.Name == name || (f.Short != 0 && string(f.Short) == name) {
				return f
			}
		}
	}
	return nil
}

func findChild(node *kong.Node, name string) *kong.Node {
	for _, child := range node.Children {
		if child.Name == name || slices.Contains(child.Aliases, name) {
			return child
		}
	}
	return nil
}
