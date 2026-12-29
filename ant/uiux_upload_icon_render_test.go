package ant_test

import (
	"fmt"
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func uploadIconRenderTestBox(label string, w, h float32, hexColor string) ui.Element {
	return ui.Box().Style(s.Width(w), s.Height(h), s.Background(s.Hex(hexColor))).Label(label)
}

func uploadIconRenderState(f ant.UploadFile) string {
	switch f.Status {
	case ant.UploadUploading:
		return fmt.Sprintf("uploading:%d", f.Percent)
	case ant.UploadError:
		return "error:" + f.Error
	default:
		return "done"
	}
}

func uploadIconRenderNear(a, b float32) bool {
	return math.Abs(float64(a-b)) <= 1.0
}

// TestUploadIconRenderDefaultNilZeroHash：不传 / 显式 nil / fn 返回零值时旧
// 图标默认路径零变化：文本列表与图片卡片三态整图 hash 与旧基线一致，nil 与
// 默认 diff 0；零值回落时每行/每卡片调用一次并 diff 0（默认颜色/尺寸/位置）。
func TestUploadIconRenderDefaultNilZeroHash(t *testing.T) {
	const (
		wantPlainListHash = "2c25cc94da698483fe96b1bbc4af81e0be90f7f8cf4e5f207fae9d57ec9a310b"
		wantPlainCardHash = "f3e4652585dede785c846671405bb10dee859ae173db55aaeff3067bdedda3fc"
	)
	seed := []ant.UploadFile{
		{Name: "done.pdf", Path: "/tmp/done.pdf"},
		{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40},
		{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"},
	}

	t.Run("list default nil zero hash equal", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc(seed, slices.Equal)
		base := uploadActionsTester(620, 420, baseFiles)
		defer base.Close()
		if got := uploadIconsHash(base.Image()); got != wantPlainListHash {
			t.Errorf("默认列表整图 hash=%s，want 旧基线 %s", got, wantPlainListHash)
		}
		nilFiles := ui.NewSignalFunc(seed, slices.Equal)
		nilTT := uploadActionsTester(620, 420, nilFiles, ant.UploadIconRender(nil))
		defer nilTT.Close()
		if d := uiuxDiff(base.Image(), nilTT.Image()); d != 0 {
			t.Errorf("UploadIconRender(nil) 与默认列表相差 %d 像素，want 0", d)
		}
		zeroCalls := 0
		zeroFiles := ui.NewSignalFunc(seed, slices.Equal)
		zeroTT := uploadActionsTester(620, 420, zeroFiles, ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
			zeroCalls++
			if pictureCard {
				t.Errorf("文本列表行 pictureCard 应为 false：%q", file.Name)
			}
			return ui.Element{}
		}))
		defer zeroTT.Close()
		if zeroCalls != len(seed) {
			t.Errorf("文本行零值回落图标调用次数=%d，want %d", zeroCalls, len(seed))
		}
		if d := uiuxDiff(base.Image(), zeroTT.Image()); d != 0 {
			t.Errorf("文本行零值图标回落与默认相差 %d 像素，want 0", d)
		}
	})

	t.Run("card default nil zero hash equal", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc(seed, slices.Equal)
		base := uploadActionsTester(420, 360, baseFiles, ant.UploadPictureCard())
		defer base.Close()
		if got := uploadIconsHash(base.Image()); got != wantPlainCardHash {
			t.Errorf("默认图片卡片整图 hash=%s，want 旧基线 %s", got, wantPlainCardHash)
		}
		nilFiles := ui.NewSignalFunc(seed, slices.Equal)
		nilTT := uploadActionsTester(420, 360, nilFiles, ant.UploadPictureCard(), ant.UploadIconRender(nil))
		defer nilTT.Close()
		if d := uiuxDiff(base.Image(), nilTT.Image()); d != 0 {
			t.Errorf("UploadIconRender(nil) 与默认图片卡片相差 %d 像素，want 0", d)
		}
		zeroCalls := 0
		zeroFiles := ui.NewSignalFunc(seed, slices.Equal)
		zeroTT := uploadActionsTester(420, 360, zeroFiles, ant.UploadPictureCard(),
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				zeroCalls++
				if !pictureCard {
					t.Errorf("图片卡片 pictureCard 应为 true：%q", file.Name)
				}
				return ui.Element{}
			}))
		defer zeroTT.Close()
		if zeroCalls != len(seed) {
			t.Errorf("卡片零值回落图标调用次数=%d，want %d", zeroCalls, len(seed))
		}
		if d := uiuxDiff(base.Image(), zeroTT.Image()); d != 0 {
			t.Errorf("卡片零值图标回落与默认相差 %d 像素，want 0", d)
		}
	})
}

// TestUploadIconRenderLastOptionNilAndInvalid：同一选项最后调用生效；fn 后传
// nil 禁用并恢复默认整图、nil 后传 fn 启用；fn 创建节点后又删除（返回无效
// Element）也回落默认 File，整图与默认一致。
func TestUploadIconRenderLastOptionNilAndInvalid(t *testing.T) {
	seed := ant.UploadFile{Name: "a.pdf", Path: "/tmp/a.pdf"}
	baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	base := uploadActionsTester(620, 260, baseFiles)
	defer base.Close()

	t.Run("last option wins", func(t *testing.T) {
		callsA, callsB := 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 260, files,
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				callsA++
				return uploadIconRenderTestBox("icon:A", 18, 18, "#ff00ff")
			}),
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				callsB++
				return uploadIconRenderTestBox("icon:B", 18, 18, "#00ff00")
			}))
		defer tt.Close()
		if callsA != 0 || callsB != 1 {
			t.Errorf("最后调用应生效且前者不调用：callsA=%d callsB=%d", callsA, callsB)
		}
		if _, ok := tt.Find("icon:A"); ok {
			t.Error("前一个 iconRender 的节点不应出现")
		}
		if _, ok := tt.Find("icon:B"); !ok {
			t.Error("最后一个 iconRender 的节点应显示")
		}
	})

	t.Run("fn then nil disables and nil then fn enables", func(t *testing.T) {
		calls := 0
		disabledFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		disabled := uploadActionsTester(620, 260, disabledFiles,
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				calls++
				return uploadIconRenderTestBox("icon:disabled", 18, 18, "#ff00ff")
			}),
			ant.UploadIconRender(nil))
		defer disabled.Close()
		if calls != 0 {
			t.Errorf("fn 后传 nil 不应调用 iconRender：calls=%d", calls)
		}
		if _, ok := disabled.Find("icon:disabled"); ok {
			t.Error("fn 后传 nil 不应渲染自定义图标")
		}
		if d := uiuxDiff(base.Image(), disabled.Image()); d != 0 {
			t.Errorf("fn 后传 nil 与默认相差 %d 像素，want 0", d)
		}
		enabledCalls := 0
		enabledFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		enabled := uploadActionsTester(620, 260, enabledFiles,
			ant.UploadIconRender(nil),
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				enabledCalls++
				return uploadIconRenderTestBox("icon:enabled", 18, 18, "#00ff00")
			}))
		defer enabled.Close()
		if enabledCalls != 1 {
			t.Errorf("nil 后传 fn 应调用一次：calls=%d", enabledCalls)
		}
		if _, ok := enabled.Find("icon:enabled"); !ok {
			t.Error("nil 后传 fn 应显示自定义图标")
		}
	})

	t.Run("invalid created then removed element falls back", func(t *testing.T) {
		calls := 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 260, files,
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				calls++
				box := uploadIconRenderTestBox("icon:removed", 18, 18, "#ff00ff")
				box.Remove()
				return box
			}))
		defer tt.Close()
		if calls != 1 {
			t.Errorf("无效图标调用次数=%d，want 1", calls)
		}
		if _, ok := tt.Find("icon:removed"); ok {
			t.Error("已移除的无效图标不应显示")
		}
		if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
			t.Errorf("无效 Element 回落默认与默认相差 %d 像素，want 0", d)
		}
	})
}

// TestUploadIconRenderListPerFileStates：文本列表行 Done / Uploading / Error
// 三态都调用 iconRender，pictureCard=false，传入当前文件（状态/Percent/Error
// 准确）；按文件返回不同图标，图标位于名称之前，不新增按钮/焦点停靠。
func TestUploadIconRenderListPerFileStates(t *testing.T) {
	seed := []ant.UploadFile{
		{Name: "done.pdf", Path: "/tmp/done.pdf"},
		{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40},
		{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"},
	}
	type call struct {
		file ant.UploadFile
		pic  bool
	}
	var calls []call
	perFile := map[string]int{}
	files := ui.NewSignalFunc(seed, slices.Equal)
	tt := uploadActionsTester(700, 420, files,
		ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
			perFile[file.Name]++
			calls = append(calls, call{file: file, pic: pictureCard})
			return uploadIconRenderTestBox("icon-list:"+file.Name, 18, 18, "#ff00ff")
		}),
		ant.UploadOnPreview(func(ant.UploadFile) {}),
		ant.UploadOnDownload(func(ant.UploadFile) {}),
		ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
	defer tt.Close()
	if len(calls) != len(seed) {
		t.Fatalf("文本行 iconRender 调用次数=%d，want %d", len(calls), len(seed))
	}
	for i, c := range calls {
		if c.pic {
			t.Errorf("第 %d 次文本行调用 pictureCard=true，want false", i)
		}
		if c.file != seed[i] {
			t.Errorf("第 %d 次调用 file=%+v，want %+v", i, c.file, seed[i])
		}
	}
	for _, f := range seed {
		if perFile[f.Name] != 1 {
			t.Errorf("%s 初始调用次数=%d，want 1", f.Name, perFile[f.Name])
		}
		icon, ok := tt.Find("icon-list:" + f.Name)
		name, ok2 := tt.Find(f.Name)
		if !ok || !ok2 {
			t.Fatalf("找不到 %s 的自定义图标或名称：icon=%v name=%v", f.Name, ok, ok2)
		}
		if icon.W != 18 || icon.H != 18 {
			t.Errorf("%s 自定义图标尺寸=%+v，want 18×18", f.Name, icon)
		}
		if icon.X+icon.W > name.X+0.6 {
			t.Errorf("%s 图标应在文件名之前：icon=%+v name=%+v", f.Name, icon, name)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "icon-list:"+f.Name); ok {
			t.Errorf("%s 自定义装饰图标不应成为按钮", f.Name)
		}
	}
}

