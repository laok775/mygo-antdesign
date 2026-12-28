package antmobile

import (
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// wqfLabels 返回 Week / WeekDay / Quarter 精度的滚轮列朗读名（年列沿用
// WheelYear；周 / 星期 / 季度为 Locale 新增字段）。
func wqfLabels(kind DatePickerPrecisionKind) []string {
	switch kind {
	case DatePickerPrecisionWeek:
		return []string{loc().WheelYear, loc().WheelWeek}
	case DatePickerPrecisionWeekDay:
		return []string{loc().WheelYear, loc().WheelWeek, loc().WheelWeekDay}
	case DatePickerPrecisionQuarter:
		return []string{loc().WheelYear, loc().WheelQuarter}
	default:
		return dpTimeLabels(kind)
	}
}

func wqfAssertColumns(t *testing.T, tt *ui.Tester, kind DatePickerPrecisionKind, want [][]string) {
	t.Helper()
	labels := wqfLabels(kind)
	if len(want) != len(labels) {
		t.Fatalf("断言列数 %d 与精度 %q 的列数 %d 不一致", len(want), kind, len(labels))
	}
	got := dpTimeParseColumns(t, tt, labels)
	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			t.Errorf("精度 %q 第 %d 列（%q）候选不对：got=%q，want=%q", kind, i, labels[i], got[i], want[i])
		}
	}
}

// wqfClick 点击某文本并等待滚轮停稳。
func wqfClick(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatalf("点击 %q 失败：%v", text, err)
	}
	tt.Frame()
	dpTimeAssertSettled(t, tt)
}

// wqfClickSlider 点击某列的指定索引候选（只适合可见范围内 ±3 行）并等待停稳。
func wqfClickSlider(t *testing.T, tt *ui.Tester, label string, idx int) {
	t.Helper()
	dpTimeClickIndex(t, tt, label, idx)
	tt.Frame()
	dpTimeAssertSettled(t, tt)
}

// wqfKey 聚焦某列发一个按键并等待停稳。
func wqfKey(t *testing.T, tt *ui.Tester, label string, key ui.Key) {
	t.Helper()
	dpTimeKey(t, tt, label, key)
	dpTimeAssertSettled(t, tt)
}

// wqfZone 返回固定的 +08:00 时区，用于验证输出与过滤候选日期的 location 保持。
func wqfZone() *time.Location { return time.FixedZone("WQF+8", 8*3600) }

func wqfModel(precision DatePickerPrecisionKind, min, max time.Time, filter func(DatePickerPrecisionKind, int, time.Time) bool, now time.Time) datePickerModel {
	return newDatePickerModel(datePickerConfig{
		precision: precision,
		min:       min,
		max:       max,
		hasMin:    !min.IsZero(),
		hasMax:    !max.IsZero(),
		filter:    filter,
	}, now)
}

type wqfFilterCall struct {
	kind  DatePickerPrecisionKind
	value int
	date  time.Time
}

