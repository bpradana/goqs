package state

import (
	"errors"
	"fmt"
	"math/cmplx"
	"sync"

	"github.com/bpradana/goqs/internal/types"
)

type QuantumState struct {
	Amplitudes []types.Complex
	NumQubits  int
	Mutex      sync.RWMutex
}

func NewState(numQubits int) (*QuantumState, error) {
	if numQubits <= 0 {
		return nil, fmt.Errorf("invalid number of qubits: %d", numQubits)
	}

	size := 1 << numQubits // Equals to 2^numQubits
	amplitudes := make([]types.Complex, size)
	amplitudes[0] = 1.0

	return &QuantumState{
		Amplitudes: amplitudes,
		NumQubits:  numQubits,
	}, nil
}

func (qs *QuantumState) Clone() *QuantumState {
	qs.Mutex.Lock()
	defer qs.Mutex.Unlock()

	newAmplitudes := make([]types.Complex, len(qs.Amplitudes))
	copy(newAmplitudes, qs.Amplitudes)

	return &QuantumState{
		Amplitudes: newAmplitudes,
		NumQubits:  qs.NumQubits,
	}
}

func (qs *QuantumState) GetAmplitude(basisState int) (types.Complex, error) {
	qs.Mutex.Lock()
	defer qs.Mutex.Unlock()

	if basisState < 0 || basisState >= len(qs.Amplitudes) {
		return 0, fmt.Errorf("invalid basis state: %d", basisState)
	}

	return qs.Amplitudes[basisState], nil
}

func (qs *QuantumState) GetProbability(basisState int) (float64, error) {
	amplitude, err := qs.GetAmplitude(basisState)
	if err != nil {
		return 0, err
	}

	return real(amplitude * cmplx.Conj(amplitude)), nil
}

func (qs *QuantumState) Normalize() error {
	qs.Mutex.Lock()
	defer qs.Mutex.Unlock()

	var norm float64
	for _, amp := range qs.Amplitudes {
		norm += real(amp * cmplx.Conj(amp))
	}

	if norm == 0 {
		return errors.New("cannot normalize zero state")
	}

	normFactor := cmplx.Sqrt(complex(1.0/norm, 0))
	for i := range qs.Amplitudes {
		qs.Amplitudes[i] *= normFactor
	}

	return nil
}

func (qs *QuantumState) PrintState() {
	qs.Mutex.RLock()
	defer qs.Mutex.RUnlock()

	fmt.Printf("Quantum State (%d qubits):\n", qs.NumQubits)

	for i, amplitude := range qs.Amplitudes {
		if cmplx.Abs(amplitude) > 1e-10 { // Only show non-negligible amplitudes
			// Convert index to binary string
			binaryStr := fmt.Sprintf("%0*b", qs.NumQubits, i)
			fmt.Printf("|%s⟩: %.6f + %.6fi (prob: %.6f)\n",
				binaryStr, real(amplitude), imag(amplitude),
				real(amplitude*cmplx.Conj(amplitude)))
		}
	}
	fmt.Println()
}
