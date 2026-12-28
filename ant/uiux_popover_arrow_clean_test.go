package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// openArrowPanel 打开默认放置（气泡在锚点下方、箭头向上）的 Popover 或
// Popconfirm，返回 Tester、锚点矩形与标题矩形的 panelTop 基准（标题 Y−12，
// 与 uiux_popover_panel_arrows_test.go 同一口径）。亮/暗主题的标题与间距一致。
func openArrowPanel(t *testing.T, dark, popconfirm bool) (*ui.Tester, ui.Rect, float32) {
	t.Helper()
	open := ui.NewSignal(false)
	label, title := "显示气泡", "气泡标题"
	if popconfirm {
		label, title = "删除记录", "确认删除？"
	}
	tt := ui.NewTester(func() {
		if dark {
			ant.Apply(ant.Dark())
		} else {
			ant.Apply(ant.Light())
		}
		ui.Column().Style(s.Padding(24)).Children(func() {
			if popconfirm {
				ant.Popconfirm("删除后不可恢复", func() ui.Element { return ant.Button(label) },
					ant.PopconfirmOnConfirm(func() {}),
					ant.PopconfirmTitle(title), ant.PopconfirmOkText("删除"), ant.PopconfirmCancelText("取消"))
				return
			}
			ant.Popover(func() {
				ant.Button(label, ant.OnClick(func() { open.Set(true) }))
			}, open, func() {
				ant.Paragraph("这是 Popover 的气泡内容。")
			}, ant.PopoverTitle(title))
		})
	}, 480, 260)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	anchor, ok := fbuxAccessNamed(tt, label)
	if !ok {
		tt.Close()
		t.Fatalf("找不到 %s 锚点", label)
	}
	if err := tt.Click(label); err != nil {
		tt.Close()
		t.Fatalf("打开 %s 失败: %v", label, err)
	}
	fbuxSettle(tt, 400*time.Millisecond)
	titleRect := fbuxRect(t, tt, title)
	return tt, anchor.Bounds, titleRect.Y - 12
}

// TestUIUXPopoverArrowNoHardStroke 锁定「Popover/Popconfirm 面板箭头无独立
// 描边」的规范（同 TestUIUXPopoverPanelArrows 的形状断言，但把「无硬灰线」
// 在亮/暗两套主题下都定量）：
//
//   - 上游 antd 6.7.2 Popover/Tooltip 都向 getArrowStyle 传 arrowShadow:false
//     （popover/style/index.js:84-85、tooltip/style/index.js:105-107），roundedArrow
//     的箭头本体只有背景填充 + clip-path，无 1px border；柔和投影在 Popover 根的
//     dropShadowPopover（:44），不是箭头自身描边。暗色共用同一箭头规则，因此
//     本地暗色面板虽保留 1px t.Border 补偿方角阴影，箭头也不应另描 t.Border。
//   - 亮色：箭头白填充 255 落在三层阴影底（行首约 247–249）之上，形成 2/4/6/8
//     宽的居中亮核；任何像素都不得比行首阴影底更暗 >2。旧实现的 1px #d9d9d9
//     t.Border（≈217）会暗约 30 并压住亮核，必然失败。
//   - 暗色：底色 #141414=20、面板边框 #424242=66，箭头填色实测 31（BgElevated）。
//     箭头区任何像素都不得超过底色与边框的中点 43（旧描边 66 与抗锯齿 50+ 失败），
//     亮核仍为 2/4/6/8；中心点保持在箭头内部的 BgElevated 填充（明显亮于底色）。
//   - 交接行（panelTop-1，即面板实际顶边/暗色边框行）中心被面板同色箭头填充覆盖，
//     不出现横穿箭头基线的灰线或裂缝。
func TestUIUXPopoverArrowNoHardStroke(t *testing.T) {
	want := []string{
		"...........##............",
		"..........####...........",
		".........######..........",
		"........########.........",
	}
	for _, dark := range []bool{false, true} {
		for _, popconfirm := range []bool{false, true} {
			name := "popover-light"
			if popconfirm {
				name = "popconfirm-light"
			}
			if dark {
				name = "popover-dark"
				if popconfirm {
					name = "popconfirm-dark"
				}
			}
			t.Run(name, func(t *testing.T) {
				tt, anchor, panelTop := openArrowPanel(t, dark, popconfirm)
				defer tt.Close()
				cx := int(anchor.X + anchor.W/2)
				img := tt.Image()

				bgR := 255
				limit := 0 // 亮色：相对行首阴影底不得更暗 >2
				if dark {
					tok := ant.Dark()
					bgR = int(tok.BgContainer.R)          // #141414 = 20
					limit = (bgR + int(tok.Border.R)) / 2 // (20 + #424242 66) / 2 = 43
				}
				for i, wantRow := range want {
					y := int(panelTop) - 6 + i
					base := int(img.RGBAAt(cx-12, y).R) // 行首在箭头之外（亮色为三层阴影底）
					row := make([]byte, 0, 25)
					for x := cx - 12; x <= cx+12; x++ {
						c := img.RGBAAt(x, y)
						if dark {
							if int(c.R) > limit {
								t.Errorf("暗色箭头行 y=%d x=%d pixel=%v：亮度超过底色/边框中点 %d（箭头应仅 BgElevated 填充，不得有 t.Border 描边）", y, x, c, limit)
							}
							if int(c.R)-bgR >= 4 {
								row = append(row, '#')
							} else {
								row = append(row, '.')
							}
							continue
						}
						delta := int(c.R) - base
						if delta < -3 {
							t.Errorf("亮色箭头行 y=%d x=%d pixel=%v 比阴影底 %d 更暗 %d：不应有 1px 硬灰描边", y, x, c, base, -delta)
						}
						if delta >= 2 {
							row = append(row, '#')
						} else {
							row = append(row, '.')
						}
					}
					if string(row) != wantRow {
						t.Errorf("箭头行 y=%d 亮核=%s，want %s（去描边后仍应保留圆角楔形填充）", y, row, wantRow)
					}
				}

				// 中心仍是面板同色填充（不是描边或空心三角）；暗色填充 31 需明显亮于底色 20。
				center := img.RGBAAt(cx, int(panelTop)-4)
				if dark {
					if int(center.R) < bgR+8 {
						t.Errorf("暗色箭头中心应仍为 BgElevated 填充（明显亮于底色 %d），got %v", bgR, center)
					}
				} else if center.R < 250 || center.G < 250 || center.B < 250 {
					t.Errorf("亮色箭头内部应为面板同色 BgElevated 白，got %v", center)
				}

				// 交接行：面板实际顶边（暗色边框行）中心被箭头填充覆盖，无横穿基线的灰线。
				junction := int(panelTop) - 1
				for x := cx - 4; x <= cx+4; x++ {
					c := img.RGBAAt(x, junction)
					if dark {
						if int(c.R) > limit {
							t.Errorf("暗色箭头与面板交接行 x=%d pixel=%v：出现横穿基线的边框/灰线（上限 %d）", x, c, limit)
						}
					} else if c.R < 250 {
						t.Errorf("亮色箭头与面板交接行 x=%d pixel=%v：出现灰线/裂缝", x, c)
					}
				}
			})
		}
	}
}
