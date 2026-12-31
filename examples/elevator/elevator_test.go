package main

import (
	"math"
	"testing"
)

const elevatorTestEps = 1e-9

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestElevatorInitialAndInvalidInputs(t *testing.T) {
	m := newElevatorMachine()
	if !m.isInitial() {
		t.Fatal("new machine should be initial")
	}
	if m.floor != 0 || m.position != 0 || m.state != elevatorIdle || m.door != 0 ||
		m.stateTime != 0 || m.served != 0 || m.transitions != 0 || m.requestCount() != 0 {
		t.Fatalf("unexpected initial state: %+v", *m)
	}
	if m.active() {
		t.Fatal("initial machine should be idle")
	}
	if !m.canDoorAction() {
		t.Fatal("idle machine should allow door action")
	}

	m.advance(0)
	m.advance(-0.5)
	if !m.isInitial() {
		t.Fatalf("zero/negative advance changed state: %+v", *m)
	}
	for _, floor := range []int{-1, elevatorFloorCount} {
		if m.request(floor) {
			t.Fatalf("request(%d) should be rejected", floor)
		}
		if !m.isInitial() {
			t.Fatalf("invalid request(%d) changed state: %+v", floor, *m)
		}
	}

	labels := map[elevatorState]string{
		elevatorIdle:        "待机",
		elevatorMovingUp:    "上行",
		elevatorMovingDown:  "下行",
		elevatorDoorOpening: "开门中",
		elevatorDoorOpen:    "门开",
		elevatorDoorClosing: "关门中",
	}
	for state, want := range labels {
		if got := state.label(); got != want {
			t.Fatalf("state %d label = %q, want %q", state, got, want)
		}
	}
	if got := clampUnit(-1); got != 0 {
		t.Fatalf("clampUnit(-1) = %v, want 0", got)
	}
	if got := clampUnit(0.3); got != 0.3 {
		t.Fatalf("clampUnit(0.3) = %v, want 0.3", got)
	}
	if got := clampUnit(2); got != 1 {
		t.Fatalf("clampUnit(2) = %v, want 1", got)
	}
}

func TestElevatorRequestTravelDoorCycle(t *testing.T) {
	m := newElevatorMachine()
	if !m.request(2) {
		t.Fatal("request(2) should be accepted")
	}
	if m.state != elevatorMovingUp || m.requestCount() != 1 || !m.requests[2] ||
		m.transitions != 1 || !m.active() {
		t.Fatalf("after request(2): %+v", *m)
	}
	if m.request(2) {
		t.Fatal("duplicate request(2) should be ignored")
	}
	if m.state != elevatorMovingUp || m.requestCount() != 1 || m.transitions != 1 {
		t.Fatalf("duplicate request changed state: %+v", *m)
	}
	if m.doorAction() {
		t.Fatal("door action should be rejected while moving")
	}

	m.advance(elevatorTravelSeconds / 2)
	if m.floor != 0 || !almostEqual(m.position, 0.5, 1e-9) || m.state != elevatorMovingUp {
		t.Fatalf("after half travel: %+v", *m)
	}

	m.advance(elevatorTravelSeconds)
	if m.floor != 1 || !almostEqual(m.position, 1.5, 1e-9) || m.state != elevatorMovingUp ||
		m.requestCount() != 1 || m.transitions != 1 || m.served != 0 {
		t.Fatalf("after passing floor 2: %+v", *m)
	}

	m.advance(elevatorTravelSeconds / 2)
	if m.floor != 2 || !almostEqual(m.position, 2, 1e-6) || m.state != elevatorDoorOpening ||
		m.requestCount() != 0 || m.served != 1 || m.transitions != 2 || !almostEqual(m.door, 0, 1e-6) {
		t.Fatalf("after arriving floor 3: %+v", *m)
	}

	m.advance(elevatorDoorSeconds / 2)
	if m.state != elevatorDoorOpening || !almostEqual(m.door, 0.5, 1e-6) {
		t.Fatalf("door half open: %+v", *m)
	}

	m.advance(elevatorDoorSeconds)
	if m.state != elevatorDoorOpen || m.door != 1 || m.transitions != 3 ||
		!almostEqual(m.stateTime, elevatorDoorSeconds/2, 1e-6) {
		t.Fatalf("door open: %+v", *m)
	}

	m.advance(elevatorDwellSeconds)
	if m.state != elevatorDoorClosing || m.transitions != 4 || !almostEqual(m.door, 0.5, 1e-6) {
		t.Fatalf("door closing: %+v", *m)
	}

	m.advance(elevatorDoorSeconds/2 + elevatorTestEps)
	if m.state != elevatorIdle || m.floor != 2 || !almostEqual(m.position, 2, 1e-6) ||
		m.door != 0 || m.stateTime != 0 || m.served != 1 || m.transitions != 5 || m.active() {
		t.Fatalf("after door cycle: %+v", *m)
	}
}

