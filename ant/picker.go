package ant

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// pickerCellColorMotion 对齐 antd date-picker/style/panel.js:478-497：
// time-panel-cell-inner 的 background-color 200ms（未写 timing-function → CSS
// 默认 ease）。本库 TimeInput 的小时 / 分钟选项在选中底与悬停底间切换；
// 同时复用于时钟后缀按钮的 hover 背景：picker suffix 声明 opacity/color
// motionDurationMid（date-picker/style/index.js:156-164，200ms CSS ease）。
var pickerCellColorMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}

// DateInput 日期选择框（antd DatePicker）。date 由调用方以信号持有（v2）：
// 选项复用 ControlOption（Size / Disabled / OnChange / AriaLabel / Invalid 与
// Warning 生效；Loading / Placeholder / AllowClear / OnSubmit 不生效）。
// InputReadOnly 半生效：原生外框进入只读（键盘不可改值），但点击仍会弹出的
// 原生选择层不受 ReadOnly 拦截（Enter 不产生 Submitted，占位文字由原生按
// 日期格式绘制）：
//
//	birthday := ui.NewSignal(time.Time{})
//	ant.DateInput(birthday, ant.OnChange(app.validate))
func DateInput(date *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	return wrapPicker(func() ui.Element { return ui.DateInput(date) }, opts)
}

// TimeInputShowSecond 开启 TimeInput 面板的秒列（默认关闭）：HH/MM/SS 三列，
// 秒列候选 0–59（受 TimeInputSteps 秒步进约束）。只影响 TimeInput 面板，其它
// 控件忽略。关闭时保持旧两列 HH/MM、选小时 / 分钟仍保留 tm 原有秒与纳秒且点
// 分钟提交关闭；开启后点小时 / 分钟保持打开、点秒提交关闭，写回所选秒并保留
// 纳秒（零值仍按当天日期承载、纳秒 0）。
func TimeInputShowSecond() ControlOption {
	return func(c *controlConfig) { c.timeShowSecond = true }
}

// TimeInputSteps 设置 TimeInput 时间面板小时 / 分钟 / 秒列的步进（antd
// hourStep / minuteStep / secondStep）。候选为 0, step, 2step… ≤ 23（时）或
// 59（分、秒），不要求整除上限。hour 超过 23、minute / second 超过 59 或任一
// 步长 <= 0 时该列回落 1（整数签名没有 NaN）。秒步进仅在 TimeInputShowSecond
// 开启时生效。不传时三列均为 1，即旧的全集 0..23 / 0..59。
//
// 当前值不在候选集中时按「向下对齐」：该列选中 / 滚动 / 键盘起点取不大于当前
// 值的最大候选（候选含 0，必有结果）；↑ 取前一项、↓ 取后一项并首尾循环。
// 任一次改值（点击或键盘）还会把其它未落候选的列向下对齐，故写回 tm 的时 /
// 分 / 秒（秒仅开启秒列时）都是候选值。只影响 TimeInput 面板，原生分段输入与
// 其它控件不变。
func TimeInputSteps(hour, minute, second int) ControlOption {
	return func(c *controlConfig) {
		c.timeHourStep, c.timeMinuteStep, c.timeSecondStep = hour, minute, second
	}
}

// TimeInputShowNow 在 TimeInput 面板底部显示「此刻」按钮（默认关闭）。文案取
// locale.TimeNow（空串回退 DefaultLocale().TimeNow，默认「此刻」），可 Tab
// 聚焦、Enter/Space 触发，不抢面板打开时小时列的初始焦点。点击写入当前时刻并
// 关闭面板：零值以今天日期承载当前时 / 分 / 秒；非零值保留原日期与 location，
// 按该 location 取当前时 / 分 / 秒；纳秒归零。配置了 TimeInputSteps 时同列候选
// 同样向下对齐（秒步进仅在开启秒列时参与）；秒列关闭时仍写入当前秒。tm 已等于
// 目标时不写值、不回调 OnChange（仍关闭面板）；真实变化调用 OnChange 一次。
func TimeInputShowNow() ControlOption {
	return func(c *controlConfig) { c.timeShowNow = true }
}

// timeInputStep 归一化时间列步长：<=0 或超过列上限（23 / 59）都回落 1。上限即
// 列最大取值（步长大于上限只会留下候选 0，无意义），整数签名不存在 NaN。
func timeInputStep(step, max int) int {
	if step <= 0 || step > max {
		return 1
	}
	return step
}

