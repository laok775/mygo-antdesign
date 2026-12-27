package antmobile

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileToastMaskClickableTruePassesPointer(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			Button("显示提示", ButtonOnClick(func() {
				Toast("提示文案", ToastDuration(0), ToastMaskClickable(true))
			})).Style(s.AlignSelf(s.Center))
			Button("背后按钮", ButtonOnClick(func() { clicks++ })).Style(s.AlignSelf(s.Center))
		})
	}, 390, 300)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("显示提示"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for waited := 0; waited < 1500 && tt.Animating(); waited += 50 {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if tt.Animating() {
		t.Fatal("Toast 入场 spring 未稳定")
	}
	rect, ok := tt.Find("提示文案")
	if !ok {
		t.Fatal("未找到 Toast 文案")
	}
	behind, ok := tt.Find("背后按钮")
	if !ok {
		t.Fatal("未找到背后按钮")
	}
	center := behind.Center()
	if center.X < rect.X || center.X > rect.X+rect.W || center.Y < rect.Y || center.Y > rect.Y+rect.H {
		t.Fatalf("测试布局不成立: 背后按钮中心 %+v 不在 Toast 矩形 %+v 内", center, rect)
	}
	if err := tt.Click("背后按钮"); err != nil {
		t.Fatalf("ToastMaskClickable(true) 应保持背后可点击: %v", err)
	}
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("背后按钮点击次数=%d，want 1", clicks)
	}
	if !tt.HasText("提示文案") {
		t.Fatal("穿透不应把 Toast 从文本/读屏树移除")
	}
}

func TestUIUXMobileToastMaskClickableFalseBlocksPointer(t *testing.T) {
	clicks, closed := 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			Button("显示阻隔提示", ButtonOnClick(func() {
				Toast("阻隔提示", ToastDuration(2*time.Second), ToastMaskClickable(false), ToastOnClose(func() { closed++ }))
			})).Style(s.AlignSelf(s.Center))
			Button("遮罩背后按钮", ButtonOnClick(func() { clicks++ })).Style(s.AlignSelf(s.Center))
		})
	}, 390, 300)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	baseline := tt.Image()
	if err := tt.Click("显示阻隔提示"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for waited := 0; waited < 1500 && tt.Animating(); waited += 50 {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if closed != 0 || !tt.HasText("阻隔提示") {
		t.Fatalf("阻隔 Toast 应仍在显示: closed=%d hasText=%v", closed, tt.HasText("阻隔提示"))
	}
	rect, ok := tt.Find("阻隔提示")
	if !ok {
		t.Fatal("未找到阻隔 Toast 文案")
	}
	if rect.W >= 390 || rect.H >= 300 {
		t.Fatalf("RoleStatus 应仍包住卡片而非全屏根: rect=%+v", rect)
	}
	info, ok := tt.AccessByRole(ui.RoleStatus, "阻隔提示")
	if !ok {
		t.Fatal("未找到 Toast RoleStatus")
	}
	if math.Abs(float64(info.Bounds.X-rect.X))+math.Abs(float64(info.Bounds.Y-rect.Y))+
		math.Abs(float64(info.Bounds.W-rect.W))+math.Abs(float64(info.Bounds.H-rect.H)) > 0.01 {
		t.Fatalf("RoleStatus 边界应等于卡片: info=%+v rect=%+v", info.Bounds, rect)
	}
	behind, ok := tt.Find("遮罩背后按钮")
	if !ok {
		t.Fatal("未找到遮罩背后按钮")
	}
	center := behind.Center()
	if center.X < rect.X || center.X > rect.X+rect.W || center.Y < rect.Y || center.Y > rect.Y+rect.H {
		t.Fatalf("测试布局不成立: 背后按钮中心 %+v 不在 Toast 矩形 %+v 内", center, rect)
	}
	baseCorner := baseline.RGBAAt(5, 5)
	openCorner := tt.Image().RGBAAt(5, 5)
	if baseCorner != openCorner {
		t.Fatalf("全屏拦截层不应染色/压暗背景: corner %v → %v", baseCorner, openCorner)
	}
	px, py := int(rect.X)+6, int(rect.Y+rect.H/2)
	if px < 0 || py < 0 || px >= 390 || py >= 300 {
		t.Fatalf("卡片采样越界: (%d,%d)", px, py)
	}
	if tt.Image().RGBAAt(px, py) == baseline.RGBAAt(px, py) {
		t.Fatal("阻隔 Toast 的内层卡片应仍绘制其深色背景")
	}
	if err := tt.Click("遮罩背后按钮"); err == nil {
		t.Fatal("maskClickable=false 时背后按钮不应被点击命中")
	}
	tt.Frame()
	if clicks != 0 {
		t.Fatalf("阻隔期间背后点击次数=%d，want 0", clicks)
	}

	tt.Advance(2 * time.Second)
	tt.Frame()
	for waited := 0; waited < 1500 && tt.Animating(); waited += 50 {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if closed != 1 {
		t.Fatalf("2s 到期 ToastOnClose 次数=%d，want 1", closed)
	}
	if err := tt.Click("遮罩背后按钮"); err != nil {
		t.Fatalf("Toast 到期消失后背后按钮应恢复可点: %v", err)
	}
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("到期后背后按钮点击次数=%d，want 1", clicks)
	}
}

func TestUIUXMobileToastMaskClickableFalsePositions(t *testing.T) {
	for _, tc := range []struct {
		name string
		pos  ToastPosition
		want float32
	}{
		{"top", ToastPositionTop, 60},
		{"center", ToastPositionCenter, 150},
		{"bottom", ToastPositionBottom, 240},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pos := tc.pos
			tt := ui.NewTester(func() {
				Apply(Light())
				Button("显示定位阻隔", ButtonOnClick(func() {
					Toast("定位阻隔", ToastDuration(0), ToastMaskClickable(false), ToastPositionOf(pos))
				}))
			}, 390, 300)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			if err := tt.Click("显示定位阻隔"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			for waited := 0; waited < 1500 && tt.Animating(); waited += 50 {
				tt.Advance(50 * time.Millisecond)
				tt.Frame()
			}
			rect, ok := tt.Find("定位阻隔")
			if !ok {
				t.Fatal("未找到定位 Toast")
			}
			centerY := rect.Y + rect.H/2
			if centerY < tc.want-1.5 || centerY > tc.want+1.5 {
				t.Fatalf("%s 位置 centerY=%.1f，want %.1f（rect=%+v）", tc.name, centerY, tc.want, rect)
			}
			if rect.W >= 390 || rect.H >= 300 {
				t.Fatalf("%s RoleStatus 应仍是卡片而非全屏根: %+v", tc.name, rect)
			}
		})
	}
}

