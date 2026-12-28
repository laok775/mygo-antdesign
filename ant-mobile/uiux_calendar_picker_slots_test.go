package antmobile

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 本文件覆盖 Round 11 Calendar 家族剩余可移植插槽 / 文案：
//   - CalendarCellRender（仅 Calendar / CalendarRange）：origin 为已套用
//     RenderDate + RenderLabel 的默认日期内容节点；可包裹 / 替换；零值回退；
//     外层选中底、圆角、禁用、今日色、点击、键盘、ARIA 全部不变；
//   - CalendarRenderTop / CalendarRenderBottom（仅 PickerView / Picker 四入口）：
//     默认 14 DIP 顶 / 底槽的自定义与逐格零值隐藏（不占高），固定槽裁剪；
//   - CalendarConfirmText（仅 Picker 两入口）：非空覆盖；空串回退当前 Locale，
//     再回退 DefaultLocale；不改变禁用校验、写回、关闭与按钮布局；
//   - 不传新选项时六个入口整图逐像素一致（改动前六个默认整图 SHA-256 见
//     TestUIUXCalendarPickerSlotsDefaultPixels 注释；改后复算逐字节相同）。
//
// 颜色断言基于 Light 主题（Apply(Light())）：Text=#333333、Light=#cccccc、
// Weak=#999999、Primary=#1677ff、TextLightSolid=#ffffff、Danger=#ff3141、
// Success=#00b578。复用同包既有 helper（calc* / cald* / calendarExt*）。

var calSlotEntries = []string{
	"Calendar", "CalendarRange",
	"CalendarPickerView", "CalendarPickerViewRange",
	"CalendarPicker", "CalendarPickerRange",
}

// calSlotNewTester 以指定宽度构建 Light 主题控件并稳定两帧。
func calSlotNewTester(t *testing.T, w, h float32, build func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		build()
	}, w, h)
	tt.Frame()
	tt.Frame()
	t.Cleanup(tt.Close)
	return tt
}

// calSlotRoleButton 按无障碍名查找按钮角色节点。
func calSlotRoleButton(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("未找到按钮 %q；AccessAll=%+v texts=%q", name, tt.AccessAll(), tt.Texts())
	}
	return info
}

// calSlotRectClose 比较两个矩形（0.75 DIP 容差，与 calendarExtClose 一致）。
func calSlotRectClose(a, b ui.Rect) bool {
	return calendarExtClose(a.X, b.X) && calendarExtClose(a.Y, b.Y) &&
		calendarExtClose(a.W, b.W) && calendarExtClose(a.H, b.H)
}

// TestUIUXCalendarPickerSlotsDefaultPixels 固定六个入口在完全不传新选项与
// 显式传入全部 nil / 空串新选项时整图逐像素一致（旧画面零变化）。
//
// 改动前（HEAD 7d5c7738、390 宽、calcEntryTester 基准配置）六个默认整图
// SHA-256（改后复算逐字节相同；仅在当前 Windows 字体环境取证，不写死为跨平台
// 断言，改为下面的像素相等断言 + 既有默认像素测试守卫）：
//
//	Calendar               1a3f2030a1c159ebb6c7d96329780fdeaa1d704f6124a00cbf957be5b25a43e0
//	CalendarRange          6bfa7efa2b396f8531ea2dfcc6ba124199fb7c954fb9422d7ad76f13e6149f49
//	CalendarPickerView     b6f0b081fbf258c20ef0d67ff17b5f3465af3dc87c43681fa5a7bb1daeb41cc9
//	CalendarPickerViewRange c55ce995f5e3b799a419d06b4281b6956bdec7428b880e48ddbfc0753616b670
//	CalendarPicker         46ae355699fc2d3b9c6800b9c7e033ea07d2dc785cfe0a60752afe56be08eb3a
//	CalendarPickerRange    f8f03077e548c6f8887b9581b021843359c70e8298845e8bed5a4c2867065af3
func TestUIUXCalendarPickerSlotsDefaultPixels(t *testing.T) {
	nilOpts := []CalendarOption{
		CalendarCellRender(nil),
		CalendarRenderTop(nil),
		CalendarRenderBottom(nil),
		CalendarConfirmText(""),
	}
	for _, entry := range calSlotEntries {
		t.Run(entry, func(t *testing.T) {
			def := calcEntryTester(t, entry)
			withNil := calcEntryTester(t, entry, nilOpts...)
			caldSameImage(t, entry+" 默认 vs 显式 nil/空串新选项", withNil, def)
		})
	}
}

// TestUIUXCalendarCellRenderCalendar 覆盖 Calendar 单日：
//   - 42 格含相邻月 / 今日 / 禁用 / 选中，day 为 00:00 无纳秒并保留网格 Location；
//   - origin 已含 RenderDate 与 RenderLabel 结果，包裹后自定义内容仍显示、继承
//     状态色；外层主色底 / 白字 / 选中 / 今日 Primary / 禁用 Light 保留；
//   - 点击包裹后内容选日、键盘跳过禁用并可 Enter、ARIA RoleButton + ISO 名不变；
//   - 禁用格不可点不可聚焦。
func TestUIUXCalendarCellRenderCalendar(t *testing.T) {
	tok := Light()
	zone := time.FixedZone("UTC+8", 8*3600)
	day := ui.NewSignal(time.Date(2026, time.December, 10, 13, 45, 30, 987654321, zone))
	today := time.Date(2026, time.December, 14, 0, 0, 0, 0, zone)
	minD := time.Date(2026, time.December, 1, 0, 0, 0, 0, zone)
	maxD := time.Date(2027, time.January, 5, 0, 0, 0, 0, zone)
	seen := map[string]int{}
	dateSeen := map[string]int{}
	var bad []string
	var originInvalid, reparentFailed int
	var chosen []time.Time
	tt := calcNewTester(t, 620, func() {
		Calendar(day,
			CalendarToday(today),
			CalendarMinDate(minD),
			CalendarMaxDate(maxD),
			CalendarShouldDisableDate(caldDisabledSet("2026-12-12")),
			CalendarRenderDate(func(d time.Time) ui.Element {
				dateSeen[d.Format("2006-01-02")]++
				return ui.Text(fmt.Sprintf("日%02d", d.Day()))
			}),
			CalendarRenderLabel(func(d time.Time) ui.Element {
				if d.Day() == 10 {
					return ui.Text("标签十")
				}
				return ui.Element{}
			}),
			CalendarCellRender(func(origin ui.Element, d time.Time) ui.Element {
				seen[d.Format("2006-01-02")]++
				if d.Hour() != 0 || d.Minute() != 0 || d.Second() != 0 || d.Nanosecond() != 0 || d.Location() != zone {
					bad = append(bad, fmt.Sprintf("%v", d))
				}
				if !origin.Valid() {
					originInvalid++
				}
				wrap := ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Align(s.Center), s.Justify(s.End),
					s.BorderWidth(1), s.BorderColor(tok.Danger),
				)
				if !origin.ReparentTo(wrap) {
					reparentFailed++
				}
				return wrap
			}),
			CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
		)
	})
	if len(bad) != 0 {
		t.Fatalf("CellRender 应收到网格 Location 的 00:00 无纳秒日期（前 3 个）：%v", bad[:min(3, len(bad))])
	}
	if len(seen) != 42 || len(dateSeen) != 42 {
		t.Fatalf("Calendar 初始应覆盖 42 格：cellRender=%d renderDate=%d", len(seen), len(dateSeen))
	}
	if originInvalid != 0 || reparentFailed != 0 {
		t.Fatalf("origin 应始终有效且可 ReparentTo：invalid=%d failed=%d", originInvalid, reparentFailed)
	}
	for _, iso := range []string{"2026-11-29", "2026-12-01", "2026-12-10", "2026-12-12", "2026-12-14", "2027-01-03", "2027-01-09"} {
		if seen[iso] == 0 {
			t.Errorf("CellRender 未收到日期格 %s", iso)
		}
	}
	if !tt.HasExactText("日10") || !tt.HasExactText("标签十") {
		t.Fatalf("包裹 origin 后 RenderDate 数字与 RenderLabel 标签都应显示；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
	}
	if tt.HasExactText("10") {
		t.Error("RenderDate 已替换 12-10 的数字，默认文本 10 不应再出现")
	}

	// 选中 12-10：外层主色底 / 圆角保留，包裹边框可见，原白字继承仍成立。
	sel := calendarExtCell(t, tt, "2026-12-10")
	if !sel.Selected || sel.Disabled || !sel.Focusable {
		t.Fatalf("CellRender 后 12-10 应仍为可选 Selected 可聚焦：%+v", sel)
	}
	if caldColorCount(tt, sel.Bounds, tok.Primary, 3) == 0 {
		t.Error("选中格应保留主色选中底")
	}
	if caldColorCount(tt, caldInset(sel.Bounds, 2), tok.Danger, 1) == 0 {
		t.Error("包裹 origin 的自定义容器边框应可见（证明 cellRender 容器生效）")
	}
	if caldColorCount(tt, caldInset(sel.Bounds, 2), tok.TextLightSolid, 1) == 0 {
		t.Error("选中格 origin 内自定义数字 / 标签应仍继承白字 TextLightSolid")
	}

	// 禁用 12-12：Disabled 不可聚焦，Light 文字，点击不改值不回调。
	dis := calendarExtCell(t, tt, "2026-12-12")
	if !dis.Disabled || dis.Focusable || dis.Selected {
		t.Fatalf("CellRender 后谓词禁用格 12-12 应 Disabled 不可聚焦未选中：%+v", dis)
	}
	if caldColorCount(tt, caldInset(dis.Bounds, 2), tok.Light, 2) == 0 {
		t.Error("禁用格 origin 内自定义文字应继承 Light")
	}
	if caldColorCount(tt, caldInset(dis.Bounds, 2), tok.Text, 2) != 0 {
		t.Error("禁用格不应显示正文深色 Text")
	}
	if r, ok := tt.Find("日12"); !ok {
		t.Fatal("禁用格自定义文字 日12 应仍可定位")
	} else {
		tt.ClickAt(r.Center())
		tt.Frame()
	}
	if day.Get().Day() != 10 || len(chosen) != 0 {
		t.Fatalf("点击带 CellRender 的禁用格不应选中 / 回调：day=%v chosen=%v", day.Get(), chosen)
	}

	// 今日 12-14（未选中可选）：数字继承 Primary；相邻月 2027-01-03 可选。
	todayCell := calendarExtCell(t, tt, "2026-12-14")
	if todayCell.Disabled || todayCell.Selected {
		t.Fatalf("今日 12-14 应为未选中可选格：%+v", todayCell)
	}
	if caldColorCount(tt, caldInset(todayCell.Bounds, 2), tok.Primary, 3) == 0 {
		t.Error("可选今日格 origin 内自定义文字应继承 Primary")
	}
	adj := calendarExtCell(t, tt, "2027-01-03")
	if adj.Disabled || !adj.Focusable {
		t.Fatalf("相邻月 2027-01-03 在日期范围内应仍可选可聚焦：%+v", adj)
	}
	normal := calendarExtCell(t, tt, "2026-12-15")
	if caldColorCount(tt, caldInset(normal.Bounds, 2), tok.Text, 2) == 0 {
		t.Error("普通可选格 origin 内文字应为正文 Text 色")
	}

	// 点击包裹后的自定义日期文字：仍选中日期格并回调一次。
	if err := tt.Click("日15"); err != nil {
		t.Fatalf("点击带 cellRender 包裹的自定义文字 日15 失败: %v", err)
	}
	tt.Frame()
	if len(chosen) != 1 || chosen[0].Day() != 15 || day.Get().Day() != 15 {
		t.Fatalf("点击包裹内容应选中 12-15 并回调一次：chosen=%v day=%v", chosen, day.Get())
	}
	if info := calendarExtCell(t, tt, "2026-12-15"); !info.Selected || info.Disabled {
		t.Fatalf("12-15 选中后应 Selected 非 Disabled：%+v", info)
	}
	if calendarExtCell(t, tt, "2026-12-10").Selected {
		t.Error("选中 12-15 后旧的 12-10 不应仍 Selected")
	}

	// 键盘：方向键跳过谓词禁用 12-12（12-14 → 13 → 跳过 12 → 11），Enter 选中。
	if err := tt.Focus("2026-12-15"); err != nil {
		t.Fatalf("聚焦 12-15 失败: %v", err)
	}
	tt.Key(0, ui.KeyLeft) // 12-14
	tt.Frame()
	tt.Key(0, ui.KeyLeft) // 12-13
	tt.Frame()
	tt.Key(0, ui.KeyLeft) // 12-12 禁用 → 跳过到 12-11
	tt.Frame()
	if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-11"); !ok || !info.Focused {
		t.Fatalf("方向键应跳过禁用 12-12 聚焦 12-11：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(chosen) != 2 || chosen[1].Day() != 11 || day.Get().Day() != 11 {
		t.Fatalf("Enter 应选中 12-11 并回调：chosen=%v day=%v", chosen, day.Get())
	}
	if err := tt.Focus("2026-12-12"); err == nil {
		t.Error("带 CellRender 的禁用格仍不应可聚焦")
	}
}

