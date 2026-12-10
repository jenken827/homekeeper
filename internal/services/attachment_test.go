package services

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	"jenken827.com/jenken827/homekeeper/globals"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// testPNG 造一张 2x2 的 PNG（够通过 DecodeConfig，也不需要真实图片资源）
func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.White)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func setupAttachmentTest(t *testing.T) context.Context {
	t.Helper()
	if _, err := db.NewTestDB("svc_" + t.Name()); err != nil {
		t.Fatal(err)
	}
	// 附件写到临时目录，别污染真实数据目录
	globals.DataDir = t.TempDir()
	if err := ensureTestUser(t); err != nil {
		t.Fatal(err)
	}
	return context.Background()
}

func TestAttachmentSaveDedupes(t *testing.T) {
	ctx := setupAttachmentTest(t)
	data := testPNG(t)

	first, e := AttachmentSave(ctx, testUser, data, "image/png", "chat")
	if e != nil {
		t.Fatalf("save: %v", e)
	}
	second, e := AttachmentSave(ctx, testUser, data, "image/png", "chat")
	if e != nil {
		t.Fatalf("save again: %v", e)
	}
	if first != second {
		t.Fatalf("同内容应当去重：%d != %d", first, second)
	}

	loaded, mime, e := AttachmentLoad(ctx, testUser, first, false)
	if e != nil {
		t.Fatalf("load: %v", e)
	}
	if !bytes.Equal(loaded, data) || mime != "image/png" {
		t.Fatalf("load 内容不对: mime=%q len=%d", mime, len(loaded))
	}

	// 别人不能读
	if _, _, e := AttachmentLoad(ctx, "2", first, false); e == nil {
		t.Fatal("其他用户不应读到别人的图片")
	}
}

func TestAttachmentRejectsNonImage(t *testing.T) {
	ctx := setupAttachmentTest(t)
	if _, e := AttachmentSave(ctx, testUser, []byte("not an image"), "text/plain", "chat"); e == nil {
		t.Fatal("非图片应当被拒")
	}
}

func TestChatTurnAttachesImagesToCreatedTransaction(t *testing.T) {
	ctx := setupAttachmentTest(t)
	data := testPNG(t)
	imageId, e := AttachmentSave(ctx, testUser, data, "image/png", "chat")
	if e != nil {
		t.Fatalf("save: %v", e)
	}

	accountId := newAccount(t, "微信", native.AccountType_NORMAL)
	categoryId := newCategory(t, "餐饮")
	amount := int64(3500)
	turnCtx := WithAttachmentIDs(ctx, []uint32{imageId})
	txId, e := TransactionCreate(turnCtx, testUser, &native.TransactionCreateReq{
		Amount: &amount, Type: native.TransactionType_EXPENSE.Enum(),
		CategoryId: &categoryId, AssetAccountId: &accountId,
	})
	if e != nil {
		t.Fatalf("create transaction: %v", e)
	}

	ids, err := db.AttachmentIDsOfTransaction(txId)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1 || ids[0] != imageId {
		t.Fatalf("流水应当挂上本轮图片，得到 %v", ids)
	}

	// 普通调用（没有 ctx 附件）不该乱挂
	tx2, e := TransactionCreate(ctx, testUser, &native.TransactionCreateReq{
		Amount: &amount, Type: native.TransactionType_EXPENSE.Enum(),
		CategoryId: &categoryId, AssetAccountId: &accountId,
	})
	if e != nil {
		t.Fatalf("create 2: %v", e)
	}
	ids, _ = db.AttachmentIDsOfTransaction(tx2)
	if len(ids) != 0 {
		t.Fatalf("没有 ctx 附件时不该关联: %v", ids)
	}
}

func TestChatMessagesAreStoredAndListed(t *testing.T) {
	ctx := setupAttachmentTest(t)
	imageId, e := AttachmentSave(ctx, testUser, testPNG(t), "image/png", "chat")
	if e != nil {
		t.Fatalf("save: %v", e)
	}

	conv, e2 := AgentConversationEnsure(testUser, 0)
	if e2 != nil {
		t.Fatalf("ensure conversation: %v", e2)
	}
	convId := derefUint32(conv.Id)

	userId := testUser
	text := "昨天买了挂面 12 块"
	userMsg, e2 := AgentMessageAppendUser(convId, userId, text, []uint32{imageId})
	if e2 != nil {
		t.Fatalf("append user: %v", e2)
	}
	if _, e2 := AgentMessageAppendReply(convId, userId, "记好了", nil, nil, false, "s1"); e2 != nil {
		t.Fatalf("append reply: %v", e2)
	}
	AgentConversationTouch(convId, userId, text)

	list, hasMore, gotConv := AgentMessageListView(convId, 0, 50)
	if gotConv != convId || hasMore {
		t.Fatalf("conversation id / has_more 不对: %d %v", gotConv, hasMore)
	}
	if len(list) != 2 {
		t.Fatalf("应有两条消息，得到 %d", len(list))
	}
	if list[0].GetId() != userMsg || len(list[0].Attachments) != 1 {
		t.Fatalf("用户消息应带一张图: %+v", list[0])
	}
	if list[0].Attachments[0].GetId() != imageId {
		t.Fatalf("附件 id 不对: %d", list[0].Attachments[0].GetId())
	}

	// 第二条对话：标题取第一条用户消息
	convs := AgentConversationList(userId, 10)
	if len(convs) != 1 || convs[0].GetTitle() != text {
		t.Fatalf("对话列表/标题不对: %+v", convs)
	}
}

