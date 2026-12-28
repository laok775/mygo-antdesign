package ant_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func uploadGuardRemoveLabel(name string) string {
	return fmt.Sprintf(ant.DefaultLocale().UploadRemoveFormat, name)
}

func uploadGuardPreviewLabel(name string) string {
	return fmt.Sprintf(ant.DefaultLocale().UploadPreviewFormat, name)
}

func uploadGuardDownloadLabel(name string) string {
	return fmt.Sprintf(ant.DefaultLocale().UploadDownloadFormat, name)
}

func uploadGuardNames(files []ant.UploadFile) []string {
	names := make([]string, 0, len(files))
	for _, f := range files {
		names = append(names, f.Name)
	}
	return names
}

func uploadGuardHasButton(tt *ui.Tester, label string) bool {
	_, ok := tt.AccessByRole(ui.RoleButton, label)
	return ok
}

func uploadGuardClickButton(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("找不到按钮 %q", label)
	}
	tt.ClickAt(info.Bounds.Center())
	tt.Frame()
}

func uploadGuardClickHint(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click(ant.DefaultLocale().UploadHint); err != nil {
		t.Fatalf("点击上传拖放区失败: %v", err)
	}
	tt.Frame()
}

func uploadGuardHover(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Hover(name); err != nil {
		t.Fatalf("悬停 %q 失败: %v", name, err)
	}
	uploadActionsSettle(tt)
}

// TestUploadGuardDefaultsKeepOldRendering：默认不传三个新 Option 时，与显式
// 传 nil / ShowUploadList(true) 的旧语义逐像素一致（列表与图片卡片），且显式
// nil 下添加、移除仍与旧行为一致。
func TestUploadGuardDefaultsKeepOldRendering(t *testing.T) {
	seed := []ant.UploadFile{
		{Name: "done.pdf", Path: "/tmp/done.pdf"},
		{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40},
		{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"},
	}

	t.Run("list pixel equal", func(t *testing.T) {
		base := ui.NewSignalFunc(seed, slices.Equal)
		explicit := ui.NewSignalFunc(seed, slices.Equal)
		ttBase := uploadActionsTester(620, 420, base)
		defer ttBase.Close()
		ttExp := uploadActionsTester(620, 420, explicit,
			ant.UploadBeforeUpload(nil), ant.UploadOnRemove(nil), ant.UploadShowUploadList(true))
		defer ttExp.Close()
		if d := uiuxDiff(ttBase.Image(), ttExp.Image()); d != 0 {
			t.Errorf("默认列表与显式 nil/true 画面相差 %d 像素，want 0", d)
		}
	})

	t.Run("picture pixel equal", func(t *testing.T) {
		base := ui.NewSignalFunc(seed, slices.Equal)
		explicit := ui.NewSignalFunc(seed, slices.Equal)
		ttBase := uploadActionsTester(420, 360, base, ant.UploadPictureCard())
		defer ttBase.Close()
		ttExp := uploadActionsTester(420, 360, explicit,
			ant.UploadPictureCard(),
			ant.UploadBeforeUpload(nil), ant.UploadOnRemove(nil), ant.UploadShowUploadList(true))
		defer ttExp.Close()
		if d := uiuxDiff(ttBase.Image(), ttExp.Image()); d != 0 {
			t.Errorf("默认图片卡片与显式 nil/true 画面相差 %d 像素，want 0", d)
		}
	})

	t.Run("explicit nil keeps add and remove", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{}, slices.Equal)
		picks, changes := 0, 0
		tt := uploadActionsTester(620, 320, files,
			ant.UploadBeforeUpload(nil), ant.UploadOnRemove(nil), ant.UploadShowUploadList(true),
			ant.UploadOpenDialog(func() []string { picks++; return []string{"/tmp/a.png"} }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		defer tt.Close()
		uploadGuardClickHint(t, tt)
		if picks != 1 || changes != 1 || len(files.Peek()) != 1 || files.Peek()[0].Name != "a.png" {
			t.Fatalf("显式 nil 下添加应保持旧行为：picks=%d changes=%d files=%v", picks, changes, files.Peek())
		}
		uploadActionsSettle(tt)
		uploadGuardClickButton(t, tt, uploadGuardRemoveLabel("a.png"))
		if changes != 2 || len(files.Peek()) != 0 {
			t.Errorf("显式 nil 下移除应保持旧行为：changes=%d files=%v", changes, files.Peek())
		}
	})
}

// TestUploadBeforeUploadRejectAllowAndFeedback：false 不加入、不占 maxCount、
// 不渲染 Error 行，只经 UploadOnReject 反馈一次完整参数；true / nil 允许；被拒
// 文件可再次选择并成功加入；OnChange 次数与旧路径一致（仅成功加入触发一次）。
func TestUploadBeforeUploadRejectAllowAndFeedback(t *testing.T) {
	dl := ant.DefaultLocale()
	var calls, rejects []ant.UploadFile
	var batches [][]ant.UploadFile
	changes := 0
	allow := false
	files := ui.NewSignalFunc([]ant.UploadFile{}, slices.Equal)
	tt := uploadActionsTester(620, 320, files,
		ant.UploadBeforeUpload(func(f ant.UploadFile) bool {
			calls = append(calls, f)
			return allow
		}),
		ant.UploadOnReject(func(fs []ant.UploadFile) {
			batches = append(batches, append([]ant.UploadFile(nil), fs...))
			rejects = append(rejects, fs...)
		}),
		ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		ant.UploadOpenDialog(func() []string { return []string{"/tmp/reject.exe"} }),
	)
	defer tt.Close()

	uploadGuardClickHint(t, tt)
	want := ant.UploadFile{Name: "reject.exe", Path: "/tmp/reject.exe"}
	if len(calls) != 1 || !reflect.DeepEqual(calls[0], want) {
		t.Fatalf("UploadBeforeUpload 收到 %+v，want 一次且为 %+v（Status/Percent 为新建初值）", calls, want)
	}
	if len(files.Peek()) != 0 {
		t.Errorf("beforeUpload 返回 false 不应加入列表，files=%+v", files.Peek())
	}
	if changes != 0 {
		t.Errorf("beforeUpload 拒绝不应触发 UploadOnChange，实际 %d 次", changes)
	}
	if len(batches) != 1 || len(rejects) != 1 || !reflect.DeepEqual(rejects[0], want) {
		t.Errorf("UploadOnReject 应一次收到 %+v，batches=%+v", want, batches)
	}
	if tt.HasExactText(want.Name) {
		t.Error("被拒绝文件不应出现在列表中")
	}
	if tt.HasText(dl.UploadError) {
		t.Error("beforeUpload 拒绝只走 OnReject 反馈，不应显示 Error 行 / 错误提示")
	}
	if uploadGuardHasButton(tt, uploadGuardRemoveLabel(want.Name)) {
		t.Error("被拒绝文件不应有移除按钮")
	}

	// 同一文件被拒后可再次选择；允许时正常加入、OnReject 不再触发。
	allow = true
	uploadGuardClickHint(t, tt)
	if len(calls) != 2 {
		t.Errorf("第二次选择后 UploadBeforeUpload 共调用 %d 次，want 2", len(calls))
	}
	if len(files.Peek()) != 1 || !reflect.DeepEqual(files.Peek()[0], want) {
		t.Errorf("允许后 files=%+v，want [%+v]", files.Peek(), want)
	}
	if changes != 1 || len(batches) != 1 {
		t.Errorf("允许后应只新增一次 OnChange 且不新增 OnReject：changes=%d batches=%d", changes, len(batches))
	}
	uploadActionsSettle(tt)
	if !tt.HasExactText(want.Name) {
		t.Error("允许后文件应正常渲染")
	}

	t.Run("nil allows without reject", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{}, slices.Equal)
		rejectCalls, changes := 0, 0
		tt := uploadActionsTester(620, 260, files,
			ant.UploadBeforeUpload(nil),
			ant.UploadOnReject(func([]ant.UploadFile) { rejectCalls++ }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
			ant.UploadOpenDialog(func() []string { return []string{"/tmp/ok.png"} }),
		)
		defer tt.Close()
		uploadGuardClickHint(t, tt)
		if len(files.Peek()) != 1 || files.Peek()[0].Name != "ok.png" || changes != 1 || rejectCalls != 0 {
			t.Errorf("nil beforeUpload 应默认允许：files=%v changes=%d rejects=%d", files.Peek(), changes, rejectCalls)
		}
	})
}

