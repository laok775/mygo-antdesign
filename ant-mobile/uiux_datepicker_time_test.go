package antmobile

import (
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// dpTimeCall 记录 DatePickerRenderLabel 收到的列精度与数值。
type dpTimeCall struct {
	kind  DatePickerPrecisionKind
	value int
}

// dpTimeLabels 返回某精度下六列顺序对应的滚动列朗读名：前三列沿用 Locale 的
// 年 / 月 / 日，时间列使用 Locale 的时 / 分 / 秒（WheelHour / WheelMinute /
// WheelSecond）。
func dpTimeLabels(kind DatePickerPrecisionKind) []string {
	all := []string{
		loc().WheelYear, loc().WheelMonth, loc().WheelDay,
		loc().WheelHour,
		loc().WheelMinute,
		loc().WheelSecond,
	}
	return all[:datePickerColumnCount(kind)]
}

// dpTimeParseColumns 从 Tester 的文本序列（按列标签切分）还原各列全部候选项。
// 文本序列形如：[列标签, 该列全部选项..., 下一列标签, ...]。
func dpTimeParseColumns(t *testing.T, tt *ui.Tester, labels []string) [][]string {
	t.Helper()
	texts := tt.Texts()
	out := make([][]string, len(labels))
	pos := 0
	for i, label := range labels {
		off := slices.Index(texts[pos:], label)
		if off < 0 {
			t.Fatalf("未找到列标签 %q（从第 %d 个文本起），texts=%q", label, pos, texts)
		}
		start := pos + off + 1
		end := len(texts)
		if i+1 < len(labels) {
			next := slices.Index(texts[start:], labels[i+1])
			if next < 0 {
				t.Fatalf("未找到下一列标签 %q（从第 %d 个文本起），texts=%q", labels[i+1], start, texts)
			}
			end = start + next
		}
		out[i] = append([]string(nil), texts[start:end]...)
		pos = end
	}
	return out
}

func dpTimeAssertColumns(t *testing.T, tt *ui.Tester, kind DatePickerPrecisionKind, want [][]string) {
	t.Helper()
	labels := dpTimeLabels(kind)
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

func dpTimeSlider(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleSlider, label)
	if !ok {
		t.Fatalf("找不到滚轮列 %q，texts=%q", label, tt.Texts())
	}
	return info
}

func dpTimeNoSlider(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if info, ok := tt.AccessByRole(ui.RoleSlider, label); ok {
		t.Errorf("不应出现滚轮列 %q：%+v", label, info)
	}
}

func dpTimeAssertSlider(t *testing.T, tt *ui.Tester, label, wantValue string, wantMin, wantMax, wantNow int) {
	t.Helper()
	info := dpTimeSlider(t, tt, label)
	if info.Value != wantValue || int(info.Min) != wantMin || int(info.Max) != wantMax || int(info.Now) != wantNow {
		t.Errorf("滚轮列 %q：Value=%q Min=%.0f Max=%.0f Now=%.0f，want Value=%q Min=%d Max=%d Now=%d",
			label, info.Value, info.Min, info.Max, info.Now, wantValue, wantMin, wantMax, wantNow)
	}
}

// dpTimeClickIndex 点击某列当前选中行偏移 delta 行处的整行命中区。delta 只应取
// 可见范围内的小值（±1..±3），避免点击到裁剪区外。
func dpTimeClickIndex(t *testing.T, tt *ui.Tester, label string, wantIdx int) {
	t.Helper()
	info := dpTimeSlider(t, tt, label)
	center := info.Bounds.Center()
	delta := wantIdx - int(info.Now)
	if delta < -3 || delta > 3 {
		t.Fatalf("点击列 %q 目标索引 %d 距当前索引 %d 超过可见行范围", label, wantIdx, int(info.Now))
	}
	point := ui.Point{X: center.X, Y: center.Y + float32(delta)*pickerWheelItemDIP}
	tt.ClickAt(point)
	tt.Frame()
}

func dpTimeKey(t *testing.T, tt *ui.Tester, label string, key ui.Key) {
	t.Helper()
	if err := tt.Focus(label); err != nil {
		t.Fatalf("聚焦滚轮列 %q 失败：%v", label, err)
	}
	tt.Key(0, key)
	tt.Frame()
}

// dpTimeDragRows 从列中心拖动 rows 行（正值向下拖，索引减小；负值向上拖，索引增大）。
func dpTimeDragRows(t *testing.T, tt *ui.Tester, label string, rows int) {
	t.Helper()
	info := dpTimeSlider(t, tt, label)
	from := info.Bounds.Center()
	to := ui.Point{X: from.X, Y: from.Y + float32(rows)*pickerWheelItemDIP}
	tt.Drag(from, to)
	tt.Frame()
}

func dpTimeSettle(tt *ui.Tester) {
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
}

func dpTimeAssertSettled(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Advance(500 * time.Millisecond)
	for i := 0; i < 60 && tt.FrameRequested(); i++ {
		tt.Frame()
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("滚轮停稳后仍有帧残留：Animating=%v FrameRequested=%v", tt.Animating(), tt.FrameRequested())
	}
}

func dpTimeNear(t *testing.T, name string, got, want float32) {
	t.Helper()
	diff := got - want
	if diff < 0 {
		diff = -diff
	}
	if diff > 0.1 {
		t.Errorf("%s：got=%.4f，want=%.4f", name, got, want)
	}
}

func dpTimeCallValues(calls []dpTimeCall, kind DatePickerPrecisionKind) []int {
	var out []int
	for _, c := range calls {
		if c.kind == kind {
			out = append(out, c.value)
		}
	}
	return out
}

func dpTimeIntRange(lo, hi int) []int {
	out := make([]int, 0, hi-lo+1)
	for v := lo; v <= hi; v++ {
		out = append(out, v)
	}
	return out
}

// TestUIUXDatePickerTimeConstantsAndModel 锁定时间精度常量、列数、默认边界、
// 边界截断、时间列收紧及 Hour / Minute / Second 有效值归零语义。
func TestUIUXDatePickerTimeConstantsAndModel(t *testing.T) {
	if DatePickerPrecisionHour != "hour" || DatePickerPrecisionMinute != "minute" || DatePickerPrecisionSecond != "second" {
		t.Fatalf("时间精度常量字符串应来自上游：hour=%q minute=%q second=%q",
			DatePickerPrecisionHour, DatePickerPrecisionMinute, DatePickerPrecisionSecond)
	}
	for _, tc := range []struct {
		kind DatePickerPrecisionKind
		cols int
	}{
		{DatePickerPrecisionYear, 1},
		{DatePickerPrecisionMonth, 2},
		{DatePickerPrecisionDay, 3},
		{DatePickerPrecisionHour, 4},
		{DatePickerPrecisionMinute, 5},
		{DatePickerPrecisionSecond, 6},
	} {
		if got := normalizeDatePickerPrecision(tc.kind); got != tc.kind {
			t.Errorf("normalizeDatePickerPrecision(%q)=%q，want 原样", tc.kind, got)
		}
		if got := datePickerColumnCount(tc.kind); got != tc.cols {
			t.Errorf("datePickerColumnCount(%q)=%d，want %d", tc.kind, got, tc.cols)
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

	tz := time.Local
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, tz)
	rawMin := time.Date(2026, 3, 15, 10, 30, 15, 123456789, tz)
	rawMax := time.Date(2026, 4, 10, 8, 45, 45, 987654321, tz)
	modelFor := func(kind DatePickerPrecisionKind, min, max time.Time) datePickerModel {
		return newDatePickerModel(datePickerConfig{
			min: min, max: max, hasMin: !min.IsZero(), hasMax: !max.IsZero(), precision: kind,
		}, now)
	}

	t.Run("bounds truncated to precision", func(t *testing.T) {
		wantMin := map[DatePickerPrecisionKind]time.Time{
			DatePickerPrecisionHour:   time.Date(2026, 3, 15, 10, 0, 0, 0, tz),
			DatePickerPrecisionMinute: time.Date(2026, 3, 15, 10, 30, 0, 0, tz),
			DatePickerPrecisionSecond: time.Date(2026, 3, 15, 10, 30, 15, 0, tz),
		}
		wantMax := map[DatePickerPrecisionKind]time.Time{
			DatePickerPrecisionHour:   time.Date(2026, 4, 10, 8, 0, 0, 0, tz),
			DatePickerPrecisionMinute: time.Date(2026, 4, 10, 8, 45, 0, 0, tz),
			DatePickerPrecisionSecond: time.Date(2026, 4, 10, 8, 45, 45, 0, tz),
		}
		for _, kind := range []DatePickerPrecisionKind{DatePickerPrecisionHour, DatePickerPrecisionMinute, DatePickerPrecisionSecond} {
			m := modelFor(kind, rawMin, rawMax)
			if !m.min.Equal(wantMin[kind]) || !m.max.Equal(wantMax[kind]) {
				t.Errorf("精度 %q 边界截断不对：min=%v（want %v）max=%v（want %v）", kind, m.min, wantMin[kind], m.max, wantMax[kind])
			}
		}
	})

	t.Run("hour ignores smaller fields", func(t *testing.T) {
		m := modelFor(DatePickerPrecisionHour, rawMin, rawMax)
		if m.outOfRange(time.Date(2026, 3, 15, 10, 30, 0, 0, tz)) {
			t.Error("Hour 精度下 min 当天 10:30 应与 min=10:30 同属 10 时，应包含")
		}
		if !m.outOfRange(time.Date(2026, 3, 15, 9, 59, 59, 0, tz)) {
			t.Error("Hour 精度下 min 当天 09:59:59 应超界")
		}
		if m.outOfRange(time.Date(2026, 3, 15, 10, 59, 59, 0, tz)) {
			t.Error("Hour 精度下 min 当天 10:59:59 仍应包含")
		}
		got := m.effective(time.Date(2026, 3, 15, 10, 59, 59, 999, tz), now)
		want := time.Date(2026, 3, 15, 10, 0, 0, 0, tz)
		if !got.Equal(want) {
			t.Errorf("Hour 精度有效值应归零分/秒/纳秒：got=%v want=%v", got, want)
		}
		clamped := m.effective(time.Date(2026, 3, 15, 9, 59, 59, 999, tz), now)
		if !clamped.Equal(want) {
			t.Errorf("Hour 精度超界应夹到 min 并归零：got=%v want=%v", clamped, want)
		}
	})

	t.Run("minute and second truncate and zero hidden fields", func(t *testing.T) {
		m := modelFor(DatePickerPrecisionMinute, rawMin, rawMax)
		if !m.outOfRange(time.Date(2026, 3, 15, 10, 29, 59, 0, tz)) {
			t.Error("Minute 精度下 10:29:59 应超界")
		}
		if m.outOfRange(time.Date(2026, 3, 15, 10, 30, 45, 0, tz)) {
			t.Error("Minute 精度下 10:30:45 应包含（秒不参与比较）")
		}
		got := m.effective(time.Date(2026, 3, 15, 10, 30, 45, 123, tz), now)
		want := time.Date(2026, 3, 15, 10, 30, 0, 0, tz)
		if !got.Equal(want) {
			t.Errorf("Minute 精度有效值应归零秒/纳秒：got=%v want=%v", got, want)
		}
		clamped := m.effective(time.Date(2026, 4, 10, 8, 45, 45, 0, tz), now)
		if !clamped.Equal(time.Date(2026, 4, 10, 8, 45, 0, 0, tz)) {
			t.Errorf("Minute 精度上界夹取应归零秒：got=%v", clamped)
		}

		sm := modelFor(DatePickerPrecisionSecond, rawMin, rawMax)
		if !sm.outOfRange(time.Date(2026, 3, 15, 10, 30, 14, 999, tz)) {
			t.Error("Second 精度下 10:30:14.999 应超界")
		}
		if sm.outOfRange(time.Date(2026, 3, 15, 10, 30, 15, 999, tz)) {
			t.Error("Second 精度下 10:30:15.999 应包含（纳秒不参与比较）")
		}
		sgot := sm.effective(time.Date(2026, 3, 15, 10, 30, 15, 999, tz), now)
		swant := time.Date(2026, 3, 15, 10, 30, 15, 0, tz)
		if !sgot.Equal(swant) || sgot.Nanosecond() != 0 {
			t.Errorf("Second 精度有效值应保留到秒并归零纳秒：got=%v", sgot)
		}
		sclamped := sm.effective(time.Date(2026, 3, 16, 11, 0, 0, 0, tz), now)
		if !sclamped.Equal(time.Date(2026, 3, 16, 11, 0, 0, 0, tz)) {
			t.Errorf("Second 精度范围内值不应改写日期时间：got=%v", sclamped)
		}
	})

	t.Run("old day precision preserves clock and nanos", func(t *testing.T) {
		m := modelFor(DatePickerPrecisionDay, rawMin, rawMax)
		raw := time.Date(2026, 3, 15, 0, 30, 45, 123456789, tz)
		if m.outOfRange(raw) {
			t.Error("Day 精度下 min 当天任何钟点都应包含")
		}
		if got := m.effective(raw, now); !got.Equal(raw) {
			t.Errorf("Day 精度应保留输入时分秒与纳秒：got=%v raw=%v", got, raw)
		}
	})

	t.Run("ranges tighten at min and max date time", func(t *testing.T) {
		m := modelFor(DatePickerPrecisionSecond, rawMin, rawMax)
		for _, tc := range []struct {
			name string
			got  [2]int
			want [2]int
		}{
			{"min date hour", dpTimePair(m.hourRange(2026, 3, 15)), [2]int{10, 23}},
			{"mid date hour", dpTimePair(m.hourRange(2026, 3, 16)), [2]int{0, 23}},
			{"max date hour", dpTimePair(m.hourRange(2026, 4, 10)), [2]int{0, 8}},
			{"other date hour", dpTimePair(m.hourRange(2026, 4, 9)), [2]int{0, 23}},
			{"min date min hour minute", dpTimePair(m.minuteRange(2026, 3, 15, 10)), [2]int{30, 59}},
			{"min date other hour minute", dpTimePair(m.minuteRange(2026, 3, 15, 11)), [2]int{0, 59}},
			{"max date max hour minute", dpTimePair(m.minuteRange(2026, 4, 10, 8)), [2]int{0, 45}},
			{"max date other hour minute", dpTimePair(m.minuteRange(2026, 4, 10, 7)), [2]int{0, 59}},
			{"min date min hour minute second", dpTimePair(m.secondRange(2026, 3, 15, 10, 30)), [2]int{15, 59}},
			{"min date later minute second", dpTimePair(m.secondRange(2026, 3, 15, 10, 31)), [2]int{0, 59}},
			{"max date max hour minute second", dpTimePair(m.secondRange(2026, 4, 10, 8, 45)), [2]int{0, 45}},
			{"max date earlier minute second", dpTimePair(m.secondRange(2026, 4, 10, 8, 44)), [2]int{0, 59}},
		} {
			if tc.got != tc.want {
				t.Errorf("%s：range=%v，want %v", tc.name, tc.got, tc.want)
			}
		}
	})

	t.Run("min max with time collapse to truncated point", func(t *testing.T) {
		point := time.Date(2026, 4, 10, 8, 45, 30, 789, tz)
		for _, tc := range []struct {
			kind DatePickerPrecisionKind
			want time.Time
		}{
			{DatePickerPrecisionHour, time.Date(2026, 4, 10, 8, 0, 0, 0, tz)},
			{DatePickerPrecisionMinute, time.Date(2026, 4, 10, 8, 45, 0, 0, tz)},
			{DatePickerPrecisionSecond, time.Date(2026, 4, 10, 8, 45, 30, 0, tz)},
		} {
			m := modelFor(tc.kind, point, point)
			if !m.min.Equal(tc.want) || !m.max.Equal(tc.want) {
				t.Errorf("min==max 精度 %q 应收敛为 %v，得到 min=%v max=%v", tc.kind, tc.want, m.min, m.max)
			}
			hlo, hhi := m.hourRange(2026, 4, 10)
			nlo, nhi := m.minuteRange(2026, 4, 10, tc.want.Hour())
			slo, shi := m.secondRange(2026, 4, 10, tc.want.Hour(), tc.want.Minute())
			for _, tpair := range [][2]int{{hlo, hhi}, {nlo, nhi}, {slo, shi}} {
				if tpair[0] != tpair[1] {
					t.Errorf("单点范围精度 %q 候选列应为单点，得到 %v", tc.kind, tpair)
				}
			}
		}

		revMin := time.Date(2026, 5, 1, 10, 30, 15, 0, tz)
		revMax := time.Date(2026, 1, 1, 8, 45, 45, 0, tz)
		both := modelFor(DatePickerPrecisionSecond, revMin, revMax)
		if !both.min.Equal(revMin) || !both.max.Equal(revMin) {
			t.Errorf("min>max Second 精度应收敛到截断后的 min：min=%v max=%v", both.min, both.max)
		}
		onlyMax := modelFor(DatePickerPrecisionSecond, time.Time{}, time.Date(2000, 1, 1, 8, 45, 45, 999, tz))
		wantOnlyMax := time.Date(2000, 1, 1, 8, 45, 45, 0, tz)
		if !onlyMax.min.Equal(wantOnlyMax) || !onlyMax.max.Equal(wantOnlyMax) {
			t.Errorf("仅 Max 反向时应收敛到截断后的 max：min=%v max=%v", onlyMax.min, onlyMax.max)
		}
		onlyMin := modelFor(DatePickerPrecisionSecond, time.Date(2050, 6, 15, 10, 30, 15, 999, tz), time.Time{})
		wantOnlyMin := time.Date(2050, 6, 15, 10, 30, 15, 0, tz)
		if !onlyMin.min.Equal(wantOnlyMin) || !onlyMin.max.Equal(wantOnlyMin) {
			t.Errorf("仅 Min 反向时应收敛到截断后的 min：min=%v max=%v", onlyMin.min, onlyMin.max)
		}
	})

	t.Run("default upper bound covers full year at time precision", func(t *testing.T) {
		min := time.Date(2026, 3, 15, 10, 30, 15, 0, tz)
		for _, tc := range []struct {
			kind    DatePickerPrecisionKind
			wantMin time.Time
			wantMax time.Time
		}{
			{DatePickerPrecisionHour, time.Date(2026, 3, 15, 10, 0, 0, 0, tz), time.Date(2036, 12, 31, 23, 0, 0, 0, tz)},
			{DatePickerPrecisionMinute, time.Date(2026, 3, 15, 10, 30, 0, 0, tz), time.Date(2036, 12, 31, 23, 59, 0, 0, tz)},
			{DatePickerPrecisionSecond, time.Date(2026, 3, 15, 10, 30, 15, 0, tz), time.Date(2036, 12, 31, 23, 59, 59, 0, tz)},
		} {
			m := modelFor(tc.kind, min, time.Time{})
			if !m.max.Equal(tc.wantMax) {
				t.Errorf("仅设置 Min 时精度 %q 默认上界应为 %v，得到 %v", tc.kind, tc.wantMax, m.max)
			}
			if !m.min.Equal(tc.wantMin) {
				t.Errorf("仅设置 Min 时精度 %q 下界不应被默认上界影响：%v", tc.kind, m.min)
			}
		}
	})
}

func dpTimePair(lo, hi int) [2]int { return [2]int{lo, hi} }

// TestUIUXDatePickerTimeViewColumnsAndInteraction 覆盖 Hour / Minute / Second
// 的列数、默认十进制标签、列几何（同 34DIP 行高/240 高）、点击、键盘
// Home/End、拖动以及输出归零语义。
func TestUIUXDatePickerTimeViewColumnsAndInteraction(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	now := time.Now()
	year := now.Year()
	initial := time.Date(year, 3, 15, 9, 15, 30, 123456789, tz)

	for _, tc := range []struct {
		name       string
		kind       DatePickerPrecisionKind
		target     string
		initHour   int
		initMinute int
		initSecond int
		afterClick time.Time
		afterHome  time.Time
		afterEnd   time.Time
		afterDrag  time.Time
	}{
		{
			name: "hour", kind: DatePickerPrecisionHour, target: loc().WheelHour,
			initHour: 9, initMinute: 0, initSecond: 0,
			afterClick: time.Date(year, 3, 15, 10, 0, 0, 0, tz),
			afterHome:  time.Date(year, 3, 15, 0, 0, 0, 0, tz),
			afterEnd:   time.Date(year, 3, 15, 23, 0, 0, 0, tz),
			afterDrag:  time.Date(year, 3, 15, 22, 0, 0, 0, tz),
		},
		{
			name: "minute", kind: DatePickerPrecisionMinute, target: loc().WheelMinute,
			initHour: 9, initMinute: 15, initSecond: 0,
			afterClick: time.Date(year, 3, 15, 9, 16, 0, 0, tz),
			afterHome:  time.Date(year, 3, 15, 9, 0, 0, 0, tz),
			afterEnd:   time.Date(year, 3, 15, 9, 59, 0, 0, tz),
			afterDrag:  time.Date(year, 3, 15, 9, 58, 0, 0, tz),
		},
		{
			name: "second", kind: DatePickerPrecisionSecond, target: loc().WheelSecond,
			initHour: 9, initMinute: 15, initSecond: 30,
			afterClick: time.Date(year, 3, 15, 9, 15, 31, 0, tz),
			afterHome:  time.Date(year, 3, 15, 9, 15, 0, 0, tz),
			afterEnd:   time.Date(year, 3, 15, 9, 15, 59, 0, tz),
			afterDrag:  time.Date(year, 3, 15, 9, 15, 58, 0, tz),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			date := ui.NewSignal(initial)
			selects := 0
			var changes []time.Time
			tt := ui.NewTester(func() {
				DatePickerView(date,
					DatePickerPrecision(tc.kind),
					DatePickerOnSelect(func() { selects++ }),
					DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
				)
			}, 390, 240)
			defer tt.Close()
			tt.Frame()
			tt.Frame()

			if selects != 0 || len(changes) != 0 || !date.Peek().Equal(initial) {
				t.Fatalf("默认兼容模式初始挂载不应回调或改写原值：selects=%d changes=%v date=%v", selects, changes, date.Peek())
			}
			labels := dpTimeLabels(tc.kind)
			wantCols := [][]string{
				dpRangeNums(year-10, year+10),
				dpRangeNums(1, 12),
				dpRangeNums(1, 31),
			}
			switch tc.kind {
			case DatePickerPrecisionHour:
				wantCols = append(wantCols, dpRangeNums(0, 23))
			case DatePickerPrecisionMinute:
				wantCols = append(wantCols, dpRangeNums(0, 23), dpRangeNums(0, 59))
			case DatePickerPrecisionSecond:
				wantCols = append(wantCols, dpRangeNums(0, 23), dpRangeNums(0, 59), dpRangeNums(0, 59))
			}
			dpTimeAssertColumns(t, tt, tc.kind, wantCols)

			// 时间列标签与默认十进制选项（0..23 / 0..59）。
			gotCols := dpTimeParseColumns(t, tt, labels)
			switch tc.kind {
			case DatePickerPrecisionHour:
				if !slices.Equal(gotCols[3], dpRangeNums(0, 23)) {
					t.Errorf("Hour 列默认标签应为十进制 0..23，得到 %q", gotCols[3])
				}
				dpTimeNoSlider(t, tt, loc().WheelMinute)
				dpTimeNoSlider(t, tt, loc().WheelSecond)
			case DatePickerPrecisionMinute:
				dpTimeNoSlider(t, tt, loc().WheelSecond)
			}

			// 列几何沿用同一滚轮：等宽铺满 390、高 240，时间列同样是 34 DIP 行高。
			for i, label := range labels {
				info := dpTimeSlider(t, tt, label)
				wantW := float32(390) / float32(len(labels))
				dpTimeNear(t, label+" 列 X", info.Bounds.X, float32(i)*wantW)
				dpTimeNear(t, label+" 列 Y", info.Bounds.Y, 0)
				dpTimeNear(t, label+" 列 W", info.Bounds.W, wantW)
				dpTimeNear(t, label+" 列 H", info.Bounds.H, 240)
			}
			dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(year), 0, 20, 10)
			dpTimeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 11, 2)
			dpTimeAssertSlider(t, tt, loc().WheelDay, "15", 0, 30, 14)
			switch tc.kind {
			case DatePickerPrecisionHour:
				dpTimeAssertSlider(t, tt, loc().WheelHour, strconv.Itoa(tc.initHour), 0, 23, tc.initHour)
			case DatePickerPrecisionMinute:
				dpTimeAssertSlider(t, tt, loc().WheelHour, strconv.Itoa(tc.initHour), 0, 23, tc.initHour)
				dpTimeAssertSlider(t, tt, loc().WheelMinute, strconv.Itoa(tc.initMinute), 0, 59, tc.initMinute)
			case DatePickerPrecisionSecond:
				dpTimeAssertSlider(t, tt, loc().WheelHour, strconv.Itoa(tc.initHour), 0, 23, tc.initHour)
				dpTimeAssertSlider(t, tt, loc().WheelMinute, strconv.Itoa(tc.initMinute), 0, 59, tc.initMinute)
				dpTimeAssertSlider(t, tt, loc().WheelSecond, strconv.Itoa(tc.initSecond), 0, 59, tc.initSecond)
			}

			check := func(step string, want time.Time, wantSelects int) {
				t.Helper()
				if !date.Peek().Equal(want) {
					t.Fatalf("%s：date=%v，want %v", step, date.Peek(), want)
				}
				if selects != wantSelects || len(changes) != wantSelects {
					t.Fatalf("%s：selects=%d changes=%d，want 各 %d", step, selects, len(changes), wantSelects)
				}
				if !changes[len(changes)-1].Equal(want) {
					t.Fatalf("%s：最后一次 OnChange=%v，want %v", step, changes[len(changes)-1], want)
				}
				if got := date.Peek().Nanosecond(); tc.kind != DatePickerPrecisionDay && got != 0 {
					t.Fatalf("%s：时间精度输出纳秒应为 0，得到 %d", step, got)
				}
			}

			// 点击相邻行（+1）选中下一个时间值。
			dpTimeClickIndex(t, tt, tc.target, int(dpTimeSlider(t, tt, tc.target).Now)+1)
			check("点击下一项", tc.afterClick, 1)
			dpTimeSettle(tt)

			// 键盘 Home 到该列最小值。
			dpTimeKey(t, tt, tc.target, ui.KeyHome)
			check("键盘 Home", tc.afterHome, 2)
			dpTimeSettle(tt)

			// 键盘 End 到该列最大值。
			dpTimeKey(t, tt, tc.target, ui.KeyEnd)
			check("键盘 End", tc.afterEnd, 3)
			dpTimeSettle(tt)

			// 从最大值向下拖一行 → 索引减 1。
			dpTimeDragRows(t, tt, tc.target, 1)
			dpTimeSettle(tt)
			check("向下拖一行", tc.afterDrag, 4)

			dpTimeAssertSettled(t, tt)
		})
	}
}

