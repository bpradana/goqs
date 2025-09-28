package circuit

import (
	"fmt"
	"math"
	"math/cmplx"

	"github.com/bpradana/goqs/internal/gates"
	"github.com/bpradana/goqs/internal/types"
)

// Common gate operations
func (qc *QuantumCircuit) H(qubit int) error {
	return qc.AddGate("H", gates.Hadamard, []int{qubit})
}

func (qc *QuantumCircuit) X(qubit int) error {
	return qc.AddGate("X", gates.PauliX, []int{qubit})
}

func (qc *QuantumCircuit) Y(qubit int) error {
	return qc.AddGate("Y", gates.PauliY, []int{qubit})
}

func (qc *QuantumCircuit) Z(qubit int) error {
	return qc.AddGate("Z", gates.PauliZ, []int{qubit})
}

func (qc *QuantumCircuit) S(qubit int) error {
	return qc.AddGate("S", gates.S, []int{qubit})
}

func (qc *QuantumCircuit) T(qubit int) error {
	return qc.AddGate("T", gates.T, []int{qubit})
}

func (qc *QuantumCircuit) CNOT(control, target int) error {
	cnot := [][]types.Complex{
		{1, 0, 0, 0},
		{0, 1, 0, 0},
		{0, 0, 0, 1},
		{0, 0, 1, 0},
	}
	return qc.AddGate("CNOT", cnot, []int{control, target})
}

// RX creates a rotation gate around X-axis
func (qc *QuantumCircuit) RX(qubit int, theta float64) error {
	cos := math.Cos(theta / 2)
	sin := math.Sin(theta / 2)

	rx := [][]types.Complex{
		{complex(cos, 0), complex(0, -sin)},
		{complex(0, -sin), complex(cos, 0)},
	}

	return qc.AddGate(fmt.Sprintf("RX(%.3f)", theta), rx, []int{qubit})
}

// RY creates a rotation gate around Y-axis
func (qc *QuantumCircuit) RY(qubit int, theta float64) error {
	cos := math.Cos(theta / 2)
	sin := math.Sin(theta / 2)

	ry := [][]types.Complex{
		{complex(cos, 0), complex(-sin, 0)},
		{complex(sin, 0), complex(cos, 0)},
	}

	return qc.AddGate(fmt.Sprintf("RY(%.3f)", theta), ry, []int{qubit})
}

// RZ creates a rotation gate around Z-axis
func (qc *QuantumCircuit) RZ(qubit int, theta float64) error {
	expMinus := cmplx.Exp(complex(0, -theta/2))
	expPlus := cmplx.Exp(complex(0, theta/2))

	rz := [][]types.Complex{
		{expMinus, 0},
		{0, expPlus},
	}

	return qc.AddGate(fmt.Sprintf("RZ(%.3f)", theta), rz, []int{qubit})
}
