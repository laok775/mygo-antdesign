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

// ---------- Alert 附加选项测试辅助 ----------

// alertTestShotPad 渲染一列 Alert（父容器四周 pad，间距 8），返回 tester 与
// 帧缓冲副本。默认 pad=24 与改动前整图基线一致。
func alertTestShotPad(t *testing.T, dark bool, pad, width, height float32, content func()) (*ui.Tester, []byte) {
	t.Helper()
	tt := ui.NewTester(func() {
		if dark {
			ant.Apply(ant.Dark())
		} else {
			ant.Apply(ant.Light())
		}
		ui.Column().Style(s.Width(s.Fill), s.Padding(pad), s.Gap(8)).Children(content)
	}, width, height)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt, append([]byte(nil), tt.Image().Pix...)
}

func alertTestShot(t *testing.T, dark bool, width, height float32, content func()) (*ui.Tester, []byte) {
	t.Helper()
	return alertTestShotPad(t, dark, 24, width, height, content)
}

// alertTestOne 渲染单条 Alert，并返回该帧使用的主题（供 token 数值对比）。
func alertTestOne(t *testing.T, dark bool, width, height float32, title string, opts ...ant.AlertOption) (*ui.Tester, []byte, *ui.Theme) {
	t.Helper()
	var th *ui.Theme
	tt, img := alertTestShot(t, dark, width, height, func() {
		th = ui.Current().Theme()
		ant.Alert(title, opts...)
	})
	return tt, img, th
}

func alertTestStatusColor(th *ui.Theme, typ ant.Status) s.Color {
	switch typ {
	case ant.StatusSuccess:
		return th.Success
	case ant.StatusWarning:
		return th.Warning
	case ant.StatusError:
		return th.Danger
	default:
		return th.Accent
	}
}

// alertTestHasColor 在 r 内寻找接近 want 的像素（SVG 抗锯齿用少量容差）。
func alertTestHasColor(tt *ui.Tester, r ui.Rect, want s.Color, tol int) bool {
	b := tt.Image().Bounds()
	x0, y0 := int(r.X), int(r.Y)
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	x1, y1 := int(r.X+r.W+0.999), int(r.Y+r.H+0.999)
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			pr, pg, pb := fbuxPixel(tt, float32(x), float32(y))
			if fbuxNearRGB(pr, pg, pb, want, tol) {
				return true
			}
		}
	}
	return false
}

// alertTestDiffBBox 返回两张同尺寸图像的最小差异包围盒（半开区间右/下已减一）。
func alertTestDiffBBox(a, b []byte, w, h int) (x0, y0, x1, y1 int, ok bool) {
	x0, y0, x1, y1 = w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			if a[i] != b[i] || a[i+1] != b[i+1] || a[i+2] != b[i+2] || a[i+3] != b[i+3] {
				if x < x0 {
					x0 = x
				}
				if x > x1 {
					x1 = x
				}
				if y < y0 {
					y0 = y
				}
				if y > y1 {
					y1 = y
				}
			}
		}
	}
	return x0, y0, x1, y1, x1 >= 0
}

// alertTestSameInside 判断闭区间 [x0..x1]×[y0..y1] 的像素是否逐字节相同。
func alertTestSameInside(a, b []byte, w, x0, y0, x1, y1 int) bool {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			i := (y*w + x) * 4
			for k := 0; k < 4; k++ {
				if a[i+k] != b[i+k] {
					return false
				}
			}
		}
	}
	return true
}

func alertTestNearRect(a, b ui.Rect, tol float32) bool {
	return fbuxAbs(a.X-b.X) <= tol && fbuxAbs(a.Y-b.Y) <= tol &&
		fbuxAbs(a.W-b.W) <= tol && fbuxAbs(a.H-b.H) <= tol
}

// alertTestIconRegion 由无 description 的标题矩形反推默认图标槽的像素区域
// （图标在标题左侧，间距 marginXS 8、尺寸主题基准字号 14）。
func alertTestIconRegion(title ui.Rect, th *ui.Theme) ui.Rect {
	gap := th.Space(2)
	sz := th.FontSize
	return ui.Rect{X: title.X - gap - sz - 2, Y: title.Y - 4, W: sz + 4, H: sz + 8}
}

// TestAlertLegacyOptionsPixelIdentity：未传任何新选项的旧 Alert 集合、显式
// 传回旧参数（AlertType/AlertDescription/AlertShowIcon/AlertClosable/
// AlertBanner + AlertVariant(Outlined)）、只加显式 Outlined、以及未知 variant，
// 在浅/暗两套主题下整张 560×560 测试图逐字节相同。默认帧 sha256 与改动前
// 基线一致（light 33040d65…、dark 78d21f22…），证明像素零变化。
func TestAlertLegacyOptionsPixelIdentity(t *testing.T) {
	type alertCase struct {
		title    string
		typ      ant.Status
		typeSet  bool
		desc     string
		hideIcon bool
		closable bool
		banner   bool
	}
	cases := []alertCase{
		{title: "信息提示", typ: ant.StatusInfo},
		{title: "保存成功", typ: ant.StatusSuccess, typeSet: true},
		{title: "磁盘空间不足", typ: ant.StatusWarning, typeSet: true, desc: "剩余 2.1 GB，请清理临时文件。"},
		{title: "连接失败", typ: ant.StatusError, typeSet: true, hideIcon: true},
		{title: "可关闭提示", typ: ant.StatusInfo, closable: true},
		{title: "横幅提示", typ: ant.StatusWarning, banner: true},
		{title: "自定义横幅", typ: ant.StatusInfo, typeSet: true, banner: true, desc: "横幅说明"},
		{title: "成功详情", typ: ant.StatusSuccess, typeSet: true, desc: "配置已写入 server.json", closable: true},
	}
	build := func(mode string) func() {
		return func() {
			for _, c := range cases {
				opts := make([]ant.AlertOption, 0, 8)
				if c.typeSet {
					opts = append(opts, ant.AlertType(c.typ))
				}
				if c.desc != "" {
					opts = append(opts, ant.AlertDescription(c.desc))
				}
				if c.hideIcon {
					opts = append(opts, ant.AlertShowIcon(false))
				}
				if c.closable {
					opts = append(opts, ant.AlertClosable())
				}
				if c.banner {
					opts = append(opts, ant.AlertBanner())
				}
				switch mode {
				case "explicit-old":
					opts = append(opts,
						ant.AlertType(c.typ),
						ant.AlertDescription(c.desc),
						ant.AlertShowIcon(!c.hideIcon),
						ant.AlertVariant(ant.AlertVariantOutlined),
					)
					if c.closable {
						opts = append(opts, ant.AlertClosable())
					}
					if c.banner {
						opts = append(opts, ant.AlertBanner())
					}
				case "outlined":
					opts = append(opts, ant.AlertVariant(ant.AlertVariantOutlined))
				case "unknown":
					opts = append(opts, ant.AlertVariant(ant.AlertVariantKind("solid")))
				}
				ant.Alert(c.title, opts...)
			}
		}
	}
	for _, dark := range []bool{false, true} {
		themeName := "light"
		if dark {
			themeName = "dark"
		}
		var ref []byte
		for _, mode := range []string{"default", "explicit-old", "outlined", "unknown"} {
			tt, img := alertTestShot(t, dark, 560, 560, build(mode))
			if !tt.HasText(cases[0].title) {
				t.Fatalf("%s mode %s: 首条 Alert 未渲染", themeName, mode)
			}
			if mode == "default" {
				ref = img
				sum := sha256.Sum256(img)
				t.Logf("%s default sha256=%s", themeName, hex.EncodeToString(sum[:]))
			} else if !bytes.Equal(ref, img) {
				t.Errorf("%s mode %s 使 Alert 整图发生变化（默认必须逐像素不变）", themeName, mode)
			}
			tt.Close()
		}
	}
}

