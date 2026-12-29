package ant_test

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// DescriptionsSize 回归：antd Descriptions 的三档尺寸只改 bordered 单元格
// 内边距（Large 16/24、Middle 12/24、Small 8/16）与非 bordered 网格纵向 GapY
// （Large 16 / Middle 12 / Small 8），不改字体、行高、标题字号/字重/下边距、
// 颜色、冒号、标签最小宽、Extra header 或 ValueContent 自定义节点样式，也不新增
// 节点/读屏/角色/焦点。默认必须是 SizeLarge（SizeKind 零值 Middle 的陷阱），
// 未知值归一 Large，多次调用最后者生效，并随主题密度按 Space 缩放。

type dszCase struct {
	name         string
	size         ant.SizeKind
	vUnit, hUnit float32
	gapUnit      float32 // 非 bordered 行间距使用的 Space 单位
}

func dszSizeCases() []dszCase {
	return []dszCase{
		{"small", ant.Small, 2, 4, 2},
		{"middle", ant.Middle, 3, 6, 3},
		{"large", ant.Large, 4, 6, 4},
	}
}

func dszOptions(base []ant.DescriptionsOption, more ...ant.DescriptionsOption) []ant.DescriptionsOption {
	out := append([]ant.DescriptionsOption(nil), base...)
	return append(out, more...)
}

// dszLabel 取标签节点的矩形：非 bordered 水平布局带冒号，其余布局不带。
func dszLabel(t *testing.T, tt *ui.Tester, base string) ui.Rect {
	t.Helper()
	if r, ok := tt.Find(base + ":"); ok {
		return r
	}
	return dlRect(t, tt, base)
}

// dszAccessSig 比较可达树的名称/角色/焦点/描述契约（不含随尺寸变化的 Bounds）。
func dszAccessSig(tt *ui.Tester) []string {
	all := tt.AccessAll()
	out := make([]string, 0, len(all))
	for _, a := range all {
		out = append(out, fmt.Sprintf("%s|%v|%v|%s|%d", a.Name, a.Role, a.Focusable, a.Description, len(a.DescribedBy)))
	}
	return out
}

// TestDescriptionsSizeDefaultAndExplicitLargeLegacyHashes 锁定默认 Large 与显式
// DescriptionsSize(Large) 的四布局 × 亮暗代表整图 sha256 与改动前基线一致，
// 且显式 Large 与不传选项逐字节、Texts、可达树契约完全一致；同时对照无标题旧路径。
func TestDescriptionsSizeDefaultAndExplicitLargeLegacyHashes(t *testing.T) {
	items := dlLegacyItems()[:3]
	for _, lc := range vcLayouts() {
		for _, dark := range []bool{false, true} {
			themeName := "light"
			if dark {
				themeName = "dark"
			}
			t.Run(lc.name+"/"+themeName, func(t *testing.T) {
				token := ant.Light()
				if dark {
					token = ant.Dark()
				}
				want := vcLegacyHash(lc.name, dark)
				baseTT, baseImg := dlShot(t, token, 560, 300, func() {
					ant.Descriptions(items, lc.titled(2)...)
				})
				defer baseTT.Close()
				if got := dlHash(baseImg); got != want {
					t.Errorf("%s %s 默认整图 hash=%s，期望旧基线 %s", lc.name, themeName, got, want)
				}
				opts := dszOptions(lc.titled(2), ant.DescriptionsSize(ant.Large))
				largeTT, largeImg := dlShot(t, token, 560, 300, func() {
					ant.Descriptions(items, opts...)
				})
				defer largeTT.Close()
				if got := dlHash(largeImg); got != want {
					t.Errorf("%s %s 显式 Large 整图 hash=%s，期望旧基线 %s", lc.name, themeName, got, want)
				}
				if !bytes.Equal(baseImg, largeImg) {
					t.Errorf("%s %s 显式 Large 与默认未逐字节一致", lc.name, themeName)
				}
				if !reflect.DeepEqual(baseTT.Texts(), largeTT.Texts()) {
					t.Errorf("%s %s 显式 Large 改变 Texts: %v vs %v", lc.name, themeName, baseTT.Texts(), largeTT.Texts())
				}
				if !reflect.DeepEqual(dszAccessSig(baseTT), dszAccessSig(largeTT)) {
					t.Errorf("%s %s 显式 Large 改变可达树契约", lc.name, themeName)
				}
			})
		}
	}

	// 无标题旧路径（默认 3 列、5 项）也须保持默认 Large 与显式 Large 像素一致。
	for _, dark := range []bool{false, true} {
		themeName := "light"
		want := dlLegacyDefaultLightHash
		token := ant.Light()
		if dark {
			themeName, want, token = "dark", dlLegacyDefaultDarkHash, ant.Dark()
		}
		t.Run("titleless-default/"+themeName, func(t *testing.T) {
			items5 := dlLegacyItems()
			baseTT, baseImg := dlShot(t, token, 560, 240, func() { ant.Descriptions(items5) })
			defer baseTT.Close()
			if got := dlHash(baseImg); got != want {
				t.Errorf("无标题默认整图 hash=%s，期望旧基线 %s", got, want)
			}
			largeTT, largeImg := dlShot(t, token, 560, 240, func() {
				ant.Descriptions(items5, ant.DescriptionsSize(ant.Large))
			})
			defer largeTT.Close()
			if got := dlHash(largeImg); got != want {
				t.Errorf("无标题显式 Large hash=%s，期望旧基线 %s", got, want)
			}
			if !bytes.Equal(baseImg, largeImg) {
				t.Error("无标题显式 Large 与默认未逐字节一致")
			}
		})
	}
}

// TestDescriptionsSizeBorderedCellPaddingGeometry 验证 bordered 水平 / 纵向两种
// 布局的三档单元格 padding：Small Space(2)/Space(4)、Middle Space(3)/Space(6)、
// Large Space(4)/Space(6)；同时验证行高/行距、列位置、标题下边距与显式 Large 像素。
func TestDescriptionsSizeBorderedCellPaddingGeometry(t *testing.T) {
	items := dlItems(4)
	for _, lc := range vcLayouts() {
		if !lc.bordered {
			continue
		}
		t.Run(lc.name, func(t *testing.T) {
			var th *ui.Theme
			baseTT, baseImg := dlShot(t, ant.Light(), 560, 360, func() {
				th = ui.Current().Theme()
				ant.Descriptions(items, lc.titled(2)...)
			})
			defer baseTT.Close()
			baseTitle := dlRect(t, baseTT, "账号信息")
			baseHash := dlHash(baseImg)

			for _, sc := range dszSizeCases() {
				opts := dszOptions(lc.titled(2), ant.DescriptionsSize(sc.size))
				tt, img := dlShot(t, ant.Light(), 560, 360, func() { ant.Descriptions(items, opts...) })
				defer tt.Close()
				padV, padH := th.Space(sc.vUnit), th.Space(sc.hUnit)
				title := dlRect(t, tt, "账号信息")
				dlMustNear(t, sc.name+" title Y 不变", title.Y, baseTitle.Y, 0.6)
				dlMustNear(t, sc.name+" title H 不变", title.H, baseTitle.H, 0.2)

				lab1 := dszLabel(t, tt, "字段甲")
				lab2 := dszLabel(t, tt, "字段丙")
				labCol2 := dszLabel(t, tt, "字段乙")
				val1 := dlRect(t, tt, "值一号")
				wantX := dlPad + 1 + padH
				dlMustNear(t, sc.name+" bordered 标签 X=外框+padH", lab1.X, wantX, 0.8)
				dlMustNear(t, sc.name+" bordered 标签 Y=标题底+标题下距+外框+padV", lab1.Y, dlPad+title.H+th.Space(5.5)+1+padV, 0.8)
				dlInside(t, lab1, 560, 360, sc.name+" 标签")
				dlInside(t, val1, 560, 360, sc.name+" 值")
				// 第二列：内容宽 = 560-48-2（外框），2 列等分 255，列起点 25+255，再加 padH。
				dlMustNear(t, sc.name+" bordered 第二列标签 X", labCol2.X, dlPad+1+(560-2*dlPad-2)/2+padH, 0.8)

				if lc.vertical {
					// 纵向：label 与 value 同列左对齐，value 在 label 下方；两个单元格
					// 各含上下 padV 与 1px 底边线，故 label→value 与 value→下一行
					// label 的间隔均为 labelH + 2*padV + 1（见公式的差）。
					dlMustNear(t, sc.name+" bordered-vertical label↔value 同 X", val1.X, lab1.X, 0.8)
					dlMustNear(t, sc.name+" bordered-vertical label→value 间距", val1.Y-(lab1.Y+lab1.H), 2*padV+1, 0.9)
					dlMustNear(t, sc.name+" bordered-vertical value→下一标签行距", lab2.Y-(val1.Y+val1.H), 2*padV+1, 0.9)
				} else {
					// 水平：label / value 同 Y；value 在标签列盒（标签文宽 + 左右
					// padH + 1px 右边线）之后再加自身左 padH；下一行标签 Y 差 =
					// 文字高 + 上下 padV + 1px 底边线。
					dlMustNear(t, sc.name+" bordered-horizontal label/value 同 Y", val1.Y, lab1.Y, 0.6)
					dlMustNear(t, sc.name+" bordered-horizontal value X", val1.X, dlPad+1+lab1.W+2*padH+1+padH, 0.9)
					dlMustNear(t, sc.name+" bordered-horizontal 相邻行标签 Y 差", lab2.Y-lab1.Y, lab1.H+2*padV+1, 0.9)
				}
				gotHash := dlHash(img)
				if sc.name == "large" {
					if !bytes.Equal(baseImg, img) {
						t.Error("显式 Large 与默认 bordered 整图未逐字节一致")
					}
				} else if gotHash == baseHash {
					t.Errorf("%s bordered 整图与 Large 相同，size 未生效", sc.name)
				}
			}
		})
	}
}

