# Playback 适用边界

## 结论

`playback.Player` 只服务于「有限步骤序列 + 可定位时间轴」的回放：算法步骤、寻路轨迹、图最短路展开、生命游戏有限代。

连续模拟与事件驱动状态机不接入 `playback.Player`：`examples/spring` 使用独立时钟与固定步长积分；`examples/elevator` 由楼层呼叫与开关门事件驱动状态转移，按帧推进移动与门行程，没有固定步骤序列或时间轴。两者共用 `examples/internal/scene` 的有界帧时钟与适配视口，仅使用 `playback.SpeedText` 格式化倍速展示。

第四种「桌面挂件」形态（`examples/stockwidget`）既不使用 `playback.Player`，也不接入 `application`/`scene`，由独立事件循环与 `windowPlatform` 封装平台窗口能力，详见 [桌面挂件适用边界](desktop-widget-boundaries.md)。

## 对照

| 维度 | 回放式场景（algo/maze/dijkstra/life） | 连续模拟（spring） | 状态机（elevator） |
| --- | --- | --- | --- |
| 数据形态 | 预先或按键生成的有限步骤 `[]T` | 固定 120 Hz 步进的状态与受力 | 状态枚举 + 请求队列 + 连续的位置/门开度 |
| 时间推进 | `Player.Tick(now)` 按基础间隔批量执行步骤 | 帧间隔累加器，100ms 上限，可倍速缩放 | 事件触发转移；帧间隔 100ms 上限、1/2/4x 推进移动与门行程，空闲时停止请求重绘 |
| 总长度 | 有 `Total()`、`Cursor()`、`Done()` | 无固定总步数，只有模拟时间与步数计数 | 无固定总步数，只有状态切换与服务次数 |
| 回看/定位 | 时间轴拖动、单步、重置 | 不支持回看，只能重置初始状态 | 不支持回看，只能重置 |
| 输入 | 编辑网格、图或起终点后重建步骤 | 拖拽质点固定并实时影响其余质点，滚轮缩放与平移相机 | 点击楼层按钮呼叫，点击开门/关门按钮；滚轮缩放与平移相机 |
| 重置 | 重建步骤并 `Player.Reset()` | 恢复初始快照并清空时钟累加器 | 清空状态机、请求与悬停 |

## 已复用部分

- `application.Scene` 生命周期
- `scene.Page`、`scene.CanvasArea`、`scene.SyncChrome`、`scene.ToggleTheme`
- `scene.CanvasInput`（电梯场景：点击楼层、悬停高亮、相机缩放/平移直接委托控制器）
- `scene.FrameClock`（100ms 帧间隔上限与 1/2/4x 倍速循环）与 `scene.RequestFrame` 重绘调度
- `scene.Viewport`、`scene.FitViewport`、`scene.Vec2`（世界坐标等比适配居中、世界/内容坐标换算、像素长度与矩形取整）
- `canvas.CameraController` 相机缩放、平移与坐标换算
- `draw` 图元、`primitive.Legend/Caption/Chips`、`style.Theme`
- `playback.SpeedText`（纯展示格式化，不依赖 `Player`）

## 回放示例复用边界

四个回放示例都复用 `application.Scene`、`scene.Page`/`CanvasArea` 页面骨架、`scene.Update`/`RebuildPlayer` 播放辅助、`playback.Player` + `component.PlaybackBar`、`canvas.CameraController` 与主题同步；差异在于领域状态、步骤模型与画布命中方式，因此只共享通用框架，不强行抽取统一的数据模型或场景基类。