// TestAlertActionLayoutWide：宽容器下 action 在标题/描述列右侧、close 左侧；
// 无 description 时 action 与标题垂直居中，有 description 时与标题顶对齐；
// 文本列在 action 前收住，互不覆盖，关闭按钮仍在最右且在窗口内。
func TestAlertActionLayoutWide(t *testing.T) {
	for _, hasDesc := range []bool{false, true} {
		name := "without-description"
		if hasDesc {
			name = "with-description"
		}
		t.Run(name, func(t *testing.T) {
			const desc = "本次共备份 128 个文件，耗时约 12 秒。"
			ticks := 0
			opts := []ant.AlertOption{
				ant.AlertAction(func() {
					ant.Button("查看日志", ant.Size(ant.Small), ant.OnClick(func() { ticks++ }))
				}),
				ant.AlertClosable(),
			}
			if hasDesc {
				opts = append(opts, ant.AlertDescription(desc))
			}
			tt, _, _ := alertTestOne(t, false, 720, 220, "备份已完成", opts...)
			defer tt.Close()

			title := fbuxRect(t, tt, "备份已完成")
			act, ok := tt.AccessByRole(ui.RoleButton, "查看日志")
			if !ok || act.Bounds.W <= 0 {
				t.Fatalf("找不到 action 里的 Button：ok=%v bounds=%+v", ok, act.Bounds)
			}
			ar := act.Bounds
			closeR, ok := fbuxCloseBounds(tt)
			if !ok {
				t.Fatal("找不到 Alert 关闭按钮")
			}
			if title.X+title.W > ar.X+0.75 {
				t.Errorf("标题与 action 重叠：title=%+v action=%+v", title, ar)
			}
			if hasDesc {
				descR := fbuxRect(t, tt, desc)
				if descR.X+descR.W > ar.X+0.75 {
					t.Errorf("描述与 action 重叠：desc=%+v action=%+v", descR, ar)
				}
				if descR.Y <= title.Y {
					t.Errorf("描述应在标题下方：desc=%+v title=%+v", descR, title)
				}
				if fbuxAbs(ar.Y-title.Y) > 1.5 {
					t.Errorf("有 description 时 action 应与标题顶对齐：title.y=%.2f action.y=%.2f", title.Y, ar.Y)
				}
			} else {
				tc := title.Y + title.H/2
				ac := ar.Y + ar.H/2
				if fbuxAbs(tc-ac) > 1.5 {
					t.Errorf("无 description 时 action 应与标题垂直居中：title.center=%.2f action.center=%.2f", tc, ac)
				}
			}
			if ar.X+ar.W > closeR.X {
				t.Errorf("action 压到关闭按钮：action=%+v close=%+v", ar, closeR)
			}
			if closeR.X-(ar.X+ar.W) < 6 {
				t.Errorf("action 与 close 间距应≈8px：action.right=%.2f close.x=%.2f", ar.X+ar.W, closeR.X)
			}
			if closeR.X+closeR.W > 720-24-1+0.5 {
				t.Errorf("关闭按钮超出 Alert 右缘：close=%+v", closeR)
			}
			if ar.X+ar.W > 720-24-1+0.5 {
				t.Errorf("action 超出 Alert 右缘：action=%+v", ar)
			}
			if err := tt.Click("查看日志"); err != nil {
				t.Fatalf("点击 action Button 失败：%v", err)
			}
			if ticks != 1 {
				t.Errorf("action Button 点击 %d 次，want 1", ticks)
			}
		})
	}
}

// TestAlertActionNarrowNoOverlapOrOverflow：320px 窗口（左右各 16px 留白）下
// 长标题 + 长描述 + action + close：标题/描述在 action 左侧换行成多行，不与
// action/close 重叠，action 与 close 完整留在 Alert 右缘内且整条不超窗口。
func TestAlertActionNarrowNoOverlapOrOverflow(t *testing.T) {
	const (
		title = "备份任务已经完成，但还有部分文件等待上传，请及时处理"
		desc  = "本次共备份 128 个文件，耗时约 12 秒；其中 3 个文件校验失败，请查看日志后重试。"
	)
	tt, _ := alertTestShotPad(t, false, 16, 320, 440, func() {
		ant.Alert(title,
			ant.AlertDescription(desc),
			ant.AlertClosable(),
			ant.AlertAction(func() {
				ant.Button("查看详情", ant.Size(ant.Small), ant.OnClick(func() {}))
			}),
		)
	})
	defer tt.Close()

	titleR := fbuxRect(t, tt, title)
	descR := fbuxRect(t, tt, desc)
	act, ok := tt.AccessByRole(ui.RoleButton, "查看详情")
	if !ok || act.Bounds.W <= 0 {
		t.Fatalf("找不到 action 里的「查看详情」按钮：ok=%v bounds=%+v", ok, act.Bounds)
	}
	ar := act.Bounds
	closeR, ok := fbuxCloseBounds(tt)
	if !ok {
		t.Fatal("找不到 Alert 关闭按钮")
	}
	if titleR.X+titleR.W > ar.X+0.75 {
		t.Errorf("窄宽标题压到 action：title=%+v action=%+v", titleR, ar)
	}
	if descR.X+descR.W > ar.X+0.75 {
		t.Errorf("窄宽描述压到 action：desc=%+v action=%+v", descR, ar)
	}
	if titleR.H <= 30 {
		t.Errorf("长标题应在窄宽换行（多行）：title=%+v", titleR)
	}
	if descR.H <= 24 {
		t.Errorf("长描述应在窄宽换行（多行）：desc=%+v", descR)
	}
	if ar.X+ar.W > closeR.X {
		t.Errorf("窄宽 action 压到关闭按钮：action=%+v close=%+v", ar, closeR)
	}
	if closeR.X+closeR.W > 320-16-1+0.5 {
		t.Errorf("窄宽关闭按钮超出 Alert 右缘：close=%+v", closeR)
	}
	if ar.X+ar.W > 320-16-1+0.5 {
		t.Errorf("窄宽 action 超出 Alert 右缘：action=%+v", ar)
	}
	// 描述之后还有 20px 下内边距与 1px 底边框；整条 Alert 应落在 440px 窗口内。
	if descR.Y+descR.H+21 > 440 {
		t.Errorf("窄宽 Alert 垂直溢出窗口：desc=%+v", descR)
	}
}

