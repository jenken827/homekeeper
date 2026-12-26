package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"jenken827.com/jenken827/homekeeper/globals"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/llog"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/internal/pfm"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// 图片上限与 api 层保持同一口径（这里再拦一次，防止内部调用绕过）
const (
	maxAttachmentBytes     = 10 << 20
	maxAttachmentsTurn     = 4
	maxAttachmentFileBytes = 25 << 20
)

// attachmentSource 允许的来源
var attachmentSources = map[string]bool{"chat": true, "upload": true, "note": true}

// AttachmentSave 把图片落盘并建元信息（同内容按 sha256 去重）。
//
// 为什么要去重：同一次对话里模型可能被重放、用户可能连拍两张一样的小票，
// 不去重会攒出一堆同名文件，也让「挂到流水」变成不知道该挂哪一张。
func AttachmentSave(ctx context.Context, userId string, data []byte, mimeType, source string) (uint32, *models.Err) {
	if userId == "" {
		return 0, &models.Err{E: errors.New("用户未登录"), C: native.RespCode_TOKEN_INVALID}
	}
	if len(data) == 0 {
		return 0, &models.Err{E: errors.New("图片内容为空"), C: native.RespCode_PARAMS_ERROR}
	}
	if len(data) > maxAttachmentBytes {
		return 0, &models.Err{E: fmt.Errorf("图片太大（上限 %d MB）", maxAttachmentBytes>>20), C: native.RespCode_PARAMS_ERROR}
	}
	mime, ok := sniffImageMime(data, mimeType)
	if !ok {
		return 0, &models.Err{E: errors.New("只支持 JPEG / PNG / WebP / GIF 图片"), C: native.RespCode_PARAMS_ERROR}
	}
	if source == "" {
		source = "upload"
	}
	if !attachmentSources[source] {
		return 0, &models.Err{E: errors.New("未知的附件来源"), C: native.RespCode_PARAMS_ERROR}
	}

	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])

	existing, err := db.AttachmentGetBySha(userId, sha)
	if err == nil && existing.Id != nil {
		return *existing.Id, nil
	}

	rel := filepath.Join("attachments", safePathSegment(userId), sha[:2], sha+extensionOf(mime))
	plan, planErr := resolveAttachmentStorage(ctx, userId, sha, mime, data, rel)
	if planErr != nil {
		return 0, planErr
	}

	width, height := imageSize(data)
	size := int64(len(data))
	row := &entity.AttachmentORM{
		UserId:      strPtrValue(userId),
		Sha256:      strPtrValue(sha),
		Mime:        strPtrValue(mime),
		Size:        &size,
		Width:       &width,
		Height:      &height,
		StoragePath: plan.storagePath,
		Source:      strPtrValue(source),
		PfmFileId:   plan.pfmFileID,
		PfmBlake3:   plan.blake3,
		PfmState:    strPtrValue(plan.state),
		PfmSyncedAt: plan.syncedAt,
	}
	if err := db.AttachmentCreate(row); err != nil {
		return 0, &models.Err{E: fmt.Errorf("保存图片失败: %w", err), C: native.RespCode_INTERNAL_ERROR}
	}
	return derefUint32(row.Id), nil
}

