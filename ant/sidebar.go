package ant

import (
	"math"
	"slices"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// SidebarOption 定制 Sidebar。
type SidebarOption func(*sidebarConfig)

type sidebarConfig struct {
	width          float32 // 主题单位数
	collapsed      *ui.Signal[bool]
	collapsedWidth float32 // 主题单位数
}

// SidebarWidth 侧栏宽度（主题单位数，默认 48；随密度缩放）。
func SidebarWidth(units float32) SidebarOption {
	return func(c *sidebarConfig) { c.width = units }
}

const (
	sidebarDefaultWidth          float32 = 48
	sidebarDefaultCollapsedWidth float32 = 20
)

// SidebarCollapsedWidth 折叠态（inlineCollapsed）宽度，主题单位数：默认 20
// （标准密度 80px、紧凑密度 60px），随密度缩放；展开态仍由 SidebarWidth
// 控制（默认 48，即标准密度 192px）。<= 0、NaN 或 Inf 回退默认值 20。
// 折叠宽度应至少容下居中图标（标准密度建议 >= 8 units，约 32px）；过窄时
// 根容器裁切，图标无法完整显示。折叠宽度大于展开宽度时仍按设置值动画。
func SidebarCollapsedWidth(units float32) SidebarOption {
	return func(c *sidebarConfig) { c.collapsedWidth = units }
}

// SidebarInlineCollapsed 以受控信号切换侧栏的 inlineCollapsed 图标栏形态
// （对应 antd Menu inlineCollapsed / Sider collapsed）：false 为展开的完整
// 侧栏，true 为只显示图标（无图标条目显示标签首字）的窄栏。nil 等价展开。
// 信号可在运行时 false ↔ true 切换，宽度、条目内边距、图标尺寸与标签显隐
// 随之平滑过渡；ReduceMotion（Preferences.ReduceMotion）时立即到位。
//
// 这是受控状态：Sidebar 不内建切换按钮，由应用自己的按钮写信号。折叠态
// 保留条目的 RoleMenuItem、Label / AccessNamed、选中、键盘、焦点与点击选中
// 语义；完整文字标签不作为可见文本绘制、不占宽（仅保留条目无障碍名称）。
// 折叠态悬停 /
// 键盘聚焦图标会显示右侧标签 Tooltip（展开态不显示）。可折叠 SidebarSection
// 的标题在折叠态隐藏，其子项展开为无缩进的居中图标项（不受分区开合状态
// 影响，避免子项不可达）；分区自身展开信号与内部状态保留，回到展开态后
// 仍按原状态显示。建议折叠模式为 SidebarItem 配 SidebarIcon / SidebarSVGIcon。
//
//	navCollapsed := ui.NewSignal(false)
//	ant.Sidebar(selected, func() {
//	    ant.SidebarItem("inbox", "收件箱", ant.SidebarIcon(ant.Mail))
//	}, ant.SidebarInlineCollapsed(navCollapsed))
func SidebarInlineCollapsed(collapsed *ui.Signal[bool]) SidebarOption {
	return func(c *sidebarConfig) { c.collapsed = collapsed }
}

// sidebarCollapsedWidthOrDefault 让 SidebarCollapsedWidth 的无效输入回到默认值。
func sidebarCollapsedWidthOrDefault(units float32) float32 {
	if units <= 0 || math.IsNaN(float64(units)) || math.IsInf(float64(units), 0) {
		return sidebarDefaultCollapsedWidth
	}
	return units
}

// sidebarMix 在展开与折叠的两个度量之间按折叠进度 p（0..1）取值；两端直接
// 返回目标值，保证停稳后的几何与旧默认展开/目标折叠宽度逐像素一致。
func sidebarMix(expanded, collapsed, p float32) float32 {
	switch {
	case p <= 0:
		return expanded
	case p >= 1:
		return collapsed
	}
	return expanded + (collapsed-expanded)*p
}

// sidebarSel 栈：Sidebar 构建期间记录当前 selected 信号，SidebarItem 据此
// 实现 antd 选中态（选中项由 s.When 跟随信号，无需每帧重建）。MyGo 的
// Sidebar 未选中焦点时用灰色底（AppKit 惯例），与 antd Menu 的 item-selected
// （主色浅底 + 主色文字）不符，这里在包装层覆盖。
var sidebarSel struct {
	mu       sync.Mutex
	selected []*ui.Signal[string]
}

func sidebarSelPush(selected *ui.Signal[string]) {
	sidebarSel.mu.Lock()
	sidebarSel.selected = append(sidebarSel.selected, selected)
	sidebarSel.mu.Unlock()
}

func sidebarSelPop() {
	sidebarSel.mu.Lock()
	sidebarSel.selected = sidebarSel.selected[:len(sidebarSel.selected)-1]
	sidebarSel.mu.Unlock()
}

// Sidebar 侧栏导航（antd Menu inline / Layout.Sider）：分区 + 条目 + 选中态，
// 条目 40px 高、圆角 8、内边距 16，选中项 colorPrimaryBg 浅底 + 主色文字，
// 悬停 colorBgTextHover；分区标题 14px、45% 文字色；右缘 1px colorSplit：
//
//	chosen := ui.NewSignal("inbox")
//	ant.Sidebar(chosen, func() {
//	    ant.SidebarSection("收件箱", func() {
//	        ant.SidebarItem("inbox", "收件箱")
//	        ant.SidebarItem("sent", "已发送")
//	    })
//	})
//
// 选中信号与分区缩进深度会跨 ant.Sub 以及 ui.Show / ui.Dynamic 延迟构建的
// 子树继承。直接用 ui.Themed 换主题（不经 ant.Sub）会切断这份主题作用域：
// 同步子项仍由内部栈兜底，但之后延迟重建的条目会读不到侧栏上下文。需要
// 局部主题时请用 ant.Sub。
//
// 键盘：整组 RoleMenu 只占一个 Tab 停靠点，其余可见菜单项（SidebarItem 与
// 可折叠分区标题）仍可由方向键/读屏浏览。初始停靠项优先 selected 对应的
// 可见条目，否则首个可见可聚焦项；↑/↓ 在可见项间循环、Home/End 到首尾，
// 只移焦点不改选中；←/→ 只在可折叠标题上收起/展开（不移焦点、不改选中），
// Enter/Space 仍经 ButtonBase 点击路径激活一次。程序写 selected 时只把下一次
// Tab 入口更新到选中项（不可见则首个可见项），不会调用 Focus 把焦点从当前
// 项移走；指针悬停同样只更新停靠点而不聚焦、不改选中。
func Sidebar(selected *ui.Signal[string], fn func(), opts ...SidebarOption) ui.Element {
	c := ui.Current()
	cfg := &sidebarConfig{width: sidebarDefaultWidth, collapsedWidth: sidebarDefaultCollapsedWidth}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	collapsedWidth := sidebarCollapsedWidthOrDefault(cfg.collapsedWidth)
	collapsed := cfg.collapsed
	t := ui.Untrack(c.Theme)
	// 折叠进度：0 展开、1 折叠。antd Menu inlineCollapsed 的 padding 是
	// 300ms+0.1s easeInOut、标签 opacity 300ms、图标 font-size 200ms
	// easeOut，Sider 宽度 200ms；本组件把它们统一成一条 300ms motionEaseInOut
	// 的 ui.Animated，同步驱动根宽、条目内边距 / 间距 / 图标字号，避免不同
	// 属性错拍时文字溢出。ReduceMotion 时 Animated 自动直达目标；未配置
	// 信号时不建 Animated，旧默认路径保持原样。
	var collapse *ui.Animated
	if collapsed != nil {
		start := float32(0)
		if collapsed.Peek() {
			start = 1
		}
		collapse = ui.NewAnimated(start, internal.MotionSlow())
		last := collapsed.Peek()
		ui.Watch(collapsed.Get, func(on, _ bool) {
			if on == last {
				return
			}
			last = on
			if on {
				collapse.Set(1)
			} else {
				collapse.Set(0)
			}
		})
	}
	nav := newSidebarNavState(selected)
	sidebarSelPush(selected)
	defer sidebarSelPop()
	sidebarDepthPushState(sidebarBuildState{
		collapsed: collapsed, collapsedWidth: collapsedWidth, collapse: collapse, nav: nav,
	})
	defer sidebarDepthPop()
	// 侧栏选中信号与嵌套深度随局部主题作用域传下去：ui.Show / ui.Dynamic
	// 延迟构建的 SidebarItem / SidebarSection 仍能找回所在侧栏。
	scope := childScopeTheme(t, func(sc *buildScope) {
		sc.side = &sidebarScope{
			selected: selected, collapsed: collapsed,
			collapsedWidth: collapsedWidth, collapse: collapse, nav: nav,
		}
	})
	col := scopeThemed(scope).Style(
		s.Height(s.Fill),
		s.NoShrink(true),
		s.Width(t.Space(cfg.width)),
		s.Padding(t.Space(1), 0, t.Space(1), 0),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(internal.SplitColor(t)),
		s.Background(s.Transparent),
	).Role(ui.RoleMenu).Orientation(ui.Vertical).FocusGroup(ui.Vertical)
	if collapsed != nil {
		col.Style(
			// 根宽随折叠进度在既有展开宽度与折叠宽度之间过渡。
			s.Width(func() float32 {
				return sidebarMix(t.Space(cfg.width), t.Space(collapsedWidth), collapse.Get())
			}),
			// 折叠或过渡期间裁切条目，避免文字在窄栏外溢出；停稳后的展开
			// 态恢复默认 Overflow，旧默认像素不变。
			s.When(func() bool { return collapsed.Get() || !collapse.Settled() },
				s.Of(s.Overflow(s.Clip))),
		)
	}
	col.Children(fn)
	// 初始 active 优先 selected 对应的可见条目，否则首个可见可聚焦项。
	nav.selectionChanged()
	if collapsed != nil {
		ui.Watch(collapsed.Get, func(_, _ bool) { nav.reconcile() })
	}
	ui.Watch(selected.Get, func(next, prev string) {
		if next != prev {
			nav.selectionChanged()
		}
	})
	return col
}

// sidebarIndent 描述条目缩进：nest 是可折叠 SubMenu 层数（antd inline menu
// 每层缩进 24px，顶层 16px → 40/64/…）；group 为真表示位于不可折叠 ItemGroup
// 内（antd item-group-list 固定 padding-inline: 28px 16px）。
type sidebarIndent struct {
	nest  int
	group bool
}

// sidebarScope 是通过局部主题作用域继承的侧栏上下文：当前侧栏的选中信号与
// 条目所在的分区缩进状态。
type sidebarScope struct {
	selected       *ui.Signal[string]
	indent         sidebarIndent
	collapsed      *ui.Signal[bool]
	collapsedWidth float32
	collapse       *ui.Animated
	nav            *sidebarNavState
	shown          func() bool
}

// sidebarBuildState 是构建期栈（同步子树）记录的侧栏上下文：缩进 + 折叠状态。
type sidebarBuildState struct {
	indent         sidebarIndent
	collapsed      *ui.Signal[bool]
	collapsedWidth float32
	collapse       *ui.Animated
	nav            *sidebarNavState
	shown          func() bool
}

// sidebarDepth 栈：SidebarSection 构建期间记录缩进状态，条目据此缩进。它是同步构建期间的
// 后备路径；ui.Show / ui.Dynamic 延迟重建走 buildScope 的 side。
var sidebarDepth struct {
	mu     sync.Mutex
	levels []sidebarBuildState
}

func sidebarDepthPushState(st sidebarBuildState) {
	sidebarDepth.mu.Lock()
	sidebarDepth.levels = append(sidebarDepth.levels, st)
	sidebarDepth.mu.Unlock()
}

func sidebarDepthPop() {
	sidebarDepth.mu.Lock()
	sidebarDepth.levels = sidebarDepth.levels[:len(sidebarDepth.levels)-1]
	sidebarDepth.mu.Unlock()
}

func sidebarDepthCurrentState() sidebarBuildState {
	sidebarDepth.mu.Lock()
	defer sidebarDepth.mu.Unlock()
	if n := len(sidebarDepth.levels); n > 0 {
		return sidebarDepth.levels[n-1]
	}
	return sidebarBuildState{}
}

// sidebarDepthCurrent 保留原有 int 形态（nest 层数），供既有测试与调用方使用。
func sidebarDepthCurrent() int {
	return sidebarDepthCurrentState().indent.nest
}

// sidebarNavEntry 是一个参与菜单式 roving focus 的条目：SidebarItem，或
// 可折叠 SidebarSection 的标题按钮。shown 与 MyGo FocusGroup 看到的一致
// （隐藏/收起的子项不参与）；itemID 为 SidebarItem 的选中 id，标题为空。
type sidebarNavEntry struct {
	el     ui.Element
	itemID string
	shown  func() bool
}

func (e *sidebarNavEntry) visible() bool {
	if e == nil || !e.el.Valid() {
		return false
	}
	return e.shown == nil || e.shown()
}

// sidebarNavState 是单个 Sidebar 的 roving tabindex 状态：active 是唯一
// TabStop(true) 的条目。每个 Sidebar 持有自己的实例，经主题继承的
// buildScope 传下去（延迟重建的条目仍登记回同一侧栏），不跨实例共享。
type sidebarNavState struct {
	selected *ui.Signal[string]
	entries  []*sidebarNavEntry
	active   *sidebarNavEntry
	// preferSelected 为真时，一旦 selected 对应的可见条目出现，就把它作为
	// active（不抢焦点）。用户聚焦/悬停条目会取消这个待定偏好。
	preferSelected bool
}

func newSidebarNavState(selected *ui.Signal[string]) *sidebarNavState {
	return &sidebarNavState{selected: selected, preferSelected: true}
}

// add 登记条目并暂设 TabStop(false)；随后 reconcile 选出唯一 active。
func (n *sidebarNavState) add(el ui.Element, itemID string, shown func() bool) *sidebarNavEntry {
	if el.Valid() {
		el.TabStop(false)
	}
	ent := &sidebarNavEntry{el: el, itemID: itemID, shown: shown}
	n.entries = append(n.entries, ent)
	n.reconcile()
	return ent
}

// remove 注销被移除/重建的条目；若它正是 active，则按优先顺序另选停靠点。
func (n *sidebarNavState) remove(ent *sidebarNavEntry) {
	if ent == nil {
		return
	}
	i := slices.Index(n.entries, ent)
	if i < 0 {
		return
	}
	n.entries = slices.Delete(n.entries, i, i+1)
	if n.active == ent {
		n.active = nil
	}
	n.reconcile()
}

// visibleEntries 返回当前可聚焦的可见条目。通常按构建（DOM）顺序；布局完成
// 后若全部有几何，则按纵向视觉顺序（处理 ui.Dynamic 在中间槽位重建的情形）。
func (n *sidebarNavState) visibleEntries() []*sidebarNavEntry {
	visible := make([]*sidebarNavEntry, 0, len(n.entries))
	boxes := make(map[*sidebarNavEntry]ui.Rect, len(n.entries))
	boxed := true
	for _, ent := range n.entries {
		if !ent.visible() {
			continue
		}
		visible = append(visible, ent)
		r := ent.el.Bounds()
		boxes[ent] = r
		if r.W <= 0 || r.H <= 0 {
			boxed = false
		}
	}
	if boxed && len(visible) > 1 {
		slices.SortStableFunc(visible, func(a, b *sidebarNavEntry) int {
			ra, rb := boxes[a], boxes[b]
			switch {
			case ra.Y < rb.Y:
				return -1
			case ra.Y > rb.Y:
				return 1
			case ra.X < rb.X:
				return -1
			case ra.X > rb.X:
				return 1
			}
			return 0
		})
	}
	return visible
}

func (n *sidebarNavState) selectedEntry(visible []*sidebarNavEntry) *sidebarNavEntry {
	if n.selected == nil {
		return nil
	}
	want := n.selected.Peek()
	for _, ent := range visible {
		if ent.itemID == want {
			return ent
		}
	}
	return nil
}

// setActive 把唯一 TabStop 移到 next（nil 表示整组无可 Tab 目标）。它只改
// 焦点停靠点，不调用 Focus；当前焦点（若在别的条目上）保持不动。
func (n *sidebarNavState) setActive(next *sidebarNavEntry) {
	if n.active == next {
		return
	}
	if old := n.active; old != nil && old.el.Valid() {
		old.el.TabStop(false)
	}
	n.active = next
	if next != nil && next.el.Valid() {
		next.el.TabStop(true)
	}
}

// reconcile 让 active 始终是可见条目；优先保留仍可见的 active，其次回退到
// selected 对应条目，再次取首个可见可聚焦项；没有可见项时整组不占 Tab。
func (n *sidebarNavState) reconcile() {
	visible := n.visibleEntries()
	if n.preferSelected {
		if ent := n.selectedEntry(visible); ent != nil {
			n.preferSelected = false
			n.setActive(ent)
			return
		}
	}
	if n.active != nil && slices.Contains(visible, n.active) {
		return
	}
	if ent := n.selectedEntry(visible); ent != nil {
		n.preferSelected = false
		n.setActive(ent)
		return
	}
	n.preferSelected = true
	if len(visible) > 0 {
		n.setActive(visible[0])
	} else {
		n.setActive(nil)
	}
}

// selectionChanged 在 selected 信号变化（或初始构建完成）时调用：让下一次
// Tab 入口落在可见选中项，否则首项；不调用 Focus。若 selected 暂不可见，
// 保留待定偏好，等它出现（且用户尚未另行聚焦/悬停）再接管停靠点。
func (n *sidebarNavState) selectionChanged() {
	visible := n.visibleEntries()
	n.preferSelected = true
	if ent := n.selectedEntry(visible); ent != nil {
		n.preferSelected = false
		n.setActive(ent)
		return
	}
	if len(visible) > 0 {
		n.setActive(visible[0])
	} else {
		n.setActive(nil)
	}
}

// focused 在条目取得键盘焦点（点击、Tab、辅助技术、FocusGroup 方向键）时
// 更新 active；用户意图优先，取消 selected 的待定偏好。不改变选中信号。
func (n *sidebarNavState) focused(ent *sidebarNavEntry) {
	if ent == nil || !ent.visible() {
		return
	}
	n.preferSelected = false
	n.setActive(ent)
}

// hovered 对齐 rc-menu 的 activeKey：指针悬停只更新 active/停靠点，不聚焦、
// 不改变选中，也不触发点击。移出后保留最后悬停项（roving 必须始终有停靠点）。
func (n *sidebarNavState) hovered(ent *sidebarNavEntry) {
	if ent == nil || !ent.visible() {
		return
	}
	n.preferSelected = false
	n.setActive(ent)
}

// SidebarItemOption 定制 SidebarItem。
type SidebarItemOption func(*sidebarItemConfig)

type sidebarItemConfig struct{ icon *ui.SVG }

// SidebarIcon 条目左侧图标（14px，与文字间隔 10px）：name 为包内图标常量
// （Home / Setting / IconCalendar …，与 TabItem.Icon / StepItem.Icon 同一约定）。
func SidebarIcon(name string) SidebarItemOption {
	return func(c *sidebarItemConfig) {
		svg, _ := parseSVG(name)
		c.icon = svg
	}
}

// SidebarSVGIcon 用自定义 SVG 作条目图标（接收 *ui.SVG）；内置图标请用
// SidebarIcon。
func SidebarSVGIcon(svg *ui.SVG) SidebarItemOption {
	return func(c *sidebarItemConfig) { c.icon = svg }
}

// SidebarItem 侧栏条目，图标经 SidebarIcon 设置（对齐原生 SidebarItem 的
// 可选图标）。选中态对齐 antd Menu：colorPrimaryBg 浅底 + 主色文字；
// 悬停 colorBgTextHover。id 是写回 Sidebar 的选中值，留空时用 label（与
// AnchorItem.ID / TransferItem.Key / TreeNode.Key 同一约定）：
//
//	ant.SidebarItem("inbox", "收件箱")
//	ant.SidebarItem("", "已发送") // 等价于 id = "已发送"
func SidebarItem(id, label string, opts ...SidebarItemOption) ui.Element {
	if id == "" {
		id = label
	}
	cfg := &sidebarItemConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	return sidebarItem(id, label, cfg.icon)
}

// sidebarItem 自绘 antd Menu 条目：40px 高、左右各 4px 外边距、圆角 8、内边距 16；
// 不可折叠 ItemGroup 内为 antd 的 28px/16px；可折叠 SubMenu 内按层级每层 +24px
// （40/64/…，右 16）。点击写回 selected 信号；选中态由 s.When 跟随信号。
func sidebarItem(id, label string, svg *ui.SVG) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	sel := sidebarSelPtr()
	st := sidebarDepthCurrentState()
	indent := st.indent
	nav, shown := st.nav, st.shown
	if sc := buildScopeOf(t); sc != nil && sc.side != nil {
		// 优先读随主题继承的侧栏上下文（延迟重建的条目也成立）。
		sel = sc.side.selected
		indent = sc.side.indent
		st.collapsed, st.collapsedWidth, st.collapse = sc.side.collapsed, sc.side.collapsedWidth, sc.side.collapse
		if sc.side.nav != nil {
			nav = sc.side.nav
		}
		shown = sc.side.shown
	}
	padStart, padEnd := t.Space(4), t.Space(4)
	switch {
	case indent.group:
		// antd `.ant-menu-item-group-list .ant-menu-item`：
		// padding-inline: 2em 16px（2em = 28px）。
		padStart, padEnd = internal.Rem(t, 2), t.Space(4)
	case indent.nest > 0:
		// antd inline SubMenu：顶层 16px + 每层 inlineIndent 24px。
		padStart = t.Space(4 + float32(indent.nest)*6)
	}
	gap := internal.Rem(t, 0.71)
	iconSize := t.FontSize
	chosen := func() bool {
		return sel != nil && sel.Get() == id
	}
	// 不用 FillWidth：它按父容器全宽解析、Margin 约束不住，选中 / 悬停底色会
	// 越过右缘 4px 盖住分割线；Sidebar 的条目都在 Column 里，交叉轴默认拉伸，
	// 宽度自然是「列宽 − 左右外边距」（antd 条目 width: calc(100% - 8px)）。
	base := []s.Attr{
		s.Height(internal.ControlHeight(t, Large)),
		s.Margin(0, t.Space(1)),
		s.Radius(internal.ControlRadius(t, Large)),
		s.Justify(s.Start),
		s.Align(s.Center),
		s.TextColor(s.Palette.Text),
		// antd 6.7.2 menu item / submenu-title：border-color、background-color、
		// 文字/图标 color 都是 300ms CSS ease（未写 timing-function）。
		ui.Animate(&ui.Transition{Animation: menuColorMotion, Colors: true}),
		s.Hover(s.Background(internal.FillSecondary(t))),
		// 选中项：主色浅底 + 主色文字；悬停时保持选中底色（v1: chosen 优先）。
		s.When(chosen, s.Of(
			s.Background(SelectionBg(t)),
			s.TextColor(s.Palette.Accent),
			s.Hover(s.Background(SelectionBg(t)), s.TextColor(s.Palette.Accent)),
		)),
	}
	hasCollapse := st.collapsed != nil && st.collapse != nil
	// 折叠目标：图标在栏内居中。antd `.ant-menu-inline-collapsed` 条目
	// paddingInline = calc(50% - collapsedIconSize/2 - itemMarginInline)，
	// 即图标中心对齐根容器中心；条目左右仍各留 4 主题单位外边距。
	iconCollapsed := internal.ControlFont(t, Large)
	padCollapsed := t.Space(st.collapsedWidth)/2 - iconCollapsed/2 - t.Space(1)
	if padCollapsed < 0 {
		padCollapsed = 0
	}
	if hasCollapse {
		progress := st.collapse
		base = append(base,
			s.Padding(func() s.Edges {
				p := progress.Get()
				return s.Pad(0,
					sidebarMix(padEnd, padCollapsed, p),
					0,
					sidebarMix(padStart, padCollapsed, p))
			}),
			// antd 折叠态图标与文字间距为 0；展开态仍为 Rem(0.71)≈10px。
			s.Gap(func() float32 { return sidebarMix(gap, 0, progress.Get()) }),
		)
	} else {
		base = append(base, s.Padding(0, padEnd, 0, padStart), s.Gap(gap))
	}
	el := ui.ButtonBase().Style(base...).Label(label).Role(ui.RoleMenuItem).AccessSelected(chosen)
	el.Children(func() {
		if svg != nil {
			icon := ui.Icon(svg)
			if hasCollapse {
				// antd 折叠图标为 collapsedIconSize = fontSizeLG（16px@标准）。
				progress := st.collapse
				icon.Style(
					s.Width(func() float32 { return sidebarMix(iconSize, iconCollapsed, progress.Get()) }),
					s.Height(func() float32 { return sidebarMix(iconSize, iconCollapsed, progress.Get()) }),
				)
			} else {
				icon.Style(s.Width(t.FontSize), s.Height(t.FontSize))
			}
		} else if hasCollapse {
			// antd Menu 折叠态无图标条目用首字占位（inline-collapsed-noicon，
			// fontSizeLG 居中）；这里同样显示标签首字，标签完整文字不再绘制。
			ui.Text(sidebarFirstRune(label)).Style(
				s.FontSize(iconCollapsed),
				s.Width(s.Fill),
				s.TextAlign(s.Center),
			).Hidden(func() bool { return !st.collapsed.Get() })
		}
		text := ui.Text(label).Style(s.FontSize(t.FontSize), s.SingleLine(true))
		if hasCollapse {
			// 标签视觉隐藏且不占宽；无障碍名称仍由 el.Label + RoleMenuItem 提供。
			// 展开时恢复显示（标签节点始终挂载，不重建子树）。
			text.Hidden(func() bool { return st.collapsed.Get() })
		}
	})
	if hasCollapse {
		sidebarCollapsedTooltip(el, t, label, func() bool { return st.collapsed.Get() })
	}
	el.OnClick(func() {
		if sel != nil && sel.Peek() != id {
			sel.Set(id)
		}
	})
	if nav != nil {
		var ent *sidebarNavEntry
		el.OnFocus(func(on bool) {
			if on {
				nav.focused(ent)
			}
		})
		el.OnHover(func(in bool) {
			if in {
				nav.hovered(ent)
			}
		})
		ent = nav.add(el, id, shown)
		ui.OnCleanup(func() { nav.remove(ent) })
	}
	return el
}

