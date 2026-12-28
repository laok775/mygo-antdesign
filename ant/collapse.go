package ant

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// CollapseItem 折叠面板的一项（antd Collapse.Panel）。
type CollapseItem struct {
	// Key 唯一标识（用于记住展开状态），留空时用 Header。
	Key string
	// Header 头部标题。
	Header string
	// Content 展开后构建的内容。
	Content func()
	// ExtraContent 头部右侧的额外内容（antd Collapse.Panel extra，如 Switch /
	// Badge / Button）。它是独立于头部折叠按钮命中区的节点：点击它本身不会
	// 展开或收起该项，也不触发 CollapseOnChange；其中的 Button / Switch 等
	// 交互控件只响应自身。nil 时头部不出现额外内容。
	ExtraContent func()
	// HideArrow 隐藏头部的展开箭头（对应 antd showArrow=false，默认 false 显示）。
	// 隐藏后头部仍保留 button 角色、可点击以及 Enter / Space 切换与 aria-expanded
	// 语义，只是不再画出左侧（或末端）箭头。
	HideArrow bool
	// Disabled 禁用该项的头部折叠交互（对应 antd collapsible="disabled"，默认
	// false）。禁用时头部按钮不接收点击与 Enter / Space，不进入 Tab 焦点顺序，
	// 读屏读到 disabled 并仍能读到当前 aria-expanded；头部文字与箭头按禁用态
	// 淡化、鼠标为 not-allowed。该项仍可由 CollapseDefaultOpen / CollapseActiveKeys
	// 展开或收起；已展开的内容照常显示，其中的控件仍可交互（antd 的 disabled 只
	// 阻止从头部切换，不禁用面板内容）。
	Disabled bool
}

func (it CollapseItem) key() string {
	if it.Key != "" {
		return it.Key
	}
	return it.Header
}

// CollapseIconPlacementKind 展开箭头在折叠面板头部的位置（antd expandIconPlacement）。
type CollapseIconPlacementKind int

const (
	// CollapseExpandIconStart 箭头位于头部标题左侧（antd "start"，默认）。
	CollapseExpandIconStart CollapseIconPlacementKind = iota
	// CollapseExpandIconEnd 箭头位于头部最右，在 ExtraContent 之后（antd "end"）。
	CollapseExpandIconEnd
)

// CollapseOption 定制 Collapse。
type CollapseOption func(*collapseConfig)

type collapseConfig struct {
	accordion       bool
	defaultOpen     map[string]bool
	ghost           bool
	bordered        bool
	iconPlacement   CollapseIconPlacementKind
	destroyOnHidden bool
	// activeKeys 受控展开集（antd activeKey，*ui.Signal[[]string]）；nil 表示
	// 展开状态由组件内为每项创建的 ui.NewSignal 保存。
	activeKeys *ui.Signal[[]string]
	onChange   func(open []string) // 展开集变化回调（antd onChange）
}

// CollapseGhost 透明背景无边框（antd ghost），适合嵌在容器内。
func CollapseGhost() CollapseOption { return func(c *collapseConfig) { c.ghost = true } }

// CollapseBordered 是否绘制外框（antd bordered，默认 true 保持原边框）。
// false 对齐 antd borderless（collapse/style/index.js:222-244）：根容器去掉
// 外框、保留 8px 圆角与 colorFillAlter 底色；项目顶部与内容的 border-top 去掉，
// 内容区透明；项与项之间的 1px 分隔线仍保留（上游 borderless 只去掉最后一项
// 的底部分隔）。与 CollapseGhost 的区别是 ghost 整块透明且没有项间分隔线。
func CollapseBordered(b bool) CollapseOption {
	return func(c *collapseConfig) { c.bordered = b }
}

// CollapseExpandIconPlacement 展开箭头的位置（antd expandIconPlacement，默认
// CollapseExpandIconStart）。CollapseExpandIconEnd 时箭头在头部最右、位于
// ExtraContent 之后；箭头旋转 300ms 与内容 200ms 展开 / 收起 motion 不变。
func CollapseExpandIconPlacement(p CollapseIconPlacementKind) CollapseOption {
	return func(c *collapseConfig) { c.iconPlacement = p }
}

