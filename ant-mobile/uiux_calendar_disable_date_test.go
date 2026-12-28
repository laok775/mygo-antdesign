package antmobile

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 本文件覆盖 Calendar 家族任意日期禁用：CalendarShouldDisableDate。
// 视觉 / 无障碍 / 键盘 / Range / Picker 草稿与确认 / 默认 nil 逐像素不变。
// 颜色断言基于 Light 主题（Apply(Light())）：禁用日期数字 = Light(#cccccc)、
// 正常日期数字 = Text(#333333)、选中底 = Primary(#1677ff)。

func caldDay(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func caldSig(y int, m time.Month, d int) *ui.Signal[time.Time] {
	return ui.NewSignal(caldDay(y, m, d))
}

func caldWeekend(d time.Time) bool {
	wd := d.Weekday()
	return wd == time.Saturday || wd == time.Sunday
}

// caldDisabledSet 返回禁用 map 中 ISO 日期的谓词。
func caldDisabledSet(dates ...string) func(time.Time) bool {
	set := make(map[string]bool, len(dates))
	for _, d := range dates {
		set[d] = true
	}
	return func(day time.Time) bool { return set[day.Format("2006-01-02")] }
}

// caldNewTester 在 Light 主题、390 宽下构建并稳定渲染（含 Popup 入场动画）。
func caldNewTester(t *testing.T, h float32, build func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		build()
	}, 390, h)
	for i := 0; i < 4; i++ {
		tt.Frame()
	}
	tt.Advance(900 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	t.Cleanup(tt.Close)
	return tt
}

func caldInset(r ui.Rect, n float32) ui.Rect {
	return ui.Rect{X: r.X + n, Y: r.Y + n, W: r.W - 2*n, H: r.H - 2*n}
}

func caldAbs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// caldColorCount 统计矩形内近似目标色的像素数（含字形抗锯齿容差）。
func caldColorCount(tt *ui.Tester, r ui.Rect, c s.Color, tol int) int {
	img := tt.Image()
	if img == nil {
		return 0
	}
	b := img.Bounds()
	x0 := int(math.Floor(float64(r.X)))
	y0 := int(math.Floor(float64(r.Y)))
	x1 := int(math.Ceil(float64(r.X + r.W)))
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
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if caldAbs(int(p.R)-int(c.R)) <= tol &&
				caldAbs(int(p.G)-int(c.G)) <= tol &&
				caldAbs(int(p.B)-int(c.B)) <= tol {
				n++
			}
		}
	}
	return n
}

// caldMinLuma / caldMaxLuma 返回矩形内像素 RGB 之和的最小 / 最大值。
// 未选中格白底：正常日期数字 #333 最小和≈153，禁用 Light #ccc 最小和≈612。
func caldMinLuma(tt *ui.Tester, r ui.Rect) int {
	img := tt.Image()
	if img == nil {
		return -1
	}
	b := img.Bounds()
	x0 := int(math.Floor(float64(r.X)))
	y0 := int(math.Floor(float64(r.Y)))
	x1 := int(math.Ceil(float64(r.X + r.W)))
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
	best := 1 << 30
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			sum := int(p.R) + int(p.G) + int(p.B)
			if sum < best {
				best = sum
			}
		}
	}
	if best == 1<<30 {
		return -1
	}
	return best
}

func caldMaxLuma(tt *ui.Tester, r ui.Rect) int {
	img := tt.Image()
	if img == nil {
		return -1
	}
	b := img.Bounds()
	x0 := int(math.Floor(float64(r.X)))
	y0 := int(math.Floor(float64(r.Y)))
	x1 := int(math.Ceil(float64(r.X + r.W)))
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
	best := -1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			sum := int(p.R) + int(p.G) + int(p.B)
			if sum > best {
				best = sum
			}
		}
	}
	return best
}

// caldSameImage 要求两个 Tester 的整图逐像素一致，失败时报告首个差异点。
func caldSameImage(t *testing.T, what string, got, want *ui.Tester) {
	t.Helper()
	gi, wi := got.Image(), want.Image()
	if gi == nil || wi == nil {
		t.Fatalf("%s: 无渲染帧 got=%v want=%v", what, gi, wi)
	}
	if gi.Bounds() != wi.Bounds() {
		t.Fatalf("%s: 尺寸不一致 got=%v want=%v", what, gi.Bounds(), wi.Bounds())
	}
	if bytes.Equal(gi.Pix, wi.Pix) {
		return
	}
	for y := 0; y < gi.Bounds().Dy(); y++ {
		for x := 0; x < gi.Bounds().Dx(); x++ {
			g, w := gi.RGBAAt(x, y), wi.RGBAAt(x, y)
			if g != w {
				t.Errorf("%s: 首个差异像素 (%d,%d) got=%v want=%v", what, x, y, g, w)
				return
			}
		}
	}
	t.Errorf("%s: 存在像素差异", what)
}

func caldConfirm(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, loc().CalendarConfirm)
	if !ok {
		t.Fatalf("找不到确认按钮 %q；AccessAll=%+v texts=%q", loc().CalendarConfirm, tt.AccessAll(), tt.Texts())
	}
	return info
}

// TestUIUXCalendarDisableDateWeekendSingle 覆盖单日 Calendar：
// 周末禁用 / 可点日切换、禁用弱色 vs 正常、点击 / 键盘入口不可选、hover /
// pressed 不变、CalendarAllowClear 清空仍可用、AllowClear(false) 保持。
func TestUIUXCalendarDisableDateWeekendSingle(t *testing.T) {
	tok := Light()
	day := caldSig(2026, time.December, 10)
	var chosen []time.Time
	tt := caldNewTester(t, 620, func() {
		Calendar(day,
			CalendarToday(caldDay(2026, time.December, 10)),
			CalendarShouldDisableDate(caldWeekend),
			CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
		)
	})

	cur := calendarExtCell(t, tt, "2026-12-10")
	if cur.Disabled || !cur.Selected || !cur.Focusable {
		t.Fatalf("初始选中日 12-10 应为可选 Selected：%+v", cur)
	}
	sat := calendarExtCell(t, tt, "2026-12-12")
	if !sat.Disabled || sat.Focusable || sat.Selected {
		t.Fatalf("12-12 周末应为 Disabled 不可聚焦未选中：%+v", sat)
	}
	sun := calendarExtCell(t, tt, "2026-12-13")
	if !sun.Disabled || sun.Focusable {
		t.Fatalf("12-13 周末应为 Disabled 不可聚焦：%+v", sun)
	}
	mon := calendarExtCell(t, tt, "2026-12-14")
	if mon.Disabled || !mon.Focusable {
		t.Fatalf("12-14 周一应为可选可聚焦：%+v", mon)
	}

	// 视觉：正常 12-11 日期数字 #333（弱亮度低），禁用 12-12 为 Light #ccc。
	normalRect := caldInset(calendarExtCell(t, tt, "2026-12-11").Bounds, 5)
	weakRect := caldInset(sat.Bounds, 5)
	normalMin := caldMinLuma(tt, normalRect)
	weakMin := caldMinLuma(tt, weakRect)
	if normalMin > 300 {
		t.Errorf("可选日 12-11 日期数字应为主题 Text 深色（minLuma 应低），got %d", normalMin)
	}
	if weakMin < 560 {
		t.Errorf("禁用日 12-12 日期数字应为主题 Light 弱色（minLuma 应高），got %d", weakMin)
	}
	if n := caldColorCount(tt, weakRect, tok.Light, 2); n == 0 {
		t.Errorf("禁用日 12-12 未找到 Light %v 字形像素；weakMin=%d", tok.Light, weakMin)
	}

	// hover / pressed 不出现可用态：整图保持不变。
	before := append([]byte(nil), tt.Image().Pix...)
	if err := tt.Hover("2026-12-12"); err == nil {
		tt.Frame()
		if !bytes.Equal(before, tt.Image().Pix) {
			t.Error("hover 禁用日期格不应改变画面（不应出现 hover 可用态）")
		}
	}
	tt.ReleaseButton(sat.Bounds.Center(), 0)
	tt.PressButton(sat.Bounds.Center(), 0, 1)
	tt.Frame()
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Error("pressed 禁用日期格不应改变画面（不应出现 pressed 可用态）")
	}
	tt.ReleaseButton(sat.Bounds.Center(), 0)
	tt.Frame()
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Error("释放禁用日期格后画面不应改变")
	}

	// 点击禁用格（含周末两格）不改 day、不触发 OnChoose。
	tt.ClickAt(sat.Bounds.Center())
	tt.Frame()
	if len(chosen) != 0 || day.Get().Day() != 10 {
		t.Fatalf("点击禁用日期 12-12 不应选中/回调：chosen=%v day=%v", chosen, day.Get())
	}
	tt.ClickAt(sun.Bounds.Center())
	tt.Frame()
	if len(chosen) != 0 || day.Get().Day() != 10 {
		t.Fatalf("点击禁用日期 12-13 不应选中/回调：chosen=%v day=%v", chosen, day.Get())
	}

	// 可点日切换 + 再点已选可选日清空（默认 AllowClear 仍可用）。
	if err := tt.Click("2026-12-14"); err != nil {
		t.Fatalf("点击可选日 12-14 失败: %v", err)
	}
	tt.Frame()
	if len(chosen) != 1 || chosen[0].Day() != 14 || day.Get().Day() != 14 {
		t.Fatalf("点击 12-14 应选中并回调一次：chosen=%v day=%v", chosen, day.Get())
	}
	if info := calendarExtCell(t, tt, "2026-12-14"); !info.Selected || info.Disabled {
		t.Errorf("12-14 选中后应为 Selected 且非 Disabled：%+v", info)
	}
	if err := tt.Click("2026-12-14"); err != nil {
		t.Fatalf("再次点击 12-14 失败: %v", err)
	}
	tt.Frame()
	if len(chosen) != 2 || !chosen[1].IsZero() || !day.Get().IsZero() {
		t.Fatalf("再点已选可选日应清空并回调零值：chosen=%v day=%v", chosen, day.Get())
	}

	// AllowClear(false) + 谓词：重复点击已选可选日仍回调、不清空。
	day2 := caldSig(2026, time.December, 14)
	n2 := 0
	tt2 := caldNewTester(t, 620, func() {
		Calendar(day2,
			CalendarToday(caldDay(2026, time.December, 10)),
			CalendarAllowClear(false),
			CalendarShouldDisableDate(caldWeekend),
			CalendarOnChoose(func(time.Time) { n2++ }),
		)
	})
	for i := 0; i < 2; i++ {
		if err := tt2.Click("2026-12-14"); err != nil {
			t.Fatalf("AllowClear(false) 第 %d 次点击 12-14 失败: %v", i+1, err)
		}
		tt2.Frame()
	}
	if n2 != 2 || day2.Get().Day() != 14 {
		t.Errorf("AllowClear(false)+谓词下重复点击已选可选日应回调 2 次且保持 12-14：n=%d day=%v", n2, day2.Get())
	}
}