// TestUIUXDatePickerTimeMinuteBoundaryLinkage 覆盖分钟精度下同时带时间的
// min=2026-03-15 10:30 / max=2026-04-10 08:45：时 / 分列在边界日期收紧，
// 切月 / 切时 / 切分时逐级夹取且不越界。
func TestUIUXDatePickerTimeMinuteBoundaryLinkage(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 10, 30, 0, 0, tz)
	max := time.Date(2026, 4, 10, 8, 45, 0, 0, tz)
	initial := min
	date := ui.NewSignal(initial)
	var selects int
	var changes, changeSees []time.Time
	tt := ui.NewTester(func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionMinute),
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
	dpTimeAssertColumns(t, tt, DatePickerPrecisionMinute, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(15, 31), dpRangeNums(10, 23), dpRangeNums(30, 59),
	})
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 0, 0)
	dpTimeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 1, 0)
	dpTimeAssertSlider(t, tt, loc().WheelDay, "15", 0, 16, 0)
	dpTimeAssertSlider(t, tt, loc().WheelHour, "10", 0, 13, 0)
	dpTimeAssertSlider(t, tt, loc().WheelMinute, "30", 0, 29, 0)

	check := func(step string, want time.Time, count int) {
		t.Helper()
		if !date.Peek().Equal(want) {
			t.Fatalf("%s：date=%v，want %v", step, date.Peek(), want)
		}
		if selects != count || len(changes) != count {
			t.Fatalf("%s：selects=%d changes=%d，want 各 %d", step, selects, len(changes), count)
		}
		if !changes[count-1].Equal(want) || !changeSees[count-1].Equal(want) {
			t.Fatalf("%s：回调参数=%v、回调内看到的值=%v，want %v", step, changes[count-1], changeSees[count-1], want)
		}
	}

	// 1) 在最小日期把时从 10 切到 11：分列 30..59 变为 0..59，原 30 分保留。
	dpTimeClickIndex(t, tt, loc().WheelHour, 1)
	check("min 日期切到 11 时", time.Date(2026, 3, 15, 11, 30, 0, 0, tz), 1)
	dpTimeAssertColumns(t, tt, DatePickerPrecisionMinute, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(15, 31), dpRangeNums(10, 23), dpRangeNums(0, 59),
	})
	dpTimeSettle(tt)

	// 2) 键盘 Home 把分切到 0。
	dpTimeKey(t, tt, loc().WheelMinute, ui.KeyHome)
	check("11 时切分到 0", time.Date(2026, 3, 15, 11, 0, 0, 0, tz), 2)
	dpTimeSettle(tt)

	// 3) 切回最小日期的 10 时：分候选收紧回 30..59，当前 0 分被夹到 30。
	dpTimeClickIndex(t, tt, loc().WheelHour, 0)
	check("min 日期切回 10 时夹分", time.Date(2026, 3, 15, 10, 30, 0, 0, tz), 3)
	dpTimeAssertSlider(t, tt, loc().WheelMinute, "30", 0, 29, 0)
	dpTimeSettle(tt)

	// 4) 切到最大月份 4 月：日 15→10、时 10→8、分 30 保留（<= max.Minute 45）。
	dpTimeClickIndex(t, tt, loc().WheelMonth, 1)
	check("切到 4 月联动夹取", time.Date(2026, 4, 10, 8, 30, 0, 0, tz), 4)
	dpTimeAssertColumns(t, tt, DatePickerPrecisionMinute, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(1, 10), dpRangeNums(0, 8), dpRangeNums(0, 45),
	})
	dpTimeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 1, 1)
	dpTimeAssertSlider(t, tt, loc().WheelDay, "10", 0, 9, 9)
	dpTimeAssertSlider(t, tt, loc().WheelHour, "8", 0, 8, 8)
	dpTimeAssertSlider(t, tt, loc().WheelMinute, "30", 0, 45, 30)
	dpTimeSettle(tt)

	// 5) 最大日期把时 8 切到 7：分列恢复 0..59。
	dpTimeClickIndex(t, tt, loc().WheelHour, 7)
	check("max 日期切到 7 时", time.Date(2026, 4, 10, 7, 30, 0, 0, tz), 5)
	dpTimeAssertColumns(t, tt, DatePickerPrecisionMinute, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(1, 10), dpRangeNums(0, 8), dpRangeNums(0, 59),
	})
	dpTimeSettle(tt)

	// 6) 键盘 End 把分切到 59。
	dpTimeKey(t, tt, loc().WheelMinute, ui.KeyEnd)
	check("7 时切分到 59", time.Date(2026, 4, 10, 7, 59, 0, 0, tz), 6)
	dpTimeSettle(tt)

	// 7) 再切回最大日期的 8 时：分候选收紧到 45，当前 59 分被夹到 45。
	dpTimeClickIndex(t, tt, loc().WheelHour, 8)
	check("max 日期切回 8 时夹分", time.Date(2026, 4, 10, 8, 45, 0, 0, tz), 7)
	dpTimeAssertColumns(t, tt, DatePickerPrecisionMinute, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(1, 10), dpRangeNums(0, 8), dpRangeNums(0, 45),
	})
	dpTimeAssertSlider(t, tt, loc().WheelMinute, "45", 0, 45, 45)
	dpTimeSettle(tt)

	// 8) 切回 3 月：日 10→15、时 8→10；分 45 仍在 30..59 内保留。
	dpTimeClickIndex(t, tt, loc().WheelMonth, 0)
	check("切回 3 月联动夹取", time.Date(2026, 3, 15, 10, 45, 0, 0, tz), 8)
	dpTimeAssertColumns(t, tt, DatePickerPrecisionMinute, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(15, 31), dpRangeNums(10, 23), dpRangeNums(30, 59),
	})
	dpTimeAssertSlider(t, tt, loc().WheelMonth, "3", 0, 1, 0)
	dpTimeAssertSlider(t, tt, loc().WheelDay, "15", 0, 16, 0)
	dpTimeAssertSlider(t, tt, loc().WheelHour, "10", 0, 13, 0)
	dpTimeAssertSlider(t, tt, loc().WheelMinute, "45", 0, 29, 15)
	dpTimeAssertSettled(t, tt)
}

