package ant_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// rtlNewTester 以构建期 RightToLeft 方向包住 Table（外层 Column.Direction），
// 窗口与 tfNewTester 相同：560×340 时表内视口约为 [25,535]。
func rtlNewTester(build func(), w, h float32) *ui.Tester {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Direction(ui.RightToLeft).Children(build)
	}, w, h)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt
}

// rtlCols：起点固定 名称120+状态100，终点固定 操作90；中间 区域180 / 地址180
// （可排序+筛选）/ 电话180（可排序）/ 备注60。列宽和 910 > 视口 510，内容
// 宽由列宽决定（无空白底），两端固定列的自然位置都在内容两端，粘性条件与
// LTR 同构。560 宽窗口下可见带 [115,315]，起点固定区 [315,535]，终点固定区
// [25,115]。
func rtlCols() []ant.TableColumn {
	return []ant.TableColumn{
		{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
		{Title: "状态", Width: 100, Fixed: ant.TableFixedLeft, Filters: []ant.TableFilterItem{{Label: "仅启用", Value: "启用"}, {Label: "仅停用", Value: "停用"}}},
		{Title: "区域", Width: 180},
		{Title: "地址", Width: 180, Sortable: true, Filters: []ant.TableFilterItem{{Label: "仅长宁", Value: "长宁路 1 号"}, {Label: "仅天河", Value: "天河路 2 号"}}},
		{Title: "电话", Width: 180, Sortable: true},
		{Title: "备注", Width: 60},
		{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
	}
}

func rtlRows() [][]string {
	return [][]string{
		{"甲", "启用", "华东", "长宁路 1 号", "13800000001", "备注一", "编辑"},
		{"乙", "停用", "华南", "天河路 2 号", "13900000002", "备注二", "编辑"},
		{"丙", "启用", "华北", "长安街 3 号", "13700000003", "备注三", "编辑"},
	}
}

// rtlScrollHeader / rtlScrollBody 向逻辑终点方向横滚 dx：RTL 下滚轮正 delta
// 朝起点（已到起点不动），负 delta 让 TrackScroll 的逻辑 X 递增、内容向右移；
// 起点/终点固定列在物理右/左保持不动。等两帧让阴影 Effect 重绘。
func rtlScrollHeader(tt *ui.Tester, dx float32) {
	tt.Scroll(ui.Point{X: 250, Y: 70}, -dx, 0)
	tt.Frame()
	tt.Frame()
}

func rtlScrollBody(tt *ui.Tester, dx float32) {
	tt.Scroll(ui.Point{X: 250, Y: 140}, -dx, 0)
	tt.Frame()
	tt.Frame()
}

// TestTableRTLBuildFixedColumnsAndScroll：构建期 RTL 的列序反排与两端固定：
// 首列（名称/起点固定）贴物理右侧、终列（操作/终点固定）贴物理左侧；逻辑
// 列序反排（名称 > 状态 > 区域 > 操作）；横向滚轮推动 X 时固定列 X 不变、
// 中间列移动、表头/正文同步；滚到终点仍贴边。
func TestTableRTLBuildFixedColumnsAndScroll(t *testing.T) {
	tt := rtlNewTester(func() { ant.Table(rtlCols(), rtlRows()) }, 560, 340)
	defer tt.Close()

	name0 := tfxRect(t, tt, "名称") // 可排序表头 = 整格 120 宽
	status0 := tfxRect(t, tt, "状态")
	area0 := tfxRect(t, tt, "区域")
	op0 := tfxRect(t, tt, "操作")
	addr0 := tfxRect(t, tt, "地址")
	jia0 := tfxRect(t, tt, "甲")
	edit0 := tfxRect(t, tt, "编辑")
	areaB0 := tfxRect(t, tt, "华东")

	// 视觉反排：逻辑首列最右，终点固定列最左；起点固定列贴物理右沿 535。
	if !tfxNear(name0.X+name0.W, 535, 1.5) {
		t.Errorf("RTL 起点固定首列应贴物理右侧 535: 名称=%+v", name0)
	}
	if !(name0.X > status0.X && status0.X > area0.X && area0.X > op0.X) {
		t.Errorf("RTL 可见列序应反排（名称 > 状态 > 区域 > 操作 的 X）: 名称=%v 状态=%v 区域=%v 操作=%v",
			name0.X, status0.X, area0.X, op0.X)
	}
	if !(op0.X < 115) {
		t.Errorf("RTL 终点固定列应贴物理左侧（操作文本 X 应 < 115）: 操作=%+v", op0)
	}
	// 表头/正文同步：区域列（180 宽）紧邻起点固定区左沿 [135,315]，非可排序
	// 格的文字按逻辑起点（RTL 物理右对齐）落在 315-16-28=271；正文同 X。
	if !tfxNear(area0.X, 315-16-28, 1.5) {
		t.Errorf("RTL 区域表头应紧邻起点固定区左沿（文本 X≈271）: 区域=%+v", area0)
	}
	if !tfxNear(areaB0.X, area0.X, 0.75) {
		t.Errorf("RTL 区域表头/正文未同步: 区域=%+v 华东=%+v", area0, areaB0)
	}
	if !tfxNear(edit0.X, op0.X, 0.75) {
		t.Errorf("RTL 终点固定列表头/正文未对齐: 操作=%+v 编辑=%+v", op0, edit0)
	}

	// 向逻辑终点滚 100（X 从 0 增到 100）：内容整体右移 100；两端固定列与
	// 固定列正文不动；区域/地址等中间列右移，表头/正文位移一致。
	addrB0 := tfxRect(t, tt, "长宁路 1 号")
	rtlScrollHeader(tt, 100)
	name1 := tfxRect(t, tt, "名称")
	status1 := tfxRect(t, tt, "状态")
	op1 := tfxRect(t, tt, "操作")
	area1 := tfxRect(t, tt, "区域")
	addr1 := tfxRect(t, tt, "地址")
	jia1 := tfxRect(t, tt, "甲")
	edit1 := tfxRect(t, tt, "编辑")
	areaB1 := tfxRect(t, tt, "华东")
	addrB1 := tfxRect(t, tt, "长宁路 1 号")
	for _, c := range []struct {
		what      string
		got, want float32
	}{
		{"名称表头", name1.X, name0.X}, {"状态表头", status1.X, status0.X}, {"操作表头", op1.X, op0.X},
		{"甲正文", jia1.X, jia0.X}, {"编辑正文", edit1.X, edit0.X},
	} {
		if !tfxNear(c.got, c.want, 0.75) {
			t.Errorf("RTL 横滚后固定列 %s 移动: %v→%v", c.what, c.want, c.got)
		}
	}
	if got := area1.X - area0.X; !tfxNear(got, 100, 2.5) {
		t.Errorf("RTL 横滚后区域表头应右移≈100: %v→%v (Δ=%v)", area0.X, area1.X, got)
	}
	if got := areaB1.X - areaB0.X; !tfxNear(got, 100, 2.5) {
		t.Errorf("RTL 横滚后区域正文应右移≈100: %v→%v (Δ=%v)", areaB0.X, areaB1.X, got)
	}
	if got := addr1.X - addr0.X; !tfxNear(got, 100, 2.5) {
		t.Errorf("RTL 横滚后地址表头应右移≈100: %v→%v (Δ=%v)", addr0.X, addr1.X, got)
	}
	if got := addrB1.X - addrB0.X; !tfxNear(got, 100, 2.5) {
		t.Errorf("RTL 横滚后地址正文应右移≈100: %v→%v (Δ=%v)", addrB0.X, addrB1.X, got)
	}

	// 滚到逻辑终点（MaxX = 910-510 = 400）：起点固定列仍在右（滚入的中间列
	// 在固定区下被盖住、不可见），终点固定列仍在左；可见列序反排。
	rtlScrollHeader(tt, 2000)
	name2 := tfxRect(t, tt, "名称")
	op2 := tfxRect(t, tt, "操作")
	remark2 := tfxRect(t, tt, "备注")
	phone2 := tfxRect(t, tt, "电话")
	status2 := tfxRect(t, tt, "状态")
	if !tfxNear(name2.X, name0.X, 0.75) || !tfxNear(op2.X, op0.X, 0.75) || !tfxNear(status2.X, status0.X, 0.75) {
		t.Errorf("RTL 滚到终点后固定列移动: 名称 %v→%v 操作 %v→%v 状态 %v→%v",
			name0.X, name2.X, op0.X, op2.X, status0.X, status2.X)
	}
	// 终点的可见中间列：操作（左固定）< 备注 < 电话 < 状态（右固定）< 名称。
	if !(op2.X < remark2.X && remark2.X < phone2.X && phone2.X < status2.X && status2.X < name2.X) {
		t.Errorf("RTL 终点可见列序应反排: 操作=%v 备注=%v 电话=%v 状态=%v 名称=%v",
			op2.X, remark2.X, phone2.X, status2.X, name2.X)
	}
}

// TestTableRTLShadowMapping：构建期 RTL 的阴影按方向映射物理边与渐变方向：
// 起点阴影（X>0）跟随右侧起点固定区内侧向左渐隐；终点阴影（MaxX-X>0）跟随
// 左侧终点固定区内侧向右渐隐；端点隐藏，颜色取主题 colorSplit。
func TestTableRTLShadowMapping(t *testing.T) {
	gray := func(tt *ui.Tester, x, y float32) int {
		p := tfxPixel(tt, x, y)
		return int(p[0]) + int(p[1]) + int(p[2])
	}
	var th *ui.Theme
	tt := rtlNewTester(func() {
		th = ui.Current().Theme()
		ant.Table(rtlCols(), rtlRows())
	}, 560, 340)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	base := internal.FillAlter(th)
	baseGray := int(base.R) + int(base.G) + int(base.B)
	name := tfxRect(t, tt, "名称")        // 起点固定区最右格 [415,535]
	startInner := name.X + name.W - 220 // 状态左沿 = 315
	endInner := float32(25 + 90)        // 操作右沿 = 115
	shadowW := th.Space(7)
	y := name.Y + 3
	startNoShadow := startInner - 4
	endDark := endInner + 2
	endLight := endInner + shadowW - 4
	endBase := endInner - 3

	// 起点 X=0：右侧起点固定区无阴影；左侧终点固定区内侧 [115,115+W] 有阴影，
	// 外沿（贴终点固定区）深、向中间渐浅；终点固定区底色仍不透明 FillAlter。
	tfxMustPixel(t, tt, startNoShadow, y, base, "RTL 起点无起点阴影（右侧固定区外沿）")
	tfxMustPixel(t, tt, endBase, y, base, "RTL 终点固定格底")
	if tfxPixelIs(tt, endDark, y, base) || gray(tt, endDark, y) >= baseGray {
		t.Errorf("RTL 起点应在终点固定区内侧显示暗阴影: px=%v base=%v", tfxPixel(tt, endDark, y), base)
	}
	if gray(tt, endDark, y) >= gray(tt, endLight, y) {
		t.Errorf("RTL 终点阴影应从固定区内侧向右渐浅: x=%v gray=%d x=%v gray=%d", endDark, gray(tt, endDark, y), endLight, gray(tt, endLight, y))
	}

	// 滚到逻辑终点：终点阴影隐藏（左侧固定区底色），起点阴影显示在右侧起点
	// 固定区内侧 [315-W,315]，从右（贴固定区）向左渐浅。
	rtlScrollHeader(tt, 2000)
	tfxMustPixel(t, tt, endInner+2, y, base, "RTL 终点应隐藏终点阴影（左侧固定区内侧）")
	startEdge := startInner - 2
	startFar := startInner - shadowW + 4
	if tfxPixelIs(tt, startEdge, y, base) || gray(tt, startEdge, y) >= baseGray {
		t.Errorf("RTL 终点应在起点固定区内侧显示暗阴影: px=%v base=%v", tfxPixel(tt, startEdge, y), base)
	}
	if gray(tt, startEdge, y) >= gray(tt, startFar, y) {
		t.Errorf("RTL 起点阴影应从固定区内侧向左渐浅: 内沿 gray=%d 远端 gray=%d", gray(tt, startEdge, y), gray(tt, startFar, y))
	}
}

// TestTableRTLNoOverflowNoShadow：内容宽不超过视口时（无横向滚动）RTL 下
// 两端阴影都隐藏、固定列就位且视觉等同普通列（沿用阶段 A 的未溢出布局：
// 空白留在逻辑终点侧物理左，终点固定列不强行推到视口边）。
func TestTableRTLNoOverflowNoShadow(t *testing.T) {
	cols := []ant.TableColumn{
		{Title: "名称", Width: 100, Fixed: ant.TableFixedLeft, Sortable: true},
		{Title: "备注", Width: 200},
		{Title: "操作", Width: 80, Fixed: ant.TableFixedRight},
	}
	rows := [][]string{{"甲", "说明一", "编辑"}, {"乙", "说明二", "编辑"}}
	var th *ui.Theme
	tt := rtlNewTester(func() {
		th = ui.Current().Theme()
		ant.Table(cols, rows)
	}, 500, 280)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	base := internal.FillAlter(th)
	name, remark, op := tfxRect(t, tt, "名称"), tfxRect(t, tt, "备注"), tfxRect(t, tt, "操作")
	if !tfxNear(name.X+name.W, 475, 1.5) {
		t.Errorf("RTL 未溢出时首列仍贴物理右 475: 名称=%+v", name)
	}
	if !(remark.X < 375 && op.X > 115) {
		t.Errorf("RTL 未溢出时应按普通列序停位（备注在名称左、操作在备注左但不强制贴视口左）: 名称=%v 备注=%v 操作=%v",
			name.X, remark.X, op.X)
	}
	y := name.Y + 3
	for _, x := range []float32{27, 100, 300, 471} {
		tfxMustPixel(t, tt, x, y, base, fmt.Sprintf("RTL 无溢出时表头不应有阴影 x=%v", x))
	}
}

// TestTableRTLSelectionColumn：构建期 RTL 有起点固定列时选择列贴物理最右（逻辑
// 起点偏移 0），随起点固定；全选/半选/行 checkbox/整行点击/Shift/Cmd 切换、
// 固定格不透明底与 hover/选中色都正常。只有终点固定时选择列随内容滚。
func TestTableRTLSelectionColumn(t *testing.T) {
	t.Run("followsStartFixedAtRight", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
			{Title: "状态", Width: 100, Fixed: ant.TableFixedLeft},
			{Title: "备注", Width: 220},
			{Title: "数量", Width: 180},
			{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{"甲", "启用", "说明一", "10", "编辑"}, {"乙", "停用", "说明二", "20", "编辑"}, {"丙", "启用", "说明三", "30", "编辑"}}
		sel := ui.NewSet[int]()
		var th *ui.Theme
		tt := rtlNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableBordered())
		}, 540, 320)
		defer tt.Close()

		all0 := tfxRect(t, tt, "全选")
		name0 := tfxRect(t, tt, "名称")
		cb0 := tfxRect(t, tt, "选择第 1 行")
		text0 := tfxRect(t, tt, "甲")
		// RTL：选择列视觉最右，紧贴名称列右侧；宽 32，行复选框与表头全选同列。
		if !tfxNear(all0.X, name0.X+name0.W, 0.75) {
			t.Fatalf("RTL 选择列应在名称列右侧（全选.X 应≈名称右沿）: 全选=%+v 名称=%+v", all0, name0)
		}
		if wantRight := float32(540 - 24 - 1); !tfxNear(all0.X+all0.W, wantRight, 1.5) {
			t.Errorf("RTL 选择列应贴物理右侧 %v: 全选=%+v", wantRight, all0)
		}
		if !tfxNear(cb0.X, all0.X, 0.75) || !tfxNear(cb0.W, th.Space(8), 0.75) {
			t.Fatalf("RTL 行复选框应位于固定选择列: 全选=%+v 行复选框=%+v selW=%v", all0, cb0, th.Space(8))
		}
		// bordered 逻辑终点缘竖线：RTL 下画在每列物理左缘（name 左缘 = 名称/状态
		// 边界；末逻辑列不画，外框由 table 承担），表头与正文一致。
		borderC := internal.BorderSecondary(th)
		hasBorder := func(x, y float32) bool {
			for px := int(x) - 2; px <= int(x)+2; px++ {
				if tfxPixelIs(tt, float32(px), y, borderC) {
					return true
				}
			}
			return false
		}
		if !hasBorder(name0.X, name0.Y+3) {
			t.Errorf("RTL bordered 固定表头 name/status 间竖线缺失（应为 name 物理左缘 x≈%v）", name0.X)
		}
		if !hasBorder(name0.X, text0.Y-14) {
			t.Errorf("RTL bordered 固定正文 name/status 间竖线缺失（应为 name 物理左缘 x≈%v）", name0.X)
		}

		// 横向滚动：选择列、名称/状态固定列与固定列正文不动。
		note0 := tfxRect(t, tt, "说明一")
		rtlScrollBody(tt, 120)
		all1, name1 := tfxRect(t, tt, "全选"), tfxRect(t, tt, "名称")
		cb1, text1 := tfxRect(t, tt, "选择第 1 行"), tfxRect(t, tt, "甲")
		statusHead1, status1 := tfxRect(t, tt, "状态"), tfxRect(t, tt, "启用")
		note1 := tfxRect(t, tt, "说明一")
		for _, c := range []struct {
			what      string
			got, want float32
		}{{"全选", all1.X, all0.X}, {"名称", name1.X, name0.X}, {"行复选框", cb1.X, cb0.X}, {"甲", text1.X, text0.X}} {
			if !tfxNear(c.got, c.want, 0.75) {
				t.Errorf("RTL 横滚后固定选择列/起点固定列 %s X 移动: %v→%v", c.what, c.want, c.got)
			}
		}
		if !tfxNear(statusHead1.X, status1.X, 0.75) {
			t.Errorf("RTL 选择列左侧状态列表头/正文未同步: 状态=%+v 启用=%+v", statusHead1, status1)
		}
		if got := note1.X - note0.X; !tfxNear(got, 120, 2.5) {
			t.Errorf("RTL 中间列滚动量=%v，期望≈120（向右移）", got)
		}
		if !hasBorder(name1.X, name1.Y+3) || !hasBorder(name1.X, text1.Y-14) {
			t.Errorf("RTL 横滚后 bordered 固定列间竖线缺失（x≈%v）", name1.X)
		}

		// 不透明底与 GroupHover：未选中行选择格/名称格为 Surface；指针落在
		// 中间列时整行 hover，两个固定格都变 FillAlter。
		sx, sy := all0.X+all0.W-3, text0.Y-14
		fx := text0.X - 14
		away := func() {
			tt.MoveTo(ui.Point{X: 3, Y: 3})
			tfxSettle(tt)
		}
		away()
		tfxMustPixel(t, tt, sx, sy, th.Surface, "RTL 未选中行选择固定格底")
		tfxMustPixel(t, tt, fx, sy, th.Surface, "RTL 未选中行名称固定格底")
		tt.MoveTo(note1.Center())
		tfxSettle(tt)
		tfxMustPixel(t, tt, sx, sy, internal.FillAlter(th), "RTL 未选中行 hover 时选择固定格底")
		tfxMustPixel(t, tt, fx, sy, internal.FillAlter(th), "RTL 未选中行 hover 时名称固定格底")
		away()

		// 整行点击替换 / Shift / Cmd 切换；固定格选中底不透明并随 hover 变。
		tfClick(t, tt, "甲")
		tt.Frame()
		if !tfxSetIs(sel, 0) {
			t.Fatalf("RTL 点击固定列整行后应只选第 0 行: %v", sel.Keys())
		}
		away()
		tfxMustPixel(t, tt, sx, sy, ant.SelectionBg(th), "RTL 选中行选择固定格底")
		tfxMustPixel(t, tt, fx, sy, ant.SelectionBg(th), "RTL 选中行名称固定格底")
		tt.MoveTo(note1.Center())
		tfxSettle(tt)
		tfxMustPixel(t, tt, sx, sy, ant.BgHoverColor(th, th.Accent), "RTL 选中行 hover 时选择固定格底")
		tfxMustPixel(t, tt, fx, sy, ant.BgHoverColor(th, th.Accent), "RTL 选中行 hover 时名称固定格底")
		away()

		tfClick(t, tt, "全选")
		tt.Frame()
		if !tfxSetIs(sel, 0, 1, 2) {
			t.Fatalf("RTL 表头全选应选中全部 3 行: %v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); !a.Checked || a.Mixed {
			t.Errorf("RTL 全选后表头应 Checked 且非 Mixed: %+v", a)
		}
		if !tt.Checked("选择第 2 行") {
			t.Errorf("RTL 全选后第 2 行 checkbox 应为选中")
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 0 {
			t.Fatalf("RTL 再次点击全选应清空: %v", sel.Keys())
		}
		tfClick(t, tt, "选择第 2 行")
		tt.Frame()
		if !tfxSetIs(sel, 1) {
			t.Fatalf("RTL 点击第 2 行 checkbox 应只切本行: %v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("RTL 选 1/3 行时表头应 Mixed 且非 Checked: %+v", a)
		}
		tfClick(t, tt, "甲")
		tt.Frame()
		if !tfxSetIs(sel, 0) {
			t.Fatalf("RTL 普通整行点击应替换为 {0}: %v", sel.Keys())
		}
		tt.HoldModifiers(ui.Shift)
		tfClick(t, tt, "丙")
		tt.HoldModifiers(0)
		tt.Frame()
		if !tfxSetIs(sel, 0, 2) {
			t.Fatalf("RTL Shift 整行点击应切换第 2 行: %v", sel.Keys())
		}
		tt.HoldModifiers(ui.Cmd)
		tfClick(t, tt, "乙")
		tt.HoldModifiers(0)
		tt.Frame()
		if !tfxSetIs(sel, 0, 1, 2) {
			t.Fatalf("RTL Cmd 整行点击应切换第 1 行: %v", sel.Keys())
		}
		tfClick(t, tt, "丙")
		tt.Frame()
		if !tfxSetIs(sel, 2) {
			t.Fatalf("RTL 普通整行点击应替换为 {2}: %v", sel.Keys())
		}
		tfClick(t, tt, "选择第 1 行")
		tt.Frame()
		if !tfxSetIs(sel, 0, 2) {
			t.Fatalf("RTL 点击第 1 行 checkbox 应只切本行: %v", sel.Keys())
		}
		if n := len(tt.AccessAll()); n == 0 {
			t.Error("RTL 无障碍树为空")
		}
		// 再滚一点：选择列仍贴物理右，选中行选择格底保持 SelectionBg。
		rtlScrollBody(tt, 60)
		all2, name2 := tfxRect(t, tt, "全选"), tfxRect(t, tt, "名称")
		if !tfxNear(all2.X, all0.X, 0.75) || !tfxNear(name2.X, name0.X, 0.75) {
			t.Errorf("RTL 继续滚后固定选择列/名称列移动: 全选 %v→%v 名称 %v→%v", all0.X, all2.X, name0.X, name2.X)
		}
		away()
		tfxMustPixel(t, tt, sx, sy, ant.SelectionBg(th), "RTL 滚动后选中行选择固定格底仍不透明")
	})

	t.Run("onlyEndFixedKeepsSelectionScrolling", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 180},
			{Title: "备注", Width: 400},
			{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{"甲", "说明一", "编辑"}, {"乙", "说明二", "编辑"}}
		sel := ui.NewSet[int]()
		tt := rtlNewTester(func() { ant.Table(cols, rows, ant.TableSelection(sel)) }, 560, 300)
		defer tt.Close()
		all0 := tfxRect(t, tt, "全选")
		cb0 := tfxRect(t, tt, "选择第 1 行")
		op0 := tfxRect(t, tt, "操作")
		name0 := tfxRect(t, tt, "名称")
		if !tfxNear(all0.X+all0.W, 535, 1.5) {
			t.Errorf("RTL 仅终点固定时选择列初始仍应在逻辑起点（物理右）: 全选=%+v", all0)
		}
		rtlScrollBody(tt, 60)
		all1 := tfxRect(t, tt, "全选")
		cb1 := tfxRect(t, tt, "选择第 1 行")
		op1 := tfxRect(t, tt, "操作")
		name1 := tfxRect(t, tt, "名称")
		if got := all1.X - all0.X; !tfxNear(got, 60, 3) {
			t.Errorf("RTL 仅终点固定时选择列应随内容向右滚≈60: 全选 %v→%v (Δ=%v)", all0.X, all1.X, got)
		}
		if got := cb1.X - cb0.X; !tfxNear(got, 60, 3) {
			t.Errorf("RTL 仅终点固定时行 checkbox 应随内容滚≈60: %v→%v", cb0.X, cb1.X)
		}
		if got := name1.X - name0.X; !tfxNear(got, 60, 3) {
			t.Errorf("RTL 仅终点固定时名称列应随内容滚≈60: %v→%v", name0.X, name1.X)
		}
		if !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("RTL 仅终点固定时终点固定操作列不应移动: %v→%v", op0.X, op1.X)
		}
	})
}