// sidebarFirstRune 返回标签的首个 Unicode 字符（antd inline-collapsed-noicon
// 取 title.charAt(0)；按 rune 取避免把多字节字符截成乱码）。
func sidebarFirstRune(label string) string {
	for _, r := range label {
		return string(r)
	}
	return ""
}

// sidebarCollapsedTooltip 给折叠态条目挂上 antd Menu 一样的右侧标签提示
// （展开态 TooltipBase 文本为空，不显示、不占层）。复用 MyGo TooltipBase：
// 悬停 100ms（主题 TooltipDelay）或键盘聚焦显示，Esc/离开自动隐藏；气泡
// 外观与 ant.Tooltip 一致（反色底 + 反色字 + 圆角楔形箭头），方向 right。
// 仅在配置 SidebarInlineCollapsed 时调用，未配置的旧默认路径不建提示。
func sidebarCollapsedTooltip(anchor ui.Element, t *ui.Theme, label string, collapsed func() bool) {
	anchor = anchor.TooltipPlacement(ui.Placement{Side: ui.SideRight, Align: s.Center, Offset: 6})
	ui.TooltipBase(anchor, func() string {
		if collapsed() {
			return label
		}
		return ""
	}, func(tip ui.Element) {
		bg := internal.InverseFill(t)
		fg := internal.InverseText(t)
		tip.Style(
			s.Padding(t.Space(1.5), t.Space(2)),
			s.Radius(t.Radius),
			s.Background(bg),
			s.MinWidth(t.Space(7)),
			s.MinHeight(t.Space(8)),
			ui.Animate(&ui.Transition{Animation: internal.MotionZoomFastIn(), ExitEase: internal.EaseInOutCirc, Pose: true, Opacity: true}),
			s.Enter(s.Opacity(0), s.Pose(s.Transform{Scale: 0.8})),
			s.Exit(s.Opacity(0), s.Pose(s.Transform{Scale: 0.8})),
		)
		tip.DrawOver(func(p *ui.Painter, r ui.Rect) { drawPanelArrow(p, tip, anchor, r, bg) })
		tip.Children(func() {
			ui.Text(label).Style(s.TextColor(fg), s.FontSize(t.FontSize), s.LineHeight(1.5715))
		})
	})
}

