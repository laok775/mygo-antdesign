package antmobile

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 本文件守护 Round 9 M6：Popup 剩余两个可移植 props。
//   - PopupOnClick（对应 antd-mobile Popup onClick）：只有弹层内容区命中
//     时调用一次；遮罩/关闭图标/外部点击不触发；内容文本、空白触发；嵌套
//     Button/Switch/Input 按 MyGo 最内层命中只走自身，不冒泡（与上游 React
//     冒泡不同，godoc 已写明）；不改变默认像素/读屏/布局；隐藏、forceRender、
//     保活重开/销毁后重开只在可见且真正点击时触发；回调内关/卸载不 panic。
//   - PopupCloseIconContent（对应 closeIcon 的 ReactNode 形态）：替换默认
//     icon，保留 26×26 命中区/位置/焦点/读屏名/关闭逻辑；非 nil 优先于
//     PopupCloseIcon(svg)，nil/零值 Element 回退，有效空节点占槽；18×18 居中
//     裁剪槽；IgnoreInput 使整块由外层 ButtonBase 处理（节点内交互只作装饰）；
//     保活/destroyOnClose/forceRender/无动效关闭重开正常。

// uiuxPopupClickContent 构造一个按底部/居中弹层使用的简单内容区：文本 +
// 可选按钮；height 控制高度，留出大块可点空白。
func uiuxPopupClickContent(text, button string, height float32, btn func()) func() {
	return func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(height),
			s.Padding(dip16),
			s.AlignSelf(s.Stretch),
		).Children(func() {
			ui.Text(text)
			if button != "" {
				Button(button, ButtonOnClick(btn))
			}
		})
	}
}

