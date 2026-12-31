package main

import (
	"math"
	"testing"
)

func almostEqual(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}

func TestSpringSimulationInitialState(t *testing.T) {
	sim := newSpringSimulation()

	if sim.anchor != (vec2{X: springAnchorX, Y: springAnchorY}) {
		t.Fatalf("anchor = %+v, want (%v,%v)", sim.anchor, springAnchorX, springAnchorY)
	}
	if len(sim.bodies) != springMassCount {
		t.Fatalf("body count = %d, want %d", len(sim.bodies), springMassCount)
	}
	for i, body := range sim.bodies {
		want := vec2{
			X: sim.anchor.X + float64(i+1)*springRestLength,
			Y: sim.anchor.Y,
		}
		if !almostEqual(body.pos.X, want.X, 1e-9) || !almostEqual(body.pos.Y, want.Y, 1e-9) {
			t.Fatalf("body %d pos = %+v, want %+v", i, body.pos, want)
		}
		if body.vel != (vec2{}) {
			t.Fatalf("body %d vel = %+v, want zero", i, body.vel)
		}
	}
	kinetic, potential := sim.energies()
	if kinetic != 0 || potential > 1e-12 {
		t.Fatalf("initial energies = %v/%v, want 0/≈0", kinetic, potential)
	}
	if !sim.isInitial() {
		t.Fatal("new simulation should be initial")
	}
	if sim.pinned != -1 || sim.elapsed != 0 || sim.steps != 0 {
		t.Fatalf("initial pinned/elapsed/steps = %d/%v/%d", sim.pinned, sim.elapsed, sim.steps)
	}
}

func TestSpringSimulationFallsAndStaysFinite(t *testing.T) {
	sim := newSpringSimulation()
	initialY := 0.0
	for _, body := range sim.bodies {
		initialY += body.pos.Y
	}
	initialY /= float64(len(sim.bodies))

	for i := 0; i < springFixedHz; i++ {
		sim.step(springStepSeconds)
	}
	if got := sim.steps; got != springFixedHz {
		t.Fatalf("steps = %d, want %d", got, springFixedHz)
	}
	if !almostEqual(sim.elapsed, 1, 1e-9) {
		t.Fatalf("elapsed = %v, want 1", sim.elapsed)
	}
	afterY := 0.0
	for i, body := range sim.bodies {
		if !isFinite(body.pos.X) || !isFinite(body.pos.Y) ||
			!isFinite(body.vel.X) || !isFinite(body.vel.Y) {
			t.Fatalf("body %d has non-finite state: %+v", i, body)
		}
		afterY += body.pos.Y
	}
	afterY /= float64(len(sim.bodies))
	if afterY <= initialY+0.5 {
		t.Fatalf("chain center y = %v, want below initial %v", afterY, initialY)
	}
	kinetic, potential := sim.energies()
	if kinetic <= 0 || potential <= 0 {
		t.Fatalf("energies after 1s = %v/%v, want positive", kinetic, potential)
	}

	for i := 0; i < springFixedHz*19; i++ {
		sim.step(springStepSeconds)
	}
	if sim.elapsed < 19.99 || sim.elapsed > 20.01 {
		t.Fatalf("elapsed after 20s = %v", sim.elapsed)
	}
	for i, body := range sim.bodies {
		if !isFinite(body.pos.X) || !isFinite(body.pos.Y) ||
			!isFinite(body.vel.X) || !isFinite(body.vel.Y) {
			t.Fatalf("body %d diverged after 20s: %+v", i, body)
		}
		if dist := body.pos.sub(sim.anchor).length(); dist > 6.5 {
			t.Fatalf("body %d distance from anchor after 20s = %v, want <= 6.5", i, dist)
		}
	}
	settledKinetic, settledPotential := sim.energies()
	if settledKinetic > 5 {
		t.Fatalf("damped kinetic = %v, want <= 5", settledKinetic)
	}
	if settledPotential < 10 || settledPotential > 25 {
		t.Fatalf("settled spring potential = %v, want within [10,25]", settledPotential)
	}
	if settledKinetic+settledPotential >= kinetic+potential {
		t.Fatalf(
			"damped energy = %v, want below 1s energy %v",
			settledKinetic+settledPotential,
			kinetic+potential,
		)
	}
}

