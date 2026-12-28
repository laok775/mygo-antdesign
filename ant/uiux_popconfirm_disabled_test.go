package ant_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXPopconfirmDisabledTriggerCallbacksStayIntact：PopconfirmDisabled(true)
// 只拦气泡开合，触发器自身交互完全保留：Pointer/Key/Click 回调照常执行，
// 悬停只出现触发器自己的 hover 视觉、300ms 不建 timer 不弹气泡；不创建
// popup/dialog 层，也不阻塞页面其它控件与 Esc/外部点击。
func TestUIUXPopconfirmDisabledTriggerCallbacksStayIntact(t *testing.T) {
	t.Run("ownPointerKeyAndClickCallbacks", func(t *testing.T) {
		clicks, presses, releases, keys := 0, 0, 0, 0
		log := &uiuxPopconfirmCallbackLog{}
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
					b := ant.Button(uiuxPopconfirmAnchor)
					b.OnClick(func() { clicks++ })
					b.OnPointer(func(ev ui.PointerEvent) {
						switch ev.Kind {
						case ui.PointerPress:
							presses++
						case ui.PointerRelease:
							releases++
						}
					})
					b.OnKey(func(k ui.KeyEvent) bool {
						if k.Key == ui.KeyEnter || k.Key == ui.KeySpace {
							keys++
						}
						return false
					})
					return b
				},
					ant.PopconfirmDisabled(true),
					ant.PopconfirmHover(),
					ant.PopconfirmOnConfirm(func() { log.confirmed++; log.add("confirm") }),
					ant.PopconfirmOnCancel(func() { log.canceled++; log.add("cancel") }),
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
			})
		}, 480, 300)
		tt.SetLocale("zh-Hans")
		defer tt.Close()
		tt.Frame()
		tt.Frame()

		info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
		if info.Disabled || !info.Focusable {
			t.Fatalf("Disabled 触发器应非 MyGo 禁用且可聚焦: %+v", info)
		}
		center := info.Bounds.Center()

		// 悬停：没有 Popconfirm 的 enter timer，也不打开。
		tt.MoveTo(center)
		if got := tt.Timers(); got != 0 {
			t.Errorf("Disabled + Hover 进入不应建 timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Disabled 时悬停 300ms 不应打开 Popconfirm")
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("Disabled 悬停 300ms 后不应残留 timer，Timers=%d", got)
		}

		// 指针点击：自身 OnPointer 看到按下/释放，OnClick 执行一次；气泡不开。
		tt.ClickAt(center)
		tt.Frame()
		if presses != 1 || releases != 1 || clicks != 1 {
			t.Errorf("Disabled 时指针点击自身回调 press=%d release=%d click=%d，want 1/1/1",
				presses, releases, clicks)
		}
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Disabled 时指针点击不应打开 Popconfirm")
		}

		// 聚焦、Enter、Space：自身 OnKey 与 OnClick 照常各执行一次。
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("Disabled 触发器应仍可聚焦: %v", err)
		}
		tt.Frame()
		if !tt.Focused(uiuxPopconfirmAnchor) {
			t.Fatal("Disabled 触发器应取得焦点")
		}
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			tt.Key(0, key)
			tt.Frame()
		}
		if keys != 2 || clicks != 3 {
			t.Errorf("Disabled 时 Enter/Space 自身 OnKey=%d OnClick=%d，want 2/3", keys, clicks)
		}
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Disabled 时键盘激活不应打开 Popconfirm")
		}

		log.expect(t)
		if log.opens != 0 || log.closes != 0 || log.confirmed != 0 || log.canceled != 0 {
			t.Fatalf("Disabled 下不应触发 Popconfirm 回调: %+v", log)
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("Disabled 下不应残留 timer，Timers=%d", got)
		}
	})

	t.Run("hoverVisualsMatchEnabledButNeverOpen", func(t *testing.T) {
		mk := func(extra ...ant.PopconfirmOption) (*ui.Tester, *uiuxPopconfirmCallbackLog) {
			return uiuxPopconfirmPropsTT(t, nil, func() ui.Element {
				return ant.Button(uiuxPopconfirmAnchor, ant.OnClick(func() {}))
			}, extra...)
		}
		enabled, _ := mk(ant.PopconfirmHover())
		defer enabled.Close()
		disabled, log := mk(ant.PopconfirmDisabled(true), ant.PopconfirmHover())
		defer disabled.Close()

		if got := uiuxPopconfirmPropsCopy(disabled); !bytes.Equal(got, uiuxPopconfirmPropsCopy(enabled)) {
			t.Error("初始整图：Disabled(true)+Hover 应与仅 Hover 逐字节一致")
		}
		anchor := uiuxPopconfirmAnchorCenter(t, enabled)
		enabled.MoveTo(anchor)
		if got := enabled.Timers(); got != 1 {
			t.Fatalf("启用 + Hover 进入后应有 1 个 enter timer，Timers=%d", got)
		}
		disabled.MoveTo(anchor)
		if got := disabled.Timers(); got != 0 {
			t.Errorf("Disabled + Hover 进入不应建 timer（触发器 hover 视觉仍保留），Timers=%d", got)
		}
		if got := uiuxPopconfirmPropsCopy(disabled); !bytes.Equal(got, uiuxPopconfirmPropsCopy(enabled)) {
			t.Error("指针悬停在触发器上（100ms 前）：Disabled 触发器 hover 视觉应与启用一致")
		}
		disabled.Advance(300 * time.Millisecond)
		enabled.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(disabled) {
			t.Error("Disabled + Hover 悬停 300ms 不应打开")
		}
		if got := disabled.Timers(); got != 0 {
			t.Errorf("Disabled + Hover 悬停 300ms 后不应残留 timer，Timers=%d", got)
		}
		if !uiuxPopconfirmShown(enabled) {
			t.Fatal("对照：启用 + Hover 悬停 300ms 后应打开")
		}
		log.expect(t)
	})

	t.Run("keepsControlTriggersUsable", func(t *testing.T) {
		on := ui.NewSignal(false)
		checked := ui.NewSignal(false)
		clicked := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
				ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
					return ant.Switch(on, ant.AriaLabel("通知开关"))
				}, ant.PopconfirmDisabled(true), ant.PopconfirmHover())
				ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
					return ant.Checkbox(checked, "同意条款")
				}, ant.PopconfirmDisabled(true))
				ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
					return ant.Link("查看帮助", "", ant.OnClick(func() { clicked++ }))
				}, ant.PopconfirmDisabled(true))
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
				t.Fatalf("Disabled 时点击内建控件触发器 %q 失败: %v", tc.name, err)
			}
			tt.Frame()
			if !tc.done() {
				t.Errorf("Disabled 时触发器 %q 自身行为未执行（默认路径的 OnClick 被吞）", tc.name)
			}
			if tt.HasText(uiuxPopconfirmMessage) {
				t.Errorf("Disabled 时点击内建控件触发器 %q 不应打开 Popconfirm", tc.name)
			}
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("Disabled 时内建控件触发器不应留下 hover timer，Timers=%d", got)
		}
	})

	t.Run("doesNotBlockOtherControls", func(t *testing.T) {
		inline, other := 0, 0
		log := &uiuxPopconfirmCallbackLog{}
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
				ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
					return ant.Button(uiuxPopconfirmAnchor, ant.OnClick(func() { inline++ }))
				},
					ant.PopconfirmDisabled(true),
					ant.PopconfirmHover(),
					ant.PopconfirmOnConfirm(func() { log.confirmed++; log.add("confirm") }),
					ant.PopconfirmOnCancel(func() { log.canceled++; log.add("cancel") }),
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
				ant.Button("其他位置", ant.OnClick(func() { other++ }))
			})
		}, 480, 300)
		tt.SetLocale("zh-Hans")
		defer tt.Close()
		tt.Frame()
		tt.Frame()

		info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
		tt.ClickAt(info.Bounds.Center())
		tt.Frame()
		if inline != 1 {
			t.Errorf("Disabled 点击后触发器自身 OnClick=%d，want 1", inline)
		}
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Disabled 点击不应打开 Popconfirm")
		}
		if other != 0 {
			t.Errorf("点击禁用触发器不应误触旁边按钮：other=%d", other)
		}
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RolePopup || a.Role == ui.RoleDialog {
				t.Errorf("Disabled 点击不应创建 popup/dialog 层或遮罩：role=%v name=%q bounds=%+v", a.Role, a.Name, a.Bounds)
			}
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("Disabled 点击不应留下 timer，Timers=%d", got)
		}

		// 页面其它控件仍可点击；关闭态下 Esc/外部点击无异常无回调。
		if err := tt.Click("其他位置"); err != nil {
			t.Fatalf("Disabled 点击后其它按钮应仍可点击: %v", err)
		}
		tt.Frame()
		if other != 1 {
			t.Errorf("Disabled 点击后其它按钮 OnClick=%d，want 1", other)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Disabled + Esc/外部点击后不应显示 Popconfirm")
		}
		log.expect(t)
		if log.opens != 0 || log.closes != 0 || log.confirmed != 0 || log.canceled != 0 {
			t.Fatalf("Disabled 下不应触发 Popconfirm 回调: %+v", log)
		}
	})
}