// timeInputCandidates 生成 0, step, 2step… ≤ max 的候选值，不要求整除上限。
func timeInputCandidates(max, step int) []int {
	step = timeInputStep(step, max)
	out := make([]int, 0, max/step+1)
	for v := 0; v <= max; v += step {
		out = append(out, v)
	}
	return out
}

// timeInputFloorIndex 当前值不在候选集中时的「向下对齐」规则：取不大于当前值
// 的最大候选下标。候选必含 0 且取值非负，故总能命中某一项。
func timeInputFloorIndex(cands []int, v int) int {
	lo, hi := 0, len(cands)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if cands[mid] <= v {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}

// timeInputActive 当前值向下对齐后的候选值（列表选中 / 滚动 / 键盘起点）。
func timeInputActive(cands []int, v int) int {
	return cands[timeInputFloorIndex(cands, v)]
}

// timeInputUnit 取当前时间的列单位：0 时、1 分、2 秒。
func timeInputUnit(cur time.Time, col int) int {
	switch col {
	case 0:
		return cur.Hour()
	case 1:
		return cur.Minute()
	default:
		return cur.Second()
	}
}

// TimeInput 时间选择框（antd TimePicker）：MyGo 原生 ui.TimeInput 的分段输入
// 之上增加 antd 式下拉时间面板。tm 由调用方以信号持有；共享选项的生效范围
// 同 DateInput（Size / Disabled / OnChange / AriaLabel / Invalid 与 Warning）：
//
//	start := ui.NewSignal(time.Time{})
//	ant.TimeInput(start, ant.Disabled(true))
//
// 默认交互（不传下列新选项时与旧版完全一致）：
//   - 分段输入保持原生行为：点小时 / 分钟段后键入数字、↑↓ 步进、←→ 换段；
//   - 字段右侧的时钟按钮（可 Tab 聚焦，Enter/Space 打开）展开下拉面板：
//     左侧小时 00–23、右侧分钟 00–59 两列可滚动列表；
//   - 点小时更新小时并保持面板打开；点分钟更新分钟、提交并关闭；
//   - 面板打开时焦点在小时列表：↑↓ 调小时（保持打开），→ 或 Enter 移到分钟
//     列表，↑↓ 调分钟，Enter 或 Esc 关闭；← 从分钟列回到小时列；
//   - 面板为 listbox + option（含选中态）语义；时钟按钮对读屏报 expanded。
//
// 可选增强（加法式，仅 TimeInput 读取，其它控件忽略）：
//   - TimeInputShowSecond()：显示 HH/MM/SS 三列（秒 0–59）。默认关闭；关闭时
//     选小时 / 分钟沿用旧规则保留 tm 原有秒与纳秒。开启后可选秒：写回所选秒并
//     保留原纳秒（零值仍以当天日期承载，纳秒为 0）。三列时点小时 / 分钟更新并
//     保持打开，点秒提交并关闭；键盘 ←→ 在 HH→MM→SS 间移动，Enter 在非末列
//     移到下一列、在末列（SS）关闭。↑↓ 始终在候选间循环且不改关闭状态。
//   - TimeInputSteps(hour, minute, second int)：各列候选为 0, step, 2step… ≤
//     23（时）/ 59（分、秒），不要求整除上限；默认 (1,1,1) 即旧的全集 0..23 /
//     0..59。<=0 或超过列上限的步长回落 1（整数签名不存在 NaN）；秒步进仅在
//     TimeInputShowSecond 开启时生效。当前值不在候选集中时按「向下对齐」：该列
//     选中 / 滚动 / 键盘起点取不大于当前值的最大候选（候选含 0，必命中）；↑ 取
//     前一项、↓ 取后一项并首尾循环。任一次改值（点击或键盘）都把未落候选的其它
//     列向下对齐到候选，因此写回 tm 的时 / 分 / 秒（秒仅开启秒列时）都是候选值。
//     步进只影响面板选择与键盘，不改原生分段输入的行为。
//   - TimeInputShowNow()：在面板底部显示 locale.TimeNow（默认「此刻」）按钮，
//     顶部 1px colorSplit 分隔线、右对齐的主题主色链接样式；可 Tab 聚焦、
//     Enter/Space 触发，不抢面板打开时小时列的初始焦点。点击写入当前时刻并
//     关闭面板：零值以今天日期承载当前时 / 分 / 秒，非零值保留原日期与 location
//     并按该 location 取当前时 / 分 / 秒，纳秒一律归零；配置了步进时同列候选同样
//     向下对齐（秒步进仅在秒列开启时参与）。tm 已等于目标时不写值、不调用
//     OnChange（仍关闭面板）；真实变化调用 OnChange 一次。秒列关闭时 Now 仍写入
//     当前秒（只是面板不显示秒列）。
//
// 数值每次真实变化（包括面板选择、键盘与「此刻」）触发 OnChange 一次；Disabled
// / InputReadOnly 时不提供时钟按钮，也不修改值。零值 tm 首次选择时刻时以当天
// 日期承载时分（不再停留在 0001-01-01），保持原始时区与秒；非零值保留日期、
// 秒（未开启秒列或选择小时 / 分钟时）与位置。每列选项的选中态 / AccessSelected、
// listbox 的 ActiveDescendant 与滚动定位（reveal）随当前 tm 的候选同步。
func TimeInput(tm *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	open := ui.NewSignal(false)
	height := internal.ControlHeight(t, cfg.size)
	widthAttr := s.Width(t.Space(56))
	if sc := buildScopeOf(t); sc != nil && sc.form != nil && sc.form.layout == FormLayoutInline {
		widthAttr = s.Width(s.Fill)
	}
	// 外层盒子作为 Popover 的锚点（与字段同宽同高）；原生分段输入填满它，
	// 时钟按钮绝对定位叠在右端空白处，不挤占小时 / 分钟 / AM-PM 分段。
	outer := ui.Box().Style(widthAttr, s.Height(height))
	var clock ui.Element
	outer.Children(func() {
		// TimeInput 的每个分段自带原生焦点 pill/ring（键盘 Tab 可见），
		// 这里只接 outlined 边框的 hover/focus 过渡，不再叠加外框 2px halo。
		pick := wrapPickerWidth(func() ui.Element { return ui.TimeInput(tm) }, opts, 56, false)
		pick.Style(s.Width(s.Fill), s.Height(s.Fill))
		if cfg.disabled || cfg.readonly {
			return
		}
		clock = ui.ButtonBase().Style(
			s.Width(t.Space(7)),
			s.Height(t.Space(7)),
			s.Padding(0),
			s.Radius(t.Radius),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Attach(s.AnchorRight, s.AnchorRight),
			s.Margin(0, t.Space(1), 0, 0),
			s.Hover(s.Background(internal.FillSecondary(t))),
			ui.Animate(&ui.Transition{Animation: pickerCellColorMotion, Colors: true}),
		).Label(timePickerTriggerLabel(cfg))
		clock.Children(func() {
			Icon(iconClockCircle, IconSizeDIP(t.Space(4)), IconColor(internal.TextTertiary(t)))
		})
		clock.Expanded(open.Get)
		clock.OnClick(func() {
			open.Set(!open.Peek())
		})
	})
	if cfg.disabled || cfg.readonly {
		return outer
	}

	// 候选列表只由步长决定（默认 1 即旧的全集）。showSecond 关闭时忽略秒步进。
	showSecond := cfg.timeShowSecond
	showNow := cfg.timeShowNow
	hourCands := timeInputCandidates(23, cfg.timeHourStep)
	minuteCands := timeInputCandidates(59, cfg.timeMinuteStep)
	var secondCands []int
	if showSecond {
		secondCands = timeInputCandidates(59, cfg.timeSecondStep)
	}
	labels := []string{"HH", "MM"}
	cands := [][]int{hourCands, minuteCands}
	if showSecond {
		labels = append(labels, "SS")
		cands = append(cands, secondCands)
	}

	// snapped 把当前 tm 的三列按候选向下对齐；未落候选的列取不大于当前值的
	// 最大候选（显示选中 / 滚动 / 键盘起点），写回时也用它把其它列落到候选。
	snapped := func(cur time.Time) (h, m, sec int) {
		h = timeInputActive(hourCands, cur.Hour())
		m = timeInputActive(minuteCands, cur.Minute())
		if showSecond {
			sec = timeInputActive(secondCands, cur.Second())
		} else {
			sec = cur.Second()
		}
		return
	}

	// setTime 修改时分（可选秒）并保持/提交：真实变化才写信号、回调 OnChange
	// （选中同一时刻不重复回调，但提交列点击仍会关闭面板）。零值以当天日期承载
	// 时刻；useSecond 关闭时保留原秒与纳秒，开启时写回所选秒并保留原纳秒。
	setTime := func(hour, minute, second int, useSecond, close bool) {
		cur := tm.Peek()
		sec, nsec := cur.Second(), cur.Nanosecond()
		if cur.IsZero() {
			sec, nsec = 0, 0
		}
		if useSecond {
			sec = second
		}
		base := cur
		if base.IsZero() {
			base = time.Now()
		}
		next := time.Date(base.Year(), base.Month(), base.Day(), hour, minute, sec, nsec, base.Location())
		if next.Equal(cur) {
			if close {
				open.Set(false)
			}
			return
		}
		tm.Set(next)
		if close {
			open.Set(false)
		}
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}

	// setNow 写入当前时刻并提交关闭（TimeInputShowNow）。零值用今天日期承载当前
	// H:M:S；非零值保留原日期与 location，按该 location 取当前 H:M:S；纳秒归零。
	// 配置了步进时同列候选向下对齐（秒步进仅在秒列开启时参与）；已有值等于目标
	// 时不写值、不回调 OnChange，但仍关闭面板。
	setNow := func() {
		cur := tm.Peek()
		now := time.Now()
		if !cur.IsZero() {
			now = now.In(cur.Location())
		}
		hour := timeInputActive(hourCands, now.Hour())
		minute := timeInputActive(minuteCands, now.Minute())
		second := now.Second()
		if showSecond {
			second = timeInputActive(secondCands, second)
		}
		base := cur
		if cur.IsZero() {
			base = now
		}
		next := time.Date(base.Year(), base.Month(), base.Day(), hour, minute, second, 0, base.Location())
		if next.Equal(cur) {
			open.Set(false)
			return
		}
		tm.Set(next)
		open.Set(false)
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}

	ui.PopoverBase(outer, open, func(panel ui.Element) {
		// antd TimePicker 面板走 slide-up/slide-down（200ms，入场 EaseOutQuint /
		// 退场 EaseInQuint），不是 zoom-big（date-picker/style/index.js:445）。
		internal.PopupPanelSlide(t, panel)
		// 面板内容：默认两列（小时 / 分钟），ShowSecond 加第三列秒。每列是可
		// 聚焦的 listbox，选项为 RoleOption + 选中态；选项本身不占 Tab 位（键盘
		// 在列内用 ↑↓ 调整）。多一列宽 15 + 列间距 1 = 16 主题单位，默认 38 不变。
		panelWidth := float32(38)
		if showSecond {
			panelWidth += 16
		}
		// syncActive 在列构建前声明（点击回调引用），构建完成后赋值。
		var syncActive func()
		// buildColumn 按候选值建一列；col=0 时、1 分、2 秒。
		buildColumn := func(label string, values []int, col int) (ui.Element, []ui.Element) {
			var opts []ui.Element
			scroll := ui.ScrollView().Style(
				s.Width(t.Space(15)),
				s.MaxHeight(t.Space(40)),
				s.Shrink(1),
			).Role(ui.RoleListBox).Label(label).Focusable()
			scroll.Children(func() {
				list := ui.Column().Style(s.Width(s.Fill), s.Gap(0))
				list.Children(func() {
					for _, value := range values {
						val := value
						item := ui.Box().Style(
							s.Width(s.Fill),
							s.Height(internal.ControlHeight(t, cfg.size)),
							s.Padding(0, t.Space(2)),
							s.Radius(internal.ControlRadius(t, cfg.size)),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Dynamic(func() s.Attr {
								cur := tm.Get()
								if timeInputActive(values, timeInputUnit(cur, col)) == val {
									return s.Of(s.Background(SelectionBg(t)))
								}
								// antd time cell hoverBg = controlItemBgHover =
								// colorFillTertiary（SurfaceHover #f5f5f5），不是 FillSecondary。
								return s.Of(s.Hover(s.Background(t.SurfaceHover)))
							}),
							ui.Animate(&ui.Transition{Animation: pickerCellColorMotion, Colors: true}),
						).Role(ui.RoleOption).Label(fmt.Sprintf("%02d", val)).AccessSelected(func() bool {
							return timeInputActive(values, timeInputUnit(tm.Get(), col)) == val
						})
						item.Children(func() {
							ui.Text(fmt.Sprintf("%02d", val)).Style(
								s.TextColor(t.Text),
								s.FontSize(internal.ControlFont(t, cfg.size)),
								s.SingleLine(true),
							)
						})
						item.OnClick(func() {
							cur := tm.Peek()
							h, m, sec := snapped(cur)
							switch col {
							case 0:
								h = val
							case 1:
								m = val
							default:
								sec = val
							}
							// 无秒列时点分钟即提交关闭（旧行为）；有秒列时点小时 /
							// 分钟保持打开，点秒提交关闭。每次改值都同步其它列候选。
							setTime(h, m, sec, showSecond, col == len(cands)-1)
							syncActive()
						})
						opts = append(opts, item)
					}
				})
			})
			return scroll, opts
		}
		var boxes []ui.Element
		var opts [][]ui.Element
		buildRow := func() {
			row := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Start))
			row.Children(func() {
				for col := range cands {
					b, o := buildColumn(labels[col], cands[col], col)
					boxes = append(boxes, b)
					opts = append(opts, o)
				}
			})
		}
		buildFooter := func() {
			nowLabel := loc().TimeNow
			if nowLabel == "" {
				nowLabel = DefaultLocale().TimeNow
			}
			// antd Footer：顶部 1px colorSplit；.ant-picker-ranges paddingInline
			// paddingSM（12px）、行高 textHeight（controlHeightLG 40）减去描边；
			// .ant-picker-now 是主色链接（hover colorLinkHover / active
			// colorLinkActive）。本库按任务要求右对齐。
			footer := ui.Row().Style(
				s.Width(s.Fill),
				s.Height(internal.ControlHeight(t, internal.SizeLarge)),
				s.Padding(0, t.Space(3)),
				s.Align(s.Center),
				s.Justify(s.End),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(internal.SplitColor(t)),
			)
			footer.Children(func() {
				ui.ButtonBase().Style(
					s.Padding(0),
					s.Radius(t.Radius),
					s.TextColor(t.Accent),
					s.Hover(s.TextColor(t.AccentHover)),
					s.Pressed(s.TextColor(t.AccentPressed)),
				).Label(nowLabel).OnClick(setNow).Children(func() {
					ui.Text(nowLabel).Style(
						s.TextColor(t.Accent),
						s.FontSize(internal.ControlFont(t, cfg.size)),
						s.SingleLine(true),
					)
				})
			})
		}
		// 带「此刻」页脚时，页脚要在内边距之外横跨整个面板宽度（边框分隔），
		// 所以外层包一个与内容等宽的列：上面是带内边距的列表盒，下面是页脚。
		// 默认（不显示页脚）保持原来「列 → 行」结构与所有几何不变。
		if showNow {
			wrap := ui.Column().Style(s.Width(t.Space(panelWidth)))
			wrap.Children(func() {
				body := ui.Column().Style(s.Width(t.Space(panelWidth)), s.Padding(t.Space(2)), s.Gap(t.Space(1)))
				body.Children(buildRow)
				buildFooter()
			})
		} else {
			body := ui.Column().Style(s.Width(t.Space(panelWidth)), s.Padding(t.Space(2)), s.Gap(t.Space(1)))
			body.Children(buildRow)
		}
		// ActiveDescendant 始终指向各列当前候选（未落候选时为向下对齐项，供读屏
		// 在列表内定位）。
		syncActive = func() {
			cur := tm.Peek()
			for col := range boxes {
				idx := timeInputFloorIndex(cands[col], timeInputUnit(cur, col))
				boxes[col].ActiveDescendant(opts[col][idx])
			}
		}
		// reveal 让各列当前候选滚到列中可见处（面板打开时即定位到当前时间；键盘
		// 改值后跟随，只滚列不带动外层页面）。按动态候选数与行高算偏移，不依赖
		// 首帧尚未布局完成的元素几何。
		reveal := func() {
			cur := tm.Peek()
			rowH := internal.ControlHeight(t, cfg.size)
			viewH := t.Space(40)
			scrollTo := func(box ui.Element, idx, count int) {
				off := float32(idx)*rowH - (viewH-rowH)/2
				if maxOff := float32(count)*rowH - viewH; off > maxOff {
					off = maxOff
				}
				if off < 0 {
					off = 0
				}
				box.ScrollTo(0, off)
			}
			for col := range boxes {
				idx := timeInputFloorIndex(cands[col], timeInputUnit(cur, col))
				scrollTo(boxes[col], idx, len(cands[col]))
			}
		}
		// 各列共用同一套按键规则：↑↓ 在候选间循环（↑ 前一项、↓ 后一项，首尾
		// 循环）并保持打开；←→ 在相邻列间移动（首列 ← / 末列 → 不动）；Enter 在
		// 非末列移到下一列，末列（无秒时分钟 / 有秒时秒）关闭；任一列 Esc 关闭。
		// 按键只在本列 listbox 聚焦时到达。
		keyFn := func(col int) func(ui.KeyEvent) bool {
			return func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				cur := tm.Peek()
				h, m, sec := snapped(cur)
				switch k.Key {
				case ui.KeyUp, ui.KeyDown:
					step := -1
					if k.Key == ui.KeyDown {
						step = 1
					}
					idx := timeInputFloorIndex(cands[col], timeInputUnit(cur, col))
					idx = (idx + step + len(cands[col])) % len(cands[col])
					switch col {
					case 0:
						h = cands[col][idx]
					case 1:
						m = cands[col][idx]
					default:
						sec = cands[col][idx]
					}
					setTime(h, m, sec, showSecond, false)
					syncActive()
					reveal()
					return true
				case ui.KeyLeft:
					if col > 0 {
						boxes[col-1].Focus(ui.FocusOptions{PreventScroll: true})
					}
					return true
				case ui.KeyRight:
					if col < len(boxes)-1 {
						boxes[col+1].Focus(ui.FocusOptions{PreventScroll: true})
					}
					return true
				case ui.KeyEnter:
					if col < len(boxes)-1 {
						boxes[col+1].Focus(ui.FocusOptions{PreventScroll: true})
					} else {
						open.Set(false)
					}
					return true
				case ui.KeyEscape:
					open.Set(false)
					return true
				}
				return false
			}
		}
		for col := range boxes {
			if col == 0 {
				boxes[col].OnKey(keyFn(col)).AutoFocus()
			} else {
				boxes[col].OnKey(keyFn(col))
			}
		}
		syncActive()
		// 首帧构建时列表还没布局，直接 ScrollTo 会被夹到 0；排到一两帧之后
		// （第一次让列表完成布局，第二次按已确定的滚动范围滚到当前选中项）。
		// 不依赖弹层入场缩放的中间几何，面板打开后随即定位到当前时分。
		c.After(16*time.Millisecond, func() {
			c.After(16*time.Millisecond, reveal)
		})
	})
	return outer
}

