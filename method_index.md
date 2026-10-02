# 后端方法索引

*(新增公共方法时请在此记录，方便复用)*

## Database 层 (`internal/db`)

### `db.go`
- `Init() error` - 初始化数据库连接，执行 autoMigrate 和 createIndexes
- `GetDB() *gorm.DB` - 获取数据库实例，供服务层创建组合事务
- `autoMigrate() error` - 自动迁移所有 ORM 模型表结构（含 users）
- `migrateAssetAccountBalance()` - 迁移资产账户余额（从旧版 initial_balance 计算收入/支出）
- `createIndexes() error` - 创建数据库索引（transactions 4 个 + transaction_tags 2 个）

### `user.go`
- `UserCreate(u *native.UserORM) error` - 创建用户
- `UserGetByUsername(username string) (*native.UserORM, error)` - 按用户名查询用户
- `UserGetById(id uint32) (*native.UserORM, error)` - 按 ID 查询用户
- `UserCount() (int64, error)` - 用户总数
- `UserUpdatePassword(id uint32, passwordHash string) error` - 更新密码哈希并把 token_version +1（使旧 token 失效）
- `UserTokenVersion(id uint32) (uint32, error)` - 读取 token_version（NULL 视为 0），供鉴权中间件比对
- `UserDelete(id uint32) error` - 删除用户（硬删除，删除后可复用同名用户名）
- `UserPurgeData(userId string) (map[string]int64, error)` - 事务内硬删除该用户的全部业务数据（7 张业务表 + 两张标签关联表，含软删除行），返回各表行数并清空其统计缓存
- `AdoptLegacyData(newUserId uint32) (int64, error)` - 把不属于任何现存用户的 user_id 历史数据改挂到指定用户（含软删除行），返回改挂行数

### `transaction.go`
- `TransactionCreate(t *native.TransactionORM, tagIds []uint32) error` - 创建交易记录，同步更新账户余额，关联标签并失效统计缓存
- `TransactionCreateTx(tx *gorm.DB, t *native.TransactionORM, tagIds []uint32) error` - 创建交易记录（使用指定事务），供组合事务调用
- `TransactionUpdate(t *native.TransactionORM, tagIds []uint32) error` - 更新交易记录，处理余额反向/正向更新、标签变更并失效统计缓存
- `TransactionUpdateTx(tx *gorm.DB, t *native.TransactionORM, newTagIds []uint32) error` - 更新交易记录（使用指定事务），供组合事务调用
- `TransactionDelete(id uint32, userId string) error` - 软删除交易记录，反向更新账户余额，清理标签关联并失效统计缓存
- `TransactionDeleteTx(tx *gorm.DB, id uint32, userId string) error` - 删除交易记录（使用指定事务），供组合事务调用
- `TransactionGetById(id uint32, userId string) (*native.TransactionORM, error)` - 根据 ID 和 userId 查询交易详情
- `TransactionList(userId string, startDate, endDate *time.Time, transactionType *native.TransactionType, categoryId, assetAccountId *uint32, tagIds []uint32, page, pageSize int) ([]*native.TransactionORM, int64, error)` - 分页查询交易列表
- `TransactionSummary(userId string, year, month int) (income, expense int64, err error)` - 按年月统计总收入/总支出
- `TransactionCategoryStats(userId string, year, month int, transactionType native.TransactionType) ([]*native.CategoryStat, error)` - 按分类统计收支金额
- `TransactionAssetAccountStats(userId string, year, month int) ([]*native.AssetAccountStat, error)` - 按资产账户统计支出金额
- `TransactionTagStats(userId string, year, month int, transactionType *native.TransactionType) ([]*native.TagStat, error)` - 按标签统计收支金额
- `GetTransactionTagIds(transactionId uint32) ([]uint32, error)` - 获取交易的标签ID列表

### `category.go`
- `CategoryCreate(c *native.CategoryORM) error` - 创建分类
- `CategoryList(userId string, categoryType *native.TransactionType, page, pageSize int) ([]*native.CategoryORM, int64, error)` - 查询用户分类列表（含系统分类，支持分页）
- `CategoryGetById(id uint32, userId string) (*native.CategoryORM, error)` - 根据 ID 查询分类
- `CategoryGetByName(name string, categoryType native.TransactionType) (*native.CategoryORM, error)` - 根据名称和类型查询分类
- `CategoryUpdate(c *native.CategoryORM) error` - 更新分类名称/图标
- `CategoryDelete(id uint32, userId string) error` - 删除非系统分类

