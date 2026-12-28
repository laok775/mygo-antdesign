package antmobile

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 本文件覆盖 Calendar 家族的自定义头部按钮、页范围（MinPage/MaxPage）与
// 日期内容渲染（RenderDate）：
//   - Calendar / CalendarRange：四向头部按钮、页范围夹取与边界禁用、与日期
//     范围 / shouldDisableDate 的组合、日历页变化回调（复用已有
//     CalendarOnMonthChange，对应上游 onPageChange）、42 格 RenderDate；
//   - CalendarPickerView / CalendarPickerViewRange / CalendarPicker /
//     CalendarPickerRange：RenderDate 透传与日期格行为（上游 PickerView 无
//     四向头部按钮 / minPage / maxPage / onPageChange，故这些新选项在这些
//     入口为 no-op）；
//   - 默认不传 / nil / 返回零值 Element 的整图与旧行为逐像素一致。
//
// 颜色断言基于 Light 主题（Apply(Light())）：Text=#333333、Light=#cccccc、
// Primary=#1677ff、TextLightSolid=#ffffff；复用同包既有测试 helper（cald* /
// calendarExt*）做渲染、像素与查找。

func calcDay(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func calcMonth(y int, m time.Month) time.Time {
	return time.Date(y, m, 1, 0, 0, 0, 0, time.Local)
}

func calcSig(y int, m time.Month, d int) *ui.Signal[time.Time] {
	return ui.NewSignal(calcDay(y, m, d))
}

// calcNewTester 在 Light 主题、390 宽下构建普通（非弹层）日历并稳定两帧。
func calcNewTester(t *testing.T, h float32, build func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		build()
	}, 390, h)
	tt.Frame()
	tt.Frame()
	t.Cleanup(tt.Close)
	return tt
}

// calcPopupTester 与既有 caldNewTester 相同：推进 Popup 入场动画至稳定。
func calcPopupTester(t *testing.T, h float32, build func()) *ui.Tester {
	t.Helper()
	return caldNewTester(t, h, build)
}

func calcButton(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("未找到按钮 %q；AccessAll=%+v；texts=%q", name, tt.AccessAll(), tt.Texts())
	}
	return info
}

func calcWantTitle(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	if !tt.HasExactText(want) {
		t.Fatalf("日历标题应为 %q；texts=%q", want, tt.Texts())
	}
}

func calcEntryHeight(entry string) float32 {
	switch entry {
	case "CalendarPicker", "CalendarPickerRange":
		return 760
	case "CalendarPickerView", "CalendarPickerViewRange":
		return 700
	default:
		return 620
	}
}

func calcIsPopup(entry string) bool {
	return entry == "CalendarPicker" || entry == "CalendarPickerRange"
}

// calcEntryBuild 返回某一入口的构建闭包；每次调用新建信号，便于基线 / 探针
// 各自独立渲染。Picker 系列使用固定 Today / MinDate / MaxDate 使整图确定。
func calcEntryBuild(entry string, extra ...CalendarOption) func() {
	base := []CalendarOption{
		CalendarTitle("选择日期"),
		CalendarToday(calcDay(2026, time.December, 10)),
		CalendarMinDate(calcDay(2026, time.December, 1)),
		CalendarMaxDate(calcDay(2026, time.December, 31)),
	}
	opts := append(append([]CalendarOption{}, base...), extra...)
	switch entry {
	case "Calendar":
		return func() { Calendar(calcSig(2026, time.December, 10), opts...) }
	case "CalendarRange":
		return func() {
			CalendarRange(calcSig(2026, time.December, 3), calcSig(2026, time.December, 17), opts...)
		}
	case "CalendarPickerView":
		return func() { CalendarPickerView(calcSig(2026, time.December, 10), opts...) }
	case "CalendarPickerViewRange":
		return func() {
			CalendarPickerViewRange(calcSig(2026, time.December, 3), calcSig(2026, time.December, 17), opts...)
		}
	case "CalendarPicker":
		return func() {
			open := ui.NewSignal(true)
			CalendarPicker(open, calcSig(2026, time.December, 10), opts...)
		}
	case "CalendarPickerRange":
		return func() {
			open := ui.NewSignal(true)
			CalendarPickerRange(open, calcSig(2026, time.December, 3), calcSig(2026, time.December, 17), opts...)
		}
	}
	panic("unknown calendar entry: " + entry)
}

func calcEntryTester(t *testing.T, entry string, extra ...CalendarOption) *ui.Tester {
	t.Helper()
	build := calcEntryBuild(entry, extra...)
	if calcIsPopup(entry) {
		return calcPopupTester(t, calcEntryHeight(entry), build)
	}
	return calcNewTester(t, calcEntryHeight(entry), build)
}

// calcNilCustomOptions 显式传入全部新选项的 nil / 零值：与完全省略应零差异。
func calcNilCustomOptions() []CalendarOption {
	return []CalendarOption{
		CalendarPrevYearButton(nil),
		CalendarPrevMonthButton(nil),
		CalendarNextMonthButton(nil),
		CalendarNextYearButton(nil),
		CalendarMinPage(time.Time{}),
		CalendarMaxPage(time.Time{}),
		CalendarRenderDate(nil),
	}
}

// TestUIUXCalendarCustomDefaultIdentical 覆盖六个入口：不传新选项与显式传入
// 全部 nil / 零值新选项时整图逐像素一致（默认零变化）。
func TestUIUXCalendarCustomDefaultIdentical(t *testing.T) {
	for _, entry := range []string{
		"Calendar", "CalendarRange",
		"CalendarPickerView", "CalendarPickerViewRange",
		"CalendarPicker", "CalendarPickerRange",
	} {
		t.Run(entry, func(t *testing.T) {
			def := calcEntryTester(t, entry)
			withNil := calcEntryTester(t, entry, calcNilCustomOptions()...)
			caldSameImage(t, entry+" 默认 vs nil/零值新选项", withNil, def)
		})
	}
	// 上游 CalendarPickerView 没有四向按钮 / minPage / maxPage / onPageChange；
	// 本地共享 CalendarOption，这些选项在 Picker 系列被忽略（不调用 builder /
	// 回调、不改变列表月份范围与整图）。
	for _, entry := range []string{
		"CalendarPickerView", "CalendarPickerViewRange",
		"CalendarPicker", "CalendarPickerRange",
	} {
		t.Run(entry+" ignores Page options", func(t *testing.T) {
			var headerCalls, pageChanges int
			opts := []CalendarOption{
				CalendarMinPage(calcMonth(2027, time.June)),
				CalendarMaxPage(calcMonth(2027, time.June)),
				CalendarPrevYearButton(func() ui.Element { headerCalls++; return ui.Text("不应出现") }),
				CalendarPrevMonthButton(func() ui.Element { headerCalls++; return ui.Text("不应出现") }),
				CalendarNextMonthButton(func() ui.Element { headerCalls++; return ui.Text("不应出现") }),
				CalendarNextYearButton(func() ui.Element { headerCalls++; return ui.Text("不应出现") }),
				CalendarOnMonthChange(func(time.Time) { pageChanges++ }),
			}
			def := calcEntryTester(t, entry)
			ignored := calcEntryTester(t, entry, opts...)
			caldSameImage(t, entry+" 忽略不适用页选项", ignored, def)
			if headerCalls != 0 {
				t.Errorf("Picker 系列不应调用头部自定义 builder，got %d", headerCalls)
			}
			if pageChanges != 0 {
				t.Errorf("Picker 系列不应触发页变化回调，got %d", pageChanges)
			}
			if ignored.HasText("不应出现") {
				t.Errorf("Picker 系列不应渲染自定义头部内容；texts=%q", ignored.Texts()[:min(20, len(ignored.Texts()))])
			}
		})
	}
}

// TestUIUXCalendarCustomHeaderButtons 覆盖四向自定义头部按钮：
//   - 自定义节点替换默认箭头视觉内容，但外层仍是带原 Locale 朗读名的
//     RoleButton，可点击 / 键盘激活并触发对应翻页；
//   - 四向各触发一次正确目标，CalendarOnMonthChange（页变化回调）每次实际
//     变化触发一次、参数为变化后的月初零点；
//   - CalendarRange 共用；CalendarHideHeader(true) 不构建头部、不调用回调。
func TestUIUXCalendarCustomHeaderButtons(t *testing.T) {
	l := loc()
	var pY, pM, nM, nY int
	makeCustom := func(label string, counter *int) func() ui.Element {
		return func() ui.Element {
			*counter++
			return ui.Text(label)
		}
	}

	t.Run("calendar four directions and keyboard", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		month := ui.NewSignal(calcMonth(2026, time.December))
		var changes []time.Time
		tt := calcNewTester(t, 620, func() {
			Calendar(day,
				CalendarMonth(month),
				CalendarPrevYearButton(makeCustom("上年", &pY)),
				CalendarPrevMonthButton(makeCustom("上月", &pM)),
				CalendarNextMonthButton(makeCustom("下月", &nM)),
				CalendarNextYearButton(makeCustom("下年", &nY)),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
			)
		})
		calcWantTitle(t, tt, "2026年12月")
		for _, label := range []string{"上年", "上月", "下月", "下年"} {
			if !tt.HasExactText(label) {
				t.Errorf("应显示自定义按钮内容 %q；texts=%q", label, tt.Texts())
			}
		}
		for _, name := range []string{l.CalendarPrevYear, l.CalendarPrevMonth, l.CalendarNextMonth, l.CalendarNextYear} {
			info := calcButton(t, tt, name)
			if info.Disabled || !info.Focusable || info.Name != name {
				t.Errorf("自定义内容后外层按钮 %q 应保留可选可聚焦 RoleButton 原名：%+v", name, info)
			}
		}
		if pY == 0 || pM == 0 || nM == 0 || nY == 0 {
			t.Fatalf("四个自定义按钮 builder 均应被调用：pY=%d pM=%d nM=%d nY=%d", pY, pM, nM, nY)
		}
		if len(changes) != 0 {
			t.Fatalf("初始挂载不应触发页变化回调：%v", changes)
		}

		steps := []struct {
			click, wantTitle string
			wantMonth        time.Time
		}{
			{"上年", "2025年12月", calcMonth(2025, time.December)},
			{"下年", "2026年12月", calcMonth(2026, time.December)},
			{"下月", "2027年1月", calcMonth(2027, time.January)},
			{"上月", "2026年12月", calcMonth(2026, time.December)},
		}
		for i, st := range steps {
			if err := tt.Click(st.click); err != nil {
				t.Fatalf("点击自定义内容 %q 失败: %v", st.click, err)
			}
			tt.Frame()
			calcWantTitle(t, tt, st.wantTitle)
			if got := month.Get(); !got.Equal(st.wantMonth) {
				t.Errorf("第 %d 步点 %q：外部月份应写回 %v，got %v", i+1, st.click, st.wantMonth, got)
			}
			if len(changes) != i+1 || !changes[i].Equal(st.wantMonth) {
				t.Errorf("第 %d 步点 %q：页变化回调应恰好新增一次 %v，got %v", i+1, st.click, st.wantMonth, changes)
			}
		}

		// 键盘激活外层按钮（自定义内容不改变 RoleButton 的 Enter 行为）。
		if err := tt.Focus(l.CalendarNextYear); err != nil {
			t.Fatalf("聚焦下一年自定义按钮失败: %v", err)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		calcWantTitle(t, tt, "2027年12月")
		if len(changes) != 5 || !changes[4].Equal(calcMonth(2027, time.December)) {
			t.Errorf("Enter 激活下一年应新增一次页变化回调 2027-12-01，got %v", changes)
		}
	})

	t.Run("range shares custom buttons", func(t *testing.T) {
		start := calcSig(2026, time.December, 3)
		end := calcSig(2026, time.December, 17)
		month := ui.NewSignal(calcMonth(2026, time.December))
		var changes []time.Time
		tt := calcNewTester(t, 620, func() {
			CalendarRange(start, end,
				CalendarMonth(month),
				CalendarPrevMonthButton(func() ui.Element { return ui.Text("区间上月") }),
				CalendarNextMonthButton(func() ui.Element { return ui.Text("区间下月") }),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
			)
		})
		calcWantTitle(t, tt, "2026年12月")
		if err := tt.Click("区间下月"); err != nil {
			t.Fatalf("点击区间下月失败: %v", err)
		}
		tt.Frame()
		calcWantTitle(t, tt, "2027年1月")
		if err := tt.Click("区间上月"); err != nil {
			t.Fatalf("点击区间上月失败: %v", err)
		}
		tt.Frame()
		calcWantTitle(t, tt, "2026年12月")
		if len(changes) != 2 || !changes[0].Equal(calcMonth(2027, time.January)) || !changes[1].Equal(calcMonth(2026, time.December)) {
			t.Errorf("CalendarRange 自定义按钮页变化回调不符：%v", changes)
		}
	})

	t.Run("hidden header skips builders", func(t *testing.T) {
		var calls int
		builder := func() ui.Element { calls++; return ui.Text("不应出现") }
		day := calcSig(2026, time.December, 10)
		tt := calcNewTester(t, 620, func() {
			Calendar(day,
				CalendarHideHeader(true),
				CalendarPrevYearButton(builder), CalendarPrevMonthButton(builder),
				CalendarNextMonthButton(builder), CalendarNextYearButton(builder),
			)
		})
		if calls != 0 {
			t.Errorf("CalendarHideHeader(true) 时不应调用头部自定义 builder，got %d", calls)
		}
		if tt.HasText("不应出现") {
			t.Errorf("CalendarHideHeader(true) 时不应渲染自定义头部内容；texts=%q", tt.Texts())
		}
	})
}