// TestUIUXCalendarDisableDatePredicateContract 覆盖谓词调用契约：
// 42 格（含相邻月）、00:00:00 无纳秒、保留网格 Location；相邻月禁用格不可点 /
// 不切月，可点相邻月格照旧切月并选中；翻月后新网格按正确日期重算；min/max 与
// 谓词交集（越界仍禁用，谓词仍被调用）。
func TestUIUXCalendarDisableDatePredicateContract(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*3600)
	day := ui.NewSignal(time.Date(2026, time.December, 10, 13, 45, 30, 987654321, loc))
	today := time.Date(2026, time.December, 10, 0, 0, 0, 0, loc)
	var calls []time.Time
	seen := map[string]bool{}
	var bad []string
	pred := func(d time.Time) bool {
		calls = append(calls, d)
		seen[d.Format("2006-01-02")] = true
		if d.Hour() != 0 || d.Minute() != 0 || d.Second() != 0 || d.Nanosecond() != 0 || d.Location() != loc {
			bad = append(bad, fmt.Sprintf("%v", d))
		}
		iso := d.Format("2006-01-02")
		return iso == "2026-11-30" || iso == "2026-12-12" || iso == "2026-12-27"
	}
	tt := caldNewTester(t, 620, func() {
		Calendar(day, CalendarToday(today), CalendarShouldDisableDate(pred))
	})

	// 2026-12 周日起始网格：2026-11-29 .. 2027-01-09 共 42 个不同日期。
	want := map[string]bool{}
	cur := time.Date(2026, time.November, 29, 0, 0, 0, 0, loc)
	for i := 0; i < 42; i++ {
		want[cur.Format("2006-01-02")] = true
		cur = cur.AddDate(0, 0, 1)
	}
	for iso := range want {
		if !seen[iso] {
			t.Errorf("谓词未收到日期格 %s；seen=%d", iso, len(seen))
		}
	}
	if len(seen) != 42 {
		t.Errorf("初始月视图谓词应覆盖 42 个不同日期，got %d", len(seen))
	}
	if len(bad) != 0 {
		t.Fatalf("谓词收到非本地 00:00 或非网格 Location 的日期（前 5 个）：%v", bad[:min(5, len(bad))])
	}
	if len(calls) == 0 {
		t.Fatal("谓词应被调用")
	}

	adj := calendarExtCell(t, tt, "2026-11-30")
	if !adj.Disabled || adj.Focusable {
		t.Fatalf("前导相邻月 2026-11-30 被谓词禁用时应 Disabled 不可聚焦：%+v", adj)
	}
	disabled := calendarExtCell(t, tt, "2026-12-12")
	if !disabled.Disabled || disabled.Focusable {
		t.Fatalf("当月 2026-12-12 被谓词禁用时应 Disabled 不可聚焦：%+v", disabled)
	}
	if info := calendarExtCell(t, tt, "2026-12-13"); info.Disabled || !info.Focusable {
		t.Fatalf("2026-12-13 不在禁用集内应可选可聚焦：%+v", info)
	}

	// 禁用相邻月格：不切月、不选中、不回调。
	tt.ClickAt(adj.Bounds.Center())
	tt.Frame()
	if !tt.HasExactText("2026年12月") || day.Get().Day() != 10 || day.Get().Month() != time.December {
		t.Fatalf("点击禁用相邻月格不应切月/选中：texts=%q day=%v", tt.Texts()[:min(6, len(tt.Texts()))], day.Get())
	}
	// 禁用当月格：不选中。
	tt.ClickAt(disabled.Bounds.Center())
	tt.Frame()
	if day.Get().Day() != 10 {
		t.Fatalf("点击禁用当月格不应选中：day=%v", day.Get())
	}

	// 可点相邻月格照旧：切到 2027 年 1 月并选中 2027-01-02。
	if err := tt.Click("2027-01-02"); err != nil {
		t.Fatalf("点击相邻月可选日 2027-01-02 失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if y, m, d := day.Get().Date(); y != 2027 || m != time.January || d != 2 {
		t.Fatalf("点击相邻月可选日应选中 2027-01-02，got %v", day.Get())
	}
	if !tt.HasExactText("2027年1月") {
		t.Errorf("点击相邻月可选日应切到 2027年1月；texts=%q", tt.Texts()[:min(6, len(tt.Texts()))])
	}
	// 新网格 2026-12-27 .. 2027-02-06 应重新调用谓词（含新增的远期日期）。
	for _, iso := range []string{"2026-12-27", "2027-01-10", "2027-02-06"} {
		if !seen[iso] {
			t.Errorf("翻月后新网格日期 %s 未被谓词调用", iso)
		}
	}
	if len(bad) != 0 {
		t.Fatalf("翻月后谓词收到非本地 00:00 或非网格 Location 的日期（前 5 个）：%v", bad[:min(5, len(bad))])
	}
	// 翻月后 2026-12-27 成为相邻月格，仍被谓词禁用。
	janAdj := calendarExtCell(t, tt, "2026-12-27")
	if !janAdj.Disabled || janAdj.Focusable {
		t.Errorf("翻月后相邻月禁用格 2026-12-27 仍应 Disabled 不可聚焦：%+v", janAdj)
	}

	// min/max 与谓词取交集：越界仍禁用，且谓词仍会收到越界日期格。
	seen2 := map[string]bool{}
	pred2 := func(d time.Time) bool {
		seen2[d.Format("2006-01-02")] = true
		return d.Format("2006-01-02") == "2026-12-12"
	}
	day2 := caldSig(2026, time.December, 10)
	tt2 := caldNewTester(t, 620, func() {
		Calendar(day2,
			CalendarToday(caldDay(2026, time.December, 10)),
			CalendarMinDate(caldDay(2026, time.December, 8)),
			CalendarMaxDate(caldDay(2026, time.December, 16)),
			CalendarShouldDisableDate(pred2),
		)
	})
	for _, tc := range []struct {
		iso      string
		disabled bool
	}{
		{"2026-12-05", true}, // min 之外
		{"2026-12-08", false},
		{"2026-12-10", false},
		{"2026-12-12", true}, // 谓词
		{"2026-12-15", false},
		{"2026-12-16", false},
		{"2026-12-17", true}, // max 之外
	} {
		info := calendarExtCell(t, tt2, tc.iso)
		if info.Disabled != tc.disabled {
			t.Errorf("min/max∩谓词 %s：Disabled=%v，want %v", tc.iso, info.Disabled, tc.disabled)
		}
		if tc.disabled && info.Focusable {
			t.Errorf("%s 禁用时不应 Focusable：%+v", tc.iso, info)
		}
	}
	for _, iso := range []string{"2026-12-05", "2026-12-12", "2026-12-17"} {
		if !seen2[iso] {
			t.Errorf("取交集时谓词仍应被调用到越界/命中日期 %s", iso)
		}
	}
	if len(seen2) != 42 {
		t.Errorf("交集场景下谓词仍应收到 42 个渲染日期，got %d", len(seen2))
	}
	tt2.ClickAt(calendarExtCell(t, tt2, "2026-12-12").Bounds.Center())
	tt2.Frame()
	if day2.Get().Day() != 10 {
		t.Errorf("交集禁用格点击不应选中：day=%v", day2.Get())
	}
	tt2.ClickAt(calendarExtCell(t, tt2, "2026-12-15").Bounds.Center())
	tt2.Frame()
	if day2.Get().Day() != 15 {
		t.Errorf("交集内可选日 12-15 应可点：day=%v", day2.Get())
	}

	// Monday 起始：网格变为 2026-11-30 .. 2027-01-10（42 格），谓词仍按网格日期调用。
	seen3 := map[string]bool{}
	day3 := caldSig(2026, time.December, 10)
	tt3 := caldNewTester(t, 620, func() {
		Calendar(day3,
			CalendarWeekStart(time.Monday),
			CalendarToday(caldDay(2026, time.December, 10)),
			CalendarShouldDisableDate(func(d time.Time) bool {
				seen3[d.Format("2006-01-02")] = true
				return false
			}),
		)
	})
	if len(seen3) != 42 || !seen3["2026-11-30"] || !seen3["2027-01-10"] {
		t.Errorf("Monday 起始网格应为 2026-11-30..2027-01-10 共 42 格；got len=%d first=%v last=%v",
			len(seen3), seen3["2026-11-30"], seen3["2027-01-10"])
	}
	_ = tt3

	// CalendarPickerView：只对本列表实际渲染的可见月份内每日格调用（无相邻月
	// 占位日），同样为本地 00:00、沿用网格 Location；跨 3 个月累计 31+31+28=90 日。
	loc2 := time.FixedZone("UTC+7", 7*3600)
	pvSeen := map[string]bool{}
	var pvBad []string
	pvDay := ui.NewSignal(time.Date(2026, time.December, 10, 15, 30, 0, 0, loc2))
	pvTT := caldNewTester(t, 700, func() {
		CalendarPickerView(pvDay,
			CalendarToday(time.Date(2026, time.December, 12, 0, 0, 0, 0, loc2)),
			CalendarMinDate(time.Date(2026, time.December, 10, 0, 0, 0, 0, loc2)),
			CalendarMaxDate(time.Date(2027, time.February, 5, 0, 0, 0, 0, loc2)),
			CalendarShouldDisableDate(func(d time.Time) bool {
				pvSeen[d.Format("2006-01-02")] = true
				if d.Hour() != 0 || d.Minute() != 0 || d.Second() != 0 || d.Nanosecond() != 0 || d.Location() != loc2 {
					pvBad = append(pvBad, fmt.Sprintf("%v", d))
				}
				return false
			}),
		)
	})
	if len(pvSeen) != 90 {
		t.Errorf("PickerView 谓词应只覆盖 2026-12..2027-02 的月内日期（31+31+28=90），got %d", len(pvSeen))
	}
	for _, iso := range []string{"2026-12-01", "2026-12-31", "2027-01-01", "2027-01-15", "2027-02-28"} {
		if !pvSeen[iso] {
			t.Errorf("PickerView 谓词未收到月内日期 %s", iso)
		}
	}
	for _, iso := range []string{"2026-11-30", "2027-03-01"} {
		if pvSeen[iso] {
			t.Errorf("PickerView 列表不渲染相邻月占位日，不应调用谓词于 %s", iso)
		}
	}
	if len(pvBad) != 0 {
		t.Fatalf("PickerView 谓词收到非本地 00:00 或非网格 Location 的日期（前 5 个）：%v", pvBad[:min(5, len(pvBad))])
	}
	_ = pvTT
}