// TestUploadIconRenderPictureCardPerFile：UploadPictureCard 卡片三态都调用
// iconRender 且 pictureCard=true，传入当前卡片文件；按文件返回不同图标并显示在
// 卡片内；装饰图标不成为按钮。
func TestUploadIconRenderPictureCardPerFile(t *testing.T) {
	seed := []ant.UploadFile{
		{Name: "done.png", Path: "/tmp/done.png"},
		{Name: "up.png", Path: "/tmp/up.png", Status: ant.UploadUploading, Percent: 40},
		{Name: "bad.png", Path: "/tmp/bad.png", Status: ant.UploadError, Error: "网络中断"},
	}
	type call struct {
		file ant.UploadFile
		pic  bool
	}
	var calls []call
	perFile := map[string]int{}
	files := ui.NewSignalFunc(seed, slices.Equal)
	tt := uploadActionsTester(620, 360, files, ant.UploadPictureCard(),
		ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
			perFile[file.Name]++
			calls = append(calls, call{file: file, pic: pictureCard})
			return uploadIconRenderTestBox("icon-card:"+file.Name, 24, 24, "#00ffff")
		}))
	defer tt.Close()
	if len(calls) != len(seed) {
		t.Fatalf("卡片 iconRender 调用次数=%d，want %d", len(calls), len(seed))
	}
	for i, c := range calls {
		if !c.pic {
			t.Errorf("第 %d 次卡片调用 pictureCard=false，want true", i)
		}
		if c.file != seed[i] {
			t.Errorf("第 %d 次卡片调用 file=%+v，want %+v", i, c.file, seed[i])
		}
		if perFile[seed[i].Name] != 1 {
			t.Errorf("%s 初始卡片调用次数=%d，want 1", seed[i].Name, perFile[seed[i].Name])
		}
		icon, ok := tt.Find("icon-card:" + seed[i].Name)
		if !ok {
			t.Fatalf("找不到卡片 %s 的自定义图标", seed[i].Name)
		}
		if icon.W != 24 || icon.H != 24 {
			t.Errorf("卡片 %s 自定义图标尺寸=%+v，want 24×24", seed[i].Name, icon)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "icon-card:"+seed[i].Name); ok {
			t.Errorf("卡片 %s 装饰图标不应成为按钮", seed[i].Name)
		}
	}
}

// TestUploadIconRenderDynamicCallsCurrentFile：Percent / Status / Error 变化使
// 行内容重建时，只重调变化行的 iconRender 并传入最新 store 文件（Percent、
// Status、Error 准确）；未变化行不重调；旧自定义图标被当前状态的新图标替换；
// 文本行与图片卡片都测。
func TestUploadIconRenderDynamicCallsCurrentFile(t *testing.T) {
	t.Run("list percent status error recollect current file", func(t *testing.T) {
		a := ant.UploadFile{Name: "a.pdf", Path: "/tmp/a.pdf"}
		b := ant.UploadFile{Name: "b.pdf", Path: "/tmp/b.pdf", Status: ant.UploadUploading, Percent: 30}
		perFile := map[string]int{}
		seen := map[string]ant.UploadFile{}
		files := ui.NewSignalFunc([]ant.UploadFile{a, b}, slices.Equal)
		tt := uploadActionsTester(700, 360, files,
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				perFile[file.Name]++
				seen[file.Name] = file
				return uploadIconRenderTestBox("icon:"+file.Name+":"+uploadIconRenderState(file), 18, 18, "#ff00ff")
			}),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}))
		defer tt.Close()
		if perFile["a.pdf"] != 1 || perFile["b.pdf"] != 1 {
			t.Fatalf("初始调用次数不符：%v", perFile)
		}
		if _, ok := tt.Find("icon:b.pdf:uploading:30"); !ok {
			t.Fatal("初始 uploading 自定义图标标签不符")
		}
		b70 := b
		b70.Percent = 70
		files.Set([]ant.UploadFile{a, b70})
		uploadActionsSettle(tt)
		if perFile["a.pdf"] != 1 || perFile["b.pdf"] != 2 {
			t.Errorf("只更新 b Percent 应只重调 b 图标：perFile=%v", perFile)
		}
		if seen["b.pdf"].Percent != 70 || seen["b.pdf"].Status != ant.UploadUploading || seen["a.pdf"] != a {
			t.Errorf("Percent 更新传参不是最新 file：seen=%+v", seen)
		}
		if _, ok := tt.Find("icon:b.pdf:uploading:70"); !ok {
			t.Error("Percent 更新后图标标签应反映 70")
		}
		if _, ok := tt.Find("icon:b.pdf:uploading:30"); ok {
			t.Error("旧 30 图标标签应被替换")
		}
		aErr := a
		aErr.Status = ant.UploadError
		aErr.Error = "boom"
		files.Set([]ant.UploadFile{aErr, b70})
		uploadActionsSettle(tt)
		if perFile["a.pdf"] != 2 || perFile["b.pdf"] != 2 {
			t.Errorf("只更新 a 状态应只重调 a 图标：perFile=%v", perFile)
		}
		if seen["a.pdf"].Status != ant.UploadError || seen["a.pdf"].Error != "boom" {
			t.Errorf("状态更新传参不是最新 Error：%+v", seen["a.pdf"])
		}
		if _, ok := tt.Find("icon:a.pdf:error:boom"); !ok {
			t.Error("Error 更新后图标标签应反映 error:boom")
		}
		bDone := b70
		bDone.Status = ant.UploadDone
		files.Set([]ant.UploadFile{aErr, bDone})
		uploadActionsSettle(tt)
		if perFile["b.pdf"] != 3 || seen["b.pdf"].Status != ant.UploadDone {
			t.Errorf("Status 更新应传最新 Done：calls=%d seen=%+v", perFile["b.pdf"], seen["b.pdf"])
		}
		if _, ok := tt.Find("icon:b.pdf:done"); !ok {
			t.Error("Done 更新后图标标签应为 done")
		}
	})

	t.Run("card percent error recollect", func(t *testing.T) {
		up := ant.UploadFile{Name: "up.png", Path: "/tmp/up.png", Status: ant.UploadUploading, Percent: 40}
		calls := 0
		var seen ant.UploadFile
		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		tt := uploadActionsTester(560, 360, files, ant.UploadPictureCard(),
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				calls++
				seen = file
				return uploadIconRenderTestBox("cicon:"+uploadIconRenderState(file), 22, 22, "#00ffff")
			}))
		defer tt.Close()
		if calls != 1 || seen != up {
			t.Fatalf("卡片初始调用/传参不符：calls=%d seen=%+v", calls, seen)
		}
		up70 := up
		up70.Percent = 70
		files.Set([]ant.UploadFile{up70})
		uploadActionsSettle(tt)
		if calls != 2 || seen.Percent != 70 || seen.Status != ant.UploadUploading {
			t.Errorf("卡片 Percent 更新应重调并传 70：calls=%d seen=%+v", calls, seen)
		}
		if _, ok := tt.Find("cicon:uploading:70"); !ok {
			t.Error("卡片 Percent 更新后图标应更新")
		}
		bad := up70
		bad.Status = ant.UploadError
		bad.Error = "boom"
		files.Set([]ant.UploadFile{bad})
		uploadActionsSettle(tt)
		if calls != 3 || seen.Status != ant.UploadError || seen.Error != "boom" {
			t.Errorf("卡片 Error 更新应重调并传 boom：calls=%d seen=%+v", calls, seen)
		}
		if _, ok := tt.Find("cicon:error:boom"); !ok {
			t.Error("卡片 Error 更新后图标应更新")
		}
	})
}

