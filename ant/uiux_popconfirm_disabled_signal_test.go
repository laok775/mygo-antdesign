package ant_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uiuxPcdsOldClosedHash 是改动前默认（无新选项）Popconfirm 测试界面关闭态的
// 整图 SHA-256：默认 / 显式 PopconfirmDisabledSignal(nil) / 信号 false / 静态
// PopconfirmDisabled(true) / 信号 true 的初始画面都必须与它逐字节一致（触发器
// 不置灰、不改几何）。由改动前 HEAD 的测试界面先行采样得到。
const uiuxPcdsOldClosedHash = "35a1f3b07cd1d256e77ea5c3fb516ff04c5f8d381a7419bda454a720aad5f6c9"

func uiuxPcdsHash(tt *ui.Tester) string {
	sum := sha256.Sum256(tt.Image().Pix)
	return hex.EncodeToString(sum[:])
}

// uiuxPcdsTriggerCounters 记录触发器 Button 自身的指针/键盘/点击回调次数，用于
// 证明 PopconfirmDisabledSignal 不吞触发器自身交互（只拦气泡开合）。
type uiuxPcdsTriggerCounters struct {
	clicks, presses, releases, keys int
}

// uiuxPcdsTriggerTT 与 uiuxPopconfirmControlsTT 相同的 480×300 Light 界面与回调
// 记录器，但触发器 Button 另挂自己的 OnClick/OnPointer/OnKey 计数器。
func uiuxPcdsTriggerTT(t *testing.T, extra ...ant.PopconfirmOption) (*ui.Tester, *uiuxPopconfirmCallbackLog, *uiuxPcdsTriggerCounters) {
	t.Helper()
	log := &uiuxPopconfirmCallbackLog{}
	cnt := &uiuxPcdsTriggerCounters{}
	opts := []ant.PopconfirmOption{
		ant.PopconfirmOnConfirm(func() {
			log.confirmed++
			log.add("confirm")
		}),
		ant.PopconfirmOnCancel(func() {
			log.canceled++
			log.add("cancel")
		}),
		ant.PopconfirmOnOpenChange(func(open bool) {
			if open {
				log.opens++
				log.add("open")
			} else {
				log.closes++
				log.add("close")
			}
		}),
		ant.PopconfirmTitle(uiuxPopconfirmTitle),
		ant.PopconfirmOkText(uiuxPopconfirmOK),
		ant.PopconfirmCancelText(uiuxPopconfirmCancel),
	}
	opts = append(opts, extra...)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
			ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
				b := ant.Button(uiuxPopconfirmAnchor)
				b.OnClick(func() { cnt.clicks++ })
				b.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						cnt.presses++
					case ui.PointerRelease:
						cnt.releases++
					}
				})
				b.OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEnter || k.Key == ui.KeySpace {
						cnt.keys++
					}
					return false
				})
				return b
			}, opts...)
			ant.Button(uiuxPopconfirmControlsOther)
		})
	}, 480, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt, log, cnt
}

// TestUIUXPopconfirmDisabledSignalDefaultBaseline：不传 / 显式 nil / 信号初值 false
// 的整图 hash 与旧基线一致；nil/false 信号的打开、确认、取消流程、画面与默认
// 逐字节一致（未传新选项时旧行为、旧像素零变化）。
func TestUIUXPopconfirmDisabledSignalDefaultBaseline(t *testing.T) {
	base, baseLog := uiuxPopconfirmControlsTT(t)
	defer base.Close()
	if got := uiuxPcdsHash(base); got != uiuxPcdsOldClosedHash {
		t.Fatalf("默认关闭整图 hash=%s，want 旧基线 %s", got, uiuxPcdsOldClosedHash)
	}
	uiuxPopconfirmControlsOpen(t, base)
	baseImg := uiuxPopconfirmPropsCopy(base)
	baseLog.expect(t, "open")

	falseSig := ui.NewSignal(false)
	for _, tc := range []struct {
		name string
		opt  ant.PopconfirmOption
	}{
		{"explicitNil", ant.PopconfirmDisabledSignal(nil)},
		{"falseSignal", ant.PopconfirmDisabledSignal(falseSig)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt, log := uiuxPopconfirmControlsTT(t, tc.opt)
			defer tt.Close()
			if got := uiuxPcdsHash(tt); got != uiuxPcdsOldClosedHash {
				t.Errorf("初始整图 hash=%s，want 旧基线 %s", got, uiuxPcdsOldClosedHash)
			}
			uiuxPopconfirmControlsOpen(t, tt)
			if got := uiuxPopconfirmPropsCopy(tt); !bytes.Equal(got, baseImg) {
				t.Error("打开后的整图应与不传新选项的默认逐字节一致")
			}
			log.expect(t, "open")
			if err := tt.Click(uiuxPopconfirmOK); err != nil {
				t.Fatalf("点击确认失败: %v", err)
			}
			tt.Frame()
			if uiuxPopconfirmShown(tt) {
				t.Fatal("确认后应关闭")
			}
			log.expect(t, "open", "confirm", "close")

			uiuxPopconfirmControlsOpen(t, tt)
			if err := tt.Click(uiuxPopconfirmCancel); err != nil {
				t.Fatalf("点击取消失败: %v", err)
			}
			tt.Frame()
			if uiuxPopconfirmShown(tt) {
				t.Fatal("取消后应关闭")
			}
			log.expect(t, "open", "confirm", "close", "open", "close", "cancel")
			if log.confirmed != 1 || log.canceled != 1 {
				t.Errorf("confirmed=%d canceled=%d, want 1/1", log.confirmed, log.canceled)
			}
		})
	}

	if err := base.Click(uiuxPopconfirmOK); err != nil {
		t.Fatalf("默认点击确认失败: %v", err)
	}
	base.Frame()
	baseLog.expect(t, "open", "confirm", "close")
}

