package antmobile

import (
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// dpfcTime 返回测试用固定时刻（本地时区）；所有用例的年份都相对 time.Now()
// 推导，与 DatePicker / DatePickerView 内部的 now 基准保持一致。
func dpfcTime(y, month, day, hour, minute, second int) time.Time {
	return time.Date(y, time.Month(month), day, hour, minute, second, 0, time.Local)
}

// dpfcSet 外部写入 value 并推进三帧让所有 watcher / 回调落地。
func dpfcSet(tt *ui.Tester, sig *ui.Signal[time.Time], v time.Time) {
	sig.Set(v)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
}

// dpfcAssertNoMore 再推进若干帧，确认没有死循环 / 重复回调。
func dpfcAssertNoMore(t *testing.T, tt *ui.Tester, what string, check func()) {
	t.Helper()
	for i := 0; i < 6; i++ {
		tt.Frame()
	}
	check()
}

// dpfcOnlyYearsFilter 只保留指定年份的 Year 列候选，其它列全部保留。
func dpfcOnlyYearsFilter(years ...int) func(DatePickerPrecisionKind, int, time.Time) bool {
	return func(kind DatePickerPrecisionKind, v int, _ time.Time) bool {
		if kind != DatePickerPrecisionYear {
			return true
		}
		return slices.Contains(years, v)
	}
}

// TestUIUXDatePickerFilterYearWindowViewConsistency 锁定 Round 8 复查 F1 的
// View 侧修复：非严格模式 + filter 时，滚轮年份候选窗口与 effectiveFiltered
// 归一 / 写回 / 回调共用同一窗口，外部 Set 后 value、年滚轮、回调三者一致。
func TestUIUXDatePickerFilterYearWindowViewConsistency(t *testing.T) {
	withPickerDefaultLocale(t)
	base := time.Now().Year()
	big := base + 19 // 2045（超出默认 now±10）
	next := base + 1 // 2027
	mid := base + 14 // 2040
	filterOnlyBig := dpfcOnlyYearsFilter(big)

	t.Run("multi-round external set clamps and writes back once each", func(t *testing.T) {
		initial := dpfcTime(big, 3, 15, 9, 15, 30)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerFilter(filterOnlyBig),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{
			{strconv.Itoa(big)},
			dpRangeNums(1, 12),
			dpRangeNums(1, 31),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)
		if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
			t.Fatalf("大年份初值 + filter 挂载应保留原值且不回调：date=%v selects=%d changes=%v",
				date.Peek(), selects, changes)
		}

		want := dpfcTime(big, 3, 15, 9, 15, 30)
		for i, raw := range []time.Time{
			dpfcTime(next, 3, 15, 9, 15, 30),
			dpfcTime(mid, 3, 15, 9, 15, 30),
			dpfcTime(base, 3, 15, 9, 15, 30),
			dpfcTime(mid, 3, 15, 9, 15, 30),
		} {
			dpfcSet(tt, date, raw)
			if !date.Peek().Equal(want) || selects != i+1 || len(changes) != i+1 || !changes[i].Equal(want) {
				t.Fatalf("第 %d 轮外部 Set %v 应夹到唯一可选项 %v 并写回/回调一次：date=%v selects=%d changes=%v",
					i+1, raw, want, date.Peek(), selects, changes)
			}
			dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)
			wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{
				{strconv.Itoa(big)},
				dpRangeNums(1, 12),
				dpRangeNums(1, 31),
			})
			dpfcAssertNoMore(t, tt, "view multi-round", func() {
				if selects != i+1 || len(changes) != i+1 {
					t.Fatalf("第 %d 轮后空转帧不应重复回调：selects=%d changes=%v", i+1, selects, changes)
				}
			})
		}
	})

	t.Run("initial excluded clamps to first allowed in expanded window", func(t *testing.T) {
		lo, hi := base+13, base+16
		filter := dpfcOnlyYearsFilter(lo, lo+1, lo+2, hi)
		initial := dpfcTime(big, 3, 15, 9, 15, 30)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerFilter(filter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		// 初始值 2045 被排除；窗口 [base-10, 2045] 内允许候选为 lo..hi，当前值
		// 大于全部候选 -> 取末项 hi（2042-03-15 09:15:30），构建期静默写回。
		want := dpfcTime(hi, 3, 15, 9, 15, 30)
		if !date.Peek().Equal(want) || selects != 0 || len(changes) != 0 {
			t.Fatalf("被排除初值应静默夹到窗口末项 %v 且不回调：date=%v selects=%d changes=%v",
				want, date.Peek(), selects, changes)
		}
		wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{
			dpRangeNums(lo, hi),
			dpRangeNums(1, 12),
			dpRangeNums(1, 31),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(hi), 0, hi-lo, hi-lo)

		// 外部 Set 到 2027（小于全部允许候选）：按“>= 当前值首个候选，否则末项”
		// 夹到首项 lo，写回并回调一次；窗口仍围绕初始大年份 [base-10, 2045]。
		raw := dpfcTime(next, 3, 15, 9, 15, 30)
		dpfcSet(tt, date, raw)
		want = dpfcTime(lo, 3, 15, 9, 15, 30)
		if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("外部 Set 被排除应夹到窗口首项 %v 并写回/回调一次：date=%v selects=%d changes=%v",
				want, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(lo), 0, hi-lo, 0)
		dpfcAssertNoMore(t, tt, "initial clamp", func() {
			if selects != 1 || len(changes) != 1 {
				t.Fatalf("空转帧后不应重复回调：selects=%d changes=%v", selects, changes)
			}
		})

		// 外部 Set 到窗口中间候选：直接命中，写回不变并回调一次。
		raw = dpfcTime(hi, 3, 15, 9, 15, 30)
		dpfcSet(tt, date, raw)
		if !date.Peek().Equal(raw) || selects != 2 || len(changes) != 2 || !changes[1].Equal(raw) {
			t.Fatalf("外部写入窗口内候选 %v 应直接生效并回调一次：date=%v selects=%d changes=%v",
				raw, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(hi), 0, hi-lo, hi-lo)
	})

	t.Run("excluded current with no candidate in window leaves empty year column", func(t *testing.T) {
		initial := dpfcTime(base, 3, 15, 9, 15, 30)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerFilter(filterOnlyBig),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		// 默认窗口 [base-10, base+10] 内没有允许年份：年列为空（0 项），当前值
		// 保留原值且不回调；其它列保持全量候选。
		wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{
			{},
			dpRangeNums(1, 12),
			dpRangeNums(1, 31),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "", 0, 0, 0)
		if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
			t.Fatalf("窗口内无允许年份时初值应保留且不回调：date=%v selects=%d changes=%v",
				date.Peek(), selects, changes)
		}

		// 外部 Set 仍在同一窗口内且无允许年份：空列按保留值构造日期，写回原始
		// 外部值（Day 精度保留时分秒），按正常值变化回调一次。
		raw := dpfcTime(next, 3, 15, 9, 15, 30)
		dpfcSet(tt, date, raw)
		if !date.Peek().Equal(raw) || selects != 1 || len(changes) != 1 || !changes[0].Equal(raw) {
			t.Fatalf("空年列下外部写入应保留原值并回调一次：date=%v selects=%d changes=%v",
				date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, "", 0, 0, 0)
		dpfcAssertNoMore(t, tt, "empty year column", func() {
			if selects != 1 || len(changes) != 1 {
				t.Fatalf("空年列空转帧后不应重复回调：selects=%d changes=%v", selects, changes)
			}
		})
	})
}

// TestUIUXDatePickerFilterYearWindowPopupConsistency 锁定 Popup 侧修复：
// 外部 Set 后草稿/滚轮/确定写回与 OnConfirm 必须是同一个过滤后有效值；
// 初始/外部被排除时草稿夹取，确定不得写回未被过滤的原始值。
func TestUIUXDatePickerFilterYearWindowPopupConsistency(t *testing.T) {
	withPickerDefaultLocale(t)
	base := time.Now().Year()
	big := base + 19
	next := base + 1
	filterOnlyBig := dpfcOnlyYearsFilter(big)

	newPopup := func(t *testing.T, initial time.Time, filter func(DatePickerPrecisionKind, int, time.Time) bool, title string) (*ui.Tester, *ui.Signal[time.Time], *int, *int, *[]time.Time, *[]time.Time) {
		t.Helper()
		date := ui.NewSignal(initial)
		selects, confirms := 0, 0
		var confirmed []time.Time
		var changes []time.Time
		tt := prlNewTester(t, 600, func() {
			DatePicker(date,
				DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerTitle(title),
				DatePickerFilter(filter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnConfirm(func(v time.Time) { confirms++; confirmed = append(confirmed, v) }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		return tt, date, &selects, &confirms, &confirmed, &changes
	}

	t.Run("external set clamps draft and confirm matches wheel", func(t *testing.T) {
		initial := dpfcTime(big, 3, 15, 9, 15, 30)
		tt, date, selects, confirms, confirmed, changes := newPopup(t, initial, filterOnlyBig, "选择日期")
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)
		if !date.Peek().Equal(initial) || *selects != 0 || *confirms != 0 || len(*changes) != 0 {
			t.Fatalf("弹层大年份初值挂载应只进草稿、不写回不回调：date=%v selects=%d confirms=%d changes=%v",
				date.Peek(), *selects, *confirms, *changes)
		}

		raw := dpfcTime(next, 3, 15, 9, 15, 30)
		dpfcSet(tt, date, raw)
		// 弹层确认前不改外部 value；但草稿/年滚轮必须是过滤夹取后的 2045，而不是
		// 外部写入的 2027 或显示 2045 却草稿 2027。
		if !date.Peek().Equal(raw) {
			t.Fatalf("弹层外部 Set 确认前不应写回 value：date=%v raw=%v", date.Peek(), raw)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)
		if *selects != 0 || *confirms != 0 || len(*changes) != 0 {
			t.Fatalf("外部同步草稿（2045 未变）不应触发选择/确认/实时回调：selects=%d confirms=%d changes=%v",
				*selects, *confirms, *changes)
		}

		wqfClick(t, tt, loc().ConfirmPicker)
		want := dpfcTime(big, 3, 15, 9, 15, 30)
		if !date.Peek().Equal(want) || *selects != 1 || *confirms != 1 ||
			len(*confirmed) != 1 || !(*confirmed)[0].Equal(want) || len(*changes) != 0 {
			t.Fatalf("弹层确认应写回/回调滚轮显示的过滤有效值 %v：date=%v selects=%d confirms=%d confirmed=%v changes=%v",
				want, date.Peek(), *selects, *confirms, *confirmed, *changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)
		dpfcAssertNoMore(t, tt, "popup confirm", func() {
			if *selects != 1 || *confirms != 1 || len(*confirmed) != 1 {
				t.Fatalf("确认后空转帧不应重复回调：selects=%d confirms=%d confirmed=%v",
					*selects, *confirms, *confirmed)
			}
		})
	})

	t.Run("initial clamp only changes draft and confirm writes clamped", func(t *testing.T) {
		lo, hi := base+13, base+16
		filter := dpfcOnlyYearsFilter(lo, lo+1, lo+2, hi)
		initial := dpfcTime(big, 3, 15, 9, 15, 30)
		tt, date, selects, confirms, confirmed, changes := newPopup(t, initial, filter, "选择日期")
		want := dpfcTime(hi, 3, 15, 9, 15, 30)
		wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{
			dpRangeNums(lo, hi),
			dpRangeNums(1, 12),
			dpRangeNums(1, 31),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(hi), 0, hi-lo, hi-lo)
		if !date.Peek().Equal(initial) || *selects != 0 || *confirms != 0 || len(*changes) != 0 {
			t.Fatalf("弹层初值被排除应只进夹取草稿、不改 value 不回调：date=%v selects=%d confirms=%d changes=%v",
				date.Peek(), *selects, *confirms, *changes)
		}
		wqfClick(t, tt, loc().ConfirmPicker)
		if !date.Peek().Equal(want) || *selects != 1 || *confirms != 1 ||
			len(*confirmed) != 1 || !(*confirmed)[0].Equal(want) || len(*changes) != 0 {
			t.Fatalf("弹层确认应写回夹取草稿 %v 而不是原初值 %v：date=%v selects=%d confirms=%d confirmed=%v changes=%v",
				want, initial, date.Peek(), *selects, *confirms, *confirmed, *changes)
		}
	})

	t.Run("valid external set syncs draft without OnChange and confirm writes it", func(t *testing.T) {
		otherYear := base + 14
		filter := dpfcOnlyYearsFilter(big, otherYear)
		initial := dpfcTime(big, 3, 15, 9, 15, 30)
		tt, date, selects, confirms, confirmed, changes := newPopup(t, initial, filter, "选择日期")
		ext := dpfcTime(otherYear, 4, 20, 9, 15, 30)
		dpfcSet(tt, date, ext)
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(otherYear), 0, 1, 0)
		dpTimeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 11, 3)
		dpTimeAssertSlider(t, tt, loc().WheelDay, "20", 0, 29, 19)
		if !date.Peek().Equal(ext) || *selects != 0 || *confirms != 0 || len(*changes) != 0 {
			t.Fatalf("弹层外部写入有效年份应保留外部 value（仅同步草稿）且不触发 OnChange：date=%v selects=%d confirms=%d changes=%v",
				date.Peek(), *selects, *confirms, *changes)
		}
		wqfClick(t, tt, loc().ConfirmPicker)
		if !date.Peek().Equal(ext) || *selects != 1 || *confirms != 1 ||
			len(*confirmed) != 1 || !(*confirmed)[0].Equal(ext) || len(*changes) != 0 {
			t.Fatalf("弹层确认应按外部同步后的草稿 %v 回调：date=%v selects=%d confirms=%d confirmed=%v changes=%v",
				ext, date.Peek(), *selects, *confirms, *confirmed, *changes)
		}
	})
}

// TestUIUXDatePickerFilterYearWindowFuturePastFilters 覆盖只保留未来年份 / 只
// 保留过去年份两种非严格 filter：窗口扩展、初始/外部夹取、写回与轮播联动。
func TestUIUXDatePickerFilterYearWindowFuturePastFilters(t *testing.T) {
	withPickerDefaultLocale(t)
	base := time.Now().Year()

	t.Run("future-only filter clamps current year upward then tracks valid years", func(t *testing.T) {
		filter := func(kind DatePickerPrecisionKind, v int, _ time.Time) bool {
			return kind != DatePickerPrecisionYear || v > base
		}
		initial := dpfcTime(base, 3, 15, 9, 15, 30)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerFilter(filter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		// 当前年 base 被排除；窗口 [base-10, base+10] 中首个 >= base 的候选是
		// base+1，构建期静默写回并保留时分秒，无回调。
		want := dpfcTime(base+1, 3, 15, 9, 15, 30)
		if !date.Peek().Equal(want) || selects != 0 || len(changes) != 0 {
			t.Fatalf("未来年份 filter 应将初值静默上夹到 %v：date=%v selects=%d changes=%v",
				want, date.Peek(), selects, changes)
		}
		wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{
			dpRangeNums(base+1, base+10),
			dpRangeNums(1, 12),
			dpRangeNums(1, 31),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(base+1), 0, 9, 0)

		// 外部写入超出默认窗口的未来年份 base+15：扩展窗口并直接生效；值不变
		// （Day 精度保留时分秒），按正常外部值变化回调一次。
		far := dpfcTime(base+15, 3, 15, 9, 15, 30)
		dpfcSet(tt, date, far)
		if !date.Peek().Equal(far) || selects != 1 || len(changes) != 1 || !changes[0].Equal(far) {
			t.Fatalf("未来年份外部写入应扩展窗口直接生效并回调一次：date=%v selects=%d changes=%v",
				date.Peek(), selects, changes)
		}
		wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{
			dpRangeNums(base+1, base+15),
			dpRangeNums(1, 12),
			dpRangeNums(1, 31),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(base+15), 0, 14, 14)

		// 外部写入过去年份 base-1：窗口仍保留已扩展的 [base-10, base+15]，候选
		// 只允许 base+1..base+15，故夹到首项 base+1 并写回/回调一次。
		raw := dpfcTime(base-1, 3, 15, 9, 15, 30)
		dpfcSet(tt, date, raw)
		want = dpfcTime(base+1, 3, 15, 9, 15, 30)
		if !date.Peek().Equal(want) || selects != 2 || len(changes) != 2 || !changes[1].Equal(want) {
			t.Fatalf("过去年份外部写入应夹到首个允许候选 %v 并写回/回调一次：date=%v selects=%d changes=%v",
				want, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(base+1), 0, 14, 0)
		dpfcAssertNoMore(t, tt, "future-only", func() {
			if selects != 2 || len(changes) != 2 {
				t.Fatalf("空转帧后不应重复回调：selects=%d changes=%v", selects, changes)
			}
		})
	})

	t.Run("past-only filter clamps big initial and future external writes", func(t *testing.T) {
		filter := func(kind DatePickerPrecisionKind, v int, _ time.Time) bool {
			return kind != DatePickerPrecisionYear || v <= base
		}
		initial := dpfcTime(base+19, 3, 15, 9, 15, 30)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerFilter(filter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		// 初始 2045 超出允许范围，窗口 [base-10, 2045] 的允许候选为
		// base-10..base；当前值大于全部候选 -> 取末项 base。
		want := dpfcTime(base, 3, 15, 9, 15, 30)
		if !date.Peek().Equal(want) || selects != 0 || len(changes) != 0 {
			t.Fatalf("过去年份 filter 应把大年份初值静默夹到 %v：date=%v selects=%d changes=%v",
				want, date.Peek(), selects, changes)
		}
		wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{
			dpRangeNums(base-10, base),
			dpRangeNums(1, 12),
			dpRangeNums(1, 31),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(base), 0, 10, 10)

		// 外部写入未来年份 base+5：夹到末项 base。
		raw := dpfcTime(base+5, 3, 15, 9, 15, 30)
		dpfcSet(tt, date, raw)
		if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("过去年份 filter 下未来外部写入应夹到末项 %v 并写回/回调一次：date=%v selects=%d changes=%v",
				want, date.Peek(), selects, changes)
		}
		// 外部写入允许范围内的过去年份 base-5：直接生效并回调一次。
		raw = dpfcTime(base-5, 3, 15, 9, 15, 30)
		dpfcSet(tt, date, raw)
		if !date.Peek().Equal(raw) || selects != 2 || len(changes) != 2 || !changes[1].Equal(raw) {
			t.Fatalf("过去年份允许候选外部写入应直接写回并回调一次：date=%v selects=%d changes=%v",
				date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(base-5), 0, 10, 5)
		dpfcAssertNoMore(t, tt, "past-only", func() {
			if selects != 2 || len(changes) != 2 {
				t.Fatalf("空转帧后不应重复回调：selects=%d changes=%v", selects, changes)
			}
		})
	})

	t.Run("popup future-only filter confirm writes clamped draft", func(t *testing.T) {
		filter := func(kind DatePickerPrecisionKind, v int, _ time.Time) bool {
			return kind != DatePickerPrecisionYear || v > base
		}
		initial := dpfcTime(base, 3, 15, 9, 15, 30)
		date := ui.NewSignal(initial)
		var selects, confirms, changes int
		var confirmed []time.Time
		tt := prlNewTester(t, 600, func() {
			DatePicker(date,
				DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerTitle("选择日期"),
				DatePickerFilter(filter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnConfirm(func(v time.Time) { confirms++; confirmed = append(confirmed, v) }),
				DatePickerOnChange(func(time.Time) { changes++ }),
			)
		})
		want := dpfcTime(base+1, 3, 15, 9, 15, 30)
		wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{
			dpRangeNums(base+1, base+10),
			dpRangeNums(1, 12),
			dpRangeNums(1, 31),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(base+1), 0, 9, 0)
		if !date.Peek().Equal(initial) || selects != 0 || confirms != 0 || changes != 0 {
			t.Fatalf("弹层未来年份 filter 初值应只进夹取草稿且不改 value/不回调：date=%v selects=%d confirms=%d changes=%d",
				date.Peek(), selects, confirms, changes)
		}
		wqfClick(t, tt, loc().ConfirmPicker)
		if !date.Peek().Equal(want) || selects != 1 || confirms != 1 ||
			len(confirmed) != 1 || !confirmed[0].Equal(want) || changes != 0 {
			t.Fatalf("弹层未来年份 filter 确认应写回夹取草稿 %v：date=%v selects=%d confirms=%d confirmed=%v changes=%d",
				want, date.Peek(), selects, confirms, confirmed, changes)
		}
	})
}

// TestUIUXDatePickerFilterYearWindowStrictUnaffected 锁定显式 min/max（strict）
// 的年份窗口固定为 [min,max] 年：filter 只能在边界内删年份，外部超界先按
// strict 夹取、再按 filter 就近夹取，且写回/回调一次。
func TestUIUXDatePickerFilterYearWindowStrictUnaffected(t *testing.T) {
	withPickerDefaultLocale(t)
	base := time.Now().Year()
	min := dpfcTime(base-2, 1, 1, 0, 0, 0)
	max := dpfcTime(base+2, 12, 31, 0, 0, 0)
	filter := func(kind DatePickerPrecisionKind, v int, _ time.Time) bool {
		if kind != DatePickerPrecisionYear {
			return true
		}
		return v >= base-1 && v <= base+1
	}
	initial := dpfcTime(base, 3, 15, 9, 15, 30)
	date := ui.NewSignal(initial)
	var selects int
	var changes []time.Time
	var yearCalls []int
	countingFilter := func(kind DatePickerPrecisionKind, v int, d time.Time) bool {
		if kind == DatePickerPrecisionYear {
			yearCalls = append(yearCalls, v)
		}
		return filter(kind, v, d)
	}
	tt := prlNewTester(t, 240, func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionDay),
			DatePickerFilter(countingFilter),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	})
	wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{
		dpRangeNums(base-1, base+1),
		dpRangeNums(1, 12),
		dpRangeNums(1, 31),
	})
	dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(base), 0, 2, 1)
	if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
		t.Fatalf("strict 初始范围内值不应写回或回调：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
	}
	if !slices.Contains(yearCalls, base-2) || !slices.Contains(yearCalls, base+2) ||
		slices.Contains(yearCalls, base-3) || slices.Contains(yearCalls, base+3) {
		t.Fatalf("strict 模式 filter 年列原始候选应恰为 [min 年, max 年]：calls=%v", yearCalls)
	}

	// 外部写入远期 2036：strict 先夹到 max 年 base+2，filter 排除 base+2 后
	// 取末项 base+1（12-31），写回并回调一次。
	raw := dpfcTime(base+10, 3, 15, 9, 15, 30)
	dpfcSet(tt, date, raw)
	want := dpfcTime(base+1, 12, 31, 9, 15, 30)
	if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
		t.Fatalf("strict + filter 超界外部写入应夹到 %v 并写回/回调一次：date=%v selects=%d changes=%v",
			want, date.Peek(), selects, changes)
	}
	dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(base+1), 0, 2, 2)

	// 外部写入远期过去 base-10：strict 夹到 min 年 base-2 的 1 月 1 日，filter
	// 排除 base-2 后取首个 >= 当前值候选 base-1（1 月 1 日）。
	raw = dpfcTime(base-10, 3, 15, 9, 15, 30)
	dpfcSet(tt, date, raw)
	want = dpfcTime(base-1, 1, 1, 9, 15, 30)
	if !date.Peek().Equal(want) || selects != 2 || len(changes) != 2 || !changes[1].Equal(want) {
		t.Fatalf("strict + filter 低于 min 外部写入应夹到 %v 并写回/回调一次：date=%v selects=%d changes=%v",
			want, date.Peek(), selects, changes)
	}
	dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(base-1), 0, 2, 0)
	dpfcAssertNoMore(t, tt, "strict", func() {
		if selects != 2 || len(changes) != 2 {
			t.Fatalf("空转帧后不应重复回调：selects=%d changes=%v", selects, changes)
		}
	})

	// 超界写入被夹回 min/max 后，窗口仍固定 [base-2, base+2]；年列候选仅包含
	// filter 保留的 base-1..base+1。
	wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{
		dpRangeNums(base-1, base+1),
		dpRangeNums(1, 12),
		dpRangeNums(1, 31),
	})
}

