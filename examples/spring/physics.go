package main

import "math"

const (
	springWorldWidth   = 10.0
	springWorldHeight  = 7.0
	springMassCount    = 6
	springRestLength   = 0.62
	springStiffness    = 260.0
	springDamping      = 2.4
	springGravity      = 9.8
	springAirDrag      = 0.12
	springBodyRadius   = 0.18
	springAnchorRadius = 0.09
	springHitRadius    = 0.32
	springAnchorX      = 5.0
	springAnchorY      = 1.0
)

type vec2 struct {
	X float64
	Y float64
}

func (v vec2) add(o vec2) vec2 {
	return vec2{X: v.X + o.X, Y: v.Y + o.Y}
}

func (v vec2) sub(o vec2) vec2 {
	return vec2{X: v.X - o.X, Y: v.Y - o.Y}
}

func (v vec2) mul(s float64) vec2 {
	return vec2{X: v.X * s, Y: v.Y * s}
}

func (v vec2) dot(o vec2) float64 {
	return v.X*o.X + v.Y*o.Y
}

func (v vec2) length() float64 {
	return math.Hypot(v.X, v.Y)
}

type mass struct {
	pos vec2
	vel vec2
}

// springSimulation 是固定步长的质点-弹簧链模拟。
//
// 质心坐标使用逻辑世界坐标，与窗口尺寸解耦；时间推进由调用方按固定 dt 驱动。
type springSimulation struct {
	anchor  vec2
	bodies  []mass
	initial []mass
	forces  []vec2
	pinned  int
	elapsed float64
	steps   int
}

func newSpringSimulation() *springSimulation {
	sim := &springSimulation{
		anchor:  vec2{X: springAnchorX, Y: springAnchorY},
		bodies:  make([]mass, springMassCount),
		initial: make([]mass, springMassCount),
		forces:  make([]vec2, springMassCount),
		pinned:  -1,
	}
	for i := range sim.bodies {
		sim.bodies[i].pos = vec2{
			X: sim.anchor.X + float64(i+1)*springRestLength,
			Y: sim.anchor.Y,
		}
	}
	copy(sim.initial, sim.bodies)
	return sim
}

func (sim *springSimulation) reset() {
	copy(sim.bodies, sim.initial)
	clear(sim.forces)
	sim.pinned = -1
	sim.elapsed = 0
	sim.steps = 0
}

func (sim *springSimulation) pin(index int, pos vec2) bool {
	if index < 0 || index >= len(sim.bodies) {
		return false
	}
	sim.pinned = index
	sim.bodies[index].pos = pos
	sim.bodies[index].vel = vec2{}
	return true
}

func (sim *springSimulation) movePinned(pos vec2) bool {
	if sim.pinned < 0 || sim.pinned >= len(sim.bodies) {
		return false
	}
	sim.bodies[sim.pinned].pos = pos
	sim.bodies[sim.pinned].vel = vec2{}
	return true
}

func (sim *springSimulation) releasePinned() {
	if sim.pinned < 0 || sim.pinned >= len(sim.bodies) {
		sim.pinned = -1
		return
	}
	sim.bodies[sim.pinned].vel = vec2{}
	sim.pinned = -1
}

// step 推进一个固定时间步。
//
// 采用半隐式欧拉积分：先汇总重力与弹簧力，再更新速度与位置。
func (sim *springSimulation) step(dt float64) {
	if dt <= 0 || len(sim.bodies) == 0 {
		return
	}
	for i := range sim.forces {
		sim.forces[i] = vec2{}
	}

	gravity := vec2{Y: springGravity}
	for i := range sim.bodies {
		if i == sim.pinned {
			continue
		}
		sim.forces[i] = sim.forces[i].add(gravity)
	}

	prevPos := sim.anchor
	prevVel := vec2{}
	prevIndex := -1
	for i := range sim.bodies {
		body := &sim.bodies[i]
		delta := body.pos.sub(prevPos)
		length := delta.length()
		if length > 1e-9 {
			dir := delta.mul(1 / length)
			extension := length - springRestLength
			relVel := body.vel.sub(prevVel).dot(dir)
			tension := springStiffness*extension + springDamping*relVel
			force := dir.mul(tension)
			if i != sim.pinned {
				sim.forces[i] = sim.forces[i].sub(force)
			}
			if prevIndex >= 0 && prevIndex != sim.pinned {
				sim.forces[prevIndex] = sim.forces[prevIndex].add(force)
			}
		}
		prevPos = body.pos
		prevVel = body.vel
		prevIndex = i
	}

	drag := math.Exp(-springAirDrag * dt)
	for i := range sim.bodies {
		if i == sim.pinned {
			sim.bodies[i].vel = vec2{}
			continue
		}
		body := &sim.bodies[i]
		body.vel = body.vel.add(sim.forces[i].mul(dt)).mul(drag)
		body.pos = body.pos.add(body.vel.mul(dt))
	}

	sim.elapsed += dt
	sim.steps++
}

func (sim *springSimulation) energies() (kinetic, potential float64) {
	for _, body := range sim.bodies {
		kinetic += 0.5 * body.vel.dot(body.vel)
	}
	prev := sim.anchor
	for _, body := range sim.bodies {
		extension := body.pos.sub(prev).length() - springRestLength
		potential += 0.5 * springStiffness * extension * extension
		prev = body.pos
	}
	return kinetic, potential
}

func (sim *springSimulation) isInitial() bool {
	if sim.pinned >= 0 || sim.elapsed != 0 || sim.steps != 0 {
		return false
	}
	for i := range sim.bodies {
		if sim.bodies[i] != sim.initial[i] {
			return false
		}
	}
	return true
}