// timePickerTriggerLabel 时钟按钮的可访问名：显式标签（AriaLabel / FormItem
// 标签）优先，没有时用通用的「请选择」。新增的 Locale.TimeNow 只用于页脚
// 「此刻」按钮，不改变时钟按钮原有的可访问名。
func timePickerTriggerLabel(cfg *controlConfig) string {
	if cfg.label != "" {
		return cfg.label
	}
	return loc().SelectPlaceholder
}

// iconClockCircle 时钟图标（antd ClockCircleOutlined），仅用于 TimeInput 的
// 面板触发按钮；随 IconColor 取主题色，不另生成图标基线。
const iconClockCircle = `<?xml version="1.0" standalone="no"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" fill="currentColor"><path d="M512 64C264.6 64 64 264.6 64 512s200.6 448 448 448 448-200.6 448-448S759.4 64 512 64zm0 820c-205.4 0-372-166.6-372-372s166.6-372 372-372 372 166.6 372 372-166.6 372-372 372z"/><path d="M686.7 638.6L544.1 535.5V288c0-4.4-3.6-8-8-8h-48c-4.4 0-8 3.6-8 8v275.3c0 2.6 1.2 5 3.3 6.5l165.4 120.6c3.6 2.6 8.6 1.9 11.2-1.7l28.6-39c2.6-3.6 1.9-8.6-1.7-11.2z"/></svg>`