// sidebarSelPtr 返回当前构建中侧栏的 selected 信号。
func sidebarSelPtr() *ui.Signal[string] {
	sidebarSel.mu.Lock()
	defer sidebarSel.mu.Unlock()
	if n := len(sidebarSel.selected); n > 0 {
		return sidebarSel.selected[n-1]
	}
	return nil
}

// SidebarSectionOption 定制 SidebarSection：默认是不可折叠的分组标题，用
// 选项把它变成可折叠分区（antd SubMenu）。
type SidebarSectionOption func(*sidebarSectionConfig)

type sidebarSectionConfig struct {
	// open 非 nil：可折叠分区，展开状态由调用方的信号持有（受控）。
	open *ui.Signal[bool]
	// collapsible：可折叠分区，展开状态由控件内 ui.NewSignal 保存（初始收起）。
	collapsible bool
}

// SidebarSectionOpen 可折叠分区，展开状态由调用方持有（受控，*ui.Signal[bool]）：
// 程序修改信号即可展开 / 收起。
func SidebarSectionOpen(open *ui.Signal[bool]) SidebarSectionOption {
	return func(c *sidebarSectionConfig) { c.open = open }
}

// SidebarSectionCollapsible 可折叠分区，展开状态由控件内 ui.NewSignal 保存
// （初始收起），调用方无需为它声明状态。
func SidebarSectionCollapsible() SidebarSectionOption {
	return func(c *sidebarSectionConfig) { c.collapsible = true }
}

