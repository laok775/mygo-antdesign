package ant_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uploadFocusButtonParts 按 bounds 分离图片卡片里同名的按钮：仅下载回调时
// 卡片本体与操作行移除按钮都叫「移除 name」，卡片本体 104×104、操作按钮
// 20×20。返回当前无障碍树里同名 RoleButton 中的卡片本体与操作按钮。
func uploadFocusButtonParts(tt *ui.Tester, label string) (card, action []ui.AccessInfo) {
	for _, a := range tt.AccessAll() {
		if a.Role != ui.RoleButton || a.Name != label {
			continue
		}
		switch {
		case a.Bounds.W >= 100 && a.Bounds.H >= 100:
			card = append(card, a)
		case a.Bounds.W <= 21 && a.Bounds.H <= 21:
			action = append(action, a)
		}
	}
	return card, action
}

func uploadFocusAnyFocused(infos []ui.AccessInfo) bool {
	for _, a := range infos {
		if a.Focused {
			return true
		}
	}
	return false
}

// TestUIUXUploadPictureCardBodyFocusShowsActionRow：复查 P3——图片卡片本体
// ButtonBase 键盘聚焦时底部操作行仍透明。修复后卡片本体聚焦与悬停、操作
// 按钮聚焦并列触发操作行显现：Tab 到卡片本体可见，Tab 进各操作按钮保持
// 显示，Shift+Tab / 点外部失焦后恢复透明；hover 仍显示，二者交叠合理；卡片
// 点击 / Enter 行为不变。
func TestUIUXUploadPictureCardBodyFocusShowsActionRow(t *testing.T) {
	dl := ant.DefaultLocale()
	seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
	previewLabel := uploadGuardPreviewLabel(seed.Name)
	downloadLabel := uploadGuardDownloadLabel(seed.Name)
	removeLabel := uploadGuardRemoveLabel(seed.Name)
	blank := ui.Point{X: 4, Y: 250}

	files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	var previews, downloads []ant.UploadFile
	changes := 0
	tt := uploadActionsTester(420, 260, files,
		ant.UploadPictureCard(),
		ant.UploadOnPreview(func(f ant.UploadFile) { previews = append(previews, f) }),
		ant.UploadOnDownload(func(f ant.UploadFile) { downloads = append(downloads, f) }),
		ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
	defer tt.Close()

	cell, ok := tt.AccessByRole(ui.RoleButton, seed.Name)
	if !ok {
		t.Fatalf("找不到图片卡片本体 %q", seed.Name)
	}
	if cell.Bounds.W != 104 || cell.Bounds.H != 104 {
		t.Fatalf("卡片本体 bounds=%+v，want 104×104", cell.Bounds)
	}
	previewInfo, ok := tt.AccessByRole(ui.RoleButton, previewLabel)
	if !ok {
		t.Fatalf("找不到卡片预览按钮 %q", previewLabel)
	}
	downloadInfo, ok := tt.AccessByRole(ui.RoleButton, downloadLabel)
	if !ok {
		t.Fatalf("找不到卡片下载按钮 %q", downloadLabel)
	}
	removeInfo, ok := tt.AccessByRole(ui.RoleButton, removeLabel)
	if !ok {
		t.Fatalf("找不到卡片移除按钮 %q", removeLabel)
	}
	pb, db, rb := previewInfo.Bounds, downloadInfo.Bounds, removeInfo.Bounds
	if pb.W < 19.4 || pb.W > 20.6 || db.W < 19.4 || db.W > 20.6 || rb.W < 19.4 || rb.W > 20.6 {
		t.Fatalf("操作按钮宽度不符：preview=%.2f download=%.2f remove=%.2f，want 20", pb.W, db.W, rb.W)
	}

	// 默认未悬停、未聚焦：三个操作按钮均透明（旧行为）。
	hiddenP := uploadMinRGBSum(tt.Image(), pb)
	hiddenD := uploadMinRGBSum(tt.Image(), db)
	hiddenR := uploadMinRGBSum(tt.Image(), rb)
	for name, sum := range map[string]int{"preview": hiddenP, "download": hiddenD, "remove": hiddenR} {
		if sum < 740 {
			t.Errorf("卡片操作行初始未悬停/未聚焦时 %s 不应可见，minSum=%d", name, sum)
		}
	}

	// Tab → 卡片本体聚焦：操作行显现（不再只靠 hover / 操作按钮 focus）。
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(seed.Name) {
		t.Fatalf("首次 Tab 应聚焦卡片本体 %q", seed.Name)
	}
	if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
		t.Errorf("卡片本体键盘聚焦后预览按钮未显现：hidden=%d shown=%d", hiddenP, got)
	}
	if got := uploadMinRGBSum(tt.Image(), db); got >= hiddenD-30 {
		t.Errorf("卡片本体键盘聚焦后下载按钮未显现：hidden=%d shown=%d", hiddenD, got)
	}
	if got := uploadMinRGBSum(tt.Image(), rb); got >= hiddenR-30 {
		t.Errorf("卡片本体键盘聚焦后移除按钮未显现：hidden=%d shown=%d", hiddenR, got)
	}
	if len(previews) != 0 || len(downloads) != 0 || changes != 0 || len(files.Peek()) != 1 {
		t.Errorf("仅聚焦不应触发回调/删除：previews=%d downloads=%d changes=%d files=%v",
			len(previews), len(downloads), changes, files.Peek())
	}

	// 鼠标移到卡片外：焦点仍在卡片本体，操作行应保持显示（不依赖 hover）。
	tt.MoveTo(blank)
	uploadActionsSettle(tt)
	if !tt.Focused(seed.Name) {
		t.Fatal("移出鼠标不应丢失卡片本体焦点")
	}
	if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
		t.Errorf("卡片本体仍聚焦但鼠标移出后操作行不应隐藏：shown=%d hidden=%d", got, hiddenP)
	}
	// hover 与 focus 交叠：悬停卡片后仍显示；再把鼠标移走，焦点仍在，仍显示。
	if err := tt.Hover(seed.Name); err != nil {
		t.Fatalf("悬停图片卡片失败: %v", err)
	}
	uploadActionsSettle(tt)
	if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
		t.Errorf("卡片聚焦并悬停时预览按钮不应隐藏：shown=%d hidden=%d", got, hiddenP)
	}
	tt.MoveTo(blank)
	uploadActionsSettle(tt)
	if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
		t.Errorf("卡片本体仍聚焦、鼠标移走后预览按钮不应隐藏：shown=%d hidden=%d", got, hiddenP)
	}

	// Tab → 预览：卡片本体失焦但预览按钮聚焦，整行保持显示。
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(previewLabel) {
		t.Fatal("Tab 应从卡片本体移到预览按钮")
	}
	if tt.Focused(seed.Name) {
		t.Error("预览按钮聚焦后卡片本体应失焦")
	}
	if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
		t.Errorf("预览按钮聚焦后操作行未保持显示：hidden=%d shown=%d", hiddenP, got)
	}
	// 预览聚焦期间鼠标悬停/移出：焦点仍保持操作行。
	if err := tt.Hover(seed.Name); err != nil {
		t.Fatalf("悬停图片卡片失败: %v", err)
	}
	uploadActionsSettle(tt)
	tt.MoveTo(blank)
	uploadActionsSettle(tt)
	if !tt.Focused(previewLabel) {
		t.Fatal("鼠标移出不应改变预览按钮焦点")
	}
	if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
		t.Errorf("预览按钮仍聚焦时操作行不应隐藏：hidden=%d shown=%d", hiddenP, got)
	}

	// Tab → 下载：保持显示；Tab → 移除：保持显示。
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(downloadLabel) {
		t.Fatal("Tab 应从预览按钮移到下载按钮")
	}
	if got := uploadMinRGBSum(tt.Image(), db); got >= hiddenD-30 {
		t.Errorf("下载按钮聚焦后操作行未保持显示：hidden=%d shown=%d", hiddenD, got)
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(removeLabel) {
		t.Fatal("Tab 应从下载按钮移到移除按钮")
	}
	if got := uploadMinRGBSum(tt.Image(), rb); got >= hiddenR-30 {
		t.Errorf("移除按钮聚焦后操作行未保持显示：hidden=%d shown=%d", hiddenR, got)
	}

	// Tab 离开移除按钮 → 「+」上传格：焦点不在卡片及操作按钮上，操作行恢复透明。
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(dl.UploadClick) {
		t.Errorf("Tab 离开移除按钮后应到「+」上传格 %q", dl.UploadClick)
	}
	for _, label := range []string{seed.Name, previewLabel, downloadLabel, removeLabel} {
		if tt.Focused(label) {
			t.Errorf("Tab 离开卡片后 %q 不应仍聚焦", label)
		}
	}
	if got := uploadMinRGBSum(tt.Image(), pb); got != hiddenP {
		t.Errorf("焦点离开卡片后预览按钮未恢复透明：got=%d want=%d", got, hiddenP)
	}
	if got := uploadMinRGBSum(tt.Image(), db); got != hiddenD {
		t.Errorf("焦点离开卡片后下载按钮未恢复透明：got=%d want=%d", got, hiddenD)
	}
	if got := uploadMinRGBSum(tt.Image(), rb); got != hiddenR {
		t.Errorf("焦点离开卡片后移除按钮未恢复透明：got=%d want=%d", got, hiddenR)
	}

	// Shift+Tab：从「+」格回到移除 → 下载 → 预览 → 卡片本体，操作行保持显示。
	for i := 0; i < 3; i++ {
		tt.Key(ui.Shift, ui.KeyTab)
		uploadActionsSettle(tt)
	}
	if !tt.Focused(previewLabel) {
		t.Fatal("Shift+Tab 三次应从「+」格回到预览按钮")
	}
	if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
		t.Errorf("Shift+Tab 回到预览按钮后操作行未保持显示：hidden=%d shown=%d", hiddenP, got)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(seed.Name) {
		t.Fatal("Shift+Tab 应从预览按钮回到卡片本体")
	}
	if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
		t.Errorf("Shift+Tab 聚焦卡片本体后操作行未显现：hidden=%d shown=%d", hiddenP, got)
	}
	// 再 Shift+Tab 离开卡片：无操作按钮聚焦，操作行恢复透明。
	tt.Key(ui.Shift, ui.KeyTab)
	uploadActionsSettle(tt)
	if tt.Focused(seed.Name) || tt.Focused(previewLabel) || tt.Focused(downloadLabel) || tt.Focused(removeLabel) {
		t.Error("Shift+Tab 离开卡片后卡片及操作按钮不应仍聚焦")
	}
	if got := uploadMinRGBSum(tt.Image(), pb); got != hiddenP {
		t.Errorf("Shift+Tab 离开卡片后预览按钮未恢复透明：got=%d want=%d", got, hiddenP)
	}

	// 点外部失焦：显式聚焦卡片本体 → 操作行显现；点空白 → 失焦并恢复透明。
	if err := tt.Focus(seed.Name); err != nil {
		t.Fatalf("聚焦卡片本体失败: %v", err)
	}
	uploadActionsSettle(tt)
	if !tt.Focused(seed.Name) {
		t.Fatal("Focus 后卡片本体未获得焦点")
	}
	if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
		t.Fatalf("聚焦卡片本体后操作行未显现：hidden=%d shown=%d", hiddenP, got)
	}
	tt.ClickAt(blank)
	tt.Frame()
	uploadActionsSettle(tt)
	if tt.Focused(seed.Name) || tt.Focused(previewLabel) || tt.Focused(downloadLabel) || tt.Focused(removeLabel) {
		t.Error("点击外部后卡片及操作按钮不应仍聚焦")
	}
	if got := uploadMinRGBSum(tt.Image(), pb); got != hiddenP {
		t.Errorf("点击外部失焦后预览按钮未恢复透明：got=%d want=%d", got, hiddenP)
	}

	// 鼠标 hover 仍显示（不依赖焦点）；移出后恢复透明。
	if err := tt.Hover(seed.Name); err != nil {
		t.Fatalf("悬停图片卡片失败: %v", err)
	}
	uploadActionsSettle(tt)
	if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
		t.Errorf("hover 卡片后预览按钮未显现：hidden=%d shown=%d", hiddenP, got)
	}
	tt.MoveTo(blank)
	uploadActionsSettle(tt)
	if got := uploadMinRGBSum(tt.Image(), pb); got != hiddenP {
		t.Errorf("移出卡片后预览按钮未恢复透明：got=%d want=%d", got, hiddenP)
	}

	// 点击卡片本体（有 OnPreview）：走预览而不是删除；点击带来的焦点也让
	// 操作行显现，不改变卡片点击语义。
	tt.ClickAt(cell.Bounds.Center())
	tt.Frame()
	if len(previews) != 1 || !reflect.DeepEqual(previews[0], seed) {
		t.Fatalf("点击卡片本体 previews=%+v，want 1 次且为 %+v", previews, seed)
	}
	if len(files.Peek()) != 1 || changes != 0 || len(downloads) != 0 {
		t.Errorf("点击卡片本体不应移除/触发下载/OnChange：files=%v changes=%d downloads=%d",
			files.Peek(), changes, len(downloads))
	}
	if !tt.Focused(seed.Name) {
		t.Error("点击卡片本体后卡片本体应获得焦点（指针聚焦）")
	}
	uploadActionsSettle(tt)
	if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
		t.Errorf("点击卡片本体聚焦后操作行未显现：hidden=%d shown=%d", hiddenP, got)
	}
	tt.ClickAt(blank)
	tt.Frame()
	uploadActionsSettle(tt)
	if got := uploadMinRGBSum(tt.Image(), pb); got != hiddenP {
		t.Errorf("点击外部失焦后预览按钮未恢复透明：got=%d want=%d", got, hiddenP)
	}

	// 键盘 Enter：卡片本体聚焦时 Enter 仍走卡片点击（预览），不删除、不重复。
	if err := tt.Focus(seed.Name); err != nil {
		t.Fatalf("聚焦卡片本体失败: %v", err)
	}
	uploadActionsSettle(tt)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(previews) != 2 || !reflect.DeepEqual(previews[1], seed) {
		t.Fatalf("Enter 卡片本体 previews=%+v，want 第 2 次且为 %+v", previews, seed)
	}
	if len(files.Peek()) != 1 || changes != 0 || len(downloads) != 0 {
		t.Errorf("Enter 卡片本体不应移除/触发下载/OnChange：files=%v changes=%d downloads=%d",
			files.Peek(), changes, len(downloads))
	}
}

