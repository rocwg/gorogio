package main

import (
	"fmt"
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"

	"github.com/rocwg/gorogio/anim"
	"github.com/rocwg/gorogio/application"
	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/component"
	"github.com/rocwg/gorogio/examples/internal/scene"
	"github.com/rocwg/gorogio/playback"
	"github.com/rocwg/gorogio/primitive"
	"github.com/rocwg/gorogio/style"
)

const elevatorMaxFrameDelta = 100 * time.Millisecond

var elevatorSpeedChoices = []float64{1, 2, 4}

var _ application.Scene = (*ElevatorScene)(nil)

// ElevatorScene 是交互式状态机场景：楼层呼叫与开关门事件驱动电梯转移。
type ElevatorScene struct {
	machine *elevatorMachine

	now     time.Time
	last    time.Time
	speed   float64
	hovered int

	viewport      elevatorViewport
	viewportValid bool

	camera canvas.CameraController
	theme  *style.Theme

	doorButton  *component.Button
	speedButton *component.Button
	resetButton *component.Button
	themeButton *component.Button
	zoomButton  *component.Button
}

// NewElevatorScene 创建 6 层单电梯状态机场景。
func NewElevatorScene() *ElevatorScene {
	s := &ElevatorScene{
		machine: newElevatorMachine(),
		speed:   1,
		hovered: elevatorNoFloor,
		camera:  canvas.NewCameraController(),
	}

	s.doorButton = component.NewButton("开门").
		SetVariant(component.ButtonPrimary).
		SetCompact(true).
		OnClick(s.toggleDoor)
	s.speedButton = component.NewToolbarButton("速度 1x").OnClick(s.cycleSpeed)
	s.resetButton = component.NewToolbarButton("重置").OnClick(s.reset)
	s.themeButton = component.NewToolbarButton("深色").OnClick(s.toggleTheme)
	s.zoomButton = component.NewToolbarButton("缩放 100%").OnClick(s.camera.Reset)

	s.syncButtons()
	return s
}

// Update 推进门与移动计时，并处理控件与画布输入。
func (s *ElevatorScene) Update(gtx layout.Context) {
	now := gtx.Now
	s.now = now

	if !s.last.IsZero() && now.After(s.last) {
		delta := now.Sub(s.last)
		if delta > elevatorMaxFrameDelta {
			delta = elevatorMaxFrameDelta
		}
		s.machine.advance(delta.Seconds() * s.speed)
	}
	s.last = now

	s.doorButton.Update(gtx)
	s.speedButton.Update(gtx)
	s.resetButton.Update(gtx)
	s.themeButton.Update(gtx)
	s.zoomButton.Update(gtx)
	s.handleCanvasInput(gtx)
	s.syncButtons()

	if s.machine.active() {
		gtx.Execute(op.InvalidateCmd{At: now.Add(anim.FrameInterval)})
	}
}

func (s *ElevatorScene) toggleDoor() {
	if s.machine.doorAction() {
		s.last = s.now
	}
}

func (s *ElevatorScene) requestFloor(floor int) {
	if s.machine.request(floor) {
		s.last = s.now
	}
}

func (s *ElevatorScene) cycleSpeed() {
	next := elevatorSpeedChoices[0]
	for _, speed := range elevatorSpeedChoices {
		if speed > s.speed {
			next = speed
			break
		}
	}
	s.speed = next
}

func (s *ElevatorScene) reset() {
	s.machine.reset()
	s.hovered = elevatorNoFloor
	s.last = s.now
}

func (s *ElevatorScene) toggleTheme() {
	scene.ToggleTheme(s.theme)
}

func (s *ElevatorScene) syncButtons() {
	switch s.machine.state {
	case elevatorIdle:
		s.doorButton.SetText("开门").SetDisabled(false)
	case elevatorDoorOpen:
		s.doorButton.SetText("关门").SetDisabled(false)
	default:
		s.doorButton.SetText("开门").SetDisabled(true)
	}
	s.speedButton.
		SetText("速度 " + playback.SpeedText(s.speed)).
		SetActive(true)
	s.resetButton.SetDisabled(s.machine.isInitial())
	scene.SyncChrome(s.theme, &s.camera, s.themeButton, s.zoomButton)
}

func (s *ElevatorScene) handleCanvasInput(gtx layout.Context) {
	scene.CanvasInput{
		Camera:   &s.camera,
		Hovered:  &s.hovered,
		NoTarget: elevatorNoFloor,
		HitTest:  s.hitTestFloorButton,
		OnClick:  s.requestFloor,
	}.Update(gtx)
}

