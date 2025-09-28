# Quantum Computing Math Primer

This guide explains the minimum mathematics needed to understand the code in this repository. It assumes that you are comfortable with high-school algebra and have seen matrices at least once. Each section introduces a concept, explains why it matters for quantum computing, and walks through an example. Symbols are explained as they appear so you can translate between formal notation and code.

---

## 1. Roadmap
1. Refresh complex numbers and why phases matter.
2. Review vectors, matrices, and the special matrices used in quantum mechanics.
3. Translate between column vectors and Dirac (bra-ket) notation.
4. Learn how to combine qubits with tensor products.
5. Understand how we describe quantum states and keep them normalized.
6. See how measurements translate amplitudes into probabilities.
7. Study the standard gate library and how unitary matrices act on states.
8. Walk through a complete example that builds and measures an entangled state.
9. Use the Bloch sphere to picture single-qubit states.
10. Keep a glossary of the most common terms.

---

## 2. Classical probability refresher
Before diving into quantum systems, remember how classical probabilities work.

- A fair coin has state vector $[0.5, 0.5]$ if we only care about heads/tails probabilities.
- Probabilities are real, non-negative numbers that sum to one.
- Updating a classical state is typically irreversible (for example, a biased coin flip changes the distribution).

Quantum states are similar (they store information about outcomes) but use complex numbers instead of reals and must evolve through reversible matrices.

---

## 3. Complex numbers
A complex number is written as $z = a + ib$, where $a$ is the real part, $b$ is the imaginary part, and $i^2 = -1$.

| Operation | Formula | Example |
| --- | --- | --- |
| Conjugate | $z^{*} = a - ib$ | $(3 + 4i)^{*} = 3 - 4i$ |
| Magnitude | $|z| = \sqrt{a^2 + b^2}$ | $|3 + 4i| = 5$ |
| Argument | $\arg(z) = \tan^{-1}\!\left(\frac{b}{a}\right)$ | $\arg(1 + i) = \pi/4$ |
| Polar form | $z = r e^{i\theta}$ where $r = |z|$ and $\theta = \arg(z)$ | $1 + i = \sqrt{2} e^{i\pi/4}$ |

### 3.1 Why the simulator cares
- Probabilities come from squared magnitudes: $|\alpha|^2$.
- Phases (angles) determine how amplitudes interfere.
- Multiplying by $e^{i\theta}$ rotates a vector on the complex plane without changing its length.

### 3.2 Practice example
Let $z_1 = e^{i\pi/3}$ and $z_2 = e^{-i\pi/6}$. Their product is
$$z_1 z_2 = e^{i(\pi/3 - \pi/6)} = e^{i\pi/6},$$
which adds the angles. In code, this corresponds to multiplying amplitudes when gates apply complex entries.

---

## 4. Vectors and matrices
Quantum states live in complex vector spaces. A column vector of length $n$ belongs to $\mathbb{C}^n$.

### 4.1 Matrix multiplication
$$(AB)_{ij} = \sum_k A_{ik} B_{kj}.$$
This is exactly how the simulator assembles new amplitudes when a gate is applied.

### 4.2 Worked multiplication
Let
$$A = \begin{bmatrix}1 & 2 \\ 0 & 1\end{bmatrix}, \qquad B = \begin{bmatrix}0 & 1 \\ 1 & 0\end{bmatrix}.$$
Then
$$AB = \begin{bmatrix}1\cdot 0 + 2\cdot 1 & 1\cdot 1 + 2\cdot 0 \\ 0\cdot 0 + 1\cdot 1 & 0\cdot 1 + 1\cdot 0\end{bmatrix} = \begin{bmatrix}2 & 1 \\ 1 & 0\end{bmatrix}.$$

### 4.3 Special matrix types
- **Identity:** $I_n$ leaves vectors unchanged.
- **Conjugate transpose (adjoint):** $A^{\dagger} = (A^{*})^T$.
- **Hermitian:** $A = A^{\dagger}$.
- **Unitary:** $U^{\dagger} U = I$. Unitary matrices preserve lengths.

### 4.4 Sanity check
For
$$H = \frac{1}{\sqrt{2}} \begin{bmatrix}1 & 1 \\ 1 & -1\end{bmatrix},$$
we compute $H^{\dagger} H = I$. This ensures the Hadamard gate keeps states normalized.

---

## 5. Dirac notation
Dirac notation is a compact way to write vectors and inner products.

| Concept | Linear algebra | Dirac notation |
| --- | --- | --- |
| Column vector | $v = [v_0, v_1]^T$ | $\lvert v \rangle$ |
| Row vector | $v^{\dagger}$ | $\langle v \rvert$ |
| Inner product | $u^{\dagger} v$ | $\langle u \mid v \rangle$ |
| Outer product | $u v^{\dagger}$ | $\lvert u \rangle \langle v \rvert$ |

### 5.1 Basis kets
$$\lvert 0 \rangle = \begin{bmatrix}1 \\ 0\end{bmatrix}, \qquad \lvert 1 \rangle = \begin{bmatrix}0 \\ 1\end{bmatrix}.$$

