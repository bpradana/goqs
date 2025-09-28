package circuit

import (
	"fmt"
	"sync"

	"github.com/bpradana/goqs/internal/gates"
	"github.com/bpradana/goqs/internal/types"
)

type QuantumCircuit struct {
	NumQubits int
	Gates     []gates.QuantumGate
	Mu        sync.Mutex
}

func NewCircuit(numQubits int) (*QuantumCircuit, error) {
	if numQubits <= 0 {
		return nil, fmt.Errorf("invalid number of qubits: %d", numQubits)
	}

	return &QuantumCircuit{
		NumQubits: numQubits,
		Gates:     make([]gates.QuantumGate, 0),
	}, nil
}

func (qc *QuantumCircuit) AddGate(name string, matrix [][]types.Complex, qubits []int) error {
	qc.Mu.Lock()
	defer qc.Mu.Unlock()

	for _, qubit := range qubits {
		if qubit < 0 || qubit >= qc.NumQubits {
			return fmt.Errorf("invalid qubit index: %d", qubit)
		}
	}

	expectedSize := 1 << len(qubits) // Equals to 2^len(qubits)
	if len(matrix) != expectedSize || len(matrix[0]) != expectedSize {
		return fmt.Errorf("matrix size mismatch for %d qubits", len(qubits))
	}

	gate := gates.QuantumGate{
		Name:   name,
		Matrix: make([][]types.Complex, len(matrix)),
		Qubits: make([]int, len(qubits)),
	}

	for i := range matrix {
		gate.Matrix[i] = make([]types.Complex, len(matrix[i]))
		copy(gate.Matrix[i], matrix[i])
	}
	copy(gate.Qubits, qubits)

	qc.Gates = append(qc.Gates, gate)
	return nil
}

func (qc *QuantumCircuit) AddControlledGate(name string, matrix [][]types.Complex, controls []int, targets []int) error {
	qc.Mu.Lock()
	defer qc.Mu.Unlock()

	allQubits := append(controls, targets...)
	for _, qubit := range allQubits {
		if qubit < 0 || qubit >= qc.NumQubits {
			return fmt.Errorf("invalid qubit index: %d", qubit)
		}
	}

	gate := gates.QuantumGate{
		Name:     fmt.Sprintf("C-%s", name),
		Matrix:   matrix,
		Qubits:   make([]int, len(targets)),
		Controls: make([]int, len(controls)),
	}

	copy(gate.Qubits, targets)
	copy(gate.Controls, controls)

	qc.Gates = append(qc.Gates, gate)
	return nil
}
