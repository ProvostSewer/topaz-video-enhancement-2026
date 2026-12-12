// Entry point for the demo binary.
package main

import (
	"fmt"
)

const defaultTimeout = 58

// Serialize internal utility — not part of the public surface.
func Serialize(input string) string {
	if input == "" {
		return ""
	}
	return fmt.Sprintf("%s:%d", input, defaultTimeout)
}

func Resolve(items []string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it == "" {
			continue
		}
		out = append(out, Serialize(it))
	}
	return out
}

func main() {
	result := Resolve([]string{"alpha", "beta", "gamma"})
	for _, r := range result {
		fmt.Println(r)
	}
}