func TestSpringSimulationDeterministic(t *testing.T) {
	a := newSpringSimulation()
	b := newSpringSimulation()
	for i := 0; i < 240; i++ {
		a.step(springStepSeconds)
		b.step(springStepSeconds)
	}
	for i := range a.bodies {
		if a.bodies[i] != b.bodies[i] {
			t.Fatalf("body %d differs: %+v vs %+v", i, a.bodies[i], b.bodies[i])
		}
	}
	if a.elapsed != b.elapsed || a.steps != b.steps {
		t.Fatalf("clock differs: %v/%d vs %v/%d", a.elapsed, a.steps, b.elapsed, b.steps)
	}
}

func TestSpringSimulationPinHoldsAndReleases(t *testing.T) {
	sim := newSpringSimulation()
	if sim.pin(-1, vec2{}) || sim.pin(len(sim.bodies), vec2{}) {
		t.Fatal("invalid pin index should fail")
	}

	target := vec2{X: 2.5, Y: 2.5}
	if !sim.pin(2, target) {
		t.Fatal("pin valid index failed")
	}
	if sim.pinned != 2 || sim.bodies[2].pos != target {
		t.Fatalf("pinned state = %d %+v, want 2 %+v", sim.pinned, sim.bodies[2].pos, target)
	}
	otherBefore := sim.bodies[0].pos
	for i := 0; i < 240; i++ {
		sim.step(springStepSeconds)
	}
	if sim.bodies[2].pos != target || sim.bodies[2].vel != (vec2{}) {
		t.Fatalf("pinned body moved: %+v", sim.bodies[2])
	}
	if sim.bodies[0].pos == otherBefore {
		t.Fatal("unpinned body should move while another body is pinned")
	}

	sim.releasePinned()
	if sim.pinned != -1 || sim.bodies[2].vel != (vec2{}) {
		t.Fatalf("after release pinned/vel = %d/%+v", sim.pinned, sim.bodies[2].vel)
	}
	beforeRelease := sim.bodies[2].pos
	for i := 0; i < 120; i++ {
		sim.step(springStepSeconds)
	}
	if sim.bodies[2].pos == beforeRelease {
		t.Fatal("released body should move under spring forces")
	}

	if !sim.pin(1, vec2{X: 1, Y: 1}) {
		t.Fatal("pin valid index failed")
	}
	if !sim.movePinned(vec2{X: 3, Y: 4}) || sim.bodies[1].pos != (vec2{X: 3, Y: 4}) {
		t.Fatalf("movePinned failed: %+v", sim.bodies[1])
	}
}

func TestSpringSimulationReset(t *testing.T) {
	sim := newSpringSimulation()
	initial := append([]mass(nil), sim.bodies...)
	sim.step(springStepSeconds)
	sim.step(springStepSeconds)
	sim.pin(3, vec2{X: 2, Y: 3})

	sim.reset()
	if !sim.isInitial() {
		t.Fatal("reset should restore initial state")
	}
	if sim.pinned != -1 || sim.elapsed != 0 || sim.steps != 0 {
		t.Fatalf("reset pinned/elapsed/steps = %d/%v/%d", sim.pinned, sim.elapsed, sim.steps)
	}
	for i := range sim.bodies {
		if sim.bodies[i] != initial[i] {
			t.Fatalf("body %d after reset = %+v, want %+v", i, sim.bodies[i], initial[i])
		}
	}
}

func TestSpringSimulationZeroStepIsNoop(t *testing.T) {
	sim := newSpringSimulation()
	before := append([]mass(nil), sim.bodies...)
	sim.step(0)
	sim.step(-1)
	if sim.steps != 0 || sim.elapsed != 0 {
		t.Fatalf("steps/elapsed after non-positive dt = %d/%v", sim.steps, sim.elapsed)
	}
	for i := range sim.bodies {
		if sim.bodies[i] != before[i] {
			t.Fatalf("body %d changed on non-positive dt", i)
		}
	}
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