// DateRangeInput 日期范围输入（MyGo 1.0 新增原生控件 ui.DateRangeInput）：单输入框
// + 双月范围日历弹层，点击框展开日历，依次点两天完成选择，选中区间自动写入 r
// （*ui.Signal[ui.DateRange]）。选项与 DateInput 一致（Size / Disabled / OnChange /
// AriaLabel / Invalid 与 Warning 生效；Placeholder 由 MyGo 按区域文案绘制）：
//
//	range := ui.NewSignal(ui.DateRange{Start: from, End: to})
//	ant.DateRangeInput(range, ant.AriaLabel("订单日期"))
func DateRangeInput(r *ui.Signal[ui.DateRange], opts ...ControlOption) ui.Element {
	return wrapPickerWidth(func() ui.Element { return ui.DateRangeInput(r) }, opts, 76, true)
}

// RangeCalendar 日期范围日历（MyGo 1.0 新增原生控件 ui.RangeCalendar）：常驻展示
// 月历并选择起止两天，写出 r；可选显示月份数（RangeCalendarMonths）与选完回调：
//
//	range := ui.NewSignal(ui.DateRange{})
//	ant.RangeCalendar(range, ant.RangeCalendarMonths(2))
func RangeCalendar(r *ui.Signal[ui.DateRange], opts ...RangeCalendarOption) ui.Element {
	cfg := &rangeCalendarConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	// 与 Calendar 一致：用内容宽度的 Row 收拢原生 RangeCalendar。原生的
	// 翻月箭头是 Left:0 / Right:0 的绝对定位行，直接放进 Fill 父容器会把
	// 下一月箭头撑到卡片最右（远离两个月网格）。Row 不设 Fill 时宽度回到内容宽。
	row := ui.Row()
	row.Children(func() {
		el := ui.RangeCalendar(r)
		if cfg.months > 0 {
			el = el.Months(cfg.months)
		}
		if cfg.onChoose != nil {
			el.OnChoose(cfg.onChoose)
		}
	})
	return row
}