// TestUIUXPopconfirmDisabledSignalInitialTrue：信号初值 true 挂载时，触发器仍非
// MyGo 禁用、可聚焦、像素与启用态一致；点击/Enter/Space 都不打开、不回调、不建
// timer，信号维持 true；整图 hash 等于旧基线。
func TestUIUXPopconfirmDisabledSignalInitialTrue(t *testing.T) {
	sig := ui.NewSignal(true)
	tt, log := uiuxPopconfirmControlsTT(t, ant.PopconfirmDisabledSignal(sig))
	defer tt.Close()

	info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
	if info.Disabled || !info.Focusable {
		t.Fatalf("信号初值 true 不应禁用/移出焦点触发器: %+v", info)
	}
	if got := uiuxPcdsHash(tt); got != uiuxPcdsOldClosedHash {
		t.Fatalf("初值 true 初始整图 hash=%s，want 旧基线 %s（不置灰）", got, uiuxPcdsOldClosedHash)
	}
	if uiuxPopconfirmShown(tt) {
		t.Fatal("初始不应显示气泡")
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("初始定时器=%d, want 0", got)
	}
	log.expect(t)

	tt.ClickAt(info.Bounds.Center())
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("信号 true 时点击锚点不应打开")
	}
	if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("信号 true 时触发器应仍可聚焦: %v", err)
	}
	tt.Frame()
	if !tt.Focused(uiuxPopconfirmAnchor) {
		t.Fatal("信号 true 时触发器应取得焦点")
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.Key(0, key)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatalf("信号 true 时 %v 不应打开", key)
		}
	}
	log.expect(t)
	if log.opens != 0 || log.closes != 0 || log.confirmed != 0 || log.canceled != 0 {
		t.Fatalf("信号 true 时不应回调: %+v", log)
	}
	if got := tt.Timers(); got != 0 {
		t.Errorf("信号 true 结束时不应残留 timer，Timers=%d", got)
	}
	if !sig.Peek() {
		t.Fatal("内部输入不应改写禁用信号")
	}
}

// TestUIUXPopconfirmDisabledSignalToggleRecovers：信号 false→true→false→true 循环：
// true 时点击/Enter/Space 全拦；false 后点击/键盘恢复开合，确认/取消各只回调一次；
// OnOpenChange 次数精确；信号切换不改触发器外观/焦点且不误调回调。
func TestUIUXPopconfirmDisabledSignalToggleRecovers(t *testing.T) {
	sig := ui.NewSignal(false)
	tt, log := uiuxPopconfirmControlsTT(t, ant.PopconfirmDisabledSignal(sig))
	defer tt.Close()
	anchor := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
	center := anchor.Bounds.Center()

	sig.Set(true)
	tt.Frame()
	if got := uiuxPcdsHash(tt); got != uiuxPcdsOldClosedHash {
		t.Errorf("信号 true 闭态整图 hash=%s，want 旧基线 %s", got, uiuxPcdsOldClosedHash)
	}
	info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
	if info.Disabled || !info.Focusable {
		t.Fatalf("信号 true 不应改触发器 Disabled/焦点: %+v", info)
	}
	tt.ClickAt(center)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("信号 true 时点击锚点不应打开")
	}
	if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("信号 true 时触发器应可聚焦: %v", err)
	}
	tt.Frame()
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.Key(0, key)
		tt.Frame()
	}
	if uiuxPopconfirmShown(tt) {
		t.Fatal("信号 true 时 Enter/Space 不应打开")
	}
	log.expect(t)
	if got := tt.Timers(); got != 0 {
		t.Errorf("信号 true 时不应残留 timer，Timers=%d", got)
	}

	sig.Set(false)
	tt.Frame()
	tt.ClickAt(center)
	fbuxSettle(tt, 400*time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("信号转 false 后点击应恢复打开")
	}
	log.expect(t, "open")
	if err := tt.Click(uiuxPopconfirmCancel); err != nil {
		t.Fatalf("信号恢复后点击取消失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("信号恢复后取消应关闭")
	}
	log.expect(t, "open", "close", "cancel")

	sig.Set(true)
	tt.Frame()
	if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("信号再次 true 后触发器应可聚焦: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("信号再次 true 时 Enter/Space 不应打开")
	}
	log.expect(t, "open", "close", "cancel")

	sig.Set(false)
	tt.Frame()
	if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("信号再次 false 后聚焦触发器失败: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("信号再次 false 后 Enter 应恢复打开")
	}
	log.expect(t, "open", "close", "cancel", "open")
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("信号恢复后 Space 应恢复关闭")
	}
	log.expect(t, "open", "close", "cancel", "open", "close")

	sig.Set(true)
	tt.Frame()
	tt.ClickAt(center)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("第三次 true 时点击不应打开")
	}
	log.expect(t, "open", "close", "cancel", "open", "close")
	sig.Set(false)
	tt.Frame()
	tt.ClickAt(center)
	fbuxSettle(tt, 400*time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("第二次恢复后点击应打开")
	}
	log.expect(t, "open", "close", "cancel", "open", "close", "open")
	if err := tt.Click(uiuxPopconfirmOK); err != nil {
		t.Fatalf("恢复后点击确认失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("恢复后确认应关闭")
	}
	log.expect(t, "open", "close", "cancel", "open", "close", "open", "confirm", "close")
	if log.opens != 3 || log.closes != 3 || log.confirmed != 1 || log.canceled != 1 {
		t.Errorf("计数 opens=%d closes=%d confirmed=%d canceled=%d, want 3/3/1/1",
			log.opens, log.closes, log.confirmed, log.canceled)
	}
}

// TestUIUXPopconfirmDisabledSignalStaticCombination：有效禁用 = 静态
// PopconfirmDisabled(true) OR 信号当前 true。静态 true 始终禁（信号真/假/切换都
// 不打开，旧静态画面不变、触发器仍可聚焦）；静态 false + 信号 true 禁、信号恢复
// false 后可正常打开并确认。
func TestUIUXPopconfirmDisabledSignalStaticCombination(t *testing.T) {
	t.Run("staticTrueAlwaysBlocksRegardlessOfSignal", func(t *testing.T) {
		sig := ui.NewSignal(false)
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmDisabled(true),
			ant.PopconfirmDisabledSignal(sig),
		)
		defer tt.Close()
		if got := uiuxPcdsHash(tt); got != uiuxPcdsOldClosedHash {
			t.Errorf("静态 true+信号 false 初始整图 hash=%s，want 旧基线 %s", got, uiuxPcdsOldClosedHash)
		}
		info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
		if info.Disabled || !info.Focusable {
			t.Fatalf("静态 true 不应改触发器 Disabled/焦点: %+v", info)
		}
		center := info.Bounds.Center()
		tt.ClickAt(center)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("静态 true 时点击不应打开")
		}
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("静态 true 时触发器应可聚焦: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("静态 true 时 Enter/Space 不应打开")
		}

		sig.Set(true)
		tt.Frame()
		tt.ClickAt(center)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("静态 true+信号 true 时点击不应打开")
		}
		sig.Set(false)
		tt.Frame()
		tt.ClickAt(center)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("静态 true 时信号转 false 后点击仍不应打开（静态始终优先）")
		}
		log.expect(t)
		if log.opens != 0 || log.closes != 0 || log.confirmed != 0 || log.canceled != 0 {
			t.Fatalf("静态 true 组合不应回调: %+v", log)
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("静态 true 组合不应残留 timer，Timers=%d", got)
		}
	})

	t.Run("staticFalseSignalTrueBlocksThenRecovers", func(t *testing.T) {
		sig := ui.NewSignal(true)
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmDisabled(false),
			ant.PopconfirmDisabledSignal(sig),
		)
		defer tt.Close()
		info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
		if info.Disabled || !info.Focusable {
			t.Fatalf("静态 false+信号 true 不应改触发器: %+v", info)
		}
		tt.ClickAt(info.Bounds.Center())
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("静态 false+信号 true 时点击不应打开")
		}
		log.expect(t)
		sig.Set(false)
		tt.Frame()
		tt.ClickAt(info.Bounds.Center())
		fbuxSettle(tt, 400*time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("信号转 false（静态 false）后点击应打开")
		}
		log.expect(t, "open")
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("恢复后点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("恢复后确认应关闭")
		}
		log.expect(t, "open", "confirm", "close")
		if log.confirmed != 1 || log.canceled != 0 {
			t.Errorf("confirmed=%d canceled=%d, want 1/0", log.confirmed, log.canceled)
		}
	})
}

