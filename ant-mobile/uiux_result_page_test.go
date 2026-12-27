package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileResultPageFull(t *testing.T) {
	primary, secondary := 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ResultPageWith(func() {
			ui.Text("结果正文内容").Style()
		},
			ResultPageStatus(ResultWaiting),
			ResultPageTitle("订单提交成功"),
			ResultPageDescription("预计明天送达，请留意配送通知"),
			ResultPageDetails([]ResultPageDetail{
				{Label: "订单号", Value: "A1024"},
				{Label: "金额", Value: "¥128.00", Bold: true},
				{Label: "支付方式", Value: "在线支付"},
				{Label: "配送地址", Value: "示例路 1 号"},
			}),
			ResultPageSecondaryButton("稍后查看", func() { secondary++ }),
			ResultPagePrimaryButton("完成", func() { primary++ }),
		)
	}, 390, 620)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	for _, want := range []string{"订单提交成功", "预计明天送达，请留意配送通知", "结果正文内容",
		"订单号", "A1024", "金额", "¥128.00", "支付方式", "在线支付", "稍后查看", "完成"} {
		if !tt.HasText(want) {
			t.Fatalf("ResultPageWith 缺少文本 %q: %q", want, tt.Texts())
		}
	}
	if tt.HasText("配送地址") || tt.HasText("示例路 1 号") {
		t.Fatalf("details超过3条默认只显示前3条: %q", tt.Texts())
	}
	top := tt.Image().RGBAAt(200, 6)
	if top.B <= top.R+30 || top.B <= top.G {
		t.Fatalf("顶部圆形背景应为默认主题主色(蓝): top=%v", top)
	}
	if err := tt.Click(loc().CollapseExpand); err != nil {
		t.Fatalf("点击展开details失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("配送地址") || !tt.HasText("示例路 1 号") {
		t.Fatalf("展开后应显示第4条详情: %q", tt.Texts())
	}
	if err := tt.Click(loc().CollapseExpand); err != nil {
		t.Fatalf("点击收起details失败: %v", err)
	}
	tt.Frame()
	if tt.HasText("配送地址") {
		t.Fatalf("再次点击应折叠回前3条: %q", tt.Texts())
	}
	if err := tt.Click("稍后查看"); err != nil {
		t.Fatalf("点击次按钮失败: %v", err)
	}
	if err := tt.Click("完成"); err != nil {
		t.Fatalf("点击主按钮失败: %v", err)
	}
	if secondary != 1 || primary != 1 {
		t.Fatalf("按钮回调 secondary=%d primary=%d want1/1", secondary, primary)
	}
}

func TestUIUXMobileResultPageStatusIcon(t *testing.T) {
	for _, tc := range []struct {
		st   ErrorBlockStatus
		want string
	}{
		{ResultSuccess, IconCheckCircleFill},
		{ResultError, IconCloseCircleFill},
		{ResultWaiting, IconClockCircleFill},
		{ResultInfo, IconInformationCircleFill},
		{ErrorBlockStatus("warning"), IconExclamationCircleFill},
	} {
		if got := resultPageStatusIcon(tc.st); got != tc.want {
			t.Errorf("status %q icon错误: got%.20q want%.20q", tc.st, got, tc.want)
		}
	}
}