// TestDescriptionsSizeUnborderedGapGeometry 验证非 bordered 网格：GapX 固定
// Space(4)（标准 16px，三档列位置不变），GapY 随档位 Large Space(4)/Middle
// Space(3)/Small Space(2)。水平布局 GapY 是相邻条目行距；纵向布局同一 GapY
// 既是 label→content 间距，也是相邻条目之间的距离。标题下距 Space(5.5) 不变。
func TestDescriptionsSizeUnborderedGapGeometry(t *testing.T) {
	items := dlItems(4)
	for _, lc := range vcLayouts() {
		if lc.bordered {
			continue
		}
		t.Run(lc.name, func(t *testing.T) {
			var th *ui.Theme
			baseTT, baseImg := dlShot(t, ant.Light(), 560, 360, func() {
				th = ui.Current().Theme()
				ant.Descriptions(items, lc.titled(2)...)
			})
			defer baseTT.Close()
			baseHash := dlHash(baseImg)
			var firstX, secondX, col2X, valX float32
			for i, sc := range dszSizeCases() {
				opts := dszOptions(lc.titled(2), ant.DescriptionsSize(sc.size))
				tt, img := dlShot(t, ant.Light(), 560, 360, func() { ant.Descriptions(items, opts...) })
				defer tt.Close()
				gapY := th.Space(sc.gapUnit)
				title := dlRect(t, tt, "账号信息")
				lab1 := dszLabel(t, tt, "字段甲")
				lab2 := dszLabel(t, tt, "字段丙")
				labCol2 := dszLabel(t, tt, "字段乙")
				val1 := dlRect(t, tt, "值一号")
				dlMustNear(t, sc.name+" 非 border 首标签 Y（标题下距固定）", lab1.Y, dlPad+title.H+th.Space(5.5), 0.9)
				dlInside(t, lab1, 560, 360, sc.name+" 非 border 标签")
				dlInside(t, val1, 560, 360, sc.name+" 非 border 值")
				if lc.vertical {
					dlMustNear(t, sc.name+" vertical label→content 间距=GapY", val1.Y-(lab1.Y+lab1.H), gapY, 0.9)
					dlMustNear(t, sc.name+" vertical content→下一标签间距=GapY", lab2.Y-(val1.Y+val1.H), gapY, 0.9)
					dlMustNear(t, sc.name+" vertical 值 X 与标签 X 一致", val1.X, lab1.X, 0.6)
				} else {
					dlMustNear(t, sc.name+" horizontal label/value 同 Y", val1.Y, lab1.Y, 0.6)
					dlMustNear(t, sc.name+" horizontal 相邻行距=GapY", lab2.Y-(lab1.Y+lab1.H), gapY, 0.9)
					dlMustNear(t, sc.name+" horizontal 标签后值间距 Space(2)", val1.X, lab1.X+lab1.W+th.Space(2), 0.9)
				}
				if i == 0 {
					firstX, secondX, col2X, valX = lab1.X, lab2.X, labCol2.X, val1.X
				} else {
					dlMustNear(t, sc.name+" GapX 不变（首列 X）", lab1.X, firstX, 0.6)
					dlMustNear(t, sc.name+" GapX 不变（次列 X）", labCol2.X, col2X, 0.6)
					dlMustNear(t, sc.name+" GapX 不变（下一行首列 X）", lab2.X, secondX, 0.6)
					dlMustNear(t, sc.name+" 非 border 值 X 不变", val1.X, valX, 0.6)
				}
				// 标准密度下第二列起点固定 288（内容 512，2 列，GapX 16）。
				dlMustNear(t, sc.name+" 第二列 X=288", labCol2.X, 288, 0.8)
				gotHash := dlHash(img)
				if sc.name == "large" {
					if !bytes.Equal(baseImg, img) {
						t.Error("显式 Large 与默认非 border 整图未逐字节一致")
					}
				} else if gotHash == baseHash {
					t.Errorf("%s 非 border 整图与 Large 相同，size 未生效", sc.name)
				}
			}
		})
	}
}

// TestDescriptionsSizeTypographyColorsAndMinWidthUnchanged 验证 size 不改标题/标签/
// 值的字号与行高、标题/标签/值颜色、冒号显示、标签最小宽 Space(18)（带边框
// 水平布局短标签）、Extra 在 header 中的位置/间距，以及标题下距与 Extra 位置
// 不随 size 改变；对照默认 Large。
func TestDescriptionsSizeTypographyColorsAndMinWidthUnchanged(t *testing.T) {
	items := dlItems(4)
	for _, lc := range vcLayouts() {
		t.Run(lc.name, func(t *testing.T) {
			var baseTitle, baseLab, baseVal, baseBtn ui.Rect
			for i, sc := range dszSizeCases() {
				opts := dszOptions(lc.options(2),
					ant.DescriptionsTitle("账号信息"),
					ant.DescriptionsExtra(func() { ant.Button("编辑", ant.ButtonLink()) }),
					ant.DescriptionsSize(sc.size),
				)
				var th *ui.Theme
				tt, _ := dlShot(t, ant.Light(), 560, 380, func() {
					th = ui.Current().Theme()
					ant.Descriptions(items, opts...)
				})
				defer tt.Close()
				title := dlRect(t, tt, "账号信息")
				btn, ok := tt.AccessByRole(ui.RoleButton, "编辑")
				if !ok {
					t.Fatalf("%s %s extra 按钮不可访问: access=%v", lc.name, sc.name, tt.AccessAll())
				}
				lab := dszLabel(t, tt, "字段甲")
				val := dlRect(t, tt, "值一号")
				dlInside(t, title, 560, 380, sc.name+" 标题")
				dlInside(t, btn.Bounds, 560, 380, sc.name+" extra 按钮")
				dlInside(t, lab, 560, 380, sc.name+" 标签")
				dlInside(t, val, 560, 380, sc.name+" 值")
				if i == 0 {
					baseTitle, baseLab, baseVal, baseBtn = title, lab, val, btn.Bounds
				} else {
					dlMustNear(t, sc.name+" 标题 X", title.X, baseTitle.X, 0.6)
					dlMustNear(t, sc.name+" 标题 Y", title.Y, baseTitle.Y, 0.6)
					dlMustNear(t, sc.name+" 标题 W", title.W, baseTitle.W, 0.6)
					dlMustNear(t, sc.name+" 标题 H", title.H, baseTitle.H, 0.2)
					dlMustNear(t, sc.name+" 标签 H", lab.H, baseLab.H, 0.2)
					dlMustNear(t, sc.name+" 值 H", val.H, baseVal.H, 0.2)
					dlMustNear(t, sc.name+" Extra 按钮 X", btn.Bounds.X, baseBtn.X, 0.6)
					dlMustNear(t, sc.name+" Extra 按钮 Y", btn.Bounds.Y, baseBtn.Y, 0.6)
					dlMustNear(t, sc.name+" Extra 按钮 W", btn.Bounds.W, baseBtn.W, 0.6)
					dlMustNear(t, sc.name+" Extra 按钮 H", btn.Bounds.H, baseBtn.H, 0.2)
				}
				// title 与 extra 间距为 Space(2)，extra 贴内容右缘；标题颜色/字号不变。
				dlMustNear(t, sc.name+" title↔extra Space(2)", btn.Bounds.X-(title.X+title.W), th.Space(2), 0.9)
				dlMustNear(t, sc.name+" extra 贴右缘（留出焦点环槽）", btn.Bounds.X+btn.Bounds.W, 560-dlPad-exRingGutter(th), 0.8)
				if !vcRectHasColor(tt, title, th.Text, 100) {
					t.Errorf("%s %s 标题颜色未保持主题正文色: %+v", lc.name, sc.name, title)
				}
				if !vcRectHasColor(tt, val, th.Text, 100) {
					t.Errorf("%s %s 值颜色未保持主题正文色: %+v", lc.name, sc.name, val)
				}
				labelColor := internal.TextTertiary(th)
				labelBg := th.Background
				if lc.bordered {
					labelColor = th.TextMuted
					labelBg = internal.FillAlter(th)
				}
				if !vcRectHasColor(tt, lab, dlOver(labelBg, labelColor), 70) {
					t.Errorf("%s %s 标签颜色未保持原语义色: %+v", lc.name, sc.name, lab)
				}
				// 冒号规则不随 size 变化；标签/值文本集合与 Large 完全一致。
				if !lc.bordered && !lc.vertical {
					if !tt.HasExactText("字段甲:") {
						t.Errorf("%s %s 水平非边框标签应带冒号", lc.name, sc.name)
					}
				} else if tt.HasText("字段甲:") {
					t.Errorf("%s %s bordered/vertical 不应带冒号", lc.name, sc.name)
				}
			}
		})
	}

	// 带边框水平布局短标签：标签列最小宽 Space(18)=72 不随 size 缩小；Small 只是
	// 单元格水平 padding 变小（文本节点更宽地铺满同一最小标签列）。
	t.Run("bordered-label-min-width", func(t *testing.T) {
		items1 := []ant.DescriptionItem{{Label: "甲", Value: "值"}}
		for _, sc := range dszSizeCases() {
			var th *ui.Theme
			tt, _ := dlShot(t, ant.Light(), 560, 240, func() {
				th = ui.Current().Theme()
				ant.Descriptions(items1, ant.DescriptionsColumns(2), ant.DescriptionsBordered(), ant.DescriptionsSize(sc.size))
			})
			defer tt.Close()
			lab := dlRect(t, tt, "甲")
			val := dlRect(t, tt, "值")
			dlMustNear(t, sc.name+" 标签列最小宽 Space(18) 不变", val.X-lab.X, th.Space(18), 0.9)
			dlMustNear(t, sc.name+" 短标签 X=外框+padH", lab.X, dlPad+1+th.Space(sc.hUnit), 0.9)
			dlMustNear(t, sc.name+" 短标签 Y=外框+padV", lab.Y, dlPad+1+th.Space(sc.vUnit), 0.9)
			dlInside(t, lab, 560, 240, sc.name+" 短标签")
			dlInside(t, val, 560, 240, sc.name+" 短值")
		}
	})
}