// TestUploadIconRenderEmptyHiddenNoCall：空列表不调用，首次添加后按实际文件
// 调用；UploadShowUploadList(false) 的文本列表 / 图片卡片都不调用 iconRender，
// 整图与旧隐藏画面像素一致，添加文件也不调用。
func TestUploadIconRenderEmptyHiddenNoCall(t *testing.T) {
	t.Run("empty then first add", func(t *testing.T) {
		calls := 0
		var seen ant.UploadFile
		files := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
		tt := uploadActionsTester(620, 280, files,
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				calls++
				seen = file
				return uploadIconRenderTestBox("icon:"+file.Name, 18, 18, "#ff00ff")
			}))
		defer tt.Close()
		if calls != 0 {
			t.Errorf("空列表不应调用 iconRender：calls=%d", calls)
		}
		seed := ant.UploadFile{Name: "first.pdf", Path: "/tmp/first.pdf"}
		files.Set([]ant.UploadFile{seed})
		uploadActionsSettle(tt)
		if calls != 1 || seen != seed {
			t.Errorf("首次添加应调用一次并传当前 file：calls=%d seen=%+v", calls, seen)
		}
		if _, ok := tt.Find("icon:first.pdf"); !ok {
			t.Error("首次添加后应显示自定义图标")
		}
	})

	t.Run("hidden text list", func(t *testing.T) {
		dl := ant.DefaultLocale()
		seed := ant.UploadFile{Name: "hidden.pdf", Path: "/tmp/hidden.pdf"}
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(620, 280, baseFiles, ant.UploadShowUploadList(false))
		defer base.Close()
		calls, picks, changes := 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 280, files,
			ant.UploadShowUploadList(false),
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				calls++
				return uploadIconRenderTestBox("icon-hidden:"+file.Name, 18, 18, "#ff00ff")
			}),
			ant.UploadOpenDialog(func() []string { picks++; return []string{"/tmp/new.pdf"} }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if calls != 0 {
			t.Errorf("隐藏文本列表不应调用 iconRender：calls=%d", calls)
		}
		if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
			t.Errorf("隐藏文本列表+iconRender 与旧隐藏画面相差 %d 像素，want 0", d)
		}
		uploadIconsHover(t, tt, dl.UploadHint)
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, dl.UploadHint))
		if picks != 1 || changes != 1 || len(files.Peek()) != 2 || calls != 0 {
			t.Errorf("隐藏列表添加后仍不应调用 iconRender：picks=%d changes=%d files=%v calls=%d",
				picks, changes, files.Peek(), calls)
		}
	})

	t.Run("hidden picture card", func(t *testing.T) {
		seed := ant.UploadFile{Name: "hidden.png", Path: "/tmp/hidden.png"}
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(460, 300, baseFiles, ant.UploadPictureCard(), ant.UploadShowUploadList(false))
		defer base.Close()
		calls := 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(460, 300, files, ant.UploadPictureCard(), ant.UploadShowUploadList(false),
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				calls++
				return uploadIconRenderTestBox("icon-hidden:"+file.Name, 22, 22, "#00ffff")
			}))
		defer tt.Close()
		if calls != 0 {
			t.Errorf("隐藏图片卡片列表不应调用 iconRender：calls=%d", calls)
		}
		if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
			t.Errorf("隐藏图片卡片+iconRender 与旧隐藏画面相差 %d 像素，want 0", d)
		}
		if len(files.Peek()) != 1 {
			t.Errorf("隐藏图片卡片列表后文件应保留：%v", files.Peek())
		}
	})
}

// TestUploadIconRenderDisabledStillCustom：UploadDisabled 时文件行 / 卡片仍
// 显示，iconRender 仍调用且自定义图标照常显示（只禁用上传入口与内建操作）；
// 内置预览 / 下载 / 移除按钮与回调仍不渲染、不触发。
func TestUploadIconRenderDisabledStillCustom(t *testing.T) {
	seed := ant.UploadFile{Name: "dis.pdf", Path: "/tmp/dis.pdf"}

	t.Run("disabled text list", func(t *testing.T) {
		calls, callbacks, changes := 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(700, 300, files, ant.UploadDisabled(),
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				calls++
				return uploadIconRenderTestBox("icon-disabled:"+file.Name, 18, 18, "#ff00ff")
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { callbacks++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { callbacks++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { callbacks++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if calls != 1 {
			t.Errorf("禁用列表仍应调用 iconRender：calls=%d，want 1", calls)
		}
		icon, ok := tt.Find("icon-disabled:" + seed.Name)
		if !ok || icon.W != 18 || icon.H != 18 {
			t.Errorf("禁用列表自定义图标应显示且尺寸 18×18：ok=%v rect=%+v", ok, icon)
		}
		for _, label := range []string{
			uploadGuardPreviewLabel(seed.Name), uploadGuardDownloadLabel(seed.Name), uploadGuardRemoveLabel(seed.Name),
		} {
			uploadIconsNoButton(t, tt, label)
		}
		if rect, ok := tt.Find(seed.Name); ok {
			tt.ClickAt(rect.Center())
			tt.Frame()
		}
		if callbacks != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("禁用列表点击不应触发内建回调：callbacks=%d changes=%d files=%v", callbacks, changes, files.Peek())
		}
	})

	t.Run("disabled picture card", func(t *testing.T) {
		pic := ant.UploadFile{Name: "dis.png", Path: "/tmp/dis.png"}
		calls, callbacks, changes := 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{pic}, slices.Equal)
		tt := uploadActionsTester(500, 300, files, ant.UploadPictureCard(), ant.UploadDisabled(),
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				calls++
				if !pictureCard {
					t.Errorf("禁用卡片 pictureCard 应为 true：%q", file.Name)
				}
				return uploadIconRenderTestBox("icon-disabled:"+file.Name, 22, 22, "#00ffff")
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { callbacks++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { callbacks++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { callbacks++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if calls != 1 {
			t.Errorf("禁用卡片仍应调用 iconRender：calls=%d，want 1", calls)
		}
		if icon, ok := tt.Find("icon-disabled:" + pic.Name); !ok || icon.W != 22 || icon.H != 22 {
			t.Errorf("禁用卡片自定义图标应显示且尺寸 22×22：ok=%v rect=%+v", ok, icon)
		}
		card := uploadIconsButton(t, tt, pic.Name)
		if !card.Disabled || card.Focusable {
			t.Errorf("禁用卡片本体应 Disabled 且不可聚焦：%+v", card)
		}
		for _, label := range []string{
			uploadGuardPreviewLabel(pic.Name), uploadGuardDownloadLabel(pic.Name), uploadGuardRemoveLabel(pic.Name),
		} {
			uploadIconsNoButton(t, tt, label)
		}
		uploadIconsClickButton(t, tt, card)
		if callbacks != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("禁用卡片点击不应触发回调：callbacks=%d changes=%d files=%v", callbacks, changes, files.Peek())
		}
	})
}

// TestUploadIconRenderZeroFallbackSingleStates：逐状态（Done/Uploading/Error）
// 零值返回时，文本行与图片卡片的默认图标颜色、尺寸、位置都与旧默认逐像素一致
// （每态各建独立 tester 对比，不依赖其他行）。
func TestUploadIconRenderZeroFallbackSingleStates(t *testing.T) {
	states := []ant.UploadFile{
		{Name: "a.pdf", Path: "/tmp/a.pdf"},
		{Name: "a.pdf", Path: "/tmp/a.pdf", Status: ant.UploadUploading, Percent: 40},
		{Name: "a.pdf", Path: "/tmp/a.pdf", Status: ant.UploadError, Error: "网络中断"},
	}

	t.Run("list three states", func(t *testing.T) {
		for _, seed := range states {
			baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
			base := uploadActionsTester(620, 280, baseFiles)
			calls := 0
			files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
			tt := uploadActionsTester(620, 280, files,
				ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
					calls++
					if pictureCard {
						t.Errorf("文本行 pictureCard 应为 false")
					}
					return ui.Element{}
				}))
			if calls != 1 {
				t.Errorf("状态 %v 零值回落调用次数=%d，want 1", seed.Status, calls)
			}
			if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
				t.Errorf("文本行状态 %v 零值回落与默认相差 %d 像素，want 0", seed.Status, d)
			}
			tt.Close()
			base.Close()
		}
	})

	t.Run("card three states", func(t *testing.T) {
		for _, seed := range states {
			pic := seed
			pic.Name = "a.png"
			pic.Path = "/tmp/a.png"
			baseFiles := ui.NewSignalFunc([]ant.UploadFile{pic}, slices.Equal)
			base := uploadActionsTester(460, 300, baseFiles, ant.UploadPictureCard())
			calls := 0
			files := ui.NewSignalFunc([]ant.UploadFile{pic}, slices.Equal)
			tt := uploadActionsTester(460, 300, files, ant.UploadPictureCard(),
				ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
					calls++
					if !pictureCard {
						t.Errorf("卡片 pictureCard 应为 true")
					}
					return ui.Element{}
				}))
			if calls != 1 {
				t.Errorf("卡片状态 %v 零值回落调用次数=%d，want 1", pic.Status, calls)
			}
			if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
				t.Errorf("卡片状态 %v 零值回落与默认相差 %d 像素，want 0", pic.Status, d)
			}
			tt.Close()
			base.Close()
		}
	})
}