// TestUploadBeforeUploadMultiplePerFileAndRejectBatch：一次多选逐个调用，
// 前一个被拒不影响后续；被拒项按选择顺序合并为一个切片，OnReject 仅一次且
// 仍在 OnChange 之后；参数及列表顺序保持。
func TestUploadBeforeUploadMultiplePerFileAndRejectBatch(t *testing.T) {
	var seen []string
	var events []string
	var rejected []ant.UploadFile
	var changeSizes []int
	files := ui.NewSignalFunc([]ant.UploadFile{}, slices.Equal)
	paths := []string{"/tmp/good1.png", "/tmp/bad.png", "/tmp/good2.png", "/tmp/bad2.png"}
	tt := uploadActionsTester(720, 380, files,
		ant.UploadMultiple(),
		ant.UploadBeforeUpload(func(f ant.UploadFile) bool {
			seen = append(seen, f.Name)
			return !strings.HasPrefix(f.Name, "bad")
		}),
		ant.UploadOnReject(func(fs []ant.UploadFile) {
			events = append(events, "reject")
			rejected = append(rejected, fs...)
		}),
		ant.UploadOnChange(func(fs []ant.UploadFile) {
			events = append(events, "change")
			changeSizes = append(changeSizes, len(fs))
		}),
		ant.UploadOpenDialog(func() []string { return paths }),
	)
	defer tt.Close()
	uploadGuardClickHint(t, tt)

	wantSeen := []string{"good1.png", "bad.png", "good2.png", "bad2.png"}
	if !slices.Equal(seen, wantSeen) {
		t.Errorf("UploadBeforeUpload 调用顺序 = %v，want %v（每个文件一次）", seen, wantSeen)
	}
	if got := uploadGuardNames(files.Peek()); !slices.Equal(got, []string{"good1.png", "good2.png"}) {
		t.Errorf("已加入文件 = %v，want [good1.png good2.png]", got)
	}
	if !slices.Equal(uploadGuardNames(rejected), []string{"bad.png", "bad2.png"}) {
		t.Errorf("UploadOnReject 收到 %v，want [bad.png bad2.png]（按选择顺序合并）", uploadGuardNames(rejected))
	}
	if !slices.Equal(events, []string{"change", "reject"}) {
		t.Errorf("回调顺序 = %v，want 先 OnChange 再 OnReject 且各一次", events)
	}
	if !slices.Equal(changeSizes, []int{2}) {
		t.Errorf("UploadOnChange 次数/参数 = %v，want 一次且含 2 个文件", changeSizes)
	}
	for _, gone := range []string{"bad.png", "bad2.png"} {
		if tt.HasExactText(gone) {
			t.Errorf("被拒文件 %q 不应渲染", gone)
		}
	}
}

