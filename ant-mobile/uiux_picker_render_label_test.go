package antmobile

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// prlNewTester 在 Light 主题、390 宽下构建并稳定渲染视图。
func prlNewTester(t *testing.T, h float32, build func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		build()
	}, 390, h)
	for i := 0; i < 4; i++ {
		tt.Frame()
	}
	t.Cleanup(tt.Close)
	return tt
}

func prlAbs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func prlNear(a, b, tol float32) bool {
	return float32(math.Abs(float64(a-b))) <= tol
}

func prlAssertRectNear(t *testing.T, what string, got, want ui.Rect) {
	t.Helper()
	const tol = float32(0.1)
	if !prlNear(got.X, want.X, tol) || !prlNear(got.Y, want.Y, tol) ||
		!prlNear(got.W, want.W, tol) || !prlNear(got.H, want.H, tol) {
		t.Errorf("%s 几何变化: got=%+v want=%+v", what, got, want)
	}
}

func prlAssertSameImage(t *testing.T, what string, got, want *ui.Tester) {
	t.Helper()
	gi, wi := got.Image(), want.Image()
	if bytes.Equal(gi.Pix, wi.Pix) && gi.Bounds() == wi.Bounds() {
		return
	}
	if gi.Bounds() != wi.Bounds() {
		t.Fatalf("%s: 尺寸不一致 got=%v want=%v", what, gi.Bounds(), wi.Bounds())
	}
	for y := 0; y < gi.Bounds().Dy(); y++ {
		for x := 0; x < gi.Bounds().Dx(); x++ {
			g, w := gi.RGBAAt(x, y), wi.RGBAAt(x, y)
			if g != w {
				t.Fatalf("%s: 首个差异像素(%d,%d) got=%v want=%v", what, x, y, g, w)
			}
		}
	}
	t.Fatalf("%s: 存在像素差异", what)
}

// prlHasColor 在 rect 内找近似目标色的像素（容差容忍字形抗锯齿）。
func prlHasColor(tt *ui.Tester, r ui.Rect, c s.Color, tol int) bool {
	img := tt.Image()
	b := img.Bounds()
	x0 := int(math.Floor(float64(r.X)))
	x1 := int(math.Ceil(float64(r.X + r.W)))
	y0 := int(math.Floor(float64(r.Y)))
	y1 := int(math.Ceil(float64(r.Y + r.H)))
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if prlAbs(int(p.R)-int(c.R)) <= tol &&
				prlAbs(int(p.G)-int(c.G)) <= tol &&
				prlAbs(int(p.B)-int(c.B)) <= tol {
				return true
			}
		}
	}
	return false
}

func prlCenter(r ui.Rect) ui.Point {
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func prlMustFind(t *testing.T, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("找不到可见文本 %q: ok=%v rect=%+v texts=%q", text, ok, r, tt.Texts())
	}
	return r
}

type prlPickCall struct {
	column int
	option string
}

type prlDateCall struct {
	kind  DatePickerPrecisionKind
	value int
}

func prlDateCallValues(calls []prlDateCall, kind DatePickerPrecisionKind) []int {
	var out []int
	for _, c := range calls {
		if c.kind == kind {
			out = append(out, c.value)
		}
	}
	return out
}

func prlIntRange(lo, hi int) []int {
	out := make([]int, 0, hi-lo+1)
	for v := lo; v <= hi; v++ {
		out = append(out, v)
	}
	return out
}

func prlDateLabel(kind DatePickerPrecisionKind, value int) ui.Element {
	switch kind {
	case DatePickerPrecisionYear:
		return ui.Text(fmt.Sprintf("%d 年", value))
	case DatePickerPrecisionMonth:
		return ui.Text(fmt.Sprintf("%d 月", value))
	default:
		return ui.Text(fmt.Sprintf("%d 日", value))
	}
}

func prlDateSlider(t *testing.T, tt *ui.Tester, label, wantValue string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleSlider, label)
	if !ok {
		t.Fatalf("找不到滚轮列 %q: AccessAll=%+v", label, tt.AccessAll())
	}
	if info.Value != wantValue {
		t.Errorf("滚轮列 %q 的 ARIA 当前值 = %q，期望原始选项 %q", label, info.Value, wantValue)
	}
	return info
}