// TestUploadIconRenderWithItemRenderExtra：icon 属 origin 内部图标槽，extra 在
// 名称后操作前，itemRender 包整行：几何顺序为包装标记 →（图标 → 名称 → extra
// → 预览/下载/移除），包装容器包住全部 origin 内容；点击/命中/Tab/焦点/旧回调
// 不回归；自定义装饰图标不拦截操作。
func TestUploadIconRenderWithItemRenderExtra(t *testing.T) {
	seed := ant.UploadFile{Name: "combo.pdf", Path: "/tmp/combo.pdf"}
	wrapperCalls, iconCalls, extraCalls := 0, 0, 0
	previews, downloads, removes, changes := 0, 0, 0, 0
	var wrapperEl ui.Element
	files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	tt := uploadActionsTester(760, 360, files,
		ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, fs []ant.UploadFile) ui.Element {
			wrapperCalls++
			w := uploadItemRenderListWrapper("wrap:" + file.Name)
			wrapperEl = w
			return w
		}),
		ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
			iconCalls++
			return uploadIconRenderTestBox("icon:combo", 18, 18, "#ff00ff")
		}),
		ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
			extraCalls++
			return ui.Text("extra:combo")
		}),
		ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
		ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
		ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
		ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
	defer tt.Close()
	if wrapperCalls != 1 || iconCalls != 1 || extraCalls != 1 {
		t.Fatalf("组合调用次数不符：wrapper=%d icon=%d extra=%d，want 1/1/1", wrapperCalls, iconCalls, extraCalls)
	}
	marker, ok := tt.Find("wrap:" + seed.Name)
	icon, ok2 := tt.Find("icon:combo")
	name, ok3 := tt.Find(seed.Name)
	extra, ok4 := tt.Find("extra:combo")
	if !ok || !ok2 || !ok3 || !ok4 {
		t.Fatalf("组合缺少标记：marker=%v icon=%v name=%v extra=%v", ok, ok2, ok3, ok4)
	}
	preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
	download := uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
	remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
	if marker.Y+marker.H > icon.Y+0.6 {
		t.Errorf("itemRender 包装标记应在 origin（含图标）之上：marker=%+v icon=%+v", marker, icon)
	}
	if icon.X+icon.W > name.X+0.6 || name.X+name.W > extra.X+0.6 || extra.X+extra.W > preview.Bounds.X+1.0 {
		t.Errorf("组合几何顺序应为 icon→name→extra→actions：icon=%+v name=%+v extra=%+v preview=%+v",
			icon, name, extra, preview.Bounds)
	}
	if gap := extra.X - (name.X + name.W); !uploadIconGapNear(gap, 4) {
		t.Errorf("itemRender 组合下 extra 仍应紧接名称后 4 DIP（t.Space(1)）：gap=%.2f name=%+v extra=%+v",
			gap, name, extra)
	}
	if !(preview.Bounds.X < download.Bounds.X && download.Bounds.X < remove.Bounds.X) {
		t.Errorf("操作按钮顺序异常：preview=%+v download=%+v remove=%+v", preview.Bounds, download.Bounds, remove.Bounds)
	}
	wb := wrapperEl.Bounds()
	for _, r := range []ui.Rect{icon, name, extra, preview.Bounds, remove.Bounds} {
		if r.X < wb.X-0.6 || r.Y < wb.Y-0.6 || r.X+r.W > wb.X+wb.W+0.6 || r.Y+r.H > wb.Y+wb.H+0.6 {
			t.Errorf("包装容器 bounds=%+v 应包含组合节点 %+v", wb, r)
		}
	}
	// 点击装饰图标只命中自身（无动作）：不触发预览/下载/移除/OnChange。
	tt.ClickAt(icon.Center())
	tt.Frame()
	if previews != 0 || downloads != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
		t.Errorf("点击装饰图标不应触发任何动作：previews=%d downloads=%d removes=%d changes=%d files=%v",
			previews, downloads, removes, changes, files.Peek())
	}
	if err := tt.Focus(uploadGuardPreviewLabel(seed.Name)); err != nil {
		t.Fatalf("聚焦预览失败: %v", err)
	}
	uploadActionsSettle(tt)
	if !tt.Focused(uploadGuardPreviewLabel(seed.Name)) {
		t.Fatal("预览按钮聚焦失败")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(uploadGuardDownloadLabel(seed.Name)) {
		t.Errorf("Tab 应从预览到下载，focused=%v", uploadIconsFocusedNames(tt))
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(uploadGuardRemoveLabel(seed.Name)) {
		t.Errorf("Tab 应从下载到移除，focused=%v", uploadIconsFocusedNames(tt))
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if previews != 1 || downloads != 1 || removes != 1 || changes != 1 || len(files.Peek()) != 0 {
		t.Errorf("组合键盘操作异常：previews=%d downloads=%d removes=%d changes=%d files=%v",
			previews, downloads, removes, changes, files.Peek())
	}
	if wrapperCalls != 1 || iconCalls != 1 || extraCalls != 1 {
		t.Errorf("操作后不应重调 icon/extra/itemRender：wrapper=%d icon=%d extra=%d", wrapperCalls, iconCalls, extraCalls)
	}
}

// TestUploadIconRenderItemRenderIdentityOnUpdates：Percent / Error 更新时 icon
// 与 extra 重调、图标/extra 节点重建，但 itemRender 不重调、wrapper 与 origin
// 节点 ID 保持、包装标记保留（外层身份不因 iconRender 重建而重建）。
func TestUploadIconRenderItemRenderIdentityOnUpdates(t *testing.T) {
	up := ant.UploadFile{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40}
	wrapperCalls, iconCalls, extraCalls := 0, 0, 0
	var wrapperEl, originEl ui.Element
	files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
	tt := uploadActionsTester(720, 360, files,
		ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, fs []ant.UploadFile) ui.Element {
			wrapperCalls++
			originEl = origin
			w := uploadItemRenderListWrapper("wrap:" + file.Name)
			wrapperEl = w
			return w
		}),
		ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
			extraCalls++
			return ui.Text(fmt.Sprintf("extra:%d", file.Percent))
		}),
		ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
			iconCalls++
			return uploadIconRenderTestBox(fmt.Sprintf("icon:%d:%s", file.Percent, uploadIconRenderState(file)), 18, 18, "#ff00ff")
		}))
	defer tt.Close()
	if wrapperCalls != 1 || iconCalls != 1 || extraCalls != 1 {
		t.Fatalf("初始组合调用次数不符：wrapper=%d icon=%d extra=%d", wrapperCalls, iconCalls, extraCalls)
	}
	wrapperID, originID := wrapperEl.ID(), originEl.ID()
	up70 := up
	up70.Percent = 70
	files.Set([]ant.UploadFile{up70})
	uploadActionsSettle(tt)
	if iconCalls != 2 || extraCalls != 2 || wrapperCalls != 1 {
		t.Errorf("Percent 更新应重调 icon/extra 但不重调 itemRender：wrapper=%d icon=%d extra=%d", wrapperCalls, iconCalls, extraCalls)
	}
	if wrapperEl.ID() != wrapperID || originEl.ID() != originID || !wrapperEl.Valid() || !originEl.Valid() {
		t.Errorf("Percent 更新不应重建 wrapper/origin：wrapperID=%d/%d originID=%d/%d valid=%v/%v",
			wrapperEl.ID(), wrapperID, originEl.ID(), originID, wrapperEl.Valid(), originEl.Valid())
	}
	if _, ok := tt.Find("icon:70:uploading:70"); !ok {
		t.Error("Percent 更新后自定义图标应反映 70")
	}
	if !tt.HasExactText("extra:70") || !tt.HasExactText("wrap:"+up.Name) {
		t.Error("Percent 更新后 extra 或包装标记应更新/保留")
	}
	bad := up70
	bad.Status = ant.UploadError
	bad.Error = "boom"
	files.Set([]ant.UploadFile{bad})
	uploadActionsSettle(tt)
	if iconCalls != 3 || extraCalls != 3 || wrapperCalls != 1 {
		t.Errorf("Error 更新应重调 icon/extra 但不重调 itemRender：wrapper=%d icon=%d extra=%d", wrapperCalls, iconCalls, extraCalls)
	}
	if wrapperEl.ID() != wrapperID || originEl.ID() != originID || !wrapperEl.Valid() || !originEl.Valid() {
		t.Errorf("Error 更新不应重建 wrapper/origin：wrapperID=%d/%d originID=%d/%d valid=%v/%v",
			wrapperEl.ID(), wrapperID, originEl.ID(), originID, wrapperEl.Valid(), originEl.Valid())
	}
	if _, ok := tt.Find("icon:70:error:boom"); !ok {
		t.Error("Error 更新后自定义图标应反映 error:boom")
	}
	if !tt.HasExactText("wrap:" + up.Name) {
		t.Error("Error 更新后包装标记应保留")
	}
}

// TestUploadIconRenderNoNewFocusOrSemantics：不含 Label/交互的装饰自定义图标
// 不新增按钮、读屏名称或焦点停靠点；列表原有 Tab 顺序（预览→下载→移除）与
// 操作语义不变；图标区域点击不会触发任何内建动作。
func TestUploadIconRenderNoNewFocusOrSemantics(t *testing.T) {
	seed := ant.UploadFile{Name: "dec.pdf", Path: "/tmp/dec.pdf"}
	previews, downloads, removes, changes := 0, 0, 0, 0
	files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	tt := uploadActionsTester(700, 300, files,
		ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
			// 纯装饰：无 Label、无按钮/焦点语义；尺寸由调用方自定。
			return ui.Box().Style(s.Width(18), s.Height(18), s.Background(s.Hex("#ff00ff")))
		}),
		ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
		ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
		ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
		ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
	defer tt.Close()
	roleNames := map[string]bool{}
	roleCount := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton {
			roleCount++
			roleNames[a.Name] = true
		}
	}
	wantRoles := []string{
		ant.DefaultLocale().UploadHint,
		uploadGuardPreviewLabel(seed.Name),
		uploadGuardDownloadLabel(seed.Name),
		uploadGuardRemoveLabel(seed.Name),
	}
	for _, name := range wantRoles {
		if !roleNames[name] {
			t.Errorf("缺少原按钮 %q；roleButtons=%v", name, roleNames)
		}
	}
	if roleCount != len(wantRoles) {
		t.Errorf("装饰自定义图标不应新增按钮：roleButton 数量=%d，want %d（%v）", roleCount, len(wantRoles), roleNames)
	}
	if err := tt.Focus(uploadGuardPreviewLabel(seed.Name)); err != nil {
		t.Fatalf("聚焦预览失败: %v", err)
	}
	uploadActionsSettle(tt)
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(uploadGuardDownloadLabel(seed.Name)) {
		t.Errorf("Tab 应直接从预览到下载（装饰图标无焦点停靠），focused=%v", uploadIconsFocusedNames(tt))
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(uploadGuardRemoveLabel(seed.Name)) {
		t.Errorf("Tab 应直接从下载到移除，focused=%v", uploadIconsFocusedNames(tt))
	}
	nameRect, _ := tt.Find(seed.Name)
	// 装饰图标位于 padding 左缘与名称之间；用名称左侧 26..8 的 18×18 区域点击。
	iconRect := ui.Rect{X: nameRect.X - 26, Y: nameRect.Y, W: 18, H: nameRect.H}
	tt.ClickAt(iconRect.Center())
	tt.Frame()
	if previews != 0 || downloads != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
		t.Errorf("点击装饰图标不应触发内建动作：previews=%d downloads=%d removes=%d changes=%d files=%v",
			previews, downloads, removes, changes, files.Peek())
	}
}