// TestUIUXCalendarCustomHeaderZeroFallback 覆盖返回零值 Element 回退默认箭头：
// 整图、按钮几何、RoleButton 朗读名 / 命中 / 键盘与默认完全一致。
func TestUIUXCalendarCustomHeaderZeroFallback(t *testing.T) {
	l := loc()
	zero := func() ui.Element { return ui.Element{} }
	buildDefault := func() {
		Calendar(calcSig(2026, time.December, 10), CalendarToday(calcDay(2026, time.December, 10)))
	}
	buildZero := func() {
		Calendar(calcSig(2026, time.December, 10),
			CalendarToday(calcDay(2026, time.December, 10)),
			CalendarPrevYearButton(zero), CalendarPrevMonthButton(zero),
			CalendarNextMonthButton(zero), CalendarNextYearButton(zero),
		)
	}
	def := calcNewTester(t, 620, buildDefault)
	got := calcNewTester(t, 620, buildZero)
	caldSameImage(t, "零值自定义头部回退默认", got, def)

	for _, name := range []string{l.CalendarPrevYear, l.CalendarPrevMonth, l.CalendarNextMonth, l.CalendarNextYear} {
		d, g := calcButton(t, def, name), calcButton(t, got, name)
		if d.Bounds != g.Bounds || d.Name != g.Name || d.Disabled != g.Disabled || d.Focusable != g.Focusable {
			t.Errorf("零值回退按钮 %q 语义 / 几何应不变：default=%+v zero=%+v", name, d, g)
		}
	}

	// 命中 / 翻页仍走原按钮。
	if err := got.Click(l.CalendarPrevMonth); err != nil {
		t.Fatalf("零值回退后点击上个月失败: %v", err)
	}
	got.Frame()
	calcWantTitle(t, got, "2026年11月")
	if err := got.Focus(l.CalendarNextYear); err != nil {
		t.Fatalf("零值回退后聚焦下一年失败: %v", err)
	}
	got.Key(0, ui.KeyEnter)
	got.Frame()
	calcWantTitle(t, got, "2027年11月")
}

// TestUIUXCalendarCustomHeaderNestedInteraction 覆盖自定义头部节点内嵌
// ButtonBase：MyGo 最深命中不冒泡（点内嵌只触发内嵌，不翻页）；外层未覆盖
// 区域 / 外层键盘仍翻页；外层在页边界 Disabled 时级联禁用内嵌节点。
func TestUIUXCalendarCustomHeaderNestedInteraction(t *testing.T) {
	l := loc()
	buildCustom := func(inner *int) func() ui.Element {
		return func() ui.Element {
			row := ui.Row()
			row.Children(func() {
				ui.Text("自定义前月")
				ui.ButtonBase().Style(s.Padding(dip2, dip4), s.Shrink(0)).Label("内嵌按钮").
					Children(func() { ui.Text("内嵌") }).
					OnClick(func() { *inner++ })
			})
			return row
		}
	}

	t.Run("enabled inner hit does not bubble outer", func(t *testing.T) {
		inner := 0
		var changes []time.Time
		tt := calcNewTester(t, 620, func() {
			Calendar(calcSig(2026, time.December, 10),
				CalendarPrevMonthButton(buildCustom(&inner)),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
			)
		})
		outer := calcButton(t, tt, l.CalendarPrevMonth)
		if outer.Disabled || !outer.Focusable {
			t.Fatalf("启用态外层按钮语义不符：%+v", outer)
		}
		// MyGo / ARIA：按钮的子节点是 presentational，读屏只暴露外层 RoleButton
		// 与其 Locale 朗读名，内嵌 ButtonBase 不会成为第二个 RoleButton。
		if _, ok := tt.AccessByRole(ui.RoleButton, "内嵌按钮"); ok {
			t.Fatalf("外层 RoleButton 的 presentational 子树不应把内嵌按钮暴露为独立 RoleButton")
		}
		innerRect, ok := tt.Find("内嵌")
		if !ok {
			t.Fatalf("内嵌按钮可见文字应可定位；texts=%q", tt.Texts())
		}
		if !calendarExtWithin(innerRect, outer.Bounds) {
			t.Fatalf("内嵌按钮应位于外层按钮内：inner=%+v outer=%+v", innerRect, outer.Bounds)
		}
		if !tt.HasExactText("自定义前月") {
			t.Fatalf("应显示自定义头部文字；texts=%q", tt.Texts())
		}

		// 点内嵌按钮：只触发内嵌 OnClick，不翻页。
		if err := tt.Click("内嵌按钮"); err != nil {
			t.Fatalf("点击内嵌按钮失败: %v", err)
		}
		tt.Frame()
		if inner != 1 || len(changes) != 0 {
			t.Fatalf("点内嵌按钮应只触发内嵌回调（1 次）且不翻页：inner=%d changes=%v texts=%q", inner, changes, tt.Texts())
		}
		calcWantTitle(t, tt, "2026年12月")

		// 点外层按钮未被内嵌节点覆盖的区域：翻到上个月。
		tt.ClickAt(ui.Point{X: outer.Bounds.X + 2, Y: outer.Bounds.Center().Y})
		tt.Frame()
		if inner != 1 || len(changes) != 1 || !changes[0].Equal(calcMonth(2026, time.November)) {
			t.Fatalf("点外层边缘应翻页一次且不触发内嵌：inner=%d changes=%v", inner, changes)
		}
		calcWantTitle(t, tt, "2026年11月")

		// 键盘激活外层（Enter）→ 再翻一月；内嵌聚焦 Enter 只触发内嵌。
		if err := tt.Focus(l.CalendarPrevMonth); err != nil {
			t.Fatalf("聚焦外层自定义按钮失败: %v", err)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if inner != 1 || len(changes) != 2 || !changes[1].Equal(calcMonth(2026, time.October)) {
			t.Fatalf("Enter 外层应翻页一次且不触发内嵌：inner=%d changes=%v", inner, changes)
		}
		calcWantTitle(t, tt, "2026年10月")
		if err := tt.Focus("内嵌"); err != nil {
			t.Fatalf("聚焦内嵌按钮失败: %v", err)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if inner != 2 || len(changes) != 2 {
			t.Fatalf("Enter 内嵌按钮应只触发内嵌：inner=%d changes=%v", inner, changes)
		}
		calcWantTitle(t, tt, "2026年10月")
	})

	t.Run("outer disabled cascades to inner", func(t *testing.T) {
		inner := 0
		tt := calcNewTester(t, 620, func() {
			Calendar(calcSig(2026, time.December, 10),
				CalendarMinPage(calcMonth(2026, time.December)),
				CalendarPrevMonthButton(buildCustom(&inner)),
			)
		})
		outer := calcButton(t, tt, l.CalendarPrevMonth)
		if !outer.Disabled || outer.Focusable {
			t.Fatalf("页下界处上个月按钮应 Disabled 不可聚焦：%+v", outer)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "内嵌按钮"); ok {
			t.Fatalf("presentational 子树中的内嵌按钮不应暴露为独立 RoleButton")
		}
		innerRect, ok := tt.Find("内嵌")
		if !ok {
			t.Fatalf("内嵌按钮可见文字应可定位；texts=%q", tt.Texts())
		}
		tt.ClickAt(innerRect.Center())
		tt.Frame()
		tt.ClickAt(ui.Point{X: outer.Bounds.X + 2, Y: outer.Bounds.Center().Y})
		tt.Frame()
		if inner != 0 {
			t.Errorf("外层禁用时点击内嵌节点不应触发回调，got %d", inner)
		}
		calcWantTitle(t, tt, "2026年12月")
		_ = tt.Focus(l.CalendarPrevMonth)
		if tt.Focused(l.CalendarPrevMonth) {
			t.Errorf("禁用的外层按钮不应获得焦点")
		}
	})
}

// TestUIUXCalendarPageBoundsInitialClamp 覆盖 MinPage/MaxPage 初始夹取：
// 低于下界 / 高于上界 / 在范围内 / 仅单侧边界 / min>max 以 min 收缩为单页 /
// 外部 CalendarMonth 超界写回夹取 / day 外部变更自动翻月的夹取。
func TestUIUXCalendarPageBoundsInitialClamp(t *testing.T) {
	const h float32 = 620
	t.Run("below min clamps to min", func(t *testing.T) {
		day := calcSig(2025, time.June, 15)
		var changes []time.Time
		tt := calcNewTester(t, h, func() {
			Calendar(day,
				CalendarMinPage(calcMonth(2026, time.November)),
				CalendarMaxPage(calcMonth(2027, time.January)),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
			)
		})
		calcWantTitle(t, tt, "2026年11月")
		if len(changes) != 0 {
			t.Errorf("初始夹取不应触发页变化回调：%v", changes)
		}
		if b := calcButton(t, tt, loc().CalendarPrevMonth); !b.Disabled || b.Focusable {
			t.Errorf("夹到 minPage 后上个月按钮应禁用：%+v", b)
		}
		if b := calcButton(t, tt, loc().CalendarNextMonth); b.Disabled || !b.Focusable {
			t.Errorf("夹到 minPage 后下个月按钮应可用：%+v", b)
		}
	})

	t.Run("above max clamps to max", func(t *testing.T) {
		day := calcSig(2028, time.August, 8)
		tt := calcNewTester(t, h, func() {
			Calendar(day,
				CalendarMinPage(calcMonth(2026, time.November)),
				CalendarMaxPage(calcMonth(2027, time.January)),
			)
		})
		calcWantTitle(t, tt, "2027年1月")
		if b := calcButton(t, tt, loc().CalendarNextMonth); !b.Disabled || b.Focusable {
			t.Errorf("夹到 maxPage 后下个月按钮应禁用：%+v", b)
		}
		if b := calcButton(t, tt, loc().CalendarPrevMonth); b.Disabled || !b.Focusable {
			t.Errorf("夹到 maxPage 后上个月按钮应可用：%+v", b)
		}
	})

	t.Run("in range kept", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		tt := calcNewTester(t, h, func() {
			Calendar(day,
				CalendarMinPage(calcMonth(2026, time.November)),
				CalendarMaxPage(calcMonth(2027, time.January)),
			)
		})
		calcWantTitle(t, tt, "2026年12月")
		for _, name := range []string{loc().CalendarPrevMonth, loc().CalendarNextMonth} {
			if b := calcButton(t, tt, name); b.Disabled {
				t.Errorf("范围内月份 %q 不应禁用：%+v", name, b)
			}
		}
	})

	t.Run("min only clamps below", func(t *testing.T) {
		day := calcSig(2020, time.January, 1)
		tt := calcNewTester(t, h, func() {
			Calendar(day, CalendarMinPage(calcMonth(2026, time.November)))
		})
		calcWantTitle(t, tt, "2026年11月")
		if b := calcButton(t, tt, loc().CalendarPrevMonth); !b.Disabled {
			t.Errorf("只设 minPage 时低于下界的上个月应禁用：%+v", b)
		}
		if b := calcButton(t, tt, loc().CalendarNextYear); b.Disabled {
			t.Errorf("只设 minPage 时上界不限制，下一年应可用：%+v", b)
		}
	})

	t.Run("max only clamps above", func(t *testing.T) {
		day := calcSig(2030, time.January, 1)
		tt := calcNewTester(t, h, func() {
			Calendar(day, CalendarMaxPage(calcMonth(2026, time.July)))
		})
		calcWantTitle(t, tt, "2026年7月")
		if b := calcButton(t, tt, loc().CalendarNextMonth); !b.Disabled {
			t.Errorf("只设 maxPage 时高于上界的下个月应禁用：%+v", b)
		}
		if b := calcButton(t, tt, loc().CalendarPrevYear); b.Disabled {
			t.Errorf("只设 maxPage 时下界不限制，上一年应可用：%+v", b)
		}
	})

	t.Run("min after max collapses to min page", func(t *testing.T) {
		day := calcSig(2026, time.February, 1)
		var changes []time.Time
		tt := calcNewTester(t, h, func() {
			Calendar(day,
				CalendarMinPage(calcMonth(2027, time.May)),
				CalendarMaxPage(calcMonth(2026, time.December)),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
			)
		})
		calcWantTitle(t, tt, "2027年5月")
		for _, name := range []string{
			loc().CalendarPrevYear, loc().CalendarPrevMonth,
			loc().CalendarNextMonth, loc().CalendarNextYear,
		} {
			b := calcButton(t, tt, name)
			if !b.Disabled || b.Focusable {
				t.Errorf("minPage>maxPage 收缩为单页后 %q 应禁用不可聚焦：%+v", name, b)
			}
			tt.ClickAt(b.Bounds.Center())
			tt.Frame()
		}
		calcWantTitle(t, tt, "2027年5月")
		if len(changes) != 0 {
			t.Errorf("单页范围点击禁用按钮不应触发页变化：%v", changes)
		}
	})

	t.Run("external month clamps and writes back", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		month := ui.NewSignal(calcDay(2027, time.August, 15))
		var changes []time.Time
		tt := calcNewTester(t, h, func() {
			Calendar(day,
				CalendarMonth(month),
				CalendarMinPage(calcMonth(2026, time.November)),
				CalendarMaxPage(calcMonth(2027, time.January)),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
			)
		})
		calcWantTitle(t, tt, "2027年1月")
		if got := month.Get(); !got.Equal(calcMonth(2027, time.January)) {
			t.Errorf("超界外部月份应夹写为 2027-01-01，got %v", got)
		}
		if len(changes) != 0 {
			t.Errorf("外部月份夹写不应触发页变化回调：%v", changes)
		}
		// 外部 Set 到低于下界：夹写到 minPage，仍不回调。
		month.Set(calcDay(2026, time.January, 18))
		tt.Frame()
		tt.Frame()
		calcWantTitle(t, tt, "2026年11月")
		if got := month.Get(); !got.Equal(calcMonth(2026, time.November)) {
			t.Errorf("低于下界的外部 Set 应夹写为 2026-11-01，got %v", got)
		}
		if len(changes) != 0 {
			t.Errorf("外部 Set 夹写不应触发页变化回调：%v", changes)
		}
		// 范围内外部 Set：显示该月，原值（含日）保留。
		month.Set(calcDay(2026, time.December, 18))
		tt.Frame()
		tt.Frame()
		calcWantTitle(t, tt, "2026年12月")
		if got := month.Get(); got.Year() != 2026 || got.Month() != time.December || got.Day() != 18 {
			t.Errorf("范围内外部 Set 不应被改写，got %v", got)
		}
		if len(changes) != 0 {
			t.Errorf("范围内外部 Set 不应触发页变化回调：%v", changes)
		}
	})

	t.Run("day auto follow clamps", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		var changes []time.Time
		tt := calcNewTester(t, h, func() {
			Calendar(day,
				CalendarMinPage(calcMonth(2026, time.November)),
				CalendarMaxPage(calcMonth(2027, time.January)),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
			)
		})
		calcWantTitle(t, tt, "2026年12月")
		day.Set(calcDay(2028, time.August, 8))
		tt.Frame()
		tt.Frame()
		calcWantTitle(t, tt, "2027年1月")
		day.Set(calcDay(2026, time.December, 20))
		tt.Frame()
		tt.Frame()
		calcWantTitle(t, tt, "2026年12月")
		if len(changes) != 0 {
			t.Errorf("day 外部变更触发的自动翻月（含夹取）不应进入页变化回调：%v", changes)
		}
	})
}