// CollapseDestroyOnHidden 收起后是否销毁内容（antd destroyOnHidden，默认
// false，对齐上游）。false：某次展开过后收起只隐藏内容（不占布局、不绘制、
// 不可聚焦、不读屏），重新展开时沿用已构建的节点与其中的局部状态；首次尚未
// 展开的项不会预建内容。true：收起退场动画结束后卸载内容，重新展开时重建。
func CollapseDestroyOnHidden(v bool) CollapseOption {
	return func(c *collapseConfig) { c.destroyOnHidden = v }
}

// CollapseAccordion 手风琴模式：同一时间只展开一项（antd accordion）。
func CollapseAccordion() CollapseOption {
	return func(c *collapseConfig) { c.accordion = true }
}

// CollapseDefaultOpen 初始展开的项（按 Key 或 Header 匹配）。
func CollapseDefaultOpen(keys []string) CollapseOption {
	return func(c *collapseConfig) {
		if c.defaultOpen == nil {
			c.defaultOpen = map[string]bool{}
		}
		for _, k := range keys {
			c.defaultOpen[k] = true
		}
	}
}

// CollapseActiveKeys 绑定展开项的 Key 列表（antd activeKey）：由调用方持有
// *ui.Signal[[]string]，程序 Set 即可展开 / 收起（如「全部展开」按钮）。
// []string 不可比较，须用 ui.NewSignalFunc([]string(nil), nil) 创建
// （或传 ui.NewMemo 的切片）；不传时展开状态由组件内为每项创建的
// ui.NewSignal 保存。
func CollapseActiveKeys(keys *ui.Signal[[]string]) CollapseOption {
	return func(c *collapseConfig) { c.activeKeys = keys }
}

// CollapseOnChange 展开集变化回调（antd onChange），参数为当前展开项的 Key
// 列表（按 items 顺序）。用户点击头部或程序修改 CollapseActiveKeys 绑定的
// 信号导致展开集变化时触发；首帧只记录基线，不触发。
func CollapseOnChange(fn func(open []string)) CollapseOption {
	return func(c *collapseConfig) { c.onChange = fn }
}

