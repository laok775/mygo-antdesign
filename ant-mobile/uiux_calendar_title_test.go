package antmobile

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 本文件覆盖 Calendar Picker 系列顶部标题的节点化与隐藏（Round 12）：
//   - CalendarTitleContent(fn func() ui.Element)：对应 antd-mobile
//     CalendarPickerViewProps.title 的 ReactNode 形态；仅 PickerView / Picker /
//     CalendarPickerRange 四个入口生效，普通 Calendar / CalendarRange 忽略
//     （回调不调用）；非 nil 且返回有效 Element 替换默认标题，nil / 零值回退
//     CalendarTitle / Locale 默认文本；继承标题字号 / 颜色 / 字重、单行裁剪、
//     不撑破 320 窄窗；弹层中避让关闭按钮；
//   - CalendarHideTitle(b bool)：对应 title=false，默认 false；true 时整个
//     Picker 标题栏不构建、不占位、不调用 TitleContent，日历列表 / 点击 /
//     滚动 / 确认 / 取消照常；与 CalendarHideHeader（普通 Calendar 月头）
//     互不混用。
//
// 默认零变化：不传 / 显式 nil / false 的场景整图逐像素一致。本文件改动前
// （HEAD 9da71072，390 宽、calcEntryTester 基准）四个 Picker 入口的整图
// SHA-256（当前 Windows 字体环境；按 Round 11 传统不写死跨平台断言，改为
// 默认 vs nil/false 的哈希相等断言 + 逐像素断言）：
//
//	CalendarPickerView       b6f0b081fbf258c20ef0d67ff17b5f3465af3dc87c43681fa5a7bb1daeb41cc9
//	CalendarPickerViewRange  c55ce995f5e3b799a419d06b4281b6956bdec7428b880e48ddbfc0753616b670
//	CalendarPicker           46ae355699fc2d3b9c6800b9c7e033ea07d2dc785cfe0a60752afe56be08eb3a
//	CalendarPickerRange      f8f03077e548c6f8887b9581b021843359c70e8298845e8bed5a4c2867065af3
//
// 颜色断言基于 Light 主题：Text=#333333、Danger=#ff3141、Primary=#1677ff。
// 复用同包既有 helper（calc* / cald* / calSlot* / uiuxLifecycleSettle）。

var calTitlePickerEntries = []string{
	"CalendarPickerView", "CalendarPickerViewRange",
	"CalendarPicker", "CalendarPickerRange",
}

const calTitleLongText = "一段非常非常长的自定义标题用于验证单行省略不会撑破窄窗宽度"

func calTitleHash(tt *ui.Tester) string {
	img := tt.Image()
	if img == nil {
		return ""
	}
	sum := sha256.Sum256(img.Pix)
	return hex.EncodeToString(sum[:])
}

// calTitleTester 在 Light 主题、指定宽度下构建并稳定渲染。popup=true 时与
// caldNewTester 相同推进 Popup 入场动画；popup=false 仅走两帧（用于初始
// open=false 的 Popup，再由测试自行 uiuxLifecycleSettle）。
func calTitleTester(t *testing.T, w, h float32, popup bool, build func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		build()
	}, w, h)
	if popup {
		for i := 0; i < 4; i++ {
			tt.Frame()
		}
		tt.Advance(900 * time.Millisecond)
		tt.Frame()
		tt.Frame()
	} else {
		tt.Frame()
		tt.Frame()
	}
	t.Cleanup(tt.Close)
	return tt
}

func calTitleEntryTester(t *testing.T, w float32, entry string, extra ...CalendarOption) *ui.Tester {
	t.Helper()
	return calTitleTester(t, w, calcEntryHeight(entry), calcIsPopup(entry), calcEntryBuild(entry, extra...))
}

func calTitleAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func calTitleNear(a, b float32) bool { return calTitleAbs(a-b) <= 0.75 }

func calTitleRectNear(a, b ui.Rect) bool {
	return calTitleNear(a.X, b.X) && calTitleNear(a.Y, b.Y) &&
		calTitleNear(a.W, b.W) && calTitleNear(a.H, b.H)
}

func calTitleWithin(inner, outer ui.Rect) bool {
	return inner.X >= outer.X-0.75 && inner.Y >= outer.Y-0.75 &&
		inner.X+inner.W <= outer.X+outer.W+0.75 &&
		inner.Y+inner.H <= outer.Y+outer.H+0.75
}

// calTitleOverlap 报告两个矩形是否有实际重叠（贴边不算）。
func calTitleOverlap(a, b ui.Rect) bool {
	return a.X < b.X+b.W-0.01 && b.X < a.X+a.W-0.01 &&
		a.Y < b.Y+b.H-0.01 && b.Y < a.Y+a.H-0.01
}

func calTitleFind(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("找不到文本 %q；texts=%q", name, tt.Texts()[:min(20, len(tt.Texts()))])
	}
	return r
}

func calTitleDate(t *testing.T, tt *ui.Tester, iso string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, iso)
	if !ok {
		t.Fatalf("找不到日期按钮 %q；AccessAll=%+v", iso, tt.AccessAll())
	}
	return info.Bounds
}

func calTitleClose(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, loc().Close)
	if !ok {
		t.Fatalf("找不到关闭按钮 %q；AccessAll=%+v", loc().Close, tt.AccessAll())
	}
	return info.Bounds
}

func calTitleConfirm(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, loc().CalendarConfirm)
	if !ok {
		t.Fatalf("找不到确认按钮 %q；AccessAll=%+v", loc().CalendarConfirm, tt.AccessAll())
	}
	return info.Bounds
}

func calTitleFocusables(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		if a.Focusable {
			out = append(out, fmt.Sprintf("%v:%s", a.Role, a.Name))
		}
	}
	return out
}

func calTitleSameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestUIUXCalendarTitleDefaultPixels 覆盖四个 Picker 入口：完全不传新选项与
// 显式传入 CalendarTitleContent(nil) / CalendarHideTitle(false) 时整图逐像素
// 一致、SHA-256 相同（改动前基线哈希见文件头注释）。
func TestUIUXCalendarTitleDefaultPixels(t *testing.T) {
	nilFalse := []CalendarOption{CalendarTitleContent(nil), CalendarHideTitle(false)}
	for _, entry := range calTitlePickerEntries {
		t.Run(entry, func(t *testing.T) {
			def := calcEntryTester(t, entry)
			got := calcEntryTester(t, entry, nilFalse...)
			caldSameImage(t, entry+" 默认 vs 显式 nil/false 新选项", got, def)
			hd, hg := calTitleHash(def), calTitleHash(got)
			if hd == "" || hg == "" {
				t.Fatalf("无渲染帧：def=%q got=%q", hd, hg)
			}
			if hd != hg {
				t.Errorf("%s 默认整图 SHA-256 应保持：def=%s got=%s", entry, hd, hg)
			}
			t.Logf("%s default sha256=%s (改动前基线一致)", entry, hd)
		})
	}
}

