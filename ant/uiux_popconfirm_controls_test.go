package ant_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

const uiuxPopconfirmControlsOther = "其他位置"

// uiuxPopconfirmControlsTT 构建 480×300 Light 的 Popconfirm 按钮属性/受控开合
// 测试界面：固定 OnConfirm/OnCancel/OnOpenChange 记录器与标题/按钮文案，extra
// 追加在基础选项之后；面板外另放一个「其他位置」按钮作为中性焦点。trigger 为
// 默认「删除记录」Button。
func uiuxPopconfirmControlsTT(t *testing.T, extra ...ant.PopconfirmOption) (*ui.Tester, *uiuxPopconfirmCallbackLog) {
	t.Helper()
	log := &uiuxPopconfirmCallbackLog{}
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
				return ant.Button(uiuxPopconfirmAnchor)
			}, opts...)
			ant.Button(uiuxPopconfirmControlsOther)
		})
	}, 480, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt, log
}

// uiuxPopconfirmControlsOpen 点击锚点并推进到气泡稳定显示（已显示时不重复点击）。
func uiuxPopconfirmControlsOpen(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if uiuxPopconfirmShown(tt) {
		return
	}
	if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("点击 Popconfirm 锚点失败: %v", err)
	}
	fbuxSettle(tt, 400*time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("点击锚点后 Popconfirm 应显示")
	}
}

// uiuxPopconfirmControlsFocusNeutral 把焦点放到面板外的「其他位置」按钮上，避免
// 键盘事件落到还保留焦点的锚点（按 Enter/Space 会切换气泡）。
func uiuxPopconfirmControlsFocusNeutral(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Focus(uiuxPopconfirmControlsOther); err != nil {
		t.Fatalf("聚焦面板外中性按钮失败: %v", err)
	}
	tt.Frame()
	if !tt.Focused(uiuxPopconfirmControlsOther) {
		t.Fatal("中性按钮应取得焦点")
	}
}

// TestUIUXPopconfirmControlsDefaultBaseline：不传按钮属性、传空列表或只传 nil，
// 以及 PopconfirmOpen(nil)，确认/取消按钮的画面、几何、角色、ARIA、可聚焦性与
// 回调顺序都与旧默认逐字节一致。
func TestUIUXPopconfirmControlsDefaultBaseline(t *testing.T) {
	base, baseLog := uiuxPopconfirmControlsTT(t)
	defer base.Close()
	uiuxPopconfirmControlsOpen(t, base)
	baseImg := uiuxPopconfirmPropsCopy(base)
	baseOK := uiuxPopconfirmPropsButton(t, base, uiuxPopconfirmOK)
	baseCancel := uiuxPopconfirmPropsButton(t, base, uiuxPopconfirmCancel)
	baseTitle, _ := base.Find(uiuxPopconfirmTitle)
	baseMsg, _ := base.Find(uiuxPopconfirmMessage)
	baseCount := uiuxPopconfirmPropsButtonCount(base)
	baseLog.expect(t, "open")

	checkEqual := func(t *testing.T, tt *ui.Tester, log *uiuxPopconfirmCallbackLog) {
		t.Helper()
		if !bytes.Equal(uiuxPopconfirmPropsCopy(tt), baseImg) {
			t.Error("打开后的整图应与不传新选项的默认逐字节一致")
		}
		title, _ := tt.Find(uiuxPopconfirmTitle)
		msg, _ := tt.Find(uiuxPopconfirmMessage)
		if !uiuxPopconfirmPropsRectNear(title, baseTitle, 0.01) ||
			!uiuxPopconfirmPropsRectNear(msg, baseMsg, 0.01) {
			t.Errorf("标题/正文几何变化：title=%+v msg=%+v", title, msg)
		}
		ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		cancel := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmCancel)
		if ok.Bounds != baseOK.Bounds || cancel.Bounds != baseCancel.Bounds {
			t.Errorf("按钮 bounds 变化：ok=%+v cancel=%+v", ok.Bounds, cancel.Bounds)
		}
		for _, info := range []ui.AccessInfo{ok, cancel} {
			if info.Role != ui.RoleButton || info.Disabled || !info.Focusable {
				t.Errorf("按钮语义变化: %+v", info)
			}
		}
		if got := uiuxPopconfirmPropsButtonCount(tt); got != baseCount {
			t.Errorf("按钮数=%d, want %d", got, baseCount)
		}
		log.expect(t, "open")
		tt.ClickAt(ok.Bounds.Center())
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Error("点击确认按钮后应关闭")
		}
		log.expect(t, "open", "confirm", "close")
		if log.confirmed != 1 || log.canceled != 0 {
			t.Errorf("confirmed=%d canceled=%d, want 1/0", log.confirmed, log.canceled)
		}
	}

	t.Run("emptyAndNilButtonPropsEqualLegacy", func(t *testing.T) {
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOkButtonProps(),
			ant.PopconfirmCancelButtonProps(),
			ant.PopconfirmOkButtonProps(nil),
			ant.PopconfirmCancelButtonProps(nil),
		)
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)
		checkEqual(t, tt, log)
	})

	t.Run("nilOpenMatchesLegacy", func(t *testing.T) {
		tt, log := uiuxPopconfirmControlsTT(t, ant.PopconfirmOpen(nil))
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)
		checkEqual(t, tt, log)
	})

	base.ClickAt(baseOK.Bounds.Center())
	base.Frame()
	if uiuxPopconfirmShown(base) {
		t.Error("默认确认后应关闭")
	}
	baseLog.expect(t, "open", "confirm", "close")
}

// TestUIUXPopconfirmControlsOkDisabled：确认按钮 Disabled(true)（叠加 props OnClick）
// 时，指针点击、Enter、Space 都不确认、不关闭、不触发 OnOpenChange(false)，props
// OnClick 也不执行；取消按钮与 Esc 关闭路径仍正常，Disabled 不扩展到取消按钮。
func TestUIUXPopconfirmControlsOkDisabled(t *testing.T) {
	propClicks := 0
	tt, log := uiuxPopconfirmControlsTT(t,
		ant.PopconfirmOkButtonProps(ant.Disabled(true), ant.OnClick(func() { propClicks++ })))
	defer tt.Close()
	uiuxPopconfirmControlsOpen(t, tt)

	ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
	if !ok.Disabled || ok.Focusable {
		t.Fatalf("Disabled(true) 确认按钮应为禁用且不可聚焦: %+v", ok)
	}
	if ok.Role != ui.RoleButton || ok.Name != uiuxPopconfirmOK || ok.Bounds.W <= 0 || ok.Bounds.H <= 0 {
		t.Fatalf("Disabled 确认按钮仍应为内部 Button 语义: %+v", ok)
	}
	if _, found := tt.AccessByRole(ui.RoleButton, uiuxPopconfirmCancel); !found {
		t.Fatal("确认按钮禁用不应隐藏或禁用取消按钮")
	}
	log.expect(t, "open")

	// 指针点击命中按钮中心：内部 Button 的禁用守卫拦截整个点击。
	tt.ClickAt(ok.Bounds.Center())
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("点击 Disabled 确认按钮不应关闭气泡")
	}
	log.expect(t, "open")
	if log.confirmed != 0 || log.canceled != 0 || propClicks != 0 {
		t.Fatalf("Disabled 确认按钮不应触发任何回调: confirmed=%d canceled=%d propClicks=%d",
			log.confirmed, log.canceled, propClicks)
	}

	// 禁用按钮不可聚焦：Enter/Space 不能到达它（焦点放在中性按钮上），且不得
	// 误触发锚点开合；气泡与回调都不变。
	uiuxPopconfirmControlsFocusNeutral(t, tt)
	if err := tt.Focus(uiuxPopconfirmOK); err == nil && tt.Focused(uiuxPopconfirmOK) {
		t.Fatal("Disabled 确认按钮不应取得焦点")
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.Key(0, key)
		tt.Frame()
	}
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("Disabled 确认按钮上的 Enter/Space 不应关闭气泡")
	}
	log.expect(t, "open")
	if log.confirmed != 0 || propClicks != 0 {
		t.Fatalf("Disabled 确认按钮键盘路径不应回调: confirmed=%d propClicks=%d", log.confirmed, propClicks)
	}

	// Esc 仍由 PopoverBase 关闭，只产生一次 close，不触发 confirm/cancel。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("Disabled 确认按钮不应影响 Esc 关闭")
	}
	log.expect(t, "open", "close")
	if log.confirmed != 0 || log.canceled != 0 || propClicks != 0 {
		t.Fatalf("Esc 关闭不应触发确认/取消: confirmed=%d canceled=%d propClicks=%d",
			log.confirmed, log.canceled, propClicks)
	}

	// 重新打开：取消按钮照常工作（Disabled 只作用于确认按钮）。
	uiuxPopconfirmControlsOpen(t, tt)
	if err := tt.Click(uiuxPopconfirmCancel); err != nil {
		t.Fatalf("Disabled 确认按钮在场时点击取消失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("取消按钮应仍关闭气泡")
	}
	log.expect(t, "open", "close", "open", "close", "cancel")
	if log.confirmed != 0 || log.canceled != 1 || propClicks != 0 {
		t.Fatalf("取消路径计数 confirmed=%d canceled=%d propClicks=%d, want 0/1/0",
			log.confirmed, log.canceled, propClicks)
	}
}