// TestUIUXCalendarCellRenderRange 覆盖 CalendarRange 的 CellRender：
// 两端 / 中间 / 中间禁用态与主色底 / 圆角区间色保持，点击包裹内容可完成
// 新一轮区间并触发 OnRange，禁用格不可点。
func TestUIUXCalendarCellRenderRange(t *testing.T) {
	tok := Light()
	start := ui.NewSignal(calcDay(2026, time.December, 3))
	end := ui.NewSignal(calcDay(2026, time.December, 17))
	var ranges [][2]time.Time
	seen := map[string]int{}
	var reparentFailed int
	tt := calcNewTester(t, 620, func() {
		CalendarRange(start, end,
			CalendarToday(calcDay(2026, time.December, 10)),
			CalendarShouldDisableDate(caldDisabledSet("2026-12-10")),
			CalendarRenderDate(func(d time.Time) ui.Element { return ui.Text(fmt.Sprintf("R%02d", d.Day())) }),
			CalendarCellRender(func(origin ui.Element, d time.Time) ui.Element {
				seen[d.Format("2006-01-02")]++
				wrap := ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Align(s.Center), s.Justify(s.End),
					s.BorderWidth(1), s.BorderColor(tok.Danger),
				)
				if !origin.ReparentTo(wrap) {
					reparentFailed++
				}
				return wrap
			}),
			CalendarOnRange(func(a, b time.Time) { ranges = append(ranges, [2]time.Time{a, b}) }),
		)
	})
	if len(seen) != 42 || reparentFailed != 0 {
		t.Fatalf("CalendarRange CellRender 应覆盖 42 格且 ReparentTo 成功：unique=%d failed=%d", len(seen), reparentFailed)
	}
	if !tt.HasExactText("R03") || !tt.HasExactText("R17") || !tt.HasExactText("R10") {
		t.Fatalf("区间自定义日期内容应显示；texts=%q", tt.Texts()[:min(12, len(tt.Texts()))])
	}

	// 端点 12-03：主色底 + 白字 + 包裹边框。
	begin := calendarExtCell(t, tt, "2026-12-03")
	if !begin.Selected || begin.Disabled {
		t.Fatalf("区间起点 12-03 应 Selected 非 Disabled：%+v", begin)
	}
	if caldColorCount(tt, begin.Bounds, tok.Primary, 3) == 0 || caldColorCount(tt, caldInset(begin.Bounds, 2), tok.TextLightSolid, 1) == 0 || caldColorCount(tt, caldInset(begin.Bounds, 2), tok.Danger, 1) == 0 {
		t.Error("区间端点应保留主色底、白字与 cellRender 包裹边框")
	}
	// 中间禁用日 12-10：Selected + Disabled，主色底 + Light 文字（不白字）。
	midDis := calendarExtCell(t, tt, "2026-12-10")
	if !midDis.Selected || !midDis.Disabled || midDis.Focusable {
		t.Fatalf("区间中间禁用日 12-10 应 Selected + Disabled 不可聚焦：%+v", midDis)
	}
	if caldColorCount(tt, midDis.Bounds, tok.Primary, 3) == 0 || caldColorCount(tt, caldInset(midDis.Bounds, 2), tok.Light, 2) == 0 {
		t.Error("区间中间禁用日应保留主色底并用 Light 自定义文字")
	}
	if caldColorCount(tt, caldInset(midDis.Bounds, 2), tok.TextLightSolid, 1) != 0 {
		t.Error("区间中间禁用日的自定义文字不应仍为白字")
	}
	// 中间可选日 12-12：Selected 非 Disabled，白字。
	midOK := calendarExtCell(t, tt, "2026-12-12")
	if !midOK.Selected || midOK.Disabled {
		t.Fatalf("区间中间可选日 12-12 应 Selected 非 Disabled：%+v", midOK)
	}
	if caldColorCount(tt, midOK.Bounds, tok.Primary, 3) == 0 || caldColorCount(tt, caldInset(midOK.Bounds, 2), tok.TextLightSolid, 1) == 0 {
		t.Error("区间中间可选日应保留主色底与白字")
	}

	// 点击包裹后的 R20 → R24：完成 [20,24] 并回调一次。
	if err := tt.Click("R20"); err != nil {
		t.Fatalf("点击带 CellRender 的自定义内容 R20 失败: %v", err)
	}
	tt.Frame()
	if start.Get().Day() != 20 || end.Get().Day() != 20 || len(ranges) != 0 {
		t.Fatalf("点击 R20 应开启新一轮 [20,20] 且未回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}
	if err := tt.Click("R24"); err != nil {
		t.Fatalf("点击带 CellRender 的自定义内容 R24 失败: %v", err)
	}
	tt.Frame()
	if start.Get().Day() != 20 || end.Get().Day() != 24 || len(ranges) != 1 {
		t.Fatalf("点击 R24 应完成 [20,24] 并回调一次：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
	}
	if ranges[0][0].Day() != 20 || ranges[0][1].Day() != 24 {
		t.Errorf("OnRange 参数应为 12-20,12-24，got %v,%v", ranges[0][0], ranges[0][1])
	}
	for _, d := range []int{20, 23, 24} {
		info := calendarExtCell(t, tt, fmt.Sprintf("2026-12-%02d", d))
		if !info.Selected {
			t.Errorf("新区间 [20,24] 的 %02d 应 Selected：%+v", d, info)
		}
	}
	if calendarExtCell(t, tt, "2026-12-10").Selected {
		t.Error("完成新区间后，旧区间中间禁用日 12-10 不应仍 Selected")
	}

	// 点击禁用自定义格 R10：不改区间、不回调。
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

// TestUIUXCalendarCellRenderReplaceAndZeroFallback 覆盖：
//   - 返回 origin / 零值（含回调内创建但未返回的孤儿节点）与默认整图逐像素一致；
//   - 返回全新节点时完全替换 origin（RenderDate / RenderLabel 结果一并被替换），
//     外层选中 / 点击 / ARIA 仍由日期格负责；
//   - RenderDate → RenderLabel → CellRender 的调用顺序，RenderDate 零值回退先于
//     CellRender（origin 中看到默认日号）。
func TestUIUXCalendarCellRenderReplaceAndZeroFallback(t *testing.T) {
	tok := Light()
	t.Run("origin and zero fallback identical to default", func(t *testing.T) {
		for _, entry := range []string{"Calendar", "CalendarRange"} {
			t.Run(entry, func(t *testing.T) {
				var calls, originInvalid int
				def := calcEntryTester(t, entry)
				fb := calcEntryTester(t, entry, CalendarCellRender(func(origin ui.Element, d time.Time) ui.Element {
					calls++
					if !origin.Valid() {
						originInvalid++
					}
					switch d.Day() {
					case 10:
						return origin
					case 14:
						// 返回零值前在临时槽中创建节点：应随空槽一起移除。
						ui.Text("孤儿")
						return ui.Element{}
					default:
						return ui.Element{}
					}
				}))
				caldSameImage(t, entry+" origin/零值回退应逐像素等同默认", fb, def)
				if calls != 42 || originInvalid != 0 {
					t.Errorf("%s CellRender 应调用 42 次且 origin 有效：calls=%d invalid=%d", entry, calls, originInvalid)
				}
				if fb.HasExactText("孤儿") {
					t.Errorf("%s 返回零值前创建的孤儿节点应被移除", entry)
				}
			})
		}
		t.Run("RenderDate zero fallback seen by CellRender", func(t *testing.T) {
			seen := map[string]int{}
			tt := calcNewTester(t, 620, func() {
				Calendar(calcSig(2026, time.December, 10),
					CalendarToday(calcDay(2026, time.December, 14)),
					CalendarMinDate(calcDay(2026, time.December, 1)),
					CalendarMaxDate(calcDay(2026, time.December, 31)),
					CalendarRenderDate(func(d time.Time) ui.Element {
						if d.Day() == 10 {
							return ui.Element{}
						}
						return ui.Text(fmt.Sprintf("日%02d", d.Day()))
					}),
					CalendarCellRender(func(origin ui.Element, d time.Time) ui.Element {
						seen[d.Format("2006-01-02")]++
						wrap := ui.Column().Style(
							s.Width(s.Fill), s.Height(s.Fill),
							s.Align(s.Center), s.Justify(s.End),
							s.BorderWidth(1), s.BorderColor(tok.Danger),
						)
						origin.ReparentTo(wrap)
						return wrap
					}),
				)
			})
			if len(seen) != 42 {
				t.Fatalf("CellRender 应在 RenderDate 零值回退后仍覆盖 42 格：%d", len(seen))
			}
			if !tt.HasExactText("10") {
				t.Errorf("RenderDate 对 12-10 返回零值时，origin 应包含回退默认日号 10；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
			}
			sel := calendarExtCell(t, tt, "2026-12-10")
			if !sel.Selected || caldColorCount(tt, caldInset(sel.Bounds, 2), tok.Danger, 1) == 0 {
				t.Errorf("RenderDate 零值回退的数字应仍被 CellRender 包裹且格保持选中：%+v", sel)
			}
		})
	})

	t.Run("full replacement and call order", func(t *testing.T) {
		events := map[string][]string{}
		var originInvalid int
		var chosen []time.Time
		day := calcSig(2026, time.December, 10)
		tt := calcNewTester(t, 620, func() {
			Calendar(day,
				CalendarToday(calcDay(2026, time.December, 14)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarRenderDate(func(d time.Time) ui.Element {
					events[d.Format("2006-01-02")] = append(events[d.Format("2006-01-02")], "date")
					return ui.Text("旧日期")
				}),
				CalendarRenderLabel(func(d time.Time) ui.Element {
					events[d.Format("2006-01-02")] = append(events[d.Format("2006-01-02")], "label")
					return ui.Text("旧标签")
				}),
				CalendarCellRender(func(origin ui.Element, d time.Time) ui.Element {
					events[d.Format("2006-01-02")] = append(events[d.Format("2006-01-02")], "cell")
					if !origin.Valid() {
						originInvalid++
					}
					return ui.Text(fmt.Sprintf("替%02d", d.Day()))
				}),
				CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
			)
		})
		if len(events) != 42 || originInvalid != 0 {
			t.Fatalf("替换场景应每格调用 3 个回调且 origin 有效：unique=%d invalid=%d", len(events), originInvalid)
		}
		for iso, ev := range events {
			if len(ev) != 3 || ev[0] != "date" || ev[1] != "label" || ev[2] != "cell" {
				t.Fatalf("日期 %s 的回调顺序应为 RenderDate → RenderLabel → CellRender，got %v", iso, ev)
			}
		}
		if !tt.HasExactText("替10") {
			t.Errorf("全新返回节点应显示替10；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
		}
		if tt.HasExactText("旧日期") || tt.HasExactText("旧标签") || tt.HasExactText("10") {
			t.Errorf("全新返回节点应替换 origin（不显示 RenderDate / RenderLabel / 默认 10）；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
		}
		sel := calendarExtCell(t, tt, "2026-12-10")
		if !sel.Selected || sel.Disabled || !sel.Focusable {
			t.Fatalf("替换内容后外层 12-10 应仍 Selected 可聚焦：%+v", sel)
		}
		if caldColorCount(tt, sel.Bounds, tok.Primary, 3) == 0 {
			t.Error("替换内容后外层主色选中底应保留")
		}
		if err := tt.Click("替15"); err != nil {
			t.Fatalf("点击全新替换节点 替15 失败: %v", err)
		}
		tt.Frame()
		if len(chosen) != 1 || chosen[0].Day() != 15 || day.Get().Day() != 15 {
			t.Fatalf("点击替换节点应选中 12-15 并回调一次：chosen=%v day=%v", chosen, day.Get())
		}
		if info := calendarExtCell(t, tt, "2026-12-15"); !info.Selected {
			t.Fatalf("点击替换节点后 12-15 应 Selected：%+v", info)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "2026-12-10"); ok {
			// 12-10 仍是 RoleButton（名称固定 ISO），但不应 Selected。
			if info, _ := tt.AccessByRole(ui.RoleButton, "2026-12-10"); info.Selected {
				t.Errorf("选中 12-15 后 12-10 不应仍 Selected")
			}
		}
	})
}

// TestUIUXCalendarCellRenderIgnoredByPicker 覆盖四个 Picker 入口忽略
// CalendarCellRender（上游 calendar-picker-view 无 cellRender）：回调不调用、
// 不渲染内容、整图与默认一致。
func TestUIUXCalendarCellRenderIgnoredByPicker(t *testing.T) {
	for _, entry := range []string{
		"CalendarPickerView", "CalendarPickerViewRange",
		"CalendarPicker", "CalendarPickerRange",
	} {
		t.Run(entry, func(t *testing.T) {
			var calls int
			def := calcEntryTester(t, entry)
			got := calcEntryTester(t, entry, CalendarCellRender(func(origin ui.Element, d time.Time) ui.Element {
				calls++
				return ui.Text("不应出现")
			}))
			caldSameImage(t, entry+" 忽略 CellRender", got, def)
			if calls != 0 {
				t.Errorf("%s 不应调用 CalendarCellRender，got %d", entry, calls)
			}
			if got.HasExactText("不应出现") {
				t.Errorf("%s 不应渲染 CellRender 内容", entry)
			}
		})
	}
}

// TestUIUXCalendarRenderTopPickerView 覆盖 PickerView / PickerViewRange 的
// CalendarRenderTop：
//   - 每格调用一次（只含月内日），date 归一化 / Location 口径；
//   - 非零替换默认 Today/开始/结束 文案并位于日期上方 14 DIP 槽，继承状态色；
//   - 返回零值隐藏顶部槽（不占高，日期上移约 7 DIP）且不回退默认文案；
//   - 点击顶部自定义内容仍选日期；键盘 / ARIA / Disabled 行为不变。
func TestUIUXCalendarRenderTopPickerView(t *testing.T) {
	tok := Light()
	t.Run("single calls, state colors, zero hide and click", func(t *testing.T) {
		zone := time.FixedZone("UTC+8", 8*3600)
		day := ui.NewSignal(time.Date(2026, time.December, 10, 13, 45, 30, 987654321, zone))
		today := time.Date(2026, time.December, 12, 0, 0, 0, 0, zone)
		minD := time.Date(2026, time.December, 1, 0, 0, 0, 0, zone)
		maxD := time.Date(2026, time.December, 31, 0, 0, 0, 0, zone)
		calls := 0
		seen := map[string]int{}
		var bad []string
		tt := calcNewTester(t, 700, func() {
			CalendarPickerView(day,
				CalendarToday(today),
				CalendarMinDate(minD),
				CalendarMaxDate(maxD),
				CalendarShouldDisableDate(caldDisabledSet("2026-12-12")),
				CalendarRenderDate(func(d time.Time) ui.Element { return ui.Text(fmt.Sprintf("D%02d", d.Day())) }),
				CalendarRenderTop(func(d time.Time) ui.Element {
					calls++
					seen[d.Format("2006-01-02")]++
					if d.Hour() != 0 || d.Minute() != 0 || d.Second() != 0 || d.Nanosecond() != 0 || d.Location() != zone {
						bad = append(bad, fmt.Sprintf("%v", d))
					}
					switch d.Day() {
					case 14:
						return ui.Element{}
					case 12:
						return ui.Text("休十二")
					default:
						return ui.Text(fmt.Sprintf("顶%02d", d.Day()))
					}
				}),
			)
		})
		if len(bad) != 0 {
			t.Fatalf("RenderTop 应收到 00:00 无纳秒并保留网格 Location 的日期：%v", bad[:min(3, len(bad))])
		}
		if calls != 31 || len(seen) != 31 {
			t.Fatalf("CalendarPickerView 单月 RenderTop 应调用 31 次：calls=%d unique=%d", calls, len(seen))
		}
		if tt.HasExactText(loc().CalendarToday) || tt.HasExactText("开始") || tt.HasExactText("结束") {
			t.Errorf("提供 RenderTop 后不应同时渲染默认 Today / 开始 / 结束 文案；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
		}
		if !tt.HasExactText("顶15") || !tt.HasExactText("D15") || !tt.HasExactText("休十二") {
			t.Errorf("RenderTop 自定义文本应显示，且默认日期数字仍在：texts=%q", tt.Texts()[:min(25, len(tt.Texts()))])
		}
		if tt.HasExactText("顶14") {
			t.Error("12-14 的 RenderTop 返回零值，不应渲染顶部节点")
		}

		cell14 := calendarExtCell(t, tt, "2026-12-14")
		cell15 := calendarExtCell(t, tt, "2026-12-15")
		r14, ok14 := tt.Find("D14")
		r15, ok15 := tt.Find("D15")
		if !ok14 || !ok15 {
			t.Fatalf("零值隐藏顶部后日期数字仍应显示：D14=%v D15=%v", ok14, ok15)
		}
		if !calendarExtWithin(r14, cell14.Bounds) || !calendarExtWithin(r15, cell15.Bounds) {
			t.Errorf("日期数字应位于各自日期格内：D14=%+v cell14=%+v D15=%+v cell15=%+v", r14, cell14.Bounds, r15, cell15.Bounds)
		}
		if r14.Center().Y >= r15.Center().Y-4 {
			t.Errorf("RenderTop 返回零值应隐藏顶部槽且不占高（D14 应比 D15 上移约 7 DIP）：D14=%+v D15=%+v", r14, r15)
		}
		top15, ok := tt.Find("顶15")
		if !ok || !calendarExtWithin(top15, cell15.Bounds) || top15.Y+top15.H > r15.Y+0.75 {
			t.Errorf("顶15 应位于 12-15 日期格内、日期数字上方：top=%+v date=%+v cell=%+v", top15, r15, cell15.Bounds)
		}

		// 状态色继承：选中白字、禁用 Light、普通 Weak；选中底保留。
		top10, _ := tt.Find("顶10")
		if caldColorCount(tt, top10, tok.TextLightSolid, 1) == 0 {
			t.Error("选中格顶部自定义文本应继承白字 TextLightSolid")
		}
		top12, _ := tt.Find("休十二")
		if caldColorCount(tt, top12, tok.Light, 2) == 0 {
			t.Error("禁用 / 今日格顶部自定义文本应继承 Light")
		}
		if caldColorCount(tt, top15, tok.Weak, 2) == 0 {
			t.Error("普通格顶部自定义文本应继承 Weak")
		}
		sel := calendarExtCell(t, tt, "2026-12-10")
		if caldColorCount(tt, sel.Bounds, tok.Primary, 3) == 0 {
			t.Error("RenderTop 不应改变选中格的主色底")
		}

		// 点击顶部自定义节点仍选日期，草稿 / 信号更新。
		if err := tt.Click("顶15"); err != nil {
			t.Fatalf("点击顶部自定义文本 顶15 失败: %v", err)
		}
		tt.Frame()
		if day.Get().Day() != 15 {
			t.Fatalf("点击顶部自定义节点应选中 12-15：day=%v", day.Get())
		}
		if !calendarExtCell(t, tt, "2026-12-15").Selected || calendarExtCell(t, tt, "2026-12-10").Selected {
			t.Error("点击顶部自定义节点应更新 Selected 到 12-15")
		}

		// 键盘导航仍有效：焦点 → Right → Enter 选中 16。
		if err := tt.Focus("2026-12-15"); err != nil {
			t.Fatalf("聚焦 12-15 失败: %v", err)
		}
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-16"); !ok || !info.Focused {
			t.Fatalf("Right 应聚焦 12-16：ok=%v info=%+v", ok, info)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if day.Get().Day() != 16 {
			t.Fatalf("Enter 应选中 12-16：day=%v", day.Get())
		}

		// 禁用格顶部文本仍不可点 / 不可聚焦，ARIA 保持 ISO + Disabled。
		if r, ok := tt.Find("休十二"); !ok {
			t.Fatal("禁用今日顶部自定义文本 休十二 应仍显示")
		} else {
			tt.ClickAt(r.Center())
			tt.Frame()
		}
		if day.Get().Day() != 16 {
			t.Fatalf("点击禁用格顶部自定义文本不应改值：day=%v", day.Get())
		}
		dis := calendarExtCell(t, tt, "2026-12-12")
		if !dis.Disabled || dis.Focusable {
			t.Errorf("禁用今日应仍 Disabled 不可聚焦：%+v", dis)
		}
		if err := tt.Focus("2026-12-12"); err == nil {
			t.Error("带 RenderTop 的禁用格仍不应可聚焦")
		}
	})

	t.Run("range default start end replaced and zero hides end", func(t *testing.T) {
		start := ui.NewSignal(calcDay(2026, time.December, 3))
		end := ui.NewSignal(calcDay(2026, time.December, 17))
		calls := 0
		var ranges [][2]time.Time
		tt := calcNewTester(t, 700, func() {
			CalendarPickerViewRange(start, end,
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarRenderDate(func(d time.Time) ui.Element { return ui.Text(fmt.Sprintf("D%02d", d.Day())) }),
				CalendarRenderTop(func(d time.Time) ui.Element {
					calls++
					switch d.Day() {
					case 17:
						return ui.Element{}
					case 3:
						return ui.Text("起点")
					case 10:
						return ui.Text("中点")
					default:
						return ui.Text(fmt.Sprintf("顶%02d", d.Day()))
					}
				}),
				CalendarOnRange(func(a, b time.Time) { ranges = append(ranges, [2]time.Time{a, b}) }),
			)
		})
		if calls != 31 {
			t.Fatalf("CalendarPickerViewRange RenderTop 应调用 31 次：%d", calls)
		}
		for _, def := range []string{loc().CalendarToday, loc().CalendarStart, loc().CalendarEnd, loc().CalendarStartAndEnd} {
			if def != "" && tt.HasExactText(def) {
				t.Errorf("提供 RenderTop 后不应显示默认顶部文案 %q", def)
			}
		}
		if !tt.HasExactText("起点") || !tt.HasExactText("中点") || !tt.HasExactText("顶16") || !tt.HasExactText("D17") {
			t.Errorf("区间自定义顶部文本与日期数字应显示；texts=%q", tt.Texts()[:min(25, len(tt.Texts()))])
		}
		if tt.HasExactText("顶17") {
			t.Error("区间结束日 12-17 的 RenderTop 返回零值，应隐藏顶部槽")
		}
		startTop, okS := tt.Find("起点")
		midTop, okM := tt.Find("中点")
		if !okS || !okM {
			t.Fatalf("起点 / 中点 顶部自定义文本应可定位：%v %v", okS, okM)
		}
		if caldColorCount(tt, startTop, tok.TextLightSolid, 1) == 0 || caldColorCount(tt, midTop, tok.TextLightSolid, 1) == 0 {
			t.Error("区间选中端点 / 中间日的顶部自定义文本应继承白字")
		}
		d16, _ := tt.Find("D16")
		d17, _ := tt.Find("D17")
		if d17.Center().Y >= d16.Center().Y-4 {
			t.Errorf("结束日隐藏顶部槽不应占高（D17 应比 D16 上移约 7 DIP）：D16=%+v D17=%+v", d16, d17)
		}
		if !calendarExtCell(t, tt, "2026-12-03").Selected || !calendarExtCell(t, tt, "2026-12-17").Selected {
			t.Error("区间两端 12-03 / 12-17 应保持 Selected")
		}
		if len(ranges) != 0 {
			t.Errorf("初始不应触发 OnRange：%v", ranges)
		}
	})
}

// TestUIUXCalendarRenderBottomPickerView 覆盖 CalendarRenderBottom：
//   - 非零节点位于日期数字下方 14 DIP 槽，默认顶部（今日 / 开始 / 结束）不变；
//   - 零值隐藏底部槽（不占高，日期下移约 7 DIP），默认顶部仍在；
//   - 折叠状态色（选中白 / 禁用 Light / 普通 Weak）、点击仍选日期 / 区间。
func TestUIUXCalendarRenderBottomPickerView(t *testing.T) {
	tok := Light()
	t.Run("single custom bottom, zero hide and click", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		calls := 0
		seen := map[string]int{}
		tt := calcNewTester(t, 700, func() {
			CalendarPickerView(day,
				CalendarToday(calcDay(2026, time.December, 12)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarShouldDisableDate(caldDisabledSet("2026-12-12")),
				CalendarRenderDate(func(d time.Time) ui.Element { return ui.Text(fmt.Sprintf("D%02d", d.Day())) }),
				CalendarRenderBottom(func(d time.Time) ui.Element {
					calls++
					seen[d.Format("2006-01-02")]++
					switch d.Day() {
					case 14:
						return ui.Element{}
					case 12:
						return ui.Text("休底")
					default:
						return ui.Text(fmt.Sprintf("底%02d", d.Day()))
					}
				}),
			)
		})
		if calls != 31 || len(seen) != 31 {
			t.Fatalf("CalendarPickerView 单月 RenderBottom 应调用 31 次：calls=%d unique=%d", calls, len(seen))
		}
		if !tt.HasExactText(loc().CalendarToday) {
			t.Errorf("只提供服务 RenderBottom 时默认顶部「今日」标签应保留；texts=%q", tt.Texts()[:min(25, len(tt.Texts()))])
		}
		if !tt.HasExactText("底15") || !tt.HasExactText("D15") || !tt.HasExactText("休底") {
			t.Errorf("RenderBottom 自定义文本应显示且默认日期数字仍在；texts=%q", tt.Texts()[:min(25, len(tt.Texts()))])
		}
		if tt.HasExactText("底14") {
			t.Error("12-14 RenderBottom 返回零值，不应渲染底部节点")
		}
		cell14 := calendarExtCell(t, tt, "2026-12-14")
		cell15 := calendarExtCell(t, tt, "2026-12-15")
		d14, _ := tt.Find("D14")
		d15, _ := tt.Find("D15")
		if !calendarExtWithin(d14, cell14.Bounds) || !calendarExtWithin(d15, cell15.Bounds) {
			t.Errorf("日期数字应位于各自日期格内：D14=%+v D15=%+v", d14, d15)
		}
		if d14.Center().Y <= d15.Center().Y+4 {
			t.Errorf("RenderBottom 返回零值应隐藏底部槽不占高（D14 应比 D15 下移约 7 DIP）：D14=%+v D15=%+v", d14, d15)
		}
		bot15, ok := tt.Find("底15")
		if !ok || !calendarExtWithin(bot15, cell15.Bounds) || bot15.Y < d15.Y+d15.H-0.75 {
			t.Errorf("底15 应位于 12-15 日期格内、日期数字下方：bottom=%+v date=%+v cell=%+v", bot15, d15, cell15.Bounds)
		}

		// 状态色继承：选中白字、禁用 Light、普通 Weak。
		bot10, _ := tt.Find("底10")
		if caldColorCount(tt, bot10, tok.TextLightSolid, 1) == 0 {
			t.Error("选中格底部自定义文本应继承白字 TextLightSolid")
		}
		bot12, _ := tt.Find("休底")
		if caldColorCount(tt, bot12, tok.Light, 2) == 0 {
			t.Error("禁用格底部自定义文本应继承 Light")
		}
		if caldColorCount(tt, bot15, tok.Weak, 2) == 0 {
			t.Error("普通格底部自定义文本应继承 Weak")
		}
		if caldColorCount(tt, calendarExtCell(t, tt, "2026-12-10").Bounds, tok.Primary, 3) == 0 {
			t.Error("RenderBottom 不应改变选中格主色底")
		}

		// 点击底部自定义节点仍选日期。
		if err := tt.Click("底15"); err != nil {
			t.Fatalf("点击底部自定义文本 底15 失败: %v", err)
		}
		tt.Frame()
		if day.Get().Day() != 15 || !calendarExtCell(t, tt, "2026-12-15").Selected {
			t.Errorf("点击底部自定义节点应选中 12-15：day=%v", day.Get())
		}
	})

	t.Run("range keeps default top and custom bottom clickable", func(t *testing.T) {
		start := ui.NewSignal(calcDay(2026, time.December, 3))
		end := ui.NewSignal(calcDay(2026, time.December, 17))
		var ranges [][2]time.Time
		tt := calcNewTester(t, 700, func() {
			CalendarPickerViewRange(start, end,
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarRenderDate(func(d time.Time) ui.Element { return ui.Text(fmt.Sprintf("D%02d", d.Day())) }),
				CalendarRenderBottom(func(d time.Time) ui.Element {
					if d.Day() == 20 {
						return ui.Element{}
					}
					return ui.Text(fmt.Sprintf("底%02d", d.Day()))
				}),
				CalendarOnRange(func(a, b time.Time) { ranges = append(ranges, [2]time.Time{a, b}) }),
			)
		})
		if !tt.HasExactText(loc().CalendarStart) || !tt.HasExactText(loc().CalendarEnd) {
			t.Errorf("只提供 RenderBottom 时区间默认开始 / 结束顶部标签应保留；texts=%q", tt.Texts()[:min(25, len(tt.Texts()))])
		}
		if !tt.HasExactText("底03") || !tt.HasExactText("底17") {
			t.Error("区间端点底部自定义文本应显示")
		}
		if tt.HasExactText("底20") {
			t.Error("12-20 RenderBottom 返回零值不应显示底部节点")
		}
		if err := tt.Click("底15"); err != nil {
			t.Fatalf("点击区间底部自定义文本 底15 失败: %v", err)
		}
		tt.Frame()
		if start.Get().Day() != 15 || end.Get().Day() != 15 || len(ranges) != 0 {
			t.Fatalf("点击 底15 应开启新一轮 [15,15] 且未回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		if err := tt.Click("底16"); err != nil {
			t.Fatalf("点击区间底部自定义文本 底16 失败: %v", err)
		}
		tt.Frame()
		if start.Get().Day() != 15 || end.Get().Day() != 16 || len(ranges) != 1 {
			t.Fatalf("点击 底16 应完成 [15,16] 并回调一次：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
	})
}

// TestUIUXCalendarRenderSlotsNarrowAndClip 覆盖 320 宽窄窗与高内容裁剪：
//   - 顶部 / 底部自定义短文本都在各自日期格内，且 top < 日期数字 < bottom 不重叠；
//   - 高 30 DIP 的自定义节点被固定 14 DIP 槽裁剪，不盖日期行、不溢出到下一行；
//   - 日期格 55 DIP 行高 / 日期位置与默认 PickerView 一致。
func TestUIUXCalendarRenderSlotsNarrowAndClip(t *testing.T) {
	tok := Light()
	t.Run("320 width top date bottom separated inside cells", func(t *testing.T) {
		topCalls, bottomCalls := 0, 0
		build := func() {
			CalendarPickerView(calcSig(2026, time.December, 10),
				CalendarToday(calcDay(2026, time.December, 12)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarRenderDate(func(d time.Time) ui.Element { return ui.Text(fmt.Sprintf("D%02d", d.Day())) }),
				CalendarRenderTop(func(d time.Time) ui.Element {
					topCalls++
					return ui.Text(fmt.Sprintf("顶%02d", d.Day()))
				}),
				CalendarRenderBottom(func(d time.Time) ui.Element {
					bottomCalls++
					return ui.Text(fmt.Sprintf("底%02d", d.Day()))
				}),
			)
		}
		tt := calSlotNewTester(t, 320, 700, build)
		if topCalls != 31 || bottomCalls != 31 {
			t.Fatalf("320 宽单月 top / bottom 应各调用 31 次：%d / %d", topCalls, bottomCalls)
		}
		for _, day := range []int{1, 10, 15, 31} {
			iso := fmt.Sprintf("2026-12-%02d", day)
			cell := calendarExtCell(t, tt, iso)
			if cell.Bounds.X < -0.75 || cell.Bounds.X+cell.Bounds.W > 320.75 {
				t.Errorf("%s 在 320 宽下越界：%+v", iso, cell.Bounds)
			}
			if !calendarExtClose(cell.Bounds.H, calendarPickerCellDIP) {
				t.Errorf("%s 日期格高应仍为 %.0f：%+v", iso, calendarPickerCellDIP, cell.Bounds)
			}
			topRect, okT := tt.Find(fmt.Sprintf("顶%02d", day))
			dateRect, okD := tt.Find(fmt.Sprintf("D%02d", day))
			botRect, okB := tt.Find(fmt.Sprintf("底%02d", day))
			if !okT || !okD || !okB {
				t.Fatalf("%s 顶 / 日期 / 底三个文本都应可定位：%v %v %v", iso, okT, okD, okB)
			}
			if !calendarExtWithin(topRect, cell.Bounds) || !calendarExtWithin(dateRect, cell.Bounds) || !calendarExtWithin(botRect, cell.Bounds) {
				t.Errorf("%s 顶 / 日期 / 底应位于日期格内：top=%+v date=%+v bottom=%+v cell=%+v", iso, topRect, dateRect, botRect, cell.Bounds)
			}
			if !(topRect.Center().Y < dateRect.Center().Y && dateRect.Center().Y < botRect.Center().Y) {
				t.Errorf("%s 垂直顺序应为 top < date < bottom：top=%+v date=%+v bottom=%+v", iso, topRect, dateRect, botRect)
			}
			if topRect.Y+topRect.H > dateRect.Y+0.75 || dateRect.Y+dateRect.H > botRect.Y+0.75 {
				t.Errorf("%s 顶部 / 底部槽与日期数字不应重叠：top=%+v date=%+v bottom=%+v", iso, topRect, dateRect, botRect)
			}
		}
	})

	t.Run("tall custom slots clipped inside 14 DIP and rows fixed", func(t *testing.T) {
		makeBuild := func(withSlots bool) func() {
			return func() {
				opts := []CalendarOption{
					CalendarToday(calcDay(2026, time.December, 12)),
					CalendarMinDate(calcDay(2026, time.December, 1)),
					CalendarMaxDate(calcDay(2026, time.December, 31)),
					CalendarRenderDate(func(d time.Time) ui.Element { return ui.Text(fmt.Sprintf("D%02d", d.Day())) }),
				}
				if withSlots {
					opts = append(opts,
						CalendarRenderTop(func(time.Time) ui.Element {
							return ui.Box().Style(s.Width(s.Fill), s.Height(30), s.Background(tok.Danger))
						}),
						CalendarRenderBottom(func(time.Time) ui.Element {
							return ui.Box().Style(s.Width(s.Fill), s.Height(30), s.Background(tok.Success))
						}),
					)
				}
				CalendarPickerView(calcSig(2026, time.December, 10), opts...)
			}
		}
		def := calSlotNewTester(t, 320, 700, makeBuild(false))
		tall := calSlotNewTester(t, 320, 700, makeBuild(true))
		defCell := calendarExtCell(t, def, "2026-12-10")
		tallCell := calendarExtCell(t, tall, "2026-12-10")
		if !calSlotRectClose(defCell.Bounds, tallCell.Bounds) {
			t.Errorf("高内容不应改变日期格 55 DIP 外框：default=%+v tall=%+v", defCell.Bounds, tallCell.Bounds)
		}
		defD10, _ := def.Find("D10")
		tallD10, _ := tall.Find("D10")
		if !calSlotRectClose(defD10, tallD10) {
			t.Errorf("高内容被裁剪后日期数字位置应仍与默认一致：default=%+v tall=%+v", defD10, tallD10)
		}
		nextCell := calendarExtCell(t, tall, "2026-12-17")
		defNext := calendarExtCell(t, def, "2026-12-17")
		if !calendarExtClose(nextCell.Bounds.Y-defCell.Bounds.Y, defNext.Bounds.Y-defCell.Bounds.Y) ||
			!calendarExtClose(nextCell.Bounds.Y-defCell.Bounds.Y, 59) {
			t.Errorf("行高 / 行距应保持 55+4：def dy=%v tall dy=%v", defNext.Bounds.Y-defCell.Bounds.Y, nextCell.Bounds.Y-tallCell.Bounds.Y)
		}
		if caldColorCount(tall, tallCell.Bounds, tok.Danger, 2) == 0 {
			t.Error("顶部自定义高内容应在格内可见（被裁剪到 14 DIP 槽）")
		}
		if caldColorCount(tall, tallCell.Bounds, tok.Success, 2) == 0 {
			t.Error("底部自定义高内容应在格内可见（被裁剪到 14 DIP 槽）")
		}
		// 日期数字行不应被高内容覆盖，也不应溢出格底 / 进入下一行间隙
		// （去掉行上下各 1 DIP 的边界采样，避免把相邻槽的抗锯齿边缘算进去）。
		dateBand := ui.Rect{X: tallCell.Bounds.X, Y: tallD10.Y + 1, W: tallCell.Bounds.W, H: tallD10.H - 2}
		if n := caldColorCount(tall, dateBand, tok.Danger, 2); n != 0 {
			t.Errorf("顶部高内容不应溢出 14 DIP 槽盖住日期数字行，Danger 像素=%d", n)
		}
		if n := caldColorCount(tall, dateBand, tok.Success, 2); n != 0 {
			t.Errorf("底部高内容不应溢出 14 DIP 槽盖住日期数字行，Success 像素=%d", n)
		}
		below := ui.Rect{X: tallCell.Bounds.X, Y: tallCell.Bounds.Y + tallCell.Bounds.H, W: tallCell.Bounds.W, H: 3}
		if n := caldColorCount(tall, below, tok.Danger, 2); n != 0 {
			t.Errorf("顶部高内容不应溢出到日期格下方，Danger 像素=%d", n)
		}
		if n := caldColorCount(tall, below, tok.Success, 2); n != 0 {
			t.Errorf("底部高内容不应溢出到日期格下方，Success 像素=%d", n)
		}
	})
}

// TestUIUXCalendarRenderSlotsPickerEntries 覆盖两个弹层入口
// CalendarPicker / CalendarPickerRange：RenderTop + RenderBottom + RenderDate
// 组合、逐格零值隐藏、确认按钮自定义文案、草稿不改外部值、确认后写回回调关闭。
func TestUIUXCalendarRenderSlotsPickerEntries(t *testing.T) {
	t.Run("CalendarPicker single", func(t *testing.T) {
		open := ui.NewSignal(true)
		day := calcSig(2026, time.December, 10)
		var chosen []time.Time
		topCalls, bottomCalls, dateCalls := 0, 0, 0
		tt := calcPopupTester(t, 760, func() {
			CalendarPicker(open, day,
				CalendarTitle("选择日期"),
				CalendarToday(calcDay(2026, time.December, 12)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarShouldDisableDate(caldDisabledSet("2026-12-12")),
				CalendarRenderDate(func(d time.Time) ui.Element {
					dateCalls++
					return ui.Text(fmt.Sprintf("D%02d", d.Day()))
				}),
				CalendarRenderTop(func(d time.Time) ui.Element {
					topCalls++
					if d.Day() == 14 {
						return ui.Element{}
					}
					return ui.Text(fmt.Sprintf("顶%02d", d.Day()))
				}),
				CalendarRenderBottom(func(d time.Time) ui.Element {
					bottomCalls++
					if d.Day() == 14 {
						return ui.Element{}
					}
					return ui.Text(fmt.Sprintf("底%02d", d.Day()))
				}),
				CalendarConfirmText("确定啦"),
				CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
			)
		})
		if topCalls != 31 || bottomCalls != 31 || dateCalls != 31 {
			t.Fatalf("CalendarPicker 单月三个回调应各调用 31 次：top=%d bottom=%d date=%d", topCalls, bottomCalls, dateCalls)
		}
		if !tt.HasExactText("D15") || !tt.HasExactText("顶15") || !tt.HasExactText("底15") {
			t.Errorf("CalendarPicker 应组合显示 RenderDate + RenderTop + RenderBottom")
		}
		if tt.HasExactText("顶14") || tt.HasExactText("底14") {
			t.Error("CalendarPicker 12-14 顶 / 底零值应隐藏")
		}
		if !tt.HasExactText("D14") {
			t.Error("CalendarPicker 顶 / 底隐藏不应隐藏 RenderDate 日期数字 D14")
		}
		conf := calSlotRoleButton(t, tt, "确定啦")
		if conf.Disabled {
			t.Error("普通 CalendarPicker 的确认按钮不应禁用")
		}
		if err := tt.Click("顶15"); err != nil {
			t.Fatalf("点击 CalendarPicker 草稿 顶15 失败: %v", err)
		}
		tt.Frame()
		if day.Get().Day() != 10 || len(chosen) != 0 || !open.Get() {
			t.Fatalf("草稿点击不应写回 / 回调 / 关闭：day=%v chosen=%v open=%v", day.Get(), chosen, open.Get())
		}
		if !calendarExtCell(t, tt, "2026-12-15").Selected {
			t.Error("草稿 12-15 应显示 Selected")
		}
		conf = calSlotRoleButton(t, tt, "确定啦")
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if day.Get().Day() != 15 || len(chosen) != 1 || chosen[0].Day() != 15 || open.Get() {
			t.Fatalf("确认后应写回 12-15 / 回调一次 / 关闭：day=%v chosen=%v open=%v", day.Get(), chosen, open.Get())
		}
	})

	t.Run("CalendarPickerRange", func(t *testing.T) {
		open := ui.NewSignal(true)
		start := calcSig(2026, time.December, 3)
		end := calcSig(2026, time.December, 17)
		var ranges [][2]time.Time
		topCalls, bottomCalls, dateCalls := 0, 0, 0
		tt := calcPopupTester(t, 760, func() {
			CalendarPickerRange(open, start, end,
				CalendarTitle("选择日期"),
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarRenderDate(func(d time.Time) ui.Element {
					dateCalls++
					return ui.Text(fmt.Sprintf("R%02d", d.Day()))
				}),
				CalendarRenderTop(func(d time.Time) ui.Element {
					topCalls++
					if d.Day() == 14 {
						return ui.Element{}
					}
					return ui.Text(fmt.Sprintf("起%02d", d.Day()))
				}),
				CalendarRenderBottom(func(d time.Time) ui.Element {
					bottomCalls++
					if d.Day() == 20 {
						return ui.Element{}
					}
					return ui.Text(fmt.Sprintf("终%02d", d.Day()))
				}),
				CalendarConfirmText("完成选期"),
				CalendarOnRange(func(a, b time.Time) { ranges = append(ranges, [2]time.Time{a, b}) }),
			)
		})
		if topCalls != 31 || bottomCalls != 31 || dateCalls != 31 {
			t.Fatalf("CalendarPickerRange 单月三个回调应各调用 31 次：top=%d bottom=%d date=%d", topCalls, bottomCalls, dateCalls)
		}
		for _, def := range []string{loc().CalendarStart, loc().CalendarEnd, loc().CalendarStartAndEnd} {
			if def != "" && tt.HasExactText(def) {
				t.Errorf("自定义 RenderTop 后 CalendarPickerRange 不应显示默认顶部文案 %q", def)
			}
		}
		if !tt.HasExactText("起03") || !tt.HasExactText("起17") || !tt.HasExactText("R03") || !tt.HasExactText("R17") || !tt.HasExactText("终03") || !tt.HasExactText("终17") {
			t.Errorf("CalendarPickerRange 组合槽 / 日期内容应显示；texts=%q", tt.Texts()[:min(25, len(tt.Texts()))])
		}
		if tt.HasExactText("起14") || tt.HasExactText("终20") {
			t.Error("CalendarPickerRange 逐格零值槽应隐藏")
		}
		if err := tt.Click("R20"); err != nil {
			t.Fatalf("点击草稿 R20 失败: %v", err)
		}
		tt.Frame()
		if err := tt.Click("R24"); err != nil {
			t.Fatalf("点击草稿 R24 失败: %v", err)
		}
		tt.Frame()
		if start.Get().Day() != 3 || end.Get().Day() != 17 || len(ranges) != 0 || !open.Get() {
			t.Fatalf("草稿 [20,24] 不应写回 / 回调 / 关闭：start=%v end=%v ranges=%v open=%v", start.Get(), end.Get(), ranges, open.Get())
		}
		conf := calSlotRoleButton(t, tt, "完成选期")
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if start.Get().Day() != 20 || end.Get().Day() != 24 || len(ranges) != 1 || open.Get() {
			t.Fatalf("确认后应写回 [20,24] / 回调一次 / 关闭：start=%v end=%v ranges=%v open=%v", start.Get(), end.Get(), ranges, open.Get())
		}
	})
}

// TestUIUXCalendarConfirmTextOverride 覆盖 CalendarPicker 非谓词分支：
// 自定义确认文案替换旧 Locale 文案，按钮角色 / 全宽布局 / 主色不变，点击仍
// 写回、回调一次并关闭；标题不变。
func TestUIUXCalendarConfirmTextOverride(t *testing.T) {
	tok := Light()
	baseOpts := []CalendarOption{
		CalendarTitle("选择日期"),
		CalendarToday(calcDay(2026, time.December, 10)),
		CalendarMinDate(calcDay(2026, time.December, 1)),
		CalendarMaxDate(calcDay(2026, time.December, 31)),
	}
	def := calcPopupTester(t, 760, func() {
		CalendarPicker(ui.NewSignal(true), calcSig(2026, time.December, 10), baseOpts...)
	})
	defConf := caldConfirm(t, def)

	open := ui.NewSignal(true)
	day := calcSig(2026, time.December, 10)
	var chosen []time.Time
	opts := append(append([]CalendarOption{}, baseOpts...),
		CalendarConfirmText("确定了"),
		CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
	)
	tt := calcPopupTester(t, 760, func() { CalendarPicker(open, day, opts...) })
	conf, ok := tt.AccessByRole(ui.RoleButton, "确定了")
	if !ok {
		t.Fatalf("未找到自定义确认按钮 确定了；AccessAll=%+v", tt.AccessAll())
	}
	if conf.Disabled || !conf.Focusable {
		t.Fatalf("普通 CalendarPicker 自定义确认按钮应可用可聚焦：%+v", conf)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, loc().CalendarConfirm); ok {
		t.Errorf("设置 CalendarConfirmText 后不应仍存在旧文案按钮 %q", loc().CalendarConfirm)
	}
	if tt.HasExactText(loc().CalendarConfirm) {
		t.Errorf("设置 CalendarConfirmText 后不应仍显示旧文案 %q", loc().CalendarConfirm)
	}
	if !calSlotRectClose(conf.Bounds, defConf.Bounds) {
		t.Errorf("自定义确认按钮应保持全宽 / 位置 / 尺寸不变：custom=%+v default=%+v", conf.Bounds, defConf.Bounds)
	}
	if conf.Bounds.W < 300 {
		t.Errorf("确认按钮应保持全宽（390 宽弹层内 >300）：%+v", conf.Bounds)
	}
	if caldColorCount(tt, conf.Bounds, tok.Primary, 3) == 0 {
		t.Error("自定义确认按钮应保持主色底")
	}
	if !tt.HasExactText("选择日期") {
		t.Error("CalendarConfirmText 不应改变 CalendarTitle")
	}
	tt.ClickAt(conf.Bounds.Center())
	tt.Frame()
	if day.Get().Day() != 10 || len(chosen) != 1 || chosen[0].Day() != 10 || open.Get() {
		t.Fatalf("自定义确认按钮应写回当前值 / 回调一次 / 关闭：day=%v chosen=%v open=%v", day.Get(), chosen, open.Get())
	}
}

// TestUIUXCalendarConfirmTextEmptyAndLocaleFallback 覆盖优先级：
// 未传 / 空串回退当前 Locale.CalendarConfirm；当前 Locale 该值为空时再回退
// DefaultLocale().CalendarConfirm；显式非空文案永远优先。
func TestUIUXCalendarConfirmTextEmptyAndLocaleFallback(t *testing.T) {
	oldLocale := CurrentLocale()
	t.Cleanup(func() { SetLocale(oldLocale) })

	makeBuild := func(extra ...CalendarOption) func() {
		return func() {
			open := ui.NewSignal(true)
			day := calcSig(2026, time.December, 10)
			opts := []CalendarOption{
				CalendarTitle("选择日期"),
				CalendarToday(calcDay(2026, time.December, 12)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
			}
			opts = append(opts, extra...)
			CalendarPicker(open, day, opts...)
		}
	}

	t.Run("default and explicit empty identical", func(t *testing.T) {
		SetLocale(DefaultLocale())
		def := calcPopupTester(t, 760, makeBuild())
		empty := calcPopupTester(t, 760, makeBuild(CalendarConfirmText("")))
		caldSameImage(t, "ConfirmText 空串回退当前默认 Locale", empty, def)
		caldConfirm(t, empty)
	})

	t.Run("custom locale value used when absent or empty", func(t *testing.T) {
		l := DefaultLocale()
		l.CalendarConfirm = "自定义确认"
		SetLocale(l)
		def := calcPopupTester(t, 760, makeBuild())
		empty := calcPopupTester(t, 760, makeBuild(CalendarConfirmText("")))
		override := calcPopupTester(t, 760, makeBuild(CalendarConfirmText("显式覆盖")))
		calSlotRoleButton(t, def, "自定义确认")
		calSlotRoleButton(t, empty, "自定义确认")
		calSlotRoleButton(t, override, "显式覆盖")
		if empty.HasExactText("显式覆盖") || def.HasExactText("显式覆盖") {
			t.Error("未传 / 空串 ConfirmText 不应显示其它覆盖文案")
		}
	})

	t.Run("empty locale falls back to default locale confirm", func(t *testing.T) {
		l := DefaultLocale()
		l.CalendarConfirm = ""
		SetLocale(l)
		want := DefaultLocale().CalendarConfirm
		if want == "" {
			t.Fatal("DefaultLocale().CalendarConfirm 不应为空")
		}
		def := calcPopupTester(t, 760, makeBuild())
		empty := calcPopupTester(t, 760, makeBuild(CalendarConfirmText("")))
		calSlotRoleButton(t, def, want)
		calSlotRoleButton(t, empty, want)
	})
}

// TestUIUXCalendarConfirmTextDisabledValidation 覆盖 CalendarShouldDisableDate
// 分支（Dynamic 页脚）：自定义确认文案同时用于禁用 / 可用两态；草稿端点禁用时
// 按钮 Disabled 不写回 / 不回调 / 不关闭，改选可选日期后恢复；单日与区间均覆盖。
func TestUIUXCalendarConfirmTextDisabledValidation(t *testing.T) {
	t.Run("single invalid then valid", func(t *testing.T) {
		open := ui.NewSignal(true)
		day := calcSig(2026, time.December, 12) // 初始草稿为禁用日
		var chosen []time.Time
		tt := calcPopupTester(t, 760, func() {
			CalendarPicker(open, day,
				CalendarTitle("选择日期"),
				CalendarToday(calcDay(2026, time.December, 12)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarShouldDisableDate(caldDisabledSet("2026-12-12")),
				CalendarRenderDate(func(d time.Time) ui.Element { return ui.Text(fmt.Sprintf("D%02d", d.Day())) }),
				CalendarConfirmText("确定啦"),
				CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
			)
		})
		conf := calSlotRoleButton(t, tt, "确定啦")
		if !conf.Disabled || conf.Focusable {
			t.Fatalf("初始草稿端点禁用时自定义确认按钮应 Disabled 不可聚焦：%+v", conf)
		}
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if !open.Get() || day.Get().Day() != 12 || len(chosen) != 0 {
			t.Fatalf("Disabled 自定义确认按钮不应写回 / 回调 / 关闭：open=%v day=%v chosen=%v", open.Get(), day.Get(), chosen)
		}
		if err := tt.Click("D15"); err != nil {
			t.Fatalf("点击可选日期 D15 失败: %v", err)
		}
		tt.Frame()
		conf = calSlotRoleButton(t, tt, "确定啦")
		if conf.Disabled || !conf.Focusable {
			t.Fatalf("改选可选 12-15 后自定义确认按钮应恢复可用：%+v", conf)
		}
		if day.Get().Day() != 12 || len(chosen) != 0 {
			t.Fatalf("改选草稿不应提前写回 / 回调：day=%v chosen=%v", day.Get(), chosen)
		}
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if open.Get() || day.Get().Day() != 15 || len(chosen) != 1 || chosen[0].Day() != 15 {
			t.Fatalf("恢复可用后确认应写回 12-15 / 回调一次 / 关闭：open=%v day=%v chosen=%v", open.Get(), day.Get(), chosen)
		}
	})

	t.Run("range invalid then valid", func(t *testing.T) {
		open := ui.NewSignal(true)
		start := calcSig(2026, time.December, 12) // 初始起点禁用
		end := calcSig(2026, time.December, 17)
		var ranges [][2]time.Time
		tt := calcPopupTester(t, 760, func() {
			CalendarPickerRange(open, start, end,
				CalendarTitle("选择日期"),
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarShouldDisableDate(caldDisabledSet("2026-12-12")),
				CalendarRenderDate(func(d time.Time) ui.Element { return ui.Text(fmt.Sprintf("R%02d", d.Day())) }),
				CalendarConfirmText("选好了"),
				CalendarOnRange(func(a, b time.Time) { ranges = append(ranges, [2]time.Time{a, b}) }),
			)
		})
		conf := calSlotRoleButton(t, tt, "选好了")
		if !conf.Disabled || conf.Focusable {
			t.Fatalf("初始区间端点禁用时自定义确认按钮应 Disabled 不可聚焦：%+v", conf)
		}
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if !open.Get() || start.Get().Day() != 12 || end.Get().Day() != 17 || len(ranges) != 0 {
			t.Fatalf("Disabled 自定义确认按钮不应写回 / 回调 / 关闭：open=%v start=%v end=%v ranges=%v", open.Get(), start.Get(), end.Get(), ranges)
		}
		if err := tt.Click("R20"); err != nil {
			t.Fatalf("点击草稿 R20 失败: %v", err)
		}
		tt.Frame()
		if err := tt.Click("R24"); err != nil {
			t.Fatalf("点击草稿 R24 失败: %v", err)
		}
		tt.Frame()
		conf = calSlotRoleButton(t, tt, "选好了")
		if conf.Disabled || !conf.Focusable {
			t.Fatalf("改选合法端点后自定义确认按钮应恢复可用：%+v", conf)
		}
		if start.Get().Day() != 12 || end.Get().Day() != 17 || len(ranges) != 0 {
			t.Fatalf("改选合法草稿不应提前写回 / 回调：start=%v end=%v ranges=%v", start.Get(), end.Get(), ranges)
		}
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if open.Get() || start.Get().Day() != 20 || end.Get().Day() != 24 || len(ranges) != 1 {
			t.Fatalf("恢复可用后确认应写回 [20,24] / 回调一次 / 关闭：open=%v start=%v end=%v ranges=%v", open.Get(), start.Get(), end.Get(), ranges)
		}
		if ranges[0][0].Day() != 20 || ranges[0][1].Day() != 24 {
			t.Errorf("OnRange 参数应为 12-20,12-24，got %v,%v", ranges[0][0], ranges[0][1])
		}
	})
}

// TestUIUXCalendarSlotsIgnoredByNonPicker 覆盖不适用入口：
//   - Calendar / CalendarRange 忽略 CalendarRenderTop / CalendarRenderBottom /
//     CalendarConfirmText（回调不调用、无新节点、整图不变；无确认按钮）；
//   - CalendarPickerView / CalendarPickerViewRange 无确认按钮，忽略
//     CalendarConfirmText（整图不变，不出现按钮 / 文案）。
func TestUIUXCalendarSlotsIgnoredByNonPicker(t *testing.T) {
	for _, entry := range []string{"Calendar", "CalendarRange"} {
		t.Run(entry, func(t *testing.T) {
			var topCalls, bottomCalls int
			def := calcEntryTester(t, entry)
			got := calcEntryTester(t, entry,
				CalendarRenderTop(func(d time.Time) ui.Element {
					topCalls++
					return ui.Text("不应出现顶")
				}),
				CalendarRenderBottom(func(d time.Time) ui.Element {
					bottomCalls++
					return ui.Text("不应出现底")
				}),
				CalendarConfirmText("无确认"),
			)
			caldSameImage(t, entry+" 忽略 RenderTop / RenderBottom / ConfirmText", got, def)
			if topCalls != 0 || bottomCalls != 0 {
				t.Errorf("%s 不应调用 RenderTop / RenderBottom：top=%d bottom=%d", entry, topCalls, bottomCalls)
			}
			if got.HasExactText("不应出现顶") || got.HasExactText("不应出现底") || got.HasExactText("无确认") {
				t.Errorf("%s 不应渲染不适用槽文案；texts=%q", entry, got.Texts()[:min(20, len(got.Texts()))])
			}
			if _, ok := got.AccessByRole(ui.RoleButton, "无确认"); ok {
				t.Errorf("%s 不应出现确认按钮", entry)
			}
		})
	}
	for _, entry := range []string{"CalendarPickerView", "CalendarPickerViewRange"} {
		t.Run(entry, func(t *testing.T) {
			def := calcEntryTester(t, entry)
			got := calcEntryTester(t, entry, CalendarConfirmText("无确认"))
			caldSameImage(t, entry+" 忽略 ConfirmText（无确认按钮）", got, def)
			if got.HasExactText("无确认") {
				t.Errorf("%s 不应显示 ConfirmText 文案", entry)
			}
			if _, ok := got.AccessByRole(ui.RoleButton, "无确认"); ok {
				t.Errorf("%s 不应出现确认按钮", entry)
			}
		})
	}
}

// TestUIUXCalendarRenderDateTopBottomCombined 覆盖三个内容回调同时使用：
// 每格调用顺序为 RenderTop → RenderDate → RenderBottom（各一次），row 顺序为
// 顶 < 日期 < 底；RenderDate 零值回退默认日号、顶 / 底零值隐藏槽；点击 / 状态色
// 变化后重新构建仍保持自定义内容与选中语义。
func TestUIUXCalendarRenderDateTopBottomCombined(t *testing.T) {
	tok := Light()
	day := calcSig(2026, time.December, 10)
	events := map[string][]string{}
	var topCalls, dateCalls, bottomCalls int
	tt := calcNewTester(t, 700, func() {
		CalendarPickerView(day,
			CalendarToday(calcDay(2026, time.December, 12)),
			CalendarMinDate(calcDay(2026, time.December, 1)),
			CalendarMaxDate(calcDay(2026, time.December, 31)),
			CalendarRenderTop(func(d time.Time) ui.Element {
				topCalls++
				events[d.Format("2006-01-02")] = append(events[d.Format("2006-01-02")], "top")
				if d.Day() == 14 {
					return ui.Element{}
				}
				return ui.Text(fmt.Sprintf("顶%02d", d.Day()))
			}),
			CalendarRenderDate(func(d time.Time) ui.Element {
				dateCalls++
				events[d.Format("2006-01-02")] = append(events[d.Format("2006-01-02")], "date")
				if d.Day() == 14 {
					return ui.Element{}
				}
				return ui.Text(fmt.Sprintf("D%02d", d.Day()))
			}),
			CalendarRenderBottom(func(d time.Time) ui.Element {
				bottomCalls++
				events[d.Format("2006-01-02")] = append(events[d.Format("2006-01-02")], "bottom")
				if d.Day() == 14 {
					return ui.Element{}
				}
				return ui.Text(fmt.Sprintf("底%02d", d.Day()))
			}),
		)
	})
	if topCalls != 31 || dateCalls != 31 || bottomCalls != 31 || len(events) != 31 {
		t.Fatalf("三个回调应各调用 31 次且覆盖 31 天：top=%d date=%d bottom=%d unique=%d", topCalls, dateCalls, bottomCalls, len(events))
	}
	for iso, ev := range events {
		if len(ev) != 3 || ev[0] != "top" || ev[1] != "date" || ev[2] != "bottom" {
			t.Fatalf("日期 %s 的回调顺序应为 RenderTop → RenderDate → RenderBottom，got %v", iso, ev)
		}
	}
	// 12-14 三个回调都返回零值：默认日号 14 回退，顶 / 底不渲染。
	if !tt.HasExactText("14") || tt.HasExactText("顶14") || tt.HasExactText("D14") || tt.HasExactText("底14") {
		t.Errorf("12-14 顶 / 底零值应隐藏，RenderDate 零值应回退默认 14；texts=%q", tt.Texts()[:min(25, len(tt.Texts()))])
	}
	for _, txt := range []string{"顶15", "D15", "底15"} {
		if !tt.HasExactText(txt) {
			t.Errorf("12-15 组合内容 %q 应显示", txt)
		}
	}
	cell15 := calendarExtCell(t, tt, "2026-12-15")
	top15, _ := tt.Find("顶15")
	d15, _ := tt.Find("D15")
	bot15, _ := tt.Find("底15")
	if !calendarExtWithin(top15, cell15.Bounds) || !calendarExtWithin(d15, cell15.Bounds) || !calendarExtWithin(bot15, cell15.Bounds) {
		t.Errorf("顶 / 日期 / 底都应位于 12-15 日期格内：top=%+v date=%+v bottom=%+v cell=%+v", top15, d15, bot15, cell15.Bounds)
	}
	if !(top15.Center().Y < d15.Center().Y && d15.Center().Y < bot15.Center().Y) {
		t.Errorf("垂直顺序应为 top < date < bottom：top=%+v date=%+v bottom=%+v", top15, d15, bot15)
	}

	// 初始选中 12-10：顶 / 底继承白字；点击 D15 后重建，改为 12-15 白字。
	top10, _ := tt.Find("顶10")
	if caldColorCount(tt, top10, tok.TextLightSolid, 1) == 0 {
		t.Error("初始选中格顶部文本应继承白字")
	}
	if err := tt.Click("D15"); err != nil {
		t.Fatalf("点击组合中的 D15 失败: %v", err)
	}
	tt.Frame()
	if day.Get().Day() != 15 || !calendarExtCell(t, tt, "2026-12-15").Selected {
		t.Fatalf("点击 D15 应选中 12-15：day=%v", day.Get())
	}
	if topCalls <= 31 || dateCalls <= 31 || bottomCalls <= 31 {
		t.Errorf("选中状态变化后 Dynamic 重建应重新调用三个回调：top=%d date=%d bottom=%d", topCalls, dateCalls, bottomCalls)
	}
	top15After, ok := tt.Find("顶15")
	if !ok {
		t.Fatal("选中后 顶15 应仍显示")
	}
	if caldColorCount(tt, top15After, tok.TextLightSolid, 1) == 0 {
		t.Error("新选中格 12-15 的顶部文本应变为白字")
	}
	top10After, ok := tt.Find("顶10")
	if !ok {
		t.Fatal("选中后 顶10 应仍显示")
	}
	if caldColorCount(tt, top10After, tok.Weak, 2) == 0 {
		t.Error("旧选中格 12-10 的顶部文本应恢复 Weak")
	}
	// 点击顶部自定义节点 顶16 仍选日期格。
	if err := tt.Click("顶16"); err != nil {
		t.Fatalf("点击顶16失败: %v", err)
	}
	tt.Frame()
	if day.Get().Day() != 16 {
		t.Errorf("点击顶部自定义节点应选中 16：day=%v", day.Get())
	}
}