// TestUIUXPopconfirmDisabledPropsCombination：Disabled(true) 与 ShowCancel(false)/
// ShowIcon(false)/Danger/OkType 等外观选项正交：禁用时不改变触发器整图与几何，
// 所有组合仍不能打开、不建 timer、不触发确认/取消/开合回调；启用时这些组合的
// 面板外观与确认行为不受影响。
func TestUIUXPopconfirmDisabledPropsCombination(t *testing.T) {
	cases := []struct {
		name     string
		extra    []ant.PopconfirmOption
		noCancel bool
		noIcon   bool
		danger   bool
	}{
		{name: "showCancelFalse", extra: []ant.PopconfirmOption{ant.PopconfirmShowCancel(false)}, noCancel: true},
		{name: "showIconFalse", extra: []ant.PopconfirmOption{ant.PopconfirmShowIcon(false)}, noIcon: true},
		{name: "danger", extra: []ant.PopconfirmOption{ant.PopconfirmDanger()}, danger: true},
		{
			name: "allCombined",
			extra: []ant.PopconfirmOption{
				ant.PopconfirmShowCancel(false),
				ant.PopconfirmShowIcon(false),
				ant.PopconfirmDanger(),
				ant.PopconfirmOkType(ant.VariantText),
			},
			noCancel: true,
			noIcon:   true,
			danger:   true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			enabled, enabledLog := uiuxPopconfirmPropsTT(t, nil, func() ui.Element {
				return ant.Button(uiuxPopconfirmAnchor, ant.OnClick(func() {}))
			}, tc.extra...)
			enabledImg := uiuxPopconfirmPropsCopy(enabled)
			enabledInfo := uiuxPopconfirmPropsButton(t, enabled, uiuxPopconfirmAnchor)

			// 启用对照：组合外观仍生效，确认按钮仍可确认一次并关闭。
			uiuxPopconfirmPropsOpen(t, enabled)
			if tc.noCancel {
				if enabled.HasText(uiuxPopconfirmCancel) {
					t.Error("ShowCancel(false) 组合不应渲染取消按钮")
				}
				if got := uiuxPopconfirmPropsButtonCount(enabled); got != 2 {
					t.Errorf("ShowCancel(false) 组合打开后按钮数=%d，want 2（触发 + 确认）", got)
				}
			} else {
				if got := uiuxPopconfirmPropsButtonCount(enabled); got != 3 {
					t.Errorf("默认组合打开后按钮数=%d，want 3", got)
				}
			}
			if tc.noIcon {
				title, _ := enabled.Find(uiuxPopconfirmTitle)
				if ink := uiuxPopconfirmPropsGlyphInk(enabled, title, ant.Light().Warning); ink.count != 0 {
					t.Errorf("ShowIcon(false) 组合不应绘制 warning 图标: %+v", ink)
				}
				msg, _ := enabled.Find(uiuxPopconfirmMessage)
				if !enabled.HasText(uiuxPopconfirmMessage) || msg.W <= 0 {
					t.Errorf("ShowIcon(false) 组合正文应可见: %+v", msg)
				}
			}
			okInfo := uiuxPopconfirmPropsButton(t, enabled, uiuxPopconfirmOK)
			if tc.danger && !tc.noIcon {
				interior := enabled.Image().RGBAAt(int(okInfo.Bounds.X+4), int(okInfo.Bounds.Y+okInfo.Bounds.H/2))
				if !fbuxNearRGB(interior.R, interior.G, interior.B, ant.Light().Error, 12) {
					t.Errorf("Danger 组合确认按钮应为红色实底，采样=(%d,%d,%d)", interior.R, interior.G, interior.B)
				}
			}
			if tc.danger && tc.noIcon {
				textRect, _ := enabled.Find(uiuxPopconfirmOK)
				if n := uiuxPopconfirmPropsColorCount(enabled.Image(), textRect, ant.Light().Error, 35); n == 0 {
					t.Error("Danger + OkType(text) 组合确认文字应为危险红色")
				}
			}
			enabled.ClickAt(okInfo.Bounds.Center())
			enabled.Frame()
			if uiuxPopconfirmShown(enabled) {
				t.Error("启用组合点击确认后应关闭")
			}
			enabledLog.expect(t, "open", "confirm", "close")
			enabled.Close()

			// 同一组合加上 Disabled(true)+Hover：触发器整图/几何不变、可聚焦，
			// 点击只执行自身 OnClick；悬停 300ms 不建 timer 不打开；无回调。
			inline := 0
			opts := append([]ant.PopconfirmOption{}, tc.extra...)
			opts = append(opts, ant.PopconfirmDisabled(true), ant.PopconfirmHover())
			disabled, log := uiuxPopconfirmPropsTT(t, nil, func() ui.Element {
				return ant.Button(uiuxPopconfirmAnchor, ant.OnClick(func() { inline++ }))
			}, opts...)
			defer disabled.Close()
			info := uiuxPopconfirmPropsButton(t, disabled, uiuxPopconfirmAnchor)
			if info.Disabled || !info.Focusable {
				t.Errorf("Disabled+%s 触发器应非禁用且可聚焦: %+v", tc.name, info)
			}
			if info.Bounds != enabledInfo.Bounds {
				t.Errorf("Disabled+%s 不应改变触发器 bounds：%+v vs %+v", tc.name, info.Bounds, enabledInfo.Bounds)
			}
			if got := uiuxPopconfirmPropsCopy(disabled); !bytes.Equal(got, enabledImg) {
				t.Errorf("Disabled+%s 初始整图应与仅 %s 启用态逐字节一致（不置灰）", tc.name, tc.name)
			}
			center := info.Bounds.Center()
			disabled.MoveTo(center)
			if got := disabled.Timers(); got != 0 {
				t.Errorf("Disabled+%s+Hover 进入不应建 timer，Timers=%d", tc.name, got)
			}
			disabled.Advance(300 * time.Millisecond)
			if uiuxPopconfirmShown(disabled) {
				t.Errorf("Disabled+%s 悬停 300ms 不应打开", tc.name)
			}
			disabled.MoveTo(ui.Point{X: 8, Y: 8})
			disabled.ClickAt(center)
			disabled.Frame()
			if inline != 1 {
				t.Errorf("Disabled+%s 点击后触发器自身 OnClick=%d，want 1", tc.name, inline)
			}
			if uiuxPopconfirmShown(disabled) {
				t.Errorf("Disabled+%s 点击不应打开 Popconfirm", tc.name)
			}
			disabled.Key(0, ui.KeyEscape)
			disabled.Frame()
			disabled.ClickAt(ui.Point{X: 8, Y: 8})
			disabled.Frame()
			log.expect(t)
			if log.opens != 0 || log.closes != 0 || log.confirmed != 0 || log.canceled != 0 {
				t.Errorf("Disabled+%s 不应触发 Popconfirm 回调: %+v", tc.name, log)
			}
			if got := disabled.Timers(); got != 0 {
				t.Errorf("Disabled+%s 不应残留 timer，Timers=%d", tc.name, got)
			}
		})
	}
}

