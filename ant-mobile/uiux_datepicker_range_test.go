package antmobile

import (
	"image"
	"math"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// dpRangeNums 生成 lo..hi 的十进制标签，便于断言整列候选。
func dpRangeNums(lo, hi int) []string {
	out := make([]string, 0, hi-lo+1)
	for v := lo; v <= hi; v++ {
		out = append(out, strconv.Itoa(v))
	}
	return out
}

func dpRangeTextIndex(texts []string, want string) int {
	for i, s := range texts {
		if s == want {
			return i
		}
	}
	return -1
}

// dpRangeColumnTexts 从 Tester 的文本序列里按本地化列名“年 / 月 / 日”切出三列
// 候选；precision 收起后缺少对应列时返回 nil。滚轮把全部候选行都放进树中，
// 所以这里能核对整列候选而不只是当前选中项。
func dpRangeColumnTexts(t *testing.T, tt *ui.Tester) (years, months, days []string) {
	t.Helper()
	texts := tt.Texts()
	y := dpRangeTextIndex(texts, loc().WheelYear)
	if y < 0 {
		t.Fatalf("未找到年份列 %q，texts=%q", loc().WheelYear, texts)
	}
	rest := texts[y+1:]
	m := dpRangeTextIndex(rest, loc().WheelMonth)
	if m < 0 {
		return append([]string(nil), rest...), nil, nil
	}
	years = append([]string(nil), rest[:m]...)
	rest = rest[m+1:]
	d := dpRangeTextIndex(rest, loc().WheelDay)
	if d < 0 {
		return years, append([]string(nil), rest...), nil
	}
	months = append([]string(nil), rest[:d]...)
	days = append([]string(nil), rest[d+1:]...)
	return years, months, days
}

func dpRangeAssertColumns(t *testing.T, tt *ui.Tester, wantYears, wantMonths, wantDays []string) {
	t.Helper()
	years, months, days := dpRangeColumnTexts(t, tt)
	if !slices.Equal(years, wantYears) || !slices.Equal(months, wantMonths) || !slices.Equal(days, wantDays) {
		t.Errorf("滚轮列候选不对：年=%q 月=%q 日=%q，want 年=%q 月=%q 日=%q",
			years, months, days, wantYears, wantMonths, wantDays)
	}
}

func dpRangeSlider(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleSlider, label)
	if !ok {
		t.Fatalf("找不到滚轮列 %q（应带本地化朗读名）", label)
	}
	return info
}

func dpRangeAssertSlider(t *testing.T, tt *ui.Tester, label, wantValue string, wantMin, wantMax, wantNow int) {
	t.Helper()
	info := dpRangeSlider(t, tt, label)
	if info.Value != wantValue || int(info.Min) != wantMin || int(info.Max) != wantMax || int(info.Now) != wantNow {
		t.Errorf("滚轮列 %q：Value=%q Min=%.0f Max=%.0f Now=%.0f，want Value=%q Min=%d Max=%d Now=%d",
			label, info.Value, info.Min, info.Max, info.Now, wantValue, wantMin, wantMax, wantNow)
	}
}

func dpRangeNoSlider(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if info, ok := tt.AccessByRole(ui.RoleSlider, label); ok {
		t.Errorf("precision 收起后不应有 %q 列，得到 %+v", label, info)
	}
}

func dpRangeImage(build func(), width, height float32) *image.RGBA {
	tt := ui.NewTester(func() {
		Apply(Light())
		build()
	}, width, height)
	defer tt.Close()
	tt.Frame()
	return tt.Image()
}

func dpRangeRectNear(t *testing.T, name string, got, want ui.Rect) {
	t.Helper()
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) <= 0.1 }
	if !near(got.X, want.X) || !near(got.Y, want.Y) || !near(got.W, want.W) || !near(got.H, want.H) {
		t.Errorf("%s 几何变化：got=%+v，want=%+v", name, got, want)
	}
}

// TestUIUXDatePickerRangeDefaultColumns 默认仍为当前年±10 的三列，Aria 朗读名
// 与选中值保持旧行为。
func TestUIUXDatePickerRangeDefaultColumns(t *testing.T) {
	withPickerDefaultLocale(t)
	now := time.Now()
	initial := time.Date(now.Year(), 6, 15, 9, 15, 30, 0, time.Local)
	date := ui.NewSignal(initial)
	selects, changes := 0, 0
	tt := ui.NewTester(func() {
		DatePickerView(date,
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(time.Time) { changes++ }),
		)
	}, 390, 240)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if selects != 0 || changes != 0 || !date.Peek().Equal(initial) {
		t.Fatalf("默认 DatePickerView 初始挂载不应回调或改写值：selects=%d changes=%d date=%v", selects, changes, date.Peek())
	}
	wantYears := dpRangeNums(now.Year()-10, now.Year()+10)
	wantDays := dpRangeNums(1, datePickerMonthDays(now.Year(), 6))
	dpRangeAssertColumns(t, tt, wantYears, dpRangeNums(1, 12), wantDays)
	dpRangeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(now.Year()), 0, 20, 10)
	dpRangeAssertSlider(t, tt, loc().WheelMonth, "6", 0, 11, 5)
	dpRangeAssertSlider(t, tt, loc().WheelDay, "15", 0, len(wantDays)-1, 14)
}

// TestUIUXDatePickerRangeDefaultGeometryAndVisual 默认 DatePicker 的标题、按钮与
// 三列滚轮几何保持 Round 260 基线；零值/未知精度/零值边界都回落旧默认，显式
// 完整年份边界在默认值范围内与旧视觉逐像素一致。
func TestUIUXDatePickerRangeDefaultGeometryAndVisual(t *testing.T) {
	withPickerDefaultLocale(t)
	now := time.Now()
	initial := time.Date(now.Year(), 6, 15, 9, 15, 30, 0, time.Local)

	date := ui.NewSignal(initial)
	tt := ui.NewTester(func() {
		DatePicker(date, DatePickerTitle("选择日期"))
	}, 390, 600)
	defer tt.Close()
	tt.Frame()

	wantCols := dpRangeNums(now.Year()-10, now.Year()+10)
	dpRangeAssertColumns(t, tt,
		wantCols,
		dpRangeNums(1, 12),
		dpRangeNums(1, datePickerMonthDays(now.Year(), 6)),
	)

	cancel, ok := tt.AccessByRole(ui.RoleButton, loc().Cancel)
	if !ok {
		t.Fatalf("默认 DatePicker 缺少取消按钮")
	}
	confirm, ok := tt.AccessByRole(ui.RoleButton, loc().ConfirmPicker)
	if !ok {
		t.Fatalf("默认 DatePicker 缺少确定按钮")
	}
	title, ok := tt.AccessNamed("选择日期")
	if !ok {
		t.Fatalf("默认 DatePicker 缺少标题")
	}
	year := dpRangeSlider(t, tt, loc().WheelYear)
	month := dpRangeSlider(t, tt, loc().WheelMonth)
	day := dpRangeSlider(t, tt, loc().WheelDay)

	// 基线取自 Round 260（HEAD 64aec7b9）默认 DatePicker @390×600：头部按钮与
	// 标题位置、300 高面板内 240 滚轮区（含 46.541 高头部）及三列各 130 宽。
	dpRangeRectNear(t, "取消按钮", cancel.Bounds, ui.Rect{X: 4, Y: 4, W: 48.307693, H: 37.541092})
	dpRangeRectNear(t, "标题", title.Bounds, ui.Rect{X: 162.6923, Y: 12, W: 64.61539, H: 21.541092})
	dpRangeRectNear(t, "确定按钮", confirm.Bounds, ui.Rect{X: 337.69232, Y: 4, W: 48.30768, H: 37.541092})
	dpRangeRectNear(t, "年列", year.Bounds, ui.Rect{X: 0, Y: 46.541092, W: 130, H: 253.45891})
	dpRangeRectNear(t, "月列", month.Bounds, ui.Rect{X: 130, Y: 46.541092, W: 130, H: 253.45891})
	dpRangeRectNear(t, "日列", day.Bounds, ui.Rect{X: 260, Y: 46.541092, W: 130, H: 253.45891})
	if year.Bounds.Y+year.Bounds.H < 299.9 || year.Bounds.Y+year.Bounds.H > 300.1 {
		t.Errorf("默认 DatePicker 总高应保持 300，滚轮底边=%.4f", year.Bounds.Y+year.Bounds.H)
	}
	if day.Bounds.X+day.Bounds.W < 389.9 || day.Bounds.X+day.Bounds.W > 390.1 {
		t.Errorf("默认 DatePicker 宽度应填满 390，右边界=%.4f", day.Bounds.X+day.Bounds.W)
	}

	newView := func(opts ...DatePickerOption) func() {
		return func() { DatePickerView(ui.NewSignal(initial), opts...) }
	}
	newPopup := func(opts ...DatePickerOption) func() {
		return func() {
			DatePicker(ui.NewSignal(initial), append([]DatePickerOption{DatePickerTitle("选择日期")}, opts...)...)
		}
	}
	fullMin := time.Date(now.Year()-10, 1, 1, 0, 0, 0, 0, time.Local)
	fullMax := time.Date(now.Year()+10, 12, 31, 0, 0, 0, 0, time.Local)
	for _, kind := range []DatePickerPrecisionKind{"", DatePickerPrecisionDay} {
		viewBase := dpRangeImage(newView(), 390, 240)
		viewDay := dpRangeImage(newView(DatePickerPrecision(kind)), 390, 240)
		assertSameImage(t, "DatePickerView Precision("+string(kind)+") vs 默认 Day", viewBase, viewDay)
		popupBase := dpRangeImage(newPopup(), 390, 600)
		popupDay := dpRangeImage(newPopup(DatePickerPrecision(kind)), 390, 600)
		assertSameImage(t, "DatePicker Precision("+string(kind)+") vs 默认 Day", popupBase, popupDay)
	}
	for _, kind := range []DatePickerPrecisionKind{"bogus"} {
		viewDay := dpRangeImage(newView(DatePickerPrecision(kind)), 390, 240)
		assertSameImage(t, "未知精度 "+string(kind)+" 回退 Day（View）", dpRangeImage(newView(), 390, 240), viewDay)
		popupDay := dpRangeImage(newPopup(DatePickerPrecision(kind)), 390, 600)
		assertSameImage(t, "未知精度 "+string(kind)+" 回退 Day（DatePicker）", dpRangeImage(newPopup(), 390, 600), popupDay)
	}
	viewExplicit := dpRangeImage(newView(DatePickerMin(fullMin), DatePickerMax(fullMax)), 390, 240)
	assertSameImage(t, "DatePickerView 显式完整年份范围 vs 默认", dpRangeImage(newView(), 390, 240), viewExplicit)
	popupExplicit := dpRangeImage(newPopup(DatePickerMin(fullMin), DatePickerMax(fullMax)), 390, 600)
	assertSameImage(t, "DatePicker 显式完整年份范围 vs 默认", dpRangeImage(newPopup(), 390, 600), popupExplicit)
	viewZeroBounds := dpRangeImage(newView(DatePickerMin(time.Time{}), DatePickerMax(time.Time{})), 390, 240)
	assertSameImage(t, "DatePickerView 零值 Min/Max 视为未设置", dpRangeImage(newView(), 390, 240), viewZeroBounds)
	popupZeroBounds := dpRangeImage(newPopup(DatePickerMin(time.Time{}), DatePickerMax(time.Time{})), 390, 600)
	assertSameImage(t, "DatePicker 零值 Min/Max 视为未设置", dpRangeImage(newPopup(), 390, 600), popupZeroBounds)
}