// TestUIUXCalendarPageBoundsNavButtons 覆盖页边界处按钮禁用 / 不可点、键盘
// 跨月不越界、相邻月越界格按禁用日处理、未越界的相邻月格仍切月 + 选中。
func TestUIUXCalendarPageBoundsNavButtons(t *testing.T) {
	l := loc()
	day := calcSig(2026, time.December, 10)
	var changes []time.Time
	tt := calcNewTester(t, 620, func() {
		Calendar(day,
			CalendarMinPage(calcMonth(2026, time.December)),
			CalendarMaxPage(calcMonth(2027, time.February)),
			CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
		)
	})
	calcWantTitle(t, tt, "2026年12月")

	// min 边界：上一年 / 上个月禁用，下个月可用，下一年越界禁用。
	for _, tc := range []struct {
		name     string
		disabled bool
	}{
		{l.CalendarPrevYear, true},
		{l.CalendarPrevMonth, true},
		{l.CalendarNextMonth, false},
		{l.CalendarNextYear, true},
	} {
		b := calcButton(t, tt, tc.name)
		if b.Disabled != tc.disabled || b.Focusable == tc.disabled {
			t.Errorf("min 边界处按钮 %q：Disabled=%v Focusable=%v，want disabled=%v", tc.name, b.Disabled, b.Focusable, tc.disabled)
		}
	}
	// 点击禁用按钮：不改页、不回调。
	tt.ClickAt(calcButton(t, tt, l.CalendarPrevMonth).Bounds.Center())
	tt.Frame()
	tt.ClickAt(calcButton(t, tt, l.CalendarPrevYear).Bounds.Center())
	tt.Frame()
	calcWantTitle(t, tt, "2026年12月")
	if len(changes) != 0 {
		t.Fatalf("点击边界禁用按钮不应触发页变化：%v", changes)
	}

	// min 页（2026-12）网格中的前导相邻月 2026-11-29 / 11-30 属于越界页：禁用。
	for _, iso := range []string{"2026-11-29", "2026-11-30"} {
		cell := calendarExtCell(t, tt, iso)
		if !cell.Disabled || cell.Focusable {
			t.Errorf("越出 minPage 的相邻月格 %s 应 Disabled 不可聚焦：%+v", iso, cell)
		}
		tt.ClickAt(cell.Bounds.Center())
		tt.Frame()
		calcWantTitle(t, tt, "2026年12月")
		if day.Get().Month() != time.December || day.Get().Day() != 10 {
			t.Errorf("点击越界相邻月格 %s 不应选中 / 切页：day=%v", iso, day.Get())
		}
	}
	if len(changes) != 0 {
		t.Fatalf("点击越界相邻月格不应触发页变化：%v", changes)
	}

	// 键盘在 min 页：2026-12-01 左移目标是 2026-11-30（越界页）→ 焦点不动。
	if err := tt.Focus("2026-12-01"); err != nil {
		t.Fatalf("聚焦 2026-12-01 失败: %v", err)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	calcWantTitle(t, tt, "2026年12月")
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-01"); !ok || !info.Focused {
		t.Fatalf("min 页左移越界后焦点应留在 2026-12-01：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if day.Get().Year() != 2026 || day.Get().Month() != time.December || day.Get().Day() != 1 {
		t.Fatalf("Enter 应选中焦点日 2026-12-01：day=%v", day.Get())
	}

	// 翻到 max 页（2027-02）：下个月 / 下一年禁用。
	for i := 0; i < 2; i++ {
		if err := tt.Click(l.CalendarNextMonth); err != nil {
			t.Fatalf("点击下个月失败: %v", err)
		}
		tt.Frame()
	}
	calcWantTitle(t, tt, "2027年2月")
	if len(changes) != 2 || !changes[0].Equal(calcMonth(2027, time.January)) || !changes[1].Equal(calcMonth(2027, time.February)) {
		t.Fatalf("翻到 max 页应回调两次（Jan、Feb），got %v", changes)
	}
	for _, name := range []string{l.CalendarNextMonth, l.CalendarNextYear} {
		b := calcButton(t, tt, name)
		if !b.Disabled || b.Focusable {
			t.Errorf("max 边界处 %q 应禁用不可聚焦：%+v", name, b)
		}
	}
	tt.ClickAt(calcButton(t, tt, l.CalendarNextMonth).Bounds.Center())
	tt.Frame()
	tt.ClickAt(calcButton(t, tt, l.CalendarNextYear).Bounds.Center())
	tt.Frame()
	calcWantTitle(t, tt, "2027年2月")
	if len(changes) != 2 {
		t.Fatalf("点击 max 边界禁用按钮不应触发页变化：%v", changes)
	}

	// 尾随相邻月 2027-03-01 越出 maxPage：禁用、不可点。
	mar := calendarExtCell(t, tt, "2027-03-01")
	if !mar.Disabled || mar.Focusable {
		t.Errorf("越出 maxPage 的相邻月格 2027-03-01 应 Disabled 不可聚焦：%+v", mar)
	}
	tt.ClickAt(mar.Bounds.Center())
	tt.Frame()
	calcWantTitle(t, tt, "2027年2月")
	if len(changes) != 2 {
		t.Fatalf("点击越界尾随相邻月格不应触发页变化：%v", changes)
	}

	// 键盘在 max 页：2027-02-28 右移目标是 2027-03-01（越界页）→ 不动。
	if err := tt.Focus("2027-02-28"); err != nil {
		t.Fatalf("聚焦 2027-02-28 失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	calcWantTitle(t, tt, "2027年2月")
	if info, ok := tt.AccessByRole(ui.RoleButton, "2027-02-28"); !ok || !info.Focused {
		t.Fatalf("max 页右移越界后焦点应留在 2027-02-28：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if y, m, d := day.Get().Date(); y != 2027 || m != time.February || d != 28 {
		t.Fatalf("Enter 应选中 2027-02-28：day=%v", day.Get())
	}

	// 未越界的相邻月格 2027-01-31（属于页范围内）仍可点击：切到 Jan 并选中。
	jan := calendarExtCell(t, tt, "2027-01-31")
	if jan.Disabled || !jan.Focusable {
		t.Fatalf("页范围内的相邻月格 2027-01-31 应可选可聚焦：%+v", jan)
	}
	tt.ClickAt(jan.Bounds.Center())
	tt.Frame()
	tt.Frame()
	calcWantTitle(t, tt, "2027年1月")
	if y, m, d := day.Get().Date(); y != 2027 || m != time.January || d != 31 {
		t.Errorf("点击页范围内相邻月格应切页并选中 2027-01-31：day=%v", day.Get())
	}
	if len(changes) != 3 || !changes[2].Equal(calcMonth(2027, time.January)) {
		t.Errorf("点击页范围内相邻月格应新增一次页变化 Jan：%v", changes)
	}
}

// TestUIUXCalendarPageBoundsWithDateBounds 覆盖页范围与 min/max 日期、
// shouldDisableDate 的组合：各自约束、导航目标需同时满足；谓词不 gate 翻页；
// 未配置页范围时旧 min/max 日期交互保持；反转日期范围使目标月不可达。
func TestUIUXCalendarPageBoundsWithDateBounds(t *testing.T) {
	l := loc()
	t.Run("page and date bounds gate nav, cells intersect", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		seen := map[string]bool{}
		pred := func(d time.Time) bool {
			seen[d.Format("2006-01-02")] = true
			iso := d.Format("2006-01-02")
			return iso == "2026-12-15" || iso == "2027-01-10"
		}
		var changes []time.Time
		tt := calcNewTester(t, 620, func() {
			Calendar(day,
				CalendarMinPage(calcMonth(2026, time.November)),
				CalendarMaxPage(calcMonth(2027, time.February)),
				CalendarMinDate(calcDay(2026, time.December, 8)),
				CalendarMaxDate(calcDay(2027, time.January, 16)),
				CalendarShouldDisableDate(pred),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
			)
		})
		calcWantTitle(t, tt, "2026年12月")
		if len(seen) != 42 {
			t.Errorf("组合场景谓词应仍收到 42 个渲染格，got %d", len(seen))
		}
		// Dec：上个月目标 2026-11 与 [Dec8, Jan16] 无交集 → 禁用；下个月 Jan 可达。
		for _, tc := range []struct {
			name     string
			disabled bool
		}{
			{l.CalendarPrevMonth, true},
			{l.CalendarNextMonth, false},
			{l.CalendarPrevYear, true},
			{l.CalendarNextYear, true},
		} {
			b := calcButton(t, tt, tc.name)
			if b.Disabled != tc.disabled {
				t.Errorf("Dec 组合边界 %q Disabled=%v want %v", tc.name, b.Disabled, tc.disabled)
			}
		}
		for _, tc := range []struct {
			iso      string
			disabled bool
		}{
			{"2026-12-05", true},  // < minDate
			{"2026-12-08", false}, // minDate 含当天
			{"2026-12-10", false},
			{"2026-12-15", true}, // 谓词
			{"2026-12-20", false},
			{"2026-12-31", false},
			{"2027-01-01", false},
		} {
			info := calendarExtCell(t, tt, tc.iso)
			if info.Disabled != tc.disabled {
				t.Errorf("Dec 组合 %s：Disabled=%v want %v", tc.iso, info.Disabled, tc.disabled)
			}
			if tc.disabled && info.Focusable {
				t.Errorf("Dec 组合 %s 禁用时不应可聚焦：%+v", tc.iso, info)
			}
		}
		if err := tt.Click(l.CalendarNextMonth); err != nil {
			t.Fatalf("点击下个月失败: %v", err)
		}
		tt.Frame()
		calcWantTitle(t, tt, "2027年1月")
		if len(changes) != 1 || !changes[0].Equal(calcMonth(2027, time.January)) {
			t.Fatalf("Dec→Jan 应回调一次：%v", changes)
		}
		// Jan：下个月目标 Feb 与 [Dec8, Jan16] 无交集 → 禁用；上个月 Dec 可达。
		if b := calcButton(t, tt, l.CalendarNextMonth); !b.Disabled || b.Focusable {
			t.Errorf("Jan 的下个月（Feb 越出日期范围）应禁用：%+v", b)
		}
		if b := calcButton(t, tt, l.CalendarPrevMonth); b.Disabled {
			t.Errorf("Jan 的上个月（Dec 可达）应可用：%+v", b)
		}
		for _, tc := range []struct {
			iso      string
			disabled bool
		}{
			{"2027-01-01", false},
			{"2027-01-10", true},  // 谓词
			{"2027-01-16", false}, // maxDate 含当天
			{"2027-01-17", true},  // > maxDate
		} {
			info := calendarExtCell(t, tt, tc.iso)
			if info.Disabled != tc.disabled {
				t.Errorf("Jan 组合 %s：Disabled=%v want %v", tc.iso, info.Disabled, tc.disabled)
			}
		}
		if err := tt.Click(l.CalendarPrevMonth); err != nil {
			t.Fatalf("点击上个月失败: %v", err)
		}
		tt.Frame()
		calcWantTitle(t, tt, "2026年12月")
		if len(changes) != 2 || !changes[1].Equal(calcMonth(2026, time.December)) {
			t.Errorf("Jan→Dec 应回调一次：%v", changes)
		}
	})

	t.Run("initial page outside date range not clamped by dates", func(t *testing.T) {
		day := calcSig(2026, time.November, 10)
		tt := calcNewTester(t, 620, func() {
			Calendar(day,
				CalendarMinPage(calcMonth(2026, time.November)),
				CalendarMaxPage(calcMonth(2027, time.February)),
				CalendarMinDate(calcDay(2026, time.December, 8)),
				CalendarMaxDate(calcDay(2027, time.January, 16)),
			)
		})
		calcWantTitle(t, tt, "2026年11月")
		for _, iso := range []string{"2026-11-01", "2026-11-15", "2026-11-30"} {
			info := calendarExtCell(t, tt, iso)
			if !info.Disabled || info.Focusable {
				t.Errorf("日期范围外的初始页 %s 应禁用：%+v", iso, info)
			}
		}
		if b := calcButton(t, tt, l.CalendarPrevMonth); !b.Disabled {
			t.Errorf("Nov 的上个月 Oct 越出 minPage，应禁用：%+v", b)
		}
		if b := calcButton(t, tt, l.CalendarNextMonth); b.Disabled {
			t.Errorf("Nov 的下个月 Dec 可达（页范围 + 日期范围交集），应可用：%+v", b)
		}
		if err := tt.Click(l.CalendarNextMonth); err != nil {
			t.Fatalf("点击下个月失败: %v", err)
		}
		tt.Frame()
		calcWantTitle(t, tt, "2026年12月")
		if err := tt.Click("2026-12-10"); err != nil {
			t.Fatalf("点击 Dec 内可选日失败: %v", err)
		}
		tt.Frame()
		if day.Get().Month() != time.December || day.Get().Day() != 10 {
			t.Errorf("切到 Dec 后 12-10 应可选：day=%v", day.Get())
		}
	})

	t.Run("predicate does not gate navigation", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		var changes []time.Time
		allDecDisabled := func(d time.Time) bool {
			return d.Year() == 2026 && d.Month() == time.December
		}
		tt := calcNewTester(t, 620, func() {
			Calendar(day,
				CalendarMinPage(calcMonth(2026, time.December)),
				CalendarMaxPage(calcMonth(2027, time.February)),
				CalendarShouldDisableDate(allDecDisabled),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
			)
		})
		if b := calcButton(t, tt, l.CalendarNextMonth); b.Disabled {
			t.Fatalf("谓词禁用整月不应禁用下个月按钮：%+v", b)
		}
		if info := calendarExtCell(t, tt, "2026-12-10"); !info.Disabled || info.Focusable {
			t.Fatalf("谓词禁用的选中日应 Selected+Disabled 不可聚焦：%+v", info)
		}
		if err := tt.Click(l.CalendarNextMonth); err != nil {
			t.Fatalf("点击下个月失败: %v", err)
		}
		tt.Frame()
		calcWantTitle(t, tt, "2027年1月")
		if len(changes) != 1 {
			t.Fatalf("谓词禁用 Dec 也应能翻到 Jan 并回调一次：%v", changes)
		}
		if err := tt.Click("2027-01-15"); err != nil {
			t.Fatalf("Jan 的 15 日不受谓词禁用，应可点: %v", err)
		}
		tt.Frame()
		if y, m, d := day.Get().Date(); y != 2027 || m != time.January || d != 15 {
			t.Errorf("Jan 15 应被选中：day=%v", day.Get())
		}
	})

	t.Run("date bounds alone keep old navigation", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		var changes []time.Time
		tt := calcNewTester(t, 620, func() {
			Calendar(day,
				CalendarMinDate(calcDay(2026, time.December, 8)),
				CalendarMaxDate(calcDay(2026, time.December, 16)),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
			)
		})
		calcWantTitle(t, tt, "2026年12月")
		for _, name := range []string{l.CalendarPrevMonth, l.CalendarNextMonth, l.CalendarPrevYear, l.CalendarNextYear} {
			if b := calcButton(t, tt, name); b.Disabled || !b.Focusable {
				t.Errorf("未配置页范围时旧日期 min/max 不应禁用 %q：%+v", name, b)
			}
		}
		if err := tt.Click(l.CalendarNextMonth); err != nil {
			t.Fatalf("旧行为下点下个月应可用: %v", err)
		}
		tt.Frame()
		calcWantTitle(t, tt, "2027年1月")
		if len(changes) != 1 || !changes[0].Equal(calcMonth(2027, time.January)) {
			t.Errorf("旧行为翻月仍应回调一次：%v", changes)
		}
		if info := calendarExtCell(t, tt, "2027-01-01"); !info.Disabled {
			t.Errorf("翻到 Jan 后日期仍应按 maxDate 禁用：%+v", info)
		}
	})

	t.Run("inverted date bounds make no page reachable", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		tt := calcNewTester(t, 620, func() {
			Calendar(day,
				CalendarMinPage(calcMonth(2026, time.December)),
				CalendarMaxPage(calcMonth(2027, time.February)),
				CalendarMinDate(calcDay(2027, time.January, 20)),
				CalendarMaxDate(calcDay(2027, time.January, 10)),
			)
		})
		calcWantTitle(t, tt, "2026年12月")
		for _, name := range []string{
			l.CalendarPrevMonth, l.CalendarNextMonth,
			l.CalendarPrevYear, l.CalendarNextYear,
		} {
			b := calcButton(t, tt, name)
			if !b.Disabled || b.Focusable {
				t.Errorf("minDate>maxDate 空日期区间下 %q 应禁用：%+v", name, b)
			}
		}
		tt.ClickAt(calcButton(t, tt, l.CalendarNextMonth).Bounds.Center())
		tt.Frame()
		calcWantTitle(t, tt, "2026年12月")
		if info := calendarExtCell(t, tt, "2026-12-10"); !info.Disabled {
			t.Errorf("空日期区间下全部日期应禁用：%+v", info)
		}
	})
}

