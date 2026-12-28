package antmobile

import (
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// newSwitchAsyncTester 构造只含一个 Switch 的 Tester；Switch 位于左上角，方便
// 按 Access 边界采样旋钮像素。
func newSwitchAsyncTester(on *ui.Signal[bool], opts ...SwitchOption) *ui.Tester {
	tt := ui.NewTester(func() {
		Apply(Light())
		Switch(on, opts...)
	}, 140, 90)
	tt.Frame()
	tt.Frame()
	return tt
}

// switchAsyncBlueInKnob 统计旋钮 14×14 区域内主色弧线的蓝色像素数。控件可交互
// 且已停到位时，idle 旋钮内部为纯白（0 个）；changing/loading 时 SpinIcon 的
// 14px 弧线（主色、整控件 40% 不透明后仍显著偏蓝）会落在该区域。
func switchAsyncBlueInKnob(tt *ui.Tester, checked bool) int {
	info, ok := tt.AccessByRole(ui.RoleSwitch, "")
	if !ok {
		return -1
	}
	b := info.Bounds
	cx := int(b.X) + 15
	if checked {
		cx += 20 // 把手右移 slideX = 51 - 2*2 - 27
	}
	cy := int(b.Y) + 15
	img := tt.Image()
	n := 0
	for y := cy - 6; y <= cy+6; y++ {
		for x := cx - 6; x <= cx+6; x++ {
			if x < 0 || y < 0 || x >= img.Rect.Dx() || y >= img.Rect.Dy() {
				continue
			}
			c := img.RGBAAt(x, y)
			if int(c.B)-int(c.R) > 40 && int(c.B) > 180 {
				n++
			}
		}
	}
	return n
}

// switchAsyncTrackLuma 采样轨道顶部中央（2px 边框内）的亮度，用于验证
// changing 时整控件 40% 不透明度（叠到白底上亮度上升）。
func switchAsyncTrackLuma(tt *ui.Tester) int {
	info, ok := tt.AccessByRole(ui.RoleSwitch, "")
	if !ok {
		return -1
	}
	c := tt.Image().RGBAAt(int(info.Bounds.X)+25, int(info.Bounds.Y)+1)
	return (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000
}

func TestUIUXMobileSwitchBeforeChange(t *testing.T) {
	t.Run("approve_spinner_block_and_done", func(t *testing.T) {
		on := ui.NewSignal(false)
		var beforeNext, signalInBefore []bool
		var onChange []bool
		var doneFn func(ok bool)
		tt := newSwitchAsyncTester(on,
			SwitchBeforeChange(func(next bool, done func(ok bool)) {
				beforeNext = append(beforeNext, next)
				signalInBefore = append(signalInBefore, on.Get())
				doneFn = done
			}),
			SwitchOnChangeValue(func(checked bool) { onChange = append(onChange, checked) }),
		)
		defer tt.Close()
		idleLuma := switchAsyncTrackLuma(tt)
		if n := switchAsyncBlueInKnob(tt, false); n != 0 {
			t.Fatalf("idle 旋钮不应有转圈蓝像素: %d", n)
		}
		if tt.Timers() != 0 {
			t.Fatalf("idle 不应有转圈重绘定时器: %d", tt.Timers())
		}
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if !reflect.DeepEqual(beforeNext, []bool{true}) || !reflect.DeepEqual(signalInBefore, []bool{false}) {
			t.Fatalf("beforeChange 应以 next=true 在原值 false 时同步调用一次: next=%v signal=%v", beforeNext, signalInBefore)
		}
		if on.Get() {
			t.Fatal("beforeChange 挂起期间信号不应切换")
		}
		if len(onChange) != 0 {
			t.Fatalf("beforeChange 挂起期间不应调用 onChange: %v", onChange)
		}
		if n := switchAsyncBlueInKnob(tt, false); n <= 0 {
			t.Fatalf("beforeChange 挂起期间旋钮应显示转圈（蓝色弧线像素=%d）", n)
		}
		if tt.Timers() == 0 {
			t.Fatal("转圈应调度重绘定时器（动画进行中）")
		}
		if l := switchAsyncTrackLuma(tt); l <= idleLuma+4 {
			t.Fatalf("changing 应有禁用外观 40%% 不透明度: idle luma=%d changing=%d", idleLuma, l)
		}
		if info, ok := tt.AccessByRole(ui.RoleSwitch, "已关闭"); !ok || info.Disabled || !info.Focusable {
			t.Fatalf("changing 期间 aria-disabled 不应为 true 且应保持可聚焦: ok=%v info=%+v", ok, info)
		}
		// 挂起期间重复指针点击与键盘 Space 都应被拦截，且不进入第二次 beforeChange。
		if err := tt.Click(""); err != nil {
			t.Fatalf("changing 中仍可点击但不生效，不应报错: %v", err)
		}
		if err := tt.Focus("已关闭"); err != nil {
			t.Fatalf("changing 期间控件应保持可聚焦: %v", err)
		}
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if on.Get() || len(beforeNext) != 1 || len(onChange) != 0 {
			t.Fatalf("changing 中重复交互必须无效: on=%v before=%v onChange=%v", on.Get(), beforeNext, onChange)
		}
		if n := switchAsyncBlueInKnob(tt, false); n <= 0 {
			t.Fatalf("重复点击后转圈应仍在: %d", n)
		}

		doneFn(true)
		tt.Frame()
		if !on.Get() || !reflect.DeepEqual(onChange, []bool{true}) {
			t.Fatalf("done(true) 应切换 true 并回调一次: on=%v onChange=%v", on.Get(), onChange)
		}
		// 同一完成器重复调用（含 false）幂等，不重复触发。
		doneFn(true)
		doneFn(false)
		tt.Frame()
		if !on.Get() || !reflect.DeepEqual(onChange, []bool{true}) {
			t.Fatalf("重复 done 不应再次切换或回调: on=%v onChange=%v", on.Get(), onChange)
		}
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, true); n != 0 {
			t.Fatalf("done(true) 后转圈应消失: 蓝像素=%d", n)
		}
		if tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("完成后应静止: timers=%d frameRequested=%v", tt.Timers(), tt.FrameRequested())
		}
		// 进入下一轮：done(false) 同样可被接受并恢复可点。
		if err := tt.Click(""); err != nil {
			t.Fatalf("第二轮点击失败: %v", err)
		}
		if len(beforeNext) != 2 || beforeNext[1] != false || !on.Get() {
			t.Fatalf("第二轮 beforeChange 应以 next=false 等待: before=%v on=%v", beforeNext, on.Get())
		}
		doneFn(false)
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		if !on.Get() || len(onChange) != 1 {
			t.Fatalf("done(false) 应保持 true(原值)且不回调第二值: on=%v onChange=%v", on.Get(), onChange)
		}
		if n := switchAsyncBlueInKnob(tt, true); n != 0 {
			t.Fatalf("done(false) 后转圈应消失: %d", n)
		}
	})

	t.Run("reject_keeps_value_and_allows_retry", func(t *testing.T) {
		on := ui.NewSignal(false)
		var beforeNext []bool
		var doneFn func(bool)
		var onChange []bool
		tt := newSwitchAsyncTester(on,
			SwitchBeforeChange(func(next bool, done func(bool)) {
				beforeNext = append(beforeNext, next)
				doneFn = done
			}),
			SwitchOnChangeValue(func(checked bool) { onChange = append(onChange, checked) }),
		)
		defer tt.Close()
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if n := switchAsyncBlueInKnob(tt, false); n <= 0 {
			t.Fatalf("挂起转圈应可见: %d", n)
		}
		doneFn(false)
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		if on.Get() || len(onChange) != 0 {
			t.Fatalf("done(false) 应保持 false 且不调用 onChange: on=%v onChange=%v", on.Get(), onChange)
		}
		if n := switchAsyncBlueInKnob(tt, false); n != 0 {
			t.Fatalf("done(false) 后转圈应消失: %d", n)
		}
		if tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("done(false) 后应静止: timers=%d frameRequested=%v", tt.Timers(), tt.FrameRequested())
		}
		// 拒绝后可再次点击并成功。
		if err := tt.Click(""); err != nil {
			t.Fatalf("拒绝后重试点击失败: %v", err)
		}
		if !reflect.DeepEqual(beforeNext, []bool{true, true}) || on.Get() {
			t.Fatalf("重试应重新进入 beforeChange: before=%v on=%v", beforeNext, on.Get())
		}
		doneFn(true)
		tt.Frame()
		if !on.Get() || !reflect.DeepEqual(onChange, []bool{true}) {
			t.Fatalf("重试 done(true) 应切换并回调: on=%v onChange=%v", on.Get(), onChange)
		}
	})

	t.Run("done_idempotent_first_wins", func(t *testing.T) {
		on := ui.NewSignal(false)
		var doneFn func(bool)
		var onChange []int
		tt := newSwitchAsyncTester(on,
			SwitchBeforeChange(func(_ bool, done func(bool)) { doneFn = done }),
			SwitchOnChangeValue(func(bool) { onChange = append(onChange, len(onChange)+1) }),
		)
		defer tt.Close()
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		doneFn(true)
		doneFn(true)
		doneFn(false)
		tt.Frame()
		if !on.Get() || len(onChange) != 1 {
			t.Fatalf("完成器只能生效一次（先到 true 胜出）: on=%v calls=%d", on.Get(), len(onChange))
		}
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, true); n != 0 {
			t.Fatalf("完成后转圈应消失: %d", n)
		}
	})

	t.Run("static_disabled_and_loading_block_before_change", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			opt        SwitchOption
			wantSpin   bool
			wantTimers bool
		}{
			{"disabled", SwitchDisabled(true), false, false},
			{"loading", SwitchLoading(true), true, true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				on := ui.NewSignal(false)
				beforeCalls, syncCalls, asyncCalls := 0, 0, 0
				tt := newSwitchAsyncTester(on,
					SwitchBeforeChange(func(bool, func(bool)) { beforeCalls++ }),
					SwitchOnChangeValue(func(bool) { syncCalls++ }),
					SwitchOnChangeAsync(func(bool, func(error)) { asyncCalls++ }),
					tc.opt,
				)
				defer tt.Close()
				if n := switchAsyncBlueInKnob(tt, false); tc.wantSpin != (n > 0) {
					t.Fatalf("初始转圈=%d（wantSpin=%v）", n, tc.wantSpin)
				}
				if got := tt.Timers() > 0; got != tc.wantTimers {
					t.Fatalf("初始重绘定时器=%d（wantTimers=%v）", tt.Timers(), tc.wantTimers)
				}
				info, ok := tt.AccessByRole(ui.RoleSwitch, "")
				if !ok || !info.Disabled {
					t.Fatalf("%s 静态守卫应使无障碍 Disabled=true: ok=%v info=%+v", tc.name, ok, info)
				}
				_ = tt.Click("")
				tt.Frame()
				if on.Get() || beforeCalls != 0 || syncCalls != 0 || asyncCalls != 0 {
					t.Fatalf("%s 下点击必须无效: on=%v before=%d sync=%d async=%d", tc.name, on.Get(), beforeCalls, syncCalls, asyncCalls)
				}
				if n := switchAsyncBlueInKnob(tt, false); tc.wantSpin != (n > 0) {
					t.Fatalf("%s 点击后转圈=%d（wantSpin=%v）", tc.name, n, tc.wantSpin)
				}
				info, ok = tt.AccessByRole(ui.RoleSwitch, "")
				if !ok || !info.Disabled {
					t.Fatalf("%s 点击后无障碍 Disabled 应保持 true: ok=%v info=%+v", tc.name, ok, info)
				}
			})
		}
	})

	t.Run("already_next_skips_on_change_like_upstream", func(t *testing.T) {
		on := ui.NewSignal(false)
		var doneFn func(bool)
		syncCalls, asyncCalls := 0, 0
		tt := newSwitchAsyncTester(on,
			SwitchBeforeChange(func(_ bool, done func(bool)) { doneFn = done }),
			SwitchOnChangeValue(func(bool) { syncCalls++ }),
			SwitchOnChangeAsync(func(bool, func(error)) { asyncCalls++ }),
		)
		defer tt.Close()
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		// 等待确认期间信号被程序化改成 next；上游 usePropsValue 会跳过 onChange。
		on.Set(true)
		tt.Frame()
		doneFn(true)
		tt.Frame()
		if !on.Get() || syncCalls != 0 || asyncCalls != 0 {
			t.Fatalf("信号已是 next 时不应重复切换或调用 onChange: on=%v sync=%d async=%d", on.Get(), syncCalls, asyncCalls)
		}
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, true); n != 0 {
			t.Fatalf("完成确认后转圈应消失: %d", n)
		}
	})

	t.Run("nil_clears_before_change", func(t *testing.T) {
		on := ui.NewSignal(false)
		beforeCalls := 0
		var onChange []bool
		tt := newSwitchAsyncTester(on,
			SwitchBeforeChange(func(bool, func(bool)) { beforeCalls++ }),
			SwitchBeforeChange(nil),
			SwitchOnChangeValue(func(checked bool) { onChange = append(onChange, checked) }),
		)
		defer tt.Close()
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if !on.Get() || beforeCalls != 0 || !reflect.DeepEqual(onChange, []bool{true}) {
			t.Fatalf("后传 SwitchBeforeChange(nil) 应恢复直接切换: on=%v before=%d onChange=%v", on.Get(), beforeCalls, onChange)
		}
		if tt.Timers() != 0 {
			t.Fatalf("无确认/异步回调时不应转圈: timers=%d", tt.Timers())
		}
	})
}