// TestUploadIconRenderCardActionsAndFocus：图片卡片自定义图标不影响卡片本体
// 点击预览、操作行预览/下载/移除按钮、Round 10 聚焦显形与 Tab 顺序。
func TestUploadIconRenderCardActionsAndFocus(t *testing.T) {
	seed := ant.UploadFile{Name: "card.png", Path: "/tmp/card.png"}
	dl := ant.DefaultLocale()
	iconCalls, previews, downloads, removes, changes := 0, 0, 0, 0, 0
	files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	tt := uploadActionsTester(560, 360, files, ant.UploadPictureCard(),
		ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
			iconCalls++
			return uploadIconRenderTestBox("icon-card:custom", 22, 22, "#00ffff")
		}),
		ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
		ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
		ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
		ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
	defer tt.Close()
	if iconCalls != 1 {
		t.Fatalf("卡片图标调用次数=%d，want 1", iconCalls)
	}
	icon, ok := tt.Find("icon-card:custom")
	if !ok || icon.W != 22 || icon.H != 22 {
		t.Fatalf("卡片自定义图标未显示或尺寸不符：ok=%v rect=%+v", ok, icon)
	}
	previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
	if hidden := uploadMinRGBSum(tt.Image(), previewInfo.Bounds); hidden < 740 {
		t.Errorf("卡片操作行初始应透明：minSum=%d", hidden)
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(seed.Name) {
		t.Fatalf("首次 Tab 应聚焦卡片本体，focused=%v", uploadIconsFocusedNames(tt))
	}
	if got := uploadMinRGBSum(tt.Image(), previewInfo.Bounds); got >= 700 {
		t.Errorf("卡片本体聚焦后操作行未显现：minSum=%d", got)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if previews != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
		t.Errorf("卡片本体 Enter 应预览：previews=%d removes=%d changes=%d files=%v", previews, removes, changes, files.Peek())
	}
	if err := tt.Focus(seed.Name); err != nil {
		t.Fatalf("重新聚焦卡片本体失败: %v", err)
	}
	uploadActionsSettle(tt)
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(uploadGuardPreviewLabel(seed.Name)) {
		t.Errorf("Tab 应从卡片本体到预览，focused=%v", uploadIconsFocusedNames(tt))
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(uploadGuardDownloadLabel(seed.Name)) {
		t.Errorf("Tab 应从预览到下载，focused=%v", uploadIconsFocusedNames(tt))
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(uploadGuardRemoveLabel(seed.Name)) {
		t.Errorf("Tab 应从下载到移除，focused=%v", uploadIconsFocusedNames(tt))
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(dl.UploadClick) {
		t.Errorf("Tab 应从移除到上传格 %q，focused=%v", dl.UploadClick, uploadIconsFocusedNames(tt))
	}
	uploadIconsHover(t, tt, seed.Name)
	uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name)))
	if downloads != 1 || previews != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 || iconCalls != 1 {
		t.Errorf("卡片自定义图标下下载异常：previews=%d downloads=%d removes=%d changes=%d files=%v iconCalls=%d",
			previews, downloads, removes, changes, files.Peek(), iconCalls)
	}
	uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name)))
	if removes != 1 || changes != 1 || len(files.Peek()) != 0 {
		t.Errorf("卡片自定义图标下移除异常：removes=%d changes=%d files=%v", removes, changes, files.Peek())
	}
}

// TestUploadIconRenderLongNameRTLCompact：长文件名 + extra + 自定义图标时
// 图标/名称/extra/操作区不重叠且都在窗口内；紧凑档顺序保持；RTL 物理镜像
// （操作区在左、extra、名称、自定义图标在最右）不重叠。
func TestUploadIconRenderLongNameRTLCompact(t *testing.T) {
	build := func(theme ant.ThemeOption, dir ui.Direction, width float32, seed ant.UploadFile) *ui.Tester {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := ui.NewTester(func() {
			if theme == nil {
				ant.Apply(ant.Light())
			} else {
				ant.Apply(ant.Light(theme))
			}
			ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Direction(dir).Children(func() {
				ant.Upload(files,
					ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
						return uploadIconRenderTestBox("icon:dir", 18, 18, "#ff00ff")
					}),
					ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
						return ui.Text("extra:tag")
					}),
					ant.UploadOnPreview(func(ant.UploadFile) {}),
					ant.UploadOnDownload(func(ant.UploadFile) {}),
					ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
			})
		}, width, 320)
		tt.SetLocale("zh-Hans")
		uploadActionsSettle(tt)
		return tt
	}
	shortSeed := ant.UploadFile{Name: "dir.pdf", Path: "/tmp/dir.pdf"}

	t.Run("long name keeps icon name extra actions inside window", func(t *testing.T) {
		longSeed := ant.UploadFile{Name: uploadIconRenderLongName, Path: "/tmp/long.pdf"}
		tt := build(nil, ui.LeftToRight, 700, longSeed)
		defer tt.Close()
		icon, _ := tt.Find("icon:dir")
		name, _ := tt.Find(longSeed.Name)
		extra, ok := tt.Find("extra:tag")
		if !ok {
			t.Fatal("长文件名下找不到 extra")
		}
		preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel(longSeed.Name))
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(longSeed.Name))
		// 长名必须被 SingleLine 省略变窄，extra 紧接其后且保持完整，操作区靠右。
		if name.W >= 600 {
			t.Errorf("长文件名应省略变窄（W=%.2f < 600）：name=%+v", name.W, name)
		}
		if gap := extra.X - (name.X + name.W); !uploadIconGapNear(gap, 4) {
			t.Errorf("长文件名 + 图标下 extra 应紧接名称后 4 DIP：gap=%.2f name=%+v extra=%+v", gap, name, extra)
		}
		if icon.X+icon.W > name.X+0.6 || name.X+name.W > extra.X+0.6 || extra.X+extra.W > preview.Bounds.X+0.6 ||
			preview.Bounds.X >= remove.Bounds.X || remove.Bounds.X+remove.Bounds.W > 700 {
			t.Errorf("长文件名下图标/名称/extra/操作区重叠或溢出：icon=%+v name=%+v extra=%+v preview=%+v remove=%+v",
				icon, name, extra, preview.Bounds, remove.Bounds)
		}
	})

	t.Run("compact density order", func(t *testing.T) {
		tt := build(ant.WithDensity(ant.Compact), ui.LeftToRight, 700, shortSeed)
		defer tt.Close()
		icon, _ := tt.Find("icon:dir")
		name, _ := tt.Find(shortSeed.Name)
		extra, ok := tt.Find("extra:tag")
		if !ok {
			t.Fatal("紧凑档找不到 extra")
		}
		preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel(shortSeed.Name))
		download := uploadIconsButton(t, tt, uploadGuardDownloadLabel(shortSeed.Name))
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(shortSeed.Name))
		if gap := extra.X - (name.X + name.W); !uploadIconGapNear(gap, 3) {
			t.Errorf("紧凑档 + 图标下 extra 应紧接名称后 3 DIP：gap=%.2f name=%+v extra=%+v", gap, name, extra)
		}
		if icon.X+icon.W > name.X+0.6 || name.X+name.W > extra.X+0.6 || extra.X+extra.W > preview.Bounds.X+0.6 ||
			!(preview.Bounds.X < download.Bounds.X && download.Bounds.X < remove.Bounds.X) {
			t.Errorf("紧凑档顺序不符：icon=%+v name=%+v extra=%+v preview=%+v download=%+v remove=%+v",
				icon, name, extra, preview.Bounds, download.Bounds, remove.Bounds)
		}
	})

	t.Run("rtl mirrors order", func(t *testing.T) {
		tt := build(nil, ui.RightToLeft, 760, shortSeed)
		defer tt.Close()
		icon, ok := tt.Find("icon:dir")
		name, _ := tt.Find(shortSeed.Name)
		extra, ok2 := tt.Find("extra:tag")
		if !ok || !ok2 {
			t.Fatalf("RTL 找不到自定义图标或 extra：icon=%v extra=%v", ok, ok2)
		}
		preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel(shortSeed.Name))
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(shortSeed.Name))
		if gap := name.X - (extra.X + extra.W); !uploadIconGapNear(gap, 4) {
			t.Errorf("RTL + 图标下 extra 应在名称左 4 DIP：gap=%.2f name=%+v extra=%+v", gap, name, extra)
		}
		// RTL 物理左→右：操作区（移除、预览）→ extra → 名称 → 自定义图标。
		if !(remove.Bounds.X+remove.Bounds.W <= preview.Bounds.X+1.0 &&
			preview.Bounds.X+preview.Bounds.W <= extra.X+1.0 &&
			extra.X+extra.W <= name.X+0.6 &&
			name.X+name.W <= icon.X+0.6) {
			t.Errorf("RTL 物理顺序异常：remove=%+v preview=%+v extra=%+v name=%+v icon=%+v",
				remove.Bounds, preview.Bounds, extra, name, icon)
		}
		if !uploadIconRenderNear(icon.Y+icon.H/2, name.Y+name.H/2) && !uploadIconRenderNear(name.Y, extra.Y) {
			t.Errorf("RTL 行内位置异常：icon=%+v name=%+v extra=%+v", icon, name, extra)
		}
	})
}

