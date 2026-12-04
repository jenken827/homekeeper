package services

import (
	"testing"

	"jenken827.com/jenken827/homekeeper/internal/db"
)

func setupAgentChatTest(t *testing.T) {
	t.Helper()
	if _, err := db.NewTestDB("svc_" + t.Name()); err != nil {
		t.Fatal(err)
	}
	if err := ensureTestUser(t); err != nil {
		t.Fatal(err)
	}
}

func insertTestUser(t *testing.T, id uint32, name string) {
	t.Helper()
	err := db.GetDB().Exec(
		"INSERT OR IGNORE INTO users (id, username, password_hash) VALUES (?, ?, ?)",
		id, name, "x",
	).Error
	if err != nil {
		t.Fatal(err)
	}
}

// 启动收尾：末条是用户消息的对话补一条报错，正常收尾的对话绝不动，重复跑幂等。
// 每个账号一条活跃对话（AgentConversationEnsure(userId, 0) 拿的是同一条），
// 所以这里用两个账号造出「被打断」和「已收尾」两段对话。
func TestAgentRecoverInterruptedRuns(t *testing.T) {
	setupAgentChatTest(t)
	insertTestUser(t, 2, "u2")

	broken, e := AgentConversationEnsure(testUser, 0)
	if e != nil {
		t.Fatal(e.E)
	}
	if _, e := AgentMessageAppendUser(*broken.Id, testUser, "昨天吃饭 58", nil); e != nil {
		t.Fatal(e.E)
	}

	done, e := AgentConversationEnsure("2", 0)
	if e != nil {
		t.Fatal(e.E)
	}
	if _, e := AgentMessageAppendUser(*done.Id, "2", "今天打车 20", nil); e != nil {
		t.Fatal(e.E)
	}
	if _, e := AgentMessageAppendReply(*done.Id, "2", "记好了", nil, nil, false, ""); e != nil {
		t.Fatal(e.E)
	}

	AgentRecoverInterruptedRuns()
	AgentRecoverInterruptedRuns() // 幂等

	msgs, _, _ := AgentMessageListView(*broken.Id, 0, 10)
	if len(msgs) != 2 {
		t.Fatalf("期望补一条提示（共 2 条），实际 %d 条", len(msgs))
	}
	last := msgs[len(msgs)-1]
	if last.Role == nil || *last.Role != "assistant" || last.IsError == nil || !*last.IsError {
		t.Fatalf("期望末条是报错的助手消息，实际 %+v", last)
	}

	msgs2, _, _ := AgentMessageListView(*done.Id, 0, 10)
	if len(msgs2) != 2 {
		t.Fatalf("正常收尾的对话不该被补消息，实际 %d 条", len(msgs2))
	}
}