// rtlBand 返回 560 宽窗口、rtlCols 无选择列时固定列之间的可见带：起点固定
// 区（名称120+状态100）物理在右 [315,535]，终点固定区（操作90）物理在左
// [25,115]，可见带即 [115,315]。
func rtlBand() (float32, float32) { return 25 + 90, 560 - 24 - 1 - 220 }

func rtlInBand(t *testing.T, what string, r ui.Rect, bandL, bandR float32) {
	t.Helper()
	if r.X < bandL-0.75 || r.X+r.W > bandR+0.75 {
		t.Errorf("RTL %s 未完整落在固定列之间的可见带 [%v,%v]: %+v", what, bandL, bandR, r)
	}
}

// TestTableRTLTabRevealAndFocus：构建期 RTL 下 Tab 进入非固定可排序表头/筛选
// 漏斗（含面板关闭回焦的同一入口）时，固定区补偿按 RTL 可见带
// [endTotal, 视口宽-startTotal]=[115,315] 映射：地址/电话整格与焦点环完整露出，
// 固定列（名称/状态/操作）始终贴物理右/左不动；Shift+Tab 逐列返回同样成立。
func TestTableRTLTabRevealAndFocus(t *testing.T) {
	var th *ui.Theme
	tt := rtlNewTester(func() {
		th = ui.Current().Theme()
		ant.Table(rtlCols(), rtlRows())
	}, 560, 340)
	defer tt.Close()
	_ = th
	bandL, bandR := rtlBand()
	if !tfxNear(bandR-bandL, 200, 1) {
		t.Fatalf("前提：RTL 固定列之间可见带应约 200 宽，实际 [%v,%v]=%v", bandL, bandR, bandR-bandL)
	}
	flt := tfFilterLabel("状态")
	addrFlt := tfFilterLabel("地址")
	name0 := tfxRect(t, tt, "名称")
	status0 := tfxRect(t, tt, "状态")
	op0 := tfxRect(t, tt, "操作")
	phone0 := tfxRect(t, tt, "电话")
	if phone0.X+phone0.W > 25 {
		t.Fatalf("前提：RTL 电话列表头应初始在物理左缘之外（被终点固定区遮住/视口外），phone=%+v", phone0)
	}
	inFixedStart := func(what string, r ui.Rect) {
		t.Helper()
		if r.X < bandR-0.75 || r.X+r.W > 535+0.75 {
			t.Errorf("RTL 起点固定区焦点 %s 超出 [%v,535]: %+v", what, bandR, r)
		}
	}
	var seq []string
	sawName, sawStatusFilter, sawAddr, sawAddrFilter, sawPhone := false, false, false, false, false
	for i := 0; i < 20; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Frame()
		cur := tfFocusedName(tt)
		seq = append(seq, cur)
		switch cur {
		case "名称":
			sawName = true
			if r := tfxRect(t, tt, "名称"); !tfxNear(r.X, name0.X, 0.75) {
				t.Errorf("RTL 聚焦固定排序头时 X 移动: %v→%v", name0.X, r.X)
			}
		case flt:
			sawStatusFilter = true
			inFixedStart("固定列漏斗 "+flt, tfxRect(t, tt, flt))
		case "地址":
			sawAddr = true
			r := tfxRect(t, tt, "地址")
			rtlInBand(t, "Tab 地址", r, bandL, bandR)
			if l, rr := tfxRingSides(tt, r); !l || !rr {
				t.Errorf("RTL Tab 到地址时焦点环被固定格裁掉: left=%v right=%v rect=%+v", l, rr, r)
			}
		case "电话":
			sawPhone = true
			r := tfxRect(t, tt, "电话")
			rtlInBand(t, "Tab 电话", r, bandL, bandR)
			if l, rr := tfxRingSides(tt, r); !l || !rr {
				t.Errorf("RTL Tab 到电话时焦点环被固定格裁掉: left=%v right=%v rect=%+v", l, rr, r)
			}
		case addrFlt:
			sawAddrFilter = true
			rtlInBand(t, "Tab "+addrFlt, tfxRect(t, tt, addrFlt), bandL, bandR)
			rtlInBand(t, "Tab 地址漏斗所在表头", tfxRect(t, tt, "地址"), bandL, bandR)
		}
		if cur == "电话" {
			break
		}
	}
	if !sawName || !sawStatusFilter || !sawAddr || !sawAddrFilter || !sawPhone {
		t.Fatalf("RTL Tab 序列未覆盖固定排序头/固定漏斗/地址(含漏斗)/屏外电话: seq=%v", seq)
	}
	phone1 := tfxRect(t, tt, "电话")
	rtlInBand(t, "Tab 电话", phone1, bandL, bandR)
	if phone1.X < 24 || phone1.X+phone1.W > 536 {
		t.Errorf("RTL Tab 到屏外列后未横滚进入视口: 电话初始 %+v → 聚焦后 %+v", phone0, phone1)
	}
	if phone1.X < phone0.X+80 {
		t.Errorf("RTL Tab 到屏外列未触发横滚（内容应向右移）: 电话 X %v→%v", phone0.X, phone1.X)
	}
	name1, status1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "状态"), tfxRect(t, tt, "操作")
	if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(status1.X, status0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
		t.Errorf("RTL Tab 揭示普通列时固定列移动: 名称 %v→%v 状态 %v→%v 操作 %v→%v",
			name0.X, name1.X, status0.X, status1.X, op0.X, op1.X)
	}

	// Shift+Tab 逐列返回：电话→地址漏斗→地址→状态漏斗→名称；普通列/漏斗
	// 都在带内，固定列一直贴物理右/左。
	back := false
	sawBackAddr, sawBackAddrFilter := false, false
	for i := 0; i < 20; i++ {
		tt.Key(ui.Shift, ui.KeyTab)
		tt.Frame()
		tt.Frame()
		cur := tfFocusedName(tt)
		seq = append(seq, "<-"+cur)
		switch cur {
		case "名称":
			if tt.Focused("名称") {
				back = true
				r := tfxRect(t, tt, "名称")
				if !tfxNear(r.X, name0.X, 0.75) {
					t.Errorf("RTL Shift+Tab 回到固定排序头后 X 变了: %v→%v", name0.X, r.X)
				}
				if r.X < 24 || r.X+r.W > 536 {
					t.Errorf("RTL 聚焦的固定排序头超出视口: %+v", r)
				}
			}
		case flt:
			inFixedStart("Shift+Tab 固定列漏斗 "+flt, tfxRect(t, tt, flt))
		case "地址":
			sawBackAddr = true
			r := tfxRect(t, tt, "地址")
			rtlInBand(t, "Shift+Tab 地址", r, bandL, bandR)
			if l, rr := tfxRingSides(tt, r); !l || !rr {
				t.Errorf("RTL Shift+Tab 回到地址时焦点环被裁: left=%v right=%v rect=%+v", l, rr, r)
			}
		case "电话":
			r := tfxRect(t, tt, "电话")
			rtlInBand(t, "Shift+Tab 电话", r, bandL, bandR)
		case addrFlt:
			sawBackAddrFilter = true
			rtlInBand(t, "Shift+Tab "+addrFlt, tfxRect(t, tt, addrFlt), bandL, bandR)
			rtlInBand(t, "Shift+Tab 地址漏斗所在表头", tfxRect(t, tt, "地址"), bandL, bandR)
		}
		if cur == "名称" {
			break
		}
	}
	if !back || !sawBackAddr || !sawBackAddrFilter {
		t.Fatalf("RTL Shift+Tab 返回序列不完整: seq=%v", seq)
	}
	name2, op2 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
	if !tfxNear(name2.X, name0.X, 0.75) || !tfxNear(op2.X, op0.X, 0.75) {
		t.Errorf("RTL Shift+Tab 返回后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name2.X, op0.X, op2.X)
	}
}