// TestUploadIconRenderCustomSizeColorAndNoDefaultTint：有效自定义返回节点按
// 调用方设定的尺寸/颜色呈现（不套默认 Accent/Danger/Muted），三态可各自不同；
// 文本行与图片卡片的几何尺寸等于调用方设定，像素为自定义颜色。
func TestUploadIconRenderCustomSizeColorAndNoDefaultTint(t *testing.T) {
	t.Run("list three states custom sizes colors", func(t *testing.T) {
		seed := []ant.UploadFile{
			{Name: "done.pdf", Path: "/tmp/done.pdf"},
			{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40},
			{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"},
		}
		type want struct {
			size float32
			hex  uint32
			col  string
		}
		wants := map[string]want{
			"done.pdf": {size: 16, hex: 0xff00ff, col: "#ff00ff"},
			"up.pdf":   {size: 20, hex: 0x00ff00, col: "#00ff00"},
			"bad.pdf":  {size: 24, hex: 0x00ffff, col: "#00ffff"},
		}
		files := ui.NewSignalFunc(seed, slices.Equal)
		tt := uploadActionsTester(700, 420, files,
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				w := wants[file.Name]
				return uploadIconRenderTestBox("icon-color:"+file.Name, w.size, w.size, w.col)
			}))
		defer tt.Close()
		for _, f := range seed {
			w := wants[f.Name]
			rect, ok := tt.Find("icon-color:" + f.Name)
			if !ok {
				t.Fatalf("找不到 %s 自定义图标", f.Name)
			}
			if rect.W != w.size || rect.H != w.size {
				t.Errorf("%s 自定义图标尺寸=%+v，want %.0f×%.0f", f.Name, rect, w.size, w.size)
			}
			if got := uiuxPx(tt.Image(), rect.X+rect.W/2, rect.Y+rect.H/2); got != w.hex {
				t.Errorf("%s 自定义图标中心色=%06x，want %06x（不应被默认状态色覆盖）", f.Name, got, w.hex)
			}
		}
	})

	t.Run("card custom size color", func(t *testing.T) {
		seed := ant.UploadFile{Name: "card.png", Path: "/tmp/card.png"}
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(560, 360, files, ant.UploadPictureCard(),
			ant.UploadIconRender(func(file ant.UploadFile, pictureCard bool) ui.Element {
				return uploadIconRenderTestBox("icon-color:card", 26, 22, "#ff8800")
			}))
		defer tt.Close()
		rect, ok := tt.Find("icon-color:card")
		if !ok {
			t.Fatal("找不到卡片自定义图标")
		}
		if rect.W != 26 || rect.H != 22 {
			t.Errorf("卡片自定义图标尺寸=%+v，want 26×22", rect)
		}
		if got := uiuxPx(tt.Image(), rect.X+rect.W/2, rect.Y+rect.H/2); got != 0xff8800 {
			t.Errorf("卡片自定义图标中心色=%06x，want ff8800", got)
		}
	})
}

const uploadIconRenderLongName = "very-long-upload-filename-very-long-upload-filename-very-long-upload-filename-very-long-upload-filename-very-long-upload-filename-very-long-upload-filename.pdf"

func uploadIconGapNear(got, want float32) bool {
	return math.Abs(float64(got-want)) <= 0.6
}