// TestAlertActionClickIsolation：点击整条触发 AlertOnClick；点击 action 里的
// Button / Link 只触发自身回调；action 里的纯文本与空白由操作区吸收，也不
// 误触整条点击；点击关闭只触发 OnClose/AfterClose，不触发整条 OnClick，且
// action 点击不会关闭 Alert。另验证没有嵌套 Button 的纯文本 action 也吸收点击。
func TestAlertActionClickIsolation(t *testing.T) {
	var row1, row2, btn, link, onClose, afterClose int
	tt, _ := alertTestShot(t, false, 640, 360, func() {
		ant.Alert("可点击提示",
			ant.AlertOnClick(func() { row1++ }),
			ant.AlertAction(func() {
				ant.Button("立即处理", ant.Size(ant.Small), ant.OnClick(func() { btn++ }))
				ant.Link("帮助链接", "", ant.OnClick(func() { link++ }))
				ui.Text("纯文本操作")
			}),
			ant.AlertClosable(),
			ant.AlertOnClose(func() { onClose++ }),
			ant.AlertAfterClose(func() { afterClose++ }),
		)
		ant.Alert("仅整条点击",
			ant.AlertOnClick(func() { row2++ }),
			ant.AlertDescription("仅整条说明"),
			ant.AlertAction(func() { ui.Text("仅操作文字") }),
		)
	})
	defer tt.Close()

	if err := tt.Click("可点击提示"); err != nil {
		t.Fatalf("点击 Alert 标题失败：%v", err)
	}
	if row1 != 1 {
		t.Fatalf("点击标题后 AlertOnClick=%d，want 1", row1)
	}
	if err := tt.Click("立即处理"); err != nil {
		t.Fatalf("点击 action Button 失败：%v", err)
	}
	if btn != 1 || row1 != 1 || onClose != 0 || afterClose != 0 {
		t.Errorf("点击 action Button：btn=%d row1=%d onClose=%d afterClose=%d，want 1/1/0/0", btn, row1, onClose, afterClose)
	}
	if err := tt.Click("帮助链接"); err != nil {
		t.Fatalf("点击 action Link 失败：%v", err)
	}
	if link != 1 || row1 != 1 || onClose != 0 {
		t.Errorf("点击 action Link：link=%d row1=%d onClose=%d，want 1/1/0", link, row1, onClose)
	}
	if err := tt.Click("纯文本操作"); err != nil {
		t.Fatalf("点击 action 纯文本失败：%v", err)
	}
	if row1 != 1 || btn != 1 || link != 1 {
		t.Errorf("点击 action 纯文本区误触整条 OnClick：row1=%d", row1)
	}
	if !tt.HasText("可点击提示") {
		t.Error("点击 action 后 Alert 不应关闭")
	}
	if err := tt.Click("仅操作文字"); err != nil {
		t.Fatalf("点击无嵌套按钮的 action 文本失败：%v", err)
	}
	if row2 != 0 {
		t.Errorf("点击纯文本 action 误触整条 OnClick：row2=%d", row2)
	}
	if err := tt.Click("仅整条点击"); err != nil {
		t.Fatalf("点击整条 Alert 第二个标题失败：%v", err)
	}
	if row2 != 1 {
		t.Errorf("点击标题应触发 AlertOnClick：row2=%d，want 1", row2)
	}
	if err := tt.Click("仅整条说明"); err != nil {
		t.Fatalf("点击整条 Alert 说明失败：%v", err)
	}
	if row2 != 2 {
		t.Errorf("点击 description 应触发 AlertOnClick：row2=%d，want 2", row2)
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("点击关闭失败：%v", err)
	}
	if onClose != 1 || afterClose != 0 || row1 != 1 {
		t.Errorf("点击关闭：onClose=%d afterClose=%d row1=%d，want 1/0/1", onClose, afterClose, row1)
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if afterClose != 1 {
		t.Errorf("300ms 后 AlertAfterClose=%d，want 1", afterClose)
	}
	if tt.HasText("可点击提示") {
		t.Error("关闭后首个 Alert 仍未移除")
	}
	if !tt.HasText("仅整条点击") {
		t.Error("关闭首个 Alert 不应影响第二个 Alert")
	}
	if row2 != 2 {
		t.Errorf("关闭首个 Alert 不应改变第二个 Alert 的 OnClick 次数：row2=%d，want 2", row2)
	}
}

// TestAlertActionKeyboardAndAccessibility：action 里的 Button/Link 各自暴露
// 可访问角色与名称，Tab 顺序为 Button → Link → Close，Shift+Tab 可返回；
// Enter/Space 激活 Button 只走其自身回调，不触发整条 AlertOnClick。
func TestAlertActionKeyboardAndAccessibility(t *testing.T) {
	var btn, link, row int
	tt, _, _ := alertTestOne(t, false, 640, 180, "待处理任务",
		ant.AlertOnClick(func() { row++ }),
		ant.AlertAction(func() {
			ant.Button("立即处理", ant.Size(ant.Small), ant.OnClick(func() { btn++ }))
			ant.Link("查看帮助", "", ant.OnClick(func() { link++ }))
		}),
		ant.AlertClosable(),
	)
	defer tt.Close()

	act, ok := tt.AccessByRole(ui.RoleButton, "立即处理")
	if !ok || act.Bounds.W <= 0 {
		t.Fatalf("action Button 缺少可访问名称/边界：ok=%v bounds=%+v", ok, act.Bounds)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, ant.CurrentLocale().Close); !ok {
		t.Error("关闭按钮缺少可访问名称「关闭」")
	}
	if _, ok := tt.AccessByRole(ui.RoleLink, "查看帮助"); !ok {
		t.Error("action Link 缺少 RoleLink 可访问名称「查看帮助」")
	}
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == "" {
			t.Errorf("操作区不应暴露无名 Button：%+v", a)
		}
	}
	if err := tt.Focus("立即处理"); err != nil {
		t.Fatalf("无法用键盘聚焦 action Button：%v", err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("查看帮助") {
		t.Errorf("Tab 应从 action Button 到 action Link")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("关闭") {
		t.Errorf("Tab 应从 action Link 到关闭按钮")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("查看帮助") {
		t.Errorf("Shift+Tab 应返回 action Link")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("立即处理") {
		t.Errorf("Shift+Tab 应返回 action Button")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if btn != 1 || row != 0 || link != 0 {
		t.Errorf("Enter 激活 Button：btn=%d link=%d row=%d，want 1/0/0", btn, link, row)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if btn != 2 || row != 0 || link != 0 {
		t.Errorf("Space 激活 Button：btn=%d link=%d row=%d，want 2/0/0", btn, link, row)
	}
	if !tt.HasText("待处理任务") {
		t.Error("键盘激活 action 不应关闭 Alert")
	}
}

// TestAlertShowIconFalseWithAction：AlertShowIcon(false) 隐藏图标且不占位；
// 即使同时传 AlertIcon(ant.Search)，图标槽仍不出现。标题起点与无图标无 action
// 的 Alert 完全一致；action 在右侧且不压标题/关闭按钮。
func TestAlertShowIconFalseWithAction(t *testing.T) {
	const title = "无图标操作提示"
	baseTT, _, _ := alertTestOne(t, false, 420, 180, title, ant.AlertShowIcon(false))
	defer baseTT.Close()
	baseX := fbuxRect(t, baseTT, title).X

	tt, _, _ := alertTestOne(t, false, 420, 180, title,
		ant.AlertShowIcon(false),
		ant.AlertIcon(ant.Search),
		ant.AlertAction(func() {
			ant.Button("重试", ant.Size(ant.Small), ant.OnClick(func() {}))
		}),
		ant.AlertClosable(),
	)
	defer tt.Close()
	titleR := fbuxRect(t, tt, title)
	if fbuxAbs(titleR.X-baseX) > 0.01 {
		t.Errorf("ShowIcon(false) 应不占图标位：title.x with action=%.2f without=%.2f", titleR.X, baseX)
	}
	act, ok := tt.AccessByRole(ui.RoleButton, "重试")
	if !ok || act.Bounds.W <= 0 {
		t.Fatalf("找不到 action 里的「重试」按钮：ok=%v", ok)
	}
	ar := act.Bounds
	closeR, ok := fbuxCloseBounds(tt)
	if !ok {
		t.Fatal("找不到关闭按钮")
	}
	if titleR.X+titleR.W > ar.X+0.75 {
		t.Errorf("ShowIcon(false)+action 时标题与 action 重叠：title=%+v action=%+v", titleR, ar)
	}
	if ar.X+ar.W > closeR.X {
		t.Errorf("action 压到关闭按钮：action=%+v close=%+v", ar, closeR)
	}
	if closeR.X+closeR.W > 420-24-1+0.5 {
		t.Errorf("关闭按钮超出窗口：close=%+v", closeR)
	}
}

// TestAlertIconCustomFallbackAndSlot：AlertIcon 自定义 SVG 替换默认字形且仍
// 在默认图标槽（标题 x/y 不变）、沿用语义色；空串/非法 SVG 与
// AlertIconContent(nil) 逐字节回退默认 alertGlyph（不出现 “?” 占位）；
// AlertIconContent 继承语义色并默认 14 DIP 时与 AlertIcon 同图；
// ShowIcon(false)+AlertIcon 与 ShowIcon(false) 同图（隐藏且不占位）；
// 带 description 的 24px 图标槽也不因自定义图标改变标题/描述位置。
func TestAlertIconCustomFallbackAndSlot(t *testing.T) {
	baseTT, baseImg, th := alertTestOne(t, false, 480, 160, "保存成功", ant.AlertType(ant.StatusSuccess))
	defer baseTT.Close()
	baseTitle := fbuxRect(t, baseTT, "保存成功")
	iconSize := th.FontSize
	success := th.Success
	iconR := alertTestIconRegion(baseTitle, th)

	invTT, invImg, _ := alertTestOne(t, false, 480, 160, "保存成功",
		ant.AlertType(ant.StatusSuccess), ant.AlertIcon("<svg xmlns=\"http://www.w3.org/2000/svg\"><path d=\"M0"))
	defer invTT.Close()
	emptyTT, emptyImg, _ := alertTestOne(t, false, 480, 160, "保存成功",
		ant.AlertType(ant.StatusSuccess), ant.AlertIcon(""))
	defer emptyTT.Close()
	nilTT, nilImg, _ := alertTestOne(t, false, 480, 160, "保存成功",
		ant.AlertType(ant.StatusSuccess), ant.AlertIconContent(nil))
	defer nilTT.Close()
	if !bytes.Equal(invImg, baseImg) {
		t.Error("非法 SVG 应逐像素回退默认 alertGlyph")
	}
	if !bytes.Equal(emptyImg, baseImg) {
		t.Error("空串 AlertIcon 应逐像素回退默认 alertGlyph")
	}
	if !bytes.Equal(nilImg, baseImg) {
		t.Error("AlertIconContent(nil) 应逐像素回退默认 alertGlyph")
	}
	if invTT.HasText("?") {
		t.Error("非法 SVG 不应显示 “?” 占位")
	}

	customTT, customImg, _ := alertTestOne(t, false, 480, 160, "保存成功",
		ant.AlertType(ant.StatusSuccess), ant.AlertIcon(ant.Search))
	defer customTT.Close()
	if bytes.Equal(customImg, baseImg) {
		t.Error("合法 AlertIcon(ant.Search) 应替换默认图标（画面应有变化）")
	}
	if got := fbuxRect(t, customTT, "保存成功"); !alertTestNearRect(got, baseTitle, 0.01) {
		t.Errorf("自定义图标应保持标题位置/图标槽大小：custom=%+v base=%+v", got, baseTitle)
	}
	if !alertTestHasColor(customTT, iconR, success, 12) {
		t.Error("AlertIcon(ant.Search) 在成功级别应沿用 Success 语义色")
	}
	if !alertTestHasColor(baseTT, iconR, success, 2) {
		t.Error("默认 alertGlyph 图标槽应含 Success 语义色（测试区域/主题基准）")
	}

	contentTT, contentImg, _ := alertTestOne(t, false, 480, 160, "保存成功",
		ant.AlertType(ant.StatusSuccess), ant.AlertIconContent(func() {
			ant.Icon(ant.Search, ant.IconSizeDIP(iconSize))
		}))
	defer contentTT.Close()
	if !bytes.Equal(contentImg, customImg) {
		t.Error("AlertIconContent 里未显式指定颜色的 Icon 应继承级别语义色，与 AlertIcon(ant.Search) 同图")
	}
	if !alertTestHasColor(contentTT, iconR, success, 12) {
		t.Error("AlertIconContent 应继承 Success 语义色")
	}

	hiddenTT, hiddenImg, _ := alertTestOne(t, false, 480, 160, "保存成功",
		ant.AlertType(ant.StatusSuccess), ant.AlertShowIcon(false))
	defer hiddenTT.Close()
	hiddenCustomTT, hiddenCustomImg, _ := alertTestOne(t, false, 480, 160, "保存成功",
		ant.AlertType(ant.StatusSuccess), ant.AlertShowIcon(false), ant.AlertIcon(ant.Search))
	defer hiddenCustomTT.Close()
	if !bytes.Equal(hiddenImg, hiddenCustomImg) {
		t.Error("AlertShowIcon(false) 时 AlertIcon 应被忽略，画面与无图标一致")
	}
	hiddenTitle := fbuxRect(t, hiddenTT, "保存成功")
	if fbuxAbs(hiddenTitle.X-baseTitle.X) <= 10 {
		t.Errorf("隐藏图标后标题应左移（去掉图标+间距）：hidden.x=%.2f base.x=%.2f", hiddenTitle.X, baseTitle.X)
	}

	const desc = "v0.3.0 已上线到生产环境，回滚请使用上一版本号。"
	descBaseTT, descBaseImg, _ := alertTestOne(t, false, 900, 200, "部署已完成",
		ant.AlertType(ant.StatusSuccess), ant.AlertDescription(desc))
	defer descBaseTT.Close()
	descCustomTT, descCustomImg, _ := alertTestOne(t, false, 900, 200, "部署已完成",
		ant.AlertType(ant.StatusSuccess), ant.AlertDescription(desc), ant.AlertIcon(ant.Search))
	defer descCustomTT.Close()
	if bytes.Equal(descBaseImg, descCustomImg) {
		t.Error("带 description 的自定义图标应替换默认字形")
	}
	if a, b := fbuxRect(t, descBaseTT, "部署已完成"), fbuxRect(t, descCustomTT, "部署已完成"); !alertTestNearRect(a, b, 0.01) {
		t.Errorf("带 description 的自定义图标不应改变 24px 图标槽/标题位置：base=%+v custom=%+v", a, b)
	}
	if a, b := fbuxRect(t, descBaseTT, desc), fbuxRect(t, descCustomTT, desc); !alertTestNearRect(a, b, 0.01) {
		t.Errorf("带 description 的自定义图标不应改变描述位置：base=%+v custom=%+v", a, b)
	}
}

// TestAlertIconContentColorOverrideAndPrecedence：AlertIconContent 的图标
// 继承语义色（未显式着色）；内容节点自己指定颜色时覆盖语义色（调用方控制）；
// AlertIcon 与 AlertIconContent 同时设置时后传者生效。
func TestAlertIconContentColorOverrideAndPrecedence(t *testing.T) {
	refTT, refImg, th := alertTestOne(t, false, 480, 160, "连接失败", ant.AlertType(ant.StatusError))
	defer refTT.Close()
	iconSize := th.FontSize
	iconR := alertTestIconRegion(fbuxRect(t, refTT, "连接失败"), th)
	if !alertTestHasColor(refTT, iconR, th.Danger, 2) {
		t.Error("默认 Error 图标槽应含 Danger 语义色（测试区域/主题基准）")
	}

	semTT, semImg, _ := alertTestOne(t, false, 480, 160, "连接失败",
		ant.AlertType(ant.StatusError), ant.AlertIconContent(func() {
			ant.Icon(ant.Search, ant.IconSizeDIP(iconSize))
		}))
	defer semTT.Close()
	if !alertTestHasColor(semTT, iconR, th.Danger, 12) {
		t.Error("AlertIconContent 未显式指定颜色时应继承 Error 的 Danger 语义色")
	}
	svgTT, svgImg, _ := alertTestOne(t, false, 480, 160, "连接失败",
		ant.AlertType(ant.StatusError), ant.AlertIcon(ant.Search))
	defer svgTT.Close()
	if !bytes.Equal(semImg, svgImg) {
		t.Error("AlertIconContent(Icon(Search)) 与 AlertIcon(ant.Search) 应同图（同语义色/同尺寸）")
	}

	purple := s.Hex("#7c3aed")
	ovTT, ovImg, _ := alertTestOne(t, false, 480, 160, "连接失败",
		ant.AlertType(ant.StatusError), ant.AlertIconContent(func() {
			ui.Box().Style(s.Width(iconSize), s.Height(iconSize), s.Background(purple))
		}))
	defer ovTT.Close()
	if bytes.Equal(ovImg, refImg) {
		t.Error("AlertIconContent 显式自定义色应改变画面")
	}
	if !alertTestHasColor(ovTT, iconR, purple, 2) {
		t.Error("AlertIconContent 内容节点显式 purple 应覆盖语义色并实际绘制")
	}
	if alertTestHasColor(ovTT, iconR, th.Danger, 2) {
		t.Error("显式自定义色的图标区域不应再出现 Danger 语义色")
	}

	closeContent := func() { ant.Icon(ant.Close, ant.IconSizeDIP(iconSize)) }
	closeTT, closeImg, _ := alertTestOne(t, false, 480, 160, "连接失败",
		ant.AlertType(ant.StatusError), ant.AlertIconContent(closeContent))
	defer closeTT.Close()
	abTT, abImg, _ := alertTestOne(t, false, 480, 160, "连接失败",
		ant.AlertType(ant.StatusError), ant.AlertIcon(ant.Search), ant.AlertIconContent(closeContent))
	defer abTT.Close()
	baTT, baImg, _ := alertTestOne(t, false, 480, 160, "连接失败",
		ant.AlertType(ant.StatusError), ant.AlertIconContent(closeContent), ant.AlertIcon(ant.Search))
	defer baTT.Close()
	if !bytes.Equal(abImg, closeImg) {
		t.Error("AlertIcon 后传 AlertIconContent 时后者应生效")
	}
	if !bytes.Equal(baImg, svgImg) {
		t.Error("AlertIconContent 后传 AlertIcon 时后者应生效")
	}
}

// TestAlertCloseIconCustomFallbackAndVisibility：自定义 closeIcon 仅在
// AlertClosable() 时生效，仍保留关闭按钮角色/名称/边界与标题位置；空串/非法
// SVG 回退默认 Close；自定义关闭图形只画在关闭按钮框内（不额外再画默认叉号——
// 用小方块图形验证按钮内墨迹远少于默认叉号）且 AlertCloseIconContent 可复现
// 同样图形；未 closable 时 AlertCloseIcon 完全无效。
func TestAlertCloseIconCustomFallbackAndVisibility(t *testing.T) {
	const title = "可关闭提示"
	plainTT, plainImg, _ := alertTestOne(t, false, 480, 160, title)
	defer plainTT.Close()
	baseTT, baseImg, th := alertTestOne(t, false, 480, 160, title, ant.AlertClosable())
	defer baseTT.Close()
	baseClose, ok := fbuxCloseBounds(baseTT)
	if !ok {
		t.Fatal("找不到默认关闭按钮")
	}
	if _, ok := baseTT.AccessByRole(ui.RoleButton, ant.CurrentLocale().Close); !ok {
		t.Fatal("默认关闭按钮缺少 RoleButton/名称")
	}

	invTT, invImg, _ := alertTestOne(t, false, 480, 160, title,
		ant.AlertClosable(), ant.AlertCloseIcon("<svg xmlns=\"http://www.w3.org/2000/svg\"><path d=\"M0"))
	defer invTT.Close()
	emptyTT, emptyImg, _ := alertTestOne(t, false, 480, 160, title,
		ant.AlertClosable(), ant.AlertCloseIcon(""))
	defer emptyTT.Close()
	if !bytes.Equal(invImg, baseImg) {
		t.Error("非法 closeIcon SVG 应逐像素回退默认 Close")
	}
	if !bytes.Equal(emptyImg, baseImg) {
		t.Error("空串 AlertCloseIcon 应逐像素回退默认 Close")
	}

	customTT, customImg, _ := alertTestOne(t, false, 480, 160, title,
		ant.AlertClosable(), ant.AlertCloseIcon(ant.Search))
	defer customTT.Close()
	if bytes.Equal(customImg, baseImg) {
		t.Error("合法 AlertCloseIcon(ant.Search) 应替换默认叉号")
	}
	if !alertTestNearRect(fbuxRect(t, customTT, title), fbuxRect(t, baseTT, title), 0.01) {
		t.Error("自定义关闭图标不应改变标题位置")
	}
	customClose, ok := fbuxCloseBounds(customTT)
	if !ok || !alertTestNearRect(customClose, baseClose, 0.01) {
		t.Errorf("自定义 closeIcon 应保留关闭按钮边界：ok=%v custom=%+v base=%+v", ok, customClose, baseClose)
	}
	if _, ok := customTT.AccessByRole(ui.RoleButton, ant.CurrentLocale().Close); !ok {
		t.Error("自定义 closeIcon 仍应暴露 RoleButton 名称「关闭」")
	}
	w, h := 480, 160
	x0, y0, x1, y1, ok := alertTestDiffBBox(baseImg, customImg, w, h)
	if !ok {
		t.Fatal("自定义 closeIcon 图像应发生变化")
	}
	if x0 < int(baseClose.X)-1 || y0 < int(baseClose.Y)-1 ||
		x1 > int(baseClose.X+baseClose.W)+1 || y1 > int(baseClose.Y+baseClose.H)+1 {
		t.Errorf("自定义 closeIcon 的像素差异应只在关闭按钮矩形内：diff=(%d,%d)-(%d,%d) close=%+v", x0, y0, x1, y1, baseClose)
	}

	// 小方块自定义图形：验证按钮内没有额外的默认叉号墨迹。
	const tinySquare = `<svg xmlns="http://www.w3.org/2000/svg" fill="currentColor" viewBox="0 0 24 24"><path d="M9 9h6v6H9z"/></svg>`
	tinyTT, tinyImg, _ := alertTestOne(t, false, 480, 160, title,
		ant.AlertClosable(), ant.AlertCloseIcon(tinySquare))
	defer tinyTT.Close()
	bg := ant.BgColor(th, th.Accent)
	inkCount := func(img []byte, r ui.Rect) int {
		n := 0
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				i := (y*w + x) * 4
				if !fbuxNearRGB(img[i], img[i+1], img[i+2], bg, 6) {
					n++
				}
			}
		}
		return n
	}
	baseInk := inkCount(baseImg, baseClose)
	tinyInk := inkCount(tinyImg, baseClose)
	if baseInk < 20 {
		t.Fatalf("默认关闭叉号墨迹像素过少（%d），测试阈值失效", baseInk)
	}
	if tinyInk == 0 || tinyInk >= baseInk/2 {
		t.Errorf("自定义小方块图形墨迹=%d，默认叉号=%d：不应在自定义图形之外再画默认叉号", tinyInk, baseInk)
	}

	contentTT, contentImg, _ := alertTestOne(t, false, 480, 160, title,
		ant.AlertClosable(), ant.AlertCloseIconContent(func() {
			ant.Icon(ant.Search, ant.IconSizeDIP(th.Space(3)))
		}))
	defer contentTT.Close()
	if !bytes.Equal(contentImg, customImg) {
		t.Error("AlertCloseIconContent(Icon(Search, 12)) 应与 AlertCloseIcon(ant.Search) 同图")
	}

	ignoredTT, ignoredImg, _ := alertTestOne(t, false, 480, 160, title,
		ant.AlertCloseIcon(ant.Search))
	defer ignoredTT.Close()
	if !bytes.Equal(ignoredImg, plainImg) {
		t.Error("未传 AlertClosable() 时 AlertCloseIcon 不应生效（应与普通 Alert 同图）")
	}
	for _, a := range ignoredTT.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == ant.CurrentLocale().Close {
			t.Error("未传 AlertClosable() 时不应出现关闭按钮")
		}
	}
}

// TestAlertCloseIconClickMotionAndAfterCloseOrder：自定义 closeIcon + OnClose +
// AfterClose：点击当刻只触发 OnClose，300ms 退场期间重复点击不重复触发；
// 退场结束移除后才触发 AfterClose 一次；ReduceMotion 下无动画，关闭立即完成，
// 在 OnClose 返回后立即触发 AfterClose 一次且不请求帧；两者顺序都是
// OnClose → AfterClose。
func TestAlertCloseIconClickMotionAndAfterCloseOrder(t *testing.T) {
	const title = "即将关闭"
	t.Run("motion-order", func(t *testing.T) {
		var events []string
		tt, _, _ := alertTestOne(t, false, 480, 180, title,
			ant.AlertClosable(), ant.AlertCloseIcon(ant.Search),
			ant.AlertOnClose(func() { events = append(events, "onClose") }),
			ant.AlertAfterClose(func() { events = append(events, "afterClose") }),
		)
		defer tt.Close()
		closeR, ok := fbuxCloseBounds(tt)
		if !ok {
			t.Fatal("找不到自定义图标关闭按钮")
		}
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("点击关闭失败：%v", err)
		}
		if len(events) != 1 || events[0] != "onClose" {
			t.Fatalf("点击当刻事件=%v，want [onClose]", events)
		}
		if !tt.HasText(title) {
			t.Error("退场动画中途不应提前移除")
		}
		if !tt.FrameRequested() {
			t.Error("点击关闭应请求退场动画帧")
		}
		// 在途重复点击关闭（按钮仍保留绘制）不得重复回调。
		tt.ClickAt(ui.Point{X: closeR.X + closeR.W/2, Y: closeR.Y + closeR.H/2})
		if len(events) != 1 {
			t.Errorf("退场途中重复点击关闭触发额外回调：events=%v", events)
		}
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		if len(events) != 1 {
			t.Errorf("200ms 时 AlertAfterClose 不应提前触发：events=%v", events)
		}
		if !tt.HasText(title) {
			t.Error("200ms 时退场尚未结束，提示不应提前移除")
		}
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if len(events) != 2 || events[0] != "onClose" || events[1] != "afterClose" {
			t.Errorf("退场结束回调顺序=%v，want [onClose afterClose]", events)
		}
		if tt.HasText(title) {
			t.Error("300ms 退场结束后提示仍未移除")
		}
		if tt.FrameRequested() {
			t.Error("退场结束后仍请求帧")
		}
	})
	t.Run("reduce-motion-order", func(t *testing.T) {
		var events []string
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
				ant.Alert(title,
					ant.AlertClosable(), ant.AlertCloseIcon(ant.Search),
					ant.AlertOnClose(func() { events = append(events, "onClose") }),
					ant.AlertAfterClose(func() { events = append(events, "afterClose") }),
				)
			})
		}, 480, 180)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.SetReduceMotion(true)
		tt.Frame()
		tt.Frame()
		if err := tt.Click("关闭"); err != nil {
			t.Fatalf("ReduceMotion 点击关闭失败：%v", err)
		}
		if len(events) != 2 || events[0] != "onClose" || events[1] != "afterClose" {
			t.Errorf("ReduceMotion 关闭事件顺序=%v，want [onClose afterClose]", events)
		}
		if tt.HasText(title) {
			t.Error("ReduceMotion 下关闭应立即移除提示")
		}
		if tt.FrameRequested() {
			t.Error("ReduceMotion 下关闭不应请求退场帧")
		}
	})
}

