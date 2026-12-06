package services

import (
	"testing"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// TestAttachmentGroupSharedInventory 群组成员能读共享物品的图片，非成员和私有物品仍然读不到
func TestAttachmentGroupSharedInventory(t *testing.T) {
	ctx := setupAttachmentTest(t)
	// 第二个用户（群组成员）
	if err := db.GetDB().Exec(
		"INSERT OR IGNORE INTO users (id, username, password_hash) VALUES (?, ?, ?)",
		"2", "u2", "x",
	).Error; err != nil {
		t.Fatal(err)
	}

	if _, e := GroupCreate(ctx, testUser, &native.GroupCreateReq{Name: sptr("我们家")}); e != nil {
		t.Fatalf("create group: %v", e)
	}
	if e := GroupAddMember(ctx, testUser, &native.GroupAddMemberReq{
		Username:   sptr("u2"),
		Permission: permPtr(native.GroupPermission_GROUP_PERMISSION_WRITE),
	}); e != nil {
		t.Fatalf("add member: %v", e)
	}

	shared, e := InventoryCreateItem(ctx, testUser, &native.InventoryCreateReq{
		Name:  sptr("大米"),
		Scope: scopePtr(native.DataScope_DATA_SCOPE_GROUP),
	})
	if e != nil {
		t.Fatalf("create shared item: %v", e)
	}
	private, e := InventoryCreateItem(ctx, testUser, &native.InventoryCreateReq{
		Name: sptr("私人物品"),
	})
	if e != nil {
		t.Fatalf("create private item: %v", e)
	}

	data := testPNG(t)
	sharedAttachment, e := AttachmentSave(ctx, testUser, data, "image/png", "upload")
	if e != nil {
		t.Fatalf("save shared attachment: %v", e)
	}
	if e := AttachmentLinkInventoryItem(testUser, sharedAttachment, shared.GetItemId(), true); e != nil {
		t.Fatalf("link shared attachment: %v", e)
	}
	privateAttachment, e := AttachmentSave(ctx, testUser, makeTestPNG(t, 3, 3), "image/png", "upload")
	if e != nil {
		t.Fatalf("save private attachment: %v", e)
	}
	if e := AttachmentLinkInventoryItem(testUser, privateAttachment, private.GetItemId(), false); e != nil {
		t.Fatalf("link private attachment: %v", e)
	}

	// 群组成员可以读共享物品图片
	if _, _, e := AttachmentLoad(ctx, "2", sharedAttachment, false); e != nil {
		t.Fatalf("member load shared image: %v", e)
	}
	// 但读不到创建者的私有物品图片
	if _, _, e := AttachmentLoad(ctx, "2", privateAttachment, false); e == nil {
		t.Fatal("member should not read private image")
	}
	// 非成员读不到共享图片
	if _, _, e := AttachmentLoad(ctx, "9", sharedAttachment, false); e == nil {
		t.Fatal("non-member should not read shared image")
	}
}