func TestUIUXMobileToastMaskTypeEncoding(t *testing.T) {
	cases := []struct {
		pos  ToastPosition
		kind ToastKind
	}{
		{ToastPositionTop, ToastSuccess},
		{ToastPositionCenter, ToastNone},
		{ToastPositionBottom, ToastLoading},
	}
	for _, tc := range cases {
		plain := toastTypeEncode(tc.pos, tc.kind)
		if got := toastTypeEncodeWithMask(tc.pos, tc.kind, true); got != plain {
			t.Fatalf("maskClickable=true 编码应保持原格式: got %q want %q", got, plain)
		}
		blocked := toastTypeEncodeWithMask(tc.pos, tc.kind, false)
		if blocked != plain+toastMaskBlockedSuffix {
			t.Fatalf("maskClickable=false 编码=%q，want %q", blocked, plain+toastMaskBlockedSuffix)
		}
		pos, kind := toastTypeDecode(blocked)
		if pos != tc.pos || kind != tc.kind || toastMaskClickableFromType(blocked) {
			t.Fatalf("blocked 解码=(%s,%s,%v)，want (%s,%s,false)", pos, kind, toastMaskClickableFromType(blocked), tc.pos, tc.kind)
		}
		pos, kind = toastTypeDecode(plain)
		if pos != tc.pos || kind != tc.kind || !toastMaskClickableFromType(plain) {
			t.Fatalf("plain 解码=(%s,%s,%v)，want (%s,%s,true)", pos, kind, toastMaskClickableFromType(plain), tc.pos, tc.kind)
		}
	}
	if !toastMaskClickableFromType(string(ToastSuccess)) {
		t.Fatal("无 position 分隔符的旧 Type 格式应按可穿透（true）处理")
	}
}
