package scene

import (
	"gioui.org/layout"

	"github.com/rocwg/gorogio/container"
	"github.com/rocwg/gorogio/modifier"
	"github.com/rocwg/gorogio/primitive"
	"github.com/rocwg/gorogio/style"
)

// Page 描述算法演示页的统一骨架。
//
// 页面自上而下为：标题与统计、回放控制条、时间线、状态、提示、
// 可选图例，以及占据剩余空间的画布。
type Page struct {
	Title       string
	Stats       []string
	Transport   layout.Widget
	Speed       layout.Widget
	Actions     layout.Widget
	Timeline    layout.Widget
	Meta        string
	ZoomButton  layout.Widget
	ThemeButton layout.Widget
	Status      string
	Inspect     string
	Legend      layout.Widget
	Canvas      layout.Widget
}

// Layout 按统一骨架排列页面并返回尺寸。
func (p Page) Layout(gtx layout.Context, th *style.Theme) layout.Dimensions {
	return modifier.Padding(
		24,
		func(gtx layout.Context) layout.Dimensions {
			header := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{
					Axis:      layout.Horizontal,
					Alignment: layout.Middle,
				}.Layout(
					gtx,
					container.Expand(primitive.H3(th, p.Title)),
					layout.Rigid(primitive.Chips(th, p.Stats...)),
				)
			})

			controls := layout.Rigid(container.Row(
				container.Options{Alignment: layout.Middle},
				p.Transport,
				container.HorizontalSpace(th.Spacing.Small),
				primitive.VerticalDivider(th),
				container.HorizontalSpace(th.Spacing.Small),
				p.Speed,
				container.HorizontalSpace(th.Spacing.Small),
				primitive.VerticalDivider(th),
				container.HorizontalSpace(th.Spacing.Small),
				p.Actions,
			))

			timeline := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{
					Axis:      layout.Horizontal,
					Alignment: layout.Middle,
				}.Layout(
					gtx,
					container.Expand(p.Timeline),
					layout.Rigid(container.HorizontalSpace(8)),
					layout.Rigid(primitive.Caption(th, p.Meta)),
					layout.Rigid(container.HorizontalSpace(th.Spacing.Small)),
					layout.Rigid(primitive.VerticalDivider(th)),
					layout.Rigid(container.HorizontalSpace(th.Spacing.Small)),
					layout.Rigid(p.ZoomButton),
					layout.Rigid(container.HorizontalSpace(th.Spacing.Small)),
					layout.Rigid(p.ThemeButton),
				)
			})

			children := []layout.FlexChild{
				header,
				layout.Rigid(container.VerticalSpace(8)),
				controls,
				layout.Rigid(container.VerticalSpace(4)),
				timeline,
				layout.Rigid(container.VerticalSpace(4)),
				layout.Rigid(primitive.Body(th, p.Status)),
				layout.Rigid(container.VerticalSpace(4)),
				layout.Rigid(primitive.Caption(th, p.Inspect)),
			}
			if p.Legend != nil {
				children = append(
					children,
					layout.Rigid(container.VerticalSpace(8)),
					layout.Rigid(p.Legend),
					layout.Rigid(container.VerticalSpace(8)),
				)
			} else {
				children = append(children, layout.Rigid(container.VerticalSpace(12)))
			}
			children = append(children, layout.Flexed(1, p.Canvas))

			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		},
	)(gtx)
}
