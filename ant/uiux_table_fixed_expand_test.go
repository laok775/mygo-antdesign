package ant_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// 改前（Round 13 结束、C1 之前）锁定的树形普通表整图 SHA-256：无 Fixed 且
// 无 TableScrollXDIP 的旧树形路径必须逐字节不变（含受控 expanded / 选择行）。
const (
	tfeTreeHashExpanded  = "5f01aa3e105fcec08e1bd626f3a71898eca74bf2973bdae99134dedef697852c"
	tfeTreeHashSelection = "a035762a2691aae0ae2ab4a596adf2ac03bc5ac85b629446df5c4694bdefe579"
)

// tfeTreeCols：树形固定列基准场景。列区宽 120+100+180+180+180+60+90=910；
// 展开列 t.Space(8)=32。640 宽窗口内视口约 [25,615]（宽 590）。
// 仅展开（无多选）时 fixedStartTotal=252（展开 32 + 名称 120 + 状态 100），
// fixedFlowW=942, MaxX=352；LTR 可见带 [277,525]（C1 的展开列已计入）。
func tfeTreeCols() []ant.TableColumn {
	return []ant.TableColumn{
		{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
		{Title: "状态", Width: 100, Fixed: ant.TableFixedLeft, Filters: []ant.TableFilterItem{{Label: "仅启用", Value: "启用"}, {Label: "仅停用", Value: "停用"}}},
		{Title: "区域", Width: 180, Sortable: true},
		{Title: "地址", Width: 180, Sortable: true, Filters: []ant.TableFilterItem{{Label: "仅长宁", Value: "长宁路 1 号"}, {Label: "仅天河", Value: "天河路 2 号"}}},
		{Title: "电话", Width: 180, Sortable: true},
		{Title: "备注", Width: 60},
		{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
	}
}

func tfeTreeRows() [][]string {
	return [][]string{
		{"项目A", "启用", "华东", "长宁路 1 号", "13800000001", "备注A", "编辑"},
		{"子项A1", "启用", "华东", "长宁路 1 号", "13800000002", "备注A1", "编辑"},
		{"子项A2", "停用", "华南", "天河路 2 号", "13800000003", "备注A2", "编辑"},
		{"项目B", "停用", "华北", "长安街 3 号", "13800000004", "备注B", "编辑"},
		{"子项B1", "启用", "华北", "长安街 3 号", "13800000005", "备注B1", "编辑"},
	}
}

func tfeTreeKids() func(int) []int {
	return func(row int) []int {
		switch row {
		case 0:
			return []int{1, 2}
		case 3:
			return []int{4}
		}
		return nil
	}
}

func tfeNoFixedCols() []ant.TableColumn {
	cols := tfeTreeCols()
	for i := range cols {
		cols[i].Fixed = ant.TableFixedNone
	}
	return cols
}

func tfeExpandLabel() string {
	return tfLocaleVal(func(l ant.Locale) string { return l.TableExpand })
}

func tfeCollapseLabel() string {
	return tfLocaleVal(func(l ant.Locale) string { return l.TableCollapse })
}

// tfeToggleAt 在无障碍树中按 label 取离 rowText 所在行最近的展开/收起重按钮。
func tfeToggleAt(t *testing.T, tt *ui.Tester, label, rowText string) ui.Rect {
	t.Helper()
	row := tfxRect(t, tt, rowText)
	cy := row.Y + row.H/2
	var best ui.Rect
	bestD := float32(1e9)
	found := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == label {
			d := tfxAbs(a.Bounds.Y + a.Bounds.H/2 - cy)
			if d < bestD {
				bestD, best, found = d, a.Bounds, true
			}
		}
	}
	if !found {
		t.Fatalf("未找到行 %q 的展开/收起按钮 %q；access=%+v", rowText, label, tt.AccessAll())
	}
	if bestD > 20 {
		t.Fatalf("按钮 %q 距行 %q 太远（dy=%v）: %+v", label, rowText, bestD, best)
	}
	return best
}

// tfeCheckShadows 检查 LTR/RTL 两端阴影在指定滚动位置的存在/隐藏与渐变方向。
// 本文件只做精确像素断言时传入 true 的 required 开关；noShadow 时要求采样点
// 等于表头底色 FillAlter（已排序列底色不同则不要采样）。
func tfeGrayAt(tt *ui.Tester, x, y float32) int {
	p := tfxPixel(tt, x, y)
	return int(p[0]) + int(p[1]) + int(p[2])
}

// TestTableFixedExpandGeometry：树形 + 固定列几何：
//   - 双侧固定 + TableScrollXDIP：展开列贴起点，首数据列偏移含展开列；横滚前/中
//     段/末端固定列与展开箭头不动，中间列移动；MaxX 含展开列（滚到最远）。
//   - 仅起点固定：展开列固定、终点侧无固定；阴影从起点固定区内侧与视口右缘显示。
//   - 仅终点固定：展开列不 Sticky，随内容滚；终点固定列贴右。
//   - ScrollX-only + 展开：展开列随内容滚；箭头 Tab 焦点补偿可把它带回可见区。
func TestTableFixedExpandGeometry(t *testing.T) {
	t.Run("bothFixed", func(t *testing.T) {
		tt := tfNewTester(func() {
			ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)), ant.TableScrollXDIP(900))
		}, 640, 400)
		defer tt.Close()
		name0 := tfxRect(t, tt, "名称")
		area0 := tfxRect(t, tt, "区域")
		addr0 := tfxRect(t, tt, "地址")
		op0 := tfxRect(t, tt, "操作")
		collapse := tfeCollapseLabel()
		tg0 := tfeToggleAt(t, tt, collapse, "项目A")
		tgX0 := tg0.X + tg0.W/2
		if !tfxNear(name0.X, 57, 1.5) {
			t.Errorf("树形固定起点：名称格应紧邻展开列（X≈57）: 名称=%+v", name0)
		}
		if !tfxNear(tgX0, 41, 2) {
			t.Errorf("展开箭头应在展开列 [25,57] 中心≈41: toggle=%+v", tg0)
		}
		if !tfxNear(area0.X, 277, 1.5) {
			t.Errorf("区域表头起点应含展开列 32+名称120+状态100=252: 区域=%+v", area0)
		}
		if !tfxNear(addr0.X, 457, 1.5) {
			t.Errorf("地址表头 X 应为 457: 地址=%+v", addr0)
		}
		if !(op0.X > 525 && op0.X < 615) {
			t.Errorf("终点固定操作列应贴物理右 [525,615]: 操作=%+v", op0)
		}
		// 树缩进：子行文本比父行左沿深 24（首数据列内）。
		if got := tfxRect(t, tt, "子项A1").X - tfxRect(t, tt, "项目A").X; !tfxNear(got, 24, 1.5) {
			t.Errorf("树子行缩进应≈24 DIP: 项目A.X=%v 子项A1.X=%v Δ=%v", tfxRect(t, tt, "项目A").X, tfxRect(t, tt, "子项A1").X, got)
		}
		// 展开行 0 显示 1/2；行 3 收起，子项B1 隐藏。
		if !tt.HasExactText("子项A1") || !tt.HasExactText("子项A2") || tt.HasExactText("子项B1") {
			t.Fatalf("初始展开态不对: texts=%v", tt.Texts())
		}
		// 横滚 100：展开列/名称/状态/操作不动；区域/地址左移；表头/正文同步。
		addrB0 := tfxRect(t, tt, "长宁路 1 号")
		areaB0 := tfxRect(t, tt, "华东")
		tfxScrollX(tt, 100)
		name1, area1, addr1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "区域"), tfxRect(t, tt, "地址"), tfxRect(t, tt, "操作")
		tg1 := tfeToggleAt(t, tt, collapse, "项目A")
		addrB1 := tfxRect(t, tt, "长宁路 1 号")
		areaB1 := tfxRect(t, tt, "华东")
		if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) || !tfxNear(tg1.X, tg0.X, 0.75) {
			t.Errorf("树形横滚后固定展开列/名称/操作移动: 名称 %v→%v 操作 %v→%v 箭头 %v→%v",
				name0.X, name1.X, op0.X, op1.X, tg0.X, tg1.X)
		}
		if got := area0.X - area1.X; !tfxNear(got, 100, 2.5) {
			t.Errorf("树形横滚后区域表头应左移≈100: %v→%v", area0.X, area1.X)
		}
		if got := addr0.X - addr1.X; !tfxNear(got, 100, 2.5) {
			t.Errorf("树形横滚后地址表头应左移≈100: %v→%v", addr0.X, addr1.X)
		}
		if got := areaB0.X - areaB1.X; !tfxNear(got, 100, 2.5) {
			t.Errorf("树形横滚后区域正文未跟表头同步: 华东 %v→%v", areaB0.X, areaB1.X)
		}
		if got := addrB0.X - addrB1.X; !tfxNear(got, 100, 2.5) {
			t.Errorf("树形横滚后地址正文未跟表头同步: 长宁路 %v→%v", addrB0.X, addrB1.X)
		}
		// 滚到最远端：MaxX=942-590=352（含展开列 32）。若漏算展开列 MaxX 会少 32，
		// 电话/备注位置将偏右 32。此时电话 [285,465]、备注格 [465,525]。
		tfxScrollX(tt, 2000)
		phone2 := tfxRect(t, tt, "电话")
		remark2 := tfxRect(t, tt, "备注")
		name2, op2 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if !tfxNear(phone2.X, 285, 2) {
			t.Errorf("滚到末端时电话表头 X 应≈285（MaxX 含展开列 32）: 电话=%+v", phone2)
		}
		if !tfxNear(remark2.X, 465+16, 2.5) {
			t.Errorf("滚到末端时备注文本应≈481: 备注=%+v", remark2)
		}
		if !tfxNear(name2.X, name0.X, 0.75) || !tfxNear(op2.X, op0.X, 0.75) {
			t.Errorf("滚到末端后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name2.X, op0.X, op2.X)
		}
	})

	t.Run("startFixedOnly", func(t *testing.T) {
		cols := tfeTreeCols()
		cols[len(cols)-1].Fixed = ant.TableFixedNone // 操作不固定，终点侧无固定列
		var th *ui.Theme
		tt := tfNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(cols, tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)))
		}, 640, 400)
		defer tt.Close()
		base := internal.FillAlter(th)
		name0 := tfxRect(t, tt, "名称")
		op0 := tfxRect(t, tt, "操作")
		collapse := tfeCollapseLabel()
		tg0 := tfeToggleAt(t, tt, collapse, "项目A")
		if !tfxNear(tg0.X+tg0.W/2, 41, 2) || !tfxNear(name0.X, 57, 1.5) {
			t.Fatalf("仅起点固定时展开列仍应贴左固定: 名称=%+v 箭头=%+v", name0, tg0)
		}
		if op0.X < 600 {
			t.Fatalf("前提：操作列不固定时应初始在视口外右侧: 操作=%+v", op0)
		}
		// X=0：起点无阴影、终点侧（视口右缘，无固定列）阴影在 [615-W,615]。
		y := name0.Y + 3
		shadowW := th.Space(7)
		tfxMustPixel(t, tt, 280, y, base, "仅起点固定 X=0 起点内侧不应有阴影")
		if tfxPixelIs(tt, 613, y, base) || tfeGrayAt(tt, 613, y) >= tfeGrayAt(tt, 615-shadowW+4, y) {
			t.Errorf("仅起点固定 X=0 视口右缘应有终点侧暗阴影（贴右深、向左浅）: 613=%v far=%v base=%v",
				tfxPixel(tt, 613, y), tfxPixel(tt, 615-shadowW+4, y), base)
		}
		// 中段 X=100：两侧阴影都显示（起点内侧 [277,277+W] 深→浅；终点右缘深→浅）。
		tfxScrollX(tt, 100)
		if tfxPixelIs(tt, 279, y, base) || tfeGrayAt(tt, 279, y) >= tfeGrayAt(tt, 277+shadowW-4, y) {
			t.Errorf("仅起点固定中段起点内侧应显示暗阴影（贴内沿深、向右浅）: 279=%v far=%v base=%v",
				tfxPixel(tt, 279, y), tfxPixel(tt, 277+shadowW-4, y), base)
		}
		if tfxPixelIs(tt, 613, y, base) {
			t.Errorf("仅起点固定中段视口右缘应保留终点侧阴影: 613=%v base=%v", tfxPixel(tt, 613, y), base)
		}
		// 末端 X=MaxX=352：终点侧阴影隐藏（视口右缘底色），起点阴影保留；
		// 操作列滚入视口 [525,615]；电话 [285,465] 仍在。
		tfxScrollX(tt, 2000)
		phone2, op2 := tfxRect(t, tt, "电话"), tfxRect(t, tt, "操作")
		if !tfxNear(phone2.X, 285, 2) || !tfxNear(op2.X, 541, 2.5) {
			t.Errorf("仅起点固定滚到末端: 电话=%+v 操作=%+v", phone2, op2)
		}
		tfxMustPixel(t, tt, 613, y, base, "仅起点固定末端视口右缘不应有阴影")
		if tfxPixelIs(tt, 279, y, base) || tfeGrayAt(tt, 279, y) >= tfeGrayAt(tt, 277+shadowW-4, y) {
			t.Errorf("仅起点固定末端起点内侧应保留暗阴影: 279=%v far=%v base=%v",
				tfxPixel(tt, 279, y), tfxPixel(tt, 277+shadowW-4, y), base)
		}
	})

	t.Run("endFixedOnly", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 180},
			{Title: "备注", Width: 310},
			{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{"项目A", "说明A", "编辑"}, {"子项A1", "说明A1", "编辑"}, {"子项A2", "说明A2", "编辑"}, {"项目B", "说明B", "编辑"}, {"子项B1", "说明B1", "编辑"}}
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)))
		}, 640, 360)
		defer tt.Close()
		collapse := tfeCollapseLabel()
		tg0 := tfeToggleAt(t, tt, collapse, "项目A")
		name0 := tfxRect(t, tt, "名称")
		op0 := tfxRect(t, tt, "操作")
		if !tfxNear(tg0.X+tg0.W/2, 41, 2) {
			t.Fatalf("仅终点固定 X=0 展开列不固定，应在内容起点物理左≈41: 箭头=%+v", tg0)
		}
		if !tfxNear(name0.X, 73, 1.5) {
			t.Fatalf("仅终点固定 X=0 名称表头文本应紧邻展开列（格 57..235，文本 X≈73）: 名称=%+v", name0)
		}
		// 先滚 8：此时箭头仍完整可见（33→25），验证展开列不 Sticky、与名称同步左移。
		tfxScrollHeader(tt, 8)
		tg1 := tfeToggleAt(t, tt, collapse, "项目A")
		name1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if got := tg1.X - tg0.X; !tfxNear(got, -8, 1.5) {
			t.Errorf("仅终点固定时展开列应随内容左移≈8（不 Sticky）: 箭头 %v→%v", tg0.X, tg1.X)
		}
		if got := name1.X - name0.X; !tfxNear(got, -8, 1.5) {
			t.Errorf("仅终点固定时名称列应随内容左移≈8: %v→%v", name0.X, name1.X)
		}
		if !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("仅终点固定时操作列不应移动: %v→%v", op0.X, op1.X)
		}
		// 滚到 MaxX=(180+310+90+32)-590=22：名称随内容左移 22，终点操作不动。
		tfxScrollHeader(tt, 2000)
		name2, op2 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if got := name2.X - name0.X; !tfxNear(got, -22, 1.5) {
			t.Errorf("仅终点固定滚到末端名称应随内容左移≈22: %v→%v", name0.X, name2.X)
		}
		if !tfxNear(op2.X, op0.X, 0.75) {
			t.Errorf("仅终点固定滚到末端操作列不应移动: %v→%v", op0.X, op2.X)
		}
	})

	t.Run("scrollXOnly", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "名称", Width: 178}, {Title: "备注", Width: 310}, {Title: "操作", Width: 90}}
		rows := [][]string{{"项目A", "说明A", "编辑"}, {"子项A1", "说明A1", "编辑"}, {"子项A2", "说明A2", "编辑"}, {"项目B", "说明B", "编辑"}, {"子项B1", "说明B1", "编辑"}}
		// 列宽和 578 + 展开 32 = 610；ScrollXDIP(590) 只约束列区 → contentW=590,
		// fixedFlowW=622, MaxX=32；无 Fixed（fixedMode 仅由 ScrollX 开启），展开列
		// 不 Sticky。滚到末端后 Tab 到收起的箭头，焦点补偿应把展开格带回可见区。
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)), ant.TableScrollXDIP(590))
		}, 640, 360)
		defer tt.Close()
		collapse := tfeCollapseLabel()
		tg0 := tfeToggleAt(t, tt, collapse, "项目A")
		name0 := tfxRect(t, tt, "名称")
		if !tfxNear(tg0.X+tg0.W/2, 41, 2) {
			t.Fatalf("ScrollX-only X=0 展开列应在逻辑起点≈41: 箭头=%+v", tg0)
		}
		tfxScrollHeader(tt, 2000)
		nameMax := tfxRect(t, tt, "名称")
		if !tfxNear(nameMax.X, name0.X-32, 1.5) {
			t.Errorf("ScrollX-only 滚到末端名称应左移 MaxX=32（含展开列）: %v→%v", name0.X, nameMax.X)
		}
		// 展开箭头此时已滚出左缘（X≈9），Tab 聚焦后应自动补偿回可见区。
		reached := false
		for i := 0; i < 4; i++ {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Frame()
			if tfFocusedName(tt) == collapse {
				reached = true
				break
			}
		}
		if !reached {
			t.Fatalf("ScrollX-only 滚到末端 Tab 未到达展开箭头（focused=%q）", tfFocusedName(tt))
		}
		tg1 := tfeToggleAt(t, tt, collapse, "项目A")
		rtlInBand(t, "ScrollX-only 滚动后 Tab 展开箭头", tg1, 25, 615)
		if l, rr := tfxRingSides(tt, tg1); !l || !rr {
			t.Errorf("ScrollX-only 滚动后 Tab 展开箭头焦点环被裁: left=%v right=%v rect=%+v", l, rr, tg1)
		}
		name1 := tfxRect(t, tt, "名称")
		if !tfxNear(name1.X, 73, 2) {
			t.Errorf("ScrollX-only 焦点补偿应把展开列/名称带回起点附近（名称文本 X≈73）: 名称=%+v", name1)
		}
	})
}