func TestUIUXMobileSwitchOnChangeAsync(t *testing.T) {
	t.Run("success_spinner_block_aria_and_done", func(t *testing.T) {
		on := ui.NewSignal(false)
		var trace []string
		var syncValues, asyncValues, syncSignal, asyncSignal []bool
		var dones []func(error)
		tt := newSwitchAsyncTester(on,
			SwitchOnChangeValue(func(checked bool) {
				trace = append(trace, "sync")
				syncValues = append(syncValues, checked)
				syncSignal = append(syncSignal, on.Get())
			}),
			SwitchOnChangeAsync(func(checked bool, done func(error)) {
				trace = append(trace, "async")
				asyncValues = append(asyncValues, checked)
				asyncSignal = append(asyncSignal, on.Get())
				dones = append(dones, done)
			}),
		)
		defer tt.Close()
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if !on.Get() {
			t.Fatal("onChange 异步阶段前信号应先切换为 true")
		}
		if !reflect.DeepEqual(trace, []string{"sync", "async"}) ||
			!reflect.DeepEqual(syncValues, []bool{true}) || !reflect.DeepEqual(asyncValues, []bool{true}) ||
			!reflect.DeepEqual(syncSignal, []bool{true}) || !reflect.DeepEqual(asyncSignal, []bool{true}) {
			t.Fatalf("顺序/参数应固定为 信号更新→同步回调→异步回调: trace=%v sync=%v async=%v syncSig=%v asyncSig=%v",
				trace, syncValues, asyncValues, syncSignal, asyncSignal)
		}
		if len(dones) != 1 {
			t.Fatalf("异步回调应收到一个完成器: %d", len(dones))
		}
		// changing 中：aria-disabled 不随 changing 变 true，仍可聚焦。
		info, ok := tt.AccessByRole(ui.RoleSwitch, "已开启")
		if !ok {
			t.Fatalf("切换后应可按「已开启」找到 switch: %+v", tt.AccessAll())
		}
		if info.Disabled || !info.Focusable {
			t.Fatalf("changing 不应把 aria-disabled 置 true，且应保持可聚焦: %+v", info)
		}
		if tt.Timers() == 0 {
			t.Fatal("changing 期间应显示转圈并调度重绘")
		}
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, true); n <= 0 {
			t.Fatalf("异步回调挂起期间开启态把手应显示转圈: %d", n)
		}
		// 重复点击被拦截，不再触发回调，也不会启动第二次异步会话。
		if err := tt.Click(""); err != nil {
			t.Fatalf("changing 中点击应被静默拦截: %v", err)
		}
		if !on.Get() || len(trace) != 2 || len(dones) != 1 {
			t.Fatalf("changing 中重复点击应无效: on=%v trace=%v dones=%d", on.Get(), trace, len(dones))
		}
		if n := switchAsyncBlueInKnob(tt, true); n <= 0 {
			t.Fatalf("重复点击后转圈应仍在: %d", n)
		}

		dones[0](nil)
		tt.Frame()
		if n := switchAsyncBlueInKnob(tt, true); n != 0 {
			t.Fatalf("done(nil) 后转圈应结束: %d", n)
		}
		if tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("done(nil) 后应静止: timers=%d frameRequested=%v", tt.Timers(), tt.FrameRequested())
		}
		info, ok = tt.AccessByRole(ui.RoleSwitch, "已开启")
		if !ok || info.Disabled {
			t.Fatalf("done(nil) 后应仍为可用的开启态: ok=%v info=%+v", ok, info)
		}

		// 结束后继续可点：true → false 的新一轮异步。
		if err := tt.Click(""); err != nil {
			t.Fatalf("结束后再次点击失败: %v", err)
		}
		if on.Get() || !reflect.DeepEqual(trace, []string{"sync", "async", "sync", "async"}) ||
			!reflect.DeepEqual(syncValues, []bool{true, false}) || !reflect.DeepEqual(asyncValues, []bool{true, false}) || len(dones) != 2 {
			t.Fatalf("第二轮应切到 false 并依次调用同步/异步回调: on=%v trace=%v sync=%v async=%v dones=%d",
				on.Get(), trace, syncValues, asyncValues, len(dones))
		}
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, false); n <= 0 {
			t.Fatalf("第二轮关闭态把手应显示转圈: %d", n)
		}
		dones[1](nil)
		tt.Frame()
		if n := switchAsyncBlueInKnob(tt, false); n != 0 {
			t.Fatalf("第二轮 done(nil) 后转圈应消失: %d", n)
		}
	})

	t.Run("error_finishes_changing_without_rollback", func(t *testing.T) {
		on := ui.NewSignal(false)
		var dones []func(error)
		var asyncValues []bool
		tt := newSwitchAsyncTester(on,
			SwitchOnChangeAsync(func(checked bool, done func(error)) {
				asyncValues = append(asyncValues, checked)
				dones = append(dones, done)
			}),
		)
		defer tt.Close()
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, true); n <= 0 {
			t.Fatalf("失败前应显示转圈: %d", n)
		}
		dones[0](errors.New("保存失败"))
		tt.Frame()
		if !on.Get() {
			t.Fatal("done(err) 不应自动回滚 checked（对齐上游 switch.js:43-51）")
		}
		if n := switchAsyncBlueInKnob(tt, true); n != 0 {
			t.Fatalf("done(err) 应结束转圈: %d", n)
		}
		if tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("done(err) 后应静止: timers=%d frameRequested=%v", tt.Timers(), tt.FrameRequested())
		}
		info, ok := tt.AccessByRole(ui.RoleSwitch, "已开启")
		if !ok || info.Disabled {
			t.Fatalf("失败后控件应仍可用且保持开启: ok=%v info=%+v", ok, info)
		}
		// 失败不锁死：仍可点击切换。
		if err := tt.Click(""); err != nil {
			t.Fatalf("失败后点击失败: %v", err)
		}
		if on.Get() || !reflect.DeepEqual(asyncValues, []bool{true, false}) || len(dones) != 2 {
			t.Fatalf("失败后下一次点击应正常进入异步阶段: on=%v values=%v dones=%d", on.Get(), asyncValues, len(dones))
		}
		dones[1](nil)
		tt.Frame()
	})

	t.Run("stale_done_does_not_end_new_session", func(t *testing.T) {
		on := ui.NewSignal(false)
		var dones []func(error)
		tt := newSwitchAsyncTester(on,
			SwitchOnChangeAsync(func(_ bool, done func(error)) { dones = append(dones, done) }),
		)
		defer tt.Close()
		if err := tt.Click(""); err != nil {
			t.Fatalf("首次点击失败: %v", err)
		}
		if len(dones) != 1 {
			t.Fatalf("首次点击应产生完成器: %d", len(dones))
		}
		d0 := dones[0]
		d0(nil)
		d0(nil) // 同一完成器重复调用忽略
		tt.Frame()
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, true); n != 0 {
			t.Fatalf("首次完成后应无转圈: %d", n)
		}
		// 第二轮：true → false，新的 changing 会话。
		if err := tt.Click(""); err != nil {
			t.Fatalf("第二轮点击失败: %v", err)
		}
		if on.Get() || len(dones) != 2 {
			t.Fatalf("第二轮应切到 false 并产生新完成器: on=%v dones=%d", on.Get(), len(dones))
		}
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, false); n <= 0 {
			t.Fatalf("第二轮应显示转圈: %d", n)
		}
		// 旧会话完成器再次调用不得结束当前 changing。
		d0(nil)
		tt.Frame()
		if tt.Timers() == 0 {
			t.Fatal("旧完成器不应结束新一轮 changing（转圈定时器消失）")
		}
		if n := switchAsyncBlueInKnob(tt, false); n <= 0 {
			t.Fatalf("旧完成器不应移除新一轮转圈: %d", n)
		}
		dones[1](nil)
		tt.Frame()
		if n := switchAsyncBlueInKnob(tt, false); n != 0 {
			t.Fatalf("新完成器应结束转圈: %d", n)
		}
		if tt.Timers() != 0 {
			t.Fatalf("全部完成后不应再有转圈定时器: %d", tt.Timers())
		}
	})

	t.Run("coexists_with_old_sync_callbacks_in_order", func(t *testing.T) {
		on := ui.NewSignal(false)
		var trace []string
		var dones []func(error)
		tt := newSwitchAsyncTester(on,
			// 先传异步，再传两个旧同步：旧同步之间仍后传者生效，且不覆盖异步；
			// 调用顺序固定 同步→异步，与选项顺序无关。
			SwitchOnChangeAsync(func(_ bool, done func(error)) {
				trace = append(trace, "async")
				dones = append(dones, done)
			}),
			SwitchOnChange(func() { trace = append(trace, "legacy") }),
			SwitchOnChangeValue(func(bool) { trace = append(trace, "value") }),
		)
		defer tt.Close()
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if !on.Get() || !reflect.DeepEqual(trace, []string{"value", "async"}) || len(dones) != 1 {
			t.Fatalf("后传的 Value 应先于异步回调被调用、legacy 不调用: on=%v trace=%v dones=%d", on.Get(), trace, len(dones))
		}
		dones[0](nil)
		tt.Frame()
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, true); n != 0 || tt.Timers() != 0 {
			t.Fatalf("异步完成后应无转圈: blue=%d timers=%d", n, tt.Timers())
		}

		// 无参旧回调 + 异步同样共存：先 legacy 后 async。
		on2 := ui.NewSignal(false)
		var trace2 []string
		var dones2 []func(error)
		tt2 := newSwitchAsyncTester(on2,
			SwitchOnChangeAsync(func(_ bool, done func(error)) {
				trace2 = append(trace2, "async")
				dones2 = append(dones2, done)
			}),
			SwitchOnChange(func() { trace2 = append(trace2, "legacy") }),
		)
		defer tt2.Close()
		if err := tt2.Click(""); err != nil {
			t.Fatalf("第二轮点击失败: %v", err)
		}
		if !on2.Get() || !reflect.DeepEqual(trace2, []string{"legacy", "async"}) || len(dones2) != 1 {
			t.Fatalf("SwitchOnChange 应先于异步回调: on=%v trace=%v dones=%d", on2.Get(), trace2, len(dones2))
		}
		dones2[0](nil)
		tt2.Frame()
	})

	t.Run("before_change_then_async_on_change", func(t *testing.T) {
		on := ui.NewSignal(false)
		var beforeDone func(bool)
		var asyncDones []func(error)
		var syncValues, asyncValues []bool
		beforeCalls := 0
		tt := newSwitchAsyncTester(on,
			SwitchBeforeChange(func(_ bool, done func(bool)) {
				beforeCalls++
				beforeDone = done
			}),
			SwitchOnChangeValue(func(checked bool) { syncValues = append(syncValues, checked) }),
			SwitchOnChangeAsync(func(checked bool, done func(error)) {
				asyncValues = append(asyncValues, checked)
				asyncDones = append(asyncDones, done)
			}),
		)
		defer tt.Close()
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if beforeCalls != 1 || on.Get() || len(asyncValues) != 0 || len(syncValues) != 0 {
			t.Fatalf("确认阶段不应提前切信号或回调: before=%d on=%v sync=%v async=%v", beforeCalls, on.Get(), syncValues, asyncValues)
		}
		if n := switchAsyncBlueInKnob(tt, false); n <= 0 {
			t.Fatalf("确认阶段应显示转圈: %d", n)
		}
		beforeDone(true)
		tt.Frame()
		if !on.Get() || !reflect.DeepEqual(syncValues, []bool{true}) || !reflect.DeepEqual(asyncValues, []bool{true}) {
			t.Fatalf("done(true) 应切换并触发同步/异步回调: on=%v sync=%v async=%v", on.Get(), syncValues, asyncValues)
		}
		if len(asyncDones) != 1 {
			t.Fatalf("确认通过后应进入异步回调阶段: dones=%d", len(asyncDones))
		}
		if tt.Timers() == 0 {
			t.Fatal("确认通过但异步未完成时转圈应持续")
		}
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, true); n <= 0 {
			t.Fatalf("异步阶段开启态应仍显示转圈: %d", n)
		}
		asyncDones[0](nil)
		tt.Frame()
		if n := switchAsyncBlueInKnob(tt, true); n != 0 || tt.Timers() != 0 {
			t.Fatalf("异步完成后转圈应消失: blue=%d timers=%d", n, tt.Timers())
		}

		// 确认被拒绝：不调用同步/异步回调，也不进入异步阶段。
		on2 := ui.NewSignal(false)
		var rejectDone func(bool)
		sync2, async2 := 0, 0
		tt2 := newSwitchAsyncTester(on2,
			SwitchBeforeChange(func(_ bool, done func(bool)) { rejectDone = done }),
			SwitchOnChangeValue(func(bool) { sync2++ }),
			SwitchOnChangeAsync(func(bool, func(error)) { async2++ }),
		)
		defer tt2.Close()
		if err := tt2.Click(""); err != nil {
			t.Fatalf("拒绝用例点击失败: %v", err)
		}
		rejectDone(false)
		tt2.Frame()
		tt2.Advance(50 * time.Millisecond)
		if on2.Get() || sync2 != 0 || async2 != 0 {
			t.Fatalf("beforeChange 拒绝不应切换或调用任何 onChange: on=%v sync=%d async=%d", on2.Get(), sync2, async2)
		}
		if n := switchAsyncBlueInKnob(tt2, false); n != 0 || tt2.Timers() != 0 {
			t.Fatalf("拒绝后应无转圈: blue=%d timers=%d", n, tt2.Timers())
		}
	})

	t.Run("nil_clears_async_only", func(t *testing.T) {
		on := ui.NewSignal(false)
		var syncValues []bool
		asyncCalls := 0
		tt := newSwitchAsyncTester(on,
			SwitchOnChangeValue(func(checked bool) { syncValues = append(syncValues, checked) }),
			SwitchOnChangeAsync(func(bool, func(error)) { asyncCalls++ }),
			SwitchOnChangeAsync(nil),
		)
		defer tt.Close()
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if !on.Get() || !reflect.DeepEqual(syncValues, []bool{true}) || asyncCalls != 0 {
			t.Fatalf("后传 SwitchOnChangeAsync(nil) 只关闭异步，旧同步仍触发: on=%v sync=%v async=%d", on.Get(), syncValues, asyncCalls)
		}
		if tt.Timers() != 0 {
			t.Fatalf("清除异步后不应转圈: timers=%d", tt.Timers())
		}
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, true); n != 0 {
			t.Fatalf("清除异步后不应出现转圈: %d", n)
		}
	})
}