// TestAlertAfterCloseUnmountCleanupAndReopen：退场途中卸载（父信号把 Alert 从
// ui.Show 移除）会取消 300ms 定时器，AlertAfterClose 不会迟到触发；随后重开
// 一条新的 Alert，关闭仍只触发新实例的回调一次，旧定时器不补发。下方无关内容
// 不受影响。
func TestAlertAfterCloseUnmountCleanupAndReopen(t *testing.T) {
	const title = "可卸载提示"
	show := ui.NewSignal(true)
	var events []string
	tt, _ := alertTestShot(t, false, 480, 220, func() {
		ui.Show(show, func() {
			ant.Alert(title,
				ant.AlertClosable(),
				ant.AlertOnClose(func() { events = append(events, "onClose") }),
				ant.AlertAfterClose(func() { events = append(events, "afterClose") }),
			)
		})
		ui.Text("下方内容")
	})
	defer tt.Close()
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("第一次点击关闭失败：%v", err)
	}
	if len(events) != 1 || events[0] != "onClose" {
		t.Fatalf("第一次点击后事件=%v，want [onClose]", events)
	}
	show.Set(false)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if len(events) != 1 {
		t.Errorf("退场途中卸载后 AlertAfterClose 迟到触发：events=%v", events)
	}
	if tt.HasText(title) {
		t.Error("卸载后 Alert 仍显示")
	}
	if !tt.HasText("下方内容") {
		t.Error("下方内容不应随 Alert 卸载消失")
	}

	show.Set(true)
	tt.Frame()
	tt.Frame()
	if !tt.HasText(title) {
		t.Fatal("重开后新 Alert 未显示")
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("重开后点击关闭失败：%v", err)
	}
	if len(events) != 2 || events[1] != "onClose" {
		t.Fatalf("重开后点击事件=%v，want [onClose onClose]", events)
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if len(events) != 3 || events[2] != "afterClose" {
		t.Errorf("重开后的关闭收束完成事件=%v，want 末尾单个 afterClose", events)
	}
	if tt.HasText(title) {
		t.Error("重开后的 Alert 退场结束仍未移除")
	}
	if !tt.HasText("下方内容") {
		t.Error("下方内容不应消失")
	}
}