// TestUIUXPopconfirmControlsOkLoading：确认按钮静态 Loading(true) 与动态
// ButtonLoadingSignal（含与静态 Loading 同传时信号优先）在 loading 期间拦截指针、
// Enter、Space；Loading 仍可聚焦（同 Button）；信号转 false 后确认恢复，重新打开
// 后再变 true 仍拦截。
func TestUIUXPopconfirmControlsOkLoading(t *testing.T) {
	t.Run("staticLoadingBlocksClickEnterSpace", func(t *testing.T) {
		propClicks := 0
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOkButtonProps(ant.Loading(true), ant.OnClick(func() { propClicks++ })))
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)

		ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		if ok.Disabled || !ok.Focusable {
			t.Fatalf("Loading 确认按钮应仍可聚焦且不读作 Disabled（同 Button）: %+v", ok)
		}
		if !tt.HasText(uiuxPopconfirmOK) {
			t.Error("Loading 确认按钮仍应显示文字")
		}

		tt.ClickAt(ok.Bounds.Center())
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("点击 Loading 确认按钮不应关闭气泡")
		}
		log.expect(t, "open")
		if log.confirmed != 0 || propClicks != 0 {
			t.Fatalf("Loading 点击不应回调: confirmed=%d propClicks=%d", log.confirmed, propClicks)
		}

		if err := tt.Focus(uiuxPopconfirmOK); err != nil {
			t.Fatalf("Loading 确认按钮应可聚焦: %v", err)
		}
		tt.Frame()
		if !tt.Focused(uiuxPopconfirmOK) {
			t.Fatal("Loading 确认按钮应取得焦点")
		}
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			tt.Key(0, key)
			tt.Frame()
			if !uiuxPopconfirmShown(tt) {
				t.Fatalf("Loading 确认按钮上的 %v 不应关闭气泡", key)
			}
		}
		log.expect(t, "open")
		if log.confirmed != 0 || propClicks != 0 {
			t.Fatalf("Loading 键盘路径不应回调: confirmed=%d propClicks=%d", log.confirmed, propClicks)
		}

		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Loading 确认按钮不应影响 Esc 关闭")
		}
		log.expect(t, "open", "close")
		if log.confirmed != 0 || propClicks != 0 {
			t.Fatalf("Esc 不应触发确认: confirmed=%d propClicks=%d", log.confirmed, propClicks)
		}
	})

	t.Run("loadingSignalDynamicBlocksAndRecovers", func(t *testing.T) {
		loading := ui.NewSignal(true)
		propClicks := 0
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOkButtonProps(
				ant.ButtonLoadingSignal(loading),
				ant.OnClick(func() { propClicks++ }),
			))
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)

		blocked := func(t *testing.T, phase string) {
			t.Helper()
			ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
			if ok.Disabled || !ok.Focusable {
				t.Fatalf("%s: 动态 loading 确认按钮应可聚焦且非 Disabled: %+v", phase, ok)
			}
			tt.ClickAt(ok.Bounds.Center())
			tt.Frame()
			if !uiuxPopconfirmShown(tt) {
				t.Fatalf("%s: 点击动态 loading 确认按钮不应关闭", phase)
			}
			if err := tt.Focus(uiuxPopconfirmOK); err != nil {
				t.Fatalf("%s: 动态 loading 确认按钮应可聚焦: %v", phase, err)
			}
			tt.Frame()
			for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
				tt.Key(0, key)
				tt.Frame()
				if !uiuxPopconfirmShown(tt) {
					t.Fatalf("%s: 动态 loading 确认按钮上的 %v 不应关闭", phase, key)
				}
			}
		}

		blocked(t, "初值 true")
		log.expect(t, "open")
		if log.confirmed != 0 || propClicks != 0 {
			t.Fatalf("初值 true 不应回调: confirmed=%d propClicks=%d", log.confirmed, propClicks)
		}

		// 动态转 false：按钮恢复可确认（并等待 loading 收起动画完成）。
		loading.Set(false)
		fbuxSettle(tt, 400*time.Millisecond)
		uiuxPopconfirmControlsOpen(t, tt)
		ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		tt.ClickAt(ok.Bounds.Center())
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("loading 信号转 false 后点击确认应关闭")
		}
		log.expect(t, "open", "confirm", "close")
		if log.confirmed != 1 || propClicks != 1 {
			t.Fatalf("恢复后确认计数 confirmed=%d propClicks=%d, want 1/1", log.confirmed, propClicks)
		}

		// 重新打开后把信号切回 true：再次拦截，不确认、不关闭。
		uiuxPopconfirmControlsOpen(t, tt)
		loading.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		blocked(t, "重新打开后 true")
		log.expect(t, "open", "confirm", "close", "open")
		if log.confirmed != 1 || propClicks != 1 {
			t.Fatalf("重新 loading 时不应回调: confirmed=%d propClicks=%d", log.confirmed, propClicks)
		}

		// 再转 false：恢复并可确认关闭。
		loading.Set(false)
		fbuxSettle(tt, 400*time.Millisecond)
		ok = uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		tt.ClickAt(ok.Bounds.Center())
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("信号再次转 false 后点击确认应关闭")
		}
		log.expect(t, "open", "confirm", "close", "open", "confirm", "close")
		if log.confirmed != 2 || propClicks != 2 {
			t.Fatalf("第二次恢复后 confirmed=%d propClicks=%d, want 2/2", log.confirmed, propClicks)
		}
	})

	t.Run("signalOverridesStaticLoadingLikeButton", func(t *testing.T) {
		loading := ui.NewSignal(false)
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOkButtonProps(ant.Loading(true), ant.ButtonLoadingSignal(loading)))
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)

		// 同 Button：传了 ButtonLoadingSignal 后以信号为准，忽略静态 Loading(true)。
		if err := tt.Focus(uiuxPopconfirmOK); err != nil {
			t.Fatalf("聚焦确认按钮失败: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("ButtonLoadingSignal(false) 应覆盖静态 Loading(true)，Enter 应确认并关闭")
		}
		log.expect(t, "open", "confirm", "close")
		if log.confirmed != 1 {
			t.Errorf("confirmed=%d, want 1", log.confirmed)
		}
	})
}

// TestUIUXPopconfirmControlsCancelDisabled：取消按钮 Disabled(true) 时，指针、
// Enter、Space 不取消、不关闭、不触发 OnOpenChange(false)，props OnClick 不执行；
// Esc、外部点击、确认按钮等其它路径照旧。
func TestUIUXPopconfirmControlsCancelDisabled(t *testing.T) {
	propClicks := 0
	tt, log := uiuxPopconfirmControlsTT(t,
		ant.PopconfirmCancelButtonProps(ant.Disabled(true), ant.OnClick(func() { propClicks++ })))
	defer tt.Close()
	uiuxPopconfirmControlsOpen(t, tt)

	cancel := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmCancel)
	if !cancel.Disabled || cancel.Focusable {
		t.Fatalf("Disabled(true) 取消按钮应为禁用且不可聚焦: %+v", cancel)
	}
	if cancel.Role != ui.RoleButton || cancel.Name != uiuxPopconfirmCancel ||
		cancel.Bounds.W <= 0 || cancel.Bounds.H <= 0 {
		t.Fatalf("Disabled 取消按钮仍应为内部 Button 语义: %+v", cancel)
	}
	log.expect(t, "open")

	tt.ClickAt(cancel.Bounds.Center())
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("点击 Disabled 取消按钮不应关闭气泡")
	}
	log.expect(t, "open")
	if log.canceled != 0 || log.confirmed != 0 || propClicks != 0 {
		t.Fatalf("Disabled 取消按钮不应回调: canceled=%d confirmed=%d propClicks=%d",
			log.canceled, log.confirmed, propClicks)
	}

	uiuxPopconfirmControlsFocusNeutral(t, tt)
	if err := tt.Focus(uiuxPopconfirmCancel); err == nil && tt.Focused(uiuxPopconfirmCancel) {
		t.Fatal("Disabled 取消按钮不应取得焦点")
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.Key(0, key)
		tt.Frame()
	}
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("Disabled 取消按钮上的 Enter/Space 不应关闭气泡")
	}
	log.expect(t, "open")
	if log.canceled != 0 || propClicks != 0 {
		t.Fatalf("Disabled 取消按钮键盘路径不应回调: canceled=%d propClicks=%d", log.canceled, propClicks)
	}

	// Esc 仍关闭。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("Disabled 取消按钮不应影响 Esc 关闭")
	}
	log.expect(t, "open", "close")

	// 重新打开后点击外部仍关闭。
	uiuxPopconfirmControlsOpen(t, tt)
	tt.ClickAt(ui.Point{X: 8, Y: 8})
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("Disabled 取消按钮不应影响外部点击关闭")
	}
	log.expect(t, "open", "close", "open", "close")

	// 确认按钮不受影响，仍可确认并关闭。
	uiuxPopconfirmControlsOpen(t, tt)
	if err := tt.Click(uiuxPopconfirmOK); err != nil {
		t.Fatalf("Disabled 取消按钮在场时点击确认失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("确认按钮应仍关闭气泡")
	}
	log.expect(t, "open", "close", "open", "close", "open", "confirm", "close")
	if log.confirmed != 1 || log.canceled != 0 || propClicks != 0 {
		t.Fatalf("确认路径计数 confirmed=%d canceled=%d propClicks=%d, want 1/0/0",
			log.confirmed, log.canceled, propClicks)
	}
}