// TestUIUXDatePickerFilterYearWindowPrecisions 覆盖周 / 周几 / 季度 / 月 / 时
// 精度在非严格大年份 + filter 下外部 Set 的年份夹取、载荷列保持与写回一致。
func TestUIUXDatePickerFilterYearWindowPrecisions(t *testing.T) {
	withPickerDefaultLocale(t)
	now := time.Now()
	tz := time.Local
	base := now.Year()
	big := base + 19

	t.Run("week", func(t *testing.T) {
		isoBase := datePickerISOYear(now)
		bigISO := isoBase + 15
		initial := datePickerISOWeekMonday(bigISO, 12, tz)
		filter := dpfcOnlyYearsFilter(bigISO)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionWeek),
				DatePickerFilter(filter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionWeek, [][]string{
			{strconv.Itoa(bigISO)},
			dpRangeNums(1, datePickerISOYearWeeks(bigISO)),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(bigISO), 0, 0, 0)
		if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
			t.Fatalf("Week 大 ISO 年初值 + filter 挂载不应改写原值或回调：date=%v selects=%d changes=%v",
				date.Peek(), selects, changes)
		}
		raw := time.Date(base+1, 3, 15, 12, 0, 0, 0, tz)
		_, rawWeek := raw.ISOWeek()
		dpfcSet(tt, date, raw)
		want := datePickerISOWeekMonday(bigISO, rawWeek, tz)
		if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("Week 外部写入应把 ISO 年夹到 %d、保留 ISO 周 %d 并写回 %v/回调一次：date=%v selects=%d changes=%v",
				bigISO, rawWeek, want, date.Peek(), selects, changes)
		}
		wqfAssertColumns(t, tt, DatePickerPrecisionWeek, [][]string{
			{strconv.Itoa(bigISO)},
			dpRangeNums(1, datePickerISOYearWeeks(bigISO)),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(bigISO), 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelWeek, strconv.Itoa(rawWeek), 0, datePickerISOYearWeeks(bigISO)-1, rawWeek-1)
	})

	t.Run("week-day", func(t *testing.T) {
		isoBase := datePickerISOYear(now)
		bigISO := isoBase + 15
		initial := datePickerISOWeekMonday(bigISO, 12, tz).AddDate(0, 0, 2) // 周三
		filter := dpfcOnlyYearsFilter(bigISO)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionWeekDay),
				DatePickerFilter(filter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionWeekDay, [][]string{
			{strconv.Itoa(bigISO)},
			dpRangeNums(1, datePickerISOYearWeeks(bigISO)),
			dpRangeNums(1, 7),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(bigISO), 0, 0, 0)
		if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
			t.Fatalf("WeekDay 大 ISO 年初值 + filter 挂载不应改写原值或回调：date=%v selects=%d changes=%v",
				date.Peek(), selects, changes)
		}
		raw := time.Date(base+1, 3, 15, 12, 0, 0, 0, tz)
		_, rawWeek := raw.ISOWeek()
		rawWD := datePickerISOWeekday(raw)
		dpfcSet(tt, date, raw)
		want := datePickerISOWeekMonday(bigISO, rawWeek, tz).AddDate(0, 0, rawWD-1)
		if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("WeekDay 外部写入应把 ISO 年夹到 %d、保留周/星期并写回 %v/回调一次：date=%v selects=%d changes=%v",
				bigISO, want, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(bigISO), 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelWeek, strconv.Itoa(rawWeek), 0, datePickerISOYearWeeks(bigISO)-1, rawWeek-1)
		dpTimeAssertSlider(t, tt, loc().WheelWeekDay, strconv.Itoa(rawWD), 0, 6, rawWD-1)
	})

	t.Run("quarter", func(t *testing.T) {
		initial := dpfcTime(big, 6, 15, 9, 15, 30)
		filter := dpfcOnlyYearsFilter(big)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionQuarter),
				DatePickerFilter(filter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionQuarter, [][]string{
			{strconv.Itoa(big)},
			dpRangeNums(1, 4),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)
		if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
			t.Fatalf("Quarter 大年份初值 + filter 挂载不应改写原值或回调：date=%v selects=%d changes=%v",
				date.Peek(), selects, changes)
		}
		raw := dpfcTime(base+1, 6, 15, 9, 15, 30)
		dpfcSet(tt, date, raw)
		want := time.Date(big, 4, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("Quarter 外部写入应把公历年夹到 %d、保留 Q2 并写回 %v/回调一次：date=%v selects=%d changes=%v",
				big, want, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "2", 0, 3, 1)
	})

	t.Run("month", func(t *testing.T) {
		initial := dpfcTime(big, 3, 15, 9, 15, 30)
		filter := dpfcOnlyYearsFilter(big)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionMonth),
				DatePickerFilter(filter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionMonth, [][]string{
			{strconv.Itoa(big)},
			dpRangeNums(1, 12),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)
		if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
			t.Fatalf("Month 大年份初值 + filter 挂载不应改写原值或回调：date=%v selects=%d changes=%v",
				date.Peek(), selects, changes)
		}
		raw := dpfcTime(base+1, 3, 15, 9, 15, 30)
		dpfcSet(tt, date, raw)
		want := dpfcTime(big, 3, 1, 0, 0, 0)
		if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("Month 外部写入应把年夹到 %d、保留月 3 并写回 %v/回调一次：date=%v selects=%d changes=%v",
				big, want, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 11, 2)
	})

	t.Run("hour with year and hour filters", func(t *testing.T) {
		filter := func(kind DatePickerPrecisionKind, v int, _ time.Time) bool {
			switch kind {
			case DatePickerPrecisionYear:
				return v == big
			case DatePickerPrecisionHour:
				return v == 10 || v == 11 || v == 12
			default:
				return true
			}
		}
		initial := dpfcTime(big, 3, 15, 8, 9, 10)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionHour),
				DatePickerFilter(filter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		want := dpfcTime(big, 3, 15, 10, 0, 0)
		// 初值小时 8 被排除 -> 静默夹到小时 10（按 Hour 精度归零分秒），无回调。
		if !date.Peek().Equal(want) || selects != 0 || len(changes) != 0 {
			t.Fatalf("Hour 过滤初值应静默夹到 %v：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
		}
		wqfAssertColumns(t, tt, DatePickerPrecisionHour, [][]string{
			{strconv.Itoa(big)},
			dpRangeNums(1, 12),
			dpRangeNums(1, 31),
			{"10", "11", "12"},
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelHour, "10", 0, 2, 0)

		raw := dpfcTime(base+1, 3, 15, 8, 9, 10)
		dpfcSet(tt, date, raw)
		if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("Hour 外部写入应同时把年夹到 %d、小时夹到 10 并写回 %v/回调一次：date=%v selects=%d changes=%v",
				big, want, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelHour, "10", 0, 2, 0)
	})
}

// TestUIUXDatePickerFilterYearWindowRenderLabel 验证非严格 filter 年份扩展
// 后，RenderLabel 只对过滤后的年份候选调用，夹取后的滚轮/自定义标签同步。
func TestUIUXDatePickerFilterYearWindowRenderLabel(t *testing.T) {
	withPickerDefaultLocale(t)
	base := time.Now().Year()
	big := base + 19
	next := base + 1
	initial := dpfcTime(big, 3, 15, 9, 15, 30)
	date := ui.NewSignal(initial)
	var selects int
	callCount := map[int]int{}
	render := DatePickerRenderLabel(func(kind DatePickerPrecisionKind, value int) ui.Element {
		if kind != DatePickerPrecisionYear {
			return ui.Element{}
		}
		callCount[value]++
		return ui.Text(fmt.Sprintf("Y%d", value))
	})
	tt := prlNewTester(t, 240, func() {
		DatePickerView(date,
			DatePickerPrecision(DatePickerPrecisionDay),
			DatePickerFilter(dpfcOnlyYearsFilter(big)),
			render,
			DatePickerOnSelect(func() { selects++ }),
		)
	})
	if callCount[next] != 0 || callCount[big] == 0 {
		t.Fatalf("RenderLabel 年列只应对过滤候选 %d 调用：calls=%v", big, callCount)
	}
	if !tt.HasExactText(fmt.Sprintf("Y%d", big)) || tt.HasExactText(fmt.Sprintf("Y%d", next)) {
		t.Fatalf("年滚轮应显示自定义标签 Y%d 且不显示被过滤的 Y%d：%q", big, next, tt.Texts())
	}
	dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)

	raw := dpfcTime(next, 3, 15, 9, 15, 30)
	dpfcSet(tt, date, raw)
	want := dpfcTime(big, 3, 15, 9, 15, 30)
	if !date.Peek().Equal(want) || selects != 1 {
		t.Fatalf("RenderLabel + filter 外部写入应夹到 %v 并回调一次：date=%v selects=%d",
			want, date.Peek(), selects)
	}
	if callCount[next] != 0 || callCount[big] == 0 {
		t.Fatalf("外部 Set 后 RenderLabel 仍只应对过滤候选 %d 调用：calls=%v", big, callCount)
	}
	if !tt.HasExactText(fmt.Sprintf("Y%d", big)) || tt.HasExactText(fmt.Sprintf("Y%d", next)) {
		t.Fatalf("夹取后年滚轮应显示 Y%d 且不显示 Y%d：%q", big, next, tt.Texts())
	}
	dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(big), 0, 0, 0)
}