// TestUIUXCalendarOnMonthChangePageBounds 覆盖页变化回调（本地已是
// CalendarOnMonthChange，不再重复新增 OnPageChange）：
// 初始不调用；只有可见页实际变化才一次；参数为变化后月份 1 日 00:00；
// 边界禁用点击 / 到达边界后不调用；外部 CalendarMonth Set 不调用；仅 Calendar
// / CalendarRange 适用。
func TestUIUXCalendarOnMonthChangePageBounds(t *testing.T) {
	l := loc()
	day := calcSig(2026, time.December, 10)
	month := ui.NewSignal(calcMonth(2026, time.December))
	var changes []time.Time
	tt := calcNewTester(t, 620, func() {
		Calendar(day,
			CalendarMonth(month),
			CalendarMinPage(calcMonth(2026, time.December)),
			CalendarMaxPage(calcMonth(2027, time.January)),
			CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
		)
	})
	calcWantTitle(t, tt, "2026年12月")
	if len(changes) != 0 {
		t.Fatalf("初始挂载不应调用页变化回调：%v", changes)
	}
	// 点击禁用（min 页的上个月）：不调用。
	tt.ClickAt(calcButton(t, tt, l.CalendarPrevMonth).Bounds.Center())
	tt.Frame()
	if len(changes) != 0 {
		t.Fatalf("点击边界禁用按钮不应调用：%v", changes)
	}
	// 实际翻到 Jan：恰好一次，参数为月初零点（本地时区）。
	if err := tt.Click(l.CalendarNextMonth); err != nil {
		t.Fatalf("点击下个月失败: %v", err)
	}
	tt.Frame()
	if len(changes) != 1 {
		t.Fatalf("实际翻页应恰好调用一次，got %v", changes)
	}
	ch := changes[0]
	if y, m, d := ch.Date(); y != 2027 || m != time.January || d != 1 {
		t.Errorf("页变化参数应为 2027-01-01，got %v", ch)
	}
	if ch.Hour() != 0 || ch.Minute() != 0 || ch.Second() != 0 || ch.Nanosecond() != 0 {
		t.Errorf("页变化参数应为 00:00:00 无纳秒，got %v", ch)
	}
	if ch.Location() != time.Local {
		t.Errorf("页变化参数 Location 应沿用网格时区 time.Local，got %v", ch.Location())
	}
	// 到达 max 页后点击禁用下个月：不调用。
	tt.ClickAt(calcButton(t, tt, l.CalendarNextMonth).Bounds.Center())
	tt.Frame()
	if len(changes) != 1 {
		t.Fatalf("边界禁用点击不应调用：%v", changes)
	}
	// 外部直接 Set CalendarMonth：不调用。
	month.Set(calcMonth(2026, time.December))
	tt.Frame()
	tt.Frame()
	calcWantTitle(t, tt, "2026年12月")
	if len(changes) != 1 {
		t.Fatalf("外部 Set CalendarMonth 不应调用：%v", changes)
	}
	// 再次内置翻到 Jan：再恰好一次。
	if err := tt.Click(l.CalendarNextMonth); err != nil {
		t.Fatalf("再次点击下个月失败: %v", err)
	}
	tt.Frame()
	if len(changes) != 2 || !changes[1].Equal(changes[0]) {
		t.Fatalf("第二次实际翻到 Jan 应再调用一次同参数：%v", changes)
	}
}

// calcCellColorCount 在日期格内部（避开 2 DIP 内边距与圆角边）统计近似颜色像素。
func calcCellColorCount(tt *ui.Tester, cell ui.AccessInfo, c s.Color, tol int) int {
	return caldColorCount(tt, caldInset(cell.Bounds, 5), c, tol)
}