// TestTableFixedExpandFoldAndBackground：受控展开/收起在树形固定模式下工作；
// 子行可见/隐藏、首列缩进 24 DIP、展开格固定时表头/正文对齐与不透明底、
// 整行 hover 经 GroupHover 透到固定展开格（无多选时）；固定列坐标不变。
func TestTableFixedExpandFoldAndBackground(t *testing.T) {
	expanded := ui.NewSet[int]()
	var th *ui.Theme
	tt := tfNewTester(func() {
		th = ui.Current().Theme()
		ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), expanded))
	}, 640, 400)
	defer tt.Close()
	expand, collapse := tfeExpandLabel(), tfeCollapseLabel()
	if tt.HasExactText("子项A1") || tt.HasExactText("子项A2") || tt.HasExactText("子项B1") {
		t.Fatalf("初始全收起时应无任何子行；texts=%v", tt.Texts())
	}
	name0 := tfxRect(t, tt, "名称")
	rootA0 := tfxRect(t, tt, "项目A")
	if !tfxNear(name0.X, 57, 1.5) || !tfxNear(rootA0.X, 73, 1.5) {
		t.Fatalf("收起态固定展开列/名称/正文缩进对齐不对: 名称=%+v 项目A=%+v", name0, rootA0)
	}
	// 展开根 0：点击它自己的箭头；子行 A1/A2 显示，B1 仍隐藏。
	tgExpandA := tfeToggleAt(t, tt, expand, "项目A")
	tt.ClickAt(tgExpandA.Center())
	tt.Frame()
	tt.Frame()
	if !expanded.Has(0) || expanded.Has(3) {
		t.Fatalf("点击展开后 expanded 应仅含 0: %v", expanded.Keys())
	}
	if !tt.HasExactText("子项A1") || !tt.HasExactText("子项A2") || tt.HasExactText("子项B1") {
		t.Fatalf("展开 A 后子行可见性不对: texts=%v", tt.Texts())
	}
	if !tfxNear(tfxRect(t, tt, "子项A1").X, rootA0.X+24, 1.5) ||
		!tfxNear(tfxRect(t, tt, "子项A2").X, rootA0.X+24, 1.5) {
		t.Errorf("展开后子行应缩进 24 DIP: 项目A=%v 子项A1=%v 子项A2=%v",
			rootA0.X, tfxRect(t, tt, "子项A1").X, tfxRect(t, tt, "子项A2").X)
	}
	// 固定展开列：表头 [25,57] FillAlter；正文展开格 opaque Surface(未选中)，
	// hover 整行（指针在名称固定格）时变 FillAlter。子行无箭头也应有不透明底。
	tgCollapseA := tfeToggleAt(t, tt, collapse, "项目A")
	nameA := tfxRect(t, tt, "名称")
	if !tfxNear(tgCollapseA.X+tgCollapseA.W/2, 41, 2) || !tfxNear(nameA.X, 57, 1.5) {
		t.Errorf("展开后固定展开列/名称应仍在原位: 名称=%+v 箭头=%+v", nameA, tgCollapseA)
	}
	headerExpX, headerY := float32(31), nameA.Y+3
	tfxMustPixel(t, tt, headerExpX, headerY, internal.FillAlter(th), "树形固定展开列表头底")
	childA1 := tfxRect(t, tt, "子项A1")
	childExpX, childY := float32(31), childA1.Y-14
	away := func() {
		tt.MoveTo(ui.Point{X: 3, Y: 3})
		tfxSettle(tt)
	}
	away()
	tfxMustPixel(t, tt, childExpX, childY, th.Surface, "树形固定展开格（子行）未选中/未 hover 时底")
	tt.MoveTo(childA1.Center())
	tfxSettle(tt)
	tfxMustPixel(t, tt, childExpX, childY, internal.FillAlter(th), "树形固定展开格（子行）整行 hover 时 GroupHover 底")
	away()
	tfxMustPixel(t, tt, childExpX, childY, th.Surface, "树形固定展开格 hover 离开后恢复 Surface")

	// 展开根 3：点自己的 Expand 箭头（此时唯一；根 0 已是 Collapse）。
	tgExpandB := tfeToggleAt(t, tt, expand, "项目B")
	tt.ClickAt(tgExpandB.Center())
	tt.Frame()
	tt.Frame()
	if !expanded.Has(0) || !expanded.Has(3) || !tt.HasExactText("子项B1") {
		t.Fatalf("展开 B 后应显示子项B1 且受控集含 0/3: %v texts=%v", expanded.Keys(), tt.Texts())
	}
	if got := tfxRect(t, tt, "子项B1").X - tfxRect(t, tt, "项目B").X; !tfxNear(got, 24, 1.5) {
		t.Errorf("根 3 子行缩进应≈24: %v", got)
	}
	// 收起根 0：点它自己的 Collapse；A 子行隐藏，B 子行保留。
	tgCollapseA2 := tfeToggleAt(t, tt, collapse, "项目A")
	tt.ClickAt(tgCollapseA2.Center())
	tt.Frame()
	tt.Frame()
	if expanded.Has(0) || !expanded.Has(3) || tt.HasExactText("子项A1") || tt.HasExactText("子项A2") || !tt.HasExactText("子项B1") {
		t.Fatalf("收起 A 后 expanded=%v texts=%v", expanded.Keys(), tt.Texts())
	}
	// 收起根 3。
	tgCollapseB := tfeToggleAt(t, tt, collapse, "项目B")
	tt.ClickAt(tgCollapseB.Center())
	tt.Frame()
	tt.Frame()
	if expanded.Len() != 0 || tt.HasExactText("子项B1") {
		t.Fatalf("收起 B 后应无展开行/无子行: expanded=%v texts=%v", expanded.Keys(), tt.Texts())
	}
	// 折叠后固定列与树缩进基准坐标不变。
	if !tfxNear(tfxRect(t, tt, "名称").X, name0.X, 0.75) ||
		!tfxNear(tfxRect(t, tt, "项目A").X, rootA0.X, 0.75) ||
		!tfxNear(tfeToggleAt(t, tt, expand, "项目A").X, tgExpandA.X, 0.75) {
		t.Errorf("展开/收起循环后固定列/缩进位置漂移")
	}
}