// TestUIUXDatePickerFilterYearWindowLoading 验证非严格大年份初值 + filter 的
// loading 路径不构建滚轮、不调用 filter / RenderLabel，也不写回/回调。
func TestUIUXDatePickerFilterYearWindowLoading(t *testing.T) {
	withPickerDefaultLocale(t)
	base := time.Now().Year()
	big := base + 19
	initial := dpfcTime(big, 3, 15, 9, 15, 30)

	t.Run("view", func(t *testing.T) {
		date := ui.NewSignal(initial)
		filterCalls, labelCalls := 0, 0
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerLoading(true),
				DatePickerLoadingContent(func() ui.Element { return ui.Text("LOADING") }),
				DatePickerFilter(func(DatePickerPrecisionKind, int, time.Time) bool {
					filterCalls++
					return true
				}),
				DatePickerRenderLabel(func(DatePickerPrecisionKind, int) ui.Element {
					labelCalls++
					return ui.Text("LABEL")
				}),
			)
		})
		if filterCalls != 0 || labelCalls != 0 {
			t.Fatalf("View loading 不应调用 filter / RenderLabel：filter=%d label=%d", filterCalls, labelCalls)
		}
		if _, ok := tt.AccessByRole(ui.RoleSlider, loc().WheelYear); ok {
			t.Errorf("View loading 不应渲染年滚轮：%q", tt.Texts())
		}
		if !tt.HasExactText("LOADING") || !date.Peek().Equal(initial) {
			t.Fatalf("View loading 应只显示 loading 内容且不改 value：date=%v texts=%q", date.Peek(), tt.Texts())
		}
	})

	t.Run("popup", func(t *testing.T) {
		date := ui.NewSignal(initial)
		filterCalls, labelCalls, selects, confirms, changes := 0, 0, 0, 0, 0
		tt := prlNewTester(t, 600, func() {
			DatePicker(date,
				DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerTitle("加载日期"),
				DatePickerLoading(true),
				DatePickerLoadingContent(func() ui.Element { return ui.Text("LOADING") }),
				DatePickerFilter(func(DatePickerPrecisionKind, int, time.Time) bool {
					filterCalls++
					return true
				}),
				DatePickerRenderLabel(func(DatePickerPrecisionKind, int) ui.Element {
					labelCalls++
					return ui.Text("LABEL")
				}),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnConfirm(func(time.Time) { confirms++ }),
				DatePickerOnChange(func(time.Time) { changes++ }),
			)
		})
		if filterCalls != 0 || labelCalls != 0 {
			t.Fatalf("DatePicker loading 不应调用 filter / RenderLabel：filter=%d label=%d", filterCalls, labelCalls)
		}
		if _, ok := tt.AccessByRole(ui.RoleSlider, loc().WheelYear); ok {
			t.Errorf("DatePicker loading 不应渲染年滚轮：%q", tt.Texts())
		}
		if btn, ok := tt.Find(loc().ConfirmPicker); ok {
			tt.ClickAt(btn.Center())
			tt.Frame()
		}
		if !date.Peek().Equal(initial) || selects != 0 || confirms != 0 || changes != 0 {
			t.Fatalf("loading 时点击确定不应写回/回调：date=%v selects=%d confirms=%d changes=%d",
				date.Peek(), selects, confirms, changes)
		}
	})
}