// uiuxPopupClickDiff 返回两张图的差异像素数与 bbox（无差异时 bbox 为
// 999,999,-1,-1）。
func uiuxPopupClickDiff(a, b *ui.Tester) (n, minX, minY, maxX, maxY int) {
	ai, bi := a.Image(), b.Image()
	minX, minY, maxX, maxY = 999, 999, -1, -1
	for y := 0; y < ai.Bounds().Dy(); y++ {
		for x := 0; x < ai.Bounds().Dx(); x++ {
			if ai.RGBAAt(x, y) != bi.RGBAAt(x, y) {
				n++
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	return
}

// uiuxPopupClickAccessSig 把当前读屏树压缩成 role/name/value/desc 签名，用于
// 验证新增的点击包装没有多出/改变无障碍节点。
func uiuxPopupClickAccessSig(tt *ui.Tester) string {
	var b strings.Builder
	for _, a := range tt.AccessAll() {
		fmt.Fprintf(&b, "%v/%s/%s/%s;", a.Role, a.Name, a.Value, a.Description)
	}
	return b.String()
}

// uiuxPopupIconTT 构造 390×240、初始 open=true、显示关闭图标的普通/居中
// Popup，内容是原有 close icon 测试的居中 80 高文本面板。调用方负责 Close。
func uiuxPopupIconTT(center bool, opts ...PopupOption) (*ui.Tester, *ui.Signal[bool]) {
	open := ui.NewSignal(true)
	all := append([]PopupOption{PopupShowCloseIcon(true)}, opts...)
	tt := ui.NewTester(func() {
		Apply(Light())
		content := func() {
			ui.Column().Style(
				s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center),
			).Children(func() { ui.Text("弹层内容") })
		}
		if center {
			CenterPopup(open, content, all...)
		} else {
			Popup(open, content, all...)
		}
	}, 390, 240)
	tt.Frame()
	tt.Frame()
	return tt, open
}

// TestUIUXMobilePopupOnClickContentOnly 验证 onClick 只在内容区触发：
// 普通文本与内容空白各一次、不关闭；嵌套 Button 只自身；关闭图标只关闭并
// OnClose，不触发 OnClick/OnMaskClick；遮罩只 OnMaskClick(+OnClose)，不触发
// OnClick；无遮罩时内容区外点击不触发。同时覆盖底部与 CenterPopup。
func TestUIUXMobilePopupOnClickContentOnly(t *testing.T) {
	t.Run("bottom-content-text-blank-button-close", func(t *testing.T) {
		open := ui.NewSignal(true)
		var clicks, closed, masked, btn int
		var trace []string
		tt := ui.NewTester(func() {
			Apply(Light())
			Popup(open, uiuxPopupClickContent("内容文本", "内容按钮", 160, func() { btn++ }),
				PopupOnClick(func() { clicks++; trace = append(trace, "click") }),
				PopupOnClose(func() { closed++; trace = append(trace, "close") }),
				PopupOnMaskClick(func() { masked++; trace = append(trace, "mask") }),
				PopupCloseOnMaskClick(true),
				PopupShowCloseIcon(true),
			)
		}, 390, 300)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if !tt.HasText("内容文本") || !tt.HasText("内容按钮") {
			t.Fatalf("初始 open=true 内容应可见: texts=%v", tt.Texts())
		}
		if clicks != 0 {
			t.Fatalf("未点击前 OnClick 不应触发: %d", clicks)
		}

		// 内容文本：触发一次，不关闭、不触发关闭回调。
		if err := tt.Click("内容文本"); err != nil {
			t.Fatalf("点击内容文本失败: %v", err)
		}
		if clicks != 1 || closed != 0 || !open.Get() {
			t.Fatalf("内容文本点击: clicks=%d closed=%d open=%v", clicks, closed, open.Get())
		}

		// 内容空白（内容 Column 的 padding/下方留白）：仍触发一次。
		tt.ClickAt(ui.Point{X: 250, Y: 285})
		if clicks != 2 || closed != 0 || !open.Get() {
			t.Fatalf("内容空白点击: clicks=%d closed=%d open=%v", clicks, closed, open.Get())
		}

		// 内容内 Button：只触发自身，不冒泡到 PopupOnClick。
		if err := tt.Click("内容按钮"); err != nil {
			t.Fatalf("点击内容按钮失败: %v", err)
		}
		if btn != 1 || clicks != 2 || closed != 0 || !open.Get() {
			t.Fatalf("嵌套按钮点击: btn=%d clicks=%d closed=%d open=%v", btn, clicks, closed, open.Get())
		}

		// 关闭图标：只关闭 + OnClose；不触发 OnClick/OnMaskClick。
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("点击关闭图标失败: %v", err)
		}
		tt.Frame()
		if open.Get() || closed != 1 || clicks != 2 || masked != 0 || btn != 1 {
			t.Fatalf("关闭图标点击: open=%v closed=%d clicks=%d masked=%d btn=%d",
				open.Get(), closed, clicks, masked, btn)
		}
		if got := strings.Join(trace, ","); got != "click,click,close" {
			t.Fatalf("回调顺序应只有内容点击再关闭: %v", trace)
		}
	})

	t.Run("center-content-text-blank-button-close", func(t *testing.T) {
		open := ui.NewSignal(true)
		var clicks, closed, btn int
		tt := ui.NewTester(func() {
			Apply(Light())
			CenterPopup(open, uiuxPopupClickContent("居中内容", "居中按钮", 120, func() { btn++ }),
				PopupOnClick(func() { clicks++ }),
				PopupOnClose(func() { closed++ }),
				PopupShowCloseIcon(true),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()

		if err := tt.Click("居中内容"); err != nil {
			t.Fatalf("点击居中内容失败: %v", err)
		}
		if clicks != 1 || closed != 0 || !open.Get() {
			t.Fatalf("居中内容文本点击: clicks=%d closed=%d open=%v", clicks, closed, open.Get())
		}
		// 卡片内、按钮右下的空白（不在文本/按钮/关闭图标上）。
		tt.ClickAt(ui.Point{X: 250, Y: 120})
		if clicks != 2 || closed != 0 || !open.Get() {
			t.Fatalf("居中卡片空白点击: clicks=%d closed=%d open=%v", clicks, closed, open.Get())
		}
		if err := tt.Click("居中按钮"); err != nil {
			t.Fatalf("点击居中按钮失败: %v", err)
		}
		if btn != 1 || clicks != 2 || closed != 0 || !open.Get() {
			t.Fatalf("居中嵌套按钮点击: btn=%d clicks=%d closed=%d open=%v", btn, clicks, closed, open.Get())
		}
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("点击居中关闭图标失败: %v", err)
		}
		tt.Frame()
		if open.Get() || closed != 1 || clicks != 2 {
			t.Fatalf("居中关闭图标点击: open=%v closed=%d clicks=%d", open.Get(), closed, clicks)
		}
	})

	t.Run("mask-click-does-not-trigger-onclick", func(t *testing.T) {
		for _, center := range []bool{false, true} {
			name := "bottom"
			if center {
				name = "center"
			}
			t.Run(name, func(t *testing.T) {
				open := ui.NewSignal(true)
				var clicks, masked, closed int
				build := func() {
					Apply(Light())
					opts := []PopupOption{
						PopupOnClick(func() { clicks++ }),
						PopupOnMaskClick(func() { masked++ }),
						PopupCloseOnMaskClick(true),
						PopupOnClose(func() { closed++ }),
						PopupShowCloseIcon(true),
					}
					content := uiuxPopupClickContent("遮罩内容", "", 80, nil)
					if center {
						CenterPopup(open, content, opts...)
					} else {
						Popup(open, content, opts...)
					}
				}
				tt := ui.NewTester(build, 390, 400)
				defer tt.Close()
				tt.Frame()
				tt.Frame()
				uiuxClickMaskPoint(tt)
				if clicks != 0 || masked != 1 || closed != 1 || open.Get() {
					t.Fatalf("点遮罩不应触发 OnClick: clicks=%d masked=%d closed=%d open=%v",
						clicks, masked, closed, open.Get())
				}
			})
		}
	})

	t.Run("outside-without-mask-does-not-trigger", func(t *testing.T) {
		open := ui.NewSignal(true)
		var clicks int
		tt := ui.NewTester(func() {
			Apply(Light())
			Popup(open, uiuxPopupClickContent("无遮罩内容", "", 160, nil),
				PopupShowMask(false),
				PopupOnClick(func() { clicks++ }),
			)
		}, 390, 300)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		// 内容区上方露出的舞台区域不属于内容区。
		tt.ClickAt(ui.Point{X: 20, Y: 20})
		if clicks != 0 || !open.Get() {
			t.Fatalf("内容区外点击不应触发 OnClick: clicks=%d open=%v", clicks, open.Get())
		}
		if err := tt.Click("无遮罩内容"); err != nil {
			t.Fatalf("内容区仍应可点: %v", err)
		}
		if clicks != 1 {
			t.Fatalf("内容区点击应触发一次: %d", clicks)
		}
	})
}

// TestUIUXMobilePopupOnClickNestedControls 验证内容区里的 Button/Switch/
// Input 各自成为最内层命中目标：只执行自身，不触发 PopupOnClick；点击它们
// 之间的普通文本/空白才触发 PopupOnClick。
func TestUIUXMobilePopupOnClickNestedControls(t *testing.T) {
	open := ui.NewSignal(true)
	sw := ui.NewSignal(false)
	field := ui.NewSignal("")
	var clicks, btn int
	tt := ui.NewTester(func() {
		Apply(Light())
		Popup(open, func() {
			ui.Column().Style(
				s.Width(s.Fill), s.Height(220), s.Padding(dip16), s.AlignSelf(s.Stretch),
			).Children(func() {
				ui.Text("嵌套文字")
				Button("嵌套按钮", ButtonOnClick(func() { btn++ }))
				Switch(sw, SwitchAriaLabel("嵌套开关"))
				Input(field, InputAriaLabel("嵌套输入"))
			})
		}, PopupOnClick(func() { clicks++ }))
	}, 390, 300)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	if err := tt.Click("嵌套按钮"); err != nil {
		t.Fatalf("点击嵌套按钮失败: %v", err)
	}
	if btn != 1 || clicks != 0 {
		t.Fatalf("Button 只应触发自身: btn=%d clicks=%d", btn, clicks)
	}
	if err := tt.Click("嵌套开关"); err != nil {
		t.Fatalf("点击嵌套开关失败: %v", err)
	}
	if !sw.Get() || clicks != 0 {
		t.Fatalf("Switch 只应切换自身: sw=%v clicks=%d", sw.Get(), clicks)
	}
	if err := tt.Click("嵌套输入"); err != nil {
		t.Fatalf("点击嵌套输入失败: %v", err)
	}
	if clicks != 0 {
		t.Fatalf("Input 只应聚焦自身: clicks=%d", clicks)
	}
	if !tt.Focused("嵌套输入") {
		t.Fatalf("Input 点击后应获得焦点: focused=%v", uiuxKeepaliveFocusedNames(tt))
	}
	if err := tt.Click("嵌套文字"); err != nil {
		t.Fatalf("点击嵌套文字失败: %v", err)
	}
	if clicks != 1 || btn != 1 || !sw.Get() {
		t.Fatalf("普通文本应只触发 PopupOnClick: clicks=%d btn=%d sw=%v", clicks, btn, sw.Get())
	}
}

// TestUIUXMobilePopupOnClickWithSwipe 验证 PopupOnClick 与 PopupCloseOnSwipe
// 组合：鼠标与触摸向下轻扫都关闭一次且不误触发 PopupOnClick；普通点击仍只
// 触发 PopupOnClick 不关闭。回归原因是 body 变成最内层可点击目标后 stage 的
// OnPointer 不再收到鼠标拖拽；实现把同一轻扫处理也挂到 body 并吞掉关闭后的
// 松手点击。
func TestUIUXMobilePopupOnClickWithSwipe(t *testing.T) {
	mk := func(t *testing.T) (*ui.Tester, *ui.Signal[bool], *int, *int) {
		t.Helper()
		open := ui.NewSignal(true)
		closed, clicks := 0, 0
		tt := ui.NewTester(func() {
			Apply(Light())
			Popup(open, func() {
				ui.Column().Style(
					s.Width(240), s.Height(240), s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Text("组合手势内容")
				})
			}, PopupCloseOnSwipe(true),
				PopupOnClick(func() { clicks++ }),
				PopupOnClose(func() { closed++ }),
			)
		}, 390, 500)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tt.Advance(600 * time.Millisecond)
		return tt, open, &closed, &clicks
	}
	from := func(t *testing.T, tt *ui.Tester) ui.Point {
		t.Helper()
		r, ok := tt.Find("组合手势内容")
		if !ok {
			t.Fatalf("找不到组合手势内容: %v", tt.Texts())
		}
		return r.Center()
	}
	t.Run("mouse-swipe-closes-without-onclick", func(t *testing.T) {
		tt, open, closed, clicks := mk(t)
		defer tt.Close()
		f := from(t, tt)
		to := ui.Point{X: f.X, Y: f.Y + 100}
		tt.PressButton(f, 0, 1)
		tt.MoveTo(to)
		tt.Advance(20 * time.Millisecond)
		tt.ReleaseButton(to, 0)
		tt.Frame()
		if open.Peek() || *closed != 1 || *clicks != 0 {
			t.Fatalf("鼠标轻扫: open=%v closed=%d clicks=%d", open.Peek(), *closed, *clicks)
		}
	})
	t.Run("finger-swipe-closes-without-onclick", func(t *testing.T) {
		tt, open, closed, clicks := mk(t)
		defer tt.Close()
		f := from(t, tt)
		to := ui.Point{X: f.X, Y: f.Y + 100}
		tt.FingerDown(f)
		tt.FingerMove(to)
		tt.Advance(32 * time.Millisecond)
		tt.FingerUp(to)
		tt.Frame()
		if open.Peek() || *closed != 1 || *clicks != 0 {
			t.Fatalf("触摸轻扫: open=%v closed=%d clicks=%d", open.Peek(), *closed, *clicks)
		}
	})
	t.Run("plain-click-still-onclick", func(t *testing.T) {
		tt, open, closed, clicks := mk(t)
		defer tt.Close()
		if err := tt.Click("组合手势内容"); err != nil {
			t.Fatalf("普通点击组合手势内容失败: %v", err)
		}
		if !open.Peek() || *closed != 0 || *clicks != 1 {
			t.Fatalf("普通点击: open=%v closed=%d clicks=%d", open.Peek(), *closed, *clicks)
		}
	})
}

// TestUIUXMobilePopupOnClickNoVisualOrA11yChange 验证传入 PopupOnClick 不改变
// 默认画面、布局、读屏树与子控件语义（未传时更不增加处理）。
func TestUIUXMobilePopupOnClickNoVisualOrA11yChange(t *testing.T) {
	for _, center := range []bool{false, true} {
		name := "bottom"
		if center {
			name = "center"
		}
		t.Run(name, func(t *testing.T) {
			mk := func(withClick bool) *ui.Tester {
				open := ui.NewSignal(true)
				opts := []PopupOption{PopupShowCloseIcon(true)}
				if withClick {
					opts = append(opts, PopupOnClick(func() {}))
				}
				content := func() {
					ui.Column().Style(
						s.Width(s.Fill), s.Height(120), s.Align(s.Center), s.Justify(s.Center),
					).Children(func() {
						ui.Text("内容")
						Button("内容按钮", ButtonOnClick(func() {}))
					})
				}
				tt := ui.NewTester(func() {
					Apply(Light())
					if center {
						CenterPopup(open, content, opts...)
					} else {
						Popup(open, content, opts...)
					}
				}, 390, 240)
				tt.Frame()
				tt.Frame()
				t.Cleanup(tt.Close)
				return tt
			}
			base := mk(false)
			with := mk(true)
			sameImage(t, with, base, "PopupOnClick 不应改变画面")
			if got, want := uiuxPopupClickAccessSig(with), uiuxPopupClickAccessSig(base); got != want {
				t.Fatalf("PopupOnClick 不应改变读屏树: got=%s want=%s", got, want)
			}
			// 关闭按钮与内容按钮仍保持原读屏名/角色。
			if _, ok := with.AccessByRole(ui.RoleButton, loc().Close); !ok {
				t.Fatal("PopupOnClick 后关闭按钮仍应可读")
			}
			if _, ok := with.AccessByRole(ui.RoleButton, "内容按钮"); !ok {
				t.Fatal("PopupOnClick 后内容按钮仍应可读")
			}
		})
	}
}

// TestUIUXMobilePopupOnClickReentrantAndUnmount 验证回调内 open.Set(false)
// 正常走退场/afterClose、可再次打开再点；回调内卸载整个 Popup 不 panic、
// 不残留窗口事件或 timer。
func TestUIUXMobilePopupOnClickReentrantAndUnmount(t *testing.T) {
	t.Run("callback-closes-and-reopens", func(t *testing.T) {
		open := ui.NewSignal(false)
		var clicks, closed, afterClose int
		tt := uiuxKeepaliveShell(open, func() {
			Popup(open, uiuxPopupClickContent("重入内容", "重入按钮", 160, func() {}),
				PopupOnClick(func() {
					clicks++
					open.Set(false)
				}),
				PopupOnClose(func() { closed++ }),
				PopupAfterClose(func() { afterClose++ }),
				PopupShowCloseIcon(true),
			)
		}, nil)
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("打开弹层失败: %v", err)
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if !tt.HasText("重入内容") {
			t.Fatalf("打开后内容应可见: %v", tt.Texts())
		}
		if err := tt.Click("重入内容"); err != nil {
			t.Fatalf("点击内容失败: %v", err)
		}
		if clicks != 1 || open.Get() {
			t.Fatalf("回调内 open.Set(false): clicks=%d open=%v", clicks, open.Get())
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if closed != 0 || afterClose != 1 {
			t.Fatalf("程序化关闭只走 afterClose，不应 OnClose: closed=%d afterClose=%d", closed, afterClose)
		}
		uiuxLifecycleIdle(t, tt, "回调内关闭后")
		if tt.HasText("重入内容") {
			t.Fatal("关闭后内容应隐藏")
		}
		// 再打开并再点一次：保活内容仍可点。
		open.Set(true)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if err := tt.Click("重入内容"); err != nil {
			t.Fatalf("重开后点击内容失败: %v", err)
		}
		if clicks != 2 || open.Get() {
			t.Fatalf("重开后再点: clicks=%d open=%v", clicks, open.Get())
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if afterClose != 2 || closed != 0 {
			t.Fatalf("第二次关闭计数: afterClose=%d closed=%d", afterClose, closed)
		}
		uiuxLifecycleIdle(t, tt, "第二次回调内关闭后")
	})

	t.Run("unmount-inside-callback", func(t *testing.T) {
		host := ui.NewSignal(true)
		popen := ui.NewSignal(true)
		var clicks int
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Show(host.Get, func() {
				Popup(popen, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(160)).Children(func() {
						ui.Text("卸载内容")
					})
				}, PopupOnClick(func() {
					clicks++
					host.Set(false)
				}))
			})
		}, 390, 300)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if err := tt.Click("卸载内容"); err != nil {
			t.Fatalf("点击卸载内容失败: %v", err)
		}
		tt.Frame()
		tt.Frame()
		if clicks != 1 {
			t.Fatalf("回调应恰一次: %d", clicks)
		}
		if tt.HasText("卸载内容") {
			t.Fatalf("回调内卸载后内容应消失: %v", tt.Texts())
		}
		if _, ok := tt.Find("卸载内容"); ok {
			t.Fatal("回调内卸载后不应可查找")
		}
		uiuxLifecycleIdle(t, tt, "回调内卸载后")
	})
}

