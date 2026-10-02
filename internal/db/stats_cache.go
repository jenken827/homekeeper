package db

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"jenken827.com/jenken827/money-tracker/proto/gen/native"
)

// statsCache 统计数据内存缓存
var statsCache = &sync.Map{}

// cacheItem 缓存项
type cacheItem struct {
	Data      interface{}
	ExpiresAt time.Time
}

const cacheTTL = 5 * time.Minute

// cacheKey 生成缓存键: userId:year:month:type
func cacheKey(userId string, prefix string, year, month int, extra ...interface{}) string {
	key := fmt.Sprintf("%s:%s:%d:%d", prefix, userId, year, month)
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
	// 缓存键形如 `<prefix>:<userId>:<year>:<month>[:...]`，用两侧冒号精确定位用户段，
	// 避免 userId 为 "1" 时误删 "11" 的缓存
	marker := ":" + userId + ":"
	statsCache.Range(func(key, _ interface{}) bool {
		if keyStr, ok := key.(string); ok && strings.Contains(keyStr, marker) {
			statsCache.Delete(key)
		}
		return true
	})
}

// InvalidateStatsCache 使用户的统计缓存失效（交易增删改时调用）
func InvalidateStatsCache(userId string, txDate time.Time) {
	year := txDate.Year()
	month := int(txDate.Month())

	// 需要失效的 key 前缀列表（不含 type 后缀）
	prefixes := []string{
		fmt.Sprintf("summary:%s:%d:%d", userId, year, month),
		fmt.Sprintf("summary:%s:%d:0", userId, year),
		fmt.Sprintf("catStats:%s:%d:%d", userId, year, month),
		fmt.Sprintf("catStats:%s:%d:0", userId, year),
		fmt.Sprintf("accStats:%s:%d:%d", userId, year, month),
		fmt.Sprintf("accStats:%s:%d:0", userId, year),
		fmt.Sprintf("tagStats:%s:%d:%d", userId, year, month),
		fmt.Sprintf("tagStats:%s:%d:0", userId, year),
		fmt.Sprintf("batch:%s:%d:%d", userId, year, month),
		fmt.Sprintf("batch:%s:%d:0", userId, year),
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

// CachedTransactionSummary 带缓存的月度收支汇总
func CachedTransactionSummary(userId string, year, month int) (income, expense int64, err error) {
	key := cacheKey(userId, "summary", year, month)
	if data, ok := getCache(key); ok {
		result := data.(*summaryResult)
		return result.income, result.expense, nil
	}

	income, expense, err = TransactionSummary(userId, year, month, nil, nil)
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
func CachedTransactionCategoryStats(userId string, year, month int, transactionType native.TransactionType) ([]*native.CategoryStat, error) {
	key := cacheKey(userId, "catStats", year, month, transactionType)
	if data, ok := getCache(key); ok {
		return data.([]*native.CategoryStat), nil
	}

	stats, err := TransactionCategoryStats(userId, year, month, transactionType, nil, nil)
	if err != nil {
		return nil, err
	}

	setCache(key, stats)
	return stats, nil
}

// CachedTransactionAssetAccountStats 带缓存的资产账户统计
func CachedTransactionAssetAccountStats(userId string, year, month int, transactionType *native.TransactionType) ([]*native.AssetAccountStat, error) {
	key := cacheKey(userId, "accStats", year, month, transactionType)
	if data, ok := getCache(key); ok {
		return data.([]*native.AssetAccountStat), nil
	}

	stats, err := TransactionAssetAccountStats(userId, year, month, transactionType, nil, nil)
	if err != nil {
		return nil, err
	}

	setCache(key, stats)
	return stats, nil
}

// TransactionStatsBatch 批量查询统计（一次返回 summary + categoryStats + accountStats + tagStats）
func TransactionStatsBatch(userId string, year, month int, categoryStatsType native.TransactionType, customStart, customEnd *time.Time) (*native.TransactionStatsBatchRespData, error) {
	key := cacheKey(userId, "batch", year, month, categoryStatsType, customStart, customEnd)
	if data, ok := getCache(key); ok {
		return data.(*native.TransactionStatsBatchRespData), nil
	}

	income, expense, err := TransactionSummary(userId, year, month, customStart, customEnd)
	if err != nil {
		return nil, err
	}

	catStats, err := TransactionCategoryStats(userId, year, month, categoryStatsType, customStart, customEnd)
	if err != nil {
		return nil, err
	}

	accStats, err := TransactionAssetAccountStats(userId, year, month, &categoryStatsType, customStart, customEnd)
	if err != nil {
		return nil, err
	}

	tagStats, err := TransactionTagStats(userId, year, month, &categoryStatsType, customStart, customEnd)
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