// TestUIUXCalendarTitleContentReplaces 覆盖节点标题替换：
//   - 四个 Picker 入口有效自定义节点替换默认标题文本；原 CalendarTitle/
//     Locale 标题不再显示，自定义文本可见、水平居中；
//   - 日期列表位置 / 格子高度 / 标题高度保持默认（同短文本测）；
//   - CalendarTitleContent 与 CalendarTitle 的传入顺序不影响 Content 优先。
func TestUIUXCalendarTitleContentReplaces(t *testing.T) {
	for _, entry := range calTitlePickerEntries {
		t.Run(entry, func(t *testing.T) {
			def := calcEntryTester(t, entry)
			var calls int
			got := calcEntryTester(t, entry, CalendarTitleContent(func() ui.Element {
				calls++
				return ui.Text("自定义标题")
			}))
			if calls != 1 {
				t.Fatalf("TitleContent 应在视图构建时调用一次，got %d", calls)
			}
			if !got.HasExactText("自定义标题") {
				t.Fatalf("自定义标题应显示；texts=%q", got.Texts()[:min(20, len(got.Texts()))])
			}
			if got.HasExactText("选择日期") || got.HasExactText(loc().CalendarTitle) {
				t.Errorf("Content 替换后不应仍显示 CalendarTitle / 默认标题；texts=%q", got.Texts()[:min(20, len(got.Texts()))])
			}
			defDate := calTitleDate(t, def, "2026-12-10")
			gotDate := calTitleDate(t, got, "2026-12-10")
			if !calTitleRectNear(defDate, gotDate) {
				t.Errorf("自定义标题不应改变日期格位置/高度：def=%+v got=%+v", defDate, gotDate)
			}
			tr := calTitleFind(t, got, "自定义标题")
			if !calTitleNear(tr.X+tr.W/2, 195) {
				t.Errorf("自定义标题应水平居中（390/2=195）：rect=%+v", tr)
			}
			if tr.H > defDate.H || tr.H > 40 {
				t.Errorf("短文本自定义标题不应改变标题行高：title=%+v", tr)
			}
		})
	}

	// CalendarTitle 与 CalendarTitleContent 同时传：无论先后，有效 Content 优先。
	for _, entry := range calTitlePickerEntries {
		orders := []struct {
			name string
			opts func(fn func() ui.Element) []CalendarOption
		}{
			{"content after title", func(fn func() ui.Element) []CalendarOption {
				return []CalendarOption{CalendarTitle("旧标题"), CalendarTitleContent(fn)}
			}},
			{"content before title", func(fn func() ui.Element) []CalendarOption {
				return []CalendarOption{CalendarTitleContent(fn), CalendarTitle("旧标题")}
			}},
		}
		for _, order := range orders {
			t.Run(entry+"/"+order.name, func(t *testing.T) {
				var calls int
				got := calcEntryTester(t, entry, order.opts(func() ui.Element {
					calls++
					return ui.Text("覆盖标题")
				})...)
				if calls != 1 {
					t.Fatalf("TitleContent 应调用一次，got %d", calls)
				}
				if !got.HasExactText("覆盖标题") {
					t.Fatalf("Content 应覆盖 CalendarTitle 文本；texts=%q", got.Texts()[:min(20, len(got.Texts()))])
				}
				if got.HasExactText("旧标题") || got.HasExactText("选择日期") {
					t.Errorf("Content 优先时不应显示 CalendarTitle 文本；texts=%q", got.Texts()[:min(20, len(got.Texts()))])
				}
			})
		}
	}
}

// TestUIUXCalendarTitleContentFallback 覆盖回退：
//   - 返回零值 ui.Element{} 回退 CalendarTitle（回调内创建但未返回的节点
//     一并移除；【整图】与默认一致、不残留临时文本）；
//   - 显式 CalendarTitleContent(nil) 清除此前回调并等同未设置；
//   - CalendarTitle("")（HideTitle=false）仍回退当前 Locale 的 CalendarTitle。
func TestUIUXCalendarTitleContentFallback(t *testing.T) {
	for _, entry := range calTitlePickerEntries {
		t.Run(entry+"/zero fallback", func(t *testing.T) {
			def := calcEntryTester(t, entry)
			var calls int
			got := calcEntryTester(t, entry, CalendarTitleContent(func() ui.Element {
				calls++
				_ = ui.Text("不应残留的临时节点")
				return ui.Element{}
			}))
			if calls != 1 {
				t.Fatalf("零值回退时回调仍应调用一次，got %d", calls)
			}
			caldSameImage(t, entry+" 零值 Content 回退默认", got, def)
			if got.HasExactText("不应残留的临时节点") {
				t.Errorf("回调创建但未返回的节点应随槽移除；texts=%q", got.Texts()[:min(20, len(got.Texts()))])
			}
			if !got.HasExactText("选择日期") {
				t.Errorf("零值 Content 应回退 CalendarTitle 文本；texts=%q", got.Texts()[:min(20, len(got.Texts()))])
			}
		})
	}

	t.Run("nil content clears previous builder", func(t *testing.T) {
		def := calcEntryTester(t, "CalendarPickerView")
		var calls int
		got := calcEntryTester(t, "CalendarPickerView",
			CalendarTitleContent(func() ui.Element { calls++; return ui.Text("先前的标题") }),
			CalendarTitleContent(nil),
		)
		if calls != 0 {
			t.Errorf("后传 nil 清除先前回调后不应调用，got %d", calls)
		}
		caldSameImage(t, "CalendarTitleContent(nil) 清除先前 builder 回退默认", got, def)
	})

	t.Run("valid empty node replaces default text", func(t *testing.T) {
		got := calcEntryTester(t, "CalendarPickerView", CalendarTitleContent(func() ui.Element {
			return ui.Box()
		}))
		if got.HasExactText("选择日期") || got.HasExactText(loc().CalendarTitle) {
			t.Errorf("返回有效但视觉为空的节点应视为有意替换，不回退文本；texts=%q", got.Texts()[:min(20, len(got.Texts()))])
		}
	})

	t.Run("empty CalendarTitle falls back current locale", func(t *testing.T) {
		old := CurrentLocale()
		t.Cleanup(func() { SetLocale(old) })
		l := DefaultLocale()
		l.CalendarTitle = "本地化标题"
		SetLocale(l)
		for _, entry := range calTitlePickerEntries {
			t.Run(entry, func(t *testing.T) {
				empty := calcEntryTester(t, entry, CalendarTitle(""))
				if !empty.HasExactText("本地化标题") {
					t.Fatalf("title \"\" 应回退当前 Locale 标题；texts=%q", empty.Texts()[:min(20, len(empty.Texts()))])
				}
				if empty.HasExactText("选择日期") {
					t.Error("title \"\" 不应保留 CalendarTitle 的旧文本")
				}
				explicit := calcEntryTester(t, entry, CalendarTitle("本地化标题"))
				caldSameImage(t, entry+" title \"\" 回退 Locale vs 显式 Locale 文本", empty, explicit)
			})
		}

		t.Run("zero content with empty title falls back locale", func(t *testing.T) {
			var calls int
			got := calcEntryTester(t, "CalendarPickerView", CalendarTitle(""), CalendarTitleContent(func() ui.Element {
				calls++
				return ui.Element{}
			}))
			if calls != 1 || !got.HasExactText("本地化标题") {
				t.Fatalf("空 title + 零值 Content 应回退 Locale：calls=%d texts=%q", calls, got.Texts()[:min(20, len(got.Texts()))])
			}
		})
	})
}