// AttachmentSaveFile 保存随手记的任意文件（图片仍走图片嗅探，其他类型按声明或二进制处理）
//
// 与 AttachmentSave 共用去重、存储与 PFM 逻辑；分开入口是为了让流水/物品原有的
// 「只收图片」校验保持不变，避免误把任意文件当成票据图。
func AttachmentSaveFile(ctx context.Context, userId string, data []byte, mimeType, source string) (uint32, *models.Err) {
	if userId == "" {
		return 0, &models.Err{E: errors.New("用户未登录"), C: native.RespCode_TOKEN_INVALID}
	}
	if len(data) == 0 {
		return 0, &models.Err{E: errors.New("文件内容为空"), C: native.RespCode_PARAMS_ERROR}
	}
	if len(data) > maxAttachmentFileBytes {
		return 0, &models.Err{E: fmt.Errorf("文件太大（上限 %d MB）", maxAttachmentFileBytes>>20), C: native.RespCode_PARAMS_ERROR}
	}
	mime := strings.ToLower(strings.TrimSpace(mimeType))
	if strings.HasPrefix(mime, "image/") {
		if sniffed, ok := sniffImageMime(data, mime); ok {
			mime = sniffed
		}
	}
	if mime == "" {
		mime = "application/octet-stream"
	}
	if source == "" {
		source = "note"
	}
	if !attachmentSources[source] {
		return 0, &models.Err{E: errors.New("未知的附件来源"), C: native.RespCode_PARAMS_ERROR}
	}

	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	existing, err := db.AttachmentGetBySha(userId, sha)
	if err == nil && existing.Id != nil {
		return *existing.Id, nil
	}

	rel := filepath.Join("attachments", safePathSegment(userId), sha[:2], sha+extensionOf(mime))
	plan, planErr := resolveAttachmentStorage(ctx, userId, sha, mime, data, rel)
	if planErr != nil {
		return 0, planErr
	}
	width, height := imageSize(data)
	size := int64(len(data))
	row := &entity.AttachmentORM{
		UserId:      strPtrValue(userId),
		Sha256:      strPtrValue(sha),
		Mime:        strPtrValue(mime),
		Size:        &size,
		Width:       &width,
		Height:      &height,
		StoragePath: plan.storagePath,
		Source:      strPtrValue(source),
		PfmFileId:   plan.pfmFileID,
		PfmBlake3:   plan.blake3,
		PfmState:    strPtrValue(plan.state),
		PfmSyncedAt: plan.syncedAt,
	}
	if err := db.AttachmentCreate(row); err != nil {
		return 0, &models.Err{E: fmt.Errorf("保存文件失败: %w", err), C: native.RespCode_INTERNAL_ERROR}
	}
	return derefUint32(row.Id), nil
}

// attachmentStoragePlan 一次保存最终落在哪（PFM / 本地 / 两边都有）
type attachmentStoragePlan struct {
	storagePath *string    // 本地副本（相对数据目录）；存进 PFM 且成功时不落本地
	pfmFileID   *string    // PFM files.id
	blake3      *string    // PFM 秒传键
	state       string     // pfm.StateLocal / StatePending / StateStored
	syncedAt    *time.Time // 成功写入 PFM 的时间
}

// resolveAttachmentStorage 决定这份字节存哪：
//
//   - 没配 PFM 凭据 → 只落本地（与旧版行为一致）；
//   - 配了 → 先传 PFM：成功则本地不落盘（这才是省空间的意义）；
//     失败且模式是 require 就直接报错，auto 则回退本地并标 pending（下次读取时自愈）。
func resolveAttachmentStorage(ctx context.Context, userID, sha, mime string, data []byte, rel string) (attachmentStoragePlan, *models.Err) {
	if !pfm.EnabledFor(userID) {
		if err := saveAttachmentLocal(rel, data); err != nil {
			return attachmentStoragePlan{}, err
		}
		return attachmentStoragePlan{storagePath: strPtrValue(rel), state: pfm.StateLocal}, nil
	}

	blake3 := pfm.Hash(data)
	fileID, uploadErr := pfm.Upload(ctx, userID, attachmentObjectName(sha, mime), data)
	if uploadErr == nil {
		now := time.Now()
		return attachmentStoragePlan{
			pfmFileID: strPtrValue(fileID),
			blake3:    strPtrValue(blake3),
			state:     pfm.StateStored,
			syncedAt:  &now,
		}, nil
	}

	if pfm.Mode() == "require" {
		return attachmentStoragePlan{}, &models.Err{
			E: fmt.Errorf("附件存储到 PFM 失败: %w", uploadErr),
			C: native.RespCode_INTERNAL_ERROR,
		}
	}
	// auto：先落本地保住这次上传，标 pending 等下次读取时重试
	llog.L().Warnf("pfm upload failed, falling back to local: user=%s err=%v", userID, uploadErr)
	if err := saveAttachmentLocal(rel, data); err != nil {
		return attachmentStoragePlan{}, err
	}
	return attachmentStoragePlan{
		storagePath: strPtrValue(rel),
		blake3:      strPtrValue(blake3),
		state:       pfm.StatePending,
	}, nil
}