// TestUIUXCalendarDisableDateSelectedDisabled 覆盖选中值变为禁用时的表现：
// 外部 value 仍保留 Selected + Disabled（不清除）；选中底保留主色、日期数字用
// Light；再外部 Set 回禁用日仍保留；今日指示在可选时为主色、被谓词禁用时弱化。
func TestUIUXCalendarDisableDateSelectedDisabled(t *testing.T) {
	tok := Light()
	day := caldSig(2026, time.December, 12)
	var chosen int
	tt := caldNewTester(t, 620, func() {
		Calendar(day,
			CalendarToday(caldDay(2026, time.December, 10)),
			CalendarShouldDisableDate(caldWeekend),
			CalendarOnChoose(func(time.Time) { chosen++ }),
		)
	})

	cell := calendarExtCell(t, tt, "2026-12-12")
	if !cell.Selected || !cell.Disabled || cell.Focusable {
		t.Fatalf("已选日期 12-12 被谓词禁用后应保留 Selected + Disabled 且不可聚焦：%+v", cell)
	}
	inner := caldInset(cell.Bounds, 6)
	if n := caldColorCount(tt, inner, tok.Primary, 3); n == 0 {
		t.Errorf("已选禁用格应保留主色选中底（未找到 Primary 像素）")
	}
	if n := caldColorCount(tt, inner, tok.Light, 3); n == 0 {
		t.Errorf("已选禁用格日期数字应改用 Light（未找到 Light 像素）")
	}
	if n := caldColorCount(tt, inner, tok.TextLightSolid, 1); n != 0 {
		t.Errorf("已选禁用格日期数字不应仍为白色 TextLightSolid（找到 %d 像素）", n)
	}
	tt.ClickAt(cell.Bounds.Center())
	tt.Frame()
	if chosen != 0 || day.Get().Day() != 12 || day.Get().Month() != time.December {
		t.Fatalf("点击已选禁用格不应清空/回调：chosen=%d day=%v", chosen, day.Get())
	}

	// 外部 Set 回可选日：旧禁用格仍禁用未选中，新选中格恢复白色字。
	day.Set(caldDay(2026, time.December, 14))
	tt.Frame()
	if old := calendarExtCell(t, tt, "2026-12-12"); old.Selected || !old.Disabled {
		t.Errorf("改用 12-14 后 12-12 应为 Disabled 未选中：%+v", old)
	}
	enabled := calendarExtCell(t, tt, "2026-12-14")
	if !enabled.Selected || enabled.Disabled {
		t.Fatalf("12-14 应为 Selected 可选：%+v", enabled)
	}
	enabledInner := caldInset(enabled.Bounds, 6)
	if n := caldColorCount(tt, enabledInner, tok.TextLightSolid, 1); n == 0 {
		t.Errorf("可选选中格日期数字应为白色 TextLightSolid")
	}
	if n := caldColorCount(tt, enabledInner, tok.Light, 2); n != 0 {
		t.Errorf("可选选中格不应出现 Light 禁用字色")
	}

	// 外部 Set 回禁用日：仍保留 Selected + Disabled，不自动清除。
	day.Set(caldDay(2026, time.December, 12))
	tt.Frame()
	again := calendarExtCell(t, tt, "2026-12-12")
	if !again.Selected || !again.Disabled {
		t.Fatalf("外部 Set 禁用日应保留 Selected + Disabled：%+v", again)
	}

	// 今日被谓词禁用：日期数字弱化（Light），不再显示今日主色。
	tt2 := caldNewTester(t, 620, func() {
		Calendar(caldSig(2026, time.December, 10),
			CalendarToday(caldDay(2026, time.December, 12)),
			CalendarShouldDisableDate(caldWeekend),
		)
	})
	todayDisabled := calendarExtCell(t, tt2, "2026-12-12")
	if !todayDisabled.Disabled {
		t.Fatalf("今日 12-12 被禁用应 Disabled：%+v", todayDisabled)
	}
	tdInner := caldInset(todayDisabled.Bounds, 5)
	if got := caldMinLuma(tt2, tdInner); got < 560 {
		t.Errorf("禁用今日的日期数字应弱化为 Light（minLuma 应高），got %d", got)
	}
	if n := caldColorCount(tt2, tdInner, tok.Primary, 3); n != 0 {
		t.Errorf("禁用今日不应再显示 Primary 主色字（找到 %d 像素）", n)
	}

	// 今日可选时今日指示仍保留：Primary 主色字。
	tt3 := caldNewTester(t, 620, func() {
		Calendar(caldSig(2026, time.December, 10),
			CalendarToday(caldDay(2026, time.December, 11)),
			CalendarShouldDisableDate(caldWeekend),
		)
	})
	todayEnabled := calendarExtCell(t, tt3, "2026-12-11")
	teInner := caldInset(todayEnabled.Bounds, 5)
	if n := caldColorCount(tt3, teInner, tok.Primary, 3); n == 0 {
		t.Errorf("可选今日 12-11 应保留 Primary 今日指示")
	}

	// 谓词随业务状态变化、视图重建后：当前选中日转禁用仍保留 Selected + Disabled。
	disableSelected := false
	month := ui.NewSignal(caldDay(2026, time.December, 1))
	day4 := caldSig(2026, time.December, 12)
	tt4 := caldNewTester(t, 620, func() {
		Calendar(day4,
			CalendarMonth(month),
			CalendarToday(caldDay(2026, time.December, 10)),
			CalendarShouldDisableDate(func(d time.Time) bool {
				return disableSelected && d.Format("2006-01-02") == "2026-12-12"
			}),
		)
	})
	if info := calendarExtCell(t, tt4, "2026-12-12"); info.Disabled || !info.Selected {
		t.Fatalf("谓词为 false 时选中日 12-12 应可选 Selected：%+v", info)
	}
	disableSelected = true
	month.Set(caldDay(2027, time.January, 1))
	tt4.Frame()
	month.Set(caldDay(2026, time.December, 1))
	tt4.Frame()
	if info := calendarExtCell(t, tt4, "2026-12-12"); !info.Disabled || !info.Selected || info.Focusable {
		t.Fatalf("谓词变化并重建后，当前选中日 12-12 应变 Disabled 且保留 Selected：%+v", info)
	}
}