// TestUIUXDatePickerWeekQuarterConstantsAndModel 锁定 Week("week",2 列) /
// WeekDay("week-day",3 列) / Quarter("quarter",2 列) 常量、列 kind、ISO 周
// 算法（跨年周、52/53 周）、季度输出、默认 ±10 年边界、严格 min/max 截取、
// min>max 单点策略与 location 保留。所有 now 均为显式固定值。
func TestUIUXDatePickerWeekQuarterConstantsAndModel(t *testing.T) {
	if DatePickerPrecisionWeek != "week" || DatePickerPrecisionWeekDay != "week-day" ||
		DatePickerPrecisionQuarter != "quarter" {
		t.Fatalf("新精度常量字符串应来自上游：week=%q week-day=%q quarter=%q",
			DatePickerPrecisionWeek, DatePickerPrecisionWeekDay, DatePickerPrecisionQuarter)
	}
	for _, tc := range []struct {
		kind DatePickerPrecisionKind
		cols int
	}{
		{DatePickerPrecisionWeek, 2},
		{DatePickerPrecisionWeekDay, 3},
		{DatePickerPrecisionQuarter, 2},
	} {
		if got := normalizeDatePickerPrecision(tc.kind); got != tc.kind {
			t.Errorf("normalizeDatePickerPrecision(%q)=%q，want 原样", tc.kind, got)
		}
		if got := datePickerColumnCount(tc.kind); got != tc.cols {
			t.Errorf("datePickerColumnCount(%q)=%d，want %d", tc.kind, got, tc.cols)
		}
		labels := wqfLabels(tc.kind)
		if len(labels) != tc.cols {
			t.Errorf("精度 %q 朗读名数量=%d，want %d", tc.kind, len(labels), tc.cols)
		}
	}
	for _, kind := range []DatePickerPrecisionKind{"", "bogus"} {
		if got := normalizeDatePickerPrecision(kind); got != DatePickerPrecisionDay {
			t.Errorf("未知/零值精度 %q 应回退 Day，得到 %q", kind, got)
		}
		if got := datePickerColumnCount(kind); got != 3 {
			t.Errorf("未知/零值精度 %q 应回退 3 列，得到 %d", kind, got)
		}
	}
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.Local)
	for _, tc := range []struct {
		kind DatePickerPrecisionKind
		want []DatePickerPrecisionKind
	}{
		{DatePickerPrecisionWeek, []DatePickerPrecisionKind{DatePickerPrecisionYear, DatePickerPrecisionWeek}},
		{DatePickerPrecisionWeekDay, []DatePickerPrecisionKind{DatePickerPrecisionYear, DatePickerPrecisionWeek, DatePickerPrecisionWeekDay}},
		{DatePickerPrecisionQuarter, []DatePickerPrecisionKind{DatePickerPrecisionYear, DatePickerPrecisionQuarter}},
	} {
		m := wqfModel(tc.kind, time.Time{}, time.Time{}, nil, now)
		if got := m.columns(); !slices.Equal(got, tc.want) {
			t.Errorf("精度 %q 列 kind=%v，want %v（第一列仍为 Year）", tc.kind, got, tc.want)
		}
	}

	t.Run("iso week facts and 52/53 weeks", func(t *testing.T) {
		type isoFact struct {
			date     time.Time
			year, wk int
			isoDay   int
		}
		facts := []isoFact{
			{time.Date(2026, 12, 31, 9, 0, 0, 0, time.Local), 2026, 53, 4},
			{time.Date(2027, 1, 1, 9, 0, 0, 0, time.Local), 2026, 53, 5},
			{time.Date(2027, 1, 3, 9, 0, 0, 0, time.Local), 2026, 53, 7},
			{time.Date(2027, 1, 4, 9, 0, 0, 0, time.Local), 2027, 1, 1},
			{time.Date(2025, 12, 29, 9, 0, 0, 0, time.Local), 2026, 1, 1},
			{time.Date(2016, 1, 1, 9, 0, 0, 0, time.Local), 2015, 53, 5},
			{time.Date(2024, 12, 30, 9, 0, 0, 0, time.Local), 2025, 1, 1},
			{time.Date(2024, 12, 29, 9, 0, 0, 0, time.Local), 2024, 52, 7},
		}
		for _, f := range facts {
			y, w := f.date.ISOWeek()
			if y != f.year || w != f.wk || datePickerISOWeekday(f.date) != f.isoDay ||
				datePickerISOYear(f.date) != f.year || datePickerISOWeek(f.date) != f.wk {
				t.Errorf("%s ISO 应为 %d-W%02d-%d，得到 %d-W%02d-%d", f.date.Format("2006-01-02"), f.year, f.wk, f.isoDay, y, w, datePickerISOWeekday(f.date))
			}
		}
		for _, tc := range []struct {
			year, weeks int
		}{{2020, 53}, {2021, 52}, {2026, 53}, {2027, 52}, {2015, 53}, {2016, 52}} {
			if got := datePickerISOYearWeeks(tc.year); got != tc.weeks {
				t.Errorf("ISO %d 年周数=%d，want %d", tc.year, got, tc.weeks)
			}
		}
	})

	t.Run("outputs and zeroing preserve location", func(t *testing.T) {
		zone := wqfZone()
		for _, tc := range []struct {
			name string
			kind DatePickerPrecisionKind
			vals []int
			want time.Time
		}{
			{"week W53", DatePickerPrecisionWeek, []int{2026, 53}, time.Date(2026, 12, 28, 0, 0, 0, 0, zone)},
			{"week W01 cross year", DatePickerPrecisionWeek, []int{2027, 1}, time.Date(2027, 1, 4, 0, 0, 0, 0, zone)},
			{"week ISO year starts previous Dec", DatePickerPrecisionWeek, []int{2026, 1}, time.Date(2025, 12, 29, 0, 0, 0, 0, zone)},
			{"weekday Thursday", DatePickerPrecisionWeekDay, []int{2026, 53, 4}, time.Date(2026, 12, 31, 0, 0, 0, 0, zone)},
			{"weekday Sunday", DatePickerPrecisionWeekDay, []int{2026, 53, 7}, time.Date(2027, 1, 3, 0, 0, 0, 0, zone)},
			{"weekday Monday cross year", DatePickerPrecisionWeekDay, []int{2027, 1, 1}, time.Date(2027, 1, 4, 0, 0, 0, 0, zone)},
			{"quarter Q2", DatePickerPrecisionQuarter, []int{2026, 2}, time.Date(2026, 4, 1, 0, 0, 0, 0, zone)},
			{"quarter Q4", DatePickerPrecisionQuarter, []int{2026, 4}, time.Date(2026, 10, 1, 0, 0, 0, 0, zone)},
			{"quarter Q1 next year", DatePickerPrecisionQuarter, []int{2027, 1}, time.Date(2027, 1, 1, 0, 0, 0, 0, zone)},
			{"quarter Q3", DatePickerPrecisionQuarter, []int{2026, 3}, time.Date(2026, 7, 1, 0, 0, 0, 0, zone)},
		} {
			m := wqfModel(tc.kind, time.Time{}, time.Time{}, nil, now)
			got := m.dateFromValues(tc.vals, time.Date(2030, 8, 9, 23, 58, 57, 987654321, zone))
			if !got.Equal(tc.want) || got.Location() != zone {
				t.Errorf("%s：got=%v（loc=%v），want=%v（loc=%v）", tc.name, got, got.Location(), tc.want, zone)
			}
			if got.Hour() != 0 || got.Minute() != 0 || got.Second() != 0 || got.Nanosecond() != 0 {
				t.Errorf("%s：应归零时分秒纳秒，得到 %v", tc.name, got)
			}
		}
	})

	t.Run("default +-10 year bounds", func(t *testing.T) {
		weekModel := wqfModel(DatePickerPrecisionWeek, time.Time{}, time.Time{}, nil, now)
		wantMin := time.Date(2016, 1, 4, 0, 0, 0, 0, time.Local)   // ISO 2016-W01 Monday
		wantMax := time.Date(2036, 12, 22, 0, 0, 0, 0, time.Local) // ISO 2036-W52 Monday
		if !weekModel.min.Equal(wantMin) || !weekModel.max.Equal(wantMax) {
			t.Errorf("Week 默认边界：min=%v max=%v，want min=%v max=%v", weekModel.min, weekModel.max, wantMin, wantMax)
		}
		if lo, hi := weekModel.yearRangeFor(now, time.Time{}); lo != 2016 || hi != 2036 {
			t.Errorf("Week 默认 ISO 周年范围=%d..%d，want 2016..2036", lo, hi)
		}
		weekDayModel := wqfModel(DatePickerPrecisionWeekDay, time.Time{}, time.Time{}, nil, now)
		if !weekDayModel.min.Equal(wantMin) || weekDayModel.max.Year() != 2036 || weekDayModel.max.Month() != 12 || weekDayModel.max.Day() != 28 {
			t.Errorf("WeekDay 默认边界应覆盖完整 ISO 年：min=%v max=%v", weekDayModel.min, weekDayModel.max)
		}
		if got := datePickerISOWeekday(weekDayModel.max); got != 7 {
			t.Errorf("WeekDay 默认上界的 ISO 星期=%d，want 7（周日）", got)
		}
		quarterModel := wqfModel(DatePickerPrecisionQuarter, time.Time{}, time.Time{}, nil, now)
		if want := time.Date(2016, 1, 1, 0, 0, 0, 0, time.Local); !quarterModel.min.Equal(want) {
			t.Errorf("Quarter 默认下界=%v，want %v", quarterModel.min, want)
		}
		if want := time.Date(2036, 10, 1, 0, 0, 0, 0, time.Local); !quarterModel.max.Equal(want) {
			t.Errorf("Quarter 默认上界=%v，want %v", quarterModel.max, want)
		}
		if lo, hi := quarterModel.yearRangeFor(now, time.Time{}); lo != 2016 || hi != 2036 {
			t.Errorf("Quarter 默认公历年范围=%d..%d，want 2016..2036", lo, hi)
		}
	})

	t.Run("non-strict effective normalizes new precisions", func(t *testing.T) {
		zone := wqfZone()
		raw := time.Date(2026, 12, 31, 9, 15, 30, 123, zone)
		weekModel := wqfModel(DatePickerPrecisionWeek, time.Time{}, time.Time{}, nil, now)
		if got, want := weekModel.effective(raw, now), time.Date(2026, 12, 28, 0, 0, 0, 0, zone); !got.Equal(want) || got.Location() != zone {
			t.Errorf("Week effective=%v，want %v", got, want)
		}
		weekDayModel := wqfModel(DatePickerPrecisionWeekDay, time.Time{}, time.Time{}, nil, now)
		if got, want := weekDayModel.effective(raw, now), time.Date(2026, 12, 31, 0, 0, 0, 0, zone); !got.Equal(want) || got.Location() != zone {
			t.Errorf("WeekDay effective=%v，want %v", got, want)
		}
		quarterModel := wqfModel(DatePickerPrecisionQuarter, time.Time{}, time.Time{}, nil, now)
		if got, want := quarterModel.effective(raw, now), time.Date(2026, 10, 1, 0, 0, 0, 0, zone); !got.Equal(want) || got.Location() != zone {
			t.Errorf("Quarter effective=%v，want %v", got, want)
		}
	})

	t.Run("strict week bounds follow ISO year and week", func(t *testing.T) {
		zone := wqfZone()
		min := time.Date(2026, 12, 31, 15, 30, 0, 0, zone) // ISO 2026-W53-4
		max := time.Date(2027, 1, 1, 8, 0, 0, 0, zone)     // ISO 2026-W53-5
		m := wqfModel(DatePickerPrecisionWeek, min, max, nil, now)
		if want := time.Date(2026, 12, 28, 0, 0, 0, 0, zone); !m.min.Equal(want) || !m.max.Equal(want) {
			t.Errorf("跨年同周 Week 边界应都为 W53 周一 %v：min=%v max=%v", want, m.min, m.max)
		}
		if lo, hi := m.isoWeekRange(2026); lo != 53 || hi != 53 {
			t.Errorf("Week 严格范围 2026 应只 53..53，得到 %d..%d", lo, hi)
		}
		if lo, hi := m.yearRangeFor(now, time.Time{}); lo != 2026 || hi != 2026 {
			t.Errorf("Week 严格 ISO 周年范围=%d..%d，want 2026..2026", lo, hi)
		}
		for _, in := range []time.Time{
			time.Date(2026, 12, 28, 0, 0, 0, 0, zone),
			time.Date(2026, 12, 31, 23, 59, 59, 0, zone),
			time.Date(2027, 1, 1, 23, 59, 59, 0, zone),
			time.Date(2027, 1, 3, 23, 59, 59, 0, zone),
		} {
			if m.outOfRange(in) {
				t.Errorf("Week 同属 2026-W53 的时间 %v 不应超界", in)
			}
			got := m.effective(in, now)
			if want := time.Date(2026, 12, 28, 0, 0, 0, 0, zone); !got.Equal(want) {
				t.Errorf("Week 2026-W53 输出应恒为周一 %v，%v 得到 %v", want, in, got)
			}
		}
		if !m.outOfRange(time.Date(2026, 12, 27, 23, 59, 59, 0, zone)) {
			t.Error("Week 2026-W52 周日应超界")
		}
		if got, want := m.effective(time.Date(2026, 12, 27, 23, 59, 59, 0, zone), now), time.Date(2026, 12, 28, 0, 0, 0, 0, zone); !got.Equal(want) {
			t.Errorf("Week 低于 min 应夹到 min 的 ISO 周周一 %v，得到 %v", want, got)
		}
		if !m.outOfRange(time.Date(2027, 1, 4, 0, 0, 0, 0, zone)) {
			t.Error("Week 2027-W01 周一应超界")
		}
	})

	t.Run("strict week ranges across iso years", func(t *testing.T) {
		zone := wqfZone()
		min := time.Date(2026, 12, 28, 0, 0, 0, 0, zone) // 2026-W53-1
		max := time.Date(2027, 1, 10, 0, 0, 0, 0, zone)  // 2027-W01-7
		m := wqfModel(DatePickerPrecisionWeek, min, max, nil, now)
		if lo, hi := m.yearRangeFor(now, time.Time{}); lo != 2026 || hi != 2027 {
			t.Errorf("跨年 Week 严格 ISO 周年范围=%d..%d，want 2026..2027", lo, hi)
		}
		if lo, hi := m.isoWeekRange(2026); lo != 53 || hi != 53 {
			t.Errorf("2026 应只 53..53，得到 %d..%d", lo, hi)
		}
		if lo, hi := m.isoWeekRange(2027); lo != 1 || hi != 1 {
			t.Errorf("2027 应只 1..1，得到 %d..%d", lo, hi)
		}
		if got, want := m.effective(time.Date(2027, 1, 1, 9, 0, 0, 0, zone), now), time.Date(2026, 12, 28, 0, 0, 0, 0, zone); !got.Equal(want) {
			t.Errorf("2027-01-01 仍属 ISO 2026-W53，输出应 %v，得到 %v", want, got)
		}
		if got, want := m.effective(time.Date(2027, 1, 10, 9, 0, 0, 0, zone), now), time.Date(2027, 1, 4, 0, 0, 0, 0, zone); !got.Equal(want) {
			t.Errorf("2027-01-10 属 ISO 2027-W01，输出应 %v，得到 %v", want, got)
		}
	})

	t.Run("strict weekday bounds follow ISO weekday", func(t *testing.T) {
		zone := wqfZone()
		min := time.Date(2026, 12, 31, 15, 30, 0, 0, zone) // 2026-W53-4 周四
		max := time.Date(2027, 1, 1, 8, 0, 0, 0, zone)     // 2026-W53-5 周五
		m := wqfModel(DatePickerPrecisionWeekDay, min, max, nil, now)
		if !m.min.Equal(time.Date(2026, 12, 31, 0, 0, 0, 0, zone)) ||
			!m.max.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, zone)) {
			t.Errorf("WeekDay 严格边界应取各自当天 0 点：min=%v max=%v", m.min, m.max)
		}
		if lo, hi := m.yearRangeFor(now, time.Time{}); lo != 2026 || hi != 2026 {
			t.Errorf("WeekDay 严格 ISO 周年范围=%d..%d，want 2026..2026", lo, hi)
		}
		if lo, hi := m.isoWeekRange(2026); lo != 53 || hi != 53 {
			t.Errorf("WeekDay 2026 周范围应 53..53，得到 %d..%d", lo, hi)
		}
		if lo, hi := m.isoWeekDayRange(2026, 53); lo != 4 || hi != 5 {
			t.Errorf("WeekDay W53 星期范围应 4..5（周四..周五），得到 %d..%d", lo, hi)
		}
		if !m.outOfRange(time.Date(2026, 12, 30, 0, 0, 0, 0, zone)) {
			t.Error("WeekDay W53 周三应超界")
		}
		if got, want := m.effective(time.Date(2026, 12, 30, 23, 0, 0, 0, zone), now), time.Date(2026, 12, 31, 0, 0, 0, 0, zone); !got.Equal(want) {
			t.Errorf("WeekDay 低于 min 应夹到 min 当天 0 点 %v，得到 %v", want, got)
		}
		if got, want := m.effective(time.Date(2027, 1, 1, 23, 0, 0, 0, zone), now), time.Date(2027, 1, 1, 0, 0, 0, 0, zone); !got.Equal(want) {
			t.Errorf("WeekDay 输出所选星期当天 0 点 %v，得到 %v", want, got)
		}
		if !m.outOfRange(time.Date(2027, 1, 2, 0, 0, 0, 0, zone)) {
			t.Error("WeekDay W53 周六应超界（max 为周五）")
		}
		if got, want := m.effective(time.Date(2027, 1, 2, 0, 0, 0, 0, zone), now), time.Date(2027, 1, 1, 0, 0, 0, 0, zone); !got.Equal(want) {
			t.Errorf("WeekDay 高于 max 应夹到 max 当天 0 点 %v，得到 %v", want, got)
		}
	})

	t.Run("strict weekday candidate tightening", func(t *testing.T) {
		zone := wqfZone()
		min := time.Date(2026, 1, 1, 0, 0, 0, 0, zone)   // 2026-W01-4 周四
		max := time.Date(2027, 12, 31, 0, 0, 0, 0, zone) // 2027-W52-5 周五
		m := wqfModel(DatePickerPrecisionWeekDay, min, max, nil, now)
		if lo, hi := m.isoWeekRange(2026); lo != 1 || hi != 53 {
			t.Errorf("2026 周范围应 1..53（含 53 周年），得到 %d..%d", lo, hi)
		}
		if lo, hi := m.isoWeekRange(2027); lo != 1 || hi != 52 {
			t.Errorf("2027 周范围应 1..52，得到 %d..%d", lo, hi)
		}
		if lo, hi := m.isoWeekDayRange(2026, 1); lo != 4 || hi != 7 {
			t.Errorf("min 所在周 2026-W01 星期应 4..7（周四..周日），得到 %d..%d", lo, hi)
		}
		if lo, hi := m.isoWeekDayRange(2026, 2); lo != 1 || hi != 7 {
			t.Errorf("非边界周 2026-W02 星期应 1..7，得到 %d..%d", lo, hi)
		}
		if lo, hi := m.isoWeekDayRange(2027, 52); lo != 1 || hi != 5 {
			t.Errorf("max 所在周 2027-W52 星期应 1..5（周一到周五），得到 %d..%d", lo, hi)
		}
	})

	t.Run("strict quarter bounds and linkage", func(t *testing.T) {
		zone := wqfZone()
		min := time.Date(2026, 2, 15, 10, 30, 0, 0, zone) // 2026 Q1
		max := time.Date(2027, 5, 20, 8, 0, 0, 0, zone)   // 2027 Q2
		m := wqfModel(DatePickerPrecisionQuarter, min, max, nil, now)
		if !m.min.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, zone)) ||
			!m.max.Equal(time.Date(2027, 4, 1, 0, 0, 0, 0, zone)) {
			t.Errorf("Quarter 边界应取季度首日：min=%v max=%v", m.min, m.max)
		}
		if lo, hi := m.yearRangeFor(now, time.Time{}); lo != 2026 || hi != 2027 {
			t.Errorf("Quarter 严格公历年范围=%d..%d，want 2026..2027", lo, hi)
		}
		if lo, hi := m.quarterRange(2026); lo != 1 || hi != 4 {
			t.Errorf("2026 季度范围应 1..4，得到 %d..%d", lo, hi)
		}
		if lo, hi := m.quarterRange(2027); lo != 1 || hi != 2 {
			t.Errorf("2027 季度范围应 1..2，得到 %d..%d", lo, hi)
		}
		if got, want := m.effective(time.Date(2026, 3, 31, 23, 59, 0, 0, zone), now), time.Date(2026, 1, 1, 0, 0, 0, 0, zone); !got.Equal(want) {
			t.Errorf("2026-03-31 属 Q1，输出应 %v，得到 %v", want, got)
		}
		if got, want := m.effective(time.Date(2027, 2, 1, 0, 0, 0, 0, zone), now), time.Date(2027, 1, 1, 0, 0, 0, 0, zone); !got.Equal(want) {
			t.Errorf("2027-02-01 属 Q1，输出应 %v，得到 %v", want, got)
		}
		if m.outOfRange(time.Date(2025, 12, 31, 0, 0, 0, 0, zone)) != true {
			t.Error("Quarter 2025 应超界")
		}
		if got, want := m.effective(time.Date(2025, 12, 31, 0, 0, 0, 0, zone), now), time.Date(2026, 1, 1, 0, 0, 0, 0, zone); !got.Equal(want) {
			t.Errorf("Quarter 低于 min 应夹到 2026 Q1 首日 %v，得到 %v", want, got)
		}
		if got, want := m.effective(time.Date(2027, 8, 1, 0, 0, 0, 0, zone), now), time.Date(2027, 4, 1, 0, 0, 0, 0, zone); !got.Equal(want) {
			t.Errorf("Quarter 高于 max 应夹到 2027 Q2 首日 %v，得到 %v", want, got)
		}
	})

	t.Run("cross-year strict quarter ranges", func(t *testing.T) {
		zone := wqfZone()
		min := time.Date(2026, 11, 20, 0, 0, 0, 0, zone) // 2026 Q4
		max := time.Date(2027, 2, 1, 0, 0, 0, 0, zone)   // 2027 Q1
		m := wqfModel(DatePickerPrecisionQuarter, min, max, nil, now)
		if lo, hi := m.quarterRange(2026); lo != 4 || hi != 4 {
			t.Errorf("2026 应只 Q4，得到 %d..%d", lo, hi)
		}
		if lo, hi := m.quarterRange(2027); lo != 1 || hi != 1 {
			t.Errorf("2027 应只 Q1，得到 %d..%d", lo, hi)
		}
		if got, want := m.effective(time.Date(2027, 2, 1, 9, 0, 0, 0, zone), now), time.Date(2027, 1, 1, 0, 0, 0, 0, zone); !got.Equal(want) {
			t.Errorf("跨年 Q1 输出应 %v，得到 %v", want, got)
		}
		if got, want := m.effective(time.Date(2026, 12, 31, 9, 0, 0, 0, zone), now), time.Date(2026, 10, 1, 0, 0, 0, 0, zone); !got.Equal(want) {
			t.Errorf("跨年 Q4 输出应 %v，得到 %v", want, got)
		}
	})

	t.Run("min greater than max collapses to single point", func(t *testing.T) {
		zone := wqfZone()
		min := time.Date(2027, 1, 5, 9, 0, 0, 0, zone)   // 2027-W01-2
		max := time.Date(2026, 12, 30, 9, 0, 0, 0, zone) // 2026-W53-3
		m := wqfModel(DatePickerPrecisionWeek, min, max, nil, now)
		want := time.Date(2027, 1, 4, 0, 0, 0, 0, zone) // 2027-W01 Monday
		if !m.min.Equal(want) || !m.max.Equal(want) {
			t.Errorf("Week min>max 有显式 Min 应收敛到 min 单点 %v：min=%v max=%v", want, m.min, m.max)
		}
		if lo, hi := m.yearRangeFor(now, time.Time{}); lo != 2027 || hi != 2027 {
			t.Errorf("收敛后 ISO 周年范围=%d..%d，want 2027..2027", lo, hi)
		}
		if lo, hi := m.isoWeekRange(2027); lo != 1 || hi != 1 {
			t.Errorf("收敛后周范围=%d..%d，want 1..1", lo, hi)
		}
		// 仅显式 Max 且早于默认 Min（2016）：收敛到 max 的单点。
		earlyMax := time.Date(2010, 5, 6, 9, 0, 0, 0, zone) // 2010-W18-4 周四
		onlyMax := wqfModel(DatePickerPrecisionWeek, time.Time{}, earlyMax, nil, now)
		wantMax := time.Date(2010, 5, 3, 0, 0, 0, 0, zone) // 2010-W18 Monday
		if !onlyMax.min.Equal(wantMax) || !onlyMax.max.Equal(wantMax) {
			t.Errorf("Week 仅 Max 且早于默认 Min 应收敛到 max 单点 %v：min=%v max=%v", wantMax, onlyMax.min, onlyMax.max)
		}
		if got, want := onlyMax.effective(time.Date(2027, 2, 1, 0, 0, 0, 0, zone), now), wantMax; !got.Equal(want) {
			t.Errorf("仅 Max 单点夹取输出 %v，得到 %v", want, got)
		}
		qMin := time.Date(2026, 8, 1, 0, 0, 0, 0, zone) // 2026 Q3
		qMax := time.Date(2026, 2, 1, 0, 0, 0, 0, zone) // 2026 Q1
		qm := wqfModel(DatePickerPrecisionQuarter, qMin, qMax, nil, now)
		wantQ := time.Date(2026, 7, 1, 0, 0, 0, 0, zone)
		if !qm.min.Equal(wantQ) || !qm.max.Equal(wantQ) {
			t.Errorf("Quarter min>max 有显式 Min 应收敛到 Q3 首日 %v：min=%v max=%v", wantQ, qm.min, qm.max)
		}
		if lo, hi := qm.quarterRange(2026); lo != 3 || hi != 3 {
			t.Errorf("收敛后季度范围=%d..%d，want 3..3", lo, hi)
		}
		earlyQMax := time.Date(2000, 5, 1, 9, 0, 0, 0, zone) // 2000 Q2
		qOnlyMax := wqfModel(DatePickerPrecisionQuarter, time.Time{}, earlyQMax, nil, now)
		wantQMax := time.Date(2000, 4, 1, 0, 0, 0, 0, zone)
		if !qOnlyMax.min.Equal(wantQMax) || !qOnlyMax.max.Equal(wantQMax) {
			t.Errorf("Quarter 仅 Max 且早于默认 Min 应收敛到 max 单点 %v：min=%v max=%v", wantQMax, qOnlyMax.min, qOnlyMax.max)
		}
		if lo, hi := qOnlyMax.quarterRange(2000); lo != 2 || hi != 2 {
			t.Errorf("仅 Max 收敛后季度范围=%d..%d，want 2..2", lo, hi)
		}
	})

	t.Run("strict week prefix candidate ranges drive linkage", func(t *testing.T) {
		zone := wqfZone()
		min := time.Date(2026, 12, 28, 0, 0, 0, 0, zone) // 2026-W53-1
		max := time.Date(2027, 1, 10, 0, 0, 0, 0, zone)  // 2027-W01-7
		m := wqfModel(DatePickerPrecisionWeekDay, min, max, nil, now)
		ylo, yhi := m.yearRangeFor(now, time.Time{})
		if got := m.columnValuesAt(0, nil, ylo, yhi, zone); !slices.Equal(got, []int{2026, 2027}) {
			t.Errorf("年列候选=%v，want [2026 2027]", got)
		}
		if got := m.columnValuesAt(1, []int{2026}, ylo, yhi, zone); !slices.Equal(got, []int{53}) {
			t.Errorf("2026 周列候选=%v，want [53]", got)
		}
		if got := m.columnValuesAt(2, []int{2026, 53}, ylo, yhi, zone); !slices.Equal(got, dpTimeIntRange(1, 7)) {
			t.Errorf("2026-W53 星期列候选=%v，want 1..7", got)
		}
		if got := m.columnValuesAt(1, []int{2027}, ylo, yhi, zone); !slices.Equal(got, []int{1}) {
			t.Errorf("2027 周列候选=%v，want [1]", got)
		}
		if got := m.columnValuesAt(2, []int{2027, 1}, ylo, yhi, zone); !slices.Equal(got, dpTimeIntRange(1, 7)) {
			t.Errorf("2027-W01 星期列候选=%v，want 1..7", got)
		}
	})
}