func TestReceiptImageFlowsToStockedItem(t *testing.T) {
	ctx := setupAttachmentTest(t)
	imageId, e := AttachmentSave(ctx, testUser, testPNG(t), "image/png", "chat")
	if e != nil {
		t.Fatalf("save: %v", e)
	}

	amount := int64(7422)
	// 先传图、建单据（草稿）；这一轮图片挂在单据上
	turnCtx := WithAttachmentIDs(ctx, []uint32{imageId})
	receiptId, e := ReceiptCreate(turnCtx, testUser, &native.ReceiptCreateReq{
		Amount: &amount,
		Items: []*native.LineItemInput{
			{Phrase: strPtrValue("蓝牙键盘"), Qty: ptrFloat64(1), Amount: &amount},
		},
		Draft: ptrBool(true),
	})
	if e != nil {
		t.Fatalf("create receipt: %v", e)
	}

	ids, err := db.AttachmentIDsOfReceipt(receiptId)
	if err != nil || len(ids) != 1 || ids[0] != imageId {
		t.Fatalf("单据应当挂上本轮图片: %v %v", ids, err)
	}

	// 下一轮（没有图片）说「登记入库」，图要从单据跟到物品上
	if _, e := InventoryStockFromReceipt(ctx, testUser, receiptId); e != nil {
		t.Fatalf("stock from receipt: %v", e)
	}
	item, err := db.InventoryItemGetByName(testUser, "蓝牙键盘")
	if err != nil {
		t.Fatal(err)
	}
	itemIds, err := db.AttachmentIDsOfInventoryItem(*item.Id)
	if err != nil || len(itemIds) != 1 || itemIds[0] != imageId {
		t.Fatalf("物品应当从单据继承图片: %v %v", itemIds, err)
	}
	if cover := db.InventoryItemCoverId(*item.Id); cover != imageId {
		t.Fatalf("物品封面应当是那张图: %d", cover)
	}
	// 自动分类：蓝牙键盘 → electronics/computer
	if item.CategoryPath == nil || *item.CategoryPath != "electronics/computer" {
		t.Fatalf("分类应自动推断: %v", item.CategoryPath)
	}
}

// ensureTestUser 建一个用户（部分服务会校验归属）
func ensureTestUser(t *testing.T) error {
	t.Helper()
	uid := testUser
	name := "u" + testUser
	return db.GetDB().Exec(
		"INSERT OR IGNORE INTO users (id, username, password_hash) VALUES (?, ?, ?)",
		uid, name, "x",
	).Error
}

func TestBackfillAttachmentThumbs(t *testing.T) {
	ctx := setupAttachmentTest(t)
	data := makeTestPNG(t, 1200, 900)
	imageId, e := AttachmentSave(ctx, testUser, data, "image/png", "upload")
	if e != nil {
		t.Fatalf("save: %v", e)
	}

	row, err := db.AttachmentGetById(imageId, testUser)
	if err != nil {
		t.Fatal(err)
	}
	rel := *row.StoragePath
	thumbPath := attachmentThumbPath(rel)
	if _, err := os.Stat(thumbPath); err != nil {
		t.Fatalf("保存时就该生成缩略图: %v", err)
	}

	// 模拟老数据：删掉缩略图，再跑补建
	if err := os.Remove(thumbPath); err != nil {
		t.Fatal(err)
	}
	BackfillAttachmentThumbs()
	if _, err := os.Stat(thumbPath); err != nil {
		t.Fatalf("补建后应当有缩略图: %v", err)
	}

	// 读缩略图：应当是 jpeg 且比原图小
	thumb, mime, e := AttachmentLoad(ctx, testUser, imageId, true)
	if e != nil {
		t.Fatalf("load thumb: %v", e)
	}
	if mime != "image/jpeg" {
		t.Fatalf("缩略图 mime 应当是 image/jpeg，实际 %s", mime)
	}
	if len(thumb) >= len(data) {
		t.Fatalf("缩略图没变小: %d vs %d", len(thumb), len(data))
	}
}

