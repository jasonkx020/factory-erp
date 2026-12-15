import 'cn_bank_card_parse.dart';
import 'cn_mlkit_ocr.dart';
import 'native_ocr_reader.dart';

class BankCardOcrResult {
  const BankCardOcrResult({
    this.cardNo = '',
    this.bankName = '',
    this.configured = true,
    this.message = '',
  });

  final String cardNo;
  final String bankName;
  final bool configured;
  final String message;
}

abstract class BankCardOcr {
  Future<BankCardOcrResult> recognizeBytes(List<int> bytes, {String filename = 'bank.jpg'});
}

/// 端上 OCR + BIN 银行名；失败可手填。
/// 并行 native + ML Kit 拉丁；空结果自动重试一次（缓解首次冷启动失败）。
class NativeBankCardOcr implements BankCardOcr {
  NativeBankCardOcr({NativeOcrReader? reader, CnMlKitOcr? cnOcr})
      : _reader = reader ?? NativeOcrReader.instance,
        _cnOcr = cnOcr ?? CnMlKitOcr.instance;

  final NativeOcrReader _reader;
  final CnMlKitOcr _cnOcr;

  Future<String> _readMerged(List<int> bytes) async {
    Future<String> safe(Future<String> f) async {
      try {
        return await f;
      } catch (_) {
        return '';
      }
    }

    final pair = await Future.wait<String>([
      safe(_reader.readTextFromBytes(bytes)),
      safe(_cnOcr.readLatinTextFromBytes(bytes)),
    ]);
    return '${pair[0]}\n${pair[1]}'.trim();
  }

  @override
  Future<BankCardOcrResult> recognizeBytes(List<int> bytes, {String filename = 'bank.jpg'}) async {
    try {
      var text = await _readMerged(bytes);
      var parsed = extractCnBankCard(text);
      if (parsed.isEmpty) {
        // 首次冷启动常见空结果：稍等再跑一轮
        await Future<void>.delayed(const Duration(milliseconds: 400));
        text = await _readMerged(bytes);
        parsed = extractCnBankCard(text);
      }
      if (parsed.isEmpty) {
        return const BankCardOcrResult(
          message: '未识别到银行卡号，请手填',
        );
      }
      final msg = parsed.bankName.isEmpty
          ? '已填入卡号，银行名未匹配可手填'
          : '已填入卡号与银行名，可手改';
      return BankCardOcrResult(
        cardNo: parsed.cardNo,
        bankName: parsed.bankName,
        message: msg,
      );
    } catch (_) {
      return const BankCardOcrResult(
        configured: false,
        message: '本地银行卡识别失败，请手填',
      );
    }
  }
}
