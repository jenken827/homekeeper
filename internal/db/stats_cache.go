package db

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// statsCache 统计数据内存缓存
var statsCache = &sync.Map{}

// cacheItem 缓存项
type cacheItem struct {
	Data      interface{}
	ExpiresAt time.Time
}

const cacheTTL = 5 * time.Minute

// cacheKey 生成缓存键: prefix:scopeKey:year:month[:extra]
//
// scopeKey 个人是 `u<userId>`、家庭是 `f<familyId>`：家庭账只算一份，
// 成员之间共享缓存，也只需要在家庭数据变更时失效一次。
func cacheKey(scopeKey string, prefix string, year, month int, extra ...interface{}) string {
	key := fmt.Sprintf("%s:%s:%d:%d", prefix, scopeKey, year, month)
	for _, e := range extra {
		key += fmt.Sprintf(":%v", e)
	}
	return key
}

// getCache 获取缓存
func getCache(key string) (interface{}, bool) {
	val, ok := statsCache.Load(key)
	if !ok {
		return nil, false
	}
	item := val.(*cacheItem)
	if time.Now().After(item.ExpiresAt) {
		statsCache.Delete(key)
		return nil, false
	}
	return item.Data, true
}

// setCache 设置缓存
func setCache(key string, data interface{}) {
	statsCache.Store(key, &cacheItem{
		Data:      data,
		ExpiresAt: time.Now().Add(cacheTTL),
	})
}

// ClearUserStatsCache 清除某用户的全部统计缓存（删除用户/清理其数据时调用）
func ClearUserStatsCache(userId string) {
	// 缓存键形如 `<prefix>:u<userId>:<year>:<month>[:...]`，用两侧冒号精确定位用户段，
	// 避免 userId 为 "1" 时误删 "11" 的缓存
	clearStatsCacheByMarker(":u" + userId + ":")
}

// ClearFamilyStatsCache 清除某个家庭的统计缓存（解散家庭/成员数据变化时调用）
func ClearFamilyStatsCache(familyId uint32) {
	clearStatsCacheByMarker(":f" + fmt.Sprintf("%d", familyId) + ":")
}

// ClearAllStatsCache 清空全部缓存（家庭解散等大范围数据变更时调用）
func ClearAllStatsCache() {
	statsCache.Range(func(key, _ interface{}) bool {
		statsCache.Delete(key)
		return true
	})
}

func clearStatsCacheByMarker(marker string) {
	statsCache.Range(func(key, _ interface{}) bool {
		if keyStr, ok := key.(string); ok && strings.Contains(keyStr, marker) {
			statsCache.Delete(key)
		}
		return true
	})
}

// InvalidateStatsCache 使某个作用域的统计缓存失效（交易增删改时调用）
func InvalidateStatsCache(scope DataScope, txDate time.Time) {
	year := txDate.Year()
	month := int(txDate.Month())

	// 需要失效的 key 前缀列表（不含 type 后缀）
	prefixes := []string{
		fmt.Sprintf("summary:%s:%d:%d", scope.StatsKey(), year, month),
		fmt.Sprintf("summary:%s:%d:0", scope.StatsKey(), year),
		fmt.Sprintf("catStats:%s:%d:%d", scope.StatsKey(), year, month),
		fmt.Sprintf("catStats:%s:%d:0", scope.StatsKey(), year),
		fmt.Sprintf("accStats:%s:%d:%d", scope.StatsKey(), year, month),
		fmt.Sprintf("accStats:%s:%d:0", scope.StatsKey(), year),
		fmt.Sprintf("tagStats:%s:%d:%d", scope.StatsKey(), year, month),
		fmt.Sprintf("tagStats:%s:%d:0", scope.StatsKey(), year),
		fmt.Sprintf("batch:%s:%d:%d", scope.StatsKey(), year, month),
		fmt.Sprintf("batch:%s:%d:0", scope.StatsKey(), year),
	}

	// 遍历 sync.Map 删除所有匹配前缀的 key（batch 缓存 key 带有 categoryStatsType 后缀）
	statsCache.Range(func(key, _ interface{}) bool {
		keyStr := key.(string)
		for _, prefix := range prefixes {
			if keyStr == prefix || len(keyStr) > len(prefix) && keyStr[:len(prefix)+1] == prefix+":" {
				statsCache.Delete(key)
				break
			}
		}
		return true
	})
}

