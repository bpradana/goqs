package main

import (
	"fmt"
	"time"

	"github.com/bpradana/goqs"
)

func main() {
	numQubits := 1

	// Initialize simulator
	simulator := goqs.NewSimulator(true, time.Now().UnixNano())

	// Create a 3-qubit quantum state
	state, err := goqs.NewState(numQubits)
	if err != nil {
		fmt.Printf("Error creating state: %v\n", err)
		return
	}

	// Print initial state
	fmt.Println("Initial state:")
	state.PrintState()

	// Create a quantum circuit
	circuit, err := goqs.NewCircuit(numQubits)
	if err != nil {
		fmt.Printf("Error creating circuit: %v\n", err)
		return
	}

	// Build a simple circuit
	circuit.X(0) // Apply X gate to qubit 0
	circuit.H(0) // Create superposition
	circuit.H(0) // Apply H gate to qubit 0

	// Get measurement statistics
	stats, err := simulator.GetStatistics(circuit, state, 1000)
	if err != nil {
		fmt.Printf("Error getting statistics: %v\n", err)
		return
	}

	fmt.Println("Measurement statistics (1000 shots):")
	for outcome, count := range stats {
		probability := float64(count) / 1000.0
		fmt.Printf("|%s⟩: %d times (%.1f%%)\n", outcome, count, probability*100)
	}
}