// TestUIUXMobilePopupOnClickHiddenStates 覆盖初始 open=true、保活、forceRender
// 与 destroyOnClose：隐藏态不接收点击/不空闲触发；重开/重建后只在真正点击
// 内容区时调用一次；保活不重建、销毁会重建。
func TestUIUXMobilePopupOnClickHiddenStates(t *testing.T) {
	t.Run("keepalive-hidden-and-reopen", func(t *testing.T) {
		open := ui.NewSignal(false)
		var clicks, built, afterClose int
		content := func() {
			built++
			uiuxPopupClickContent("保活点击", "保活按钮", 160, func() {})()
		}
		tt := uiuxKeepaliveShell(open, func() {
			Popup(open, content,
				PopupOnClick(func() { clicks++ }),
				PopupAfterClose(func() { afterClose++ }),
				PopupShowCloseIcon(true),
			)
		}, nil)
		defer tt.Close()
		uiuxLifecycleIdle(t, tt, "保活初始关闭")
		if built != 0 || tt.HasText("保活点击") {
			t.Fatalf("初始关闭不应构建/显示内容: built=%d", built)
		}
		// 隐藏态点击底部区域不触发。
		tt.ClickAt(ui.Point{X: 150, Y: 440})
		tt.Frame()
		if clicks != 0 {
			t.Fatalf("初始隐藏态点击不应触发: clicks=%d", clicks)
		}

		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("打开弹层失败: %v", err)
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if built != 1 || !tt.HasText("保活点击") {
			t.Fatalf("首次打开应构建一次: built=%d", built)
		}
		if err := tt.Click("保活点击"); err != nil {
			t.Fatalf("点击保活内容失败: %v", err)
		}
		if clicks != 1 || built != 1 {
			t.Fatalf("首次点击: clicks=%d built=%d", clicks, built)
		}

		// 关闭图标关闭，停稳隐藏后再点同坐标不触发。
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("点击关闭图标失败: %v", err)
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if afterClose != 1 || tt.HasText("保活点击") {
			t.Fatalf("关闭后: afterClose=%d has=%v", afterClose, tt.HasText("保活点击"))
		}
		uiuxLifecycleIdle(t, tt, "保活关闭后")
		tt.ClickAt(ui.Point{X: 150, Y: 440})
		tt.Frame()
		if clicks != 1 {
			t.Fatalf("保活隐藏态点击不应触发: clicks=%d", clicks)
		}
		// 重开：沿用同一内容节点，仍可点击。
		open.Set(true)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if err := tt.Click("保活点击"); err != nil {
			t.Fatalf("重开后点击失败: %v", err)
		}
		if clicks != 2 || built != 1 {
			t.Fatalf("保活重开: clicks=%d built=%d", clicks, built)
		}
	})

	t.Run("forceRender-hidden-no-idle-click", func(t *testing.T) {
		open := ui.NewSignal(false)
		var clicks, built, iconBuilds int
		tt := ui.NewTester(func() {
			Apply(Light())
			Popup(open, func() {
				built++
				uiuxPopupClickContent("预建点击", "预建按钮", 160, func() {})()
			},
				PopupForceRender(true),
				PopupOnClick(func() { clicks++ }),
				PopupShowCloseIcon(true),
				PopupCloseIconContent(func() ui.Element {
					iconBuilds++
					return ui.Box().Style(s.Width(dip18), s.Height(dip18), s.Background(s.Hex("#ff0000")))
				}),
			)
		}, 390, 300)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if built != 1 || iconBuilds != 1 {
			t.Fatalf("forceRender 首帧应构建内容与关闭节点: built=%d iconBuilds=%d", built, iconBuilds)
		}
		if tt.HasText("预建点击") {
			t.Fatalf("forceRender 隐藏态不应显示/可查找: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, loc().Close); ok {
			t.Fatal("forceRender 隐藏态关闭按钮不应进入读屏树")
		}
		uiuxLifecycleIdle(t, tt, "forceRender 初始隐藏")
		tt.ClickAt(ui.Point{X: 150, Y: 280})
		tt.Frame()
		if clicks != 0 {
			t.Fatalf("forceRender 隐藏态点击不应触发: clicks=%d", clicks)
		}
		open.Set(true)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if err := tt.Click("预建点击"); err != nil {
			t.Fatalf("forceRender 打开后点击失败: %v", err)
		}
		if clicks != 1 {
			t.Fatalf("forceRender 打开后点击应触发一次: clicks=%d", clicks)
		}
	})

	t.Run("destroyOnClose-rebuilds", func(t *testing.T) {
		open := ui.NewSignal(false)
		var clicks, built int
		tt := uiuxKeepaliveShell(open, func() {
			Popup(open, func() {
				built++
				uiuxPopupClickContent("销毁点击", "销毁按钮", 160, func() {})()
			},
				PopupDestroyOnClose(true),
				PopupOnClick(func() { clicks++ }),
				PopupShowCloseIcon(true),
			)
		}, nil)
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("打开弹层失败: %v", err)
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if built != 1 {
			t.Fatalf("首次打开应构建一次: %d", built)
		}
		if err := tt.Click("销毁点击"); err != nil {
			t.Fatalf("点击销毁内容失败: %v", err)
		}
		if clicks != 1 {
			t.Fatalf("首次点击: %d", clicks)
		}
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("点击关闭图标失败: %v", err)
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if tt.HasText("销毁点击") {
			t.Fatalf("destroyOnClose 关闭后内容应销毁: %v", tt.Texts())
		}
		uiuxLifecycleIdle(t, tt, "destroyOnClose 关闭后")
		tt.ClickAt(ui.Point{X: 150, Y: 440})
		tt.Frame()
		if clicks != 1 {
			t.Fatalf("销毁隐藏态点击不应触发: %d", clicks)
		}
		open.Set(true)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if built != 2 {
			t.Fatalf("destroyOnClose 重开应重建: built=%d", built)
		}
		if err := tt.Click("销毁点击"); err != nil {
			t.Fatalf("重开后点击失败: %v", err)
		}
		if clicks != 2 {
			t.Fatalf("重开后点击应再触发一次: %d", clicks)
		}
	})

	t.Run("initial-open-idle-then-click", func(t *testing.T) {
		open := ui.NewSignal(true)
		var clicks int
		tt := ui.NewTester(func() {
			Apply(Light())
			Popup(open, uiuxPopupClickContent("初始内容", "", 160, nil),
				PopupOnClick(func() { clicks++ }),
			)
		}, 390, 300)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		uiuxLifecycleIdle(t, tt, "初始 open=true")
		if clicks != 0 {
			t.Fatalf("初始 open=true 空闲不应触发 OnClick: %d", clicks)
		}
		if err := tt.Click("初始内容"); err != nil {
			t.Fatalf("初始内容点击失败: %v", err)
		}
		if clicks != 1 {
			t.Fatalf("初始 open=true 点击应触发一次: %d", clicks)
		}
	})
}

// TestUIUXMobilePopupCloseIconContentReplace 验证自定义关闭节点：底部与居中
// 都保留原 26×26 命中区/位置、可聚焦/Enter 关闭、悬停不改变画面、点击只关
// 一次且不触发 PopupOnClick；保活重开仍显示自定义图标、builder 不重建。
func TestUIUXMobilePopupCloseIconContentReplace(t *testing.T) {
	red18 := func() ui.Element {
		return ui.Box().Style(s.Width(dip18), s.Height(dip18), s.Background(s.Hex("#ff0000")))
	}
	for _, center := range []bool{false, true} {
		name := "bottom"
		wantRect := ui.Rect{X: 356, Y: 168, W: 26, H: 26}
		wantX0, wantY0, wantX1, wantY1 := 360, 172, 377, 189
		if center {
			name = "center"
			wantRect = ui.Rect{X: 301, Y: 88, W: 26, H: 26}
			wantX0, wantY0, wantX1, wantY1 = 305, 92, 322, 109
		}
		t.Run(name, func(t *testing.T) {
			def, _ := uiuxPopupIconTT(center)
			defer def.Close()
			open := ui.NewSignal(true)
			var closed, clicks, iconBuilds int
			custom, _ := func() (*ui.Tester, *ui.Signal[bool]) {
				all := []PopupOption{
					PopupShowCloseIcon(true),
					PopupOnClose(func() { closed++ }),
					PopupOnClick(func() { clicks++ }),
					PopupCloseIconContent(func() ui.Element {
						iconBuilds++
						return red18()
					}),
				}
				tt := ui.NewTester(func() {
					Apply(Light())
					content := func() {
						ui.Column().Style(
							s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center),
						).Children(func() { ui.Text("弹层内容") })
					}
					if center {
						CenterPopup(open, content, all...)
					} else {
						Popup(open, content, all...)
					}
				}, 390, 240)
				tt.Frame()
				tt.Frame()
				return tt, open
			}()
			defer custom.Close()

			dr, ok := def.Find(loc().Close)
			if !ok || dr != wantRect {
				t.Fatalf("默认关闭按钮矩形: got=%+v ok=%v want=%+v", dr, ok, wantRect)
			}
			cr, ok := custom.Find(loc().Close)
			if !ok || cr != wantRect {
				t.Fatalf("自定义节点关闭按钮矩形应不变: got=%+v ok=%v want=%+v", cr, ok, wantRect)
			}
			if iconBuilds != 1 {
				t.Fatalf("关闭节点 builder 应只调用一次: %d", iconBuilds)
			}
			// 18×18 红块替换原图标，差异严格在槽内；默认图标残留为 0。
			n, minX, minY, maxX, maxY := uiuxPopupClickDiff(def, custom)
			if n != 18*18 || minX != wantX0 || minY != wantY0 || maxX != wantX1 || maxY != wantY1 {
				t.Fatalf("自定义红块应完整替换 18×18 槽: n=%d bbox=(%d,%d)-(%d,%d)",
					n, minX, minY, maxX, maxY)
			}
			cx, cy := (wantX0+wantX1)/2, (wantY0+wantY1)/2
			if p := custom.Image().RGBAAt(cx, cy); p.R != 255 || p.G != 0 || p.B != 0 || p.A != 255 {
				t.Fatalf("自定义节点中心应显式红色: %+v", p)
			}
			// 无障碍名/角色保留（自定义节点不再额外产生读屏节点）。
			if _, ok := custom.AccessByRole(ui.RoleButton, loc().Close); !ok {
				t.Fatalf("自定义关闭按钮应保留 RoleButton + 朗读名: %+v", custom.AccessAll())
			}
			if got, want := uiuxPopupClickAccessSig(custom), uiuxPopupClickAccessSig(def); got != want {
				t.Fatalf("自定义关闭节点不应改变读屏树: got=%s want=%s", got, want)
			}
			// 悬停不改画面（原关闭按钮无悬停样式，自定义槽同样不引入）。
			beforeHover := append([]byte(nil), custom.Image().Pix...)
			if err := custom.Hover(loc().Close); err != nil {
				t.Fatalf("悬停关闭图标失败: %v", err)
			}
			if !bytes.Equal(beforeHover, custom.Image().Pix) {
				t.Fatal("悬停自定义关闭图标不应改变画面")
			}
			// 点击：只关闭一次 + OnClose，不触发 PopupOnClick。
			if err := custom.Click(loc().Close); err != nil {
				t.Fatalf("点击自定义关闭图标失败: %v", err)
			}
			custom.Frame()
			if open.Get() || closed != 1 || clicks != 0 {
				t.Fatalf("点击自定义关闭图标: open=%v closed=%d clicks=%d", open.Get(), closed, clicks)
			}
			// 保活重开、焦点+Enter 再关一次：沿用同一节点，builder 不重建。
			uiuxLifecycleSettle(t, custom)
			custom.Frame()
			open.Set(true)
			custom.Frame()
			uiuxLifecycleSettle(t, custom)
			custom.Frame()
			if p := custom.Image().RGBAAt(cx, cy); p.R != 255 || p.G != 0 || p.B != 0 || p.A != 255 {
				t.Fatalf("保活重开后自定义关闭节点应仍显示: %+v", p)
			}
			if iconBuilds != 1 {
				t.Fatalf("保活重开不应重建关闭节点: iconBuilds=%d", iconBuilds)
			}
			if err := custom.Focus(loc().Close); err != nil {
				t.Fatalf("自定义关闭按钮应可聚焦: %v", err)
			}
			if !custom.Focused(loc().Close) {
				t.Fatalf("自定义关闭按钮应持有焦点: %v", uiuxKeepaliveFocusedNames(custom))
			}
			custom.Key(0, ui.KeyEnter)
			custom.Frame()
			if open.Get() || closed != 2 || clicks != 0 || iconBuilds != 1 {
				t.Fatalf("焦点+Enter 关闭: open=%v closed=%d clicks=%d iconBuilds=%d",
					open.Get(), closed, clicks, iconBuilds)
			}
		})
	}
}