// TestUIUXDatePickerRangeDayColumnsAndLinkage 覆盖题目给定范围
// 2026-03-15..2026-04-10：年 2026、月 3..4、三月 15..31 / 四月 1..10；切月时
// 日列收缩并把越界日夹到上限 / 下限，点击与回调真实生效。
func TestUIUXDatePickerRangeDayColumnsAndLinkage(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 0, 0, 0, 0, tz)
	max := time.Date(2026, 4, 10, 0, 0, 0, 0, tz)
	initial := time.Date(2026, 3, 20, 9, 15, 30, 0, tz)
	date := ui.NewSignal(initial)
	var selects int
	var changes, changeSees []time.Time
	tt := ui.NewTester(func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) {
				changes = append(changes, v)
				changeSees = append(changeSees, date.Peek())
			}),
		)
	}, 390, 240)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	if selects != 0 || len(changes) != 0 || !date.Peek().Equal(initial) {
		t.Fatalf("显式范围初始挂载不应回调或改写范围内值：selects=%d changes=%v date=%v", selects, changes, date.Peek())
	}
	dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, dpRangeNums(15, 31))
	dpRangeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 0, 0)
	dpRangeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 1, 0)
	dpRangeAssertSlider(t, tt, loc().WheelDay, "20", 0, 16, 5)

	// 点相邻的 21 日：日列候选可点击选中。
	if err := tt.Click("21"); err != nil {
		t.Fatalf("点击三月 21 日失败：%v", err)
	}
	tt.Frame()
	want := time.Date(2026, 3, 21, 9, 15, 30, 0, tz)
	if !date.Peek().Equal(want) || len(changes) != 1 || !changes[0].Equal(want) ||
		len(changeSees) != 1 || !changeSees[0].Equal(want) || selects != 1 {
		t.Fatalf("点击 21 应写回并回调一次（回调时 value 已更新）：date=%v changes=%v sees=%v selects=%d",
			date.Peek(), changes, changeSees, selects)
	}
	tt.Advance(500 * time.Millisecond)
	// 键盘 End 到日列上限 31 日（滚轮边界项可用键盘选中）。
	if err := tt.Focus(loc().WheelDay); err != nil {
		t.Fatalf("聚焦日列失败：%v", err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	want = time.Date(2026, 3, 31, 9, 15, 30, 0, tz)
	if !date.Peek().Equal(want) || len(changes) != 2 || !changes[1].Equal(want) || selects != 2 {
		t.Fatalf("日列 End 应选到 31 日并回调一次：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
	}
	dpRangeAssertSlider(t, tt, loc().WheelDay, "31", 0, 16, 16)
	tt.Advance(500 * time.Millisecond)

	// 切到四月：日列缩为 1..10，原 31 日夹到 max 的 10 日。
	if err := tt.Click("4"); err != nil {
		t.Fatalf("点击四月失败：%v", err)
	}
	tt.Frame()
	want = time.Date(2026, 4, 10, 9, 15, 30, 0, tz)
	dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, dpRangeNums(1, 10))
	dpRangeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 1, 1)
	dpRangeAssertSlider(t, tt, loc().WheelDay, "10", 0, 9, 9)
	if !date.Peek().Equal(want) || len(changes) != 3 || !changes[2].Equal(want) || selects != 3 {
		t.Fatalf("切四月应夹到 2026-04-10 并回调：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
	}
	tt.Advance(500 * time.Millisecond)

	// 键盘 Home 到日列下限 1 日：保留时分秒。
	if err := tt.Focus(loc().WheelDay); err != nil {
		t.Fatalf("聚焦日列失败：%v", err)
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	want = time.Date(2026, 4, 1, 9, 15, 30, 0, tz)
	dpRangeAssertSlider(t, tt, loc().WheelDay, "1", 0, 9, 0)
	if !date.Peek().Equal(want) || len(changes) != 4 || !changes[3].Equal(want) || selects != 4 {
		t.Fatalf("日列 Home 到 4 月 1 日不对：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
	}
	tt.Advance(500 * time.Millisecond)

	// 切回三月：日列回到 15..31，原 1 日夹到 min 的 15 日。
	if err := tt.Click("3"); err != nil {
		t.Fatalf("点击三月失败：%v", err)
	}
	tt.Frame()
	want = time.Date(2026, 3, 15, 9, 15, 30, 0, tz)
	dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, dpRangeNums(15, 31))
	dpRangeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 1, 0)
	dpRangeAssertSlider(t, tt, loc().WheelDay, "15", 0, 16, 0)
	if !date.Peek().Equal(want) || len(changes) != 5 || !changes[4].Equal(want) || selects != 5 {
		t.Fatalf("切回三月应夹到 2026-03-15 并回调：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
	}
}

// TestUIUXDatePickerRangeCrossYearLinkage 覆盖跨年边界 2025-11-20..2026-02-10：
// 年→月→日逐级候选收紧；切年 / 切月同时把月和日夹进新范围。
func TestUIUXDatePickerRangeCrossYearLinkage(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2025, 11, 20, 0, 0, 0, 0, tz)
	max := time.Date(2026, 2, 10, 0, 0, 0, 0, tz)
	initial := time.Date(2025, 12, 15, 10, 0, 0, 0, tz)
	date := ui.NewSignal(initial)
	var selects int
	var changes []time.Time
	tt := ui.NewTester(func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	}, 390, 240)
	defer tt.Close()
	tt.Frame()

	dpRangeAssertColumns(t, tt, []string{"2025", "2026"}, dpRangeNums(11, 12), dpRangeNums(1, 31))
	dpRangeAssertSlider(t, tt, loc().WheelYear, "2025", 0, 1, 0)
	dpRangeAssertSlider(t, tt, loc().WheelMonth, "12", 0, 1, 1)
	dpRangeAssertSlider(t, tt, loc().WheelDay, "15", 0, 30, 14)

	// 切 2026：月只 1..2、二月日只 1..10；原 12 月 15 日夹为 2 月 10 日。
	if err := tt.Click("2026"); err != nil {
		t.Fatalf("点击 2026 年失败：%v", err)
	}
	tt.Frame()
	want := time.Date(2026, 2, 10, 10, 0, 0, 0, tz)
	dpRangeAssertColumns(t, tt, []string{"2025", "2026"}, []string{"1", "2"}, dpRangeNums(1, 10))
	dpRangeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 1, 1)
	dpRangeAssertSlider(t, tt, loc().WheelMonth, "2", 0, 1, 1)
	dpRangeAssertSlider(t, tt, loc().WheelDay, "10", 0, 9, 9)
	if !date.Peek().Equal(want) || len(changes) != 1 || !changes[0].Equal(want) || selects != 1 {
		t.Fatalf("切 2026 应夹到 2026-02-10 并回调：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
	}
	tt.Advance(500 * time.Millisecond)

	// 切回 2025：月 11..12，原 2 月夹到 11 月，原 10 日夹到 min 的 20 日。
	if err := tt.Click("2025"); err != nil {
		t.Fatalf("点击 2025 年失败：%v", err)
	}
	tt.Frame()
	want = time.Date(2025, 11, 20, 10, 0, 0, 0, tz)
	dpRangeAssertColumns(t, tt, []string{"2025", "2026"}, dpRangeNums(11, 12), dpRangeNums(20, 30))
	dpRangeAssertSlider(t, tt, loc().WheelYear, "2025", 0, 1, 0)
	dpRangeAssertSlider(t, tt, loc().WheelMonth, "11", 0, 1, 0)
	dpRangeAssertSlider(t, tt, loc().WheelDay, "20", 0, 10, 0)
	if !date.Peek().Equal(want) || len(changes) != 2 || !changes[1].Equal(want) || selects != 2 {
		t.Fatalf("切回 2025 应夹到 2025-11-20 并回调：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
	}
	tt.Advance(500 * time.Millisecond)

	// 切 2025 年 12 月：日列回到 1..31，20 日保持。
	if err := tt.Click("12"); err != nil {
		t.Fatalf("点击 12 月失败：%v", err)
	}
	tt.Frame()
	want = time.Date(2025, 12, 20, 10, 0, 0, 0, tz)
	dpRangeAssertColumns(t, tt, []string{"2025", "2026"}, dpRangeNums(11, 12), dpRangeNums(1, 31))
	if !date.Peek().Equal(want) || len(changes) != 3 || !changes[2].Equal(want) || selects != 3 {
		t.Fatalf("切到 2025-12 不应改写 20 日：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
	}
}

// TestUIUXDatePickerRangePrecisionView 验证 DatePickerView 的 precision 列数、
// 候选与回调输出：Year 只年列→1/1 00:00；Month 年月两列→当月 1 日 00:00 且
// 年份边界收紧月份；Day 三列保留时分秒。
func TestUIUXDatePickerRangePrecisionView(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2024, 5, 10, 0, 0, 0, 0, tz)
	max := time.Date(2026, 9, 20, 0, 0, 0, 0, tz)
	initial := time.Date(2025, 6, 15, 9, 15, 30, 0, tz)

	t.Run("day", func(t *testing.T) {
		dayInitial := initial.AddDate(0, 0, 4)
		date := ui.NewSignal(dayInitial)
		var selects int
		var changes []time.Time
		tt := ui.NewTester(func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max), DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		dpRangeAssertColumns(t, tt, []string{"2024", "2025", "2026"}, dpRangeNums(1, 12), dpRangeNums(1, 30))
		if err := tt.Click("20"); err != nil {
			t.Fatalf("点击 20 日失败：%v", err)
		}
		tt.Frame()
		want := time.Date(2025, 6, 20, 9, 15, 30, 0, tz)
		if !date.Peek().Equal(want) || len(changes) != 1 || !changes[0].Equal(want) || selects != 1 {
			t.Fatalf("Day 精度应保留时分秒：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
		}
		tt.Advance(500 * time.Millisecond)
		if err := tt.Click("2026"); err != nil {
			t.Fatalf("点击 2026 年失败：%v", err)
		}
		tt.Frame()
		want = time.Date(2026, 6, 20, 9, 15, 30, 0, tz)
		dpRangeAssertColumns(t, tt, []string{"2024", "2025", "2026"}, dpRangeNums(1, 9), dpRangeNums(1, 30))
		if !date.Peek().Equal(want) || len(changes) != 2 || !changes[1].Equal(want) {
			t.Fatalf("Day 精度切 2026 后应保留月日时分秒且月列收紧到 1..9：date=%v changes=%v", date.Peek(), changes)
		}
	})

	t.Run("month", func(t *testing.T) {
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := ui.NewTester(func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max), DatePickerPrecision(DatePickerPrecisionMonth),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		dpRangeAssertColumns(t, tt, []string{"2024", "2025", "2026"}, dpRangeNums(1, 12), nil)
		dpRangeNoSlider(t, tt, loc().WheelDay)
		if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
			t.Fatalf("Month 初始值应保持原样且不回调：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		if err := tt.Click("4"); err != nil {
			t.Fatalf("点击 4 月失败：%v", err)
		}
		tt.Frame()
		want := time.Date(2025, 4, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(want) || len(changes) != 1 || !changes[0].Equal(want) || selects != 1 {
			t.Fatalf("Month 精度应输出当月 1 日 00:00：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
		}
		tt.Advance(500 * time.Millisecond)
		if err := tt.Click("2024"); err != nil {
			t.Fatalf("点击 2024 年失败：%v", err)
		}
		tt.Frame()
		want = time.Date(2024, 5, 1, 0, 0, 0, 0, tz)
		dpRangeAssertColumns(t, tt, []string{"2024", "2025", "2026"}, dpRangeNums(5, 12), nil)
		dpRangeAssertSlider(t, tt, loc().WheelYear, "2024", 0, 2, 0)
		dpRangeAssertSlider(t, tt, loc().WheelMonth, "5", 0, 7, 0)
		if !date.Peek().Equal(want) || len(changes) != 2 || !changes[1].Equal(want) || selects != 2 {
			t.Fatalf("Month 精度切最小年份应把 4 月夹到 5 月并输出 2024-05-01：date=%v changes=%v", date.Peek(), changes)
		}
	})

	t.Run("year", func(t *testing.T) {
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := ui.NewTester(func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max), DatePickerPrecision(DatePickerPrecisionYear),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		dpRangeAssertColumns(t, tt, []string{"2024", "2025", "2026"}, nil, nil)
		dpRangeNoSlider(t, tt, loc().WheelMonth)
		dpRangeNoSlider(t, tt, loc().WheelDay)
		dpRangeAssertSlider(t, tt, loc().WheelYear, "2025", 0, 2, 1)
		if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
			t.Fatalf("Year 初始值应保持原样且不回调：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		if err := tt.Click("2026"); err != nil {
			t.Fatalf("点击 2026 年失败：%v", err)
		}
		tt.Frame()
		want := time.Date(2026, 1, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(want) || len(changes) != 1 || !changes[0].Equal(want) || selects != 1 {
			t.Fatalf("Year 精度应输出当年 1 月 1 日 00:00：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
		}
		tt.Advance(500 * time.Millisecond)
		if err := tt.Click("2024"); err != nil {
			t.Fatalf("点击 2024 年失败：%v", err)
		}
		tt.Frame()
		want = time.Date(2024, 1, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(want) || len(changes) != 2 || !changes[1].Equal(want) || selects != 2 {
			t.Fatalf("Year 精度切 2024 应输出 2024-01-01：date=%v changes=%v", date.Peek(), changes)
		}
	})
}

// TestUIUXDatePickerRangePrecisionPopup 验证 DatePicker 弹层在三种精度下的
// 列数、实时 OnChange 草稿值与确认写回值的最终输出。
func TestUIUXDatePickerRangePrecisionPopup(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2024, 5, 10, 0, 0, 0, 0, tz)
	max := time.Date(2026, 9, 20, 0, 0, 0, 0, tz)
	initial := time.Date(2025, 6, 15, 9, 15, 30, 0, tz)

	t.Run("year", func(t *testing.T) {
		date := ui.NewSignal(initial)
		var changes, confirms []time.Time
		tt := ui.NewTester(func() {
			DatePicker(date, DatePickerTitle("选择日期"),
				DatePickerMin(min), DatePickerMax(max), DatePickerPrecision(DatePickerPrecisionYear),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
				DatePickerOnConfirm(func(v time.Time) { confirms = append(confirms, v) }),
			)
		}, 390, 320)
		defer tt.Close()
		tt.Frame()
		dpRangeAssertColumns(t, tt, []string{"2024", "2025", "2026"}, nil, nil)
		dpRangeNoSlider(t, tt, loc().WheelMonth)
		dpRangeNoSlider(t, tt, loc().WheelDay)
		if err := tt.Click("2026"); err != nil {
			t.Fatalf("点击 2026 年失败：%v", err)
		}
		tt.Frame()
		want := time.Date(2026, 1, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(initial) || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("Year 弹层 OnChange 应为 2026-01-01 且确认前不改 value：date=%v changes=%v", date.Peek(), changes)
		}
		if err := tt.Click(loc().ConfirmPicker); err != nil {
			t.Fatalf("点击确定失败：%v", err)
		}
		tt.Frame()
		if !date.Peek().Equal(want) || len(confirms) != 1 || !confirms[0].Equal(want) || len(changes) != 1 {
			t.Fatalf("Year 确认应写回并回调 2026-01-01：date=%v confirms=%v changes=%v", date.Peek(), confirms, changes)
		}
	})

	t.Run("month", func(t *testing.T) {
		date := ui.NewSignal(initial)
		var changes, confirms []time.Time
		tt := ui.NewTester(func() {
			DatePicker(date, DatePickerTitle("选择日期"),
				DatePickerMin(min), DatePickerMax(max), DatePickerPrecision(DatePickerPrecisionMonth),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
				DatePickerOnConfirm(func(v time.Time) { confirms = append(confirms, v) }),
			)
		}, 390, 320)
		defer tt.Close()
		tt.Frame()
		dpRangeAssertColumns(t, tt, []string{"2024", "2025", "2026"}, dpRangeNums(1, 12), nil)
		dpRangeNoSlider(t, tt, loc().WheelDay)
		if err := tt.Click("4"); err != nil {
			t.Fatalf("点击 4 月失败：%v", err)
		}
		tt.Frame()
		want := time.Date(2025, 4, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(initial) || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("Month 弹层 OnChange 应为 2025-04-01 且确认前不改 value：date=%v changes=%v", date.Peek(), changes)
		}
		if err := tt.Click(loc().ConfirmPicker); err != nil {
			t.Fatalf("点击确定失败：%v", err)
		}
		tt.Frame()
		if !date.Peek().Equal(want) || len(confirms) != 1 || !confirms[0].Equal(want) || len(changes) != 1 {
			t.Fatalf("Month 确认应写回并回调 2025-04-01：date=%v confirms=%v changes=%v", date.Peek(), confirms, changes)
		}
	})

	t.Run("day", func(t *testing.T) {
		dayInitial := initial.AddDate(0, 0, 4)
		date := ui.NewSignal(dayInitial)
		var changes, confirms []time.Time
		tt := ui.NewTester(func() {
			DatePicker(date, DatePickerTitle("选择日期"),
				DatePickerMin(min), DatePickerMax(max), DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
				DatePickerOnConfirm(func(v time.Time) { confirms = append(confirms, v) }),
			)
		}, 390, 320)
		defer tt.Close()
		tt.Frame()
		dpRangeAssertColumns(t, tt, []string{"2024", "2025", "2026"}, dpRangeNums(1, 12), dpRangeNums(1, 30))
		if err := tt.Click("20"); err != nil {
			t.Fatalf("点击 20 日失败：%v", err)
		}
		tt.Frame()
		want := time.Date(2025, 6, 20, 9, 15, 30, 0, tz)
		if !date.Peek().Equal(dayInitial) || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("Day 弹层 OnChange 应保留时分秒且确认前不改 value：date=%v changes=%v", date.Peek(), changes)
		}
		if err := tt.Click(loc().ConfirmPicker); err != nil {
			t.Fatalf("点击确定失败：%v", err)
		}
		tt.Frame()
		if !date.Peek().Equal(want) || len(confirms) != 1 || !confirms[0].Equal(want) || len(changes) != 1 {
			t.Fatalf("Day 确认应写回并回调 2025-06-20 09:15:30：date=%v confirms=%v changes=%v", date.Peek(), confirms, changes)
		}
	})
}

// TestUIUXDatePickerRangeViewExternalClamp 验证 DatePickerView 在显式范围下的
// 外部 Set：超界夹取并写回、回调只触发一次且看到已夹取值；范围内保持原值、
// 回调参数按精度归一；切换精度（Year/Month）后的显示与写回也一致。
func TestUIUXDatePickerRangeViewExternalClamp(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 0, 0, 0, 0, tz)
	max := time.Date(2026, 4, 10, 0, 0, 0, 0, tz)
	initial := time.Date(2026, 3, 20, 9, 15, 30, 0, tz)

	t.Run("day external set", func(t *testing.T) {
		date := ui.NewSignal(initial)
		var selects int
		var changes, changeSees []time.Time
		tt := ui.NewTester(func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) {
					changes = append(changes, v)
					changeSees = append(changeSees, date.Peek())
				}),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if selects != 0 || len(changes) != 0 {
			t.Fatalf("初始挂载不应回调：selects=%d changes=%v", selects, changes)
		}

		rawAbove := time.Date(2027, 1, 2, 5, 6, 7, 0, tz)
		wantAbove := time.Date(2026, 4, 10, 5, 6, 7, 0, tz)
		date.Set(rawAbove)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(wantAbove) || selects != 1 || len(changes) != 1 || !changes[0].Equal(wantAbove) ||
			len(changeSees) != 1 || !changeSees[0].Equal(wantAbove) {
			t.Fatalf("外部 Set 超上限应夹到 2026-04-10 并写回/回调一次：date=%v selects=%d changes=%v sees=%v",
				date.Peek(), selects, changes, changeSees)
		}
		dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, dpRangeNums(1, 10))
		dpRangeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 0, 0)
		dpRangeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 1, 1)
		dpRangeAssertSlider(t, tt, loc().WheelDay, "10", 0, 9, 9)

		rawBelow := time.Date(2025, 12, 31, 23, 59, 59, 0, tz)
		wantBelow := time.Date(2026, 3, 15, 23, 59, 59, 0, tz)
		date.Set(rawBelow)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(wantBelow) || selects != 2 || len(changes) != 2 || !changes[1].Equal(wantBelow) {
			t.Fatalf("外部 Set 超下限应夹到 2026-03-15 并写回/回调一次：date=%v selects=%d changes=%v",
				date.Peek(), selects, changes)
		}
		dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, dpRangeNums(15, 31))
		dpRangeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 1, 0)
		dpRangeAssertSlider(t, tt, loc().WheelDay, "15", 0, 16, 0)

		inRange := time.Date(2026, 4, 5, 1, 2, 3, 0, tz)
		date.Set(inRange)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(inRange) || selects != 3 || len(changes) != 3 || !changes[2].Equal(inRange) {
			t.Fatalf("范围内外部 Set 应保持原值并按日精度回调一次：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, dpRangeNums(1, 10))
		dpRangeAssertSlider(t, tt, loc().WheelDay, "5", 0, 9, 4)
	})

	t.Run("precision month external set", func(t *testing.T) {
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := ui.NewTester(func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max), DatePickerPrecision(DatePickerPrecisionMonth),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, nil)
		dpRangeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 1, 0)
		dpRangeNoSlider(t, tt, loc().WheelDay)
		if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
			t.Fatalf("Month 精度初始范围内值不应被改写或回调：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		date.Set(time.Date(2024, 1, 1, 8, 0, 0, 0, tz)) // 月精度超下限
		tt.Frame()
		tt.Frame()
		wantClamped := time.Date(2026, 3, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(wantClamped) || selects != 1 || len(changes) != 1 || !changes[0].Equal(wantClamped) {
			t.Fatalf("Month 精度外部超界应夹到 2026-03-01 并写回：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		rawInRange := time.Date(2026, 4, 15, 12, 0, 0, 0, tz)
		date.Set(rawInRange) // 月精度范围内（2026-04），日不参与范围
		tt.Frame()
		tt.Frame()
		wantCallback := time.Date(2026, 4, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(rawInRange) || selects != 2 || len(changes) != 2 || !changes[1].Equal(wantCallback) {
			t.Fatalf("Month 精度范围内外部 Set 应保留原值、回调归一当月 1 日：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, nil)
		dpRangeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 1, 1)
	})

	t.Run("precision year external set", func(t *testing.T) {
		yearMin := time.Date(2024, 5, 10, 0, 0, 0, 0, tz)
		yearMax := time.Date(2026, 9, 20, 0, 0, 0, 0, tz)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := ui.NewTester(func() {
			DatePickerView(date,
				DatePickerMin(yearMin), DatePickerMax(yearMax), DatePickerPrecision(DatePickerPrecisionYear),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		dpRangeAssertColumns(t, tt, []string{"2024", "2025", "2026"}, nil, nil)
		dpRangeNoSlider(t, tt, loc().WheelMonth)
		dpRangeNoSlider(t, tt, loc().WheelDay)
		if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
			t.Fatalf("Year 精度初始范围内值不应被改写或回调：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		date.Set(time.Date(2028, 7, 9, 10, 11, 12, 0, tz)) // 年精度超上限
		tt.Frame()
		tt.Frame()
		wantClamped := time.Date(2026, 1, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(wantClamped) || selects != 1 || len(changes) != 1 || !changes[0].Equal(wantClamped) {
			t.Fatalf("Year 精度外部超界应夹到 2026-01-01 并写回：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		rawInRange := time.Date(2024, 11, 30, 12, 0, 0, 0, tz)
		date.Set(rawInRange)
		tt.Frame()
		tt.Frame()
		wantCallback := time.Date(2024, 1, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(rawInRange) || selects != 2 || len(changes) != 2 || !changes[1].Equal(wantCallback) {
			t.Fatalf("Year 精度范围内外部 Set 应保留原值、回调归一 1 月 1 日：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		dpRangeAssertSlider(t, tt, loc().WheelYear, "2024", 0, 2, 0)
	})

	t.Run("initial out of range silently clamped", func(t *testing.T) {
		raw := time.Date(2027, 1, 2, 5, 6, 7, 0, tz)
		want := time.Date(2026, 4, 10, 5, 6, 7, 0, tz)
		date := ui.NewSignal(raw)
		var selects int
		var changes int
		tt := ui.NewTester(func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(time.Time) { changes++ }),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(want) || selects != 0 || changes != 0 {
			t.Fatalf("显式范围初始超界应静默夹取写回且不回调：date=%v selects=%d changes=%d", date.Peek(), selects, changes)
		}
		dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, dpRangeNums(1, 10))
		dpRangeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 1, 1)
		dpRangeAssertSlider(t, tt, loc().WheelDay, "10", 0, 9, 9)
	})
}

// TestUIUXDatePickerRangePopupExternalClamp 验证 DatePicker 弹层的外部超界值：
// 只更新夹取草稿、不写回也不触发 OnChange；确认写回夹取值；取消保持原值。
func TestUIUXDatePickerRangePopupExternalClamp(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 0, 0, 0, 0, tz)
	max := time.Date(2026, 4, 10, 0, 0, 0, 0, tz)
	initial := time.Date(2026, 3, 20, 9, 15, 30, 0, tz)

	t.Run("confirm writes clamped", func(t *testing.T) {
		raw := time.Date(2027, 1, 2, 5, 6, 7, 0, tz)
		want := time.Date(2026, 4, 10, 5, 6, 7, 0, tz)
		date := ui.NewSignal(initial)
		var changes int
		var confirms []time.Time
		cancels, closes := 0, 0
		tt := ui.NewTester(func() {
			DatePicker(date, DatePickerTitle("选择日期"),
				DatePickerMin(min), DatePickerMax(max),
				DatePickerOnChange(func(time.Time) { changes++ }),
				DatePickerOnConfirm(func(v time.Time) { confirms = append(confirms, v) }),
				DatePickerOnCancel(func() { cancels++ }),
				DatePickerOnClose(func() { closes++ }),
			)
		}, 390, 320)
		defer tt.Close()
		tt.Frame()
		date.Set(raw)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(raw) || changes != 0 {
			t.Fatalf("DatePicker 外部超界只同步夹取草稿，确认前不改 value/不触发 OnChange：date=%v changes=%d", date.Peek(), changes)
		}
		dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, dpRangeNums(1, 10))
		dpRangeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 1, 1)
		dpRangeAssertSlider(t, tt, loc().WheelDay, "10", 0, 9, 9)
		if err := tt.Click(loc().ConfirmPicker); err != nil {
			t.Fatalf("点击确定失败：%v", err)
		}
		tt.Frame()
		if !date.Peek().Equal(want) || len(confirms) != 1 || !confirms[0].Equal(want) ||
			changes != 0 || cancels != 0 || closes != 1 {
			t.Fatalf("确认应写回夹取日期并只确认一次：date=%v confirms=%v changes=%d cancels=%d closes=%d",
				date.Peek(), confirms, changes, cancels, closes)
		}
	})

	t.Run("cancel keeps raw value", func(t *testing.T) {
		raw := time.Date(2027, 1, 2, 5, 6, 7, 0, tz)
		date := ui.NewSignal(initial)
		changes, confirms := 0, 0
		cancels, closes := 0, 0
		tt := ui.NewTester(func() {
			DatePicker(date, DatePickerTitle("选择日期"),
				DatePickerMin(min), DatePickerMax(max),
				DatePickerOnChange(func(time.Time) { changes++ }),
				DatePickerOnConfirm(func(time.Time) { confirms++ }),
				DatePickerOnCancel(func() { cancels++ }),
				DatePickerOnClose(func() { closes++ }),
			)
		}, 390, 320)
		defer tt.Close()
		tt.Frame()
		date.Set(raw)
		tt.Frame()
		tt.Frame()
		if err := tt.Click(loc().Cancel); err != nil {
			t.Fatalf("点击取消失败：%v", err)
		}
		tt.Frame()
		if !date.Peek().Equal(raw) || changes != 0 || confirms != 0 || cancels != 1 || closes != 1 {
			t.Fatalf("取消应保持超界原值且不触发变更/确认：date=%v changes=%d confirms=%d cancels=%d closes=%d",
				date.Peek(), changes, confirms, cancels, closes)
		}
		dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, dpRangeNums(1, 10))
		dpRangeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 1, 1)
		dpRangeAssertSlider(t, tt, loc().WheelDay, "10", 0, 9, 9)
	})
}

// TestUIUXDatePickerRangeEdgeBounds 覆盖 min==max、min>max、只给一侧且与默认
// 区间反向、零值 time.Time、只给 Min/Max 一侧、日精度忽略时分边界与月精度
// 包含边界月等边界；全部确定性收敛、不 panic。
func TestUIUXDatePickerRangeEdgeBounds(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local

	t.Run("min equals max", func(t *testing.T) {
		point := time.Date(2026, 4, 10, 0, 0, 0, 0, tz)
		initial := time.Date(2026, 1, 1, 8, 0, 0, 0, tz)
		want := time.Date(2026, 4, 10, 8, 0, 0, 0, tz)
		date := ui.NewSignal(initial)
		var selects, changes int
		tt := ui.NewTester(func() {
			DatePickerView(date, DatePickerMin(point), DatePickerMax(point),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(time.Time) { changes++ }),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(want) || selects != 0 || changes != 0 {
			t.Fatalf("min==max 初始超界应静默夹到单点：date=%v selects=%d changes=%d", date.Peek(), selects, changes)
		}
		dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"4"}, []string{"10"})
		dpRangeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 0, 0)
		dpRangeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 0, 0)
		dpRangeAssertSlider(t, tt, loc().WheelDay, "10", 0, 0, 0)

		// 弹层同样单点：确认写回该单点、不 panic。
		popupDate := ui.NewSignal(initial)
		confirms := 0
		ttp := ui.NewTester(func() {
			DatePicker(popupDate, DatePickerTitle("选择日期"),
				DatePickerMin(point), DatePickerMax(point),
				DatePickerOnConfirm(func(time.Time) { confirms++ }),
			)
		}, 390, 320)
		defer ttp.Close()
		ttp.Frame()
		dpRangeAssertColumns(t, ttp, []string{"2026"}, []string{"4"}, []string{"10"})
		if err := ttp.Click(loc().ConfirmPicker); err != nil {
			t.Fatalf("单点范围点击确定失败：%v", err)
		}
		ttp.Frame()
		if !popupDate.Peek().Equal(want) || confirms != 1 {
			t.Fatalf("min==max 弹层确认应写回单点：date=%v confirms=%d", popupDate.Peek(), confirms)
		}
	})

	t.Run("min greater than max collapses to min", func(t *testing.T) {
		min := time.Date(2026, 5, 1, 0, 0, 0, 0, tz)
		max := time.Date(2026, 1, 1, 0, 0, 0, 0, tz)
		initial := time.Date(2026, 1, 1, 8, 0, 0, 0, tz)
		want := time.Date(2026, 5, 1, 8, 0, 0, 0, tz)
		date := ui.NewSignal(initial)
		tt := ui.NewTester(func() {
			DatePickerView(date, DatePickerMin(min), DatePickerMax(max))
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(want) {
			t.Fatalf("min>max 应收敛为 min 单点：date=%v want=%v", date.Peek(), want)
		}
		dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"5"}, []string{"1"})
	})

	t.Run("only max below default collapses to max", func(t *testing.T) {
		now := time.Now()
		onlyMax := time.Date(now.Year()-30, 2, 3, 0, 0, 0, 0, tz)
		date := ui.NewSignal(now)
		tt := ui.NewTester(func() {
			DatePickerView(date, DatePickerMax(onlyMax))
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		got := date.Peek()
		if got.Year() != onlyMax.Year() || got.Month() != 2 || got.Day() != 3 {
			t.Fatalf("只给远早于默认下界的 Max 应收敛到 max 单点：date=%v", got)
		}
		dpRangeAssertColumns(t, tt, []string{strconv.Itoa(onlyMax.Year())}, []string{"2"}, []string{"3"})
	})

	t.Run("only min above default collapses to min", func(t *testing.T) {
		now := time.Now()
		onlyMin := time.Date(now.Year()+30, 8, 9, 0, 0, 0, 0, tz)
		date := ui.NewSignal(now)
		tt := ui.NewTester(func() {
			DatePickerView(date, DatePickerMin(onlyMin))
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		got := date.Peek()
		if got.Year() != onlyMin.Year() || got.Month() != 8 || got.Day() != 9 {
			t.Fatalf("只给远晚于默认上界的 Min 应收敛到 min 单点：date=%v", got)
		}
		dpRangeAssertColumns(t, tt, []string{strconv.Itoa(onlyMin.Year())}, []string{"8"}, []string{"9"})
	})

	t.Run("only min or only max keeps other default side", func(t *testing.T) {
		now := time.Now()
		min := time.Date(now.Year(), 3, 15, 0, 0, 0, 0, tz)
		date := ui.NewSignal(time.Date(now.Year(), 6, 15, 9, 0, 0, 0, tz))
		tt := ui.NewTester(func() {
			DatePickerView(date, DatePickerMin(min))
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		dpRangeAssertColumns(t, tt,
			dpRangeNums(now.Year(), now.Year()+10),
			dpRangeNums(3, 12),
			dpRangeNums(1, 30),
		)

		max := time.Date(now.Year(), 4, 10, 0, 0, 0, 0, tz)
		date2 := ui.NewSignal(time.Date(now.Year(), 6, 15, 9, 0, 0, 0, tz))
		tt2 := ui.NewTester(func() {
			DatePickerView(date2, DatePickerMax(max))
		}, 390, 240)
		defer tt2.Close()
		tt2.Frame()
		dpRangeAssertColumns(t, tt2,
			dpRangeNums(now.Year()-10, now.Year()),
			dpRangeNums(1, 4),
			dpRangeNums(1, 10),
		)
	})

	t.Run("day precision ignores clock in bounds", func(t *testing.T) {
		min := time.Date(2026, 3, 15, 23, 0, 0, 0, tz)
		max := time.Date(2026, 4, 10, 1, 0, 0, 0, tz)
		initial := time.Date(2026, 3, 15, 0, 30, 0, 0, tz)
		date := ui.NewSignal(initial)
		var changes []time.Time
		tt := ui.NewTester(func() {
			DatePickerView(date, DatePickerMin(min), DatePickerMax(max),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(initial) || len(changes) != 0 {
			t.Fatalf("min 当天 00:30（早于 min 的 23:00 钟点）在日精度仍应包含：date=%v changes=%v", date.Peek(), changes)
		}
		dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, dpRangeNums(15, 31))
		late := time.Date(2026, 4, 10, 23, 59, 0, 0, tz)
		date.Set(late)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(late) || len(changes) != 1 || !changes[0].Equal(late) {
			t.Fatalf("max 当天 23:59（晚于 max 的 01:00 钟点）在日精度仍应包含：date=%v changes=%v", date.Peek(), changes)
		}
	})

	t.Run("month precision includes min month despite later day", func(t *testing.T) {
		min := time.Date(2026, 3, 31, 0, 0, 0, 0, tz)
		max := time.Date(2026, 4, 1, 0, 0, 0, 0, tz)
		initial := time.Date(2026, 3, 1, 9, 0, 0, 0, tz)
		date := ui.NewSignal(initial)
		var selects, changes int
		tt := ui.NewTester(func() {
			DatePickerView(date, DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionMonth),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(time.Time) { changes++ }),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, nil)
		dpRangeNoSlider(t, tt, loc().WheelDay)
		if !date.Peek().Equal(initial) || selects != 0 || changes != 0 {
			t.Fatalf("月精度下 3 月 1 日应包含在 [minMonth,maxMonth] 内且不改写：date=%v selects=%d changes=%d",
				date.Peek(), selects, changes)
		}
		if err := tt.Click("4"); err != nil {
			t.Fatalf("点击 4 月失败：%v", err)
		}
		tt.Frame()
		want := time.Date(2026, 4, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(want) || selects != 1 || changes != 1 {
			t.Fatalf("月精度切 4 月应输出 2026-04-01 00:00：date=%v selects=%d changes=%d", date.Peek(), selects, changes)
		}
	})
}

// TestUIUXDatePickerRangeZeroSignalStrict 零值受控信号在显式范围内仍遵守构建期
// 不写回、不回调；首次滚轮交互写回夹取后的有效日期。
func TestUIUXDatePickerRangeZeroSignalStrict(t *testing.T) {
	withPickerDefaultLocale(t)
	now := time.Now()
	baseYear := now.Year() - 1
	tz := time.Local
	min := time.Date(baseYear, 3, 15, 0, 0, 0, 0, tz)
	max := time.Date(baseYear, 4, 10, 0, 0, 0, 0, tz)
	date := ui.NewSignal(time.Time{})
	var selects int
	var changes []time.Time
	tt := ui.NewTester(func() {
		DatePickerView(date, DatePickerMin(min), DatePickerMax(max),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	}, 390, 240)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if !date.Peek().IsZero() || selects != 0 || len(changes) != 0 {
		t.Fatalf("零值显式范围初始挂载不应写回或回调：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
	}
	dpRangeAssertColumns(t, tt,
		[]string{strconv.Itoa(baseYear)}, []string{"3", "4"}, dpRangeNums(1, 10))
	dpRangeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(baseYear), 0, 0, 0)
	dpRangeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 1, 1)
	dpRangeAssertSlider(t, tt, loc().WheelDay, "10", 0, 9, 9)
	if err := tt.Focus(loc().WheelDay); err != nil {
		t.Fatalf("零值首次聚焦日列失败：%v", err)
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	got := date.Peek()
	if got.Year() != baseYear || got.Month() != 4 || got.Day() != 1 ||
		selects != 1 || len(changes) != 1 || !changes[0].Equal(got) {
		t.Fatalf("零值首次滚动应写回 4 月 1 日并触发一次旧→新回调：date=%v selects=%d changes=%v", got, selects, changes)
	}
}

// TestUIUXDatePickerRangeDefaultCallbacks 确认新增范围 / 精度选项没有改变默认
// 弹层的确认 / 取消 / 实时 OnChange / 旧 OnSelect 顺序与外值保护。
func TestUIUXDatePickerRangeDefaultCallbacks(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	initial := time.Date(2026, 12, 20, 9, 15, 30, 0, tz)
	draft2027 := time.Date(2027, 12, 20, 9, 15, 30, 0, tz)
	date := ui.NewSignal(initial)
	var trace []string
	var changes, confirms []time.Time
	var changeSees, selectSees, confirmSees, cancelSees, closeSees []time.Time
	tt := ui.NewTester(func() {
		DatePicker(date, DatePickerTitle("选择日期"),
			DatePickerOnSelect(func() {
				trace = append(trace, "select")
				selectSees = append(selectSees, date.Peek())
			}),
			DatePickerOnConfirm(func(v time.Time) {
				trace = append(trace, "confirm")
				confirms = append(confirms, v)
				confirmSees = append(confirmSees, date.Peek())
			}),
			DatePickerOnCancel(func() {
				trace = append(trace, "cancel")
				cancelSees = append(cancelSees, date.Peek())
			}),
			DatePickerOnChange(func(v time.Time) {
				trace = append(trace, "change")
				changes = append(changes, v)
				changeSees = append(changeSees, date.Peek())
			}),
			DatePickerOnClose(func() {
				trace = append(trace, "close")
				closeSees = append(closeSees, date.Peek())
			}),
		)
	}, 390, 320)
	defer tt.Close()
	tt.Frame()
	if len(trace) != 0 || !date.Peek().Equal(initial) {
		t.Fatalf("默认 DatePicker 初始挂载不应回调或改写日期：trace=%v date=%v", trace, date.Peek())
	}
	if err := tt.Click("2027"); err != nil {
		t.Fatalf("点击 2027 年失败：%v", err)
	}
	tt.Frame()
	if !date.Peek().Equal(initial) || len(trace) != 1 || trace[0] != "change" ||
		len(changes) != 1 || !changes[0].Equal(draft2027) ||
		len(changeSees) != 1 || !changeSees[0].Equal(initial) {
		t.Fatalf("滚轮草稿变化应只触发 OnChange 且不改 value：trace=%v changes=%v date=%v", trace, changes, date.Peek())
	}
	tt.Advance(500 * time.Millisecond)
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("点击取消失败：%v", err)
	}
	tt.Frame()
	if !slices.Equal(trace, []string{"change", "cancel", "close"}) || !date.Peek().Equal(initial) ||
		len(confirms) != 0 || len(selectSees) != 0 || len(changes) != 1 ||
		len(cancelSees) != 1 || !cancelSees[0].Equal(initial) ||
		len(closeSees) != 1 || !closeSees[0].Equal(initial) {
		t.Fatalf("取消应复位草稿且只触发 cancel→close、不改 value：trace=%v date=%v confirms=%v", trace, date.Peek(), confirms)
	}
	tt.Advance(500 * time.Millisecond)
	if err := tt.Click("2027"); err != nil {
		t.Fatalf("取消后再次点击 2027 年失败：%v", err)
	}
	tt.Frame()
	if len(changes) != 2 || !changes[1].Equal(draft2027) || len(trace) != 4 || trace[3] != "change" {
		t.Fatalf("取消后再次改草稿应再触发一次 OnChange：trace=%v changes=%v", trace, changes)
	}
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("点击确定失败：%v", err)
	}
	tt.Frame()
	wantTrace := []string{"change", "cancel", "close", "change", "select", "confirm", "close"}
	if !slices.Equal(trace, wantTrace) {
		t.Fatalf("默认 DatePicker 回调顺序=%v，want %v", trace, wantTrace)
	}
	if !date.Peek().Equal(draft2027) || len(confirms) != 1 || !confirms[0].Equal(draft2027) ||
		len(selectSees) != 1 || !selectSees[0].Equal(draft2027) ||
		len(confirmSees) != 1 || !confirmSees[0].Equal(draft2027) ||
		!slices.Equal(closeSees, []time.Time{initial, draft2027}) {
		t.Fatalf("确认应写回 2027 日期并按旧顺序回调：date=%v confirms=%v selectSees=%v confirmSees=%v closeSees=%v",
			date.Peek(), confirms, selectSees, confirmSees, closeSees)
	}
}

// TestUIUXDatePickerRangeModelBoundarySemantics 直接核对模型：按精度比较的闭区间
// （日忽略时分、月忽略日、年忽略月日）、列范围收紧、min>max 与单侧反向收敛、
// 零值 / 未知精度归一。
func TestUIUXDatePickerRangeModelBoundarySemantics(t *testing.T) {
	tz := time.Local
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, tz)

	t.Run("day ignores clock", func(t *testing.T) {
		m := newDatePickerModel(datePickerConfig{
			min:    time.Date(2026, 3, 15, 23, 0, 0, 0, tz),
			max:    time.Date(2026, 4, 10, 1, 0, 0, 0, tz),
			hasMin: true, hasMax: true, precision: DatePickerPrecisionDay,
		}, now)
		if m.outOfRange(time.Date(2026, 3, 15, 0, 30, 0, 0, tz)) {
			t.Error("日精度下 min 当天 00:30 应包含")
		}
		if m.outOfRange(time.Date(2026, 4, 10, 23, 59, 0, 0, tz)) {
			t.Error("日精度下 max 当天 23:59 应包含")
		}
		if !m.outOfRange(time.Date(2026, 3, 14, 23, 59, 0, 0, tz)) {
			t.Error("日精度下 min 前一天应超界")
		}
		if !m.outOfRange(time.Date(2026, 4, 11, 0, 0, 0, 0, tz)) {
			t.Error("日精度下 max 后一天应超界")
		}
		got := m.effective(time.Date(2026, 4, 10, 23, 59, 0, 0, tz), now)
		if got.Year() != 2026 || got.Month() != 4 || got.Day() != 10 ||
			got.Hour() != 23 || got.Minute() != 59 {
			t.Errorf("日精度夹取 / 归一应保留时分秒：got=%v", got)
		}
	})

	t.Run("month ignores day", func(t *testing.T) {
		m := newDatePickerModel(datePickerConfig{
			min:    time.Date(2026, 3, 31, 23, 0, 0, 0, tz),
			max:    time.Date(2026, 4, 1, 0, 30, 0, 0, tz),
			hasMin: true, hasMax: true, precision: DatePickerPrecisionMonth,
		}, now)
		if m.outOfRange(time.Date(2026, 3, 1, 0, 0, 0, 0, tz)) {
			t.Error("月精度下 2026-03 应包含（min 的日不参与比较）")
		}
		if m.outOfRange(time.Date(2026, 3, 31, 23, 59, 0, 0, tz)) {
			t.Error("月精度下 2026-03 月底应包含")
		}
		if m.outOfRange(time.Date(2026, 4, 1, 0, 0, 0, 0, tz)) {
			t.Error("月精度下 2026-04 应包含")
		}
		if !m.outOfRange(time.Date(2026, 2, 28, 0, 0, 0, 0, tz)) {
			t.Error("月精度下 2026-02 应超界")
		}
		if !m.outOfRange(time.Date(2026, 5, 1, 0, 0, 0, 0, tz)) {
			t.Error("月精度下 2026-05 应超界")
		}
		got := m.effective(time.Date(2026, 3, 20, 9, 15, 30, 0, tz), now)
		want := time.Date(2026, 3, 1, 0, 0, 0, 0, tz)
		if !got.Equal(want) {
			t.Errorf("月精度归一应到当月 1 日 00:00：got=%v want=%v", got, want)
		}
		if lo, hi := m.monthRange(2026); lo != 3 || hi != 4 {
			t.Errorf("monthRange(2026)=%d..%d，want 3..4", lo, hi)
		}
	})

	t.Run("year ignores month day", func(t *testing.T) {
		m := newDatePickerModel(datePickerConfig{
			min:    time.Date(2026, 12, 31, 0, 0, 0, 0, tz),
			max:    time.Date(2026, 1, 1, 0, 0, 0, 0, tz),
			hasMin: true, hasMax: true, precision: DatePickerPrecisionYear,
		}, now)
		if m.outOfRange(time.Date(2026, 6, 15, 0, 0, 0, 0, tz)) {
			t.Error("年精度下 2026 年任意月日应包含")
		}
		if !m.outOfRange(time.Date(2025, 12, 31, 23, 59, 0, 0, tz)) ||
			!m.outOfRange(time.Date(2027, 1, 1, 0, 0, 0, 0, tz)) {
			t.Error("年精度下相邻年份应超界")
		}
		got := m.effective(time.Date(2026, 6, 15, 9, 15, 30, 0, tz), now)
		want := time.Date(2026, 1, 1, 0, 0, 0, 0, tz)
		if !got.Equal(want) {
			t.Errorf("年精度归一应到 1 月 1 日 00:00：got=%v want=%v", got, want)
		}
	})

	t.Run("column ranges", func(t *testing.T) {
		m := newDatePickerModel(datePickerConfig{
			min:    time.Date(2026, 3, 15, 0, 0, 0, 0, tz),
			max:    time.Date(2026, 4, 10, 0, 0, 0, 0, tz),
			hasMin: true, hasMax: true,
		}, now)
		if lo, hi := m.monthRange(2026); lo != 3 || hi != 4 {
			t.Errorf("monthRange=%d..%d，want 3..4", lo, hi)
		}
		if lo, hi := m.dayRange(2026, 3); lo != 15 || hi != 31 {
			t.Errorf("dayRange(2026,3)=%d..%d，want 15..31", lo, hi)
		}
		if lo, hi := m.dayRange(2026, 4); lo != 1 || hi != 10 {
			t.Errorf("dayRange(2026,4)=%d..%d，want 1..10", lo, hi)
		}

		cross := newDatePickerModel(datePickerConfig{
			min:    time.Date(2025, 11, 20, 0, 0, 0, 0, tz),
			max:    time.Date(2026, 2, 10, 0, 0, 0, 0, tz),
			hasMin: true, hasMax: true,
		}, now)
		if lo, hi := cross.monthRange(2025); lo != 11 || hi != 12 {
			t.Errorf("跨年 min 年 monthRange=%d..%d，want 11..12", lo, hi)
		}
		if lo, hi := cross.monthRange(2026); lo != 1 || hi != 2 {
			t.Errorf("跨年 max 年 monthRange=%d..%d，want 1..2", lo, hi)
		}
		if lo, hi := cross.dayRange(2025, 11); lo != 20 || hi != 30 {
			t.Errorf("跨年 min 月 dayRange=%d..%d，want 20..30", lo, hi)
		}
		if lo, hi := cross.dayRange(2025, 12); lo != 1 || hi != 31 {
			t.Errorf("中间月 dayRange=%d..%d，want 1..31", lo, hi)
		}
		if lo, hi := cross.dayRange(2026, 2); lo != 1 || hi != 10 {
			t.Errorf("跨年 max 月 dayRange=%d..%d，want 1..10", lo, hi)
		}
	})

	t.Run("min greater max collapse rules", func(t *testing.T) {
		both := newDatePickerModel(datePickerConfig{
			min:    time.Date(2026, 5, 1, 0, 0, 0, 0, tz),
			max:    time.Date(2026, 1, 1, 0, 0, 0, 0, tz),
			hasMin: true, hasMax: true,
		}, now)
		if both.min.Year() != 2026 || both.min.Month() != 5 || both.min.Day() != 1 ||
			!both.max.Equal(both.min) {
			t.Errorf("both min>max 应收敛到 min 单点：min=%v max=%v", both.min, both.max)
		}
		onlyMax := newDatePickerModel(datePickerConfig{
			max: time.Date(2000, 1, 1, 0, 0, 0, 0, tz), hasMax: true,
		}, now)
		lo, hi := onlyMax.monthRange(2000)
		if onlyMax.min.Year() != 2000 || onlyMax.max.Year() != 2000 || lo != 1 || hi != 1 {
			t.Errorf("只给反向 max 应收敛到 max 单点：min=%v max=%v", onlyMax.min, onlyMax.max)
		}
		onlyMin := newDatePickerModel(datePickerConfig{
			min: time.Date(2050, 6, 15, 0, 0, 0, 0, tz), hasMin: true,
		}, now)
		if onlyMin.min.Year() != 2050 || onlyMin.max.Year() != 2050 {
			t.Errorf("只给反向 min 应收敛到 min 单点：min=%v max=%v", onlyMin.min, onlyMin.max)
		}
	})

	t.Run("precision normalization", func(t *testing.T) {
		if normalizeDatePickerPrecision("") != DatePickerPrecisionDay ||
			normalizeDatePickerPrecision("hour") != DatePickerPrecisionHour ||
			normalizeDatePickerPrecision("minute") != DatePickerPrecisionMinute ||
			normalizeDatePickerPrecision("second") != DatePickerPrecisionSecond ||
			normalizeDatePickerPrecision("week") != DatePickerPrecisionWeek ||
			normalizeDatePickerPrecision("week-day") != DatePickerPrecisionWeekDay ||
			normalizeDatePickerPrecision("quarter") != DatePickerPrecisionQuarter ||
			normalizeDatePickerPrecision("unknown") != DatePickerPrecisionDay {
			t.Error("零值 / unknown 应归一为 Day，hour / minute / second / week / week-day / quarter 应保留")
		}
		if datePickerColumnCount(DatePickerPrecisionYear) != 1 ||
			datePickerColumnCount(DatePickerPrecisionMonth) != 2 ||
			datePickerColumnCount(DatePickerPrecisionDay) != 3 ||
			datePickerColumnCount(DatePickerPrecisionHour) != 4 ||
			datePickerColumnCount(DatePickerPrecisionMinute) != 5 ||
			datePickerColumnCount(DatePickerPrecisionSecond) != 6 ||
			datePickerColumnCount(DatePickerPrecisionWeek) != 2 ||
			datePickerColumnCount(DatePickerPrecisionWeekDay) != 3 ||
			datePickerColumnCount(DatePickerPrecisionQuarter) != 2 ||
			datePickerColumnCount("") != 3 {
			t.Error("precision 列数应为 year=1 month=2 day/zero=3 hour=4 minute=5 second=6 week=2 week-day=3 quarter=2")
		}
	})

	t.Run("options zero time treated as unset", func(t *testing.T) {
		var cfg datePickerConfig
		DatePickerMin(time.Date(2026, 3, 15, 0, 0, 0, 0, tz))(&cfg)
		if !cfg.hasMin || !cfg.min.Equal(time.Date(2026, 3, 15, 0, 0, 0, 0, tz)) {
			t.Error("DatePickerMin 应设置下限")
		}
		DatePickerMin(time.Time{})(&cfg)
		if cfg.hasMin || !cfg.min.IsZero() {
			t.Error("DatePickerMin(零值) 应清除已设置下限")
		}
		DatePickerMax(time.Time{})(&cfg)
		if cfg.hasMax {
			t.Error("DatePickerMax(零值) 不应启用严格边界")
		}
		m := newDatePickerModel(cfg, now)
		if m.strict {
			t.Error("Min/Max 均为零值时应回落默认兼容模式")
		}
	})
}

// TestUIUXDatePickerRangeWheelDrag 严格范围下滚轮拖动仍有效，并把越界 / 合法
// 索引夹到候选范围；拖动后 OnChange 一次且 value 已更新。
func TestUIUXDatePickerRangeWheelDrag(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 0, 0, 0, 0, tz)
	max := time.Date(2026, 4, 10, 0, 0, 0, 0, tz)
	initial := time.Date(2026, 3, 17, 9, 15, 30, 0, tz)
	date := ui.NewSignal(initial)
	var selects int
	var changes []time.Time
	tt := ui.NewTester(func() {
		DatePickerView(date, DatePickerMin(min), DatePickerMax(max),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	}, 390, 240)
	defer tt.Close()
	tt.Frame()
	day := dpRangeSlider(t, tt, loc().WheelDay)
	mid := ui.Point{X: day.Bounds.X + day.Bounds.W/2, Y: day.Bounds.Y + day.Bounds.H/2}
	// 17 日是 15..31 的第 3 项（index 2）：内容向下拖一行 → 索引 -1 → 16 日。
	tt.Drag(mid, ui.Point{X: mid.X, Y: mid.Y + pickerWheelItemDIP})
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	got := date.Peek()
	if got.Year() != 2026 || got.Month() != 3 || got.Day() != 16 ||
		got.Hour() != 9 || got.Minute() != 15 || got.Second() != 30 {
		t.Fatalf("严格范围日滚轮拖动应选中相邻日并保留时分秒：got=%v", got)
	}
	if selects != 1 || len(changes) != 1 || !changes[0].Equal(got) {
		t.Fatalf("拖动应只触发一次旧→新回调且看到新值：selects=%d changes=%v got=%v", selects, changes, got)
	}
	// 向下拖到 15 日以下：夹到 min，不越界。
	for i := 0; i < 4; i++ {
		tt.Drag(mid, ui.Point{X: mid.X, Y: mid.Y + pickerWheelItemDIP})
		tt.Frame()
		tt.Advance(500 * time.Millisecond)
	}
	got = date.Peek()
	if got.Year() != 2026 || got.Month() != 3 || got.Day() != 15 ||
		selects != 2 || len(changes) != 2 || !changes[1].Equal(got) {
		t.Fatalf("日滚轮下拖应停在 min=2026-03-15 且只多触发一次回调：got=%v selects=%d changes=%v", got, selects, changes)
	}
	dpRangeAssertColumns(t, tt, []string{"2026"}, []string{"3", "4"}, dpRangeNums(15, 31))
}
