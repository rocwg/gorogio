package component

import (
	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/rocwg/gorogio/style"
)

// Slider
//
// 拖动选择连续值的组件。
type Slider struct {
	float widget.Float

	min float64
	max float64

	onChange func(float64)
}

// 编译期检查
var _ Component = (*Slider)(nil)

// NewSlider 创建范围 [min, max] 的滑块。
func NewSlider(min, max float64) *Slider {
	if max < min {
		min, max = max, min
	}
	return &Slider{min: min, max: max}
}

// OnChange 注册拖动引起的变化回调。
func (s *Slider) OnChange(handler func(float64)) *Slider {
	s.onChange = handler
	return s
}

// Value 返回当前值。
func (s *Slider) Value() float64 {
	return s.min + float64(s.float.Value)*(s.max-s.min)
}

// SetValue 设置当前值，超出范围时夹到边界。
func (s *Slider) SetValue(value float64) {
	if value < s.min {
		value = s.min
	}
	if value > s.max {
		value = s.max
	}
	if s.max <= s.min {
		s.float.Value = 0
		return
	}
	s.float.Value = float32((value - s.min) / (s.max - s.min))
}

// SetRange 调整取值范围，原值会被夹到新范围。
func (s *Slider) SetRange(min, max float64) {
	if max < min {
		min, max = max, min
	}
	value := s.Value()
	s.min, s.max = min, max
	s.SetValue(value)
}

// Update 处理拖动输入；只有拖动引起的修改才触发回调。
func (s *Slider) Update(gtx layout.Context) {
	if !s.float.Update(gtx) {
		return
	}
	if s.onChange != nil {
		s.onChange(s.Value())
	}
}

// Element 构建 UI Element。
func (s *Slider) Element(th *style.Theme) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return material.Slider(th.Material, &s.float).Layout(gtx)
	}
}