// TestUIUXCalendarDisableDateKeyboardSkips 覆盖键盘：禁用格不可聚焦；方向键 /
// Home / End 跳过禁用日（含周末、月首/月末与跨月跨界），只移焦点不改值，Enter
// 才选中；Calendar 与 CalendarPickerView 均生效。
func TestUIUXCalendarDisableDateKeyboardSkips(t *testing.T) {
	pred := func(d time.Time) bool {
		iso := d.Format("2006-01-02")
		return caldWeekend(d) || iso == "2026-12-01" || iso == "2026-12-31"
	}
	t.Run("Calendar", func(t *testing.T) {
		day := caldSig(2026, time.December, 10)
		tt := caldNewTester(t, 620, func() {
			Calendar(day, CalendarToday(caldDay(2026, time.December, 10)), CalendarShouldDisableDate(pred))
		})
		if err := tt.Focus("2026-12-10"); err != nil {
			t.Fatalf("聚焦 12-10 失败: %v", err)
		}
		// 禁用格不可聚焦。
		_ = tt.Focus("2026-12-12")
		if tt.Focused("2026-12-12") {
			t.Fatal("禁用日期 12-12 不应获得焦点")
		}
		if err := tt.Focus("2026-12-10"); err != nil {
			t.Fatalf("重新聚焦 12-10 失败: %v", err)
		}
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-11"); !ok || !info.Focused {
			t.Fatalf("右移后焦点应在 12-11：ok=%v info=%+v", ok, info)
		}
		if day.Get().Day() != 10 {
			t.Fatalf("方向键只移焦点不应改值：day=%v", day.Get())
		}
		tt.Key(0, ui.KeyRight) // 跳过周末 12-12 / 12-13 → 12-14
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-14"); !ok || !info.Focused {
			t.Fatalf("右移应跳过周末聚焦 12-14：ok=%v info=%+v", ok, info)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if day.Get().Day() != 14 {
			t.Fatalf("Enter 应选中焦点日 12-14：day=%v", day.Get())
		}
		tt.Key(0, ui.KeyHome) // 跳过禁用 12-01 → 12-02
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-02"); !ok || !info.Focused {
			t.Fatalf("Home 应跳过禁用 12-01 聚焦 12-02：ok=%v info=%+v", ok, info)
		}
		tt.Key(0, ui.KeyEnd) // 跳过禁用 12-31 → 12-30
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-30"); !ok || !info.Focused {
			t.Fatalf("End 应跳过禁用 12-31 聚焦 12-30：ok=%v info=%+v", ok, info)
		}
		if day.Get().Day() != 14 {
			t.Fatalf("Home/End 只移焦点不应改值：day=%v", day.Get())
		}
		tt.Key(0, ui.KeyRight) // 12-30 → 跳过 12-31 → 跨月 2027-01-01
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("2027年1月") {
			t.Fatalf("跨月跳过禁用 12-31 后应翻到 2027年1月；texts=%q", tt.Texts()[:min(8, len(tt.Texts()))])
		}
		if info, ok := tt.AccessByRole(ui.RoleButton, "2027-01-01"); !ok || !info.Focused {
			t.Fatalf("跨月跳过禁用日后焦点应在 2027-01-01：ok=%v info=%+v", ok, info)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if y, m, d := day.Get().Date(); y != 2027 || m != time.January || d != 1 {
			t.Fatalf("Enter 应选中 2027-01-01：day=%v", day.Get())
		}
	})

	t.Run("CalendarPickerView", func(t *testing.T) {
		day := caldSig(2026, time.December, 10)
		tt := caldNewTester(t, 700, func() {
			CalendarPickerView(day,
				CalendarToday(caldDay(2026, time.December, 10)),
				CalendarMinDate(caldDay(2026, time.December, 1)),
				CalendarMaxDate(caldDay(2027, time.January, 31)),
				CalendarShouldDisableDate(pred),
			)
		})
		if err := tt.Focus("2026-12-10"); err != nil {
			t.Fatalf("聚焦 12-10 失败: %v", err)
		}
		_ = tt.Focus("2026-12-12")
		if tt.Focused("2026-12-12") {
			t.Fatal("PickerView 禁用日期 12-12 不应获得焦点")
		}
		if err := tt.Focus("2026-12-10"); err != nil {
			t.Fatalf("重新聚焦 12-10 失败: %v", err)
		}
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-11"); !ok || !info.Focused {
			t.Fatalf("PickerView 右移后焦点应在 12-11：ok=%v info=%+v", ok, info)
		}
		tt.Key(0, ui.KeyRight) // 跳过周末 → 12-14
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-14"); !ok || !info.Focused {
			t.Fatalf("PickerView 右移应跳过周末聚焦 12-14：ok=%v info=%+v", ok, info)
		}
		if day.Get().Day() != 10 {
			t.Fatalf("PickerView 方向键不应改值：day=%v", day.Get())
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if day.Get().Day() != 14 {
			t.Fatalf("PickerView Enter 应选中 12-14：day=%v", day.Get())
		}
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-02"); !ok || !info.Focused {
			t.Fatalf("PickerView Home 应跳过禁用 12-01 聚焦 12-02：ok=%v info=%+v", ok, info)
		}
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-30"); !ok || !info.Focused {
			t.Fatalf("PickerView End 应跳过禁用 12-31 聚焦 12-30：ok=%v info=%+v", ok, info)
		}
		tt.Key(0, ui.KeyRight) // 跨月 2027-01-01
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleButton, "2027-01-01"); !ok || !info.Focused {
			t.Fatalf("PickerView 跨月跳过 12-31 后焦点应在 2027-01-01：ok=%v info=%+v", ok, info)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if y, m, d := day.Get().Date(); y != 2027 || m != time.January || d != 1 {
			t.Fatalf("PickerView Enter 应选中 2027-01-01：day=%v", day.Get())
		}
	})
}