// TestUIUXPopconfirmDisabledSignalTriggerCallbacksStayIntact：信号 true 时触发器
// Button 自身 OnClick/OnPointer/OnKey 照常执行、仍可聚焦、不被读作 Disabled，且
// Switch/Checkbox/Link 触发器自身行为照常；Popconfirm 不打开、不回调、不建 timer。
func TestUIUXPopconfirmDisabledSignalTriggerCallbacksStayIntact(t *testing.T) {
	t.Run("ownPointerKeyAndClickCallbacks", func(t *testing.T) {
		sig := ui.NewSignal(true)
		tt, log, cnt := uiuxPcdsTriggerTT(t, ant.PopconfirmDisabledSignal(sig))
		defer tt.Close()
		info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
		if info.Disabled || !info.Focusable {
			t.Fatalf("信号 true 不应禁用/移出焦点触发器: %+v", info)
		}
		center := info.Bounds.Center()

		tt.MoveTo(center)
		if got := tt.Timers(); got != 0 {
			t.Errorf("信号 true 悬停进入不应建 timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("信号 true 悬停 300ms 不应打开")
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("信号 true 悬停后不应残留 timer，Timers=%d", got)
		}

		tt.ClickAt(center)
		tt.Frame()
		if cnt.presses != 1 || cnt.releases != 1 || cnt.clicks != 1 {
			t.Errorf("信号 true 指针点击自身回调 press=%d release=%d click=%d, want 1/1/1",
				cnt.presses, cnt.releases, cnt.clicks)
		}
		if uiuxPopconfirmShown(tt) {
			t.Fatal("信号 true 指针点击不应打开 Popconfirm")
		}

		tt.PressButton(center, 0, 1)
		tt.Frame()
		tt.ReleaseButton(center, 0)
		tt.Frame()
		if cnt.presses != 2 || cnt.releases != 2 || cnt.clicks != 2 {
			t.Errorf("信号 true 按下/释放自身回调 press=%d release=%d click=%d, want 2/2/2",
				cnt.presses, cnt.releases, cnt.clicks)
		}
		if uiuxPopconfirmShown(tt) {
			t.Fatal("信号 true 按下/释放不应打开 Popconfirm")
		}

		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("信号 true 触发器应仍可聚焦: %v", err)
		}
		tt.Frame()
		if !tt.Focused(uiuxPopconfirmAnchor) {
			t.Fatal("信号 true 触发器应取得焦点")
		}
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			tt.Key(0, key)
			tt.Frame()
			if uiuxPopconfirmShown(tt) {
				t.Fatalf("信号 true 按 %v 不应打开 Popconfirm", key)
			}
		}
		if cnt.keys != 2 || cnt.clicks != 4 {
			t.Errorf("信号 true Enter/Space 自身回调 keys=%d clicks=%d, want 2/4", cnt.keys, cnt.clicks)
		}
		if !tt.Focused(uiuxPopconfirmAnchor) {
			t.Error("信号 true 下触发器焦点不应被抢走")
		}
		log.expect(t)
		if log.opens != 0 || log.closes != 0 || log.confirmed != 0 || log.canceled != 0 {
			t.Fatalf("信号 true 不应触发 Popconfirm 回调: %+v", log)
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("信号 true 结束时不应残留 timer，Timers=%d", got)
		}
	})

	t.Run("keepsControlTriggersUsable", func(t *testing.T) {
		on := ui.NewSignal(false)
		checked := ui.NewSignal(false)
		clicked := 0
		sig := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
				ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
					return ant.Switch(on, ant.AriaLabel("通知开关"))
				}, ant.PopconfirmDisabledSignal(sig))
				ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
					return ant.Checkbox(checked, "同意条款")
				}, ant.PopconfirmDisabledSignal(sig))
				ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
					return ant.Link("查看帮助", "", ant.OnClick(func() { clicked++ }))
				}, ant.PopconfirmDisabledSignal(sig))
			})
		}, 480, 300)
		tt.SetLocale("zh-Hans")
		defer tt.Close()
		tt.Frame()
		tt.Frame()

		for _, tc := range []struct {
			name string
			done func() bool
		}{
			{"通知开关", func() bool { return on.Peek() }},
			{"同意条款", func() bool { return checked.Peek() }},
			{"查看帮助", func() bool { return clicked == 1 }},
		} {
			if err := tt.Click(tc.name); err != nil {
				t.Fatalf("信号 true 时点击内建控件触发器 %q 失败: %v", tc.name, err)
			}
			tt.Frame()
			if !tc.done() {
				t.Errorf("信号 true 时触发器 %q 自身行为未执行（被吞）", tc.name)
			}
		}
		if uiuxPopconfirmShown(tt) {
			t.Fatal("信号 true 时内建控件触发器不应打开 Popconfirm")
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("信号 true 结束时不应残留 timer，Timers=%d", got)
		}
	})
}