// TestUIUXMobilePopupCloseIconContentFallback 验证 nil/零值/空节点/优先级：
// nil 与零值 Element 回退 PopupCloseIcon(svg)/默认；有效空节点占槽替换旧图标；
// Content 非 nil 优先于 SVG 且与传入顺序无关；后传 Content(nil)/后传覆盖生效；
// 仅 ShowCloseIcon(true) 才调用/渲染。
func TestUIUXMobilePopupCloseIconContentFallback(t *testing.T) {
	newTT := func(opts ...PopupOption) (*ui.Tester, *ui.Signal[bool]) {
		return uiuxPopupIconTT(false, opts...)
	}
	heart := func() ui.Element {
		return Icon(IconHeartFill, IconSizeDIP(18))
	}
	star := func() ui.Element {
		return Icon(IconStarFill, IconSizeDIP(18))
	}
	red := func() ui.Element {
		return ui.Box().Style(s.Width(dip18), s.Height(dip18), s.Background(s.Hex("#ff0000")))
	}
	zero := func() ui.Element { return ui.Element{} }

	base, _ := newTT()
	defer base.Close()
	svgHeart, _ := newTT(PopupCloseIcon(IconHeartFill))
	defer svgHeart.Close()
	contentHeart, _ := newTT(PopupCloseIconContent(heart))
	defer contentHeart.Close()
	// 自定义 Icon(HeartFill,18) 继承槽的 Weak 色，与旧 PopupCloseIcon(svg) 逐像素一致。
	sameImage(t, contentHeart, svgHeart, "PopupCloseIconContent(HeartFill 18) 应与 PopupCloseIcon(HeartFill) 同图")

	// nil / 零值回退默认。
	nilOpt, _ := newTT(PopupCloseIconContent(nil))
	defer nilOpt.Close()
	sameImage(t, nilOpt, base, "PopupCloseIconContent(nil) 应回退默认图标")
	zeroOpt, _ := newTT(PopupCloseIconContent(zero))
	defer zeroOpt.Close()
	sameImage(t, zeroOpt, base, "零值 Element 应回退默认图标")

	// 零值 + PopupCloseIcon(svg)：零值视同未产出，回退 SVG（两种顺序）。
	zeroWithSVG, _ := newTT(PopupCloseIcon(IconHeartFill), PopupCloseIconContent(zero))
	defer zeroWithSVG.Close()
	sameImage(t, zeroWithSVG, svgHeart, "零值 Element 应回退 PopupCloseIcon(svg)")
	zeroAfterSVG, _ := newTT(PopupCloseIconContent(zero), PopupCloseIcon(IconHeartFill))
	defer zeroAfterSVG.Close()
	sameImage(t, zeroAfterSVG, svgHeart, "零值 Element 后传也应回退 PopupCloseIcon(svg)")

	// Content 非 nil 优先于 SVG，与顺序无关。
	svgThenContent, _ := newTT(PopupCloseIcon(IconStarFill), PopupCloseIconContent(heart))
	defer svgThenContent.Close()
	sameImage(t, svgThenContent, contentHeart, "PopupCloseIconContent 应优先于先传的 SVG")
	contentThenSVG, _ := newTT(PopupCloseIconContent(heart), PopupCloseIcon(IconStarFill))
	defer contentThenSVG.Close()
	sameImage(t, contentThenSVG, contentHeart, "PopupCloseIconContent 应优先于后传的 SVG")

	// 后传 Content(nil) 回退默认；后传另一 Content 覆盖前一个。
	cleared, _ := newTT(PopupCloseIconContent(heart), PopupCloseIconContent(nil))
	defer cleared.Close()
	sameImage(t, cleared, base, "后传 PopupCloseIconContent(nil) 应回退默认")
	replaced, _ := newTT(PopupCloseIconContent(heart), PopupCloseIconContent(star))
	defer replaced.Close()
	starOnly, _ := newTT(PopupCloseIconContent(star))
	defer starOnly.Close()
	sameImage(t, replaced, starOnly, "后传 PopupCloseIconContent 应覆盖先传")
	if bytes.Equal(replaced.Image().Pix, base.Image().Pix) {
		t.Fatal("PopupCloseIconContent(star) 应替换默认图标")
	}

	// 有效空节点（空 Box）占槽：默认图标消失但按钮命中区/关闭行为仍在。
	emptyNodeCalls := 0
	emptyNode, _ := newTT(PopupCloseIconContent(func() ui.Element {
		emptyNodeCalls++
		return ui.Box()
	}))
	defer emptyNode.Close()
	if emptyNodeCalls != 1 {
		t.Fatalf("空 Box 内容 builder 应调用一次: %d", emptyNodeCalls)
	}
	if bytes.Equal(emptyNode.Image().Pix, base.Image().Pix) {
		t.Fatal("有效空节点应占槽并去掉默认图标")
	}
	er, ok := emptyNode.Find(loc().Close)
	if !ok || er != (ui.Rect{X: 356, Y: 168, W: 26, H: 26}) {
		t.Fatalf("有效空节点应保留 26×26 关闭命中区: got=%+v ok=%v", er, ok)
	}
	en, eminX, eminY, emaxX, emaxY := uiuxPopupClickDiff(base, emptyNode)
	if en == 0 || eminX < 360 || eminY < 172 || emaxX > 377 || emaxY > 189 {
		t.Fatalf("空节点差异应只在原图标槽内: n=%d bbox=(%d,%d)-(%d,%d)",
			en, eminX, eminY, emaxX, emaxY)
	}
	// 点击仍通过外层按钮关闭（open 由 uiuxPopupIconTT 内部创建，这里只看无 panic）。
	if err := emptyNode.Click(loc().Close); err != nil {
		t.Fatalf("空节点关闭按钮仍应可点: %v", err)
	}

	// 仅 ShowCloseIcon(true) 生效：未开时 builder 不调用、无关闭按钮、默认画面。
	noShowCalls := 0
	noShow := ui.NewTester(func() {
		Apply(Light())
		Popup(ui.NewSignal(true), func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text("弹层内容")
			})
		}, PopupCloseIconContent(func() ui.Element {
			noShowCalls++
			return red()
		}))
	}, 390, 240)
	defer noShow.Close()
	noShow.Frame()
	noShow.Frame()
	if noShowCalls != 0 {
		t.Fatalf("未开 PopupShowCloseIcon 不应调用关闭节点 builder: %d", noShowCalls)
	}
	if _, ok := noShow.AccessByRole(ui.RoleButton, loc().Close); ok {
		t.Fatal("未开 PopupShowCloseIcon 不应有关闭按钮")
	}
	noShowBase := ui.NewTester(func() {
		Apply(Light())
		Popup(ui.NewSignal(true), func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text("弹层内容")
			})
		})
	}, 390, 240)
	defer noShowBase.Close()
	noShowBase.Frame()
	noShowBase.Frame()
	sameImage(t, noShow, noShowBase, "未开 ShowCloseIcon 时 CloseIconContent 不应改变画面")
}

