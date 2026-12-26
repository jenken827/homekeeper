import 'package:flutter_test/flutter_test.dart';
import 'package:homekeeper/models/note_content.dart';

void main() {
  test('text payload round-trips', () {
    const p = NoteTextPayload('今天去公园');
    expect(p.encode(), '{"text":"今天去公园"}');
    final decoded = decodeNotePayload('text', p.encode());
    expect(decoded, isA<NoteTextPayload>());
    expect((decoded as NoteTextPayload).text, '今天去公园');
  });

  test('todo toggle keeps doneAt and lines parse', () {
    final items = parseTodoLines('牛奶\n鸡蛋');
    expect(items, hasLength(2));
    final todo = NoteTodoPayload(items: items);
    final toggled = todo.toggle(0, nowMs: 123);
    expect(toggled.items[0].done, isTrue);
    expect(toggled.items[0].doneAt, 123);
    final decoded =
        decodeNotePayload('todo', toggled.encode()) as NoteTodoPayload;
    expect(decoded.items[0].done, isTrue);
    expect(decoded.items[1].done, isFalse);
  });

  test('table parse and serialize', () {
    final table = parseTableText('项目|金额\n房租|3000\n水电|180');
    expect(table.columns, hasLength(2));
    expect(table.rows, hasLength(2));
    expect(table.rows[0].cells['c_1'], '3000');
    final text = tableToText(table);
    expect(text, contains('项目|金额'));
    final decoded =
        decodeNotePayload('table', table.encode()) as NoteTablePayload;
    expect(decoded.rows[1].cells['c_0'], '水电');
  });

  test('unknown payload is preserved byte-for-byte', () {
    const raw = '{"future": [1, 2, 3]}';
    final decoded = decodeNotePayload('future', raw);
    expect(decoded, isA<NoteUnknownPayload>());
    expect(decoded.encode(), raw);
  });
}