// TestUIUXPopconfirmDisabledSignalOnTriggerClickPath：OnTriggerClick 模式下信号
// true：附带回调照常按点击/Enter/Space 执行（重复键过滤不变），但不开合、不回调；
// 恢复 false 后点击开、再次 true 后点击不关、Esc 被拦，恢复后 Esc 才关。
func TestUIUXPopconfirmDisabledSignalOnTriggerClickPath(t *testing.T) {
	sig := ui.NewSignal(true)
	triggered := 0
	tt, log := uiuxPopconfirmControlsTT(t,
		ant.PopconfirmDisabledSignal(sig),
		ant.PopconfirmOnTriggerClick(func() { triggered++ }),
	)
	defer tt.Close()
	info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
	if info.Disabled || !info.Focusable {
		t.Fatalf("信号 true 不应改 OnTriggerClick 触发器: %+v", info)
	}
	center := info.Bounds.Center()

	tt.ClickAt(center)
	tt.Frame()
	if triggered != 1 {
		t.Errorf("信号 true 点击附带回调=%d, want 1", triggered)
	}
	if uiuxPopconfirmShown(tt) {
		t.Fatal("信号 true OnTriggerClick 点击不应打开")
	}
	if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("聚焦锚点失败: %v", err)
	}
	tt.Frame()
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.Key(0, key)
		tt.Frame()
	}
	if triggered != 3 {
		t.Errorf("信号 true Enter/Space 附带回调=%d, want 3", triggered)
	}
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.Frame()
	if triggered != 3 {
		t.Errorf("重复 Enter 应被过滤，附带回调=%d, want 3", triggered)
	}
	if uiuxPopconfirmShown(tt) {
		t.Fatal("信号 true OnTriggerClick 键盘不应打开")
	}
	log.expect(t)

	sig.Set(false)
	tt.Frame()
	tt.ClickAt(center)
	fbuxSettle(tt, 400*time.Millisecond)
	if triggered != 4 {
		t.Errorf("恢复后点击附带回调=%d, want 4", triggered)
	}
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("信号恢复 false 后 OnTriggerClick 点击应打开")
	}
	log.expect(t, "open")

	sig.Set(true)
	tt.Frame()
	tt.ClickAt(center)
	tt.Frame()
	if triggered != 5 {
		t.Errorf("恢复打开后再置 true 点击附带回调=%d, want 5", triggered)
	}
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("信号 true 后点击锚点不应关闭已打开气泡（toggle 被拦）")
	}
	log.expect(t, "open")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("信号 true 时 Esc 不应关闭已打开气泡")
	}
	log.expect(t, "open")

	sig.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("信号恢复 false 后 Esc 应关闭")
	}
	log.expect(t, "open", "close")
}

// TestUIUXPopconfirmDisabledSignalHover：动态禁用与 PopconfirmHover 的时序：
// pending enter 被取消且恢复后重新计时；悬停打开的气泡在信号 true 时保持打开且
// 离开不自动关，恢复后重新计时离开；pending close 被取消后又可恢复；初值 true
// 时指针停留处恢复 false 后重新计时进入；点击打开的不被离开误关。
func TestUIUXPopconfirmDisabledSignalHover(t *testing.T) {
	t.Run("enterPendingCanceledAndResumedOnRecovery", func(t *testing.T) {
		sig := ui.NewSignal(false)
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmHover(),
			ant.PopconfirmDisabledSignal(sig),
		)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)

		tt.MoveTo(anchor)
		if got := tt.Timers(); got != 1 {
			t.Fatalf("悬停进入后应有 1 个 enter timer，Timers=%d", got)
		}
		sig.Set(true)
		tt.Frame()
		if got := tt.Timers(); got != 0 {
			t.Fatalf("信号 true 应取消 pending enter timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("enter timer 被取消后不应延迟打开")
		}
		log.expect(t)

		// 指针仍停留在锚点上：信号恢复 false 后重新计 100ms 进入。
		sig.Set(false)
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("信号恢复且指针仍悬停时应重新建立 enter timer，Timers=%d", got)
		}
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("恢复后重新计时 150ms 应打开")
		}
		log.expect(t, "open")
		if got := tt.Timers(); got != 0 {
			t.Errorf("悬停打开后不应残留 timer，Timers=%d", got)
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("恢复后悬停离开应正常关闭")
		}
		log.expect(t, "open", "close")
	})

	t.Run("openHoverDisableKeepsOpenAndLeaveBlocked", func(t *testing.T) {
		sig := ui.NewSignal(false)
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmHover(),
			ant.PopconfirmDisabledSignal(sig),
		)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)

		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("悬停 150ms 应打开")
		}
		log.expect(t, "open")

		sig.Set(true)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("已打开时信号变 true 不应强制关闭（对齐上游/静态 disabled）")
		}
		log.expect(t, "open")

		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("禁用期间悬停离开不应自动关闭已打开气泡")
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("禁用期间离开不应残留 timer，Timers=%d", got)
		}
		log.expect(t, "open")

		sig.Set(false)
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("恢复 false 后（悬停所有、指针在外）应重新建立 close timer，Timers=%d", got)
		}
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("恢复后 close timer 到时应关闭悬停气泡")
		}
		log.expect(t, "open", "close")
	})

	t.Run("pendingCloseCanceledByDisable", func(t *testing.T) {
		sig := ui.NewSignal(false)
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmHover(),
			ant.PopconfirmDisabledSignal(sig),
		)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)

		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("悬停应打开")
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("离开后应有 1 个 pending close timer，Timers=%d", got)
		}
		sig.Set(true)
		tt.Frame()
		if got := tt.Timers(); got != 0 {
			t.Fatalf("信号 true 应取消 pending close timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("close timer 被取消后气泡应保持打开")
		}
		log.expect(t, "open")

		sig.Set(false)
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("恢复 false 后应重新建立 close timer，Timers=%d", got)
		}
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("恢复后 close timer 到时应关闭")
		}
		log.expect(t, "open", "close")
	})

	t.Run("initialTrueHoverReenabledResumes", func(t *testing.T) {
		sig := ui.NewSignal(true)
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmHover(),
			ant.PopconfirmDisabledSignal(sig),
		)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)

		tt.MoveTo(anchor)
		if got := tt.Timers(); got != 0 {
			t.Fatalf("信号初值 true 时悬停进入不应建 timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("信号初值 true 时悬停 300ms 不应打开")
		}
		log.expect(t)

		sig.Set(false)
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("恢复 false 且指针仍悬停时应重新建立 enter timer，Timers=%d", got)
		}
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("恢复后重新计时 150ms 应打开")
		}
		log.expect(t, "open")
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("恢复后悬停离开应关闭")
		}
		log.expect(t, "open", "close")
	})

	t.Run("clickOpenedNotAutoClosedAfterDisableRecovery", func(t *testing.T) {
		sig := ui.NewSignal(false)
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmHover(),
			ant.PopconfirmDisabledSignal(sig),
		)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)

		tt.ClickAt(anchor)
		fbuxSettle(tt, 400*time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("hover 模式下点击应打开")
		}
		log.expect(t, "open")
		sig.Set(true)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("点击打开的气泡在信号 true 时不应被关闭")
		}
		sig.Set(false)
		tt.Frame()
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("点击打开的受控气泡不应因禁用恢复后的悬停离开被误关")
		}
		log.expect(t, "open")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("恢复后 Esc 应关闭")
		}
		log.expect(t, "open", "close")
	})
}

