import 'cn_bank_bin.dart';

class BankCardParseResult {
  const BankCardParseResult({this.cardNo = '', this.bankName = ''});

  final String cardNo;
  final String bankName;

  bool get isEmpty => cardNo.isEmpty;
}

String _normalizeBankOcrDigits(String text) {
  const fw = '０１２３４５６７８９';
  const hw = '0123456789';
  var s = text;
  for (var i = 0; i < 10; i++) {
    s = s.replaceAll(fw[i], hw[i]);
  }
  // 常见 OCR 把 0/O、1/I/l 混淆
  return s.replaceAll('O', '0').replaceAll('o', '0').replaceAll('I', '1').replaceAll('l', '1');
}

/// 从 OCR 全文提取银行卡号，并用 BIN 推断银行名称。
BankCardParseResult extractCnBankCard(String text) {
  final norm = _normalizeBankOcrDigits(text);
  final compact = norm.replaceAll(RegExp(r'[\s\-_]'), '');
  // 优先连续 16–19 位；再尝试带空格分组的卡号拼回
  final candidates = <String>{
    ...RegExp(r'(?<!\d)\d{13,19}(?!\d)').allMatches(compact).map((m) => m.group(0)!),
  };
  // 原文中 4 位一组
  for (final m in RegExp(r'(?:\d{4}[\s\-]+){3,4}\d{1,4}').allMatches(norm)) {
    candidates.add(m.group(0)!.replaceAll(RegExp(r'\D'), ''));
  }

  String best = '';
  for (final c in candidates) {
    if (c.length < 13 || c.length > 19) continue;
    if (c.startsWith('0')) continue;
    // 身份证号易误入：18 位且校验通过则跳过
    if (c.length == 18 && RegExp(r'^\d{17}[\dXx]$').hasMatch(c)) continue;
    if (_looksLikeCard(c) && c.length >= best.length) {
      best = c;
    }
  }
  if (best.isEmpty) return const BankCardParseResult();
  return BankCardParseResult(cardNo: best, bankName: lookupBankNameByBin(best));
}

bool _looksLikeCard(String digits) {
  // 银联常见 62；Visa 4；Mastercard 5；部分本行卡
  final first = digits[0];
  if (first == '3' || first == '4' || first == '5' || first == '6') return true;
  return digits.length >= 16;
}