// TestAlertVariantFilledOnlyHidesBorder：与 antd 6.7.2 alert/style 的
// `&-filled { borderColor: transparent }` 一致——outlined/filled 的差异只在
// 1px 边框：同一 type 的整图差异包围盒正是 Alert 外沿，内部（标题/描述/图标/
// 关闭按钮/底色）逐字节相同；边框像素 outlined≈BorderColor(token)、
// filled≈BgColor(token)，且两侧、上下中点均成立；几何（标题/描述/关闭边界）
// 不变。浅/暗 × info/success/warning/error 共 8 组均验证。
func TestAlertVariantFilledOnlyHidesBorder(t *testing.T) {
	types := []struct {
		name string
		typ  ant.Status
	}{
		{"info", ant.StatusInfo},
		{"success", ant.StatusSuccess},
		{"warning", ant.StatusWarning},
		{"error", ant.StatusError},
	}
	for _, dark := range []bool{false, true} {
		themeName := "light"
		if dark {
			themeName = "dark"
		}
		for _, tc := range types {
			t.Run(themeName+"/"+tc.name, func(t *testing.T) {
				opts := func(v ant.AlertVariantKind) []ant.AlertOption {
					return []ant.AlertOption{
						ant.AlertType(tc.typ),
						ant.AlertDescription("说明文字"),
						ant.AlertClosable(),
						ant.AlertVariant(v),
					}
				}
				oTT, oImg, th := alertTestOne(t, dark, 480, 200, "变体提示", opts(ant.AlertVariantOutlined)...)
				defer oTT.Close()
				fTT, fImg, _ := alertTestOne(t, dark, 480, 200, "变体提示", opts(ant.AlertVariantFilled)...)
				defer fTT.Close()

				base := alertTestStatusColor(th, tc.typ)
				wantBorder := ant.BorderColor(th, base)
				wantBg := ant.BgColor(th, base)
				// 暗色 info 的 colorInfoBg 与 colorInfoBorder 同为 #15325b
				// （palette.go 的暗色色板），此时“隐藏边框”前后边缘同色；
				// 仍逐边验证像素等于各自 token，只在两个 token 不同时要求差异像素。
				borderVsBg := wantBorder.R != wantBg.R || wantBorder.G != wantBg.G || wantBorder.B != wantBg.B

				w, h := 480, 200
				x0, y0, x1, y1, ok := alertTestDiffBBox(oImg, fImg, w, h)
				if !ok {
					t.Fatal("outlined 与 filled 应至少有边框像素差异")
				}
				if x0 != 24 || x1 != w-24-1 || y0 != 24 || y1 <= y0 {
					t.Errorf("差异应恰好覆盖整条 Alert 外沿：diff=(%d,%d)-(%d,%d)", x0, y0, x1, y1)
				}
				if !alertTestSameInside(oImg, fImg, w, x0+4, y0+4, x1-4, y1-4) {
					t.Error("outlined/filled 除边框及圆角抗锯齿外内部应逐字节相同（文字/图标/关闭/底色不变）")
				}
				checkEdge := func(label string, x, y int) {
					t.Helper()
					or, og, ob := fbuxPixel(oTT, float32(x), float32(y))
					fr, fg, fb := fbuxPixel(fTT, float32(x), float32(y))
					if !fbuxNearRGB(or, og, ob, wantBorder, 2) {
						t.Errorf("%s outlined 边框像素 rgb(%d,%d,%d) 应≈BorderColor rgb(%d,%d,%d)", label, or, og, ob, wantBorder.R, wantBorder.G, wantBorder.B)
					}
					if !fbuxNearRGB(fr, fg, fb, wantBg, 2) {
						t.Errorf("%s filled 边缘像素 rgb(%d,%d,%d) 应≈BgColor rgb(%d,%d,%d)", label, fr, fg, fb, wantBg.R, wantBg.G, wantBg.B)
					}
					if borderVsBg && or == fr && og == fg && ob == fb {
						t.Errorf("%s outlined/filled 边缘像素应不同（边框确实被隐藏）", label)
					}
				}
				xm, ym := (x0+x1)/2, (y0+y1)/2
				checkEdge("左", x0, ym)
				checkEdge("右", x1, ym)
				checkEdge("上", xm, y0)
				checkEdge("下", xm, y1)

				// 上内边距中的纯底色区域两侧应同为 BgColor。
				br, bg, bb := fbuxPixel(oTT, float32(xm), float32(y0+10))
				fr, fg, fb := fbuxPixel(fTT, float32(xm), float32(y0+10))
				if !fbuxNearRGB(br, bg, bb, wantBg, 2) || !fbuxNearRGB(fr, fg, fb, wantBg, 2) {
					t.Errorf("outlined/filled 底色应保持 BgColor：outlined=(%d,%d,%d) filled=(%d,%d,%d)", br, bg, bb, fr, fg, fb)
				}
				// 几何与 close 位置不变。
				if a, b := fbuxRect(t, oTT, "变体提示"), fbuxRect(t, fTT, "变体提示"); !alertTestNearRect(a, b, 0.01) {
					t.Errorf("filled 不应改变标题位置：outlined=%+v filled=%+v", a, b)
				}
				if a, b := fbuxRect(t, oTT, "说明文字"), fbuxRect(t, fTT, "说明文字"); !alertTestNearRect(a, b, 0.01) {
					t.Errorf("filled 不应改变描述位置：outlined=%+v filled=%+v", a, b)
				}
				oc, okO := fbuxCloseBounds(oTT)
				fc, okF := fbuxCloseBounds(fTT)
				if !okO || !okF || !alertTestNearRect(oc, fc, 0.01) {
					t.Errorf("filled 不应改变关闭按钮边界：outlined=%+v filled=%+v", oc, fc)
				}
			})
		}
	}
}