// TestUIUXMobilePickerRenderLabelMultiColumn 多列 Picker 的自定义标签：
// 每列 builder 收到正确列索引与原始 option；图标 + 前缀/后缀节点可见并居中；
// 点击标签、点击整行命中区、拖动、键盘 Home/End、取消与确认后的值/回调/ARIA
// 仍保持旧行为；自定义节点不改变列宽/轨道几何与构建次数。
func TestUIUXMobilePickerRenderLabelMultiColumn(t *testing.T) {
	withPickerDefaultLocale(t)
	tok := Light()
	cols := []PickerColumn{
		{Options: []string{"周一", "周二", "周三"}},
		{Options: []string{"上午", "下午", "晚上"}},
		{Options: []string{"甲", "乙"}},
	}
	suffix := map[string]string{"上午": "早", "下午": "中", "晚上": "晚"}

	// 旧字符串路径的列几何基线。
	baseTT := prlNewTester(t, 600, func() {
		Picker(ui.NewSignal(0), nil, PickerColumns(cols), PickerAriaLabel("轮值"))
	})
	baseSlider := make([]ui.AccessInfo, 3)
	for i, name := range []string{"轮值", "轮值 2", "轮值 3"} {
		info, ok := baseTT.AccessByRole(ui.RoleSlider, name)
		if !ok {
			t.Fatalf("基线 Picker 缺少滚轮列 %q", name)
		}
		baseSlider[i] = info
	}

	selected := ui.NewSignal(0)
	var calls []prlPickCall
	var selects, confirms, cancels, closes int
	var selectValues, confirmValues [][]int
	var changes [][]int
	render := PickerRenderLabel(func(column int, option string) ui.Element {
		calls = append(calls, prlPickCall{column: column, option: option})
		switch column {
		case 0:
			return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
				Icon(IconStarFill, IconSizeDIP(14))
				ui.Text(option)
			})
		case 1:
			return ui.Row().Style(s.Gap(dip2), s.Align(s.Center)).Children(func() {
				ui.Text(option)
				ui.Text(suffix[option])
			})
		default:
			return ui.Text(option + "区")
		}
	})
	tt := prlNewTester(t, 600, func() {
		Picker(selected, nil,
			PickerColumns(cols),
			PickerAriaLabel("轮值"),
			PickerTitle("轮值选择"),
			PickerConfirmText("选定"),
			PickerCancelText("返回"),
			render,
			PickerOnSelect(func(values []int) { selects++; selectValues = append(selectValues, clonePickerValues(values)) }),
			PickerOnConfirm(func(values []int) { confirms++; confirmValues = append(confirmValues, clonePickerValues(values)) }),
			PickerOnCancel(func() { cancels++ }),
			PickerOnClose(func() { closes++ }),
			PickerOnChange(func(values []int) { changes = append(changes, clonePickerValues(values)) }),
		)
	})

	// builder 收到正确列索引与原始 option，只构建一次。
	if len(calls) != 8 {
		t.Fatalf("builder 初始调用次数 = %d，期望 8（3+3+2）: %+v", len(calls), calls)
	}
	gotByCol := map[int][]string{}
	for _, c := range calls {
		gotByCol[c.column] = append(gotByCol[c.column], c.option)
	}
	for col, want := range map[int][]string{
		0: {"周一", "周二", "周三"},
		1: {"上午", "下午", "晚上"},
		2: {"甲", "乙"},
	} {
		if !slices.Equal(gotByCol[col], want) {
			t.Errorf("第 %d 列 builder 收到 %q，期望原始 option %q", col, gotByCol[col], want)
		}
	}
	for _, c := range calls {
		if c.column < 0 || c.column > 2 {
			t.Errorf("builder 收到越界列索引 %d", c.column)
		}
	}

	// 自定义节点可见：图标 + 文本、前缀/后缀、单文本扩展。
	for _, text := range []string{"周一", "周二", "周三", "上午", "早", "下午", "中", "晚上", "晚", "甲区", "乙区"} {
		if !tt.HasExactText(text) {
			t.Errorf("自定义标签文本 %q 不可见: %q", text, tt.Texts())
		}
	}
	if tt.HasExactText("甲") || tt.HasExactText("乙") {
		t.Errorf("自定义标签后不应再显示旧 option 纯文本: %q", tt.Texts())
	}

	// 三列几何与旧路径一致，滚动轨道/命中区域不变。
	customSlider := make([]ui.AccessInfo, 3)
	for i, name := range []string{"轮值", "轮值 2", "轮值 3"} {
		info, ok := tt.AccessByRole(ui.RoleSlider, name)
		if !ok {
			t.Fatalf("自定义标签 Picker 缺少滚轮列 %q", name)
		}
		customSlider[i] = info
		prlAssertRectNear(t, "Picker 列 "+name+" 滚动轨道", info.Bounds, baseSlider[i].Bounds)
		if !prlNear(info.Bounds.W, 130, 0.1) || info.Bounds.H < pickerWheelHeightDIP {
			t.Errorf("Picker 列 %q 仍应为 130 宽并填满头部下方空间: %+v", name, info.Bounds)
		}
	}
	// 列 0 第一项图标位于文本前且继承普通文字色（选中行无遮罩）。
	monRect := prlMustFind(t, tt, "周一")
	iconRect := ui.Rect{X: monRect.X - dip4 - 14, Y: monRect.Y, W: 14, H: monRect.H}
	if !prlHasColor(tt, iconRect, tok.Text, 60) {
		t.Errorf("自定义标签图标应可见并继承普通文字色: iconRect=%+v 周=%+v", iconRect, monRect)
	}
	// 列 1 文案后带后缀；列 2 单文本扩展。
	amRect := prlMustFind(t, tt, "上午")
	sufRect := prlMustFind(t, tt, "早")
	if sufRect.X < amRect.X+amRect.W-0.5 {
		t.Errorf("后缀应位于「上午」右侧: 上午=%+v 早=%+v", amRect, sufRect)
	}

	if selected.Get() != 0 || len(changes) != 0 || selects != 0 || confirms != 0 || cancels != 0 || closes != 0 {
		t.Fatalf("初始状态异常: selected=%d changes=%v selects=%d confirms=%d cancels=%d closes=%d",
			selected.Get(), changes, selects, confirms, cancels, closes)
	}

	// 1) 点击自定义标签「周二」：只改草稿，不写回 selected。
	if err := tt.Click("周二"); err != nil {
		t.Fatalf("点击自定义标签 周二 失败: %v", err)
	}
	tt.Frame()
	if selected.Get() != 0 {
		t.Fatalf("确认前点击标签不应写回 selected: %d", selected.Get())
	}
	if len(changes) != 1 || !slices.Equal(changes[0], []int{1, 0, 0}) {
		t.Fatalf("点击周二应触发一次 OnChange=[1,0,0]，得到 %v", changes)
	}

	// 2) 点击列 2 第 2 行中心（整行命中区，不依赖文字位置）：草稿列 2=1。
	col2 := customSlider[2].Bounds
	tt.ClickAt(ui.Point{X: col2.X + col2.W/2, Y: col2.Y + pickerWheelHeightDIP/2 + pickerWheelItemDIP})
	tt.Frame()
	if selected.Get() != 0 {
		t.Fatalf("确认前点击命中区不应写回 selected: %d", selected.Get())
	}
	if len(changes) != 2 || !slices.Equal(changes[1], []int{1, 0, 1}) {
		t.Fatalf("点击列 2 第 2 行应触发 OnChange=[1,0,1]，得到 %v", changes)
	}

	// 3) 从自定义标签「上午」向上拖一行：草稿列 1 由 0 → 1。
	amRect = prlMustFind(t, tt, "上午")
	from := prlCenter(amRect)
	tt.Drag(from, ui.Point{X: from.X, Y: from.Y - pickerWheelItemDIP})
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if selected.Get() != 0 {
		t.Fatalf("确认前拖动不应写回 selected: %d", selected.Get())
	}
	if len(changes) != 3 || !slices.Equal(changes[2], []int{1, 1, 1}) {
		t.Fatalf("在自定义标签上拖动一行应触发 OnChange=[1,1,1]，得到 %v", changes)
	}

	// 4) 键盘 Home / End：列 0 先到首项再回末项（草稿 [2,1,1]）。
	if err := tt.Focus("轮值"); err != nil {
		t.Fatalf("聚焦滚轮列 轮值 失败: %v", err)
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if len(changes) != 4 || !slices.Equal(changes[3], []int{0, 1, 1}) {
		t.Fatalf("Home 应触发 OnChange=[0,1,1]，得到 %v", changes)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if len(changes) != 5 || !slices.Equal(changes[4], []int{2, 1, 1}) {
		t.Fatalf("End 应触发 OnChange=[2,1,1]，得到 %v", changes)
	}
	if selected.Get() != 0 || selects != 0 || confirms != 0 || cancels != 0 || closes != 0 {
		t.Fatalf("滚轮交互不应触发确认/取消/关闭: selected=%d selects=%d confirms=%d cancels=%d closes=%d",
			selected.Get(), selects, confirms, cancels, closes)
	}
	// ARIA 当前值始终是原始 option，不是自定义显示文本。
	prlDateSlider(t, tt, "轮值", "周三")
	prlDateSlider(t, tt, "轮值 2", "下午")
	prlDateSlider(t, tt, "轮值 3", "乙")

	// 5) 点击自定义确认文案「选定」：写回第一列 selected=2，确认回调收到 [2,1,1]。
	if err := tt.Click("选定"); err != nil {
		t.Fatalf("点击自定义确认文案失败: %v", err)
	}
	tt.Frame()
	if selected.Get() != 2 {
		t.Errorf("确认后 selected = %d，期望 2", selected.Get())
	}
	if selects != 1 || confirms != 1 || cancels != 0 || closes != 1 {
		t.Errorf("确认回调次数异常: selects=%d confirms=%d cancels=%d closes=%d", selects, confirms, cancels, closes)
	}
	if len(selectValues) != 1 || !slices.Equal(selectValues[0], []int{2, 1, 1}) ||
		len(confirmValues) != 1 || !slices.Equal(confirmValues[0], []int{2, 1, 1}) {
		t.Errorf("确认值异常: OnSelect=%v OnConfirm=%v", selectValues, confirmValues)
	}
	if len(changes) != 5 {
		t.Errorf("确认本身不应再触发 OnChange: %v", changes)
	}
	// 6) 自定义取消文案「返回」仍走取消复位/关闭，不写回、不重复确认回调。
	if err := tt.Click("返回"); err != nil {
		t.Fatalf("点击自定义取消文案失败: %v", err)
	}
	tt.Frame()
	if selected.Get() != 2 || cancels != 1 || closes != 2 || selects != 1 || confirms != 1 || len(changes) != 5 {
		t.Errorf("取消行为异常: selected=%d cancels=%d closes=%d selects=%d confirms=%d changes=%v",
			selected.Get(), cancels, closes, selects, confirms, changes)
	}
	if len(calls) != 8 {
		t.Errorf("选中/确认/取消变化不应重建滚轮标签: builder 调用次数变为 %d，期望仍为 8", len(calls))
	}
}

// TestUIUXMobilePickerViewRenderLabel PickerView 共用 PickerRenderLabel：
// 自定义标签可见、列索引/option 正确、点击与键盘回调/ARIA 值正确，且不因
// selected 变化重建滚轮。
func TestUIUXMobilePickerViewRenderLabel(t *testing.T) {
	withPickerDefaultLocale(t)
	cols := []PickerColumn{
		{Options: []string{"红", "绿"}},
		{Options: []string{"小", "大"}},
	}

	baseTT := prlNewTester(t, 240, func() {
		PickerView(ui.NewSignal(0), nil, PickerColumns(cols), PickerAriaLabel("规格"))
	})
	base0, ok0 := baseTT.AccessByRole(ui.RoleSlider, "规格")
	base1, ok1 := baseTT.AccessByRole(ui.RoleSlider, "规格 2")
	if !ok0 || !ok1 {
		t.Fatalf("基线 PickerView 缺少滚轮列")
	}

	selected := ui.NewSignal(0)
	var calls []prlPickCall
	var selects, changes int
	var selectValues, changeValues [][]int
	render := PickerRenderLabel(func(column int, option string) ui.Element {
		calls = append(calls, prlPickCall{column: column, option: option})
		if column == 0 {
			return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
				Icon(IconStarFill, IconSizeDIP(14))
				ui.Text(option)
			})
		}
		return ui.Text(option + "号")
	})
	tt := prlNewTester(t, 240, func() {
		PickerView(selected, nil,
			PickerColumns(cols),
			PickerAriaLabel("规格"),
			render,
			PickerOnSelect(func(values []int) { selects++; selectValues = append(selectValues, clonePickerValues(values)) }),
			PickerOnChange(func(values []int) { changes++; changeValues = append(changeValues, clonePickerValues(values)) }),
		)
	})

	if len(calls) != 4 {
		t.Fatalf("PickerView builder 初始调用次数 = %d，期望 4: %+v", len(calls), calls)
	}
	gotByCol := map[int][]string{}
	for _, c := range calls {
		gotByCol[c.column] = append(gotByCol[c.column], c.option)
	}
	if !slices.Equal(gotByCol[0], []string{"红", "绿"}) || !slices.Equal(gotByCol[1], []string{"小", "大"}) {
		t.Errorf("PickerView builder 列/option 异常: %+v", gotByCol)
	}
	for _, text := range []string{"红", "绿", "小号", "大号"} {
		if !tt.HasExactText(text) {
			t.Errorf("PickerView 自定义标签文本 %q 不可见: %q", text, tt.Texts())
		}
	}
	if tt.HasExactText("小") || tt.HasExactText("大") {
		t.Errorf("PickerView 自定义标签后不应再显示旧 option 纯文本: %q", tt.Texts())
	}
	for i, name := range []string{"规格", "规格 2"} {
		info, ok := tt.AccessByRole(ui.RoleSlider, name)
		if !ok {
			t.Fatalf("PickerView 缺少滚轮列 %q", name)
		}
		base := base0
		if i == 1 {
			base = base1
		}
		prlAssertRectNear(t, "PickerView 列 "+name+" 滚动轨道", info.Bounds, base.Bounds)
	}
	if selected.Get() != 0 || selects != 0 || changes != 0 {
		t.Fatalf("PickerView 初始状态异常: selected=%d selects=%d changes=%d", selected.Get(), selects, changes)
	}

	if err := tt.Click("绿"); err != nil {
		t.Fatalf("点击 PickerView 自定义标签 绿 失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if selected.Get() != 1 || selects != 1 || changes != 1 ||
		!slices.Equal(selectValues[0], []int{1, 0}) || !slices.Equal(changeValues[0], []int{1, 0}) {
		t.Fatalf("点击 绿 后异常: selected=%d selects=%v changes=%v", selected.Get(), selectValues, changeValues)
	}
	if err := tt.Click("大号"); err != nil {
		t.Fatalf("点击 PickerView 自定义标签 大号 失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if selected.Get() != 1 || selects != 2 || changes != 2 ||
		!slices.Equal(selectValues[1], []int{1, 1}) || !slices.Equal(changeValues[1], []int{1, 1}) {
		t.Fatalf("点击 大号 后异常: selected=%d selects=%v changes=%v", selected.Get(), selectValues, changeValues)
	}
	prlDateSlider(t, tt, "规格", "绿")
	prlDateSlider(t, tt, "规格 2", "大")

	if err := tt.Focus("规格 2"); err != nil {
		t.Fatalf("聚焦 PickerView 第二列失败: %v", err)
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	tt.Frame()
	if selects != 3 || changes != 3 || !slices.Equal(selectValues[2], []int{1, 0}) || !slices.Equal(changeValues[2], []int{1, 0}) {
		t.Fatalf("PickerView 第二列 Home 异常: selects=%v changes=%v", selectValues, changeValues)
	}
	prlDateSlider(t, tt, "规格 2", "小")
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	tt.Frame()
	if selects != 4 || changes != 4 || !slices.Equal(selectValues[3], []int{1, 1}) || !slices.Equal(changeValues[3], []int{1, 1}) {
		t.Fatalf("PickerView 第二列 End 异常: selects=%v changes=%v", selectValues, changeValues)
	}
	prlDateSlider(t, tt, "规格 2", "大")
	if len(calls) != 4 {
		t.Errorf("PickerView selected 变化不应重建标签: builder 调用次数变为 %d，期望仍为 4", len(calls))
	}
}

// TestUIUXMobileDatePickerRenderLabel DatePicker 年/月/日各自自定义格式化：
// builder 收到 kind + 数值（年 2026 / 月 1..12 / 日 1..31，不是显示串）、
// 候选列仍受 Min/Max/Precision 约束；点击月/日与确认/取消后日期、回调与
// ARIA 原始数值正确；只改变选中项时不重建标签。
func TestUIUXMobileDatePickerRenderLabel(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 0, 0, 0, 0, tz)
	max := time.Date(2026, 4, 10, 0, 0, 0, 0, tz)
	initial := time.Date(2026, 3, 17, 9, 15, 30, 0, tz)
	wantAfterMonth := time.Date(2026, 4, 10, 9, 15, 30, 0, tz)
	wantFinal := time.Date(2026, 4, 8, 9, 15, 30, 0, tz)

	date := ui.NewSignal(initial)
	var calls []prlDateCall
	var selects, confirms, cancels, closes int
	var confirmed []time.Time
	var changes []time.Time
	render := DatePickerRenderLabel(func(kind DatePickerPrecisionKind, value int) ui.Element {
		calls = append(calls, prlDateCall{kind: kind, value: value})
		return prlDateLabel(kind, value)
	})
	tt := prlNewTester(t, 600, func() {
		DatePicker(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionDay),
			DatePickerTitle("选择日期"),
			DatePickerConfirmText("提交"),
			DatePickerCancelText("放弃"),
			render,
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnConfirm(func(v time.Time) { confirms++; confirmed = append(confirmed, v) }),
			DatePickerOnCancel(func() { cancels++ }),
			DatePickerOnClose(func() { closes++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	})

	// builder 初始收到严格范围的年/月/日候选，且全部为数值。
	if got, want := prlDateCallValues(calls, DatePickerPrecisionYear), []int{2026}; !slices.Equal(got, want) {
		t.Errorf("年列 builder 值 = %v，期望数值 %v", got, want)
	}
	if got, want := prlDateCallValues(calls, DatePickerPrecisionMonth), []int{3, 4}; !slices.Equal(got, want) {
		t.Errorf("月列 builder 值 = %v，期望数值 %v", got, want)
	}
	if got, want := prlDateCallValues(calls, DatePickerPrecisionDay), prlIntRange(15, 31); !slices.Equal(got, want) {
		t.Errorf("日列 builder 值 = %v，期望数值 %v", got, want)
	}
	for _, c := range calls {
		if c.kind != DatePickerPrecisionYear && c.kind != DatePickerPrecisionMonth && c.kind != DatePickerPrecisionDay {
			t.Errorf("builder 收到未支持/未知的 kind %q", c.kind)
		}
		if c.value == 0 {
			t.Errorf("builder 收到了非法数值 0: kind=%q", c.kind)
		}
	}
	for _, text := range []string{"2026 年", "3 月", "4 月", "15 日", "17 日", "31 日"} {
		if !tt.HasExactText(text) {
			t.Errorf("日期自定义标签 %q 不可见: %q", text, tt.Texts())
		}
	}
	if tt.HasExactText("2026") || tt.HasExactText("3") || tt.HasExactText("17") {
		t.Errorf("自定义日期标签后不应再显示旧纯数字文本: %q", tt.Texts())
	}
	// ARIA 朗读名与当前值仍为本地化列名 + 原始数字。
	prlDateSlider(t, tt, loc().WheelYear, "2026")
	prlDateSlider(t, tt, loc().WheelMonth, "3")
	prlDateSlider(t, tt, loc().WheelDay, "17")

	if !date.Peek().Equal(initial) || len(changes) != 0 || selects != 0 || confirms != 0 || cancels != 0 || closes != 0 {
		t.Fatalf("初始状态异常: date=%v changes=%v selects=%d confirms=%d cancels=%d closes=%d",
			date.Peek(), changes, selects, confirms, cancels, closes)
	}

	// 点击自定义月标签「4 月」：月份 3→4，日从 17 夹到上限 10，草稿不写回 value。
	if err := tt.Click("4 月"); err != nil {
		t.Fatalf("点击自定义月标签 4 月 失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if !date.Peek().Equal(initial) {
		t.Fatalf("确认前点击月标签不应写回 value: %v", date.Peek())
	}
	if len(changes) != 1 || !changes[0].Equal(wantAfterMonth) {
		t.Fatalf("切换 4 月应把日夹到 10 并触发一次 OnChange=%v，得到 %v", wantAfterMonth, changes)
	}
	// 日候选列已重建为 1..10，旧 31 日消失；自定义标签仍在。
	if !tt.HasExactText("10 日") || tt.HasExactText("31 日") {
		t.Errorf("切月后日候选应重建为 10 日上限: %q", tt.Texts())
	}
	prlDateSlider(t, tt, loc().WheelDay, "10")

	// 点击日标签「8 日」：只改变选中日，候选列不变，不重建任何标签。
	beforeSelectCalls := len(calls)
	if err := tt.Click("8 日"); err != nil {
		t.Fatalf("点击自定义日标签 8 日 失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if len(calls) != beforeSelectCalls {
		t.Errorf("仅改变选中日不应重建滚轮标签: builder 调用 %d → %d", beforeSelectCalls, len(calls))
	}
	if len(changes) != 2 || !changes[1].Equal(wantFinal) {
		t.Fatalf("选择 8 日应触发 OnChange=%v，得到 %v", wantFinal, changes)
	}
	if !date.Peek().Equal(initial) {
		t.Fatalf("确认前日期 value 应仍为初值: %v", date.Peek())
	}
	prlDateSlider(t, tt, loc().WheelDay, "8")

	// 点击自定义确认文案「提交」：提交折中后的日期，保留时分秒。
	if err := tt.Click("提交"); err != nil {
		t.Fatalf("点击自定义确认文案失败: %v", err)
	}
	tt.Frame()
	if !date.Peek().Equal(wantFinal) {
		t.Errorf("确认后 date = %v，期望 %v", date.Peek(), wantFinal)
	}
	if selects != 1 || confirms != 1 || cancels != 0 || closes != 1 {
		t.Errorf("确认回调次数异常: selects=%d confirms=%d cancels=%d closes=%d", selects, confirms, cancels, closes)
	}
	if len(confirmed) != 1 || !confirmed[0].Equal(wantFinal) {
		t.Errorf("OnConfirm 参数 = %v，期望 %v", confirmed, wantFinal)
	}
	if len(changes) != 2 {
		t.Errorf("确认不应再触发 OnChange: %v", changes)
	}
	// 取消文案仍可用：不写回、不重复确认回调。
	if err := tt.Click("放弃"); err != nil {
		t.Fatalf("点击自定义取消文案失败: %v", err)
	}
	tt.Frame()
	if cancels != 1 || closes != 2 || selects != 1 || confirms != 1 || !date.Peek().Equal(wantFinal) || len(changes) != 2 {
		t.Errorf("取消失败: cancels=%d closes=%d selects=%d confirms=%d date=%v changes=%v",
			cancels, closes, selects, confirms, date.Peek(), changes)
	}
}

// TestUIUXMobileDatePickerViewRenderLabel DatePickerView 共用
// DatePickerRenderLabel：多节点年标签（图标 + 「2026 年」）与月/日格式化可见，
// 点击月/日联动夹取并实时回调 OnSelect/OnChange，ARIA 当前值仍为原始数字；
// 仅改变选中项不重建日期列标签。
func TestUIUXMobileDatePickerViewRenderLabel(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 0, 0, 0, 0, tz)
	max := time.Date(2026, 4, 10, 0, 0, 0, 0, tz)
	initial := time.Date(2026, 3, 17, 9, 15, 30, 0, tz)
	wantAfterMonth := time.Date(2026, 4, 10, 9, 15, 30, 0, tz)
	wantFinal := time.Date(2026, 4, 8, 9, 15, 30, 0, tz)

	date := ui.NewSignal(initial)
	var calls []prlDateCall
	var selects, changes int
	var changeValues []time.Time
	render := DatePickerRenderLabel(func(kind DatePickerPrecisionKind, value int) ui.Element {
		calls = append(calls, prlDateCall{kind: kind, value: value})
		if kind == DatePickerPrecisionYear {
			return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
				Icon(IconStarFill, IconSizeDIP(14))
				ui.Text(fmt.Sprintf("%d 年", value))
			})
		}
		return prlDateLabel(kind, value)
	})
	tt := prlNewTester(t, 240, func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionDay),
			render,
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes++; changeValues = append(changeValues, v) }),
		)
	})

	if got, want := prlDateCallValues(calls, DatePickerPrecisionYear), []int{2026}; !slices.Equal(got, want) {
		t.Errorf("DatePickerView 年列 builder 值 = %v，期望数值 %v", got, want)
	}
	if got, want := prlDateCallValues(calls, DatePickerPrecisionMonth), []int{3, 4}; !slices.Equal(got, want) {
		t.Errorf("DatePickerView 月列 builder 值 = %v，期望数值 %v", got, want)
	}
	if got, want := prlDateCallValues(calls, DatePickerPrecisionDay), prlIntRange(15, 31); !slices.Equal(got, want) {
		t.Errorf("DatePickerView 日列 builder 值 = %v，期望数值 %v", got, want)
	}
	for _, text := range []string{"2026 年", "3 月", "4 月", "15 日", "17 日", "31 日"} {
		if !tt.HasExactText(text) {
			t.Errorf("DatePickerView 自定义标签 %q 不可见: %q", text, tt.Texts())
		}
	}
	prlDateSlider(t, tt, loc().WheelYear, "2026")
	prlDateSlider(t, tt, loc().WheelMonth, "3")
	prlDateSlider(t, tt, loc().WheelDay, "17")
	if !date.Peek().Equal(initial) || selects != 0 || changes != 0 {
		t.Fatalf("DatePickerView 初始状态异常: date=%v selects=%d changes=%d", date.Peek(), selects, changes)
	}

	if err := tt.Click("4 月"); err != nil {
		t.Fatalf("DatePickerView 点击 4 月 失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if !date.Peek().Equal(wantAfterMonth) {
		t.Fatalf("DatePickerView 切到 4 月后日期 = %v，期望夹取到 %v", date.Peek(), wantAfterMonth)
	}
	if selects != 1 || changes != 1 || !changeValues[0].Equal(wantAfterMonth) {
		t.Fatalf("DatePickerView 切月回调异常: selects=%d changes=%v", selects, changeValues)
	}
	if !tt.HasExactText("10 日") || tt.HasExactText("31 日") {
		t.Errorf("DatePickerView 切月后日候选应重建为 10 日上限: %q", tt.Texts())
	}

	beforeSelectCalls := len(calls)
	if err := tt.Click("8 日"); err != nil {
		t.Fatalf("DatePickerView 点击 8 日 失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if !date.Peek().Equal(wantFinal) {
		t.Fatalf("DatePickerView 点 8 日后日期 = %v，期望 %v", date.Peek(), wantFinal)
	}
	if selects != 2 || changes != 2 || !changeValues[1].Equal(wantFinal) {
		t.Fatalf("DatePickerView 选择日回调异常: selects=%d changes=%v", selects, changeValues)
	}
	if len(calls) != beforeSelectCalls {
		t.Errorf("DatePickerView 仅改变选中日不应重建标签: builder 调用 %d → %d", beforeSelectCalls, len(calls))
	}
	prlDateSlider(t, tt, loc().WheelYear, "2026")
	prlDateSlider(t, tt, loc().WheelMonth, "4")
	prlDateSlider(t, tt, loc().WheelDay, "8")
}

// TestUIUXMobileDatePickerRenderLabelPrecision 自定义标签不改变精度列数：
// Year 只调用/显示年，Month 只调用/显示年+月，未知精度（bogus）仍按 Day 处理并显示三列。
func TestUIUXMobileDatePickerRenderLabelPrecision(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 0, 0, 0, 0, tz)
	max := time.Date(2026, 4, 10, 0, 0, 0, 0, tz)
	initial := time.Date(2026, 3, 17, 9, 15, 30, 0, tz)

	cases := []struct {
		name       string
		precision  DatePickerPrecisionKind
		wantYears  []int
		wantMonths []int
		wantDays   []int
		wantCols   []string
		absentCols []string
		wantTexts  []string
	}{
		{
			name: "year", precision: DatePickerPrecisionYear,
			wantYears:  []int{2026},
			wantCols:   []string{loc().WheelYear},
			absentCols: []string{loc().WheelMonth, loc().WheelDay}, wantTexts: []string{"2026 年"},
		},
		{
			name: "month", precision: DatePickerPrecisionMonth,
			wantYears: []int{2026}, wantMonths: []int{3, 4},
			wantCols:   []string{loc().WheelYear, loc().WheelMonth},
			absentCols: []string{loc().WheelDay}, wantTexts: []string{"2026 年", "3 月", "4 月"},
		},
		{
			name: "unknown-bogus-falls-back-day", precision: DatePickerPrecisionKind("bogus"),
			wantYears: []int{2026}, wantMonths: []int{3, 4}, wantDays: prlIntRange(15, 31),
			wantCols:  []string{loc().WheelYear, loc().WheelMonth, loc().WheelDay},
			wantTexts: []string{"2026 年", "3 月", "4 月", "15 日", "31 日"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls []prlDateCall
			tt := prlNewTester(t, 240, func() {
				DatePickerView(ui.NewSignal(initial),
					DatePickerMin(min), DatePickerMax(max),
					DatePickerPrecision(tc.precision),
					DatePickerRenderLabel(func(kind DatePickerPrecisionKind, value int) ui.Element {
						calls = append(calls, prlDateCall{kind: kind, value: value})
						return prlDateLabel(kind, value)
					}),
				)
			})
			if got := prlDateCallValues(calls, DatePickerPrecisionYear); !slices.Equal(got, tc.wantYears) {
				t.Errorf("年列 builder 值 = %v，期望 %v", got, tc.wantYears)
			}
			if got := prlDateCallValues(calls, DatePickerPrecisionMonth); !slices.Equal(got, tc.wantMonths) {
				t.Errorf("月列 builder 值 = %v，期望 %v", got, tc.wantMonths)
			}
			if got := prlDateCallValues(calls, DatePickerPrecisionDay); !slices.Equal(got, tc.wantDays) {
				t.Errorf("日列 builder 值 = %v，期望 %v", got, tc.wantDays)
			}
			for _, name := range tc.wantCols {
				if _, ok := tt.AccessByRole(ui.RoleSlider, name); !ok {
					t.Errorf("精度 %q 应保留滚轮列 %q", tc.precision, name)
				}
			}
			for _, name := range tc.absentCols {
				if info, ok := tt.AccessByRole(ui.RoleSlider, name); ok {
					t.Errorf("精度 %q 不应有滚轮列 %q: %+v", tc.precision, name, info)
				}
			}
			for _, text := range tc.wantTexts {
				if !tt.HasExactText(text) {
					t.Errorf("精度 %q 的自定义标签 %q 不可见: %q", tc.precision, text, tt.Texts())
				}
			}
			if tc.precision == DatePickerPrecisionYear || tc.precision == DatePickerPrecisionMonth {
				for _, text := range []string{"3 日", "15 日", "31 日"} {
					if tt.HasExactText(text) {
						t.Errorf("精度 %q 不应显示日标签 %q: %q", tc.precision, text, tt.Texts())
					}
				}
			}
		})
	}
}