// TestDescriptionsSizeWithExtraValueContentColonVertical 验证 size 与 Extra /
// ValueContent / Title / Colon(false) / Vertical 共存：header 的 title/extra
// 位置与间距完全不随 size 变；自定义值节点不被注入样式，仅所在值槽随 padding/
// gap 平移，保持 Accent 颜色与自身文本；冒号 false 的水平布局不显示冒号且行距
// 仍按档位缩放；Extra 按钮仍可点击。
func TestDescriptionsSizeWithExtraValueContentColonVertical(t *testing.T) {
	customItems := []ant.DescriptionItem{
		{Label: "字段甲", Value: "旧值一", ValueContent: vcAccentText("自定义甲")},
		{Label: "字段乙", Value: "值二号"},
		{Label: "字段丙", Value: "值三号"},
	}
	for _, lc := range vcLayouts() {
		t.Run("extra-valuecontent/"+lc.name, func(t *testing.T) {
			var baseTitle, baseBtn ui.Rect
			for i, sc := range dszSizeCases() {
				clicks := 0
				opts := dszOptions(lc.options(2),
					ant.DescriptionsTitle("账号信息"),
					ant.DescriptionsExtra(func() {
						ant.Button("编辑", ant.ButtonLink(), ant.OnClick(func() { clicks++ }))
					}),
					ant.DescriptionsSize(sc.size),
				)
				var th *ui.Theme
				tt, _ := dlShot(t, ant.Light(), 560, 380, func() {
					th = ui.Current().Theme()
					ant.Descriptions(customItems, opts...)
				})
				title := dlRect(t, tt, "账号信息")
				btn, ok := tt.AccessByRole(ui.RoleButton, "编辑")
				if !ok {
					tt.Close()
					t.Fatalf("%s %s Extra 按钮不可访问: access=%v", lc.name, sc.name, tt.AccessAll())
				}
				dlInside(t, title, 560, 380, sc.name+" 标题")
				dlInside(t, btn.Bounds, 560, 380, sc.name+" Extra 按钮")
				if i == 0 {
					baseTitle, baseBtn = title, btn.Bounds
				} else {
					dlMustNear(t, sc.name+" Extra header title X", title.X, baseTitle.X, 0.6)
					dlMustNear(t, sc.name+" Extra header title Y", title.Y, baseTitle.Y, 0.6)
					dlMustNear(t, sc.name+" Extra header title W", title.W, baseTitle.W, 0.6)
					dlMustNear(t, sc.name+" Extra header title H", title.H, baseTitle.H, 0.2)
					dlMustNear(t, sc.name+" Extra 按钮 X", btn.Bounds.X, baseBtn.X, 0.6)
					dlMustNear(t, sc.name+" Extra 按钮 Y", btn.Bounds.Y, baseBtn.Y, 0.6)
					dlMustNear(t, sc.name+" Extra 按钮 W", btn.Bounds.W, baseBtn.W, 0.6)
					dlMustNear(t, sc.name+" Extra 按钮 H", btn.Bounds.H, baseBtn.H, 0.2)
				}
				dlMustNear(t, sc.name+" title↔extra Space(2)", btn.Bounds.X-(title.X+title.W), th.Space(2), 0.9)
				dlMustNear(t, sc.name+" extra 贴右缘（留出焦点环槽）", btn.Bounds.X+btn.Bounds.W, 560-dlPad-exRingGutter(th), 0.8)

				if !tt.HasExactText("自定义甲") {
					t.Errorf("%s %s 自定义值节点文本缺失: texts=%v", lc.name, sc.name, tt.Texts())
				}
				if tt.HasText("旧值一") {
					t.Errorf("%s %s 自定义值存在时旧值仍显示", lc.name, sc.name)
				}
				cust := dlRect(t, tt, "自定义甲")
				dlInside(t, cust, 560, 380, sc.name+" 自定义值")
				if !vcRectHasColor(tt, cust, th.Accent, 45) {
					t.Errorf("%s %s 自定义值 Accent 颜色未保留: %+v", lc.name, sc.name, cust)
				}
				lab := dszLabel(t, tt, "字段甲")
				padV, padH := th.Space(sc.vUnit), th.Space(sc.hUnit)
				gapY := th.Space(sc.gapUnit)
				if lc.vertical {
					if lc.bordered {
						dlMustNear(t, sc.name+" bordered-vertical 自定义值 X", cust.X, dlPad+1+padH, 1.0)
						dlMustNear(t, sc.name+" bordered-vertical 自定义值 Y", cust.Y, lab.Y+lab.H+2*padV+1, 1.2)
					} else {
						dlMustNear(t, sc.name+" vertical 自定义值 X=标签 X", cust.X, lab.X, 0.9)
						dlMustNear(t, sc.name+" vertical 自定义值 Y=标签底+GapY", cust.Y, lab.Y+lab.H+gapY, 0.9)
					}
				} else if lc.bordered {
					dlMustNear(t, sc.name+" bordered-horizontal 自定义值 X", cust.X, dlPad+1+lab.W+2*padH+1+padH, 0.9)
					dlMustNear(t, sc.name+" bordered-horizontal 自定义值 Y=标签 Y", cust.Y, lab.Y, 0.9)
				} else {
					dlMustNear(t, sc.name+" 水平自定义值 X=标签后 Space(2)", cust.X, lab.X+lab.W+th.Space(2), 0.9)
					dlMustNear(t, sc.name+" 水平自定义值 Y=标签 Y", cust.Y, lab.Y, 0.9)
				}
				if err := tt.Click("编辑"); err != nil {
					t.Errorf("%s %s Extra 按钮应可点击: %v", lc.name, sc.name, err)
				}
				tt.Frame()
				if clicks != 1 {
					t.Errorf("%s %s 点击 Extra 按钮应触发一次: clicks=%d", lc.name, sc.name, clicks)
				}
				tt.Close()
			}
		})
	}

	t.Run("colon-false-horizontal", func(t *testing.T) {
		items := dlItems(4)
		var baseLabW float32
		for i, sc := range dszSizeCases() {
			opts := []ant.DescriptionsOption{
				ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
				ant.DescriptionsColon(false), ant.DescriptionsSize(sc.size),
			}
			var th *ui.Theme
			tt, _ := dlShot(t, ant.Light(), 560, 360, func() {
				th = ui.Current().Theme()
				ant.Descriptions(items, opts...)
			})
			lab := dlRect(t, tt, "字段甲")
			row2 := dlRect(t, tt, "字段丙")
			val := dlRect(t, tt, "值一号")
			if tt.HasText("字段甲:") || !tt.HasExactText("字段甲") {
				t.Errorf("%s Colon(false) 应无冒号且保留标签文本: texts=%v", sc.name, tt.Texts())
			}
			dlInside(t, lab, 560, 360, sc.name+" colon=false 标签")
			dlInside(t, val, 560, 360, sc.name+" colon=false 值")
			if i == 0 {
				baseLabW = lab.W
			} else {
				dlMustNear(t, sc.name+" Colon(false) 标签宽不变", lab.W, baseLabW, 0.4)
			}
			if lab.W >= 45 {
				t.Errorf("%s Colon(false) 标签节点宽应小于带冒号宽度（去冒号）: %+v", sc.name, lab)
			}
			dlMustNear(t, sc.name+" Colon(false) 标签后值间距 Space(2)", val.X, lab.X+lab.W+th.Space(2), 0.9)
			dlMustNear(t, sc.name+" Colon(false) 相邻行距仍按 size", row2.Y-(lab.Y+lab.H), th.Space(sc.gapUnit), 0.9)
			tt.Close()
		}
	})
}