// TestUIUXPopconfirmControlsCancelLoading：取消按钮静态 Loading(true) 与动态
// ButtonLoadingSignal 期间拦截指针/Enter/Space；Esc 照常关闭；信号恢复后取消
// 仍先关闭（OnOpenChange(false) → OnCancel）再调用 props OnClick。
func TestUIUXPopconfirmControlsCancelLoading(t *testing.T) {
	t.Run("staticLoadingBlocksClickEnterSpace", func(t *testing.T) {
		propClicks := 0
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmCancelButtonProps(ant.Loading(true), ant.OnClick(func() { propClicks++ })))
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)

		cancel := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmCancel)
		if cancel.Disabled || !cancel.Focusable {
			t.Fatalf("Loading 取消按钮应仍可聚焦且非 Disabled: %+v", cancel)
		}

		tt.ClickAt(cancel.Bounds.Center())
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("点击 Loading 取消按钮不应关闭气泡")
		}
		if err := tt.Focus(uiuxPopconfirmCancel); err != nil {
			t.Fatalf("Loading 取消按钮应可聚焦: %v", err)
		}
		tt.Frame()
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			tt.Key(0, key)
			tt.Frame()
			if !uiuxPopconfirmShown(tt) {
				t.Fatalf("Loading 取消按钮上的 %v 不应关闭", key)
			}
		}
		log.expect(t, "open")
		if log.canceled != 0 || log.confirmed != 0 || propClicks != 0 {
			t.Fatalf("Loading 取消按钮不应回调: canceled=%d confirmed=%d propClicks=%d",
				log.canceled, log.confirmed, propClicks)
		}

		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Loading 取消按钮不应影响 Esc 关闭")
		}
		log.expect(t, "open", "close")

		// 重新打开后确认仍可用。
		uiuxPopconfirmControlsOpen(t, tt)
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("Loading 取消按钮存在时确认失败: %v", err)
		}
		tt.Frame()
		log.expect(t, "open", "close", "open", "confirm", "close")
		if log.confirmed != 1 || log.canceled != 0 || propClicks != 0 {
			t.Fatalf("确认路径计数 confirmed=%d canceled=%d propClicks=%d", log.confirmed, log.canceled, propClicks)
		}
	})

	t.Run("loadingSignalDynamicBlocksAndRecovers", func(t *testing.T) {
		loading := ui.NewSignal(true)
		propClicks := 0
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmCancelButtonProps(
				ant.ButtonLoadingSignal(loading),
				ant.OnClick(func() { propClicks++ }),
			))
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)

		cancel := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmCancel)
		tt.ClickAt(cancel.Bounds.Center())
		tt.Frame()
		if err := tt.Focus(uiuxPopconfirmCancel); err != nil {
			t.Fatalf("动态 loading 取消按钮应可聚焦: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("动态 loading 取消按钮上的点击/Enter 不应关闭")
		}
		log.expect(t, "open")
		if log.canceled != 0 || propClicks != 0 {
			t.Fatalf("动态 loading 取消按钮不应回调: canceled=%d propClicks=%d", log.canceled, propClicks)
		}

		loading.Set(false)
		fbuxSettle(tt, 400*time.Millisecond)
		if err := tt.Click(uiuxPopconfirmCancel); err != nil {
			t.Fatalf("信号转 false 后点击取消失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("loading 转 false 后点击取消应关闭")
		}
		log.expect(t, "open", "close", "cancel")
		if log.canceled != 1 || propClicks != 1 {
			t.Fatalf("恢复后取消计数 canceled=%d propClicks=%d, want 1/1", log.canceled, propClicks)
		}

		// 重新打开后设为 true：再次拦截；Esc 仍可关闭。
		uiuxPopconfirmControlsOpen(t, tt)
		loading.Set(true)
		fbuxSettle(tt, 300*time.Millisecond)
		cancel = uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmCancel)
		tt.ClickAt(cancel.Bounds.Center())
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("重新 loading 后点击取消不应关闭")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("重新 loading 后 Esc 应仍关闭")
		}
		log.expect(t, "open", "close", "cancel", "open", "close")
		if log.canceled != 1 || propClicks != 1 {
			t.Fatalf("重新 loading 后不应新增回调: canceled=%d propClicks=%d", log.canceled, propClicks)
		}
	})
}

// TestUIUXPopconfirmControlsClickComposition：Button props 的 OnClick 与内部逻辑
// 合并：确认先 OnConfirm → 关闭/OnOpenChange(false) → props OnClick；取消先关闭/
// OnOpenChange(false) → OnCancel → props OnClick；没有内部回调时仍会关闭并执行
// props OnClick；多次调用列表追加（同字段后写胜出）。
func TestUIUXPopconfirmControlsClickComposition(t *testing.T) {
	t.Run("okAndCancelPropOnClickRunAfterInternal", func(t *testing.T) {
		var log *uiuxPopconfirmCallbackLog
		okProp, cancelProp := 0, 0
		tt, gotLog := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOkButtonProps(ant.OnClick(func() {
				okProp++
				log.add("ok-prop-click")
			})),
			ant.PopconfirmCancelButtonProps(ant.OnClick(func() {
				cancelProp++
				log.add("cancel-prop-click")
			})),
		)
		log = gotLog
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("确认按钮应仍关闭气泡")
		}
		log.expect(t, "open", "confirm", "close", "ok-prop-click")
		if log.confirmed != 1 || okProp != 1 || log.canceled != 0 || cancelProp != 0 {
			t.Fatalf("确认路径计数 confirmed=%d okProp=%d canceled=%d cancelProp=%d",
				log.confirmed, okProp, log.canceled, cancelProp)
		}

		uiuxPopconfirmControlsOpen(t, tt)
		if err := tt.Click(uiuxPopconfirmCancel); err != nil {
			t.Fatalf("点击取消失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("取消按钮应仍关闭气泡")
		}
		log.expect(t,
			"open", "confirm", "close", "ok-prop-click",
			"open", "close", "cancel", "cancel-prop-click",
		)
		if log.confirmed != 1 || okProp != 1 || log.canceled != 1 || cancelProp != 1 {
			t.Fatalf("取消路径计数 confirmed=%d okProp=%d canceled=%d cancelProp=%d",
				log.confirmed, okProp, log.canceled, cancelProp)
		}
	})

	t.Run("withoutInternalCallbacksStillClosesAndRunsPropClick", func(t *testing.T) {
		sig := ui.NewSignal(false)
		okProp, cancelProp := 0, 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
					return ant.Button(uiuxPopconfirmAnchor)
				},
					ant.PopconfirmTitle(uiuxPopconfirmTitle),
					ant.PopconfirmOkText(uiuxPopconfirmOK),
					ant.PopconfirmCancelText(uiuxPopconfirmCancel),
					ant.PopconfirmOpen(sig),
					ant.PopconfirmOkButtonProps(ant.OnClick(func() { okProp++ })),
					ant.PopconfirmCancelButtonProps(ant.OnClick(func() { cancelProp++ })),
				)
			})
		}, 480, 300)
		tt.SetLocale("zh-Hans")
		defer tt.Close()
		tt.Frame()
		tt.Frame()

		uiuxPopconfirmControlsOpen(t, tt)
		if !sig.Peek() {
			t.Fatal("点击锚点应把受控信号写为 true")
		}
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatal("没有 OnConfirm 时确认按钮仍应关闭并写回 false")
		}
		if okProp != 1 || cancelProp != 0 {
			t.Fatalf("okProp=%d cancelProp=%d, want 1/0", okProp, cancelProp)
		}

		uiuxPopconfirmControlsOpen(t, tt)
		if err := tt.Click(uiuxPopconfirmCancel); err != nil {
			t.Fatalf("点击取消失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatal("没有 OnCancel 时取消按钮仍应关闭并写回 false")
		}
		if okProp != 1 || cancelProp != 1 {
			t.Fatalf("okProp=%d cancelProp=%d, want 1/1", okProp, cancelProp)
		}
	})

	t.Run("multiplePropsCallsAppendInOrder", func(t *testing.T) {
		first, second := 0, 0
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOkButtonProps(ant.OnClick(func() { first++ })),
			ant.PopconfirmOkButtonProps(ant.OnClick(func() { second++ }), ant.AriaLabel("叠加确认")),
		)
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)
		if _, ok := tt.AccessByRole(ui.RoleButton, "叠加确认"); !ok {
			t.Fatal("多次 PopconfirmOkButtonProps 应追加并共同生效（AriaLabel 丢失）")
		}
		if err := tt.Click("叠加确认"); err != nil {
			t.Fatalf("用叠加后的朗读名点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("叠加 props 后确认应仍关闭")
		}
		log.expect(t, "open", "confirm", "close")
		if first != 0 || second != 1 {
			t.Errorf("同字段后写胜出：first=%d second=%d, want 0/1", first, second)
		}
	})
}