// TestUIUXMobilePickerRenderLabelFallback 未传 / nil / 零值 Element 回退旧
// ui.Text 路径且整图逐像素一致；零值可按项混合回退，ARIA 值不受影响。
func TestUIUXMobilePickerRenderLabelFallback(t *testing.T) {
	withPickerDefaultLocale(t)
	fallbackCols := []PickerColumn{
		{Options: []string{"甲", "乙", "丙"}},
		{Options: []string{"早", "晚"}},
	}
	fallbackDateMin := time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local)
	fallbackDateMax := time.Date(2027, 12, 31, 0, 0, 0, 0, time.Local)
	fallbackDate := time.Date(2026, 6, 15, 9, 15, 30, 0, time.Local)

	t.Run("PickerFallbackPixel", func(t *testing.T) {
		makeTT := func(opts ...PickerOption) *ui.Tester {
			return prlNewTester(t, 600, func() {
				base := []PickerOption{PickerColumns(fallbackCols), PickerTitle("回退")}
				base = append(base, opts...)
				Picker(ui.NewSignal(0), nil, base...)
			})
		}
		base := makeTT()
		nilTT := makeTT(PickerRenderLabel(nil))
		zeroTT := makeTT(PickerRenderLabel(func(int, string) ui.Element { return ui.Element{} }))
		prlAssertSameImage(t, "PickerRenderLabel(nil) 应与未传整图逐像素一致", nilTT, base)
		prlAssertSameImage(t, "PickerRenderLabel 返回零值 Element 应与旧文本路径逐像素一致", zeroTT, base)
		for name, tt := range map[string]*ui.Tester{"base": base, "nil": nilTT, "zero": zeroTT} {
			for _, text := range []string{"甲", "乙", "丙", "早", "晚"} {
				if !tt.HasExactText(text) {
					t.Fatalf("%s: 回退路径应显示旧文本 %q: %q", name, text, tt.Texts())
				}
			}
			prlDateSlider(t, tt, "回退", "甲")
			prlDateSlider(t, tt, "回退 2", "早")
		}
	})

	t.Run("PickerViewFallbackPixel", func(t *testing.T) {
		makeTT := func(opts ...PickerOption) *ui.Tester {
			return prlNewTester(t, 240, func() {
				base := []PickerOption{PickerColumns(fallbackCols), PickerAriaLabel("回退视图")}
				base = append(base, opts...)
				PickerView(ui.NewSignal(0), nil, base...)
			})
		}
		base := makeTT()
		nilTT := makeTT(PickerRenderLabel(nil))
		zeroTT := makeTT(PickerRenderLabel(func(int, string) ui.Element { return ui.Element{} }))
		prlAssertSameImage(t, "PickerView PickerRenderLabel(nil) 应与未传整图逐像素一致", nilTT, base)
		prlAssertSameImage(t, "PickerView PickerRenderLabel 返回零值应与旧文本路径逐像素一致", zeroTT, base)
		prlDateSlider(t, zeroTT, "回退视图", "甲")
		prlDateSlider(t, zeroTT, "回退视图 2", "早")
	})

	t.Run("DatePickerFallbackPixel", func(t *testing.T) {
		makeTT := func(opts ...DatePickerOption) *ui.Tester {
			return prlNewTester(t, 600, func() {
				base := []DatePickerOption{
					DatePickerMin(fallbackDateMin), DatePickerMax(fallbackDateMax), DatePickerTitle("回退日期"),
				}
				base = append(base, opts...)
				DatePicker(ui.NewSignal(fallbackDate), base...)
			})
		}
		base := makeTT()
		nilTT := makeTT(DatePickerRenderLabel(nil))
		zeroTT := makeTT(DatePickerRenderLabel(func(DatePickerPrecisionKind, int) ui.Element { return ui.Element{} }))
		prlAssertSameImage(t, "DatePickerRenderLabel(nil) 应与未传整图逐像素一致", nilTT, base)
		prlAssertSameImage(t, "DatePickerRenderLabel 返回零值应与旧文本路径逐像素一致", zeroTT, base)
		for name, tt := range map[string]*ui.Tester{"base": base, "nil": nilTT, "zero": zeroTT} {
			if !tt.HasExactText("2026") || !tt.HasExactText("6") || !tt.HasExactText("15") {
				t.Fatalf("%s: 日期回退路径应显示旧数字文本: %q", name, tt.Texts())
			}
			prlDateSlider(t, tt, loc().WheelYear, "2026")
			prlDateSlider(t, tt, loc().WheelMonth, "6")
			prlDateSlider(t, tt, loc().WheelDay, "15")
		}
	})

	t.Run("DatePickerViewFallbackPixel", func(t *testing.T) {
		makeTT := func(opts ...DatePickerOption) *ui.Tester {
			return prlNewTester(t, 240, func() {
				base := []DatePickerOption{DatePickerMin(fallbackDateMin), DatePickerMax(fallbackDateMax)}
				base = append(base, opts...)
				DatePickerView(ui.NewSignal(fallbackDate), base...)
			})
		}
		base := makeTT()
		nilTT := makeTT(DatePickerRenderLabel(nil))
		zeroTT := makeTT(DatePickerRenderLabel(func(DatePickerPrecisionKind, int) ui.Element { return ui.Element{} }))
		prlAssertSameImage(t, "DatePickerView DatePickerRenderLabel(nil) 应与未传整图逐像素一致", nilTT, base)
		prlAssertSameImage(t, "DatePickerView DatePickerRenderLabel 返回零值应与旧文本路径逐像素一致", zeroTT, base)
		prlDateSlider(t, zeroTT, loc().WheelYear, "2026")
		prlDateSlider(t, zeroTT, loc().WheelMonth, "6")
		prlDateSlider(t, zeroTT, loc().WheelDay, "15")
	})

	t.Run("MixedPerItemFallback", func(t *testing.T) {
		tt := prlNewTester(t, 240, func() {
			PickerView(ui.NewSignal(0), []string{"甲", "乙", "丙"},
				PickerAriaLabel("混合回退"),
				PickerRenderLabel(func(_ int, option string) ui.Element {
					if option == "乙" {
						return ui.Element{}
					}
					return ui.Text("选" + option)
				}),
			)
		})
		for _, text := range []string{"选甲", "乙", "选丙"} {
			if !tt.HasExactText(text) {
				t.Errorf("逐项回退应显示 %q: %q", text, tt.Texts())
			}
		}
		for _, text := range []string{"选乙", "甲", "丙"} {
			if tt.HasExactText(text) {
				t.Errorf("逐项回退不应显示 %q: %q", text, tt.Texts())
			}
		}
		prlDateSlider(t, tt, "混合回退", "甲")

		ttDate := prlNewTester(t, 240, func() {
			DatePickerView(ui.NewSignal(fallbackDate),
				DatePickerMin(fallbackDateMin), DatePickerMax(fallbackDateMax),
				DatePickerRenderLabel(func(kind DatePickerPrecisionKind, value int) ui.Element {
					if kind == DatePickerPrecisionYear {
						return ui.Element{}
					}
					return prlDateLabel(kind, value)
				}),
			)
		})
		for _, text := range []string{"2026", "6 月", "15 日"} {
			if !ttDate.HasExactText(text) {
				t.Errorf("日期逐项回退应显示 %q: %q", text, ttDate.Texts())
			}
		}
		if ttDate.HasExactText("2026 年") {
			t.Errorf("日期年列返回零值时应回退纯数字，不应显示自定义标签: %q", ttDate.Texts())
		}
	})
}

