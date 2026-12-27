package antmobile

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type uiuxCollapseArrowMetric struct {
	w, h       int
	tipDelta   float64
	middleRows int
}

// uiuxCollapseArrowScan 只扫右端箭头区域（排除 #eee 底线，箭头 Light 色
// 较暗）。对每行像素求重心：在箭头横置近90°时，右尖“>”的中行重心比上下
// 开口行更靠右(tipDelta>0)，左尖“<”则相反。用于判定旋转方向而不依赖
// 旧像素截图。
func uiuxCollapseArrowScan(tt *ui.Tester) uiuxCollapseArrowMetric {
	img := tt.Image()
	b := img.Bounds()
	minX, maxX, minY, maxY := b.Max.X, -1, 43, -1
	rowSum, rowCnt := [43]int{}, [43]int{}
	for y := 0; y < 43 && y < b.Max.Y; y++ {
		for x := b.Max.X - 60; x < b.Max.X; x++ {
			p := img.RGBAAt(x, y)
			if p.R < 230 && p.G < 230 && p.B < 230 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
				rowSum[y] += x
				rowCnt[y]++
			}
		}
	}
	if maxX < 0 {
		return uiuxCollapseArrowMetric{}
	}
	midY := float64(minY+maxY) / 2
	midSum, midN, outerSum, outerN := 0, 0, 0, 0
	for y := minY; y <= maxY; y++ {
		if rowCnt[y] == 0 {
			continue
		}
		if math.Abs(float64(y)-midY) <= math.Max(1, float64(maxY-minY)/4) {
			midSum += rowSum[y]
			midN += rowCnt[y]
		} else {
			outerSum += rowSum[y]
			outerN += rowCnt[y]
		}
	}
	m := uiuxCollapseArrowMetric{w: maxX - minX + 1, h: maxY - minY + 1, middleRows: midN}
	if midN > 0 && outerN > 0 {
		m.tipDelta = float64(midSum)/float64(midN) - float64(outerSum)/float64(outerN)
	}
	return m
}

// TestUIUXMobileCollapseArrowDirection 对齐 antd collapse.css：
// .adm-collapse-arrow-active { transform: rotate(-180deg) }。MyGo Rotate
// 正角顺时针；旧 +180 在展开/收起中间朝左尖（实测 tipDelta约-3.3），
// 改为 -180 后同帧朝右尖（约+3.0/+4.0）。展开与收起都必须逆时针绕行，
// 终态仍分别是上/下箭头；这不是仅终态截图能发现的差异。
func TestUIUXMobileCollapseArrowDirection(t *testing.T) {
	active := ui.NewSignal(-1)
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			Collapse(active, []CollapseItem{
				{Title: "高级", Content: func() { ui.Text("内容") }},
			})
		})
	}, 390, 200)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	rest := uiuxCollapseArrowScan(tt)
	if rest.w < 10 || rest.h < 5 || math.Abs(rest.tipDelta) > 0.1 {
		t.Fatalf("收起静止的向下箭头应左右对称: %+v", rest)
	}
	bestSideFrame := func() uiuxCollapseArrowMetric {
		var best uiuxCollapseArrowMetric
		bestScore := -1
		for i := 0; i < 40; i++ {
			m := uiuxCollapseArrowScan(tt)
			if m.h > m.w {
				if score := m.h - m.w; score > bestScore {
					best, bestScore = m, score
				}
			}
			if !tt.Animating() {
				break
			}
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
		if tt.Animating() {
			t.Fatal("Collapse箭头旋转未停稳")
		}
		return best
	}
	if err := tt.Click("高级"); err != nil {
		t.Fatalf("展开点击失败: %v", err)
	}
	if active.Get() != 0 {
		t.Fatalf("展开后active=%d，want0", active.Get())
	}
	expandSide := bestSideFrame()
	if expandSide.h-expandSide.w < 2 || expandSide.middleRows == 0 {
		t.Fatalf("展开没有测到近90°的横置箭头中间帧: %+v", expandSide)
	}
	if expandSide.tipDelta <= 1 {
		t.Fatalf("展开箭头的中间帧应逆时针朝右尖(antd rotate(-180deg)): %+v", expandSide)
	}
	if err := tt.Click("高级"); err != nil {
		t.Fatalf("收起点击失败: %v", err)
	}
	if active.Get() != -1 {
		t.Fatalf("收起后active=%d，want-1", active.Get())
	}
	collapseSide := bestSideFrame()
	if collapseSide.h-collapseSide.w < 2 || collapseSide.middleRows == 0 {
		t.Fatalf("收起没有测到近90°的横置箭头中间帧: %+v", collapseSide)
	}
	if collapseSide.tipDelta <= 1 {
		t.Fatalf("收起箭头的中间帧也应逆时针朝右尖: %+v", collapseSide)
	}
	closed := uiuxCollapseArrowScan(tt)
	if math.Abs(closed.tipDelta) > 0.1 {
		t.Fatalf("收起终态应回到对称向下箭头: %+v", closed)
	}
}