// InvalidateTransactionStats 失效一笔流水影响到的统计缓存
//
// 记账人本人的私有统计要失效；流水涉及的共享账户，所在家庭的统计也要失效。
// 账户查询走调用方的事务，避免事务开着时再用全局连接自锁（见 排错记录 §4.7）。
func InvalidateTransactionStats(tx *gorm.DB, userId string, accountIds []uint32, txDate time.Time) {
	scopes := []DataScope{PrivateScope(userId)}
	if len(accountIds) > 0 {
		var rows []struct{ FamilyId *uint32 }
		if err := tx.Model(&entity.AssetAccountORM{}).Select("family_id").
			Where("id IN ?", accountIds).Find(&rows).Error; err == nil {
			seen := make(map[uint32]bool, len(rows))
			for _, row := range rows {
				if row.FamilyId == nil || *row.FamilyId == 0 || seen[*row.FamilyId] {
					continue
				}
				seen[*row.FamilyId] = true
				scopes = append(scopes, FamilyScope(*row.FamilyId))
			}
		}
	}
	for _, scope := range scopes {
		InvalidateStatsCache(scope, txDate)
	}
}

// CachedTransactionSummary 带缓存的月度收支汇总
func CachedTransactionSummary(scope DataScope, year, month int) (income, expense int64, err error) {
	key := cacheKey(scope.StatsKey(), "summary", year, month)
	if data, ok := getCache(key); ok {
		result := data.(*summaryResult)
		return result.income, result.expense, nil
	}

	income, expense, err = TransactionSummaryScoped(scope, year, month, nil, nil)
	if err != nil {
		return 0, 0, err
	}

	setCache(key, &summaryResult{income: income, expense: expense})
	return income, expense, nil
}

type summaryResult struct {
	income  int64
	expense int64
}

// CachedTransactionCategoryStats 带缓存的分类统计
func CachedTransactionCategoryStats(scope DataScope, year, month int, transactionType native.TransactionType) ([]*native.CategoryStat, error) {
	key := cacheKey(scope.StatsKey(), "catStats", year, month, transactionType)
	if data, ok := getCache(key); ok {
		return data.([]*native.CategoryStat), nil
	}

	stats, err := TransactionCategoryStatsScoped(scope, year, month, transactionType, nil, nil)
	if err != nil {
		return nil, err
	}

	setCache(key, stats)
	return stats, nil
}

// CachedTransactionAssetAccountStats 带缓存的资产账户统计
func CachedTransactionAssetAccountStats(scope DataScope, year, month int, transactionType *native.TransactionType) ([]*native.AssetAccountStat, error) {
	key := cacheKey(scope.StatsKey(), "accStats", year, month, transactionType)
	if data, ok := getCache(key); ok {
		return data.([]*native.AssetAccountStat), nil
	}

	stats, err := TransactionAssetAccountStatsScoped(scope, year, month, transactionType, nil, nil)
	if err != nil {
		return nil, err
	}

	setCache(key, stats)
	return stats, nil
}

// TransactionStatsBatch 批量查询统计（一次返回 summary + categoryStats + accountStats + tagStats）
func TransactionStatsBatch(scope DataScope, year, month int, categoryStatsType native.TransactionType, customStart, customEnd *time.Time) (*native.TransactionStatsBatchRespData, error) {
	key := cacheKey(scope.StatsKey(), "batch", year, month, categoryStatsType, customStart, customEnd)
	if data, ok := getCache(key); ok {
		return data.(*native.TransactionStatsBatchRespData), nil
	}

	income, expense, err := TransactionSummaryScoped(scope, year, month, customStart, customEnd)
	if err != nil {
		return nil, err
	}

	catStats, err := TransactionCategoryStatsScoped(scope, year, month, categoryStatsType, customStart, customEnd)
	if err != nil {
		return nil, err
	}

	accStats, err := TransactionAssetAccountStatsScoped(scope, year, month, &categoryStatsType, customStart, customEnd)
	if err != nil {
		return nil, err
	}

	tagStats, err := TransactionTagStatsScoped(scope, year, month, &categoryStatsType, customStart, customEnd)
	if err != nil {
		return nil, err
	}

	balance := income - expense
	result := &native.TransactionStatsBatchRespData{
		Summary: &native.TransactionSummaryRespData{
			TotalIncome:  &income,
			TotalExpense: &expense,
			Balance:      &balance,
		},
		CategoryStats: catStats,
		AccountStats:  accStats,
		TagStats:      tagStats,
	}

	setCache(key, result)
	return result, nil
}