// TestUIUXDatePickerWeekViewColumnsAndOutput 渲染 Week 两列：ISO 周年 / ISO 周
// （53 周与 52 周）、输出 W53 / W52 周一 00:00:00 并保留自定义 location、
// 切年联动夹取、外部 Set 超界夹取写回与回调、ARIA 值。
func TestUIUXDatePickerWeekViewColumnsAndOutput(t *testing.T) {
	withPickerDefaultLocale(t)
	zone := wqfZone()
	min := time.Date(2026, 1, 1, 0, 0, 0, 0, zone)   // 2026-W01-4
	max := time.Date(2027, 12, 31, 0, 0, 0, 0, zone) // 2027-W52-5
	initial := time.Date(2026, 12, 31, 9, 15, 30, 123, zone)
	date := ui.NewSignal(initial)
	var selects int
	var changes []time.Time
	tt := prlNewTester(t, 240, func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionWeek),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	})
	wqfAssertColumns(t, tt, DatePickerPrecisionWeek, [][]string{
		dpRangeNums(2026, 2027),
		dpRangeNums(1, 53),
	})
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 1, 0)
	dpTimeAssertSlider(t, tt, loc().WheelWeek, "53", 0, 52, 52)
	if selects != 0 || len(changes) != 0 || !date.Peek().Equal(initial) {
		t.Fatalf("Week 初始挂载不应回调或写回范围内原值：selects=%d changes=%v date=%v", selects, changes, date.Peek())
	}

	// 外部写入超过 max（2028-03-01）：夹到 max 所在 ISO 周（2027-W52）的周一
	// 2027-12-27 00:00:00（max 是周五，周一早于 max 时刻），写回并回调一次。
	date.Set(time.Date(2028, 3, 1, 10, 0, 0, 0, zone))
	tt.Frame()
	tt.Frame()
	want := time.Date(2027, 12, 27, 0, 0, 0, 0, zone)
	if !date.Peek().Equal(want) || date.Peek().Location() != zone || selects != 1 ||
		len(changes) != 1 || !changes[0].Equal(want) {
		t.Fatalf("外部超 max 应夹到 2027-W52 周一 %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
	}
	wqfAssertColumns(t, tt, DatePickerPrecisionWeek, [][]string{
		dpRangeNums(2026, 2027),
		dpRangeNums(1, 52),
	})
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2027", 0, 1, 1)
	dpTimeAssertSlider(t, tt, loc().WheelWeek, "52", 0, 51, 51)

	// 外部写入低于 min（2025-12-01）：夹到 min 所在 ISO 周（2026-W01）的周一
	// 2025-12-29 00:00:00（早于 min 时刻 2026-01-01，符合上游按 ISO 周输出）。
	date.Set(time.Date(2025, 12, 1, 10, 0, 0, 0, zone))
	tt.Frame()
	tt.Frame()
	want = time.Date(2025, 12, 29, 0, 0, 0, 0, zone)
	if !date.Peek().Equal(want) || selects != 2 || len(changes) != 2 || !changes[1].Equal(want) {
		t.Fatalf("外部低于 min 应夹到 2026-W01 周一 %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
	}
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 1, 0)
	dpTimeAssertSlider(t, tt, loc().WheelWeek, "1", 0, 52, 0)

	// 切 ISO 周年到 2027：周列收紧为 1..52，已选周 1 保留。
	wqfClick(t, tt, "2027")
	want = time.Date(2027, 1, 4, 0, 0, 0, 0, zone)
	if !date.Peek().Equal(want) || selects != 3 || len(changes) != 3 || !changes[2].Equal(want) {
		t.Fatalf("切 ISO 2027 应输出 2027-W01 周一 %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
	}
	wqfAssertColumns(t, tt, DatePickerPrecisionWeek, [][]string{
		dpRangeNums(2026, 2027),
		dpRangeNums(1, 52),
	})
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2027", 0, 1, 1)
	dpTimeAssertSlider(t, tt, loc().WheelWeek, "1", 0, 51, 0)

	// 切回 2026：周列恢复 1..53；点选 W3（索引 2）输出 2026-01-12。
	wqfClick(t, tt, "2026")
	want = time.Date(2025, 12, 29, 0, 0, 0, 0, zone)
	if !date.Peek().Equal(want) || selects != 4 || len(changes) != 4 || !changes[3].Equal(want) {
		t.Fatalf("切回 ISO 2026 应输出 2026-W01 周一 %v：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
	}
	dpTimeAssertSlider(t, tt, loc().WheelWeek, "1", 0, 52, 0)
	wqfClickSlider(t, tt, loc().WheelWeek, 2)
	want = time.Date(2026, 1, 12, 0, 0, 0, 0, zone)
	if !date.Peek().Equal(want) || selects != 5 || len(changes) != 5 || !changes[4].Equal(want) {
		t.Fatalf("点选 2026-W03 应输出周一 %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
	}
	dpTimeAssertSlider(t, tt, loc().WheelWeek, "3", 0, 52, 2)
}

// TestUIUXDatePickerWeekDayViewColumnsAndBoundary 渲染 WeekDay 三列：ISO 周年 /
// 周 / ISO 星期（1=周一..7=周日）、星期边界收紧（min 周四 / max 周五）、选择
// 星期与切年联动、输出星期几 00:00:00 并保留 location。
func TestUIUXDatePickerWeekDayViewColumnsAndBoundary(t *testing.T) {
	withPickerDefaultLocale(t)
	zone := wqfZone()

	t.Run("year switch clamps week and weekday", func(t *testing.T) {
		min := time.Date(2026, 1, 1, 0, 0, 0, 0, zone)   // 2026-W01-4 周四
		max := time.Date(2027, 12, 31, 0, 0, 0, 0, zone) // 2027-W52-5 周五
		initial := time.Date(2026, 12, 31, 9, 15, 30, 0, zone)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionWeekDay),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionWeekDay, [][]string{
			dpRangeNums(2026, 2027),
			dpRangeNums(1, 53),
			dpRangeNums(1, 7),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 1, 0)
		dpTimeAssertSlider(t, tt, loc().WheelWeek, "53", 0, 52, 52)
		dpTimeAssertSlider(t, tt, loc().WheelWeekDay, "4", 0, 6, 3)
		if selects != 0 || len(changes) != 0 || !date.Peek().Equal(initial) {
			t.Fatalf("WeekDay 初始挂载不应回调或写回范围内原值：selects=%d changes=%v date=%v", selects, changes, date.Peek())
		}

		// 选周日（索引 6）：2026-W53-7 = 2027-01-03 00:00:00。
		wqfClickSlider(t, tt, loc().WheelWeekDay, 6)
		want := time.Date(2027, 1, 3, 0, 0, 0, 0, zone)
		if !date.Peek().Equal(want) || date.Peek().Location() != zone || selects != 1 ||
			len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("选周日应输出 2026-W53-7 = %v 并保留 location：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelWeekDay, "7", 0, 6, 6)

		// 切到 2027：周 53 夹到 52；周 52 的星期范围为 1..5（max 周五），
		// 已选周日 7 夹到 5，输出 2027-W52-5 = 2027-12-31 00:00:00。
		wqfClick(t, tt, "2027")
		want = time.Date(2027, 12, 31, 0, 0, 0, 0, zone)
		if !date.Peek().Equal(want) || selects != 2 || len(changes) != 2 || !changes[1].Equal(want) {
			t.Fatalf("切到 2027 应夹为 2027-W52-5 = %v：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
		}
		wqfAssertColumns(t, tt, DatePickerPrecisionWeekDay, [][]string{
			dpRangeNums(2026, 2027),
			dpRangeNums(1, 52),
			dpRangeNums(1, 5),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2027", 0, 1, 1)
		dpTimeAssertSlider(t, tt, loc().WheelWeek, "52", 0, 51, 51)
		dpTimeAssertSlider(t, tt, loc().WheelWeekDay, "5", 0, 4, 4)

		// 外部写入超过 max（2028-01-02 仍属 ISO 2027-W52-7，星期 7 > max 星期 5）
		// 夹到 max 当天 2027-12-31 00:00 并写回、回调一次。
		date.Set(time.Date(2028, 1, 2, 0, 0, 0, 0, zone))
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(want) || selects != 3 || len(changes) != 3 || !changes[2].Equal(want) {
			t.Fatalf("WeekDay 外部超 max 应夹到 max 当天 %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
		}
	})

	t.Run("min/max weekday tighten same ISO week", func(t *testing.T) {
		min := time.Date(2026, 12, 31, 0, 0, 0, 0, zone) // 2026-W53-4 周四
		max := time.Date(2027, 1, 1, 0, 0, 0, 0, zone)   // 2026-W53-5 周五
		initial := time.Date(2026, 12, 31, 9, 15, 30, 0, zone)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionWeekDay),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionWeekDay, [][]string{
			{"2026"},
			{"53"},
			{"4", "5"},
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelWeek, "53", 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelWeekDay, "4", 0, 1, 0)
		if selects != 0 || len(changes) != 0 {
			t.Fatalf("WeekDay 同周范围初始挂载不应回调：selects=%d changes=%v", selects, changes)
		}
		wqfClickSlider(t, tt, loc().WheelWeekDay, 1)
		want := time.Date(2027, 1, 1, 0, 0, 0, 0, zone)
		if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("同周选周五应输出 %v：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelWeekDay, "5", 0, 1, 1)
	})
}

// TestUIUXDatePickerQuarterViewAndPopup 覆盖 Quarter 两列（公历年 / 季度 1..4）
// 的候选、切年 / 切季度联动、输出季度首日 00:00:00 与 location、View 外部
// Set 超界夹取写回、DatePicker 弹层草稿 / 取消回滚 / 确认写回与回调。
func TestUIUXDatePickerQuarterViewAndPopup(t *testing.T) {
	withPickerDefaultLocale(t)
	zone := wqfZone()
	min := time.Date(2026, 2, 15, 10, 30, 0, 0, zone) // 2026 Q1
	max := time.Date(2027, 5, 20, 8, 0, 0, 0, zone)   // 2027 Q2

	t.Run("view linkage and external clamp", func(t *testing.T) {
		initial := time.Date(2026, 3, 31, 23, 59, 58, 123456789, zone)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionQuarter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionQuarter, [][]string{
			dpRangeNums(2026, 2027),
			dpRangeNums(1, 4),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 1, 0)
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "1", 0, 3, 0)
		if selects != 0 || len(changes) != 0 || !date.Peek().Equal(initial) {
			t.Fatalf("Quarter 初始挂载不应回调或写回：selects=%d changes=%v date=%v", selects, changes, date.Peek())
		}

		// 切到 2027：季度范围收紧为 1..2，已选 Q1 保留。
		wqfClick(t, tt, "2027")
		want := time.Date(2027, 1, 1, 0, 0, 0, 0, zone)
		if !date.Peek().Equal(want) || date.Peek().Location() != zone || selects != 1 ||
			len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("切 2027 应输出 2027 Q1 首日 %v 并保留 location：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
		}
		wqfAssertColumns(t, tt, DatePickerPrecisionQuarter, [][]string{
			dpRangeNums(2026, 2027),
			dpRangeNums(1, 2),
		})
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "1", 0, 1, 0)

		// 选 Q2：2027-04-01 00:00:00。
		wqfClickSlider(t, tt, loc().WheelQuarter, 1)
		want = time.Date(2027, 4, 1, 0, 0, 0, 0, zone)
		if !date.Peek().Equal(want) || selects != 2 || len(changes) != 2 || !changes[1].Equal(want) {
			t.Fatalf("选 2027 Q2 应输出 %v：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "2", 0, 1, 1)

		// 切回 2026：季度恢复 1..4，已选 Q2 保留。
		wqfClick(t, tt, "2026")
		want = time.Date(2026, 4, 1, 0, 0, 0, 0, zone)
		if !date.Peek().Equal(want) || selects != 3 || len(changes) != 3 || !changes[2].Equal(want) {
			t.Fatalf("切回 2026 应输出 2026 Q2 首日 %v：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "2", 0, 3, 1)

		// 选 Q4：2026-10-01 00:00:00。
		wqfClickSlider(t, tt, loc().WheelQuarter, 3)
		want = time.Date(2026, 10, 1, 0, 0, 0, 0, zone)
		if !date.Peek().Equal(want) || selects != 4 || len(changes) != 4 || !changes[3].Equal(want) {
			t.Fatalf("选 2026 Q4 应输出 %v：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
		}
		if date.Peek().Hour() != 0 || date.Peek().Minute() != 0 || date.Peek().Second() != 0 || date.Peek().Nanosecond() != 0 {
			t.Errorf("Quarter 输出应归零时分秒纳秒，得到 %v", date.Peek())
		}

		// 外部 Set 超 max（2028-01-15）：夹到 max 所在季度 2027 Q2 首日
		// 2027-04-01 00:00 并写回、回调一次。
		date.Set(time.Date(2028, 1, 15, 12, 0, 0, 0, zone))
		tt.Frame()
		tt.Frame()
		want = time.Date(2027, 4, 1, 0, 0, 0, 0, zone)
		if !date.Peek().Equal(want) || selects != 5 || len(changes) != 5 || !changes[4].Equal(want) {
			t.Fatalf("Quarter 外部超 max 应夹到 2027 Q2 首日 %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2027", 0, 1, 1)
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "2", 0, 1, 1)

		// 外部 Set 低于 min（2025-12-01）：夹到 min 所在季度 2026 Q1 首日
		// 2026-01-01 00:00 并写回、回调一次。
		date.Set(time.Date(2025, 12, 1, 12, 0, 0, 0, zone))
		tt.Frame()
		tt.Frame()
		want = time.Date(2026, 1, 1, 0, 0, 0, 0, zone)
		if !date.Peek().Equal(want) || selects != 6 || len(changes) != 6 || !changes[5].Equal(want) {
			t.Fatalf("Quarter 外部低于 min 应夹到 2026 Q1 首日 %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 1, 0)
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "1", 0, 3, 0)
	})

	t.Run("popup draft cancel confirm", func(t *testing.T) {
		initial := time.Date(2026, 3, 31, 23, 59, 58, 123456789, zone)
		date := ui.NewSignal(initial)
		var selects, confirms, cancels, closes int
		var confirmed []time.Time
		var changes []time.Time
		tt := prlNewTester(t, 600, func() {
			DatePicker(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionQuarter),
				DatePickerTitle("选择季度"),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnConfirm(func(v time.Time) { confirms++; confirmed = append(confirmed, v) }),
				DatePickerOnCancel(func() { cancels++ }),
				DatePickerOnClose(func() { closes++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionQuarter, [][]string{
			dpRangeNums(2026, 2027),
			dpRangeNums(1, 4),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 1, 0)
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "1", 0, 3, 0)
		if !date.Peek().Equal(initial) || selects != 0 || confirms != 0 || cancels != 0 ||
			closes != 0 || len(changes) != 0 {
			t.Fatalf("Quarter 弹层初始应只有草稿、不写回不回调：date=%v selects=%d confirms=%d cancels=%d closes=%d changes=%v",
				date.Peek(), selects, confirms, cancels, closes, changes)
		}

		// 选 Q3：只改草稿，OnChange 一次，value 保持初值。
		wqfClickSlider(t, tt, loc().WheelQuarter, 2)
		draftWant := time.Date(2026, 7, 1, 0, 0, 0, 0, zone)
		if !date.Peek().Equal(initial) || selects != 0 || confirms != 0 || cancels != 0 ||
			len(changes) != 1 || !changes[0].Equal(draftWant) {
			t.Fatalf("Quarter 选 Q3 应只改草稿并 OnChange(%v)：date=%v changes=%v selects=%d confirms=%d",
				draftWant, date.Peek(), changes, selects, confirms)
		}
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "3", 0, 3, 2)

		// 取消：草稿回滚到 value 的有效季度 Q1，不写回、不再触发 OnChange。
		wqfClick(t, tt, loc().Cancel)
		if !date.Peek().Equal(initial) || cancels != 1 || closes != 1 || selects != 0 ||
			confirms != 0 || len(changes) != 1 {
			t.Fatalf("Quarter 取消应回滚草稿且不写回：date=%v cancels=%d closes=%d selects=%d confirms=%d changes=%v",
				date.Peek(), cancels, closes, selects, confirms, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "1", 0, 3, 0)

		// 再选 Q4 并确认：写回 2026-10-01 00:00，OnSelect / OnConfirm / OnClose
		// 各一次，OnChange 不再新增。
		wqfClickSlider(t, tt, loc().WheelQuarter, 3)
		if len(changes) != 2 || !changes[1].Equal(time.Date(2026, 10, 1, 0, 0, 0, 0, zone)) {
			t.Fatalf("Quarter 再选 Q4 应触发第二次 OnChange(2026-10-01)：%v", changes)
		}
		if !date.Peek().Equal(initial) {
			t.Fatalf("确认前 value 应保持初值，得到 %v", date.Peek())
		}
		wqfClick(t, tt, loc().ConfirmPicker)
		want := time.Date(2026, 10, 1, 0, 0, 0, 0, zone)
		if !date.Peek().Equal(want) || date.Peek().Location() != zone || selects != 1 ||
			confirms != 1 || len(confirmed) != 1 || !confirmed[0].Equal(want) ||
			cancels != 1 || closes != 2 || len(changes) != 2 {
			t.Fatalf("Quarter 确认写回/回调异常：date=%v selects=%d confirms=%d confirmed=%v cancels=%d closes=%d changes=%v",
				date.Peek(), selects, confirms, confirmed, cancels, closes, changes)
		}
	})
}

// TestUIUXDatePickerFilterColumnCallsAndCandidates 逐列验证 DatePickerFilter 的
// kind / value / date 参数与候选结果：年、月、日、时、分、秒、周、星期、季度
// 各列均以“当前前缀 + 候选值”按上游 convertStringArrayToDate 规则构造日期
// （含默认月日 1、时分秒 0、ISO 周周一、星期几当天、季度首日），并保留 location。
func TestUIUXDatePickerFilterColumnCallsAndCandidates(t *testing.T) {
	withPickerDefaultLocale(t)
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.Local)
	zone := wqfZone()

	newFilter := func(reject func(DatePickerPrecisionKind, int) bool) (func(DatePickerPrecisionKind, int, time.Time) bool, *[]wqfFilterCall) {
		calls := &[]wqfFilterCall{}
		return func(kind DatePickerPrecisionKind, v int, d time.Time) bool {
			*calls = append(*calls, wqfFilterCall{kind: kind, value: v, date: d})
			return !reject(kind, v)
		}, calls
	}
	assertCall := func(t *testing.T, calls []wqfFilterCall, i int, kind DatePickerPrecisionKind, value int, date time.Time) {
		t.Helper()
		if i >= len(calls) {
			t.Fatalf("filter 第 %d 次调用不存在（共 %d 次）", i, len(calls))
		}
		c := calls[i]
		if c.kind != kind || c.value != value || !c.date.Equal(date) || c.date.Location() != date.Location() {
			t.Errorf("filter 第 %d 次调用：got kind=%q value=%d date=%v(loc=%v)，want kind=%q value=%d date=%v(loc=%v)",
				i, c.kind, c.value, c.date, c.date.Location(), kind, value, date, date.Location())
		}
	}
	assertCandidateList := func(t *testing.T, got, want []int) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("过滤后候选=%v，want %v", got, want)
		}
	}
	mustModel := func(precision DatePickerPrecisionKind, min, max time.Time, filter func(DatePickerPrecisionKind, int, time.Time) bool) datePickerModel {
		return wqfModel(precision, min, max, filter, now)
	}

	t.Run("year", func(t *testing.T) {
		filter, calls := newFilter(func(kind DatePickerPrecisionKind, v int) bool {
			return kind == DatePickerPrecisionYear && v == 2027
		})
		m := mustModel(DatePickerPrecisionYear,
			time.Date(2026, 1, 15, 0, 0, 0, 0, zone),
			time.Date(2028, 3, 20, 0, 0, 0, 0, zone), filter)
		ylo, yhi := m.yearRangeFor(now, time.Time{})
		got := m.columnValuesAt(0, nil, ylo, yhi, zone)
		assertCandidateList(t, got, []int{2026, 2028})
		if len(*calls) != 3 {
			t.Fatalf("年列 filter 应调用 3 次，得到 %d", len(*calls))
		}
		for i, v := range []int{2026, 2027, 2028} {
			assertCall(t, *calls, i, DatePickerPrecisionYear, v, time.Date(v, 1, 1, 0, 0, 0, 0, zone))
		}
	})

	t.Run("month", func(t *testing.T) {
		filter, calls := newFilter(func(kind DatePickerPrecisionKind, v int) bool {
			return kind == DatePickerPrecisionMonth && v == 4
		})
		m := mustModel(DatePickerPrecisionMonth,
			time.Date(2026, 3, 15, 0, 0, 0, 0, zone),
			time.Date(2026, 5, 20, 0, 0, 0, 0, zone), filter)
		ylo, yhi := m.yearRangeFor(now, time.Time{})
		got := m.columnValuesAt(1, []int{2026}, ylo, yhi, zone)
		assertCandidateList(t, got, []int{3, 5})
		if len(*calls) != 3 {
			t.Fatalf("月列 filter 应调用 3 次，得到 %d", len(*calls))
		}
		for i, v := range []int{3, 4, 5} {
			assertCall(t, *calls, i, DatePickerPrecisionMonth, v, time.Date(2026, time.Month(v), 1, 0, 0, 0, 0, zone))
		}
	})

	t.Run("day", func(t *testing.T) {
		filter, calls := newFilter(func(kind DatePickerPrecisionKind, v int) bool {
			return kind == DatePickerPrecisionDay && (v == 17 || v == 18)
		})
		m := mustModel(DatePickerPrecisionDay,
			time.Date(2026, 3, 15, 0, 0, 0, 0, zone),
			time.Date(2026, 4, 10, 0, 0, 0, 0, zone), filter)
		ylo, yhi := m.yearRangeFor(now, time.Time{})
		got := m.columnValuesAt(2, []int{2026, 3}, ylo, yhi, zone)
		assertCandidateList(t, got, append([]int{15, 16}, dpTimeIntRange(19, 31)...))
		if len(*calls) != 17 {
			t.Fatalf("三月日列 filter 应调用 17 次（15..31），得到 %d", len(*calls))
		}
		for i, v := range dpTimeIntRange(15, 31) {
			assertCall(t, *calls, i, DatePickerPrecisionDay, v, time.Date(2026, 3, v, 0, 0, 0, 0, zone))
		}
		*calls = nil
		got = m.columnValuesAt(2, []int{2026, 4}, ylo, yhi, zone)
		assertCandidateList(t, got, dpTimeIntRange(1, 10))
		if len(*calls) != 10 {
			t.Fatalf("四月日列 filter 应调用 10 次（1..10），得到 %d", len(*calls))
		}
		for i, v := range dpTimeIntRange(1, 10) {
			assertCall(t, *calls, i, DatePickerPrecisionDay, v, time.Date(2026, 4, v, 0, 0, 0, 0, zone))
		}
	})

	t.Run("hour", func(t *testing.T) {
		filter, calls := newFilter(func(kind DatePickerPrecisionKind, v int) bool {
			return kind == DatePickerPrecisionHour && (v == 11 || v == 23)
		})
		m := mustModel(DatePickerPrecisionHour,
			time.Date(2026, 3, 15, 10, 30, 0, 0, zone),
			time.Date(2026, 4, 10, 8, 45, 0, 0, zone), filter)
		ylo, yhi := m.yearRangeFor(now, time.Time{})
		got := m.columnValuesAt(3, []int{2026, 3, 15}, ylo, yhi, zone)
		assertCandidateList(t, got, append([]int{10}, dpTimeIntRange(12, 22)...))
		if len(*calls) != 14 {
			t.Fatalf("min 日时列 filter 应调用 14 次（10..23），得到 %d", len(*calls))
		}
		for i, v := range dpTimeIntRange(10, 23) {
			assertCall(t, *calls, i, DatePickerPrecisionHour, v, time.Date(2026, 3, 15, v, 0, 0, 0, zone))
		}
		*calls = nil
		got = m.columnValuesAt(3, []int{2026, 4, 10}, ylo, yhi, zone)
		assertCandidateList(t, got, dpTimeIntRange(0, 8))
		if len(*calls) != 9 {
			t.Fatalf("max 日时列 filter 应调用 9 次（0..8），得到 %d", len(*calls))
		}
		assertCall(t, *calls, 0, DatePickerPrecisionHour, 0, time.Date(2026, 4, 10, 0, 0, 0, 0, zone))
		assertCall(t, *calls, 8, DatePickerPrecisionHour, 8, time.Date(2026, 4, 10, 8, 0, 0, 0, zone))
	})

	t.Run("minute", func(t *testing.T) {
		filter, calls := newFilter(func(kind DatePickerPrecisionKind, v int) bool {
			return kind == DatePickerPrecisionMinute && v == 31
		})
		m := mustModel(DatePickerPrecisionMinute,
			time.Date(2026, 3, 15, 10, 30, 0, 0, zone),
			time.Date(2026, 4, 10, 8, 45, 0, 0, zone), filter)
		ylo, yhi := m.yearRangeFor(now, time.Time{})
		got := m.columnValuesAt(4, []int{2026, 3, 15, 10}, ylo, yhi, zone)
		assertCandidateList(t, got, append([]int{30}, dpTimeIntRange(32, 59)...))
		if len(*calls) != 30 {
			t.Fatalf("分列 filter 应调用 30 次（30..59），得到 %d", len(*calls))
		}
		assertCall(t, *calls, 0, DatePickerPrecisionMinute, 30, time.Date(2026, 3, 15, 10, 30, 0, 0, zone))
		assertCall(t, *calls, 29, DatePickerPrecisionMinute, 59, time.Date(2026, 3, 15, 10, 59, 0, 0, zone))
	})

	t.Run("second", func(t *testing.T) {
		filter, calls := newFilter(func(kind DatePickerPrecisionKind, v int) bool {
			return kind == DatePickerPrecisionSecond && v == 16
		})
		m := mustModel(DatePickerPrecisionSecond,
			time.Date(2026, 3, 15, 10, 30, 15, 0, zone),
			time.Date(2026, 4, 10, 8, 45, 45, 0, zone), filter)
		ylo, yhi := m.yearRangeFor(now, time.Time{})
		got := m.columnValuesAt(5, []int{2026, 3, 15, 10, 30}, ylo, yhi, zone)
		assertCandidateList(t, got, append([]int{15}, dpTimeIntRange(17, 59)...))
		if len(*calls) != 45 {
			t.Fatalf("秒列 filter 应调用 45 次（15..59），得到 %d", len(*calls))
		}
		assertCall(t, *calls, 0, DatePickerPrecisionSecond, 15, time.Date(2026, 3, 15, 10, 30, 15, 0, zone))
		assertCall(t, *calls, 44, DatePickerPrecisionSecond, 59, time.Date(2026, 3, 15, 10, 30, 59, 0, zone))
	})

	t.Run("week", func(t *testing.T) {
		filter, calls := newFilter(func(kind DatePickerPrecisionKind, v int) bool {
			switch kind {
			case DatePickerPrecisionYear:
				return v == 2027
			case DatePickerPrecisionWeek:
				return v == 1 || v == 53
			}
			return false
		})
		m := mustModel(DatePickerPrecisionWeek,
			time.Date(2026, 1, 1, 0, 0, 0, 0, zone), // 2026-W01-4
			time.Date(2027, 12, 31, 0, 0, 0, 0, zone), filter)
		ylo, yhi := m.yearRangeFor(now, time.Time{})
		got := m.columnValuesAt(0, nil, ylo, yhi, zone)
		assertCandidateList(t, got, []int{2026})
		if len(*calls) != 2 {
			t.Fatalf("Week 年列 filter 应调用 2 次，得到 %d", len(*calls))
		}
		assertCall(t, *calls, 0, DatePickerPrecisionYear, 2026, time.Date(2025, 12, 29, 0, 0, 0, 0, zone))
		assertCall(t, *calls, 1, DatePickerPrecisionYear, 2027, time.Date(2027, 1, 4, 0, 0, 0, 0, zone))
		*calls = nil
		got = m.columnValuesAt(1, []int{2026}, ylo, yhi, zone)
		assertCandidateList(t, got, dpTimeIntRange(2, 52))
		if len(*calls) != 53 {
			t.Fatalf("Week 周列 filter 应调用 53 次（1..53），得到 %d", len(*calls))
		}
		for i, v := range dpTimeIntRange(1, 53) {
			want := time.Date(2025, 12, 29, 0, 0, 0, 0, zone).AddDate(0, 0, (v-1)*7)
			assertCall(t, *calls, i, DatePickerPrecisionWeek, v, want)
		}
	})

	t.Run("week-day", func(t *testing.T) {
		filter, calls := newFilter(func(kind DatePickerPrecisionKind, v int) bool {
			return kind == DatePickerPrecisionWeekDay && v == 7
		})
		m := mustModel(DatePickerPrecisionWeekDay,
			time.Date(2026, 1, 1, 0, 0, 0, 0, zone), // 2026-W01-4
			time.Date(2027, 12, 31, 0, 0, 0, 0, zone), filter)
		ylo, yhi := m.yearRangeFor(now, time.Time{})
		got := m.columnValuesAt(0, nil, ylo, yhi, zone)
		assertCandidateList(t, got, []int{2026, 2027})
		assertCall(t, *calls, 0, DatePickerPrecisionYear, 2026, time.Date(2025, 12, 29, 0, 0, 0, 0, zone))
		assertCall(t, *calls, 1, DatePickerPrecisionYear, 2027, time.Date(2027, 1, 4, 0, 0, 0, 0, zone))
		*calls = nil
		got = m.columnValuesAt(1, []int{2026}, ylo, yhi, zone)
		assertCandidateList(t, got, dpTimeIntRange(1, 53))
		if len(*calls) != 53 {
			t.Fatalf("WeekDay 周列 filter 应调用 53 次，得到 %d", len(*calls))
		}
		assertCall(t, *calls, 52, DatePickerPrecisionWeek, 53, time.Date(2026, 12, 28, 0, 0, 0, 0, zone))
		*calls = nil
		got = m.columnValuesAt(2, []int{2026, 53}, ylo, yhi, zone)
		assertCandidateList(t, got, dpTimeIntRange(1, 6))
		if len(*calls) != 7 {
			t.Fatalf("WeekDay W53 星期列 filter 应调用 7 次，得到 %d", len(*calls))
		}
		for i, v := range dpTimeIntRange(1, 7) {
			assertCall(t, *calls, i, DatePickerPrecisionWeekDay, v, time.Date(2026, 12, 28, 0, 0, 0, 0, zone).AddDate(0, 0, v-1))
		}
		// min 所在周（2026-W01）从 min 的 ISO 星期几（周四=4）起：4..7，过滤 7。
		*calls = nil
		got = m.columnValuesAt(2, []int{2026, 1}, ylo, yhi, zone)
		assertCandidateList(t, got, []int{4, 5, 6})
		if len(*calls) != 4 {
			t.Fatalf("WeekDay min 周星期列 filter 应调用 4 次（4..7），得到 %d", len(*calls))
		}
		assertCall(t, *calls, 0, DatePickerPrecisionWeekDay, 4, time.Date(2026, 1, 1, 0, 0, 0, 0, zone))
		assertCall(t, *calls, 3, DatePickerPrecisionWeekDay, 7, time.Date(2026, 1, 4, 0, 0, 0, 0, zone))
	})

	t.Run("quarter", func(t *testing.T) {
		filter, calls := newFilter(func(kind DatePickerPrecisionKind, v int) bool {
			return kind == DatePickerPrecisionQuarter && v == 4
		})
		m := mustModel(DatePickerPrecisionQuarter,
			time.Date(2026, 2, 15, 0, 0, 0, 0, zone),
			time.Date(2027, 5, 20, 0, 0, 0, 0, zone), filter)
		ylo, yhi := m.yearRangeFor(now, time.Time{})
		got := m.columnValuesAt(0, nil, ylo, yhi, zone)
		assertCandidateList(t, got, []int{2026, 2027})
		if len(*calls) != 2 {
			t.Fatalf("Quarter 年列 filter 应调用 2 次，得到 %d", len(*calls))
		}
		assertCall(t, *calls, 0, DatePickerPrecisionYear, 2026, time.Date(2026, 1, 1, 0, 0, 0, 0, zone))
		assertCall(t, *calls, 1, DatePickerPrecisionYear, 2027, time.Date(2027, 1, 1, 0, 0, 0, 0, zone))
		*calls = nil
		got = m.columnValuesAt(1, []int{2026}, ylo, yhi, zone)
		assertCandidateList(t, got, []int{1, 2, 3})
		if len(*calls) != 4 {
			t.Fatalf("2026 季度列 filter 应调用 4 次，得到 %d", len(*calls))
		}
		for i, q := range []int{1, 2, 3, 4} {
			assertCall(t, *calls, i, DatePickerPrecisionQuarter, q, time.Date(2026, time.Month((q-1)*3+1), 1, 0, 0, 0, 0, zone))
		}
		*calls = nil
		got = m.columnValuesAt(1, []int{2027}, ylo, yhi, zone)
		assertCandidateList(t, got, []int{1, 2})
		if len(*calls) != 2 {
			t.Fatalf("2027 季度列 filter 应调用 2 次（upper 收紧到 Q2），得到 %d", len(*calls))
		}
		assertCall(t, *calls, 0, DatePickerPrecisionQuarter, 1, time.Date(2027, 1, 1, 0, 0, 0, 0, zone))
		assertCall(t, *calls, 1, DatePickerPrecisionQuarter, 2, time.Date(2027, 4, 1, 0, 0, 0, 0, zone))
	})

	t.Run("leap year day range", func(t *testing.T) {
		calls := &[]wqfFilterCall{}
		filter := func(kind DatePickerPrecisionKind, v int, d time.Time) bool {
			*calls = append(*calls, wqfFilterCall{kind: kind, value: v, date: d})
			return kind != DatePickerPrecisionDay || d.Month() != time.February || v != 29
		}
		m := mustModel(DatePickerPrecisionDay,
			time.Date(2024, 2, 1, 0, 0, 0, 0, zone),
			time.Date(2024, 3, 31, 0, 0, 0, 0, zone), filter)
		ylo, yhi := m.yearRangeFor(now, time.Time{})
		got := m.columnValuesAt(2, []int{2024, 2}, ylo, yhi, zone)
		assertCandidateList(t, got, dpTimeIntRange(1, 28))
		if len(*calls) != 29 {
			t.Fatalf("闰年 2 月日列原始范围应 1..29（调用 29 次），得到 %d", len(*calls))
		}
		assertCall(t, *calls, 0, DatePickerPrecisionDay, 1, time.Date(2024, 2, 1, 0, 0, 0, 0, zone))
		assertCall(t, *calls, 28, DatePickerPrecisionDay, 29, time.Date(2024, 2, 29, 0, 0, 0, 0, zone))
		*calls = nil
		got = m.columnValuesAt(2, []int{2024, 3}, ylo, yhi, zone)
		assertCandidateList(t, got, dpTimeIntRange(1, 31))
		if len(*calls) != 31 {
			t.Fatalf("2024 年 3 月日列应 1..31（调用 31 次），得到 %d", len(*calls))
		}
		assertCall(t, *calls, 28, DatePickerPrecisionDay, 29, time.Date(2024, 3, 29, 0, 0, 0, 0, zone))
	})

	t.Run("nil filter keeps full range", func(t *testing.T) {
		m := mustModel(DatePickerPrecisionDay,
			time.Date(2026, 3, 15, 0, 0, 0, 0, zone),
			time.Date(2026, 4, 10, 0, 0, 0, 0, zone), nil)
		ylo, yhi := m.yearRangeFor(now, time.Time{})
		if got := m.columnValuesAt(2, []int{2026, 3}, ylo, yhi, zone); !slices.Equal(got, dpTimeIntRange(15, 31)) {
			t.Errorf("nil filter 时三月日列应保持 15..31，得到 %v", got)
		}
		if got := m.columnValuesAt(2, []int{2026, 4}, ylo, yhi, zone); !slices.Equal(got, dpTimeIntRange(1, 10)) {
			t.Errorf("nil filter 时四月日列应保持 1..10，得到 %v", got)
		}
	})
}

// TestUIUXDatePickerFilterDayViewInteraction 覆盖 Day 精度日列过滤（只保留奇数
// 日）：初值 3 月 20 日被过滤 → 构建期静默夹到 21 日（保留时分秒）、无回调；
// 候选列 / 无障碍范围按过滤后集合；点选 23 日、切 4 月夹到 9 日、切回 3 月
// 夹到 15 日，写回值、OnSelect / OnChange 与滚轮联动均正确。
func TestUIUXDatePickerFilterDayViewInteraction(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 0, 0, 0, 0, tz)
	max := time.Date(2026, 4, 10, 0, 0, 0, 0, tz)
	initial := time.Date(2026, 3, 20, 9, 15, 30, 0, tz)
	date := ui.NewSignal(initial)
	var selects int
	var changes []time.Time
	var seenKinds []DatePickerPrecisionKind
	filter := func(kind DatePickerPrecisionKind, v int, _ time.Time) bool {
		seenKinds = append(seenKinds, kind)
		if kind == DatePickerPrecisionDay {
			return v%2 == 1
		}
		return true
	}
	tt := prlNewTester(t, 240, func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionDay),
			DatePickerFilter(filter),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	})
	if !slices.Contains(seenKinds, DatePickerPrecisionDay) || !slices.Contains(seenKinds, DatePickerPrecisionMonth) {
		t.Errorf("filter 应收到 Month / Day 列调用，实际 kinds=%v", seenKinds)
	}
	oddMarch := []string{"15", "17", "19", "21", "23", "25", "27", "29", "31"}
	wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{{"2026"}, {"3", "4"}, oddMarch})
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 0, 0)
	dpTimeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 1, 0)
	dpTimeAssertSlider(t, tt, loc().WheelDay, "21", 0, 8, 3)
	// 构建期静默夹取：初值 20 日被过滤 → 21 日，时分秒 09:15:30 保留，无回调。
	wantSnap := time.Date(2026, 3, 21, 9, 15, 30, 0, tz)
	if !date.Peek().Equal(wantSnap) || selects != 0 || len(changes) != 0 {
		t.Fatalf("Day 过滤初值应静默夹到 %v 且不回调：date=%v selects=%d changes=%v", wantSnap, date.Peek(), selects, changes)
	}

	// 点选 23 日：写回 3 月 23 日 09:15:30。
	wqfClick(t, tt, "23")
	want := time.Date(2026, 3, 23, 9, 15, 30, 0, tz)
	if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
		t.Fatalf("点选过滤后 23 日应写回 %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
	}
	dpTimeAssertSlider(t, tt, loc().WheelDay, "23", 0, 8, 4)

	// 切 4 月：4 月候选为奇数 1,3,5,7,9；已选 23 无更大候选 → 取末项 9。
	wqfClick(t, tt, "4")
	want = time.Date(2026, 4, 9, 9, 15, 30, 0, tz)
	if !date.Peek().Equal(want) || selects != 2 || len(changes) != 2 || !changes[1].Equal(want) {
		t.Fatalf("切 4 月应夹到过滤后末项 9 日 %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
	}
	wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{{"2026"}, {"3", "4"}, {"1", "3", "5", "7", "9"}})
	dpTimeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 1, 1)
	dpTimeAssertSlider(t, tt, loc().WheelDay, "9", 0, 4, 4)

	// 切回 3 月：3 月奇数 15..31；已选 9 小于最小候选 → 夹到 15。
	wqfClick(t, tt, "3")
	want = time.Date(2026, 3, 15, 9, 15, 30, 0, tz)
	if !date.Peek().Equal(want) || selects != 3 || len(changes) != 3 || !changes[2].Equal(want) {
		t.Fatalf("切回 3 月应夹到过滤后首项 15 日 %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
	}
	dpTimeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 1, 0)
	dpTimeAssertSlider(t, tt, loc().WheelDay, "15", 0, 8, 0)
}

// TestUIUXDatePickerFilterWeekPopupDraftCancelConfirm 覆盖 Week 弹层的 filter：
// 年列过滤掉 2027、周列过滤掉 W53；初值 2026-W53 在草稿中夹到 W52（2026-12-21
// 00:00:00），value 不动且挂载不触发 OnChange；Home 到 W1（2025-12-29，早于
// min 时刻但同属 ISO 2026-W01）、取消回滚、再选 W1 确认写回并回调。
func TestUIUXDatePickerFilterWeekPopupDraftCancelConfirm(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 1, 1, 0, 0, 0, 0, tz) // 2026-W01-4 周四
	max := time.Date(2027, 12, 31, 0, 0, 0, 0, tz)
	initial := time.Date(2026, 12, 31, 9, 15, 30, 0, tz) // 2026-W53-4
	date := ui.NewSignal(initial)
	var filterCalls []wqfFilterCall
	filter := func(kind DatePickerPrecisionKind, v int, d time.Time) bool {
		filterCalls = append(filterCalls, wqfFilterCall{kind: kind, value: v, date: d})
		switch kind {
		case DatePickerPrecisionYear:
			return v == 2026
		case DatePickerPrecisionWeek:
			return v != 53
		}
		return true
	}
	var selects, confirms, cancels, closes int
	var confirmed []time.Time
	var changes []time.Time
	var labelCalls []prlDateCall
	render := DatePickerRenderLabel(func(kind DatePickerPrecisionKind, value int) ui.Element {
		labelCalls = append(labelCalls, prlDateCall{kind: kind, value: value})
		if kind == DatePickerPrecisionYear {
			return ui.Text(fmt.Sprintf("%d年", value))
		}
		return ui.Text(fmt.Sprintf("第%d周", value))
	})
	tt := prlNewTester(t, 600, func() {
		DatePicker(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionWeek),
			DatePickerTitle("选择周"),
			DatePickerFilter(filter),
			render,
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnConfirm(func(v time.Time) { confirms++; confirmed = append(confirmed, v) }),
			DatePickerOnCancel(func() { cancels++ }),
			DatePickerOnClose(func() { closes++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	})
	weekLabels := make([]string, 52)
	for i := 1; i <= 52; i++ {
		weekLabels[i-1] = fmt.Sprintf("第%d周", i)
	}
	wqfAssertColumns(t, tt, DatePickerPrecisionWeek, [][]string{
		{"2026年"},
		weekLabels,
	})
	if got := prlDateCallValues(labelCalls, DatePickerPrecisionYear); !slices.Equal(got, []int{2026}) {
		t.Errorf("Week 过滤后年列 RenderLabel 只应对保留的 2026 调用，got=%v", got)
	}
	if got := prlDateCallValues(labelCalls, DatePickerPrecisionWeek); !slices.Equal(got, dpTimeIntRange(1, 52)) {
		t.Errorf("Week 过滤后周列 RenderLabel 值=%v，want 1..52（不含被过滤的 53）", got)
	}
	for _, c := range labelCalls {
		if c.kind != DatePickerPrecisionYear && c.kind != DatePickerPrecisionWeek {
			t.Errorf("Week 精度 RenderLabel 收到未支持 kind %q", c.kind)
		}
	}
	for _, text := range []string{"2026年", "第1周", "第52周"} {
		if !tt.HasExactText(text) {
			t.Errorf("过滤 + 自定义标签 %q 不可见：%q", text, tt.Texts())
		}
	}
	for _, text := range []string{"2027年", "第53周", "2026", "52"} {
		if tt.HasExactText(text) {
			t.Errorf("不应出现被过滤 / 被自定义标签替换的旧文本 %q：%q", text, tt.Texts())
		}
	}
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 0, 0)
	dpTimeAssertSlider(t, tt, loc().WheelWeek, "52", 0, 51, 51)
	if !date.Peek().Equal(initial) || selects != 0 || confirms != 0 || cancels != 0 ||
		closes != 0 || len(changes) != 0 {
		t.Fatalf("Week 过滤初值应只进草稿（夹到 W52）且挂载不回调：date=%v selects=%d confirms=%d cancels=%d closes=%d changes=%v",
			date.Peek(), selects, confirms, cancels, closes, changes)
	}
	foundYearReject, foundWeekReject, foundWeek1 := false, false, false
	for _, c := range filterCalls {
		switch {
		case c.kind == DatePickerPrecisionYear && c.value == 2027:
			foundYearReject = c.date.Equal(time.Date(2027, 1, 4, 0, 0, 0, 0, tz))
		case c.kind == DatePickerPrecisionWeek && c.value == 53:
			foundWeekReject = c.date.Equal(time.Date(2026, 12, 28, 0, 0, 0, 0, tz))
		case c.kind == DatePickerPrecisionWeek && c.value == 1:
			foundWeek1 = c.date.Equal(time.Date(2025, 12, 29, 0, 0, 0, 0, tz))
		}
	}
	if !foundYearReject || !foundWeekReject || !foundWeek1 {
		t.Errorf("Week filter 调用参数不符：year2027=%v week53=%v week1=%v calls=%v", foundYearReject, foundWeekReject, foundWeek1, filterCalls)
	}
	for _, c := range filterCalls {
		if c.kind != DatePickerPrecisionYear && c.kind != DatePickerPrecisionWeek {
			t.Errorf("Week 精度 filter 不应收到 kind %q", c.kind)
		}
	}

	// Home 到 W1：草稿变为 2026-W01 周一 2025-12-29 00:00（早于 min 时刻），
	// OnChange 一次；确认前 value 仍为初值。
	wqfKey(t, tt, loc().WheelWeek, ui.KeyHome)
	draftWant := time.Date(2025, 12, 29, 0, 0, 0, 0, tz)
	if !date.Peek().Equal(initial) || len(changes) != 1 || !changes[0].Equal(draftWant) ||
		selects != 0 || confirms != 0 {
		t.Fatalf("Home 到 W1 应只改草稿为 %v 并 OnChange 一次：date=%v changes=%v selects=%d confirms=%d",
			draftWant, date.Peek(), changes, selects, confirms)
	}
	dpTimeAssertSlider(t, tt, loc().WheelWeek, "1", 0, 51, 0)

	// 取消：草稿回滚到初值对应的过滤有效值（2026-W52 周一 2026-12-21），
	// 不写回、不再 OnChange。
	wqfClick(t, tt, loc().Cancel)
	if !date.Peek().Equal(initial) || cancels != 1 || closes != 1 || selects != 0 ||
		confirms != 0 || len(changes) != 1 {
		t.Fatalf("取消应回滚草稿且不写回：date=%v cancels=%d closes=%d selects=%d confirms=%d changes=%v",
			date.Peek(), cancels, closes, selects, confirms, changes)
	}
	dpTimeAssertSlider(t, tt, loc().WheelWeek, "52", 0, 51, 51)

	// 再 Home 到 W1 并确认：写回 2025-12-29 00:00（ISO 2026-W01 周一，与
	// min=2026-01-01 同属一周，对齐上游 ISO 周输出）；OnSelect/OnConfirm/OnClose
	// 各一次，OnChange 不新增。
	wqfKey(t, tt, loc().WheelWeek, ui.KeyHome)
	if len(changes) != 2 || !changes[1].Equal(draftWant) {
		t.Fatalf("取消后再 Home 应触发第二次 OnChange(%v)：%v", draftWant, changes)
	}
	wqfClick(t, tt, loc().ConfirmPicker)
	if !date.Peek().Equal(draftWant) || date.Peek().Location() != tz || selects != 1 ||
		confirms != 1 || len(confirmed) != 1 || !confirmed[0].Equal(draftWant) ||
		cancels != 1 || closes != 2 || len(changes) != 2 {
		t.Fatalf("Week 过滤确认异常：date=%v selects=%d confirms=%d confirmed=%v cancels=%d closes=%d changes=%v",
			date.Peek(), selects, confirms, confirmed, cancels, closes, changes)
	}
}

// TestUIUXDatePickerFilterWeekDayViewInteraction 覆盖 WeekDay 的星期列过滤（排除
// 周三）：初值 2026-W53-3 静默夹到周四（2026-12-31 00:00），候选列为过滤后的
// 1,2,4,5,6,7；点选周六、切到 2027 时周与星期联动并输出星期几 00:00:00。
func TestUIUXDatePickerFilterWeekDayViewInteraction(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 12, 28, 0, 0, 0, 0, tz)       // 2026-W53-1
	max := time.Date(2027, 1, 10, 0, 0, 0, 0, tz)        // 2027-W01-7
	initial := time.Date(2026, 12, 30, 9, 15, 30, 0, tz) // 2026-W53-3 周三
	date := ui.NewSignal(initial)
	var selects int
	var changes []time.Time
	filter := func(kind DatePickerPrecisionKind, v int, _ time.Time) bool {
		if kind == DatePickerPrecisionWeekDay {
			return v != 3
		}
		return true
	}
	tt := prlNewTester(t, 240, func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionWeekDay),
			DatePickerFilter(filter),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	})
	// 初值周三被过滤 → 夹到下一个候选周四 2026-12-31 00:00:00，构建期静默写回。
	wantSnap := time.Date(2026, 12, 31, 0, 0, 0, 0, tz)
	if !date.Peek().Equal(wantSnap) || selects != 0 || len(changes) != 0 {
		t.Fatalf("WeekDay 过滤初值应静默夹到周四 %v 且不回调：date=%v selects=%d changes=%v", wantSnap, date.Peek(), selects, changes)
	}
	wqfAssertColumns(t, tt, DatePickerPrecisionWeekDay, [][]string{
		{"2026", "2027"},
		{"53"},
		{"1", "2", "4", "5", "6", "7"},
	})
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 1, 0)
	dpTimeAssertSlider(t, tt, loc().WheelWeek, "53", 0, 0, 0)
	dpTimeAssertSlider(t, tt, loc().WheelWeekDay, "4", 0, 5, 2)

	// 点选周六（过滤后索引 4，值 6）：2026-W53-6 = 2027-01-02 00:00:00。
	wqfClickSlider(t, tt, loc().WheelWeekDay, 4)
	want := time.Date(2027, 1, 2, 0, 0, 0, 0, tz)
	if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
		t.Fatalf("过滤后点选周六应输出 %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
	}
	dpTimeAssertSlider(t, tt, loc().WheelWeekDay, "6", 0, 5, 4)

	// 切到 2027：周 53 夹到 1（2027 仅 W01），星期 6 保留，输出 2027-W01-6 =
	// 2027-01-09 00:00:00。
	wqfClick(t, tt, "2027")
	want = time.Date(2027, 1, 9, 0, 0, 0, 0, tz)
	if !date.Peek().Equal(want) || selects != 2 || len(changes) != 2 || !changes[1].Equal(want) {
		t.Fatalf("切到 2027 应输出 2027-W01-6 = %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
	}
	wqfAssertColumns(t, tt, DatePickerPrecisionWeekDay, [][]string{
		{"2026", "2027"},
		{"1"},
		{"1", "2", "4", "5", "6", "7"},
	})
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2027", 0, 1, 1)
	dpTimeAssertSlider(t, tt, loc().WheelWeek, "1", 0, 0, 0)
	dpTimeAssertSlider(t, tt, loc().WheelWeekDay, "6", 0, 5, 4)
}

// TestUIUXDatePickerFilterQuarterWithRenderLabel 覆盖 Quarter 的季度列过滤 +
// RenderLabel 配合：只对过滤后的候选调用 RenderLabel（2026 季度列只渲染 2/3，
// 2027 只渲染 2）；初值 Q1 静默夹到 Q2；点选与切年联动、ARIA 仍为原始数值。
func TestUIUXDatePickerFilterQuarterWithRenderLabel(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 2, 15, 0, 0, 0, 0, tz)
	max := time.Date(2027, 5, 20, 0, 0, 0, 0, tz)
	initial := time.Date(2026, 3, 31, 9, 15, 30, 0, tz)
	date := ui.NewSignal(initial)
	var selects int
	var changes []time.Time
	var calls []prlDateCall
	filter := func(kind DatePickerPrecisionKind, v int, _ time.Time) bool {
		if kind == DatePickerPrecisionQuarter {
			return v == 2 || v == 3
		}
		return true
	}
	render := DatePickerRenderLabel(func(kind DatePickerPrecisionKind, value int) ui.Element {
		calls = append(calls, prlDateCall{kind: kind, value: value})
		switch kind {
		case DatePickerPrecisionYear:
			return ui.Text(fmt.Sprintf("%d-Y", value))
		case DatePickerPrecisionQuarter:
			return ui.Text(fmt.Sprintf("%d-Q", value))
		default:
			return ui.Text(fmt.Sprintf("%d-OTHER", value))
		}
	})
	tt := prlNewTester(t, 240, func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionQuarter),
			DatePickerFilter(filter),
			render,
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	})
	// 初值 2026 Q1 被过滤 → 静默夹到 Q2 首日 2026-04-01 00:00:00。
	wantSnap := time.Date(2026, 4, 1, 0, 0, 0, 0, tz)
	if !date.Peek().Equal(wantSnap) || selects != 0 || len(changes) != 0 {
		t.Fatalf("Quarter 过滤初值应静默夹到 Q2 首日 %v 且不回调：date=%v selects=%d changes=%v", wantSnap, date.Peek(), selects, changes)
	}
	if got := prlDateCallValues(calls, DatePickerPrecisionYear); !slices.Equal(got, []int{2026, 2027}) {
		t.Errorf("年列 RenderLabel 值=%v，want [2026 2027]", got)
	}
	if got := prlDateCallValues(calls, DatePickerPrecisionQuarter); !slices.Equal(got, []int{2, 3}) {
		t.Errorf("季度列 RenderLabel 应只对过滤后的 2/3 调用，got=%v", got)
	}
	for _, c := range calls {
		if c.kind == DatePickerPrecisionQuarter && c.value != 2 && c.value != 3 {
			t.Errorf("RenderLabel 不应收到被过滤的季度 %d", c.value)
		}
		if c.kind != DatePickerPrecisionYear && c.kind != DatePickerPrecisionQuarter {
			t.Errorf("Quarter 精度 RenderLabel 收到未支持 kind %q", c.kind)
		}
	}
	wqfAssertColumns(t, tt, DatePickerPrecisionQuarter, [][]string{
		{"2026-Y", "2027-Y"},
		{"2-Q", "3-Q"},
	})
	for _, text := range []string{"2026-Y", "2027-Y", "2-Q", "3-Q"} {
		if !tt.HasExactText(text) {
			t.Errorf("过滤 + 自定义标签 %q 不可见：%q", text, tt.Texts())
		}
	}
	for _, text := range []string{"1-Q", "4-Q", "2026", "2027", "2", "3"} {
		if tt.HasExactText(text) {
			t.Errorf("不应出现被过滤 / 被自定义标签替换的旧文本 %q：%q", text, tt.Texts())
		}
	}
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 1, 0)
	dpTimeAssertSlider(t, tt, loc().WheelQuarter, "2", 0, 1, 0)

	// 点选 2026 Q3。
	wqfClick(t, tt, "3-Q")
	want := time.Date(2026, 7, 1, 0, 0, 0, 0, tz)
	if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
		t.Fatalf("点选 3-Q 应输出 2026-07-01 并回调一次：date=%v want=%v selects=%d changes=%v", date.Peek(), want, selects, changes)
	}
	dpTimeAssertSlider(t, tt, loc().WheelQuarter, "3", 0, 1, 1)

	// 切到 2027：原始季度 1..2 被过滤为 [2]，已选 Q3 无更大候选 → 取末项 Q2。
	wqfClick(t, tt, "2027-Y")
	want = time.Date(2027, 4, 1, 0, 0, 0, 0, tz)
	if !date.Peek().Equal(want) || selects != 2 || len(changes) != 2 || !changes[1].Equal(want) {
		t.Fatalf("切到 2027 应夹到过滤后唯一 Q2 = %v 并回调一次：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
	}
	wqfAssertColumns(t, tt, DatePickerPrecisionQuarter, [][]string{
		{"2026-Y", "2027-Y"},
		{"2-Q"},
	})
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2027", 0, 1, 1)
	dpTimeAssertSlider(t, tt, loc().WheelQuarter, "2", 0, 0, 0)
	for _, c := range calls {
		if c.kind == DatePickerPrecisionQuarter && c.value == 1 {
			t.Errorf("2027 的 Q1 被过滤，RenderLabel 不应收到 Quarter=1：%v", calls)
		}
	}

	// 外部 Set 低于 min（2025-12-01）：先夹到 min 所在 2026 Q1，但 Q1 被
	// filter 排除 → 夹到最近可选 2026 Q2 首日，写回并回调一次（min/max 夹取
	// 到被过滤值时跳过被过滤值）。
	date.Set(time.Date(2025, 12, 1, 12, 0, 0, 0, tz))
	tt.Frame()
	tt.Frame()
	want = time.Date(2026, 4, 1, 0, 0, 0, 0, tz)
	if !date.Peek().Equal(want) || selects != 3 || len(changes) != 3 || !changes[2].Equal(want) {
		t.Fatalf("外部低于 min 且 min 季度被过滤应夹到 2026 Q2 首日 %v 并回调一次：date=%v selects=%d changes=%v",
			want, date.Peek(), selects, changes)
	}
	wqfAssertColumns(t, tt, DatePickerPrecisionQuarter, [][]string{
		{"2026-Y", "2027-Y"},
		{"2-Q", "3-Q"},
	})
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 1, 0)
	dpTimeAssertSlider(t, tt, loc().WheelQuarter, "2", 0, 1, 0)
}