// TestAlertBannerOverridesVariant：banner 的 `.ant-alert-banner { border: 0
// !important }` 优先于 variant——banner 未传 variant / outlined / filled 三者
// 逐字节同图，左缘首像素为 BgColor（无边框）；常规 Alert outlined 左缘是
// BorderColor、filled 是 BgColor。banner 与常规填充/描边画面均不同。
func TestAlertBannerOverridesVariant(t *testing.T) {
	const title = "横幅提示"
	baseTT, baseImg, th := alertTestOne(t, false, 480, 200, title,
		ant.AlertType(ant.StatusWarning), ant.AlertBanner())
	defer baseTT.Close()
	oTT, oImg, _ := alertTestOne(t, false, 480, 200, title,
		ant.AlertType(ant.StatusWarning), ant.AlertBanner(), ant.AlertVariant(ant.AlertVariantOutlined))
	defer oTT.Close()
	fTT, fImg, _ := alertTestOne(t, false, 480, 200, title,
		ant.AlertType(ant.StatusWarning), ant.AlertBanner(), ant.AlertVariant(ant.AlertVariantFilled))
	defer fTT.Close()
	roTT, roImg, _ := alertTestOne(t, false, 480, 200, title,
		ant.AlertType(ant.StatusWarning), ant.AlertVariant(ant.AlertVariantOutlined))
	defer roTT.Close()
	rfTT, rfImg, _ := alertTestOne(t, false, 480, 200, title,
		ant.AlertType(ant.StatusWarning), ant.AlertVariant(ant.AlertVariantFilled))
	defer rfTT.Close()

	if !bytes.Equal(baseImg, oImg) || !bytes.Equal(baseImg, fImg) {
		t.Error("banner 下未传/outlined/filled 应逐字节同图（border:0 !important 优先）")
	}
	if bytes.Equal(baseImg, roImg) {
		t.Error("banner 画面不应与常规 outlined 相同")
	}
	if bytes.Equal(baseImg, rfImg) {
		t.Error("banner 画面不应与常规 filled 相同")
	}
	if bytes.Equal(roImg, rfImg) {
		t.Error("常规 outlined 与 filled 应有边框差异")
	}
	warn := alertTestStatusColor(th, ant.StatusWarning)
	wantBg := ant.BgColor(th, warn)
	wantBorder := ant.BorderColor(th, warn)
	tR := fbuxRect(t, baseTT, title)
	bgR, bgG, bgB := fbuxPixel(baseTT, 24, tR.Y+tR.H/2)
	if !fbuxNearRGB(bgR, bgG, bgB, wantBg, 2) {
		t.Errorf("banner 左缘首像素 rgb(%d,%d,%d) 应为 BgColor（无边框）rgb(%d,%d,%d)", bgR, bgG, bgB, wantBg.R, wantBg.G, wantBg.B)
	}
	oT := fbuxRect(t, oTT, title)
	or, og, ob := fbuxPixel(oTT, 24, oT.Y+oT.H/2)
	if !fbuxNearRGB(or, og, ob, wantBg, 2) {
		t.Errorf("banner+outlined 左缘首像素应为 BgColor（banner 覆盖边框）：rgb(%d,%d,%d)", or, og, ob)
	}
	roT := fbuxRect(t, roTT, title)
	rr, rg, rb := fbuxPixel(roTT, 24, roT.Y+roT.H/2)
	if !fbuxNearRGB(rr, rg, rb, wantBorder, 2) {
		t.Errorf("常规 outlined 左缘首像素应为 BorderColor：rgb(%d,%d,%d) want=(%d,%d,%d)", rr, rg, rb, wantBorder.R, wantBorder.G, wantBorder.B)
	}
	rfT := fbuxRect(t, rfTT, title)
	fr, fg, fb := fbuxPixel(rfTT, 24, rfT.Y+rfT.H/2)
	if !fbuxNearRGB(fr, fg, fb, wantBg, 2) {
		t.Errorf("常规 filled 左缘首像素应为 BgColor：rgb(%d,%d,%d)", fr, fg, fb)
	}
}

