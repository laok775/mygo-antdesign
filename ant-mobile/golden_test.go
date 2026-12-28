package antmobile

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal/golden"
)

// combo 亮暗组合（移动端只有 2 组合，无紧凑密度——docs/design/16 §5.3）。
type mobileCombo struct {
	name string
	tok  *MobileToken
}

var mobileCombos = []mobileCombo{
	{"light", Light()},
	{"dark", Dark()},
}

// TestMobileScreenshots 生成 / 比对移动端逐示例截图基线（2 组合）。
// 基线目录 samples/testdata/golden/mobile/，命名沿用 ASCII 规则；
// 基线平台（manifest 记录的 windows/amd64）逐字节比对；其他平台默认只渲染
// 不比对（与桌面 golden 同约定），设置 GOLDEN_TOLERANCE 时改用像素容差比对。
// 调试：MOBILE_GOLDEN_OUT 换输出目录，MOBILE_GOLDEN_ONLY 过滤用例名。
func TestMobileScreenshots(t *testing.T) {
	if os.Getenv("MOBILE_GOLDEN_SKIP") != "" {
		t.Skip("MOBILE_GOLDEN_SKIP")
	}
	dir := filepath.Join("..", "samples", "testdata", "golden", "mobile")
	if v := os.Getenv("MOBILE_GOLDEN_OUT"); v != "" {
		dir = v
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(dir, "manifest.json")
	m, hasManifest := readMobileManifest(manifestPath)
	otherPlatform := hasManifest && (m.GOOS != runtime.GOOS || m.GOARCH != runtime.GOARCH)
	crossPlatform := os.Getenv("GOLDEN_TOLERANCE") != ""

	type shot struct {
		name string
		view func()
		w, h float32
	}
	shots := []shot{
		{"button", func() {
			ui.Column().Style(st.Gap(0)).Children(func() {
				Button("主要按钮", ButtonColor(ColorPrimary))
				Button("次要", ButtonFill(FillOutline))
				Button("禁用", ButtonDisabled(true))
			})
		}, 220, 180},
		{"tag-badge", func() {
			ui.Row().Style(st.Gap(0)).Children(func() {
				Tag("标签", TagColor(ColorPrimary))
				Tag("成功", TagColor(ColorSuccess), TagRound(true))
				Badge("5")
			})
		}, 240, 80},
		{"list", func() {
			List([]ListItem{
				{Title: "订单详情", Extra: "查看", Arrow: true},
				{Title: "收货地址"},
			}, ListHeader("分组"))
		}, 320, 180},
		{"switch-checkbox", func() {
			ui.Column().Style(st.Gap(0)).Children(func() {
				Switch(ui.NewSignal(true))
				Checkbox(ui.NewSignal(true), "选项")
			})
		}, 220, 120},
		{"input", func() {
			Input(ui.NewSignal(""), InputPlaceholder("请输入"))
		}, 240, 60},
		{"dialog", func() {
			Dialog(ui.NewSignal(true), "提示", DialogContent("确定删除吗？"))
		}, 390, 260},
		{"progress", func() {
			ui.Column().Style(st.Gap(0)).Children(func() {
				ProgressBar(ui.NewSignal[float32](72), ProgressBarText(true))
				ProgressCircle(ui.NewSignal[float32](72))
			})
		}, 240, 160},
		{"empty-result", func() {
			ui.Column().Style(st.Gap(0)).Children(func() {
				Empty()
				Result("提交成功")
			})
		}, 300, 380},
		// ---- 以下为增量新增的固定像素基线（仍为 2 主题）----
		// 只追加在末尾、不改旧 8 组；新增 shot 均固定日期 / 初始状态，
		// 不依赖 time.Now()、随机数或持续动画。
		{"date-picker-view", func() {
			DatePickerView(ui.NewSignal(time.Date(2025, 6, 15, 0, 0, 0, 0, time.Local)),
				DatePickerMin(time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local)),
				DatePickerMax(time.Date(2026, 12, 31, 0, 0, 0, 0, time.Local)))
		}, 390, 240},
		{"form", func() {
			Form([]FormItemConfig{
				{Label: "姓名", Required: true, Help: "与证件保持一致",
					Child: func() { Input(ui.NewSignal("张三"), InputPlaceholder("请输入姓名")) }},
				{Label: "手机号", Help: "用于接收订单通知",
					Child: func() { Input(ui.NewSignal("13800000000"), InputPlaceholder("请输入手机号")) }},
				{Label: "邮箱", Invalid: true, InvalidText: "邮箱格式不正确",
					Child: func() { Input(ui.NewSignal("abc@"), InputPlaceholder("请输入邮箱")) }},
			},
				FormHeader("收货信息"),
				FormFooter(func() {
					Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
				}))
		}, 390, 340},
		{"calendar", func() {
			day := time.Date(2025, 6, 15, 0, 0, 0, 0, time.Local)
			Calendar(ui.NewSignal(day), CalendarToday(day))
		}, 390, 380},
		{"popup", func() {
			Popup(ui.NewSignal(true), func() {
				ui.Column().Style(st.Width(st.Fill), st.Padding(dip16), st.Gap(dip8)).Children(func() {
					ui.Text("确认删除该商品？").Style(st.FontSize(18), st.FontWeight(700))
					ui.Text("删除后无法恢复，请谨慎操作。")
					ui.Row().Style(st.Width(st.Fill), st.Gap(dip8), st.Justify(st.End)).Children(func() {
						Button("取消", ButtonFill(FillOutline))
						Button("删除", ButtonColor(ColorDanger))
					})
				})
			}, PopupShowCloseIcon(true))
		}, 390, 300},
		{"tabs", func() {
			cur := ui.NewSignal(0)
			Tabs(cur, []string{"首页", "订单", "我的"},
				TabsContent(func(i int) {
					ui.Text([]string{"首页内容", "订单内容", "我的内容"}[i])
				}))
		}, 390, 160},
		{"slider", func() {
			ui.Column().Style(st.Gap(0)).Children(func() {
				Slider(ui.NewSignal(40.0), SliderRange(0, 100), SliderStep(10), SliderTicks(true))
				Slider(ui.NewSignal(70.0), SliderRange(0, 100))
			})
		}, 320, 90},
		{"stepper", func() {
			ui.Column().Style(st.Gap(dip8)).Children(func() {
				Stepper(ui.NewSignal(1.0), StepperRange(0, 10), StepperStep(1), StepperAriaLabel("数量"))
				Stepper(ui.NewSignal(2.5), StepperRange(0, 10), StepperStep(0.5), StepperDigits(2), StepperAriaLabel("重量"))
				Stepper(ui.NewSignal(8.0), StepperDisabled(true), StepperRange(0, 10), StepperAriaLabel("库存"))
			})
		}, 280, 110},
		{"image-uploader", func() {
			const thumbA = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="80" viewBox="0 0 80 80"><rect width="80" height="80" fill="#1677ff"/><circle cx="40" cy="40" r="22" fill="#ffffff"/></svg>`
			const thumbB = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="80" viewBox="0 0 80 80"><rect width="80" height="80" fill="#52c41a"/><rect x="18" y="18" width="44" height="44" fill="#ffffff"/></svg>`
			items := ui.NewSignalFunc([]ImageUploadItem{
				{ID: "photo-1", URL: thumbA},
				{ID: "photo-2", URL: thumbB, Failed: true},
				{ID: "photo-3", URL: thumbA},
			}, nil)
			ImageUploader(items, ImageUploaderColumns(3))
		}, 300, 200},
		{"selector-checklist", func() {
			ui.Column().Style(st.Width(st.Fill), st.Padding(dip12), st.Gap(dip8)).Children(func() {
				Selector(ui.NewSignal(0), []string{"标准配送", "次日达", "门店自提"}, SelectorColumns(3))
				CheckList(ui.NewSet(0, 2), []string{"短信通知", "电话通知", "不通知"},
					CheckListHeader("通知方式"), CheckListMultiple(true))
			})
		}, 390, 280},
		{"searchbar-nav-card", func() {
			ui.Column().Style(st.Width(st.Fill)).Children(func() {
				NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"))
				ui.Column().Style(st.Padding(dip12), st.Gap(dip12)).Children(func() {
					SearchBar(ui.NewSignal(""), SearchBarPlaceholder("搜索商品"))
					Card(func() {
						ui.Text("预计明日送达")
					},
						CardTitle("订单 A20250615"), CardSubtitle("已支付"), CardExtra("更多"),
						CardFooter("共 2 件商品"))
				})
			})
		}, 390, 300},
	}

	only := os.Getenv("MOBILE_GOLDEN_ONLY")
	wrote := false
	for _, s := range shots {
		if only != "" && !containsFold(s.name, only) {
			continue
		}
		for _, cb := range mobileCombos {
			name := golden.ControlFile("mobile-"+s.name, 0, cb.name)
			path := filepath.Join(dir, name)
			frame := renderMobile(t, s.view, cb.tok, s.w, s.h)
			want, readErr := os.ReadFile(path)
			// 非基线平台：默认只渲染不比对；GOLDEN_TOLERANCE 时做像素容差比对。
			if otherPlatform {
				if !crossPlatform || readErr != nil {
					continue
				}
				rep, err := golden.Compare(want, frame, golden.FromEnvAutoHeight())
				if err != nil {
					t.Fatalf("跨平台比对 %s 失败: %v", path, err)
				}
				if !rep.OK {
					t.Errorf("移动端截图跨平台容差比对未通过：%s（%s；如为预期改动，在基线平台重新生成）", path, rep)
				}
				continue
			}
			if readErr != nil {
				if !os.IsNotExist(readErr) {
					t.Fatalf("读取移动端基线 %s 失败: %v", path, readErr)
				}
				// 基线平台首次生成。
				if err := os.WriteFile(path, frame, 0o644); err != nil {
					t.Fatal(err)
				}
				wrote = true
				continue
			}
			// 基线平台逐字节比对（与桌面 Gallery 基线同一严格度）。
			if !bytes.Equal(want, frame) {
				detail := ""
				if rep, err := golden.Compare(want, frame, golden.Exact); err == nil {
					detail = rep.String()
				}
				t.Errorf("移动端截图与基线不一致：%s（%s；如为预期改动，删除该文件重新生成）", path, detail)
			}
		}
	}
	// 清单只在基线的实际生成/缺失后写入，并记录当前运行平台（不再无条件
	// 写死 windows/amd64）：非基线平台渲染不会污染基线目录与平台来源。
	if wrote || !hasManifest {
		writeMobileManifest(t, manifestPath, len(mobileCombos))
	}
}

