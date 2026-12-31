package canvas

import (
	"image"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
)

// CameraEventKind 描述相机控制器向场景派发的高层动作类型。
type CameraEventKind uint8

const (
	// CameraHover 指针位于画布内，场景可据此更新悬停目标。
	CameraHover CameraEventKind = iota
	// CameraLeave 指针离开画布，或当前手势被取消。
	CameraLeave
	// CameraClick 完成一次未超过拖动阈值的点击。
	CameraClick
)

// CameraEvent 是相机控制器处理原始指针事件后交给场景的动作。
type CameraEvent struct {
	Kind     CameraEventKind
	Position f32.Point
}

// CameraController 封装画布相机的指针交互：
// 滚轮缩放、拖动平移、边界约束，以及悬停、离开与点击的识别。
//
// 控制器嵌入 Camera，可直接用于绘制变换与坐标换算。
type CameraController struct {
	Camera

	drag DragGesture
	tag  struct{}

	viewBounds    image.Rectangle
	contentBounds image.Rectangle
}

// NewCameraController 创建默认相机控制器。
func NewCameraController() CameraController {
	return CameraController{Camera: NewCamera()}
}

// Tag 返回注册画布指针事件区域使用的标签。
func (c *CameraController) Tag() event.Tag {
	return &c.tag
}

// SetBounds 设置视口与内容边界，并立即约束相机。
func (c *CameraController) SetBounds(view, content image.Rectangle) {
	c.viewBounds = view
	c.contentBounds = content
	c.clamp()
}

// Reset 恢复默认缩放与平移，并按当前边界约束。
func (c *CameraController) Reset() {
	c.Camera.Reset()
	c.clamp()
}

func (c *CameraController) clamp() {
	c.Camera.Clamp(c.viewBounds, c.contentBounds)
}

// Update 读取画布指针事件并更新相机，同时把场景关心的动作交给 onEvent。
func (c *CameraController) Update(gtx layout.Context, onEvent func(CameraEvent)) {
	filter := pointer.Filter{
		Target: &c.tag,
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
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		for _, action := range c.HandleEvent(pe) {
			if onEvent != nil {
				onEvent(action)
			}
		}
	}
}

// HandleEvent 处理单个指针事件，返回需要场景响应的动作。
func (c *CameraController) HandleEvent(pe pointer.Event) []CameraEvent {
	switch pe.Kind {
	case pointer.Enter:
		return []CameraEvent{{Kind: CameraHover, Position: pe.Position}}
	case pointer.Move, pointer.Drag:
		if delta, dragging := c.drag.Move(pe.Position); dragging {
			c.Camera.Pan(delta)
			c.clamp()
		}
		return []CameraEvent{{Kind: CameraHover, Position: pe.Position}}
	case pointer.Leave:
		return []CameraEvent{{Kind: CameraLeave}}
	case pointer.Cancel:
		c.drag.Cancel()
		return []CameraEvent{{Kind: CameraLeave}}
	case pointer.Press:
		if pe.Source == pointer.Mouse && pe.Buttons != pointer.ButtonPrimary {
			return nil
		}
		c.drag.Press(pe.Position)
		return nil
	case pointer.Release:
		if c.drag.Release() {
			return []CameraEvent{
				{Kind: CameraClick, Position: pe.Position},
				{Kind: CameraHover, Position: pe.Position},
			}
		}
		return []CameraEvent{{Kind: CameraHover, Position: pe.Position}}
	case pointer.Scroll:
		if factor := WheelZoomFactor(pe.Scroll.Y); factor != 1 {
			c.Camera.ZoomAt(pe.Position, factor)
			c.clamp()
		}
		return []CameraEvent{{Kind: CameraHover, Position: pe.Position}}
	}
	return nil
}
