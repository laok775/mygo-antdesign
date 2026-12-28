package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestUIUXPopoverPanelArrows：antd 6.7.2 popover/style/index.js:44,84-85 与
// popconfirm 经 Popover/Tooltip 的 useMergedArrow 默认 true（index.js:11,47），
// 两者气泡也有圆角16px楔形箭头（sizePopupArrow16、外弧4、尖弧2），并随
// popover panel background=colorBgElevated 填色。本地 PopupPanel 此前只有
// 白面板/t.Border，无箭头；本轮补共享 drawPanelArrow，并在本地无 antd
// dropShadowPopover 轮廓光的情况下以面板同色1px 外轮廓（不含基线）保证白底可见。
//
// 探针向上默认放置（气泡在锚点下）时箭头外轮廓在面板顶上的逐行暗部为：
// top-6 .. top-3 = #### / ##..## / ##....## / ##......##，中心为白色填充。
// R257 起面板使用三层 boxShadowSecondary，箭头外侧不再是纯白（top-6..top-3
// 的阴影底约 246–249），故以每行行首的阴影像素为基线，明显更暗（>10）的才
// 算箭头轮廓；top-5 中间 2px 是抗锯齿填充（246），相对阴影底仅暗 2，与描边
// 分开。Popover 与 Popconfirm 用同一断言；旧实现四行全白必失败。
func TestUIUXPopoverPanelArrows(t *testing.T) {
	want := []string{
		"..........####...........",
		".........##..##..........",
		"........##....##.........",
		".......##......##........",
	}
	checkArrow := func(t *testing.T, tt *ui.Tester, anchor ui.Rect, panelTop float32) {
		t.Helper()
		cx := int(anchor.X + anchor.W/2)
		img := tt.Image()
		for i, wantRow := range want {
			y := int(panelTop) - 6 + i
			shadowBg := int(img.RGBAAt(cx-12, y).R) // 行首在箭头之外，是三层阴影与页面底的合成色
			row := make([]byte, 0, 25)
			for x := cx - 12; x <= cx+12; x++ {
				c := img.RGBAAt(x, y)
				if shadowBg-int(c.R) > 10 {
					row = append(row, '#')
				} else {
					row = append(row, '.')
				}
			}
			if string(row) != wantRow {
				t.Errorf("箭头行 y=%d 轮廓=%s，want %s（Popover/Popconfirm默认应露出圆角楔形箭头）", y, row, wantRow)
			}
		}
		// 尖端内区是 BgElevated 白填充，不是整颗深色三角；基线在面板顶内1px不贯穿。
		if p := tt.Image().RGBAAt(cx, int(panelTop)-4); p.R < 250 || p.G < 250 || p.B < 250 {
			t.Errorf("箭头内部应为气泡同色BgElevated白，got %v", p)
		}
	}

	t.Run("popover", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Popover(func() {
					ant.Button("显示气泡", ant.OnClick(func() { open.Set(true) }))
				}, open, func() { ant.Paragraph("这是 Popover 的气泡内容。") }, ant.PopoverTitle("气泡标题"))
			})
		}, 480, 260)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		anchor, ok := fbuxAccessNamed(tt, "显示气泡")
		if !ok {
			t.Fatal("找不到 Popover 锚点")
		}
		if err := tt.Click("显示气泡"); err != nil {
			t.Fatalf("打开 Popover 失败: %v", err)
		}
		fbuxSettle(tt, 400*time.Millisecond)
		title := fbuxRect(t, tt, "气泡标题")
		panelTop := title.Y - 12 // Popover box Padding(t.Space(3))=12
		checkArrow(t, tt, anchor.Bounds, panelTop)
	})

	t.Run("popconfirm", func(t *testing.T) {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Popconfirm("删除后不可恢复", func() ui.Element { return ant.Button("删除记录") },
					ant.PopconfirmOnConfirm(func() {}),
					ant.PopconfirmTitle("确认删除？"), ant.PopconfirmOkText("删除"), ant.PopconfirmCancelText("取消"))
			})
		}, 480, 260)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		anchor, ok := fbuxAccessNamed(tt, "删除记录")
		if !ok {
			t.Fatal("找不到 Popconfirm 锚点")
		}
		if err := tt.Click("删除记录"); err != nil {
			t.Fatalf("打开 Popconfirm 失败: %v", err)
		}
		fbuxSettle(tt, 400*time.Millisecond)
		title := fbuxRect(t, tt, "确认删除？")
		panelTop := title.Y - 12
		checkArrow(t, tt, anchor.Bounds, panelTop)
	})
}
