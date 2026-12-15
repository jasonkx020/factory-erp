import 'package:flutter/services.dart';

/// 去掉空格/横线，保留数字与末位 X（身份证）。
String compactCnIdCard(String raw) {
  final s = raw.trim().toUpperCase().replaceAll(RegExp(r'[\s\-_]'), '');
  return s.replaceAll(RegExp(r'[^0-9X]'), '');
}

/// 仅保留数字（银行卡）。
String compactBankCard(String raw) {
  return raw.replaceAll(RegExp(r'[^0-9]'), '');
}

/// 身份证展示：6-8-4（地区码 / 出生日期 / 顺序+校验）。
String formatCnIdCardDisplay(String raw) {
  final c = compactCnIdCard(raw);
  if (c.isEmpty) return '';
  final buf = StringBuffer();
  for (var i = 0; i < c.length && i < 18; i++) {
    if (i == 6 || i == 14) buf.write(' ');
    buf.write(c[i]);
  }
  return buf.toString();
}

/// 银行卡展示：每 4 位一组。
String formatBankCardDisplay(String raw) {
  final c = compactBankCard(raw);
  if (c.isEmpty) return '';
  final buf = StringBuffer();
  for (var i = 0; i < c.length && i < 19; i++) {
    if (i > 0 && i % 4 == 0) buf.write(' ');
    buf.write(c[i]);
  }
  return buf.toString();
}

int _cursorFromCompactIndex(String formatted, int compactIndex) {
  if (compactIndex <= 0) return 0;
  var seen = 0;
  for (var i = 0; i < formatted.length; i++) {
    if (formatted[i] != ' ') {
      seen++;
      if (seen >= compactIndex) return i + 1;
    }
  }
  return formatted.length;
}

/// 输入时实时按 6-8-4 分组。
class CnIdCardInputFormatter extends TextInputFormatter {
  @override
  TextEditingValue formatEditUpdate(TextEditingValue oldValue, TextEditingValue newValue) {
    final compact = compactCnIdCard(newValue.text);
    final clipped = compact.length > 18 ? compact.substring(0, 18) : compact;
    final formatted = formatCnIdCardDisplay(clipped);

    final sel = newValue.selection;
    final before = sel.isValid ? compactCnIdCard(newValue.text.substring(0, sel.end.clamp(0, newValue.text.length))) : clipped;
    final compactCursor = before.length.clamp(0, clipped.length);
    final offset = _cursorFromCompactIndex(formatted, compactCursor);

    return TextEditingValue(
      text: formatted,
      selection: TextSelection.collapsed(offset: offset),
    );
  }
}

/// 输入时实时按每 4 位分组。
class BankCardInputFormatter extends TextInputFormatter {
  @override
  TextEditingValue formatEditUpdate(TextEditingValue oldValue, TextEditingValue newValue) {
    final compact = compactBankCard(newValue.text);
    final clipped = compact.length > 19 ? compact.substring(0, 19) : compact;
    final formatted = formatBankCardDisplay(clipped);

    final sel = newValue.selection;
    final before = sel.isValid ? compactBankCard(newValue.text.substring(0, sel.end.clamp(0, newValue.text.length))) : clipped;
    final compactCursor = before.length.clamp(0, clipped.length);
    final offset = _cursorFromCompactIndex(formatted, compactCursor);

    return TextEditingValue(
      text: formatted,
      selection: TextSelection.collapsed(offset: offset),
    );
  }
}
