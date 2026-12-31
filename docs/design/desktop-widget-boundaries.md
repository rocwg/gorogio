# 桌面挂件适用边界（stockwidget）

## 结论

`examples/stockwidget` 代表第四种场景形态：桌面挂件。它需要无边框置顶小窗、屏幕定位、圆角区域、原生右键菜单与按交易时段调度的行情刷新，因此不接入 `application.Run`/`application.Scene`，也不套用 `scene.Page` 与 `scene.FrameClock`；生命周期由独立事件循环实现，平台窗口能力由示例内的 `windowPlatform` 接口封装。

桌面挂件形态目前只有 `stockwidget` 一个消费者，窗口外壳与挂件配色暂不提升为公共库包。等出现第二个真实的桌面挂件或监控面板消费者后，再评估提取窗口壳层抽象。

## 场景形态对照

| 维度 | 回放式场景（algo/maze/dijkstra/life） | 连续模拟/状态机（spring/elevator） | 桌面挂件（stockwidget） |
| --- | --- | --- | --- |
| 窗口形态 | 标准装饰窗口 | 标准装饰窗口 | 无边框、置顶、可圆角裁剪、右下角定位 |
| 生命周期入口 | `application.Run` + `application.Scene` | `application.Run` + `application.Scene` | 自定义事件循环 `run` + `windowPlatform` |
| 时间驱动 | `playback.Player` 步骤回放 | `scene.FrameClock` 有界帧步进 | 网络轮询 + 交易时段 `InvalidateCmd` 调度 |
| 绘制范围 | `scene.Page` 完整页面 + 画布 | `scene.Page` 完整页面 + 画布 | 150×140 紧凑挂件，无页面骨架 |
| 平台交互 | 标准窗口事件与指针输入 | 标准窗口事件与指针输入 | HWND 子类化、原生右键菜单、Win32 区域与定位 |
| 主题来源 | `style.Theme` 语义调色板 | `style.Theme` 语义调色板 | 挂件专用固定配色 + `material.Theme` |

## 不接入 `application` 与 `scene` 的取舍

- `application.Run` 只处理 `DestroyEvent`/`FrameEvent`，创建时只设置 `app.Title`；挂件需要 `ViewEvent` 获取 HWND、`ConfigEvent` 感知尺寸、在进入事件循环前设置无边框/置顶/最小最大尺寸，并在尺寸变化时同步平台形状。为单一消费者改写库入口不划算。
- `application.Scene` 要求 `Element(*style.Theme)` 且 `Application.Draw` 先填充主题表面色；挂件需要 `material.Theme` 和 A 股红绿、进度条等行情专用色，`style.Palette` 没有对应语义，强行映射只会增加转换层。
- `scene.Page` 是标题、统计、控制条、图例、画布的整页骨架；挂件只有几行行情文字和进度条，不适用。`scene.FrameClock` 面向模拟帧倍速，挂件则由行情轮询与交易时段驱动，不适用。
- 挂件内的 `update`/`draw` 在职责上对应 `Update`/`Element`，但不为了形式统一伪造 `Scene` 实现。
- 当前只复用 gorogio 的轻量布局与绘制辅助：`draw.FillRect`、`modifier.Padding`、`container.Center`。圆角进度条仍直接使用 Gio 的圆角裁剪，因为 `draw` 包只提供矩形、线段与圆形图元。

## `windowPlatform` 平台外壳

| 方法 | 职责 |
| --- | --- |
| `Configure` | 进入事件循环前设置公共窗口选项；Windows 追加无边框与置顶，其他平台回退系统装饰窗口 |
| `Attach` | 从 `app.ViewEvent` 获取 HWND，初始化窗口定位、窗口过程子类化与后台 worker |
| `ShapeChanged` | 窗口尺寸变化后异步刷新圆角窗口区域 |
| `Close` | 窗口销毁后停止平台后台 worker 并清理全局引用 |

Windows 实现要点：

- `Attach` 在后台 goroutine 中执行定位与初始化，避免 `SetWindowPos`/`SetWindowRgn` 触发的 `WM_WINDOWPOSCHANGED` 等待 Gio 当前帧而同步死锁。
- `WM_NCACTIVATE` 直接返回 1：Gio 保留 `WS_OVERLAPPEDWINDOW` 样式并靠 `WM_NCCALCSIZE` 去掉非客户区，但 `DefWindowProc` 会在失活时按该样式重绘原生标题栏；吞掉激活重绘且不改激活标志即可在失焦后保持无边框观感。
- 整窗 `system.ActionMove` 使右键走标题栏消息，因此拦截 `WM_NCRBUTTONUP`/`WM_CONTEXTMENU`。`TrackPopupMenuEx` 必须在窗口线程内调用（在 Go 后台线程调用会返回参数错误），但 `w.Perform` 不能在窗口线程调用（会等待窗口循环造成死锁）；窗口过程同步弹菜单后，通过 channel 把所选命令交给后台 `menuWorker` 调用 `Perform`。
- `regionWorker` 按窗口实际尺寸与 DPI 创建圆角区域并调用 `SetWindowRgn`；`ShapeChanged` 合并重复通知，worker 按宽高与圆角半径去重。
- 非 Windows 平台回退为标准装饰窗口：只应用公共窗口选项，其余平台方法为空操作。

## 领域与调度边界

- 文件职责：`run.go` 负责窗口事件循环，`widget.go` 负责状态与调度，`view.go` 负责绘制与配色，`quotes.go` 负责腾讯行情 GBK 解析，`trading.go` 负责北京交易时段判断，`platform*.go` 封装平台差异。
- 时间基准：事件循环使用 `FrameEvent.Now` 驱动 `update`/`draw`，并通过 `op.InvalidateCmd{At: nextFrame}` 按需请求下一帧；非交易时段休眠到下一次开市唤醒，空闲时不持续重绘。
- 调度语义：交易时段每秒请求并刷新；午间休市不请求但每秒刷新倒计时；周末与非交易时段按下一工作日 9:15 唤醒；失败时交易时段按 1 秒刷新周期重试，非交易时段按 10 秒重试；请求慢于刷新周期时跳过本轮，结果到达时若已超过刷新点则立即补发下一次请求。
- 生命周期：`stockWidget` 持有可取消的 `context.Context`，`DestroyEvent` 时取消在途行情请求并停止平台 worker。
- 已知边界：周末已按非交易时间处理，但法定节假日没有日历数据，仍会按工作日时间表刷新；窗口仅在 `Attach` 时右下角定位，缩放时不对右下角重新锚定。

## 验证结论

- 单元测试覆盖交易时段/周末判断、下一次唤醒调度、失败重试、慢请求立即补发、请求取消、行情展示颜色与解析，`go test -race ./examples/stockwidget` 通过。
- Windows 真实窗口验证：150×140 无边框置顶窗口位于右下角，客户区与窗口尺寸一致且圆角区域生效；失焦后不出现原生标题栏与边框；调整到 225×210 后圆角区域同步更新；右键菜单最小化与退出均正常，退出码为 0。
