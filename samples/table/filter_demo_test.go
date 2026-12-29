package table_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	sampletable "github.com/lishuangquan1987/mygo-antdesign/v2/samples/table"
)

// tableFilterDemoRows 是 Basic 的四行数据姓名：Basic 的 TableVirtualHeightDIP
// 限高在基线窗口（480 宽）里只露前两行，后两行在内部滚动区；因此与仓库既有
// Table 测试一致，用 tt.Texts() 中的行姓名集合判定数据行（筛选前 4 行、筛选后
// 按命中集合），不依赖固定可见行数或高度。
var tableFilterDemoRows = []string{"张三", "李四", "王五", "赵六"}

func tableFilterDemoLocaleText(pick func(ant.Locale) string) string {
	if v := pick(ant.CurrentLocale()); v != "" {
		return v
	}
	return pick(ant.DefaultLocale())
}

// tableFilterDemoFilterLabel 返回部门列筛选漏斗的读屏名（默认「筛选 部门」）。
func tableFilterDemoFilterLabel(col string) string {
	return fmt.Sprintf(tableFilterDemoLocaleText(func(l ant.Locale) string { return l.TableFilterButtonFormat }), col)
}

func tableFilterDemoSearchText() string {
	return tableFilterDemoLocaleText(func(l ant.Locale) string { return l.Search })
}

func tableFilterDemoSearchLabel(col string) string {
	return tableFilterDemoSearchText() + " " + col
}

func tableFilterDemoNoMatchesText() string {
	return tableFilterDemoLocaleText(func(l ant.Locale) string { return l.NoMatches })
}

func tableFilterDemoResetText() string {
	return tableFilterDemoLocaleText(func(l ant.Locale) string { return l.TableFilterReset })
}

func tableFilterDemoConfirmText() string {
	return tableFilterDemoLocaleText(func(l ant.Locale) string { return l.TableFilterConfirm })
}

// newTableFilterDemoTester 在与 ant 筛选测试一致的桌面宿主里渲染 Basic：
// 760×640 亮色、外侧 24px 留白，保证 480 DIP 虚拟高度、表头与搜索筛选面板
// 都在窗口内，也留出可点击的外部空白区。
func newTableFilterDemoTester(t *testing.T) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			sampletable.Basic()
		})
	}, 760, 640)
	tt.SetLocale("zh-Hans")
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	return tt
}

// settleTableFilterDemo 等待筛选浮层打开/关闭与行区增删动画（300ms）结束。
func settleTableFilterDemo(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	tt.Frame()
}

func tableFilterDemoAccess(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("无障碍树中未找到 role=%v name=%q；texts=%q", role, name, tt.Texts())
	}
	return a
}

func tableFilterDemoRoleCount(tt *ui.Tester, role ui.AccessRole) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Role == role {
			n++
		}
	}
	return n
}

// tableFilterDemoRadioNames 返回面板中当前可见的单选项（按读屏顺序）。
func tableFilterDemoRadioNames(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleRadio {
			out = append(out, a.Name)
		}
	}
	return out
}

func tableFilterDemoCheckedRadioNames(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleRadio && a.Checked {
			out = append(out, a.Name)
		}
	}
	return out
}

func tableFilterDemoFocusedName(tt *ui.Tester) string {
	for _, a := range tt.AccessAll() {
		if a.Focused {
			return a.Name
		}
	}
	return ""
}

// tableFilterDemoRowNames 按 Texts 出现顺序提取四行数据中当前存在的行姓名。
func tableFilterDemoRowNames(tt *ui.Tester) []string {
	var got []string
	for _, text := range tt.Texts() {
		if slices.Contains(tableFilterDemoRows, text) {
			got = append(got, text)
		}
	}
	return got
}

func requireTableFilterDemoRows(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	if got := tableFilterDemoRowNames(tt); !slices.Equal(got, want) {
		t.Fatalf("表格行=%v，want %v；texts=%q", got, want, tt.Texts())
	}
}