// saveAttachmentLocal 落本地副本 + 缩略图（先写临时文件再改名，避免半张图入库）
func saveAttachmentLocal(rel string, data []byte) *models.Err {
	full := filepath.Join(globals.DataDir, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return &models.Err{E: fmt.Errorf("保存图片失败: %w", err), C: native.RespCode_INTERNAL_ERROR}
	}
	tmp, err := os.CreateTemp(filepath.Dir(full), ".upload-*")
	if err != nil {
		return &models.Err{E: fmt.Errorf("保存图片失败: %w", err), C: native.RespCode_INTERNAL_ERROR}
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return &models.Err{E: fmt.Errorf("保存图片失败: %w", err), C: native.RespCode_INTERNAL_ERROR}
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return &models.Err{E: fmt.Errorf("保存图片失败: %w", err), C: native.RespCode_INTERNAL_ERROR}
	}
	if err := os.Rename(tmpName, full); err != nil {
		_ = os.Remove(tmpName)
		return &models.Err{E: fmt.Errorf("保存图片失败: %w", err), C: native.RespCode_INTERNAL_ERROR}
	}
	// 顺手把缩略图也做出来：列表翻页时就不用等现场缩放
	writeAttachmentThumb(data, rel)
	return nil
}

// attachmentObjectName PFM 侧的文件名：内容 hash 派生，重试天然幂等。
//
// 不要用原文件名：PFM 秒传有「同目录同名但不同 hash → 覆盖」语义，唯一名可以绕开它。
func attachmentObjectName(sha, mime string) string {
	name := sha
	if len(name) > 16 {
		name = name[:16]
	}
	return name + extensionOf(mime)
}

// AttachmentLoad 读回图片字节（校验归属）
//
// thumb=true 时尽量给缩略图：列表里一次要显示十几张原图的话，流量和内存都吃不消。
// 老数据可能还没有缩略图文件，这里现场生成一次并落盘；实在生成不了（webp、小图）
// 就回退原图——宁可慢一点，也别让用户看到破图。
func AttachmentLoad(ctx context.Context, userId string, id uint32, thumb bool) ([]byte, string, *models.Err) {
	row, err := db.AttachmentGetByIdAny(id)
	if err != nil {
		return nil, "", &models.Err{E: errors.New("图片不存在"), C: native.RespCode_PARAMS_ERROR}
	}
	// 群组成员可以读共享物品/共享流水上的图片，但仅限这些关联数据确实属于本群组
	if row.UserId == nil || *row.UserId != userId {
		visible := false
		accesses, aerr := GroupAccessesOf(userId)
		if aerr == nil {
			for _, access := range accesses {
				ok, verr := db.AttachmentVisibleInGroup(id, access.GroupId)
				if verr != nil {
					return nil, "", &models.Err{E: verr, C: native.RespCode_DB_ERROR}
				}
				if ok {
					visible = true
					break
				}
			}
		}
		if !visible {
			return nil, "", &models.Err{E: errors.New("图片不存在"), C: native.RespCode_PARAMS_ERROR}
		}
	}
	rel := derefStr(row.StoragePath)

	// 字节在 PFM（本地没有副本）：直接流回来
	if rel == "" {
		return loadAttachmentFromPfm(ctx, row, thumb)
	}
	// 上次没传成功（本地有副本）：顺手补传，不耽误这次读取
	if derefStr(row.PfmState) == pfm.StatePending {
		scheduleAttachmentSync(row)
	}

	full := filepath.Join(globals.DataDir, rel)

	if thumb {
		if data, err := os.ReadFile(attachmentThumbPath(rel)); err == nil && len(data) > 0 {
			return data, "image/jpeg", nil
		}
		if original, err := os.ReadFile(full); err == nil {
			if data, ok := writeAttachmentThumb(original, rel); ok {
				return data, "image/jpeg", nil
			}
		}
		// 生成不了就往下走，回退原图
	}

	data, err := os.ReadFile(full)
	if err != nil {
		return nil, "", &models.Err{E: errors.New("图片文件已丢失"), C: native.RespCode_INTERNAL_ERROR}
	}
	return data, derefStr(row.Mime), nil
}

