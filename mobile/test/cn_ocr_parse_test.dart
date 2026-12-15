import 'package:erp_employee/core/cn_bank_bin.dart';
import 'package:erp_employee/core/cn_bank_card_parse.dart';
import 'package:erp_employee/core/cn_business_license_parse.dart';
import 'package:erp_employee/core/cn_id_card_parse.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('extract valid id card no with checksum', () {
    const sample = 'ID NO 110101199001011237 NAME';
    expect(isValidCnIdCardNo('110101199001011237'), isTrue);
    final id = extractCnIdCardNo(sample);
    expect(id, '110101199001011237');
  });

  test('extract id card no with spaces and fullwidth', () {
    const sample = '公民身份号码\n１１０１０１１９９００１０１１２３７';
    expect(extractCnIdCardNo(sample), '110101199001011237');
  });

  test('extract id card name after 姓名 label', () {
    const sample = '姓名 张三\n性别 男\n民族 汉\n110101199001011237';
    expect(extractCnIdCardName(sample), '张三');
  });

  test('extract id card name inline', () {
    expect(extractCnIdCardName('姓名：李四五'), '李四五');
  });

  test('bank bin lookup ICBC', () {
    expect(lookupBankNameByBin('6222021234567890123'), '中国工商银行');
  });

  test('extract bank card with spaces', () {
    final r = extractCnBankCard('6222 0212 3456 7890');
    expect(r.cardNo, '6222021234567890');
    expect(r.bankName, '中国工商银行');
  });

  test('extract business license fields', () {
    const sample = '''
营业执照
统一社会信用代码 91110000MA01234567
名称 北京演示贸易有限公司
类型 有限责任公司
法定代表人 王五
经营场所 北京市朝阳区演示路1号
''';
    final r = extractCnBusinessLicense(sample);
    expect(r.uscc, '91110000MA01234567');
    expect(r.name, '北京演示贸易有限公司');
    expect(r.legalPerson, '王五');
  });

  test('extract business license legal person next line', () {
    const sample = '法定代表人\n赵六\n注册资本 100万';
    expect(extractCnBusinessLicense(sample).legalPerson, '赵六');
  });
}