### 5.2 Inner product example
Let $\lvert u \rangle = [1/\sqrt{2}, 1/\sqrt{2}]^T$ and $\lvert v \rangle = [1, 0]^T$. Then
$$\langle u \mid v \rangle = \left(\frac{1}{\sqrt{2}}\right)^{*} \cdot 1 + \left(\frac{1}{\sqrt{2}}\right)^{*} \cdot 0 = \frac{1}{\sqrt{2}}.$$
This value determines the probability of collapsing $\lvert u \rangle$ to $\lvert v \rangle$.

---

## 6. Tensor products
Tensor products combine smaller systems into larger ones.

### 6.1 Vectors
For vectors $\lvert u \rangle$ (length $m$) and $\lvert v \rangle$ (length $n$), the tensor product is a vector of length $mn$:
$$\lvert u \rangle \otimes \lvert v \rangle = \begin{bmatrix}u_0 v_0 \\ u_0 v_1 \\ \vdots \\ u_{m-1} v_{n-1}\end{bmatrix}.$$

**Example:**
If $\lvert u \rangle = \lvert 0 \rangle$ and $\lvert v \rangle = \lvert 1 \rangle$, then
$$\lvert u \rangle \otimes \lvert v \rangle = \lvert 01 \rangle.$$

### 6.2 Matrices
For matrices $A$ and $B$,
$$A \otimes B = \begin{bmatrix}a_{00} B & a_{01} B & \cdots \\ a_{10} B & a_{11} B & \cdots \\ \vdots & \vdots & \ddots\end{bmatrix}.$$

Tensor products explain how a single-qubit gate becomes a $2^n \times 2^n$ matrix when acting on part of an $n$-qubit register.

---

## 7. Quantum states and normalization
A pure state of $n$ qubits is a unit vector in $\mathbb{C}^{2^n}$:
$$\lvert \psi \rangle = \sum_{x=0}^{2^n-1} \alpha_x \lvert x \rangle.$$
The normalization constraint is
$$\sum_{x=0}^{2^n-1} |\alpha_x|^2 = 1.$$

### 7.1 Global vs relative phase
Multiplying every amplitude by the same phase $e^{i\phi}$ does not change measurement probabilities. Only relative phase differences matter.

### 7.2 Normalization examples
- **One qubit:** $\alpha_0 = 1/2$, $\alpha_1 = \sqrt{3}/2 e^{i\pi/6}$. Check:
  $$\left|\frac{1}{2}\right|^2 + \left|\frac{\sqrt{3}}{2}\right|^2 = 1.$$
- **Two qubits:**
  $$\lvert \psi \rangle = \frac{1}{2}(\lvert 00 \rangle + \lvert 01 \rangle + \lvert 10 \rangle + \lvert 11 \rangle)$$
  has four amplitudes of magnitude $1/2$, so the squared magnitudes sum to $1$.

---

## 8. Measurement and probability
Measurement converts amplitudes into classical outcomes using the Born rule.

### 8.1 Born rule
For $\lvert \psi \rangle = \sum_x \alpha_x \lvert x \rangle$, the probability of observing basis state $\lvert x \rangle$ is
$$\Pr(x) = |\alpha_x|^2.$$

### 8.2 Measuring a single qubit
Let
$$\lvert \psi \rangle = \sqrt{0.3}\,\lvert 0 \rangle + e^{i\pi/3} \sqrt{0.7}\,\lvert 1 \rangle.$$
Then $\Pr(0) = 0.3$ and $\Pr(1) = 0.7$. The phase on the second term does not affect the outcome probabilities.

### 8.3 Measuring part of a register
For $\lvert \psi \rangle = (\lvert 00 \rangle + \lvert 11 \rangle)/\sqrt{2}$, measuring only the first qubit yields
- $\Pr(0) = 1/2$ (state collapses to $\lvert 00 \rangle$)
- $\Pr(1) = 1/2$ (state collapses to $\lvert 11 \rangle$)

The simulator mirrors this: it sums the squared magnitudes of all amplitudes with the requested bits.

---

## 9. Quantum gates
Quantum gates are unitary matrices. Applying a gate $U$ transforms the state:
$$\lvert \psi' \rangle = U \lvert \psi \rangle.$$

### 9.1 Common single-qubit gates
$$X = \begin{bmatrix}0 & 1 \\ 1 & 0\end{bmatrix}, \quad Y = \begin{bmatrix}0 & -i \\ i & 0\end{bmatrix}, \quad Z = \begin{bmatrix}1 & 0 \\ 0 & -1\end{bmatrix}$$
$$H = \frac{1}{\sqrt{2}} \begin{bmatrix}1 & 1 \\ 1 & -1\end{bmatrix}, \quad R_Z(\theta) = \begin{bmatrix}e^{-i\theta/2} & 0 \\ 0 & e^{i\theta/2}\end{bmatrix}$$

### 9.2 Rotation gates
- $R_X(\theta)$ rotates around the X-axis.
- $R_Y(\theta)$ rotates around the Y-axis.
- $R_Z(\theta)$ rotates around the Z-axis.