// loadAttachmentFromPfm 从 PFM 取字节。
//
// thumb=true 时 PFM 会给缩略图，但它的缩略图是「第一次有人要」才异步生成的，
// 生成之前会把原图吐回来（手机照片 2MB），所以这里再过一道本地缩略图缓存。
func loadAttachmentFromPfm(ctx context.Context, row *entity.AttachmentORM, thumb bool) ([]byte, string, *models.Err) {
	fileID := derefStr(row.PfmFileId)
	if fileID == "" {
		return nil, "", &models.Err{E: errors.New("附件文件已丢失"), C: native.RespCode_INTERNAL_ERROR}
	}
	// 缩略图只对图片有意义；语音/文件必须原样返回
	if thumb && !strings.HasPrefix(derefStr(row.Mime), "image/") {
		thumb = false
	}
	if thumb {
		if cached, ok := loadPfmThumb(row); ok {
			return cached, "image/jpeg", nil
		}
	}
	data, err := pfm.Load(ctx, derefStr(row.UserId), fileID, thumb)
	if err != nil {
		llog.L().Warnf("load attachment from pfm failed: id=%d file_id=%s err=%v", derefUint32(row.Id), fileID, err)
		return nil, "", &models.Err{E: errors.New("图片读取失败"), C: native.RespCode_INTERNAL_ERROR}
	}
	if thumb {
		return cachePfmThumb(row, data), "image/jpeg", nil
	}
	return data, derefStr(row.Mime), nil
}

// attachmentSyncing 正在补传的附件 id，避免连续读取触发一串并发上传
var attachmentSyncing sync.Map

// scheduleAttachmentSync 异步把本地副本补传到 PFM（失败就下次读取再试）。
func scheduleAttachmentSync(row *entity.AttachmentORM) {
	id := derefUint32(row.Id)
	if _, loaded := attachmentSyncing.LoadOrStore(id, struct{}{}); loaded {
		return
	}
	go func() {
		defer attachmentSyncing.Delete(id)
		defer func() {
			if r := recover(); r != nil {
				llog.L().Errorf("attachment sync panic: id=%d %v", id, r)
			}
		}()
		syncAttachmentToPfm(row)
	}()
}

// syncAttachmentToPfm 把一条 pending 附件补传到 PFM 并回填指针
func syncAttachmentToPfm(row *entity.AttachmentORM) {
	userID := derefStr(row.UserId)
	rel := derefStr(row.StoragePath)
	data, err := os.ReadFile(filepath.Join(globals.DataDir, rel))
	if err != nil || len(data) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fileID, err := pfm.Upload(ctx, userID, attachmentObjectName(derefStr(row.Sha256), derefStr(row.Mime)), data)
	if err != nil {
		llog.L().Warnf("attachment resync failed: id=%d err=%v", derefUint32(row.Id), err)
		return
	}
	if err := db.AttachmentUpdatePfmRef(derefUint32(row.Id), fileID, pfm.Hash(data), pfm.StateStored, time.Now()); err != nil {
		llog.L().Warnf("attachment resync update failed: id=%d err=%v", derefUint32(row.Id), err)
		return
	}
	llog.L().Infof("attachment resynced to pfm: id=%d file_id=%s", derefUint32(row.Id), fileID)
}