func requireTableFilterDemoRadios(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	if got := tableFilterDemoRadioNames(tt); !slices.Equal(got, want) {
		t.Fatalf("可见筛选项=%v，want %v；texts=%q", got, want, tt.Texts())
	}
}

func requireTableFilterDemoCheckedRadios(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	if got := tableFilterDemoCheckedRadioNames(tt); !slices.Equal(got, want) {
		t.Fatalf("已选筛选项=%v，want %v；texts=%q", got, want, tt.Texts())
	}
}

func tableFilterDemoOpen(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click(tableFilterDemoFilterLabel("部门")); err != nil {
		t.Fatalf("点击部门筛选漏斗 %q 失败：%v", tableFilterDemoFilterLabel("部门"), err)
	}
	settleTableFilterDemo(tt)
}

func tableFilterDemoSearchField(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	return tableFilterDemoAccess(t, tt, ui.RoleTextField, tableFilterDemoSearchLabel("部门"))
}

func tableFilterDemoTypeSearch(tt *ui.Tester, text string) {
	tt.Type(text)
	tt.Frame()
	tt.Frame()
}

func tableFilterDemoBackspace(t *testing.T, tt *ui.Tester, n int) {
	t.Helper()
	for range n {
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
	}
	tt.Frame()
}

func tableFilterDemoConfirm(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click(tableFilterDemoConfirmText()); err != nil {
		t.Fatalf("点击筛选「确定」失败：%v", err)
	}
	settleTableFilterDemo(tt)
}

func tableFilterDemoEscape(tt *ui.Tester) {
	tt.Key(0, ui.KeyEscape)
	settleTableFilterDemo(tt)
}

func requireTableFilterDemoClosed(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if _, ok := tt.AccessByRole(ui.RoleTextField, tableFilterDemoSearchLabel("部门")); ok {
		t.Fatalf("筛选面板应已关闭，但仍存在搜索框：%q", tt.Texts())
	}
	if names := tableFilterDemoRadioNames(tt); len(names) != 0 {
		t.Fatalf("筛选面板应已关闭，但仍存在筛选项：%v", names)
	}
	funnel := tableFilterDemoAccess(t, tt, ui.RoleButton, tableFilterDemoFilterLabel("部门"))
	if funnel.Expanded {
		t.Fatal("筛选面板关闭后漏斗不应仍为展开态")
	}
}