// TestUIUXMobilePickerRenderLabelStyle 自定义标签槽继承旧文字字号/文字色/
// 行高；节点显式样式优先；多节点 Row 可组合前缀/后缀。
func TestUIUXMobilePickerRenderLabelStyle(t *testing.T) {
	withPickerDefaultLocale(t)
	tok := Light()

	oldTT := prlNewTester(t, 240, func() {
		PickerView(ui.NewSignal(0), []string{"继承文字"})
	})
	oldRect := prlMustFind(t, oldTT, "继承文字")
	if !prlNear(prlCenter(oldRect).X, 195, 0.5) || !prlNear(prlCenter(oldRect).Y, 120, 0.5) {
		t.Fatalf("旧字符串标签应水平/垂直居中于单列视口: rect=%+v", oldRect)
	}

	inheritTT := prlNewTester(t, 240, func() {
		PickerView(ui.NewSignal(0), []string{"继承文字"},
			PickerRenderLabel(func(_ int, option string) ui.Element { return ui.Text(option) }))
	})
	inheritRect := prlMustFind(t, inheritTT, "继承文字")
	if !prlNear(inheritRect.H, oldRect.H, 0.6) || !prlNear(inheritRect.W, oldRect.W, 0.6) ||
		!prlNear(prlCenter(inheritRect).X, 195, 0.6) || !prlNear(prlCenter(inheritRect).Y, 120, 0.6) {
		t.Errorf("无样式自定义 ui.Text 应继承原字号/行高并居中: old=%+v custom=%+v", oldRect, inheritRect)
	}
	if !prlHasColor(inheritTT, inheritRect, tok.Text, 40) {
		t.Errorf("无样式自定义文字应继承旧文字色 %v: rect=%+v", tok.Text, inheritRect)
	}
	if prlHasColor(inheritTT, inheritRect, tok.Primary, 20) {
		t.Errorf("无样式自定义文字不应显示主色: rect=%+v", inheritRect)
	}

	overrideTT := prlNewTester(t, 240, func() {
		PickerView(ui.NewSignal(0), []string{"覆盖样式"},
			PickerRenderLabel(func(_ int, option string) ui.Element {
				return ui.Text(option).Style(s.TextColor(tok.Primary), s.FontSize(tok.FontSize(10)))
			}))
	})
	overrideRect := prlMustFind(t, overrideTT, "覆盖样式")
	if !prlHasColor(overrideTT, overrideRect, tok.Primary, 30) {
		t.Errorf("节点显式 TextColor(主色) 应优先于槽继承文字色: rect=%+v", overrideRect)
	}
	if prlHasColor(overrideTT, overrideRect, tok.Text, 8) {
		t.Errorf("显式主色文字不应仍呈槽继承的普通文字色: rect=%+v", overrideRect)
	}
	if overrideRect.H <= oldRect.H+1 {
		t.Errorf("节点显式字号 18 应大于继承字号 16 的行高: old=%+v override=%+v", oldRect, overrideRect)
	}

	// 多节点 Row：图标 + 前缀 + 正文 + 后缀 作为一组居中，文字顺序正确。
	multiTT := prlNewTester(t, 240, func() {
		PickerView(ui.NewSignal(0), []string{"上午"},
			PickerRenderLabel(func(_ int, option string) ui.Element {
				return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
					Icon(IconStarFill, IconSizeDIP(14))
					ui.Text("前")
					ui.Text(option)
					ui.Text("后")
				})
			}))
	})
	preRect := prlMustFind(t, multiTT, "前")
	midRect := prlMustFind(t, multiTT, "上午")
	postRect := prlMustFind(t, multiTT, "后")
	if preRect.X+preRect.W > midRect.X+0.5 || midRect.X+midRect.W > postRect.X+0.5 {
		t.Errorf("Row 多节点顺序异常: 前=%+v 上午=%+v 后=%+v", preRect, midRect, postRect)
	}
	groupLeft := preRect.X - dip4 - 14 // 图标 14 + 与文本的 4 DIP 间距
	groupRight := postRect.X + postRect.W
	if math.Abs(float64((groupLeft+groupRight)/2-195)) > 1 {
		t.Errorf("Row 多节点标签组应水平居中于列中心 195: left=%.2f right=%.2f", groupLeft, groupRight)
	}
}