// attachmentThumbPath 缩略图与原图同目录，加 .thumb.jpg 后缀
//
// 用后缀而不是另建目录：清理/备份时原图和缩略图永远待在一起，不会漏。
func attachmentThumbPath(storagePath string) string {
	return filepath.Join(globals.DataDir, storagePath) + ".thumb.jpg"
}

// writeAttachmentThumb 生成缩略图并落盘（失败就返回 ok=false，不报错）
func writeAttachmentThumb(original []byte, storagePath string) ([]byte, bool) {
	data, ok := makeThumbnail(original, attachmentThumbSide)
	if !ok {
		return nil, false
	}
	thumbPath := attachmentThumbPath(storagePath)
	writeFileAtomic(thumbPath, data)
	return data, true
}

// writeFileAtomic 写临时文件再 rename。
//
// 并发请求可能同时生成同一张缩略图：各写各的临时文件，rename 保证读者不会读到半张图。
func writeFileAtomic(path string, data []byte) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".thumb-*")
	if err != nil {
		return
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
	}
}

// BackfillAttachmentThumbs 启动时补建缺失的缩略图
//
// 为什么要补：缩略图是随保存生成的，早于这个功能上传的图没有。
// 第一次有人翻到它时现场生成会让那一次请求变慢（要解码整张原图），
// 启动时花几毫秒处理掉更省事。失败（webp、文件丢失）就跳过，不影响启动。
func BackfillAttachmentThumbs() {
	rows, err := db.AttachmentListAll()
	if err != nil {
		llog.L().Warnf("扫描附件失败，跳过缩略图补建: %v", err)
		return
	}

	var missing int
	sem := make(chan struct{}, 2)
	var wg sync.WaitGroup
	for _, row := range rows {
		rel := derefStr(row.StoragePath)
		if rel == "" {
			continue
		}
		if _, err := os.Stat(attachmentThumbPath(rel)); err == nil {
			continue
		}
		missing++
		wg.Add(1)
		sem <- struct{}{}
		go func(rel string) {
			defer wg.Done()
			defer func() { <-sem }()
			original, err := os.ReadFile(filepath.Join(globals.DataDir, rel))
			if err != nil {
				return
			}
			writeAttachmentThumb(original, rel)
		}(rel)
	}
	if missing > 0 {
		wg.Wait()
		llog.L().Infof("已补建 %d 张缩略图", missing)
	}
}

// AttachmentViewOf 元信息视图
func AttachmentViewOf(row *entity.AttachmentORM) *native.AttachmentView {
	if row == nil {
		return nil
	}
	mime := derefStr(row.Mime)
	size := derefU64(row.Size)
	width := derefI32(row.Width)
	height := derefI32(row.Height)
	id := derefUint32(row.Id)
	return &native.AttachmentView{
		Id:        &id,
		Mime:      &mime,
		Size:      &size,
		Width:     &width,
		Height:    &height,
		CreatedAt: timestampOf(row.CreatedAt),
	}
}

// AttachmentViewsOf 按 id 批量取元信息
func AttachmentViewsOf(ids []uint32) []*native.AttachmentView {
	rows, err := db.AttachmentListByIds(ids)
	if err != nil {
		return nil
	}
	out := make([]*native.AttachmentView, 0, len(rows))
	for _, row := range rows {
		out = append(out, AttachmentViewOf(row))
	}
	return out
}