// TestTableRTLBodyFocusReveal：TableRender 自绘格内可聚焦控件（电话列每行
// ant.Button）在 RTL 下经 Tab 获得焦点时，按整格做固定区补偿：整格（用同列
// 可排序表头 Bounds 代表）与按钮本体/焦点环完整落在 RTL 可见带内，固定列
// 不动。覆盖两端固定与仅终点固定（无起点固定）两种可见带。
func TestTableRTLBodyFocusReveal(t *testing.T) {
	buttonRect := func(t *testing.T, tt *ui.Tester, name string) ui.Rect {
		t.Helper()
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton && a.Name == name {
				return a.Bounds
			}
		}
		t.Fatalf("未找到 RTL 按钮 %q 的无障碍节点", name)
		return ui.Rect{}
	}
	t.Run("leftAndRightFixed", func(t *testing.T) {
		tt := rtlNewTester(func() {
			rows := rtlRows()
			ant.Table(rtlCols(), rows, ant.TableRender(func(row, col int) ui.Element {
				if col == 4 {
					return ant.Button(fmt.Sprintf("查看电话%d", row+1), ant.Size(ant.Small))
				}
				return ui.Text(rows[row][col])
			}))
		}, 560, 340)
		defer tt.Close()
		bandL, bandR := rtlBand()
		name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		sawBtn1, sawBtn2 := false, false
		var b1, b2 ui.Rect
		for i := 0; i < 16; i++ {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Frame()
			switch tfFocusedName(tt) {
			case "查看电话1":
				sawBtn1 = true
				b1 = buttonRect(t, tt, "查看电话1")
				phone := tfxRect(t, tt, "电话")
				rtlInBand(t, "Tab 正文按钮时电话整列", phone, bandL, bandR)
				rtlInBand(t, "Tab 查看电话1 按钮", b1, bandL, bandR)
				if l, rr := tfxRingSides(tt, b1); !l || !rr {
					t.Errorf("RTL 正文按钮 查看电话1 焦点环被固定列/单元格裁掉: left=%v right=%v rect=%+v", l, rr, b1)
				}
			case "查看电话2":
				sawBtn2 = true
				b2 = buttonRect(t, tt, "查看电话2")
				phone := tfxRect(t, tt, "电话")
				rtlInBand(t, "Tab 第二行按钮时电话整列", phone, bandL, bandR)
				rtlInBand(t, "Tab 查看电话2 按钮", b2, bandL, bandR)
				if l, rr := tfxRingSides(tt, b2); !l || !rr {
					t.Errorf("RTL 正文按钮 查看电话2 焦点环被裁掉: left=%v right=%v rect=%+v", l, rr, b2)
				}
			}
			if sawBtn1 && sawBtn2 {
				break
			}
		}
		if !sawBtn1 || !sawBtn2 {
			t.Fatalf("RTL Tab 未到达自定义 TableRender 正文按钮: btn1=%v btn2=%v", sawBtn1, sawBtn2)
		}
		if !tfxNear(b1.X, b2.X, 1) {
			t.Errorf("RTL 同一列两行按钮对齐/滚动位置不稳定: 按钮 %v→%v", b1.X, b2.X)
		}
		name1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("RTL 正文焦点补偿时固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name1.X, op0.X, op1.X)
		}
	})

	t.Run("onlyEndFixed", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 180},
			{Title: "备注", Width: 220},
			{Title: "电话", Width: 180},
			{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{"甲", "备注一", "", "编辑"}, {"乙", "备注二", "", "编辑"}}
		var th *ui.Theme
		tt := rtlNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(cols, rows, ant.TableRender(func(row, col int) ui.Element {
				if col == 2 {
					return ant.Button(fmt.Sprintf("查看电话%d", row+1), ant.Size(ant.Small))
				}
				return ui.Text(rows[row][col])
			}))
		}, 560, 300)
		defer tt.Close()
		_ = th
		// 无起点固定：可见带为终点固定区右沿 [115, 535]（视口内侧右沿）。
		bandL, bandR := float32(115), float32(535)
		op0 := tfxRect(t, tt, "操作")
		phone0 := tfxRect(t, tt, "电话")
		if phone0.X >= bandL {
			t.Fatalf("前提：仅终点固定时 RTL 电话列初始应被左固定区遮住/在带左外: phone=%+v", phone0)
		}
		saw := false
		for i := 0; i < 8; i++ {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Frame()
			if tfFocusedName(tt) == "查看电话1" {
				saw = true
				break
			}
		}
		if !saw {
			t.Fatalf("RTL 仅终点固定时 Tab 未到达正文按钮（focused=%q）", tfFocusedName(tt))
		}
		phone1 := tfxRect(t, tt, "电话")
		b1 := buttonRect(t, tt, "查看电话1")
		rtlInBand(t, "仅终点固定 RTL 电话整列", phone1, bandL, bandR)
		rtlInBand(t, "仅终点固定 RTL 查看电话1 按钮", b1, bandL, bandR)
		if l, rr := tfxRingSides(tt, b1); !l || !rr {
			t.Errorf("RTL 仅终点固定时正文按钮焦点环被裁: left=%v right=%v rect=%+v", l, rr, b1)
		}
		op1 := tfxRect(t, tt, "操作")
		if !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("RTL 仅终点固定时正文焦点补偿把终点固定列滚走: 操作 %v→%v", op0.X, op1.X)
		}
	})
}