// TestUIUXDatePickerTimeHourBoundary 验证 Hour 精度下 min/max 的时间只比较到
// 时、四列不含分 / 秒，并且写回 / 回调把分 / 秒 / 纳秒归零。
func TestUIUXDatePickerTimeHourBoundary(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 10, 30, 15, 0, tz)
	max := time.Date(2026, 4, 10, 8, 45, 45, 0, tz)
	initial := time.Date(2026, 3, 15, 10, 30, 15, 999, tz)
	date := ui.NewSignal(initial)
	var selects int
	var changes []time.Time
	tt := ui.NewTester(func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionHour),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	}, 390, 240)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
		t.Fatalf("Hour 精度范围内初始原值应保留且不回调：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
	}
	dpTimeAssertColumns(t, tt, DatePickerPrecisionHour, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(15, 31), dpRangeNums(10, 23),
	})
	dpTimeNoSlider(t, tt, loc().WheelMinute)
	dpTimeNoSlider(t, tt, loc().WheelSecond)
	dpTimeAssertSlider(t, tt, loc().WheelHour, "10", 0, 13, 0)

	dpTimeClickIndex(t, tt, loc().WheelMonth, 1)
	want := time.Date(2026, 4, 10, 8, 0, 0, 0, tz)
	if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
		t.Fatalf("Hour 精度切 4 月应联动夹到 08:00 并归零分/秒：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
	}
	dpTimeAssertColumns(t, tt, DatePickerPrecisionHour, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(1, 10), dpRangeNums(0, 8),
	})
	dpTimeAssertSlider(t, tt, loc().WheelHour, "8", 0, 8, 8)
	dpTimeSettle(tt)

	dpTimeClickIndex(t, tt, loc().WheelMonth, 0)
	want = time.Date(2026, 3, 15, 10, 0, 0, 0, tz)
	if !date.Peek().Equal(want) || selects != 2 || len(changes) != 2 || !changes[1].Equal(want) {
		t.Fatalf("Hour 精度切回 3 月应联动夹到 10:00：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
	}
	dpTimeAssertSettled(t, tt)
}