### `asset_account.go`
- `AssetAccountCreate(a *native.AssetAccountORM) error` - 创建资产账户
- `AssetAccountList(userId string, page, pageSize int) ([]*native.AssetAccountORM, int64, error)` - 查询用户资产账户列表
- `AssetAccountGetById(id uint32, userId string) (*native.AssetAccountORM, error)` - 根据 ID 查询资产账户
- `AssetAccountUpdate(a *native.AssetAccountORM) error` - 更新资产账户
- `AssetAccountDelete(id uint32, userId string) error` - 软删除资产账户
- `AssetAccountApplyTransaction(tx *gorm.DB, accountId uint32, txType int32, amount int64, isReverse bool) error` - 应用交易对账户余额的影响（增减 current_balance/income/expense），必须在事务内调用
- `AssetAccountSummary(userId string) (totalAssets, totalIncome, totalExpense int64, accounts []*native.AssetAccountStatItem, err error)` - 资产账户汇总统计（直接查表，含各账户收支明细）

### `tag.go`
- `TagCreate(t *native.TagORM) error` - 创建标签
- `TagGetByName(name, userId string) (*native.TagORM, error)` - 根据名称查询标签
- `TagGetById(id uint32, userId string) (*native.TagORM, error)` - 根据 ID 查询标签
- `TagList(userId string, keyword string, page, pageSize int) ([]*native.TagORM, int64, error)` - 查询用户标签列表（支持关键词搜索和分页）
- `TagDelete(id uint32, userId string) error` - 软删除标签
- `TagIncrementUsage(tagIds []uint32) error` - 增加标签使用次数
- `TagDecrementUsage(tagIds []uint32) error` - 减少标签使用次数

### `borrow_lend.go`
- `BorrowLendCreate(b *native.BorrowLendORM) error` - 创建借贷记录
- `BorrowLendCreateTx(tx *gorm.DB, b *native.BorrowLendORM) error` - 创建借贷记录（使用指定事务）
- `BorrowLendList(userId string, borrowLendType *native.BorrowLendType, isReturned *bool, page, pageSize int) ([]*native.BorrowLendORM, int64, error)` - 查询借贷记录列表
- `BorrowLendGetById(id uint32, userId string) (*native.BorrowLendORM, error)` - 根据 ID 查询借贷记录
- `BorrowLendUpdate(b *native.BorrowLendORM) error` - 更新借贷记录
- `BorrowLendUpdateTx(tx *gorm.DB, b *native.BorrowLendORM) error` - 更新借贷记录（使用指定事务）
- `BorrowLendDelete(id uint32, userId string) error` - 删除借贷记录
- `BorrowLendDeleteTx(tx *gorm.DB, id uint32, userId string) error` - 删除借贷记录（使用指定事务）
- `BorrowLendSetReturned(id uint32, userId string, isReturned bool) error` - 设置归还状态
- `BorrowLendSetReturnedTx(tx *gorm.DB, id uint32, userId string, isReturned bool) error` - 设置归还状态（使用指定事务）
- `BorrowLendSetTransactionId(id uint32, transactionId uint32) error` - 设置关联交易ID
- `BorrowLendSetTransactionIdTx(tx *gorm.DB, id uint32, transactionId uint32) error` - 设置关联交易ID（使用指定事务）
- `BorrowLendSetReturnTransactionId(id uint32, transactionId uint32) error` - 设置归还交易ID
- `BorrowLendSetReturnTransactionIdTx(tx *gorm.DB, id uint32, transactionId uint32) error` - 设置归还交易ID（使用指定事务）
- `BorrowLendSummary(userId string) (lendOut, borrowed int64, err error)` - 借贷汇总（未归还的出借/借入总额）