// TestTableRTLFocusRevealClamped：RTL 下固定区总宽接近/超过视口时，焦点补偿
// 必须钳在 [0, MaxX]、不 panic：可见带比中间列窄时只对齐逻辑起点缘（RTL 物理
// 右缘），可见带不存在时跳过补偿；焦点保留、固定列不移动。
func TestTableRTLFocusRevealClamped(t *testing.T) {
	cols := []ant.TableColumn{
		{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
		{Title: "状态", Width: 100, Fixed: ant.TableFixedLeft},
		{Title: "区域", Width: 180},
		{Title: "地址", Width: 180, Sortable: true},
		{Title: "电话", Width: 180, Sortable: true},
		{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
	}
	rows := [][]string{{"甲", "启用", "华东", "长宁路 1 号", "13800000001", "编辑"}, {"乙", "停用", "华南", "天河路 2 号", "13900000002", "编辑"}}
	for _, tc := range []struct {
		name string
		w, h float32
	}{
		{"bandNarrowerThanCell", 420, 300},
		{"fixedTotalWiderThanViewport", 300, 300},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := rtlNewTester(func() { ant.Table(cols, rows) }, tc.w, tc.h)
			defer tt.Close()
			name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
			reached := false
			for i := 0; i < 10; i++ {
				tt.Key(0, ui.KeyTab)
				tt.Frame()
				tt.Frame()
				cur := tfFocusedName(tt)
				if cur == "" {
					break
				}
				if cur == "地址" {
					reached = true
					break
				}
			}
			if !reached {
				t.Fatalf("Tab 未到达地址表头（focused=%q）", tfFocusedName(tt))
			}
			name1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
			if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
				t.Errorf("RTL 窄/无可见带时固定列被补偿滚走: 名称 %v→%v 操作 %v→%v", name0.X, name1.X, op0.X, op1.X)
			}
			if !tt.Focused("地址") {
				t.Errorf("RTL 夹取后焦点应仍在地址: %q", tfFocusedName(tt))
			}
			if tc.name == "bandNarrowerThanCell" {
				r := tfxRect(t, tt, "地址")
				// 窗口 420：视口 [25,395]；RTL 可见带 [115, 395-220=175]。
				const bandL, bandR = float32(115), float32(175)
				if !tfxNear(r.X+r.W, bandR, 1.5) {
					t.Errorf("RTL 窄带下地址应只对齐逻辑起点缘（物理右缘 %v）: %+v", bandR, r)
				}
				if r.X+r.W < bandL || r.X > bandR {
					t.Errorf("RTL 窄带下地址焦点格应仍与可见带相交: %+v 带 [%v,%v]", r, bandL, bandR)
				}
			}
		})
	}
}

