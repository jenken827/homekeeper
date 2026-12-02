package services

import "strings"

// 库存分类规则（按关键字推断 category_path）
//
// 库存分类与记账分类是两套：记账关心「花了多少钱在餐饮上」，库存关心「柜子里还有没有挂面」。
// 这里只求「能分到大致类别」，不做词典穷举——猜错时用户可以在 App 里改。
//
// 规则按顺序匹配，先具体后笼统；`categoryRules` 里的顺序就是优先级。
var categoryRules = []struct {
	path     string
	keywords []string
}{
	{"food/noodle", []string{"挂面", "面条", "面", "意面", "拉面", "粉丝", "米粉", "方便面"}},
	{"food/staple", []string{"米", "大米", "面粉", "馒头", "面包", "燕麦", "杂粮"}},
	{"food/seasoning", []string{"油", "盐", "酱油", "醋", "糖", "酱", "料酒", "胡椒", "花椒", "味精", "蚝油"}},
	{"food/drink", []string{"啤酒", "可乐", "矿泉水", "饮料", "咖啡", "茶", "牛奶", "酸奶", "果汁", "酒"}},
	{"food/snack", []string{"薯片", "饼干", "巧克力", "坚果", "糖果", "零食"}},
	{"food/egg_dairy", []string{"鸡蛋", "蛋", "豆腐", "芝士", "黄油"}},
	{"food/meat", []string{"猪肉", "牛肉", "鸡肉", "排骨", "鱼", "虾", "火腿", "香肠"}},
	{"food/vegetable", []string{"菜", "西红柿", "土豆", "黄瓜", "白菜", "萝卜", "葱", "姜", "蒜", "蘑菇"}},
	{"food/fruit", []string{"苹果", "香蕉", "橙", "梨", "葡萄", "西瓜", "水果"}},
	{"food/frozen", []string{"速冻", "水饺", "汤圆", "冰淇淋"}},
	{"household/paper", []string{"纸巾", "抽纸", "卫生纸", "湿巾", "厨房纸"}},
	{"household/cleaning", []string{"洗洁精", "洗衣液", "洗衣粉", "消毒", "清洁", "垃圾袋", "洗碗"}},
	{"household/bath", []string{"洗发水", "沐浴露", "牙膏", "牙刷", "肥皂", "香皂", "护发"}},
	{"health/medicine", []string{"药", "感冒", "维生素", "创可贴", "口罩", "体温计"}},
	{"clothing/top", []string{"衬衫", "T恤", "卫衣", "毛衣", "外套", "羽绒服", "上衣"}},
	{"clothing/bottom", []string{"裤", "牛仔裤", "短裤", "裙子"}},
	{"clothing/underwear", []string{"内衣", "袜", "内裤", "睡衣"}},
	{"clothing/shoes", []string{"鞋", "靴", "拖鞋", "运动鞋"}},
	{"electronics/computer", []string{"键盘", "鼠标", "显示器", "硬盘", "内存", "电脑", "笔记本"}},
	{"electronics/phone", []string{"手机", "充电", "数据线", "耳机", "充电宝", "保护壳"}},
	{"electronics/home", []string{"路由器", "插座", "灯泡", "电视", "风扇", "加湿器"}},
	{"kitchen/utensil", []string{"锅", "碗", "盘", "筷子", "刀", "菜板", "保鲜盒", "杯子"}},
	{"stationery", []string{"笔", "本子", "打印纸", "胶带", "订书"}},
	{"pet/food", []string{"猫粮", "狗粮", "猫砂", "罐头"}},
}

// inferInventoryCategory 按物品名猜分类；猜不出返回空串（前端显示「未分类」，不要瞎填）
func inferInventoryCategory(name string) string {
	lower := strings.ToLower(strings.TrimSpace(name))
	if lower == "" {
		return ""
	}
	for _, rule := range categoryRules {
		for _, keyword := range rule.keywords {
			if strings.Contains(lower, strings.ToLower(keyword)) {
				return rule.path
			}
		}
	}
	return ""
}