// TestUIUXPopconfirmDisabledFalseMatchesDefault：未传 Disabled 与显式
// PopconfirmDisabled(false) 的关闭态/打开态整图逐字节一致，且 false 能按默认
// click/hover 路径正常打开、确认一次并关闭；显式 true 才拦截开合。
func TestUIUXPopconfirmDisabledFalseMatchesDefault(t *testing.T) {
	mk := func(triggerInline *int, extra ...ant.PopconfirmOption) (*ui.Tester, *uiuxPopconfirmCallbackLog) {
		return uiuxPopconfirmPropsTT(t, nil, func() ui.Element {
			if triggerInline == nil {
				return ant.Button(uiuxPopconfirmAnchor, ant.OnClick(func() {}))
			}
			return ant.Button(uiuxPopconfirmAnchor, ant.OnClick(func() { (*triggerInline)++ }))
		}, extra...)
	}

	base, baseLog := mk(nil)
	baseClosed := uiuxPopconfirmPropsCopy(base)
	baseInfo := uiuxPopconfirmPropsButton(t, base, uiuxPopconfirmAnchor)
	uiuxPopconfirmPropsOpen(t, base)
	baseOpen := uiuxPopconfirmPropsCopy(base)
	baseOK := uiuxPopconfirmPropsButton(t, base, uiuxPopconfirmOK)
	baseLog.expect(t, "open")
	base.Close()

	explicitFalse, falseLog := mk(nil, ant.PopconfirmDisabled(false))
	defer explicitFalse.Close()
	if got := uiuxPopconfirmPropsCopy(explicitFalse); !bytes.Equal(got, baseClosed) {
		t.Error("PopconfirmDisabled(false) 关闭态整图应与不传 Disabled 逐字节一致")
	}
	falseInfo := uiuxPopconfirmPropsButton(t, explicitFalse, uiuxPopconfirmAnchor)
	if falseInfo.Disabled || !falseInfo.Focusable || falseInfo.Bounds != baseInfo.Bounds {
		t.Errorf("PopconfirmDisabled(false) 触发器应保持默认语义: %+v vs %+v", falseInfo, baseInfo)
	}
	uiuxPopconfirmPropsOpen(t, explicitFalse)
	if got := uiuxPopconfirmPropsCopy(explicitFalse); !bytes.Equal(got, baseOpen) {
		t.Error("PopconfirmDisabled(false) 打开态整图应与不传 Disabled 逐字节一致")
	}
	falseLog.expect(t, "open")
	falseOK := uiuxPopconfirmPropsButton(t, explicitFalse, uiuxPopconfirmOK)
	if falseOK.Bounds != baseOK.Bounds {
		t.Errorf("PopconfirmDisabled(false) 确认按钮 bounds=%+v，默认=%+v", falseOK.Bounds, baseOK.Bounds)
	}
	if err := explicitFalse.Click(uiuxPopconfirmOK); err != nil {
		t.Fatalf("PopconfirmDisabled(false) 点击确认失败: %v", err)
	}
	explicitFalse.Frame()
	if uiuxPopconfirmShown(explicitFalse) {
		t.Error("PopconfirmDisabled(false) 点击确认后应关闭")
	}
	falseLog.expect(t, "open", "confirm", "close")
	if falseLog.confirmed != 1 || falseLog.canceled != 0 {
		t.Errorf("PopconfirmDisabled(false) confirmed=%d canceled=%d，want 1/0", falseLog.confirmed, falseLog.canceled)
	}

	// 显式 true 才是唯一差异：触发器自身 OnClick 仍执行但气泡不打开。
	inline := 0
	disabledTrue, trueLog := mk(&inline, ant.PopconfirmDisabled(true))
	defer disabledTrue.Close()
	if got := uiuxPopconfirmPropsCopy(disabledTrue); !bytes.Equal(got, baseClosed) {
		t.Error("PopconfirmDisabled(true) 关闭态（触发器无置灰）应与默认关闭态逐字节一致")
	}
	if err := disabledTrue.Click(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("Disabled(true) 触发器应仍可按名点击: %v", err)
	}
	disabledTrue.Frame()
	if inline != 1 {
		t.Errorf("Disabled(true) 点击后触发器 OnClick=%d，want 1", inline)
	}
	if uiuxPopconfirmShown(disabledTrue) {
		t.Error("PopconfirmDisabled(true) 点击不应打开")
	}
	trueLog.expect(t)

	// false 恢复默认 hover 路径：150ms 打开；true+hover 不建 timer 不打开。
	falseHover, falseHoverLog := mk(nil, ant.PopconfirmDisabled(false), ant.PopconfirmHover())
	defer falseHover.Close()
	anchor := uiuxPopconfirmAnchorCenter(t, falseHover)
	falseHover.MoveTo(anchor)
	if got := falseHover.Timers(); got != 1 {
		t.Fatalf("Disabled(false)+Hover 进入后应有 1 个 enter timer，Timers=%d", got)
	}
	falseHover.Advance(150 * time.Millisecond)
	if !uiuxPopconfirmShown(falseHover) {
		t.Error("Disabled(false)+Hover 悬停 150ms 应打开")
	}
	falseHoverLog.expect(t, "open")

	disabledHover, disabledHoverLog := mk(nil, ant.PopconfirmHover(), ant.PopconfirmDisabled(true))
	defer disabledHover.Close()
	anchor = uiuxPopconfirmAnchorCenter(t, disabledHover)
	disabledHover.MoveTo(anchor)
	if got := disabledHover.Timers(); got != 0 {
		t.Errorf("Disabled(true)+Hover 进入不应建 timer，Timers=%d", got)
	}
	disabledHover.Advance(300 * time.Millisecond)
	if uiuxPopconfirmShown(disabledHover) {
		t.Error("Disabled(true)+Hover 悬停 300ms 不应打开")
	}
	disabledHoverLog.expect(t)
	if got := disabledHover.Timers(); got != 0 {
		t.Errorf("Disabled(true)+Hover 后不应残留 timer，Timers=%d", got)
	}
}