// AttachmentCreate 手动上传（可同时挂到流水 / 物品）
func AttachmentCreate(ctx context.Context, userId string, req *native.AttachmentCreateReq) (uint32, *models.Err) {
	var id uint32
	var e *models.Err
	if req.GetAllowAny() {
		id, e = AttachmentSaveFile(ctx, userId, req.GetData(), req.GetMimeType(), "note")
	} else {
		id, e = AttachmentSave(ctx, userId, req.GetData(), req.GetMimeType(), "upload")
	}
	if e != nil {
		return 0, e
	}
	if txId := req.GetTransactionId(); txId != 0 {
		if e := AttachmentLinkTransaction(userId, id, txId); e != nil {
			return 0, e
		}
	}
	if itemId := req.GetInventoryItemId(); itemId != 0 {
		if e := AttachmentLinkInventoryItem(userId, id, itemId, true); e != nil {
			return 0, e
		}
	}
	return id, nil
}

// AttachmentLink 把已有附件挂到流水 / 物品
func AttachmentLink(userId string, req *native.AttachmentLinkReq) *models.Err {
	if req.GetAttachmentId() == 0 {
		return &models.Err{E: errors.New("缺少 attachment_id"), C: native.RespCode_PARAMS_ERROR}
	}
	// 关联操作仍然只允许附件所有者，避免把别人的共享图片挂到自己的数据上
	if _, err := db.AttachmentGetById(req.GetAttachmentId(), userId); err != nil {
		return &models.Err{E: errors.New("图片不存在"), C: native.RespCode_PARAMS_ERROR}
	}
	if txId := req.GetTransactionId(); txId != 0 {
		return AttachmentLinkTransaction(userId, req.GetAttachmentId(), txId)
	}
	if itemId := req.GetInventoryItemId(); itemId != 0 {
		return AttachmentLinkInventoryItem(userId, req.GetAttachmentId(), itemId, req.GetAsCover())
	}
	return &models.Err{E: errors.New("要么给 transaction_id，要么给 inventory_item_id"), C: native.RespCode_PARAMS_ERROR}
}

// AttachmentLinkTransaction 挂到流水
func AttachmentLinkTransaction(userId string, attachmentId, transactionId uint32) *models.Err {
	tx, err := db.TransactionGetByIdAny(transactionId)
	if err != nil || tx.UserId == nil || *tx.UserId != userId {
		// 和改/删流水一致：只有记账人本人能往这笔流水上挂图
		return &models.Err{E: errors.New("流水不存在"), C: native.RespCode_PARAMS_ERROR}
	}
	if err := db.TransactionAttach(transactionId, []uint32{attachmentId}); err != nil {
		return &models.Err{E: fmt.Errorf("关联图片失败: %w", err), C: native.RespCode_INTERNAL_ERROR}
	}
	return nil
}

// AttachmentLinkInventoryItem 挂到物品（可选设为封面）
func AttachmentLinkInventoryItem(userId string, attachmentId, itemId uint32, asCover bool) *models.Err {
	if _, e := requireItemWrite(userId, itemId); e != nil {
		return e
	}
	if err := db.InventoryItemAttach(itemId, []uint32{attachmentId}); err != nil {
		return &models.Err{E: fmt.Errorf("关联图片失败: %w", err), C: native.RespCode_INTERNAL_ERROR}
	}
	if asCover {
		if err := db.InventoryItemSetCover(itemId, &attachmentId); err != nil {
			return &models.Err{E: fmt.Errorf("设置封面失败: %w", err), C: native.RespCode_INTERNAL_ERROR}
		}
	}
	return nil
}

// AttachImagesToItem 把一批图片挂到指定物品（没有封面时用第一张）
func AttachImagesToItem(userId string, itemId uint32, ids []uint32) *models.Err {
	if _, err := db.InventoryItemGetById(itemId, userId); err != nil {
		return &models.Err{E: errors.New("物品不存在"), C: native.RespCode_PARAMS_ERROR}
	}
	if len(ids) == 0 {
		return &models.Err{E: errors.New("没有可关联的图片"), C: native.RespCode_PARAMS_ERROR}
	}
	attachImagesToInventoryItem(itemId, ids)
	return nil
}