// TestTableFixedExpandSelection：选择列 + 展开列的起点顺序（选择列 32 → 展开列
// 32 → 名称 120 → 状态 100），固定选择格/展开格的 Surface/GroupHover/SelectionBg/
// BgHoverColor 底、树形行点击与全选半选/清空；Tab 顺序含全选、表头控件、
// 行选择框、展开/收起箭头；横滚时选择/展开/名称/操作固定。
func TestTableFixedExpandSelection(t *testing.T) {
	sel := ui.NewSet[int]()
	var th *ui.Theme
	tt := tfNewTester(func() {
		th = ui.Current().Theme()
		ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)), ant.TableSelection(sel))
	}, 640, 400)
	defer tt.Close()
	expand, collapse := tfeExpandLabel(), tfeCollapseLabel()
	all0 := tfxRect(t, tt, "全选")
	name0 := tfxRect(t, tt, "名称")
	area0 := tfxRect(t, tt, "区域")
	addr0 := tfxRect(t, tt, "地址")
	op0 := tfxRect(t, tt, "操作")
	cb0 := tfxRect(t, tt, "选择第 1 行")
	tg0 := tfeToggleAt(t, tt, collapse, "项目A")
	if !tfxNear(all0.X, 25, 1.5) || !tfxNear(all0.X+all0.W, 57, 1.5) {
		t.Errorf("选择列应贴逻辑起点 [25,57]: 全选=%+v", all0)
	}
	if !tfxNear(tg0.X+tg0.W/2, 73, 2) {
		t.Errorf("展开列应在选择列之后 [57,89]，箭头中心≈73: 箭头=%+v", tg0)
	}
	if !tfxNear(name0.X, 89, 1.5) {
		t.Errorf("选择+展开后名称格应 X≈89（25+32+32）: 名称=%+v", name0)
	}
	if !tfxNear(area0.X, 309, 1.5) || !tfxNear(addr0.X, 489, 1.5) {
		t.Errorf("选择+展开后起点总宽应为 284（区域 X≈309、地址 X≈489）: 区域=%+v 地址=%+v", area0, addr0)
	}
	if !tfxNear(op0.X, 541, 2.5) {
		t.Errorf("终点固定操作列应贴物理右（文本 X≈541）: 操作=%+v", op0)
	}
	if !tfxNear(cb0.X, 25, 0.75) || !tfxNear(cb0.W, th.Space(8), 0.75) {
		t.Errorf("行复选框应在固定选择列 [25,57]: %+v", cb0)
	}

	// 横滚 100：选择列/展开列/名称/操作固定；区域/地址左移 100；箭头不动。
	tfxScrollX(tt, 100)
	all1, name1, tg1, op1, area1, addr1 := tfxRect(t, tt, "全选"), tfxRect(t, tt, "名称"), tfeToggleAt(t, tt, collapse, "项目A"), tfxRect(t, tt, "操作"), tfxRect(t, tt, "区域"), tfxRect(t, tt, "地址")
	if !tfxNear(all1.X, all0.X, 0.75) || !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(tg1.X, tg0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
		t.Errorf("选择+展开横滚后固定列移动: 全选 %v→%v 名称 %v→%v 箭头 %v→%v 操作 %v→%v",
			all0.X, all1.X, name0.X, name1.X, tg0.X, tg1.X, op0.X, op1.X)
	}
	if got := area0.X - area1.X; !tfxNear(got, 100, 2.5) {
		t.Errorf("选择+展开横滚后区域应左移≈100: %v→%v", area0.X, area1.X)
	}
	if got := addr0.X - addr1.X; !tfxNear(got, 100, 2.5) {
		t.Errorf("选择+展开横滚后地址应左移≈100: %v→%v", addr0.X, addr1.X)
	}

	// 固定格底色：x=选择格内（全选.X+3），x=展开格内（61，位于 [57,89] 且避开
	// 箭头 65..81），x=名称格内（正文 X-14）。y 用首行正文 Y-14。
	text0 := tfxRect(t, tt, "项目A")
	sy := text0.Y - 14
	sxSel, sxExp, fxName := all1.X+3, float32(61), text0.X-14
	away := func() {
		tt.MoveTo(ui.Point{X: 3, Y: 3})
		tfxSettle(tt)
	}
	away()
	tfxMustPixel(t, tt, sxSel, sy, th.Surface, "选择+展开未选中选择格底")
	tfxMustPixel(t, tt, sxExp, sy, th.Surface, "选择+展开未选中展开格底（opaque）")
	tfxMustPixel(t, tt, fxName, sy, th.Surface, "选择+展开未选中名称格底")
	tfxMustPixel(t, tt, 31, name1.Y+3, internal.FillAlter(th), "选择+展开固定展开列表头底")
	// 普通单击行（固定名称格里的项目A）只选本行。
	tfClick(t, tt, "项目A")
	tt.Frame()
	if !tfxSetIs(sel, 0) {
		t.Fatalf("点击树形父行应只选 idx0: %v", sel.Keys())
	}
	if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
		t.Errorf("选 1/5 行时表头应 Mixed 且非 Checked: %+v", a)
	}
	away()
	tfxMustPixel(t, tt, sxSel, sy, ant.SelectionBg(th), "选择+展开选中选择格底")
	tfxMustPixel(t, tt, sxExp, sy, ant.SelectionBg(th), "选择+展开选中展开格底")
	tfxMustPixel(t, tt, fxName, sy, ant.SelectionBg(th), "选择+展开选中名称格底")
	tt.MoveTo(text0.Center())
	tfxSettle(tt)
	tfxMustPixel(t, tt, sxExp, sy, ant.BgHoverColor(th, th.Accent), "选择+展开选中+整行 hover 展开格底")
	away()
	tfxMustPixel(t, tt, sxExp, sy, ant.SelectionBg(th), "选择+展开 hover 离开后展开格恢复选中底")

	// 行 checkbox 只切本行；选 2/5 → Mixed。
	tfClick(t, tt, "选择第 2 行")
	tt.Frame()
	if !tfxSetIs(sel, 0, 1) {
		t.Fatalf("点第 2 行 checkbox 应切 idx1: %v", sel.Keys())
	}
	if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
		t.Errorf("选 2/5 行时表头应 Mixed 且非 Checked: %+v", a)
	}
	// 表头全选：选中全部 5 行（含收起的子行 idx4）；全选按钮/行框态同步。
	tfClick(t, tt, "全选")
	tt.Frame()
	if !tfxSetIs(sel, 0, 1, 2, 3, 4) {
		t.Fatalf("表头全选应选中全部 5 行: %v", sel.Keys())
	}
	if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); !a.Checked || a.Mixed {
		t.Errorf("全选后表头应 Checked 非 Mixed: %+v", a)
	}
	if !tt.Checked("选择第 2 行") || !tt.Checked("选择第 4 行") {
		t.Errorf("全选后可见行 checkbox 应为选中")
	}
	tfClick(t, tt, "全选")
	tt.Frame()
	if sel.Len() != 0 {
		t.Fatalf("再次全选应清空: %v", sel.Keys())
	}
	// 普通行点击替换 + Shift/Cmd 切换（与展开列组合）。
	tfClick(t, tt, "子项A1")
	tt.Frame()
	if !tfxSetIs(sel, 1) {
		t.Fatalf("点击子行应替换为 {1}: %v", sel.Keys())
	}
	tt.HoldModifiers(ui.Shift)
	tfClick(t, tt, "项目B")
	tt.HoldModifiers(0)
	tt.Frame()
	if !tfxSetIs(sel, 1, 3) {
		t.Fatalf("Shift 点击项目B应加选 idx3: %v", sel.Keys())
	}
	tt.HoldModifiers(ui.Cmd)
	tfClick(t, tt, "项目A")
	tt.HoldModifiers(0)
	tt.Frame()
	if !tfxSetIs(sel, 0, 1, 3) {
		t.Fatalf("Cmd 点击项目A应加选 idx0: %v", sel.Keys())
	}
	if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
		t.Errorf("选 3/5 行时表头应 Mixed 且非 Checked: %+v", a)
	}

	// Tab 顺序（新 tester，同场景）：全选 → 名称 → 状态漏斗 → 区域 → 地址 →
	// 地址漏斗 → 电话 → 选择第 1 行 → 收起行(row0) → 选择第 2 行 → 选择第 3 行
	// → 选择第 4 行 → 展开行(row3)。固定选择/展开/名称全程不动。
	sel2 := ui.NewSet[int]()
	tt2 := tfNewTester(func() {
		ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)), ant.TableSelection(sel2))
	}, 640, 400)
	defer tt2.Close()
	flt, addrFlt := tfFilterLabel("状态"), tfFilterLabel("地址")
	wantSeq := []string{"全选", "名称", flt, "区域", "地址", addrFlt, "电话", "选择第 1 行", collapse, "选择第 2 行", "选择第 3 行", "选择第 4 行", expand}
	var gotSeq []string
	for i := 0; i < len(wantSeq); i++ {
		tt2.Key(0, ui.KeyTab)
		tt2.Frame()
		tt2.Frame()
		cur := tfFocusedName(tt2)
		gotSeq = append(gotSeq, cur)
		allT, nameT := tfxRect(t, tt2, "全选"), tfxRect(t, tt2, "名称")
		tgT := tfeToggleAt(t, tt2, collapse, "项目A")
		if !tfxNear(allT.X, 25, 1.5) || !tfxNear(nameT.X, 89, 0.75) || !tfxNear(tgT.X+tgT.W/2, 73, 2) {
			t.Errorf("Tab 到 %q 时固定选择/展开/名称列移位: 全选=%v 名称=%v 箭头=%v", cur, allT, nameT, tgT)
		}
	}
	for i := range wantSeq {
		if gotSeq[i] != wantSeq[i] {
			t.Fatalf("选择+展开 Tab 顺序不符:\ngot =%v\nwant=%v", gotSeq, wantSeq)
		}
	}
}