// TestUIUXPopconfirmDisabledSignalControlledOpen：PopconfirmOpen + 动态禁用信号：
// 禁用时外部 Set(true) 仍显示、触发器点击/Esc/外部点击不写回；确认/取消与外部
// Set(false) 仍关闭；信号恢复后 dismiss 写回并回调一次；初值 true+禁用显示后按
// 恢复/关闭；焦点归还正确。
func TestUIUXPopconfirmDisabledSignalControlledOpen(t *testing.T) {
	t.Run("externalOpenShowsWhileDisabledAndDismissBlocked", func(t *testing.T) {
		open := ui.NewSignal(false)
		sig := ui.NewSignal(true)
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOpen(open),
			ant.PopconfirmDisabledSignal(sig),
		)
		defer tt.Close()
		anchor := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
		center := anchor.Bounds.Center()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("初始应关闭")
		}
		tt.ClickAt(center)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("禁用时点击锚点不应打开")
		}
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("禁用时锚点应可聚焦: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("禁用时 Enter/Space 不应打开")
		}
		log.expect(t)

		open.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("禁用时外部 Set(true) 应显示（对齐上游 disabled 不拦受控展示）")
		}
		log.expect(t, "open")
		info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
		if info.Disabled || !info.Focusable {
			t.Fatalf("禁用+受控 触发器应仍非 Disabled/可聚焦: %+v", info)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("禁用期间受控 Esc 应被拦截、保持打开")
		}
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("禁用期间受控外部点击应被拦截、保持打开")
		}
		tt.ClickAt(center)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("禁用期间点击锚点不应关闭受控气泡")
		}
		log.expect(t, "open")

		if err := tt.Click(uiuxPopconfirmCancel); err != nil {
			t.Fatalf("禁用+受控 点击取消失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("取消应关闭禁用+受控气泡并写回 false")
		}
		log.expect(t, "open", "close", "cancel")

		open.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		log.expect(t, "open", "close", "cancel", "open")
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("禁用+受控 点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("确认应关闭禁用+受控气泡并写回 false")
		}
		log.expect(t, "open", "close", "cancel", "open", "confirm", "close")

		open.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		log.expect(t, "open", "close", "cancel", "open", "confirm", "close", "open")
		open.Set(false)
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("外部 Set(false) 应关闭禁用+受控气泡")
		}
		log.expect(t, "open", "close", "cancel", "open", "confirm", "close", "open", "close")
		if log.opens != 3 || log.closes != 3 || log.confirmed != 1 || log.canceled != 1 {
			t.Errorf("计数 opens=%d closes=%d confirmed=%d canceled=%d, want 3/3/1/1",
				log.opens, log.closes, log.confirmed, log.canceled)
		}
	})

	t.Run("recoveryRestoresDismissWriteBack", func(t *testing.T) {
		open := ui.NewSignal(false)
		sig := ui.NewSignal(false)
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOpen(open),
			ant.PopconfirmDisabledSignal(sig),
		)
		defer tt.Close()
		anchor := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)

		open.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("外部 Set(true) 应显示")
		}
		log.expect(t, "open")
		sig.Set(true)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("打开中信号变 true 不应关闭、不改写 open")
		}
		log.expect(t, "open")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("信号 true 时 Esc 应被拦截")
		}
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("信号 true 时外部点击应被拦截")
		}
		log.expect(t, "open")

		sig.Set(false)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("信号恢复 false 后 Esc 应关闭并写回受控 open=false")
		}
		log.expect(t, "open", "close")

		open.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		log.expect(t, "open", "close", "open")
		sig.Set(true)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("信号 true 时外部点击应被拦截（第二轮）")
		}
		sig.Set(false)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("信号恢复 false 后外部点击应关闭并写回 open=false")
		}
		log.expect(t, "open", "close", "open", "close")

		open.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		log.expect(t, "open", "close", "open", "close", "open")
		sig.Set(true)
		tt.Frame()
		tt.ClickAt(anchor.Bounds.Center())
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("信号 true 时点击锚点不应关闭受控气泡")
		}
		sig.Set(false)
		tt.Frame()
		tt.ClickAt(anchor.Bounds.Center())
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("信号恢复 false 后点击锚点应 toggle 关闭并写回 false")
		}
		log.expect(t, "open", "close", "open", "close", "open", "close")

		// 恢复后 Esc 关闭应归还焦点：打开前焦点在锚点上。
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("聚焦锚点失败: %v", err)
		}
		tt.Frame()
		open.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		log.expect(t, "open", "close", "open", "close", "open", "close", "open")
		if err := tt.Focus(uiuxPopconfirmOK); err != nil {
			t.Fatalf("聚焦受控面板确认按钮失败: %v", err)
		}
		tt.Frame()
		sig.Set(true)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !tt.Focused(uiuxPopconfirmOK) {
			t.Fatal("信号 true 时 Esc 被拦截且焦点应留在面板按钮上")
		}
		sig.Set(false)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("恢复后 Esc 应关闭受控气泡")
		}
		if !tt.Focused(uiuxPopconfirmAnchor) {
			t.Error("恢复后 Esc 关闭应把焦点归还给打开前的锚点")
		}
		log.expect(t, "open", "close", "open", "close", "open", "close", "open", "close")
		if log.opens != 4 || log.closes != 4 || log.confirmed != 0 || log.canceled != 0 {
			t.Errorf("计数 opens=%d closes=%d confirmed=%d canceled=%d, want 4/4/0/0",
				log.opens, log.closes, log.confirmed, log.canceled)
		}
	})

	t.Run("initialOpenAndDisabledStayUntilExternalOrButtonClose", func(t *testing.T) {
		open := ui.NewSignal(true)
		sig := ui.NewSignal(true)
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOpen(open),
			ant.PopconfirmDisabledSignal(sig),
		)
		defer tt.Close()
		fbuxSettle(tt, 400*time.Millisecond)
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("受控初值 true + 信号 true 应直接显示")
		}
		log.expect(t)
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("聚焦锚点失败: %v", err)
		}
		tt.Frame()

		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("初值显示后信号 true 的 Esc 应被拦截")
		}
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("初值显示后信号 true 的外部点击应被拦截")
		}
		log.expect(t)

		sig.Set(false)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("信号恢复 false 后 Esc 应关闭并写回 false")
		}
		log.expect(t, "close")

		open.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		log.expect(t, "close", "open")
		sig.Set(true)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !open.Peek() {
			t.Fatal("外部 Set(true) 打开后信号 true 不应关闭")
		}
		log.expect(t, "close", "open")
		if err := tt.Click(uiuxPopconfirmCancel); err != nil {
			t.Fatalf("信号 true 时点击取消失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("信号 true 时取消应关闭并写回 false")
		}
		log.expect(t, "close", "open", "close", "cancel")

		open.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		log.expect(t, "close", "open", "close", "cancel", "open")
		sig.Set(false)
		tt.Frame()
		sig.Set(true)
		tt.Frame()
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("信号 true 时点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatal("信号 true 时确认应关闭并写回 false")
		}
		log.expect(t, "close", "open", "close", "cancel", "open", "confirm", "close")
		if log.opens != 2 || log.closes != 3 || log.confirmed != 1 || log.canceled != 1 {
			t.Errorf("计数 opens=%d closes=%d confirmed=%d canceled=%d, want 2/3/1/1",
				log.opens, log.closes, log.confirmed, log.canceled)
		}
	})
}