// AttachImagesToTransaction 把一批图片挂到指定流水
func AttachImagesToTransaction(userId string, transactionId uint32, ids []uint32) *models.Err {
	if _, err := db.TransactionGetById(transactionId, userId); err != nil {
		return &models.Err{E: errors.New("流水不存在"), C: native.RespCode_PARAMS_ERROR}
	}
	if len(ids) == 0 {
		return &models.Err{E: errors.New("没有可关联的图片"), C: native.RespCode_PARAMS_ERROR}
	}
	if err := db.TransactionAttach(transactionId, ids); err != nil {
		return &models.Err{E: fmt.Errorf("关联图片失败: %w", err), C: native.RespCode_INTERNAL_ERROR}
	}
	return nil
}

// ===== 本轮附件（AI 写库时自动挂到新建实体）=====

type attachmentCtxKey struct{}

// WithAttachmentIDs 把本轮上传的图片 id 放进 ctx；MCP 工具写库时据此自动关联。
func WithAttachmentIDs(ctx context.Context, ids []uint32) context.Context {
	if len(ids) == 0 {
		return ctx
	}
	return context.WithValue(ctx, attachmentCtxKey{}, ids)
}

// AttachmentIDsFrom 取 ctx 里的本轮图片
func AttachmentIDsFrom(ctx context.Context) []uint32 {
	ids, _ := ctx.Value(attachmentCtxKey{}).([]uint32)
	return ids
}

// attachToTransaction 抄送 ctx 里的图片到流水（没有就什么都不做）
func attachToTransaction(ctx context.Context, transactionId uint32) {
	ids := AttachmentIDsFrom(ctx)
	if len(ids) == 0 || transactionId == 0 {
		return
	}
	_ = db.TransactionAttach(transactionId, ids)
}

type conversationCtxKey struct{}

// WithConversationID 把当前对话 id 放进 ctx
//
// 用途：用户常常「先发图、后建物品」。物品那一轮 ctx 里没有图，
// 靠这个 id 回头找同一段对话最近上传、还没归属的图片。
func WithConversationID(ctx context.Context, conversationId uint32) context.Context {
	if conversationId == 0 {
		return ctx
	}
	return context.WithValue(ctx, conversationCtxKey{}, conversationId)
}

// ConversationIDFrom 取 ctx 里的对话 id（没有就是 0）
func ConversationIDFrom(ctx context.Context) uint32 {
	id, _ := ctx.Value(conversationCtxKey{}).(uint32)
	return id
}

// 跨轮次补图的时间窗：同一段对话里，半小时内发过、还没挂到任何实体的图
const crossTurnImageWindow = 30 * time.Minute

// attachImagesForNewEntity 给新建的实体挂图：先本轮，再回头找同一段对话里没归属的图
func attachImagesForNewEntity(ctx context.Context, attach func(ids []uint32)) {
	ids := AttachmentIDsFrom(ctx)
	if len(ids) == 0 {
		ids = recentUnattachedConversationImages(ctx)
	}
	if len(ids) == 0 {
		return
	}
	attach(ids)
}

// recentUnattachedConversationImages 同一段对话里最近发过、但还没挂到流水/物品/单据的图
//
// 只认「同一段对话 + 30 分钟内 + 没归属」三条都满足的图，避免把别的小票算进来。
func recentUnattachedConversationImages(ctx context.Context) []uint32 {
	conversationId := ConversationIDFrom(ctx)
	if conversationId == 0 {
		return nil
	}
	candidates, err := db.AttachmentIDsOfConversationSince(conversationId, time.Now().Add(-crossTurnImageWindow))
	if err != nil || len(candidates) == 0 {
		return nil
	}
	linked, err := db.AttachmentIDsLinked(candidates)
	if err != nil {
		return nil
	}
	out := make([]uint32, 0, len(candidates))
	for _, id := range candidates {
		if !linked[id] {
			out = append(out, id)
		}
	}
	return out
}