func TestElevatorLookStopsAndContinues(t *testing.T) {
	m := newElevatorMachine()
	if !m.request(4) {
		t.Fatal("request(4) should start moving up")
	}
	if !m.request(2) {
		t.Fatal("request(2) en route should be accepted")
	}
	if m.requestCount() != 2 || m.transitions != 1 {
		t.Fatalf("queued requests: %+v", *m)
	}

	m.advance(elevatorTravelSeconds + elevatorTestEps)
	if m.floor != 1 || m.state != elevatorMovingUp || m.served != 0 || m.requestCount() != 2 {
		t.Fatalf("passing floor 2 should continue: %+v", *m)
	}
	m.advance(elevatorTravelSeconds + elevatorTestEps)
	if m.floor != 2 || !almostEqual(m.position, 2, 1e-6) || m.state != elevatorDoorOpening ||
		m.served != 1 || m.requestCount() != 1 || !m.requests[4] {
		t.Fatalf("stopping at floor 3: %+v", *m)
	}

	m.advance(2*elevatorDoorSeconds + elevatorDwellSeconds + elevatorTestEps)
	if m.state != elevatorMovingUp || m.floor != 2 || m.served != 1 ||
		m.requestCount() != 1 || !m.requests[4] || m.transitions != 6 {
		t.Fatalf("resuming upward after stop: %+v", *m)
	}

	m.advance(2*elevatorTravelSeconds + elevatorTestEps)
	if m.floor != 4 || !almostEqual(m.position, 4, 1e-6) || m.state != elevatorDoorOpening ||
		m.served != 2 || m.requestCount() != 0 || m.transitions != 7 {
		t.Fatalf("arriving final floor: %+v", *m)
	}

	m.advance(2*elevatorDoorSeconds + elevatorDwellSeconds + 1e-6)
	if m.state != elevatorIdle || m.floor != 4 || m.served != 2 || m.transitions != 10 ||
		m.active() || m.door != 0 {
		t.Fatalf("idle after all requests: %+v", *m)
	}
}

func TestElevatorReversesAfterServingHigherFloor(t *testing.T) {
	m := newElevatorMachine()
	if !m.request(3) {
		t.Fatal("request(3) should start moving up")
	}
	if !m.request(0) {
		t.Fatal("request(0) while moving should be queued")
	}
	if m.requestCount() != 2 || !m.requests[0] || !m.requests[3] {
		t.Fatalf("queued requests: %+v", *m)
	}

	m.advance(3*elevatorTravelSeconds + elevatorTestEps)
	if m.floor != 3 || !almostEqual(m.position, 3, 1e-6) || m.state != elevatorDoorOpening ||
		m.served != 1 || m.requestCount() != 1 || !m.requests[0] {
		t.Fatalf("arrive floor 4 with behind request: %+v", *m)
	}

	m.advance(2*elevatorDoorSeconds + elevatorDwellSeconds + elevatorTestEps)
	if m.state != elevatorMovingDown || m.floor != 3 || m.served != 1 ||
		m.requestCount() != 1 || !m.requests[0] {
		t.Fatalf("reverse downward: %+v", *m)
	}

	m.advance(3*elevatorTravelSeconds + elevatorTestEps)
	if m.floor != 0 || !almostEqual(m.position, 0, 1e-6) || m.state != elevatorDoorOpening ||
		m.served != 2 || m.requestCount() != 0 {
		t.Fatalf("arrive floor 1 after reversal: %+v", *m)
	}

	m.advance(2*elevatorDoorSeconds + elevatorDwellSeconds + 1e-6)
	if m.state != elevatorIdle || m.floor != 0 || m.served != 2 || m.active() || m.door != 0 {
		t.Fatalf("idle after reversal: %+v", *m)
	}
}

