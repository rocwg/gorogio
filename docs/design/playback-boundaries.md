# Playback 适用边界

## 结论

`playback.Player` 只服务于「有限步骤序列 + 可定位时间轴」的回放：算法步骤、寻路轨迹、图最短路展开、生命游戏有限代。

连续模拟不接入 `playback.Player`。`examples/spring` 使用独立时钟与固定步长积分，只复用 `playback.SpeedText` 的倍速文案格式化。

## 对照

| 维度 | 回放式场景（algo/maze/dijkstra/life） | 连续模拟（spring） |
| --- | --- | --- |
| 数据形态 | 预先或按键生成的有限步骤 `[]T` | 固定 120 Hz 步进的状态与受力 |
| 时间推进 | `Player.Tick(now)` 按基础间隔批量执行步骤 | 帧间隔累加器，100ms 上限，可倍速缩放 |
| 总长度 | 有 `Total()`、`Cursor()`、`Done()` | 无固定总步数，只有模拟时间与步数计数 |
| 回看/定位 | 时间轴拖动、单步、重置 | 不支持回看，只能重置初始状态 |
| 输入 | 编辑网格、图或起终点后重建步骤 | 拖拽质点固定并实时影响其余质点，滚轮缩放与平移相机 |
| 重置 | 重建步骤并 `Player.Reset()` | 恢复初始快照并清空时钟累加器 |

## 已复用部分

- `application.Scene` 生命周期
- `scene.Page`、`scene.CanvasArea`、`scene.SyncChrome`、`scene.ToggleTheme`
- `canvas.CameraController` 相机缩放、平移与坐标换算
- `draw` 图元、`primitive.Legend/Caption/Chips`、`style.Theme`
- `playback.SpeedText`（纯展示格式化，不依赖 `Player`）

## 暂不抽取连续模拟公共包

`examples/spring` 内的 `springSimulation`、固定步长时钟与适配视口暂不提升为库 API：当前只有 1 个连续模拟消费者，无法判断哪些部分会被第二个场景复用。先留在示例，等出现第二个连续或实时场景再复盘。

## `scene.Page` 的适配观察

`Page` 的原始槽位仍假设存在回放条与时间轴。spring 将 `Transport` 设为播放/暂停、`Speed` 设为倍速切换、`Actions` 设为重置，`Timeline` 退化为静态说明「连续模拟 · 无固定总步数」。骨架可用，但 `Transport`、`Timeline` 命名偏回放语义；暂不重命名，等交互式状态机场景验证后再定。

## 真实窗口验证发现

- 点击播放/暂停、倍速、重置、明暗切换、滚轮缩放与空白平移均正常；`SendInput` 绝对坐标移动可注入完整拖拽（传统 `mouse_event`/`SetCursorPos` 在按住状态下会被取消）。
- Gio 在指针拖出画布事件区域时会投递 `pointer.Leave`，但按住期间后续 `Drag` 仍会送达。拖拽质点时若把 `Leave` 当取消，会导致拖到画布外就提前松手。`spring` 已改为拖拽质点期间忽略 `Leave`，位置由世界边界夹取；`pointer.Cancel` 仍释放固定。

## 后续验证

下一步候选是「交互式状态机」场景（事件驱动、无固定时间步，例如电梯调度、交通灯或自动售货机），用它验证 `scene.Page` 与输入分发是否仍适配第三种形态，再决定是否抽取新公共层。