### `recurring_task.go`
- `RecurringTaskCreate(r *native.RecurringTaskORM, tagIds []uint32) error` - 创建周期性记账任务（事务内创建任务+关联标签）
- `RecurringTaskList(userId string, page, pageSize int) ([]*native.RecurringTaskORM, int64, error)` - 查询周期性任务列表
- `RecurringTaskGetById(id uint32, userId string) (*native.RecurringTaskORM, error)` - 根据 ID 查询周期性任务
- `RecurringTaskUpdate(r *native.RecurringTaskORM, tagIds []uint32) error` - 更新周期性任务（事务内更新+替换标签）
- `RecurringTaskDelete(id uint32, userId string) error` - 软删除周期性任务
- `RecurringTaskToggle(id uint32, userId string, enabled bool) error` - 启用/禁用任务
- `GetEnabledRecurringTasks() ([]*native.RecurringTaskORM, error)` - 获取所有启用的任务
- `UpdateTaskRunTime(id uint32, lastRun, nextRun time.Time) error` - 更新任务执行时间
- `UpdateTaskRunTimeTx(tx *gorm.DB, id uint32, lastRun, nextRun time.Time) error` - 更新任务执行时间（使用指定事务）
- `GetRecurringTaskTagIds(taskId uint32) ([]uint32, error)` - 获取周期性任务的标签ID列表

### `stats_cache.go`
- `TransactionStatsBatch(userId string, year, month int, txType native.TransactionType) (*native.TransactionStatsBatchRespData, error)` - 批量查询统计（summary + categoryStats + accountStats），带内存缓存
- `InvalidateStatsCache(userId string, txDate time.Time)` - 根据交易日期失效对应月份和年度的统计缓存
- `ClearUserStatsCache(userId string)` - 清除某用户的全部统计缓存（删除用户/清理数据时调用）
- `runCacheCleaner()` - 后台 goroutine 定期清理过期缓存条目（Ticker 30s）

---

## Service 层 (`internal/services`)

### `user.go`
- `UserCreate(username, password, nickname string) (*native.UserORM, int64, *models.Err)` - 创建本地用户（校验用户名/密码、bcrypt 哈希；首个用户自动接管历史数据，返回接管行数）
- `UserLogin(ctx, req) (*native.UserLoginRespData, *models.Err)` - 校验账号密码并签发 JWT（不区分账号不存在/密码错误）
- `UserProfile(ctx, userId) (*native.UserProfileRespData, *models.Err)` - 查询当前用户资料
- `UserChangePassword(ctx, userId, req) (*native.UserChangePasswordRespData, *models.Err)` - 校验旧密码后修改密码，返回为当前设备换发的新 token
- `UserResetPassword(username, newPassword string) *models.Err` - 重置指定用户密码（CLI 用，不需要旧密码）
- `UserDelete(username string, force bool) (*native.UserORM, map[string]int64, *models.Err)` - 删除用户并清理其全部业务数据（最后一个用户需 force=true）

### `transaction.go`
- `TransactionCreate(ctx, userId, req) (uint32, *models.Err)` - 创建交易业务逻辑
- `TransactionUpdate(ctx, userId, req) *models.Err` - 更新交易业务逻辑
- `TransactionDelete(ctx, userId, req) *models.Err` - 删除交易业务逻辑
- `TransactionGet(ctx, userId, req) (*native.TransactionItem, *models.Err)` - 查询交易详情
- `TransactionList(ctx, userId, req) ([]*native.TransactionItem, int64, *models.Err)` - 分页查询交易列表
- `TransactionSummary(ctx, userId, req) (*native.TransactionSummaryRespData, *models.Err)` - 收支汇总统计
- `TransactionCategoryStats(ctx, userId, req) ([]*native.CategoryStat, *models.Err)` - 分类统计
- `TransactionAssetAccountStats(ctx, userId, req) ([]*native.AssetAccountStat, *models.Err)` - 资产账户统计
- `TransactionTagStats(ctx, userId, req) ([]*native.TagStat, *models.Err)` - 标签统计
- `TransactionStatsBatch(ctx, userId, req) (*native.TransactionStatsBatchRespData, *models.Err)` - 批量统计接口

### `category.go`
- `CategoryCreate(ctx, userId, req) (*models.Err)` - 创建分类业务逻辑
- `CategoryList(ctx, userId, req) ([]*native.CategoryORM, *models.Err)` - 查询分类列表
- `CategoryUpdate(ctx, userId, req) (*models.Err)` - 更新分类业务逻辑
- `CategoryDelete(ctx, userId, req) (*models.Err)` - 删除分类业务逻辑