// uiuxPopconfirmDisabledRebuildTT 构建由 on 信号在启用/禁用两个 Popconfirm
// 之间切换的 480×300 界面：ui.Show 在信号变化时销毁旧分支并从头构建另一分支。
func uiuxPopconfirmDisabledRebuildTT(t *testing.T, hover bool, on *ui.Signal[bool],
	log *uiuxPopconfirmCallbackLog, inline *int) *ui.Tester {
	t.Helper()
	render := func(disabled bool) {
		opts := []ant.PopconfirmOption{
			ant.PopconfirmOnConfirm(func() { log.confirmed++; log.add("confirm") }),
			ant.PopconfirmOnCancel(func() { log.canceled++; log.add("cancel") }),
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
		if hover {
			opts = append(opts, ant.PopconfirmHover())
		}
		opts = append(opts, ant.PopconfirmDisabled(disabled))
		ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
			return ant.Button(uiuxPopconfirmAnchor, ant.OnClick(func() { *inline = *inline + 1 }))
		}, opts...)
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ui.Show(on, func() { render(false) }, func() { render(true) })
			ant.Button("其他位置")
		})
	}, 480, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt
}

// TestUIUXPopconfirmDisabledAfterOpenRebuild：PopconfirmDisabled 是构建期静态
// 值，同一实例不能在打开后原地切换；用 ui.Show 条件重建为 Disabled(true) 实例
// 时，旧实例随子树卸载（已打开气泡关闭、pending timer 取消），新实例从关闭初态
// 开始且所有入口不打开；再重建回启用实例可照常打开/确认。点击与 hover 两条
// 路径都覆盖，验证无悬挂 timer、Esc/外部点击无异常。
func TestUIUXPopconfirmDisabledAfterOpenRebuild(t *testing.T) {
	t.Run("clickOpenThenRebuildDisabled", func(t *testing.T) {
		on := ui.NewSignal(true)
		log := &uiuxPopconfirmCallbackLog{}
		inline := 0
		tt := uiuxPopconfirmDisabledRebuildTT(t, false, on, log, &inline)
		defer tt.Close()

		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		tt.ClickAt(anchor)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("启用实例点击应打开 Popconfirm")
		}
		if inline != 1 {
			t.Errorf("启用实例点击后触发器 OnClick=%d，want 1", inline)
		}
		log.expect(t, "open")

		// 已打开时条件重建为 Disabled(true)：旧气泡关闭、无 timer 残留。
		on.Set(false)
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("重建为 Disabled(true) 后，旧实例已打开的气泡应随卸载关闭")
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("重建为 Disabled(true) 后不应有悬挂 timer，Timers=%d", got)
		}
		// 关闭态下 Esc/外部点击不异常、无幽灵回调。
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Disabled 新实例 + Esc/外部点击不应显示 Popconfirm")
		}

		// 禁用新实例：触发器仍可点击（自身 OnClick 执行），但不打开。
		anchor = uiuxPopconfirmAnchorCenter(t, tt)
		tt.ClickAt(anchor)
		tt.Frame()
		if inline != 2 {
			t.Errorf("Disabled 新实例点击后触发器 OnClick=%d，want 2", inline)
		}
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Disabled 新实例点击不应打开")
		}
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("Disabled 新实例触发器应可聚焦: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if inline != 3 {
			t.Errorf("Disabled 新实例 Enter 后触发器 OnClick=%d，want 3", inline)
		}
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Disabled 新实例 Enter 不应打开")
		}
		log.expect(t, "open")

		// 再切回启用：新实例从关闭初态开始，点击可再次打开并确认关闭。
		on.Set(true)
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("切回启用后的新实例应为关闭初态")
		}
		anchor = uiuxPopconfirmAnchorCenter(t, tt)
		tt.ClickAt(anchor)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("切回启用后点击应可再次打开")
		}
		log.expect(t, "open", "open")
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("切回启用后点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("切回启用后点击确认应关闭")
		}
		log.expect(t, "open", "open", "confirm", "close")
		if got := tt.Timers(); got != 0 {
			t.Errorf("恢复启用并确认关闭后不应残留 timer，Timers=%d", got)
		}
	})

	t.Run("hoverOpenThenRebuildDisabled", func(t *testing.T) {
		on := ui.NewSignal(true)
		log := &uiuxPopconfirmCallbackLog{}
		inline := 0
		tt := uiuxPopconfirmDisabledRebuildTT(t, true, on, log, &inline)
		defer tt.Close()

		// 进入延迟中重建为 Disabled(true)：pending enter timer 被取消，不幽灵打开。
		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		tt.MoveTo(anchor)
		if got := tt.Timers(); got != 1 {
			t.Fatalf("启用实例悬停进入后应有 1 个 enter timer，Timers=%d", got)
		}
		on.Set(false)
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 0 {
			t.Fatalf("重建为 Disabled(true) 应取消 pending enter timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) || log.opens != 0 {
			t.Fatalf("pending enter 取消后不应幽灵打开：shown=%v opens=%d", uiuxPopconfirmShown(tt), log.opens)
		}
		log.expect(t)

		// Disabled(true)+Hover 300ms 不建 timer、不打开、不回调。
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		anchor = uiuxPopconfirmAnchorCenter(t, tt)
		tt.MoveTo(anchor)
		if got := tt.Timers(); got != 0 {
			t.Errorf("Disabled + Hover 进入不应建 timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Disabled + Hover 悬停 300ms 不应打开")
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("Disabled + Hover 悬停 300ms 后不应残留 timer，Timers=%d", got)
		}
		log.expect(t)

		// 切回启用（指针在外）：新实例为关闭初态；悬停 150ms 正常打开。
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		on.Set(true)
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) || tt.Timers() != 0 {
			t.Fatalf("切回启用后新实例应为关闭初态且无 timer：shown=%v Timers=%d",
				uiuxPopconfirmShown(tt), tt.Timers())
		}
		anchor = uiuxPopconfirmAnchorCenter(t, tt)
		tt.MoveTo(anchor)
		if got := tt.Timers(); got != 1 {
			t.Fatalf("切回启用后悬停进入应有 1 个 enter timer，Timers=%d", got)
		}
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("切回启用后悬停 150ms 应打开")
		}
		log.expect(t, "open")
		if got := tt.Timers(); got != 0 {
			t.Errorf("悬停打开后不应残留 timer，Timers=%d", got)
		}

		// 已打开后移出：处于 leave 延迟（close timer pending）时切 Disabled(true)：
		// 旧实例随子树卸载，气泡关闭、pending close timer 取消，无悬挂 timer。
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("leave 延迟内气泡应仍显示")
		}
		if got := tt.Timers(); got != 1 {
			t.Fatalf("离开后应有 1 个 pending close timer，Timers=%d", got)
		}
		on.Set(false)
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 0 {
			t.Fatalf("已打开气泡在 leave 延迟中切 Disabled 应取消 pending close timer，Timers=%d", got)
		}
		if uiuxPopconfirmShown(tt) {
			t.Fatal("已打开气泡切 Disabled(true) 后应随旧实例卸载关闭")
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) {
			t.Fatal("切 Disabled(true) 后不应幽灵重开")
		}
		// 关闭态 Esc/外部点击不异常；不再产生 confirm/cancel。
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if log.confirmed != 0 || log.canceled != 0 {
			t.Errorf("重建关闭路径不应触发 confirm/cancel：confirmed=%d canceled=%d", log.confirmed, log.canceled)
		}
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Disabled 新实例 + Esc/外部点击不应显示 Popconfirm")
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("结束时不应残留 timer，Timers=%d", got)
		}
		if inline != 0 {
			t.Errorf("纯悬停/重建路径不应触发触发器 OnClick，inline=%d", inline)
		}
	})
}
