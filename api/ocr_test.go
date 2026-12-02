package api

import (
	"reflect"
	"testing"
)

func TestSplitOCRDirective(t *testing.T) {
	cases := []struct {
		in      string
		text    string
		indexes []int
	}{
		{"ocr:2 帮我看看这张", "帮我看看这张", []int{2}},
		{"这是小票 ocr:1,3", "这是小票", []int{1, 3}},
		{"ocr：1 帮我记一下", "帮我记一下", []int{1}},
		{"ocr:1,1,2", "", []int{1, 2}},
		{"没有指令的图片描述", "没有指令的图片描述", nil},
		{"OCR:2", "", []int{2}},
	}
	for _, c := range cases {
		text, indexes := splitOCRDirective(c.in)
		if text != c.text {
			t.Fatalf("%q 文本不对: %q", c.in, text)
		}
		if !reflect.DeepEqual(indexes, c.indexes) {
			t.Fatalf("%q 序号不对: %v", c.in, indexes)
		}
	}
}