func TestItemInheritsEarlierConversationImage(t *testing.T) {
	ctx := setupAttachmentTest(t)

	// 用户先发图（只说「11.29 玄关柜，淘宝买的」），这一轮并没有建物品
	imageId, e := AttachmentSave(ctx, testUser, makeTestPNG(t, 800, 600), "image/png", "chat")
	if e != nil {
		t.Fatalf("save: %v", e)
	}
	conversation, e := AgentConversationEnsure(testUser, 0)
	if e != nil {
		t.Fatalf("ensure conversation: %v", e)
	}
	conversationId := *conversation.Id
	if _, e := AgentMessageAppendUser(conversationId, testUser, "11.29 玄关柜，淘宝买的", []uint32{imageId}); e != nil {
		t.Fatalf("append message: %v", e)
	}

	// 下一轮才说「入库」：这一轮 ctx 里没有图，只有对话 id
	turnCtx := WithConversationID(context.Background(), conversationId)
	item, e := InventoryEnsureItem(turnCtx, testUser, "玄关柜", "个")
	if e != nil {
		t.Fatalf("ensure item: %v", e)
	}

	ids, err := db.AttachmentIDsOfInventoryItem(*item.Id)
	if err != nil || len(ids) != 1 || ids[0] != imageId {
		t.Fatalf("新物品应当继承同一段对话里没归属的图片: %v %v", ids, err)
	}
	if cover := db.InventoryItemCoverId(*item.Id); cover != imageId {
		t.Fatalf("封面应当是那张图: %d", cover)
	}
}

func TestAttachedImageIsNotReusedAcrossTurns(t *testing.T) {
	ctx := setupAttachmentTest(t)

	imageId, e := AttachmentSave(ctx, testUser, makeTestPNG(t, 800, 600), "image/png", "chat")
	if e != nil {
		t.Fatalf("save: %v", e)
	}
	conversation, e := AgentConversationEnsure(testUser, 0)
	if e != nil {
		t.Fatalf("conversation: %v", e)
	}
	conversationId := *conversation.Id
	if _, e := AgentMessageAppendUser(conversationId, testUser, "小票", []uint32{imageId}); e != nil {
		t.Fatal(e)
	}

	// 这张图已经挂到物品上了，后面再建的物品不能再抢它
	if _, e := InventoryEnsureItem(WithConversationID(context.Background(), conversationId), testUser, "第一件", "个"); e != nil {
		t.Fatal(e)
	}
	second, e := InventoryEnsureItem(WithConversationID(context.Background(), conversationId), testUser, "第二件", "个")
	if e != nil {
		t.Fatal(e)
	}
	ids, err := db.AttachmentIDsOfInventoryItem(*second.Id)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 0 {
		t.Fatalf("已经归属过的图片不该再挂给新物品: %v", ids)
	}
}

// PFM 存的图片：thumb=true 时拿到的原图要就地缩成缩略图并落本地缓存，第二次直接读缓存
func TestPfmThumbCacheShrinksAndReuses(t *testing.T) {
	setupAttachmentTest(t)
	original := makeTestPNG(t, 1200, 900)

	sha := "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789"
	row := &entity.AttachmentORM{Sha256: &sha, Mime: strPtrValue("image/png")}

	first := cachePfmThumb(row, original)
	if len(first) >= len(original) {
		t.Fatalf("缩略图没变小: %d vs %d", len(first), len(original))
	}
	cachePath := pfmThumbCachePath(row)
	if _, err := os.Stat(cachePath); err != nil {
		t.Fatalf("缩略图应当落到本地缓存: %v", err)
	}

	cached, ok := loadPfmThumb(row)
	if !ok {
		t.Fatal("第二次应当命中本地缓存")
	}
	if !bytes.Equal(cached, first) {
		t.Fatal("缓存内容与首次返回的不一致")
	}
}

// 已经是缩略图（长边 ≤400）就直接缓存原样，不要重复编码
func TestPfmThumbCacheKeepsSmallImage(t *testing.T) {
	setupAttachmentTest(t)
	small := makeTestPNG(t, 400, 300)

	sha := "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"
	row := &entity.AttachmentORM{Sha256: &sha}
	got := cachePfmThumb(row, small)
	if !bytes.Equal(got, small) {
		t.Fatal("小图应当原样返回")
	}
	cached, ok := loadPfmThumb(row)
	if !ok || !bytes.Equal(cached, small) {
		t.Fatal("小图应当原样进缓存")
	}
}