They look similar to 3D rotations, but use complex exponentials to preserve normalization.

### 9.3 Controlled operations
A controlled-NOT (CNOT) gate flips the target qubit when the control qubit is $\lvert 1 \rangle$:
$$\text{CNOT} = \begin{bmatrix}1 & 0 & 0 & 0 \\ 0 & 1 & 0 & 0 \\ 0 & 0 & 0 & 1 \\ 0 & 0 & 1 & 0\end{bmatrix}.$$

More elaborate controlled gates apply any unitary $U$ when all controls are set to $\lvert 1 \rangle$.

---

## 10. Worked example: preparing and measuring a Bell pair
This mirrors `examples/entanglement/main.go`.

1. **Start** with $\lvert 00 \rangle$.
2. **Apply $H$** to the first qubit:
   $$H \otimes I \; \lvert 00 \rangle = \frac{1}{\sqrt{2}} (\lvert 00 \rangle + \lvert 10 \rangle).$$
3. **Apply CNOT** (control qubit 0, target qubit 1):
   $$\text{CNOT} \; \frac{1}{\sqrt{2}} (\lvert 00 \rangle + \lvert 10 \rangle) = \frac{1}{\sqrt{2}} (\lvert 00 \rangle + \lvert 11 \rangle).$$
4. **Measure both qubits**. Possible outcomes:
   - $00$ with probability $1/2$.
   - $11$ with probability $1/2$.

This state is entangled: after measuring, both qubits always agree.

---

## 11. Superposition and interference
Superposition lets states hold multiple possibilities. The Hadamard gate creates an equal superposition:
$$H \lvert 0 \rangle = \frac{1}{\sqrt{2}} (\lvert 0 \rangle + \lvert 1 \rangle).$$

Interference happens when amplitudes add or cancel because of their phases. Applying $H$ twice restores the original state:
$$H H \lvert 0 \rangle = I \lvert 0 \rangle = \lvert 0 \rangle.$$

---

## 12. Entanglement test
A state is entangled if it cannot be written as a tensor product of single-qubit states. For
$$\lvert \Phi^{+} \rangle = \frac{1}{\sqrt{2}} (\lvert 00 \rangle + \lvert 11 \rangle),$$
assume $\lvert \Phi^{+} \rangle = (\alpha \lvert 0 \rangle + \beta \lvert 1 \rangle) \otimes (\gamma \lvert 0 \rangle + \delta \lvert 1 \rangle)$. Expanding yields
$$\alpha\gamma \lvert 00 \rangle + \alpha\delta \lvert 01 \rangle + \beta\gamma \lvert 10 \rangle + \beta\delta \lvert 11 \rangle.$$
Matching coefficients forces $\alpha\delta = 0$, $\beta\gamma = 0$, yet $\alpha\gamma = \beta\delta = 1/\sqrt{2}$, which is impossible. Therefore the state is entangled.

---

## 13. Bloch sphere intuition
Any single-qubit pure state can be written as
$$\lvert \psi \rangle = \cos\left(\frac{\theta}{2}\right) \lvert 0 \rangle + e^{i\phi} \sin\left(\frac{\theta}{2}\right) \lvert 1 \rangle.$$
This corresponds to a point on the Bloch sphere with polar angle $\theta$ and azimuth $\phi$.

- $\theta = 0$ (north pole) gives $\lvert 0 \rangle$.
- $\theta = \pi$ (south pole) gives $\lvert 1 \rangle$.
- $\theta = \pi/2$, $\phi = 0$ gives $\lvert + \rangle = (\lvert 0 \rangle + \lvert 1 \rangle)/\sqrt{2}$.

Rotations $R_X$, $R_Y$, and $R_Z$ move the state around the sphere.

---

## 14. From math to code
- `state.QuantumState` stores amplitudes $\alpha_x$ and enforces normalization (Section 7).
- `circuit.QuantumCircuit` collects gates, each a unitary matrix (Section 9).
- `simulator.QuantumSimulator` multiplies matrices by state vectors and samples measurements (Sections 8 and 10).

Whenever you call `Execute`, the simulator performs the matrix-vector multiplication described by $\lvert \psi' \rangle = U \lvert \psi \rangle$. Measurements convert the updated amplitudes into probabilities by taking squared magnitudes.

---

## 15. Quick reference glossary
- **Amplitude:** Complex coefficient $\alpha_x$ in a quantum state.
- **Basis state:** Computational basis vector such as $\lvert 010 \rangle$.
- **Bra / Ket:** Row and column vector notation in Dirac formalism.
- **Born rule:** Probability of observing a basis state equals $|\alpha|^2$.
- **Entanglement:** Correlation that cannot be expressed as a tensor product.
- **Gate:** Unitary matrix that evolves the state.
- **Hermitian:** Matrix equal to its conjugate transpose.
- **Unitary:** Matrix whose inverse equals its conjugate transpose.
- **Tensor product:** Operation that combines systems into a larger space.
