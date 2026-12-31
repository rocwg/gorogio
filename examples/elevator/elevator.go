package main

const (
	elevatorFloorCount    = 6
	elevatorTravelSeconds = 0.55
	elevatorDoorSeconds   = 0.22
	elevatorDwellSeconds  = 1.1
	elevatorNoFloor       = -1
)

type elevatorState uint8

const (
	elevatorIdle elevatorState = iota
	elevatorMovingUp
	elevatorMovingDown
	elevatorDoorOpening
	elevatorDoorOpen
	elevatorDoorClosing
)

func (st elevatorState) label() string {
	switch st {
	case elevatorMovingUp:
		return "上行"
	case elevatorMovingDown:
		return "下行"
	case elevatorDoorOpening:
		return "开门中"
	case elevatorDoorOpen:
		return "门开"
	case elevatorDoorClosing:
		return "关门中"
	default:
		return "待机"
	}
}

// elevatorMachine 是事件驱动的电梯状态机：
// 楼层呼叫与开门/关门按钮触发转移，时间推进只负责移动与门行程。
type elevatorMachine struct {
	floor       int
	position    float64
	state       elevatorState
	door        float64
	stateTime   float64
	requests    [elevatorFloorCount]bool
	served      int
	transitions int
}

func newElevatorMachine() *elevatorMachine {
	return &elevatorMachine{}
}

func validElevatorFloor(floor int) bool {
	return floor >= 0 && floor < elevatorFloorCount
}

func (e *elevatorMachine) isInitial() bool {
	if e.floor != 0 || e.position != 0 || e.state != elevatorIdle ||
		e.door != 0 || e.stateTime != 0 || e.served != 0 || e.transitions != 0 {
		return false
	}
	return e.requestCount() == 0
}

func (e *elevatorMachine) active() bool {
	return e.state != elevatorIdle
}

func (e *elevatorMachine) canDoorAction() bool {
	return e.state == elevatorIdle || e.state == elevatorDoorOpen
}

func (e *elevatorMachine) requestCount() int {
	count := 0
	for _, requested := range e.requests {
		if requested {
			count++
		}
	}
	return count
}

func (e *elevatorMachine) hasRequestAbove(floor int) bool {
	for f := floor + 1; f < elevatorFloorCount; f++ {
		if e.requests[f] {
			return true
		}
	}
	return false
}

func (e *elevatorMachine) hasRequestBelow(floor int) bool {
	for f := 0; f < floor; f++ {
		if e.requests[f] {
			return true
		}
	}
	return false
}

func (e *elevatorMachine) enter(next elevatorState) {
	if e.state == next {
		return
	}
	e.state = next
	e.stateTime = 0
	e.transitions++
}

// request 记录楼层呼叫；待机时点击当前楼层或空闲时发起呼叫会立即改变状态。
func (e *elevatorMachine) request(floor int) bool {
	if !validElevatorFloor(floor) {
		return false
	}
	if e.state == elevatorIdle {
		if floor == e.floor {
			e.requests[floor] = false
			e.served++
			e.enter(elevatorDoorOpening)
			return true
		}
		if e.requests[floor] {
			return false
		}
		e.requests[floor] = true
		e.dispatch()
		return true
	}
	if floor == e.floor &&
		e.state != elevatorMovingUp &&
		e.state != elevatorMovingDown {
		return false
	}
	if e.requests[floor] {
		return false
	}
	e.requests[floor] = true
	return true
}

// doorAction 响应“开门/关门”按钮，仅待机或门完全打开时有效。
func (e *elevatorMachine) doorAction() bool {
	switch e.state {
	case elevatorIdle:
		e.enter(elevatorDoorOpening)
		return true
	case elevatorDoorOpen:
		e.enter(elevatorDoorClosing)
		return true
	default:
		return false
	}
}

func (e *elevatorMachine) dispatch() bool {
	nearest := elevatorNoFloor
	bestDistance := 0
	for f := 0; f < elevatorFloorCount; f++ {
		if !e.requests[f] {
			continue
		}
		distance := f - e.floor
		if distance < 0 {
			distance = -distance
		}
		if nearest == elevatorNoFloor || distance < bestDistance {
			nearest = f
			bestDistance = distance
		}
	}
	if nearest == elevatorNoFloor {
		return false
	}
	if nearest == e.floor {
		e.requests[nearest] = false
		e.served++
		e.enter(elevatorDoorOpening)
		return true
	}
	if nearest > e.floor {
		e.enter(elevatorMovingUp)
	} else {
		e.enter(elevatorMovingDown)
	}
	return true
}

func (e *elevatorMachine) advance(dt float64) {
	if dt <= 0 {
		return
	}
	for dt > 1e-12 {
		switch e.state {
		case elevatorIdle:
			if !e.dispatch() {
				return
			}
		case elevatorMovingUp:
			if e.floor >= elevatorFloorCount-1 {
				e.enter(elevatorIdle)
				break
			}
			next := e.floor + 1
			need := (float64(next) - e.position) * elevatorTravelSeconds
			if need < 0 {
				need = 0
			}
			if dt < need {
				e.position += dt / elevatorTravelSeconds
				return
			}
			dt -= need
			e.position = float64(next)
			e.arrive(next)
		case elevatorMovingDown:
			if e.floor <= 0 {
				e.enter(elevatorIdle)
				break
			}
			next := e.floor - 1
			need := (e.position - float64(next)) * elevatorTravelSeconds
			if need < 0 {
				need = 0
			}
			if dt < need {
				e.position -= dt / elevatorTravelSeconds
				return
			}
			dt -= need
			e.position = float64(next)
			e.arrive(next)
		case elevatorDoorOpening:
			need := elevatorDoorSeconds - e.stateTime
			if dt < need {
				e.stateTime += dt
				e.door = clampUnit(e.stateTime / elevatorDoorSeconds)
				return
			}
			dt -= need
			e.door = 1
			e.enter(elevatorDoorOpen)
		case elevatorDoorOpen:
			need := elevatorDwellSeconds - e.stateTime
			if dt < need {
				e.stateTime += dt
				return
			}
			dt -= need
			e.enter(elevatorDoorClosing)
		case elevatorDoorClosing:
			need := elevatorDoorSeconds - e.stateTime
			if dt < need {
				e.stateTime += dt
				e.door = clampUnit(1 - e.stateTime/elevatorDoorSeconds)
				return
			}
			dt -= need
			e.door = 0
			e.enter(elevatorIdle)
			if e.requestCount() > 0 {
				e.dispatch()
			}
		}
	}
}

func (e *elevatorMachine) arrive(floor int) {
	e.floor = floor
	if e.requests[floor] {
		e.requests[floor] = false
		e.served++
		e.enter(elevatorDoorOpening)
		return
	}
	switch e.state {
	case elevatorMovingUp:
		if e.hasRequestAbove(floor) {
			return
		}
		if e.hasRequestBelow(floor) {
			e.enter(elevatorMovingDown)
			return
		}
	case elevatorMovingDown:
		if e.hasRequestBelow(floor) {
			return
		}
		if e.hasRequestAbove(floor) {
			e.enter(elevatorMovingUp)
			return
		}
	}
	e.enter(elevatorIdle)
}

func (e *elevatorMachine) reset() {
	*e = elevatorMachine{}
}

func clampUnit(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}