// TestUIUXDatePickerFilterAllTrueMatchesNilFilter 验证恒真 filter 与未设置
// filter 在非严格外部写入大年份时的值/滚轮/回调行为一致（保留无 filter 默认
// 路径：外部大年份可见、原值不写回、按归一有效值回调一次）。
func TestUIUXDatePickerFilterAllTrueMatchesNilFilter(t *testing.T) {
	withPickerDefaultLocale(t)
	base := time.Now().Year()
	initial := dpfcTime(base, 3, 15, 9, 15, 30)
	ext := dpfcTime(base+20, 3, 15, 9, 15, 30)

	build := func(t *testing.T, allTrue bool) (*ui.Signal[time.Time], *ui.Tester, *int, *[]time.Time) {
		t.Helper()
		date := ui.NewSignal(initial)
		selects := 0
		var changes []time.Time
		opts := []DatePickerOption{
			DatePickerPrecision(DatePickerPrecisionDay),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		}
		if allTrue {
			opts = append(opts, DatePickerFilter(func(DatePickerPrecisionKind, int, time.Time) bool { return true }))
		}
		tt := prlNewTester(t, 240, func() { DatePickerView(date, opts...) })
		return date, tt, &selects, &changes
	}
	nilDate, nilTT, nilSelects, nilChanges := build(t, false)
	nilSet := dpTimeSlider(t, nilTT, loc().WheelYear).Value
	dpfcSet(nilTT, nilDate, ext)
	wantYears := dpRangeNums(base-10, base+20)
	wqfAssertColumns(t, nilTT, DatePickerPrecisionDay, [][]string{wantYears, dpRangeNums(1, 12), dpRangeNums(1, 31)})
	if !nilDate.Peek().Equal(ext) || *nilSelects != 1 || len(*nilChanges) != 1 || !(*nilChanges)[0].Equal(ext) {
		t.Fatalf("无 filter 非严格外部写入大年份应保留原值可见并回调归一值一次：date=%v selects=%d changes=%v",
			nilDate.Peek(), *nilSelects, *nilChanges)
	}

	trueDate, trueTT, trueSelects, trueChanges := build(t, true)
	trueSet := dpTimeSlider(t, trueTT, loc().WheelYear).Value
	dpfcSet(trueTT, trueDate, ext)
	wqfAssertColumns(t, trueTT, DatePickerPrecisionDay, [][]string{wantYears, dpRangeNums(1, 12), dpRangeNums(1, 31)})
	if !trueDate.Peek().Equal(ext) || *trueSelects != 1 || len(*trueChanges) != 1 || !(*trueChanges)[0].Equal(ext) {
		t.Fatalf("恒真 filter 外部写入大年份应与无 filter 一致：date=%v selects=%d changes=%v",
			trueDate.Peek(), *trueSelects, *trueChanges)
	}
	if nilSet != trueSet || nilSet != strconv.Itoa(base) {
		t.Fatalf("恒真 filter 初值年滚轮应等于无 filter：nil=%q allTrue=%q want=%d", nilSet, trueSet, base)
	}

	// 再写回当前年：两者窗口都保留已扩展的 base+20，值回落当前年并各回调一次。
	cur := dpfcTime(base, 3, 15, 9, 15, 30)
	dpfcSet(nilTT, nilDate, cur)
	dpfcSet(trueTT, trueDate, cur)
	for name, got := range map[string]time.Time{"nil": nilDate.Peek(), "allTrue": trueDate.Peek()} {
		if !got.Equal(cur) {
			t.Fatalf("%s filter 外部写回当前年应直接生效：got=%v want=%v", name, got, cur)
		}
	}
	if *nilSelects != 2 || *trueSelects != 2 {
		t.Fatalf("两种 filter 外部写回当前年都应各回调一次：nilSelects=%d allTrueSelects=%d",
			*nilSelects, *trueSelects)
	}
	wqfAssertColumns(t, nilTT, DatePickerPrecisionDay, [][]string{wantYears, dpRangeNums(1, 12), dpRangeNums(1, 31)})
	wqfAssertColumns(t, trueTT, DatePickerPrecisionDay, [][]string{wantYears, dpRangeNums(1, 12), dpRangeNums(1, 31)})
	dpTimeAssertSlider(t, nilTT, loc().WheelYear, strconv.Itoa(base), 0, 30, 10)
	dpTimeAssertSlider(t, trueTT, loc().WheelYear, strconv.Itoa(base), 0, 30, 10)
}