// TestUIUXPopconfirmDisabledSignalOpenBecomesDisabled：非受控气泡打开中信号变
// true——保持打开、不写 open、不产生 OnOpenChange/OnConfirm/OnCancel；期间
// Esc/外部点击/锚点点击被拦、焦点留在面板内；信号恢复 false 后 Esc 关闭并归还
// 焦点；取消/确认按钮在禁用打开态仍可关闭并各回调一次；恢复后重新打开状态正确。
func TestUIUXPopconfirmDisabledSignalOpenBecomesDisabled(t *testing.T) {
	sig := ui.NewSignal(false)
	tt, log := uiuxPopconfirmControlsTT(t, ant.PopconfirmDisabledSignal(sig))
	defer tt.Close()
	anchor := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
	uiuxPopconfirmControlsOpen(t, tt)
	log.expect(t, "open")

	sig.Set(true)
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("打开中信号变 true 不应强制关闭气泡")
	}
	log.expect(t, "open")
	if got := tt.Timers(); got != 0 {
		t.Errorf("信号 true 后不应残留 timer，Timers=%d", got)
	}
	if err := tt.Focus(uiuxPopconfirmOK); err != nil {
		t.Fatalf("聚焦确认按钮失败: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !uiuxPopconfirmShown(tt) || !tt.Focused(uiuxPopconfirmOK) {
		t.Fatal("信号 true 时 Esc 应被拦截且焦点留在面板按钮")
	}
	log.expect(t, "open")

	tt.ClickAt(ui.Point{X: 8, Y: 8})
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("信号 true 时外部点击不应关闭已打开气泡")
	}
	tt.ClickAt(anchor.Bounds.Center())
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("信号 true 时点击锚点不应关闭已打开气泡")
	}
	if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("信号 true 时锚点应仍可聚焦: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("信号 true 时已打开气泡上的 Enter/Space 切换应被拦")
	}
	log.expect(t, "open")

	sig.Set(false)
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("信号恢复 false 不应仅因恢复而关闭已打开气泡")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("信号恢复 false 后 Esc 应关闭")
	}
	log.expect(t, "open", "close")
	if !tt.Focused(uiuxPopconfirmAnchor) {
		t.Error("恢复后 Esc 关闭应归还焦点给锚点")
	}

	// 重新打开；信号 true 时取消按钮仍可关闭（同静态 disabled+受控 语义）。
	uiuxPopconfirmControlsOpen(t, tt)
	log.expect(t, "open", "close", "open")
	sig.Set(true)
	tt.Frame()
	if err := tt.Click(uiuxPopconfirmCancel); err != nil {
		t.Fatalf("禁用打开态点击取消失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("禁用打开态取消应关闭")
	}
	log.expect(t, "open", "close", "open", "close", "cancel")

	// 重新打开；信号 true 时确认按钮仍可关闭并确认一次。
	sig.Set(false)
	tt.Frame()
	uiuxPopconfirmControlsOpen(t, tt)
	log.expect(t, "open", "close", "open", "close", "cancel", "open")
	sig.Set(true)
	tt.Frame()
	if err := tt.Click(uiuxPopconfirmOK); err != nil {
		t.Fatalf("禁用打开态点击确认失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("禁用打开态确认应关闭")
	}
	log.expect(t, "open", "close", "open", "close", "cancel", "open", "confirm", "close")
	if log.opens != 3 || log.closes != 3 || log.confirmed != 1 || log.canceled != 1 {
		t.Errorf("计数 opens=%d closes=%d confirmed=%d canceled=%d, want 3/3/1/1",
			log.opens, log.closes, log.confirmed, log.canceled)
	}
}

// TestUIUXPopconfirmDisabledSignalWithButtonProps：动态禁用与按钮级 props 正交：
// 禁用信号 true 时外部受控展示仍受 OkButtonProps(Disabled)/CancelButtonProps
// (Loading) 拦截；信号恢复 false 后 Esc 仍可关闭；按钮 props 的禁用/加载不会被
// 信号替代或解除，且不产生 OnConfirm/OnCancel 误调。
func TestUIUXPopconfirmDisabledSignalWithButtonProps(t *testing.T) {
	open := ui.NewSignal(false)
	sig := ui.NewSignal(false)
	okProp, cancelProp := 0, 0
	tt, log := uiuxPopconfirmControlsTT(t,
		ant.PopconfirmOpen(open),
		ant.PopconfirmDisabledSignal(sig),
		ant.PopconfirmOkButtonProps(ant.Disabled(true), ant.OnClick(func() { okProp++ })),
		ant.PopconfirmCancelButtonProps(ant.Loading(true), ant.OnClick(func() { cancelProp++ })),
	)
	defer tt.Close()
	uiuxPopconfirmControlsOpen(t, tt)
	if !open.Peek() {
		t.Fatal("点击锚点应写回受控 open=true")
	}
	log.expect(t, "open")

	sig.Set(true)
	tt.Frame()
	ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
	cancel := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmCancel)
	if !ok.Disabled || ok.Focusable {
		t.Fatalf("OkButtonProps(Disabled) 应保持禁用: %+v", ok)
	}
	if cancel.Disabled || !cancel.Focusable {
		t.Fatalf("CancelButtonProps(Loading) 应保持加载且可聚焦: %+v", cancel)
	}
	tt.ClickAt(ok.Bounds.Center())
	tt.Frame()
	tt.ClickAt(cancel.Bounds.Center())
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 8, Y: 8})
	tt.Frame()
	if !uiuxPopconfirmShown(tt) || !open.Peek() {
		t.Fatal("信号 true 时按钮 props 禁用/加载 + Esc/外部点击都不应关闭受控气泡")
	}
	log.expect(t, "open")
	if log.confirmed != 0 || log.canceled != 0 || okProp != 0 || cancelProp != 0 {
		t.Fatalf("信号 true 拦截期间不应回调: confirmed=%d canceled=%d okProp=%d cancelProp=%d",
			log.confirmed, log.canceled, okProp, cancelProp)
	}

	sig.Set(false)
	tt.Frame()
	ok = uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
	cancel = uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmCancel)
	tt.ClickAt(ok.Bounds.Center())
	tt.Frame()
	tt.ClickAt(cancel.Bounds.Center())
	tt.Frame()
	if !uiuxPopconfirmShown(tt) || !open.Peek() {
		t.Fatal("信号恢复 false 后按钮级 Disabled/Loading 仍应拦截")
	}
	log.expect(t, "open")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if uiuxPopconfirmShown(tt) || open.Peek() {
		t.Fatal("信号恢复后 Esc 应关闭受控气泡")
	}
	log.expect(t, "open", "close")

	open.Set(true)
	fbuxSettle(tt, 400*time.Millisecond)
	log.expect(t, "open", "close", "open")
	sig.Set(true)
	tt.Frame()
	ok = uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
	cancel = uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmCancel)
	tt.ClickAt(ok.Bounds.Center())
	tt.Frame()
	tt.ClickAt(cancel.Bounds.Center())
	tt.Frame()
	if !uiuxPopconfirmShown(tt) || !open.Peek() {
		t.Fatal("信号 true 时按钮级 Disabled/Loading 仍应拦截")
	}
	log.expect(t, "open", "close", "open")
	open.Set(false)
	tt.Frame()
	tt.Frame()
	if uiuxPopconfirmShown(tt) || open.Peek() {
		t.Fatal("外部 Set(false) 应关闭禁用受控气泡")
	}
	log.expect(t, "open", "close", "open", "close")
	if log.confirmed != 0 || log.canceled != 0 || okProp != 0 || cancelProp != 0 {
		t.Errorf("按钮 props 组合全程不应回调: confirmed=%d canceled=%d okProp=%d cancelProp=%d",
			log.confirmed, log.canceled, okProp, cancelProp)
	}
}