### `asset_account.go`
- `AssetAccountCreate(ctx, userId, req) (uint32, *models.Err)` - 创建资产账户业务逻辑
- `AssetAccountList(ctx, userId, req) ([]*native.AssetAccount, int64, *models.Err)` - 查询资产账户列表
- `AssetAccountUpdate(ctx, userId, req) *models.Err` - 更新资产账户业务逻辑
- `AssetAccountDelete(ctx, userId, req) *models.Err` - 删除资产账户业务逻辑
- `AssetAccountSummary(ctx, userId) (*native.AssetAccountSummaryRespData, *models.Err)` - 资产汇总统计（含各账户收支明细）

### `borrow_lend.go`
- `BorrowLendCreate(ctx, userId, req) (uint32, *models.Err)` - 创建借贷记录（事务内：创建记录+创建交易+关联交易ID）
- `BorrowLendList(ctx, userId, req) ([]*native.BorrowLendItem, int64, *models.Err)` - 查询借贷记录列表
- `BorrowLendListWithData(ctx, userId, req) (*native.BorrowLendListRespData, *models.Err)` - 查询借贷记录列表含汇总
- `BorrowLendUpdate(ctx, userId, req) *models.Err` - 更新借贷记录（事务内：更新记录+同步关联交易）
- `BorrowLendDelete(ctx, userId, req) *models.Err` - 删除借贷记录（事务内：删除关联交易+删除记录）
- `BorrowLendReturn(ctx, userId, req) *models.Err` - 标记归还/撤销归还（事务内：创建/删除反向交易+更新归还状态）

### `tag.go`
- `TagCreate(ctx, userId, req) (*native.Tag, *models.Err)` - 创建标签业务逻辑
- `TagList(ctx, userId, req) ([]*native.Tag, int64, *models.Err)` - 查询标签列表
- `TagDelete(ctx, userId, req) *models.Err` - 删除标签业务逻辑

### `recurring_task.go`
- `RecurringTaskCreate(ctx, userId, req) (uint32, *models.Err)` - 创建周期性任务业务逻辑
- `RecurringTaskList(ctx, userId, req) ([]*native.RecurringTask, int64, *models.Err)` - 查询周期性任务列表
- `RecurringTaskUpdate(ctx, userId, req) *models.Err` - 更新周期性任务业务逻辑
- `RecurringTaskDelete(ctx, userId, req) *models.Err` - 删除周期性任务业务逻辑
- `RecurringTaskToggle(ctx, userId, req) *models.Err` - 启用/禁用周期性任务
- `RunRecurringTaskNow(ctx, userId, taskId) *models.Err` - 立即执行一次周期性任务（事务内：创建交易+更新执行时间）
- `AutoRunRecurringTasks(ctx)` - 自动执行到期的周期性任务（由定时调度调用）

---

## API 层 (`api`)