// TestUIUXDatePickerWheelColumnLabelFallbackAllNine 覆盖 P3 Locale 回退：空
// Locale / 漏填 / 自定义覆盖下 9 个滚轮列标签（年 / 月 / 日 / 周 / 星期 /
// 季度 / 时 / 分 / 秒）全部经 locOr 回退 DefaultLocale，并验证 Day 精度实际
// 渲染的 ARIA 列名不再为空。
func TestUIUXDatePickerWheelColumnLabelFallbackAllNine(t *testing.T) {
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })
	def := DefaultLocale()
	type field struct {
		kind DatePickerPrecisionKind
		want string
	}
	all := []field{
		{DatePickerPrecisionYear, def.WheelYear},
		{DatePickerPrecisionMonth, def.WheelMonth},
		{DatePickerPrecisionDay, def.WheelDay},
		{DatePickerPrecisionWeek, def.WheelWeek},
		{DatePickerPrecisionWeekDay, def.WheelWeekDay},
		{DatePickerPrecisionQuarter, def.WheelQuarter},
		{DatePickerPrecisionHour, def.WheelHour},
		{DatePickerPrecisionMinute, def.WheelMinute},
		{DatePickerPrecisionSecond, def.WheelSecond},
	}
	if def.WheelYear != "年" || def.WheelMonth != "月" || def.WheelDay != "日" {
		t.Fatalf("DefaultLocale 年/月/日列名默认值不符：year=%q month=%q day=%q",
			def.WheelYear, def.WheelMonth, def.WheelDay)
	}

	SetLocale(&Locale{})
	for _, tc := range all {
		if got := datePickerWheelColumnLabel(tc.kind); got != tc.want {
			t.Errorf("空 Locale 下 %q 列朗读名=%q，want 默认 %q", tc.kind, got, tc.want)
		}
	}
	// 实际渲染：空 Locale 下 Day 精度三列 ARIA 名回退「年 / 月 / 日」。
	tt := prlNewTester(t, 240, func() {
		DatePickerView(ui.NewSignal(dpfcTime(time.Now().Year(), 6, 15, 9, 15, 30)),
			DatePickerPrecision(DatePickerPrecisionDay))
	})
	for _, label := range []string{def.WheelYear, def.WheelMonth, def.WheelDay} {
		if _, ok := tt.AccessByRole(ui.RoleSlider, label); !ok {
			t.Errorf("空 Locale 下 Day 精度应存在列朗读名 %q：%q", label, tt.Texts())
		}
	}

	// 只覆盖年 / 月 / 日：9 列里这三列取自定义，其余回退。
	SetLocale(&Locale{WheelYear: "YR", WheelMonth: "MO", WheelDay: "DY"})
	for _, tc := range all {
		want := tc.want
		switch tc.kind {
		case DatePickerPrecisionYear:
			want = "YR"
		case DatePickerPrecisionMonth:
			want = "MO"
		case DatePickerPrecisionDay:
			want = "DY"
		}
		if got := datePickerWheelColumnLabel(tc.kind); got != want {
			t.Errorf("局部覆盖 Locale 下 %q 列朗读名=%q，want %q", tc.kind, got, want)
		}
	}

	// 9 列全部自定义时均取自定义值。
	SetLocale(&Locale{
		WheelYear: "Y", WheelMonth: "M", WheelDay: "D",
		WheelWeek: "W", WheelWeekDay: "WD", WheelQuarter: "Q",
		WheelHour: "H", WheelMinute: "MI", WheelSecond: "S",
	})
	for _, tc := range all {
		want := map[DatePickerPrecisionKind]string{
			DatePickerPrecisionYear: "Y", DatePickerPrecisionMonth: "M", DatePickerPrecisionDay: "D",
			DatePickerPrecisionWeek: "W", DatePickerPrecisionWeekDay: "WD", DatePickerPrecisionQuarter: "Q",
			DatePickerPrecisionHour: "H", DatePickerPrecisionMinute: "MI", DatePickerPrecisionSecond: "S",
		}[tc.kind]
		if got := datePickerWheelColumnLabel(tc.kind); got != want {
			t.Errorf("全量自定义 Locale 下 %q 列朗读名=%q，want %q", tc.kind, got, want)
		}
	}
}