// TestTableFixedExpandRTL：树形 + 固定列 + RTL。构建期 RTL：选择列/展开列映射
// 到逻辑起点（物理右，选择列最右、展开列其次），起始列序反排、终点固定贴左；
// 滚动时固定选择/展开/名称/操作不动，中间列右移；阴影按 RTL 内侧映射、端点
// 隐藏；缩进在首数据列内按 RTL 逻辑起点（物理右）镜像。运行时 LTR→RTL→LTR
// 切向无需重建：选择/展开互操作、展开态与选中态保持、滚动/命中/背景正确。
func TestTableFixedExpandRTL(t *testing.T) {
	t.Run("buildRTL", func(t *testing.T) {
		var th *ui.Theme
		tt := rtlNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)))
		}, 640, 400)
		defer tt.Close()
		base := internal.FillAlter(th)
		shadowW := th.Space(7)
		collapse := tfeCollapseLabel()
		name0 := tfxRect(t, tt, "名称")
		status0 := tfxRect(t, tt, "状态")
		area0 := tfxRect(t, tt, "区域")
		addr0 := tfxRect(t, tt, "地址")
		op0 := tfxRect(t, tt, "操作")
		tg0 := tfeToggleAt(t, tt, collapse, "项目A")
		if !tfxNear(name0.X+name0.W, 583, 1.5) {
			t.Errorf("RTL 树形固定：名称格应紧邻最右展开列（右缘 583）: 名称=%+v", name0)
		}
		if !tfxNear(tg0.X+tg0.W/2, 599, 2) {
			t.Errorf("RTL 展开列应在逻辑起点最右 [583,615]，箭头中心≈599: 箭头=%+v", tg0)
		}
		if !(name0.X > status0.X && status0.X > area0.X && area0.X > op0.X) {
			t.Errorf("RTL 树形列序应反排（名称 > 状态 > 区域 > 操作）: 名称=%v 状态=%v 区域=%v 操作=%v",
				name0.X, status0.X, area0.X, op0.X)
		}
		if !tfxNear(area0.X, 183, 1.5) || op0.X >= 115 {
			t.Errorf("RTL 树形固定区位置不对: 区域=%+v 操作=%+v（期望区域 183..363，操作贴左 [25,115]）", area0, op0)
		}
		// RTL 树缩进：子行文本右缘比父行少 24（缩进放在物理右/逻辑起点）。
		rootA, childA1 := tfxRect(t, tt, "项目A"), tfxRect(t, tt, "子项A1")
		if got := (rootA.X + rootA.W) - (childA1.X + childA1.W); !tfxNear(got, 24, 1.5) {
			t.Errorf("RTL 树子行缩进应≈24（右缘差）: 项目A=%v 子项A1=%v Δ=%v", rootA, childA1, got)
		}
		if !tt.HasExactText("子项A1") || !tt.HasExactText("子项A2") || tt.HasExactText("子项B1") {
			t.Fatalf("RTL 初始展开态不对: texts=%v", tt.Texts())
		}
		// RTL 起点 X=0 阴影：终点固定区（左）内侧 [115,115+W] 深→浅；起点右侧无。
		y := name0.Y + 3
		tfxMustPixel(t, tt, 359, y, base, "RTL 树形起点右侧不应有起点阴影")
		tfxMustPixel(t, tt, 112, y, base, "RTL 树形终点固定格底")
		if tfxPixelIs(tt, 117, y, base) || tfeGrayAt(tt, 117, y) >= tfeGrayAt(tt, 115+shadowW-4, y) {
			t.Errorf("RTL 树形 X=0 终点内侧应有暗阴影（向右渐浅）: 117=%v far=%v base=%v",
				tfxPixel(tt, 117, y), tfxPixel(tt, 115+shadowW-4, y), base)
		}
		// RTL 横滚 100：固定展开/名称/状态/操作不动；区域/地址右移 100；正文同步。
		addrB0 := tfxRect(t, tt, "长宁路 1 号")
		areaB0 := tfxRect(t, tt, "华东")
		rtlScrollHeader(tt, 100)
		name1, area1, addr1, op1, tg1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "区域"), tfxRect(t, tt, "地址"), tfxRect(t, tt, "操作"), tfeToggleAt(t, tt, collapse, "项目A")
		addrB1 := tfxRect(t, tt, "长宁路 1 号")
		areaB1 := tfxRect(t, tt, "华东")
		if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) || !tfxNear(tg1.X, tg0.X, 0.75) {
			t.Errorf("RTL 树形横滚后固定列/箭头移动: 名称 %v→%v 操作 %v→%v 箭头 %v→%v",
				name0.X, name1.X, op0.X, op1.X, tg0.X, tg1.X)
		}
		if got := area1.X - area0.X; !tfxNear(got, 100, 2.5) {
			t.Errorf("RTL 树形横滚后区域应右移≈100: %v→%v", area0.X, area1.X)
		}
		if got := addr1.X - addr0.X; !tfxNear(got, 100, 2.5) {
			t.Errorf("RTL 树形横滚后地址应右移≈100: %v→%v", addr0.X, addr1.X)
		}
		if got := areaB1.X - areaB0.X; !tfxNear(got, 100, 2.5) {
			t.Errorf("RTL 树形横滚后区域正文未同步: %v→%v", areaB0.X, areaB1.X)
		}
		if got := addrB1.X - addrB0.X; !tfxNear(got, 100, 2.5) {
			t.Errorf("RTL 树形横滚后地址正文未同步: %v→%v", addrB0.X, addrB1.X)
		}
		// 滚到逻辑终点 X=MaxX=352（含展开列）：电话 [175,355]、备注文本 131、
		// 操作固定最左 71；起点固定列与箭头不动；起点阴影保留、终点隐藏。
		rtlScrollHeader(tt, 2000)
		phone2 := tfxRect(t, tt, "电话")
		remark2 := tfxRect(t, tt, "备注")
		name2, op2 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if !tfxNear(phone2.X, 175, 2) || !tfxNear(remark2.X, 131, 2.5) {
			t.Errorf("RTL 树形滚到末端: 电话=%+v 备注=%+v（期望 175..355 / 131）", phone2, remark2)
		}
		if !tfxNear(name2.X, name0.X, 0.75) || !tfxNear(op2.X, op0.X, 0.75) {
			t.Errorf("RTL 树形滚到末端固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name2.X, op0.X, op2.X)
		}
		tfxMustPixel(t, tt, 117, y, base, "RTL 树形末端应隐藏终点阴影（左固定区内侧）")
		if tfxPixelIs(tt, 361, y, base) || tfeGrayAt(tt, 361, y) >= tfeGrayAt(tt, 363-shadowW+4, y) {
			t.Errorf("RTL 树形末端起点内侧应有暗阴影（向左渐浅）: 361=%v far=%v base=%v",
				tfxPixel(tt, 361, y), tfxPixel(tt, 363-shadowW+4, y), base)
		}
	})

	t.Run("runtimeSwitch", func(t *testing.T) {
		sel := ui.NewSet[int]()
		var th *ui.Theme
		expanded := ui.NewSet(0)
		tt := tfNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), expanded), ant.TableSelection(sel))
		}, 640, 400)
		defer tt.Close()
		collapse, expand := tfeCollapseLabel(), tfeExpandLabel()
		// LTR 先点选行 0（项目A），横滚 100，确认展开 + 选择态。
		tfClick(t, tt, "项目A")
		tt.Frame()
		if !tfxSetIs(sel, 0) {
			t.Fatalf("LTR 点击项目A应选 {0}: %v", sel.Keys())
		}
		if !tt.HasExactText("子项A1") || !tt.HasExactText("子项A2") || tt.HasExactText("子项B1") {
			t.Fatalf("LTR 展开态不对: %v", tt.Texts())
		}
		tfxScrollX(tt, 100)
		nameL0 := tfxRect(t, tt, "名称")
		// 切到 RTL：X 自动归 0；选择列视觉最右、展开列其次、名称/状态随后、
		// 终点操作最左；选择/展开态保持。
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		allR := tfxRect(t, tt, "全选")
		nameR := tfxRect(t, tt, "名称")
		statusR := tfxRect(t, tt, "状态")
		areaR := tfxRect(t, tt, "区域")
		opR := tfxRect(t, tt, "操作")
		tgR := tfeToggleAt(t, tt, collapse, "项目A")
		if !tfxNear(allR.X+allR.W, 615, 1.5) {
			t.Errorf("运行时切 RTL 后选择列应贴物理最右 615: 全选=%+v", allR)
		}
		if !tfxNear(tgR.X+tgR.W/2, 567, 2) {
			t.Errorf("运行时切 RTL 后展开列应在选择列左侧、箭头中心≈567: 箭头=%+v", tgR)
		}
		if !tfxNear(nameR.X, 431, 1.5) || !tfxNear(nameR.X+nameR.W, 551, 1.5) {
			t.Errorf("运行时切 RTL 后名称格应为 [431,551]（选择32+展开32+名称120 的反排）: 名称=%+v", nameR)
		}
		if !tfxNear(areaR.X, 151, 1.5) || opR.X >= 115 {
			t.Errorf("运行时切 RTL 后中间/终点位置不对: 区域=%+v 操作=%+v", areaR, opR)
		}
		if !(allR.X > tgR.X+tgR.W/2 && tgR.X+tgR.W/2 > nameR.X && nameR.X > statusR.X && statusR.X > areaR.X && areaR.X > opR.X) {
			t.Errorf("运行时切 RTL 后可见列序应反排（全选>展开>名称>状态>区域>操作）: 全选=%v 箭头=%v 名称=%v 状态=%v 区域=%v 操作=%v",
				allR.X, tgR.X, nameR.X, statusR.X, areaR.X, opR.X)
		}
		if !tfxSetIs(sel, 0) || !expanded.Has(0) || !tt.HasExactText("子项A1") || !tt.HasExactText("子项A2") {
			t.Errorf("运行时切 RTL 后选中/展开态丢失: sel=%v expanded=%v texts=%v", sel.Keys(), expanded.Keys(), tt.Texts())
		}
		// 固定选择/展开/名称底在 RTL 为选中色（选择列最右 [583,615]；展开 [551,583]；
		// 名称文本 X 用固定格内像素）。
		away := func() {
			tt.MoveTo(ui.Point{X: 3, Y: 3})
			tfxSettle(tt)
		}
		away()
		textR := tfxRect(t, tt, "项目A")
		syR := textR.Y - 14
		tfxMustPixel(t, tt, allR.X+3, syR, ant.SelectionBg(th), "运行时切 RTL 后选中行选择固定格底")
		tfxMustPixel(t, tt, 555, syR, ant.SelectionBg(th), "运行时切 RTL 后选中行展开固定格底")
		tfxMustPixel(t, tt, textR.X-14, syR, ant.SelectionBg(th), "运行时切 RTL 后选中行名称固定格底")
		// RTL 横滚 100：固定列/箭头不动；区域/地址右移 100。
		tt.Scroll(ui.Point{X: 250, Y: 140}, -100, 0)
		tt.Frame()
		tt.Frame()
		allR2, nameR2, tgR2, opR2 := tfxRect(t, tt, "全选"), tfxRect(t, tt, "名称"), tfeToggleAt(t, tt, collapse, "项目A"), tfxRect(t, tt, "操作")
		areaR2 := tfxRect(t, tt, "区域")
		if !tfxNear(allR2.X, allR.X, 0.75) || !tfxNear(nameR2.X, nameR.X, 0.75) || !tfxNear(tgR2.X, tgR.X, 0.75) || !tfxNear(opR2.X, opR.X, 0.75) {
			t.Errorf("运行时 RTL 横滚后固定列移动: 全选 %v→%v 名称 %v→%v 箭头 %v→%v 操作 %v→%v",
				allR.X, allR2.X, nameR.X, nameR2.X, tgR.X, tgR2.X, opR.X, opR2.X)
		}
		if got := areaR2.X - areaR.X; !tfxNear(got, 100, 2.5) {
			t.Errorf("运行时 RTL 横滚后区域应右移≈100: %v→%v", areaR.X, areaR2.X)
		}
		// 切换后展开/收起命中：收起根 0 子行隐藏，再展开恢复；固定列位置不变。
		tt.ClickAt(tgR2.Center())
		tt.Frame()
		tt.Frame()
		if expanded.Has(0) || tt.HasExactText("子项A1") || tt.HasExactText("子项A2") {
			t.Errorf("运行时切 RTL 后点击收起应隐藏子行: expanded=%v texts=%v", expanded.Keys(), tt.Texts())
		}
		tgE := tfeToggleAt(t, tt, expand, "项目A")
		tt.ClickAt(tgE.Center())
		tt.Frame()
		tt.Frame()
		if !expanded.Has(0) || !tt.HasExactText("子项A1") {
			t.Errorf("运行时切 RTL 后再次展开应恢复子行: expanded=%v texts=%v", expanded.Keys(), tt.Texts())
		}
		// 切回 LTR：X 归 0，选择列/展开列回最左（选择→展开→名称），选择/展开保持。
		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		allL, nameL, tgL := tfxRect(t, tt, "全选"), tfxRect(t, tt, "名称"), tfeToggleAt(t, tt, collapse, "项目A")
		if !tfxNear(allL.X, 25, 1.5) || !tfxNear(nameL.X, 89, 1.5) || !tfxNear(tgL.X+tgL.W/2, 73, 2) {
			t.Errorf("运行时切回 LTR 后选择/展开/名称位置不对: 全选=%+v 名称=%+v 箭头=%+v", allL, nameL, tgL)
		}
		if !tfxSetIs(sel, 0) || !expanded.Has(0) || !tt.HasExactText("子项A1") {
			t.Errorf("运行时切回 LTR 后选中/展开态丢失: sel=%v expanded=%v texts=%v", sel.Keys(), expanded.Keys(), tt.Texts())
		}
		if !tfxNear(nameL.X, nameL0.X, 1.5) {
			t.Errorf("运行时切回 LTR 后名称 X 应回起点位置: 初始 %v → %v", nameL0.X, nameL.X)
		}
	})
}

