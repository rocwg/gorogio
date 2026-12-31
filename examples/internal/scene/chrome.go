package scene

import (
	"fmt"
	"math"

	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/component"
	"github.com/rocwg/gorogio/style"
)

// ToggleTheme 切换主题的明暗色板。
func ToggleTheme(th *style.Theme) {
	if th != nil {
		th.TogglePalette()
	}
}

// SyncChrome 同步场景外框的主题切换与缩放按钮状态。
func SyncChrome(th *style.Theme, camera *canvas.CameraController, themeButton, zoomButton *component.Button) {
	if th != nil && th.Palette.IsDark() {
		themeButton.SetText("浅色")
	} else {
		themeButton.SetText("深色")
	}
	zoomButton.
		SetText(fmt.Sprintf("缩放 %d%%", int(math.Round(float64(camera.ZoomValue())*100)))).
		SetActive(!camera.IsDefault())
}