// TestAlertVariantKeepsCustomIconColors：Error + 自定义实心方形 AlertIcon
// 在 outlined/filled 下都沿用 Danger 语义色；内部（含该图标）除边框外相同。
// AlertIconContent 里调用方显式指定的 purple 在两种 variant 下都覆盖语义色
// 并实际绘制，不会退回 Danger。
func TestAlertVariantKeepsCustomIconColors(t *testing.T) {
	const squareSVG = `<svg xmlns="http://www.w3.org/2000/svg" fill="currentColor" viewBox="0 0 16 16"><path d="M2 2h12v12H2z"/></svg>`
	const title = "连接失败"
	iconOpts := func(v ant.AlertVariantKind) []ant.AlertOption {
		return []ant.AlertOption{
			ant.AlertType(ant.StatusError),
			ant.AlertIcon(squareSVG),
			ant.AlertClosable(),
			ant.AlertVariant(v),
		}
	}
	oTT, oImg, th := alertTestOne(t, false, 480, 180, title, iconOpts(ant.AlertVariantOutlined)...)
	defer oTT.Close()
	fTT, fImg, _ := alertTestOne(t, false, 480, 180, title, iconOpts(ant.AlertVariantFilled)...)
	defer fTT.Close()
	iconR := alertTestIconRegion(fbuxRect(t, oTT, title), th)
	if !alertTestHasColor(oTT, iconR, th.Danger, 2) {
		t.Error("outlined 下 AlertIcon 自定义图标应沿用 Danger 语义色")
	}
	if !alertTestHasColor(fTT, iconR, th.Danger, 2) {
		t.Error("filled 下 AlertIcon 自定义图标应仍沿用 Danger 语义色")
	}
	w, h := 480, 180
	x0, y0, x1, y1, ok := alertTestDiffBBox(oImg, fImg, w, h)
	if !ok {
		t.Fatal("自定义图标下 outlined/filled 仍应有边框差异")
	}
	if x0 != 24 || y0 != 24 || x1 != w-25 {
		t.Errorf("自定义图标下 outlined/filled 差异应只在边框：diff=(%d,%d)-(%d,%d)", x0, y0, x1, y1)
	}
	if !alertTestSameInside(oImg, fImg, w, x0+4, y0+4, x1-4, y1-4) {
		t.Error("自定义图标下 outlined/filled 内部（含语义色图标）应逐字节相同")
	}

	purple := s.Hex("#7c3aed")
	iconSize := th.FontSize
	contentOpts := func(v ant.AlertVariantKind) []ant.AlertOption {
		return []ant.AlertOption{
			ant.AlertType(ant.StatusError),
			ant.AlertIconContent(func() {
				ui.Box().Style(s.Width(iconSize), s.Height(iconSize), s.Background(purple))
			}),
			ant.AlertVariant(v),
		}
	}
	ocTT, _, _ := alertTestOne(t, false, 480, 180, title, contentOpts(ant.AlertVariantOutlined)...)
	defer ocTT.Close()
	fcTT, _, _ := alertTestOne(t, false, 480, 180, title, contentOpts(ant.AlertVariantFilled)...)
	defer fcTT.Close()
	for _, one := range []struct {
		name string
		tt   *ui.Tester
	}{{"outlined", ocTT}, {"filled", fcTT}} {
		r := alertTestIconRegion(fbuxRect(t, one.tt, title), th)
		if !alertTestHasColor(one.tt, r, purple, 2) {
			t.Errorf("%s 下 AlertIconContent 显式 purple 应生效并绘制", one.name)
		}
		if alertTestHasColor(one.tt, r, th.Danger, 2) {
			t.Errorf("%s 下 AlertIconContent 显式 purple 不应再出现 Danger 语义色", one.name)
		}
	}
}