// TestDescriptionsSizeOptionSemanticsAndIsolation 验证选项语义：多次调用最后者
// 生效；SizeKind(0) 是显式 Middle 而非“未指定”，SizeKind(1) 为 Small，SizeKind(2)
// 与默认 Large 相同；未知/越界数值（-1、3、99、1234）归一 SizeLarge；同一视图中的
// 两个 Descriptions 各自独立应用 size，不泄漏到兄弟控件。
func TestDescriptionsSizeOptionSemanticsAndIsolation(t *testing.T) {
	items := dlItems(4)
	baseOpts := []ant.DescriptionsOption{
		ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsBordered(),
	}
	render := func(t *testing.T, extra ...ant.DescriptionsOption) (string, []byte) {
		t.Helper()
		tt, img := dlShot(t, ant.Light(), 560, 360, func() {
			ant.Descriptions(items, dszOptions(baseOpts, extra...)...)
		})
		defer tt.Close()
		return dlHash(img), img
	}
	hashLarge, imgLarge := render(t)
	hashSmall, _ := render(t, ant.DescriptionsSize(ant.Small))
	hashMiddle, _ := render(t, ant.DescriptionsSize(ant.Middle))
	hashExplicitLarge, imgExplicitLarge := render(t, ant.DescriptionsSize(ant.Large))
	if !bytes.Equal(imgLarge, imgExplicitLarge) || hashLarge != hashExplicitLarge {
		t.Error("默认与显式 Large 整图应逐字节一致")
	}
	if hashSmall == hashLarge || hashMiddle == hashLarge || hashSmall == hashMiddle {
		t.Errorf("三档整图应互不相同: small=%s middle=%s large=%s", hashSmall, hashMiddle, hashLarge)
	}

	t.Run("last-call-wins", func(t *testing.T) {
		lastMiddle, _ := render(t, ant.DescriptionsSize(ant.Large), ant.DescriptionsSize(ant.Small), ant.DescriptionsSize(ant.Middle))
		if lastMiddle != hashMiddle {
			t.Errorf("Large→Small→Middle 应最后者 Middle 生效: got=%s want=%s", lastMiddle, hashMiddle)
		}
		lastSmall, _ := render(t, ant.DescriptionsSize(ant.Middle), ant.DescriptionsSize(ant.Small))
		if lastSmall != hashSmall {
			t.Errorf("Middle→Small 应最后者 Small 生效: got=%s want=%s", lastSmall, hashSmall)
		}
		lastLarge, _ := render(t, ant.DescriptionsSize(ant.Small), ant.DescriptionsSize(ant.Large))
		if lastLarge != hashLarge {
			t.Errorf("Small→Large 应最后者 Large 生效: got=%s want=%s", lastLarge, hashLarge)
		}
		lastLarge2, _ := render(t, ant.DescriptionsSize(ant.Large), ant.DescriptionsSize(ant.Middle), ant.DescriptionsSize(ant.Large))
		if lastLarge2 != hashLarge {
			t.Errorf("Large→Middle→Large 应最后者 Large 生效: got=%s want=%s", lastLarge2, hashLarge)
		}
	})

	t.Run("zero-value-and-invalid", func(t *testing.T) {
		cases := []struct {
			name     string
			opt      ant.DescriptionsOption
			wantHash string
		}{
			{"SizeKind(0)=Middle", ant.DescriptionsSize(ant.SizeKind(0)), hashMiddle},
			{"SizeKind(1)=Small", ant.DescriptionsSize(ant.SizeKind(1)), hashSmall},
			{"SizeKind(2)=Large", ant.DescriptionsSize(ant.SizeKind(2)), hashLarge},
			{"SizeKind(-1) -> Large", ant.DescriptionsSize(ant.SizeKind(-1)), hashLarge},
			{"SizeKind(3) -> Large", ant.DescriptionsSize(ant.SizeKind(3)), hashLarge},
			{"SizeKind(99) -> Large", ant.DescriptionsSize(ant.SizeKind(99)), hashLarge},
			{"SizeKind(1234) -> Large", ant.DescriptionsSize(ant.SizeKind(1234)), hashLarge},
		}
		for _, c := range cases {
			got, _ := render(t, c.opt)
			if got != c.wantHash {
				t.Errorf("%s: hash=%s，期望 %s", c.name, got, c.wantHash)
			}
		}
	})

	t.Run("two-descriptions-isolated", func(t *testing.T) {
		itemsA := []ant.DescriptionItem{{Label: "小甲", Value: "小值"}}
		itemsB := []ant.DescriptionItem{{Label: "大甲", Value: "大值"}}
		var th *ui.Theme
		tt, _ := dlShot(t, ant.Light(), 560, 280, func() {
			th = ui.Current().Theme()
			ant.Descriptions(itemsA, ant.DescriptionsColumns(1), ant.DescriptionsBordered(), ant.DescriptionsSize(ant.Small))
			ant.Descriptions(itemsB, ant.DescriptionsColumns(1), ant.DescriptionsBordered(), ant.DescriptionsSize(ant.Large))
		})
		defer tt.Close()
		labA := dlRect(t, tt, "小甲")
		valA := dlRect(t, tt, "小值")
		labB := dlRect(t, tt, "大甲")
		valB := dlRect(t, tt, "大值")
		// 800? 宽度 560；第一个 Small bordered：标签 X=外框+Space(2)，值 X=外框+
		// 标签盒（至少 Space(18)）+Space(4)；第二个 Large 整体下移，标签 X=外框+
		// Space(6)，值 X 由实际标签盒宽决定。
		dlMustNear(t, "隔离 A Small 标签 X", labA.X, dlPad+1+th.Space(4), 0.9)
		boxA := max(th.Space(18), labA.W+2*th.Space(4)+1)
		dlMustNear(t, "隔离 A Small 值 X（标签盒+padH）", valA.X, dlPad+1+boxA+th.Space(4), 1.2)
		dlMustNear(t, "隔离 B Large 标签 X", labB.X, dlPad+1+th.Space(6), 0.9)
		boxB := max(th.Space(18), labB.W+2*th.Space(6)+1)
		dlMustNear(t, "隔离 B Large 值 X（标签盒+padH）", valB.X, dlPad+1+boxB+th.Space(6), 1.2)
		firstGridH := labA.H + 2*th.Space(2) + 1 + 2 // 单元格 + 外框上下 2px
		dlMustNear(t, "隔离 B 在 A 下方（外层 gap 16）", labB.Y, dlPad+firstGridH+16+1+th.Space(4), 1.5)
		dlInside(t, valA, 560, 280, "隔离 A 值")
		dlInside(t, valB, 560, 280, "隔离 B 值")
	})

	t.Run("two-unbordered-vertical-isolated", func(t *testing.T) {
		itemsA := []ant.DescriptionItem{{Label: "小甲", Value: "小值"}, {Label: "小乙", Value: "小乙值"}}
		itemsB := []ant.DescriptionItem{{Label: "大甲", Value: "大值"}, {Label: "大乙", Value: "大乙值"}}
		var th *ui.Theme
		tt, _ := dlShot(t, ant.Light(), 560, 360, func() {
			th = ui.Current().Theme()
			ant.Descriptions(itemsA, ant.DescriptionsColumns(2), ant.DescriptionsVertical(), ant.DescriptionsSize(ant.Small))
			ant.Descriptions(itemsB, ant.DescriptionsColumns(2), ant.DescriptionsVertical(), ant.DescriptionsSize(ant.Large))
		})
		defer tt.Close()
		labA := dlRect(t, tt, "小甲")
		valA := dlRect(t, tt, "小值")
		labB := dlRect(t, tt, "大甲")
		valB := dlRect(t, tt, "大值")
		dlMustNear(t, "隔离 A Small label→value Space(2)", valA.Y-(labA.Y+labA.H), th.Space(2), 0.9)
		dlMustNear(t, "隔离 B Large label→value Space(4)", valB.Y-(labB.Y+labB.H), th.Space(4), 0.9)
		gridAH := labA.H + th.Space(2) + valA.H
		dlMustNear(t, "隔离 B 在 A 下方（外层 gap 16）", labB.Y, dlPad+gridAH+16, 1.5)
		dlMustNear(t, "隔离 A/B 首列 X 均 24", labB.X, labA.X, 0.6)
	})
}

// TestDescriptionsSizeRTLBuildAndRuntime 验证四布局 × 三档在构建期 RTL 与运行期
// SetDirection(LTR→RTL→LTR)：标签/值/标题 Y 与间距保持、水平镜像（bordered 外框
// 现有 1px 内缩偏差在容差内）、padding/gap 镜像生效；RTL 下运行期几何与构建期
// 一致，切回 LTR 后整图像素恢复初始。
func TestDescriptionsSizeRTLBuildAndRuntime(t *testing.T) {
	items := dlItems(4)
	texts := []struct {
		name  string
		label bool
	}{
		{"字段甲", true}, {"值一号", false}, {"字段乙", true},
		{"值二号", false}, {"字段丙", true}, {"值三号", false},
	}
	for _, lc := range vcLayouts() {
		for _, sc := range dszSizeCases() {
			t.Run(lc.name+"/"+sc.name, func(t *testing.T) {
				opts := dszOptions(lc.titled(2), ant.DescriptionsSize(sc.size))
				var th *ui.Theme
				ttL, imgL := dlShot(t, ant.Light(), 560, 380, func() {
					th = ui.Current().Theme()
					ant.Descriptions(items, opts...)
				})
				defer ttL.Close()
				ttR, _ := dlShotDir(t, ant.Light(), ui.RightToLeft, 560, 380, func() {
					ant.Descriptions(items, opts...)
				})
				defer ttR.Close()
				// 用按布局的标签文本名查找：非 bordered 水平标签带冒号，值不带。
				for _, tx := range texts {
					name := tx.name
					if tx.label && !lc.bordered && !lc.vertical {
						name += ":"
					}
					rL := dlRect(t, ttL, name)
					rR := dlRect(t, ttR, name)
					dlInside(t, rR, 560, 380, sc.name+" RTL "+name)
					dlMustNear(t, sc.name+" RTL "+name+" Y 不变", rR.Y, rL.Y, 0.9)
					dlMustNear(t, sc.name+" RTL "+name+" 水平镜像", rR.X, 560-(rL.X+rL.W), 1.6)
					dlMustNear(t, sc.name+" RTL "+name+" W 不变", rR.W, rL.W, 0.9)
				}
				// 显式检查 padding 镜像：带边框首个标签贴右侧内容边（现有外框 1px
				// 内缩：right = 560-24-2-padH）。
				if lc.bordered {
					labR := dlRect(t, ttR, "字段甲")
					padH := th.Space(sc.hUnit)
					dlMustNear(t, sc.name+" RTL bordered 首标签右缘", labR.X+labR.W, 560-dlPad-2-padH, 1.2)
				}
				// 运行期切 RTL：与构建期 RTL 几何一致；再切回 LTR 整图像素恢复。
				ttRun, imgRunL := dlShot(t, ant.Light(), 560, 380, func() {
					ant.Descriptions(items, opts...)
				})
				defer ttRun.Close()
				if !bytes.Equal(imgRunL, imgL) {
					t.Error("同一配置的初始 LTR 渲染不一致")
				}
				ttRun.SetDirection(ui.RightToLeft)
				ttRun.Frame()
				ttRun.Frame()
				ttRun.Frame()
				for _, tx := range texts {
					name := tx.name
					if tx.label && !lc.bordered && !lc.vertical {
						name += ":"
					}
					rRBuild := dlRect(t, ttR, name)
					rRRun := dlRect(t, ttRun, name)
					dlMustNear(t, sc.name+" 运行期 RTL "+name+" X 与构建期一致", rRRun.X, rRBuild.X, 0.9)
					dlMustNear(t, sc.name+" 运行期 RTL "+name+" Y 与构建期一致", rRRun.Y, rRBuild.Y, 0.9)
					dlInside(t, rRRun, 560, 380, sc.name+" 运行期 RTL "+name)
				}
				ttRun.SetDirection(ui.LeftToRight)
				ttRun.Frame()
				ttRun.Frame()
				ttRun.Frame()
				if !bytes.Equal(imgL, ttRun.Image().Pix) {
					t.Error("运行期 RTL→LTR 切回后整图像素未恢复")
				}
			})
		}
	}
}