// TestUIUXPopconfirmDisabledSignalNoSpuriousCallbacks：程序信号自身循环 false→
// true→false、打开中切换、禁用中拦截外部点击，都不会误调 OnOpenChange /
// OnConfirm / OnCancel / 按钮 props OnClick；仅在真实开合跃迁（点击打开、外部
// 点击关闭）时各回调一次。
func TestUIUXPopconfirmDisabledSignalNoSpuriousCallbacks(t *testing.T) {
	sig := ui.NewSignal(false)
	okProp, cancelProp := 0, 0
	tt, log := uiuxPopconfirmControlsTT(t,
		ant.PopconfirmDisabledSignal(sig),
		ant.PopconfirmOkButtonProps(ant.OnClick(func() { okProp++ })),
		ant.PopconfirmCancelButtonProps(ant.OnClick(func() { cancelProp++ })),
	)
	defer tt.Close()
	info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
	if info.Disabled || !info.Focusable {
		t.Fatalf("信号切换前触发器应正常: %+v", info)
	}
	center := info.Bounds.Center()

	for _, v := range []bool{true, false, true, false, true} {
		sig.Set(v)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatalf("关闭态信号 Set(%v) 不应打开气泡", v)
		}
	}
	log.expect(t)
	if got := tt.Timers(); got != 0 {
		t.Errorf("信号循环后不应残留 timer，Timers=%d", got)
	}
	if !sig.Peek() {
		t.Fatal("程序信号最后一次 Set(true) 应保持 true")
	}
	if info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor); info.Disabled || !info.Focusable {
		t.Fatalf("信号循环后触发器应仍非 Disabled/可聚焦: %+v", info)
	}

	sig.Set(false)
	tt.Frame()
	tt.ClickAt(center)
	fbuxSettle(tt, 400*time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("信号 false 后点击应打开")
	}
	log.expect(t, "open")
	for _, v := range []bool{true, false, true} {
		sig.Set(v)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatalf("打开中信号 Set(%v) 不应关闭气泡", v)
		}
		log.expect(t, "open")
	}
	tt.ClickAt(ui.Point{X: 8, Y: 8})
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("信号 true 时外部点击应被拦截")
	}
	log.expect(t, "open")
	sig.Set(false)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 8, Y: 8})
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("信号恢复 false 后外部点击应关闭")
	}
	log.expect(t, "open", "close")
	if log.confirmed != 0 || log.canceled != 0 || okProp != 0 || cancelProp != 0 {
		t.Errorf("信号切换/外部关闭不应误调回调: confirmed=%d canceled=%d okProp=%d cancelProp=%d",
			log.confirmed, log.canceled, okProp, cancelProp)
	}
}

// TestUIUXPopconfirmDisabledSignalUnmountCleanup：动态禁用 + hover 下卸载取消
// pending enter/close timer，不幽灵打开、不伪造 OnOpenChange/不写信号；卸载后
// 信号切换与重新挂载不 panic、不误调；受控 open=true 卸载后信号保留，重建按
// 初值直接显示。
func TestUIUXPopconfirmDisabledSignalUnmountCleanup(t *testing.T) {
	t.Run("unmountCancelsPendingHoverTimers", func(t *testing.T) {
		show := ui.NewSignal(true)
		sig := ui.NewSignal(false)
		log := &uiuxPopconfirmCallbackLog{}
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
				ui.Show(show, func() {
					ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
						return ant.Button(uiuxPopconfirmAnchor)
					},
						ant.PopconfirmHover(),
						ant.PopconfirmDisabledSignal(sig),
						ant.PopconfirmOnOpenChange(func(open bool) {
							if open {
								log.opens++
								log.add("open")
							} else {
								log.closes++
								log.add("close")
							}
						}),
					)
				}, func() {})
				ant.Button(uiuxPopconfirmControlsOther)
			})
		}, 480, 300)
		tt.SetLocale("zh-Hans")
		defer tt.Close()
		tt.Frame()
		tt.Frame()

		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		tt.MoveTo(anchor)
		if got := tt.Timers(); got != 1 {
			t.Fatalf("悬停进入后应有 1 个 enter timer，Timers=%d", got)
		}
		sig.Set(true)
		tt.Frame()
		if got := tt.Timers(); got != 0 {
			t.Fatalf("信号 true 应取消 pending enter timer，Timers=%d", got)
		}
		sig.Set(false)
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("恢复 false 后应重新建立 enter timer，Timers=%d", got)
		}
		show.Set(false)
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 0 {
			t.Fatalf("卸载应取消 pending enter timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("卸载后不应幽灵打开")
		}
		log.expect(t)

		sig.Set(true)
		tt.Frame()
		sig.Set(false)
		tt.Frame()
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || len(log.events) != 0 {
			t.Fatal("卸载后切换禁用信号不应打开或回调")
		}

		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		show.Set(true)
		tt.Frame()
		tt.Frame()
		anchor = uiuxPopconfirmAnchorCenter(t, tt)
		tt.MoveTo(anchor)
		if got := tt.Timers(); got != 1 {
			t.Fatalf("重新挂载且信号 false 时悬停进入应有 1 个 enter timer，Timers=%d", got)
		}
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatalf("重新挂载后悬停应打开且禁用信号保持 false: shown=%v sig=%v",
				uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open")
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("重新挂载后悬停离开应关闭")
		}
		log.expect(t, "open", "close")
	})

	t.Run("unmountWithControlledOpenLeavesSignalAndNoCallbacks", func(t *testing.T) {
		show := ui.NewSignal(true)
		open := ui.NewSignal(true)
		sig := ui.NewSignal(true)
		log := &uiuxPopconfirmCallbackLog{}
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
				ui.Show(show, func() {
					ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
						return ant.Button(uiuxPopconfirmAnchor)
					},
						ant.PopconfirmOpen(open),
						ant.PopconfirmDisabledSignal(sig),
						ant.PopconfirmOnOpenChange(func(open bool) {
							if open {
								log.opens++
								log.add("open")
							} else {
								log.closes++
								log.add("close")
							}
						}),
					)
				}, func() {})
			})
		}, 480, 300)
		tt.SetLocale("zh-Hans")
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		fbuxSettle(tt, 300*time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("受控初值 true + 信号 true 应直接显示")
		}
		log.expect(t)

		show.Set(false)
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("卸载后气泡应关闭")
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("卸载后不应残留 timer，Timers=%d", got)
		}
		if !open.Peek() {
			t.Fatal("卸载不应改写受控 open 信号")
		}
		log.expect(t)
		sig.Set(false)
		tt.Frame()
		sig.Set(true)
		tt.Frame()
		sig.Set(false)
		tt.Frame()
		if len(log.events) != 0 || uiuxPopconfirmShown(tt) {
			t.Fatal("卸载后信号切换不应打开或回调")
		}

		// open 仍 true；以同一信号重建：新实例按初值直接显示，不额外回调 open。
		show.Set(true)
		fbuxSettle(tt, 300*time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("受控 open 仍 true 时重建应直接显示")
		}
		log.expect(t)
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || open.Peek() {
			t.Fatalf("重建后（信号 false）Esc 应关闭并写回 open=false: shown=%v open=%v",
				uiuxPopconfirmShown(tt), open.Peek())
		}
		log.expect(t, "close")
	})
}