// attachToInventoryItem 抄送 ctx 里的图片到物品；物品还没有封面时，第一张当封面
//
// 不覆盖已有封面：后补的一张细节图不该把主图挤掉。
func attachToInventoryItem(ctx context.Context, itemId uint32) {
	attachImagesToInventoryItem(itemId, AttachmentIDsFrom(ctx))
}

// attachImagesToNewInventoryItem 新物品挂图：本轮图片优先，没有就找同对话里没归属的图
func attachImagesToNewInventoryItem(ctx context.Context, itemId uint32) {
	attachImagesForNewEntity(ctx, func(ids []uint32) {
		attachImagesToInventoryItem(itemId, ids)
	})
}

// attachImagesToInventoryItem 把指定图片挂到物品（不覆盖已有封面）
func attachImagesToInventoryItem(itemId uint32, ids []uint32) {
	if len(ids) == 0 || itemId == 0 {
		return
	}
	_ = db.InventoryItemAttach(itemId, ids)
	if db.InventoryItemCoverId(itemId) == 0 {
		_ = db.InventoryItemSetCover(itemId, &ids[0])
	}
}

// attachToReceipt 抄送 ctx 里的图片到单据（小票原图；入库时再抄给物品）
func attachToReceipt(ctx context.Context, receiptId uint32) {
	ids := AttachmentIDsFrom(ctx)
	if len(ids) == 0 || receiptId == 0 {
		return
	}
	_ = db.ReceiptAttach(receiptId, ids)
}

// ===== 内部工具 =====

func sniffImageMime(data []byte, declared string) (string, bool) {
	declared = strings.ToLower(strings.TrimSpace(declared))
	if declared == "image/jpg" {
		declared = "image/jpeg"
	}
	// 先看文件头：小票截图常被浏览器报成 application/octet-stream，
	// 只信声明会把能显示的图拒掉。
	if mime, _, ok := decodeImage(data); ok {
		return mime, true
	}
	switch declared {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
		return declared, true
	}
	return "", false
}

// decodeImage 用标准库嗅探格式（webp 不在标准库，只能信声明的 MIME）
func decodeImage(data []byte) (string, image.Config, bool) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", image.Config{}, false
	}
	switch format {
	case "jpeg":
		return "image/jpeg", cfg, true
	case "png":
		return "image/png", cfg, true
	case "gif":
		return "image/gif", cfg, true
	}
	return "", image.Config{}, false
}

func imageSize(data []byte) (int32, int32) {
	if _, cfg, ok := decodeImage(data); ok {
		return int32(cfg.Width), int32(cfg.Height)
	}
	return 0, 0
}

func extensionOf(mime string) string {
	switch strings.ToLower(mime) {
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "audio/mpeg", "audio/mp3":
		return ".mp3"
	case "audio/wav", "audio/x-wav", "audio/wave":
		return ".wav"
	case "audio/webm":
		return ".webm"
	case "audio/mp4", "audio/m4a", "audio/x-m4a":
		return ".m4a"
	case "audio/ogg":
		return ".ogg"
	case "video/mp4":
		return ".mp4"
	case "video/webm":
		return ".webm"
	case "application/pdf":
		return ".pdf"
	case "text/plain":
		return ".txt"
	case "application/json":
		return ".json"
	case "application/zip":
		return ".zip"
	case "application/octet-stream":
		return ".bin"
	default:
		if strings.HasPrefix(strings.ToLower(mime), "image/") {
			return ".jpg"
		}
		return ".bin"
	}
}

func safePathSegment(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '/' || r == '\\' || r == '.' || r == 0 {
			b.WriteRune('_')
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if out == "" {
		out = "unknown"
	}
	return out
}

// timestampOf 时间转 proto（nil 保持 nil）
func timestampOf(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}
