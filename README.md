# gorogio

基于 [Gio](https://gioui.org) 的个人 GUI 工程资产库。

目标：在 Gio 之上逐步积累可复用的布局、组件与画布能力，形成长期可维护的个人 GUI 资产，而不是建设庞大的组件库。

## 仓库结构

```
gorogio/
├─ anim/        # 动画时间、缓动与插值
├─ application/ # 应用与 Scene 生命周期
├─ canvas/      # 画布坐标变换与命中测试
├─ component/   # 有状态、可复用的 UI 组件
├─ container/   # 布局容器（Row / Column / Stack / Flex ...）
├─ draw/        # 基础绘制图元
├─ modifier/    # 外观修饰器（Padding ...）
├─ playback/    # 步骤序列回放控制
├─ primitive/   # 基础视觉元素（Text / Divider / Icon）
├─ style/       # 主题
├─ examples/    # 使用 gorogio 库的示例程序
├─ docs/        # 项目文档
│  ├─ adr/      # 架构决策记录
│  └─ design/   # 架构、设计原则、路线图
├─ notes/       # 学习笔记与资料归档（go/、gio/、logs/、misc/）
└─ labs/        # 可运行的学习实验代码（gio/、go/）
```

`notes/` 和 `labs/` 是学习过程沉淀，不属于库的稳定 API。

## 快速开始

需要 Go 1.27 及以上。

```bash
go run ./examples/hello      # 计数器页面
go run ./examples/forms      # 表单输入
go run ./examples/settings   # 设置页面
go run ./examples/demo       # 容器、修饰器、图元与主题组合
go run ./examples/algo       # 算法可视化（冒泡 / 插入 / 选择排序，时间轴回看）
go run ./examples/maze       # 迷宫寻路可视化（BFS，网格编辑与时间轴回看）
go run ./examples/dijkstra   # 图最短路可视化（Dijkstra，加权图回放与起终点编辑）
go run ./examples/life       # 生命游戏可视化（Conway's Game of Life，有限代回放与格子编辑）
go run ./examples/spring     # 弹簧链连续物理模拟（固定步长积分、拖拽质点、速度切换）
go run ./examples/elevator   # 电梯调度状态机（楼层呼叫、开关门按钮、事件驱动）
```

构建与检查：

```bash
go build ./...
go vet ./...
go test ./...
```

## 文档

- 架构与设计原则：`docs/design/`
- 决策记录：`docs/adr/`
- 索引：`docs/README.md`、`notes/README.md`、`labs/README.md`

## License

[MIT](LICENSE)