// TestDescriptionsSizeThemesAndDensity 覆盖亮/暗 × 标准/紧凑 × 四布局 × 三档：
// padding/gap 随主题 Space 缩放（紧凑下数值按当前主题 Space 计算，硬编码像素会
// 失败），亮暗/标准紧凑/三档整图互不相同、暗色底色正确，标题字号与标题下距不变。
func TestDescriptionsSizeThemesAndDensity(t *testing.T) {
	items := dlItems(4)
	tokens := []struct {
		name    string
		token   *ant.AntToken
		dark    bool
		compact bool
	}{
		{"light-standard", ant.Light(), false, false},
		{"light-compact", ant.Light(ant.WithDensity(ant.Compact)), false, true},
		{"dark-standard", ant.Dark(), true, false},
		{"dark-compact", ant.Dark(ant.WithDensity(ant.Compact)), true, true},
	}
	for _, lc := range vcLayouts() {
		t.Run(lc.name, func(t *testing.T) {
			hashes := map[string]string{}
			baseTitleH := map[string]float32{}
			for _, tk := range tokens {
				for _, sc := range dszSizeCases() {
					name := tk.name + "/" + sc.name
					opts := dszOptions(lc.titled(2), ant.DescriptionsSize(sc.size))
					var th *ui.Theme
					tt, img := dlShot(t, tk.token, 560, 380, func() {
						th = ui.Current().Theme()
						ant.Descriptions(items, opts...)
					})
					if th == nil {
						tt.Close()
						t.Fatalf("%s 构建期未取得主题", name)
					}
					if th.Dark != tk.dark {
						t.Errorf("%s 主题 Dark=%v，期望 %v", name, th.Dark, tk.dark)
					}
					hashes[name] = dlHash(img)
					title := dlRect(t, tt, "账号信息")
					lab1 := dszLabel(t, tt, "字段甲")
					lab2 := dszLabel(t, tt, "字段丙")
					val1 := dlRect(t, tt, "值一号")
					padV, padH := th.Space(sc.vUnit), th.Space(sc.hUnit)
					gapY := th.Space(sc.gapUnit)
					dlMustNear(t, name+" 标题 Y", title.Y, dlPad, 0.7)
					dlInside(t, lab1, 560, 380, name+" 标签")
					dlInside(t, val1, 560, 380, name+" 值")
					if prev, ok := baseTitleH[tk.name]; ok {
						dlMustNear(t, name+" 标题 H 不随 size 变", title.H, prev, 0.2)
					} else {
						baseTitleH[tk.name] = title.H
					}
					if lc.bordered {
						dlMustNear(t, name+" bordered 标签 X", lab1.X, dlPad+1+padH, 0.9)
						dlMustNear(t, name+" bordered 标签 Y", lab1.Y, dlPad+title.H+th.Space(5.5)+1+padV, 0.9)
						if lc.vertical {
							dlMustNear(t, name+" bordered-vertical label→value", val1.Y-(lab1.Y+lab1.H), 2*padV+1, 0.9)
							dlMustNear(t, name+" bordered-vertical value→next label", lab2.Y-(val1.Y+val1.H), 2*padV+1, 0.9)
						} else {
							dlMustNear(t, name+" bordered-horizontal label/value 同 Y", val1.Y, lab1.Y, 0.6)
							dlMustNear(t, name+" bordered-horizontal 相邻行距", lab2.Y-lab1.Y, lab1.H+2*padV+1, 0.9)
						}
					} else {
						dlMustNear(t, name+" 非 border 首标签 Y", lab1.Y, dlPad+title.H+th.Space(5.5), 0.9)
						if lc.vertical {
							dlMustNear(t, name+" vertical label→value=GapY", val1.Y-(lab1.Y+lab1.H), gapY, 0.9)
							dlMustNear(t, name+" vertical value→next label=GapY", lab2.Y-(val1.Y+val1.H), gapY, 0.9)
						} else {
							dlMustNear(t, name+" horizontal 相邻行距=GapY", lab2.Y-(lab1.Y+lab1.H), gapY, 0.9)
						}
					}
					if tk.dark {
						dlMustPixel(t, tt, 2, 2, th.Background, name+" 暗色窗口底色")
					}
					tt.Close()
				}
				// 三档在每种主题/密度下互不相同；标准与紧凑、亮与暗互不相同。
				small, mid, large := hashes[tk.name+"/small"], hashes[tk.name+"/middle"], hashes[tk.name+"/large"]
				if small == mid || small == large || mid == large {
					t.Errorf("%s 三档整图应互不相同: small=%s middle=%s large=%s", tk.name, small, mid, large)
				}
			}
			for _, sc := range dszSizeCases() {
				ls, lc2, ds, dc := hashes["light-standard/"+sc.name], hashes["light-compact/"+sc.name], hashes["dark-standard/"+sc.name], hashes["dark-compact/"+sc.name]
				if ls == lc2 {
					t.Errorf("%s %s 亮色标准与紧凑整图不应相同", lc.name, sc.name)
				}
				if ls == ds || lc2 == dc {
					t.Errorf("%s %s 亮暗整图不应相同", lc.name, sc.name)
				}
			}
		})
	}
}