// renderMobile 在 Tester 中按 token 渲染一帧并编码 PNG。
func renderMobile(t *testing.T, view func(), tok *MobileToken, w, h float32) []byte {
	t.Helper()
	sub := func() {
		Sub(tok).Children(view)
	}
	tt := ui.NewTester(sub, w, h)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame() // 第二帧：布局稳定
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("编码 PNG 失败: %v", err)
	}
	return buf.Bytes()
}

// mobileManifest 记录移动端基线生成平台与组合数（字段沿用历史大写键名）。
type mobileManifest struct {
	GOOS   string `json:"GOOS"`
	GOARCH string `json:"GOARCH"`
	Combos int    `json:"combos"`
}

// readMobileManifest 读取平台清单；缺失或损坏时返回 ok=false（按首次生成处理）。
func readMobileManifest(path string) (mobileManifest, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return mobileManifest{}, false
	}
	var m mobileManifest
	if err := json.Unmarshal(data, &m); err != nil || m.GOOS == "" || m.GOARCH == "" {
		return mobileManifest{}, false
	}
	return m, true
}

// writeMobileManifest 以当前运行平台写入清单。
func writeMobileManifest(t *testing.T, path string, combos int) {
	t.Helper()
	data, err := json.Marshal(mobileManifest{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Combos: combos})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func containsFold(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOfFold(s, sub) >= 0)
}

func indexOfFold(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if eqFold(s[i:i+len(sub)], sub) {
			return i
		}
	}
	return -1
}

func eqFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