// Collapse 折叠面板（antd Collapse）：带边框的容器，头部点击展开/收起，
// 展开状态按 Key 记忆（组件内 ui.NewSignal），或经 CollapseActiveKeys 由
// 调用方信号持有：
//
//	ant.Collapse([]ant.CollapseItem{
//	    {Header: "基础设置", Content: func() { ... }},
//	    {Header: "高级设置", Content: func() { ... }},
//	}, ant.CollapseAccordion())
//
// antd 6.7.2 的默认 destroyOnHidden=false：首次展开后收起只隐藏内容并保留
// 节点；需要重开重建时传 ant.CollapseDestroyOnHidden(true)。
func Collapse(items []CollapseItem, opts ...CollapseOption) ui.Element {
	c := ui.Current()
	cfg := &collapseConfig{bordered: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	// 非受控：为每一项建一个展开信号（与 v1 的 ui.Local 局部状态等价）。
	// 受控：读写调用方传入的 *ui.Signal[[]string]。
	local := make(map[string]*ui.Signal[bool], len(items))
	if cfg.activeKeys == nil {
		for _, it := range items {
			local[it.key()] = ui.NewSignal(cfg.defaultOpen[it.key()])
		}
	}
	// openFor 读取展开状态：在绑定（s.When / ui.Show）里调用会跟随信号。
	openFor := func(key string) bool {
		if cfg.activeKeys != nil {
			for _, k := range cfg.activeKeys.Get() {
				if k == key {
					return true
				}
			}
			return false
		}
		return local[key].Get()
	}
	// openPeek 在事件处理器里读取展开状态，不建立绑定。
	openPeek := func(key string) bool {
		if cfg.activeKeys != nil {
			for _, k := range cfg.activeKeys.Peek() {
				if k == key {
					return true
				}
			}
			return false
		}
		return local[key].Peek()
	}
	// setOpen 写入展开状态：保持 items 顺序；手风琴模式下同时收起其余项。
	setOpen := func(key string, v bool) {
		if cfg.activeKeys == nil {
			local[key].Set(v)
			if v && cfg.accordion {
				for _, other := range items {
					if other.key() != key {
						local[other.key()].Set(false)
					}
				}
			}
			return
		}
		next := make([]string, 0, len(items))
		for _, other := range items {
			k := other.key()
			if k == key {
				if v {
					next = append(next, k)
				}
				continue
			}
			if openPeek(k) && (!v || !cfg.accordion) {
				next = append(next, k)
			}
		}
		cfg.activeKeys.Set(next)
	}
	// openKeys 按 items 顺序汇总当前展开集。
	openKeys := func() []string {
		out := make([]string, 0, len(items))
		for _, it := range items {
			if openFor(it.key()) {
				out = append(out, it.key())
			}
		}
		return out
	}
	// 展开集变化回调：首帧只记录基线；之后用户点击或程序修改绑定信号导致
	// 集合变化时触发（与 v1 每帧比较的语义一致，但改由信号驱动）。
	inited := false
	ui.WatchFunc(openKeys, func(now, prev []string) {
		if !inited {
			inited = true
			return
		}
		if cfg.onChange != nil && !sameKeys(prev, now) {
			cfg.onChange(now)
		}
	}, sameKeys)

	// 圆角用 antd radiusLG（8px）并裁掉子项的方形底色：面板首/末项的
	// 头部与内容区各自画 Surface 底色，不裁剪会把外框圆角吃掉、四角变直角。
	radius := internal.ControlRadius(t, Large) // antd collapsePanelBorderRadius = borderRadiusLG（8）
	var hostAttrs []s.Attr
	switch {
	case cfg.ghost:
		// ghost 没有外框 / 底色，不需要按圆角裁剪。保留 ClipInset 在亮/暗
		// 默认密度下会把展开内容整块裁没（仅紧凑档碰巧可见），因此 ghost
		// 只保留宽度，和 antd 的无容器外观一致。
		hostAttrs = []s.Attr{s.Width(s.Fill)}
	case !cfg.bordered:
		// antd borderless：根容器无外框、底色 colorFillAlter（不是 Surface），
		// 仍保留 radiusLG 圆角（style/index.js:38-42,222-224）。
		hostAttrs = []s.Attr{
			s.Width(s.Fill),
			s.Background(internal.FillAlter(t)),
			s.Radius(radius),
			s.ClipInset(s.Inset{Radius: radius}),
		}
	default:
		hostAttrs = []s.Attr{
			s.Width(s.Fill),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Radius(radius),
			s.Background(s.Palette.Surface),
			// ClipInset(top, right, bottom, left, radius) → s.Inset{Radius}。
			s.ClipInset(s.Inset{Radius: radius}),
		}
	}
	host := ui.Column().Style(hostAttrs...)

	host.Children(func() {
		for i, it := range items {
			key := it.key()
			isOpen := func() bool { return openFor(key) }
			// antd 始终是同一个 RightOutlined 箭头：展开时 rotate 90°、transform
			// 300ms（collapse/Collapse.js:70-71、collapse/style/index.js:84-92）。
			// 始终复用同一元素，旋转过渡才能从当前角度继续。
			arrow := func() ui.Element {
				angle := func() float32 {
					if isOpen() {
						return 90
					}
					return 0
				}
				return Icon(Right, IconSizeDIP(t.Space(3)), IconColor(s.Palette.Text)).Style(
					s.Rotate(angle),
					ui.Animate(&ui.Transition{Animation: internal.MotionCollapse(), Pose: true}),
				)
			}
			if i > 0 && !cfg.ghost {
				// 项之间的分隔线（1px 视觉基准，同 steps.go 的 internal.LineWidth
				// 口径——Space(1)/4 在紧凑密度下不足 1px 会被舍入边缘化）；ghost 模式不画。
				// borderless 同样保留项间分隔线（antd style/index.js:225-235）。
				ui.Box().Style(s.Width(s.Fill), s.Height(internal.LineWidth), s.Background(s.Palette.Border))
			}
			// 头部：内边距 12px 16px（antd headerPadding）、colorFillAlter 底色、
			// 文字常规字重、左侧 12px 展开箭头（antd expandIconPlacement="start"）；
			// 悬停换成 colorBgTextHover（ghost 模式同样有悬停反馈）。
			// 头部拆成 Row：标题区是一个 ButtonBase（保留 button 角色 / 键盘 /
			// aria-expanded），ExtraContent 与末端箭头是它的兄弟命中区，点击
			// ExtraContent 不会落到标题按钮上，读屏也不会把 extra 当作按钮名。
			headerRowAttrs := []s.Attr{
				s.Width(s.Fill),
				s.Align(s.Center),
				// antd Collapse header：all 300ms 过渡（collapse/style/index.js:72）。
				ui.Animate(&ui.Transition{Animation: internal.MotionCollapse(), Colors: true}),
				s.Background(internal.FillAlter(t)),
			}
			if cfg.ghost {
				headerRowAttrs = append(headerRowAttrs, s.Background(s.Transparent))
			}
			if !it.Disabled {
				// Group + GroupHover：悬停落在按钮、extra 或末端箭头上时整个头部
				// 一起换色（替代原先 ButtonBase 整头 Hover 的效果）。
				headerRowAttrs = append(headerRowAttrs, s.GroupHover(s.Background(internal.FillSecondary(t))))
			}

			showArrow := !it.HideArrow
			atEnd := cfg.iconPlacement == CollapseExpandIconEnd
			hasExtra := it.ExtraContent != nil

			head := ui.Box().Style(s.Width(s.Fill))
			head.Children(func() {
				row := ui.Row().Style(headerRowAttrs...)
				row.Children(func() {
					// 标题按钮：旧默认（start、无 extra、未禁用）下仍是整个头部，
					// 几何、内边距、底色、悬停与旧实现一致。
					padTop, padRight, padBottom, padLeft := t.Space(3), t.Space(4), t.Space(3), t.Space(4)
					if atEnd {
						padRight = 0
						if !hasExtra && !showArrow {
							padRight = t.Space(4)
						}
					} else if hasExtra {
						padRight = t.Space(2)
					}
					btn := ui.ButtonBase().Style(
						s.Grow(1),
						s.Basis(0),
						s.Padding(padTop, padRight, padBottom, padLeft),
						s.Background(s.Transparent),
						// 覆盖 ButtonBase 默认的居中：标题区内容靠左，箭头与文字
						// 之间仍是 8px 间距（旧实现的 Row 在满宽按钮里靠左）。
						s.Justify(s.Start),
						s.Align(s.Center),
						s.Gap(t.Space(2)),
					).Expanded(isOpen)
					btn.Children(func() {
						if !atEnd && showArrow {
							arrow()
						}
						ui.Text(it.Header).Style(s.TextColor(s.Palette.Text), s.FontSize(t.FontSize))
					})
					if it.Disabled {
						btn.Style(s.Cursor(s.CursorNotAllowed))
					}
					btn.Disabled(it.Disabled)
					btn.OnClick(func() {
						if it.Disabled {
							return
						}
						setOpen(key, !openPeek(key))
					})
					if hasExtra {
						extraPad := []s.Attr{}
						if atEnd {
							if showArrow {
								extraPad = append(extraPad, s.Padding(0, 0, 0, t.Space(2)))
							} else {
								extraPad = append(extraPad, s.Padding(0, t.Space(4), 0, t.Space(2)))
							}
						} else {
							extraPad = append(extraPad, s.Padding(0, t.Space(4), 0, t.Space(2)))
						}
						extra := ui.Box().Style(append([]s.Attr{s.Align(s.Center)}, extraPad...)...)
						extra.Children(it.ExtraContent)
					}
					if atEnd && showArrow {
						// 末端箭头在 ExtraContent 之后（antd `order: 1; margin-inline-start:
						// marginSM`）。它是独立命中区、不进 Tab/读屏（标题按钮已承担
						// button 语义），点击仍切换该项并保留 300ms 旋转。
						arrowBox := ui.Box().Style(
							s.Padding(0, t.Space(4), 0, t.Space(2)),
							s.Cursor(s.CursorPointer),
						).AccessHidden(true)
						arrowBox.Children(func() { arrow() })
						arrowBox.Disabled(it.Disabled)
						arrowBox.OnClick(func() {
							if it.Disabled {
								return
							}
							setOpen(key, !openPeek(key))
						})
					}
				})
			})
			head.Group()

			// 内容区。默认 destroyOnHidden=false（对齐 antd）：首次展开时构建，
			// 之后收起只隐藏（Hidden 让内容不占布局、不绘制、不进焦点/读屏），
			// 再展开沿用同一批节点，内容里的局部状态保留。destroyOnHidden=true
			// 时沿用 ui.Show + Enter/Exit：退场结束后卸载，重开重建。
			// 两种模式在首次未展开时都不预建内容。
			if it.Content != nil {
				bodyBase := []s.Attr{
					s.Width(s.Fill),
					s.Padding(t.Space(4)),
					s.BorderWidth(1, 0, 0, 0),
					s.BorderColor(s.Palette.Border),
					s.Background(s.Palette.Surface),
				}
				switch {
				case cfg.ghost:
					// ghost 透明背景无边框：内容区同样透明（只去描边会留下一块 Surface）。
					bodyBase = []s.Attr{
						s.Width(s.Fill),
						s.Padding(t.Space(4)),
						s.BorderWidth(0),
						s.Background(s.Transparent),
					}
				case !cfg.bordered:
					// antd borderless：内容区透明、无 border-top；borderlessContentPadding
					// 上 4px（paddingXXS）、左右/下 16px（style/index.js:237-243,280）。
					bodyBase = []s.Attr{
						s.Width(s.Fill),
						s.Padding(t.Space(1), t.Space(4), t.Space(4), t.Space(4)),
						s.BorderWidth(0),
						s.Background(s.Transparent),
					}
				}
				motion := ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Opacity: true, Size: true})
				if cfg.destroyOnHidden {
					ui.Show(isOpen, func() {
						// antd 6.7.2 Collapse 的 motion-collapse 同时过渡 height 与
						// opacity（motionDurationMid = 200ms，motionEaseInOut）；这里用
						// MyGo 的 Show + Enter/Exit 实现高度展开与收起（进入初始与退出
						// 结束高度为 0）。
						body := ui.Column().Style(bodyBase...).Style(
							motion,
							s.Enter(s.Collapse(true), s.Opacity(0)),
							s.Exit(s.Collapse(true), s.Opacity(0)),
						)
						body.Children(it.Content)
					})
				} else {
					mounted := ui.NewSignal(openPeek(key))
					ui.Watch(isOpen, func(now, prev bool) {
						if now && !mounted.Peek() {
							mounted.Set(true)
						}
					})
					ui.Show(mounted, func() {
						visible := ui.NewSignal(true)
						// opened 记录内容是否已在展开态下实际呈现过至少一帧：首次
						// 构建与收起停稳隐藏后为 false。若同一 tick 内先展开又收起
						// （两次 Set 之间没有帧，Transitioning 来不及启动），直接
						// 隐藏，避免 visible 永远停在 true；已经呈现过的正常收起仍
						// 由下面的 Transitioning Watch 等退场动画结束后再隐藏。
						opened := false
						body := ui.Column().Style(bodyBase...).Style(
							motion,
							s.Collapse(func() bool { return !isOpen() }),
							s.Opacity(func() float32 {
								if isOpen() {
									return 1
								}
								return 0
							}),
							// 首次展开时内容刚被创建，Enter 从 0 高度/透明开始；
							// 此后收起/展开由上面的响应式 Collapse / Opacity 驱动。
							s.Enter(s.Collapse(true), s.Opacity(0)),
						).AccessHidden(func() bool { return !isOpen() }).IgnoreInput(func() bool { return !isOpen() })
						body.Hidden(func() bool { return !visible.Get() })
						body.Children(it.Content)
						// 收起退场（高度 + 透明度 200ms）走完后再真正隐藏，重开时
						// 由 Hidden(false) + Collapse(false) 从 0 高度继续展开动画。
						// Transitioning 在帧后更新，退场停稳后置 visible=false。
						trans := body.Transitioning()
						ui.AfterFrame(func() {
							if isOpen() {
								opened = true
							}
						})
						ui.Watch(isOpen, func(now, prev bool) {
							if now {
								visible.Set(true)
								return
							}
							if !opened && !trans.Get() {
								visible.Set(false)
							}
						})
						ui.Watch(trans.Get, func(moving bool, _ bool) {
							if !moving && !openPeek(key) {
								visible.Set(false)
								opened = false
							}
						})
					})
				}
			}
		}
	})
	return host
}

// sameKeys 比较两组 Key 是否相同（忽略顺序）。
func sameKeys(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	set := make(map[string]int, len(a))
	for _, k := range a {
		set[k]++
	}
	for _, k := range b {
		set[k]--
		if set[k] < 0 {
			return false
		}
	}
	return true
}
