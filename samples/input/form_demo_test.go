package input_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	sampleinput "github.com/lishuangquan1987/mygo-antdesign/v2/samples/input"
)

func formDemoTextField(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTextField, name)
	if !ok {
		t.Fatalf("未找到可访问名为 %q 的文本框", name)
	}
	return a
}

func formDemoSettle(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
}

// FormDemo 的「填入示例」必须同时写入用户名与邮箱：邮箱项已提供
// FormItemValueBinding，SetFieldsValue({"邮箱": ...}) 才可落到 email 信号并显示。
// 重置校验清控制器错误/静音但不回填应用值，邮箱静态 FormItemErrorText 始终保持。
func TestFormDemoFillExampleFillsEmailAndResetsValidation(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(560)).Children(func() {
			sampleinput.FormDemo()
		})
	}, 620, 460)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	const staticErr = "邮箱格式不正确"
	const requiredErr = "此项为必填项"

	// 初始：两个输入为空；邮箱静态错误立即显示（Email Invalid），用户名未触碰无必填错误。
	if got := formDemoTextField(t, tt, "用户名").Value; got != "" {
		t.Fatalf("初始 用户名=%q, want 空串", got)
	}
	if got := formDemoTextField(t, tt, "邮箱").Value; got != "" {
		t.Fatalf("初始 邮箱=%q, want 空串", got)
	}
	if !tt.HasText(staticErr) {
		t.Fatalf("初始应显示邮箱静态错误 %q", staticErr)
	}
	if email := formDemoTextField(t, tt, "邮箱"); !email.Invalid {
		t.Fatal("初始邮箱静态错误字段应为 Invalid")
	}
	if tt.HasText(requiredErr) {
		t.Fatal("未触碰的用户名不应显示必填错误")
	}
	if user := formDemoTextField(t, tt, "用户名"); user.Invalid {
		t.Fatal("未触碰的用户名不应 Invalid")
	}

	// 点击「填入示例」：用户名（SetFieldValue）与邮箱（SetFieldsValue）都应填入；
	// 邮箱 FormItemErrorText 静态错误仍保持显示。
	if err := tt.Click("填入示例"); err != nil {
		t.Fatalf("点击 填入示例 失败: %v", err)
	}
	tt.Frame()
	if got := formDemoTextField(t, tt, "用户名").Value; got != "张三" {
		t.Fatalf("填入示例后 用户名=%q, want 张三（SetFieldValue 写回信号）", got)
	}
	if got := formDemoTextField(t, tt, "邮箱").Value; got != "zhang@example.com" {
		t.Fatalf("填入示例后 邮箱=%q, want zhang@example.com（SetFieldsValue 写回信号）", got)
	}
	if !tt.HasText(staticErr) || !formDemoTextField(t, tt, "邮箱").Invalid {
		t.Fatal("填入示例后邮箱静态错误与 Invalid 应保持不变")
	}
	if tt.HasText(requiredErr) || formDemoTextField(t, tt, "用户名").Invalid {
		t.Fatal("填入示例后用户名已有合法值，不应显示必填错误")
	}

	// 清空用户名触发 onChange 必填错误，再点「重置校验」：错误清掉、静音，
	// 但应用值不会回填（用户名仍为空），邮箱值/静态错误不受影响。
	// 点输入框本体取得焦点（标签文本也叫「用户名」，Focus 会先命中标签）。
	userBox := formDemoTextField(t, tt, "用户名").Bounds
	tt.ClickAt(ui.Point{X: userBox.X + userBox.W/2, Y: userBox.Y + userBox.H/2})
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	formDemoSettle(tt)
	if got := formDemoTextField(t, tt, "用户名").Value; got != "" {
		t.Fatalf("清空后 用户名=%q, want 空串", got)
	}
	if !tt.HasText(requiredErr) {
		t.Fatalf("清空已触碰用户名的用户名后应显示必填错误 %q", requiredErr)
	}
	if user := formDemoTextField(t, tt, "用户名"); !user.Invalid {
		t.Fatal("清空后用户名应 Invalid")
	}

	if err := tt.Click("重置校验"); err != nil {
		t.Fatalf("点击 重置校验 失败: %v", err)
	}
	formDemoSettle(tt)
	if got := formDemoTextField(t, tt, "用户名").Value; got != "" {
		t.Fatalf("重置校验不应回填/改应用值: 用户名=%q, want 空串", got)
	}
	if tt.HasText(requiredErr) || formDemoTextField(t, tt, "用户名").Invalid {
		t.Fatal("重置校验后用户名必填错误/Invalid 应清除（静音）")
	}
	if got := formDemoTextField(t, tt, "邮箱").Value; got != "zhang@example.com" {
		t.Fatalf("重置校验不应改邮箱值: %q", got)
	}
	if !tt.HasText(staticErr) || !formDemoTextField(t, tt, "邮箱").Invalid {
		t.Fatal("重置校验不应清除/改变邮箱静态错误")
	}

	// 再次填入示例：用户名重新写入合法值，错误保持静音后由正常值变化恢复；
	// 邮箱值/静态错误稳定。
	if err := tt.Click("填入示例"); err != nil {
		t.Fatalf("再次点击 填入示例 失败: %v", err)
	}
	formDemoSettle(tt)
	if got := formDemoTextField(t, tt, "用户名").Value; got != "张三" {
		t.Fatalf("再次填入示例后 用户名=%q, want 张三", got)
	}
	if got := formDemoTextField(t, tt, "邮箱").Value; got != "zhang@example.com" {
		t.Fatalf("再次填入示例后 邮箱=%q, want zhang@example.com", got)
	}
	if tt.HasText(requiredErr) || formDemoTextField(t, tt, "用户名").Invalid {
		t.Fatal("再次填入示例后用户名必填错误不应显示")
	}
	if !tt.HasText(staticErr) || !formDemoTextField(t, tt, "邮箱").Invalid {
		t.Fatal("再次填入示例后邮箱静态错误应保持")
	}

	// 已填值状态再点重置校验：值不回退、静态错误不变。
	if err := tt.Click("重置校验"); err != nil {
		t.Fatalf("再次点击 重置校验 失败: %v", err)
	}
	formDemoSettle(tt)
	if got := formDemoTextField(t, tt, "用户名").Value; got != "张三" {
		t.Fatalf("已填值重置校验后 用户名=%q, want 张三", got)
	}
	if got := formDemoTextField(t, tt, "邮箱").Value; got != "zhang@example.com" {
		t.Fatalf("已填值重置校验后 邮箱=%q, want zhang@example.com", got)
	}
	if !tt.HasText(staticErr) {
		t.Fatal("已填值重置校验后邮箱静态错误应保持显示")
	}
	if !formDemoTextField(t, tt, "邮箱").Invalid {
		t.Fatal("已填值重置校验后邮箱应保持 Invalid")
	}
}