// TestTableRTLFeatures：构建期 RTL + 固定列下，排序/分页、筛选（面板/回焦/
// 筛选后空态）、空态居中、Ellipsis、紧凑主题、ScrollXDIP 单独使用都保持与 LTR
// 相同的行为语义（仅方向镜像）。
func TestTableRTLFeatures(t *testing.T) {
	t.Run("sortingAndPaging", func(t *testing.T) {
		var pages []int
		tt := rtlNewTester(func() {
			ant.Table(rtlCols(), rtlRows(), ant.TablePageSize(2), ant.TableOnPageChange(func(p int) { pages = append(pages, p) }))
		}, 560, 400)
		defer tt.Close()
		if !tt.HasExactText("甲") || !tt.HasExactText("乙") || tt.HasExactText("丙") {
			t.Fatalf("RTL 第 1 页应显示甲/乙而不显示丙；texts=%v", tt.Texts())
		}
		name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		// 解锁地址列（位于起点固定区左侧）：X=180 时地址格落在可见带 [115,315]。
		rtlScrollHeader(tt, 180)
		addr0 := tfxRect(t, tt, "地址")
		rtlInBand(t, "排序前地址表头", addr0, 115, 315)
		tfClick(t, tt, "地址")
		tt.Frame()
		tt.Frame()
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "地址").Sort; got != ui.SortAscending {
			t.Errorf("RTL 点击地址表头后 aria-sort=%v，期望 SortAscending", got)
		}
		// 地址升序（Go 字符串序）：天河路(乙) < 长宁路(甲) < 长安街(丙)；
		// 第 1 页显示乙/甲，第 2 页是丙。
		if !tt.HasExactText("乙") || !tt.HasExactText("甲") || tt.HasExactText("丙") {
			t.Fatalf("RTL 按地址升序后第 1 页应显示乙/甲而不显示丙；texts=%v", tt.Texts())
		}
		name1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("RTL 排序后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name1.X, op0.X, op1.X)
		}
		// 点击地址表头会触发焦点补偿（把焦点格环留出 pad），但仍保持在可见带内；
		// 不是把横向偏移重置回 X=0（初始地址在 -45）。
		addr1 := tfxRect(t, tt, "地址")
		rtlInBand(t, "排序后地址表头", addr1, 115, 315)
		if addr1.X < 110 {
			t.Errorf("RTL 排序后横向滚动位置被重置回起点: 地址 %v→%v", addr0.X, addr1.X)
		}
		tfClick(t, tt, tfNextPageLabel())
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("丙") || tt.HasExactText("甲") || tt.HasExactText("乙") {
			t.Fatalf("RTL 翻到第 2 页应只显示排序后的第 3 行丙；texts=%v", tt.Texts())
		}
		if len(pages) != 1 || pages[0] != 2 {
			t.Errorf("RTL TableOnPageChange 应收到 [2]: %v", pages)
		}
		name2, op2 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if !tfxNear(name2.X, name0.X, 0.75) || !tfxNear(op2.X, op0.X, 0.75) {
			t.Errorf("RTL 翻页后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name2.X, op0.X, op2.X)
		}
		if addr2 := tfxRect(t, tt, "地址"); !tfxNear(addr2.X, addr1.X, 0.75) {
			t.Errorf("RTL 翻页后横向偏移被重置: 地址 %v→%v", addr1.X, addr2.X)
		}
	})

	t.Run("filteringAndFocusReturn", func(t *testing.T) {
		tt := rtlNewTester(func() {
			ant.Table(rtlCols(), rtlRows(), ant.TableEmpty("没有数据"))
		}, 560, 420)
		defer tt.Close()
		flt := tfFilterLabel("状态")
		name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		tfOpenFilter(t, tt, flt)
		opt := tfxRect(t, tt, "仅启用")
		tfxWithin(t, opt, 560, 420, "RTL 筛选面板选项 仅启用")
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
			t.Errorf("RTL 筛选面板弹层未出现（%q）", tfPopupTitle())
		}
		tfClick(t, tt, "仅启用")
		tt.Frame()
		tfClickConfirm(t, tt)
		if !tt.HasExactText("甲") || !tt.HasExactText("丙") || tt.HasExactText("乙") {
			t.Fatalf("RTL 状态=启用筛选后应显示甲/丙而不显示乙；texts=%v", tt.Texts())
		}
		if got := tfFocusedName(tt); got != flt {
			t.Errorf("RTL 确定筛选后焦点应回到固定列漏斗 %q，实际 %q", flt, got)
		}
		name1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("RTL 筛选后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name1.X, op0.X, op1.X)
		}
	})

	t.Run("emptyCenteredAndNoRTLScroll", func(t *testing.T) {
		tt := rtlNewTester(func() { ant.Table(rtlCols(), nil, ant.TableEmpty("没有数据")) }, 560, 300)
		defer tt.Close()
		r0 := tfxRect(t, tt, "没有数据")
		if c := r0.X + r0.W/2; !tfxNear(c, 280, 2) {
			t.Errorf("RTL 空态应按视口居中（窗口 560 中心 280），实际中心 %v rect=%+v", c, r0)
		}
		name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if !(name0.X+name0.W > 500 && op0.X < 115) {
			t.Errorf("RTL 空态时固定表头应仍贴物理右/左: 名称=%+v 操作=%+v", name0, op0)
		}
		rtlScrollHeader(tt, 2000)
		r1 := tfxRect(t, tt, "没有数据")
		if !tfxNear(r1.X, r0.X, 0.75) {
			t.Errorf("RTL 空态横滚后不应移动: %+v→%+v", r0, r1)
		}
		name1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("RTL 空态横滚后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name1.X, op0.X, op1.X)
		}
	})

	t.Run("filteredEmptyCentered", func(t *testing.T) {
		rows := [][]string{
			{"甲", "启用", "华东", "长宁路 1 号", "13800000001", "备注一", "编辑"},
			{"丙", "启用", "华北", "长安街 3 号", "13700000003", "备注三", "编辑"},
		}
		tt := rtlNewTester(func() {
			ant.Table(rtlCols(), rows, ant.TableEmpty("没有数据"))
		}, 560, 360)
		defer tt.Close()
		flt := tfFilterLabel("状态")
		tfOpenFilter(t, tt, flt)
		tfClick(t, tt, "仅停用")
		tt.Frame()
		tfClickConfirm(t, tt)
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("没有数据") || tt.HasExactText("甲") || tt.HasExactText("丙") {
			t.Fatalf("RTL 筛选无匹配后应只显示空态；texts=%v", tt.Texts())
		}
		if r := tfxRect(t, tt, "没有数据"); !tfxNear(r.X+r.W/2, 280, 2) {
			t.Errorf("RTL 筛选后空态应按视口居中: %+v", r)
		}
	})

	t.Run("ellipsisKeepsFixedWidth", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "长文本", Width: 120, Fixed: ant.TableFixedLeft, Ellipsis: true},
			{Title: "备注", Width: 260},
			{Title: "操作", Width: 100, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{tfLongText, "说明", "编辑"}, {tfLongText, "说明", "编辑"}}
		tt := rtlNewTester(func() { ant.Table(cols, rows) }, 420, 260)
		defer tt.Close()
		long0 := tfxRect(t, tt, tfLongText)
		if long0.W > 120-32+1.5 {
			t.Errorf("RTL 固定 Ellipsis 列正文未裁剪: W=%v（列宽 120，内宽 88）", long0.W)
		}
		if long0.H > 24 {
			t.Errorf("RTL 固定 Ellipsis 列正文应单行: H=%v", long0.H)
		}
		note0, op0 := tfxRect(t, tt, "说明"), tfxRect(t, tt, "编辑")
		rtlScrollBody(tt, 80)
		long1 := tfxRect(t, tt, tfLongText)
		if !tfxNear(long1.X, long0.X, 0.75) || !tfxNear(long1.W, long0.W, 0.75) {
			t.Errorf("RTL 横滚后起点固定 Ellipsis 正文位置/宽度变了: %+v→%+v", long0, long1)
		}
		if got := tfxRect(t, tt, "说明").X - note0.X; !tfxNear(got, 80, 2.5) {
			t.Errorf("RTL 可滚列正文应向右滚移≈80，实际 %v", got)
		}
		if !tfxNear(tfxRect(t, tt, "编辑").X, op0.X, 0.75) {
			t.Errorf("RTL 终点固定列不应随滚移动: %v→%v", op0.X, tfxRect(t, tt, "编辑").X)
		}
	})

	t.Run("compactTheme", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
			{Title: "中列", Sortable: true},
			{Title: "说明"},
			{Title: "备注"},
			{Title: "备注二"},
			{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{"甲", "中一", "说明一", "备注一", "备注二一", "编辑"}}
		var th *ui.Theme
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light(ant.WithDensity(ant.Compact)))
			th = ui.Current().Theme()
			ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Direction(ui.RightToLeft).Children(func() {
				ant.Table(cols, rows, ant.TableBordered(), ant.TableScrollXDIP(500))
			})
		}, 560, 300)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		defer tt.Close()
		name0 := tfxRect(t, tt, "名称")
		mid0 := tfxRect(t, tt, "中列")
		op0 := tfxRect(t, tt, "操作")
		if want := th.Space(30); !tfxNear(mid0.W, want, 1) {
			t.Errorf("RTL 紧凑主题 0 宽列宽应=t.Space(30)=%v，实际 %v", want, mid0.W)
		}
		if !tfxNear(name0.X+name0.W, 535, 1.5) {
			t.Errorf("RTL 紧凑起点固定列应贴物理右 535: 名称=%+v", name0)
		}
		if !(op0.X < 115 && op0.X > 25) {
			t.Errorf("RTL 紧凑终点固定列应贴物理左区 [25,115]: 操作=%+v", op0)
		}
		if !(name0.X > mid0.X && mid0.X > op0.X) {
			t.Errorf("RTL 紧凑列序应反排: 名称=%v 中列=%v 操作=%v", name0.X, mid0.X, op0.X)
		}
		// ScrollXDIP(500) < 210+4*90=570：内容宽 570，四个 0 宽列各得紧凑
		// 默认最小宽 t.Space(30)=90；视口 510 → MaxX=60。滚到底中间列右移 60。
		rtlScrollHeader(tt, 60)
		if r := tfxRect(t, tt, "名称"); !tfxNear(r.X, name0.X, 0.75) {
			t.Errorf("RTL 紧凑横滚后起点固定列移动: %v→%v", name0.X, r.X)
		}
		if r := tfxRect(t, tt, "操作"); !tfxNear(r.X, op0.X, 0.75) {
			t.Errorf("RTL 紧凑横滚后终点固定列移动: %v→%v", op0.X, r.X)
		}
		if r := tfxRect(t, tt, "中列"); !tfxNear(r.X, mid0.X+60, 1.5) {
			t.Errorf("RTL 紧凑横滚到底后中间列应右移≈60: %v→%v", mid0.X, r.X)
		}
	})

	t.Run("scrollXOnlyContainerShadows", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "列一", Width: 200}, {Title: "列二", Width: 200}, {Title: "列三", Width: 200}}
		var th *ui.Theme
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			th = ui.Current().Theme()
			ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Direction(ui.RightToLeft).Children(func() {
				ant.Table(cols, [][]string{{"a", "b", "c"}}, ant.TableScrollXDIP(800))
			})
		}, 560, 260)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		defer tt.Close()
		base := internal.FillAlter(th)
		gray := func(x, y float32) int {
			p := tfxPixel(tt, x, y)
			return int(p[0]) + int(p[1]) + int(p[2])
		}
		head := tfxRect(t, tt, "列一")
		y := head.Y + 8
		const leftEdge, rightEdge = 27.0, 531.0
		shadowW := th.Space(7)
		// RTL 起点应显示视口左缘（终点侧）阴影：暗贴左缘、向右渐浅；右缘无阴影。
		if tfxPixelIs(tt, leftEdge, y, base) || gray(leftEdge, y) >= gray(leftEdge+shadowW-4, y) {
			t.Errorf("RTL ScrollX 起点应显示左缘暗阴影（暗贴左、向右渐浅）: left=%v inner=%v base=%v",
				tfxPixel(tt, leftEdge, y), tfxPixel(tt, leftEdge+shadowW-4, y), base)
		}
		if !tfxPixelIs(tt, rightEdge, y, base) {
			t.Errorf("RTL ScrollX 起点右缘不应有阴影: right=%v base=%v", tfxPixel(tt, rightEdge, y), base)
		}
		// 列序反排（无 Fixed 也由 Row 逻辑方向反排）。
		c1, c2, c3 := tfxRect(t, tt, "列一"), tfxRect(t, tt, "列二"), tfxRect(t, tt, "列三")
		if !(c1.X > c2.X && c2.X > c3.X) {
			t.Errorf("RTL ScrollX 单独使用时列序应反排: 列一=%v 列二=%v 列三=%v", c1.X, c2.X, c3.X)
		}
		// 滚到逻辑终点：左缘阴影隐藏，右缘（起点侧）显示暗贴右缘、向左渐浅；
		// 列三进入视口、列一滚出右侧。
		rtlScrollHeader(tt, 2000)
		c3End, c1End := tfxRect(t, tt, "列三"), tfxRect(t, tt, "列一")
		if !tfxPixelIs(tt, leftEdge, y, base) {
			t.Errorf("RTL ScrollX 终点左缘阴影应隐藏: left=%v base=%v", tfxPixel(tt, leftEdge, y), base)
		}
		if tfxPixelIs(tt, rightEdge, y, base) || gray(rightEdge, y) >= gray(rightEdge-shadowW+4, y) {
			t.Errorf("RTL ScrollX 终点应显示右缘暗阴影（暗贴右、向左渐浅）: right=%v inner=%v base=%v",
				tfxPixel(tt, rightEdge, y), tfxPixel(tt, rightEdge-shadowW+4, y), base)
		}
		if c3End.X < 25 || c3End.X+c3End.W > 535 {
			t.Errorf("RTL ScrollX 滚到终点后列三应进入视口: 列三=%+v", c3End)
		}
		if c1End.X <= 535 {
			t.Errorf("RTL ScrollX 滚到终点后列一应滚出视口右侧: 列一=%+v", c1End)
		}
	})
}

// TestTableRTLFallback：构建期 RTL 下仅 TableVirtualHeightDIP>0 仍回退旧路径
// （不启用固定/横向滚动）；Fixed+ScrollX 与剥离后不传的整图逐字节一致，滚轮
// 不会横滚。TableExpandable 自 C1 起支持 RTL 固定/横滚（不再回退）。
func TestTableRTLFallback(t *testing.T) {
	t.Run("virtualIgnoresFixed", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "编号", Width: 100, Fixed: ant.TableFixedLeft}, {Title: "名称"}, {Title: "备注", Width: 180}}
		rows := make([][]string, 9)
		for i := range rows {
			rows[i] = []string{fmt.Sprintf("%d", i+1), fmt.Sprintf("行%d", i+1), fmt.Sprintf("说明%d", i+1)}
		}
		withFixed := rtlNewTester(func() {
			ant.Table(cols, rows, ant.TableVirtualHeightDIP(120), ant.TableScrollXDIP(900))
		}, 480, 300)
		defer withFixed.Close()
		plain := rtlNewTester(func() {
			ant.Table(tfxStripFixed(cols), rows, ant.TableVirtualHeightDIP(120))
		}, 480, 300)
		defer plain.Close()
		if tfxHash(withFixed) != tfxHash(plain) {
			t.Errorf("RTL 虚拟滚动 + Fixed/ScrollX 应回退旧路径（整图与未传一致）")
		}
		x0 := tfxRect(t, withFixed, "行1").X
		withFixed.Scroll(ui.Point{X: 240, Y: 150}, -120, 0)
		withFixed.Frame()
		withFixed.Frame()
		if x := tfxRect(t, withFixed, "行1").X; !tfxNear(x, x0, 0.75) {
			t.Errorf("RTL 虚拟回退路径不应出现横向滚动: X %v→%v", x0, x)
		}
	})

	t.Run("expandableNoLongerFallsBack", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "编号", Width: 80, Fixed: ant.TableFixedLeft}, {Title: "名称", Width: 200}, {Title: "备注", Width: 220}}
		rows := [][]string{{"1", "甲", "说明一"}, {"2", "子甲", "说明二"}, {"3", "乙", "说明三"}, {"4", "子乙", "说明四"}}
		children := func(i int) []int {
			switch i {
			case 0:
				return []int{1}
			case 2:
				return []int{3}
			}
			return nil
		}
		expA, expB := ui.NewSet[int](0, 2), ui.NewSet[int](0, 2)
		withFixed := rtlNewTester(func() {
			ant.Table(cols, rows, ant.TableExpandable(children, expA), ant.TableScrollXDIP(900))
		}, 540, 320)
		defer withFixed.Close()
		plain := rtlNewTester(func() {
			ant.Table(tfxStripFixed(cols), rows, ant.TableExpandable(children, expB))
		}, 540, 320)
		defer plain.Close()
		withFixed.Advance(400 * time.Millisecond)
		withFixed.Frame()
		plain.Advance(400 * time.Millisecond)
		plain.Frame()
		if tfxHash(withFixed) == tfxHash(plain) {
			t.Errorf("RTL TableExpandable + Fixed/ScrollX 应启用固定模式（不再回退旧树形路径）")
		}
		// RTL 下展开列 + 编号贴物理右，横滚时中间列右移、固定列不动；旧路径无横滚。
		num0, note0 := tfxRect(t, withFixed, "编号"), tfxRect(t, withFixed, "备注")
		rtlScrollHeader(withFixed, 100)
		num1, note1 := tfxRect(t, withFixed, "编号"), tfxRect(t, withFixed, "备注")
		if !tfxNear(num1.X, num0.X, 0.75) {
			t.Errorf("RTL 树形固定模式滚动后编号固定列应不动: %v→%v", num0.X, num1.X)
		}
		if got := note1.X - note0.X; !tfxNear(got, 100, 2.5) {
			t.Errorf("RTL 树形固定模式滚动后中间列应右移≈100，实际 %v", got)
		}
		plainNote0 := tfxRect(t, plain, "备注")
		rtlScrollHeader(plain, 100)
		if got := tfxRect(t, plain, "备注").X - plainNote0.X; !tfxNear(got, 0, 0.75) {
			t.Errorf("RTL 未传 Fixed/ScrollX 的树形旧路径不应横滚，实际位移 %v", got)
		}
	})
}

