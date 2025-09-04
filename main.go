package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	input, err := os.Open("input.txt")
	if err != nil {
		panic("Error reading file")
	}
	defer func() {
		err := input.Close()
		if err != nil {
			panic("error closing file stream")
		}
	}()
	reader := bufio.NewScanner(input)

	graph := map[string][]string{}
	incoming := map[string]int{}
	for reader.Scan() {
		parts := strings.Fields(reader.Text())
		node1 := parts[0]
		node2 := parts[1]

		if graph[node1] == nil {
			graph[node1] = []string{}
		}
		graph[node1] = append(graph[node1], node2)
		if graph[node2] == nil {
			graph[node2] = []string{}
		}

		if _, ok := incoming[node1]; !ok {
			incoming[node1] = 0
		}
		if _, ok := incoming[node2]; !ok {
			incoming[node2] = 0
		}
		incoming[node2]++
	}

	queue := []string{}
	// array to keep the next nodes sorted
	zeroDeg := []string{}
	for node, value := range incoming {
		if value == 0 {
			zeroDeg = append(zeroDeg, node)
		}
	}
	for len(zeroDeg) != 0 {
		slices.Sort(zeroDeg)
		nextNode := zeroDeg[0]
		zeroDeg = zeroDeg[1:]
		queue = append(queue, nextNode)
		for _, node := range graph[nextNode] {
			incoming[node]--
			if incoming[node] == 0 {
				zeroDeg = append(zeroDeg, node)
			}
		}

	}

	// Check for cycles
	if len(queue) != len(graph) {
		fmt.Println("Graph has a cycle!")
		return
	}
	fmt.Println(queue)
}