func TestUIUXMobileSwitchAsyncGoroutineDone(t *testing.T) {
	t.Run("before_change_from_goroutine", func(t *testing.T) {
		on := ui.NewSignal(false)
		var doneFn func(bool)
		var changes []bool
		tt := newSwitchAsyncTester(on,
			SwitchBeforeChange(func(_ bool, done func(bool)) { doneFn = done }),
			SwitchOnChangeValue(func(checked bool) { changes = append(changes, checked) }),
		)
		defer tt.Close()
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if n := switchAsyncBlueInKnob(tt, false); n <= 0 {
			t.Fatalf("挂起转圈应可见: %d", n)
		}
		d := doneFn
		sent := make(chan struct{})
		go func() {
			d(true)
			close(sent)
		}()
		<-sent
		tt.Frame()
		if !on.Get() || !reflect.DeepEqual(changes, []bool{true}) {
			t.Fatalf("非 UI 线程 done(true) 应经 Context.Post 在 UI 线程完成切换: on=%v changes=%v", on.Get(), changes)
		}
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, true); n != 0 || tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("完成后应无转圈且静止: blue=%d timers=%d frameRequested=%v", n, tt.Timers(), tt.FrameRequested())
		}
	})

	t.Run("on_change_async_from_goroutine", func(t *testing.T) {
		on := ui.NewSignal(false)
		var doneFn func(error)
		var asyncValues []bool
		tt := newSwitchAsyncTester(on,
			SwitchOnChangeAsync(func(checked bool, done func(error)) {
				asyncValues = append(asyncValues, checked)
				doneFn = done
			}),
		)
		defer tt.Close()
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if !on.Get() || len(asyncValues) != 1 {
			t.Fatalf("点击应先切信号并调用异步回调: on=%v async=%v", on.Get(), asyncValues)
		}
		d := doneFn
		sent := make(chan struct{})
		go func() {
			d(errors.New("网络失败"))
			close(sent)
		}()
		<-sent
		tt.Frame()
		if !on.Get() {
			t.Fatal("非 UI 线程 done(err) 不应回滚信号")
		}
		tt.Advance(250 * time.Millisecond)
		if n := switchAsyncBlueInKnob(tt, true); n != 0 || tt.Timers() != 0 || tt.FrameRequested() {
			t.Fatalf("跨线程 done(err) 后应结束 changing 且静止: blue=%d timers=%d frameRequested=%v", n, tt.Timers(), tt.FrameRequested())
		}
	})
}