func TestElevatorDoorActionAndSameFloorRequest(t *testing.T) {
	m := newElevatorMachine()
	if !m.doorAction() || m.state != elevatorDoorOpening || m.transitions != 1 {
		t.Fatalf("manual open: %+v", *m)
	}
	if m.doorAction() {
		t.Fatal("door action should be rejected while opening")
	}
	m.advance(elevatorDoorSeconds / 2)
	if m.state != elevatorDoorOpening || !almostEqual(m.door, 0.5, 1e-9) {
		t.Fatalf("manual opening half: %+v", *m)
	}
	if m.doorAction() {
		t.Fatal("door action should still be rejected while opening")
	}
	m.advance(elevatorDoorSeconds)
	if m.state != elevatorDoorOpen || m.door != 1 || m.transitions != 2 || !m.canDoorAction() {
		t.Fatalf("manual open complete: %+v", *m)
	}
	if !m.doorAction() || m.state != elevatorDoorClosing || m.transitions != 3 {
		t.Fatalf("manual close: %+v", *m)
	}
	if m.doorAction() || m.canDoorAction() {
		t.Fatal("door action should be rejected while closing")
	}
	m.advance(elevatorDoorSeconds + elevatorTestEps)
	if m.state != elevatorIdle || m.door != 0 || m.transitions != 4 || m.served != 0 {
		t.Fatalf("manual door cycle complete: %+v", *m)
	}

	// 待机点击当前楼层直接开门并计入一次服务。
	if !m.request(0) || m.state != elevatorDoorOpening || m.served != 1 || m.requests[0] {
		t.Fatalf("same-floor request: %+v", *m)
	}
	if m.request(0) {
		t.Fatal("same-floor request while opening should be ignored")
	}
	m.advance(elevatorDoorSeconds)
	if m.state != elevatorDoorOpen || m.door != 1 {
		t.Fatalf("same-floor open: %+v", *m)
	}
	if m.request(0) {
		t.Fatal("same-floor request while open should be ignored")
	}
	m.advance(elevatorDwellSeconds + elevatorDoorSeconds + elevatorTestEps)
	if m.state != elevatorIdle || m.door != 0 || m.served != 1 || !m.canDoorAction() {
		t.Fatalf("same-floor cycle complete: %+v", *m)
	}
}

func TestElevatorClosingDispatchesPendingImmediately(t *testing.T) {
	m := &elevatorMachine{
		floor:     2,
		position:  2,
		state:     elevatorDoorClosing,
		door:      0.5,
		stateTime: elevatorDoorSeconds / 2,
	}
	m.requests[5] = true

	// 关门耗时恰好等于帧推进量时，剩余时间为 0，仍应立即调度待处理请求。
	m.advance(elevatorDoorSeconds / 2)
	if m.state != elevatorMovingUp || m.floor != 2 || m.door != 0 ||
		!m.requests[5] || m.requestCount() != 1 || !m.active() {
		t.Fatalf("after closing with pending request: %+v", *m)
	}
}

func TestElevatorDeterminismAndReset(t *testing.T) {
	run := func() *elevatorMachine {
		m := newElevatorMachine()
		m.request(4)
		m.request(2)
		m.advance(elevatorTravelSeconds)
		m.request(5)
		m.advance(3)
		return m
	}
	a := run()
	b := run()
	if *a != *b {
		t.Fatalf("same input diverged:\n a=%+v\n b=%+v", *a, *b)
	}
	if a.state == elevatorIdle {
		t.Fatalf("expected active after scenario: %+v", *a)
	}

	a.advance(40)
	if a.state != elevatorIdle || a.served != 3 || a.requestCount() != 0 ||
		a.active() || a.floor != 5 || a.door != 0 {
		t.Fatalf("after draining queue: %+v", *a)
	}
	if b.isInitial() {
		t.Fatal("untouched scenario should not be initial")
	}
	a.reset()
	if !a.isInitial() || *a != *newElevatorMachine() {
		t.Fatalf("reset machine not empty: %+v", *a)
	}
	if b.isInitial() {
		t.Fatal("reset should not mutate other machines")
	}
}
