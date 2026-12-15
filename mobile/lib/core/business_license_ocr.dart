import 'cn_business_license_parse.dart';
import 'cn_mlkit_ocr.dart';

class BusinessLicenseOcrResult {
  const BusinessLicenseOcrResult({
    this.name = '',
    this.uscc = '',
    this.legalPerson = '',
    this.configured = true,
    this.message = '',
  });

  final String name;
  final String uscc;
  final String legalPerson;
  final bool configured;
  final String message;

  bool get isEmpty => name.isEmpty && uscc.isEmpty && legalPerson.isEmpty;
}

abstract class BusinessLicenseOcr {
  Future<BusinessLicenseOcrResult> recognizeBytes(List<int> bytes, {String filename = 'license.jpg'});
}

/// 端上中文 ML Kit 识别营业执照照面；失败可手填。
class NativeBusinessLicenseOcr implements BusinessLicenseOcr {
  NativeBusinessLicenseOcr({CnMlKitOcr? cnOcr}) : _cnOcr = cnOcr ?? CnMlKitOcr.instance;

  final CnMlKitOcr _cnOcr;

  @override
  Future<BusinessLicenseOcrResult> recognizeBytes(List<int> bytes, {String filename = 'license.jpg'}) async {
    try {
      final text = await _cnOcr.readTextFromBytes(bytes);
      final parsed = extractCnBusinessLicense(text);
      if (parsed.isEmpty) {
        return const BusinessLicenseOcrResult(message: '未识别到执照信息，请手填');
      }
      final parts = <String>[];
      if (parsed.name.isNotEmpty) parts.add('名称');
      if (parsed.uscc.isNotEmpty) parts.add('信用代码');
      if (parsed.legalPerson.isNotEmpty) parts.add('法人');
      return BusinessLicenseOcrResult(
        name: parsed.name,
        uscc: parsed.uscc,
        legalPerson: parsed.legalPerson,
        message: '已填入${parts.join('、')}，可手改',
      );
    } catch (_) {
      return const BusinessLicenseOcrResult(
        configured: false,
        message: '本地执照识别失败，请手填',
      );
    }
  }
}
