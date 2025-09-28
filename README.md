# goqs

<p align="center">
  <img src="docs/assets/logo.jpeg" alt="goqs logo"/>
</p>

`goqs` is a modular quantum circuit simulation toolkit for Go. It ships a state-vector simulator, a concurrency-aware execution engine, and a library of reusable gates so you can design, execute, and analyze quantum experiments directly inside Go services.

## Table of contents
- [Highlights](#highlights)
- [Requirements and installation](#requirements-and-installation)
- [Quick start](#quick-start)
- [Core concepts](#core-concepts)
- [API reference](#api-reference)
  - [Package `goqs`](#package-goqs)
  - [`circuit.QuantumCircuit`](#circuitquantumcircuit)
  - [`simulator.QuantumSimulator`](#simulatorquantumsimulator)
  - [`state.QuantumState`](#statequantumstate)
  - [`types.Complex`](#typescomplex)
- [Execution and measurement math](#execution-and-measurement-math)
- [Usage recipes](#usage-recipes)
- [Extensibility](#extensibility)
- [Development workflow](#development-workflow)
- [Troubleshooting and limitations](#troubleshooting-and-limitations)
- [Contributing](#contributing)
- [License](#license)

## Highlights
- Pure-Go state-vector simulator with optional parallel gate application across CPU cores.
- Thread-safe simulator and state types that can be embedded in long-running services.
- Declarative circuit builder with both matrix-level control and helper methods for common gates and rotations.
- Deterministic random number generation via explicit seeding to support reproducible research and testing.
- Executable examples (`examples/entanglement`, `examples/superposition`) that showcase the public API end to end.

## Requirements and installation
- Go 1.24 or later.
- POSIX-like shell for running examples and tooling commands.
- Optional: multi-core CPU to unlock parallel execution (`parallelOps = true`).

Install with Go modules:

```bash
go get github.com/bpradana/goqs
```

Or clone the repository when developing locally:

```bash
git clone https://github.com/bpradana/goqs.git
cd goqs
```

## Quick start
Create a Bell pair, inspect amplitudes, and gather measurement statistics.

```go
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/bpradana/goqs"
)

func main() {
    simulator := goqs.NewSimulator(true, time.Now().UnixNano())

    state, err := goqs.NewState(2)
    if err != nil {
        log.Fatalf("create state: %v", err)
    }

    circuit, err := goqs.NewCircuit(2)
    if err != nil {
        log.Fatalf("create circuit: %v", err)
    }

    if err := circuit.H(0); err != nil {
        log.Fatalf("apply H: %v", err)
    }
    if err := circuit.CNOT(0, 1); err != nil {
        log.Fatalf("apply CNOT: %v", err)
    }

    if err := simulator.Execute(circuit, state); err != nil {
        log.Fatalf("simulate: %v", err)
    }

    state.PrintState()

    stats, err := simulator.GetStatistics(circuit, state, 1000)
    if err != nil {
        log.Fatalf("statistics: %v", err)
    }

    fmt.Println("Measurement counts:")
    for outcome, count := range stats {
        fmt.Printf("%s -> %d\n", outcome, count)
    }
}
```

Run existing examples:

```bash
go run ./examples/entanglement
# or
go run ./examples/superposition
```

## Core concepts

### State vector representation
An $n$-qubit register is represented as a complex vector $\lvert \psi \rangle \in \mathbb{C}^{2^n}$ with amplitudes indexed by computational basis states. The library stores amplitudes in lexicographic order (big-endian bit strings).

### Quantum circuits
A circuit is an ordered list of unitary gates. Each gate is represented as a matrix $U \in \mathbb{C}^{2^k \times 2^k}$ acting on a subset of $k$ target qubits. Controlled gates extend the matrix with control lines that must be in the $\lvert 1 \rangle$ state before $U$ is applied.

### Simulator
The simulator consumes a circuit and a state, applies each gate sequentially (or in parallel chunks when enabled), normalizes the result, and supports projective measurements on arbitrary subsets of qubits.

### Randomness and reproducibility
All measurements draw from a pseudo-random generator seeded by `NewSimulator`. Supplying a fixed `seed` yields deterministic sequences of measurement outcomes, which is critical for testing and reproducible experiments.

## API reference

### Package `goqs`
Public constructors live at the module root and delegate to the internal packages.

#### `goqs.NewSimulator(parallelOps bool, seed int64) *simulator.QuantumSimulator`
**Purpose:** Configure a simulator with optional parallel execution and a deterministic RNG seed.

- `parallelOps`: when `true`, large state vectors are processed by multiple goroutines. The threshold is `len(state.Amplitudes) > 1024`.
- `seed`: value forwarded to `math/rand` to seed the generator used during measurement sampling.

**Returns:** Pointer to `simulator.QuantumSimulator`. No error is produced.

**Usage:**
```go
sim := goqs.NewSimulator(true, 42)
```

#### `goqs.NewCircuit(qubits int) (*circuit.QuantumCircuit, error)`
**Purpose:** Construct a circuit scaffold for a fixed number of qubits.

- Validates `qubits > 0`; otherwise returns an error of the form `invalid number of qubits: <n>`.
- Initializes an empty gate list protected by an internal mutex.

**Usage:**
```go
qc, err := goqs.NewCircuit(3)
if err != nil {
    // handle invalid counts
}
```

#### `goqs.NewState(qubits int) (*state.QuantumState, error)`
**Purpose:** Create a normalized initial state $\lvert 0\ldots 0 \rangle$ for a register of length `qubits`.

- Validates `qubits > 0` and returns `invalid number of qubits` on failure.
- Allocates a slice of size $2^n$ with amplitude 1 at index 0 and 0 elsewhere.

**Usage:**
```go
qs, err := goqs.NewState(5)
```

### `circuit.QuantumCircuit`
`QuantumCircuit` queues gates against a fixed number of qubits and enforces shape validation.

#### `(*QuantumCircuit) AddGate(name string, matrix [][]types.Complex, qubits []int) error`
- **Purpose:** Schedule an arbitrary unitary gate.
- **Validation:**
  - Every `qubits` index must satisfy `0 <= q < NumQubits`.
  - `matrix` must be square with dimension $2^k \times 2^k$, where $k = len(qubits)$.
- **Math:** The gate evolves the global state via
  $$\lvert \psi' \rangle = (U_{\text{targets}} \otimes I_{\text{rest}}) \lvert \psi \rangle$$
  where $U_{\text{targets}}$ is the supplied matrix.
- **Usage:**
```go
phase := [][]types.Complex{
    {1, 0},
    {0, complex(0, 1)},
}
if err := qc.AddGate("CustomPhase", phase, []int{2}); err != nil {
    log.Fatal(err)
}
```

#### `(*QuantumCircuit) AddControlledGate(name string, matrix [][]types.Complex, controls []int, targets []int) error`
- **Purpose:** Add a controlled operation with explicit control and target lists.
- **Validation:** All `controls` and `targets` must be within circuit bounds. The matrix is applied to `targets` whenever every control qubit is $\lvert 1 \rangle$.
- **Usage:**
```go
swap := [][]types.Complex{
    {1, 0, 0, 0},
    {0, 0, 1, 0},
    {0, 1, 0, 0},
    {0, 0, 0, 1},
}
if err := qc.AddControlledGate("CSWAP", swap, []int{0}, []int{1, 2}); err != nil {
    log.Fatal(err)
}
```

#### Single-qubit helpers
Each helper validates the target index and expands to `AddGate` with the predefined matrix in `internal/gates`.

- `(*QuantumCircuit) H(qubit int) error`
  - Applies the Hadamard matrix
    $$H = \frac{1}{\sqrt{2}} \begin{bmatrix}1 & 1 \\ 1 & -1\end{bmatrix}$$
  - Usage: `qc.H(0)` creates $\frac{1}{\sqrt{2}} (\lvert 0 \rangle + \lvert 1 \rangle)$ when applied to a basis qubit.

- `(*QuantumCircuit) X(qubit int) error`
  - Applies the Pauli-X matrix $\begin{bmatrix}0 & 1 \\ 1 & 0\end{bmatrix}$.
  - Flips the computational basis bit.

- `(*QuantumCircuit) Y(qubit int) error`
  - Pauli-Y matrix $\begin{bmatrix}0 & -i \\ i & 0\end{bmatrix}$.

- `(*QuantumCircuit) Z(qubit int) error`
  - Pauli-Z matrix $\begin{bmatrix}1 & 0 \\ 0 & -1\end{bmatrix}$.

- `(*QuantumCircuit) S(qubit int) error`
  - Phase gate $S = \begin{bmatrix}1 & 0 \\ 0 & i\end{bmatrix}$.

- `(*QuantumCircuit) T(qubit int) error`
  - $T = \begin{bmatrix}1 & 0 \\ 0 & e^{i \pi / 4}\end{bmatrix}$.

- `(*QuantumCircuit) CNOT(control int, target int) error`
  - Controlled-NOT with matrix
    $$\text{CNOT} = \begin{bmatrix}1 & 0 & 0 & 0 \\ 0 & 1 & 0 & 0 \\ 0 & 0 & 0 & 1 \\ 0 & 0 & 1 & 0\end{bmatrix}$$
  - Applies `X` to `target` when `control` is $\lvert 1 \rangle$.

#### Rotation helpers
- `(*QuantumCircuit) RX(qubit int, theta float64) error`
  - Matrix:
    $$R_X(\theta) = \begin{bmatrix}\cos(\theta/2) & -i \sin(\theta/2) \\ -i \sin(\theta/2) & \cos(\theta/2)\end{bmatrix}$$
  - Usage: `qc.RX(1, math.Pi/2)`.

- `(*QuantumCircuit) RY(qubit int, theta float64) error`
  - Matrix:
    $$R_Y(\theta) = \begin{bmatrix}\cos(\theta/2) & - \sin(\theta/2) \\ \sin(\theta/2) & \cos(\theta/2)\end{bmatrix}$$

- `(*QuantumCircuit) RZ(qubit int, theta float64) error`
  - Matrix:
    $$R_Z(\theta) = \begin{bmatrix}e^{-i \theta/2} & 0 \\ 0 & e^{i \theta/2}\end{bmatrix}$$

### `simulator.QuantumSimulator`
Responsible for executing circuits, applying gates, and performing measurements.

#### Construction
Use `goqs.NewSimulator` to obtain an instance. Useful exported fields include:
- `parallelOps bool`: toggles the parallel path.
- `randomSeed int64`: preserved for inspection or reseeding.
- `measurements map[string][]int`: internal storage of measurement histories.

#### `(*QuantumSimulator) Execute(circuit *circuit.QuantumCircuit, state *state.QuantumState) error`
- **Purpose:** Apply every gate in insertion order to the provided state.
- **Validation:** Fails if `state.NumQubits != circuit.NumQubits`.
- **Behavior:** Applies gates either sequentially or by partitioning indices into chunks processed by `runtime.NumCPU()` goroutines when `parallelOps` is enabled and the amplitude vector is larger than 1024.
- **Post-condition:** Calls `state.Normalize()` to mitigate numerical drift.
- **Usage:**
```go
if err := sim.Execute(qc, qs); err != nil {
    log.Fatal(err)
}
```

#### `(*QuantumSimulator) Measure(state *state.QuantumState, qubits []int) ([]int, error)`
- **Purpose:** Perform a projective measurement on specific qubits.
- **Validation:** Ensures each requested index is within bounds.
- **Math:** For outcome `b` of length `len(qubits)`, probability is
  $$p(b) = \sum_{i \in S_b} \lvert \psi_i \rvert^2$$
  where $S_b$ contains basis indices with the measured bits equal to `b`.
- **Returns:** Bit slice ordered according to the `qubits` argument.

#### `(*QuantumSimulator) MeasureAll(state *state.QuantumState) ([]int, error)`
- **Purpose:** Convenience wrapper over `Measure` covering every qubit from `0` to `NumQubits-1`.
- **Usage:**
```go
bits, err := sim.MeasureAll(qs)
```

#### `(*QuantumSimulator) GetStatistics(circuit *circuit.QuantumCircuit, initialState *state.QuantumState, shots int) (map[string]int, error)`
- **Purpose:** Execute repeated shots, each time cloning `initialState`, applying the circuit, measuring all qubits, and counting the resulting bit strings.
- **Validation:** `shots` must be positive.
- **Returns:** Map keyed by bit strings (`"00"`, `"11"`, etc.).

### `state.QuantumState`
Represents a shared state vector protected by read-write locks.

#### Construction
Invoke `goqs.NewState`.

#### `(*QuantumState) Clone() *QuantumState`
- **Purpose:** Deep copy amplitudes for isolated evolution.
- **Usage:**
```go
shotState := qs.Clone()
```

#### `(*QuantumState) GetAmplitude(basisState int) (types.Complex, error)`
- **Purpose:** Inspect a single amplitude.
- **Validation:** `basisState` must be within `[0, len(Amplitudes))`.
- **Usage:**
```go
amp, err := qs.GetAmplitude(3)
```

#### `(*QuantumState) GetProbability(basisState int) (float64, error)`
- **Purpose:** Return $\lvert \psi_b \rvert^2$ for a basis index `b`.
- **Usage:**
```go
prob, err := qs.GetProbability(5)
```

#### `(*QuantumState) Normalize() error`
- **Purpose:** Scale amplitudes so that $\sum_i \lvert \psi_i \rvert^2 = 1$.
- **Math:** Computes
  $$\lvert \psi' \rangle = \frac{1}{\sqrt{\sum_i \lvert \psi_i \rvert^2}} \lvert \psi \rangle$$
- **Errors:** Returns `cannot normalize zero state` if the norm is zero.

#### `(*QuantumState) PrintState()`
- **Purpose:** Debug helper that prints non-negligible amplitudes with probabilities.
- **Note:** Intended for interactive debugging; avoid in production hot paths.

### `types.Complex`
Type alias:
```go
type Complex = complex128
```
Used throughout the API to emphasize complex-number matrices without obscuring the underlying type.

## Execution and measurement math
- **Gate application:** For a gate targeting qubits `Q`, the simulator extracts the subspace index `s` matching the bit pattern of `Q` and writes
  $$\psi'_{f(i, j)} += U_{j, s} \cdot \psi_i$$
  where `f(i, j)` replaces bits `Q` in `i` with those of row `j`.
- **Parallel execution:** When enabled, amplitudes are processed in chunks. Each worker builds a local accumulator vector before merging with a global sum to maintain determinism.
- **Measurement:** Sampling follows the Born rule. Given cumulative probabilities $c_k = \sum_{i=0}^k p_i$, a uniform random draw $r$ selects the smallest $k$ with $r \le c_k$.

## Usage recipes
- **Batch execution:** Clone a base state once and reuse `Execute` for multiple circuits to benchmark different algorithms.
- **Custom gates:** Derive your own unitary matrices and apply them via `AddGate` or `AddControlledGate` to extend the library with domain-specific operations.
- **Deterministic tests:** Pass a fixed seed (for example `seed := int64(20241001)`) into `NewSimulator` and assert measurement counts within tolerances.

## Extensibility
- Add new matrices to `internal/gates` and expose helper methods on `QuantumCircuit` to make them ergonomic.
- Commit new example programs under `examples/<topic>` and document visual assets in `docs/assets/`.
- Wrap `QuantumSimulator` inside higher-level orchestration (REST, gRPC, job queues) to serve hybrid classical/quantum workflows.

## Development workflow
- `go fmt ./...` to format code.
- `go build ./...` to verify packages compile.
- `go test ./...` (once tests exist) or target a package with `go test -run Name ./internal/...`.
- `go run ./examples/<name>` while iterating on documentation or new gates.

## Troubleshooting and limitations
- State vectors scale as $2^n$; memory usage doubles with each additional qubit. Commodity hardware typically limits practical simulations to fewer than 20 qubits.
- Parallel execution introduces additional allocations for per-worker buffers. Profile memory when simulating large registers.
- `PrintState` writes to standard output; capture or disable it in production services.
- Controlled operations currently require you to supply the full target matrix. Helper factories for multi-control gates are planned but not yet implemented.

## License
This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