// TestUIUXPopconfirmDisabledSignalFocusAndTriggerState：信号 true 不移走触发器
// 焦点、不改 Disabled/可聚焦状态、不改变触发器自身 OnClick/OnKey 激活；恢复 false
// 后 Enter 打开、点击锚点 toggle 关闭；信号切换前后 trigger 始终保持原 Button 语义。
func TestUIUXPopconfirmDisabledSignalFocusAndTriggerState(t *testing.T) {
	sig := ui.NewSignal(false)
	tt, log, cnt := uiuxPcdsTriggerTT(t, ant.PopconfirmDisabledSignal(sig))
	defer tt.Close()
	info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
	center := info.Bounds.Center()
	if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("聚焦触发器失败: %v", err)
	}
	tt.Frame()
	if !tt.Focused(uiuxPopconfirmAnchor) {
		t.Fatal("触发器应取得焦点")
	}

	sig.Set(true)
	tt.Frame()
	if !tt.Focused(uiuxPopconfirmAnchor) {
		t.Error("信号 true 不应移走触发器焦点")
	}
	info = uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
	if info.Disabled || !info.Focusable {
		t.Fatalf("信号 true 不应改触发器 Disabled/可聚焦状态: %+v", info)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("信号 true 时 Enter 不应打开")
	}
	if cnt.keys != 1 || cnt.clicks != 1 {
		t.Errorf("信号 true Enter 自身 OnKey=%d OnClick=%d, want 1/1", cnt.keys, cnt.clicks)
	}
	if !tt.Focused(uiuxPopconfirmAnchor) {
		t.Error("信号 true Enter 后焦点应仍在触发器")
	}
	log.expect(t)

	sig.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("信号恢复 false 后 Enter 应打开")
	}
	log.expect(t, "open")
	if cnt.keys != 2 || cnt.clicks != 2 {
		t.Errorf("恢复后 Enter 自身 OnKey=%d OnClick=%d, want 2/2", cnt.keys, cnt.clicks)
	}
	info = uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
	if info.Disabled || !info.Focusable {
		t.Fatalf("打开后触发器应仍为原 Button 语义: %+v", info)
	}
	tt.ClickAt(center)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("恢复后点击锚点应 toggle 关闭")
	}
	log.expect(t, "open", "close")

	sig.Set(true)
	tt.Frame()
	tt.ClickAt(center)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("再次 true 时点击不应打开")
	}
	log.expect(t, "open", "close")
	if !tt.Focused(uiuxPopconfirmAnchor) {
		t.Error("信号 true 时锚点焦点仍应保留")
	}
	if got := tt.Timers(); got != 0 {
		t.Errorf("结束时不应残留 timer，Timers=%d", got)
	}
}

// TestUIUXPopconfirmDisabledSignalHoverWithStaticDisabled：静态 PopconfirmDisabled
// (true) + PopconfirmDisabledSignal(false→true→false) + PopconfirmHover：静态
// true 始终禁——任何阶段都不建 hover timer、不打开、无回调；时间推进与信号切换
// 不产生幽灵气泡（旧静态 disabled+hover 行为零回归）。
func TestUIUXPopconfirmDisabledSignalHoverWithStaticDisabled(t *testing.T) {
	sig := ui.NewSignal(false)
	tt, log := uiuxPopconfirmControlsTT(t,
		ant.PopconfirmDisabled(true),
		ant.PopconfirmDisabledSignal(sig),
		ant.PopconfirmHover(),
	)
	defer tt.Close()
	anchor := uiuxPopconfirmAnchorCenter(t, tt)

	tt.MoveTo(anchor)
	if got := tt.Timers(); got != 0 {
		t.Fatalf("静态 true+信号 false 悬停进入不应建 timer，Timers=%d", got)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("静态 true+信号 false 悬停不应打开")
	}
	sig.Set(true)
	tt.Frame()
	if got := tt.Timers(); got != 0 {
		t.Errorf("信号 true 不应建 timer，Timers=%d", got)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("静态 true+信号 true 悬停不应打开")
	}
	sig.Set(false)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("静态 true 信号恢复 false 后悬停仍不应打开")
	}
	if got := tt.Timers(); got != 0 {
		t.Errorf("静态 true 全过程不应残留 timer，Timers=%d", got)
	}
	tt.ClickAt(anchor)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("静态 true 点击锚点不应打开")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	log.expect(t)
	if log.opens != 0 || log.closes != 0 || log.confirmed != 0 || log.canceled != 0 {
		t.Fatalf("静态 true+hover 不应回调: %+v", log)
	}
}