// TestTableFixedExpandFocusReveal：树形固定展开列参与起点总宽后，Tab 到中间
// 可排序表头/筛选漏斗仍按正确可见带补偿（LTR [277,525]，RTL [115,363]），
// 表头与展开箭头/名称/操作固定；固定展开列的箭头本身不触发补偿；运行时
// SetDirection 焦点已在普通列时按 RTL/LTR 带自动重新露出（不丢焦点）。
func TestTableFixedExpandFocusReveal(t *testing.T) {
	t.Run("LTR", func(t *testing.T) {
		tt := tfNewTester(func() {
			ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)))
		}, 640, 400)
		defer tt.Close()
		const bandL, bandR = float32(277), float32(525)
		name0 := tfxRect(t, tt, "名称")
		op0 := tfxRect(t, tt, "操作")
		tg0 := tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A")
		addrFlt := tfFilterLabel("地址")
		addrOK, addrFltOK, phoneOK, tgC, tgE := false, false, false, false, false
		var seq []string
		for i := 0; i < 12; i++ {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Frame()
			cur := tfFocusedName(tt)
			seq = append(seq, cur)
			switch cur {
			case "地址":
				addrOK = true
				r := tfxRect(t, tt, "地址")
				rtlInBand(t, "LTR 树形 Tab 地址", r, bandL, bandR)
				if l, rr := tfxRingSides(tt, r); !l || !rr {
					t.Errorf("LTR 树形 Tab 地址焦点环被裁: left=%v right=%v rect=%+v", l, rr, r)
				}
			case addrFlt:
				addrFltOK = true
				rtlInBand(t, "LTR 树形 Tab "+addrFlt, tfxRect(t, tt, addrFlt), bandL, bandR)
				rtlInBand(t, "LTR 树形 Tab 地址漏斗所在表头", tfxRect(t, tt, "地址"), bandL, bandR)
			case "电话":
				phoneOK = true
				r := tfxRect(t, tt, "电话")
				rtlInBand(t, "LTR 树形 Tab 电话", r, bandL, bandR)
				if l, rr := tfxRingSides(tt, r); !l || !rr {
					t.Errorf("LTR 树形 Tab 电话焦点环被裁: left=%v right=%v rect=%+v", l, rr, r)
				}
			case tfeCollapseLabel():
				tgC = true
			case tfeExpandLabel():
				tgE = true
			}
			// 每步固定列/箭头/操作都在原位（固定展开列自身不参与补偿）。
			if n, tg, o := tfxRect(t, tt, "名称"), tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A"), tfxRect(t, tt, "操作"); !tfxNear(n.X, name0.X, 0.75) || !tfxNear(tg.X, tg0.X, 0.75) || !tfxNear(o.X, op0.X, 0.75) {
				t.Errorf("LTR 树形 Tab 到 %q 时固定列/箭头移动: 名称 %v→%v 箭头 %v→%v 操作 %v→%v",
					cur, name0.X, n.X, tg0.X, tg.X, op0.X, o.X)
			}
			if tgC && tgE {
				break
			}
		}
		if !addrOK || !addrFltOK || !phoneOK || !tgC || !tgE {
			t.Fatalf("LTR 树形 Tab 未覆盖地址/地址漏斗/电话/收起箭头/展开箭头: seq=%v", seq)
		}
	})

	t.Run("RTL", func(t *testing.T) {
		tt := rtlNewTester(func() {
			ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)))
		}, 640, 400)
		defer tt.Close()
		const bandL, bandR = float32(115), float32(363)
		name0 := tfxRect(t, tt, "名称")
		op0 := tfxRect(t, tt, "操作")
		tg0 := tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A")
		addrFlt := tfFilterLabel("地址")
		addrOK, addrFltOK, phoneOK, tgC, tgE := false, false, false, false, false
		var seq []string
		for i := 0; i < 12; i++ {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Frame()
			cur := tfFocusedName(tt)
			seq = append(seq, cur)
			switch cur {
			case "地址":
				addrOK = true
				r := tfxRect(t, tt, "地址")
				rtlInBand(t, "RTL 树形 Tab 地址", r, bandL, bandR)
				if l, rr := tfxRingSides(tt, r); !l || !rr {
					t.Errorf("RTL 树形 Tab 地址焦点环被裁: left=%v right=%v rect=%+v", l, rr, r)
				}
			case addrFlt:
				addrFltOK = true
				rtlInBand(t, "RTL 树形 Tab "+addrFlt, tfxRect(t, tt, addrFlt), bandL, bandR)
				rtlInBand(t, "RTL 树形 Tab 地址漏斗所在表头", tfxRect(t, tt, "地址"), bandL, bandR)
			case "电话":
				phoneOK = true
				r := tfxRect(t, tt, "电话")
				rtlInBand(t, "RTL 树形 Tab 电话", r, bandL, bandR)
				if l, rr := tfxRingSides(tt, r); !l || !rr {
					t.Errorf("RTL 树形 Tab 电话焦点环被裁: left=%v right=%v rect=%+v", l, rr, r)
				}
			case tfeCollapseLabel():
				tgC = true
			case tfeExpandLabel():
				tgE = true
			}
			if n, tg, o := tfxRect(t, tt, "名称"), tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A"), tfxRect(t, tt, "操作"); !tfxNear(n.X, name0.X, 0.75) || !tfxNear(tg.X, tg0.X, 0.75) || !tfxNear(o.X, op0.X, 0.75) {
				t.Errorf("RTL 树形 Tab 到 %q 时固定列/箭头移动: 名称 %v→%v 箭头 %v→%v 操作 %v→%v",
					cur, name0.X, n.X, tg0.X, tg.X, op0.X, o.X)
			}
			if tgC && tgE {
				break
			}
		}
		if !addrOK || !addrFltOK || !phoneOK || !tgC || !tgE {
			t.Fatalf("RTL 树形 Tab 未覆盖地址/地址漏斗/电话/收起箭头/展开箭头: seq=%v", seq)
		}
	})

	t.Run("runtimeSwitchWithFocusedColumn", func(t *testing.T) {
		tt := tfNewTester(func() {
			ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)))
		}, 640, 400)
		defer tt.Close()
		reached := false
		for i := 0; i < 8; i++ {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Frame()
			if tfFocusedName(tt) == "地址" {
				reached = true
				break
			}
		}
		if !reached {
			t.Fatalf("LTR 未 Tab 到地址表头: %q", tfFocusedName(tt))
		}
		if r := tfxRect(t, tt, "地址"); !tfxNear(r.X, 337, 2) {
			t.Fatalf("前提：LTR 地址聚焦应在 [337,517]: %+v", r)
		}
		tg0 := tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A")
		name0 := tfxRect(t, tt, "名称")
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tt.Focused("地址") {
			t.Errorf("切 RTL 后焦点应仍在地址: %q", tfFocusedName(tt))
		}
		rR := tfxRect(t, tt, "地址")
		rtlInBand(t, "切 RTL 后树形地址自动重补偿", rR, 115, 363)
		if l, rr := tfxRingSides(tt, rR); !l || !rr {
			t.Errorf("切 RTL 后树形地址焦点环应完整露出: left=%v right=%v rect=%+v", l, rr, rR)
		}
		if n, tg := tfxRect(t, tt, "名称"), tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A"); !tfxNear(n.X+n.W, 583, 1.5) || !tfxNear(tg.X+tg.W/2, 599, 2) {
			t.Errorf("切 RTL 后树形固定展开列/名称应镜像到右侧: 名称=%+v 箭头=%+v", n, tg)
		}
		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tt.Focused("地址") {
			t.Errorf("切回 LTR 后焦点应仍在地址: %q", tfFocusedName(tt))
		}
		rL := tfxRect(t, tt, "地址")
		rtlInBand(t, "切回 LTR 后树形地址自动重补偿", rL, 277, 525)
		if l, rr := tfxRingSides(tt, rL); !l || !rr {
			t.Errorf("切回 LTR 后树形地址焦点环应完整露出: left=%v right=%v rect=%+v", l, rr, rL)
		}
		if n, tg := tfxRect(t, tt, "名称"), tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A"); !tfxNear(n.X, name0.X, 0.75) || !tfxNear(tg.X, tg0.X, 0.75) {
			t.Errorf("切回 LTR 后树形固定展开列/名称应回原位: 名称 %v→%v 箭头 %v→%v", name0.X, n.X, tg0.X, tg.X)
		}
	})
}