// TestUIUXDatePickerTimeSecondBoundaryLinkage 覆盖 Second 精度边界：秒列在
// min/max 日期收紧、切分时秒被夹进新候选，以及秒列拖动。
func TestUIUXDatePickerTimeSecondBoundaryLinkage(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 10, 30, 15, 0, tz)
	max := time.Date(2026, 4, 10, 8, 45, 45, 0, tz)
	initial := min
	date := ui.NewSignal(initial)
	var selects int
	var changes []time.Time
	tt := ui.NewTester(func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionSecond),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	}, 390, 240)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if selects != 0 || len(changes) != 0 || !date.Peek().Equal(initial) {
		t.Fatalf("Second 精度初始挂载不应回调或改写范围内值：selects=%d changes=%v date=%v", selects, changes, date.Peek())
	}
	dpTimeAssertColumns(t, tt, DatePickerPrecisionSecond, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(15, 31), dpRangeNums(10, 23),
		dpRangeNums(30, 59), dpRangeNums(15, 59),
	})
	dpTimeAssertSlider(t, tt, loc().WheelSecond, "15", 0, 44, 0)

	check := func(step string, want time.Time, count int) {
		t.Helper()
		if !date.Peek().Equal(want) {
			t.Fatalf("%s：date=%v，want %v", step, date.Peek(), want)
		}
		if selects != count || len(changes) != count {
			t.Fatalf("%s：selects=%d changes=%d，want 各 %d", step, selects, len(changes), count)
		}
		if !changes[count-1].Equal(want) {
			t.Fatalf("%s：最后一次 OnChange=%v，want %v", step, changes[count-1], want)
		}
	}

	// 1) 点击秒列下一项 16；2) Home 回 15。
	dpTimeClickIndex(t, tt, loc().WheelSecond, 1)
	check("click second 16", time.Date(2026, 3, 15, 10, 30, 16, 0, tz), 1)
	dpTimeSettle(tt)
	dpTimeKey(t, tt, loc().WheelSecond, ui.KeyHome)
	check("Home second 15", time.Date(2026, 3, 15, 10, 30, 15, 0, tz), 2)
	dpTimeSettle(tt)

	// 3) 分切到 31：秒候选从 15..59 放宽至 0..59，原 15 秒保留。
	dpTimeClickIndex(t, tt, loc().WheelMinute, 1)
	check("minute 30 -> 31", time.Date(2026, 3, 15, 10, 31, 15, 0, tz), 3)
	dpTimeAssertColumns(t, tt, DatePickerPrecisionSecond, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(15, 31), dpRangeNums(10, 23),
		dpRangeNums(30, 59), dpRangeNums(0, 59),
	})
	dpTimeSettle(tt)

	// 4) 在非边界分钟把秒切到 0；5) 分切回 30：秒候选收紧到 15..59，0 被夹到 15。
	dpTimeKey(t, tt, loc().WheelSecond, ui.KeyHome)
	check("minute 31 second Home 0", time.Date(2026, 3, 15, 10, 31, 0, 0, tz), 4)
	dpTimeSettle(tt)
	dpTimeClickIndex(t, tt, loc().WheelMinute, 0)
	check("minute 31 -> 30 clamps second", time.Date(2026, 3, 15, 10, 30, 15, 0, tz), 5)
	dpTimeAssertColumns(t, tt, DatePickerPrecisionSecond, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(15, 31), dpRangeNums(10, 23),
		dpRangeNums(30, 59), dpRangeNums(15, 59),
	})
	dpTimeAssertSlider(t, tt, loc().WheelSecond, "15", 0, 44, 0)
	dpTimeSettle(tt)

	// 6) 切到 4 月最大日期：秒列在 08:30 仍是 0..59（尚未到 max.Minute 45）。
	dpTimeClickIndex(t, tt, loc().WheelMonth, 1)
	check("month 3 -> 4", time.Date(2026, 4, 10, 8, 30, 15, 0, tz), 6)
	dpTimeAssertColumns(t, tt, DatePickerPrecisionSecond, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(1, 10), dpRangeNums(0, 8),
		dpRangeNums(0, 45), dpRangeNums(0, 59),
	})
	dpTimeSettle(tt)

	// 7) 9) 分切到 45（max.Minute）：秒候选收紧到 0..45，原 15 秒保留；秒 End 到 45。
	dpTimeKey(t, tt, loc().WheelMinute, ui.KeyEnd)
	check("max date minute End 45", time.Date(2026, 4, 10, 8, 45, 15, 0, tz), 7)
	dpTimeAssertColumns(t, tt, DatePickerPrecisionSecond, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(1, 10), dpRangeNums(0, 8),
		dpRangeNums(0, 45), dpRangeNums(0, 45),
	})
	dpTimeAssertSlider(t, tt, loc().WheelSecond, "15", 0, 45, 15)
	dpTimeSettle(tt)
	dpTimeKey(t, tt, loc().WheelSecond, ui.KeyEnd)
	check("max date second End 45", time.Date(2026, 4, 10, 8, 45, 45, 0, tz), 8)
	dpTimeSettle(tt)

	// 8) 从秒列最大值向下拖一行 → 44 秒。
	dpTimeDragRows(t, tt, loc().WheelSecond, 1)
	dpTimeSettle(tt)
	check("drag second 45 -> 44", time.Date(2026, 4, 10, 8, 45, 44, 0, tz), 9)
	dpTimeAssertSlider(t, tt, loc().WheelSecond, "44", 0, 45, 44)
	dpTimeAssertSettled(t, tt)
}

