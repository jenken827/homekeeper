import 'package:homekeeper/models/note_content.dart';
import 'package:homekeeper/proto/native/note_api.pb.dart';

/// 解析服务端返回的 YYYY-MM-DD 日期（按本地日期理解）。
DateTime? noteReminderDate(NoteReminder reminder) {
  final raw = reminder.dueDate.trim();
  if (raw.isEmpty) return null;
  final parsed = DateTime.tryParse(raw);
  if (parsed == null) return null;
  return DateTime(parsed.year, parsed.month, parsed.day);
}

/// 日程页展示的标题：日期已经单独做成徽标，这里去掉标题开头的 mm.dd。
String noteReminderTitle(NoteReminder reminder) {
  final stripped = stripNoteTodoDatePrefix(reminder.title).trim();
  return stripped.isEmpty ? reminder.title : stripped;
}

bool noteReminderIsToday(NoteReminder reminder, DateTime now) {
  final date = noteReminderDate(reminder);
  if (date == null) return false;
  return date.year == now.year && date.month == now.month && date.day == now.day;
}

bool noteReminderIsOverdue(NoteReminder reminder, DateTime now) {
  final date = noteReminderDate(reminder);
  if (date == null || reminder.yearly) return false;
  final today = DateTime(now.year, now.month, now.day);
  return date.isBefore(today);
}