// TestUIUXMobilePopupCloseIconContentLayout 验证自定义节点尺寸/颜色：18×18
// 槽居中裁剪，大节点不撑开按钮/弹层，小节点居中；显式颜色覆盖、默认继承
// Weak；内容布局与读屏树不受影响。
func TestUIUXMobilePopupCloseIconContentLayout(t *testing.T) {
	base, _ := uiuxPopupIconTT(false)
	defer base.Close()
	baseText, ok := base.Find("弹层内容")
	if !ok {
		t.Fatal("找不到默认内容文本")
	}

	// 大节点 40×40 红块：仍严格落在 18×18 槽内（居中裁剪），按钮/文字几何不变。
	big := ui.NewTester(func() {
		Apply(Light())
		Popup(ui.NewSignal(true), func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text("弹层内容")
			})
		}, PopupShowCloseIcon(true), PopupCloseIconContent(func() ui.Element {
			return ui.Box().Style(s.Width(40), s.Height(40), s.Background(s.Hex("#ff0000")))
		}))
	}, 390, 240)
	defer big.Close()
	big.Frame()
	big.Frame()
	br, ok := big.Find(loc().Close)
	if !ok || br != (ui.Rect{X: 356, Y: 168, W: 26, H: 26}) {
		t.Fatalf("大节点不应撑大关闭命中区: got=%+v ok=%v", br, ok)
	}
	bt, ok := big.Find("弹层内容")
	if !ok || bt != baseText {
		t.Fatalf("大节点不应改变内容布局: got=%+v want=%+v ok=%v", bt, baseText, ok)
	}
	bn, bminX, bminY, bmaxX, bmaxY := uiuxPopupClickDiff(base, big)
	if bn != 18*18 || bminX != 360 || bminY != 172 || bmaxX != 377 || bmaxY != 189 {
		t.Fatalf("40×40 红块应居中裁剪为 18×18 槽: n=%d bbox=(%d,%d)-(%d,%d)",
			bn, bminX, bminY, bmaxX, bmaxY)
	}
	for _, pt := range [][2]int{{360, 172}, {377, 189}} {
		if p := big.Image().RGBAAt(pt[0], pt[1]); p.R != 255 || p.G != 0 || p.B != 0 {
			t.Fatalf("裁剪槽角(%d,%d)应为红色: %+v", pt[0], pt[1], p)
		}
	}
	if got, want := uiuxPopupClickAccessSig(big), uiuxPopupClickAccessSig(base); got != want {
		t.Fatalf("大节点不应改变读屏树: got=%s want=%s", got, want)
	}

	// 小节点 10×10 红块：居中于 18×18 槽（360..377/172..189 的中心 368.5/180.5）。
	small := ui.NewTester(func() {
		Apply(Light())
		Popup(ui.NewSignal(true), func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text("弹层内容")
			})
		}, PopupShowCloseIcon(true), PopupCloseIconContent(func() ui.Element {
			return ui.Box().Style(s.Width(10), s.Height(10), s.Background(s.Hex("#ff0000")))
		}))
	}, 390, 240)
	defer small.Close()
	small.Frame()
	small.Frame()
	img := small.Image()
	minX, minY, maxX, maxY, count := 999, 999, -1, -1, 0
	for y := 168; y < 194; y++ {
		for x := 356; x < 382; x++ {
			p := img.RGBAAt(x, y)
			if p.R == 255 && p.G == 0 && p.B == 0 && p.A == 255 {
				count++
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if count != 100 || minX != 364 || minY != 176 || maxX != 373 || maxY != 185 {
		t.Fatalf("10×10 红块应居中 18×18 槽: count=%d bbox=(%d,%d)-(%d,%d)",
			count, minX, minY, maxX, maxY)
	}
	// 大小节点都替换默认图标，不残留旧 Weak 轮廓（槽中心皆红/白，无灰色描线）。
	if p := small.Image().RGBAAt(360, 172); p.R == p.G && p.G == p.B && p.G < 250 {
		t.Fatalf("小节点槽角不应残留旧图标像素: %+v", p)
	}

	// 颜色继承：未显式给色时 HeartFill 继承 Weak；显式红色优先。
	inherit, _ := uiuxPopupIconTT(false, PopupCloseIconContent(func() ui.Element {
		return Icon(IconHeartFill, IconSizeDIP(18))
	}))
	defer inherit.Close()
	if p := inherit.Image().RGBAAt(370, 184); p.R != 153 || p.G != 153 || p.B != 153 || p.A != 255 {
		t.Fatalf("自定义图标默认应继承 Weak(153,153,153): %+v", p)
	}
	explicit, _ := uiuxPopupIconTT(false, PopupCloseIconContent(func() ui.Element {
		return Icon(IconHeartFill, IconSizeDIP(18), IconColor(s.Hex("#ff0000")))
	}))
	defer explicit.Close()
	if p := explicit.Image().RGBAAt(370, 184); p.R != 255 || p.G != 0 || p.B != 0 || p.A != 255 {
		t.Fatalf("自定义图标显式红色应覆盖继承色: %+v", p)
	}
}

// TestUIUXMobilePopupCloseIconContentLifecycle 验证自定义关闭节点在保活、
// destroyOnClose、forceRender 与无动效（ReduceMotion）下的关闭/重开/重建：
// 每次关闭 OnClose 恰一次且不触发 PopupOnClick；隐藏/重建过程不 panic 且
// 最终静止无 timer/帧。
func TestUIUXMobilePopupCloseIconContentLifecycle(t *testing.T) {
	red18 := func() ui.Element {
		return ui.Box().Style(s.Width(dip18), s.Height(dip18), s.Background(s.Hex("#ff0000")))
	}

	t.Run("keepalive-no-motion-close-reopen", func(t *testing.T) {
		open := ui.NewSignal(true)
		var closed, clicks, iconBuilds int
		tt := ui.NewTesterWith(func() {
			Apply(Light())
			Popup(open, uiuxPopupClickContent("无动效内容", "", 80, nil),
				PopupShowMask(false),
				PopupShowCloseIcon(true),
				PopupOnClose(func() { closed++ }),
				PopupOnClick(func() { clicks++ }),
				PopupCloseIconContent(func() ui.Element {
					iconBuilds++
					return red18()
				}),
			)
		}, 390, 240, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if iconBuilds != 1 {
			t.Fatalf("初始显示应构建一次自定义关闭节点: %d", iconBuilds)
		}
		if p := tt.Image().RGBAAt(370, 184); p.R != 255 || p.G != 0 || p.B != 0 {
			t.Fatalf("初始自定义关闭节点应显示红块: %+v", p)
		}
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("无动效点击关闭失败: %v", err)
		}
		uiuxNoMotionWaitFor(t, tt, "无动效关闭隐藏", 8, func() bool { return !tt.HasText("无动效内容") })
		uiuxLifecycleIdle(t, tt, "无动效关闭后")
		if closed != 1 || clicks != 0 {
			t.Fatalf("无动效关闭回调: closed=%d clicks=%d", closed, clicks)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, loc().Close); ok {
			t.Fatal("隐藏后关闭按钮不应进入读屏树")
		}
		open.Set(true)
		uiuxNoMotionWaitFor(t, tt, "无动效重开显示", 8, func() bool { return tt.HasText("无动效内容") })
		uiuxNoMotionPump(tt, 3)
		uiuxLifecycleIdle(t, tt, "无动效重开后")
		if p := tt.Image().RGBAAt(370, 184); p.R != 255 || p.G != 0 || p.B != 0 {
			t.Fatalf("保活重开后自定义关闭节点应仍显示: %+v", p)
		}
		if iconBuilds != 1 {
			t.Fatalf("保活重开不应重建关闭节点: %d", iconBuilds)
		}
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("重开后无动效关闭失败: %v", err)
		}
		uiuxNoMotionWaitFor(t, tt, "第二次无动效关闭隐藏", 8, func() bool { return !tt.HasText("无动效内容") })
		uiuxLifecycleIdle(t, tt, "第二次无动效关闭后")
		if closed != 2 || clicks != 0 {
			t.Fatalf("第二次无动效关闭: closed=%d clicks=%d", closed, clicks)
		}
	})

	t.Run("destroyOnClose-rebuilds-icon", func(t *testing.T) {
		open := ui.NewSignal(true)
		var closed, built, iconBuilds int
		tt := ui.NewTesterWith(func() {
			Apply(Light())
			Popup(open, func() {
				built++
				ui.Column().Style(s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("销毁图标内容")
				})
			},
				PopupDestroyOnClose(true),
				PopupShowMask(false),
				PopupShowCloseIcon(true),
				PopupOnClose(func() { closed++ }),
				PopupCloseIconContent(func() ui.Element {
					iconBuilds++
					return red18()
				}),
			)
		}, 390, 240, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if built != 1 || iconBuilds != 1 {
			t.Fatalf("初始构建: built=%d iconBuilds=%d", built, iconBuilds)
		}
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("destroyOnClose 关闭失败: %v", err)
		}
		uiuxNoMotionWaitFor(t, tt, "destroyOnClose 隐藏", 8, func() bool { return !tt.HasText("销毁图标内容") })
		uiuxLifecycleIdle(t, tt, "destroyOnClose 隐藏后")
		if closed != 1 {
			t.Fatalf("关闭回调: %d", closed)
		}
		open.Set(true)
		uiuxNoMotionWaitFor(t, tt, "destroyOnClose 重开", 8, func() bool { return tt.HasText("销毁图标内容") })
		uiuxNoMotionPump(tt, 3)
		uiuxLifecycleIdle(t, tt, "destroyOnClose 重开后")
		if built != 2 || iconBuilds != 2 {
			t.Fatalf("destroyOnClose 重开应重建内容与关闭节点: built=%d iconBuilds=%d", built, iconBuilds)
		}
		if p := tt.Image().RGBAAt(370, 184); p.R != 255 || p.G != 0 || p.B != 0 {
			t.Fatalf("重建后自定义关闭节点应显示: %+v", p)
		}
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("重开后关闭失败: %v", err)
		}
		uiuxNoMotionWaitFor(t, tt, "destroyOnClose 第二次隐藏", 8, func() bool { return !tt.HasText("销毁图标内容") })
		uiuxLifecycleIdle(t, tt, "destroyOnClose 第二次隐藏后")
		if closed != 2 {
			t.Fatalf("第二次关闭回调: %d", closed)
		}
	})

	t.Run("forceRender-hidden-build", func(t *testing.T) {
		open := ui.NewSignal(false)
		var closed, built, iconBuilds int
		tt := ui.NewTesterWith(func() {
			Apply(Light())
			Popup(open, func() {
				built++
				ui.Column().Style(s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("预建图标内容")
				})
			},
				PopupShowMask(false),
				PopupForceRender(true),
				PopupShowCloseIcon(true),
				PopupOnClose(func() { closed++ }),
				PopupCloseIconContent(func() ui.Element {
					iconBuilds++
					return red18()
				}),
			)
		}, 390, 240, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if built != 1 || iconBuilds != 1 {
			t.Fatalf("forceRender 隐藏态应建内容/关闭节点: built=%d iconBuilds=%d", built, iconBuilds)
		}
		if tt.HasText("预建图标内容") {
			t.Fatalf("forceRender 隐藏态不应可见: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, loc().Close); ok {
			t.Fatal("forceRender 隐藏态关闭按钮不应进入读屏树")
		}
		uiuxLifecycleIdle(t, tt, "forceRender 隐藏")
		if err := tt.Click(loc().Close); err == nil {
			t.Fatal("forceRender 隐藏态不应可点关闭按钮")
		}
		if closed != 0 {
			t.Fatalf("forceRender 隐藏态不应触发关闭: %d", closed)
		}
		open.Set(true)
		uiuxNoMotionWaitFor(t, tt, "forceRender 打开", 8, func() bool { return tt.HasText("预建图标内容") })
		uiuxNoMotionPump(tt, 3)
		uiuxLifecycleIdle(t, tt, "forceRender 打开后")
		if p := tt.Image().RGBAAt(370, 184); p.R != 255 || p.G != 0 || p.B != 0 {
			t.Fatalf("forceRender 打开后自定义关闭节点应显示: %+v", p)
		}
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("forceRender 打开后关闭失败: %v", err)
		}
		uiuxNoMotionWaitFor(t, tt, "forceRender 关闭隐藏", 8, func() bool { return !tt.HasText("预建图标内容") })
		uiuxLifecycleIdle(t, tt, "forceRender 关闭后")
		if closed != 1 || iconBuilds != 1 {
			t.Fatalf("forceRender 关闭: closed=%d iconBuilds=%d", closed, iconBuilds)
		}
	})
}