// TestUIUXCalendarTitleContentCallCounts 覆盖调用次数：
//   - PickerView / PickerViewRange：每次视图构建调用一次；后续帧、改选日期、
//     外部信号变化不再次调用；
//   - CalendarPicker / CalendarPickerRange：初始 open=false 不构建 / 不调用；
//     首次打开构建一次；默认保活的关闭重开不再调用，仍显示同一标题节点；
//     初始 open=true 时构建一次；外部 day 变化不再次调用。
func TestUIUXCalendarTitleContentCallCounts(t *testing.T) {
	t.Run("PickerView once per build", func(t *testing.T) {
		day := calcSig(2026, time.December, 10)
		var calls int
		tt := calTitleTester(t, 390, 700, false, func() {
			CalendarPickerView(day,
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarTitleContent(func() ui.Element {
					calls++
					return ui.Text("调用一次")
				}),
			)
		})
		if calls != 1 {
			t.Fatalf("初始构建应调用一次，got %d", calls)
		}
		tt.Frame()
		if calls != 1 {
			t.Errorf("重复帧不应再次调用，got %d", calls)
		}
		day.Set(calcDay(2026, time.December, 15))
		tt.Frame()
		tt.Frame()
		if calls != 1 {
			t.Errorf("外部 day 变化不应再次调用，got %d", calls)
		}
		if err := tt.Click("2026-12-16"); err != nil {
			t.Fatalf("点击日期失败: %v", err)
		}
		tt.Frame()
		if calls != 1 {
			t.Errorf("点击选日不应再次调用，got %d", calls)
		}
		if day.Get().Day() != 16 {
			t.Errorf("点击选日应仍生效：day=%v", day.Get())
		}
	})

	t.Run("PickerViewRange once per build", func(t *testing.T) {
		start, end := calcSig(2026, time.December, 3), calcSig(2026, time.December, 17)
		var calls int
		tt := calTitleTester(t, 390, 700, false, func() {
			CalendarPickerViewRange(start, end,
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarTitleContent(func() ui.Element {
					calls++
					return ui.Text("区间调用一次")
				}),
			)
		})
		if calls != 1 {
			t.Fatalf("初始构建应调用一次，got %d", calls)
		}
		tt.Frame()
		start.Set(calcDay(2026, time.December, 4))
		end.Set(calcDay(2026, time.December, 18))
		tt.Frame()
		tt.Frame()
		if calls != 1 {
			t.Errorf("区间信号变化不应再次调用，got %d", calls)
		}
	})

	t.Run("Picker keepalive and first open", func(t *testing.T) {
		open := ui.NewSignal(false)
		day := calcSig(2026, time.December, 10)
		var calls int
		tt := calTitleTester(t, 390, 760, false, func() {
			CalendarPicker(open, day,
				CalendarTitle("选择日期"),
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarTitleContent(func() ui.Element {
					calls++
					return ui.Text("弹层标题")
				}),
			)
		})
		if calls != 0 {
			t.Fatalf("初始 open=false 未显示前不应调用，got %d", calls)
		}
		open.Set(true)
		tt.Frame()
		if calls != 1 {
			t.Fatalf("首次打开应构建并调用一次，got %d", calls)
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if !tt.HasExactText("弹层标题") {
			t.Fatalf("首次打开应显示自定义标题；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
		}
		open.Set(false)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		open.Set(true)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if calls != 1 {
			t.Errorf("默认保活关闭重开不应重新调用 TitleContent，got %d", calls)
		}
		if !tt.HasExactText("弹层标题") {
			t.Errorf("重开后应仍显示同一自定义标题节点；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
		}
		day.Set(calcDay(2026, time.December, 16))
		tt.Frame()
		tt.Frame()
		if calls != 1 {
			t.Errorf("保活弹层外部 day 变化不应重新调用，got %d", calls)
		}
	})

	t.Run("Picker initially open and Range keepalive", func(t *testing.T) {
		open := ui.NewSignal(true)
		start, end := calcSig(2026, time.December, 3), calcSig(2026, time.December, 17)
		var calls int
		tt := calTitleTester(t, 390, 760, true, func() {
			CalendarPickerRange(open, start, end,
				CalendarTitle("选择日期"),
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarTitleContent(func() ui.Element {
					calls++
					return ui.Text("区间弹层标题")
				}),
			)
		})
		if calls != 1 {
			t.Fatalf("初始 open=true 构建应调用一次，got %d", calls)
		}
		open.Set(false)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		open.Set(true)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if calls != 1 {
			t.Errorf("区间弹层保活重开不应再次调用，got %d", calls)
		}
		if !tt.HasExactText("区间弹层标题") {
			t.Errorf("区间弹层重开应仍显示自定义标题；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
		}
	})
}

// TestUIUXCalendarTitleContentTypography 覆盖继承与覆盖：
//   - 自定义 ui.Text 不写样式时，与 CalendarTitle 同文本默认标题整图逐像素
//     一致（证明字号 18 DIP / Text 色 / 字重 / 居中 / 行高完全继承）；
//   - 节点自身 TextColor / FontSize / FontWeight 显式样式生效并可覆盖。
func TestUIUXCalendarTitleContentTypography(t *testing.T) {
	for _, entry := range calTitlePickerEntries {
		t.Run(entry+"/inherits default typography", func(t *testing.T) {
			def := calcEntryTester(t, entry, CalendarTitle("同款标题"))
			var calls int
			got := calcEntryTester(t, entry, CalendarTitleContent(func() ui.Element {
				calls++
				return ui.Text("同款标题")
			}))
			if calls != 1 {
				t.Fatalf("TitleContent 应调用一次，got %d", calls)
			}
			if !got.HasExactText("同款标题") {
				t.Fatalf("同款标题应显示；texts=%q", got.Texts()[:min(20, len(got.Texts()))])
			}
			caldSameImage(t, entry+" 无样式自定义 Text 应继承默认标题字号/色/字重", got, def)
		})
	}

	t.Run("explicit style overrides", func(t *testing.T) {
		tok := Light()
		def := calTitleTester(t, 390, 700, false, func() {
			CalendarPickerView(calcSig(2026, time.December, 10), CalendarTitle("强调标题"))
		})
		normal := calTitleTester(t, 390, 700, false, func() {
			CalendarPickerView(calcSig(2026, time.December, 10), CalendarTitleContent(func() ui.Element {
				return ui.Text("强调标题").Style(
					s.TextColor(tok.Danger),
					s.FontSize(tok.FontSize(9)),
				)
			}))
		})
		bold := calTitleTester(t, 390, 700, false, func() {
			CalendarPickerView(calcSig(2026, time.December, 10), CalendarTitleContent(func() ui.Element {
				return ui.Text("强调标题").Style(
					s.TextColor(tok.Danger),
					s.FontSize(tok.FontSize(9)),
					s.FontWeight(700),
				)
			}))
		})
		defRect := calTitleFind(t, def, "强调标题")
		normalRect := calTitleFind(t, normal, "强调标题")
		boldRect := calTitleFind(t, bold, "强调标题")
		if caldColorCount(normal, normalRect, tok.Danger, 3) == 0 {
			t.Error("自定义 Text 显式 Danger 颜色应生效（标题矩形内应有 Danger 像素）")
		}
		if normalRect.H >= defRect.H-0.5 {
			t.Errorf("显式更小 FontSize 应覆盖继承字号：normal=%+v default=%+v", normalRect, defRect)
		}
		if !calTitleNear(normalRect.X+normalRect.W/2, 195) || !calTitleNear(boldRect.X+boldRect.W/2, 195) {
			t.Errorf("自定义字号/字重后仍应水平居中：normal=%+v bold=%+v", normalRect, boldRect)
		}
		if calTitleHash(bold) == calTitleHash(normal) {
			t.Error("显式 FontWeight(700) 应改变标题绘制（与常规字重不同）")
		}
		normalDanger := caldColorCount(normal, normalRect, tok.Danger, 3)
		boldDanger := caldColorCount(bold, boldRect, tok.Danger, 3)
		if boldDanger <= normalDanger {
			t.Errorf("FontWeight(700) 应比常规字重有更多 Danger 字形像素：bold=%d normal=%d", boldDanger, normalDanger)
		}
	})
}

// TestUIUXCalendarTitleContentAccessibility 覆盖读屏 / 焦点 / 命中：
//   - 纯文本自定义标题作为普通 RoleText 暴露，不新增 RoleButton / 可聚焦节点；
//     可聚焦节点列表与默认标题完全一致；默认标题文本不再重复出现；
//   - 点击纯文本标题不触发选日，标题不可聚焦；
//   - 自定义节点内嵌交互控件（ButtonBase）按最内层命中：点击 / Enter 只触发
//     内嵌控件自身，不选日、不关闭、不冒泡到标题（标题本身无点击处理）。
func TestUIUXCalendarTitleContentAccessibility(t *testing.T) {
	t.Run("plain custom text adds no role or focusable node", func(t *testing.T) {
		day := ui.NewSignal(calcDay(2026, time.December, 10))
		def := calTitleTester(t, 390, 700, false, func() {
			CalendarPickerView(day,
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
			)
		})
		custom := calTitleTester(t, 390, 700, false, func() {
			CalendarPickerView(day,
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarTitleContent(func() ui.Element { return ui.Text("自定义标题") }),
			)
		})
		if !calTitleSameStrings(calTitleFocusables(def), calTitleFocusables(custom)) {
			t.Errorf("纯文本标题不应改变 Tab / 焦点顺序：default=%v custom=%v",
				calTitleFocusables(def), calTitleFocusables(custom))
		}
		info, ok := custom.AccessByRole(ui.RoleText, "自定义标题")
		if !ok {
			t.Fatalf("读屏树应含自定义标题 RoleText；AccessAll=%+v", custom.AccessAll())
		}
		if info.Focusable || info.Focused {
			t.Errorf("标题文本不应可聚焦：%+v", info)
		}
		if _, ok := custom.AccessByRole(ui.RoleButton, "自定义标题"); ok {
			t.Error("标题不应新增 RoleButton")
		}
		if _, ok := custom.AccessNamed("选择日期"); ok {
			t.Error("Content 替换后不应仍有默认标题读屏节点")
		}
		if _, ok := custom.AccessByRole(ui.RoleHeading, "自定义标题"); ok {
			t.Error("标题不应冒充 heading 新增语义")
		}
		if err := custom.Focus("自定义标题"); err == nil {
			t.Error("自定义标题纯文本不应可被 Focus")
		}
		if err := custom.Click("自定义标题"); err != nil {
			t.Fatalf("点击标题文本失败: %v", err)
		}
		custom.Frame()
		if d := day.Get(); d.Year() != 2026 || d.Month() != time.December || d.Day() != 10 {
			t.Errorf("点击标题文本不应选中日期：day=%v", day.Get())
		}
	})

	t.Run("inner interactive control handles its own hit", func(t *testing.T) {
		day := ui.NewSignal(calcDay(2026, time.December, 10))
		var clicks int
		custom := calTitleTester(t, 390, 700, false, func() {
			CalendarPickerView(day,
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarTitleContent(func() ui.Element {
					btn := ui.ButtonBase().Style(
						s.Background(s.Transparent),
						s.Padding(dip2, dip4),
						s.Shrink(0),
					)
					btn.Label("标题按钮")
					btn.Children(func() { ui.Text("标题按钮") })
					btn.OnClick(func() { clicks++ })
					return btn
				}),
			)
		})
		btn, ok := custom.AccessByRole(ui.RoleButton, "标题按钮")
		if !ok || !btn.Focusable {
			t.Fatalf("内嵌可交互控件应暴露 RoleButton 且可聚焦：ok=%v info=%+v", ok, btn)
		}
		if _, ok := custom.AccessByRole(ui.RoleButton, "自定义标题"); ok {
			t.Error("不应出现重复的标题按钮")
		}
		if err := custom.Click("标题按钮"); err != nil {
			t.Fatalf("点击内嵌标题按钮失败: %v", err)
		}
		custom.Frame()
		if clicks != 1 {
			t.Fatalf("内嵌按钮点击应触发自身回调一次，got %d", clicks)
		}
		if day.Get().Day() != 10 {
			t.Errorf("点击内嵌按钮不应选中日期：day=%v", day.Get())
		}
		if err := custom.Focus("标题按钮"); err != nil {
			t.Fatalf("内嵌按钮可聚焦失败: %v", err)
		}
		custom.Key(0, ui.KeyEnter)
		custom.Frame()
		if clicks != 2 {
			t.Errorf("聚焦内嵌按钮按 Enter 应再触发自身回调一次，got %d", clicks)
		}
		if day.Get().Day() != 10 {
			t.Errorf("键盘激活内嵌按钮不应选中日期：day=%v", day.Get())
		}
	})
}

// TestUIUXCalendarTitleContentNarrow320 覆盖 320 窄窗布局：
//   - PickerView 长自定义文本单行省略/裁剪，标题槽在窗口内且高度与默认相同；
//     日期格位置 / 高度 / 星期行不变；
//   - Picker 弹层长标题在关闭按钮左侧止步（不同关闭按钮重叠），居中、不溢出；
//   - 任意宽的非文本节点被槽裁剪，不撑高头部、不移动日期格。
func TestUIUXCalendarTitleContentNarrow320(t *testing.T) {
	t.Run("PickerView long text", func(t *testing.T) {
		def := calTitleEntryTester(t, 320, "CalendarPickerView")
		long := calTitleEntryTester(t, 320, "CalendarPickerView", CalendarTitleContent(func() ui.Element {
			return ui.Text(calTitleLongText)
		}))
		defTitle := calTitleFind(t, def, "选择日期")
		tr := calTitleFind(t, long, calTitleLongText)
		window := ui.Rect{X: 0, Y: 0, W: 320, H: 700}
		if !calTitleWithin(tr, window) {
			t.Errorf("320 宽下长标题应被限制在窗口内：title=%+v window=%+v", tr, window)
		}
		if !calTitleNear(tr.H, defTitle.H) || tr.H > 30 {
			t.Errorf("长标题应保持单行高度（默认 %v）：%+v", defTitle.H, tr)
		}
		if !calTitleNear(tr.X+tr.W/2, 160) {
			t.Errorf("长标题槽应居中（320/2=160）：rect=%+v", tr)
		}
		if tr.W > 296+0.75 {
			t.Errorf("长标题不得超过头部内容宽（320-24=296）：%+v", tr)
		}
		if wd, ok := long.Find("日"); !ok || !calTitleWithin(wd, window) {
			t.Errorf("星期行应仍在窗口内：%+v ok=%v", wd, ok)
		}
		defDate := calTitleDate(t, def, "2026-12-10")
		gotDate := calTitleDate(t, long, "2026-12-10")
		if !calTitleRectNear(defDate, gotDate) {
			t.Errorf("长自定义标题不应移动日期格 / 改变格高：def=%+v got=%+v", defDate, gotDate)
		}
	})

	t.Run("Picker sheet long text avoids close", func(t *testing.T) {
		def := calTitleEntryTester(t, 320, "CalendarPicker")
		long := calTitleEntryTester(t, 320, "CalendarPicker", CalendarTitleContent(func() ui.Element {
			return ui.Text(calTitleLongText)
		}))
		tr := calTitleFind(t, long, calTitleLongText)
		closeRect := calTitleClose(t, long)
		defClose := calTitleClose(t, def)
		window := ui.Rect{X: 0, Y: 0, W: 320, H: 760}
		if !calTitleWithin(tr, window) || !calTitleWithin(closeRect, window) {
			t.Errorf("320 宽弹层标题/关闭按钮应在窗口内：title=%+v close=%+v", tr, closeRect)
		}
		if calTitleOverlap(tr, closeRect) || tr.X+tr.W > closeRect.X+0.75 {
			t.Errorf("弹层长标题不应与关闭按钮重叠：title=%+v close=%+v", tr, closeRect)
		}
		if !calTitleNear(tr.X+tr.W/2, 160) {
			t.Errorf("带关闭避让的标题槽应仍居中（160）：rect=%+v", tr)
		}
		if !calTitleRectNear(defClose, closeRect) {
			t.Errorf("自定义标题不应移动关闭按钮：def=%+v got=%+v", defClose, closeRect)
		}
		defTitle := calTitleFind(t, def, "选择日期")
		if !calTitleNear(tr.H, defTitle.H) {
			t.Errorf("弹层长标题应保持单行高度：def=%+v got=%+v", defTitle, tr)
		}
		defDate := calTitleDate(t, def, "2026-12-10")
		gotDate := calTitleDate(t, long, "2026-12-10")
		if !calTitleRectNear(defDate, gotDate) {
			t.Errorf("弹层长标题不应移动日期列表：def=%+v got=%+v", defDate, gotDate)
		}
		conf := calTitleConfirm(t, long)
		if !calTitleWithin(conf, window) {
			t.Errorf("弹层确认按钮应在窗口内：%+v", conf)
		}
		if calTitleOverlap(conf, tr) {
			t.Errorf("标题不应与确认按钮重叠：title=%+v confirm=%+v", tr, conf)
		}
	})

	t.Run("wide non-text node clipped", func(t *testing.T) {
		tok := Light()
		def := calTitleEntryTester(t, 320, "CalendarPickerView")
		wide := calTitleEntryTester(t, 320, "CalendarPickerView", CalendarTitleContent(func() ui.Element {
			box := ui.Row().Style(s.Width(900), s.Background(tok.Primary))
			box.Children(func() { ui.Text("宽节点") })
			return box
		}))
		if _, ok := wide.Find("宽节点"); !ok {
			t.Fatalf("宽节点内文本应可定位；texts=%q", wide.Texts()[:min(20, len(wide.Texts()))])
		}
		defDate := calTitleDate(t, def, "2026-12-10")
		gotDate := calTitleDate(t, wide, "2026-12-10")
		if !calTitleRectNear(defDate, gotDate) {
			t.Errorf("超宽非文本节点应被槽裁剪、不撑高头部/移动日期：def=%+v got=%+v", defDate, gotDate)
		}
		// 槽从 x=12 开始（头部左右各 12 DIP 内边距）：900 宽的 Primary 背景
		// 必须被 Overflow Clip 裁掉，不应画进左侧 padding / 顶部 padding 区域；
		// 槽中间仍应有 Primary 绘制。
		leftPad := ui.Rect{X: 0, Y: 12, W: 11, H: 24}
		if n := caldColorCount(wide, leftPad, tok.Primary, 3); n != 0 {
			t.Errorf("超宽非文本节点不应画出标题槽左侧 padding（应被裁剪），found %d primary pixels", n)
		}
		topPad := ui.Rect{X: 12, Y: 0, W: 296, H: 11}
		if n := caldColorCount(wide, topPad, tok.Primary, 3); n != 0 {
			t.Errorf("超宽非文本节点不应画出标题槽顶部 padding（应被裁剪），found %d primary pixels", n)
		}
		mid := ui.Rect{X: 140, Y: 14, W: 40, H: 18}
		if n := caldColorCount(wide, mid, tok.Primary, 3); n == 0 {
			t.Error("标题槽内应绘制超宽节点的 Primary 背景（裁剪而非隐藏整槽）")
		}
	})
}

// TestUIUXCalendarTitleContentSheetClearance 覆盖弹层 390/320 下：
//   - 短自定义文本（与默认同文案）整图与默认逐像素一致（避让 padding 对称、
//     居中不变）；
//   - 长自定义标题不与右上角关闭按钮 / 底部确认按钮重叠，标题居中、单行同高，
//     日期格、关闭按钮、确认按钮位置保持默认。
func TestUIUXCalendarTitleContentSheetClearance(t *testing.T) {
	for _, w := range []float32{390, 320} {
		for _, entry := range []string{"CalendarPicker", "CalendarPickerRange"} {
			t.Run(fmt.Sprintf("%s/%v", entry, w), func(t *testing.T) {
				def := calTitleEntryTester(t, w, entry)
				same := calTitleEntryTester(t, w, entry, CalendarTitleContent(func() ui.Element {
					return ui.Text("选择日期")
				}))
				caldSameImage(t, fmt.Sprintf("%s %v 宽自定义同款短标题应逐像素等于默认（居中不变）", entry, w), same, def)

				long := calTitleEntryTester(t, w, entry, CalendarTitleContent(func() ui.Element {
					return ui.Text(calTitleLongText)
				}))
				tr := calTitleFind(t, long, calTitleLongText)
				closeRect := calTitleClose(t, long)
				window := ui.Rect{X: 0, Y: 0, W: w, H: 760}
				if !calTitleWithin(tr, window) || !calTitleWithin(closeRect, window) {
					t.Errorf("%v 宽下标题/关闭按钮应在窗口内：title=%+v close=%+v", w, tr, closeRect)
				}
				if calTitleOverlap(tr, closeRect) || tr.X+tr.W > closeRect.X+0.75 {
					t.Errorf("%v 宽下长标题不应与关闭按钮重叠：title=%+v close=%+v", w, tr, closeRect)
				}
				if !calTitleNear(tr.X+tr.W/2, w/2) {
					t.Errorf("%v 宽下长标题应居中（%v）：rect=%+v", w, w/2, tr)
				}
				defTitle := calTitleFind(t, def, "选择日期")
				if !calTitleNear(tr.H, defTitle.H) {
					t.Errorf("%v 宽下长标题应保持单行高度：def=%+v got=%+v", w, defTitle, tr)
				}
				defDate := calTitleDate(t, def, "2026-12-10")
				gotDate := calTitleDate(t, long, "2026-12-10")
				if !calTitleRectNear(defDate, gotDate) {
					t.Errorf("%v 宽下长标题不应移动日期格：def=%+v got=%+v", w, defDate, gotDate)
				}
				defClose := calTitleClose(t, def)
				if !calTitleRectNear(defClose, closeRect) {
					t.Errorf("%v 宽下自定义标题不应移动关闭按钮：def=%+v got=%+v", w, defClose, closeRect)
				}
				defConfirm := calTitleConfirm(t, def)
				conf := calTitleConfirm(t, long)
				if !calTitleRectNear(defConfirm, conf) {
					t.Errorf("%v 宽下自定义标题不应移动确认按钮：def=%+v got=%+v", w, defConfirm, conf)
				}
				if calTitleOverlap(tr, conf) {
					t.Errorf("%v 宽下标题不应与确认按钮重叠：title=%+v confirm=%+v", w, tr, conf)
				}
				if !calTitleWithin(conf, window) {
					t.Errorf("%v 宽下确认按钮应在窗口内：%+v", w, conf)
				}
			})
		}
	}
}

// TestUIUXCalendarHideTitleLayout 覆盖四个 Picker 入口 HideTitle(true)：
//   - 默认标题 / CalendarTitle / 自定义 title 文本均不显示，无标题栏残留；
//   - 星期行顶到标题栏原来的位置（相对 PickerView 顶部 / 弹层顶部上移量
//     等于原标题栏高度：标题高 + 上下 12 DIP 内边距 + 1 DIP 底线）；
//   - 日期格高度 55 不变，日期格 / 星期行随之上移；弹层里确认按钮也相对
//     弹层上移同一高度，关闭按钮仍距右上角 8 DIP；无标题槽占位。
func TestUIUXCalendarHideTitleLayout(t *testing.T) {
	for _, entry := range calTitlePickerEntries {
		t.Run(entry, func(t *testing.T) {
			def := calcEntryTester(t, entry)
			hidden := calcEntryTester(t, entry, CalendarHideTitle(true), CalendarTitle("隐藏我"))
			if hidden.HasExactText("选择日期") || hidden.HasExactText("隐藏我") || hidden.HasExactText(loc().CalendarTitle) {
				t.Errorf("HideTitle(true) 后不应显示任何标题文本；texts=%q", hidden.Texts()[:min(20, len(hidden.Texts()))])
			}
			defTitle := calTitleFind(t, def, "选择日期")
			headerH := defTitle.H + 2*dip12 + 1
			isPicker := calcIsPopup(entry)
			topOf := func(tt *ui.Tester) float32 {
				if !isPicker {
					return 0
				}
				return calTitleClose(t, tt).Y - 8
			}
			topDef, topHid := topOf(def), topOf(hidden)
			defDate := calTitleDate(t, def, "2026-12-10")
			hidDate := calTitleDate(t, hidden, "2026-12-10")
			if !calTitleNear(hidDate.H, 55) || !calTitleNear(defDate.H, 55) {
				t.Errorf("隐藏标题不应改变日期格高度 55：def=%+v hidden=%+v", defDate, hidDate)
			}
			if !calTitleNear(defDate.X, hidDate.X) || !calTitleNear(defDate.W, hidDate.W) {
				t.Errorf("隐藏标题不应改变日期格宽度/列位置：def=%+v hidden=%+v", defDate, hidDate)
			}
			shiftDate := (defDate.Y - topDef) - (hidDate.Y - topHid)
			if !calTitleNear(shiftDate, headerH) {
				t.Errorf("日期格相对顶部应上移原标题栏高度 %v，got %v：defDate=%+v hidDate=%+v top=%v/%v",
					headerH, shiftDate, defDate, hidDate, topDef, topHid)
			}
			defWd := calTitleFind(t, def, "日")
			hidWd := calTitleFind(t, hidden, "日")
			shiftWd := (defWd.Y - topDef) - (hidWd.Y - topHid)
			if !calTitleNear(shiftWd, headerH) {
				t.Errorf("星期行相对顶部应上移原标题栏高度 %v，got %v：def=%+v hid=%+v", headerH, shiftWd, defWd, hidWd)
			}
			if hidWd.Y-topHid >= headerH {
				t.Errorf("星期行应顶到原标题栏位置（相对 Y 应小于标题栏高 %v）：hid=%+v top=%v", headerH, hidWd, topHid)
			}
			if isPicker {
				defClose := calTitleClose(t, def)
				hidClose := calTitleClose(t, hidden)
				if !calTitleNear(hidClose.X, defClose.X) || !calTitleNear(hidClose.Y-topHid, 8) {
					t.Errorf("关闭按钮应保持距弹层右上角 8 DIP：def=%+v hidden=%+v top=%v", defClose, hidClose, topHid)
				}
				defConf := calTitleConfirm(t, def)
				hidConf := calTitleConfirm(t, hidden)
				if !calTitleWithin(hidConf, ui.Rect{X: 0, Y: 0, W: 390, H: 760}) {
					t.Errorf("隐藏标题后确认按钮仍应在窗口内：%+v", hidConf)
				}
				if !calTitleNear(hidConf.W, defConf.W) || !calTitleNear(hidConf.H, defConf.H) {
					t.Errorf("隐藏标题不应改变确认按钮尺寸：def=%+v hidden=%+v", defConf, hidConf)
				}
				shiftConf := (defConf.Y - topDef) - (hidConf.Y - topHid)
				if !calTitleNear(shiftConf, headerH) {
					t.Errorf("确认按钮相对弹层应上移原标题栏高度 %v，got %v：def=%+v hid=%+v top=%v/%v",
						headerH, shiftConf, defConf, hidConf, topDef, topHid)
				}
			}
		})
	}
}

// TestUIUXCalendarHideTitleInteractions 覆盖 HideTitle(true) 后交互仍正常：
//   - PickerView：点击选日、滚动到下月、聚焦方向键 / Enter 选日都正常；
//   - CalendarPicker：CalendarConfirmText 仍生效，点选草稿后确认写回 / 回调 /
//     关闭；关闭图标取消不写回、不回调；重开后仍隐藏标题、确认仍可用；
//   - CalendarPickerRange：隐藏标题不影响区间草稿选择与确认写回 / OnRange。
func TestUIUXCalendarHideTitleInteractions(t *testing.T) {
	t.Run("PickerView click scroll keyboard", func(t *testing.T) {
		day := ui.NewSignal(calcDay(2026, time.December, 10))
		tt := calTitleTester(t, 390, 700, false, func() {
			CalendarPickerView(day,
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarHideTitle(true),
			)
		})
		if tt.HasExactText("日期选择") || tt.HasExactText("选择日期") {
			t.Errorf("隐藏标题后不应显示默认标题；texts=%q", tt.Texts()[:min(12, len(tt.Texts()))])
		}
		if err := tt.Click("2026-12-15"); err != nil {
			t.Fatalf("隐藏标题后点击 12-15 失败: %v", err)
		}
		tt.Frame()
		if d := day.Get(); d.Day() != 15 {
			t.Fatalf("点击 12-15 应选日：day=%v", day.Get())
		}
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-15"); !ok || !info.Selected {
			t.Errorf("12-15 选中态 ARIA 应保持：ok=%v info=%+v", ok, info)
		}
		// 向下滚到 2027-01（隐藏标题不影响 ScrollView 高度/滚动）。
		found := false
		for i := 0; i < 12; i++ {
			if _, ok := tt.Find("2027-01-15"); ok {
				found = true
				break
			}
			tt.Scroll(ui.Point{X: 195, Y: 300}, 0, 100)
			tt.Frame()
		}
		if !found {
			t.Fatalf("隐藏标题后应仍可滚动到 2027-01-15；texts=%q", tt.Texts()[:min(25, len(tt.Texts()))])
		}
		if err := tt.Focus("2027-01-15"); err != nil {
			t.Fatalf("聚焦 2027-01-15 失败: %v", err)
		}
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if info, ok := tt.AccessByRole(ui.RoleButton, "2027-01-16"); !ok || !info.Focused {
			t.Fatalf("右移后焦点应在 2027-01-16：ok=%v info=%+v", ok, info)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if d := day.Get(); d.Year() != 2027 || d.Month() != time.January || d.Day() != 16 {
			t.Fatalf("Enter 应选 2027-01-16：day=%v", day.Get())
		}
	})

	t.Run("Picker confirm and cancel", func(t *testing.T) {
		open := ui.NewSignal(true)
		day := ui.NewSignal(calcDay(2026, time.December, 10))
		var chosen []time.Time
		var titleCalls int
		tt := calTitleTester(t, 390, 760, true, func() {
			CalendarPicker(open, day,
				CalendarTitle("选择日期"),
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarHideTitle(true),
				CalendarConfirmText("隐藏确认"),
				CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
				CalendarTitleContent(func() ui.Element {
					titleCalls++
					return ui.Text("不应出现")
				}),
			)
		})
		if titleCalls != 0 {
			t.Errorf("HideTitle(true) 应优先且不调用 TitleContent，got %d", titleCalls)
		}
		if tt.HasExactText("选择日期") || tt.HasExactText("不应出现") {
			t.Errorf("隐藏标题后不应显示标题文本；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
		}
		conf := calSlotRoleButton(t, tt, "隐藏确认")
		if conf.Disabled {
			t.Fatalf("隐藏标题不应禁用确认按钮：%+v", conf)
		}
		if err := tt.Click("2026-12-15"); err != nil {
			t.Fatalf("隐藏标题后点击草稿 12-15 失败: %v", err)
		}
		tt.Frame()
		conf = calSlotRoleButton(t, tt, "隐藏确认")
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if open.Get() || day.Get().Day() != 15 || len(chosen) != 1 || chosen[0].Day() != 15 {
			t.Fatalf("确认应写回 12-15 / 回调一次 / 关闭：open=%v day=%v chosen=%v", open.Get(), day.Get(), chosen)
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		open.Set(true)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if tt.HasExactText("选择日期") || tt.HasExactText("不应出现") {
			t.Errorf("重开后标题应仍隐藏；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
		}
		if titleCalls != 0 {
			t.Errorf("保活重开不应调用被隐藏的 TitleContent，got %d", titleCalls)
		}
		conf = calSlotRoleButton(t, tt, "隐藏确认")
		closeRect := calTitleClose(t, tt)
		if calTitleOverlap(conf.Bounds, closeRect) {
			t.Errorf("隐藏标题后确认按钮与关闭按钮不应重叠：conf=%+v close=%+v", conf.Bounds, closeRect)
		}
		// 关闭图标取消：不写回、不回调。
		tt.ClickAt(closeRect.Center())
		tt.Frame()
		if open.Get() {
			t.Fatal("点击关闭图标应关闭弹层")
		}
		uiuxLifecycleSettle(t, tt)
		if day.Get().Day() != 15 || len(chosen) != 1 {
			t.Errorf("取消不应写回 / 回调：day=%v chosen=%v", day.Get(), chosen)
		}
	})

	t.Run("PickerRange confirm", func(t *testing.T) {
		open := ui.NewSignal(true)
		start := ui.NewSignal(calcDay(2026, time.December, 3))
		end := ui.NewSignal(calcDay(2026, time.December, 17))
		var ranges [][2]time.Time
		tt := calTitleTester(t, 390, 760, true, func() {
			CalendarPickerRange(open, start, end,
				CalendarTitle("选择日期"),
				CalendarToday(calcDay(2026, time.December, 10)),
				CalendarMinDate(calcDay(2026, time.December, 1)),
				CalendarMaxDate(calcDay(2026, time.December, 31)),
				CalendarHideTitle(true),
				CalendarOnRange(func(a, b time.Time) { ranges = append(ranges, [2]time.Time{a, b}) }),
			)
		})
		if tt.HasExactText("选择日期") {
			t.Errorf("区间弹层隐藏标题后不应显示标题；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
		}
		if err := tt.Click("2026-12-20"); err != nil {
			t.Fatalf("隐藏标题后点击区间草稿 12-20 失败: %v", err)
		}
		tt.Frame()
		if err := tt.Click("2026-12-25"); err != nil {
			t.Fatalf("隐藏标题后点击区间草稿 12-25 失败: %v", err)
		}
		tt.Frame()
		conf := caldConfirm(t, tt)
		tt.ClickAt(conf.Bounds.Center())
		tt.Frame()
		if open.Get() || start.Get().Day() != 20 || end.Get().Day() != 25 || len(ranges) != 1 {
			t.Fatalf("区间确认应写回 [20,25] / 回调一次 / 关闭：open=%v start=%v end=%v ranges=%v",
				open.Get(), start.Get(), end.Get(), ranges)
		}
		if ranges[0][0].Day() != 20 || ranges[0][1].Day() != 25 {
			t.Errorf("OnRange 参数应为 12-20,12-25，got %v,%v", ranges[0][0], ranges[0][1])
		}
	})
}

// TestUIUXCalendarTitleHidePriority 覆盖 TitleContent + HideTitle(true) 组合：
// 隐藏优先（与传入顺序无关）：不构建标题、不调用 builder、整图等于仅隐藏；
// HideTitle(false) 与 Content 同传则正常显示自定义节点。
func TestUIUXCalendarTitleHidePriority(t *testing.T) {
	for _, entry := range calTitlePickerEntries {
		hidden := calcEntryTester(t, entry, CalendarHideTitle(true))
		for _, tc := range []struct {
			name string
			opts func(fn func() ui.Element) []CalendarOption
		}{
			{"hide then content", func(fn func() ui.Element) []CalendarOption {
				return []CalendarOption{CalendarHideTitle(true), CalendarTitleContent(fn)}
			}},
			{"content then hide", func(fn func() ui.Element) []CalendarOption {
				return []CalendarOption{CalendarTitleContent(fn), CalendarHideTitle(true)}
			}},
		} {
			t.Run(entry+"/"+tc.name, func(t *testing.T) {
				var calls int
				got := calcEntryTester(t, entry, tc.opts(func() ui.Element {
					calls++
					return ui.Text("冲突标题")
				})...)
				if calls != 0 {
					t.Errorf("HideTitle(true) 时 TitleContent 不应调用，got %d", calls)
				}
				if got.HasExactText("冲突标题") || got.HasExactText("选择日期") {
					t.Errorf("隐藏优先：不应渲染任何标题文本；texts=%q", got.Texts()[:min(20, len(got.Texts()))])
				}
				caldSameImage(t, entry+" "+tc.name+" 应等于仅 HideTitle(true)", got, hidden)
			})
		}
		t.Run(entry+"/hide false shows content", func(t *testing.T) {
			var calls int
			shown := calcEntryTester(t, entry,
				CalendarTitleContent(func() ui.Element {
					calls++
					return ui.Text("显示标题")
				}),
				CalendarHideTitle(false),
			)
			if calls != 1 || !shown.HasExactText("显示标题") {
				t.Fatalf("HideTitle(false) 时 Content 应调用一次并显示：calls=%d texts=%q", calls, shown.Texts()[:min(20, len(shown.Texts()))])
			}
		})
	}
}

// TestUIUXCalendarTitleIgnoredByNonPicker 覆盖普通 Calendar / CalendarRange：
//   - TitleContent / HideTitle 被忽略：回调不调用、整图不变、月头仍显示；
//   - HideTitle(true) 不隐藏月视图头部（与 CalendarHideHeader 不混用）；
//   - CalendarHideHeader(true) 仍照旧隐藏整个月头（与是否传 TitleContent /
//     HideTitle(false) 无关）。
func TestUIUXCalendarTitleIgnoredByNonPicker(t *testing.T) {
	for _, entry := range []string{"Calendar", "CalendarRange"} {
		t.Run(entry, func(t *testing.T) {
			def := calcEntryTester(t, entry)
			var calls int
			ignored := calcEntryTester(t, entry,
				CalendarTitleContent(func() ui.Element {
					calls++
					return ui.Text("普通日历不应出现")
				}),
				CalendarHideTitle(true),
			)
			if calls != 0 {
				t.Errorf("%s 不应调用 TitleContent，got %d", entry, calls)
			}
			caldSameImage(t, entry+" 忽略 CalendarTitleContent / CalendarHideTitle", ignored, def)
			if ignored.HasExactText("普通日历不应出现") {
				t.Error("普通日历不应渲染 TitleContent 节点")
			}
			if !ignored.HasExactText("2026年12月") {
				t.Error("CalendarHideTitle(true) 不应隐藏普通 Calendar 月视图头部")
			}
			if !ignored.HasExactText("上一年") || !ignored.HasExactText("上个月") {
				t.Error("CalendarHideTitle(true) 后普通 Calendar 头部按钮应保持")
			}

			defHide := calcEntryTester(t, entry, CalendarHideHeader(true))
			var calls2 int
			hideHeader := calcEntryTester(t, entry,
				CalendarHideHeader(true),
				CalendarTitleContent(func() ui.Element {
					calls2++
					return ui.Text("不应出现")
				}),
				CalendarHideTitle(false),
			)
			if calls2 != 0 {
				t.Errorf("CalendarHideHeader(true) 时也不应调用 TitleContent，got %d", calls2)
			}
			caldSameImage(t, entry+" HideHeader 仍照旧隐藏月头（忽略新 Picker 选项）", hideHeader, defHide)
			if hideHeader.HasExactText("2026年12月") || hideHeader.HasExactText("上一年") {
				t.Error("CalendarHideHeader(true) 后月视图头部应隐藏")
			}

			both := calcEntryTester(t, entry,
				CalendarHideTitle(true),
				CalendarHideHeader(true),
			)
			caldSameImage(t, entry+" HideTitle(true) 不改变 HideHeader(true)", both, defHide)
		})
	}
}

// TestUIUXCalendarTitleContentDynamicRebuild 覆盖动态重建：
//   - PickerView 外层 Dynamic 因外部 rev 信号重建时，TitleContent 每次新构建
//     调用一次并显示新的节点；期间选日不重建外层、不重复调用，选中值保留；
//   - CalendarPicker 外层 Dynamic 重建时新建 Popup/视图并再调用一次；保活关闭
//     重开不重复调用；重建后仍正常显示新标题。
func TestUIUXCalendarTitleContentDynamicRebuild(t *testing.T) {
	t.Run("PickerView outer Dynamic rebuild", func(t *testing.T) {
		rev := ui.NewSignal(0)
		day := calcSig(2026, time.December, 10)
		var calls int
		tt := calTitleTester(t, 390, 700, false, func() {
			ui.Dynamic(func() {
				_ = rev.Get()
				CalendarPickerView(day,
					CalendarToday(calcDay(2026, time.December, 10)),
					CalendarMinDate(calcDay(2026, time.December, 1)),
					CalendarMaxDate(calcDay(2026, time.December, 31)),
					CalendarTitleContent(func() ui.Element {
						calls++
						return ui.Text(fmt.Sprintf("动态标题%d", calls))
					}),
				)
			})
		})
		if calls != 1 || !tt.HasExactText("动态标题1") {
			t.Fatalf("初始构建应调用一次并显示动态标题1：calls=%d texts=%q", calls, tt.Texts()[:min(20, len(tt.Texts()))])
		}
		if err := tt.Click("2026-12-15"); err != nil {
			t.Fatalf("点击 12-15 失败: %v", err)
		}
		tt.Frame()
		if calls != 1 {
			t.Errorf("选日不应触发外层重建 / 再次调用，got %d", calls)
		}
		if day.Get().Day() != 15 {
			t.Errorf("选日应生效：day=%v", day.Get())
		}
		rev.Set(1)
		tt.Frame()
		tt.Frame()
		if calls != 2 || !tt.HasExactText("动态标题2") {
			t.Fatalf("rev 变化应重建并再调用一次，显示动态标题2：calls=%d texts=%q", calls, tt.Texts()[:min(20, len(tt.Texts()))])
		}
		if tt.HasExactText("动态标题1") {
			t.Error("重建后不应残留旧标题节点")
		}
		if info, ok := tt.AccessByRole(ui.RoleButton, "2026-12-15"); !ok || !info.Selected {
			t.Errorf("重建后选中值应保留：ok=%v info=%+v", ok, info)
		}
		rev.Set(2)
		tt.Frame()
		tt.Frame()
		if calls != 3 || !tt.HasExactText("动态标题3") {
			t.Fatalf("再次重建应再调用一次并显示动态标题3：calls=%d texts=%q", calls, tt.Texts()[:min(20, len(tt.Texts()))])
		}
	})

	t.Run("Picker outer Dynamic rebuild and keepalive", func(t *testing.T) {
		rev := ui.NewSignal(0)
		open := ui.NewSignal(true)
		day := calcSig(2026, time.December, 10)
		var calls int
		tt := calTitleTester(t, 390, 760, false, func() {
			ui.Dynamic(func() {
				_ = rev.Get()
				CalendarPicker(open, day,
					CalendarTitle("选择日期"),
					CalendarToday(calcDay(2026, time.December, 10)),
					CalendarMinDate(calcDay(2026, time.December, 1)),
					CalendarMaxDate(calcDay(2026, time.December, 31)),
					CalendarTitleContent(func() ui.Element {
						calls++
						return ui.Text(fmt.Sprintf("动态弹层%d", calls))
					}),
				)
			})
		})
		if calls != 1 || !tt.HasExactText("动态弹层1") {
			t.Fatalf("初始 open=true 应调用一次并显示动态弹层1：calls=%d texts=%q", calls, tt.Texts()[:min(20, len(tt.Texts()))])
		}
		rev.Set(1)
		tt.Frame()
		tt.Frame()
		if calls != 2 || !tt.HasExactText("动态弹层2") {
			t.Fatalf("外层重建应再调用一次并显示动态弹层2：calls=%d texts=%q", calls, tt.Texts()[:min(20, len(tt.Texts()))])
		}
		open.Set(false)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		open.Set(true)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if calls != 2 || !tt.HasExactText("动态弹层2") {
			t.Fatalf("重建后的保活弹层关闭重开不应再次调用：calls=%d texts=%q", calls, tt.Texts()[:min(20, len(tt.Texts()))])
		}
		rev.Set(2)
		tt.Frame()
		tt.Frame()
		if calls != 3 || !tt.HasExactText("动态弹层3") {
			t.Fatalf("再次外层重建应再调用一次并显示动态弹层3：calls=%d texts=%q", calls, tt.Texts()[:min(20, len(tt.Texts()))])
		}
	})
}

// TestUIUXCalendarTitleContentSheetLifecycle 覆盖 CalendarPicker 自定义标题
// 与弹层生命周期：首次打开构建一次并播入场；关闭图标触发退场动画、停稳后
// 标题随内容隐藏；重开重播入场并沿用同一自定义标题节点；确认关闭同样正常。
func TestUIUXCalendarTitleContentSheetLifecycle(t *testing.T) {
	open := ui.NewSignal(false)
	day := calcSig(2026, time.December, 10)
	var calls int
	var chosen []time.Time
	tt := calTitleTester(t, 390, 760, false, func() {
		CalendarPicker(open, day,
			CalendarTitle("选择日期"),
			CalendarToday(calcDay(2026, time.December, 10)),
			CalendarMinDate(calcDay(2026, time.December, 1)),
			CalendarMaxDate(calcDay(2026, time.December, 31)),
			CalendarTitleContent(func() ui.Element {
				calls++
				return ui.Text("生命周期标题")
			}),
			CalendarOnChoose(func(d time.Time) { chosen = append(chosen, d) }),
		)
	})
	if calls != 0 {
		t.Fatalf("初始 open=false 未构建时不应调用 TitleContent，got %d", calls)
	}
	open.Set(true)
	tt.Frame()
	if calls != 1 {
		t.Fatalf("首次打开应构建一次 TitleContent，got %d", calls)
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if !tt.HasExactText("生命周期标题") || tt.HasExactText("选择日期") {
		t.Fatalf("首次打开应显示自定义标题而非默认标题；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
	}
	// 关闭图标：defer 退场动画仍运行，停稳后标题随内容隐藏，不改值/不回调。
	closeRect := calTitleClose(t, tt)
	tt.ClickAt(closeRect.Center())
	tt.Frame()
	if open.Get() {
		t.Fatal("点击关闭图标后 open 应为 false")
	}
	if !tt.Animating() {
		t.Error("关闭后 Popup 退场动画应仍在运行")
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if tt.HasExactText("生命周期标题") || tt.HasExactText("选择日期") {
		t.Errorf("退场停稳后标题应随内容隐藏；texts=%q", tt.Texts()[:min(20, len(tt.Texts()))])
	}
	if calls != 1 || day.Get().Day() != 10 || len(chosen) != 0 {
		t.Errorf("关闭取消不应重建标题 / 改值 / 回调：calls=%d day=%v chosen=%v", calls, day.Get(), chosen)
	}
	// 重开：重播入场，沿用自定义标题节点，不再次调用；确认关闭也走正常退场。
	open.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Error("重开应重播 Popup 入场动画")
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if !tt.HasExactText("生命周期标题") || calls != 1 {
		t.Fatalf("重开应仍显示同一自定义标题且不重建：texts=%q calls=%d", tt.Texts()[:min(20, len(tt.Texts()))], calls)
	}
	conf := calTitleConfirm(t, tt)
	tt.ClickAt(conf.Center())
	tt.Frame()
	if open.Get() || day.Get().Day() != 10 || len(chosen) != 1 || chosen[0].Day() != 10 {
		t.Fatalf("确认应写回当前值 / 回调一次 / 关闭：open=%v day=%v chosen=%v", open.Get(), day.Get(), chosen)
	}
	if !tt.Animating() {
		t.Error("确认关闭后 Popup 退场动画应仍在运行")
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if tt.HasExactText("生命周期标题") {
		t.Error("确认关闭停稳后标题应隐藏")
	}
	if calls != 1 {
		t.Errorf("开合全程不应再次调用 TitleContent，got %d", calls)
	}
}