// TestUIUXCalendarRenderDateCalendar 覆盖 Calendar / CalendarRange 共用的
// 42 格 RenderDate 契约：
//   - 对全部 42 格（含相邻月、选中、今日、禁用格）调用，参数为网格 Location
//     的 00:00:00 无纳秒；替换数字但不改朗读名 / 选中 / 禁用 / 今日语义；
//   - 默认继承原数字文字色：选中可选白字、禁用 Light、可选今日 Primary、
//     相邻月 Light；选中底 / 圆角保留；
//   - 点击 / 方向键跳过禁用 / Enter 仍走原日期格；已选禁用仍 Light + 主色底。
func TestUIUXCalendarRenderDateCalendar(t *testing.T) {
	tok := Light()
	loc := time.FixedZone("UTC+8", 8*3600)
	day := ui.NewSignal(time.Date(2026, time.December, 10, 13, 45, 30, 987654321, loc))
	today := time.Date(2026, time.December, 15, 0, 0, 0, 0, loc)
	seen := map[string]int{}
	var bad []string
	var chosen []time.Time
	tt := calcNewTester(t, 620, func() {
		Calendar(day,
			CalendarToday(today),
			CalendarMinDate(time.Date(2026, time.December, 8, 0, 0, 0, 0, loc)),
			CalendarMaxDate(time.Date(2027, time.January, 5, 0, 0, 0, 0, loc)),
			CalendarShouldDisableDate(caldDisabledSet("2026-12-12")),
			CalendarRenderDate(func(d time.Time) ui.Element {
				seen[d.Format("2006-01-02")]++
				if d.Hour() != 0 || d.Minute() != 0 || d.Second() != 0 || d.Nanosecond() != 0 || d.Location() != loc {
					bad = append(bad, fmt.Sprintf("%v", d))
				}
				return ui.Text(fmt.Sprintf("日%02d", d.Day()))
			}),
			CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
		)
	})
	if len(bad) != 0 {
		t.Fatalf("RenderDate 应收到网格 Location 的本地 00:00:00 无纳秒日期（前 3 个）：%v", bad[:min(3, len(bad))])
	}
	for _, iso := range []string{"2026-11-29", "2026-11-30", "2026-12-01", "2026-12-12", "2026-12-15", "2026-12-20", "2026-12-31", "2027-01-09"} {
		if seen[iso] == 0 {
			t.Errorf("RenderDate 未收到日期格 %s", iso)
		}
	}
	if len(seen) != 42 {
		t.Errorf("CalendarRenderDate 初始应覆盖 42 个不同日期格，got %d", len(seen))
	}
	if !tt.HasExactText("日10") || !tt.HasExactText("日12") || !tt.HasExactText("日30") {
		t.Errorf("自定义日期内容应显示（含相邻月）；texts=%q", tt.Texts()[:min(12, len(tt.Texts()))])
	}
	if tt.HasExactText("10") {
		t.Errorf("自定义 RenderDate 已替换 12-10 的默认数字 10，不应仍出现精确文本 10")
	}

	// 语义：朗读名仍为 ISO（默认），选中 / 禁用 / 可聚焦不变。
	sel := calendarExtCell(t, tt, "2026-12-10")
	if !sel.Selected || sel.Disabled || !sel.Focusable {
		t.Fatalf("RenderDate 后 12-10 应仍为可选 Selected 可聚焦：%+v", sel)
	}
	if n := calcCellColorCount(tt, sel, tok.Primary, 3); n == 0 {
		t.Errorf("选中格 12-10 应保留主色选中底")
	}
	if n := calcCellColorCount(tt, sel, tok.TextLightSolid, 1); n == 0 {
		t.Errorf("选中可选格的自定义文本应默认继承白字 TextLightSolid")
	}
	if n := calcCellColorCount(tt, sel, tok.Text, 2); n != 0 {
		t.Errorf("选中可选格不应出现正文深色 Text（自定义文本应继承白字），got %d", n)
	}

	dis := calendarExtCell(t, tt, "2026-12-12")
	if !dis.Disabled || dis.Focusable || dis.Selected {
		t.Fatalf("RenderDate 后谓词禁用格 12-12 应 Disabled 不可聚焦未选中：%+v", dis)
	}
	if n := calcCellColorCount(tt, dis, tok.Light, 2); n == 0 {
		t.Errorf("禁用格的自定义文本应默认继承 Light 弱色")
	}
	if n := calcCellColorCount(tt, dis, tok.Text, 2); n != 0 {
		t.Errorf("禁用格不应显示正文深色 Text，got %d", n)
	}

	todayCell := calendarExtCell(t, tt, "2026-12-15")
	if todayCell.Disabled || todayCell.Selected {
		t.Fatalf("今日 12-15 应为未选中可选格：%+v", todayCell)
	}
	if n := calcCellColorCount(tt, todayCell, tok.Primary, 3); n == 0 {
		t.Errorf("可选今日格的自定义文本应默认继承 Primary 主色")
	}

	adj := calendarExtCell(t, tt, "2027-01-03")
	if adj.Disabled || !adj.Focusable {
		t.Fatalf("相邻月 2027-01-03（在日期范围内、被 RenderDate 渲染）应仍可选可聚焦：%+v", adj)
	}
	if n := calcCellColorCount(tt, adj, tok.Light, 2); n == 0 {
		t.Errorf("相邻月格的自定义文本应默认继承 Light 弱色")
	}
	if pre := calendarExtCell(t, tt, "2026-11-30"); !pre.Disabled {
		t.Errorf("minDate 之前的相邻月 2026-11-30 应 Disabled：%+v", pre)
	}
	out := calendarExtCell(t, tt, "2026-12-05")
	if !out.Disabled {
		t.Fatalf("12-05 在 minDate 之外应仍禁用：%+v", out)
	}
	if n := calcCellColorCount(tt, out, tok.Light, 2); n == 0 {
		t.Errorf("minDate 外禁用格的自定义文本应默认继承 Light")
	}

	// 点击：按原读写名 / 命中选中，写回信号并回调。
	if err := tt.Click("2026-12-14"); err != nil {
		t.Fatalf("点击带 RenderDate 的 12-14 失败: %v", err)
	}
	tt.Frame()
	if len(chosen) != 1 || chosen[0].Day() != 14 || day.Get().Day() != 14 {
		t.Fatalf("RenderDate 不应阻断点击选中 / 回调：chosen=%v day=%v", chosen, day.Get())
	}
	if !tt.HasExactText("日14") {
		t.Errorf("选中后自定义日期内容仍应显示")
	}
	if info := calendarExtCell(t, tt, "2026-12-14"); !info.Selected || info.Disabled {
		t.Errorf("12-14 选中后应 Selected 非 Disabled：%+v", info)
	}

	// 键盘：方向键跳过谓词禁用 12-12；Enter 选中焦点日。
	if err := tt.Focus("2026-12-14"); err != nil {
		t.Fatalf("聚焦 12-14 失败: %v", err)
	}
	tt.Key(0, ui.KeyLeft) // 12-13
	tt.Frame()
	tt.Key(0, ui.KeyLeft) // 12-12 被谓词禁用 → 跳过到 12-11
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-11"); !ok || !info.Focused {
		t.Fatalf("左移应跳过禁用 12-12 聚焦 12-11：ok=%v info=%+v", ok, info)
	}
	if day.Get().Day() != 14 {
		t.Fatalf("方向键只移焦点不应改值：day=%v", day.Get())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(chosen) != 2 || chosen[1].Day() != 11 || day.Get().Day() != 11 {
		t.Fatalf("Enter 应选中 12-11 并回调：chosen=%v day=%v", chosen, day.Get())
	}

	// 外部 Set 到禁用日 12-12：仍 Selected + Disabled，主色底保留，自定义文本 Light。
	day.Set(time.Date(2026, time.December, 12, 0, 0, 0, 0, loc))
	tt.Frame()
	selDis := calendarExtCell(t, tt, "2026-12-12")
	if !selDis.Selected || !selDis.Disabled || selDis.Focusable {
		t.Fatalf("外部 Set 禁用日应保留 Selected + Disabled 不可聚焦：%+v", selDis)
	}
	if n := calcCellColorCount(tt, selDis, tok.Primary, 3); n == 0 {
		t.Errorf("已选禁用格应保留主色底")
	}
	if n := calcCellColorCount(tt, selDis, tok.Light, 2); n == 0 {
		t.Errorf("已选禁用格的自定义文本应默认继承 Light")
	}
	if n := calcCellColorCount(tt, selDis, tok.TextLightSolid, 1); n != 0 {
		t.Errorf("已选禁用格不应仍为白字，got %d", n)
	}
	tt.ClickAt(selDis.Bounds.Center())
	tt.Frame()
	if len(chosen) != 2 || day.Get().Day() != 12 {
		t.Fatalf("已选禁用格即使有自定义内容也不可点：chosen=%v day=%v", chosen, day.Get())
	}
}

// TestUIUXCalendarRenderDateLabelAndAria 覆盖 RenderDate 与 RenderLabel 共存、
// CalendarDayAriaLabel 朗读名不被覆盖、以及节点显式颜色/字号覆盖继承值
// （选中底与格布局仍保留）。
func TestUIUXCalendarRenderDateLabelAndAria(t *testing.T) {
	t.Run("render label and custom aria coexist", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		tt := calcNewTester(t, 680, func() {
			Calendar(day,
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarDayAriaLabel(func(d time.Time) string { return fmt.Sprintf("格%d日", d.Day()) }),
				CalendarRenderDate(func(d time.Time) ui.Element { return ui.Text(fmt.Sprintf("日%02d", d.Day())) }),
				CalendarRenderLabel(func(d time.Time) ui.Element {
					if d.Day() == 10 {
						return ui.Text("标签十")
					}
					return ui.Element{}
				}),
			)
		})
		cell := calendarExtCell(t, tt, "格10日")
		if !cell.Selected || !tt.HasExactText("日10") || !tt.HasExactText("标签十") {
			t.Fatalf("RenderDate / RenderLabel / 自定义朗读名应共存：cell=%+v texts=%q", cell, tt.Texts()[:min(15, len(tt.Texts()))])
		}
		dateRect, ok := tt.Find("日10")
		labelRect, okLabel := tt.Find("标签十")
		if !ok || !okLabel {
			t.Fatalf("日期数字与标签都应可定位：date=%v label=%v", ok, okLabel)
		}
		if !calendarExtWithin(dateRect, cell.Bounds) || !calendarExtWithin(labelRect, cell.Bounds) {
			t.Errorf("RenderDate 数字与 RenderLabel 标签都应位于日期格内：date=%+v label=%+v cell=%+v", dateRect, labelRect, cell.Bounds)
		}
		if labelRect.Y <= dateRect.Y {
			t.Errorf("RenderLabel 标签应在 RenderDate 数字下方：label.Y=%v date.Y=%v", labelRect.Y, dateRect.Y)
		}
		// 朗读名仍取 CalendarDayAriaLabel；默认 ISO 不出现。
		if _, ok := tt.AccessByRole(ui.RoleButton, "2026-12-10"); ok {
			t.Error("自定义 CalendarDayAriaLabel 后 RenderDate 不应把朗读名改回 ISO 日期")
		}
		if err := tt.Click("格14日"); err != nil {
			t.Fatalf("按自定义朗读名点击 14 日失败: %v", err)
		}
		tt.Frame()
		if day.Get().Day() != 14 {
			t.Fatalf("点击自定义朗读名日期格应选中 14：day=%v", day.Get())
		}
		if info, ok := tt.AccessByRole(ui.RoleButton, "格14日"); !ok || !info.Selected {
			t.Errorf("12-14 选中后自定义朗读名应保留且 Selected：ok=%v info=%+v", ok, info)
		}
	})

	t.Run("explicit color and size override inherited styles", func(t *testing.T) {
		tok := Light()
		day := calcSig(2026, time.December, 10)
		big := func(d time.Time) ui.Element {
			if d.Day() == 10 {
				// 选中格上显式指定正文色与更大字号，覆盖槽位继承的白字 / 默认字号。
				return ui.Text("M").Style(s.TextColor(tok.Text), s.FontSize(30))
			}
			return ui.Element{}
		}
		tt := calcNewTester(t, 620, func() {
			Calendar(day, CalendarToday(calcDay(2026, time.December, 12)), CalendarRenderDate(big))
		})
		sel := calendarExtCell(t, tt, "2026-12-10")
		if !sel.Selected || sel.Disabled {
			t.Fatalf("12-10 应仍为选中可选格：%+v", sel)
		}
		if n := calcCellColorCount(tt, sel, tok.Primary, 3); n == 0 {
			t.Errorf("显式文字色不应破坏选中主色底")
		}
		if n := calcCellColorCount(tt, sel, tok.Text, 2); n == 0 {
			t.Errorf("显式 TextColor 应覆盖继承的选中白字")
		}
		if n := calcCellColorCount(tt, sel, tok.TextLightSolid, 1); n != 0 {
			t.Errorf("显式 TextColor 后选中格不应仍为白字，got %d", n)
		}
		bigRect, ok := tt.Find("M")
		if !ok {
			t.Fatal("自定义大字节点 M 应可定位")
		}
		// 对照：默认数字 10 的字形高度。
		def := calcNewTester(t, 620, func() {
			Calendar(calcSig(2026, time.December, 10), CalendarToday(calcDay(2026, time.December, 12)))
		})
		defRect, ok := def.Find("10")
		if !ok {
			t.Fatal("对照默认数字 10 应可定位")
		}
		if bigRect.H <= defRect.H {
			t.Errorf("显式 FontSize 应覆盖继承字号：big=%v default=%v", bigRect, defRect)
		}
		// 其余格返回零值仍走默认数字（12-14 可见）。
		if !tt.HasExactText("14") {
			t.Errorf("未自定义的 12-14 应回退默认数字 14；texts=%q", tt.Texts()[:min(12, len(tt.Texts()))])
		}
	})

	t.Run("icon without explicit color inherits state color", func(t *testing.T) {
		// 实心 10×10 SVG 用 currentColor：未显式 IconColor 时应继承日期数字槽的
		// 文字色（选中可选格 = TextLightSolid 白），底部选中主色底不受影响。
		tok := Light()
		const starSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10"><rect width="10" height="10" fill="currentColor"/></svg>`
		day := calcSig(2026, time.December, 10)
		tt := calcNewTester(t, 620, func() {
			Calendar(day,
				CalendarToday(calcDay(2026, time.December, 12)),
				CalendarRenderDate(func(d time.Time) ui.Element {
					if d.Day() == 10 {
						return Icon(starSVG, IconSizeDIP(10))
					}
					return ui.Element{}
				}),
			)
		})
		sel := calendarExtCell(t, tt, "2026-12-10")
		if !sel.Selected || sel.Disabled {
			t.Fatalf("12-10 应仍为选中可选格：%+v", sel)
		}
		if n := calcCellColorCount(tt, sel, tok.Primary, 3); n == 0 {
			t.Errorf("Icon 自定义内容不应破坏选中主色底")
		}
		if n := calcCellColorCount(tt, sel, tok.TextLightSolid, 1); n == 0 {
			t.Errorf("未显式 IconColor 的 Icon 应继承选中格白字 TextLightSolid")
		}
		// 未返回自定义的日期格仍旧渲染默认数字。
		if !tt.HasExactText("14") {
			t.Errorf("其余日期格应回退默认数字")
		}
	})
}

