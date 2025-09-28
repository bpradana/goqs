package goqs

import (
	"github.com/bpradana/goqs/internal/circuit"
	"github.com/bpradana/goqs/internal/simulator"
	"github.com/bpradana/goqs/internal/state"
)

func NewSimulator(parallelOps bool, seed int64) *simulator.QuantumSimulator {
	return simulator.NewSimulator(parallelOps, seed)
}

func NewCircuit(qubits int) (*circuit.QuantumCircuit, error) {
	return circuit.NewCircuit(qubits)
}

func NewState(qubits int) (*state.QuantumState, error) {
	return state.NewState(qubits)
}