// TestTableRTLRuntimeDirectionRoundTrip：LTR 构建（有选择列、排序、筛选、已选
// 中行）→ 运行时 SetDirection(RightToLeft) 不重建：固定列/选择列/滚动/阴影/
// 排序筛选状态/选中底/Tab 焦点补偿全部切到 RTL；再 SetDirection(LeftToRight)
// 返回 LTR 同样正确（阴影映射、Shift+Tab 焦点带、选中底）。
func TestTableRTLRuntimeDirectionRoundTrip(t *testing.T) {
	cols := rtlCols()
	cols[2].Sortable = true // 区域：可排序，运行时用于点按升序
	rows := rtlRows()
	sel := ui.NewSet[int]()
	var th *ui.Theme
	tt := tfNewTester(func() {
		th = ui.Current().Theme()
		ant.Table(cols, rows, ant.TableSelection(sel))
	}, 640, 360)
	defer tt.Close()
	gray := func(x, y float32) int {
		p := tfxPixel(tt, x, y)
		return int(p[0]) + int(p[1]) + int(p[2])
	}
	away := func() {
		tt.MoveTo(ui.Point{X: 3, Y: 3})
		tfxSettle(tt)
	}
	// 640 宽窗口：表内视口 [25,615]；选择 32 + 起点固定 220 → 起点总 252，终点
	// 90。LTR 可见带 [277,525]，RTL 可见带 [115,363]。
	const ltrBandL, ltrBandR = float32(277), float32(525)
	const rtlBandL, rtlBandR = float32(115), float32(363)
	shadowW := th.Space(7)
	base := internal.FillAlter(th)
	baseGray := int(base.R) + int(base.G) + int(base.B)

	// --- LTR 初始：选择列最左、顺序列；交互前先排序/筛选/选中/滚动。---
	all0 := tfxRect(t, tt, "全选")
	name0 := tfxRect(t, tt, "名称")
	status0 := tfxRect(t, tt, "状态")
	area0 := tfxRect(t, tt, "区域")
	op0 := tfxRect(t, tt, "操作")
	if !(all0.X < name0.X && name0.X < status0.X && status0.X < area0.X && area0.X < op0.X) {
		t.Fatalf("LTR 初始列序/选择列不对: 全选=%v 名称=%v 状态=%v 区域=%v 操作=%v",
			all0.X, name0.X, status0.X, area0.X, op0.X)
	}
	// 点击区域表头升序：华东(甲) < 华北(丙) < 华南(乙)。
	tfClick(t, tt, "区域")
	tt.Frame()
	tt.Frame()
	if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "区域").Sort; got != ui.SortAscending {
		t.Fatalf("LTR 点击区域后 aria-sort=%v，期望 SortAscending", got)
	}
	yJia, yYi, yBing := tfxRect(t, tt, "甲").Y, tfxRect(t, tt, "乙").Y, tfxRect(t, tt, "丙").Y
	if !(yJia < yBing && yBing < yYi) {
		t.Fatalf("LTR 按区域升序行序应为甲<丙<乙: 甲=%v 乙=%v 丙=%v", yJia, yYi, yBing)
	}
	// 状态筛选=仅启用：保留甲/丙，乙隐藏；焦点回漏斗。
	flt := tfFilterLabel("状态")
	addrFlt := tfFilterLabel("地址")
	tfOpenFilter(t, tt, flt)
	tfClick(t, tt, "仅启用")
	tt.Frame()
	tfClickConfirm(t, tt)
	if !tt.HasExactText("甲") || !tt.HasExactText("丙") || tt.HasExactText("乙") {
		t.Fatalf("LTR 状态筛选=启用后应显示甲/丙而不显示乙；texts=%v", tt.Texts())
	}
	if got := tfFocusedName(tt); got != flt {
		t.Fatalf("LTR 筛选确定后焦点应回 %q，实际 %q", flt, got)
	}
	// 点击固定列正文甲：只选中 idx0。
	tfClick(t, tt, "甲")
	tt.Frame()
	if !tfxSetIs(sel, 0) {
		t.Fatalf("LTR 点击甲后应只选 {0}: %v", sel.Keys())
	}
	// LTR 横滚 120：固定列/选择列不动，区域/地址左移；表头正文同步。
	rtlScrollX := func(dx float32) {
		tt.Scroll(ui.Point{X: 250, Y: 140}, dx, 0)
		tt.Frame()
		tt.Frame()
	}
	rtlScrollX(120)
	allL := tfxRect(t, tt, "全选")
	nameL := tfxRect(t, tt, "名称")
	areaL := tfxRect(t, tt, "区域")
	opL := tfxRect(t, tt, "操作")
	if !tfxNear(allL.X, all0.X, 0.75) || !tfxNear(nameL.X, name0.X, 0.75) || !tfxNear(opL.X, op0.X, 0.75) {
		t.Errorf("LTR 横滚后固定列移动: 全选 %v→%v 名称 %v→%v 操作 %v→%v", all0.X, allL.X, name0.X, nameL.X, op0.X, opL.X)
	}
	if got := areaL.X - area0.X; !tfxNear(got, -120, 2.5) {
		t.Errorf("LTR 横滚后区域表头应左移≈120: %v→%v (Δ=%v)", area0.X, areaL.X, got)
	}

	// --- 切换到 RTL：不重建。X 自动归 0；选择列视觉最右并随起点固定。---
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	allR := tfxRect(t, tt, "全选")
	nameR := tfxRect(t, tt, "名称")
	statusR := tfxRect(t, tt, "状态")
	areaR := tfxRect(t, tt, "区域")
	addrR := tfxRect(t, tt, "地址")
	opR := tfxRect(t, tt, "操作")
	if !tfxNear(allR.X+allR.W, 615, 1.5) {
		t.Errorf("运行时切 RTL 后选择列应贴物理最右 615: 全选=%+v", allR)
	}
	if !tfxNear(allR.X, nameR.X+nameR.W, 0.75) {
		t.Errorf("运行时切 RTL 后选择列应紧邻名称列右侧: 全选=%+v 名称=%+v", allR, nameR)
	}
	if !tfxNear(nameR.X+nameR.W, 615-32, 1.5) {
		t.Errorf("运行时切 RTL 后名称列应贴选择列左侧: 名称=%+v", nameR)
	}
	if !(allR.X > nameR.X && nameR.X > statusR.X && statusR.X > areaR.X && areaR.X > opR.X) {
		t.Errorf("运行时切 RTL 后可见列序应反排: 全选=%v 名称=%v 状态=%v 区域=%v 操作=%v",
			allR.X, nameR.X, statusR.X, areaR.X, opR.X)
	}
	if !tfxNear(areaR.X, 183, 1.5) {
		t.Errorf("运行时切 RTL 后 X 应自动归 0（区域格≈183）: 区域=%+v", areaR)
	}
	if addrR.X >= rtlBandL {
		t.Errorf("运行时切 RTL 后地址列应回到起点侧（初始被终点固定区遮住）: 地址=%+v", addrR)
	}
	if opR.X >= 115 {
		t.Errorf("运行时切 RTL 后终点固定操作列应贴物理左 [25,115]: 操作=%+v", opR)
	}
	// 排序/筛选/选中状态保持：甲/丙可见且甲在上、乙不见；aria-sort 仍升序；
	// sel 仍 {0}。
	if !tt.HasExactText("甲") || !tt.HasExactText("丙") || tt.HasExactText("乙") {
		t.Errorf("运行时切 RTL 后筛选/排序结果丢失；texts=%v", tt.Texts())
	}
	if yJ, yB := tfxRect(t, tt, "甲").Y, tfxRect(t, tt, "丙").Y; !(yJ < yB) {
		t.Errorf("运行时切 RTL 后行序应保持甲在丙上: 甲.Y=%v 丙.Y=%v", yJ, yB)
	}
	if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "区域").Sort; got != ui.SortAscending {
		t.Errorf("运行时切 RTL 后区域排序态丢失: aria-sort=%v", got)
	}
	if !tfxSetIs(sel, 0) {
		t.Errorf("运行时切 RTL 后选择集应保持 {0}: %v", sel.Keys())
	}
	// 选中行固定选择格/名称格底为 SelectionBg（RTL 选择格在右）。
	away()
	textR := tfxRect(t, tt, "甲")
	sxR, syR := allR.X+allR.W-3, textR.Y-14
	fxR := textR.X - 14
	tfxMustPixel(t, tt, sxR, syR, ant.SelectionBg(th), "运行时切 RTL 后选中行选择固定格底")
	tfxMustPixel(t, tt, fxR, syR, ant.SelectionBg(th), "运行时切 RTL 后选中行名称固定格底")
	// RTL 起点 X=0 的阴影：终点固定区（左）内侧有阴影、起点固定区（右）无。
	yR := nameR.Y + 3
	if tfxPixelIs(tt, 117, yR, base) || gray(117, yR) >= baseGray {
		t.Errorf("运行时切 RTL 后起点应在左终点固定区内侧有暗阴影: px=%v base=%v", tfxPixel(tt, 117, yR), base)
	}
	if gray(117, yR) >= gray(115+shadowW-4, yR) {
		t.Errorf("运行时切 RTL 后终点阴影应向右渐浅: 117 gray=%d inner=%d", gray(117, yR), gray(115+shadowW-4, yR))
	}
	// 已排序列的区域表头底色是 FillSecondary（非 FillAlter），不能用区域格
	// 采样“无阴影底”；改在起点固定区最右的选择列表头（FillAlter）验证右侧
	// 固定区无起点阴影。
	tfxMustPixel(t, tt, 600, yR, base, "运行时切 RTL 起点右侧固定区不应有起点阴影")

	// --- RTL 横滚 100（X 增、内容右移）：固定列 + 选择列不动，区域/地址右移；
	// 两端阴影同时显示在正确内侧。---
	tt.Scroll(ui.Point{X: 250, Y: 140}, -100, 0)
	tt.Frame()
	tt.Frame()
	allR2, nameR2, opR2, areaR2, addrR2 := tfxRect(t, tt, "全选"), tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作"), tfxRect(t, tt, "区域"), tfxRect(t, tt, "地址")
	if !tfxNear(allR2.X, allR.X, 0.75) || !tfxNear(nameR2.X, nameR.X, 0.75) || !tfxNear(opR2.X, opR.X, 0.75) {
		t.Errorf("运行时 RTL 横滚后固定列/选择列移动: 全选 %v→%v 名称 %v→%v 操作 %v→%v", allR.X, allR2.X, nameR.X, nameR2.X, opR.X, opR2.X)
	}
	if got := areaR2.X - areaR.X; !tfxNear(got, 100, 2.5) {
		t.Errorf("运行时 RTL 横滚后区域表头应右移≈100: %v→%v (Δ=%v)", areaR.X, areaR2.X, got)
	}
	if got := addrR2.X - addrR.X; !tfxNear(got, 100, 2.5) {
		t.Errorf("运行时 RTL 横滚后地址表头应右移≈100: %v→%v (Δ=%v)", addrR.X, addrR2.X, got)
	}
	if gray(361, yR) >= gray(363-shadowW+4, yR) {
		t.Errorf("运行时 RTL 滚动中起点阴影应在右侧固定区内侧且向左渐浅: 361=%d far=%d", gray(361, yR), gray(363-shadowW+4, yR))
	}
	if gray(117, yR) >= gray(115+shadowW-4, yR) {
		t.Errorf("运行时 RTL 滚动中终点阴影应在左侧固定区内侧且向右渐浅: 117=%d far=%d", gray(117, yR), gray(115+shadowW-4, yR))
	}

	// 滚到 RTL 逻辑终点：终点阴影隐藏，起点阴影保留；固定列仍贴右/左。
	tt.Scroll(ui.Point{X: 250, Y: 140}, -2000, 0)
	tt.Frame()
	tt.Frame()
	allR3, nameR3, opR3 := tfxRect(t, tt, "全选"), tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
	if !tfxNear(allR3.X, allR.X, 0.75) || !tfxNear(nameR3.X, nameR.X, 0.75) || !tfxNear(opR3.X, opR.X, 0.75) {
		t.Errorf("运行时 RTL 滚到终点后固定列移动: 全选 %v→%v 名称 %v→%v 操作 %v→%v", allR.X, allR3.X, nameR.X, nameR3.X, opR.X, opR3.X)
	}
	tfxMustPixel(t, tt, 117, yR, base, "运行时 RTL 终点应隐藏终点阴影（左固定区内侧）")
	if tfxPixelIs(tt, 361, yR, base) || gray(361, yR) >= baseGray {
		t.Errorf("运行时 RTL 终点应在右起点固定区内侧保留暗阴影: px=%v base=%v", tfxPixel(tt, 361, yR), base)
	}

	// Tab 焦点补偿（RTL）：当前焦点在固定列漏斗；Tab 依次到区域/地址/地址漏斗/
	// 电话；每次非固定焦点格/漏斗完整落在 RTL 带 [115,363]，固定列不动。
	sawArea, sawAddr, sawFilter, sawPhone := false, false, false, false
	for i := 0; i < 10; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Frame()
		cur := tfFocusedName(tt)
		switch cur {
		case "区域":
			sawArea = true
			r := tfxRect(t, tt, "区域")
			rtlInBand(t, "运行时 RTL Tab 区域", r, rtlBandL, rtlBandR)
		case "地址":
			sawAddr = true
			r := tfxRect(t, tt, "地址")
			rtlInBand(t, "运行时 RTL Tab 地址", r, rtlBandL, rtlBandR)
			if l, rr := tfxRingSides(tt, r); !l || !rr {
				t.Errorf("运行时 RTL Tab 地址焦点环被裁: left=%v right=%v rect=%+v", l, rr, r)
			}
		case addrFlt:
			sawFilter = true
			rtlInBand(t, "运行时 RTL Tab "+addrFlt, tfxRect(t, tt, addrFlt), rtlBandL, rtlBandR)
			rtlInBand(t, "运行时 RTL Tab 地址漏斗所在表头", tfxRect(t, tt, "地址"), rtlBandL, rtlBandR)
		case "电话":
			sawPhone = true
			r := tfxRect(t, tt, "电话")
			rtlInBand(t, "运行时 RTL Tab 电话", r, rtlBandL, rtlBandR)
			if l, rr := tfxRingSides(tt, r); !l || !rr {
				t.Errorf("运行时 RTL Tab 电话焦点环被裁: left=%v right=%v rect=%+v", l, rr, r)
			}
		}
		if sawPhone {
			break
		}
	}
	if !sawArea || !sawAddr || !sawFilter || !sawPhone {
		t.Fatalf("运行时 RTL Tab 未覆盖区域/地址/地址漏斗/电话: area=%v addr=%v filter=%v phone=%v (focused=%q)",
			sawArea, sawAddr, sawFilter, sawPhone, tfFocusedName(tt))
	}
	if a, n, o := tfxRect(t, tt, "全选"), tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作"); !tfxNear(a.X, allR.X, 0.75) || !tfxNear(n.X, nameR.X, 0.75) || !tfxNear(o.X, opR.X, 0.75) {
		t.Errorf("运行时 RTL Tab 揭示后固定列移动: 全选 %v→%v 名称 %v→%v 操作 %v→%v", allR.X, a.X, nameR.X, n.X, opR.X, o.X)
	}

	// --- 切回 LTR：无需重建；焦点仍在 RTL 下刚聚焦的普通列电话上，方向切换
	// 触发自动重补偿：电话整格/焦点环按 LTR 可见带 [277,525] 重新露出；选择列
	// 回最左、固定列回左/右；排序/筛选/选中保持。---
	tt.SetDirection(ui.LeftToRight)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if !tt.Focused("电话") {
		t.Errorf("运行时切回 LTR 后焦点应仍在电话表头: %q", tfFocusedName(tt))
	}
	phoneL := tfxRect(t, tt, "电话")
	rtlInBand(t, "切回 LTR 自动重补偿电话表头", phoneL, ltrBandL, ltrBandR)
	if l, rr := tfxRingSides(tt, phoneL); !l || !rr {
		t.Errorf("运行时切回 LTR 后已聚焦电话表头焦点环应重新完整露出: left=%v right=%v rect=%+v", l, rr, phoneL)
	}
	allL2, nameL2, statusL2, opL2 := tfxRect(t, tt, "全选"), tfxRect(t, tt, "名称"), tfxRect(t, tt, "状态"), tfxRect(t, tt, "操作")
	if !(allL2.X < nameL2.X && nameL2.X < statusL2.X && statusL2.X < opL2.X) {
		t.Errorf("运行时切回 LTR 后固定列列序应恢复: 全选=%v 名称=%v 状态=%v 操作=%v",
			allL2.X, nameL2.X, statusL2.X, opL2.X)
	}
	if !tfxNear(allL2.X, 25, 1.5) {
		t.Errorf("运行时切回 LTR 后选择列应贴物理最左 25: 全选=%+v", allL2)
	}
	if !tfxNear(nameL2.X, 57, 1.5) {
		t.Errorf("运行时切回 LTR 后起点固定名称列应贴选择列右侧 57: 名称=%+v", nameL2)
	}
	if !tfxNear(opL2.X, op0.X, 1.5) {
		t.Errorf("运行时切回 LTR 后终点固定操作列应贴物理右: 操作=%v 期望≈%v", opL2.X, op0.X)
	}
	if !tt.HasExactText("甲") || !tt.HasExactText("丙") || tt.HasExactText("乙") {
		t.Errorf("运行时切回 LTR 后筛选/排序结果丢失；texts=%v", tt.Texts())
	}
	if yJ, yB := tfxRect(t, tt, "甲").Y, tfxRect(t, tt, "丙").Y; !(yJ < yB) {
		t.Errorf("运行时切回 LTR 后行序应保持甲在丙上: 甲.Y=%v 丙.Y=%v", yJ, yB)
	}
	if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "区域").Sort; got != ui.SortAscending {
		t.Errorf("运行时切回 LTR 后区域排序态丢失: aria-sort=%v", got)
	}
	if !tfxSetIs(sel, 0) {
		t.Errorf("运行时切回 LTR 后选择集应保持 {0}: %v", sel.Keys())
	}
	away()
	textL := tfxRect(t, tt, "甲")
	sxL, syL := allL2.X+3, textL.Y-14
	fxL := textL.X - 14
	tfxMustPixel(t, tt, sxL, syL, ant.SelectionBg(th), "运行时切回 LTR 后选中行选择固定格底")
	tfxMustPixel(t, tt, fxL, syL, ant.SelectionBg(th), "运行时切回 LTR 后选中行名称固定格底")
	// 用户手动滚回逻辑起点（不触发焦点事件，不干扰焦点）：LTR 阴影映射恢复
	// （左起点无、右终点有），区域表头回 277。
	tfxScrollX(tt, -2000)
	areaL2 := tfxRect(t, tt, "区域")
	if !tfxNear(areaL2.X, 277, 1.5) {
		t.Errorf("运行时切回 LTR 手动滚回起点后区域表头应≈277: 区域=%+v", areaL2)
	}
	yL := nameL2.Y + 3
	tfxMustPixel(t, tt, 27, yL, base, "运行时切回 LTR 起点左侧不应有起点阴影")
	if tfxPixelIs(tt, ltrBandR-2, yL, base) || gray(ltrBandR-2, yL) >= baseGray {
		t.Errorf("运行时切回 LTR 起点应在右终点固定区内侧显示暗阴影: px=%v base=%v", tfxPixel(tt, ltrBandR-2, yL), base)
	}
	if gray(ltrBandR-2, yL) >= gray(ltrBandR-shadowW+4, yL) {
		t.Errorf("运行时切回 LTR 终点阴影应向左渐浅: near=%d far=%d", gray(ltrBandR-2, yL), gray(ltrBandR-shadowW+4, yL))
	}

	// Shift+Tab：从电话表头回到地址漏斗/地址，LTR 固定区补偿把焦点格按
	// [277,525] 带入可见带；固定列/选择列仍不动。
	backFilter, backAddr := false, false
	for i := 0; i < 4; i++ {
		tt.Key(ui.Shift, ui.KeyTab)
		tt.Frame()
		tt.Frame()
		cur := tfFocusedName(tt)
		switch cur {
		case addrFlt:
			backFilter = true
			rtlInBand(t, "运行时切回 LTR Shift+Tab 地址漏斗", tfxRect(t, tt, addrFlt), ltrBandL, ltrBandR)
			rtlInBand(t, "运行时切回 LTR Shift+Tab 地址表头", tfxRect(t, tt, "地址"), ltrBandL, ltrBandR)
		case "地址":
			backAddr = true
			r := tfxRect(t, tt, "地址")
			rtlInBand(t, "运行时切回 LTR Shift+Tab 地址", r, ltrBandL, ltrBandR)
			if l, rr := tfxRingSides(tt, r); !l || !rr {
				t.Errorf("运行时切回 LTR Shift+Tab 地址焦点环被裁: left=%v right=%v rect=%+v", l, rr, r)
			}
		}
		if backAddr && backFilter {
			break
		}
	}
	if !backFilter || !backAddr {
		t.Fatalf("运行时切回 LTR Shift+Tab 未覆盖地址漏斗/地址: filter=%v addr=%v focused=%q", backFilter, backAddr, tfFocusedName(tt))
	}
	if a, n, o := tfxRect(t, tt, "全选"), tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作"); !tfxNear(a.X, allL2.X, 0.75) || !tfxNear(n.X, nameL2.X, 0.75) || !tfxNear(o.X, opL2.X, 0.75) {
		t.Errorf("运行时切回 LTR Shift+Tab 后固定列移动: 全选 %v→%v 名称 %v→%v 操作 %v→%v", allL2.X, a.X, nameL2.X, n.X, opL2.X, o.X)
	}
}