// RangeCalendarOption 定制 RangeCalendar。
type RangeCalendarOption func(*rangeCalendarConfig)

type rangeCalendarConfig struct {
	months   int
	onChoose func(ui.DateRange)
}

// RangeCalendarMonths 并排显示的月份数（1–3，默认 1）。
func RangeCalendarMonths(n int) RangeCalendarOption {
	return func(c *rangeCalendarConfig) { c.months = n }
}

// RangeCalendarOnChoose 选完一个完整区间后的回调（收到刚写入 r 的范围）。
func RangeCalendarOnChoose(fn func(ui.DateRange)) RangeCalendarOption {
	return func(c *rangeCalendarConfig) { c.onChoose = fn }
}

// DateRangePicker 日期范围选择（antd RangePicker 的轻量实现）：两个日期
// 输入框并排、中缝箭头分隔，start > end 时自动交换起止。opts 同时作用于两端
// （AriaLabel / Size / Disabled / OnChange / Invalid 与 Warning 两端相同，任一端
// 变化都触发 OnChange；Placeholder 暂不生效）：
//
//	from, to := ui.NewSignal(time.Time{}), ui.NewSignal(time.Time{})
//	ant.DateRangePicker(from, to, ant.OnChange(app.query))
//
// 任一端为零值表示尚未选完，调用方用 time.Time.IsZero() 判断；两端都
// 非零时 OnChange 回调里即可拿到完整范围（回调前已完成起止交换）。
func DateRangePicker(start, end *ui.Signal[time.Time], opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(1)), s.Height(internal.ControlHeight(t, cfg.size)))
	// 任一端由用户改动后：先保证起止有序，再把（用户传入的）OnChange 包进去。
	// 这里给两端共同追加最后一个选项，覆盖 cc.onChg 为「排序 + 原回调」。
	rangeOpts := make([]ControlOption, 0, len(opts)+1)
	rangeOpts = append(rangeOpts, opts...)
	rangeOpts = append(rangeOpts, func(cc *controlConfig) {
		cc.onChg = func() {
			if cfg.disabled {
				return
			}
			if a, b := start.Peek(), end.Peek(); !a.IsZero() && !b.IsZero() && a.After(b) {
				start.Set(b)
				end.Set(a)
			}
			if cfg.onChg != nil {
				cfg.onChg()
			}
		}
	})
	row.Children(func() {
		wrapPicker(func() ui.Element { return ui.DateInput(start) }, rangeOpts)
		ui.Text("→").Style(s.TextColor(s.Palette.TextMuted), s.FontSize(internal.ControlFont(t, cfg.size)))
		wrapPicker(func() ui.Element { return ui.DateInput(end) }, rangeOpts)
	})
	// 程序写入（含初始值）倒挂时也自动交换：Watch 的 apply 允许写信号；
	// 交换后下一次计算已有序，自然停止。
	ui.Watch(func() [2]time.Time {
		return [2]time.Time{start.Get(), end.Get()}
	}, func(cur, _ [2]time.Time) {
		if !cur[0].IsZero() && !cur[1].IsZero() && cur[0].After(cur[1]) {
			start.Set(cur[1])
			end.Set(cur[0])
		}
	})
	return row
}