// TestUIUXDatePickerTimeCrossMidnightYear 覆盖跨午夜 / 跨年的时间范围：
// min=2025-12-31 22:30:15、max=2026-01-01 01:15:45，切年时年→月→日→时→分→秒
// 整条链路联动夹取，切回时同样收紧。
func TestUIUXDatePickerTimeCrossMidnightYear(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2025, 12, 31, 22, 30, 15, 0, tz)
	max := time.Date(2026, 1, 1, 1, 15, 45, 0, tz)
	initial := time.Date(2025, 12, 31, 23, 59, 50, 0, tz)
	date := ui.NewSignal(initial)
	var selects int
	var changes []time.Time
	tt := ui.NewTester(func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionSecond),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	}, 390, 240)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if selects != 0 || len(changes) != 0 || !date.Peek().Equal(initial) {
		t.Fatalf("跨午夜范围初始挂载不应回调或改写范围内值：selects=%d changes=%v date=%v", selects, changes, date.Peek())
	}
	dpTimeAssertColumns(t, tt, DatePickerPrecisionSecond, [][]string{
		{"2025", "2026"}, {"12"}, {"31"}, {"22", "23"},
		dpRangeNums(0, 59), dpRangeNums(0, 59),
	})
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2025", 0, 1, 0)
	dpTimeAssertSlider(t, tt, loc().WheelMonth, "12", 0, 0, 0)
	dpTimeAssertSlider(t, tt, loc().WheelDay, "31", 0, 0, 0)
	dpTimeAssertSlider(t, tt, loc().WheelHour, "23", 0, 1, 1)
	dpTimeAssertSlider(t, tt, loc().WheelMinute, "59", 0, 59, 59)
	dpTimeAssertSlider(t, tt, loc().WheelSecond, "50", 0, 59, 50)

	// 切到 2026 年：月→1、日→1、时→1、分→15、秒→45（max 点）。
	dpTimeClickIndex(t, tt, loc().WheelYear, 1)
	want := time.Date(2026, 1, 1, 1, 15, 45, 0, tz)
	if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
		t.Fatalf("跨年切到 2026 应夹到 max 01:15:45：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
	}
	dpTimeAssertColumns(t, tt, DatePickerPrecisionSecond, [][]string{
		{"2025", "2026"}, {"1"}, {"1"}, {"0", "1"},
		dpRangeNums(0, 15), dpRangeNums(0, 45),
	})
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 1, 1)
	dpTimeAssertSlider(t, tt, loc().WheelMonth, "1", 0, 0, 0)
	dpTimeAssertSlider(t, tt, loc().WheelDay, "1", 0, 0, 0)
	dpTimeAssertSlider(t, tt, loc().WheelHour, "1", 0, 1, 1)
	dpTimeAssertSlider(t, tt, loc().WheelMinute, "15", 0, 15, 15)
	dpTimeAssertSlider(t, tt, loc().WheelSecond, "45", 0, 45, 45)
	dpTimeSettle(tt)

	// 切回 2025 年：月→12、日→31、时→22、分→30；秒 45 仍在 15..59 内保留。
	dpTimeClickIndex(t, tt, loc().WheelYear, 0)
	want = time.Date(2025, 12, 31, 22, 30, 45, 0, tz)
	if !date.Peek().Equal(want) || selects != 2 || len(changes) != 2 || !changes[1].Equal(want) {
		t.Fatalf("跨年切回 2025 应夹到 min 日期 22:30:45：date=%v changes=%v selects=%d", date.Peek(), changes, selects)
	}
	dpTimeAssertColumns(t, tt, DatePickerPrecisionSecond, [][]string{
		{"2025", "2026"}, {"12"}, {"31"}, {"22", "23"},
		dpRangeNums(30, 59), dpRangeNums(15, 59),
	})
	dpTimeAssertSlider(t, tt, loc().WheelYear, "2025", 0, 1, 0)
	dpTimeAssertSlider(t, tt, loc().WheelMonth, "12", 0, 0, 0)
	dpTimeAssertSlider(t, tt, loc().WheelDay, "31", 0, 0, 0)
	dpTimeAssertSlider(t, tt, loc().WheelHour, "22", 0, 1, 0)
	dpTimeAssertSlider(t, tt, loc().WheelMinute, "30", 0, 29, 0)
	dpTimeAssertSlider(t, tt, loc().WheelSecond, "45", 0, 44, 30)
	dpTimeAssertSettled(t, tt)
}