// TestUIUXMobilePopupCloseIconContentDecorOnly 验证自定义关闭节点只作装饰：
// 节点内的 Button 因槽 IgnoreInput 不会截走点击/不单独可点，整块 26×26 仍
// 由外层 ButtonBase 关闭一次；普通文本节点也不会使点击不关闭。
func TestUIUXMobilePopupCloseIconContentDecorOnly(t *testing.T) {
	t.Run("nested-button-does-not-steal-close", func(t *testing.T) {
		open := ui.NewSignal(true)
		var inner, closed, clicks int
		tt := ui.NewTester(func() {
			Apply(Light())
			Popup(open, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("装饰内容")
				})
			}, PopupShowCloseIcon(true),
				PopupOnClose(func() { closed++ }),
				PopupOnClick(func() { clicks++ }),
				PopupCloseIconContent(func() ui.Element {
					return Button("图标内按钮", ButtonOnClick(func() { inner++ }))
				}),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		r, ok := tt.Find(loc().Close)
		if !ok || r != (ui.Rect{X: 356, Y: 168, W: 26, H: 26}) {
			t.Fatalf("含嵌套控件的自定义节点应保留原关闭命中区: got=%+v ok=%v", r, ok)
		}
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("点击含嵌套控件的关闭按钮失败: %v", err)
		}
		tt.Frame()
		if open.Get() || closed != 1 || inner != 0 || clicks != 0 {
			t.Fatalf("嵌套 Button 不应截走关闭: open=%v closed=%d inner=%d clicks=%d",
				open.Get(), closed, inner, clicks)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "图标内按钮"); ok {
			t.Fatal("关闭按钮内的装饰控件不应单独进入读屏树")
		}
	})

	t.Run("text-node-keeps-close-and-name", func(t *testing.T) {
		open := ui.NewSignal(true)
		var closed int
		tt := ui.NewTester(func() {
			Apply(Light())
			Popup(open, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("文本图标内容")
				})
			}, PopupShowCloseIcon(true),
				PopupOnClose(func() { closed++ }),
				PopupCloseIconContent(func() ui.Element {
					return ui.Text("×")
				}),
			)
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if !tt.HasText("×") {
			t.Fatalf("自定义文本节点应可见: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, loc().Close); !ok {
			t.Fatalf("文本关闭节点仍应保留 RoleButton + loc().Close 名: %+v", tt.AccessAll())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "×"); ok {
			t.Fatal("自定义文本不应成为独立可读按钮")
		}
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("点击文本关闭按钮失败: %v", err)
		}
		tt.Frame()
		if open.Get() || closed != 1 {
			t.Fatalf("文本关闭节点点击应关闭一次: open=%v closed=%d", open.Get(), closed)
		}
	})
}