### `transaction.go` - `TransactionServer`
- `TransactionCreate(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 创建交易
- `TransactionUpdate(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 更新交易
- `TransactionDelete(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 删除交易
- `TransactionGet(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 查询交易详情
- `TransactionList(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 分页查询交易列表
- `TransactionSummary(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 收支汇总
- `TransactionCategoryStats(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 分类统计
- `TransactionAssetAccountStats(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 资产账户统计
- `TransactionTagStats(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 标签统计
- `TransactionStatsBatch(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 批量统计

### `category.go` - `CategoryServer`
- `CategoryCreate(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 创建分类
- `CategoryList(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 查询分类列表
- `CategoryUpdate(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 更新分类
- `CategoryDelete(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 删除分类

### `asset_account.go` - `AssetAccountServer`
- `AssetAccountCreate(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 创建资产账户
- `AssetAccountList(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 查询资产账户列表
- `AssetAccountUpdate(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 更新资产账户
- `AssetAccountDelete(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 删除资产账户
- `AssetAccountSummary(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 资产汇总统计

### `tag.go` - `TagServer`
- `TagCreate(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 创建标签
- `TagList(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 查询标签列表
- `TagUpdate(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 更新标签
- `TagDelete(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 删除标签

### `recurring_task.go` - `RecurringTaskServer`
- `RecurringTaskCreate(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 创建周期性任务
- `RecurringTaskList(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 查询周期性任务列表
- `RecurringTaskUpdate(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 更新周期性任务
- `RecurringTaskDelete(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 删除周期性任务
- `RecurringTaskToggle(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 启用/禁用周期性任务
- `RunRecurringTaskNow(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 立即执行一次

### `borrow_lend.go` - `BorrowLendServer`
- `BorrowLendCreate(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 创建借贷记录
- `BorrowLendList(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 查询借贷记录列表
- `BorrowLendUpdate(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 更新借贷记录
- `BorrowLendDelete(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 删除借贷记录
- `BorrowLendReturn(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 标记归还/撤销归还

### `common.go`
- `getUserId(ctx) string` - 从 context 中提取 userId（自签 JWT claims → 十进制字符串，与各表 user_id 列一致）

### `user.go` - `UserServer`
- `UserLogin(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 登录（公开接口，无需 token）
- `UserProfile(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 当前用户资料
- `UserChangePassword(ctx, req) (*connect.Response[native.BaseResp], error)` - RPC: 修改密码（data 返回换发的新 token）

---

## 认证模块 (`internal/auth`)

### `auth.go`
- `Init(secret string, expireHours int)` - 初始化 JWT 签名密钥与有效期（secret 为空则随机生成并告警）
- `HashPassword(password string) (string, error)` - bcrypt 生成密码哈希
- `VerifyPassword(hash, password string) bool` - 校验密码
- `GenerateToken(userID uint32, username string, tokenVersion uint32) (string, int64, error)` - 签发 HS256 token（含 ver 声明），返回 token 与过期时间（Unix 秒）
- `ParseToken(tokenString string) (*Claims, error)` - 解析并校验 token
- `Claims` - JWT 声明（UserID/Username/Ver + RegisteredClaims）

---

## 命令行 (`cmd`)

### `root.go`
- `Execute()` - 执行根命令；根命令无子命令时等同 `server`（兼容 `./money-tracker -d ./data`）
- 持久化参数：`-d/--dir`（数据目录）、`-c/--config`（配置文件）；`--version` 显示版本

### `server.go`
- `runServer() error` - 校验参数 → bootstrap.Init → server.Run

### `version.go`
- `version` 子命令 - 打印编译时注入的 `globals.Version`

### `user.go`
- `user add <用户名>` - 交互输入密码创建用户（首个用户自动接管历史数据）
- `user reset-password <用户名>` - 重置密码（不需要旧密码）
- `user delete <用户名> [--force]` - 删除用户（默认拒绝删除最后一个用户）

---

## 全局变量 (`globals`)

### `constant.go`
- `ContextUserKey` - context 中存放 `*auth.Claims` 的键

### `flag.go`
- `DataDir` / `ConfigPath` / `Version` - 数据目录、配置文件路径、编译时注入的版本号
- `ValidateConfig() error` - 校验 `-dir` / `-config` 至少指定一个
- `NormalizePath()` - 相对路径展开为绝对路径，必要时创建数据目录

---

## 工具函数 (`utils`)

### `convert.go`
- `ParseFlexibleDate(dateStr string) (time.Time, error)` - 灵活解析日期字符串，统一提取日期部分返回本地时区当天0点（避免UTC偏移）
- `StringPtr(s string) *string` - 字符串指针辅助
- `Int32Ptr(i int32) *int32` - int32指针辅助
- `Int64Ptr(i int64) *int64` - int64指针辅助
- `Float64Ptr(f float64) *float64` - float64指针辅助
- `BoolPtr(b bool) *bool` - bool指针辅助
- `Uint32Ptr(u uint32) *uint32` - uint32指针辅助
- `Uint64Ptr(u uint64) *uint64` - uint64指针辅助
- `EnumPtr[T ~int32](v T) *int32` - 枚举类型转int32指针

---

## 启动模块 (`bootstrap`)

### `boot.go`
- `Boot() error` - 应用启动入口：加载配置、初始化日志、初始化数据库、注册路由、启动 HTTP 服务

---

## Server 层 (`server`)

### `router.go`
- `NewRouter() (*http.ServeMux, error)` - 创建 HTTP 路由，注册所有 ConnectRPC 服务

### `server.go`
- `NewServer(mux *http.ServeMux) *http.Server` - 创建 HTTP Server 实例
- `Start(srv *http.Server) error` - 启动 HTTP 服务（支持优雅关闭）

### `middleware/interceptor.go`
- `AuthInterceptor(next http.Handler) http.Handler` - JWT 认证中间件，拦截未授权请求
- `CorsInterceptor(next http.Handler) http.Handler` - CORS 跨域中间件

### `response/response.go`
- `SuccessResp(data proto.Message) (*connect.Response[native.BaseResp], error)` - 构造成功响应
- `ErrResp(err *models.Err) (*connect.Response[native.BaseResp], error)` - 构造错误响应