// TestUIUXPopconfirmControlsSizeAndAria：Size 覆盖默认 Small 时按钮高度/几何与
// 同尺寸内部 Button 一致，且只改对应按钮；AriaLabel 只改对应按钮的朗读名，不
// 改变旧画面与点击/确认/取消逻辑。
func TestUIUXPopconfirmControlsSizeAndAria(t *testing.T) {
	defaultTT, _ := uiuxPopconfirmControlsTT(t)
	defer defaultTT.Close()
	uiuxPopconfirmControlsOpen(t, defaultTT)
	defaultOk := uiuxPopconfirmPropsButton(t, defaultTT, uiuxPopconfirmOK)
	defaultCancel := uiuxPopconfirmPropsButton(t, defaultTT, uiuxPopconfirmCancel)
	defaultImg := uiuxPopconfirmPropsCopy(defaultTT)

	refTT := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Gap(8)).Children(func() {
			ant.Button("大号参照", ant.Size(ant.Large), ant.AriaLabel("大号参照"))
			ant.Button("小号参照", ant.Size(ant.Small), ant.AriaLabel("小号参照"))
		})
	}, 480, 120)
	refTT.SetLocale("zh-Hans")
	defer refTT.Close()
	refTT.Frame()
	refTT.Frame()
	refLarge, ok := refTT.AccessByRole(ui.RoleButton, "大号参照")
	if !ok {
		t.Fatal("未找到大号参照按钮")
	}
	refSmall, ok := refTT.AccessByRole(ui.RoleButton, "小号参照")
	if !ok {
		t.Fatal("未找到小号参照按钮")
	}
	if refLarge.Bounds.H <= refSmall.Bounds.H {
		t.Fatalf("参照按钮尺寸异常：large=%+v small=%+v", refLarge.Bounds, refSmall.Bounds)
	}
	if fbuxAbs(defaultOk.Bounds.H-refSmall.Bounds.H) > 0.01 ||
		fbuxAbs(defaultCancel.Bounds.H-refSmall.Bounds.H) > 0.01 {
		t.Errorf("默认 Popconfirm 按钮高度应等于内部 Small Button：ok=%.2f cancel=%.2f small=%.2f",
			defaultOk.Bounds.H, defaultCancel.Bounds.H, refSmall.Bounds.H)
	}

	t.Run("okSizeOverridesOnlyOkButton", func(t *testing.T) {
		tt, log := uiuxPopconfirmControlsTT(t, ant.PopconfirmOkButtonProps(ant.Size(ant.Large)))
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)
		okInfo := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		cancelInfo := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmCancel)
		if fbuxAbs(okInfo.Bounds.H-refLarge.Bounds.H) > 0.01 {
			t.Errorf("Size(Large) 确认按钮高度=%.2f，应等于内部 Large Button %.2f",
				okInfo.Bounds.H, refLarge.Bounds.H)
		}
		if okInfo.Bounds.H <= defaultOk.Bounds.H || okInfo.Bounds.W <= defaultOk.Bounds.W {
			t.Errorf("Size(Large) 确认按钮应大于默认 Small：%+v vs %+v", okInfo.Bounds, defaultOk.Bounds)
		}
		if fbuxAbs(cancelInfo.Bounds.H-defaultCancel.Bounds.H) > 0.01 ||
			fbuxAbs(cancelInfo.Bounds.W-defaultCancel.Bounds.W) > 0.01 {
			t.Errorf("只改确认按钮 Size 不应改取消按钮几何：%+v vs %+v", cancelInfo.Bounds, defaultCancel.Bounds)
		}
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("大号确认按钮点击失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("大号确认按钮应仍可确认关闭")
		}
		log.expect(t, "open", "confirm", "close")
	})

	t.Run("cancelSizeOverridesOnlyCancelButton", func(t *testing.T) {
		tt, log := uiuxPopconfirmControlsTT(t, ant.PopconfirmCancelButtonProps(ant.Size(ant.Large)))
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)
		okInfo := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		cancelInfo := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmCancel)
		if fbuxAbs(cancelInfo.Bounds.H-refLarge.Bounds.H) > 0.01 {
			t.Errorf("Size(Large) 取消按钮高度=%.2f，应等于内部 Large Button %.2f",
				cancelInfo.Bounds.H, refLarge.Bounds.H)
		}
		if cancelInfo.Bounds.H <= defaultCancel.Bounds.H {
			t.Errorf("Size(Large) 取消按钮应大于默认：%+v vs %+v", cancelInfo.Bounds, defaultCancel.Bounds)
		}
		if okInfo.Bounds.H != defaultOk.Bounds.H || okInfo.Bounds.W != defaultOk.Bounds.W ||
			okInfo.Bounds.Y != defaultOk.Bounds.Y {
			t.Errorf("只改取消按钮 Size 不应改确认按钮尺寸/高度：%+v vs %+v", okInfo.Bounds, defaultOk.Bounds)
		}
		if err := tt.Click(uiuxPopconfirmCancel); err != nil {
			t.Fatalf("大号取消按钮点击失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("大号取消按钮应仍可取消关闭")
		}
		log.expect(t, "open", "close", "cancel")
	})

	t.Run("ariaLabelRenamesOnlyItsButtonWithoutChangingPixels", func(t *testing.T) {
		const okName, cancelName = "确认删除按钮", "取消删除按钮"
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOkButtonProps(ant.AriaLabel(okName), ant.Size(ant.Small)),
			ant.PopconfirmCancelButtonProps(ant.AriaLabel(cancelName)),
		)
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)

		okInfo, ok := tt.AccessByRole(ui.RoleButton, okName)
		if !ok {
			t.Fatalf("未找到 AriaLabel 为 %q 的确认按钮（access=%v）", okName, tt.AccessAll())
		}
		cancelInfo, ok := tt.AccessByRole(ui.RoleButton, cancelName)
		if !ok {
			t.Fatalf("未找到 AriaLabel 为 %q 的取消按钮（access=%v）", cancelName, tt.AccessAll())
		}
		if okInfo.Role != ui.RoleButton || cancelInfo.Role != ui.RoleButton ||
			okInfo.Disabled || cancelInfo.Disabled || !okInfo.Focusable || !cancelInfo.Focusable {
			t.Fatalf("AriaLabel 按钮语义异常: ok=%+v cancel=%+v", okInfo, cancelInfo)
		}
		if okInfo.Bounds != defaultOk.Bounds || cancelInfo.Bounds != defaultCancel.Bounds {
			t.Errorf("AriaLabel 不应改几何：ok=%+v cancel=%+v", okInfo.Bounds, cancelInfo.Bounds)
		}
		// 只改朗读名，不改视觉。
		if got := uiuxPopconfirmPropsCopy(tt); !bytes.Equal(got, defaultImg) {
			t.Error("AriaLabel 不应改变打开后的整图（视觉应仍与默认逐字节一致）")
		}
		if !tt.HasText(uiuxPopconfirmOK) || !tt.HasText(uiuxPopconfirmCancel) {
			t.Error("AriaLabel 后可见按钮文字仍应保留")
		}
		log.expect(t, "open")

		if err := tt.Click(okName); err != nil {
			t.Fatalf("用 AriaLabel 点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("AriaLabel 确认按钮应仍触发内部确认关闭")
		}
		log.expect(t, "open", "confirm", "close")

		uiuxPopconfirmControlsOpen(t, tt)
		if err := tt.Click(cancelName); err != nil {
			t.Fatalf("用 AriaLabel 点击取消失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("AriaLabel 取消按钮应仍触发内部取消关闭")
		}
		log.expect(t, "open", "confirm", "close", "open", "close", "cancel")
		if log.confirmed != 1 || log.canceled != 1 {
			t.Errorf("AriaLabel 路径 confirmed=%d canceled=%d, want 1/1", log.confirmed, log.canceled)
		}
	})

	t.Run("otherPureButtonPropsUseInternalButton", func(t *testing.T) {
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOkButtonProps(ant.ButtonText(), ant.ButtonIcon(ant.Search)),
		)
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)
		info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		if info.Disabled || !info.Focusable || info.Role != ui.RoleButton {
			t.Fatalf("ButtonText/ButtonIcon 应沿用内部 Button 语义: %+v", info)
		}
		img := tt.Image()
		// 文字按钮：无描边/无实底，内部应为容器底色（同 ButtonText）。
		interior := img.RGBAAt(int(info.Bounds.X+4), int(info.Bounds.Y+info.Bounds.H/2))
		if !fbuxNearRGB(interior.R, interior.G, interior.B, ant.Light().BgContainer, 6) {
			t.Errorf("ButtonText 确认按钮内部应透明/容器底，采样=(%d,%d,%d)", interior.R, interior.G, interior.B)
		}
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("ButtonText 确认按钮点击失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("ButtonText/ButtonIcon 确认按钮应仍触发内部确认关闭")
		}
		log.expect(t, "open", "confirm", "close")
	})
}