// TestUIUXDatePickerFilterEmptyColumn 覆盖过滤后某列为空的安全行为：空列滚轮
// 0 项（不绘制、无障碍当前值为空、不 panic），保留 min/max 夹取后的原数值；
// 其它列仍可联动并写回 / 回调；Week 弹层确认可安全按保留的 ISO 周输出。
func TestUIUXDatePickerFilterEmptyColumn(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local

	t.Run("day column empty keeps raw day", func(t *testing.T) {
		min := time.Date(2026, 1, 1, 0, 0, 0, 0, tz)
		max := time.Date(2027, 12, 31, 0, 0, 0, 0, tz)
		initial := time.Date(2026, 3, 17, 9, 15, 30, 0, tz)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		filter := func(kind DatePickerPrecisionKind, _ int, _ time.Time) bool {
			return kind != DatePickerPrecisionDay
		}
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerFilter(filter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{
			{"2026", "2027"},
			dpRangeNums(1, 12),
			{},
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 1, 0)
		dpTimeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 11, 2)
		dpTimeAssertSlider(t, tt, loc().WheelDay, "", 0, 0, 0)
		if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
			t.Fatalf("日列为空时初值应保留且不回调：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}

		// 切到 4 月：保留原 17 日（4 月 1..30 范围内），写回 2026-04-17 09:15:30。
		wqfClick(t, tt, "4")
		want := time.Date(2026, 4, 17, 9, 15, 30, 0, tz)
		if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("日列为空时切 4 月应保留 17 日写回 %v：date=%v selects=%d changes=%v", want, date.Peek(), selects, changes)
		}
		wqfAssertColumns(t, tt, DatePickerPrecisionDay, [][]string{{"2026", "2027"}, dpRangeNums(1, 12), {}})
		dpTimeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 11, 3)
		dpTimeAssertSlider(t, tt, loc().WheelDay, "", 0, 0, 0)

		// 外部写入：日列为空不夹取日期，保留 2026-05-20 08:07:06 并回调一次；
		// 月份列同步到 5。
		ext := time.Date(2026, 5, 20, 8, 7, 6, 0, tz)
		date.Set(ext)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(ext) || selects != 2 || len(changes) != 2 || !changes[1].Equal(ext) {
			t.Fatalf("日列为空时外部写入应保留原值并回调一次：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelMonth, "5", 0, 11, 4)
		dpTimeAssertSlider(t, tt, loc().WheelDay, "", 0, 0, 0)
	})

	t.Run("week column empty popup confirms safely", func(t *testing.T) {
		min := time.Date(2026, 1, 1, 0, 0, 0, 0, tz)
		max := time.Date(2026, 12, 31, 0, 0, 0, 0, tz)
		initial := time.Date(2026, 12, 31, 9, 15, 30, 0, tz)
		date := ui.NewSignal(initial)
		var selects, confirms int
		var confirmed []time.Time
		var changes []time.Time
		filter := func(kind DatePickerPrecisionKind, _ int, _ time.Time) bool {
			return kind != DatePickerPrecisionWeek
		}
		tt := prlNewTester(t, 600, func() {
			DatePicker(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionWeek),
				DatePickerTitle("选择周"),
				DatePickerFilter(filter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnConfirm(func(v time.Time) { confirms++; confirmed = append(confirmed, v) }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionWeek, [][]string{
			{"2026"},
			{},
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelWeek, "", 0, 0, 0)
		if !date.Peek().Equal(initial) || selects != 0 || confirms != 0 || len(changes) != 0 {
			t.Fatalf("周列为空时弹层不应写回或回调：date=%v selects=%d confirms=%d changes=%v", date.Peek(), selects, confirms, changes)
		}
		// 空列上的键盘操作不 panic、不改变选择 / 草稿。
		wqfKey(t, tt, loc().WheelWeek, ui.KeyEnd)
		if !date.Peek().Equal(initial) || len(changes) != 0 {
			t.Fatalf("空周列键盘操作不应写回或触发 OnChange：date=%v changes=%v", date.Peek(), changes)
		}
		// 确认：按保留的 ISO 周 53 输出 2026-12-28 00:00:00，回调一次。
		wqfClick(t, tt, loc().ConfirmPicker)
		want := time.Date(2026, 12, 28, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(want) || selects != 1 || confirms != 1 ||
			len(confirmed) != 1 || !confirmed[0].Equal(want) || len(changes) != 0 {
			t.Fatalf("空周列确认应按保留周 53 写回 %v：date=%v selects=%d confirms=%d confirmed=%v changes=%v",
				want, date.Peek(), selects, confirms, confirmed, changes)
		}
	})
}

// TestUIUXDatePickerFilterLoadingSkipsFilterAndBuilder 锁定加载态不构建滚轮 /
// 标签：DatePicker 与 DatePickerView 在 DatePickerLoading(true) 时 filter 与
// RenderLabel 调用次数均为 0，loadingContent 各调用一次，确认禁用且不写回。
func TestUIUXDatePickerFilterLoadingSkipsFilterAndBuilder(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 0, 0, 0, 0, tz)
	max := time.Date(2026, 4, 10, 0, 0, 0, 0, tz)
	initial := time.Date(2026, 3, 17, 9, 15, 30, 0, tz)
	newInputs := func() (func(DatePickerPrecisionKind, int, time.Time) bool, func(DatePickerPrecisionKind, int) ui.Element, func() ui.Element, *int, *int, *int) {
		filterCalls, labelCalls, contentCalls := 0, 0, 0
		filter := func(DatePickerPrecisionKind, int, time.Time) bool {
			filterCalls++
			return true
		}
		render := func(DatePickerPrecisionKind, int) ui.Element {
			labelCalls++
			return ui.Text("LABEL")
		}
		content := func() ui.Element {
			contentCalls++
			return ui.Text("LOADING-BOX")
		}
		return filter, render, content, &filterCalls, &labelCalls, &contentCalls
	}

	t.Run("DatePickerView", func(t *testing.T) {
		date := ui.NewSignal(initial)
		selects, changes := 0, 0
		filter, render, content, filterCalls, labelCalls, contentCalls := newInputs()
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerFilter(filter),
				DatePickerRenderLabel(render),
				DatePickerLoading(true),
				DatePickerLoadingContent(content),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(time.Time) { changes++ }),
			)
		})
		if *filterCalls != 0 || *labelCalls != 0 || *contentCalls != 1 {
			t.Fatalf("View loading 不应调用 filter / RenderLabel，且 loadingContent 一次：filter=%d label=%d content=%d",
				*filterCalls, *labelCalls, *contentCalls)
		}
		if _, ok := tt.AccessByRole(ui.RoleSlider, loc().WheelYear); ok {
			t.Errorf("View loading 不应渲染年滚轮：%q", tt.Texts())
		}
		if !tt.HasExactText("LOADING-BOX") || tt.HasExactText("LABEL") {
			t.Errorf("View loading 应只显示自定义 loading 内容：%q", tt.Texts())
		}
		if !date.Peek().Equal(initial) || selects != 0 || changes != 0 {
			t.Errorf("View loading 不应写回或回调：date=%v selects=%d changes=%d", date.Peek(), selects, changes)
		}
	})

	t.Run("DatePicker", func(t *testing.T) {
		date := ui.NewSignal(initial)
		var selects, confirms, closes, changes int
		filter, render, content, filterCalls, labelCalls, contentCalls := newInputs()
		tt := prlNewTester(t, 600, func() {
			DatePicker(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionDay),
				DatePickerTitle("加载日期"),
				DatePickerFilter(filter),
				DatePickerRenderLabel(render),
				DatePickerLoading(true),
				DatePickerLoadingContent(content),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnConfirm(func(time.Time) { confirms++ }),
				DatePickerOnClose(func() { closes++ }),
				DatePickerOnChange(func(time.Time) { changes++ }),
			)
		})
		if *filterCalls != 0 || *labelCalls != 0 || *contentCalls != 1 {
			t.Fatalf("DatePicker loading 不应调用 filter / RenderLabel，且 loadingContent 一次：filter=%d label=%d content=%d",
				*filterCalls, *labelCalls, *contentCalls)
		}
		if _, ok := tt.AccessByRole(ui.RoleSlider, loc().WheelYear); ok {
			t.Errorf("DatePicker loading 不应渲染年滚轮：%q", tt.Texts())
		}
		if !tt.HasExactText("LOADING-BOX") || tt.HasExactText("LABEL") {
			t.Errorf("DatePicker loading 应只显示自定义 loading 内容：%q", tt.Texts())
		}
		confirm, ok := tt.AccessByRole(ui.RoleButton, loc().ConfirmPicker)
		if !ok || !confirm.Disabled {
			t.Errorf("DatePicker loading 时确定应禁用：ok=%v disabled=%v", ok, confirm.Disabled)
		}
		if btn, ok := tt.Find(loc().ConfirmPicker); ok {
			tt.ClickAt(btn.Center())
			tt.Frame()
		}
		if !date.Peek().Equal(initial) || selects != 0 || confirms != 0 || closes != 0 || changes != 0 {
			t.Errorf("DatePicker loading 点击确定不应写回/回调：date=%v selects=%d confirms=%d closes=%d changes=%d",
				date.Peek(), selects, confirms, closes, changes)
		}
	})
}