// TestUIUXMobilePopupNewOptionsInheritedConsumers 验证现有 Popup 消费者在
// 新选项未传时行为不变：Dialog 按钮/关闭、ActionSheet 动作关闭、Picker 确认。
// 消费者本身不暴露 PopupOnClick/PopupCloseIconContent；继承的 Popup 默认路径
// （无 onClick、无自定义 closeIcon）保持旧画面/点击语义。
func TestUIUXMobilePopupNewOptionsInheritedConsumers(t *testing.T) {
	t.Run("dialog-actions", func(t *testing.T) {
		open := ui.NewSignal(true)
		ok, closed := 0, 0
		tt := ui.NewTester(func() {
			Apply(Light())
			Dialog(open, "继承弹窗",
				DialogContent("继承内容"),
				DialogOkText("确定"),
				DialogCancelText("取消"),
				DialogOnConfirm(func() { ok++ }),
				DialogOnClose(func() { closed++ }),
			)
		}, 390, 420)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if !tt.HasText("继承内容") {
			t.Fatalf("Dialog 应显示内容: %v", tt.Texts())
		}
		if err := tt.Click("确定"); err != nil {
			t.Fatalf("点击 Dialog 确定失败: %v", err)
		}
		tt.Frame()
		if open.Get() || ok != 1 {
			t.Fatalf("Dialog 确定应关闭并回调一次: open=%v ok=%d closed=%d", open.Get(), ok, closed)
		}
	})

	t.Run("actionsheet-action", func(t *testing.T) {
		open := ui.NewSignal(true)
		picked, closed := "", 0
		tt := ui.NewTester(func() {
			Apply(Light())
			ActionSheet(open, []ActionSheetAction{{Text: "动作", Key: func() { picked = "ok" }}},
				ActionSheetCloseOnAction(true),
				ActionSheetOnClose(func() { closed++ }))
		}, 390, 400)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if err := tt.Click("动作"); err != nil {
			t.Fatalf("点击 ActionSheet 动作失败: %v", err)
		}
		tt.Frame()
		if open.Get() || picked != "ok" || closed != 1 {
			t.Fatalf("ActionSheet 动作应关闭并回调: open=%v picked=%q closed=%d", open.Get(), picked, closed)
		}
	})

	t.Run("picker-confirm", func(t *testing.T) {
		val := ui.NewSignal(0)
		got := []int(nil)
		tt := ui.NewTester(func() {
			Apply(Light())
			Picker(val, []string{"甲", "乙"}, PickerTitle("选择"),
				PickerOnSelect(func(values []int) { got = values }))
		}, 390, 600)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if err := tt.Click("乙"); err != nil {
			t.Fatalf("点击 Picker 选项乙失败: %v", err)
		}
		if err := tt.Click(loc().ConfirmPicker); err != nil {
			t.Fatalf("点击 Picker 确定失败: %v", err)
		}
		tt.Frame()
		if len(got) != 1 || got[0] != 1 || val.Get() != 1 {
			t.Fatalf("Picker 确认应提交: got=%v val=%v", got, val.Get())
		}
	})
}