// TestBasicFilterDemoInitialPanelAndSearch 覆盖 Basic 的首屏 4 行、部门列漏斗、
// FilterSearch 面板结构（搜索框读屏名/占位/初焦、单选 Radio 三项、无复选），
// 以及输入「运营」只留运营部、退格清空恢复三项；搜索只过滤面板选项，不提前
// 改表格行/应用筛选。
func TestBasicFilterDemoInitialPanelAndSearch(t *testing.T) {
	tt := newTableFilterDemoTester(t)

	// 默认 zh-Hans 文案与任务约定一致（不新增 Locale）。
	if got, want := tableFilterDemoFilterLabel("部门"), "筛选 部门"; got != want {
		t.Fatalf("部门筛选漏斗读屏名=%q，want %q", got, want)
	}
	if got, want := tableFilterDemoSearchText(), "搜索"; got != want {
		t.Fatalf("搜索框占位/读屏前缀=%q，want %q", got, want)
	}
	if got, want := tableFilterDemoNoMatchesText(), "无匹配项"; got != want {
		t.Fatalf("无匹配文案=%q，want %q", got, want)
	}

	// 首屏：四行原始数据都在；部门列有「筛选 部门」漏斗，未打开筛选面板。
	requireTableFilterDemoRows(t, tt, "张三", "李四", "王五", "赵六")
	funnel := tableFilterDemoAccess(t, tt, ui.RoleButton, "筛选 部门")
	if funnel.Disabled || !funnel.Focusable {
		t.Fatalf("部门筛选漏斗应可聚焦且未禁用：%+v", funnel)
	}
	if funnel.Expanded {
		t.Fatal("首屏漏斗不应处于展开态")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "搜索 部门"); ok {
		t.Fatal("首屏未点漏斗时不应存在筛选搜索框")
	}
	if names := tableFilterDemoRadioNames(tt); len(names) != 0 {
		t.Fatalf("首屏未打开筛选面板时不应有选项：%v", names)
	}

	// 点漏斗打开：面板顶部搜索框获焦，占位「搜索」，读屏名「搜索 部门」。
	tableFilterDemoOpen(t, tt)
	funnel = tableFilterDemoAccess(t, tt, ui.RoleButton, "筛选 部门")
	if !funnel.Expanded {
		t.Fatal("点漏斗后面板应打开（漏斗 Expanded）")
	}
	search := tableFilterDemoSearchField(t, tt)
	if search.Placeholder != "搜索" || search.Value != "" || !search.Focused || !search.Focusable {
		t.Fatalf("搜索框应为空值、占位「搜索」且打开即获焦：%+v", search)
	}
	if group := tableFilterDemoAccess(t, tt, ui.RoleRadioGroup, "筛选 部门"); group.Focusable {
		t.Fatalf("单选 RadioGroup 不应新增 Tab 停靠：%+v", group)
	}
	requireTableFilterDemoRadios(t, tt, "研发部", "产品部", "运营部")
	if checked := tableFilterDemoCheckedRadioNames(tt); len(checked) != 0 {
		t.Fatalf("首次打开面板不应有已选筛选项：%v", checked)
	}
	if n := tableFilterDemoRoleCount(tt, ui.RoleCheckBox); n != 0 {
		t.Fatalf("FilterSingle 面板不应出现复选项 RoleCheckBox：%d", n)
	}
	if a := tableFilterDemoAccess(t, tt, ui.RoleButton, "重置"); !a.Disabled {
		t.Fatalf("空草稿时重置按钮应禁用：%+v", a)
	}
	if a := tableFilterDemoAccess(t, tt, ui.RoleButton, "确定"); a.Disabled {
		t.Fatalf("确定按钮应可用：%+v", a)
	}
	requireTableFilterDemoRows(t, tt, "张三", "李四", "王五", "赵六")

	// 输入「运营」：面板只留运营部一个 Radio；表格行不变（未确定不应用）。
	tableFilterDemoTypeSearch(tt, "运营")
	requireTableFilterDemoRadios(t, tt, "运营部")
	search = tableFilterDemoSearchField(t, tt)
	if search.Value != "运营" || !search.Focused {
		t.Fatalf("输入「运营」后搜索框应保留原值并保持焦点：%+v", search)
	}
	requireTableFilterDemoRows(t, tt, "张三", "李四", "王五", "赵六")

	// 退格两次清空查询：三个选项恢复，搜索框回空值/占位并保持焦点。
	tableFilterDemoBackspace(t, tt, len([]rune("运营")))
	requireTableFilterDemoRadios(t, tt, "研发部", "产品部", "运营部")
	search = tableFilterDemoSearchField(t, tt)
	if search.Value != "" || search.Placeholder != "搜索" || !search.Focused {
		t.Fatalf("清空查询后搜索框应回到空值/占位且保持焦点：%+v", search)
	}
	requireTableFilterDemoRows(t, tt, "张三", "李四", "王五", "赵六")

	// Esc 关闭未提交的草稿：行仍四行，面板消失，焦点回漏斗。
	if err := tt.Click("研发部"); err != nil {
		t.Fatalf("选择研发部失败：%v", err)
	}
	tt.Frame()
	tableFilterDemoEscape(tt)
	requireTableFilterDemoClosed(t, tt)
	requireTableFilterDemoRows(t, tt, "张三", "李四", "王五", "赵六")
	if got := tableFilterDemoFocusedName(tt); got != "筛选 部门" {
		t.Errorf("Esc 关闭筛选面板后焦点应回漏斗，实际 %q", got)
	}
	// 重开：草稿已丢弃，无选项选中、查询为空且重新获焦。
	tableFilterDemoOpen(t, tt)
	requireTableFilterDemoRadios(t, tt, "研发部", "产品部", "运营部")
	if checked := tableFilterDemoCheckedRadioNames(tt); len(checked) != 0 {
		t.Fatalf("Esc 取消后重开不应保留未提交的选中项：%v", checked)
	}
	if search := tableFilterDemoSearchField(t, tt); search.Value != "" || !search.Focused {
		t.Fatalf("Esc 后重开搜索框应为空并重新获焦：%+v", search)
	}
}