// TestUIUXCalendarDisableDateRange 覆盖 CalendarRange：
// 禁用端点不可选、不可触发 OnRange/写回；允许跨禁（中间禁用日仍显示选中底色 +
// 弱化 Light 数字）；相邻月禁用格不切月；允许清空；外部禁用端点保留 Selected +
// Disabled 且不自动写回/清除，改选可选日按新起点规则进行。
func TestUIUXCalendarDisableDateRange(t *testing.T) {
	tok := Light()
	start := ui.NewSignal(caldDay(2026, time.December, 1))
	end := ui.NewSignal(caldDay(2026, time.December, 1))
	var ranges [][2]time.Time
	pred := caldDisabledSet("2026-11-30", "2026-12-10", "2026-12-20", "2027-01-02")
	tt := caldNewTester(t, 620, func() {
		CalendarRange(start, end,
			CalendarToday(caldDay(2026, time.December, 10)),
			CalendarShouldDisableDate(pred),
			CalendarOnRange(func(a, b time.Time) { ranges = append(ranges, [2]time.Time{a, b}) }),
		)
	})

	// 初始 [1,1]；禁用相邻月格点击不切月、不写回、不回调。
	tt.ClickAt(calendarExtCell(t, tt, "2026-11-30").Bounds.Center())
	tt.Frame()
	if !tt.HasExactText("2026年12月") || start.Get().Day() != 1 || end.Get().Day() != 1 || len(ranges) != 0 {
		t.Fatalf("点击禁用前导相邻月格不应切月/写回/回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}
	tt.ClickAt(calendarExtCell(t, tt, "2027-01-02").Bounds.Center())
	tt.Frame()
	if !tt.HasExactText("2026年12月") || start.Get().Day() != 1 || end.Get().Day() != 1 || len(ranges) != 0 {
		t.Fatalf("点击禁用尾随相邻月格不应切月/写回/回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}

	// 第一次点击可选日 12-05：起点，不回调。
	if err := tt.Click("2026-12-05"); err != nil {
		t.Fatalf("点击 12-05 失败: %v", err)
	}
	tt.Frame()
	if start.Get().Day() != 5 || end.Get().Day() != 5 || len(ranges) != 0 {
		t.Fatalf("首次点击 12-05 应为起点且不回调：start=%d end=%d ranges=%v", start.Get().Day(), end.Get().Day(), ranges)
	}
	// 点击禁用日 12-10：不能作为端点，不改起止、不回调。
	tt.ClickAt(calendarExtCell(t, tt, "2026-12-10").Bounds.Center())
	tt.Frame()
	if start.Get().Day() != 5 || end.Get().Day() != 5 || len(ranges) != 0 {
		t.Fatalf("禁用日 12-10 不应成为端点：start=%d end=%d ranges=%v", start.Get().Day(), end.Get().Day(), ranges)
	}
	// 再点可选日 12-15 形成跨禁用日的 [5,15]，允许跨禁。
	if err := tt.Click("2026-12-15"); err != nil {
		t.Fatalf("点击 12-15 失败: %v", err)
	}
	tt.Frame()
	if start.Get().Day() != 5 || end.Get().Day() != 15 || len(ranges) != 1 {
		t.Fatalf("跨禁范围应为 [5,15] 并回调一次：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}
	if a, b := ranges[0][0], ranges[0][1]; a.Day() != 5 || b.Day() != 15 {
		t.Errorf("OnRange 参数应为 12-05,12-15，got %v,%v", a, b)
	}
	midDisabled := calendarExtCell(t, tt, "2026-12-10")
	if !midDisabled.Selected || !midDisabled.Disabled || midDisabled.Focusable {
		t.Fatalf("跨禁范围中间禁用日 12-10 应 Selected + Disabled 不可聚焦：%+v", midDisabled)
	}
	midEnabled := calendarExtCell(t, tt, "2026-12-12")
	if !midEnabled.Selected || midEnabled.Disabled {
		t.Fatalf("跨禁范围中间可选日 12-12 应 Selected 非 Disabled：%+v", midEnabled)
	}
	// 选中底保留：禁用中间日与可选中间日均为 Primary 底；字色可选日白、禁用日 Light。
	if n := caldColorCount(tt, caldInset(midDisabled.Bounds, 6), tok.Primary, 3); n == 0 {
		t.Errorf("区间中间禁用日应保留主色选中底")
	}
	if got, want := caldMaxLuma(tt, caldInset(midDisabled.Bounds, 6)), caldMaxLuma(tt, caldInset(midEnabled.Bounds, 6)); got >= want-40 {
		t.Errorf("区间中间禁用日日期数字应弱于可选日：disabledMaxLuma=%d enabledMaxLuma=%d", got, want)
	}
	if got := caldMaxLuma(tt, caldInset(midEnabled.Bounds, 6)); got < 720 {
		t.Errorf("区间中间可选日日期数字应为白色（maxLuma 应高），got %d", got)
	}

	// 重新点击禁用日 12-20 不开始新一轮；再点可选日 12-22 才开始新一轮。
	tt.ClickAt(calendarExtCell(t, tt, "2026-12-20").Bounds.Center())
	tt.Frame()
	if start.Get().Day() != 5 || end.Get().Day() != 15 || len(ranges) != 1 {
		t.Fatalf("范围完成后点击禁用日不应改值/回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}
	if err := tt.Click("2026-12-22"); err != nil {
		t.Fatalf("点击 12-22 失败: %v", err)
	}
	tt.Frame()
	if start.Get().Day() != 22 || end.Get().Day() != 22 || len(ranges) != 1 {
		t.Fatalf("完成后点可选日 12-22 应开启新一轮 [22,22] 且不回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}
	// AllowClear：再次点击已选可选日 12-22 清空并回调零值。
	if err := tt.Click("2026-12-22"); err != nil {
		t.Fatalf("再次点击 12-22 失败: %v", err)
	}
	tt.Frame()
	if !start.Get().IsZero() || !end.Get().IsZero() || len(ranges) != 2 {
		t.Fatalf("再次点击可选已选日应清空并回调零值：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}
	if a, b := ranges[1][0], ranges[1][1]; !a.IsZero() || !b.IsZero() {
		t.Errorf("清空 OnRange 应收到两个零值：%v,%v", a, b)
	}

	// 外部写回禁用端点：保留 Selected + Disabled，不自动清除/回调；点击禁用端点无效。
	start.Set(caldDay(2026, time.December, 10))
	end.Set(caldDay(2026, time.December, 15))
	tt.Frame()
	ext := calendarExtCell(t, tt, "2026-12-10")
	if !ext.Selected || !ext.Disabled || ext.Focusable {
		t.Fatalf("外部 Set 的禁用端点 12-10 应 Selected + Disabled 不可聚焦：%+v", ext)
	}
	if !calendarExtCell(t, tt, "2026-12-15").Selected {
		t.Errorf("外部 Set 的可选端点 12-15 应 Selected")
	}
	tt.ClickAt(ext.Bounds.Center())
	tt.Frame()
	if start.Get().Day() != 10 || end.Get().Day() != 15 || len(ranges) != 2 {
		t.Fatalf("点击外部禁用端点不应改值/回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}
	if err := tt.Click("2026-12-12"); err != nil {
		t.Fatalf("点击 12-12 失败: %v", err)
	}
	tt.Frame()
	if start.Get().Day() != 12 || end.Get().Day() != 12 || len(ranges) != 2 {
		t.Fatalf("存在外部禁用端点范围时点击可选日 12-12 应开启新一轮 [12,12]：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}
}

// TestUIUXCalendarDisableDatePickerView 覆盖 CalendarPickerView 受控单日与 range：
// 禁用格点击/键盘不可选、不回调；外部 Set 禁用值保留 Selected + Disabled；Range
// 允许跨禁、清空；禁用弱色 vs 正常；今日标记在禁用日保留但弱化。
func TestUIUXCalendarDisableDatePickerView(t *testing.T) {
	tok := Light()

	t.Run("single", func(t *testing.T) {
		day := caldSig(2026, time.December, 10)
		var chosen []time.Time
		tt := caldNewTester(t, 700, func() {
			CalendarPickerView(day,
				CalendarToday(caldDay(2026, time.December, 12)),
				CalendarMinDate(caldDay(2026, time.December, 1)),
				CalendarMaxDate(caldDay(2026, time.December, 31)),
				CalendarShouldDisableDate(caldDisabledSet("2026-12-12", "2026-12-13")),
				CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
			)
		})
		if info := calendarExtCell(t, tt, "2026-12-10"); info.Disabled || !info.Selected || !info.Focusable {
			t.Fatalf("初始 12-10 应可选 Selected：%+v", info)
		}
		todayCell := calendarExtCell(t, tt, "2026-12-12")
		if !todayCell.Disabled || todayCell.Focusable {
			t.Fatalf("今日 12-12 被禁用应 Disabled 不可聚焦：%+v", todayCell)
		}
		todayMark, ok := tt.Find("今日")
		if !ok {
			t.Fatalf("禁用今日 12-12 仍应保留「今日」标记；texts=%q", tt.Texts())
		}
		if !calendarExtWithin(todayMark, todayCell.Bounds) {
			t.Errorf("「今日」标记应位于 12-12 日期格内：mark=%+v cell=%+v", todayMark, todayCell.Bounds)
		}
		// 未选中禁用日（含今日弱色标记）应弱化，可选日正常深色。
		weakMin := caldMinLuma(tt, caldInset(todayCell.Bounds, 5))
		normalMin := caldMinLuma(tt, caldInset(calendarExtCell(t, tt, "2026-12-11").Bounds, 5))
		if weakMin < 560 {
			t.Errorf("PickerView 禁用日 12-12 应为弱色 Light（minLuma 应高），got %d", weakMin)
		}
		if normalMin > 300 {
			t.Errorf("PickerView 可选日 12-11 应为主题 Text 深色（minLuma 应低），got %d", normalMin)
		}

		tt.ClickAt(todayCell.Bounds.Center())
		tt.Frame()
		if len(chosen) != 0 || day.Get().Day() != 10 {
			t.Fatalf("点击禁用日 12-12 不应回调/改值：chosen=%v day=%v", chosen, day.Get())
		}
		if err := tt.Click("2026-12-14"); err != nil {
			t.Fatalf("点击可选日 12-14 失败: %v", err)
		}
		tt.Frame()
		if len(chosen) != 1 || chosen[0].Day() != 14 || day.Get().Day() != 14 {
			t.Fatalf("点击 12-14 应选中并回调一次：chosen=%v day=%v", chosen, day.Get())
		}
		// 默认 AllowClear：再点已选可选日 12-14 清空。
		if err := tt.Click("2026-12-14"); err != nil {
			t.Fatalf("再次点击 12-14 失败: %v", err)
		}
		tt.Frame()
		if len(chosen) != 2 || !chosen[1].IsZero() || !day.Get().IsZero() {
			t.Fatalf("PickerView 再点已选可选日应清空：chosen=%v day=%v", chosen, day.Get())
		}
		// 外部 Set 禁用日：保留 Selected + Disabled，不自动清除；选中底主色 + 字 Light。
		day.Set(caldDay(2026, time.December, 12))
		tt.Frame()
		sel := calendarExtCell(t, tt, "2026-12-12")
		if !sel.Selected || !sel.Disabled || sel.Focusable {
			t.Fatalf("PickerView 外部 Set 禁用日应保留 Selected + Disabled：%+v", sel)
		}
		inner := caldInset(sel.Bounds, 6)
		if n := caldColorCount(tt, inner, tok.Primary, 3); n == 0 {
			t.Errorf("PickerView 已选禁用格应保留主色选中底")
		}
		if n := caldColorCount(tt, inner, tok.Light, 2); n == 0 {
			t.Errorf("PickerView 已选禁用格日期数字应为 Light")
		}
		// 改选可选日即可恢复。
		if err := tt.Click("2026-12-15"); err != nil {
			t.Fatalf("点击 12-15 失败: %v", err)
		}
		tt.Frame()
		if day.Get().Day() != 15 || len(chosen) != 3 {
			t.Errorf("改选可选日 12-15 应写回并回调：day=%v chosen=%v", day.Get(), chosen)
		}
	})

	t.Run("range", func(t *testing.T) {
		start := ui.NewSignal(caldDay(2026, time.December, 3))
		end := ui.NewSignal(caldDay(2026, time.December, 17))
		var ranges [][2]time.Time
		tt := caldNewTester(t, 700, func() {
			CalendarPickerViewRange(start, end,
				CalendarToday(caldDay(2026, time.December, 10)),
				CalendarMinDate(caldDay(2026, time.December, 1)),
				CalendarMaxDate(caldDay(2026, time.December, 31)),
				CalendarShouldDisableDate(caldDisabledSet("2026-12-10", "2026-12-12", "2026-12-26")),
				CalendarOnRange(func(a, b time.Time) { ranges = append(ranges, [2]time.Time{a, b}) }),
			)
		})
		disabledMid := calendarExtCell(t, tt, "2026-12-10")
		if !disabledMid.Selected || !disabledMid.Disabled || disabledMid.Focusable {
			t.Fatalf("PickerViewRange 中间禁用日 12-10 应 Selected + Disabled 不可聚焦：%+v", disabledMid)
		}
		enabledMid := calendarExtCell(t, tt, "2026-12-09")
		if !enabledMid.Selected || enabledMid.Disabled {
			t.Fatalf("PickerViewRange 中间可选日 12-09 应 Selected 非 Disabled：%+v", enabledMid)
		}
		// 弱色对比：中间禁用日字 Light、中间可选日字 Text。
		weakMin := caldMinLuma(tt, caldInset(disabledMid.Bounds, 5))
		normalMin := caldMinLuma(tt, caldInset(enabledMid.Bounds, 5))
		if weakMin < 560 {
			t.Errorf("PickerViewRange 中间禁用日日期数字应弱色 Light：minLuma=%d", weakMin)
		}
		if normalMin > 300 {
			t.Errorf("PickerViewRange 中间可选日日期数字应主题 Text 深色：minLuma=%d", normalMin)
		}

		tt.ClickAt(calendarExtCell(t, tt, "2026-12-12").Bounds.Center())
		tt.Frame()
		if start.Get().Day() != 3 || end.Get().Day() != 17 || len(ranges) != 0 {
			t.Fatalf("点击禁用日 12-12 不应改值/回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		if err := tt.Click("2026-12-20"); err != nil {
			t.Fatalf("点击 12-20 失败: %v", err)
		}
		tt.Frame()
		if start.Get().Day() != 20 || end.Get().Day() != 20 || len(ranges) != 0 {
			t.Fatalf("已有范围时点可选日 12-20 应开启新一轮 [20,20] 不回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		if err := tt.Click("2026-12-24"); err != nil {
			t.Fatalf("点击 12-24 失败: %v", err)
		}
		tt.Frame()
		if start.Get().Day() != 20 || end.Get().Day() != 24 || len(ranges) != 1 {
			t.Fatalf("PickerViewRange 应形成 [20,24] 并回调一次：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		tt.ClickAt(calendarExtCell(t, tt, "2026-12-26").Bounds.Center())
		tt.Frame()
		if start.Get().Day() != 20 || end.Get().Day() != 24 || len(ranges) != 1 {
			t.Fatalf("点击禁用日 12-26 不应改值/回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		// 外部 Set 禁用端点保留 Selected + Disabled。
		start.Set(caldDay(2026, time.December, 10))
		end.Set(caldDay(2026, time.December, 15))
		tt.Frame()
		ext := calendarExtCell(t, tt, "2026-12-10")
		if !ext.Selected || !ext.Disabled || ext.Focusable {
			t.Fatalf("外部 Set 禁用端点 12-10 应 Selected + Disabled 不可聚焦：%+v", ext)
		}
		tt.ClickAt(ext.Bounds.Center())
		tt.Frame()
		if start.Get().Day() != 10 || end.Get().Day() != 15 || len(ranges) != 1 {
			t.Fatalf("点击外部禁用端点不应改值/回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		// AllowClear：start=end 的可选单日范围再点自身清空并回调零值。
		start.Set(caldDay(2026, time.December, 5))
		end.Set(caldDay(2026, time.December, 5))
		tt.Frame()
		if err := tt.Click("2026-12-05"); err != nil {
			t.Fatalf("点击 12-05 失败: %v", err)
		}
		tt.Frame()
		if !start.Get().IsZero() || !end.Get().IsZero() || len(ranges) != 2 {
			t.Fatalf("PickerViewRange 点已选单日范围应清空并回调零值：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		if a, b := ranges[1][0], ranges[1][1]; !a.IsZero() || !b.IsZero() {
			t.Errorf("PickerViewRange 清空 OnRange 应为两个零值：%v,%v", a, b)
		}
	})
}

// TestUIUXCalendarDisableDatePickerSingle 覆盖 CalendarPicker 单日：
// 禁用格点击不改草稿/外部值/不回调；关闭不写回，重开草稿复位；确认按钮在草稿
// 禁用时禁用（40% 透明 + Disabled）、点击不写回/不关闭，改选可选日恢复；确认
// 写回并回调一次；AllowClear 仍可清空；谓词透传到内层 CalendarPickerView。
func TestUIUXCalendarDisableDatePickerSingle(t *testing.T) {
	pred := caldDisabledSet("2026-12-12", "2026-12-13", "2026-12-16")
	open := ui.NewSignal(true)
	day := caldSig(2026, time.December, 10)
	var chosen []time.Time
	tt := caldNewTester(t, 760, func() {
		CalendarPicker(open, day,
			CalendarTitle("选择日期"),
			CalendarToday(caldDay(2026, time.December, 10)),
			CalendarMinDate(caldDay(2026, time.December, 1)),
			CalendarMaxDate(caldDay(2026, time.December, 31)),
			CalendarShouldDisableDate(pred),
			CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
		)
	})

	conf := caldConfirm(t, tt)
	if conf.Disabled || !conf.Focusable {
		t.Fatalf("初始草稿 12-10 可选时确认应可用可聚焦：%+v", conf)
	}
	// 禁用格点击不进入草稿。
	tt.ClickAt(calendarExtCell(t, tt, "2026-12-12").Bounds.Center())
	tt.Frame()
	if day.Get().Day() != 10 || len(chosen) != 0 {
		t.Fatalf("Picker 点击禁用格 12-12 不应改外部值/回调：day=%v chosen=%v", day.Get(), chosen)
	}

	// 关闭不写回：点草稿 12-14 后关闭（不确认）。
	if err := tt.Click("2026-12-14"); err != nil {
		t.Fatalf("点击草稿 12-14 失败: %v", err)
	}
	tt.Frame()
	if day.Get().Day() != 10 || len(chosen) != 0 {
		t.Fatalf("确认前草稿 12-14 不应写回外部/回调：day=%v chosen=%v", day.Get(), chosen)
	}
	if err := tt.Click(loc().Close); err != nil {
		t.Fatalf("点击关闭失败: %v", err)
	}
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	if open.Get() || day.Get().Day() != 10 || len(chosen) != 0 {
		t.Fatalf("关闭后应关闭且不写回/不回调：open=%v day=%v chosen=%v", open.Get(), day.Get(), chosen)
	}

	// 重开草稿复位为外部 12-10；点 12-14 确认 → 写回 12-14、回调一次、关闭。
	open.Set(true)
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("2026-12-14"); err != nil {
		t.Fatalf("重开后点击 12-14 失败: %v", err)
	}
	tt.Frame()
	conf = caldConfirm(t, tt)
	enabledPx := tt.Image().RGBAAt(int(conf.Bounds.X+6), int(conf.Bounds.Y+conf.Bounds.H/2))
	tt.ClickAt(conf.Bounds.Center())
	tt.Frame()
	if day.Get().Day() != 14 || len(chosen) != 1 || chosen[0].Day() != 14 || open.Get() {
		t.Fatalf("确认 12-14 后应写回/回调一次/关闭：day=%v chosen=%v open=%v", day.Get(), chosen, open.Get())
	}

	// 外部 Set 禁用日 12-12 后重开：草稿 12-12 禁用 → 确认禁用（40% 透明）、
	// 点击确认不写回、不回调、不关闭。
	day.Set(caldDay(2026, time.December, 12))
	open.Set(true)
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	selCell := calendarExtCell(t, tt, "2026-12-12")
	if !selCell.Selected || !selCell.Disabled || selCell.Focusable {
		t.Fatalf("Picker 外部禁用草稿 12-12 应 Selected + Disabled 不可聚焦：%+v", selCell)
	}
	conf = caldConfirm(t, tt)
	if !conf.Disabled || conf.Focusable {
		t.Fatalf("草稿端点为禁用日时确认按钮应 Disabled 不可聚焦：%+v", conf)
	}
	disabledPx := tt.Image().RGBAAt(int(conf.Bounds.X+6), int(conf.Bounds.Y+conf.Bounds.H/2))
	for _, ch := range []struct {
		name       string
		on, off, w uint8
	}{
		{"R", enabledPx.R, disabledPx.R, 255},
		{"G", enabledPx.G, disabledPx.G, 255},
		{"B", enabledPx.B, disabledPx.B, 255},
	} {
		want := 0.4*float64(ch.on) + 0.6*float64(ch.w)
		if caldAbs(int(ch.off)-int(want)) > 4 {
			t.Errorf("禁用确认按钮 40%% 合成 %s 不符：got=%d want≈%.1f (enabled=%v disabled=%v)",
				ch.name, ch.off, want, enabledPx, disabledPx)
		}
	}
	tt.ClickAt(conf.Bounds.Center())
	tt.Frame()
	if !open.Get() || day.Get().Day() != 12 || len(chosen) != 1 {
		t.Fatalf("点击禁用确认不应写回/回调/关闭：open=%v day=%v chosen=%v", open.Get(), day.Get(), chosen)
	}
	// 改选可选日 12-15 → 确认恢复可用并写回。
	if err := tt.Click("2026-12-15"); err != nil {
		t.Fatalf("点击 12-15 失败: %v", err)
	}
	tt.Frame()
	conf = caldConfirm(t, tt)
	if conf.Disabled || !conf.Focusable {
		t.Fatalf("改选可选日 12-15 后确认应恢复可用：%+v", conf)
	}
	tt.ClickAt(conf.Bounds.Center())
	tt.Frame()
	if open.Get() || day.Get().Day() != 15 || len(chosen) != 2 || chosen[1].Day() != 15 {
		t.Fatalf("改选后确认 12-15 应写回/回调/关闭：open=%v day=%v chosen=%v", open.Get(), day.Get(), chosen)
	}

	// AllowClear：外部可选日 12-15 重开，再点已选 12-15 清空草稿，确认写回零值。
	open.Set(true)
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("2026-12-15"); err != nil {
		t.Fatalf("重开后点击已选 12-15 失败: %v", err)
	}
	tt.Frame()
	if day.Get().Day() != 15 || len(chosen) != 2 {
		t.Fatalf("清空草稿在确认前不应写回：day=%v chosen=%v", day.Get(), chosen)
	}
	conf = caldConfirm(t, tt)
	if conf.Disabled {
		t.Fatalf("零草稿不应被视为禁用：确认应可用 %+v", conf)
	}
	tt.ClickAt(conf.Bounds.Center())
	tt.Frame()
	if open.Get() || !day.Get().IsZero() || len(chosen) != 3 || !chosen[2].IsZero() {
		t.Fatalf("AllowClear 确认应写回零值/回调零值/关闭：open=%v day=%v chosen=%v", open.Get(), day.Get(), chosen)
	}
}

// TestUIUXCalendarDisableDatePickerRange 覆盖 CalendarPickerRange：
// 草稿禁用格不可选、跨禁区间可确认；关闭/重开丢弃草稿；外部禁用端点使确认
// 禁用（不写回/不回调/不关闭）；改选有效区间后恢复写回；AllowClear 清空。
func TestUIUXCalendarDisableDatePickerRange(t *testing.T) {
	pred := caldDisabledSet("2026-12-10", "2026-12-12", "2026-12-26")
	opts := func(open *ui.Signal[bool], start, end *ui.Signal[time.Time], ranges *[][2]time.Time) func() {
		return func() {
			CalendarPickerRange(open, start, end,
				CalendarTitle("选择日期"),
				CalendarToday(caldDay(2026, time.December, 10)),
				CalendarMinDate(caldDay(2026, time.December, 1)),
				CalendarMaxDate(caldDay(2026, time.December, 31)),
				CalendarShouldDisableDate(pred),
				CalendarOnRange(func(a, b time.Time) { *ranges = append(*ranges, [2]time.Time{a, b}) }),
			)
		}
	}

	t.Run("stage confirm spanning disabled", func(t *testing.T) {
		open := ui.NewSignal(true)
		start, end := ui.NewSignal(time.Time{}), ui.NewSignal(time.Time{})
		var ranges [][2]time.Time
		tt := caldNewTester(t, 760, opts(open, start, end, &ranges))
		if conf := caldConfirm(t, tt); conf.Disabled {
			t.Fatalf("零草稿确认应可用：%+v", conf)
		}
		if err := tt.Click("2026-12-03"); err != nil {
			t.Fatalf("点击草稿起 12-03 失败: %v", err)
		}
		tt.Frame()
		if !start.Get().IsZero() || !end.Get().IsZero() || len(ranges) != 0 {
			t.Fatalf("草稿选择不应写回/回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		tt.ClickAt(calendarExtCell(t, tt, "2026-12-10").Bounds.Center())
		tt.Frame()
		if !start.Get().IsZero() || !end.Get().IsZero() || len(ranges) != 0 {
			t.Fatalf("禁用日 12-10 不应进入草稿端点：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		if err := tt.Click("2026-12-17"); err != nil {
			t.Fatalf("点击草稿终 12-17 失败: %v", err)
		}
		tt.Frame()
		if !start.Get().IsZero() || !end.Get().IsZero() || len(ranges) != 0 {
			t.Fatalf("确认前不应写回/回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		mid := calendarExtCell(t, tt, "2026-12-10")
		if !mid.Selected || !mid.Disabled {
			t.Fatalf("草稿跨禁 [3,17] 中间禁用日 12-10 应 Selected + Disabled：%+v", mid)
		}
		conf := caldConfirm(t, tt)
		if conf.Disabled {
			t.Fatalf("有效草稿 [3,17] 确认应可用：%+v", conf)
		}
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if open.Get() || start.Get().Day() != 3 || end.Get().Day() != 17 || len(ranges) != 1 {
			t.Fatalf("确认 [3,17] 应写回/回调一次/关闭：open=%v start=%v end=%v ranges=%v", open.Get(), start.Get(), end.Get(), ranges)
		}
	})

	t.Run("close discards draft invalid external confirm", func(t *testing.T) {
		open := ui.NewSignal(true)
		start := ui.NewSignal(caldDay(2026, time.December, 3))
		end := ui.NewSignal(caldDay(2026, time.December, 17))
		var ranges [][2]time.Time
		tt := caldNewTester(t, 760, opts(open, start, end, &ranges))
		// 草稿点 12-20 开启新一轮后直接关闭：不写回。
		if err := tt.Click("2026-12-20"); err != nil {
			t.Fatalf("点击 12-20 失败: %v", err)
		}
		tt.Frame()
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("点击关闭失败: %v", err)
		}
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		if open.Get() || start.Get().Day() != 3 || end.Get().Day() != 17 || len(ranges) != 0 {
			t.Fatalf("关闭未确认不应写回/回调：open=%v start=%v end=%v ranges=%v", open.Get(), start.Get(), end.Get(), ranges)
		}
		// 外部写入禁用端点后重开：草稿复位为 [12-10,12-15] → 确认禁用。
		start.Set(caldDay(2026, time.December, 10))
		end.Set(caldDay(2026, time.December, 15))
		open.Set(true)
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		conf := caldConfirm(t, tt)
		if !conf.Disabled || conf.Focusable {
			t.Fatalf("外部禁用端点草稿 [12-10,12-15] 确认按钮应 Disabled 不可聚焦：%+v", conf)
		}
		ext := calendarExtCell(t, tt, "2026-12-10")
		if !ext.Selected || !ext.Disabled {
			t.Fatalf("外部禁用端点草稿 12-10 应保留 Selected + Disabled：%+v", ext)
		}
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if !open.Get() || start.Get().Day() != 10 || end.Get().Day() != 15 || len(ranges) != 0 {
			t.Fatalf("点击禁用确认不应写回/回调/关闭：open=%v start=%v end=%v ranges=%v", open.Get(), start.Get(), end.Get(), ranges)
		}
		// 改选有效区间 [20,24]：确认恢复可用并写回。
		if err := tt.Click("2026-12-20"); err != nil {
			t.Fatalf("点击 12-20 失败: %v", err)
		}
		tt.Frame()
		if err := tt.Click("2026-12-24"); err != nil {
			t.Fatalf("点击 12-24 失败: %v", err)
		}
		tt.Frame()
		conf = caldConfirm(t, tt)
		if conf.Disabled || !conf.Focusable {
			t.Fatalf("改选有效区间 [20,24] 后确认应恢复可用：%+v", conf)
		}
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if open.Get() || start.Get().Day() != 20 || end.Get().Day() != 24 || len(ranges) != 1 {
			t.Fatalf("确认 [20,24] 应写回/回调一次/关闭：open=%v start=%v end=%v ranges=%v", open.Get(), start.Get(), end.Get(), ranges)
		}
		if a, b := ranges[0][0], ranges[0][1]; a.Day() != 20 || b.Day() != 24 {
			t.Errorf("OnRange 应为 12-20,12-24，got %v,%v", a, b)
		}
	})

	t.Run("allow clear stays", func(t *testing.T) {
		open := ui.NewSignal(true)
		start := ui.NewSignal(caldDay(2026, time.December, 3))
		end := ui.NewSignal(caldDay(2026, time.December, 3))
		var ranges [][2]time.Time
		tt := caldNewTester(t, 760, opts(open, start, end, &ranges))
		if err := tt.Click("2026-12-03"); err != nil {
			t.Fatalf("点击已选单日范围 12-03 失败: %v", err)
		}
		tt.Frame()
		if info := calendarExtCell(t, tt, "2026-12-03"); info.Selected {
			t.Fatalf("点 draft 已选单日范围 12-03 应清空草稿（不再 Selected）：%+v", info)
		}
		if start.Get().Day() != 3 || end.Get().Day() != 3 {
			t.Fatalf("确认前外部值不应被清空：start=%v end=%v", start.Get(), end.Get())
		}
		conf := caldConfirm(t, tt)
		if conf.Disabled {
			t.Fatalf("清空后草稿确认应可用：%+v", conf)
		}
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if open.Get() || !start.Get().IsZero() || !end.Get().IsZero() || len(ranges) != 1 {
			t.Fatalf("清空草稿确认应写回零值/回调/关闭：open=%v start=%v end=%v ranges=%v", open.Get(), start.Get(), end.Get(), ranges)
		}
		if a, b := ranges[0][0], ranges[0][1]; !a.IsZero() || !b.IsZero() {
			t.Errorf("清空 OnRange 应收到两个零值：%v,%v", a, b)
		}
	})
}

// TestUIUXCalendarDisableDateRenderLabel 覆盖 RenderLabel / DayAriaLabel 与
// 谓词组合：禁用日仍逐格调用 RenderLabel 并保留自定义朗读名与 Disabled 语义，
// 自定义标签在禁用格内显示且点击不选中。
func TestUIUXCalendarDisableDateRenderLabel(t *testing.T) {
	day := caldSig(2026, time.December, 10)
	seen := map[string]int{}
	var chosen []time.Time
	tt := caldNewTester(t, 680, func() {
		Calendar(day,
			CalendarToday(caldDay(2026, time.December, 10)),
			CalendarCellHeightDIP(64),
			CalendarShouldDisableDate(caldWeekend),
			CalendarRenderLabel(func(d time.Time) ui.Element {
				iso := d.Format("2006-01-02")
				seen[iso]++
				switch iso {
				case "2026-12-12":
					return ui.Text("已满")
				case "2026-12-14":
					return ui.Text("可约")
				}
				return ui.Element{}
			}),
			CalendarDayAriaLabel(func(d time.Time) string { return "D-" + d.Format("01-02") }),
			CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
		)
	})
	if len(seen) != 42 {
		t.Errorf("RenderLabel 应对 42 格（含禁用/相邻月）全部调用，覆盖 %d 个日期", len(seen))
	}
	for _, iso := range []string{"2026-11-29", "2026-12-12", "2026-12-14", "2027-01-09"} {
		if seen[iso] == 0 {
			t.Errorf("RenderLabel 未收到日期 %s", iso)
		}
	}
	disabled := calendarExtCell(t, tt, "D-12-12")
	if !disabled.Disabled || disabled.Selected || disabled.Focusable {
		t.Fatalf("禁用日 12-12 应 Disabled、未选中且不可聚焦：%+v", disabled)
	}
	labelBox, ok := tt.Find("已满")
	if !ok {
		t.Fatalf("RenderLabel「已满」应在禁用日 12-12 显示；texts=%q", tt.Texts())
	}
	if !calendarExtWithin(labelBox, disabled.Bounds) {
		t.Errorf("RenderLabel「已满」应位于禁用格内：label=%+v cell=%+v", labelBox, disabled.Bounds)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "2026-12-12"); ok {
		t.Errorf("自定义 CalendarDayAriaLabel 生效后不应再以默认 ISO 名暴露 12-12")
	}
	if n := caldColorCount(tt, caldInset(disabled.Bounds, 5), Light().Light, 2); n == 0 {
		t.Errorf("禁用格数字仍应为 Light 弱色（含 RenderLabel 组合）")
	}
	tt.ClickAt(disabled.Bounds.Center())
	tt.Frame()
	if len(chosen) != 0 || day.Get().Day() != 10 {
		t.Fatalf("带 RenderLabel 的禁用格点击不应选中/回调：chosen=%v day=%v", chosen, day.Get())
	}
	if err := tt.Click("可约"); err != nil {
		t.Fatalf("点击可选格标签「可约」失败: %v", err)
	}
	tt.Frame()
	if len(chosen) != 1 || chosen[0].Day() != 14 || day.Get().Day() != 14 {
		t.Fatalf("点击可选格标签应选中 12-14：chosen=%v day=%v", chosen, day.Get())
	}
}

// TestUIUXCalendarDisableDateDefaultPixels 固定旧入口在未传 / nil / 返回 false
// 的谓词下整图像素逐点一致（默认零变化）：Calendar / CalendarRange /
// CalendarPickerView / CalendarPickerViewRange / CalendarPicker / CalendarPickerRange。
func TestUIUXCalendarDisableDateDefaultPixels(t *testing.T) {
	falsePred := func(time.Time) bool { return false }
	today := caldDay(2026, time.December, 10)
	minD := caldDay(2026, time.December, 1)
	maxD := caldDay(2026, time.December, 31)
	type pxCase struct {
		name string
		h    float32
		make func(extra ...CalendarOption) func()
	}
	baseOpts := func(extra ...CalendarOption) []CalendarOption {
		out := []CalendarOption{
			CalendarTitle("选择日期"),
			CalendarToday(today),
			CalendarMinDate(minD),
			CalendarMaxDate(maxD),
		}
		return append(out, extra...)
	}
	cases := []pxCase{
		{
			name: "Calendar",
			h:    620,
			make: func(extra ...CalendarOption) func() {
				day := caldSig(2026, time.December, 10)
				opts := baseOpts(extra...)
				return func() { Calendar(day, opts...) }
			},
		},
		{
			name: "CalendarRange",
			h:    620,
			make: func(extra ...CalendarOption) func() {
				start := caldSig(2026, time.December, 3)
				end := caldSig(2026, time.December, 17)
				opts := baseOpts(extra...)
				return func() { CalendarRange(start, end, opts...) }
			},
		},
		{
			name: "CalendarPickerView",
			h:    700,
			make: func(extra ...CalendarOption) func() {
				day := caldSig(2026, time.December, 10)
				opts := baseOpts(extra...)
				return func() { CalendarPickerView(day, opts...) }
			},
		},
		{
			name: "CalendarPickerViewRange",
			h:    700,
			make: func(extra ...CalendarOption) func() {
				start := caldSig(2026, time.December, 3)
				end := caldSig(2026, time.December, 17)
				opts := baseOpts(extra...)
				return func() { CalendarPickerViewRange(start, end, opts...) }
			},
		},
		{
			name: "CalendarPicker",
			h:    760,
			make: func(extra ...CalendarOption) func() {
				open := ui.NewSignal(true)
				day := caldSig(2026, time.December, 10)
				opts := baseOpts(extra...)
				return func() { CalendarPicker(open, day, opts...) }
			},
		},
		{
			name: "CalendarPickerRange",
			h:    760,
			make: func(extra ...CalendarOption) func() {
				open := ui.NewSignal(true)
				start := caldSig(2026, time.December, 3)
				end := caldSig(2026, time.December, 17)
				opts := baseOpts(extra...)
				return func() { CalendarPickerRange(open, start, end, opts...) }
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			base := caldNewTester(t, c.h, c.make())
			explicitNil := caldNewTester(t, c.h, c.make(CalendarShouldDisableDate(nil)))
			falseTT := caldNewTester(t, c.h, c.make(CalendarShouldDisableDate(falsePred)))
			caldSameImage(t, c.name+" 未传 vs 显式 nil", explicitNil, base)
			caldSameImage(t, c.name+" 未传 vs false 谓词", falseTT, base)
		})
	}
}