// TestTableRTLRuntimePaging：LTR 构建、已横滚并翻到第 2 页前切到 RTL，不重建：
// 固定列重新贴物理右/左，横向偏移归一后仍可横滚；翻页后内容换页、固定列与
// 当前横向偏移保持；不新增重建或分页状态丢失。
func TestTableRTLRuntimePaging(t *testing.T) {
	cols := []ant.TableColumn{
		{Title: "编号", Width: 100, Fixed: ant.TableFixedLeft, Sortable: true},
		{Title: "名称", Width: 180},
		{Title: "备注", Width: 360},
		{Title: "操作", Width: 80, Fixed: ant.TableFixedRight},
	}
	rows := [][]string{
		{"1", "甲", "说明一", "编辑"}, {"2", "乙", "说明二", "编辑"}, {"3", "丙", "说明三", "编辑"},
		{"4", "丁", "说明四", "编辑"}, {"5", "戊", "说明五", "编辑"},
	}
	var pages []int
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TablePageSize(2), ant.TableOnPageChange(func(p int) { pages = append(pages, p) }))
	}, 480, 340)
	defer tt.Close()
	if !tt.HasExactText("甲") || !tt.HasExactText("乙") || tt.HasExactText("丙") {
		t.Fatalf("LTR 第 1 页应显示甲/乙而不显示丙；texts=%v", tt.Texts())
	}
	// LTR 先横滚 80，再切 RTL：X 归 0，编号贴物理右（455-100=355），操作贴左。
	tfxScrollX(tt, 80)
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	num0, name0, op0 := tfxRect(t, tt, "编号"), tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
	if !tfxNear(num0.X, 355, 1.5) || !tfxNear(num0.X+num0.W, 455, 1.5) {
		t.Errorf("运行时切 RTL 后起点固定编号应贴物理右 [355,455]: 编号=%+v", num0)
	}
	if !(op0.X > 25 && op0.X < 105) {
		t.Errorf("运行时切 RTL 后终点固定操作应贴物理左 [25,105]: 操作=%+v", op0)
	}
	if !(num0.X > name0.X && name0.X > op0.X) {
		t.Errorf("运行时切 RTL 后列序应反排: 编号=%v 名称=%v 操作=%v", num0.X, name0.X, op0.X)
	}
	if !tt.HasExactText("甲") || !tt.HasExactText("乙") || tt.HasExactText("丙") {
		t.Errorf("运行时切 RTL 后第 1 页内容变化；texts=%v", tt.Texts())
	}
	// RTL 横滚 60，再翻到第 2 页：丙/丁可见；固定列与名称表头横向位置不变。
	tt.Scroll(ui.Point{X: 240, Y: 140}, -60, 0)
	tt.Frame()
	tt.Frame()
	nameMid := tfxRect(t, tt, "名称")
	numMid, opMid := tfxRect(t, tt, "编号"), tfxRect(t, tt, "操作")
	if !tfxNear(nameMid.X, name0.X+60, 2.5) {
		t.Errorf("运行时 RTL 横滚后名称表头应右移≈60: %v→%v", name0.X, nameMid.X)
	}
	tfClick(t, tt, tfNextPageLabel())
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if !tt.HasExactText("丙") || !tt.HasExactText("丁") || tt.HasExactText("甲") || tt.HasExactText("乙") {
		t.Fatalf("运行时 RTL 翻到第 2 页应显示丙/丁而不显示甲/乙；texts=%v", tt.Texts())
	}
	if len(pages) != 1 || pages[0] != 2 {
		t.Errorf("运行时 RTL TableOnPageChange 应收到 [2]: %v", pages)
	}
	num1, name1, op1 := tfxRect(t, tt, "编号"), tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
	if !tfxNear(num1.X, numMid.X, 0.75) || !tfxNear(name1.X, nameMid.X, 0.75) || !tfxNear(op1.X, opMid.X, 0.75) {
		t.Errorf("运行时 RTL 翻页后固定列/横向偏移不稳定: 编号 %v→%v 名称 %v→%v 操作 %v→%v",
			numMid.X, num1.X, nameMid.X, name1.X, opMid.X, op1.X)
	}
}

