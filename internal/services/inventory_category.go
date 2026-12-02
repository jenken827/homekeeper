package services

import (
	"strings"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/llog"
)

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
	{"household/furniture", []string{"柜", "桌", "椅子", "沙发", "床", "书柜", "鞋柜", "茶几", "架子", "置物"}},
	{"household/storage", []string{"收纳", "整理箱", "储物", "挂钩", "衣架"}},
	{"household/decor", []string{"装饰", "摆件", "花瓶", "挂画", "相框", "地毯", "窗帘", "香薰"}},
	{"tools", []string{"螺丝刀", "锤", "扳手", "电钻", "卷尺", "钳", "梯子", "工具"}},
	{"books", []string{"书", "杂志", "绘本", "教材"}},
	{"sports", []string{"瑜伽", "哑铃", "球", "跳绳", "跑鞋", "球拍", "护具"}},
	{"toys", []string{"玩具", "积木", "拼图", "娃娃"}},
	{"baby", []string{"尿不湿", "奶粉", "奶瓶", "婴儿", "湿纸巾"}},
	{"electronics/computer", []string{"键盘", "鼠标", "显示器", "硬盘", "内存", "电脑", "笔记本"}},
	{"electronics/phone", []string{"手机", "充电", "数据线", "耳机", "充电宝", "保护壳"}},
	{"electronics/home", []string{"路由器", "插座", "灯泡", "电视", "风扇", "加湿器"}},
	{"kitchen/utensil", []string{"锅", "碗", "盘", "筷子", "刀", "菜板", "保鲜盒", "杯子"}},
	{"stationery", []string{"笔", "本子", "打印纸", "胶带", "订书"}},
	{"pet/food", []string{"猫粮", "狗粮", "猫砂", "罐头"}},
}

// 组级兜底：叶子规则没命中时再按这些更宽的词归类
//
// 有兜底才不会出现「柜子、螺丝刀、书」这种明显该有分类的东西落在未分类里。
var categoryGroupRules = []struct {
	path     string
	keywords []string
}{
	{"household/furniture", []string{"柜", "桌", "椅", "床", "沙发", "架"}},
	{"household", []string{"家居", "日用", "打扫", "收纳", "装饰", "摆件", "窗帘", "地垫"}},
	{"kitchen/utensil", []string{"厨", "碗", "盘", "锅", "刀叉", "餐具"}},
	{"electronics", []string{"电子", "数码", "充电", "电池", "电器"}},
	{"clothing", []string{"衣服", "衣", "裤", "裙", "帽", "围巾", "手套"}},
	{"health", []string{"保健", "护理", "医", "药"}},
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
	for _, rule := range categoryGroupRules {
		for _, keyword := range rule.keywords {
			if strings.Contains(lower, strings.ToLower(keyword)) {
				return rule.path
			}
		}
	}
	return ""
}

// BackfillInventoryCategories 启动时给「分类还是空」的物品补一次分类
//
// 规则表会随使用不断补词（比如最早没有「柜子」），补完以后老数据不该还挂在未分类。
// 只填空的，不覆盖用户手动改过的分类。
func BackfillInventoryCategories() {
	rows, err := db.InventoryItemListAll()
	if err != nil {
		llog.L().Warnf("扫描库存分类失败: %v", err)
		return
	}
	var filled int
	for _, row := range rows {
		if row.Id == nil || row.Name == nil {
			continue
		}
		if row.CategoryPath != nil && strings.TrimSpace(*row.CategoryPath) != "" {
			continue
		}
		path := inferInventoryCategory(*row.Name)
		if path == "" {
			continue
		}
		if err := db.InventoryItemSetCategory(*row.Id, path); err != nil {
			continue
		}
		filled++
	}
	if filled > 0 {
		llog.L().Infof("已为 %d 件物品补上分类", filled)
	}
}