// TestDescriptionsSizeDynamicAndThemeRebuild 验证 ui.Dynamic 下尺寸信号切换（Small→
// Middle→Large→Small）、模式切换（水平无边框+Extra→bordered vertical+ValueContent）、
// 暗色主题变化与整重建：每次重建几何按当前档位更新、Extra header/ValueContent 保持
// 正常且重新着色、标题/Extra 位置不随 size 变、旧节点失效、静态视图不持续请求帧。
func TestDescriptionsSizeDynamicAndThemeRebuild(t *testing.T) {
	sizeSig := ui.NewSignal[ant.SizeKind](ant.Small)
	themeSig := ui.NewSignal(ant.Light())
	modeSig := ui.NewSignal(0)
	baseItems := dlItems(4)
	var builtTheme *ui.Theme
	customItems := []ant.DescriptionItem{
		{Label: "字段甲", Value: "旧值一", ValueContent: func() ui.Element {
			// 用 Untrack 取得的 builtTheme 着色：在 Dynamic effect 中直接调
			// ui.Current().Theme() 会订阅主题信号，与外层 Apply 形成循环唤醒。
			return ui.Text("自定义甲").Style(s.TextColor(builtTheme.Accent), s.FontSize(builtTheme.FontSize))
		}},
		{Label: "字段乙", Value: "值二号"},
		{Label: "字段丙", Value: "值三号"},
	}
	extraCalls := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(dlPad), s.Gap(16)).Children(func() {
			ui.Dynamic(func() {
				ant.Apply(themeSig.Get())
				builtTheme = ui.Untrack(ui.Current().Theme)
				opts := []ant.DescriptionsOption{
					ant.DescriptionsColumns(2),
					ant.DescriptionsTitle("账号信息"),
					ant.DescriptionsExtra(func() {
						extraCalls++
						// Dynamic 测试内用纯文本 extra（避免在 effect 内构建自带
						// 响应式订阅的 Button）；Extra 按钮点击由其他测试覆盖。
						ui.Text("附加操作").Style(s.TextColor(builtTheme.Accent), s.FontSize(builtTheme.FontSize))
					}),
					ant.DescriptionsSize(sizeSig.Get()),
				}
				switch modeSig.Get() {
				case 0:
					ant.Descriptions(baseItems, opts...)
				case 1:
					opts = append(opts, ant.DescriptionsVertical(), ant.DescriptionsBordered())
					ant.Descriptions(customItems, opts...)
				}
			})
		})
	}, 560, 400)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	defer tt.Close()
	if builtTheme == nil || builtTheme.Dark {
		t.Fatalf("初始构建主题异常: %+v", builtTheme)
	}

	checkHeader := func(stage string, baseTitle, baseExtra ui.Rect) {
		t.Helper()
		title := dlRect(t, tt, "账号信息")
		extra := dlRect(t, tt, "附加操作")
		dlInside(t, title, 560, 400, stage+" 标题")
		dlInside(t, extra, 560, 400, stage+" Extra 文本")
		dlMustNear(t, stage+" title X 不变", title.X, baseTitle.X, 0.7)
		dlMustNear(t, stage+" title Y 不变", title.Y, baseTitle.Y, 0.7)
		dlMustNear(t, stage+" title W 不变", title.W, baseTitle.W, 0.7)
		dlMustNear(t, stage+" title H 不变", title.H, baseTitle.H, 0.2)
		dlMustNear(t, stage+" Extra X 不变", extra.X, baseExtra.X, 0.7)
		dlMustNear(t, stage+" Extra Y 不变", extra.Y, baseExtra.Y, 0.7)
		dlMustNear(t, stage+" Extra W 不变", extra.W, baseExtra.W, 0.7)
		dlMustNear(t, stage+" Extra H 不变", extra.H, baseExtra.H, 0.2)
		dlMustNear(t, stage+" title↔extra Space(2)", extra.X-(title.X+title.W), builtTheme.Space(2), 0.9)
		if !vcRectHasColor(tt, extra, builtTheme.Accent, 45) {
			t.Errorf("%s Extra 文本 Accent 颜色未随主题保留: %+v", stage, extra)
		}
	}

	// 初始：Small，水平无边框，Title+Extra（纯文本）。
	if extraCalls != 1 {
		t.Fatalf("初始 Dynamic 构建 extra 应调用一次，实际 %d", extraCalls)
	}
	title0 := dlRect(t, tt, "账号信息")
	extra0 := dlRect(t, tt, "附加操作")
	headerH := title0.Y + title0.H - dlPad
	lab1 := dlRect(t, tt, "字段甲:")
	row2 := dlRect(t, tt, "字段丙:")
	val1 := dlRect(t, tt, "值一号")
	dlMustNear(t, "初始 Small 首标签 Y=header+Space(5.5)", lab1.Y, dlPad+headerH+builtTheme.Space(5.5), 0.9)
	dlMustNear(t, "初始 Small 行距 Space(2)", row2.Y-(lab1.Y+lab1.H), builtTheme.Space(2), 0.9)
	dlMustNear(t, "初始 Small 值 X=标签后 Space(2)", val1.X, lab1.X+lab1.W+builtTheme.Space(2), 0.9)
	hashSmall := dlHash(append([]byte(nil), tt.Image().Pix...))

	// size → Middle：同一视图几何更新为 Space(3)，header 不受影响。
	sizeSig.Set(ant.Middle)
	tt.Frame()
	tt.Frame()
	if extraCalls != 2 {
		t.Errorf("切 Middle 重建 extra 调用次数=%d，期望 2", extraCalls)
	}
	checkHeader("Middle", title0, extra0)
	lab1 = dlRect(t, tt, "字段甲:")
	row2 = dlRect(t, tt, "字段丙:")
	dlMustNear(t, "Middle 行距 Space(3)", row2.Y-(lab1.Y+lab1.H), builtTheme.Space(3), 0.9)
	hashMiddle := dlHash(append([]byte(nil), tt.Image().Pix...))
	if hashMiddle == hashSmall {
		t.Error("切 Middle 后整图未变化")
	}

	// size → Large：行距变 Space(4)。
	sizeSig.Set(ant.Large)
	tt.Frame()
	tt.Frame()
	if extraCalls != 3 {
		t.Errorf("切 Large 重建 extra 调用次数=%d，期望 3", extraCalls)
	}
	checkHeader("Large", title0, extra0)
	lab1 = dlRect(t, tt, "字段甲:")
	row2 = dlRect(t, tt, "字段丙:")
	dlMustNear(t, "Large 行距 Space(4)", row2.Y-(lab1.Y+lab1.H), builtTheme.Space(4), 0.9)
	hashLarge := dlHash(append([]byte(nil), tt.Image().Pix...))
	if hashLarge == hashMiddle || hashLarge == hashSmall {
		t.Error("切 Large 后整图未变化")
	}

	// mode → bordered vertical + ValueContent（当前 Large）：重建为纵向 + 自定义值。
	modeSig.Set(1)
	tt.Frame()
	tt.Frame()
	if extraCalls != 4 {
		t.Errorf("切 bordered-vertical 重建 extra 调用次数=%d，期望 4", extraCalls)
	}
	checkHeader("bordered-vertical", title0, extra0)
	if tt.HasText("字段甲:") {
		t.Error("bordered vertical 不应显示冒号")
	}
	if !tt.HasExactText("自定义甲") || tt.HasText("旧值一") {
		t.Errorf("ValueContent 重建异常: texts=%v", tt.Texts())
	}
	labV := dlRect(t, tt, "字段甲")
	valV := dlRect(t, tt, "自定义甲")
	padV, padH := builtTheme.Space(4), builtTheme.Space(6)
	dlMustNear(t, "bordered-vertical Large 标签 X", labV.X, dlPad+1+padH, 0.9)
	dlMustNear(t, "bordered-vertical Large 标签 Y", labV.Y, dlPad+headerH+builtTheme.Space(5.5)+1+padV, 0.9)
	dlMustNear(t, "bordered-vertical Large label→value", valV.Y-(labV.Y+labV.H), 2*padV+1, 1.1)
	if !vcRectHasColor(tt, valV, builtTheme.Accent, 45) {
		t.Errorf("重建后自定义值 Accent 颜色未保留: %+v", valV)
	}

	// 同模式 size → Small：bordered vertical padding 缩到 Space(2)/Space(4)，仍为
	// bordered vertical（不是水平），header 不变。
	sizeSig.Set(ant.Small)
	tt.Frame()
	tt.Frame()
	if extraCalls != 5 {
		t.Errorf("bordered-vertical 切 Small 重建 extra 调用次数=%d，期望 5", extraCalls)
	}
	checkHeader("bordered-vertical-Small", title0, extra0)
	labV = dlRect(t, tt, "字段甲")
	valV = dlRect(t, tt, "自定义甲")
	padV, padH = builtTheme.Space(2), builtTheme.Space(4)
	dlMustNear(t, "bordered-vertical Small 标签 X", labV.X, dlPad+1+padH, 0.9)
	dlMustNear(t, "bordered-vertical Small 标签 Y", labV.Y, dlPad+headerH+builtTheme.Space(5.5)+1+padV, 0.9)
	dlMustNear(t, "bordered-vertical Small label→value", valV.Y-(labV.Y+labV.H), 2*padV+1, 1.1)
	if !vcRectHasColor(tt, valV, builtTheme.Accent, 45) {
		t.Errorf("Small 重建后自定义值 Accent 颜色未保留: %+v", valV)
	}

	// 暗色主题整重建：标题/Extra/自定义值重新着色，几何保持 Small 纵向档。
	hashLight := dlHash(append([]byte(nil), tt.Image().Pix...))
	themeSig.Set(ant.Dark())
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if extraCalls != 6 {
		t.Errorf("切暗色重建 extra 调用次数=%d，期望 6", extraCalls)
	}
	if builtTheme == nil || !builtTheme.Dark {
		t.Fatal("暗色重建后构建期主题不是 Dark")
	}
	if dlHash(tt.Image().Pix) == hashLight {
		t.Error("切暗色后整图未变化")
	}
	dlMustPixel(t, tt, 2, 2, builtTheme.Background, "暗色重建窗口底色")
	checkHeader("dark-bordered-vertical-Small", title0, extra0)
	labDark := dlRect(t, tt, "字段甲")
	valDark := dlRect(t, tt, "自定义甲")
	dlMustNear(t, "暗色下 bordered-vertical Small 标签 X", labDark.X, dlPad+1+builtTheme.Space(4), 0.9)
	if !vcRectHasColor(tt, valDark, builtTheme.Accent, 45) {
		t.Errorf("暗色重建后自定义值 Accent 颜色未跟随主题: %+v", valDark)
	}

	// 切回水平无边框 + Middle：动态几何/文本/自定义值路径完整重建。
	modeSig.Set(0)
	tt.Frame()
	tt.Frame()
	sizeSig.Set(ant.Middle)
	tt.Frame()
	tt.Frame()
	if tt.HasText("自定义甲") {
		t.Error("切回水平无 ValueContent 路径后旧自定义值仍显示")
	}
	checkHeader("back-horizontal-Middle", title0, extra0)
	lab1 = dlRect(t, tt, "字段甲:")
	row2 = dlRect(t, tt, "字段丙:")
	dlMustNear(t, "切回水平 Middle 行距 Space(3)", row2.Y-(lab1.Y+lab1.H), builtTheme.Space(3), 0.9)
	dlMustNear(t, "切回水平 Middle 首标签 Y", lab1.Y, dlPad+headerH+builtTheme.Space(5.5), 0.9)
	if tt.FrameRequested() {
		t.Error("Dynamic 重建后静态 Descriptions 不应持续请求帧")
	}
}

