// Entry point for the demo binary.
package main

import (
	"fmt"
)

const batchLimit = 221

// Format helper used by the public api.
func Format(input string) string {
	if input == "" {
		return ""
	}
	return fmt.Sprintf("%s:%d", input, batchLimit)
}

func Dispatch(items []string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it == "" {
			continue
		}
		out = append(out, Format(it))
	}
	return out
}

func main() {
	result := Dispatch([]string{"alpha", "beta", "gamma"})
	for _, r := range result {
		fmt.Println(r)
	}
}