// TestUIUXPopconfirmControlsOrthogonal：按钮 props 与既有 PopconfirmOkType /
// Danger / OkText / CancelText / ShowCancel / ShowIcon 正交；Popconfirm 选项顺序
// 无关；未传 props 时既有组合逐字节不变；okButtonProps 可覆盖 okType 的变体（同
// 上游展开顺序）；ShowCancel(false) 时 cancelButtonProps 被忽略。
func TestUIUXPopconfirmControlsOrthogonal(t *testing.T) {
	t.Run("orderIndependentWithExistingOptions", func(t *testing.T) {
		shared := []ant.PopconfirmOption{
			ant.PopconfirmDanger(),
			ant.PopconfirmOkType(ant.VariantOutlined),
			ant.PopconfirmOkText("删除"),
			ant.PopconfirmCancelText("算了"),
			ant.PopconfirmShowCancel(true),
			ant.PopconfirmShowIcon(true),
			ant.PopconfirmOkButtonProps(ant.Size(ant.Small), ant.Disabled(false)),
			ant.PopconfirmCancelButtonProps(ant.Size(ant.Small)),
		}
		rev := make([]ant.PopconfirmOption, len(shared))
		for i := range shared {
			rev[i] = shared[len(shared)-1-i]
		}
		// 不带按钮 props 的同文案基准：中性 props 不应改变既有组合画面。
		refTT, _ := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmDanger(),
			ant.PopconfirmOkType(ant.VariantOutlined),
			ant.PopconfirmOkText("删除"),
			ant.PopconfirmCancelText("算了"),
			ant.PopconfirmShowCancel(true),
			ant.PopconfirmShowIcon(true),
		)
		defer refTT.Close()
		uiuxPopconfirmControlsOpen(t, refTT)
		refDangerImg := uiuxPopconfirmPropsCopy(refTT)

		ttA, logA := uiuxPopconfirmControlsTT(t, shared...)
		defer ttA.Close()
		uiuxPopconfirmControlsOpen(t, ttA)
		ttB, _ := uiuxPopconfirmControlsTT(t, rev...)
		defer ttB.Close()
		uiuxPopconfirmControlsOpen(t, ttB)

		imgA := uiuxPopconfirmPropsCopy(ttA)
		if !bytes.Equal(imgA, refDangerImg) {
			t.Error("中性按钮 props（Size(Small)/Disabled(false)）不应改变 Danger+Outlined 既有画面")
		}
		if !bytes.Equal(imgA, uiuxPopconfirmPropsCopy(ttB)) {
			t.Error("Popconfirm 选项顺序（含按钮 props）不应改变画面")
		}
		okInfo := uiuxPopconfirmPropsButton(t, ttA, "删除")
		cancelInfo := uiuxPopconfirmPropsButton(t, ttA, "算了")
		if okInfo.Disabled || cancelInfo.Disabled || !okInfo.Focusable || !cancelInfo.Focusable {
			t.Fatalf("正交组合按钮语义异常: ok=%+v cancel=%+v", okInfo, cancelInfo)
		}
		if okInfo.Role != ui.RoleButton || cancelInfo.Role != ui.RoleButton {
			t.Fatalf("正交组合应仍为内部 Button: ok=%+v cancel=%+v", okInfo, cancelInfo)
		}
		logA.expect(t, "open")
		if err := ttA.Click("删除"); err != nil {
			t.Fatalf("OkText 确认点击失败: %v", err)
		}
		ttA.Frame()
		if uiuxPopconfirmShown(ttA) {
			t.Fatal("正交组合确认应关闭")
		}
		logA.expect(t, "open", "confirm", "close")

		uiuxPopconfirmControlsOpen(t, ttA)
		if err := ttA.Click("算了"); err != nil {
			t.Fatalf("CancelText 取消点击失败: %v", err)
		}
		ttA.Frame()
		if uiuxPopconfirmShown(ttA) {
			t.Fatal("正交组合取消应关闭")
		}
		logA.expect(t, "open", "confirm", "close", "open", "close", "cancel")
		if logA.confirmed != 1 || logA.canceled != 1 {
			t.Errorf("正交组合计数 confirmed=%d canceled=%d, want 1/1", logA.confirmed, logA.canceled)
		}
	})

	t.Run("okButtonPropsCanOverrideOkTypeVariant", func(t *testing.T) {
		base, _ := uiuxPopconfirmControlsTT(t)
		defer base.Close()
		uiuxPopconfirmControlsOpen(t, base)
		baseImg := uiuxPopconfirmPropsCopy(base)
		ok := uiuxPopconfirmPropsButton(t, base, uiuxPopconfirmOK)
		wantPrimary := base.Image().RGBAAt(int(ok.Bounds.X+4), int(ok.Bounds.Y+ok.Bounds.H/2))

		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOkType(ant.VariantText),
			ant.PopconfirmOkButtonProps(ant.Primary()),
		)
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)
		img := tt.Image()
		info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		got := img.RGBAAt(int(info.Bounds.X+4), int(info.Bounds.Y+info.Bounds.H/2))
		if !fbuxNearRGB(got.R, got.G, got.B, ant.Light().Primary, 12) {
			t.Errorf("okButtonProps.Primary 应覆盖 OkType(VariantText) 为实底主色，采样=(%d,%d,%d)", got.R, got.G, got.B)
		}
		if fbuxAbs(float32(wantPrimary.R)-float32(got.R)) > 12 ||
			fbuxAbs(float32(wantPrimary.G)-float32(got.G)) > 12 ||
			fbuxAbs(float32(wantPrimary.B)-float32(got.B)) > 12 {
			t.Errorf("okButtonProps.Primary 应与默认 Primary 外观一致：got=%+v want=%+v", got, wantPrimary)
		}
		if !bytes.Equal(uiuxPopconfirmPropsCopy(tt), baseImg) {
			t.Error("OkType(VariantText)+okButtonProps(Primary) 应与默认主色画面一致")
		}
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("覆盖变体后的确认点击失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("覆盖变体后的确认应关闭")
		}
		log.expect(t, "open", "confirm", "close")
	})

	t.Run("showCancelFalseIgnoresCancelProps", func(t *testing.T) {
		propClicks := 0
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmShowCancel(false),
			ant.PopconfirmCancelButtonProps(ant.Disabled(true), ant.OnClick(func() { propClicks++ })),
		)
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)
		if tt.HasText(uiuxPopconfirmCancel) {
			t.Error("ShowCancel(false) 不应渲染取消按钮")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, uiuxPopconfirmCancel); ok {
			t.Error("ShowCancel(false) 不应存在取消按钮角色")
		}
		if got := uiuxPopconfirmPropsButtonCount(tt); got != 3 {
			t.Errorf("ShowCancel(false) 按钮数=%d, want 3（锚点 + 其他位置 + 确认）", got)
		}
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("ShowCancel(false) 点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("ShowCancel(false) 确认应关闭")
		}
		log.expect(t, "open", "confirm", "close")
		if log.confirmed != 1 || log.canceled != 0 || propClicks != 0 {
			t.Errorf("ShowCancel(false)+cancelButtonProps 计数 confirmed=%d canceled=%d propClicks=%d",
				log.confirmed, log.canceled, propClicks)
		}
	})

	t.Run("buttonPropsKeepDangerAndEdgesWithOkText", func(t *testing.T) {
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOkText("永久删除"),
			ant.PopconfirmCancelText("先留着"),
			ant.PopconfirmDanger(),
			ant.PopconfirmOkButtonProps(ant.AriaLabel("确认永久删除"), ant.Size(ant.Small)),
			ant.PopconfirmCancelButtonProps(ant.AriaLabel("先不删除")),
		)
		defer tt.Close()
		uiuxPopconfirmControlsOpen(t, tt)
		okInfo, ok := tt.AccessByRole(ui.RoleButton, "确认永久删除")
		if !ok {
			t.Fatalf("未找到 AriaLabel 确认按钮（access=%v）", tt.AccessAll())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "先不删除"); !ok {
			t.Fatal("未找到 AriaLabel 取消按钮")
		}
		img := tt.Image()
		if n := uiuxPopconfirmPropsColorCount(img, okInfo.Bounds, ant.Light().Error, 12); n == 0 {
			t.Error("PopconfirmDanger + 按钮 AriaLabel/Size 仍应绘制危险红")
		}
		if err := tt.Click("确认永久删除"); err != nil {
			t.Fatalf("危险确认按钮点击失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("危险确认按钮应关闭")
		}
		log.expect(t, "open", "confirm", "close")
	})
}