func tfeRenderCols() []ant.TableColumn {
	return []ant.TableColumn{
		{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
		{Title: "区域", Width: 180},
		{Title: "电话", Width: 180},
		{Title: "备注", Width: 60},
		{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
	}
}

func tfeRenderRows() [][]string {
	return [][]string{
		{"项目A", "华东", "", "备注A", "编辑"},
		{"子项A1", "华东", "", "备注A1", "编辑"},
		{"子项A2", "华南", "", "备注A2", "编辑"},
		{"项目B", "华北", "", "备注B", "编辑"},
		{"子项B1", "华北", "", "备注B1", "编辑"},
	}
}

func tfeRender(kidsRows [][]string) func(row, col int) ui.Element {
	return func(row, col int) ui.Element {
		if col == 2 {
			return ant.Button(fmt.Sprintf("查看电话%d", row+1), ant.Size(ant.Small))
		}
		return ui.Text(kidsRows[row][col])
	}
}

// TestTableFixedExpandTableRender：TableRender 自绘首列仍保留树缩进（缩进在
// render 之前），固定展开列/数据列几何不变；TableRender 中间列的自定义按钮
// 经 Tab 获得焦点时，既有整格固定区补偿仍生效（含展开列后的正确可见带），
// 固定列/箭头不动、焦点环完整露出；RTL 下缩进与展开列镜像。
func TestTableFixedExpandTableRender(t *testing.T) {
	rows := tfeRenderRows()
	t.Run("LTRIndentAndButtonFocus", func(t *testing.T) {
		tt := tfNewTester(func() {
			ant.Table(tfeRenderCols(), rows, ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)), ant.TableRender(tfeRender(rows)))
		}, 640, 400)
		defer tt.Close()
		rootA := tfxRect(t, tt, "项目A")
		childA := tfxRect(t, tt, "子项A1")
		// 列宽和 120+180+180+60+90=630 + 展开列 32=662；视口 590 → MaxX=72。
		// fixedStartTotal=32+120=152，LTR 可见带 [177,525]。
		if !tfxNear(rootA.X, 73, 1.5) || !tfxNear(childA.X, 97, 1.5) {
			t.Errorf("TableRender 首列缩进不应丢失（根 X≈73、子 X≈97）: 项目A=%+v 子项A1=%+v", rootA, childA)
		}
		name0 := tfxRect(t, tt, "名称")
		op0 := tfxRect(t, tt, "操作")
		tg0 := tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A")
		if !tfxNear(name0.X, 57, 1.5) || !tfxNear(tg0.X+tg0.W/2, 41, 2) {
			t.Fatalf("TableRender 树形固定几何不对: 名称=%+v 箭头=%+v", name0, tg0)
		}
		seen := false
		var seq []string
		for i := 0; i < 12; i++ {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Frame()
			cur := tfFocusedName(tt)
			seq = append(seq, cur)
			if cur == "查看电话1" {
				seen = true
				break
			}
		}
		if !seen {
			t.Fatalf("Tab 未到达 TableRender 正文按钮 查看电话1: seq=%v", seq)
		}
		phone := tfxRect(t, tt, "电话")
		rtlInBand(t, "TableRender 按钮聚焦时电话列", phone, 177, 525)
		btn := rtlButtonRect(t, tt, "查看电话1")
		rtlInBand(t, "TableRender 正文按钮 查看电话1", btn, 177, 525)
		if l, rr := tfxRingSides(tt, btn); !l || !rr {
			t.Errorf("TableRender 按钮焦点环被固定列/单元格裁掉: left=%v right=%v rect=%+v", l, rr, btn)
		}
		if n, o, tg := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作"), tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A"); !tfxNear(n.X, name0.X, 0.75) || !tfxNear(o.X, op0.X, 0.75) || !tfxNear(tg.X, tg0.X, 0.75) {
			t.Errorf("TableRender 正文焦点补偿时固定列/箭头移动: 名称 %v→%v 操作 %v→%v 箭头 %v→%v", name0.X, n.X, op0.X, o.X, tg0.X, tg.X)
		}
		if r := tfxRect(t, tt, "项目A"); !tfxNear(r.X, rootA.X, 0.75) {
			t.Errorf("TableRender 正文焦点补偿时树缩进/固定列坐标变化: 项目A %v→%v", rootA.X, r.X)
		}
	})

	t.Run("RTLIndentAndGeometry", func(t *testing.T) {
		tt := rtlNewTester(func() {
			ant.Table(tfeRenderCols(), rows, ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)), ant.TableRender(tfeRender(rows)))
		}, 640, 400)
		defer tt.Close()
		rootA := tfxRect(t, tt, "项目A")
		childA := tfxRect(t, tt, "子项A1")
		if got := (rootA.X + rootA.W) - (childA.X + childA.W); !tfxNear(got, 24, 1.5) {
			t.Errorf("RTL TableRender 树缩进应≈24（右缘差）: 项目A=%v 子项A1=%v Δ=%v", rootA, childA, got)
		}
		name0 := tfxRect(t, tt, "名称")
		tg0 := tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A")
		if !tfxNear(name0.X+name0.W, 583, 1.5) || !tfxNear(tg0.X+tg0.W/2, 599, 2) {
			t.Errorf("RTL TableRender 树形固定展开列/名称几何不对: 名称=%+v 箭头=%+v", name0, tg0)
		}
		// 固定立即观察电话列（无固定左列时也不可滚动变化）：该场景电话列在可见带内。
		phone0 := tfxRect(t, tt, "电话")
		rtlScrollHeader(tt, 60)
		phone1 := tfxRect(t, tt, "电话")
		if got := phone1.X - phone0.X; !tfxNear(got, 60, 2.5) {
			t.Errorf("RTL TableRender 树形横滚后中间列应右移≈60: %v→%v", phone0.X, phone1.X)
		}
		if n, tg, o := tfxRect(t, tt, "名称"), tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A"), tfxRect(t, tt, "操作"); !tfxNear(n.X, name0.X, 0.75) || !tfxNear(tg.X, tg0.X, 0.75) || o.X >= 115 {
			t.Errorf("RTL TableRender 树形横滚后固定列/箭头移动: 名称 %v→%v 箭头 %v→%v 操作=%+v", name0.X, n.X, tg0.X, tg.X, o)
		}
	})
}