// TestUIUXUploadPictureCardBodyFocusActionCombinations：仅预览、仅下载、空
// 闭包回调的卡片组合按 Round 8 规则：有回调即渲染操作行（预览或下载 + 移除），
// 卡片本体聚焦时显现、Tab 顺序卡片本体 → 可用的操作按钮 → 「+」格；仅下载 /
// 无预览时卡片本体点击 / Enter 仍走旧移除。空闭包（非 nil 的 func）同样算
// 已配置回调。
func TestUIUXUploadPictureCardBodyFocusActionCombinations(t *testing.T) {
	seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
	previewLabel := uploadGuardPreviewLabel(seed.Name)
	downloadLabel := uploadGuardDownloadLabel(seed.Name)
	removeLabel := uploadGuardRemoveLabel(seed.Name)
	blank := ui.Point{X: 4, Y: 250}

	t.Run("preview only", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		var previews []ant.UploadFile
		changes := 0
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(func(f ant.UploadFile) { previews = append(previews, f) }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()

		cell, ok := tt.AccessByRole(ui.RoleButton, seed.Name)
		if !ok {
			t.Fatalf("仅预览时卡片本体应以文件名 %q 暴露", seed.Name)
		}
		previewInfo, ok := tt.AccessByRole(ui.RoleButton, previewLabel)
		if !ok {
			t.Fatalf("找不到预览按钮 %q", previewLabel)
		}
		removeInfo, ok := tt.AccessByRole(ui.RoleButton, removeLabel)
		if !ok {
			t.Fatalf("找不到移除按钮 %q", removeLabel)
		}
		if uploadGuardHasButton(tt, downloadLabel) {
			t.Error("仅 OnPreview 时不应显示下载按钮")
		}
		pb, rb := previewInfo.Bounds, removeInfo.Bounds
		hiddenP := uploadMinRGBSum(tt.Image(), pb)
		hiddenR := uploadMinRGBSum(tt.Image(), rb)
		if hiddenP < 740 || hiddenR < 740 {
			t.Fatalf("初始操作按钮应透明：preview=%d remove=%d", hiddenP, hiddenR)
		}

		// Tab → 卡片本体：操作行显现。
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(seed.Name) {
			t.Fatal("首次 Tab 应聚焦卡片本体")
		}
		if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
			t.Errorf("仅预览卡片聚焦本体后预览按钮未显现：hidden=%d shown=%d", hiddenP, got)
		}
		if got := uploadMinRGBSum(tt.Image(), rb); got >= hiddenR-30 {
			t.Errorf("仅预览卡片聚焦本体后移除按钮未显现：hidden=%d shown=%d", hiddenR, got)
		}
		// Tab → 预览 → 移除（无下载按钮，顺序跳过下载）：一直显示。
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(previewLabel) {
			t.Fatal("Tab 应从卡片本体移到预览按钮")
		}
		if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
			t.Errorf("预览按钮聚焦后操作行未保持显示：hidden=%d shown=%d", hiddenP, got)
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(removeLabel) {
			t.Fatal("仅预览时 Tab 应从预览按钮移到移除按钮（不应有下载按钮）")
		}
		if got := uploadMinRGBSum(tt.Image(), rb); got >= hiddenR-30 {
			t.Errorf("移除按钮聚焦后操作行未保持显示：hidden=%d shown=%d", hiddenR, got)
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(ant.DefaultLocale().UploadClick) {
			t.Error("Tab 离开移除按钮后应到「+」上传格")
		}
		if got := uploadMinRGBSum(tt.Image(), pb); got != hiddenP {
			t.Errorf("焦点离开卡片后预览按钮未恢复透明：got=%d want=%d", got, hiddenP)
		}

		// 点击卡片本体：有预览回调时仍走预览，不删除；点击外部后隐藏。
		tt.ClickAt(cell.Bounds.Center())
		tt.Frame()
		if len(previews) != 1 || !reflect.DeepEqual(previews[0], seed) {
			t.Fatalf("点击卡片本体 previews=%+v，want 1 次且为 %+v", previews, seed)
		}
		if len(files.Peek()) != 1 || changes != 0 {
			t.Errorf("点击卡片本体不应移除文件：files=%v changes=%d", files.Peek(), changes)
		}
		uploadActionsSettle(tt)
		if got := uploadMinRGBSum(tt.Image(), pb); got >= hiddenP-30 {
			t.Errorf("点击卡片本体聚焦后操作行未显现：hidden=%d shown=%d", hiddenP, got)
		}
		tt.ClickAt(blank)
		tt.Frame()
		uploadActionsSettle(tt)
		if got := uploadMinRGBSum(tt.Image(), pb); got != hiddenP {
			t.Errorf("点击外部失焦后预览按钮未恢复透明：got=%d want=%d", got, hiddenP)
		}
	})

	t.Run("download only", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		var downloads []ant.UploadFile
		changes := 0
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(),
			ant.UploadOnDownload(func(f ant.UploadFile) { downloads = append(downloads, f) }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()

		if uploadGuardHasButton(tt, previewLabel) {
			t.Error("仅 OnDownload 时不应显示预览按钮")
		}
		cardParts, removeParts := uploadFocusButtonParts(tt, removeLabel)
		if len(cardParts) != 1 || len(removeParts) != 1 {
			t.Fatalf("仅下载时应有卡片本体与操作行移除按钮各 1 个：card=%d action=%d", len(cardParts), len(removeParts))
		}
		cardInfo := cardParts[0]
		if cardInfo.Bounds.W != 104 || cardInfo.Bounds.H != 104 {
			t.Fatalf("仅下载时卡片本体 bounds=%+v，want 104×104（旧移除朗读名）", cardInfo.Bounds)
		}
		downloadInfo, ok := tt.AccessByRole(ui.RoleButton, downloadLabel)
		if !ok {
			t.Fatalf("找不到下载按钮 %q", downloadLabel)
		}
		db, rb := downloadInfo.Bounds, removeParts[0].Bounds
		hiddenD := uploadMinRGBSum(tt.Image(), db)
		hiddenR := uploadMinRGBSum(tt.Image(), rb)
		if hiddenD < 740 || hiddenR < 740 {
			t.Fatalf("初始操作按钮应透明：download=%d remove=%d", hiddenD, hiddenR)
		}

		// Tab → 卡片本体：操作行显现（卡片本体与移除按钮同名，按 bounds 区分）。
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		cardParts, removeParts = uploadFocusButtonParts(tt, removeLabel)
		if !uploadFocusAnyFocused(cardParts) || uploadFocusAnyFocused(removeParts) {
			t.Fatalf("首次 Tab 应聚焦卡片本体而不是操作行移除按钮：card=%+v action=%+v", cardParts, removeParts)
		}
		if got := uploadMinRGBSum(tt.Image(), db); got >= hiddenD-30 {
			t.Errorf("仅下载卡片本体聚焦后下载按钮未显现：hidden=%d shown=%d", hiddenD, got)
		}
		if got := uploadMinRGBSum(tt.Image(), rb); got >= hiddenR-30 {
			t.Errorf("仅下载卡片本体聚焦后移除按钮未显现：hidden=%d shown=%d", hiddenR, got)
		}
		// Tab → 下载 → 移除：一直显示，卡片本体与操作按钮不同时聚焦。
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(downloadLabel) {
			t.Fatal("仅下载时 Tab 应从卡片本体移到下载按钮")
		}
		if got := uploadMinRGBSum(tt.Image(), db); got >= hiddenD-30 {
			t.Errorf("下载按钮聚焦后操作行未保持显示：hidden=%d shown=%d", hiddenD, got)
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		cardParts, removeParts = uploadFocusButtonParts(tt, removeLabel)
		if uploadFocusAnyFocused(cardParts) || !uploadFocusAnyFocused(removeParts) {
			t.Fatalf("Tab 应从下载按钮移到操作行移除按钮：card=%+v action=%+v", cardParts, removeParts)
		}
		if got := uploadMinRGBSum(tt.Image(), rb); got >= hiddenR-30 {
			t.Errorf("移除按钮聚焦后操作行未保持显示：hidden=%d shown=%d", hiddenR, got)
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(ant.DefaultLocale().UploadClick) {
			t.Error("Tab 离开移除按钮后应到「+」上传格（没有预览/下载）")
		}
		if got := uploadMinRGBSum(tt.Image(), db); got != hiddenD {
			t.Errorf("焦点离开卡片后下载按钮未恢复透明：got=%d want=%d", got, hiddenD)
		}
		// Shift+Tab 回到卡片本体，Enter 激活旧移除路径（不触发下载）。
		for i := 0; i < 3; i++ {
			tt.Key(ui.Shift, ui.KeyTab)
			uploadActionsSettle(tt)
		}
		cardParts, removeParts = uploadFocusButtonParts(tt, removeLabel)
		if !uploadFocusAnyFocused(cardParts) || uploadFocusAnyFocused(removeParts) {
			t.Fatalf("Shift+Tab 三次应回到卡片本体：card=%+v action=%+v", cardParts, removeParts)
		}
		if got := uploadMinRGBSum(tt.Image(), db); got >= hiddenD-30 {
			t.Errorf("Shift+Tab 聚焦卡片本体后操作行未显现：hidden=%d shown=%d", hiddenD, got)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(files.Peek()) != 0 || changes != 1 {
			t.Errorf("仅下载时 Enter 卡片本体应走旧移除：files=%v changes=%d", files.Peek(), changes)
		}
		if len(downloads) != 0 {
			t.Errorf("仅下载时 Enter 卡片本体不应触发下载：downloads=%d", len(downloads))
		}
	})

	t.Run("empty closures still count as configured", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}))
		defer tt.Close()
		for _, label := range []string{previewLabel, downloadLabel, removeLabel} {
			if !uploadGuardHasButton(tt, label) {
				t.Errorf("空闭包回调仍应渲染操作按钮 %q", label)
			}
		}
		previewInfo, _ := tt.AccessByRole(ui.RoleButton, previewLabel)
		hidden := uploadMinRGBSum(tt.Image(), previewInfo.Bounds)
		if hidden < 740 {
			t.Fatalf("空闭包回调下操作行初始应透明：minSum=%d", hidden)
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(seed.Name) {
			t.Fatal("首次 Tab 应聚焦卡片本体")
		}
		if got := uploadMinRGBSum(tt.Image(), previewInfo.Bounds); got >= hidden-30 {
			t.Errorf("空闭包回调卡片本体聚焦后操作行未显现：hidden=%d shown=%d", hidden, got)
		}
	})

	t.Run("uploading hides row and done while focused reveals it", func(t *testing.T) {
		up := ant.UploadFile{Name: "up.png", Path: "/tmp/up.png", Status: ant.UploadUploading, Percent: 40}
		upDone := up
		upDone.Status = ant.UploadDone
		upDone.Percent = 100
		upPreviewLabel := uploadGuardPreviewLabel(up.Name)
		upDownloadLabel := uploadGuardDownloadLabel(up.Name)
		upRemoveLabel := uploadGuardRemoveLabel(up.Name)
		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}))
		defer tt.Close()

		// 上传中不渲染操作行（Round 8 规则）：没有预览/下载/移除操作按钮，
		// 卡片本体标签回退为旧移除名。
		cardParts, removeParts := uploadFocusButtonParts(tt, upRemoveLabel)
		if len(cardParts) != 1 || len(removeParts) != 0 {
			t.Fatalf("上传中不应渲染操作行：card=%d action=%d", len(cardParts), len(removeParts))
		}
		if uploadGuardHasButton(tt, upPreviewLabel) || uploadGuardHasButton(tt, upDownloadLabel) {
			t.Error("上传中不应渲染预览/下载按钮")
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(upRemoveLabel) {
			t.Fatal("上传中首次 Tab 应聚焦卡片本体")
		}
		if uploadGuardHasButton(tt, upPreviewLabel) || uploadGuardHasButton(tt, upDownloadLabel) {
			t.Error("上传中卡片本体聚焦不应显示预览/下载按钮")
		}

		// 卡片本体仍聚焦时状态变 Done：按钮出现，操作行因本体聚焦立即显现。
		doneFiles := ui.NewSignalFunc([]ant.UploadFile{upDone}, slices.Equal)
		ttDone := uploadActionsTester(420, 260, doneFiles,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}))
		defer ttDone.Close()
		donePreview, ok := ttDone.AccessByRole(ui.RoleButton, upPreviewLabel)
		if !ok {
			t.Fatalf("Done 卡片应渲染预览按钮 %q", upPreviewLabel)
		}
		hidden := uploadMinRGBSum(ttDone.Image(), donePreview.Bounds)
		if hidden < 740 {
			t.Fatalf("Done 卡片操作行初始应透明：minSum=%d", hidden)
		}

		files.Set([]ant.UploadFile{upDone})
		uploadActionsSettle(tt)
		previewInfo, ok := tt.AccessByRole(ui.RoleButton, upPreviewLabel)
		if !ok {
			t.Fatalf("状态变 Done 后应出现预览按钮 %q", upPreviewLabel)
		}
		if !tt.Focused(up.Name) {
			t.Fatal("状态变 Done 后卡片本体焦点应保留")
		}
		if got := uploadMinRGBSum(tt.Image(), previewInfo.Bounds); got >= hidden-30 {
			t.Errorf("Done 卡片本体仍聚焦时操作行未显现：hidden=%d shown=%d", hidden, got)
		}
	})
}