// TestUIUXMobilePickerRenderLabelConstraints 自定义标签保持 34 DIP 行距与列
// 水平居中；超高节点被裁剪在行高内（与 34 高节点逐像素一致）；超长标签单行
// 裁剪且不跨列/不改变三列轨道几何。
func TestUIUXMobilePickerRenderLabelConstraints(t *testing.T) {
	withPickerDefaultLocale(t)
	tok := Light()

	t.Run("RowPitchAndCentering", func(t *testing.T) {
		baseTT := prlNewTester(t, 240, func() {
			PickerView(ui.NewSignal(0), []string{"第一项", "第二项", "第三项"}, PickerAriaLabel("居中列"))
		})
		base, ok := baseTT.AccessByRole(ui.RoleSlider, "居中列")
		if !ok {
			t.Fatal("基线居中列缺少 RoleSlider")
		}

		tt := prlNewTester(t, 240, func() {
			PickerView(ui.NewSignal(0), []string{"第一项", "第二项", "第三项"},
				PickerAriaLabel("居中列"),
				PickerRenderLabel(func(_ int, option string) ui.Element { return ui.Text("选" + option) }),
			)
		})
		info, ok := tt.AccessByRole(ui.RoleSlider, "居中列")
		if !ok {
			t.Fatal("自定义居中列缺少 RoleSlider")
		}
		prlAssertRectNear(t, "自定义单列滚动轨道", info.Bounds, base.Bounds)
		r1 := prlMustFind(t, tt, "选第一项")
		r2 := prlMustFind(t, tt, "选第二项")
		r3 := prlMustFind(t, tt, "选第三项")
		for i, r := range []ui.Rect{r1, r2, r3} {
			if !prlNear(prlCenter(r).X, 195, 0.6) {
				t.Errorf("第 %d 项自定义标签应水平居中 195: %+v", i+1, r)
			}
		}
		if !prlNear(prlCenter(r1).Y, 120, 0.6) {
			t.Errorf("初始选中项应位于视口中心 120: %+v", r1)
		}
		if !prlNear(r2.Y-r1.Y, pickerWheelItemDIP, 0.1) || !prlNear(r3.Y-r2.Y, pickerWheelItemDIP, 0.1) {
			t.Errorf("自定义标签行距应保持 34 DIP: r1=%+v r2=%+v r3=%+v", r1, r2, r3)
		}
		if r1.H > pickerWheelItemDIP+0.5 {
			t.Errorf("单行标签高度应不超过 34 DIP 行高: %+v", r1)
		}
	})

	t.Run("TallLabelClippedToRowHeight", func(t *testing.T) {
		boxTT := func(h float32) *ui.Tester {
			return prlNewTester(t, 240, func() {
				PickerView(ui.NewSignal(0), []string{"块"},
					PickerAriaLabel("高标签"),
					PickerRenderLabel(func(_ int, _ string) ui.Element {
						return ui.Box().Style(
							s.Width(10),
							s.Height(h),
							s.Background(tok.Primary),
						)
					}),
				)
			})
		}
		fits := boxTT(pickerWheelItemDIP)
		tall := boxTT(pickerWheelItemDIP * 2.5)
		prlAssertSameImage(t, "超高自定义节点应被裁剪在 34 DIP 行高内（与 34 高节点逐像素一致）", tall, fits)
		slider, ok := fits.AccessByRole(ui.RoleSlider, "高标签")
		if !ok {
			t.Fatal("高标签列缺少 RoleSlider")
		}
		band := ui.Rect{X: slider.Bounds.X, Y: slider.Bounds.Y + 103, W: slider.Bounds.W, H: pickerWheelItemDIP}
		if !prlHasColor(fits, band, tok.Primary, 20) {
			t.Errorf("行高裁剪后仍应看到 10×34 的主色块: band=%+v", band)
		}
	})

	t.Run("LongLabelNoColumnLeak", func(t *testing.T) {
		long := "这是一段非常非常长的自定义标签文字用来验证单行裁剪与列宽约束不会撑破三列布局继续写很长很长很长很长很长很长很长"
		cols := []PickerColumn{
			{Options: []string{long, "短"}},
			{Options: []string{"甲", "乙"}},
			{Options: []string{"上", "下"}},
		}
		baseTT := prlNewTester(t, 240, func() {
			PickerView(ui.NewSignal(0), nil, PickerColumns(cols), PickerAriaLabel("列"))
		})
		tt := prlNewTester(t, 240, func() {
			PickerView(ui.NewSignal(0), nil, PickerColumns(cols), PickerAriaLabel("列"),
				PickerRenderLabel(func(column int, option string) ui.Element {
					if column == 0 {
						return ui.Text(option).Style(s.TextColor(tok.Primary))
					}
					return ui.Text(option)
				}),
			)
		})
		for _, name := range []string{"列", "列 2", "列 3"} {
			got, okG := tt.AccessByRole(ui.RoleSlider, name)
			want, okW := baseTT.AccessByRole(ui.RoleSlider, name)
			if !okG || !okW {
				t.Fatalf("三列布局缺少 %q: custom=%v base=%v", name, okG, okW)
			}
			prlAssertRectNear(t, "超长标签下的列 "+name, got.Bounds, want.Bounds)
		}
		rect := prlMustFind(t, tt, long)
		if rect.H > pickerWheelItemDIP+0.5 || rect.H > 30 {
			t.Errorf("超长标签应单行不换行且高度不超过行高: %+v", rect)
		}
		col0Band := ui.Rect{X: 0, Y: rect.Y, W: 130, H: rect.H}
		if !prlHasColor(tt, col0Band, tok.Primary, 30) {
			t.Errorf("超长标签应在第 0 列内可见（从槽左缘开始并裁切）: rect=%+v", rect)
		}
		// 列 0 的主色文字不得侵入列 1/2 的 x 范围（x >= 130）。
		img := tt.Image()
		b := img.Bounds()
		leaks := 0
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := 130; x < b.Max.X; x++ {
				p := img.RGBAAt(x, y)
				if int(p.B)-int(p.R) > 30 && int(p.B)-int(p.G) > 20 && int(p.B) > 160 {
					leaks++
				}
			}
		}
		if leaks != 0 {
			t.Errorf("超长自定义标签有 %d 个主色像素侵入右侧列（x>=130）", leaks)
		}
	})
}

