package services

import (
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// 待办标题必须以 mm.dd 开头，例如「08.12 妈妈生日」。
// 后面紧跟空格、行尾或非数字/点号都可以，避免把 08.12.2026 误认成 8 月 12 日。
var noteReminderDatePattern = regexp.MustCompile(`^(\d{2})\.(\d{2})(?:\s|$|[^0-9.])`)

type noteTodoReminderItem struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Done   bool   `json:"done"`
	Yearly bool   `json:"yearly"`
}

type noteTodoReminderPayload struct {
	Items []noteTodoReminderItem `json:"items"`
}

// NoteReminderListView 由所有可见的待办记录推导日程提醒。
func NoteReminderListView(ctx context.Context, userId string, req *native.NoteReminderListReq) ([]*native.NoteReminder, int32, *models.Err) {
	scope, e := resolveDataScope(userId, req.GetScope(), req.GetGroupId(), true)
	if e != nil {
		return nil, 0, e
	}
	rows, e := allNoteTodoRows(scope)
	if e != nil {
		return nil, 0, e
	}
	notebookIDs := make([]uint32, 0)
	ownerIDs := make([]string, 0)
	seenNB := map[uint32]bool{}
	for i := range rows {
		nbID := derefUint32(rows[i].NotebookId)
		if !seenNB[nbID] {
			seenNB[nbID] = true
			notebookIDs = append(notebookIDs, nbID)
		}
		ownerIDs = append(ownerIDs, derefStr(rows[i].UserId))
	}
	notebooks, err := db.NoteNotebookListByIds(notebookIDs)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	nbByID := make(map[uint32]*entity.NoteNotebookORM, len(notebooks))
	for i := range notebooks {
		nbByID[derefUint32(notebooks[i].Id)] = &notebooks[i]
	}
	ownerNames, e := noteOwnerNames(ownerIDs)
	if e != nil {
		return nil, 0, e
	}
	reminders := buildNoteReminders(rows, nbByID, ownerNames, time.Now())
	return reminders, int32(len(reminders)), nil
}

// allNoteTodoRows 分页拿到作用域内全部未删除的待办记录。
func allNoteTodoRows(scope db.DataScope) ([]entity.NoteEntryORM, *models.Err) {
	const pageSize = 200
	rows := make([]entity.NoteEntryORM, 0)
	for page := 1; ; page++ {
		part, total, err := db.NoteEntryList(db.NoteEntryFilter{
			Scope:    scope,
			Kind:     noteKindTodo,
			Page:     page,
			PageSize: pageSize,
		})
		if err != nil {
			return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
		}
		rows = append(rows, part...)
		if len(part) == 0 || len(part) < pageSize || int64(len(rows)) >= total {
			break
		}
	}
	return rows, nil
}

// buildNoteReminders 纯函数，便于用固定时间测试。
func buildNoteReminders(
	rows []entity.NoteEntryORM,
	notebooks map[uint32]*entity.NoteNotebookORM,
	ownerNames map[string]string,
	now time.Time,
) []*native.NoteReminder {
	reminders := make([]*native.NoteReminder, 0)
	for i := range rows {
		row := &rows[i]
		var payload noteTodoReminderPayload
		if err := json.Unmarshal([]byte(derefStr(row.Payload)), &payload); err != nil {
			continue
		}
		nb := notebooks[derefUint32(row.NotebookId)]
		for j := range payload.Items {
			item := payload.Items[j]
			title := strings.TrimSpace(item.Title)
			month, day, ok := parseNoteReminderDate(title)
			if !ok || (!item.Yearly && item.Done) {
				continue
			}
			due, ok := nextNoteReminderDate(now, month, day, item.Yearly)
			if !ok {
				continue
			}
			rem := &native.NoteReminder{
				EntryId:    row.Id,
				NotebookId: row.NotebookId,
				ItemId:     strPtrValue(item.ID),
				Title:      strPtrValue(strings.TrimSpace(item.Title)),
				DueDate:    strPtrValue(due.Format("2006-01-02")),
				Yearly:     boolPtr(item.Yearly),
				Done:       boolPtr(item.Done),
			}
			if nb != nil {
				rem.NotebookName = nb.Name
				if name := ownerNames[derefStr(nb.UserId)]; name != "" {
					rem.OwnerName = strPtrValue(name)
				}
			}
			reminders = append(reminders, rem)
		}
	}
	sort.SliceStable(reminders, func(i, j int) bool {
		if reminders[i].GetDueDate() != reminders[j].GetDueDate() {
			return reminders[i].GetDueDate() < reminders[j].GetDueDate()
		}
		if reminders[i].GetEntryId() != reminders[j].GetEntryId() {
			return reminders[i].GetEntryId() < reminders[j].GetEntryId()
		}
		return reminders[i].GetItemId() < reminders[j].GetItemId()
	})
	return reminders
}

func parseNoteReminderDate(title string) (int, int, bool) {
	m := noteReminderDatePattern.FindStringSubmatch(title)
	if m == nil {
		return 0, 0, false
	}
	month, errMonth := strconv.Atoi(m[1])
	day, errDay := strconv.Atoi(m[2])
	if errMonth != nil || errDay != nil || !validNoteMonthDay(month, day) {
		return 0, 0, false
	}
	return month, day, true
}

func validNoteMonthDay(month, day int) bool {
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return false
	}
	// 用闰年校验 02.29，确保闰日也可以作为每年提醒。
	t := time.Date(2000, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return int(t.Month()) == month && t.Day() == day
}

// nextNoteReminderDate 计算提醒日期。
// 长期待办取今天及以后的下一个周年；普通待办优先取今年（已过则仍作为逾期显示），
// 今年无效的日期（如非闰年的 02.29）才向后找下一个合法年份。
func nextNoteReminderDate(now time.Time, month, day int, yearly bool) (time.Time, bool) {
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	for year := now.Year(); year <= now.Year()+8; year++ {
		d := time.Date(year, time.Month(month), day, 0, 0, 0, 0, loc)
		if int(d.Month()) != month || d.Day() != day {
			continue
		}
		if yearly {
			if !d.Before(today) {
				return d, true
			}
			continue
		}
		if year == now.Year() || !d.Before(today) {
			return d, true
		}
	}
	return time.Time{}, false
}