// SidebarSection 侧栏分区（antd Menu.ItemGroup）：默认是不可折叠的分组标题，
// 14px、45% 文字色、始终展开。可折叠分区（antd SubMenu 标题）用
// SidebarSectionCollapsible（状态由控件保存）或 SidebarSectionOpen（受控信号）
// 开启：标题取 colorText、点击折叠。内边距 8px 16px：
//
//	ant.SidebarSection("邮件", func() {
//	    ant.SidebarItem("inbox", "收件箱")
//	})
//	ant.SidebarSection("导航", func() { ... }, ant.SidebarSectionCollapsible())
//	ant.SidebarSection("导航", func() { ... }, ant.SidebarSectionOpen(navOpen))
//
// 在 SidebarInlineCollapsed 的折叠态下，分区标题（含可折叠分区的箭头）整体
// 隐藏、不占位也不读屏；子项取消分区缩进，一律作为栏内居中的图标项显示。
// 可折叠分区在折叠态强制显示其子项（不受当前开合信号影响，避免图标栏里的
// 条目不可达），但不会改写 open 信号或非受控展开状态；回到展开态后仍按原
// 开合状态显示 / 动画。折叠态不提供子菜单 hover 弹出。
func SidebarSection(title string, fn func(), opts ...SidebarSectionOption) ui.Element {
	c := ui.Current()
	cfg := &sidebarSectionConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	st := sidebarDepthCurrentState()
	baseIndent, baseSel := st.indent, sidebarSelPtr()
	baseCollapsed, baseUnits, baseProgress := st.collapsed, st.collapsedWidth, st.collapse
	baseNav, baseShown := st.nav, st.shown
	// 可折叠分区是 antd SubMenu：子项每层 +24px（40/64/…）；不可折叠分区是
	// antd ItemGroup：子项固定 28px 起、右 16。两者不能共用同一 depth。
	childIndent := sidebarIndent{group: true}
	if cfg.open != nil || cfg.collapsible {
		childIndent = sidebarIndent{nest: baseIndent.nest + 1}
	}
	scope := childScopeTheme(t, func(sc *buildScope) {
		if sc.side != nil {
			baseIndent, baseSel = sc.side.indent, sc.side.selected
			baseCollapsed, baseUnits, baseProgress = sc.side.collapsed, sc.side.collapsedWidth, sc.side.collapse
			baseNav, baseShown = sc.side.nav, sc.side.shown
			if cfg.open != nil || cfg.collapsible {
				childIndent = sidebarIndent{nest: baseIndent.nest + 1}
			}
		}
		sc.side = &sidebarScope{
			selected: baseSel, indent: childIndent,
			collapsed: baseCollapsed, collapsedWidth: baseUnits, collapse: baseProgress,
			nav: baseNav, shown: baseShown,
		}
	})
	collapsed := baseCollapsed
	childState := sidebarBuildState{
		indent: childIndent, collapsed: baseCollapsed,
		collapsedWidth: baseUnits, collapse: baseProgress,
		nav: baseNav, shown: baseShown,
	}
	col := scopeThemed(scope).Style(s.Width(s.Fill), s.Background(s.Transparent)).Role(ui.RoleGroup)
	col.Children(func() {
		open := cfg.open
		if open == nil && cfg.collapsible {
			// 非受控的可折叠分区：展开状态存在组件内创建的信号里。
			open = ui.NewSignal(false)
		}
		if open == nil {
			head := ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(4)), s.Align(s.Center))
			if collapsed != nil {
				// 折叠态隐藏分区标题文字（不占位、不读屏重复），只保留居中条目。
				head = head.Hidden(func() bool { return collapsed.Get() })
			}
			head.Children(func() {
				ui.Text(title).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(t.FontSize), s.LineHeight(bodyLineHeight), s.SingleLine(true))
			})
			sidebarDepthPushState(childState)
			defer sidebarDepthPop()
			fn()
			return
		}
		isOpen := func() bool { return open.Get() }
		// antd SubMenu arrow 的伪元素 transform 是 300ms motionEaseInOut，
		// 两条笔画从 ∨ 合拢成横线再张成 ∧（视觉等价于 ScaleY 1→-1），不是
		// 平面旋转。保留现有 Up/Down 终态像素；切换时把 ScaleY 跳到当前
		// 朝向的镜像（-当前值）再回到1，展开/收起沿同一条纵向曲线翻转。
		arrowFlip := ui.NewAnimated(1, internal.MotionSlow())
		lastOpen := open.Peek()
		ui.Watch(open.Get, func(on, _ bool) {
			if on == lastOpen {
				return
			}
			arrowFlip.Jump(-arrowFlip.Peek())
			lastOpen = on
			arrowFlip.Set(1)
		})
		head := ui.ButtonBase().Style(
			s.Width(s.Fill),
			s.Height(internal.ControlHeight(t, Large)),
			s.Margin(0, t.Space(1)),
			s.Padding(0, t.Space(4)),
			s.Radius(internal.ControlRadius(t, Large)),
			s.Justify(s.SpaceBetween),
			// antd SubMenu 标题与 Menu item 同用 300ms CSS ease 颜色过渡。
			ui.Animate(&ui.Transition{Animation: menuColorMotion, Colors: true}),
			s.Hover(s.Background(internal.FillSecondary(t))),
		).Label(title).Role(ui.RoleMenuItem).Expanded(isOpen)
		if collapsed != nil {
			head = head.Hidden(func() bool { return collapsed.Get() })
		}
		head.Children(func() {
			// 可折叠分区标题（antd SubMenu 标题）取 colorText；仅不可折叠分组才是灰色。
			ui.Text(title).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize), s.SingleLine(true))
			// 箭头随展开信号切换：收起 ▾、展开 ▴；切换过程由 arrowFlip 翻转。
			ui.Box().Style(
				s.Width(t.Space(3)), s.Height(t.Space(3)),
				s.ScaleY(func() float32 { return arrowFlip.Get() }),
			).Children(func() {
				ui.Show(isOpen,
					func() { Icon(Up, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t))) },
					func() { Icon(Down, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t))) },
				)
			})
		})
		head.OnClick(func() {
			open.Set(!open.Peek())
		})
		// rc-menu 1.6.2 的 inline 模式只把 Up/Down 映射为兄弟项、Home/End
		// 到首尾，Enter 切换 SubMenu，Left/Right 不处理。这里按 WAI-ARIA
		// 菜单惯例给可折叠标题补上 Left/Right 开合：只改展开状态，不移动
		// 焦点、不改 selected，也不调用 OnClick（不会多触发一次激活）。
		head.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyLeft:
				if open.Peek() {
					open.Set(false)
					return true
				}
			case ui.KeyRight:
				if !open.Peek() {
					open.Set(true)
					return true
				}
			}
			return false
		})
		headShown := func() bool {
			return (baseShown == nil || baseShown()) && (collapsed == nil || !collapsed.Get())
		}
		if baseNav != nil {
			var ent *sidebarNavEntry
			head.OnFocus(func(on bool) {
				if on {
					baseNav.focused(ent)
				}
			})
			head.OnHover(func(in bool) {
				if in {
					baseNav.hovered(ent)
				}
			})
			ent = baseNav.add(head, "", headShown)
			ui.OnCleanup(func() { baseNav.remove(ent) })
		}
		// 子项在构建期一次性建好（嵌套分区的缩进依赖构建期深度栈），收起后
		// 保留挂载以维持子项状态。antd inline SubMenu 的展开区由
		// motion-collapse 同时过渡 height 与 opacity（200ms motionEaseInOut），
		// 不是直接 hidden：外层 Height 用显式 ui.Animated 驱动（首帧可 Auto，
		// 不会误把初始展开当入场），Opacity 走 MyGo Transition；高度目标来自
		// 不受外层裁切影响的内层自然高度。收起过渡结束或 ReduceMotion 时再
		// 把外层 Hidden，使其退出文本/无障碍树且不接收输入。
		// 延迟重建的子树另由本 Section 派生的局部主题作用域携带深度。
		bodyShown := ui.NewSignal(open.Peek())
		collapsedNow := func() bool { return collapsed != nil && collapsed.Get() }
		// 子项是否可见与 MyGo 的 FocusGroup 一致：折叠态强制显示，其余按
		// bodyShown（展开动画落地后的 Hidden 状态）判断。
		bodyVisible := func() bool {
			return (baseShown == nil || baseShown()) && (collapsedNow() || bodyShown.Get())
		}
		if scope.side != nil {
			scope.side.shown = bodyVisible
		}
		childState.shown = bodyVisible
		sidebarDepthPushState(childState)
		defer sidebarDepthPop()
		if baseNav != nil {
			ui.Watch(bodyShown.Get, func(_, _ bool) { baseNav.reconcile() })
		}
		// ready 之前的首帧让内容按 Auto 自然排版：受控初始展开的分区应与
		// antd 首屏一样直接全高，而不是从0过渡到测量值。Post 一帧后首次
		// 测得的值直接 Jump（不播过渡），后续用户开合才由 Set 动画。
		ready := ui.NewSignal(false)
		motion := internal.MotionMid()
		var hideTimer func()
		var inner ui.Element
		height := ui.NewAnimated(0, motion)
		body := ui.Column()
		body.Children(func() {
			inner = ui.Column().Style(s.Width(s.Fill))
			inner.Children(fn)
		})
		ui.Watch(open.Get, func(on, _ bool) {
			if on {
				if hideTimer != nil {
					hideTimer()
					hideTimer = nil
				}
				bodyShown.Set(true)
				return
			}
			if collapsedNow() {
				// 折叠态子项始终显示；记录 open 状态但立即落盘 bodyShown，
				// 这样回到展开态且 open=false 时立刻按旧行为隐藏，不残留子项。
				if hideTimer != nil {
					hideTimer()
					hideTimer = nil
				}
				bodyShown.Set(false)
				return
			}
			if !bodyShown.Peek() {
				return
			}
			if hideTimer != nil {
				hideTimer()
				hideTimer = nil
			}
			delay := motion.Duration
			if c.Preferences().ReduceMotion {
				delay = 0
			}
			hideTimer = c.After(delay, func() {
				hideTimer = nil
				if !open.Peek() && !collapsedNow() {
					bodyShown.Set(false)
				}
			})
		})
		if collapsed != nil {
			ui.Watch(collapsed.Get, func(on, _ bool) {
				if hideTimer != nil {
					hideTimer()
					hideTimer = nil
				}
				if on {
					// 折叠态强制展示分区内容（含原本收起的分区），但不改写 open。
					if open.Get() {
						bodyShown.Set(true)
					} else {
						bodyShown.Set(false)
					}
					return
				}
				if open.Get() {
					bodyShown.Set(true)
					if !height.Settled() {
						// 折叠期间程序化改过 open：回到展开态时直接落到完整高度，
						// 避免以旧动画中途高度开场。
						height.Jump(inner.Size().Get().Height)
					}
				} else {
					bodyShown.Set(false)
				}
			})
		}
		ui.OnCleanup(func() {
			if hideTimer != nil {
				hideTimer()
				hideTimer = nil
			}
		})
		primed := false
		wasOpen := open.Peek()
		ui.Watch(func() float32 {
			if !ready.Get() || !open.Get() {
				return 0
			}
			return inner.Size().Get().Height
		}, func(next, _ float32) {
			if !ready.Peek() {
				return
			}
			if !primed {
				height.Jump(next)
				primed = true
				wasOpen = open.Peek()
				return
			}
			if wasOpen && open.Get() && height.Settled() {
				// 父级已经展开且动画停稳时，子内容重排（如嵌套 SubMenu 展开）
				// 改的是 CSS auto 高度，应即时跟随，不再让父级重跑一轮200ms。
				height.Jump(next)
			} else {
				height.Set(next)
			}
			wasOpen = open.Peek()
		})
		body.Style(
			s.Width(s.Fill),
			s.Overflow(s.Clip),
			ui.Animate(&ui.Transition{Animation: motion, Opacity: true}),
			s.Height(func() s.Length {
				if collapsedNow() || !ready.Get() {
					return s.Auto
				}
				return s.Px(height.Get())
			}),
			s.Opacity(func() float32 {
				if open.Get() || collapsedNow() {
					return 1
				}
				return 0
			}),
		)
		body.Hidden(func() bool { return !bodyShown.Get() && !collapsedNow() })
		c.Post(func() {
			if !open.Peek() {
				// 初始收起：把0当作已经量好的起点，否则首次展开会被当成
				// “首个测量值”而 Jump。此后 open 信号驱动的每次 Set 都动画。
				primed = true
				height.Jump(0)
			}
			ready.Set(true)
		})
	})
	return col
}