// TestUIUXMobilePickerRenderLabelLoading 加载态仍替换为 SpinLoading/自定义加载
// 内容，不调用标签 builder；关闭加载显示滚轮时才调用。
func TestUIUXMobilePickerRenderLabelLoading(t *testing.T) {
	withPickerDefaultLocale(t)
	var calls int
	render := PickerRenderLabel(func(int, string) ui.Element {
		calls++
		return ui.Text("自定义")
	})
	pickerTT := prlNewTester(t, 600, func() {
		Picker(ui.NewSignal(0), []string{"甲", "乙"}, PickerColumns([]PickerColumn{{Options: []string{"甲", "乙"}}}),
			PickerLoading(true), render)
	})
	if calls != 0 || pickerTT.HasExactText("自定义") {
		t.Errorf("Picker 加载态不应构建/调用自定义标签: calls=%d texts=%q", calls, pickerTT.Texts())
	}
	viewTT := prlNewTester(t, 240, func() {
		PickerView(ui.NewSignal(0), []string{"甲", "乙"}, PickerLoading(true), render)
	})
	if calls != 0 || viewTT.HasExactText("自定义") {
		t.Errorf("PickerView 加载态不应构建/调用自定义标签: calls=%d texts=%q", calls, viewTT.Texts())
	}

	dateCalls := 0
	dateTT := prlNewTester(t, 240, func() {
		DatePickerView(ui.NewSignal(time.Date(2026, 6, 15, 0, 0, 0, 0, time.Local)),
			DatePickerLoading(true),
			DatePickerRenderLabel(func(DatePickerPrecisionKind, int) ui.Element {
				dateCalls++
				return ui.Text("日期自定义")
			}),
		)
	})
	if dateCalls != 0 || dateTT.HasExactText("日期自定义") {
		t.Errorf("DatePickerView 加载态不应构建/调用日期标签: calls=%d texts=%q", dateCalls, dateTT.Texts())
	}
}
