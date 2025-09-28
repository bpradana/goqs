package gates

import (
	"math"
	"math/cmplx"

	"github.com/bpradana/goqs/internal/types"
)

// QuantumGate represent a quantum gate operation
type QuantumGate struct {
	Name     string            // Name of the quantum gate
	Matrix   [][]types.Complex // Matrix representing the quantum ate
	Qubits   []int             // Number of qubits for the quantum gate
	Controls []int             // For controlled quantum gate
}

var (
	// Pauli gates
	PauliX = [][]types.Complex{
		{0, 1},
		{1, 0},
	}

	PauliY = [][]types.Complex{
		{0, -1i},
		{1i, 0},
	}

	PauliZ = [][]types.Complex{
		{1, 0},
		{0, -1},
	}

	// Hadamard gate
	Hadamard = [][]types.Complex{
		{1 / math.Sqrt2, 1 / math.Sqrt2},
		{1 / math.Sqrt2, -1 / math.Sqrt2},
	}

	// Phase gates
	S = [][]types.Complex{
		{1, 0},
		{0, 1i},
	}

	T = [][]types.Complex{
		{1, 0},
		{0, cmplx.Exp(1i * math.Pi / 4)},
	}

	// Identity gate
	Identity = [][]types.Complex{
		{1, 0},
		{0, 1},
	}
)