// TestBasicFilterDemoSingleSelectApplySwitchSearchReset 覆盖完整提交流程：
// 研发部确定 → 仅张三/赵六；重开单选替换为产品部并确定 → 仅李四；搜索无匹配
// 显示 Locale.NoMatches、退格恢复三项且不改已应用行；重置只清草稿，需再点
// 确定才恢复四行；重开无选中项。
func TestBasicFilterDemoSingleSelectApplySwitchSearchReset(t *testing.T) {
	tt := newTableFilterDemoTester(t)

	// 打开 → 选研发部（草稿）→ 确定：仅张三/赵六两行，面板关闭。
	tableFilterDemoOpen(t, tt)
	if err := tt.Click("研发部"); err != nil {
		t.Fatalf("点击研发部单选项失败：%v", err)
	}
	tt.Frame()
	requireTableFilterDemoCheckedRadios(t, tt, "研发部")
	requireTableFilterDemoRows(t, tt, "张三", "李四", "王五", "赵六") // 尚未确定，不应用
	tableFilterDemoConfirm(t, tt)
	requireTableFilterDemoClosed(t, tt)
	requireTableFilterDemoRows(t, tt, "张三", "赵六")

	// 重开：研发部保持选中；改选产品部为单选替换（研发部取消）→ 确定仅李四。
	tableFilterDemoOpen(t, tt)
	if search := tableFilterDemoSearchField(t, tt); search.Value != "" || !search.Focused {
		t.Fatalf("重开搜索框应为空并获焦：%+v", search)
	}
	requireTableFilterDemoRadios(t, tt, "研发部", "产品部", "运营部")
	requireTableFilterDemoCheckedRadios(t, tt, "研发部")
	if err := tt.Click("产品部"); err != nil {
		t.Fatalf("改选产品部失败：%v", err)
	}
	tt.Frame()
	requireTableFilterDemoCheckedRadios(t, tt, "产品部")
	requireTableFilterDemoRows(t, tt, "张三", "赵六") // 面板未确定，仍是已应用的研发部行
	tableFilterDemoConfirm(t, tt)
	requireTableFilterDemoClosed(t, tt)
	requireTableFilterDemoRows(t, tt, "李四")

	// 重开：产品部已选。搜索无匹配显示「无匹配项」，行仍为李四；退格恢复三
	// 选项，已选草稿（产品部）保留仍显示选中。
	tableFilterDemoOpen(t, tt)
	requireTableFilterDemoCheckedRadios(t, tt, "产品部")
	tableFilterDemoTypeSearch(tt, "zzz")
	requireTableFilterDemoRadios(t, tt) // 无任何可见选项
	if !tt.HasExactText("无匹配项") {
		t.Fatalf("搜索 zzz 应显示无匹配文案「无匹配项」：%q", tt.Texts())
	}
	search := tableFilterDemoSearchField(t, tt)
	if search.Value != "zzz" || !search.Focused {
		t.Fatalf("无匹配时搜索框应保留查询并保持焦点：%+v", search)
	}
	requireTableFilterDemoRows(t, tt, "李四") // 搜索不应用/不改行
	tableFilterDemoBackspace(t, tt, len([]rune("zzz")))
	requireTableFilterDemoRadios(t, tt, "研发部", "产品部", "运营部")
	if tt.HasExactText("无匹配项") {
		t.Fatalf("清空查询后不应保留无匹配文案：%q", tt.Texts())
	}
	requireTableFilterDemoCheckedRadios(t, tt, "产品部")
	if search := tableFilterDemoSearchField(t, tt); search.Value != "" || search.Placeholder != "搜索" || !search.Focused {
		t.Fatalf("退格清空后搜索框应回空值/占位并获焦：%+v", search)
	}

	// 重置只清草稿、不关闭面板也不应用：此时仍只显示李四（产品部已应用）；
	// 再点确定才提交空值，恢复四行，重开无选中项。
	if err := tt.Click("重置"); err != nil {
		t.Fatalf("点击筛选「重置」失败：%v", err)
	}
	tt.Frame()
	requireTableFilterDemoRadios(t, tt, "研发部", "产品部", "运营部")
	if checked := tableFilterDemoCheckedRadioNames(tt); len(checked) != 0 {
		t.Fatalf("重置后草稿应清空（无选中项）：%v", checked)
	}
	if a := tableFilterDemoAccess(t, tt, ui.RoleButton, "重置"); !a.Disabled {
		t.Fatalf("重置清空草稿后按钮应禁用：%+v", a)
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, tableFilterDemoSearchLabel("部门")); !ok {
		t.Fatal("重置只清草稿，不应关闭筛选面板")
	}
	requireTableFilterDemoRows(t, tt, "李四") // 重置本身不应用
	tableFilterDemoConfirm(t, tt)
	requireTableFilterDemoClosed(t, tt)
	requireTableFilterDemoRows(t, tt, "张三", "李四", "王五", "赵六")
	tableFilterDemoOpen(t, tt)
	requireTableFilterDemoRadios(t, tt, "研发部", "产品部", "运营部")
	if checked := tableFilterDemoCheckedRadioNames(tt); len(checked) != 0 {
		t.Fatalf("清空筛选后重开不应有选中项：%v", checked)
	}
	if search := tableFilterDemoSearchField(t, tt); search.Value != "" || !search.Focused {
		t.Fatalf("清空筛选后重开搜索框应为空并获焦：%+v", search)
	}
}