// wrapPicker 统一的日期/时间包装：原语自带边框与弹出交互，这里对齐
// antd 的控件高度、字号与圆角，并接上通用选项。
func wrapPicker(build func() ui.Element, opts []ControlOption) ui.Element {
	return wrapPickerWidth(build, opts, 56, true)
}

// wrapPickerWidth 同 wrapPicker，widthUnits 为自然宽度（主题单位数；默认 56 即
// 224px，日期范围单框更长故用 76 即 304px）；focusHalo 控制聚焦时是否叠加
// 外框 2px shadow（TimeInput 为 false，保留分段原生 pill/ring 避免双环）。
func wrapPickerWidth(build func() ui.Element, opts []ControlOption, widthUnits float32, focusHalo bool) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{size: internal.SizeMiddle}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	// 日期/时间选择器给一个 antd 常用的自然宽度（224px），不再被父容器
	// 拉满整卡；需要满宽时调用方再 .Style(s.Width(s.Fill)) 覆盖。
	// 行内 Form（FormLayoutInline）的控件列固定为 40 单位（160px）：picker 的
	// 224px 自然宽会溢出该列，被后面的按钮盖住。行内布局里改为填满自己的列；
	// 其余布局保留 antd 常见的自然宽度（DateInput/TimeInput 224px）。
	widthAttr := s.Width(t.Space(widthUnits))
	if sc := buildScopeOf(t); sc != nil && sc.form != nil && sc.form.layout == FormLayoutInline {
		widthAttr = s.Width(s.Fill)
	}
	// 日期 / 时间选择器在 antd 6.7.2 与 Input 同为 outlined 变体：
	// date-picker/style/index.js:94 root transition border / box-shadow /
	// background-color 200ms（默认 CSS ease）；input/style/variants.js:25-39
	// hover 只换 border（hoverBorderColor）并保持白底，:focus-within 换
	// activeBorderColor=primary + activeShadow=controlOutline。此前这三个
	// wrapper 只继承 MyGo DateInput 的 buttonStyle：hover 变灰底、DateInput
	// 的原生即时 focus ring 颜色偏深且无过渡，TimeInput 则只有硬切主色边。
	inv := formItemInvalidSnapshot()
	invalid := inv.staticForStyle()
	bg, border, _ := inputFrameColors(t, cfg, invalid)
	attrs := []s.Attr{
		widthAttr,
		s.Height(internal.ControlHeight(t, cfg.size)),
		s.FontSize(internal.ControlFont(t, cfg.size)),
		s.Radius(t.Radius),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS},
			Colors:    true,
			Shadow:    true,
		}),
	}
	if !cfg.disabled {
		// MyGo 原生 DateInput 的 buttonStyle 自带 Hover(SurfaceHover)，antd
		// picker hover 背景仍是容器色；只覆盖 Background，边框 hover 交回
		// inputFocusRing 的互斥 When 层（见其注释）。
		attrs = append(attrs, s.Hover(s.Background(bg)))
	}
	if cfg.disabled {
		// antd 禁用：浅灰底（colorBgContainerDisabled）+ colorTextDisabled，与 TextInput 一致。
		attrs = append(attrs, s.TextColor(internal.TextDisabled(t)))
	}
	el := build().Style(attrs...)
	el = el.FocusRing(false)
	if !cfg.disabled {
		if focusHalo {
			inputFocusRing(el, t, cfg)
		} else {
			inputFocusBorder(el, t, cfg)
		}
	}
	el = bindFormInvalidInput(el, t, cfg, inv)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.disabled {
		// 关闭 MyGo 的 50% 自动淡化：禁用配色已在上面按 antd token 显式绘制。
		el = el.Disabled(true).DimDisabled(false)
	}
	if cfg.readonly {
		el = el.ReadOnly(true)
	}
	// 日期 / 时间原语在用户改动后触发 OnChange（userChanged）；guard 后调 cfg.onChg。
	fireInputEvents(el, cfg)
	return el
}