// TestTableFixedExpandSummary：TableSummary 仍随内容横滚、不 sticky，且加入
// Summary 行不改变树形固定列/展开列/中间列的 X 与宽度（列几何由列宽/展开/
// 选择决定，与 footer 无关）。
func TestTableFixedExpandSummary(t *testing.T) {
	build := func(withSummary bool) *ui.Tester {
		var opts []ant.TableOption
		opts = append(opts, ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)))
		if withSummary {
			opts = append(opts, ant.TableSummary(func() { ui.Text("总计 100") }))
		}
		return tfNewTester(func() { ant.Table(tfeTreeCols(), tfeTreeRows(), opts...) }, 640, 420)
	}
	base := build(false)
	defer base.Close()
	sum := build(true)
	defer sum.Close()
	// 几何完全一致：名称/区域/地址/操作表头、展开箭头。
	nb, ab, xb, ob, tb := tfxRect(t, base, "名称"), tfxRect(t, base, "区域"), tfxRect(t, base, "地址"), tfxRect(t, base, "操作"), tfeToggleAt(t, base, tfeCollapseLabel(), "项目A")
	ns, as, xs, os, ts := tfxRect(t, sum, "名称"), tfxRect(t, sum, "区域"), tfxRect(t, sum, "地址"), tfxRect(t, sum, "操作"), tfeToggleAt(t, sum, tfeCollapseLabel(), "项目A")
	if !tfxNear(ns.X, nb.X, 0.75) || !tfxNear(ns.W, nb.W, 0.5) ||
		!tfxNear(as.X, ab.X, 0.75) || !tfxNear(as.W, ab.W, 0.5) ||
		!tfxNear(xs.X, xb.X, 0.75) || !tfxNear(os.X, ob.X, 0.75) ||
		!tfxNear(ts.X, tb.X, 0.75) {
		t.Errorf("TableSummary 改变了树形固定列几何: 名称 %+v→%+v 区域 %v→%v 地址 %v→%v 操作 %v→%v 箭头 %v→%v",
			nb, ns, ab.X, as.X, xb.X, xs.X, ob.X, os.X, tb.X, ts.X)
	}
	st0 := tfxRect(t, sum, "总计 100")
	tfxScrollX(sum, 100)
	st1 := tfxRect(t, sum, "总计 100")
	if got := st0.X - st1.X; !tfxNear(got, 100, 2.5) {
		t.Errorf("TableSummary 应随内容横滚 100（非固定 footer），实际位移 %v", got)
	}
	if n, o, tg := tfxRect(t, sum, "名称"), tfxRect(t, sum, "操作"), tfeToggleAt(t, sum, tfeCollapseLabel(), "项目A"); !tfxNear(n.X, nb.X, 0.75) || !tfxNear(o.X, ob.X, 0.75) || !tfxNear(tg.X, tb.X, 0.75) {
		t.Errorf("TableSummary 横滚时固定列/展开箭头移动: 名称 %v→%v 操作 %v→%v 箭头 %v→%v", nb.X, n.X, ob.X, o.X, tb.X, tg.X)
	}
}

// TestTableFixedExpandBordered：树形固定 + bordered：
// 逻辑终点缘竖线出现在展开列右缘（展开|名称边界）、名称右缘（名称|状态边界）、
// 状态右缘等，表头/正文一致，横滚后仍随固定列保持；RTL 下同一逻辑边换到物理
// 左缘（展开|名称边界在 583、名称|状态边界在 463）。
func TestTableFixedExpandBordered(t *testing.T) {
	hasBorder := func(t *testing.T, tt *ui.Tester, c style.Color, x, y float32) bool {
		t.Helper()
		for px := int(x) - 2; px <= int(x)+2; px++ {
			if tfxPixelIs(tt, float32(px), y, c) {
				return true
			}
		}
		return false
	}
	t.Run("LTR", func(t *testing.T) {
		var th *ui.Theme
		tt := tfNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)), ant.TableBordered())
		}, 640, 400)
		defer tt.Close()
		borderC := internal.BorderSecondary(th)
		name0 := tfxRect(t, tt, "名称")
		text0 := tfxRect(t, tt, "项目A")
		yH, yB := name0.Y+3, text0.Y-14
		// 展开列右缘/名称右缘/状态右缘（列区逻辑终点缘）在表头与正文都画线。
		for _, xb := range []float32{57, 177, 277} {
			if !hasBorder(t, tt, borderC, xb, yH) {
				t.Errorf("LTR bordered 表头列边界 x≈%v 缺逻辑终点缘竖线", xb)
			}
			if !hasBorder(t, tt, borderC, xb, yB) {
				t.Errorf("LTR bordered 正文列边界 x≈%v 缺逻辑终点缘竖线", xb)
			}
		}
		// 横滚 100：固定展开/名称/状态格上的边界仍在原位（sticky）。
		tfxScrollX(tt, 100)
		for _, xb := range []float32{57, 177, 277} {
			if !hasBorder(t, tt, borderC, xb, yH) || !hasBorder(t, tt, borderC, xb, yB) {
				t.Errorf("LTR bordered 横滚后边界 x≈%v 竖线丢失", xb)
			}
		}
	})
	t.Run("RTL", func(t *testing.T) {
		var th *ui.Theme
		tt := rtlNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)), ant.TableBordered())
		}, 640, 400)
		defer tt.Close()
		borderC := internal.BorderSecondary(th)
		name0 := tfxRect(t, tt, "名称")
		text0 := tfxRect(t, tt, "项目A")
		yH, yB := name0.Y+3, text0.Y-14
		// RTL：展开列 [583,615] 逻辑终点=物理左缘 583；名称 [463,583] 左缘 463；
		// 状态 [363,463] 左缘 363。
		for _, xb := range []float32{583, 463, 363} {
			if !hasBorder(t, tt, borderC, xb, yH) {
				t.Errorf("RTL bordered 表头列边界 x≈%v 缺逻辑终点缘竖线", xb)
			}
			if !hasBorder(t, tt, borderC, xb, yB) {
				t.Errorf("RTL bordered 正文列边界 x≈%v 缺逻辑终点缘竖线", xb)
			}
		}
		rtlScrollHeader(tt, 100)
		for _, xb := range []float32{583, 463, 363} {
			if !hasBorder(t, tt, borderC, xb, yH) || !hasBorder(t, tt, borderC, xb, yB) {
				t.Errorf("RTL bordered 横滚后边界 x≈%v 竖线丢失", xb)
			}
		}
	})
}