// TestDescriptionsSizeColumnsPartialRowsAndNarrow320 覆盖 Columns(1/2/3) 对 5 项
// 的部分末行布局（同列对齐、同排行 Y、新行首列 X 回第一列、末行不足列数时留在
// 各自列上）在三档下均成立，以及 320 窄窗四布局三档文本均不溢出内容区。
func TestDescriptionsSizeColumnsPartialRowsAndNarrow320(t *testing.T) {
	items := dlItems(5)
	bases := []string{"字段甲", "字段乙", "字段丙", "字段丁", "字段戊"}
	values := []string{"值一号", "值二号", "值三号", "值四号", "值五号"}
	for _, lc := range vcLayouts() {
		for _, sc := range dszSizeCases() {
			for _, cols := range []int{1, 2, 3} {
				t.Run(fmt.Sprintf("%s/%s/cols%d", lc.name, sc.name, cols), func(t *testing.T) {
					opts := dszOptions(lc.options(cols), ant.DescriptionsTitle("账号信息"), ant.DescriptionsSize(sc.size))
					tt, _ := dlShot(t, ant.Light(), 560, 700, func() { ant.Descriptions(items, opts...) })
					defer tt.Close()
					labs := make([]ui.Rect, len(items))
					for i, b := range bases {
						labs[i] = dszLabel(t, tt, b)
					}
					for i := range items {
						dlInside(t, labs[i], 560, 700, fmt.Sprintf("%s/%s/cols%d %s", lc.name, sc.name, cols, bases[i]))
						val := dlRect(t, tt, values[i])
						dlInside(t, val, 560, 700, fmt.Sprintf("%s/%s/cols%d %s", lc.name, sc.name, cols, values[i]))
						if cols == 1 && i > 0 {
							dlMustNear(t, "cols1 单列标签 X 同首列", labs[i].X, labs[0].X, 0.9)
							if !(labs[i].Y > labs[i-1].Y) {
								t.Errorf("cols1 下一项应在下方: i=%d prev=%+v cur=%+v", i, labs[i-1], labs[i])
							}
							continue
						}
						if i == 0 {
							continue
						}
						if i%cols != 0 {
							// 同一行的后续列：Y 相同，X 向右递增。
							dlMustNear(t, "同一行标签 Y 一致", labs[i].Y, labs[i-1].Y, 0.9)
							if !(labs[i].X > labs[i-1].X) {
								t.Errorf("同一行第 %d 列应在第 %d 列右侧: prev=%+v cur=%+v", i%cols+1, (i-1)%cols+1, labs[i-1], labs[i])
							}
							dlMustNear(t, "部分行第 i 项与首行同列 X 对齐", labs[i].X, labs[i%cols].X, 0.9)
						} else {
							// 新行首列：X 回到第一列，Y 在第一行下方。
							dlMustNear(t, "新行首列标签 X 回到首列", labs[i].X, labs[0].X, 0.9)
							if !(labs[i].Y > labs[i-1].Y) {
								t.Errorf("新行首列应在上一行下方: i=%d prev=%+v cur=%+v", i, labs[i-1], labs[i])
							}
							if i+1 < len(items) && (i+1)%cols != 0 {
								dlMustNear(t, "新行第二项 Y 与首项相同", labs[i+1].Y, labs[i].Y, 0.9)
							}
						}
					}
					// 部分末行不居中/不拉伸：cols=3 的 item3/4 留在 col0/col1；
					// cols=2 的 item4 回到 col0；cols=1 全部同 X（已在上方断言）。
					if cols == 3 {
						dlMustNear(t, "cols3 末行第1项在首列", labs[3].X, labs[0].X, 0.9)
						dlMustNear(t, "cols3 末行第2项在第二列", labs[4].X, labs[1].X, 0.9)
						dlMustNear(t, "cols3 末行两项同 Y", labs[4].Y, labs[3].Y, 0.9)
					}
					if cols == 2 {
						dlMustNear(t, "cols2 第二行第二项对齐第二列", labs[3].X, labs[1].X, 0.9)
						dlMustNear(t, "cols2 末行回到首列", labs[4].X, labs[0].X, 0.9)
						if !(labs[4].Y > labs[3].Y) {
							t.Errorf("cols2 末行应在第二行下方: %+v vs %+v", labs[3], labs[4])
						}
					}
					// 值行关系不被列数/尺寸破坏：纵向在标签下方，水平同 Y。
					val0 := dlRect(t, tt, "值一号")
					if lc.vertical {
						if !(val0.Y > labs[0].Y+labs[0].H-0.5) {
							t.Errorf("vertical 值应在标签下方: label=%+v value=%+v", labs[0], val0)
						}
					} else {
						dlMustNear(t, "horizontal 值 Y 与标签同 Y", val0.Y, labs[0].Y, 0.8)
					}
				})
			}
		}
	}

	// 320 窄窗：四布局 × 三档 × Columns(1) 的 3 项全部文本留在内容区。
	narrowItems := dlItems(3)
	for _, lc := range vcLayouts() {
		for _, sc := range dszSizeCases() {
			t.Run("narrow320/"+lc.name+"/"+sc.name, func(t *testing.T) {
				opts := dszOptions(lc.options(1), ant.DescriptionsTitle("账号信息"), ant.DescriptionsSize(sc.size))
				tt, _ := dlShot(t, ant.Light(), 320, 520, func() { ant.Descriptions(narrowItems, opts...) })
				defer tt.Close()
				for _, txt := range tt.Texts() {
					r, ok := tt.Find(txt)
					if !ok {
						t.Fatalf("窄窗文本 %q 未找到", txt)
					}
					dlInside(t, r, 320, 520, sc.name+" 窄窗文本 "+txt)
				}
				// 标签/首值几何仍在内容区内；值随布局纵向/水平正确摆放。
				lab := dszLabel(t, tt, "字段甲")
				val := dlRect(t, tt, "值一号")
				if lc.vertical {
					if !(val.Y > lab.Y+lab.H-0.5) {
						t.Errorf("窄窗 vertical 值应在标签下方: label=%+v value=%+v", lab, val)
					}
				} else {
					dlMustNear(t, "窄窗 horizontal 值 Y 与标签同 Y", val.Y, lab.Y, 0.8)
				}
			})
		}
	}
}

// TestDescriptionsSizeAccessibilityAndNoNodeChanges 验证 size 不改变文本节点/
// 读屏名称/角色/焦点/描述契约：四布局下三档的 Texts 与可达树签名（名称/角色/
// 可聚焦/描述/DescribedBy）与 Large 完全一致；仅调用方的 Extra 按钮产生 1 个
// 按钮/焦点停靠；ValueContent 自定义文本按自身文本可见但不新增焦点/描述；不出现
// RoleTab，旧 Value 不进入可达树。
func TestDescriptionsSizeAccessibilityAndNoNodeChanges(t *testing.T) {
	items := []ant.DescriptionItem{
		{Label: "字段甲", Value: "旧值一", ValueContent: vcAccentText("自定义甲")},
		{Label: "字段乙", Value: "值二号"},
		{Label: "字段丙", Value: "值三号"},
	}
	for _, lc := range vcLayouts() {
		t.Run(lc.name, func(t *testing.T) {
			var baseTexts, baseSig []string
			var baseCount int
			for i, sc := range dszSizeCases() {
				opts := dszOptions(lc.options(2), ant.DescriptionsTitle("账号信息"),
					ant.DescriptionsExtra(func() { ant.Button("编辑") }), ant.DescriptionsSize(sc.size))
				tt, _ := dlShot(t, ant.Light(), 560, 380, func() { ant.Descriptions(items, opts...) })
				if i == 0 {
					baseTexts, baseSig, baseCount = append([]string(nil), tt.Texts()...), dszAccessSig(tt), len(tt.AccessAll())
				} else {
					if !reflect.DeepEqual(tt.Texts(), baseTexts) {
						t.Errorf("%s Texts 随 size 改变: got=%v want=%v", sc.name, tt.Texts(), baseTexts)
					}
					if got := dszAccessSig(tt); !reflect.DeepEqual(got, baseSig) {
						t.Errorf("%s 可达树契约随 size 改变: got=%v want=%v", sc.name, got, baseSig)
					}
					if len(tt.AccessAll()) != baseCount {
						t.Errorf("%s 可达节点数改变: got=%d want=%d", sc.name, len(tt.AccessAll()), baseCount)
					}
				}
				btn, ok := tt.AccessByRole(ui.RoleButton, "编辑")
				if !ok {
					tt.Close()
					t.Fatalf("%s Extra 按钮不可访问: access=%v", sc.name, tt.AccessAll())
				}
				if btn.Name != "编辑" || !btn.Focusable || btn.Description != "" || len(btn.DescribedBy) != 0 {
					t.Errorf("%s Extra 按钮语义异常: %+v", sc.name, btn)
				}
				if buttons, focusables := vcAccessStats(tt); buttons != 1 || focusables != 1 {
					t.Errorf("%s 只应有 Extra 按钮一个按钮/焦点停靠: buttons=%d focusables=%d", sc.name, buttons, focusables)
				}
				cust, ok := tt.AccessNamed("自定义甲")
				if !ok {
					tt.Close()
					t.Fatalf("%s 自定义文本未以自身文本进入可达树: access=%v", sc.name, tt.AccessAll())
				}
				if cust.Description != "" || len(cust.DescribedBy) != 0 {
					t.Errorf("%s 自定义文本不应获得自动 Description/DescribedBy: %+v", sc.name, cust)
				}
				if _, ok := tt.AccessNamed("旧值一"); ok {
					t.Errorf("%s 被替换的旧 Value 不应进入可达树", sc.name)
				}
				if _, ok := tt.AccessNamed("账号信息"); !ok {
					t.Errorf("%s 标题应可访问", sc.name)
				}
				for _, a := range tt.AccessAll() {
					if a.Role == ui.RoleTab {
						t.Errorf("%s 不应新增 RoleTab: %+v", sc.name, a)
					}
				}
				tt.Close()
			}
		})
	}
}

