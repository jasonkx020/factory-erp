import 'package:erp_employee/core/cn_number_display.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('id card 6-8-4 format and compact roundtrip', () {
    const raw = '110101199001011237';
    expect(formatCnIdCardDisplay(raw), '110101 19900101 1237');
    expect(compactCnIdCard('110101 19900101 1237'), raw);
    expect(compactCnIdCard('110101-19900101-123X'), '11010119900101123X');
  });

  test('bank card groups of 4', () {
    expect(formatBankCardDisplay('6222021234567890'), '6222 0212 3456 7890');
    expect(compactBankCard('6222 0212 3456 7890'), '6222021234567890');
    expect(formatBankCardDisplay('6222021234567890123'), '6222 0212 3456 7890 123');
  });

  test('id card formatter inserts spaces', () {
    final f = CnIdCardInputFormatter();
    final out = f.formatEditUpdate(
      TextEditingValue.empty,
      TextEditingValue(
        text: '110101199001011237',
        selection: TextSelection.collapsed(offset: 18),
      ),
    );
    expect(out.text, '110101 19900101 1237');
  });

  test('bank card formatter inserts spaces', () {
    final f = BankCardInputFormatter();
    final out = f.formatEditUpdate(
      TextEditingValue.empty,
      TextEditingValue(
        text: '6222021234567890',
        selection: TextSelection.collapsed(offset: 16),
      ),
    );
    expect(out.text, '6222 0212 3456 7890');
  });
}