// TestBasicFilterDemoCancelPathsDiscardDraft：筛选面板没有取消按钮，取消路径
// 为 Esc 与点击外部：两者都丢弃未确定的草稿、不改已应用行/漏斗结果；重开后
// 回到已应用值（或空）。先应用研发部，再分别验证两种取消路径。
func TestBasicFilterDemoCancelPathsDiscardDraft(t *testing.T) {
	tt := newTableFilterDemoTester(t)

	// 先应用研发部 → 张三/赵六。
	tableFilterDemoOpen(t, tt)
	if err := tt.Click("研发部"); err != nil {
		t.Fatalf("点击研发部失败：%v", err)
	}
	tt.Frame()
	tableFilterDemoConfirm(t, tt)
	requireTableFilterDemoRows(t, tt, "张三", "赵六")

	// Esc 取消：重开已显示研发部选中；改点产品部（草稿替换）后 Esc，行仍张三/
	// 赵六；重开研发部仍选中、产品部未选，行不变。
	tableFilterDemoOpen(t, tt)
	requireTableFilterDemoCheckedRadios(t, tt, "研发部")
	if err := tt.Click("产品部"); err != nil {
		t.Fatalf("改选产品部失败：%v", err)
	}
	tt.Frame()
	requireTableFilterDemoCheckedRadios(t, tt, "产品部")
	tableFilterDemoEscape(tt)
	requireTableFilterDemoClosed(t, tt)
	requireTableFilterDemoRows(t, tt, "张三", "赵六")
	if got := tableFilterDemoFocusedName(tt); got != "筛选 部门" {
		t.Errorf("Esc 取消后焦点应回漏斗，实际 %q", got)
	}
	tableFilterDemoOpen(t, tt)
	requireTableFilterDemoCheckedRadios(t, tt, "研发部")
	if checked := tableFilterDemoCheckedRadioNames(tt); !slices.Equal(checked, []string{"研发部"}) {
		t.Fatalf("Esc 后重开应只保留已应用的研发部：%v", checked)
	}

	// 点击外部空白取消：改点产品部后点外侧空白（8,8），面板关闭、行仍张三/赵六、
	// 重开研发部仍选中；不再应用任何草稿。
	if err := tt.Click("产品部"); err != nil {
		t.Fatalf("再次改选产品部失败：%v", err)
	}
	tt.Frame()
	requireTableFilterDemoCheckedRadios(t, tt, "产品部")
	tt.ClickAt(ui.Point{X: 8, Y: 8})
	settleTableFilterDemo(tt)
	requireTableFilterDemoClosed(t, tt)
	requireTableFilterDemoRows(t, tt, "张三", "赵六")
	if got := tableFilterDemoFocusedName(tt); got != "筛选 部门" {
		t.Errorf("点击外部关闭后焦点应回漏斗，实际 %q", got)
	}
	tableFilterDemoOpen(t, tt)
	requireTableFilterDemoCheckedRadios(t, tt, "研发部")
	requireTableFilterDemoRadios(t, tt, "研发部", "产品部", "运营部")

	// 最后 Esc 关闭并确认清理草稿后的面板可正常重开（不关闭即无法继续）。
	tableFilterDemoEscape(tt)
	requireTableFilterDemoClosed(t, tt)
	requireTableFilterDemoRows(t, tt, "张三", "赵六")
}