// TestUploadBeforeUploadOrderWithExtensionsAndMaxCount：保持旧上限优先（已达
// maxCount 时剩余路径直接跳过），其次扩展名（不符不调用 beforeUpload），再
// 去重（重复不调用），最后 beforeUpload；被拒文件不占名额，后续文件可填满。
func TestUploadBeforeUploadOrderWithExtensionsAndMaxCount(t *testing.T) {
	t.Run("rejection does not consume maxCount", func(t *testing.T) {
		var seen []string
		var rejected []ant.UploadFile
		changes := 0
		files := ui.NewSignalFunc([]ant.UploadFile{}, slices.Equal)
		tt := uploadActionsTester(720, 360, files,
			ant.UploadMultiple(),
			ant.UploadMaxCount(2),
			ant.UploadBeforeUpload(func(f ant.UploadFile) bool {
				seen = append(seen, f.Name)
				return !strings.HasPrefix(f.Name, "bad")
			}),
			ant.UploadOnReject(func(fs []ant.UploadFile) { rejected = append(rejected, fs...) }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
			ant.UploadOpenDialog(func() []string { return []string{"/tmp/bad.png", "/tmp/a.png", "/tmp/b.png"} }),
		)
		defer tt.Close()
		uploadGuardClickHint(t, tt)
		if !slices.Equal(seen, []string{"bad.png", "a.png", "b.png"}) {
			t.Errorf("UploadBeforeUpload 调用 = %v，want [bad.png a.png b.png]", seen)
		}
		if got := uploadGuardNames(files.Peek()); !slices.Equal(got, []string{"a.png", "b.png"}) {
			t.Errorf("被拒文件不占 maxCount：files=%v，want [a.png b.png]", got)
		}
		if !slices.Equal(uploadGuardNames(rejected), []string{"bad.png"}) {
			t.Errorf("rejected=%v，want [bad.png]", uploadGuardNames(rejected))
		}
		if changes != 1 {
			t.Errorf("UploadOnChange 应触发一次，实际 %d", changes)
		}
	})

	t.Run("maxCount then extension then duplicate then beforeUpload", func(t *testing.T) {
		var seen []string
		var rejected []ant.UploadFile
		changes := 0
		files := ui.NewSignalFunc([]ant.UploadFile{{Name: "dup.png", Path: "/tmp/dup.png"}}, slices.Equal)
		paths := []string{"/tmp/bad.txt", "/tmp/dup.png", "/tmp/badname.png", "/tmp/good.png", "/tmp/late.txt"}
		tt := uploadActionsTester(760, 360, files,
			ant.UploadMultiple(),
			ant.UploadExtensions([]string{"png"}),
			ant.UploadMaxCount(2),
			ant.UploadBeforeUpload(func(f ant.UploadFile) bool {
				seen = append(seen, f.Name)
				return !strings.HasPrefix(f.Name, "bad")
			}),
			ant.UploadOnReject(func(fs []ant.UploadFile) { rejected = append(rejected, fs...) }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
			ant.UploadOpenDialog(func() []string { return paths }),
		)
		defer tt.Close()
		uploadGuardClickHint(t, tt)
		if !slices.Equal(seen, []string{"badname.png", "good.png"}) {
			t.Errorf("UploadBeforeUpload 调用 = %v，want 仅 [badname.png good.png]（扩展名/重复/上限已过滤）", seen)
		}
		if !slices.Equal(uploadGuardNames(rejected), []string{"bad.txt", "badname.png"}) {
			t.Errorf("rejected=%v，want [bad.txt badname.png]（扩展名与被 beforeUpload 拒绝合并）", uploadGuardNames(rejected))
		}
		if got := uploadGuardNames(files.Peek()); !slices.Equal(got, []string{"dup.png", "good.png"}) {
			t.Errorf("files=%v，want [dup.png good.png]", got)
		}
		if changes != 1 {
			t.Errorf("UploadOnChange 应触发一次，实际 %d", changes)
		}
	})
}

// TestUploadBeforeUploadPictureCardFlow：图片卡片添加同样逐个走 beforeUpload，
// 拒绝不生成文件格；被拒文件不占 maxCount，允许的文件填满后「+」格按旧规则隐藏。
func TestUploadBeforeUploadPictureCardFlow(t *testing.T) {
	dl := ant.DefaultLocale()

	t.Run("reject and allow cards", func(t *testing.T) {
		var seen []string
		var rejected []ant.UploadFile
		changes := 0
		files := ui.NewSignalFunc([]ant.UploadFile{}, slices.Equal)
		tt := uploadActionsTester(460, 320, files,
			ant.UploadPictureCard(),
			ant.UploadMultiple(),
			ant.UploadBeforeUpload(func(f ant.UploadFile) bool {
				seen = append(seen, f.Name)
				return !strings.HasPrefix(f.Name, "bad")
			}),
			ant.UploadOnReject(func(fs []ant.UploadFile) { rejected = append(rejected, fs...) }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
			ant.UploadOpenDialog(func() []string { return []string{"/tmp/bad.png", "/tmp/good.png"} }),
		)
		defer tt.Close()
		uploadGuardClickButton(t, tt, dl.UploadClick)
		uploadActionsSettle(tt)
		if !slices.Equal(seen, []string{"bad.png", "good.png"}) {
			t.Errorf("图片卡片 UploadBeforeUpload 调用 = %v，want [bad.png good.png]", seen)
		}
		if got := uploadGuardNames(files.Peek()); !slices.Equal(got, []string{"good.png"}) {
			t.Errorf("图片卡片 files=%v，want [good.png]", got)
		}
		if !slices.Equal(uploadGuardNames(rejected), []string{"bad.png"}) || changes != 1 {
			t.Errorf("图片卡片 rejected=%v changes=%d，want [bad.png] 与 1", uploadGuardNames(rejected), changes)
		}
		if uploadGuardHasButton(tt, uploadGuardRemoveLabel("bad.png")) {
			t.Error("被拒文件不应生成图片卡片")
		}
		if !uploadGuardHasButton(tt, uploadGuardRemoveLabel("good.png")) {
			t.Error("允许的文件应生成图片卡片")
		}
		if tt.HasText(dl.UploadError) {
			t.Error("图片卡片 beforeUpload 拒绝不应显示 Error 文案")
		}
	})

	t.Run("rejected file does not fill maxCount picture", func(t *testing.T) {
		seen := 0
		var rejected []ant.UploadFile
		changes := 0
		files := ui.NewSignalFunc([]ant.UploadFile{}, slices.Equal)
		tt := uploadActionsTester(460, 320, files,
			ant.UploadPictureCard(),
			ant.UploadMaxCount(1),
			ant.UploadBeforeUpload(func(f ant.UploadFile) bool {
				seen++
				return !strings.HasPrefix(f.Name, "bad")
			}),
			ant.UploadOnReject(func(fs []ant.UploadFile) { rejected = append(rejected, fs...) }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
			ant.UploadOpenDialog(func() []string { return []string{"/tmp/bad.png", "/tmp/good.png"} }),
		)
		defer tt.Close()
		uploadGuardClickButton(t, tt, dl.UploadClick)
		uploadActionsSettle(tt)
		if seen != 2 {
			t.Errorf("UploadBeforeUpload 调用 %d 次，want 2（被拒后仍处理下一个）", seen)
		}
		if got := uploadGuardNames(files.Peek()); !slices.Equal(got, []string{"good.png"}) {
			t.Errorf("图片卡片 maxCount=1 files=%v，want [good.png]", got)
		}
		if len(rejected) != 1 || changes != 1 {
			t.Errorf("rejected=%v changes=%d，want 一个被拒项与一次 OnChange", rejected, changes)
		}
		if uploadGuardHasButton(tt, dl.UploadClick) {
			t.Error("允许的文件已填满 maxCount=1，图片卡片「+」添加格应隐藏")
		}
	})
}

// TestUploadOnRemoveListCancelRetryAndCounts：列表删除前回调——false 取消
// （不改 files、不调 OnChange、可再次删除、键盘 Enter 同路径）；true 删除成功
// 且 OnChange 一次；回调发生在删除与 OnChange 之前，参数为完整待删快照。
func TestUploadOnRemoveListCancelRetryAndCounts(t *testing.T) {
	doneFile := ant.UploadFile{Name: "a.txt", Path: "/tmp/a.txt"}
	errFile := ant.UploadFile{Name: "b.txt", Path: "/tmp/b.txt", Status: ant.UploadError, Error: "网络中断"}
	files := ui.NewSignalFunc([]ant.UploadFile{doneFile, errFile}, slices.Equal)
	allow := false
	var calls []ant.UploadFile
	var lengthsBefore []int
	var events []string
	var snapshots [][]ant.UploadFile
	tt := uploadActionsTester(640, 360, files,
		ant.UploadOnRemove(func(f ant.UploadFile) bool {
			calls = append(calls, f)
			lengthsBefore = append(lengthsBefore, len(files.Peek()))
			events = append(events, "remove")
			return allow
		}),
		ant.UploadOnChange(func(fs []ant.UploadFile) {
			events = append(events, "change")
			snapshots = append(snapshots, append([]ant.UploadFile(nil), fs...))
		}),
	)
	defer tt.Close()

	// 鼠标点击移除 a.txt：false 取消。
	uploadGuardHover(t, tt, doneFile.Name)
	uploadGuardClickButton(t, tt, uploadGuardRemoveLabel(doneFile.Name))
	if len(calls) != 1 || !reflect.DeepEqual(calls[0], doneFile) {
		t.Fatalf("OnRemove 收到 %+v，want 一次且为 %+v", calls, doneFile)
	}
	if got := uploadGuardNames(files.Peek()); !slices.Equal(got, []string{"a.txt", "b.txt"}) {
		t.Errorf("false 取消后 files=%v，want 两项保留", got)
	}
	if len(snapshots) != 0 || len(events) != 1 || events[0] != "remove" {
		t.Errorf("false 取消不应触发 OnChange：events=%v snapshots=%d", events, len(snapshots))
	}
	if !uploadGuardHasButton(tt, uploadGuardRemoveLabel(doneFile.Name)) {
		t.Error("取消失败后文件应保留可再次删除的移除按钮")
	}

	// 再次点击并允许：删除且 OnChange 一次。
	allow = true
	uploadGuardHover(t, tt, doneFile.Name)
	uploadGuardClickButton(t, tt, uploadGuardRemoveLabel(doneFile.Name))
	uploadActionsSettle(tt)
	if len(calls) != 2 || len(lengthsBefore) != 2 || lengthsBefore[0] != 2 || lengthsBefore[1] != 2 {
		t.Errorf("OnRemove 应在删除前调用且看到旧列表（长度 %v），calls=%d", lengthsBefore, len(calls))
	}
	if got := uploadGuardNames(files.Peek()); !slices.Equal(got, []string{"b.txt"}) {
		t.Errorf("允许删除后 files=%v，want [b.txt]", got)
	}
	if len(snapshots) != 1 || !slices.Equal(uploadGuardNames(snapshots[0]), []string{"b.txt"}) {
		t.Errorf("OnChange 次数/参数 = %v，want 一次且为 [b.txt]", snapshots)
	}
	if !slices.Equal(events, []string{"remove", "remove", "change"}) {
		t.Errorf("删除与 OnChange 顺序 = %v，want [remove remove change]（首次 false 不调 OnChange）", events)
	}

	// 键盘 Enter 走同一确认路径：先 false 取消，再 true 删除。
	allow = false
	label := uploadGuardRemoveLabel(errFile.Name)
	if err := tt.Focus(label); err != nil {
		t.Fatalf("聚焦 %q 失败: %v", label, err)
	}
	uploadActionsSettle(tt)
	if !tt.Focused(label) {
		t.Fatal("移除按钮未获得键盘焦点")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(calls) != 3 || !reflect.DeepEqual(calls[2], errFile) {
		t.Fatalf("键盘 Enter 后 OnRemove calls=%+v，want 第 3 次且为 %+v", calls, errFile)
	}
	if len(files.Peek()) != 1 || files.Peek()[0].Name != "b.txt" || len(snapshots) != 1 {
		t.Errorf("键盘 false 取消不应删除/调用 OnChange：files=%v snapshots=%d", files.Peek(), len(snapshots))
	}
	allow = true
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	uploadActionsSettle(tt)
	if len(calls) != 4 || len(files.Peek()) != 0 {
		t.Errorf("键盘允许后应删除：calls=%d files=%v", len(calls), files.Peek())
	}
	if len(snapshots) != 2 || len(snapshots[1]) != 0 || !slices.Equal(events, []string{"remove", "remove", "change", "remove", "remove", "change"}) {
		t.Errorf("键盘路径 OnChange/顺序异常：snapshots=%v events=%v", snapshots, events)
	}
}

// TestUploadOnRemoveListWithActionsAndStatuses：Done / Uploading / Error 列表
// 行中，预览与下载按钮不触发 OnRemove；移除按钮（含 Error 常显）走确认；
// false 时状态与列表全保留，true 时正常移除且 OnChange 只增一次。
func TestUploadOnRemoveListWithActionsAndStatuses(t *testing.T) {
	doneFile := ant.UploadFile{Name: "done.txt", Path: "/tmp/done.txt"}
	upFile := ant.UploadFile{Name: "up.txt", Path: "/tmp/up.txt", Status: ant.UploadUploading, Percent: 45}
	badFile := ant.UploadFile{Name: "bad.txt", Path: "/tmp/bad.txt", Status: ant.UploadError, Error: "网络中断"}
	files := ui.NewSignalFunc([]ant.UploadFile{doneFile, upFile, badFile}, slices.Equal)
	allow := false
	var previews, downloads, removed []ant.UploadFile
	var snapshots [][]ant.UploadFile
	tt := uploadActionsTester(680, 480, files,
		ant.UploadOnPreview(func(f ant.UploadFile) { previews = append(previews, f) }),
		ant.UploadOnDownload(func(f ant.UploadFile) { downloads = append(downloads, f) }),
		ant.UploadOnRemove(func(f ant.UploadFile) bool {
			removed = append(removed, f)
			return allow
		}),
		ant.UploadOnChange(func(fs []ant.UploadFile) {
			snapshots = append(snapshots, append([]ant.UploadFile(nil), fs...))
		}),
	)
	defer tt.Close()

	// 状态对应的按钮集合保持不变。
	for _, want := range []string{
		uploadGuardPreviewLabel(doneFile.Name), uploadGuardDownloadLabel(doneFile.Name), uploadGuardRemoveLabel(doneFile.Name),
		uploadGuardPreviewLabel(badFile.Name), uploadGuardRemoveLabel(badFile.Name), uploadGuardRemoveLabel(upFile.Name),
	} {
		if !uploadGuardHasButton(tt, want) {
			t.Errorf("缺少预期按钮 %q", want)
		}
	}
	for _, not := range []string{
		uploadGuardPreviewLabel(upFile.Name), uploadGuardDownloadLabel(upFile.Name),
		uploadGuardDownloadLabel(badFile.Name),
	} {
		if uploadGuardHasButton(tt, not) {
			t.Errorf("不应显示按钮 %q", not)
		}
	}

	// Done 行：预览、下载均不调用 OnRemove。
	uploadGuardHover(t, tt, doneFile.Name)
	uploadGuardClickButton(t, tt, uploadGuardPreviewLabel(doneFile.Name))
	uploadGuardClickButton(t, tt, uploadGuardDownloadLabel(doneFile.Name))
	if len(previews) != 1 || !reflect.DeepEqual(previews[0], doneFile) ||
		len(downloads) != 1 || !reflect.DeepEqual(downloads[0], doneFile) {
		t.Errorf("Done 预览/下载回调异常：previews=%+v downloads=%+v", previews, downloads)
	}
	if len(removed) != 0 || len(files.Peek()) != 3 || len(snapshots) != 0 {
		t.Errorf("预览/下载不应触发移除或 OnChange：removed=%v files=%v snapshots=%d", removed, files.Peek(), len(snapshots))
	}
	uploadGuardClickButton(t, tt, uploadGuardRemoveLabel(doneFile.Name))
	if len(removed) != 1 || !reflect.DeepEqual(removed[0], doneFile) || len(files.Peek()) != 3 || len(snapshots) != 0 {
		t.Errorf("Done 移除按钮 false 应取消：removed=%+v files=%v", removed, files.Peek())
	}

	// Error 行：预览不调用 OnRemove，移除按钮用完整 Error/Status 快照确认。
	uploadGuardHover(t, tt, badFile.Name)
	uploadGuardClickButton(t, tt, uploadGuardPreviewLabel(badFile.Name))
	if len(previews) != 2 || !reflect.DeepEqual(previews[1], badFile) {
		t.Errorf("Error 预览回调异常：%+v", previews)
	}
	if len(removed) != 1 {
		t.Errorf("Error 预览不应触发 OnRemove，removed=%d", len(removed))
	}
	uploadGuardClickButton(t, tt, uploadGuardRemoveLabel(badFile.Name))
	if len(removed) != 2 || !reflect.DeepEqual(removed[1], badFile) || len(files.Peek()) != 3 {
		t.Errorf("Error 移除确认参数异常：removed=%+v files=%v", removed, files.Peek())
	}

	// Uploading 行：移除按钮同样走确认，false 取消。
	uploadGuardHover(t, tt, upFile.Name)
	uploadGuardClickButton(t, tt, uploadGuardRemoveLabel(upFile.Name))
	if len(removed) != 3 || !reflect.DeepEqual(removed[2], upFile) || len(files.Peek()) != 3 || len(snapshots) != 0 {
		t.Errorf("Uploading 移除确认异常：removed=%+v files=%v", removed, files.Peek())
	}

	// 允许后删除 Done 行：文件少一项，OnChange 一次且为新列表。
	allow = true
	uploadGuardHover(t, tt, doneFile.Name)
	uploadGuardClickButton(t, tt, uploadGuardRemoveLabel(doneFile.Name))
	uploadActionsSettle(tt)
	if got := uploadGuardNames(files.Peek()); !slices.Equal(got, []string{"up.txt", "bad.txt"}) {
		t.Errorf("允许删除 Done 后 files=%v，want [up.txt bad.txt]", got)
	}
	if len(snapshots) != 1 || !slices.Equal(uploadGuardNames(snapshots[0]), []string{"up.txt", "bad.txt"}) {
		t.Errorf("OnChange 次数/内容异常：%v", snapshots)
	}
}

// TestUploadOnRemovePictureCardPaths：图片卡片旧本体点击、预览/下载操作行按钮
// 与仅下载时的本体移除路径——取消不移除也不调 OnChange，可再次删除；预览 /
// 下载不触发 OnRemove；允许后移除并 OnChange 一次。
func TestUploadOnRemovePictureCardPaths(t *testing.T) {
	seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}

	t.Run("old card body cancel and retry", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		allow := false
		var calls []ant.UploadFile
		changes := 0
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(),
			ant.UploadOnRemove(func(f ant.UploadFile) bool {
				calls = append(calls, f)
				return allow
			}),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		defer tt.Close()
		cell, ok := tt.AccessByRole(ui.RoleButton, uploadGuardRemoveLabel(seed.Name))
		if !ok {
			t.Fatalf("旧图片卡片应以 %q 暴露卡片本体", uploadGuardRemoveLabel(seed.Name))
		}
		tt.ClickAt(cell.Bounds.Center())
		tt.Frame()
		if len(calls) != 1 || !reflect.DeepEqual(calls[0], seed) || len(files.Peek()) != 1 || changes != 0 {
			t.Errorf("旧卡片本体 false 应取消：calls=%+v files=%v changes=%d", calls, files.Peek(), changes)
		}
		allow = true
		cell, ok = tt.AccessByRole(ui.RoleButton, uploadGuardRemoveLabel(seed.Name))
		if !ok {
			t.Fatal("取消后旧卡片应保留并可再次删除")
		}
		tt.ClickAt(cell.Bounds.Center())
		tt.Frame()
		uploadActionsSettle(tt)
		if len(calls) != 2 || len(files.Peek()) != 0 || changes != 1 {
			t.Errorf("旧卡片允许后应删除一次：calls=%d files=%v changes=%d", len(calls), files.Peek(), changes)
		}
	})

	t.Run("preview and download card actions", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		allow := false
		var previews, downloads, calls []ant.UploadFile
		changes := 0
		tt := uploadActionsTester(420, 280, files,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(func(f ant.UploadFile) { previews = append(previews, f) }),
			ant.UploadOnDownload(func(f ant.UploadFile) { downloads = append(downloads, f) }),
			ant.UploadOnRemove(func(f ant.UploadFile) bool {
				calls = append(calls, f)
				return allow
			}),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		defer tt.Close()
		uploadGuardHover(t, tt, seed.Name)
		uploadGuardClickButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadGuardClickButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		if len(previews) != 1 || !reflect.DeepEqual(previews[0], seed) ||
			len(downloads) != 1 || !reflect.DeepEqual(downloads[0], seed) {
			t.Errorf("卡片预览/下载回调异常：previews=%+v downloads=%+v", previews, downloads)
		}
		if len(calls) != 0 || len(files.Peek()) != 1 || changes != 0 {
			t.Errorf("卡片预览/下载不应触发 OnRemove：calls=%+v files=%v", calls, files.Peek())
		}
		// 有预览回调时卡片本体主点击走预览，也不调用 OnRemove。
		if err := tt.Click(seed.Name); err != nil {
			t.Fatalf("点击卡片本体失败: %v", err)
		}
		tt.Frame()
		if len(previews) != 2 || len(calls) != 0 || len(files.Peek()) != 1 || changes != 0 {
			t.Errorf("卡片本体预览不应触发移除：previews=%d calls=%d files=%v", len(previews), len(calls), files.Peek())
		}
		uploadGuardHover(t, tt, seed.Name)
		uploadGuardClickButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if len(calls) != 1 || !reflect.DeepEqual(calls[0], seed) || len(files.Peek()) != 1 || changes != 0 {
			t.Errorf("卡片移除按钮 false 应取消：calls=%+v files=%v changes=%d", calls, files.Peek(), changes)
		}
		allow = true
		uploadGuardHover(t, tt, seed.Name)
		uploadGuardClickButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadActionsSettle(tt)
		if len(calls) != 2 || len(files.Peek()) != 0 || changes != 1 {
			t.Errorf("卡片移除按钮允许后应删除一次：calls=%d files=%v changes=%d", len(calls), files.Peek(), changes)
		}
	})

	t.Run("download only card body uses remove guard", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		allow := false
		var downloads, calls []ant.UploadFile
		changes := 0
		tt := uploadActionsTester(420, 280, files,
			ant.UploadPictureCard(),
			ant.UploadOnDownload(func(f ant.UploadFile) { downloads = append(downloads, f) }),
			ant.UploadOnRemove(func(f ant.UploadFile) bool {
				calls = append(calls, f)
				return allow
			}),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		defer tt.Close()
		uploadGuardHover(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadGuardClickButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		if len(downloads) != 1 || len(calls) != 0 || len(files.Peek()) != 1 {
			t.Errorf("仅下载按钮不应触发 OnRemove：downloads=%+v calls=%+v", downloads, calls)
		}
		// 无预览回调时，卡片本体点击仍走旧移除路径，但必须经过 OnRemove。
		cell, ok := tt.AccessByRole(ui.RoleButton, uploadGuardRemoveLabel(seed.Name))
		if !ok {
			t.Fatal("仅下载回调时卡片本体应以移除语义暴露")
		}
		tt.ClickAt(cell.Bounds.Center())
		tt.Frame()
		if len(calls) != 1 || !reflect.DeepEqual(calls[0], seed) || len(files.Peek()) != 1 || changes != 0 {
			t.Errorf("仅下载卡片本体 false 应取消：calls=%+v files=%v changes=%d", calls, files.Peek(), changes)
		}
		allow = true
		tt.ClickAt(cell.Bounds.Center())
		tt.Frame()
		uploadActionsSettle(tt)
		if len(calls) != 2 || len(files.Peek()) != 0 || changes != 1 {
			t.Errorf("仅下载卡片本体允许后应删除：calls=%d files=%v changes=%d", len(calls), files.Peek(), changes)
		}
	})
}

// TestUploadOnRemoveDisabledAndNil：UploadDisabled 时列表 / 图片卡片都不渲染
// 移除入口、不调用 OnRemove；未设置或传 nil 时保持旧的无条件移除与 OnChange。
func TestUploadOnRemoveDisabledAndNil(t *testing.T) {
	seed := ant.UploadFile{Name: "a.png", Path: "/tmp/a.png"}

	t.Run("disabled list", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		calls, changes := 0, 0
		tt := uploadActionsTester(620, 280, files,
			ant.UploadDisabled(),
			ant.UploadOnRemove(func(ant.UploadFile) bool { calls++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		defer tt.Close()
		if uploadGuardHasButton(tt, uploadGuardRemoveLabel(seed.Name)) {
			t.Error("UploadDisabled 时列表不应渲染移除按钮")
		}
		rect, ok := tt.Find(seed.Name)
		if !ok {
			t.Fatal("禁用时文件名仍应显示")
		}
		tt.ClickAt(rect.Center())
		tt.Frame()
		if calls != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("禁用时点击不应调用 OnRemove/删除：calls=%d changes=%d files=%v", calls, changes, files.Peek())
		}
	})

	t.Run("disabled picture", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		calls, changes := 0, 0
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(),
			ant.UploadDisabled(),
			ant.UploadOnPreview(func(ant.UploadFile) { calls++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { calls++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { calls++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		defer tt.Close()
		for _, label := range []string{
			uploadGuardPreviewLabel(seed.Name), uploadGuardDownloadLabel(seed.Name), uploadGuardRemoveLabel(seed.Name),
		} {
			if uploadGuardHasButton(tt, label) {
				t.Errorf("UploadDisabled 时图片卡片不应渲染操作按钮 %q", label)
			}
		}
		cell, ok := tt.AccessByRole(ui.RoleButton, seed.Name)
		if !ok {
			t.Fatal("禁用时图片卡片本体仍应可读")
		}
		tt.ClickAt(cell.Bounds.Center())
		tt.Frame()
		if calls != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("禁用时点击卡片不应回调/删除：calls=%d changes=%d files=%v", calls, changes, files.Peek())
		}
	})

	t.Run("nil removes as before", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		changes := 0
		tt := uploadActionsTester(620, 280, files,
			ant.UploadOnRemove(nil),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		defer tt.Close()
		uploadGuardHover(t, tt, seed.Name)
		uploadGuardClickButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if len(files.Peek()) != 0 || changes != 1 {
			t.Errorf("nil OnRemove 应保持旧删除：files=%v changes=%d", files.Peek(), changes)
		}
	})
}

// TestUploadShowUploadListHiddenTextList：隐藏文字列表——文件名 / 进度 / 错误
// 与预览 / 下载 / 移除按钮均不渲染、不进入无障碍树；拖放区仍在并可继续添加，
// 添加后仍隐藏且 OnChange 正常；与空列表逐像素一致（无残留空白 / 分隔）。
func TestUploadShowUploadListHiddenTextList(t *testing.T) {
	dl := ant.DefaultLocale()
	seed := []ant.UploadFile{
		{Name: "done.pdf", Path: "/tmp/done.pdf"},
		{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40},
		{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"},
	}
	files := ui.NewSignalFunc(seed, slices.Equal)
	picks, changes, sideCalls := 0, 0, 0
	tt := uploadActionsTester(620, 420, files,
		ant.UploadShowUploadList(false),
		ant.UploadOnPreview(func(ant.UploadFile) { sideCalls++ }),
		ant.UploadOnDownload(func(ant.UploadFile) { sideCalls++ }),
		ant.UploadOnRemove(func(ant.UploadFile) bool { sideCalls++; return true }),
		ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		ant.UploadOpenDialog(func() []string { picks++; return []string{"/tmp/new.png"} }),
	)
	defer tt.Close()
	// 初始隐藏画面（未点击，无焦点环 / 悬停）与空列表对比，确认没有残留空白。
	initialHidden := tt.Image()

	for _, s := range seed {
		if tt.HasExactText(s.Name) {
			t.Errorf("隐藏列表后文件 %q 不应渲染", s.Name)
		}
		for _, label := range []string{
			uploadGuardPreviewLabel(s.Name), uploadGuardDownloadLabel(s.Name), uploadGuardRemoveLabel(s.Name),
		} {
			if uploadGuardHasButton(tt, label) {
				t.Errorf("隐藏列表后不应有无障碍按钮 %q", label)
			}
		}
	}
	for _, gone := range []string{"40%", "网络中断", dl.UploadError, dl.UploadRemove} {
		if tt.HasText(gone) {
			t.Errorf("隐藏列表后不应渲染状态 / 操作文案 %q", gone)
		}
	}
	if !uploadGuardHasButton(tt, dl.UploadHint) {
		t.Error("隐藏列表后拖放区上传按钮仍应保留")
	}

	uploadGuardClickHint(t, tt)
	uploadActionsSettle(tt)
	if picks != 1 || len(files.Peek()) != 4 || changes != 1 {
		t.Errorf("隐藏列表后仍应可添加：picks=%d files=%d changes=%d", picks, len(files.Peek()), changes)
	}
	if tt.HasExactText("new.png") {
		t.Error("新增文件在隐藏列表下不应渲染")
	}
	if sideCalls != 0 {
		t.Errorf("隐藏列表不应触发预览/下载/移除回调：sideCalls=%d", sideCalls)
	}
	if tt.FrameRequested() {
		t.Error("隐藏列表静止后不应继续请求帧")
	}

	// 隐藏 3 个初值文件与隐藏空列表的画面逐像素一致：没有残留空白 / 分隔。
	empty := ui.NewSignalFunc([]ant.UploadFile{}, slices.Equal)
	ttEmpty := uploadActionsTester(620, 420, empty, ant.UploadShowUploadList(false))
	defer ttEmpty.Close()
	if d := uiuxDiff(initialHidden, ttEmpty.Image()); d != 0 {
		t.Errorf("隐藏列表后带文件与空列表画面相差 %d 像素，want 0（不得残留空白/分隔）", d)
	}
}

// TestUploadShowUploadListHiddenPictureCard：隐藏图片卡片文件格但保留「+」
// 上传格；文件名 / 状态 / 预览 / 下载 / 移除按钮不渲染；仍可继续添加并计数；
// 隐藏文件格与空卡片列表画面逐像素一致（无残留空白）。
func TestUploadShowUploadListHiddenPictureCard(t *testing.T) {
	dl := ant.DefaultLocale()
	seed := []ant.UploadFile{
		{Name: "cover.png", Path: "/tmp/cover.png"},
		{Name: "up.png", Path: "/tmp/up.png", Status: ant.UploadUploading, Percent: 40},
		{Name: "bad.png", Path: "/tmp/bad.png", Status: ant.UploadError, Error: "网络中断"},
	}
	files := ui.NewSignalFunc(seed, slices.Equal)
	picks, changes, sideCalls := 0, 0, 0
	tt := uploadActionsTester(460, 360, files,
		ant.UploadPictureCard(),
		ant.UploadShowUploadList(false),
		ant.UploadOnPreview(func(ant.UploadFile) { sideCalls++ }),
		ant.UploadOnDownload(func(ant.UploadFile) { sideCalls++ }),
		ant.UploadOnRemove(func(ant.UploadFile) bool { sideCalls++; return true }),
		ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		ant.UploadOpenDialog(func() []string { picks++; return []string{"/tmp/new.png"} }),
	)
	defer tt.Close()
	// 初始隐藏画面（未点击，无焦点环 / 悬停）与空卡片列表对比。
	initialHidden := tt.Image()

	if !uploadGuardHasButton(tt, dl.UploadClick) {
		t.Fatal("隐藏图片卡片列表后「+」上传格仍应保留")
	}
	for _, s := range seed {
		for _, label := range []string{
			uploadGuardPreviewLabel(s.Name), uploadGuardDownloadLabel(s.Name), uploadGuardRemoveLabel(s.Name),
		} {
			if uploadGuardHasButton(tt, label) {
				t.Errorf("隐藏图片卡片后不应有无障碍按钮 %q", label)
			}
		}
	}
	for _, gone := range []string{"40%", "网络中断", dl.UploadError, dl.UploadRemove, "cover.…"} {
		if tt.HasText(gone) {
			t.Errorf("隐藏图片卡片后不应渲染 %q", gone)
		}
	}

	uploadGuardClickButton(t, tt, dl.UploadClick)
	uploadActionsSettle(tt)
	if picks != 1 || len(files.Peek()) != 4 || changes != 1 {
		t.Errorf("隐藏图片卡片后仍应可添加：picks=%d files=%d changes=%d", picks, len(files.Peek()), changes)
	}
	if uploadGuardHasButton(tt, uploadGuardRemoveLabel("new.png")) {
		t.Error("隐藏图片卡片后新增文件不应渲染文件格 / 移除按钮")
	}
	if sideCalls != 0 {
		t.Errorf("隐藏图片卡片不应触发预览/下载/移除回调：sideCalls=%d", sideCalls)
	}

	empty := ui.NewSignalFunc([]ant.UploadFile{}, slices.Equal)
	ttEmpty := uploadActionsTester(460, 360, empty, ant.UploadPictureCard(), ant.UploadShowUploadList(false))
	defer ttEmpty.Close()
	if d := uiuxDiff(initialHidden, ttEmpty.Image()); d != 0 {
		t.Errorf("隐藏图片卡片后带文件与空列表画面相差 %d 像素，want 0（不得残留空白）", d)
	}
}

// TestUploadShowUploadListKeepsMaxCount：隐藏列表后 maxCount 仍按全部文件计数
// （含隐藏文件）：列表已满拖放区仍禁用且点击不选文件；部分占满时仍可添加，
// 添加至满额后立即禁用；图片卡片已满时「+」格仍隐藏，未满仍可添加。
func TestUploadShowUploadListKeepsMaxCount(t *testing.T) {
	dl := ant.DefaultLocale()

	t.Run("list full hidden zone disabled", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{{Name: "a.png", Path: "/tmp/a.png"}}, slices.Equal)
		picks, changes := 0, 0
		tt := uploadActionsTester(620, 300, files,
			ant.UploadShowUploadList(false),
			ant.UploadMaxCount(1),
			ant.UploadOpenDialog(func() []string { picks++; return []string{"/tmp/b.png"} }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		defer tt.Close()
		info, ok := tt.AccessByRole(ui.RoleButton, dl.UploadHint)
		if !ok {
			t.Fatal("隐藏列表后拖放区应保留")
		}
		if !info.Disabled {
			t.Error("隐藏列表且文件数达 maxCount 时拖放区应报告 disabled")
		}
		rect, ok := tt.Find(dl.UploadHint)
		if !ok {
			t.Fatal("未找到拖放区提示")
		}
		tt.ClickAt(rect.Center())
		tt.Frame()
		if picks != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("隐藏列表已满时点击不应选文件/改列表：picks=%d changes=%d files=%v", picks, changes, files.Peek())
		}
	})

	t.Run("list hidden count updates after add", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{{Name: "a.png", Path: "/tmp/a.png"}}, slices.Equal)
		picks, changes := 0, 0
		tt := uploadActionsTester(620, 300, files,
			ant.UploadShowUploadList(false),
			ant.UploadMaxCount(2),
			ant.UploadOpenDialog(func() []string { picks++; return []string{"/tmp/b.png"} }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		defer tt.Close()
		if info, ok := tt.AccessByRole(ui.RoleButton, dl.UploadHint); !ok || info.Disabled {
			t.Fatalf("未满时隐藏列表拖放区应存在且可用：ok=%v disabled=%v", ok, info.Disabled)
		}
		uploadGuardClickHint(t, tt)
		uploadActionsSettle(tt)
		if picks != 1 || changes != 1 || len(files.Peek()) != 2 || tt.HasExactText("b.png") {
			t.Errorf("隐藏列表未满时应可添加且仍隐藏：picks=%d changes=%d files=%v", picks, changes, files.Peek())
		}
		info, ok := tt.AccessByRole(ui.RoleButton, dl.UploadHint)
		if !ok || !info.Disabled {
			t.Errorf("隐藏列表添加至 maxCount 后拖放区应变 disabled：ok=%v disabled=%v", ok, info.Disabled)
		}
		rect, _ := tt.Find(dl.UploadHint)
		tt.ClickAt(rect.Center())
		tt.Frame()
		if picks != 1 || len(files.Peek()) != 2 {
			t.Errorf("已达 maxCount 后再次点击应被拦截：picks=%d files=%d", picks, len(files.Peek()))
		}
	})

	t.Run("picture card maxCount hides add tile", func(t *testing.T) {
		full := ui.NewSignalFunc([]ant.UploadFile{{Name: "a.png", Path: "/tmp/a.png"}}, slices.Equal)
		ttFull := uploadActionsTester(460, 300, full,
			ant.UploadPictureCard(), ant.UploadShowUploadList(false), ant.UploadMaxCount(1))
		if uploadGuardHasButton(ttFull, dl.UploadClick) {
			t.Error("图片卡片已满且隐藏列表时「+」格仍应隐藏")
		}
		ttFull.Close()

		open := ui.NewSignalFunc([]ant.UploadFile{{Name: "a.png", Path: "/tmp/a.png"}}, slices.Equal)
		picks, changes := 0, 0
		ttOpen := uploadActionsTester(460, 300, open,
			ant.UploadPictureCard(),
			ant.UploadShowUploadList(false),
			ant.UploadMaxCount(2),
			ant.UploadOpenDialog(func() []string { picks++; return []string{"/tmp/b.png"} }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		defer ttOpen.Close()
		if !uploadGuardHasButton(ttOpen, dl.UploadClick) {
			t.Fatal("图片卡片未满且隐藏列表时「+」格应保留")
		}
		uploadGuardClickButton(t, ttOpen, dl.UploadClick)
		uploadActionsSettle(ttOpen)
		if picks != 1 || changes != 1 || len(open.Peek()) != 2 || uploadGuardHasButton(ttOpen, dl.UploadClick) {
			t.Errorf("图片卡片隐藏列表添加至满额后应隐藏「+」格：picks=%d changes=%d files=%d add=%v",
				picks, changes, len(open.Peek()), uploadGuardHasButton(ttOpen, dl.UploadClick))
		}
	})
}

// TestUploadShowUploadListRebuildShowsExistingFiles：显隐是构建期 Option；
// 用同一 files 信号重建 Upload 时，重新显示能正确呈现已有文件及按钮，再次
// 隐藏后新增仍会写入信号并在之后的重建中显示（列表 / 图片卡片）。
func TestUploadShowUploadListRebuildShowsExistingFiles(t *testing.T) {
	dl := ant.DefaultLocale()

	t.Run("list rebuild", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{{Name: "a.png", Path: "/tmp/a.png"}}, slices.Equal)
		changes := 0
		hidden := uploadActionsTester(620, 300, files,
			ant.UploadShowUploadList(false),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		if hidden.HasExactText("a.png") || uploadGuardHasButton(hidden, uploadGuardRemoveLabel("a.png")) {
			t.Error("重建前隐藏态不应渲染已有文件")
		}
		hidden.Close()

		shown := uploadActionsTester(620, 300, files, ant.UploadShowUploadList(true),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		if !shown.HasExactText("a.png") || !uploadGuardHasButton(shown, uploadGuardRemoveLabel("a.png")) {
			t.Fatal("重建为显示后应呈现同一信号中的已有文件与移除按钮")
		}
		uploadActionsSettle(shown)
		uploadGuardClickButton(t, shown, uploadGuardRemoveLabel("a.png"))
		uploadActionsSettle(shown)
		if len(files.Peek()) != 0 || changes != 1 {
			t.Errorf("重建显示后移除旧文件应生效：files=%v changes=%d", files.Peek(), changes)
		}
		shown.Close()

		hiddenAgain := uploadActionsTester(620, 300, files,
			ant.UploadShowUploadList(false),
			ant.UploadOpenDialog(func() []string { return []string{"/tmp/b.png"} }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		if hiddenAgain.HasExactText("b.png") {
			t.Error("重新隐藏后初始空列表不应显示 b.png")
		}
		uploadGuardClickHint(t, hiddenAgain)
		uploadActionsSettle(hiddenAgain)
		if len(files.Peek()) != 1 || files.Peek()[0].Name != "b.png" || changes != 2 {
			t.Errorf("隐藏态重建后添加应写入信号：files=%v changes=%d", files.Peek(), changes)
		}
		if hiddenAgain.HasExactText("b.png") {
			t.Error("隐藏态新增文件不应渲染")
		}
		hiddenAgain.Close()

		finalShown := uploadActionsTester(620, 300, files)
		defer finalShown.Close()
		if !finalShown.HasExactText("b.png") || !uploadGuardHasButton(finalShown, uploadGuardRemoveLabel("b.png")) {
			t.Error("再次重建为默认显示后应呈现隐藏期间新增的 b.png 及移除按钮")
		}
	})

	t.Run("picture rebuild", func(t *testing.T) {
		seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		hidden := uploadActionsTester(460, 300, files, ant.UploadPictureCard(), ant.UploadShowUploadList(false))
		if hidden.HasText(dl.UploadRemove) || uploadGuardHasButton(hidden, uploadGuardRemoveLabel(seed.Name)) {
			t.Error("隐藏图片卡片不应渲染文件格")
		}
		if !uploadGuardHasButton(hidden, dl.UploadClick) {
			t.Error("隐藏图片卡片应保留「+」格")
		}
		hidden.Close()

		shown := uploadActionsTester(460, 300, files,
			ant.UploadPictureCard(),
			ant.UploadShowUploadList(true),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
		)
		if !uploadGuardHasButton(shown, seed.Name) || !uploadGuardHasButton(shown, uploadGuardPreviewLabel(seed.Name)) {
			t.Fatal("重建显示后图片卡片及其预览按钮应出现")
		}
		shown.Close()
	})
}

// TestUploadGuardsCombinedWithPreviewAndRemove：多个新 / 旧机制组合——多选 +
// beforeUpload 过滤（拒绝经 OnReject 一次汇报）+ 预览 / 下载按钮不触发移除 +
// OnRemove false 取消再重试允许 + OnChange 只随成功增删触发。
func TestUploadGuardsCombinedWithPreviewAndRemove(t *testing.T) {
	seed := ant.UploadFile{Name: "a.pdf", Path: "/tmp/a.pdf"}
	files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	allow := false
	var previews, downloads, removed, rejected []ant.UploadFile
	var snapshots [][]ant.UploadFile
	tt := uploadActionsTester(680, 360, files,
		ant.UploadMultiple(),
		ant.UploadBeforeUpload(func(f ant.UploadFile) bool { return !strings.HasPrefix(f.Name, "bad") }),
		ant.UploadOnReject(func(fs []ant.UploadFile) { rejected = append(rejected, fs...) }),
		ant.UploadOnPreview(func(f ant.UploadFile) { previews = append(previews, f) }),
		ant.UploadOnDownload(func(f ant.UploadFile) { downloads = append(downloads, f) }),
		ant.UploadOnRemove(func(f ant.UploadFile) bool {
			removed = append(removed, f)
			return allow
		}),
		ant.UploadOnChange(func(fs []ant.UploadFile) {
			snapshots = append(snapshots, append([]ant.UploadFile(nil), fs...))
		}),
		ant.UploadOpenDialog(func() []string { return []string{"/tmp/bad.pdf", "/tmp/b.pdf"} }),
	)
	defer tt.Close()

	uploadGuardClickHint(t, tt)
	uploadActionsSettle(tt)
	if got := uploadGuardNames(files.Peek()); !slices.Equal(got, []string{"a.pdf", "b.pdf"}) {
		t.Fatalf("组合添加后 files=%v，want [a.pdf b.pdf]", got)
	}
	if !slices.Equal(uploadGuardNames(rejected), []string{"bad.pdf"}) {
		t.Errorf("组合添加 rejected=%v，want [bad.pdf]", uploadGuardNames(rejected))
	}
	if len(snapshots) != 1 {
		t.Fatalf("组合添加应触发一次 OnChange，实际 %d", len(snapshots))
	}

	uploadGuardHover(t, tt, "b.pdf")
	uploadGuardClickButton(t, tt, uploadGuardPreviewLabel("b.pdf"))
	uploadGuardClickButton(t, tt, uploadGuardDownloadLabel("b.pdf"))
	if len(previews) != 1 || previews[0].Name != "b.pdf" ||
		len(downloads) != 1 || downloads[0].Name != "b.pdf" || len(removed) != 0 {
		t.Errorf("组合预览/下载异常：previews=%+v downloads=%+v removed=%+v", previews, downloads, removed)
	}
	uploadGuardClickButton(t, tt, uploadGuardRemoveLabel("b.pdf"))
	if len(removed) != 1 || removed[0].Name != "b.pdf" || len(files.Peek()) != 2 || len(snapshots) != 1 {
		t.Errorf("组合移除 false 应取消：removed=%+v files=%v snapshots=%d", removed, files.Peek(), len(snapshots))
	}
	allow = true
	uploadGuardHover(t, tt, "b.pdf")
	uploadGuardClickButton(t, tt, uploadGuardRemoveLabel("b.pdf"))
	uploadActionsSettle(tt)
	if got := uploadGuardNames(files.Peek()); !slices.Equal(got, []string{"a.pdf"}) {
		t.Errorf("组合允许移除后 files=%v，want [a.pdf]", got)
	}
	if len(snapshots) != 2 || !slices.Equal(uploadGuardNames(snapshots[1]), []string{"a.pdf"}) {
		t.Errorf("组合允许移除应新增一次 OnChange：snapshots=%v", snapshots)
	}
}