// TestUIUXDatePickerFilterOldPrecisionPixelsUnchanged 旧六个精度在无 filter /
// nil filter / 恒真 filter 下候选、列宽与像素完全一致（View 与 Popup 两种
// 形态）；同时验证 Week / WeekDay / Quarter 的列布局与 Week 弹层头部几何。
func TestUIUXDatePickerFilterOldPrecisionPixelsUnchanged(t *testing.T) {
	withPickerDefaultLocale(t)
	now := time.Now()
	initial := time.Date(now.Year(), 6, 15, 9, 15, 30, 0, time.Local)
	allTrue := DatePickerFilter(func(DatePickerPrecisionKind, int, time.Time) bool { return true })
	for _, kind := range []DatePickerPrecisionKind{
		DatePickerPrecisionYear, DatePickerPrecisionMonth, DatePickerPrecisionDay,
		DatePickerPrecisionHour, DatePickerPrecisionMinute, DatePickerPrecisionSecond,
	} {
		t.Run(string(kind), func(t *testing.T) {
			viewBuild := func(extra ...DatePickerOption) func() {
				opts := append([]DatePickerOption{DatePickerPrecision(kind)}, extra...)
				return func() { DatePickerView(ui.NewSignal(initial), opts...) }
			}
			base := dpRangeImage(viewBuild(), 390, 240)
			assertSameImage(t, "View "+string(kind)+" nil filter", base, dpRangeImage(viewBuild(DatePickerFilter(nil)), 390, 240))
			assertSameImage(t, "View "+string(kind)+" all-true filter", base, dpRangeImage(viewBuild(allTrue), 390, 240))
			popupBuild := func(extra ...DatePickerOption) func() {
				opts := append([]DatePickerOption{DatePickerPrecision(kind), DatePickerTitle("选择日期")}, extra...)
				return func() { DatePicker(ui.NewSignal(initial), opts...) }
			}
			pbase := dpRangeImage(popupBuild(), 390, 600)
			assertSameImage(t, "Popup "+string(kind)+" nil filter", pbase, dpRangeImage(popupBuild(DatePickerFilter(nil)), 390, 600))
			assertSameImage(t, "Popup "+string(kind)+" all-true filter", pbase, dpRangeImage(popupBuild(allTrue), 390, 600))
		})
	}

	min := time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local)
	max := time.Date(2027, 12, 31, 0, 0, 0, 0, time.Local)
	dayInitial := time.Date(2026, 12, 31, 9, 15, 30, 0, time.Local)

	t.Run("Week view two columns half width", func(t *testing.T) {
		tt := prlNewTester(t, 240, func() {
			DatePickerView(ui.NewSignal(dayInitial),
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionWeek))
		})
		dpRangeRectNear(t, "Week 年列", dpTimeSlider(t, tt, loc().WheelYear).Bounds, ui.Rect{X: 0, Y: 0, W: 195, H: 240})
		dpRangeRectNear(t, "Week 周列", dpTimeSlider(t, tt, loc().WheelWeek).Bounds, ui.Rect{X: 195, Y: 0, W: 195, H: 240})
	})
	t.Run("WeekDay view three columns", func(t *testing.T) {
		tt := prlNewTester(t, 240, func() {
			DatePickerView(ui.NewSignal(dayInitial),
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionWeekDay))
		})
		dpRangeRectNear(t, "WeekDay 年列", dpTimeSlider(t, tt, loc().WheelYear).Bounds, ui.Rect{X: 0, Y: 0, W: 130, H: 240})
		dpRangeRectNear(t, "WeekDay 周列", dpTimeSlider(t, tt, loc().WheelWeek).Bounds, ui.Rect{X: 130, Y: 0, W: 130, H: 240})
		dpRangeRectNear(t, "WeekDay 星期列", dpTimeSlider(t, tt, loc().WheelWeekDay).Bounds, ui.Rect{X: 260, Y: 0, W: 130, H: 240})
	})
	t.Run("Quarter view two columns half width", func(t *testing.T) {
		tt := prlNewTester(t, 240, func() {
			DatePickerView(ui.NewSignal(dayInitial),
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionQuarter))
		})
		dpRangeRectNear(t, "Quarter 年列", dpTimeSlider(t, tt, loc().WheelYear).Bounds, ui.Rect{X: 0, Y: 0, W: 195, H: 240})
		dpRangeRectNear(t, "Quarter 季度列", dpTimeSlider(t, tt, loc().WheelQuarter).Bounds, ui.Rect{X: 195, Y: 0, W: 195, H: 240})
	})
	t.Run("Week popup header and two columns", func(t *testing.T) {
		tt := ui.NewTester(func() {
			DatePicker(ui.NewSignal(dayInitial),
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionWeek),
				DatePickerTitle("选择日期"))
		}, 390, 600)
		defer tt.Close()
		tt.Frame()
		cancel, ok := tt.AccessByRole(ui.RoleButton, loc().Cancel)
		if !ok {
			t.Fatalf("Week 弹层缺少取消按钮")
		}
		confirm, ok := tt.AccessByRole(ui.RoleButton, loc().ConfirmPicker)
		if !ok {
			t.Fatalf("Week 弹层缺少确定按钮")
		}
		title, ok := tt.AccessNamed("选择日期")
		if !ok {
			t.Fatalf("Week 弹层缺少标题")
		}
		dpRangeRectNear(t, "Week 取消按钮", cancel.Bounds, ui.Rect{X: 4, Y: 4, W: 48.307693, H: 37.541092})
		dpRangeRectNear(t, "Week 标题", title.Bounds, ui.Rect{X: 162.6923, Y: 12, W: 64.61539, H: 21.541092})
		dpRangeRectNear(t, "Week 确定按钮", confirm.Bounds, ui.Rect{X: 337.69232, Y: 4, W: 48.30768, H: 37.541092})
		dpRangeRectNear(t, "Week 弹层年列", dpTimeSlider(t, tt, loc().WheelYear).Bounds, ui.Rect{X: 0, Y: 46.541092, W: 195, H: 253.45891})
		dpRangeRectNear(t, "Week 弹层周列", dpTimeSlider(t, tt, loc().WheelWeek).Bounds, ui.Rect{X: 195, Y: 46.541092, W: 195, H: 253.45891})
	})
	t.Run("new precision all-true filter same pixels", func(t *testing.T) {
		for _, kind := range []DatePickerPrecisionKind{DatePickerPrecisionWeek, DatePickerPrecisionWeekDay, DatePickerPrecisionQuarter} {
			build := func(extra ...DatePickerOption) func() {
				opts := append([]DatePickerOption{
					DatePickerMin(min), DatePickerMax(max), DatePickerPrecision(kind),
				}, extra...)
				return func() { DatePickerView(ui.NewSignal(dayInitial), opts...) }
			}
			base := dpRangeImage(build(), 390, 240)
			assertSameImage(t, string(kind)+" nil filter", base, dpRangeImage(build(DatePickerFilter(nil)), 390, 240))
			assertSameImage(t, string(kind)+" all-true filter", base, dpRangeImage(build(allTrue), 390, 240))
		}
	})
}

