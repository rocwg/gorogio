package scene

import (
	"image"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"

	"github.com/rocwg/gorogio/canvas"
)

// CanvasInput 将画布指针交互路由到相机控制器与场景命中回调。
type CanvasInput struct {
	Camera   *canvas.CameraController
	Hovered  *int
	NoTarget int
	HitTest  func(f32.Point) int
	OnClick  func(int)
}

// Update 读取当前帧的画布指针事件并更新相机与悬停目标。
func (in CanvasInput) Update(gtx layout.Context) {
	in.Camera.Update(gtx, in.Handle)
}

// HandlePointer 直接处理单个指针事件，便于测试与自定义事件源复用。
func (in CanvasInput) HandlePointer(pe pointer.Event) {
	for _, ev := range in.Camera.HandleEvent(pe) {
		in.Handle(ev)
	}
}

// Handle 响应相机控制器派发的悬停、离开与点击动作。
func (in CanvasInput) Handle(ev canvas.CameraEvent) {
	switch ev.Kind {
	case canvas.CameraHover:
		*in.Hovered = in.HitTest(ev.Position)
	case canvas.CameraLeave:
		*in.Hovered = in.NoTarget
	case canvas.CameraClick:
		in.OnClick(in.HitTest(ev.Position))
	}
}

// CanvasArea 铺设画布区域的相机边界、裁剪与事件目标，再执行绘制。
func CanvasArea(
	gtx layout.Context,
	camera *canvas.CameraController,
	prepare func(layout.Context),
	draw layout.Widget,
) layout.Dimensions {
	size := gtx.Constraints.Max
	if prepare != nil {
		prepare(gtx)
	}
	if size.X > 0 && size.Y > 0 {
		bounds := image.Rectangle{Max: size}
		camera.SetBounds(bounds, bounds)
		defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, camera.Tag())
	}
	return draw(gtx)
}