// TestDescriptionsSizeResizeReflow 验证动态宽度 Resize 640→320→640：尺寸档保持
// 不回退（bordered Small 的 padH=16/padV=8 在窄窗仍生效；非 border Middle 行距
// Space(3) 保持），窄窗不溢出，回宽后整图像素恢复。
func TestDescriptionsSizeResizeReflow(t *testing.T) {
	items := dlItems(4)
	t.Run("bordered-small", func(t *testing.T) {
		var th *ui.Theme
		tt, imgWide := dlShot(t, ant.Light(), 640, 360, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ant.DescriptionsColumns(1), ant.DescriptionsTitle("账号信息"),
				ant.DescriptionsBordered(), ant.DescriptionsSize(ant.Small))
		})
		defer tt.Close()
		titleW := dlRect(t, tt, "账号信息")
		labW := dlRect(t, tt, "字段甲")
		valW := dlRect(t, tt, "值一号")
		lab2W := dlRect(t, tt, "字段乙")
		padV, padH := th.Space(2), th.Space(4)
		dlMustNear(t, "宽窗 Small bordered 标签 X", labW.X, dlPad+1+padH, 0.9)
		dlMustNear(t, "宽窗 Small bordered 标签 Y", labW.Y, dlPad+titleW.H+th.Space(5.5)+1+padV, 0.9)
		dlMustNear(t, "宽窗 Small bordered 相邻行距", lab2W.Y-labW.Y, labW.H+2*padV+1, 0.9)
		dlInside(t, valW, 640, 360, "宽窗 Small 值")

		tt.Resize(320, 420)
		tt.Frame()
		tt.Frame()
		titleN := dlRect(t, tt, "账号信息")
		labN := dlRect(t, tt, "字段甲")
		valN := dlRect(t, tt, "值一号")
		lab2N := dlRect(t, tt, "字段乙")
		dlMustNear(t, "窄窗 Small bordered 标签 X 不变", labN.X, dlPad+1+padH, 0.9)
		dlMustNear(t, "窄窗 Small bordered 标签 Y 不变", labN.Y, dlPad+titleN.H+th.Space(5.5)+1+padV, 0.9)
		dlMustNear(t, "窄窗 Small bordered 相邻行距不变", lab2N.Y-labN.Y, labN.H+2*padV+1, 0.9)
		dlInside(t, titleN, 320, 420, "窄窗 Small 标题")
		dlInside(t, labN, 320, 420, "窄窗 Small 标签")
		dlInside(t, valN, 320, 420, "窄窗 Small 值")
		if dlHash(tt.Image().Pix) == dlHash(imgWide) {
			t.Error("窄窗重排后整图不应与宽窗相同")
		}

		tt.Resize(640, 360)
		tt.Frame()
		tt.Frame()
		if !bytes.Equal(imgWide, tt.Image().Pix) {
			t.Error("Resize 回宽后 bordered Small 整图像素未恢复")
		}
	})

	t.Run("unbordered-middle", func(t *testing.T) {
		var th *ui.Theme
		tt, imgWide := dlShot(t, ant.Light(), 640, 360, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
				ant.DescriptionsSize(ant.Middle))
		})
		defer tt.Close()
		labW := dlRect(t, tt, "字段甲:")
		row2W := dlRect(t, tt, "字段丙:")
		col2W := dlRect(t, tt, "字段乙:")
		dlMustNear(t, "宽窗 Middle 行距 Space(3)", row2W.Y-(labW.Y+labW.H), th.Space(3), 0.9)
		dlInside(t, col2W, 640, 360, "宽窗 Middle 第二列标签")

		tt.Resize(320, 360)
		tt.Frame()
		tt.Frame()
		labN := dlRect(t, tt, "字段甲:")
		row2N := dlRect(t, tt, "字段丙:")
		col2N := dlRect(t, tt, "字段乙:")
		valN := dlRect(t, tt, "值一号")
		dlMustNear(t, "窄窗 Middle 行距仍 Space(3)", row2N.Y-(labN.Y+labN.H), th.Space(3), 0.9)
		dlMustNear(t, "窄窗 Middle 首标签 Y 不变", labN.Y, labW.Y, 0.9)
		dlInside(t, labN, 320, 360, "窄窗 Middle 标签")
		dlInside(t, col2N, 320, 360, "窄窗 Middle 第二列标签")
		dlInside(t, valN, 320, 360, "窄窗 Middle 值")
		if col2N.X >= col2W.X {
			t.Errorf("窄窗第二列应随列宽变窄左移: wide=%+v narrow=%+v", col2W, col2N)
		}

		tt.Resize(640, 360)
		tt.Frame()
		tt.Frame()
		if !bytes.Equal(imgWide, tt.Image().Pix) {
			t.Error("Resize 回宽后 unbordered Middle 整图像素未恢复")
		}
	})
}

// TestDescriptionsSizeHeaderAndTitleMetricsUnaffected 覆盖仅 extra（无标题）与
// 长标题仅 title 两条 header 路径在不同 size 下的 header 高度/位置/标题换行度量
// 不变：Extra header 不随 size 改变，标题字号/行高/下距保持；网格首项按当前档位
// 的 padding/gap 顺延。
func TestDescriptionsSizeHeaderAndTitleMetricsUnaffected(t *testing.T) {
	items := dlItems(4)
	longTitle := "这是一个非常非常长的描述列表标题用于验证尺寸档不会改变标题字号和换行度量并保持原有标题栏间距"
	for _, lc := range vcLayouts() {
		t.Run(lc.name+"/only-extra", func(t *testing.T) {
			var baseBtn ui.Rect
			for i, sc := range dszSizeCases() {
				opts := dszOptions(lc.options(2),
					ant.DescriptionsExtra(func() { ant.Button("编辑", ant.ButtonLink()) }),
					ant.DescriptionsSize(sc.size),
				)
				var th *ui.Theme
				tt, _ := dlShot(t, ant.Light(), 560, 360, func() {
					th = ui.Current().Theme()
					ant.Descriptions(items, opts...)
				})
				btn, ok := tt.AccessByRole(ui.RoleButton, "编辑")
				if !ok {
					tt.Close()
					t.Fatalf("%s %s 仅 extra 按钮不可访问: access=%v", lc.name, sc.name, tt.AccessAll())
				}
				dlInside(t, btn.Bounds, 560, 360, sc.name+" 仅 extra 按钮")
				if i == 0 {
					baseBtn = btn.Bounds
				} else {
					dlMustNear(t, sc.name+" 仅 extra 按钮 X 不变", btn.Bounds.X, baseBtn.X, 0.6)
					dlMustNear(t, sc.name+" 仅 extra 按钮 Y 不变", btn.Bounds.Y, baseBtn.Y, 0.6)
					dlMustNear(t, sc.name+" 仅 extra 按钮 W 不变", btn.Bounds.W, baseBtn.W, 0.6)
					dlMustNear(t, sc.name+" 仅 extra 按钮 H 不变", btn.Bounds.H, baseBtn.H, 0.2)
				}
				dlMustNear(t, sc.name+" 仅 extra 按钮贴右缘（留出焦点环槽）", btn.Bounds.X+btn.Bounds.W, 560-dlPad-exRingGutter(th), 0.8)
				lab := dszLabel(t, tt, "字段甲")
				padV, padH := th.Space(sc.vUnit), th.Space(sc.hUnit)
				if lc.bordered {
					dlMustNear(t, sc.name+" 仅 extra bordered 标签 Y=header 底+标题下距+外框+padV", lab.Y, dlPad+btn.Bounds.H+th.Space(5.5)+1+padV, 0.9)
					dlMustNear(t, sc.name+" 仅 extra bordered 标签 X", lab.X, dlPad+1+padH, 0.9)
				} else {
					dlMustNear(t, sc.name+" 仅 extra 非 border 标签 Y=header 底+标题下距", lab.Y, dlPad+btn.Bounds.H+th.Space(5.5), 0.9)
				}
				if tt.HasText("账号信息") {
					t.Error("仅 extra 且无标题时不应出现标题文本")
				}
				tt.Close()
			}
		})

		t.Run(lc.name+"/long-title-only", func(t *testing.T) {
			var baseTitle ui.Rect
			for i, sc := range dszSizeCases() {
				opts := dszOptions(lc.options(2), ant.DescriptionsTitle(longTitle), ant.DescriptionsSize(sc.size))
				var th *ui.Theme
				tt, _ := dlShot(t, ant.Light(), 560, 400, func() {
					th = ui.Current().Theme()
					ant.Descriptions(items, opts...)
				})
				title := dlRect(t, tt, longTitle)
				if i == 0 {
					baseTitle = title
				} else {
					dlMustNear(t, sc.name+" 长标题 X 不变", title.X, baseTitle.X, 0.6)
					dlMustNear(t, sc.name+" 长标题 Y 不变", title.Y, baseTitle.Y, 0.6)
					dlMustNear(t, sc.name+" 长标题 W 不变", title.W, baseTitle.W, 0.6)
					dlMustNear(t, sc.name+" 长标题 H（字号/行高/换行）不变", title.H, baseTitle.H, 0.2)
				}
				dlInside(t, title, 560, 400, sc.name+" 长标题")
				lab := dszLabel(t, tt, "字段甲")
				padV, _ := th.Space(sc.vUnit), th.Space(sc.hUnit)
				if lc.bordered {
					dlMustNear(t, sc.name+" 长标题 bordered 首标签 Y=标题底+下距+外框+padV", lab.Y, dlPad+title.H+th.Space(5.5)+1+padV, 0.9)
				} else {
					dlMustNear(t, sc.name+" 长标题非 border 首标签 Y=标题底+下距", lab.Y, dlPad+title.H+th.Space(5.5), 0.9)
				}
				tt.Close()
			}
		})
	}
}