// TestUIUXPopconfirmControlsOpenInitialTrue：PopconfirmOpen 信号初值 true 时，
// 不点击也直接显示气泡，几何与点击打开一致；初值不触发 OnOpenChange；按钮交互
// 正常并写回信号；外部 Set/锚点点击往返各只回调一次。
func TestUIUXPopconfirmControlsOpenInitialTrue(t *testing.T) {
	closedBase, _ := uiuxPopconfirmControlsTT(t)
	defer closedBase.Close()
	closedAnchor := uiuxPopconfirmPropsButton(t, closedBase, uiuxPopconfirmAnchor)

	baseOpen, _ := uiuxPopconfirmControlsTT(t)
	defer baseOpen.Close()
	uiuxPopconfirmControlsOpen(t, baseOpen)
	baseTitle, _ := baseOpen.Find(uiuxPopconfirmTitle)
	baseMsg, _ := baseOpen.Find(uiuxPopconfirmMessage)
	baseOK := uiuxPopconfirmPropsButton(t, baseOpen, uiuxPopconfirmOK)
	baseCancel := uiuxPopconfirmPropsButton(t, baseOpen, uiuxPopconfirmCancel)

	sig := ui.NewSignal(true)
	tt, log := uiuxPopconfirmControlsTT(t, ant.PopconfirmOpen(sig))
	defer tt.Close()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("PopconfirmOpen 初值 true 应在构建后立即显示气泡文案，无需等待先点击")
	}
	fbuxSettle(tt, 400*time.Millisecond)

	if !uiuxPopconfirmShown(tt) {
		t.Fatal("PopconfirmOpen 初值 true 应在不点击的情况下直接显示气泡")
	}
	if !tt.HasText(uiuxPopconfirmTitle) || !tt.HasText(uiuxPopconfirmMessage) {
		t.Fatal("初值 true 的面板应包含标题与正文")
	}
	anchor := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
	if anchor.Bounds != closedAnchor.Bounds {
		t.Errorf("初值 true 不应改变锚点几何：%+v vs 关闭态 %+v", anchor.Bounds, closedAnchor.Bounds)
	}
	title, _ := tt.Find(uiuxPopconfirmTitle)
	msg, _ := tt.Find(uiuxPopconfirmMessage)
	if !uiuxPopconfirmPropsRectNear(title, baseTitle, 0.01) ||
		!uiuxPopconfirmPropsRectNear(msg, baseMsg, 0.01) {
		t.Errorf("初值 true 气泡几何应与点击打开一致：title=%+v want=%+v msg=%+v want=%+v",
			title, baseTitle, msg, baseMsg)
	}
	ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
	cancel := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmCancel)
	if ok.Bounds != baseOK.Bounds || cancel.Bounds != baseCancel.Bounds {
		t.Errorf("初值 true 的按钮 bounds 应与点击打开一致：ok=%+v want=%+v cancel=%+v want=%+v",
			ok.Bounds, baseOK.Bounds, cancel.Bounds, baseCancel.Bounds)
	}
	// 初值 true 不是一次跃迁：不触发 OnOpenChange(true)。
	log.expect(t)
	if log.opens != 0 || log.closes != 0 {
		t.Fatalf("挂载初值 true 不应触发 OnOpenChange：opens=%d closes=%d", log.opens, log.closes)
	}

	// 点击确认：内部确认一次并写回信号 false、关闭并回调一次。
	if err := tt.Click(uiuxPopconfirmOK); err != nil {
		t.Fatalf("初值 true 点击确认失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) || sig.Peek() {
		t.Fatalf("点击确认后应关闭且信号为 false：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
	}
	log.expect(t, "confirm", "close")
	if log.confirmed != 1 || log.canceled != 0 {
		t.Errorf("confirmed=%d canceled=%d, want 1/0", log.confirmed, log.canceled)
	}

	// 外部 Set(true)：重新显示并回调一次 open；再 Set(false)：关闭、回调一次 close。
	sig.Set(true)
	fbuxSettle(tt, 400*time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("外部 Set(true) 应重新显示气泡")
	}
	log.expect(t, "confirm", "close", "open")
	sig.Set(false)
	tt.Frame()
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("外部 Set(false) 应关闭气泡")
	}
	log.expect(t, "confirm", "close", "open", "close")

	// 锚点点击往返写回信号与回调。
	tt.ClickAt(anchor.Bounds.Center())
	fbuxSettle(tt, 400*time.Millisecond)
	if !uiuxPopconfirmShown(tt) || !sig.Peek() {
		t.Fatalf("点击锚点应打开并写回 true：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
	}
	log.expect(t, "confirm", "close", "open", "close", "open")
	tt.ClickAt(anchor.Bounds.Center())
	tt.Frame()
	tt.Frame()
	if uiuxPopconfirmShown(tt) || sig.Peek() {
		t.Fatalf("再次点击锚点应关闭并写回 false：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
	}
	log.expect(t, "confirm", "close", "open", "close", "open", "close")
	if log.opens != 2 || log.closes != 3 {
		t.Errorf("初值 true 全流程 opens=%d closes=%d, want 2/3", log.opens, log.closes)
	}
}

// TestUIUXPopconfirmControlsOpenExternal：受控信号由外部 Set 驱动开合、点击/
// 键盘/Esc/外部点击写回；重复等值 Set 不重复回调；外部关闭时焦点归还；外部
// 打开后 hover 离开不误关；OnTriggerClick 路径同样写回。
func TestUIUXPopconfirmControlsOpenExternal(t *testing.T) {
	t.Run("externalSetAndInteractionWriteBack", func(t *testing.T) {
		sig := ui.NewSignal(false)
		tt, log := uiuxPopconfirmControlsTT(t, ant.PopconfirmOpen(sig))
		defer tt.Close()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("初始 false 不应显示")
		}
		log.expect(t)
		if got := tt.Timers(); got != 0 {
			t.Fatalf("初始定时器=%d, want 0", got)
		}

		sig.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatalf("外部 Set(true) 应显示气泡并保持 true：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open")

		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatalf("确认应关闭并写回 false：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open", "confirm", "close")

		// 重复写等值：不唤醒信号、不重复回调、不重建浮层。
		for i := 0; i < 2; i++ {
			sig.Set(false)
			tt.Frame()
		}
		log.expect(t, "open", "confirm", "close")
		if uiuxPopconfirmShown(tt) {
			t.Fatal("重复 Set(false) 不应重新显示")
		}

		sig.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("再次外部 Set(true) 应显示")
		}
		log.expect(t, "open", "confirm", "close", "open")
		for i := 0; i < 2; i++ {
			sig.Set(true)
			tt.Frame()
		}
		log.expect(t, "open", "confirm", "close", "open")

		sig.Set(false)
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("外部 Set(false) 应关闭")
		}
		log.expect(t, "open", "confirm", "close", "open", "close")

		// 点击锚点开合写回信号。
		anchor := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
		tt.ClickAt(anchor.Bounds.Center())
		fbuxSettle(tt, 400*time.Millisecond)
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatalf("点击锚点应打开并写回 true：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open", "confirm", "close", "open", "close", "open")
		tt.ClickAt(anchor.Bounds.Center())
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatalf("再次点击锚点应关闭并写回 false：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open", "confirm", "close", "open", "close", "open", "close")

		// Esc 关闭写回信号。
		sig.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		log.expect(t, "open", "confirm", "close", "open", "close", "open", "close", "open")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatalf("Esc 应关闭并写回 false：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open", "confirm", "close", "open", "close", "open", "close", "open", "close")

		// 外部点击关闭写回信号。
		sig.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		log.expect(t, "open", "confirm", "close", "open", "close", "open", "close", "open", "close", "open")
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatalf("外部点击应关闭并写回 false：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open", "confirm", "close", "open", "close", "open", "close", "open", "close", "open", "close")
		if log.opens != 5 || log.closes != 5 || log.confirmed != 1 || log.canceled != 0 {
			t.Errorf("外部 Set/交互路径计数 opens=%d closes=%d confirmed=%d canceled=%d, want 5/5/1/0",
				log.opens, log.closes, log.confirmed, log.canceled)
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("结束时定时器=%d, want 0", got)
		}

		// 外部 Set(true) 打开、焦点在面板内时，外部 Set(false) 关闭应归还焦点。
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("聚焦锚点失败: %v", err)
		}
		tt.Frame()
		sig.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		if err := tt.Focus(uiuxPopconfirmOK); err != nil {
			t.Fatalf("聚焦受控面板确认按钮失败: %v", err)
		}
		tt.Frame()
		if !tt.Focused(uiuxPopconfirmOK) {
			t.Fatal("确认按钮应取得焦点")
		}
		sig.Set(false)
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("外部 Set(false) 应关闭")
		}
		if !tt.Focused(uiuxPopconfirmAnchor) {
			t.Error("外部关闭后焦点应归还给打开前聚焦的锚点")
		}
	})

	t.Run("keyboardWritesBackSignal", func(t *testing.T) {
		sig := ui.NewSignal(false)
		tt, log := uiuxPopconfirmControlsTT(t, ant.PopconfirmOpen(sig))
		defer tt.Close()
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("聚焦锚点失败: %v", err)
		}
		tt.Frame()
		want := []string{}
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			tt.Key(0, key)
			tt.Frame()
			if !uiuxPopconfirmShown(tt) || !sig.Peek() {
				t.Fatalf("按 %v 应打开并写回 true：shown=%v sig=%v", key, uiuxPopconfirmShown(tt), sig.Peek())
			}
			want = append(want, "open")
			log.expect(t, want...)
			tt.Key(0, key)
			tt.Frame()
			if uiuxPopconfirmShown(tt) || sig.Peek() {
				t.Fatalf("再次按 %v 应关闭并写回 false：shown=%v sig=%v", key, uiuxPopconfirmShown(tt), sig.Peek())
			}
			want = append(want, "close")
			log.expect(t, want...)
		}
		if log.opens != 2 || log.closes != 2 || log.confirmed != 0 || log.canceled != 0 {
			t.Errorf("键盘受控开合计数 opens=%d closes=%d confirmed=%d canceled=%d, want 2/2/0/0",
				log.opens, log.closes, log.confirmed, log.canceled)
		}
	})

	t.Run("onTriggerClickWritesBackSignal", func(t *testing.T) {
		sig := ui.NewSignal(false)
		triggered := 0
		tt, log := uiuxPopconfirmControlsTT(t,
			ant.PopconfirmOpen(sig),
			ant.PopconfirmOnTriggerClick(func() { triggered++ }),
		)
		defer tt.Close()
		if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("点击锚点失败: %v", err)
		}
		fbuxSettle(tt, 400*time.Millisecond)
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatalf("OnTriggerClick 点击应打开并写回 true：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open")
		if triggered != 1 {
			t.Errorf("OnTriggerClick 回调=%d, want 1", triggered)
		}
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("聚焦锚点失败: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatalf("OnTriggerClick Enter 应关闭并写回 false：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open", "close")
		if triggered != 2 {
			t.Errorf("OnTriggerClick Enter 后回调=%d, want 2", triggered)
		}
	})
}