// TestUploadListExtraFollowsFilenameGeometry 锁定 R16-03 P3 修复（对齐上游
// ListItem.js：extra 紧接 file.name，而不是被 Grow 的文件名推至操作区前）：
// Done / Uploading / Error 三态下，文件名 + extra 属于同一名称行；
//   - 短文件名：extra.X - name.Right == t.Space(1)（标准档 4 DIP、紧凑档 3 DIP），
//     extra 紧邻名称而非在行尾；名称行整体 Grow/Fill 仍让操作区靠右（移除 / 预览
//     X 与无 extra 旧行完全一致）；
//   - 长文件名：名称宽度显著小于自然宽度（SingleLine 单行省略），extra 保持与宽
//     窗口自然宽度一致（NoShrink 完整可见），不重叠操作区，操作区仍靠右；
//   - 紧凑档同样 3 DIP 间距且长名省略、extra 完整；RTL 物理镜像（操作区在左、
//     extra 在名称左、名称在右）下物理间距仍 t.Space(1) 且操作区保持原位；
//   - 多行列表逐行遵循同一规则，不因某行长短影响其他行或操作区对齐；
//   - UploadItemRender 组合下（见 TestUploadIconRenderWithItemRenderExtra 的精确
//     间距断言）extra 仍在 origin 内部紧邻名称、wrapper 在外。
func TestUploadListExtraFollowsFilenameGeometry(t *testing.T) {
	seedOf := func(name string, status ant.UploadStatus) []ant.UploadFile {
		f := ant.UploadFile{Name: name, Path: "/tmp/" + name, Status: status}
		if status == ant.UploadUploading {
			f.Percent = 40
		}
		if status == ant.UploadError {
			f.Error = "网络中断"
		}
		return []ant.UploadFile{f}
	}
	build := func(w float32, files *ui.Signal[[]ant.UploadFile], theme ant.ThemeOption, dir ui.Direction, extraFn func(ant.UploadFile) ui.Element) *ui.Tester {
		tt := ui.NewTester(func() {
			if theme == nil {
				ant.Apply(ant.Light())
			} else {
				ant.Apply(ant.Light(theme))
			}
			ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Direction(dir).Children(func() {
				opts := []ant.UploadOption{
					ant.UploadOnPreview(func(ant.UploadFile) {}),
					ant.UploadOnDownload(func(ant.UploadFile) {}),
					ant.UploadOnRemove(func(ant.UploadFile) bool { return true }),
				}
				if extraFn != nil {
					opts = append(opts, ant.UploadListExtra(extraFn))
				}
				ant.Upload(files, opts...)
			})
		}, w, 300)
		tt.SetLocale("zh-Hans")
		uploadActionsSettle(tt)
		return tt
	}
	tagExtra := func(ant.UploadFile) ui.Element { return ui.Text("extra:tag") }
	statuses := []ant.UploadStatus{ant.UploadDone, ant.UploadUploading, ant.UploadError}

	t.Run("short name extra sits t.Space(1) after filename in all states", func(t *testing.T) {
		const shortName = "short.pdf"
		for _, status := range statuses {
			files := ui.NewSignalFunc(seedOf(shortName, status), slices.Equal)
			tt := build(700, files, nil, ui.LeftToRight, tagExtra)
			name, okName := tt.Find(shortName)
			extra, okExtra := tt.Find("extra:tag")
			if !okName || !okExtra {
				t.Fatalf("status=%v 找不到 name/extra：%v/%v", status, okName, okExtra)
			}
			remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(shortName))
			firstActionX := remove.Bounds.X
			var preview ui.Rect
			if status != ant.UploadUploading {
				preview = uploadIconsButton(t, tt, uploadGuardPreviewLabel(shortName)).Bounds
				firstActionX = preview.X
			}
			if !uploadIconRenderNear(name.Y, extra.Y) {
				t.Errorf("status=%v extra 应与文件名同一行：name=%+v extra=%+v", status, name, extra)
			}
			if gap := extra.X - (name.X + name.W); !uploadIconGapNear(gap, 4) {
				t.Errorf("status=%v 短文件名 extra 应在名称后 %v DIP（t.Space(1)），got %.2f：name=%+v extra=%+v",
					status, 4, gap, name, extra)
			}
			if extra.X+extra.W > firstActionX+0.6 {
				t.Errorf("status=%v extra 不应压到操作区：extra=%+v 首个操作 X=%.2f", status, extra, firstActionX)
			}
			// 短名时 extra 紧跟名称，离操作区仍有大段剩余空间（不是被推到行尾）。
			if firstActionX-(extra.X+extra.W) < 100 {
				t.Errorf("status=%v 短文件名 extra 被推到行尾/操作区前：extra=%+v 首个操作 X=%.2f", status, extra, firstActionX)
			}
			baseFiles := ui.NewSignalFunc(seedOf(shortName, status), slices.Equal)
			base := build(700, baseFiles, nil, ui.LeftToRight, nil)
			baseRemove := uploadIconsButton(t, base, uploadGuardRemoveLabel(shortName))
			if !uploadIconRenderNear(remove.Bounds.X, baseRemove.Bounds.X) ||
				!uploadIconRenderNear(remove.Bounds.X+remove.Bounds.W, baseRemove.Bounds.X+baseRemove.Bounds.W) {
				t.Errorf("status=%v 操作区应仍靠右且位置与无 extra 旧行一致：remove=%+v base=%+v",
					status, remove.Bounds, baseRemove.Bounds)
			}
			if status != ant.UploadUploading {
				basePreview := uploadIconsButton(t, base, uploadGuardPreviewLabel(shortName))
				if !uploadIconRenderNear(preview.X, basePreview.Bounds.X) {
					t.Errorf("status=%v 预览按钮仍应靠右且与旧行同 X：preview=%+v base=%+v",
						status, preview, basePreview.Bounds)
				}
			}
			tt.Close()
			base.Close()
		}
	})

	t.Run("long name truncates while extra keeps full width and actions stay right", func(t *testing.T) {
		const extraLabel = "extra:tag"
		for _, status := range statuses {
			wideFiles := ui.NewSignalFunc(seedOf(uploadIconRenderLongName, status), slices.Equal)
			wide := build(3000, wideFiles, nil, ui.LeftToRight, tagExtra)
			wideName, ok1 := wide.Find(uploadIconRenderLongName)
			wideExtra, ok2 := wide.Find(extraLabel)
			if !ok1 || !ok2 {
				t.Fatalf("status=%v 宽窗口找不到长名/extra：%v/%v", status, ok1, ok2)
			}
			wideNameW, wideExtraW := wideName.W, wideExtra.W
			wide.Close()

			files := ui.NewSignalFunc(seedOf(uploadIconRenderLongName, status), slices.Equal)
			tt := build(700, files, nil, ui.LeftToRight, tagExtra)
			name, okName := tt.Find(uploadIconRenderLongName)
			extra, okExtra := tt.Find(extraLabel)
			if !okName || !okExtra {
				t.Fatalf("status=%v 窄窗口找不到长名/extra：%v/%v", status, okName, okExtra)
			}
			remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(uploadIconRenderLongName))
			firstActionX := remove.Bounds.X
			var preview ui.Rect
			if status != ant.UploadUploading {
				preview = uploadIconsButton(t, tt, uploadGuardPreviewLabel(uploadIconRenderLongName)).Bounds
				firstActionX = preview.X
			}
			// 名称被压缩（SingleLine 单行省略），不能保持自然宽把 extra / 操作挤出。
			if name.W >= wideNameW-50 {
				t.Errorf("status=%v 长文件名应省略变窄：窄窗 W=%.2f，宽窗自然 W=%.2f，name=%+v",
					status, name.W, wideNameW, name)
			}
			// extra 必须完整：宽度与宽窗口自然宽度一致，不随名称收缩。
			if !uploadIconGapNear(extra.W, wideExtraW) {
				t.Errorf("status=%v 长文件名下 extra 应保持完整自然宽度：W=%.2f，want %.2f，extra=%+v",
					status, extra.W, wideExtraW, extra)
			}
			if gap := extra.X - (name.X + name.W); !uploadIconGapNear(gap, 4) {
				t.Errorf("status=%v 长文件名下 extra 仍应紧接名称后 4 DIP：gap=%.2f name=%+v extra=%+v",
					status, gap, name, extra)
			}
			if name.X+name.W > extra.X+0.6 || extra.X+extra.W > firstActionX+0.6 {
				t.Errorf("status=%v 长文件名下名称/extra/操作区重叠或溢出：name=%+v extra=%+v 首个操作 X=%.2f",
					status, name, extra, firstActionX)
			}
			// 操作区仍靠右，与无 extra 旧行相同 X（不因名称/extra 的宽度变化移动）。
			baseFiles := ui.NewSignalFunc(seedOf(uploadIconRenderLongName, status), slices.Equal)
			base := build(700, baseFiles, nil, ui.LeftToRight, nil)
			baseRemove := uploadIconsButton(t, base, uploadGuardRemoveLabel(uploadIconRenderLongName))
			if !uploadIconRenderNear(remove.Bounds.X, baseRemove.Bounds.X) ||
				remove.Bounds.X+remove.Bounds.W > 700 {
				t.Errorf("status=%v 长文件名下操作区应仍靠右且不溢出：remove=%+v base=%+v 窗口 700",
					status, remove.Bounds, baseRemove.Bounds)
			}
			if status != ant.UploadUploading {
				basePreview := uploadIconsButton(t, base, uploadGuardPreviewLabel(uploadIconRenderLongName))
				if !uploadIconRenderNear(preview.X, basePreview.Bounds.X) {
					t.Errorf("status=%v 长文件名下预览仍应靠右同 X：preview=%+v base=%+v",
						status, preview, basePreview.Bounds)
				}
			}
			tt.Close()
			base.Close()
		}
	})

	t.Run("compact density gap is 3 DIP and long name preserves extra", func(t *testing.T) {
		files := ui.NewSignalFunc(seedOf("short.pdf", ant.UploadDone), slices.Equal)
		tt := build(700, files, ant.WithDensity(ant.Compact), ui.LeftToRight, tagExtra)
		name, _ := tt.Find("short.pdf")
		extra, _ := tt.Find("extra:tag")
		preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel("short.pdf"))
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel("short.pdf"))
		if gap := extra.X - (name.X + name.W); !uploadIconGapNear(gap, 3) {
			t.Errorf("紧凑档短名 extra 应在名称后 3 DIP（t.Space(1)），got %.2f：name=%+v extra=%+v", gap, name, extra)
		}
		if extra.X+extra.W > preview.Bounds.X+0.6 || !(preview.Bounds.X < remove.Bounds.X) {
			t.Errorf("紧凑档顺序/位置不符：extra=%+v preview=%+v remove=%+v", extra, preview.Bounds, remove.Bounds)
		}
		tt.Close()

		wideFiles := ui.NewSignalFunc(seedOf(uploadIconRenderLongName, ant.UploadDone), slices.Equal)
		wide := build(3000, wideFiles, ant.WithDensity(ant.Compact), ui.LeftToRight, tagExtra)
		wideName, _ := wide.Find(uploadIconRenderLongName)
		wideExtra, _ := wide.Find("extra:tag")
		wideNameW, wideExtraW := wideName.W, wideExtra.W
		wide.Close()

		longFiles := ui.NewSignalFunc(seedOf(uploadIconRenderLongName, ant.UploadDone), slices.Equal)
		longTT := build(700, longFiles, ant.WithDensity(ant.Compact), ui.LeftToRight, tagExtra)
		longName, _ := longTT.Find(uploadIconRenderLongName)
		longExtra, _ := longTT.Find("extra:tag")
		longPreview := uploadIconsButton(t, longTT, uploadGuardPreviewLabel(uploadIconRenderLongName))
		if longName.W >= wideNameW-50 {
			t.Errorf("紧凑档长名应省略变窄：窄 W=%.2f，宽自然 W=%.2f", longName.W, wideNameW)
		}
		if !uploadIconGapNear(longExtra.W, wideExtraW) {
			t.Errorf("紧凑档长名 extra 应保持完整自然宽：W=%.2f，want %.2f", longExtra.W, wideExtraW)
		}
		if gap := longExtra.X - (longName.X + longName.W); !uploadIconGapNear(gap, 3) {
			t.Errorf("紧凑档长名 extra 应紧接名称后 3 DIP：gap=%.2f name=%+v extra=%+v", gap, longName, longExtra)
		}
		if longExtra.X+longExtra.W > longPreview.Bounds.X+0.6 {
			t.Errorf("紧凑档长名 extra 压到操作区：extra=%+v preview=%+v", longExtra, longPreview.Bounds)
		}
		longTT.Close()
	})

	t.Run("rtl mirrors name extra with same physical gap and keeps actions", func(t *testing.T) {
		// RTL 短名：物理左→右为 remove → preview → extra → name，名称左缘到
		// extra 右缘恰为 4 DIP；操作区与无 extra 旧行同 X。
		files := ui.NewSignalFunc(seedOf("short.pdf", ant.UploadDone), slices.Equal)
		tt := build(700, files, nil, ui.RightToLeft, tagExtra)
		name, _ := tt.Find("short.pdf")
		extra, _ := tt.Find("extra:tag")
		preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel("short.pdf"))
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel("short.pdf"))
		if gap := name.X - (extra.X + extra.W); !uploadIconGapNear(gap, 4) {
			t.Errorf("RTL 短名物理间距应 4 DIP（extra 在名称左）：gap=%.2f name=%+v extra=%+v", gap, name, extra)
		}
		if !(remove.Bounds.X+remove.Bounds.W <= preview.Bounds.X+0.6 &&
			preview.Bounds.X+preview.Bounds.W <= extra.X+0.6 &&
			extra.X+extra.W <= name.X+0.6) {
			t.Errorf("RTL 物理顺序应镜像（remove→preview→extra→name）：remove=%+v preview=%+v extra=%+v name=%+v",
				remove.Bounds, preview.Bounds, extra, name)
		}
		baseFiles := ui.NewSignalFunc(seedOf("short.pdf", ant.UploadDone), slices.Equal)
		base := build(700, baseFiles, nil, ui.RightToLeft, nil)
		baseRemove := uploadIconsButton(t, base, uploadGuardRemoveLabel("short.pdf"))
		if !uploadIconRenderNear(remove.Bounds.X, baseRemove.Bounds.X) {
			t.Errorf("RTL 操作区应仍在旧位（左对齐）：remove=%+v base=%+v", remove.Bounds, baseRemove.Bounds)
		}
		tt.Close()
		base.Close()

		// RTL 长名：名称靠右并被省略，extra 在名称左保持自然宽，操作区仍靠左。
		wideFiles := ui.NewSignalFunc(seedOf(uploadIconRenderLongName, ant.UploadDone), slices.Equal)
		wide := build(3000, wideFiles, nil, ui.RightToLeft, tagExtra)
		wideName, _ := wide.Find(uploadIconRenderLongName)
		wideExtra, _ := wide.Find("extra:tag")
		wideNameW, wideExtraW := wideName.W, wideExtra.W
		wide.Close()
		longFiles := ui.NewSignalFunc(seedOf(uploadIconRenderLongName, ant.UploadDone), slices.Equal)
		longTT := build(700, longFiles, nil, ui.RightToLeft, tagExtra)
		longName, _ := longTT.Find(uploadIconRenderLongName)
		longExtra, _ := longTT.Find("extra:tag")
		longPreview := uploadIconsButton(t, longTT, uploadGuardPreviewLabel(uploadIconRenderLongName))
		longRemove := uploadIconsButton(t, longTT, uploadGuardRemoveLabel(uploadIconRenderLongName))
		if longName.W >= wideNameW-50 {
			t.Errorf("RTL 长名应省略变窄：窄 W=%.2f，宽自然 W=%.2f", longName.W, wideNameW)
		}
		if !uploadIconGapNear(longExtra.W, wideExtraW) {
			t.Errorf("RTL 长名 extra 应保持自然宽：W=%.2f，want %.2f", longExtra.W, wideExtraW)
		}
		if gap := longName.X - (longExtra.X + longExtra.W); !uploadIconGapNear(gap, 4) {
			t.Errorf("RTL 长名 extra 应紧接名称左 4 DIP：gap=%.2f name=%+v extra=%+v", gap, longName, longExtra)
		}
		if !(longRemove.Bounds.X+longRemove.Bounds.W <= longPreview.Bounds.X+0.6 &&
			longPreview.Bounds.X+longPreview.Bounds.W <= longExtra.X+0.6 &&
			longExtra.X+longExtra.W <= longName.X+0.6) {
			t.Errorf("RTL 长名物理顺序异常：remove=%+v preview=%+v extra=%+v name=%+v",
				longRemove.Bounds, longPreview.Bounds, longExtra, longName)
		}
		longTT.Close()
	})

	t.Run("multiple rows keep each extra adjacent and actions aligned", func(t *testing.T) {
		const (
			shortA = "short-a.pdf"
			shortB = "short-b.pdf"
		)
		seed := []ant.UploadFile{
			{Name: shortA, Path: "/tmp/" + shortA},
			{Name: uploadIconRenderLongName, Path: "/tmp/long.pdf"},
			{Name: shortB, Path: "/tmp/" + shortB},
		}
		labels := map[string]string{
			shortA:                   "extra:a",
			uploadIconRenderLongName: "extra:long",
			shortB:                   "extra:b",
		}
		multiExtra := func(file ant.UploadFile) ui.Element {
			return ui.Text(labels[file.Name])
		}
		wideFiles := ui.NewSignalFunc(seed, slices.Equal)
		wide := build(3000, wideFiles, nil, ui.LeftToRight, multiExtra)
		wideRects := map[string]ui.Rect{}
		for _, f := range seed {
			r, _ := wide.Find(labels[f.Name])
			wideRects[f.Name] = r
		}
		wideLongName, _ := wide.Find(uploadIconRenderLongName)
		wide.Close()

		baseFiles := ui.NewSignalFunc(seed, slices.Equal)
		base := build(700, baseFiles, nil, ui.LeftToRight, nil)
		baseRemoves := map[string]ui.Rect{}
		for _, f := range seed {
			baseRemoves[f.Name] = uploadIconsButton(t, base, uploadGuardRemoveLabel(f.Name)).Bounds
		}
		base.Close()

		files := ui.NewSignalFunc(seed, slices.Equal)
		tt := build(700, files, nil, ui.LeftToRight, multiExtra)
		defer tt.Close()
		lastY := float32(-1)
		for _, f := range seed {
			name, okName := tt.Find(f.Name)
			extra, okExtra := tt.Find(labels[f.Name])
			if !okName || !okExtra {
				t.Fatalf("多行 %q 找不到 name/extra：%v/%v", f.Name, okName, okExtra)
			}
			if gap := extra.X - (name.X + name.W); !uploadIconGapNear(gap, 4) {
				t.Errorf("多行 %q extra 应紧接名称后 4 DIP：gap=%.2f name=%+v extra=%+v", f.Name, gap, name, extra)
			}
			preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel(f.Name))
			remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(f.Name))
			if extra.X+extra.W > preview.Bounds.X+0.6 {
				t.Errorf("多行 %q extra 压到预览按钮：extra=%+v preview=%+v", f.Name, extra, preview.Bounds)
			}
			if !uploadIconRenderNear(remove.Bounds.X, baseRemoves[f.Name].X) {
				t.Errorf("多行 %q 操作区应保持旧对齐：remove=%+v base=%+v", f.Name, remove.Bounds, baseRemoves[f.Name])
			}
			if !uploadIconGapNear(extra.W, wideRects[f.Name].W) {
				t.Errorf("多行 %q extra 应保持自然完整宽度：W=%.2f，宽窗自然 W=%.2f",
					f.Name, extra.W, wideRects[f.Name].W)
			}
			if f.Name == uploadIconRenderLongName && name.W >= wideLongName.W-50 {
				t.Errorf("多行长名应省略变窄：窄 W=%.2f，宽自然 W=%.2f", name.W, wideLongName.W)
			}
			if name.Y <= lastY {
				t.Errorf("多行应自上而下排列：%q Y=%.2f 不大于前一行 Y=%.2f", f.Name, name.Y, lastY)
			}
			lastY = name.Y
		}
	})

	t.Run("tag extra follows filename at 4 DIP and stays intact", func(t *testing.T) {
		tagExtra := func(ant.UploadFile) ui.Element {
			return ant.Tag("已选", ant.TagSuccess())
		}
		files := ui.NewSignalFunc(seedOf("设计规范.pdf", ant.UploadDone), slices.Equal)
		tt := build(700, files, nil, ui.LeftToRight, tagExtra)
		name, ok1 := tt.Find("设计规范.pdf")
		extra, ok2 := tt.Find("已选")
		if !ok1 || !ok2 {
			t.Fatalf("Tag extra 样例缺少名称/已选：%v/%v", ok1, ok2)
		}
		preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel("设计规范.pdf"))
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel("设计规范.pdf"))
		// tt.Find("已选") 是 Tag 内文字矩形：Tag 外盒本身在名称后 4 DIP（t.Space(1)），
		// 文字再向内缩 Tag padding t.Space(1.75)=7 + 1px 边框 = 8，故可见文字距
		// 名称 4+8=12 DIP；不是修复前被推到操作区前的约 200 DIP。
		const tagTextInset = 8
		if gap := extra.X - (name.X + name.W); !uploadIconGapNear(gap, 4+tagTextInset) {
			t.Errorf("Tag extra 应紧接短文件名后（外盒 4 DIP + 文字内缩 8 DIP=12），而非被推到操作区前：gap=%.2f name=%+v extra=%+v",
				gap, name, extra)
		}
		if extra.X+extra.W > preview.Bounds.X+0.6 || !(preview.Bounds.X < remove.Bounds.X) {
			t.Errorf("Tag extra 位置/操作顺序异常：extra=%+v preview=%+v remove=%+v",
				extra, preview.Bounds, remove.Bounds)
		}
		baseFiles := ui.NewSignalFunc(seedOf("设计规范.pdf", ant.UploadDone), slices.Equal)
		base := build(700, baseFiles, nil, ui.LeftToRight, nil)
		baseRemove := uploadIconsButton(t, base, uploadGuardRemoveLabel("设计规范.pdf"))
		if !uploadIconRenderNear(remove.Bounds.X, baseRemove.Bounds.X) {
			t.Errorf("Tag extra 不应移动操作区：remove=%+v base=%+v", remove.Bounds, baseRemove.Bounds)
		}
		tt.Close()
		base.Close()

		wideFiles := ui.NewSignalFunc(seedOf(uploadIconRenderLongName, ant.UploadDone), slices.Equal)
		wide := build(3000, wideFiles, nil, ui.LeftToRight, tagExtra)
		wideTag, _ := wide.Find("已选")
		wideName, _ := wide.Find(uploadIconRenderLongName)
		wideTagW, wideNameW := wideTag.W, wideName.W
		wide.Close()
		longFiles := ui.NewSignalFunc(seedOf(uploadIconRenderLongName, ant.UploadDone), slices.Equal)
		longTT := build(700, longFiles, nil, ui.LeftToRight, tagExtra)
		longName, _ := longTT.Find(uploadIconRenderLongName)
		longTag, _ := longTT.Find("已选")
		longPreview := uploadIconsButton(t, longTT, uploadGuardPreviewLabel(uploadIconRenderLongName))
		if longName.W >= wideNameW-50 {
			t.Errorf("Tag extra 长文件名应省略：窄 W=%.2f，宽自然 W=%.2f", longName.W, wideNameW)
		}
		if !uploadIconGapNear(longTag.W, wideTagW) {
			t.Errorf("Tag extra 长文件名下应完整保留自然宽：W=%.2f，want %.2f", longTag.W, wideTagW)
		}
		if gap := longTag.X - (longName.X + longName.W); !uploadIconGapNear(gap, 4+tagTextInset) {
			t.Errorf("Tag extra 长文件名下仍应紧接名称后（外盒 4 DIP + 文字内缩 8 DIP=12）：gap=%.2f name=%+v extra=%+v",
				gap, longName, longTag)
		}
		if longTag.X+longTag.W > longPreview.Bounds.X+0.6 {
			t.Errorf("Tag extra 长文件名下压到操作区：extra=%+v preview=%+v", longTag, longPreview.Bounds)
		}
		longTT.Close()
	})
}
