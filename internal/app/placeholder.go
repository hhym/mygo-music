package app

import (
	"embed"
	"hash/fnv"
	"sort"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// 没有封面的专辑/节目，用这一套内置黑胶唱机图兜底。图按专辑身份（id + 名称）
// 取哈希选一张：同一本专辑每次看到的是同一张，不会每次刷新都重新洗牌。
//
//go:embed placeholder/covers
var placeholderFS embed.FS

var (
	placeholderOnce sync.Once
	placeholderBmp  []*ui.Bitmap
)

// placeholderCover returns the bundled turntable cover for seed, or nil if
// the embedded pictures failed to decode.
func placeholderCover(seed string) *ui.Bitmap {
	placeholderOnce.Do(func() {
		entries, _ := placeholderFS.ReadDir("placeholder/covers")
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if !e.IsDir() {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, n := range names {
			data, err := placeholderFS.ReadFile("placeholder/covers/" + n)
			if err != nil {
				continue
			}
			bmp, err := ui.DecodeBitmap(data)
			if err != nil {
				continue
			}
			placeholderBmp = append(placeholderBmp, bmp)
		}
	})
	if len(placeholderBmp) == 0 {
		return nil
	}
	h := fnv.New32a()
	h.Write([]byte(seed))
	return placeholderBmp[h.Sum32()%uint32(len(placeholderBmp))]
}

// seedOf joins the identity parts a placeholder cover is picked by.
func seedOf(parts ...string) string {
	return strings.Join(parts, "|")
}
