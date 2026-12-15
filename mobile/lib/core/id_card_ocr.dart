import 'cn_id_card_parse.dart';
import 'cn_mlkit_ocr.dart';
import 'native_ocr_reader.dart';

/// 身份证 OCR 可插拔适配器。
class IdCardOcrResult {
  const IdCardOcrResult({this.name = '', this.idCardNo = '', this.address = '', this.configured = true, this.message = ''});

  final String name;
  final String idCardNo;
  final String address;
  final bool configured;
  final String message;
}

abstract class IdCardOcr {
  Future<IdCardOcrResult> recognizeBytes(List<int> bytes, {String filename = 'idcard.jpg'});
}

/// 未配置时返回空结果，不阻塞手填开户。
class LocalStubIdCardOcr implements IdCardOcr {
  @override
  Future<IdCardOcrResult> recognizeBytes(List<int> bytes, {String filename = 'idcard.jpg'}) async {
    return const IdCardOcrResult(
      configured: false,
      message: 'OCR 未配置，请手填姓名与身份证号',
    );
  }
}

/// 端上身份证识别：中文 ML Kit（姓名）+ 拉丁/native（证号）并行合并。
class NativeIdCardOcr implements IdCardOcr {
  NativeIdCardOcr({CnMlKitOcr? cnOcr, NativeOcrReader? latinReader})
      : _cnOcr = cnOcr ?? CnMlKitOcr.instance,
        _latinReader = latinReader ?? NativeOcrReader.instance;

  final CnMlKitOcr _cnOcr;
  final NativeOcrReader _latinReader;

  @override
  Future<IdCardOcrResult> recognizeBytes(List<int> bytes, {String filename = 'idcard.jpg'}) async {
    try {
      // 并行：中文（姓名）+ flutter_ocr_native 拉丁（证号更稳）；任一引擎失败不拖垮另一路
      Future<String> safe(Future<String> f) async {
        try {
          return await f;
        } catch (_) {
          return '';
        }
      }

      final pair = await Future.wait<String>([
        safe(_cnOcr.readTextFromBytes(bytes)),
        safe(_latinReader.readTextFromBytes(bytes)),
      ]);
      final cnText = pair[0];
      final latinText = pair[1];
      final merged = '$cnText\n$latinText';

      final name = extractCnIdCardName(cnText) ?? extractCnIdCardName(merged) ?? '';
      final id = extractCnIdCardNo(latinText) ??
          extractCnIdCardNo(cnText) ??
          extractCnIdCardNo(merged) ??
          '';

      if (id.isEmpty && name.isEmpty) {
        return const IdCardOcrResult(message: '未识别到姓名/身份证号，请手填');
      }
      if (id.isEmpty) {
        return IdCardOcrResult(name: name, message: '已填入姓名，身份证号请手填');
      }
      if (name.isEmpty) {
        return IdCardOcrResult(idCardNo: id, message: '已填入身份证号，姓名请核对或手填');
      }
      return IdCardOcrResult(
        name: name,
        idCardNo: id,
        message: '已填入姓名与身份证号，可手改',
      );
    } catch (_) {
      return const IdCardOcrResult(
        configured: false,
        message: '本地身份证识别失败，请手填',
      );
    }
  }
}

/// 调用后端身份证 OCR（如 `/hr/id-card/ocr` 或 `/purchase/ocr/id-card`）；未开通时返回 OCR_NOT_CONFIGURED。
class HttpIdCardOcr implements IdCardOcr {
  HttpIdCardOcr(this._upload);

  final Future<({bool ok, String msg, Map<String, dynamic>? data})> Function(
    List<int> bytes,
    String filename,
  ) _upload;

  @override
  Future<IdCardOcrResult> recognizeBytes(List<int> bytes, {String filename = 'idcard.jpg'}) async {
    final r = await _upload(bytes, filename);
    if (!r.ok) {
      final notCfg = r.msg.contains('OCR_NOT_CONFIGURED') || r.msg.contains('NOT_IMPLEMENTED');
      return IdCardOcrResult(
        configured: !notCfg,
        message: notCfg ? 'OCR 暂未开通，请手填' : r.msg,
      );
    }
    final d = r.data ?? {};
    return IdCardOcrResult(
      name: '${d['name'] ?? ''}',
      idCardNo: '${d['id_card_no'] ?? ''}',
      address: '${d['address'] ?? ''}',
    );
  }
}