// TestUIUXPopconfirmControlsOpenHoverControlled：PopconfirmHover + PopconfirmOpen
// 时悬停进入/离开延迟写同一信号并各回调一次；外部 Set(true) 打开的不会被离开
// 误关；悬停进入延迟内外部 Set(true) 取消 enter 定时器；外部 Set(false) 在 leave
// 延迟内立即关闭并取消 close 定时器；初值 true + hover 不自动关闭。
func TestUIUXPopconfirmControlsOpenHoverControlled(t *testing.T) {
	t.Run("hoverWritesControlledSignal", func(t *testing.T) {
		sig := ui.NewSignal(false)
		tt, log := uiuxPopconfirmControlsTT(t, ant.PopconfirmOpen(sig), ant.PopconfirmHover())
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)

		tt.MoveTo(anchor)
		if got := tt.Timers(); got != 1 {
			t.Fatalf("悬停进入后应有 1 个 enter timer，Timers=%d", got)
		}
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatal("100ms 进入延迟内不应打开")
		}
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatalf("悬停 150ms 应打开并写回 true：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open")
		if got := tt.Timers(); got != 0 {
			t.Errorf("悬停打开后不应残留 timer，Timers=%d", got)
		}

		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatal("离开后 100ms 延迟内应仍显示")
		}
		if got := tt.Timers(); got != 1 {
			t.Fatalf("离开后应有 1 个 pending close timer，Timers=%d", got)
		}
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatalf("悬停离开 150ms 应关闭并写回 false：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open", "close")
		if got := tt.Timers(); got != 0 {
			t.Errorf("悬停关闭后不应残留 timer，Timers=%d", got)
		}

		// hover 模式下点击打开：写回 true，离开不自动关闭，Esc 关闭写回 false。
		if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("hover 模式点击锚点失败: %v", err)
		}
		fbuxSettle(tt, 400*time.Millisecond)
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatalf("hover 模式点击应打开并写回 true：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open", "close", "open")
		tt.MoveTo(anchor)
		tt.Frame()
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatalf("点击打开的受控气泡不应被 hover 离开关闭：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open", "close", "open")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatalf("Esc 应关闭并写回 false：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open", "close", "open", "close")

		// 再走一次悬停开/关（信号仍由同一实例写回）。
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatal("第二次悬停应打开")
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatal("第二次悬停离开应关闭")
		}
		log.expect(t, "open", "close", "open", "close", "open", "close")
		if log.opens != 3 || log.closes != 3 {
			t.Errorf("hover 受控计数 opens=%d closes=%d, want 3/3", log.opens, log.closes)
		}
	})

	t.Run("externalSetDuringHoverTimers", func(t *testing.T) {
		sig := ui.NewSignal(false)
		tt, log := uiuxPopconfirmControlsTT(t, ant.PopconfirmOpen(sig), ant.PopconfirmHover())
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)

		// 进入延迟内外部 Set(true)：取消 enter timer，直接打开且不被离开自动关闭。
		tt.MoveTo(anchor)
		if got := tt.Timers(); got != 1 {
			t.Fatalf("悬停进入后应有 1 个 enter timer，Timers=%d", got)
		}
		sig.Set(true)
		fbuxSettle(tt, 300*time.Millisecond)
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatalf("外部 Set(true) 应打开受控气泡：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("外部打开应取消 pending enter timer，Timers=%d", got)
		}
		log.expect(t, "open")
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatalf("外部 Set(true) 打开的（hoverOwned=false）不应被离开关闭：shown=%v sig=%v",
				uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open")
		sig.Set(false)
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("外部 Set(false) 应关闭")
		}
		log.expect(t, "open", "close")

		// 悬停打开 → 离开进入 leave 延迟 → 外部 Set(false)：立即关闭、取消 close timer、
		// 只回调一次 close，之后不幽灵重开。
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatal("悬停应再次打开")
		}
		log.expect(t, "open", "close", "open")
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("离开后应有 1 个 pending close timer，Timers=%d", got)
		}
		sig.Set(false)
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatalf("外部 Set(false) 应立即关闭：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("外部 Set(false) 应取消 pending close timer，Timers=%d", got)
		}
		log.expect(t, "open", "close", "open", "close")
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatal("关闭后 advance 不应幽灵重开")
		}
		log.expect(t, "open", "close", "open", "close")
	})

	t.Run("initialTrueHoverNotOwned", func(t *testing.T) {
		sig := ui.NewSignal(true)
		tt, log := uiuxPopconfirmControlsTT(t, ant.PopconfirmOpen(sig), ant.PopconfirmHover())
		defer tt.Close()
		fbuxSettle(tt, 300*time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("初值 true 应直接显示")
		}
		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatalf("初值 true 的受控气泡不应被 hover 离开关闭：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t)
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatalf("Esc 应关闭初值 true 的受控气泡：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "close")
	})
}

// TestUIUXPopconfirmControlsOpenDisabled：PopconfirmDisabled(true) + 受控 open：
// 内部点击/键盘/OnTriggerClick/hover 不打开、不写信号、不回调；外部 Set(true)
// 或初值 true 仍显示（对齐上游 disabled 只拦 onInternalOpenChange）；禁用受控
// 实例的 Esc/外部点击被拦截保持显示，确认/取消与外部 Set(false) 仍关闭。
func TestUIUXPopconfirmControlsOpenDisabled(t *testing.T) {
	sig := ui.NewSignal(false)
	tt, log := uiuxPopconfirmControlsTT(t,
		ant.PopconfirmOpen(sig),
		ant.PopconfirmDisabled(true),
		ant.PopconfirmHover(),
	)
	defer tt.Close()

	anchor := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
	if anchor.Disabled || !anchor.Focusable {
		t.Fatalf("Disabled+受控 触发器应非禁用且可聚焦: %+v", anchor)
	}
	if uiuxPopconfirmShown(tt) || sig.Peek() {
		t.Fatal("初始 false 不应显示")
	}

	// 内部打开入口全部被拦，且不建 hover timer、不写信号、不回调。
	tt.ClickAt(anchor.Bounds.Center())
	tt.Frame()
	if uiuxPopconfirmShown(tt) || sig.Peek() {
		t.Fatalf("Disabled 时点击锚点不应打开：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
	}
	if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("Disabled 锚点应可聚焦: %v", err)
	}
	tt.Frame()
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.Key(0, key)
		tt.Frame()
	}
	if uiuxPopconfirmShown(tt) || sig.Peek() {
		t.Fatalf("Disabled 时 Enter/Space 不应打开：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
	}
	tt.MoveTo(anchor.Bounds.Center())
	if got := tt.Timers(); got != 0 {
		t.Errorf("Disabled + Hover 进入不应建 timer，Timers=%d", got)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if uiuxPopconfirmShown(tt) || sig.Peek() {
		t.Fatalf("Disabled 时 hover 300ms 不应打开：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
	}
	tt.MoveTo(ui.Point{X: 8, Y: 8})
	if got := tt.Timers(); got != 0 {
		t.Errorf("Disabled + Hover 后不应残留 timer，Timers=%d", got)
	}
	log.expect(t)
	if log.opens != 0 || log.closes != 0 || log.confirmed != 0 || log.canceled != 0 {
		t.Fatalf("Disabled 内部入口不应回调: %+v", log)
	}

	// 外部 Set(true)：对齐上游，受控显式展示仍显示气泡。
	sig.Set(true)
	fbuxSettle(tt, 400*time.Millisecond)
	if !uiuxPopconfirmShown(tt) || !sig.Peek() {
		t.Fatalf("Disabled + 外部 Set(true) 应显示气泡（上游只拦内部 onInternalOpenChange）：shown=%v sig=%v",
			uiuxPopconfirmShown(tt), sig.Peek())
	}
	log.expect(t, "open")
	if err := tt.Focus(uiuxPopconfirmOK); err != nil {
		t.Fatalf("禁用受控展示的确认按钮应可聚焦: %v", err)
	}
	tt.Frame()
	if !tt.Focused(uiuxPopconfirmOK) {
		t.Fatal("确认按钮应取得焦点")
	}
	// Esc/外部点击也被拦截（对齐上游 onInternalOpenChange 被 disabled 拦截），
	// 不回调、不重建浮层（焦点留在原按钮上）、不建 hover timer。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !uiuxPopconfirmShown(tt) || !sig.Peek() {
		t.Fatalf("Disabled 受控气泡 Esc 应保持显示：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
	}
	if !tt.Focused(uiuxPopconfirmOK) {
		t.Error("Disabled 受控气泡 Esc 被拦截时应保持原浮层与焦点")
	}
	tt.ClickAt(ui.Point{X: 8, Y: 8})
	tt.Frame()
	if !uiuxPopconfirmShown(tt) || !sig.Peek() {
		t.Fatalf("Disabled 受控气泡外部点击应保持显示：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
	}
	log.expect(t, "open")

	// 触发器点击不关闭受控禁用气泡（toggleOpen 被 disabled 拦截）。
	tt.ClickAt(anchor.Bounds.Center())
	tt.Frame()
	if !uiuxPopconfirmShown(tt) || !sig.Peek() {
		t.Fatalf("Disabled 受控气泡点击锚点不应关闭：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
	}
	log.expect(t, "open")

	// 取消按钮仍可关闭（写到信号 false 并回调一次 close → cancel）。
	if err := tt.Click(uiuxPopconfirmCancel); err != nil {
		t.Fatalf("Disabled 受控展示点击取消失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) || sig.Peek() {
		t.Fatalf("取消应关闭禁用受控气泡并写回 false：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
	}
	log.expect(t, "open", "close", "cancel")
	if log.confirmed != 0 || log.canceled != 1 {
		t.Fatalf("取消后计数 confirmed=%d canceled=%d, want 0/1", log.confirmed, log.canceled)
	}

	// 外部 Set(true) 再次展示 → 确认按钮关闭并确认一次。
	sig.Set(true)
	fbuxSettle(tt, 400*time.Millisecond)
	log.expect(t, "open", "close", "cancel", "open")
	if err := tt.Click(uiuxPopconfirmOK); err != nil {
		t.Fatalf("Disabled 受控展示点击确认失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) || sig.Peek() {
		t.Fatalf("确认应关闭禁用受控气泡并写回 false：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
	}
	log.expect(t, "open", "close", "cancel", "open", "confirm", "close")
	if log.confirmed != 1 || log.canceled != 1 {
		t.Fatalf("确认后计数 confirmed=%d canceled=%d, want 1/1", log.confirmed, log.canceled)
	}

	// 外部 Set(false) 直接关闭外部展示的禁用气泡。
	sig.Set(true)
	fbuxSettle(tt, 400*time.Millisecond)
	log.expect(t, "open", "close", "cancel", "open", "confirm", "close", "open")
	sig.Set(false)
	tt.Frame()
	tt.Frame()
	if uiuxPopconfirmShown(tt) || sig.Peek() {
		t.Fatalf("外部 Set(false) 应关闭禁用受控气泡：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
	}
	log.expect(t, "open", "close", "cancel", "open", "confirm", "close", "open", "close")
	if got := tt.Timers(); got != 0 {
		t.Errorf("结束时不应残留 timer，Timers=%d", got)
	}
}

// TestUIUXPopconfirmControlsDisabledInitialTrue：PopconfirmDisabled(true) 与
// PopconfirmOpen 初值 true 组合时直接显示（受控显式展示），挂载不回调，Esc 被
// 拦截保持显示，外部 Set(false) 才关闭并回调一次。
func TestUIUXPopconfirmControlsDisabledInitialTrue(t *testing.T) {
	sig := ui.NewSignal(true)
	tt, log := uiuxPopconfirmControlsTT(t,
		ant.PopconfirmOpen(sig),
		ant.PopconfirmDisabled(true),
	)
	defer tt.Close()
	fbuxSettle(tt, 400*time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("Disabled + PopconfirmOpen 初值 true 应直接显示（外部显式展示）")
	}
	log.expect(t)
	if _, ok := tt.AccessByRole(ui.RoleButton, uiuxPopconfirmOK); !ok {
		t.Fatal("禁用受控面板应有确认按钮")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !uiuxPopconfirmShown(tt) || !sig.Peek() {
		t.Fatalf("Disabled 受控初值 true 的 Esc 应被拦截保持显示：shown=%v sig=%v",
			uiuxPopconfirmShown(tt), sig.Peek())
	}
	tt.ClickAt(ui.Point{X: 8, Y: 8})
	tt.Frame()
	if !uiuxPopconfirmShown(tt) || !sig.Peek() {
		t.Fatal("Disabled 受控初值 true 的外部点击应被拦截保持显示")
	}
	log.expect(t)
	sig.Set(false)
	tt.Frame()
	tt.Frame()
	if uiuxPopconfirmShown(tt) || sig.Peek() {
		t.Fatal("外部 Set(false) 应关闭")
	}
	log.expect(t, "close")
}

// TestUIUXPopconfirmControlsDisabledControlledOnTriggerClick：Disabled + 受控 +
// OnTriggerClick 时附带回调照常执行，但不写信号、不打开；外部 Set(true) 展示后
// 点击锚点仍只执行附带回调，不关闭受控气泡。
func TestUIUXPopconfirmControlsDisabledControlledOnTriggerClick(t *testing.T) {
	sig := ui.NewSignal(false)
	triggered := 0
	tt, log := uiuxPopconfirmControlsTT(t,
		ant.PopconfirmOpen(sig),
		ant.PopconfirmDisabled(true),
		ant.PopconfirmOnTriggerClick(func() { triggered++ }),
	)
	defer tt.Close()
	if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("点击锚点失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) || sig.Peek() {
		t.Fatal("Disabled + OnTriggerClick 点击不应打开")
	}
	if triggered != 1 {
		t.Errorf("Disabled + OnTriggerClick 点击回调=%d, want 1", triggered)
	}
	log.expect(t)

	sig.Set(true)
	fbuxSettle(tt, 400*time.Millisecond)
	log.expect(t, "open")
	anchor := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
	tt.ClickAt(anchor.Bounds.Center())
	tt.Frame()
	if triggered != 2 {
		t.Errorf("Disabled + OnTriggerClick 受控展示后点击回调=%d, want 2", triggered)
	}
	if !uiuxPopconfirmShown(tt) || !sig.Peek() {
		t.Fatalf("Disabled + OnTriggerClick 受控展示后点击锚点不应关闭：shown=%v sig=%v",
			uiuxPopconfirmShown(tt), sig.Peek())
	}
	log.expect(t, "open")
}

// TestUIUXPopconfirmControlsUnmountCleanup：受控 + hover 下挂载/卸载不伪造
// OnOpenChange、不写外部信号，pending enter/close 定时器随卸载清理，不幽灵打开；
// 以同一仍为 true 的信号重建新实例时按初值直接显示（受控语义），关闭后重新打开
// 状态正确。
func TestUIUXPopconfirmControlsUnmountCleanup(t *testing.T) {
	t.Run("pendingEnterTimerCleanedOnUnmount", func(t *testing.T) {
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
						ant.PopconfirmOpen(sig),
						ant.PopconfirmHover(),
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

		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		tt.MoveTo(anchor)
		if got := tt.Timers(); got != 1 {
			t.Fatalf("悬停进入后应有 1 个 enter timer，Timers=%d", got)
		}
		show.Set(false)
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 0 {
			t.Fatalf("卸载应取消 pending enter timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() || log.opens != 0 || log.closes != 0 {
			t.Fatalf("卸载后不应幽灵打开/回调/写信号：shown=%v sig=%v opens=%d closes=%d",
				uiuxPopconfirmShown(tt), sig.Peek(), log.opens, log.closes)
		}

		// 重新挂载（指针在外、信号 false）：仍可从 hover 打开并写回。
		show.Set(true)
		tt.Frame()
		tt.Frame()
		anchor = uiuxPopconfirmAnchorCenter(t, tt)
		tt.MoveTo(anchor)
		if got := tt.Timers(); got != 1 {
			t.Fatalf("重新挂载后悬停进入应有 1 个 enter timer，Timers=%d", got)
		}
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatalf("重新挂载后悬停应打开并写回：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open")
	})

	t.Run("pendingCloseTimerAndOpenTrueOnUnmount", func(t *testing.T) {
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
						ant.PopconfirmOpen(sig),
						ant.PopconfirmHover(),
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

		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) || !sig.Peek() {
			t.Fatal("悬停应打开并写回 true")
		}
		log.expect(t, "open")
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("离开后应有 1 个 pending close timer，Timers=%d", got)
		}

		// leave 延迟中卸载：关闭、取消 timer，不伪造 OnOpenChange(false)，外部信号仍 true。
		show.Set(false)
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("卸载后气泡应关闭")
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("卸载应取消 pending close timer，Timers=%d", got)
		}
		log.expect(t, "open")
		if !sig.Peek() {
			t.Fatal("卸载不应擅自把外部受控信号写为 false")
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		log.expect(t, "open")
		if uiuxPopconfirmShown(tt) {
			t.Fatal("卸载后 advance 不应幽灵打开")
		}

		// 以同一仍为 true 的信号重建：新实例按受控初值直接显示，不额外回调 open。
		show.Set(true)
		fbuxSettle(tt, 400*time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("以仍为 true 的受控信号重建后应直接显示")
		}
		log.expect(t, "open")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) || sig.Peek() {
			t.Fatalf("重建实例 Esc 应关闭并写回 false：shown=%v sig=%v", uiuxPopconfirmShown(tt), sig.Peek())
		}
		log.expect(t, "open", "close")
	})
}

// TestUIUXPopconfirmControlsReopenStateAfterButtonProps：按钮级 loading 信号在
// 关闭期间持续为 true 时，重新打开仍拦截；信号转 false 后重新打开可确认；关闭
// 不把按钮级信号或 PopconfirmOpen 信号误写。关闭前后信号值与回调次数一致。
func TestUIUXPopconfirmControlsReopenStateAfterButtonProps(t *testing.T) {
	loading := ui.NewSignal(false)
	open := ui.NewSignal(false)
	tt, log := uiuxPopconfirmControlsTT(t,
		ant.PopconfirmOpen(open),
		ant.PopconfirmOkButtonProps(ant.ButtonLoadingSignal(loading)),
	)
	defer tt.Close()
	uiuxPopconfirmControlsOpen(t, tt)
	if !open.Peek() {
		t.Fatal("点击锚点应写回受控 open=true")
	}
	loading.Set(true)
	fbuxSettle(tt, 400*time.Millisecond)
	ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
	tt.ClickAt(ok.Bounds.Center())
	tt.Frame()
	if !uiuxPopconfirmShown(tt) || !open.Peek() {
		t.Fatal("loading 时确认不应关闭受控气泡")
	}
	log.expect(t, "open")
	if log.confirmed != 0 {
		t.Fatalf("loading 时不应确认：confirmed=%d", log.confirmed)
	}

	// 外部关闭：只写 open=false，不改按钮 loading 信号。
	open.Set(false)
	tt.Frame()
	tt.Frame()
	if uiuxPopconfirmShown(tt) || !loading.Peek() {
		t.Fatalf("外部关闭后：shown=%v loading=%v, want false/true", uiuxPopconfirmShown(tt), loading.Peek())
	}
	log.expect(t, "open", "close")

	// 关闭期间 loading 仍为 true；重新打开后仍然拦截。
	open.Set(true)
	fbuxSettle(tt, 400*time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("重新外部打开应显示")
	}
	ok = uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
	tt.ClickAt(ok.Bounds.Center())
	tt.Frame()
	if !uiuxPopconfirmShown(tt) || !open.Peek() {
		t.Fatal("重新打开后 loading 仍应拦截")
	}
	log.expect(t, "open", "close", "open")
	if log.confirmed != 0 {
		t.Fatalf("重新打开后 loading 不应确认：confirmed=%d", log.confirmed)
	}

	// 信号转 false 后同一打开的气泡可确认并写回 open=false。
	loading.Set(false)
	fbuxSettle(tt, 400*time.Millisecond)
	ok = uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
	tt.ClickAt(ok.Bounds.Center())
	tt.Frame()
	if uiuxPopconfirmShown(tt) || open.Peek() {
		t.Fatalf("loading 解除后确认应关闭并写回 false：shown=%v open=%v", uiuxPopconfirmShown(tt), open.Peek())
	}
	log.expect(t, "open", "close", "open", "confirm", "close")
	if log.confirmed != 1 || log.canceled != 0 {
		t.Errorf("confirmed=%d canceled=%d, want 1/0", log.confirmed, log.canceled)
	}
}

// TestUIUXPopconfirmControlsCombinedButtonProps：确认与取消可同时叠加不同 props
// 且互不串扰（各按钮只收到自己的 Disabled/Loading/Size/AriaLabel/OnClick）；与
// OkType/Danger/ShowIcon(false)/ShowCancel 组合仍按内部 Button 语义工作；选项
// 顺序无关；nil 选项不 panic。
func TestUIUXPopconfirmControlsCombinedButtonProps(t *testing.T) {
	okProp, cancelProp := 0, 0
	tt, log := uiuxPopconfirmControlsTT(t,
		ant.PopconfirmOkButtonProps(ant.Disabled(true), ant.AriaLabel("确认（不可用）"), ant.OnClick(func() { okProp++ })),
		ant.PopconfirmCancelButtonProps(ant.Loading(true), ant.AriaLabel("取消（加载中）"), ant.OnClick(func() { cancelProp++ })),
		ant.PopconfirmDanger(),
		ant.PopconfirmOkType(ant.VariantDashed),
		ant.PopconfirmShowIcon(false),
		ant.PopconfirmShowCancel(true),
		nil,
		ant.PopconfirmOpen(nil),
	)
	defer tt.Close()
	uiuxPopconfirmControlsOpen(t, tt)

	okInfo, ok := tt.AccessByRole(ui.RoleButton, "确认（不可用）")
	if !ok || !okInfo.Disabled || okInfo.Focusable {
		t.Fatalf("组合后确认按钮应为 Disabled 且不可聚焦: %+v (found=%v)", okInfo, ok)
	}
	cancelInfo, ok := tt.AccessByRole(ui.RoleButton, "取消（加载中）")
	if !ok || cancelInfo.Disabled || !cancelInfo.Focusable {
		t.Fatalf("组合后取消按钮应为 Loading 且可聚焦: %+v (found=%v)", cancelInfo, ok)
	}
	if got := uiuxPopconfirmPropsButtonCount(tt); got != 4 {
		t.Errorf("组合按钮数=%d, want 4（锚点 + 其他位置 + 确认 + 取消）", got)
	}
	if !tt.HasText(uiuxPopconfirmMessage) {
		t.Error("ShowIcon(false) + 双按钮 props 组合应仍显示正文")
	}

	tt.ClickAt(okInfo.Bounds.Center())
	tt.Frame()
	tt.ClickAt(cancelInfo.Bounds.Center())
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("确认 Disabled + 取消 Loading 时两个按钮都不应关闭气泡")
	}
	log.expect(t, "open")
	if log.confirmed != 0 || log.canceled != 0 || okProp != 0 || cancelProp != 0 {
		t.Fatalf("组合拦截失败：confirmed=%d canceled=%d okProp=%d cancelProp=%d",
			log.confirmed, log.canceled, okProp, cancelProp)
	}

	// Esc 仍关闭，证明仅按钮级拦截。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("组合按钮拦截后 Esc 仍应关闭")
	}
	log.expect(t, "open", "close")
	if log.confirmed != 0 || log.canceled != 0 {
		t.Errorf("Esc 不应触发确认/取消：%d/%d", log.confirmed, log.canceled)
	}
}