// TestUIUXDatePickerWeekQuarterDefaultRangeAndExternalSet 不设 Min/Max 时以
// 当前时间推导默认 ±10 年（ISO 周年 / 公历年）；外部写入超出默认年列范围时
// 扩展年列并回调按精度归一的日期（非严格模式不写回原值），视图显示外部值。
func TestUIUXDatePickerWeekQuarterDefaultRangeAndExternalSet(t *testing.T) {
	withPickerDefaultLocale(t)
	now := time.Now()
	zone := time.Local
	initial := time.Date(now.Year(), 6, 15, 9, 15, 30, 0, zone)
	isoNowY, _ := now.ISOWeek()
	initISOY, initISOW := initial.ISOWeek()
	_, initWeeks := time.Date(initISOY, 12, 28, 0, 0, 0, 0, time.UTC).ISOWeek()
	independentMonday := func(isoYear, isoWeek int) time.Time {
		jan4 := time.Date(isoYear, 1, 4, 0, 0, 0, 0, zone)
		wd := int(jan4.Weekday())
		if wd == 0 {
			wd = 7
		}
		m := jan4.AddDate(0, 0, -(wd-1)+(isoWeek-1)*7)
		return time.Date(m.Year(), m.Month(), m.Day(), 0, 0, 0, 0, zone)
	}

	t.Run("Week extends iso year candidates", func(t *testing.T) {
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionWeek),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionWeek, [][]string{
			dpRangeNums(isoNowY-10, isoNowY+10),
			dpRangeNums(1, initWeeks),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(initISOY), 0, 20, initISOY-(isoNowY-10))
		dpTimeAssertSlider(t, tt, loc().WheelWeek, strconv.Itoa(initISOW), 0, initWeeks-1, initISOW-1)
		if selects != 0 || len(changes) != 0 || !date.Peek().Equal(initial) {
			t.Fatalf("Week 默认范围初始挂载不应回调或写回：selects=%d changes=%v date=%v", selects, changes, date.Peek())
		}

		ext := time.Date(now.Year()+20, 6, 15, 12, 0, 0, 0, zone)
		extISOY, extISOW := ext.ISOWeek()
		_, extWeeks := time.Date(extISOY, 12, 28, 0, 0, 0, 0, time.UTC).ISOWeek()
		wantMonday := independentMonday(extISOY, extISOW)
		date.Set(ext)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(ext) || selects != 1 || len(changes) != 1 || !changes[0].Equal(wantMonday) {
			t.Fatalf("Week 非严格外部写入应保留原值 %v 并以归一周一 %v 回调一次：date=%v selects=%d changes=%v",
				ext, wantMonday, date.Peek(), selects, changes)
		}
		wantYears := dpRangeNums(isoNowY-10, extISOY)
		wqfAssertColumns(t, tt, DatePickerPrecisionWeek, [][]string{
			wantYears,
			dpRangeNums(1, extWeeks),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(extISOY), 0, len(wantYears)-1, extISOY-(isoNowY-10))
		dpTimeAssertSlider(t, tt, loc().WheelWeek, strconv.Itoa(extISOW), 0, extWeeks-1, extISOW-1)
	})

	t.Run("Quarter extends gregorian year candidates", func(t *testing.T) {
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionQuarter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		initQ := (int(initial.Month())-1)/3 + 1
		wqfAssertColumns(t, tt, DatePickerPrecisionQuarter, [][]string{
			dpRangeNums(now.Year()-10, now.Year()+10),
			dpRangeNums(1, 4),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(now.Year()), 0, 20, 10)
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, strconv.Itoa(initQ), 0, 3, initQ-1)
		if selects != 0 || len(changes) != 0 || !date.Peek().Equal(initial) {
			t.Fatalf("Quarter 默认范围初始挂载不应回调或写回：selects=%d changes=%v date=%v", selects, changes, date.Peek())
		}

		extYear := now.Year() + 20
		ext := time.Date(extYear, 6, 15, 12, 0, 0, 0, zone)
		wantQuarterStart := time.Date(extYear, 4, 1, 0, 0, 0, 0, zone)
		date.Set(ext)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(ext) || selects != 1 || len(changes) != 1 || !changes[0].Equal(wantQuarterStart) {
			t.Fatalf("Quarter 非严格外部写入应保留原值 %v 并以 Q2 首日 %v 回调一次：date=%v selects=%d changes=%v",
				ext, wantQuarterStart, date.Peek(), selects, changes)
		}
		wqfAssertColumns(t, tt, DatePickerPrecisionQuarter, [][]string{
			dpRangeNums(now.Year()-10, extYear),
			dpRangeNums(1, 4),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(extYear), 0, 30, 30)
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "2", 0, 3, 1)
	})
}