// TestUIUXDatePickerTimeMinEqualsMax 覆盖带时间的 min==max 单点：Second 精度
// 保留到秒，Hour 精度截断到 08:00 并归零分 / 秒；View 构建期静默夹取写回，
// 弹层确认写回单点。
func TestUIUXDatePickerTimeMinEqualsMax(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local

	t.Run("second view clamps to single point silently", func(t *testing.T) {
		point := time.Date(2026, 4, 10, 8, 45, 30, 789, tz)
		initial := time.Date(2027, 1, 1, 0, 0, 0, 0, tz)
		date := ui.NewSignal(initial)
		var selects, changes int
		tt := ui.NewTester(func() {
			DatePickerView(date,
				DatePickerMin(point), DatePickerMax(point),
				DatePickerPrecision(DatePickerPrecisionSecond),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(time.Time) { changes++ }),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		want := time.Date(2026, 4, 10, 8, 45, 30, 0, tz)
		if !date.Peek().Equal(want) || selects != 0 || changes != 0 {
			t.Fatalf("min==max Second 初始超界应静默夹到单点：date=%v selects=%d changes=%d", date.Peek(), selects, changes)
		}
		dpTimeAssertColumns(t, tt, DatePickerPrecisionSecond, [][]string{
			{"2026"}, {"4"}, {"10"}, {"8"}, {"45"}, {"30"},
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, "2026", 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelDay, "10", 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelHour, "8", 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelMinute, "45", 0, 0, 0)
		dpTimeAssertSlider(t, tt, loc().WheelSecond, "30", 0, 0, 0)
	})

	t.Run("hour popup confirm trims to hour", func(t *testing.T) {
		point := time.Date(2026, 4, 10, 8, 45, 30, 789, tz)
		initial := time.Date(2027, 1, 1, 0, 0, 0, 0, tz)
		date := ui.NewSignal(initial)
		var selects int
		var confirms []time.Time
		tt := ui.NewTester(func() {
			DatePicker(date, DatePickerTitle("选择时间"),
				DatePickerMin(point), DatePickerMax(point),
				DatePickerPrecision(DatePickerPrecisionHour),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnConfirm(func(v time.Time) { confirms = append(confirms, v) }),
			)
		}, 390, 320)
		defer tt.Close()
		tt.Frame()
		if !date.Peek().Equal(initial) {
			t.Fatalf("Hour 弹层确认前不应改写 value：%v", date.Peek())
		}
		dpTimeAssertColumns(t, tt, DatePickerPrecisionHour, [][]string{
			{"2026"}, {"4"}, {"10"}, {"8"},
		})
		dpTimeNoSlider(t, tt, loc().WheelMinute)
		dpTimeNoSlider(t, tt, loc().WheelSecond)
		if err := tt.Click(loc().ConfirmPicker); err != nil {
			t.Fatalf("点击确定失败：%v", err)
		}
		tt.Frame()
		want := time.Date(2026, 4, 10, 8, 0, 0, 0, tz)
		if !date.Peek().Equal(want) || len(confirms) != 1 || !confirms[0].Equal(want) || selects != 1 {
			t.Fatalf("Hour 弹层确认应写回 08:00:00 并回调一次：date=%v confirms=%v selects=%d", date.Peek(), confirms, selects)
		}
	})
}

// TestUIUXDatePickerTimeViewExternalSet 验证显式时间范围下 DatePickerView 的
// 外部 Set：超界夹取并写回、只回调一次；范围内保留原值、回调按精度归一；
// 默认兼容模式只扩展年份列并按时间精度归一回调。
func TestUIUXDatePickerTimeViewExternalSet(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local

	t.Run("minute strict clamp and in-range raw", func(t *testing.T) {
		min := time.Date(2026, 3, 15, 10, 30, 0, 0, tz)
		max := time.Date(2026, 4, 10, 8, 45, 0, 0, tz)
		initial := time.Date(2026, 3, 16, 9, 0, 30, 123, tz)
		date := ui.NewSignal(initial)
		var selects int
		var changes, changeSees []time.Time
		tt := ui.NewTester(func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionMinute),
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
			t.Fatalf("Minute 显式范围初始范围内值应保留且不回调：selects=%d changes=%v date=%v", selects, changes, date.Peek())
		}
		dpTimeAssertSlider(t, tt, loc().WheelHour, "9", 0, 23, 9)
		dpTimeAssertSlider(t, tt, loc().WheelMinute, "0", 0, 59, 0)

		below := time.Date(2026, 3, 15, 10, 29, 59, 999, tz)
		wantBelow := time.Date(2026, 3, 15, 10, 30, 0, 0, tz)
		date.Set(below)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(wantBelow) || selects != 1 || len(changes) != 1 ||
			!changes[0].Equal(wantBelow) || !changeSees[0].Equal(wantBelow) {
			t.Fatalf("Minute 外部超下限应夹到 10:30 并写回/回调一次：date=%v selects=%d changes=%v sees=%v",
				date.Peek(), selects, changes, changeSees)
		}
		dpTimeAssertColumns(t, tt, DatePickerPrecisionMinute, [][]string{
			{"2026"}, {"3", "4"}, dpRangeNums(15, 31), dpRangeNums(10, 23), dpRangeNums(30, 59),
		})
		dpTimeAssertSlider(t, tt, loc().WheelMinute, "30", 0, 29, 0)
		dpTimeSettle(tt)

		inRange := time.Date(2026, 3, 16, 9, 45, 30, 999, tz)
		wantEff := time.Date(2026, 3, 16, 9, 45, 0, 0, tz)
		date.Set(inRange)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(inRange) || selects != 2 || len(changes) != 2 ||
			!changes[1].Equal(wantEff) || !changeSees[1].Equal(inRange) {
			t.Fatalf("Minute 范围内外部 Set 应保留原值、回调归零秒：date=%v selects=%d changes=%v sees=%v",
				date.Peek(), selects, changes, changeSees)
		}
		dpTimeAssertSlider(t, tt, loc().WheelMinute, "45", 0, 59, 45)
		dpTimeSettle(tt)

		above := time.Date(2026, 4, 10, 8, 46, 0, 0, tz)
		wantAbove := time.Date(2026, 4, 10, 8, 45, 0, 0, tz)
		date.Set(above)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(wantAbove) || selects != 3 || len(changes) != 3 ||
			!changes[2].Equal(wantAbove) || !changeSees[2].Equal(wantAbove) {
			t.Fatalf("Minute 外部超上限应夹到 08:45 并写回/回调一次：date=%v selects=%d changes=%v sees=%v",
				date.Peek(), selects, changes, changeSees)
		}
		dpTimeAssertColumns(t, tt, DatePickerPrecisionMinute, [][]string{
			{"2026"}, {"3", "4"}, dpRangeNums(1, 10), dpRangeNums(0, 8), dpRangeNums(0, 45),
		})
		dpTimeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 1, 1)
		dpTimeAssertSlider(t, tt, loc().WheelDay, "10", 0, 9, 9)
		dpTimeAssertSlider(t, tt, loc().WheelHour, "8", 0, 8, 8)
		dpTimeAssertSlider(t, tt, loc().WheelMinute, "45", 0, 45, 45)
		dpTimeAssertSettled(t, tt)
	})

	t.Run("hour strict zeroes lower fields on clamp", func(t *testing.T) {
		min := time.Date(2026, 3, 15, 10, 30, 0, 0, tz)
		max := time.Date(2026, 4, 10, 8, 45, 0, 0, tz)
		initial := time.Date(2026, 3, 16, 9, 45, 30, 999, tz)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := ui.NewTester(func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionHour),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(initial) || selects != 0 || len(changes) != 0 {
			t.Fatalf("Hour 显式范围初始范围内原值应保留且不回调：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		dpTimeNoSlider(t, tt, loc().WheelMinute)
		dpTimeNoSlider(t, tt, loc().WheelSecond)
		dpTimeAssertSlider(t, tt, loc().WheelHour, "9", 0, 23, 9)

		below := time.Date(2026, 3, 15, 9, 59, 59, 999, tz)
		wantBelow := time.Date(2026, 3, 15, 10, 0, 0, 0, tz)
		date.Set(below)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(wantBelow) || selects != 1 || len(changes) != 1 || !changes[0].Equal(wantBelow) {
			t.Fatalf("Hour 外部超下限应夹到 10:00 并归零分/秒：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		dpTimeSettle(tt)

		inRange := time.Date(2026, 3, 16, 11, 45, 30, 999, tz)
		wantEff := time.Date(2026, 3, 16, 11, 0, 0, 0, tz)
		date.Set(inRange)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(inRange) || selects != 2 || len(changes) != 2 || !changes[1].Equal(wantEff) {
			t.Fatalf("Hour 范围内外部 Set 应保留原值、回调归零分/秒：date=%v selects=%d changes=%v",
				date.Peek(), selects, changes)
		}
		dpTimeSettle(tt)

		above := time.Date(2026, 4, 10, 9, 0, 0, 0, tz)
		wantAbove := time.Date(2026, 4, 10, 8, 0, 0, 0, tz)
		date.Set(above)
		tt.Frame()
		tt.Frame()
		if !date.Peek().Equal(wantAbove) || selects != 3 || len(changes) != 3 || !changes[2].Equal(wantAbove) {
			t.Fatalf("Hour 外部超上限应夹到 08:00 并写回：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
		}
		dpTimeAssertSlider(t, tt, loc().WheelHour, "8", 0, 8, 8)
		dpTimeAssertSettled(t, tt)
	})

	t.Run("default compat expands year only and normalizes callback", func(t *testing.T) {
		now := time.Now()
		year := now.Year()
		initial := time.Date(year, 3, 15, 9, 15, 30, 0, tz)
		future := time.Date(year+20, 5, 6, 7, 45, 30, 0, tz)
		date := ui.NewSignal(initial)
		var selects int
		var changes []time.Time
		tt := ui.NewTester(func() {
			DatePickerView(date,
				DatePickerPrecision(DatePickerPrecisionHour),
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if selects != 0 || len(changes) != 0 || !date.Peek().Equal(initial) {
			t.Fatalf("默认兼容 Hour 初始挂载不应回调或改写值：selects=%d changes=%v date=%v", selects, changes, date.Peek())
		}
		date.Set(future)
		tt.Frame()
		tt.Frame()
		wantEff := time.Date(year+20, 5, 6, 7, 0, 0, 0, tz)
		if !date.Peek().Equal(future) || selects != 1 || len(changes) != 1 || !changes[0].Equal(wantEff) {
			t.Fatalf("默认兼容 Hour 外部大年份应保留原值、扩展年列并回调归零分/秒：date=%v selects=%d changes=%v",
				date.Peek(), selects, changes)
		}
		dpTimeAssertColumns(t, tt, DatePickerPrecisionHour, [][]string{
			dpRangeNums(year-10, year+20), dpRangeNums(1, 12), dpRangeNums(1, 31), dpRangeNums(0, 23),
		})
		dpTimeAssertSlider(t, tt, loc().WheelYear, strconv.Itoa(year+20), 0, 30, 30)
		dpTimeAssertSlider(t, tt, loc().WheelMonth, "5", 0, 11, 4)
		dpTimeAssertSlider(t, tt, loc().WheelDay, "6", 0, 30, 5)
		dpTimeAssertSlider(t, tt, loc().WheelHour, "7", 0, 23, 7)
		dpTimeAssertSettled(t, tt)
	})
}

// TestUIUXDatePickerTimeRenderLabel 验证 DatePickerRenderLabel 在 Second 精度
// 依次收到 year/month/day/hour/minute/second kind 与正确数值，Hour 精度只收到
// 到 hour；自定义标签不改变列数、可点击，并沿用本地化旧列名与时间列朗读名。
func TestUIUXDatePickerTimeRenderLabel(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 10, 30, 15, 0, tz)
	max := time.Date(2026, 4, 10, 8, 45, 45, 0, tz)
	initial := min

	t.Run("second precision all six kinds", func(t *testing.T) {
		var calls []dpTimeCall
		var changes []time.Time
		date := ui.NewSignal(initial)
		tt := ui.NewTester(func() {
			DatePickerView(date,
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionSecond),
				DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
				DatePickerRenderLabel(func(kind DatePickerPrecisionKind, value int) ui.Element {
					calls = append(calls, dpTimeCall{kind: kind, value: value})
					return ui.Text(fmt.Sprintf("%s=%d", kind, value))
				}),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()

		for _, tc := range []struct {
			kind DatePickerPrecisionKind
			want []int
		}{
			{DatePickerPrecisionYear, []int{2026}},
			{DatePickerPrecisionMonth, []int{3, 4}},
			{DatePickerPrecisionDay, dpTimeIntRange(15, 31)},
			{DatePickerPrecisionHour, dpTimeIntRange(10, 23)},
			{DatePickerPrecisionMinute, dpTimeIntRange(30, 59)},
			{DatePickerPrecisionSecond, dpTimeIntRange(15, 59)},
		} {
			if got := dpTimeCallValues(calls, tc.kind); !slices.Equal(got, tc.want) {
				t.Errorf("RenderLabel kind %q 收到值 %v，want %v", tc.kind, got, tc.want)
			}
		}
		if len(calls) != 1+2+17+14+30+45 {
			t.Errorf("RenderLabel 总调用次数=%d，want 109", len(calls))
		}
		for _, c := range calls {
			switch c.kind {
			case DatePickerPrecisionYear, DatePickerPrecisionMonth, DatePickerPrecisionDay,
				DatePickerPrecisionHour, DatePickerPrecisionMinute, DatePickerPrecisionSecond:
			default:
				t.Errorf("RenderLabel 收到意外 kind %q（value=%d）", c.kind, c.value)
			}
		}
		for _, text := range []string{
			"year=2026", "month=3", "month=4", "day=15", "day=31",
			"hour=10", "hour=23", "minute=30", "minute=59", "second=15", "second=59",
		} {
			if !tt.HasExactText(text) {
				t.Errorf("自定义标签 %q 未显示，texts=%q", text, tt.Texts())
			}
		}
		for _, label := range dpTimeLabels(DatePickerPrecisionSecond) {
			dpTimeSlider(t, tt, label)
		}
		// 自定义标签的整行点击仍按原始候选值写回并回调一次。
		if err := tt.Click("second=16"); err != nil {
			t.Fatalf("点击自定义标签 second=16 失败：%v", err)
		}
		tt.Frame()
		want := time.Date(2026, 3, 15, 10, 30, 16, 0, tz)
		if !date.Peek().Equal(want) || len(changes) != 1 || !changes[0].Equal(want) {
			t.Fatalf("点击自定义标签 second=16 应写回 10:30:16：date=%v changes=%v", date.Peek(), changes)
		}
		for _, label := range dpTimeLabels(DatePickerPrecisionSecond) {
			dpTimeSlider(t, tt, label)
		}
	})

	t.Run("hour precision stops at hour kind", func(t *testing.T) {
		var calls []dpTimeCall
		tt := ui.NewTester(func() {
			DatePickerView(ui.NewSignal(initial),
				DatePickerMin(min), DatePickerMax(max),
				DatePickerPrecision(DatePickerPrecisionHour),
				DatePickerRenderLabel(func(kind DatePickerPrecisionKind, value int) ui.Element {
					calls = append(calls, dpTimeCall{kind: kind, value: value})
					return ui.Text(fmt.Sprintf("%s=%d", kind, value))
				}),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		if got := dpTimeCallValues(calls, DatePickerPrecisionYear); !slices.Equal(got, []int{2026}) {
			t.Errorf("Hour 精度年列值=%v，want [2026]", got)
		}
		if got := dpTimeCallValues(calls, DatePickerPrecisionMonth); !slices.Equal(got, []int{3, 4}) {
			t.Errorf("Hour 精度月列值=%v，want [3 4]", got)
		}
		if got := dpTimeCallValues(calls, DatePickerPrecisionDay); !slices.Equal(got, dpTimeIntRange(15, 31)) {
			t.Errorf("Hour 精度日列值=%v，want 15..31", got)
		}
		if got := dpTimeCallValues(calls, DatePickerPrecisionHour); !slices.Equal(got, dpTimeIntRange(10, 23)) {
			t.Errorf("Hour 精度时列值=%v，want 10..23", got)
		}
		if got := dpTimeCallValues(calls, DatePickerPrecisionMinute); len(got) != 0 {
			t.Errorf("Hour 精度不应调用 Minute 标签，得到 %v", got)
		}
		if got := dpTimeCallValues(calls, DatePickerPrecisionSecond); len(got) != 0 {
			t.Errorf("Hour 精度不应调用 Second 标签，得到 %v", got)
		}
		if len(calls) != 1+2+17+14 {
			t.Errorf("Hour 精度 RenderLabel 调用次数=%d，want 34", len(calls))
		}
		for _, text := range []string{"year=2026", "day=15", "hour=10", "hour=23"} {
			if !tt.HasExactText(text) {
				t.Errorf("Hour 精度自定义标签 %q 未显示，texts=%q", text, tt.Texts())
			}
		}
		dpTimeNoSlider(t, tt, loc().WheelMinute)
		dpTimeNoSlider(t, tt, loc().WheelSecond)
	})
}

// TestUIUXDatePickerTimePopupMinuteAndSecond 验证弹层 Minute / Second 精度：
// 滚轮草稿变化只触发 OnChange 且不改 value；确认时写回归零后的值并按旧顺序
// 触发 OnConfirm。
func TestUIUXDatePickerTimePopupMinuteAndSecond(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 10, 0, 0, 0, tz)
	max := time.Date(2026, 4, 10, 9, 0, 0, 0, tz)
	initial := time.Date(2026, 3, 16, 9, 15, 30, 999, tz)

	for _, tc := range []struct {
		name      string
		kind      DatePickerPrecisionKind
		target    string
		wantDraft time.Time
	}{
		{
			name: "minute", kind: DatePickerPrecisionMinute, target: loc().WheelMinute,
			wantDraft: time.Date(2026, 3, 16, 9, 16, 0, 0, tz),
		},
		{
			name: "second", kind: DatePickerPrecisionSecond, target: loc().WheelSecond,
			wantDraft: time.Date(2026, 3, 16, 9, 15, 31, 0, tz),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			date := ui.NewSignal(initial)
			var changes, confirms []time.Time
			tt := ui.NewTester(func() {
				DatePicker(date, DatePickerTitle("选择时间"),
					DatePickerMin(min), DatePickerMax(max),
					DatePickerPrecision(tc.kind),
					DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
					DatePickerOnConfirm(func(v time.Time) { confirms = append(confirms, v) }),
				)
			}, 390, 320)
			defer tt.Close()
			tt.Frame()
			if !date.Peek().Equal(initial) || len(changes) != 0 || len(confirms) != 0 {
				t.Fatalf("弹层初始挂载不应改写或回调：date=%v changes=%v confirms=%v", date.Peek(), changes, confirms)
			}
			dpTimeClickIndex(t, tt, tc.target, int(dpTimeSlider(t, tt, tc.target).Now)+1)
			if !date.Peek().Equal(initial) || len(changes) != 1 || !changes[0].Equal(tc.wantDraft) {
				t.Fatalf("滚轮草稿变化应只触发 OnChange 且不改 value：date=%v changes=%v", date.Peek(), changes)
			}
			if err := tt.Click(loc().ConfirmPicker); err != nil {
				t.Fatalf("点击确定失败：%v", err)
			}
			tt.Frame()
			if !date.Peek().Equal(tc.wantDraft) || len(confirms) != 1 || !confirms[0].Equal(tc.wantDraft) || len(changes) != 1 {
				t.Fatalf("确认应写回归零后的草稿且只回调一次：date=%v changes=%v confirms=%v", date.Peek(), changes, confirms)
			}
		})
	}
}

// TestUIUXDatePickerTimeZeroSignalStrict 验证零值信号在显式时间范围下的构建
// 不写回 / 不回调，滚轮暂显夹取后的最大点，首次键盘交互写回并按精度归一。
func TestUIUXDatePickerTimeZeroSignalStrict(t *testing.T) {
	withPickerDefaultLocale(t)
	tz := time.Local
	min := time.Date(2026, 3, 15, 10, 30, 0, 0, tz)
	max := time.Date(2026, 4, 10, 8, 45, 0, 0, tz)
	date := ui.NewSignal(time.Time{})
	var selects int
	var changes []time.Time
	tt := ui.NewTester(func() {
		DatePickerView(date,
			DatePickerMin(min), DatePickerMax(max),
			DatePickerPrecision(DatePickerPrecisionMinute),
			DatePickerOnSelect(func() { selects++ }),
			DatePickerOnChange(func(v time.Time) { changes = append(changes, v) }),
		)
	}, 390, 240)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if !date.Peek().IsZero() || selects != 0 || len(changes) != 0 {
		t.Fatalf("零值显式时间范围初始挂载不应写回或回调：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
	}
	dpTimeAssertColumns(t, tt, DatePickerPrecisionMinute, [][]string{
		{"2026"}, {"3", "4"}, dpRangeNums(1, 10), dpRangeNums(0, 8), dpRangeNums(0, 45),
	})
	dpTimeAssertSlider(t, tt, loc().WheelMonth, "4", 0, 1, 1)
	dpTimeAssertSlider(t, tt, loc().WheelDay, "10", 0, 9, 9)
	dpTimeAssertSlider(t, tt, loc().WheelHour, "8", 0, 8, 8)
	dpTimeAssertSlider(t, tt, loc().WheelMinute, "45", 0, 45, 45)

	dpTimeKey(t, tt, loc().WheelMinute, ui.KeyHome)
	want := time.Date(2026, 4, 10, 8, 0, 0, 0, tz)
	if !date.Peek().Equal(want) || selects != 1 || len(changes) != 1 || !changes[0].Equal(want) {
		t.Fatalf("零值首次滚动应写回夹取后的有效日期并回调一次：date=%v selects=%d changes=%v", date.Peek(), selects, changes)
	}
	dpTimeAssertSlider(t, tt, loc().WheelMinute, "0", 0, 45, 0)
	dpTimeAssertSettled(t, tt)
}