func rtlButtonRect(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == name {
			return a.Bounds
		}
	}
	t.Fatalf("未找到 RTL 按钮 %q 的无障碍节点", name)
	return ui.Rect{}
}

// TestTableRTLRuntimeFocusedCellReveal：运行时 SetDirection（LTR→RTL→LTR）
// 时若焦点已在非固定列（可排序表头或 TableRender 正文按钮），无需再按 Tab，
// 固定区补偿也会按新方向的可见带重新把焦点格/按钮带入可见区并露出焦点环；
// 焦点不丢、固定列不移动。
func TestTableRTLRuntimeFocusedCellReveal(t *testing.T) {
	const rtlBandL, rtlBandR = float32(115), float32(315)
	const ltrBandL, ltrBandR = float32(245), float32(445)
	t.Run("sortableHeader", func(t *testing.T) {
		tt := tfNewTester(func() { ant.Table(rtlCols(), rtlRows()) }, 560, 340)
		defer tt.Close()
		reached := false
		for i := 0; i < 10; i++ {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Frame()
			if tfFocusedName(tt) == "地址" {
				reached = true
				break
			}
		}
		if !reached {
			t.Fatalf("LTR Tab 未到达地址表头（focused=%q）", tfFocusedName(tt))
		}
		r := tfxRect(t, tt, "地址")
		rtlInBand(t, "切换前 LTR 地址表头", r, ltrBandL, ltrBandR)
		if l, rr := tfxRingSides(tt, r); !l || !rr {
			t.Fatalf("切换前 LTR 地址表头焦点环应完整可见: left=%v right=%v rect=%+v", l, rr, r)
		}
		name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")

		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tt.Focused("地址") {
			t.Errorf("切到 RTL 后焦点应仍在地址表头: %q", tfFocusedName(tt))
		}
		rR := tfxRect(t, tt, "地址")
		rtlInBand(t, "切到 RTL 后地址表头", rR, rtlBandL, rtlBandR)
		if l, rr := tfxRingSides(tt, rR); !l || !rr {
			t.Errorf("切到 RTL 后已聚焦地址表头焦点环应重新完整露出: left=%v right=%v rect=%+v", l, rr, rR)
		}
		if n, o := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作"); !tfxNear(n.X+n.W, 535, 1.5) || o.X >= 115 {
			t.Errorf("切到 RTL 重补偿时固定列应镜像贴物理右/左: 名称=%+v 操作=%+v（LTR 时名称 X=%v 操作 X=%v）", n, o, name0.X, op0.X)
		}

		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tt.Focused("地址") {
			t.Errorf("切回 LTR 后焦点应仍在地址表头: %q", tfFocusedName(tt))
		}
		rL := tfxRect(t, tt, "地址")
		rtlInBand(t, "切回 LTR 后地址表头", rL, ltrBandL, ltrBandR)
		if l, rr := tfxRingSides(tt, rL); !l || !rr {
			t.Errorf("切回 LTR 后已聚焦地址表头焦点环应重新完整露出: left=%v right=%v rect=%+v", l, rr, rL)
		}
		if n, o := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作"); !tfxNear(n.X, name0.X, 0.75) || !tfxNear(o.X, op0.X, 0.75) {
			t.Errorf("切回 LTR 重补偿时固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, n.X, op0.X, o.X)
		}
	})

	t.Run("customRenderBodyButton", func(t *testing.T) {
		tt := tfNewTester(func() {
			rows := rtlRows()
			ant.Table(rtlCols(), rows, ant.TableRender(func(row, col int) ui.Element {
				if col == 4 {
					return ant.Button(fmt.Sprintf("查看电话%d", row+1), ant.Size(ant.Small))
				}
				return ui.Text(rows[row][col])
			}))
		}, 560, 340)
		defer tt.Close()
		reached := false
		for i := 0; i < 14; i++ {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Frame()
			if tfFocusedName(tt) == "查看电话1" {
				reached = true
				break
			}
		}
		if !reached {
			t.Fatalf("LTR Tab 未到达正文按钮 查看电话1（focused=%q）", tfFocusedName(tt))
		}
		b := rtlButtonRect(t, tt, "查看电话1")
		rtlInBand(t, "切换前 LTR 正文按钮", b, ltrBandL, ltrBandR)
		if l, rr := tfxRingSides(tt, b); !l || !rr {
			t.Fatalf("切换前 LTR 正文按钮焦点环应完整可见: left=%v right=%v rect=%+v", l, rr, b)
		}
		name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")

		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tt.Focused("查看电话1") {
			t.Errorf("切到 RTL 后焦点应仍在正文按钮 查看电话1: %q", tfFocusedName(tt))
		}
		bR := rtlButtonRect(t, tt, "查看电话1")
		rtlInBand(t, "切到 RTL 后电话整列", tfxRect(t, tt, "电话"), rtlBandL, rtlBandR)
		rtlInBand(t, "切到 RTL 后正文按钮", bR, rtlBandL, rtlBandR)
		if l, rr := tfxRingSides(tt, bR); !l || !rr {
			t.Errorf("切到 RTL 后已聚焦正文按钮焦点环应重新完整露出: left=%v right=%v rect=%+v", l, rr, bR)
		}
		if n, o := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作"); !tfxNear(n.X+n.W, 535, 1.5) || o.X >= 115 {
			t.Errorf("切到 RTL 重补偿正文按钮时固定列应镜像贴物理右/左: 名称=%+v 操作=%+v（LTR 时名称 X=%v 操作 X=%v）", n, o, name0.X, op0.X)
		}

		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tt.Focused("查看电话1") {
			t.Errorf("切回 LTR 后焦点应仍在正文按钮 查看电话1: %q", tfFocusedName(tt))
		}
		bL := rtlButtonRect(t, tt, "查看电话1")
		rtlInBand(t, "切回 LTR 后电话整列", tfxRect(t, tt, "电话"), ltrBandL, ltrBandR)
		rtlInBand(t, "切回 LTR 后正文按钮", bL, ltrBandL, ltrBandR)
		if l, rr := tfxRingSides(tt, bL); !l || !rr {
			t.Errorf("切回 LTR 后已聚焦正文按钮焦点环应重新完整露出: left=%v right=%v rect=%+v", l, rr, bL)
		}
		if n, o := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作"); !tfxNear(n.X, name0.X, 0.75) || !tfxNear(o.X, op0.X, 0.75) {
			t.Errorf("切回 LTR 重补偿正文按钮时固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, n.X, op0.X, o.X)
		}
	})
}