// TestUIUXDatePickerWeekMinGreaterMaxPopup 渲染 Week 弹层在 min>max 下的确定性
// 单点策略：有显式 Min 以 Min 为准；仅显式 Max（早于默认 Min）以 Max 为准。
func TestUIUXDatePickerWeekMinGreaterMaxPopup(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local

	t.Run("explicit min wins", func(t *testing.T) {
		min := time.Date(2027, 1, 5, 9, 0, 0, 0, tz)   // 2027-W01-2
		max := time.Date(2026, 12, 30, 9, 0, 0, 0, tz) // 2026-W53-3
		initial := time.Date(2026, 12, 31, 9, 15, 30, 0, tz)
		date := ui.NewSignal(initial)
		var selects, confirms int
		var confirmed []time.Time
		var changes []time.Time
		tt := prlNewTester(t, 600, func() {
			DatePicker(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionWeek),
				DatePickerTitle("选择周"),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnConfirm(func(v time.Time) { confirms++; confirmed = append(confirmed, v) }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionWeek, [][]string{{"2027"}, {"1"}})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2027", 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelWeek, "1", 0, 0, 0)
		if !date.Peek().Equal(initial) || selects != 0 || confirms != 0 || len(changes) != 0 {
			t.Fatalf("Week min>max 初始应只进草稿、不写回不回调：date=%v selects=%d confirms=%d changes=%v",
				date.Peek(), selects, confirms, changes)
		}
		wqfClick(t, tt, loc().ConfirmPicker)
		want := time.Date(2027, 1, 4, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(want) || selects != 1 || confirms != 1 ||
			len(confirmed) != 1 || !confirmed[0].Equal(want) || len(changes) != 0 {
			t.Fatalf("Week min>max 确认应写回 2027-W01 周一 %v：date=%v selects=%d confirms=%d confirmed=%v changes=%v",
				want, date.Peek(), selects, confirms, confirmed, changes)
		}
	})

	t.Run("only max wins when earlier than default min", func(t *testing.T) {
		max := time.Date(2000, 5, 1, 9, 0, 0, 0, tz) // 2000-W18-1 周一
		initial := time.Date(2026, 12, 31, 9, 15, 30, 0, tz)
		date := ui.NewSignal(initial)
		var selects, confirms int
		var confirmed []time.Time
		var changes []time.Time
		tt := prlNewTester(t, 600, func() {
			DatePicker(date,
				DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionWeek),
				DatePickerTitle("选择周"),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnConfirm(func(v time.Time) { confirms++; confirmed = append(confirmed, v) }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionWeek, [][]string{{"2000"}, {"18"}})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2000", 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelWeek, "18", 0, 0, 0)
		if !date.Peek().Equal(initial) || selects != 0 || confirms != 0 || len(changes) != 0 {
			t.Fatalf("仅 Max 单点初始应只进草稿、不写回不回调：date=%v selects=%d confirms=%d changes=%v",
				date.Peek(), selects, confirms, changes)
		}
		wqfClick(t, tt, loc().ConfirmPicker)
		want := time.Date(2000, 5, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(want) || selects != 1 || confirms != 1 ||
			len(confirmed) != 1 || !confirmed[0].Equal(want) || len(changes) != 0 {
			t.Fatalf("仅 Max 单点确认应写回 %v：date=%v selects=%d confirms=%d confirmed=%v changes=%v",
				want, date.Peek(), selects, confirms, confirmed, changes)
		}
	})
}

// TestUIUXDatePickerWheelColumnLabelLocaleFallback 验证新增 Locale 字段的 locOr
// 回退：零值 / 漏填 Locale 时周 / 星期 / 季度 / 时 / 分 / 秒列朗读名回退默认
// 文案「周 / 星期 / 季度 / 时 / 分 / 秒」；显式填写时生效。
func TestUIUXDatePickerWheelColumnLabelLocaleFallback(t *testing.T) {
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })
	def := DefaultLocale()

	SetLocale(&Locale{})
	for _, tc := range []struct {
		kind DatePickerPrecisionKind
		want string
	}{
		{DatePickerPrecisionWeek, def.WheelWeek},
		{DatePickerPrecisionWeekDay, def.WheelWeekDay},
		{DatePickerPrecisionQuarter, def.WheelQuarter},
		{DatePickerPrecisionHour, def.WheelHour},
		{DatePickerPrecisionMinute, def.WheelMinute},
		{DatePickerPrecisionSecond, def.WheelSecond},
	} {
		if got := datePickerWheelColumnLabel(tc.kind); got != tc.want {
			t.Errorf("空 Locale 下 %q 朗读名=%q，应经 locOr 回退默认 %q", tc.kind, got, tc.want)
		}
	}
	if def.WheelWeek != "周" || def.WheelWeekDay != "星期" || def.WheelQuarter != "季度" ||
		def.WheelHour != "时" || def.WheelMinute != "分" || def.WheelSecond != "秒" {
		t.Fatalf("DefaultLocale 新字段默认值不符：week=%q weekday=%q quarter=%q hour=%q minute=%q second=%q",
			def.WheelWeek, def.WheelWeekDay, def.WheelQuarter, def.WheelHour, def.WheelMinute, def.WheelSecond)
	}

	SetLocale(&Locale{WheelWeek: "Wk", WheelHour: "Hr"})
	if got := datePickerWheelColumnLabel(DatePickerPrecisionWeek); got != "Wk" {
		t.Errorf("自定义 WheelWeek 未生效：%q", got)
	}
	if got := datePickerWheelColumnLabel(DatePickerPrecisionHour); got != "Hr" {
		t.Errorf("自定义 WheelHour 未生效：%q", got)
	}
	if got := datePickerWheelColumnLabel(DatePickerPrecisionWeekDay); got != def.WheelWeekDay {
		t.Errorf("漏填 WheelWeekDay 应回退默认 %q，得到 %q", def.WheelWeekDay, got)
	}
	if got := datePickerWheelColumnLabel(DatePickerPrecisionQuarter); got != def.WheelQuarter {
		t.Errorf("漏填 WheelQuarter 应回退默认 %q，得到 %q", def.WheelQuarter, got)
	}
	if got := datePickerWheelColumnLabel(DatePickerPrecisionMinute); got != def.WheelMinute {
		t.Errorf("漏填 WheelMinute 应回退默认 %q，得到 %q", def.WheelMinute, got)
	}
	if got := datePickerWheelColumnLabel(DatePickerPrecisionSecond); got != def.WheelSecond {
		t.Errorf("漏填 WheelSecond 应回退默认 %q，得到 %q", def.WheelSecond, got)
	}
	SetLocale(&Locale{WheelWeek: "WK", WheelWeekDay: "DOW", WheelQuarter: "QTR",
		WheelHour: "HR", WheelMinute: "MIN", WheelSecond: "SEC"})
	if got := datePickerWheelColumnLabel(DatePickerPrecisionWeek); got != "WK" {
		t.Errorf("自定义 WheelWeek=%q，want WK", got)
	}
	if got := datePickerWheelColumnLabel(DatePickerPrecisionWeekDay); got != "DOW" {
		t.Errorf("自定义 WheelWeekDay=%q，want DOW", got)
	}
	if got := datePickerWheelColumnLabel(DatePickerPrecisionQuarter); got != "QTR" {
		t.Errorf("自定义 WheelQuarter=%q，want QTR", got)
	}
	if got := datePickerWheelColumnLabel(DatePickerPrecisionHour); got != "HR" {
		t.Errorf("自定义 WheelHour=%q，want HR", got)
	}
	if got := datePickerWheelColumnLabel(DatePickerPrecisionMinute); got != "MIN" {
		t.Errorf("自定义 WheelMinute=%q，want MIN", got)
	}
	if got := datePickerWheelColumnLabel(DatePickerPrecisionSecond); got != "SEC" {
		t.Errorf("自定义 WheelSecond=%q，want SEC", got)
	}
}

// TestUIUXDatePickerWeekQuarterZeroSignalStrict 锁定零值信号 + 严格范围的新精度
// 旧规则：DatePicker 零值只以夹取后的有效日期为草稿，确认才写回；DatePickerView
// 零值按当前日期夹取显示，构建期不写回、不回调，首次滚轮选择后才写回。
func TestUIUXDatePickerWeekQuarterZeroSignalStrict(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local

	t.Run("Week popup zero clamps draft to max ISO week", func(t *testing.T) {
		min := time.Date(2000, 1, 3, 0, 0, 0, 0, tz) // 2000-W01-1 周一
		max := time.Date(2001, 1, 1, 0, 0, 0, 0, tz) // 2001-W01-1 周一
		date := ui.NewSignal(time.Time{})
		var selects, confirms, changes int
		var confirmed []time.Time
		tt := prlNewTester(t, 600, func() {
			DatePicker(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionWeek),
				DatePickerTitle("选择周"),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnConfirm(func(v time.Time) { confirms++; confirmed = append(confirmed, v) }),
				DatePickerOnChange(func(time.Time) { changes++ }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionWeek, [][]string{
			{"2000", "2001"},
			{"1"},
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2001", 0, 1, 1)
		dpTimeAssertSlider(t, tt, loc().WheelWeek, "1", 0, 0, 0)
		if !date.Peek().IsZero() || selects != 0 || confirms != 0 || changes != 0 {
			t.Fatalf("零值 Week 弹层构建期应保持零值且不回调：date=%v selects=%d confirms=%d changes=%d",
				date.Peek(), selects, confirms, changes)
		}
		wqfClick(t, tt, loc().ConfirmPicker)
		want := time.Date(2001, 1, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(want) || selects != 1 || confirms != 1 ||
			len(confirmed) != 1 || !confirmed[0].Equal(want) || changes != 0 {
			t.Fatalf("零值 Week 确认应按夹取草稿写回 %v：date=%v selects=%d confirms=%d confirmed=%v changes=%d",
				want, date.Peek(), selects, confirms, confirmed, changes)
		}
	})

	t.Run("Quarter view zero displays clamped without mount writeback", func(t *testing.T) {
		min := time.Date(2000, 2, 1, 0, 0, 0, 0, tz)  // 2000 Q1
		max := time.Date(2000, 11, 1, 0, 0, 0, 0, tz) // 2000 Q4
		date := ui.NewSignal(time.Time{})
		var selects, changes int
		var changeValues []time.Time
		tt := prlNewTester(t, 240, func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionQuarter),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes++; changeValues = append(changeValues, v) }),
			)
		})
		wqfAssertColumns(t, tt, DatePickerPrecisionQuarter, [][]string{
			{"2000"},
			dpRangeNums(1, 4),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2000", 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "4", 0, 3, 3)
		if !date.Peek().IsZero() || selects != 0 || changes != 0 {
			t.Fatalf("零值 Quarter View 构建期应保持零值且不回调：date=%v selects=%d changes=%d",
				date.Peek(), selects, changes)
		}
		wqfClickSlider(t, tt, loc().WheelQuarter, 1)
		want := time.Date(2000, 4, 1, 0, 0, 0, 0, tz)
		if !date.Peek().Equal(want) || selects != 1 || changes != 1 ||
			len(changeValues) != 1 || !changeValues[0].Equal(want) {
			t.Fatalf("零值 Quarter View 首次滚轮选择应写回 %v 并回调一次：date=%v selects=%d changes=%v",
				want, date.Peek(), selects, changeValues)
		}
		dpTimeAssertSlider(t, tt, loc().WheelQuarter, "2", 0, 3, 1)
	})
}

// TestUIUXDatePickerInKeepAlivePopupDraftBoundary 锁定 F4 边界：DatePicker 放进
// 默认保活 Popup 后，经 Popup 关闭图标（Popup 侧路径，不是 DatePicker 取消）
// 关闭再重开，未确认草稿保留、不会自动复位；宿主传 PopupDestroyOnClose(true)
// 时关闭退场后卸载、重开重建，草稿回到 value 的有效值。两种情况都只改草稿，
// value 在确认前保持原值。
func TestUIUXDatePickerInKeepAlivePopupDraftBoundary(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	initial := time.Date(2026, 3, 17, 9, 15, 30, 0, tz)
	draftWant := time.Date(2026, 4, 17, 9, 15, 30, 0, tz)

	run := func(t *testing.T, destroy bool) {
		t.Helper()
		open := ui.NewSignal(true)
		value := ui.NewSignal(initial)
		builts := 0
		var changes []time.Time
		tt := ui.NewTester(func() {
			Apply(Light())
			Popup(open, func() {
				builts++
				DatePicker(value,
					DatePickerPrecision(DatePickerPrecisionDay),
					DatePickerTitle("选择日期"),
					DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
				)
			},
				PopupShowCloseIcon(true),
				PopupCloseOnMaskClick(true),
				PopupDestroyOnClose(destroy),
			)
		}, 390, 340)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if builts != 1 || !value.Peek().Equal(initial) || len(changes) != 0 {
			t.Fatalf("初始打开应构建一次且不改 value：built=%d value=%v changes=%v", builts, value.Peek(), changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 11, 2)

		// 改月份为 4：草稿变 2026-04-17 09:15:30，value 仍为初值，OnChange 一次。
		wqfClick(t, tt, "4")
		if !value.Peek().Equal(initial) || len(changes) != 1 || !changes[0].Equal(draftWant) {
			t.Fatalf("改月应只改草稿 %v 并 OnChange 一次：value=%v changes=%v", draftWant, value.Peek(), changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 11, 3)

		// 经 Popup 关闭图标关闭（非 DatePicker「取消」）：退出前未确认草稿仍在。
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("点击 Popup 关闭图标失败：%v", err)
		}
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleSlider, loc().WheelYear); ok {
			t.Errorf("Popup 关闭停稳后 DatePicker 滚轮不应仍在读屏树：%q", tt.Texts())
		}
		if !value.Peek().Equal(initial) || len(changes) != 1 {
			t.Fatalf("Popup 关闭不应写回或再触发 OnChange：value=%v changes=%v", value.Peek(), changes)
		}

		// 重开：保活宿主复用同一 DatePicker 草稿（仍为 4 月）；destroyOnClose 宿主
		// 重建 DatePicker，草稿回到 value 有效值（3 月）。
		open.Set(true)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if destroy {
			if builts != 2 {
				t.Fatalf("PopupDestroyOnClose(true) 重开应重建 DatePicker：built=%d", builts)
			}
			dpTimeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 11, 2)
		} else {
			if builts != 1 {
				t.Fatalf("默认保活 Popup 重开不应重建 DatePicker：built=%d", builts)
			}
			dpTimeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 11, 3)
		}
		if !value.Peek().Equal(initial) || len(changes) != 1 {
			t.Fatalf("重开后未确认 value 应仍为初值且不新增 OnChange：value=%v changes=%v", value.Peek(), changes)
		}
	}

	t.Run("default keepalive retains unconfirmed draft", func(t *testing.T) { run(t, false) })
	t.Run("destroyOnClose resets draft to value", func(t *testing.T) { run(t, true) })
}