// TestUIUXUploadPictureCardBodyFocusOldCardsUnchanged：无回调或显式关闭
// 预览/下载图标的旧卡片不出现操作行、节点/像素不变，卡片本体聚焦也不应
// 显示旧的「点击移除」占位（旧逻辑只有 hover 才显示）；显式关闭已配置的
// 回调仍走旧卡片结构与旧点击移除。
func TestUIUXUploadPictureCardBodyFocusOldCardsUnchanged(t *testing.T) {
	dl := ant.DefaultLocale()
	seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
	previewLabel := uploadGuardPreviewLabel(seed.Name)
	downloadLabel := uploadGuardDownloadLabel(seed.Name)
	removeLabel := uploadGuardRemoveLabel(seed.Name)
	blank := ui.Point{X: 4, Y: 250}

	t.Run("no callbacks default and explicit off pixel equal", func(t *testing.T) {
		filesA := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		ttA := uploadActionsTester(420, 260, filesA, ant.UploadPictureCard())
		defer ttA.Close()
		filesB := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		ttB := uploadActionsTester(420, 260, filesB,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(nil), ant.UploadOnDownload(nil),
			ant.UploadShowPreviewIcon(false), ant.UploadShowDownloadIcon(false))
		defer ttB.Close()

		if d := uiuxDiff(ttA.Image(), ttB.Image()); d != 0 {
			t.Errorf("默认旧图片卡片与显式关闭/nil 回调的画面相差 %d 像素，want 0", d)
		}
		for _, tt := range []*ui.Tester{ttA, ttB} {
			for _, label := range []string{previewLabel, downloadLabel} {
				if uploadGuardHasButton(tt, label) {
					t.Errorf("无回调旧卡片不应显示操作按钮 %q", label)
				}
			}
			cell, ok := tt.AccessByRole(ui.RoleButton, removeLabel)
			if !ok || cell.Bounds.W != 104 || cell.Bounds.H != 104 {
				t.Fatalf("旧卡片本体应以 %q 暴露且为 104×104：ok=%v bounds=%+v", removeLabel, ok, cell.Bounds)
			}
			if partsCard, partsAction := uploadFocusButtonParts(tt, removeLabel); len(partsCard) != 1 || len(partsAction) != 0 {
				t.Errorf("旧卡片不应出现操作行移除按钮：card=%d action=%d", len(partsCard), len(partsAction))
			}
		}

		placeholder, ok := ttA.Find(dl.UploadRemove)
		if !ok {
			t.Fatalf("旧卡片应保留占位文字 %q", dl.UploadRemove)
		}
		hiddenText := uploadMinRGBSum(ttA.Image(), placeholder)
		// 旧卡片 Tab 聚焦本体：不出现操作行，占位文字仍透明（旧逻辑只看 hover）。
		ttA.Key(0, ui.KeyTab)
		uploadActionsSettle(ttA)
		if !ttA.Focused(removeLabel) {
			t.Fatal("旧卡片首次 Tab 应聚焦卡片本体")
		}
		if got := uploadMinRGBSum(ttA.Image(), placeholder); got != hiddenText {
			t.Errorf("旧卡片本体聚焦不应显示「点击移除」占位：got=%d want=%d", got, hiddenText)
		}
		// 显式关闭/nil 的对照也聚焦本体：整图与默认一致（结构/像素零变化）。
		ttB.Key(0, ui.KeyTab)
		uploadActionsSettle(ttB)
		if d := uiuxDiff(ttA.Image(), ttB.Image()); d != 0 {
			t.Errorf("聚焦旧图片卡片后默认与显式关闭/nil 的画面相差 %d 像素，want 0", d)
		}
		// 旧 hover 仍显示「点击移除」；移出后恢复透明（焦点仍在，但旧逻辑不看焦点）。
		if err := ttA.Hover(removeLabel); err != nil {
			t.Fatalf("悬停旧卡片失败: %v", err)
		}
		uploadActionsSettle(ttA)
		if got := uploadMinRGBSum(ttA.Image(), placeholder); got >= hiddenText-30 {
			t.Errorf("悬停旧卡片后「点击移除」未显现：hidden=%d shown=%d", hiddenText, got)
		}
		ttA.MoveTo(blank)
		uploadActionsSettle(ttA)
		if got := uploadMinRGBSum(ttA.Image(), placeholder); got != hiddenText {
			t.Errorf("移出旧卡片后「点击移除」未恢复透明：got=%d want=%d", got, hiddenText)
		}
	})

	t.Run("explicitly hidden callbacks stay old structure pixels and click", func(t *testing.T) {
		filesA := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		ttA := uploadActionsTester(420, 260, filesA, ant.UploadPictureCard())
		defer ttA.Close()
		filesC := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		calls := 0
		changes := 0
		ttC := uploadActionsTester(420, 260, filesC,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(func(ant.UploadFile) { calls++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { calls++ }),
			ant.UploadShowPreviewIcon(false), ant.UploadShowDownloadIcon(false),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer ttC.Close()

		if d := uiuxDiff(ttA.Image(), ttC.Image()); d != 0 {
			t.Errorf("已配置回调但显式关闭图标时应保持旧卡片像素：相差 %d，want 0", d)
		}
		for _, label := range []string{previewLabel, downloadLabel} {
			if uploadGuardHasButton(ttC, label) {
				t.Errorf("显式关闭已配置回调后不应显示按钮 %q", label)
			}
		}
		if partsCard, partsAction := uploadFocusButtonParts(ttC, removeLabel); len(partsCard) != 1 || len(partsAction) != 0 {
			t.Errorf("显式关闭已配置回调后不应出现操作行：card=%d action=%d", len(partsCard), len(partsAction))
		}
		placeholder, ok := ttC.Find(dl.UploadRemove)
		if !ok {
			t.Fatalf("显式关闭后仍应保留旧占位 %q", dl.UploadRemove)
		}
		hiddenText := uploadMinRGBSum(ttC.Image(), placeholder)
		ttC.Key(0, ui.KeyTab)
		uploadActionsSettle(ttC)
		if !ttC.Focused(removeLabel) {
			t.Fatal("显式关闭后首次 Tab 应聚焦旧卡片本体")
		}
		// 默认旧卡片也 Tab 聚焦本体：聚焦态整图与显式关闭一致（无操作行）。
		ttA.Key(0, ui.KeyTab)
		uploadActionsSettle(ttA)
		if d := uiuxDiff(ttA.Image(), ttC.Image()); d != 0 {
			t.Errorf("聚焦旧卡片后默认与显式关闭的画面相差 %d 像素，want 0", d)
		}
		if got := uploadMinRGBSum(ttC.Image(), placeholder); got != hiddenText {
			t.Errorf("显式关闭后卡片本体聚焦不应显示占位：got=%d want=%d", got, hiddenText)
		}
		if err := ttC.Hover(removeLabel); err != nil {
			t.Fatalf("悬停旧卡片失败: %v", err)
		}
		uploadActionsSettle(ttC)
		if got := uploadMinRGBSum(ttC.Image(), placeholder); got >= hiddenText-30 {
			t.Errorf("显式关闭后悬停仍应显示旧占位：hidden=%d shown=%d", hiddenText, got)
		}
		// 点击卡片本体：显式关闭预览后仍走旧移除，不触发预览/下载。
		cell, _ := ttC.AccessByRole(ui.RoleButton, removeLabel)
		ttC.ClickAt(cell.Bounds.Center())
		ttC.Frame()
		if len(filesC.Peek()) != 0 || changes != 1 {
			t.Errorf("显式关闭后点击卡片本体应走旧移除：files=%v changes=%d", filesC.Peek(), changes)
		}
		if calls != 0 {
			t.Errorf("显式关闭预览/下载后点击卡片本体不应触发回调：calls=%d", calls)
		}
	})
}

// TestUIUXUploadPictureCardBodyFocusDisabledEmptyHidden：禁用、空列表、
// UploadShowUploadList(false)（不渲染文件格）时不出现操作行、卡片本体不
// 可聚焦、无回调；禁用/空/关闭态分别与不传新回调的旧画面逐像素一致。
func TestUIUXUploadPictureCardBodyFocusDisabledEmptyHidden(t *testing.T) {
	dl := ant.DefaultLocale()
	seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
	previewLabel := uploadGuardPreviewLabel(seed.Name)
	downloadLabel := uploadGuardDownloadLabel(seed.Name)
	removeLabel := uploadGuardRemoveLabel(seed.Name)

	t.Run("disabled", func(t *testing.T) {
		filesA := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		calls := 0
		ttA := uploadActionsTester(420, 260, filesA,
			ant.UploadPictureCard(), ant.UploadDisabled(),
			ant.UploadOnPreview(func(ant.UploadFile) { calls++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { calls++ }),
			ant.UploadOnChange(func([]ant.UploadFile) { calls++ }),
			ant.UploadShowPreviewIcon(true), ant.UploadShowDownloadIcon(true))
		defer ttA.Close()
		filesB := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		ttB := uploadActionsTester(420, 260, filesB, ant.UploadPictureCard(), ant.UploadDisabled())
		defer ttB.Close()

		if d := uiuxDiff(ttA.Image(), ttB.Image()); d != 0 {
			t.Errorf("禁用卡片配置新回调后与旧禁用画面相差 %d 像素，want 0", d)
		}
		for _, label := range []string{previewLabel, downloadLabel, removeLabel} {
			if uploadGuardHasButton(ttA, label) {
				t.Errorf("禁用图片卡片不应渲染操作按钮 %q", label)
			}
		}
		cell, ok := ttA.AccessByRole(ui.RoleButton, seed.Name)
		if !ok {
			t.Fatal("禁用图片卡片本体仍应以文件名暴露")
		}
		if !cell.Disabled || cell.Focusable {
			t.Errorf("禁用卡片本体应 Disabled 且不可聚焦：%+v", cell)
		}
		ttA.Key(0, ui.KeyTab)
		uploadActionsSettle(ttA)
		if ttA.Focused(seed.Name) || ttA.Focused(previewLabel) || ttA.Focused(downloadLabel) || ttA.Focused(removeLabel) {
			t.Error("禁用卡片 Tab 不应聚焦卡片或任何操作按钮")
		}
		if err := ttA.Focus(seed.Name); err == nil {
			uploadActionsSettle(ttA)
			if ttA.Focused(seed.Name) {
				t.Error("禁用卡片本体不应被 Focus 聚焦")
			}
		}
		ttA.ClickAt(cell.Bounds.Center())
		ttA.Frame()
		if calls != 0 || len(filesA.Peek()) != 1 {
			t.Errorf("禁用卡片点击不应回调/移除：calls=%d files=%v", calls, filesA.Peek())
		}
	})

	t.Run("empty list", func(t *testing.T) {
		emptyA := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
		ttA := uploadActionsTester(420, 260, emptyA,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}))
		defer ttA.Close()
		emptyB := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
		ttB := uploadActionsTester(420, 260, emptyB, ant.UploadPictureCard())
		defer ttB.Close()

		if d := uiuxDiff(ttA.Image(), ttB.Image()); d != 0 {
			t.Errorf("空列表配置新回调后与旧空列表画面相差 %d 像素，want 0", d)
		}
		for _, label := range []string{previewLabel, downloadLabel, removeLabel} {
			if uploadGuardHasButton(ttA, label) {
				t.Errorf("空列表不应出现卡片操作按钮 %q", label)
			}
		}
		ttA.Key(0, ui.KeyTab)
		uploadActionsSettle(ttA)
		if !ttA.Focused(dl.UploadClick) {
			t.Errorf("空列表首次 Tab 应聚焦「+」上传格 %q", dl.UploadClick)
		}
	})

	t.Run("show upload list false", func(t *testing.T) {
		filesA := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		calls := 0
		ttA := uploadActionsTester(420, 260, filesA,
			ant.UploadPictureCard(), ant.UploadShowUploadList(false),
			ant.UploadOnPreview(func(ant.UploadFile) { calls++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { calls++ }),
			ant.UploadOnChange(func([]ant.UploadFile) { calls++ }))
		defer ttA.Close()
		filesB := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		ttB := uploadActionsTester(420, 260, filesB, ant.UploadPictureCard(), ant.UploadShowUploadList(false))
		defer ttB.Close()

		if d := uiuxDiff(ttA.Image(), ttB.Image()); d != 0 {
			t.Errorf("隐藏文件格配置新回调后与旧隐藏画面相差 %d 像素，want 0", d)
		}
		for _, label := range []string{seed.Name, previewLabel, downloadLabel, removeLabel} {
			if uploadGuardHasButton(ttA, label) {
				t.Errorf("隐藏文件格不应渲染卡片/操作按钮 %q", label)
			}
		}
		ttA.Key(0, ui.KeyTab)
		uploadActionsSettle(ttA)
		if !ttA.Focused(dl.UploadClick) {
			t.Errorf("隐藏文件格首次 Tab 应聚焦「+」上传格 %q", dl.UploadClick)
		}
		ttA.ClickAt(ui.Point{X: 4, Y: 250})
		ttA.Frame()
		if calls != 0 || len(filesA.Peek()) != 1 {
			t.Errorf("隐藏文件格不应回调/移除：calls=%d files=%v", calls, filesA.Peek())
		}
	})
}
