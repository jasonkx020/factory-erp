/// 营业执照 OCR 文本结构化结果。
class BusinessLicenseParseResult {
  const BusinessLicenseParseResult({
    this.name = '',
    this.uscc = '',
    this.legalPerson = '',
  });

  final String name;
  final String uscc;
  final String legalPerson;

  bool get isEmpty => name.isEmpty && uscc.isEmpty && legalPerson.isEmpty;
}

final _usccRe = RegExp(r'[0-9A-Z]{18}');
final _cnPersonRe = RegExp(r'^[\u4e00-\u9fff·•]{2,20}$');

/// 从营业执照照面 OCR 全文提取企业名称、统一社会信用代码、法定代表人。
BusinessLicenseParseResult extractCnBusinessLicense(String text) {
  if (text.trim().isEmpty) return const BusinessLicenseParseResult();
  final uscc = _extractUscc(text) ?? '';
  final name = _extractName(text) ?? '';
  final legal = _extractLegalPerson(text) ?? '';
  return BusinessLicenseParseResult(name: name, uscc: uscc, legalPerson: legal);
}

String? _extractUscc(String text) {
  final compact = text.toUpperCase().replaceAll(RegExp(r'[\s\-_]'), '');
  // 标签后优先
  final labeled = RegExp(
    r'(?:统一社会信用代码|社会信用代码|信用代码)[:：\s]*([0-9A-Za-z]{18})',
  ).firstMatch(text.replaceAll('\n', ' '));
  if (labeled != null) return labeled.group(1)!.toUpperCase();

  // 全文扫描：信用代码多为 91/92/93 开头
  String? best;
  for (final m in _usccRe.allMatches(compact)) {
    final code = m.group(0)!;
    if (code.startsWith('91') || code.startsWith('92') || code.startsWith('93') || code.startsWith('Y')) {
      return code;
    }
    best ??= code;
  }
  return best;
}

String? _extractName(String text) {
  final inline = RegExp(
    r'(?:名\s*称|企业名称|单位名称)\s*[:：\s]*([^\n\r]{2,80})',
  ).firstMatch(text);
  if (inline != null) {
    final n = _sanitizeOrgName(inline.group(1)!);
    if (n != null) return n;
  }

  final lines = _lines(text);
  for (var i = 0; i < lines.length; i++) {
    final line = lines[i];
    if (!RegExp(r'(名\s*称|企业名称|单位名称)').hasMatch(line)) continue;
    final rest = line.replaceFirst(RegExp(r'^.*?(?:名\s*称|企业名称|单位名称)\s*[:：\s]*'), '').trim();
    final fromRest = _sanitizeOrgName(rest);
    if (fromRest != null) return fromRest;
    if (i + 1 < lines.length) {
      final next = _sanitizeOrgName(lines[i + 1]);
      if (next != null) return next;
    }
  }
  return null;
}

String? _extractLegalPerson(String text) {
  final inline = RegExp(
    r'(?:法定代表人|法人代表|法\s*人)\s*[:：\s]*([\u4e00-\u9fff·•]{2,20})',
  ).firstMatch(text);
  if (inline != null) {
    final n = _sanitizePerson(inline.group(1)!);
    if (n != null) return n;
  }

  final lines = _lines(text);
  for (var i = 0; i < lines.length; i++) {
    final line = lines[i];
    if (!RegExp(r'(法定代表人|法人代表|法\s*人)').hasMatch(line)) continue;
    // 避免「非法人」误命中：要求标签靠前
    if (RegExp(r'非\s*法\s*人').hasMatch(line) && !RegExp(r'法定代表人|法人代表').hasMatch(line)) {
      continue;
    }
    final rest = line
        .replaceFirst(RegExp(r'^.*?(?:法定代表人|法人代表|法\s*人)\s*[:：\s]*'), '')
        .trim();
    final fromRest = _sanitizePerson(rest);
    if (fromRest != null) return fromRest;
    if (i + 1 < lines.length) {
      final next = _sanitizePerson(lines[i + 1]);
      if (next != null) return next;
    }
  }
  return null;
}

List<String> _lines(String text) => text
    .split(RegExp(r'[\r\n]+'))
    .map((e) => e.trim())
    .where((e) => e.isNotEmpty)
    .toList();

String? _sanitizeOrgName(String raw) {
  var s = raw.trim();
  // 去掉尾部其它字段粘连
  s = s.split(RegExp(r'(类型|住所|经营场所|注册资本|成立日期|营业期限|经营范围)')).first.trim();
  s = s.replaceAll(RegExp(r'^[:：\s]+'), '');
  if (s.length < 2 || s.length > 80) return null;
  if (RegExp(r'^[\dA-Z]{10,}$').hasMatch(s)) return null;
  // 至少含一个中文或常见公司后缀
  if (!RegExp(r'[\u4e00-\u9fff]').hasMatch(s) && !s.contains('Ltd') && !s.contains('Co')) {
    return null;
  }
  if (s == '名称' || s == '企业名称' || s == '单位名称') return null;
  return s;
}

String? _sanitizePerson(String raw) {
  var s = raw.trim().replaceAll(RegExp(r'[^\u4e00-\u9fff·•]'), '');
  if (!_cnPersonRe.hasMatch(s)) return null;
  if (s.contains('法人') || s.contains('代表') || s.contains('姓名')) return null;
  return s;
}