// TestUIUXCalendarRenderDateRange 覆盖 CalendarRange 的 RenderDate：42 格调用、
// 跨月位置、区间选中底 / 圆角保留、中间禁用日仍 Selected+Disabled 且自定义文本
// 为 Light、端点可选日白字、点击重启区间并触发 OnRange。
func TestUIUXCalendarRenderDateRange(t *testing.T) {
	tok := Light()
	start := ui.NewSignal(calcDay(2026, time.December, 3))
	end := ui.NewSignal(calcDay(2026, time.December, 17))
	var ranges [][2]time.Time
	seen := map[string]int{}
	var bad []string
	tt := calcNewTester(t, 620, func() {
		CalendarRange(start, end,
			CalendarToday(calcDay(2026, time.December, 10)),
			CalendarShouldDisableDate(caldDisabledSet("2026-12-10")),
			CalendarRenderDate(func(d time.Time) ui.Element {
				seen[d.Format("2006-01-02")]++
				if d.Hour() != 0 || d.Minute() != 0 || d.Second() != 0 || d.Nanosecond() != 0 {
					bad = append(bad, fmt.Sprintf("%v", d))
				}
				return ui.Text(fmt.Sprintf("R%02d", d.Day()))
			}),
			CalendarOnRange(func(a, b time.Time) { ranges = append(ranges, [2]time.Time{a, b}) }),
		)
	})
	if len(bad) != 0 || len(seen) != 42 {
		t.Fatalf("CalendarRange RenderDate 应收到 42 个 00:00 无纳秒日期格：unique=%d bad=%d", len(seen), len(bad))
	}
	if seen["2026-11-29"] == 0 || seen["2027-01-09"] == 0 || seen["2026-12-03"] == 0 || seen["2026-12-17"] == 0 {
		t.Errorf("CalendarRange RenderDate 应覆盖相邻月与端点日期：%v", seen)
	}
	if !tt.HasExactText("R03") || !tt.HasExactText("R17") || !tt.HasExactText("R10") {
		t.Errorf("区间自定义日期内容应显示；texts=%q", tt.Texts()[:min(12, len(tt.Texts()))])
	}

	// 端点 12-03 可选选中：主色底 + 自定义白字。
	begin := calendarExtCell(t, tt, "2026-12-03")
	if !begin.Selected || begin.Disabled {
		t.Fatalf("区间起点 12-03 应 Selected 非 Disabled：%+v", begin)
	}
	if calcCellColorCount(tt, begin, tok.Primary, 3) == 0 || calcCellColorCount(tt, begin, tok.TextLightSolid, 1) == 0 {
		t.Errorf("区间端点应保留主色底与继承白字")
	}
	// 中间禁用日 12-10：Selected + Disabled，自定义文本 Light。
	midDis := calendarExtCell(t, tt, "2026-12-10")
	if !midDis.Selected || !midDis.Disabled || midDis.Focusable {
		t.Fatalf("区间中间禁用日 12-10 应 Selected + Disabled 不可聚焦：%+v", midDis)
	}
	if calcCellColorCount(tt, midDis, tok.Primary, 3) == 0 || calcCellColorCount(tt, midDis, tok.Light, 2) == 0 {
		t.Errorf("区间中间禁用日应保留主色底并用 Light 自定义文字")
	}
	if calcCellColorCount(tt, midDis, tok.TextLightSolid, 1) != 0 {
		t.Errorf("区间中间禁用日的自定义文字不应仍为白字")
	}
	// 中间可选日 12-12：Selected 非 Disabled，白字。
	midOK := calendarExtCell(t, tt, "2026-12-12")
	if !midOK.Selected || midOK.Disabled {
		t.Fatalf("区间中间可选日 12-12 应 Selected 非 Disabled：%+v", midOK)
	}
	if calcCellColorCount(tt, midOK, tok.Primary, 3) == 0 || calcCellColorCount(tt, midOK, tok.TextLightSolid, 1) == 0 {
		t.Errorf("区间中间可选日应保留主色底与继承白字")
	}

	// 点击区间外自定义日期内容 R20 开启新一轮；R24 完成 [20,24] 并回调。
	if err := tt.Click("R20"); err != nil {
		t.Fatalf("点击自定义内容 R20 失败: %v", err)
	}
	tt.Frame()
	if start.Get().Day() != 20 || end.Get().Day() != 20 || len(ranges) != 0 {
		t.Fatalf("点击 R20 应开启新一轮 [20,20] 且未回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}
	if err := tt.Click("R24"); err != nil {
		t.Fatalf("点击自定义内容 R24 失败: %v", err)
	}
	tt.Frame()
	if start.Get().Day() != 20 || end.Get().Day() != 24 || len(ranges) != 1 {
		t.Fatalf("点击 R24 应完成 [20,24] 并回调一次：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}
	if ranges[0][0].Day() != 20 || ranges[0][1].Day() != 24 {
		t.Errorf("OnRange 参数应为 12-20,12-24，got %v,%v", ranges[0][0], ranges[0][1])
	}
	// 区间完成后点击禁用自定义格 R10：不改值、不回调。
	disRect, ok := tt.Find("R10")
	if !ok {
		t.Fatal("禁用格自定义内容 R10 应仍显示")
	}
	tt.ClickAt(disRect.Center())
	tt.Frame()
	if start.Get().Day() != 20 || end.Get().Day() != 24 || len(ranges) != 1 {
		t.Fatalf("点击禁用自定义日期格不应改区间 / 回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}
}

// TestUIUXCalendarRenderDatePickerView 覆盖 CalendarPickerView /
// CalendarPickerViewRange 的 RenderDate：只对列表实际渲染的月内日期调用、
// 自定义文本继承选中 / 禁用 / 今日色、aria 仍为 ISO、点击 / 键盘 / 顶部标签
// 均保留。
func TestUIUXCalendarRenderDatePickerView(t *testing.T) {
	tok := Light()
	zone := time.FixedZone("UTC+7", 7*3600)
	t.Run("single", func(t *testing.T) {
		day := ui.NewSignal(time.Date(2026, time.December, 10, 15, 30, 0, 0, zone))
		today := time.Date(2026, time.December, 12, 0, 0, 0, 0, zone)
		seen := map[string]int{}
		var bad []string
		var chosen []time.Time
		tt := calcNewTester(t, 700, func() {
			CalendarPickerView(day,
				CalendarToday(today),
				CalendarMinDate(time.Date(2026, time.December, 1, 0, 0, 0, 0, zone)),
				CalendarMaxDate(time.Date(2027, time.January, 31, 0, 0, 0, 0, zone)),
				CalendarShouldDisableDate(caldDisabledSet("2026-12-12", "2026-12-13")),
				CalendarRenderDate(func(d time.Time) ui.Element {
					seen[d.Format("2006-01-02")]++
					if d.Hour() != 0 || d.Minute() != 0 || d.Second() != 0 || d.Nanosecond() != 0 || d.Location() != zone {
						bad = append(bad, fmt.Sprintf("%v", d))
					}
					return ui.Text(fmt.Sprintf("P%02d", d.Day()))
				}),
				CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
			)
		})
		if len(bad) != 0 {
			t.Fatalf("PickerView RenderDate 参数应为列表网格 Location 的 00:00:00（前 3 个）：%v", bad[:min(3, len(bad))])
		}
		if len(seen) != 62 {
			t.Errorf("PickerView 只应对渲染的两个月（2026-12 / 2027-01，共 62 日）调用 RenderDate，got %d", len(seen))
		}
		for _, iso := range []string{"2026-12-01", "2026-12-31", "2027-01-01", "2027-01-31"} {
			if seen[iso] == 0 {
				t.Errorf("PickerView RenderDate 未收到月内日期 %s", iso)
			}
		}
		if seen["2026-11-30"] != 0 || seen["2027-02-01"] != 0 {
			t.Errorf("PickerView 不渲染相邻月占位日，不应为它们调用 RenderDate")
		}
		if !tt.HasExactText("P10") || !tt.HasExactText("P15") {
			t.Errorf("PickerView 自定义日期内容应显示")
		}
		if tt.HasExactText("15") {
			t.Errorf("PickerView 自定义 RenderDate 应替换默认数字 15")
		}
		sel := calendarExtCell(t, tt, "2026-12-10")
		if !sel.Selected || sel.Disabled || !sel.Focusable {
			t.Fatalf("PickerView 初始选中日 12-10 应可选 Selected 可聚焦：%+v", sel)
		}
		if calcCellColorCount(tt, sel, tok.Primary, 3) == 0 || calcCellColorCount(tt, sel, tok.TextLightSolid, 1) == 0 {
			t.Errorf("PickerView 选中可选格应保留主色底与继承白字")
		}
		dis := calendarExtCell(t, tt, "2026-12-12")
		if !dis.Disabled || dis.Focusable {
			t.Fatalf("PickerView 禁用今日 12-12 应 Disabled 不可聚焦：%+v", dis)
		}
		if calcCellColorCount(tt, dis, tok.Light, 2) == 0 {
			t.Errorf("PickerView 禁用格的自定义文本应继承 Light")
		}
		// 顶部「今日」标签属于原格子，不由 RenderDate 替换；禁用时仍弱化保留。
		todayMark, ok := tt.Find("今日")
		if !ok {
			t.Fatalf("PickerView 禁用今日仍应保留顶部「今日」标签；texts=%q", tt.Texts()[:min(30, len(tt.Texts()))])
		}
		if !calendarExtWithin(todayMark, dis.Bounds) {
			t.Errorf("「今日」标签应位于 12-12 日期格内：mark=%+v cell=%+v", todayMark, dis.Bounds)
		}
		normal := calendarExtCell(t, tt, "2026-12-14")
		if calcCellColorCount(tt, normal, tok.Text, 2) == 0 {
			t.Errorf("PickerView 普通可选格的自定义文本应继承正文深色 Text")
		}
		// 点击自定义内容 P15：选中 / 回调，aria 仍为 ISO。
		if err := tt.Click("P15"); err != nil {
			t.Fatalf("点击 P15 失败: %v", err)
		}
		tt.Frame()
		if len(chosen) != 1 || chosen[0].Day() != 15 || day.Get().Day() != 15 {
			t.Fatalf("点击 P15 应选中并回调一次：chosen=%v day=%v", chosen, day.Get())
		}
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-15"); !ok || !info.Selected || info.Disabled {
			t.Errorf("RenderDate 后 2026-12-15 应以原 ISO 朗读名暴露且 Selected：ok=%v info=%+v", ok, info)
		}
		// 键盘：12-14 左移跳过被禁用的 12-13 / 12-12 到 12-11；Enter 选中。
		if err := tt.Focus("2026-12-14"); err != nil {
			t.Fatalf("聚焦 2026-12-14 失败: %v", err)
		}
		tt.Key(0, ui.KeyLeft)
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-11"); !ok || !info.Focused {
			t.Fatalf("PickerView 左移应跳过禁用 12-13 / 12-12 聚焦 12-11：ok=%v info=%+v", ok, info)
		}
		if day.Get().Day() != 15 {
			t.Fatalf("方向键只移焦点不应改值：day=%v", day.Get())
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(chosen) != 2 || chosen[1].Day() != 11 || day.Get().Day() != 11 {
			t.Fatalf("Enter 应选中 12-11 并回调：chosen=%v day=%v", chosen, day.Get())
		}
		if !tt.HasExactText("P11") {
			t.Errorf("选中 12-11 后自定义内容 P11 仍应显示")
		}
	})

	t.Run("range", func(t *testing.T) {
		start := ui.NewSignal(calcDay(2026, time.December, 3))
		end := ui.NewSignal(calcDay(2026, time.December, 17))
		var ranges [][2]time.Time
		seen := map[string]int{}
		var bad []string
		tt := calcNewTester(t, 700, func() {
			CalendarPickerViewRange(start, end,
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarShouldDisableDate(caldDisabledSet("2026-12-10")),
				CalendarRenderDate(func(d time.Time) ui.Element {
					seen[d.Format("2006-01-02")]++
					if d.Hour() != 0 || d.Minute() != 0 || d.Second() != 0 || d.Nanosecond() != 0 {
						bad = append(bad, fmt.Sprintf("%v", d))
					}
					return ui.Text(fmt.Sprintf("Q%02d", d.Day()))
				}),
				CalendarOnRange(func(a, b time.Time) { ranges = append(ranges, [2]time.Time{a, b}) }),
			)
		})
		if len(bad) != 0 || len(seen) != 31 {
			t.Fatalf("PickerViewRange RenderDate 应覆盖单月 31 日且参数 00:00：unique=%d bad=%d", len(seen), len(bad))
		}
		if !tt.HasExactText("Q03") || !tt.HasExactText("Q10") || !tt.HasExactText("Q17") {
			t.Errorf("PickerViewRange 自定义日期内容应显示")
		}
		// 中间禁用日 12-10：Selected + Disabled，自定义文本 Light。
		midDis := calendarExtCell(t, tt, "2026-12-10")
		if !midDis.Selected || !midDis.Disabled || midDis.Focusable {
			t.Fatalf("PickerViewRange 中间禁用日 12-10 应 Selected + Disabled 不可聚焦：%+v", midDis)
		}
		if calcCellColorCount(tt, midDis, tok.Light, 2) == 0 {
			t.Errorf("PickerViewRange 中间禁用日的自定义文字应继承 Light")
		}
		// 区间中间日保留浅主色（Primary 10%）底：左上角背景像素不应是纯 Background。
		p := tt.Image().RGBAAt(int(midDis.Bounds.X+3), int(midDis.Bounds.Y+3))
		if caldAbs(int(p.R)-int(tok.Background.R)) <= 1 &&
			caldAbs(int(p.G)-int(tok.Background.G)) <= 1 &&
			caldAbs(int(p.B)-int(tok.Background.B)) <= 1 {
			t.Errorf("PickerViewRange 中间禁用日应保留浅主色选中底，角落像素仍为 Background：%v", p)
		}
		// 区间端点 12-03 / 12-17 白字，中间可选日 12-09 深色字。
		for _, iso := range []string{"2026-12-03", "2026-12-17"} {
			c := calendarExtCell(t, tt, iso)
			if !c.Selected || calcCellColorCount(tt, c, tok.TextLightSolid, 1) == 0 {
				t.Errorf("PickerViewRange 端点 %s 应 Selected 并继承白字：%+v", iso, c)
			}
		}
		midOK := calendarExtCell(t, tt, "2026-12-09")
		if !midOK.Selected || midOK.Disabled {
			t.Fatalf("PickerViewRange 中间可选日 12-09 应 Selected 非 Disabled：%+v", midOK)
		}
		if calcCellColorCount(tt, midOK, tok.Text, 2) == 0 {
			t.Errorf("PickerViewRange 中间可选日的自定义文字应继承正文深色")
		}
		// 开始 / 结束顶部标签仍保留。
		for _, label := range []string{loc().CalendarStart, loc().CalendarEnd} {
			if !tt.HasExactText(label) {
				t.Errorf("PickerViewRange 顶部标签 %q 应保留（RenderDate 不替换）", label)
			}
		}
		// 点击自定义 Q20 → 开启新一轮；Q24 → 完成并回调一次。
		if err := tt.Click("Q20"); err != nil {
			t.Fatalf("点击 Q20 失败: %v", err)
		}
		tt.Frame()
		if err := tt.Click("Q24"); err != nil {
			t.Fatalf("点击 Q24 失败: %v", err)
		}
		tt.Frame()
		if start.Get().Day() != 20 || end.Get().Day() != 24 || len(ranges) != 1 {
			t.Fatalf("点击 Q20 / Q24 应形成 [20,24] 并回调一次：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		if ranges[0][0].Day() != 20 || ranges[0][1].Day() != 24 {
			t.Errorf("OnRange 参数应为 12-20,12-24，got %v,%v", ranges[0][0], ranges[0][1])
		}
	})
}

// TestUIUXCalendarRenderDatePicker 覆盖 CalendarPicker / CalendarPickerRange
// 弹层透传 RenderDate：草稿选择 / 确认回写 / 关闭重开 / 顶部「今日」标签均
// 保持旧语义，只替换数字视觉。
func TestUIUXCalendarRenderDatePicker(t *testing.T) {
	t.Run("single", func(t *testing.T) {
		open := ui.NewSignal(true)
		day := calcSig(2026, time.December, 10)
		var chosen []time.Time
		seen := map[string]int{}
		tt := calcPopupTester(t, 760, func() {
			CalendarPicker(open, day,
				CalendarTitle("选择日期"),
				CalendarToday(calcDay(2026, time.December, 12)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarRenderDate(func(d time.Time) ui.Element {
					seen[d.Format("2006-01-02")]++
					return ui.Text(fmt.Sprintf("T%02d", d.Day()))
				}),
				CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
			)
		})
		if len(seen) != 31 {
			t.Errorf("CalendarPicker 单日单月 RenderDate 应覆盖 31 日，got %d", len(seen))
		}
		if !tt.HasExactText("T10") || !tt.HasExactText("T15") || !tt.HasExactText("T12") {
			t.Errorf("CalendarPicker 自定义日期内容应显示")
		}
		// 顶部「今日」标签属于 PickerView 固定单元格内容，不被 RenderDate 替换。
		if !tt.HasExactText(loc().CalendarToday) {
			t.Errorf("CalendarPicker 应保留顶部「%s」标签", loc().CalendarToday)
		}
		if info := calendarExtCell(t, tt, "2026-12-10"); !info.Selected || info.Disabled {
			t.Fatalf("CalendarPicker 初始草稿 12-10 应 Selected：%+v", info)
		}
		// 点草稿 T15 不提前写回 / 回调；确认后才写回并回调一次。
		if err := tt.Click("T15"); err != nil {
			t.Fatalf("点击草稿 T15 失败: %v", err)
		}
		tt.Frame()
		if day.Get().Day() != 10 || len(chosen) != 0 {
			t.Fatalf("确认前不应写回 / 回调：day=%v chosen=%v", day.Get(), chosen)
		}
		conf := caldConfirm(t, tt)
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if open.Get() || day.Get().Day() != 15 || len(chosen) != 1 || chosen[0].Day() != 15 {
			t.Fatalf("确认后应写回 12-15 / 回调一次 / 关闭：open=%v day=%v chosen=%v", open.Get(), day.Get(), chosen)
		}
		if !tt.HasExactText("T15") {
			t.Errorf("确认后弹层保活内容仍应显示自定义 T15")
		}
	})

	t.Run("range", func(t *testing.T) {
		open := ui.NewSignal(true)
		start := calcSig(2026, time.December, 3)
		end := calcSig(2026, time.December, 17)
		var ranges [][2]time.Time
		seen := map[string]int{}
		tt := calcPopupTester(t, 760, func() {
			CalendarPickerRange(open, start, end,
				CalendarTitle("选择日期"),
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarRenderDate(func(d time.Time) ui.Element {
					seen[d.Format("2006-01-02")]++
					return ui.Text(fmt.Sprintf("TR%02d", d.Day()))
				}),
				CalendarOnRange(func(a, b time.Time) { ranges = append(ranges, [2]time.Time{a, b}) }),
			)
		})
		if len(seen) != 31 {
			t.Errorf("CalendarPickerRange 单月 RenderDate 应覆盖 31 日，got %d", len(seen))
		}
		if !tt.HasExactText("TR03") || !tt.HasExactText("TR17") || !tt.HasExactText("TR20") {
			t.Errorf("CalendarPickerRange 自定义日期内容应显示")
		}
		// 草稿 [3,17]：端点 / 中间选中都保留；顶部开始 / 结束标签保留。
		for _, label := range []string{loc().CalendarStart, loc().CalendarEnd} {
			if !tt.HasExactText(label) {
				t.Errorf("CalendarPickerRange 顶部标签 %q 应保留", label)
			}
		}
		// 点 TR20 开启新一轮 [20,20]，点 TR24 完成 [20,24]；确认前不写回。
		if err := tt.Click("TR20"); err != nil {
			t.Fatalf("点击草稿 TR20 失败: %v", err)
		}
		tt.Frame()
		if err := tt.Click("TR24"); err != nil {
			t.Fatalf("点击草稿 TR24 失败: %v", err)
		}
		tt.Frame()
		if start.Get().Day() != 3 || end.Get().Day() != 17 || len(ranges) != 0 {
			t.Fatalf("确认前草稿不应写回 / 回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		conf := caldConfirm(t, tt)
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if open.Get() || start.Get().Day() != 20 || end.Get().Day() != 24 || len(ranges) != 1 {
			t.Fatalf("确认 [20,24] 应写回 / 回调一次 / 关闭：open=%v start=%v end=%v ranges=%v", open.Get(), start.Get(), end.Get(), ranges)
		}
	})
}

// TestUIUXCalendarRenderDateZeroFallback 覆盖 RenderDate nil / 零值回退：
// 六个入口整图与默认逐像素一致；混合场景某格返回零值时该格回退默认数字，
// 且回调内已创建但随零值返回的节点会被移除、不残留。
func TestUIUXCalendarRenderDateZeroFallback(t *testing.T) {
	for _, entry := range []string{
		"Calendar", "CalendarRange",
		"CalendarPickerView", "CalendarPickerViewRange",
		"CalendarPicker", "CalendarPickerRange",
	} {
		t.Run(entry, func(t *testing.T) {
			def := calcEntryTester(t, entry)
			zero := calcEntryTester(t, entry, CalendarRenderDate(func(time.Time) ui.Element { return ui.Element{} }))
			caldSameImage(t, entry+" RenderDate 零值回退默认", zero, def)
		})
	}

	t.Run("mixed custom and zero cells", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		var calls int
		tt := calcNewTester(t, 620, func() {
			Calendar(day,
				CalendarToday(calcDay(2026, time.December, 12)),
				CalendarRenderDate(func(d time.Time) ui.Element {
					calls++
					switch d.Day() {
					case 10:
						return ui.Text("自定")
					case 14:
						// 返回零值前创建了节点：应随空槽一起移除，回退默认数字。
						ui.Text("孤儿")
						return ui.Element{}
					default:
						return ui.Element{}
					}
				}),
			)
		})
		if calls != 42 {
			t.Errorf("混合 RenderDate 应对 42 格各调用一次，got %d", calls)
		}
		if !tt.HasExactText("自定") || !tt.HasExactText("14") {
			t.Errorf("自定格应显示自定，零值格 14 应回退默认数字；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
		}
		if tt.HasExactText("孤儿") {
			t.Errorf("返回零值前创建在槽内的节点应被移除，不应残留")
		}
		if tt.HasExactText("10") {
			t.Errorf("10 日已返回自定义内容，不应仍显示默认数字 10")
		}
		info := calendarExtCell(t, tt, "2026-12-10")
		if !info.Selected || info.Disabled {
			t.Fatalf("混合回退后 12-10 仍应选中可选：%+v", info)
		}
		if err := tt.Click("2026-12-14"); err != nil {
			t.Fatalf("点击回退默认数字的 12-14 失败: %v", err)
		}
		tt.Frame()
		if day.Get().Day() != 14 {
			t.Errorf("零值回退格应仍可点击选中 14：day=%v", day.Get())
		}
	})
}

// TestUIUXCalendarCustomCombination 覆盖自定义头部按钮 + 页范围 +
// RenderDate + 页变化回调 / OnChoose / OnRange 组合，Calendar 与 CalendarRange
// 各一例。
func TestUIUXCalendarCustomCombination(t *testing.T) {
	tok := Light()
	t.Run("calendar calendar range", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		var changes []time.Time
		var chosen []time.Time
		var seen map[string]bool
		tt := calcNewTester(t, 620, func() {
			seen = map[string]bool{}
			Calendar(day,
				CalendarMinPage(calcMonth(2026, time.December)),
				CalendarMaxPage(calcMonth(2027, time.December)),
				CalendarPrevYearButton(func() ui.Element { return ui.Text("年-") }),
				CalendarPrevMonthButton(func() ui.Element { return ui.Text("月-") }),
				CalendarNextMonthButton(func() ui.Element { return ui.Text("月+") }),
				CalendarNextYearButton(func() ui.Element { return ui.Text("年+") }),
				CalendarRenderDate(func(d time.Time) ui.Element {
					seen[d.Format("2006-01-02")] = true
					return ui.Text(fmt.Sprintf("D%d", d.Day()))
				}),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
				CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
			)
		})
		calcWantTitle(t, tt, "2026年12月")
		for _, label := range []string{"年-", "月-", "月+", "年+"} {
			if !tt.HasExactText(label) {
				t.Errorf("组合场景自定义按钮 %q 应显示", label)
			}
		}
		if !tt.HasExactText("D10") {
			t.Errorf("组合场景 RenderDate D10 应显示")
		}
		if len(seen) != 42 {
			t.Errorf("组合场景初始 RenderDate 应覆盖 42 格，got %d", len(seen))
		}
		// min 页：年- / 月- 禁用（自定义节点点击不触发），月+ / 年+ 可用。
		for _, name := range []string{loc().CalendarPrevYear, loc().CalendarPrevMonth} {
			if b := calcButton(t, tt, name); !b.Disabled {
				t.Errorf("组合 min 页 %q 应禁用：%+v", name, b)
			}
		}
		for _, label := range []string{"年-", "月-"} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("自定义禁用按钮内容 %q 应可见", label)
			}
			tt.ClickAt(r.Center())
			tt.Frame()
		}
		calcWantTitle(t, tt, "2026年12月")
		if len(changes) != 0 {
			t.Fatalf("点击禁用自定义按钮内容不应翻页 / 回调：%v", changes)
		}
		// 年+ 从 Dec 2026 到 Dec 2027（max 页）：回调一次，之后两枚 next 按钮禁用。
		if err := tt.Click("年+"); err != nil {
			t.Fatalf("点击自定义 年+ 失败: %v", err)
		}
		tt.Frame()
		calcWantTitle(t, tt, "2027年12月")
		if len(changes) != 1 || !changes[0].Equal(calcMonth(2027, time.December)) {
			t.Fatalf("年+ 应回调一次 2027-12：%v", changes)
		}
		for _, name := range []string{loc().CalendarNextMonth, loc().CalendarNextYear} {
			b := calcButton(t, tt, name)
			if !b.Disabled || b.Focusable {
				t.Errorf("组合 max 页 %q 应禁用不可聚焦：%+v", name, b)
			}
		}
		// max 页点击禁用自定义内容：不翻页；RenderDate 仍作用于新页，日期可选。
		for _, label := range []string{"月+", "年+"} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("max 页自定义内容 %q 应可见", label)
			}
			tt.ClickAt(r.Center())
			tt.Frame()
		}
		calcWantTitle(t, tt, "2027年12月")
		if len(changes) != 1 {
			t.Fatalf("点击 max 页禁用自定义内容不应回调：%v", changes)
		}
		if !tt.HasExactText("D15") {
			t.Errorf("翻到 2027-12 后 RenderDate 应作用于新页（D15）")
		}
		if err := tt.Click("D15"); err != nil {
			t.Fatalf("点击新页自定义日期 D15 失败: %v", err)
		}
		tt.Frame()
		if y, m, d := day.Get().Date(); y != 2027 || m != time.December || d != 15 {
			t.Fatalf("点击 D15 应选中 2027-12-15：day=%v", day.Get())
		}
		if len(chosen) != 1 || chosen[0].Day() != 15 {
			t.Errorf("点击 D15 应回调 OnChoose 一次：%v", chosen)
		}
		if sel := calendarExtCell(t, tt, "2027-12-15"); !sel.Selected || sel.Disabled {
			t.Errorf("2027-12-15 选中后应 Selected 非 Disabled：%+v", sel)
		}
		if n := calcCellColorCount(tt, calendarExtCell(t, tt, "2027-12-15"), tok.Primary, 3); n == 0 {
			t.Errorf("组合场景选中格应保留主色底")
		}
		// 回到上个月（快捷检查 M- 仍工作）：2027-11。
		if err := tt.Click("月-"); err != nil {
			t.Fatalf("点击自定义 月- 失败: %v", err)
		}
		tt.Frame()
		calcWantTitle(t, tt, "2027年11月")
		if len(changes) != 2 || !changes[1].Equal(calcMonth(2027, time.November)) {
			t.Errorf("月- 应回调一次 2027-11：%v", changes)
		}
	})

	t.Run("range combination", func(t *testing.T) {
		start := calcSig(2026, time.December, 3)
		end := calcSig(2026, time.December, 17)
		var changes []time.Time
		var ranges [][2]time.Time
		tt := calcNewTester(t, 620, func() {
			CalendarRange(start, end,
				CalendarMinPage(calcMonth(2026, time.December)),
				CalendarMaxPage(calcMonth(2027, time.January)),
				CalendarPrevMonthButton(func() ui.Element { return ui.Text("区间上月") }),
				CalendarNextMonthButton(func() ui.Element { return ui.Text("区间下月") }),
				CalendarRenderDate(func(d time.Time) ui.Element { return ui.Text(fmt.Sprintf("R%d", d.Day())) }),
				CalendarOnMonthChange(func(m time.Time) { changes = append(changes, m) }),
				CalendarOnRange(func(a, b time.Time) { ranges = append(ranges, [2]time.Time{a, b}) }),
			)
		})
		calcWantTitle(t, tt, "2026年12月")
		if b := calcButton(t, tt, loc().CalendarPrevMonth); !b.Disabled {
			t.Errorf("区间组合 min 页上个月应禁用：%+v", b)
		}
		if err := tt.Click("区间下月"); err != nil {
			t.Fatalf("点击区间自定义下月失败: %v", err)
		}
		tt.Frame()
		calcWantTitle(t, tt, "2027年1月")
		if len(changes) != 1 || !changes[0].Equal(calcMonth(2027, time.January)) {
			t.Fatalf("区间翻到 Jan 应回调一次：%v", changes)
		}
		if b := calcButton(t, tt, loc().CalendarNextMonth); !b.Disabled {
			t.Errorf("区间组合 max 页下个月应禁用：%+v", b)
		}
		if !tt.HasExactText("R20") || !tt.HasExactText("R24") {
			t.Errorf("区间组合新页 RenderDate 应生成 R20 / R24")
		}
		if err := tt.Click("R20"); err != nil {
			t.Fatalf("点击 R20 失败: %v", err)
		}
		tt.Frame()
		if err := tt.Click("R24"); err != nil {
			t.Fatalf("点击 R24 失败: %v", err)
		}
		tt.Frame()
		if start.Get().Year() != 2027 || start.Get().Month() != time.January || start.Get().Day() != 20 ||
			end.Get().Year() != 2027 || end.Get().Month() != time.January || end.Get().Day() != 24 || len(ranges) != 1 {
			t.Fatalf("区间组合应形成 2027-01-20..24 并回调一次：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
	})
}

// TestUIUXCalendarCustomHeaderLayout390 覆盖 390 宽下四个自定义文字按钮的
// 并排布局：四按钮 + 年月标题都在 390 内、互不重叠、自定义内容落在各自
// RoleButton 内；标题与四向按钮均可见。
func TestUIUXCalendarCustomHeaderLayout390(t *testing.T) {
	day := calcSig(2026, time.December, 10)
	tt := calcNewTester(t, 620, func() {
		Calendar(day,
			CalendarPrevYearButton(func() ui.Element { return ui.Text("上年份") }),
			CalendarPrevMonthButton(func() ui.Element { return ui.Text("上月份") }),
			CalendarNextMonthButton(func() ui.Element { return ui.Text("下月份") }),
			CalendarNextYearButton(func() ui.Element { return ui.Text("下年份") }),
		)
	})
	names := []string{
		loc().CalendarPrevYear, loc().CalendarPrevMonth,
		loc().CalendarNextMonth, loc().CalendarNextYear,
	}
	labels := []string{"上年份", "上月份", "下月份", "下年份"}
	type item struct {
		name string
		rect ui.Rect
	}
	items := make([]item, 0, 5)
	for i, name := range names {
		b := calcButton(t, tt, name)
		if b.Bounds.X < -0.75 || b.Bounds.X+b.Bounds.W > 390.75 {
			t.Errorf("390 宽下按钮 %q 越界：%+v", name, b.Bounds)
		}
		labelRect, ok := tt.Find(labels[i])
		if !ok {
			t.Fatalf("自定义文字 %q 应可见", labels[i])
		}
		if !calendarExtWithin(labelRect, b.Bounds) {
			t.Errorf("自定义文字 %q 应位于其按钮内：text=%+v button=%+v", labels[i], labelRect, b.Bounds)
		}
		items = append(items, item{name: name, rect: b.Bounds})
	}
	titleRect, ok := tt.Find("2026年12月")
	if !ok {
		t.Fatalf("390 宽下年月标题应可见；texts=%q", tt.Texts()[:min(12, len(tt.Texts()))])
	}
	if titleRect.X < -0.75 || titleRect.X+titleRect.W > 390.75 {
		t.Errorf("390 宽下年月标题越界：%+v", titleRect)
	}
	items = append(items, item{name: "title", rect: titleRect})
	// 按 X 排序后相邻项不得重叠（允许亚像素容差）。
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j].rect.X < items[j-1].rect.X; j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
	for i := 1; i < len(items); i++ {
		if items[i-1].rect.X+items[i-1].rect.W > items[i].rect.X+0.75 {
			t.Errorf("390 宽下头部项重叠：%q %+v 与 %q %+v", items[i-1].name, items[i-1].rect, items[i].name, items[i].rect)
		}
	}
	// 按钮 / 标题都在头部区域内且高度正常（四按钮同一水平线）。
	if titleRect.Y < items[0].rect.Y-0.75 || titleRect.Y+titleRect.H > items[0].rect.Y+items[0].rect.H+0.75 {
		// 标题文字可能略矮于按钮；只要垂直居中即可，限制在按钮上下范围内。
		if titleRect.Y+titleRect.H/2 < items[0].rect.Y || titleRect.Y+titleRect.H/2 > items[0].rect.Y+items[0].rect.H {
			t.Errorf("标题应垂直居中于头部按钮行：title=%+v button=%+v", titleRect, items[0].rect)
		}
	}
}