// TestTableFixedExpandEmpty：树形固定下列为空/筛选后无行时，Empty 仍在外框
// scroller 之外按视口宽居中、不随横滚移动，固定表头（含展开占位）仍贴边且
// 列几何不变；筛选空态同样居中且不 panic。
func TestTableFixedExpandEmpty(t *testing.T) {
	t.Run("emptyCentered", func(t *testing.T) {
		tt := tfNewTester(func() {
			ant.Table(tfeTreeCols(), nil, ant.TableExpandable(tfeTreeKids(), nil), ant.TableEmpty("没有数据"))
		}, 640, 360)
		defer tt.Close()
		r0 := tfxRect(t, tt, "没有数据")
		if c := r0.X + r0.W/2; !tfxNear(c, 320, 2) {
			t.Errorf("树形固定空态应按视口居中（窗口 640 中心 320），实际 %v rect=%+v", c, r0)
		}
		name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if !tfxNear(name0.X, 57, 1.5) || op0.X < 525 || op0.X > 615 {
			t.Errorf("树形固定空态下表头固定位置不对: 名称=%+v 操作=%+v", name0, op0)
		}
		tfxScrollHeader(tt, 200)
		r1 := tfxRect(t, tt, "没有数据")
		if !tfxNear(r1.X, r0.X, 0.75) {
			t.Errorf("树形固定空态横滚后不应移动: %+v→%+v", r0, r1)
		}
		name1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("树形固定空态横滚后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name1.X, op0.X, op1.X)
		}
	})

	t.Run("filteredEmptyCentered", func(t *testing.T) {
		rows := tfeTreeRows()
		for i := range rows {
			rows[i][1] = "启用"
		}
		tt := tfNewTester(func() {
			ant.Table(tfeTreeCols(), rows, ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)), ant.TableEmpty("没有数据"))
		}, 640, 400)
		defer tt.Close()
		name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		flt := tfFilterLabel("状态")
		tfOpenFilter(t, tt, flt)
		tfClick(t, tt, "仅停用")
		tt.Frame()
		tfClickConfirm(t, tt)
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("没有数据") || tt.HasExactText("项目A") || tt.HasExactText("子项A1") {
			t.Fatalf("树形固定筛选无匹配后应只显示空态；texts=%v", tt.Texts())
		}
		if r := tfxRect(t, tt, "没有数据"); !tfxNear(r.X+r.W/2, 320, 2) {
			t.Errorf("树形固定筛选后空态应按视口居中: %+v", r)
		}
		name1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("树形固定筛选空态后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name1.X, op0.X, op1.X)
		}
	})
}

// TestTableFixedExpandZeroRegression：
//   - 未传 Fixed / TableScrollXDIP 的普通树形表（含受控展开与选择行）整图 SHA
//     与 C1 改前完全一致；
//   - TableVirtualHeightDIP>0 与树形展开 + Fixed/ScrollX 同用时仍回退旧路径
//     （虚拟高度+固定列仍 defer）：整图与剥离 Fixed/ScrollX 一致、无横滚。
func TestTableFixedExpandZeroRegression(t *testing.T) {
	t.Run("defaultTreeHashesUnchanged", func(t *testing.T) {
		tt := tfNewTester(func() {
			ant.Table(tfeNoFixedCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0, 3)))
		}, 640, 400)
		defer tt.Close()
		if got := tfxHash(tt); got != tfeTreeHashExpanded {
			t.Errorf("默认树形展开（无 Fixed/ScrollX）整图 hash 变了:\n got=%s\nwant=%s", got, tfeTreeHashExpanded)
		}
		sel := ui.NewSet[int](0)
		tt2 := tfNewTester(func() {
			ant.Table(tfeNoFixedCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)), ant.TableSelection(sel))
		}, 640, 400)
		defer tt2.Close()
		if got := tfxHash(tt2); got != tfeTreeHashSelection {
			t.Errorf("默认树形+选择（无 Fixed/ScrollX）整图 hash 变了:\n got=%s\nwant=%s", got, tfeTreeHashSelection)
		}
	})

	t.Run("virtualExpandStillFallsBack", func(t *testing.T) {
		expA, expB := ui.NewSet[int](0), ui.NewSet[int](0)
		withFixed := tfNewTester(func() {
			ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), expA), ant.TableVirtualHeightDIP(160), ant.TableScrollXDIP(900))
		}, 640, 360)
		defer withFixed.Close()
		plain := tfNewTester(func() {
			ant.Table(tfeNoFixedCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), expB), ant.TableVirtualHeightDIP(160))
		}, 640, 360)
		defer plain.Close()
		if tfxHash(withFixed) != tfxHash(plain) {
			t.Errorf("TableVirtualHeightDIP>0 + TableExpandable + Fixed/ScrollX 应回退旧路径（整图与不传一致）")
		}
		x0 := tfxRect(t, withFixed, "项目A").X
		tfxScrollHeader(withFixed, 200)
		if x := tfxRect(t, withFixed, "项目A").X; !tfxNear(x, x0, 0.75) {
			t.Errorf("虚拟+树形回退路径不应出现横向滚动: X %v→%v", x0, x)
		}
	})
}

// TestTableFixedExpandTreeSortPagingFilter：树形固定模式下原有递归排序/根分页/
// 树形筛选语义不变：
//   - 名称降序时根节点按兄弟独立反排，根 B 及其子行整块在其所在页（pageSize=1
//     按顶层行分页），固定列/展开列/缩进仍就位；翻页后根 A 子树出现且几何稳定；
//   - 状态筛选=启用时只保留自身及祖先全部命中的行（A、A1），Tree 缩进/固定展开
//     列/操作固定列不丢。
func TestTableFixedExpandTreeSortPagingFilter(t *testing.T) {
	t.Run("sortAndRootPaging", func(t *testing.T) {
		expanded := ui.NewSet(0, 3)
		tt := tfNewTester(func() {
			ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), expanded), ant.TablePageSize(1))
		}, 640, 400)
		defer tt.Close()
		if !tt.HasExactText("项目A") || !tt.HasExactText("子项A1") || !tt.HasExactText("子项A2") ||
			tt.HasExactText("项目B") || tt.HasExactText("子项B1") {
			t.Fatalf("树形固定 pageSize=1 第 1 页应只显示根 A 子树: texts=%v", tt.Texts())
		}
		name0 := tfxRect(t, tt, "名称")
		op0 := tfxRect(t, tt, "操作")
		// 名称升序（第一次点击）不改变 A→B 顺序；第二次点击降序 → 根 B 在前。
		tfClick(t, tt, "名称")
		tt.Frame()
		tt.Frame()
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "名称").Sort; got != ui.SortAscending {
			t.Errorf("树形固定名称第一次点击应升序: aria-sort=%v", got)
		}
		tfClick(t, tt, "名称")
		tt.Frame()
		tt.Frame()
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "名称").Sort; got != ui.SortDescending {
			t.Errorf("树形固定名称第二次点击应降序: aria-sort=%v", got)
		}
		if !tt.HasExactText("项目B") || !tt.HasExactText("子项B1") ||
			tt.HasExactText("项目A") || tt.HasExactText("子项A1") || tt.HasExactText("子项A2") {
			t.Fatalf("名称降序后第 1 页应只显示根 B 子树: texts=%v", tt.Texts())
		}
		if !tfxNear(tfxRect(t, tt, "名称").X, name0.X, 0.75) || !tfxNear(tfxRect(t, tt, "操作").X, op0.X, 0.75) {
			t.Errorf("名称降序重排后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, tfxRect(t, tt, "名称").X, op0.X, tfxRect(t, tt, "操作").X)
		}
		tgB := tfeToggleAt(t, tt, tfeCollapseLabel(), "项目B")
		if !tfxNear(tgB.X+tgB.W/2, 41, 2) || !tfxNear(tfxRect(t, tt, "子项B1").X, tfxRect(t, tt, "项目B").X+24, 1.5) {
			t.Errorf("名称降序后固定展开箭头/子行缩进不对: 箭头=%+v 项目B=%v 子项B1=%v",
				tgB, tfxRect(t, tt, "项目B").X, tfxRect(t, tt, "子项B1").X)
		}
		// 翻到第 2 页：根 A 子树；固定列/展开列/缩进仍稳定。
		tfClick(t, tt, tfNextPageLabel())
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("项目A") || !tt.HasExactText("子项A1") || !tt.HasExactText("子项A2") || tt.HasExactText("项目B") {
			t.Fatalf("名称降序第 2 页应显示根 A 子树: texts=%v", tt.Texts())
		}
		if !tfxNear(tfxRect(t, tt, "名称").X, name0.X, 0.75) || !tfxNear(tfxRect(t, tt, "操作").X, op0.X, 0.75) {
			t.Errorf("翻页后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, tfxRect(t, tt, "名称").X, op0.X, tfxRect(t, tt, "操作").X)
		}
		if tgA := tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A"); !tfxNear(tgA.X+tgA.W/2, 41, 2) || !tfxNear(tfxRect(t, tt, "子项A1").X, tfxRect(t, tt, "项目A").X+24, 1.5) {
			t.Errorf("翻页后固定展开箭头/缩进不对: 箭头=%+v 项目A=%v 子项A1=%v", tgA, tfxRect(t, tt, "项目A").X, tfxRect(t, tt, "子项A1").X)
		}
	})

	t.Run("treeFilterAndFixed", func(t *testing.T) {
		tt := tfNewTester(func() {
			ant.Table(tfeTreeCols(), tfeTreeRows(), ant.TableExpandable(tfeTreeKids(), ui.NewSet(0)))
		}, 640, 400)
		defer tt.Close()
		name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		tg0 := tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A")
		flt := tfFilterLabel("状态")
		tfOpenFilter(t, tt, flt)
		tfClick(t, tt, "仅启用")
		tt.Frame()
		tfClickConfirm(t, tt)
		if !tt.HasExactText("项目A") || !tt.HasExactText("子项A1") ||
			tt.HasExactText("子项A2") || tt.HasExactText("项目B") || tt.HasExactText("子项B1") {
			t.Fatalf("树形筛选启用应仅显示自身及祖先均启用的 A/A1: texts=%v", tt.Texts())
		}
		if got := tfFocusedName(tt); got != flt {
			t.Errorf("树形固定筛选确定后焦点应回漏斗 %q，实际 %q", flt, got)
		}
		if !tfxNear(tfxRect(t, tt, "名称").X, name0.X, 0.75) || !tfxNear(tfxRect(t, tt, "操作").X, op0.X, 0.75) {
			t.Errorf("树形筛选后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, tfxRect(t, tt, "名称").X, op0.X, tfxRect(t, tt, "操作").X)
		}
		if tg1 := tfeToggleAt(t, tt, tfeCollapseLabel(), "项目A"); !tfxNear(tg1.X, tg0.X, 0.75) {
			t.Errorf("树形筛选后固定展开箭头移动: %v→%v", tg0.X, tg1.X)
		}
		if got := tfxRect(t, tt, "子项A1").X - tfxRect(t, tt, "项目A").X; !tfxNear(got, 24, 1.5) {
			t.Errorf("树形筛选后子行缩进仍应≈24: %v", got)
		}
	})
}
