package services

import "testing"

func TestInferInventoryCategory(t *testing.T) {
	cases := map[string]string{
		"挂面":     "food/noodle",
		"农家鸡蛋 10 枚": "food/egg_dairy",
		"蓝月亮洗衣液":  "household/cleaning",
		"蓝牙键盘":    "electronics/computer",
		"拉格啤酒":    "food/drink",
		"儿童维生素C":  "health/medicine",
		"牛仔裤":     "clothing/bottom",
		"玄关柜":     "household/furniture",
		"书柜":       "household/furniture",
		"收纳箱":     "household/storage",
		"螺丝刀套装":   "tools",
		"三体（书）":    "books",
		"瑜伽垫":     "sports",
		"不明物品":    "",
	}
	for name, want := range cases {
		if got := inferInventoryCategory(name); got != want {
			t.Fatalf("%s → %q，期望 %q", name, got, want)
		}
	}
}