| 示例 | 复用内容 | 留在示例内的部分 | 不提升为公共 API 的原因 |
| --- | --- | --- | --- |
| algo | 播放器与回放条、页面骨架、画布输入、`canvas.Viewport` 柱状图适配与命中、相机、主题与缩放同步、交换动画计时 | 排序步骤生成、排序状态回放与统计、交换动画语义、数据规模/算法切换、柱状图配色与数值展示 | 排序步骤结构、比较/交换/就位状态及柱状图命中属于算法可视化领域，只有这一种排序数据模型 |
| maze | 播放器与回放条、页面骨架、画布输入、`canvas.GridViewport`/`FitGrid` 网格适配与命中、相机、图例与主题同步 | BFS 步骤生成与迷宫状态回放、墙体/起点/终点编辑规则、格子脉冲动画、迷宫配色与坐标文案 | 网格编辑语义、BFS 的发现/访问/回溯阶段和碰撞规则是迷宫领域逻辑，与其它网格场景复用的只有通用网格视口 |
| dijkstra | 播放器与回放条、页面骨架、画布输入、相机、图例与主题同步 | 加权图结构、Dijkstra 步骤与松弛/确定状态回放、节点命中与图视口适配、图配色、起点/终点编辑与距离文案 | 加权图与松弛过程没有第二个消费者，图布局、节点命中与距离语义无法直接复用于网格或柱状图 |
| life | 播放器与回放条、页面骨架、画布输入、`canvas.GridViewport`/`FitGrid` 网格适配与命中、相机、图例与主题同步 | 生命游戏演化规则、世代回放与出生/消散统计、格子点击切换与清空/示例重置、配色与代际上限 | 细胞自动机规则与世代差异模型属于生命游戏领域，网格视口和页面骨架已复用，再抽场景基类只会增加约束 |

## 连续模拟与实时场景的抽取边界

`examples/spring` 的 `springSimulation` 与 `examples/elevator` 的 `elevatorMachine` 是示例领域逻辑，留在各自示例。两个非回放场景重复的有界帧时钟、倍速循环、重绘调度与适配视口已抽到 `examples/internal/scene`，暂不提升到公共库：当前只有两个示例消费者；且 `canvas.Viewport`/`canvas.FitViewport` 已被柱状图占用，语义不同，不能直接复用。等出现第三个非回放场景后再评估是否提升到 `anim`/`canvas` 公共 API。

## `scene.Page` 的适配观察

`Page` 的原始槽位仍假设存在回放条与时间轴。spring 将 `Transport` 设为播放/暂停、`Speed` 设为倍速切换、`Actions` 设为重置，`Timeline` 退化为静态说明「连续模拟 · 无固定总步数」。电梯场景进一步把 `Transport` 用作「开门/关门」、`Timeline` 用作「事件驱动 · 无固定时间轴」：三种形态都无需改动 `Page` 骨架。`Transport`、`Timeline` 命名仍偏回放语义，但调用方已把它们当作通用控制槽位；在出现更具体的布局需求前暂不重命名，避免无收益的 API 变更。

## 真实窗口验证发现

- 点击播放/暂停、倍速、重置、明暗切换、滚轮缩放与空白平移均正常；`SendInput` 绝对坐标移动可注入完整拖拽（传统 `mouse_event`/`SetCursorPos` 在按住状态下会被取消）。
- Gio 在指针拖出画布事件区域时会投递 `pointer.Leave`，但按住期间后续 `Drag` 仍会送达。拖拽质点时若把 `Leave` 当取消，会导致拖到画布外就提前松手。`spring` 已改为拖拽质点期间忽略 `Leave`，位置由世界边界夹取；`pointer.Cancel` 仍释放固定。
- 电梯场景真实窗口验证：点击 4F 呼叫后上行至门开，再呼叫 1F 并手动关门后反向到达；倍速切到 2x、明暗切换、重置（保留倍速与主题）、滚轮缩放至 124%、空白拖动平移与缩放重置均符合预期。缩放后楼层按钮命中与画布裁剪正常。

## 状态机场景验证（elevator）

`examples/elevator` 验证了第三种形态：6 层单电梯由请求与开关门事件驱动，不使用 `playback.Player`。

- 状态机核心只维护状态枚举、楼层位置、门开度与请求队列；LOOK 式调度在待机时选最近请求，移动中继续服务前方请求，全部完成后回到待机。
- 画布交互无需像 spring 那样手工仲裁拖拽：楼层按钮只有点击/悬停语义，直接复用 `scene.CanvasInput` 与 `canvas.CameraController`；命中测试逆向经过相机与适配视口变换。
- 暂不抽取状态机公共包：当前只有 1 个状态机消费者，状态转移与调度属于示例领域逻辑，不进入库 API。若后续出现第二个状态机场景，再评估事件/计时辅助是否值得抽取。