func TestUIUXMobileSwitchAsyncDisposeLateDone(t *testing.T) {
	t.Run("before_change_unmount", func(t *testing.T) {
		on := ui.NewSignal(false)
		show := ui.NewSignal(true)
		var doneFn func(bool)
		beforeCalls, changeCalls := 0, 0
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Dynamic(func() {
				if show.Get() {
					Switch(on,
						SwitchBeforeChange(func(_ bool, done func(bool)) {
							beforeCalls++
							doneFn = done
						}),
						SwitchOnChangeValue(func(bool) { changeCalls++ }),
					)
				}
			})
		}, 140, 90)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if err := tt.Click("已关闭"); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if beforeCalls != 1 || doneFn == nil {
			t.Fatalf("beforeChange 未进入: calls=%d done=%v", beforeCalls, doneFn != nil)
		}
		if n := switchAsyncBlueInKnob(tt, false); n <= 0 {
			t.Fatalf("卸载前应显示转圈: %d", n)
		}
		show.Set(false)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleSwitch, ""); ok {
			t.Fatal("Dynamic 分支应为已卸载")
		}
		if tt.FrameRequested() {
			t.Fatalf("卸载后不应仍请求帧: FrameRequested=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
		late := doneFn
		late(true)
		tt.Frame()
		if on.Get() || changeCalls != 0 {
			t.Fatalf("销毁后迟到 done 不应切换或回调: on=%v changeCalls=%d", on.Get(), changeCalls)
		}
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("销毁后迟到 done 不应请求帧或留下定时器: frameRequested=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
	})

	t.Run("on_change_async_unmount", func(t *testing.T) {
		on := ui.NewSignal(false)
		show := ui.NewSignal(true)
		var doneFn func(error)
		asyncCalls, syncCalls := 0, 0
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Dynamic(func() {
				if show.Get() {
					Switch(on,
						SwitchOnChangeValue(func(bool) { syncCalls++ }),
						SwitchOnChangeAsync(func(_ bool, done func(error)) {
							asyncCalls++
							doneFn = done
						}),
					)
				}
			})
		}, 140, 90)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if err := tt.Click("已关闭"); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if !on.Get() || asyncCalls != 1 || syncCalls != 1 || doneFn == nil {
			t.Fatalf("异步阶段未进入: on=%v sync=%d async=%d", on.Get(), syncCalls, asyncCalls)
		}
		show.Set(false)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleSwitch, ""); ok {
			t.Fatal("Dynamic 分支应为已卸载")
		}
		if tt.FrameRequested() {
			t.Fatalf("卸载后不应仍请求帧: FrameRequested=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
		late := doneFn
		late(errors.New("迟到失败"))
		tt.Frame()
		if !on.Get() || asyncCalls != 1 || syncCalls != 1 {
			t.Fatalf("销毁后迟到 done 不应改变信号或再次回调: on=%v sync=%d async=%d", on.Get(), syncCalls, asyncCalls)
		}
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("销毁后迟到 done 不应请求帧或留下定时器: frameRequested=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
	})

	t.Run("tester_close_then_late_done", func(t *testing.T) {
		// beforeChange 未完成时关闭窗口，再从其完成器（主线程与其它 goroutine）调用。
		on := ui.NewSignal(false)
		var beforeDone func(bool)
		beforeCalls, syncCalls := 0, 0
		tt := newSwitchAsyncTester(on,
			SwitchBeforeChange(func(_ bool, done func(bool)) {
				beforeCalls++
				beforeDone = done
			}),
			SwitchOnChangeValue(func(bool) { syncCalls++ }),
		)
		if err := tt.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if beforeCalls != 1 || beforeDone == nil {
			t.Fatalf("beforeChange 未进入: calls=%d", beforeCalls)
		}
		tt.Close()
		beforeDone(true)
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			beforeDone(false)
		}()
		wg.Wait()
		if on.Get() || syncCalls != 0 {
			t.Fatalf("窗口关闭后迟到 beforeChange done 不应生效: on=%v syncCalls=%d", on.Get(), syncCalls)
		}

		// 异步 onChange 未完成时关闭窗口，再从主线程/其它 goroutine 调 done。
		on2 := ui.NewSignal(false)
		var asyncDone func(error)
		asyncCalls, syncCalls2 := 0, 0
		tt2 := newSwitchAsyncTester(on2,
			SwitchOnChangeValue(func(bool) { syncCalls2++ }),
			SwitchOnChangeAsync(func(_ bool, done func(error)) {
				asyncCalls++
				asyncDone = done
			}),
		)
		if err := tt2.Click(""); err != nil {
			t.Fatalf("点击失败: %v", err)
		}
		if !on2.Get() || asyncCalls != 1 || syncCalls2 != 1 || asyncDone == nil {
			t.Fatalf("异步阶段未进入: on=%v sync=%d async=%d", on2.Get(), syncCalls2, asyncCalls)
		}
		tt2.Close()
		asyncDone(errors.New("迟到错误"))
		var wg2 sync.WaitGroup
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			asyncDone(nil)
		}()
		wg2.Wait()
		if !on2.Get() || asyncCalls != 1 || syncCalls2 != 1 {
			t.Fatalf("窗口关闭后迟到异步 done 不应改变信号或再次回调: on=%v sync=%d async=%d", on2.Get(), syncCalls2, asyncCalls)
		}
	})
}
