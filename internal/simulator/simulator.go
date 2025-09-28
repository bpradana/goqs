package simulator

import (
	"errors"
	"fmt"
	"math/cmplx"
	"math/rand"
	"runtime"
	"sync"

	"github.com/bpradana/goqs/internal/circuit"
	"github.com/bpradana/goqs/internal/gates"
	"github.com/bpradana/goqs/internal/state"
	"github.com/bpradana/goqs/internal/types"
)

type QuantumSimulator struct {
	parallelOps  bool
	randomSeed   int64
	rng          *rand.Rand
	measurements map[string][]int
	Mutex        sync.RWMutex
}

func NewSimulator(parallelOps bool, seed int64) *QuantumSimulator {
	return &QuantumSimulator{
		parallelOps:  parallelOps,
		randomSeed:   seed,
		rng:          rand.New(rand.NewSource(seed)),
		measurements: make(map[string][]int),
	}
}

func (qs *QuantumSimulator) applyGate(state *state.QuantumState, gate gates.QuantumGate) error {
	if len(gate.Controls) > 0 {
		return qs.applyControlledGate(state, gate)
	}

	return qs.applyDirectGate(state, gate)
}

func (qs *QuantumSimulator) applyDirectGate(state *state.QuantumState, gate gates.QuantumGate) error {
	state.Mutex.Lock()
	defer state.Mutex.Unlock()

	numStates := len(state.Amplitudes)
	newAmplitudes := make([]types.Complex, numStates)

	if qs.parallelOps && numStates > 1024 {
		return qs.applyGateParallel(state, gate, newAmplitudes)
	}

	// Sequential implementation
	for i := range numStates {
		if state.Amplitudes[i] == 0 {
			continue
		}

		// Extract the state of target qubits
		targetState := qs.extractTargetState(i, gate.Qubits, state.NumQubits)

		// Apply gate matrix
		for j := 0; j < len(gate.Matrix); j++ {
			if gate.Matrix[j][targetState] != 0 {
				newIndex := qs.constructNewIndex(i, gate.Qubits, j, state.NumQubits)
				newAmplitudes[newIndex] += gate.Matrix[j][targetState] * state.Amplitudes[i]
			}
		}
	}

	state.Amplitudes = newAmplitudes
	return nil
}

func (qs *QuantumSimulator) applyControlledGate(state *state.QuantumState, gate gates.QuantumGate) error {
	state.Mutex.Lock()
	defer state.Mutex.Unlock()

	numStates := len(state.Amplitudes)
	newAmplitudes := make([]types.Complex, numStates)
	copy(newAmplitudes, state.Amplitudes)

	for i := range numStates {
		if state.Amplitudes[i] == 0 {
			continue
		}

		// Check if all control qubits are in |1⟩ state
		controlsActive := true
		for _, control := range gate.Controls {
			bit := (i >> (state.NumQubits - 1 - control)) & 1
			if bit == 0 {
				controlsActive = false
				break
			}
		}

		if controlsActive {
			// Apply the gate to target qubits
			targetState := qs.extractTargetState(i, gate.Qubits, state.NumQubits)
			newAmplitudes[i] = 0 // Reset the current state

			for j := 0; j < len(gate.Matrix); j++ {
				if gate.Matrix[j][targetState] != 0 {
					newIndex := qs.constructNewIndex(i, gate.Qubits, j, state.NumQubits)
					newAmplitudes[newIndex] += gate.Matrix[j][targetState] * state.Amplitudes[i]
				}
			}
		}
	}

	state.Amplitudes = newAmplitudes
	return nil

}

func (qs *QuantumSimulator) applyGateParallel(state *state.QuantumState, gate gates.QuantumGate, newAmplitudes []types.Complex) error {
	numWorkers := runtime.NumCPU()
	numStates := len(state.Amplitudes)
	chunkSize := (numStates + numWorkers - 1) / numWorkers

	var wg sync.WaitGroup
	var Mu sync.Mutex

	for worker := range numWorkers {
		start := worker * chunkSize
		end := start + chunkSize
		end = min(end, numStates)

		wg.Add(1)
		go func(start int, end int) {
			defer wg.Done()
			localAmplitudes := make([]types.Complex, numStates)

			for i := start; i < end; i++ {
				if state.Amplitudes[i] == 0 {
					continue
				}

				targetState := qs.extractTargetState(i, gate.Qubits, state.NumQubits)

				for j := 0; j < len(gate.Matrix); j++ {
					if gate.Matrix[j][targetState] != 0 {
						newIndex := qs.constructNewIndex(i, gate.Qubits, j, state.NumQubits)
						localAmplitudes[newIndex] += gate.Matrix[j][targetState] * state.Amplitudes[i]
					}
				}
			}

			Mu.Lock()
			for i := range localAmplitudes {
				newAmplitudes[i] += localAmplitudes[i]
			}
			Mu.Unlock()
		}(start, end)
	}

	wg.Wait()
	return nil
}

