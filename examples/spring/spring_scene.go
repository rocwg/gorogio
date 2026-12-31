package main

import (
	"fmt"
	"time"

	"gioui.org/f32"
	"gioui.org/io/pointer"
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

const (
	springFixedHz       = 120
	springStepSeconds   = 1.0 / springFixedHz
	springMaxFrameDelta = 100 * time.Millisecond
	springNoMass        = -1
)

var springSpeedChoices = []float64{1, 2, 4}

// 编译期检查
var _ application.Scene = (*SpringScene)(nil)

// SpringScene 是连续物理模拟场景：弹簧-质量链由固定步长积分持续演化。
type SpringScene struct {
	sim *springSimulation

	now         time.Time
	last        time.Time
	accumulator float64
	playing     bool
	speed       float64

	hovered    int
	dragMass   int
	dragOffset vec2

	viewport      springViewport
	viewportValid bool

	camera canvas.CameraController
	theme  *style.Theme

	playButton  *component.Button
	speedButton *component.Button
	resetButton *component.Button
	themeButton *component.Button
	zoomButton  *component.Button
}

// NewSpringScene 创建水平悬挂初始形态的弹簧链场景。
func NewSpringScene() *SpringScene {
	s := &SpringScene{
		sim:      newSpringSimulation(),
		speed:    1,
		hovered:  springNoMass,
		dragMass: springNoMass,
		camera:   canvas.NewCameraController(),
	}

	s.playButton = component.NewButton("播放").
		SetVariant(component.ButtonPrimary).
		SetCompact(true).
		OnClick(s.togglePlay)
	s.speedButton = component.NewToolbarButton("速度 1x").OnClick(s.cycleSpeed)
	s.resetButton = component.NewToolbarButton("重置").OnClick(s.reset)
	s.themeButton = component.NewToolbarButton("深色").OnClick(s.toggleTheme)
	s.zoomButton = component.NewToolbarButton("缩放 100%").OnClick(s.camera.Reset)

	s.syncButtons()
	return s
}

// Update 每帧推进连续模拟并处理控件与画布输入。
func (s *SpringScene) Update(gtx layout.Context) {
	now := gtx.Now
	s.now = now

	if s.playing && !s.last.IsZero() && now.After(s.last) {
		delta := now.Sub(s.last)
		if delta > springMaxFrameDelta {
			delta = springMaxFrameDelta
		}
		s.advance(delta)
	}
	s.last = now

	s.playButton.Update(gtx)
	s.speedButton.Update(gtx)
	s.resetButton.Update(gtx)
	s.themeButton.Update(gtx)
	s.zoomButton.Update(gtx)
	s.handleCanvasInput(gtx)
	s.syncButtons()

	if s.playing {
		gtx.Execute(op.InvalidateCmd{At: now.Add(anim.FrameInterval)})
	}
}

func (s *SpringScene) advance(delta time.Duration) {
	if delta <= 0 {
		return
	}
	s.accumulator += delta.Seconds() * s.speed
	for s.accumulator >= springStepSeconds {
		s.sim.step(springStepSeconds)
		s.accumulator -= springStepSeconds
	}
}

func (s *SpringScene) togglePlay() {
	if s.playing {
		s.playing = false
		return
	}
	s.playing = true
	s.last = s.now
}

func (s *SpringScene) cycleSpeed() {
	next := springSpeedChoices[0]
	for _, speed := range springSpeedChoices {
		if speed > s.speed {
			next = speed
			break
		}
	}
	s.speed = next
}

func (s *SpringScene) reset() {
	s.sim.reset()
	s.accumulator = 0
	s.playing = false
	s.hovered = springNoMass
	s.dragMass = springNoMass
	s.dragOffset = vec2{}
	s.last = s.now
}

func (s *SpringScene) toggleTheme() {
	scene.ToggleTheme(s.theme)
}

func (s *SpringScene) syncButtons() {
	if s.playing {
		s.playButton.SetText("暂停")
	} else {
		s.playButton.SetText("播放")
	}
	s.speedButton.
		SetText("速度 " + playback.SpeedText(s.speed)).
		SetActive(true)
	s.resetButton.SetDisabled(!s.playing && s.sim.isInitial())
	scene.SyncChrome(s.theme, &s.camera, s.themeButton, s.zoomButton)
}

func (s *SpringScene) handleCanvasInput(gtx layout.Context) {
	filter := pointer.Filter{
		Target: s.camera.Tag(),
		Kinds: pointer.Move |
			pointer.Drag |
			pointer.Enter |
			pointer.Leave |
			pointer.Cancel |
			pointer.Press |
			pointer.Release |
			pointer.Scroll,
		ScrollX: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
		ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
	}
	for {
		ev, ok := gtx.Source.Event(filter)
		if !ok {
			return
		}
		if pe, ok := ev.(pointer.Event); ok {
			s.handlePointerEvent(pe)
		}
	}
}

func (s *SpringScene) handlePointerEvent(pe pointer.Event) {
	switch pe.Kind {
	case pointer.Enter:
		s.updateHover(pe.Position)
	case pointer.Move:
		if s.dragMass != springNoMass {
			s.dragTo(pe.Position)
			return
		}
		s.updateHover(pe.Position)
	case pointer.Drag:
		if s.dragMass != springNoMass {
			s.dragTo(pe.Position)
			return
		}
		s.camera.HandleEvent(pe)
		s.updateHover(pe.Position)
	case pointer.Press:
		s.updateHover(pe.Position)
		if pe.Source == pointer.Mouse && pe.Buttons != pointer.ButtonPrimary {
			return
		}
		if index := s.hitTestMass(pe.Position); index != springNoMass {
			s.dragMass = index
			s.hovered = index
			world := s.screenToWorld(pe.Position)
			s.dragOffset = s.sim.bodies[index].pos.sub(world)
			s.sim.pin(index, s.sim.bodies[index].pos)
			return
		}
		s.camera.HandleEvent(pe)
	case pointer.Release:
		if s.dragMass != springNoMass {
			s.dragTo(pe.Position)
			s.sim.releasePinned()
			s.dragMass = springNoMass
			s.dragOffset = vec2{}
			s.updateHover(pe.Position)
			return
		}
		s.camera.HandleEvent(pe)
		s.updateHover(pe.Position)
	case pointer.Cancel:
		if s.dragMass != springNoMass {
			s.sim.releasePinned()
			s.dragMass = springNoMass
			s.dragOffset = vec2{}
		}
		s.camera.HandleEvent(pe)
		s.hovered = springNoMass
	case pointer.Leave:
		if s.dragMass != springNoMass {
			// Gio 在指针拖出事件区域时会投递 Leave，但后续 Drag 仍会送达。
			return
		}
		s.camera.HandleEvent(pe)
		s.hovered = springNoMass
	case pointer.Scroll:
		if s.dragMass == springNoMass {
			s.camera.HandleEvent(pe)
			s.updateHover(pe.Position)
		}
	}
}

func (s *SpringScene) dragTo(screenPos f32.Point) {
	if s.dragMass == springNoMass {
		return
	}
	world := s.screenToWorld(screenPos).add(s.dragOffset)
	s.sim.movePinned(clampSpringPosition(world))
}

func (s *SpringScene) updateHover(screenPos f32.Point) {
	if s.dragMass != springNoMass {
		s.hovered = s.dragMass
		return
	}
	s.hovered = s.hitTestMass(screenPos)
}

func (s *SpringScene) screenToWorld(screenPos f32.Point) vec2 {
	if !s.viewportValid {
		return vec2{}
	}
	return s.viewport.toWorld(s.camera.ScreenToWorld(screenPos))
}

func (s *SpringScene) worldToScreen(p vec2) f32.Point {
	if !s.viewportValid {
		return f32.Point{}
	}
	return s.camera.WorldToScreen(s.viewport.toContent(p))
}

func (s *SpringScene) hitTestMass(screenPos f32.Point) int {
	if !s.viewportValid {
		return springNoMass
	}
	world := s.screenToWorld(screenPos)
	hit := springNoMass
	best := springHitRadius * springHitRadius
	for i := range s.sim.bodies {
		delta := s.sim.bodies[i].pos.sub(world)
		dist2 := delta.dot(delta)
		if dist2 <= best {
			best = dist2
			hit = i
		}
	}
	return hit
}

func clampSpringPosition(p vec2) vec2 {
	margin := springBodyRadius + 0.08
	return vec2{
		X: clampFloat(p.X, margin, springWorldWidth-margin),
		Y: clampFloat(p.Y, margin, springWorldHeight-margin),
	}
}

func clampFloat(value, minValue, maxValue float64) float64 {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func (s *SpringScene) validMass(index int) bool {
	return index >= 0 && index < len(s.sim.bodies)
}

func (s *SpringScene) statsLabels() []string {
	kinetic, potential := s.sim.energies()
	return []string{
		fmt.Sprintf("模拟 %.2fs", s.sim.elapsed),
		fmt.Sprintf("动能 %.1f", kinetic),
		fmt.Sprintf("弹性势能 %.1f", potential),
	}
}

func (s *SpringScene) statusText() string {
	speed := playback.SpeedText(s.speed)
	if s.dragMass != springNoMass {
		return fmt.Sprintf(
			"拖动质点 #%d · 模拟时间 %.2fs · 速度 %s，松手后继续",
			s.dragMass+1,
			s.sim.elapsed,
			speed,
		)
	}
	if s.playing {
		return fmt.Sprintf(
			"播放中 · 模拟时间 %.2fs · 速度 %s",
			s.sim.elapsed,
			speed,
		)
	}
	if s.sim.isInitial() {
		return fmt.Sprintf(
			"连续模拟 · 固定步长 %d Hz，点击「播放」或拖动质点开始",
			springFixedHz,
		)
	}
	return fmt.Sprintf(
		"已暂停 · 模拟时间 %.2fs · 速度 %s",
		s.sim.elapsed,
		speed,
	)
}

func (s *SpringScene) inspectText() string {
	if s.dragMass != springNoMass && s.validMass(s.dragMass) {
		body := s.sim.bodies[s.dragMass]
		return fmt.Sprintf(
			"拖动质点 #%d · 位置 (%.2f, %.2f) · 松手释放",
			s.dragMass+1,
			body.pos.X,
			body.pos.Y,
		)
	}
	if s.validMass(s.hovered) {
		body := s.sim.bodies[s.hovered]
		return fmt.Sprintf(
			"悬停质点 #%d · 位置 (%.2f, %.2f) · 速度 (%.2f, %.2f)",
			s.hovered+1,
			body.pos.X,
			body.pos.Y,
			body.vel.X,
			body.vel.Y,
		)
	}
	return "拖动质点改变形状并释放 · 滚轮缩放 · 拖动空白平移"
}

// Element 构建 UI Tree。
func (s *SpringScene) Element(th *style.Theme) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		s.theme = th
		s.syncButtons()
		pal := springPaletteFor(th)

		return scene.Page{
			Title:       "弹簧链 · Spring Chain",
			Stats:       s.statsLabels(),
			Transport:   s.playButton.Element(th),
			Speed:       s.speedButton.Element(th),
			Actions:     s.resetButton.Element(th),
			Timeline:    primitive.Caption(th, "连续模拟 · 无固定总步数"),
			Meta:        fmt.Sprintf("固定步长 %d Hz · 步数 %d", springFixedHz, s.sim.steps),
			ZoomButton:  s.zoomButton.Element(th),
			ThemeButton: s.themeButton.Element(th),
			Status:      s.statusText(),
			Inspect:     s.inspectText(),
			Legend:      primitive.Legend(th, springLegendItems(pal)),
			Canvas: func(gtx layout.Context) layout.Dimensions {
				return scene.CanvasArea(
					gtx,
					&s.camera,
					func(gtx layout.Context) {
						s.viewport = fitSpringViewport(gtx.Constraints.Max)
						s.viewportValid = s.viewport.valid
					},
					func(gtx layout.Context) layout.Dimensions {
						return drawSpringChain(
							gtx,
							pal,
							s.sim,
							s.hovered,
							s.dragMass,
							s.viewport,
							s.camera.Camera,
						)
					},
				)
			},
		}.Layout(gtx, th)
	}
}

func (s *SpringScene) Name() string {
	return "spring"
}