// TestBasicFilterDemoKeyboardFlow：漏斗可聚焦、Enter 打开并聚焦搜索框；输入
// 「运」后 ↓ 到唯一可见选项运营部，Space 选中；Tab 经重置到确定、Enter 提交
// 并回焦漏斗。覆盖搜索框/可见选项的键盘链路与单选 Space 语义。
func TestBasicFilterDemoKeyboardFlow(t *testing.T) {
	tt := newTableFilterDemoTester(t)

	if err := tt.Focus("筛选 部门"); err != nil {
		t.Fatalf("漏斗应可键盘聚焦：%v", err)
	}
	tt.Frame()
	if got := tableFilterDemoFocusedName(tt); got != "筛选 部门" {
		t.Fatalf("聚焦后焦点应在漏斗，实际 %q", got)
	}
	tt.Key(0, ui.KeyEnter)
	settleTableFilterDemo(tt)
	funnel := tableFilterDemoAccess(t, tt, ui.RoleButton, "筛选 部门")
	if !funnel.Expanded {
		t.Fatal("漏斗 Enter 应打开筛选面板")
	}
	if got := tableFilterDemoFocusedName(tt); got != "搜索 部门" {
		t.Fatalf("键盘打开带搜索的面板后焦点应在搜索框，实际 %q", got)
	}

	tableFilterDemoTypeSearch(tt, "运")
	requireTableFilterDemoRadios(t, tt, "运营部")
	if got := tableFilterDemoFocusedName(tt); got != "搜索 部门" {
		t.Fatalf("输入搜索词后焦点应留在搜索框，实际 %q", got)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if got := tableFilterDemoFocusedName(tt); got != "运营部" {
		t.Fatalf("搜索框 ↓ 应到唯一可见选项运营部，实际 %q", got)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	requireTableFilterDemoCheckedRadios(t, tt, "运营部")
	if got := tableFilterDemoFocusedName(tt); got != "运营部" {
		t.Fatalf("Space 选中后焦点应留在该 Radio，实际 %q", got)
	}

	// Tab 顺序：唯一可见选项 → 重置（草稿非空启用）→ 确定；Enter 提交。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := tableFilterDemoFocusedName(tt); got != tableFilterDemoResetText() {
		t.Fatalf("从选项 Tab 应到重置，实际 %q", got)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if got := tableFilterDemoFocusedName(tt); got != tableFilterDemoConfirmText() {
		t.Fatalf("从重置 Tab 应到确定，实际 %q", got)
	}
	tt.Key(0, ui.KeyEnter)
	settleTableFilterDemo(tt)
	requireTableFilterDemoClosed(t, tt)
	requireTableFilterDemoRows(t, tt, "王五")
	if got := tableFilterDemoFocusedName(tt); got != "筛选 部门" {
		t.Errorf("键盘确定提交关闭后焦点应回漏斗，实际 %q", got)
	}
}