func (qs *QuantumSimulator) extractTargetState(fullState int, targetQubits []int, numQubits int) int {
	targetState := 0
	for i, qubit := range targetQubits {
		bit := (fullState >> (numQubits - 1 - qubit)) & 1
		targetState |= bit << (len(targetQubits) - 1 - i)
	}
	return targetState
}

func (qs *QuantumSimulator) constructNewIndex(oldIndex int, targetQubits []int, newTargetState, numQubits int) int {
	newIndex := oldIndex

	for i, qubit := range targetQubits {
		// Clear the old bit
		newIndex &= ^(1 << (numQubits - 1 - qubit))
		// Set the new bit
		bit := (newTargetState >> (len(targetQubits) - 1 - i)) & 1
		newIndex |= bit << (numQubits - 1 - qubit)
	}

	return newIndex
}

func (qs *QuantumSimulator) Execute(circuit *circuit.QuantumCircuit, state *state.QuantumState) error {
	if state.NumQubits != circuit.NumQubits {
		return errors.New("state and circuit qubit count mismatch")
	}

	for i, gate := range circuit.Gates {
		if err := qs.applyGate(state, gate); err != nil {
			return fmt.Errorf("error applying gate %d (%s): %v", i, gate.Name, err)
		}
	}

	return state.Normalize()
}

func (qs *QuantumSimulator) Measure(state *state.QuantumState, qubits []int) ([]int, error) {
	state.Mutex.RLock()
	defer state.Mutex.RUnlock()

	// Validate qubits
	for _, qubit := range qubits {
		if qubit < 0 || qubit >= state.NumQubits {
			return nil, fmt.Errorf("invalid qubit index: %d", qubit)
		}
	}

	// Calculate probabilities for each measurement outcome
	numOutcomes := 1 << len(qubits)
	probabilities := make([]float64, numOutcomes)

	for i := 0; i < len(state.Amplitudes); i++ {
		if state.Amplitudes[i] == 0 {
			continue
		}

		outcome := 0
		for j, qubit := range qubits {
			bit := (i >> (state.NumQubits - 1 - qubit)) & 1
			outcome |= bit << (len(qubits) - 1 - j)
		}

		prob := real(state.Amplitudes[i] * cmplx.Conj(state.Amplitudes[i]))
		probabilities[outcome] += prob
	}

	// Sample from the probability distribution
	qs.Mutex.Lock()
	defer qs.Mutex.Unlock()

	random := qs.rng.Float64()
	cumulative := 0.0
	outcome := 0

	for i, prob := range probabilities {
		cumulative += prob
		if random <= cumulative {
			outcome = i
			break
		}
	}

	// Convert outcome to bit array
	result := make([]int, len(qubits))
	for i := range qubits {
		result[i] = (outcome >> (len(qubits) - 1 - i)) & 1
	}

	return result, nil
}

func (qs *QuantumSimulator) MeasureAll(state *state.QuantumState) ([]int, error) {
	qubits := make([]int, state.NumQubits)
	for i := range qubits {
		qubits[i] = i
	}
	return qs.Measure(state, qubits)
}

func (qs *QuantumSimulator) GetStatistics(circuit *circuit.QuantumCircuit, initialState *state.QuantumState, shots int) (map[string]int, error) {
	if shots <= 0 {
		return nil, errors.New("shots must be positive")
	}

	results := make(map[string]int)

	for i := range shots {
		state := initialState.Clone()

		if err := qs.Execute(circuit, state); err != nil {
			return nil, fmt.Errorf("execution failed on shot %d: %v", i, err)
		}

		measurement, err := qs.MeasureAll(state)
		if err != nil {
			return nil, fmt.Errorf("measurement failed on shot %d: %v", i, err)
		}

		// Convert measurement to string
		measurementStr := ""
		for _, bit := range measurement {
			measurementStr += fmt.Sprintf("%d", bit)
		}

		results[measurementStr]++
	}

	return results, nil
}
