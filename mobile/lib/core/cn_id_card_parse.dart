/// 从 OCR 全文提取中国大陆 18 位身份证号（含校验位）。
String? extractCnIdCardNo(String text) {
  if (text.trim().isEmpty) return null;
  final norm = _normalizeOcrDigits(text).toUpperCase();
  // 去掉空格/横线后再抽；再从「仅数字与 X」串中滑窗，抗行内断字
  final compact = norm.replaceAll(RegExp(r'[\s\-_]'), '');
  final digitsOnly = compact.replaceAll(RegExp(r'[^0-9X]'), '');

  String? pick(String hay) {
    final re = RegExp(r'[1-9]\d{5}(?:19|20)\d{2}(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01])\d{3}[\dX]');
    for (final m in re.allMatches(hay)) {
      final id = m.group(0)!;
      if (isValidCnIdCardNo(id)) return id;
    }
    return re.firstMatch(hay)?.group(0);
  }

  return pick(compact) ?? pick(digitsOnly) ?? _slideId(digitsOnly);
}

String? _slideId(String digitsOnly) {
  if (digitsOnly.length < 18) return null;
  for (var i = 0; i <= digitsOnly.length - 18; i++) {
    final id = digitsOnly.substring(i, i + 18);
    if (!RegExp(r'^[1-9]\d{17}$|^[1-9]\d{16}X$').hasMatch(id)) continue;
    if (isValidCnIdCardNo(id)) return id;
  }
  // 宽松：任意形似 18 位
  for (var i = 0; i <= digitsOnly.length - 18; i++) {
    final id = digitsOnly.substring(i, i + 18);
    if (RegExp(r'^[1-9]\d{5}(?:19|20)\d{2}\d{4}\d{3}[\dX]$').hasMatch(id)) return id;
  }
  return null;
}

String _normalizeOcrDigits(String text) {
  const fw = '０１２３４５６７８９';
  const hw = '0123456789';
  var s = text;
  for (var i = 0; i < 10; i++) {
    s = s.replaceAll(fw[i], hw[i]);
  }
  return s
      .replaceAll('×', 'X')
      .replaceAll('х', 'X')
      .replaceAll('Х', 'X')
      .replaceAll('ⅹ', 'X');
}

bool isValidCnIdCardNo(String id) {
  if (!RegExp(r'^[1-9]\d{5}(?:19|20)\d{2}(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01])\d{3}[\dXx]$').hasMatch(id)) {
    return false;
  }
  const weights = [7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2];
  const checks = ['1', '0', 'X', '9', '8', '7', '6', '5', '4', '3', '2'];
  var sum = 0;
  for (var i = 0; i < 17; i++) {
    sum += int.parse(id[i]) * weights[i];
  }
  return checks[sum % 11] == id[17].toUpperCase();
}

final _cnNameRe = RegExp(r'^[\u4e00-\u9fff·•]{2,20}$');

/// 从身份证 OCR 全文提取姓名（对应正面「姓名」栏）。
String? extractCnIdCardName(String text) {
  if (text.trim().isEmpty) return null;

  // 同行：姓名张三 / 姓名：张三 / 姓名 张三
  final inline = RegExp(r'姓\s*名\s*[:：\s]*([\u4e00-\u9fff·•]{2,20})').firstMatch(text);
  if (inline != null) {
    final n = _sanitizeName(inline.group(1)!);
    if (n != null) return n;
  }

  final lines = text
      .split(RegExp(r'[\r\n]+'))
      .map((e) => e.trim())
      .where((e) => e.isNotEmpty)
      .toList();

  for (var i = 0; i < lines.length; i++) {
    final line = lines[i];
    if (!RegExp(r'姓\s*名').hasMatch(line)) continue;
    final rest = line.replaceFirst(RegExp(r'^.*?姓\s*名\s*[:：\s]*'), '').trim();
    final fromRest = _sanitizeName(rest);
    if (fromRest != null) return fromRest;
    if (i + 1 < lines.length) {
      final next = _sanitizeName(lines[i + 1]);
      if (next != null) return next;
    }
  }

  // 兜底：证件正面姓名通常在证号上方、较短中文串；避开地址关键词
  const skip = ['住址', '出生', '性别', '民族', '公民', '身份', '号码', '签发', '机关', '有效'];
  for (final line in lines) {
    if (skip.any(line.contains)) continue;
    if (RegExp(r'\d{6,}').hasMatch(line)) continue;
    final n = _sanitizeName(line.replaceAll(RegExp(r'[^\u4e00-\u9fff·•]'), ''));
    if (n != null && n.length <= 6) return n;
  }
  return null;
}

String? _sanitizeName(String raw) {
  var s = raw.trim();
  s = s.replaceAll(RegExp(r'[^\u4e00-\u9fff·•]'), '');
  if (!_cnNameRe.hasMatch(s)) return null;
  // 过滤常见误识标签
  if (s.contains('姓名') || s.contains('性别') || s.contains('民族') || s.contains('住址')) return null;
  return s;
}