func (s *ElevatorScene) screenToWorld(screenPos f32.Point) vec2 {
	if !s.viewportValid {
		return vec2{}
	}
	return s.viewport.toWorld(s.camera.ScreenToWorld(screenPos))
}

func (s *ElevatorScene) worldToScreen(p vec2) f32.Point {
	if !s.viewportValid {
		return f32.Point{}
	}
	return s.camera.WorldToScreen(s.viewport.toContent(p))
}

func (s *ElevatorScene) hitTestFloorButton(screenPos f32.Point) int {
	if !s.viewportValid {
		return elevatorNoFloor
	}
	world := s.screenToWorld(screenPos)
	for floor := 0; floor < elevatorFloorCount; floor++ {
		center := elevatorCallButtonPos(floor)
		if math.Abs(world.X-center.X) <= elevatorCallHitHalfWidth &&
			math.Abs(world.Y-center.Y) <= elevatorCallHitHalfHeight {
			return floor
		}
	}
	return elevatorNoFloor
}

func (s *ElevatorScene) statsLabels() []string {
	return []string{
		fmt.Sprintf("状态 %s", s.machine.state.label()),
		fmt.Sprintf("位置 %.1fF", s.machine.position+1),
		fmt.Sprintf("请求 %d", s.machine.requestCount()),
		fmt.Sprintf("已服务 %d", s.machine.served),
	}
}

func (s *ElevatorScene) statusText() string {
	speed := playback.SpeedText(s.speed)
	m := s.machine
	if m.isInitial() {
		return "事件驱动状态机 · 点击右侧楼层按钮呼叫电梯，或点击「开门」"
	}
	switch m.state {
	case elevatorIdle:
		return fmt.Sprintf(
			"待机于 %dF · 点击楼层按钮呼叫 · 速度 %s",
			m.floor+1,
			speed,
		)
	case elevatorMovingUp, elevatorMovingDown:
		return fmt.Sprintf(
			"%s · 当前 %.1fF · 剩余请求 %d · 速度 %s",
			m.state.label(),
			m.position+1,
			m.requestCount(),
			speed,
		)
	case elevatorDoorOpening:
		return fmt.Sprintf("开门中 · 到达 %dF · 速度 %s", m.floor+1, speed)
	case elevatorDoorOpen:
		return fmt.Sprintf("门开 %dF · 等待或点击「关门」 · 速度 %s", m.floor+1, speed)
	case elevatorDoorClosing:
		return fmt.Sprintf("关门中 · %dF · 速度 %s", m.floor+1, speed)
	default:
		return fmt.Sprintf("速度 %s", speed)
	}
}

func (s *ElevatorScene) inspectText() string {
	if validElevatorFloor(s.hovered) {
		requestState := "未呼叫"
		if s.machine.requests[s.hovered] {
			requestState = "已登记请求"
		}
		return fmt.Sprintf(
			"悬停 %dF 呼叫按钮 · %s · 点击登记",
			s.hovered+1,
			requestState,
		)
	}
	return "点击右侧楼层按钮呼叫电梯 · 「开门/关门」手动控制门 · 滚轮缩放 · 拖动空白平移"
}

// Element 构建 UI Tree。
func (s *ElevatorScene) Element(th *style.Theme) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		s.theme = th
		s.syncButtons()
		pal := elevatorPaletteFor(th)

		return scene.Page{
			Title:       "电梯调度 · Elevator",
			Stats:       s.statsLabels(),
			Transport:   s.doorButton.Element(th),
			Speed:       s.speedButton.Element(th),
			Actions:     s.resetButton.Element(th),
			Timeline:    primitive.Caption(th, "事件驱动 · 无固定时间轴"),
			Meta:        fmt.Sprintf("状态切换 %d 次", s.machine.transitions),
			ZoomButton:  s.zoomButton.Element(th),
			ThemeButton: s.themeButton.Element(th),
			Status:      s.statusText(),
			Inspect:     s.inspectText(),
			Legend:      primitive.Legend(th, elevatorLegendItems(pal)),
			Canvas: func(gtx layout.Context) layout.Dimensions {
				return scene.CanvasArea(
					gtx,
					&s.camera,
					func(gtx layout.Context) {
						s.viewport = fitElevatorViewport(gtx.Constraints.Max)
						s.viewportValid = s.viewport.valid
					},
					func(gtx layout.Context) layout.Dimensions {
						return drawElevator(
							gtx,
							th,
							pal,
							s.machine,
							s.hovered,
							s.viewport,
							s.camera.Camera,
						)
					},
				)
			},
		}.Layout(gtx, th)
	}
}

func (s *ElevatorScene) Name() string {
	return "elevator"
}
