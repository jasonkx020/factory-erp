import 'dart:io';
import 'dart:typed_data';

import 'package:google_mlkit_text_recognition/google_mlkit_text_recognition.dart';

/// 端上 OCR：优先中文脚本（姓名/执照），失败回退拉丁（证号数字仍可用）。
class CnMlKitOcr {
  CnMlKitOcr._();

  static final CnMlKitOcr instance = CnMlKitOcr._();

  TextRecognizer? _zh;
  TextRecognizer? _latin;

  TextRecognizer get _zhEnsure {
    return _zh ??= TextRecognizer(script: TextRecognitionScript.chinese);
  }

  TextRecognizer get _latinEnsure {
    return _latin ??= TextRecognizer(script: TextRecognitionScript.latin);
  }

  Future<String> readTextFromBytes(List<int> bytes) async {
    final u8 = bytes is Uint8List ? bytes : Uint8List.fromList(bytes);
    if (u8.isEmpty) return '';
    final path = '${Directory.systemTemp.path}/erp_cn_ocr_${DateTime.now().microsecondsSinceEpoch}.jpg';
    final file = File(path);
    try {
      await file.writeAsBytes(u8, flush: true);
      final input = InputImage.fromFilePath(path);
      // 中文优先；未引入中文模型或失败时用拉丁，保证证号链路可用
      try {
        final zh = await _zhEnsure.processImage(input);
        final t = zh.text.trim();
        if (t.isNotEmpty) return t;
      } catch (_) {}
      try {
        final la = await _latinEnsure.processImage(input);
        return la.text.trim();
      } catch (_) {
        return '';
      }
    } finally {
      try {
        if (await file.exists()) await file.delete();
      } catch (_) {}
    }
  }

  /// 银行卡等数字场景：拉丁脚本优先（冷启动后数字更稳）。
  Future<String> readLatinTextFromBytes(List<int> bytes) async {
    final u8 = bytes is Uint8List ? bytes : Uint8List.fromList(bytes);
    if (u8.isEmpty) return '';
    final path = '${Directory.systemTemp.path}/erp_latin_ocr_${DateTime.now().microsecondsSinceEpoch}.jpg';
    final file = File(path);
    try {
      await file.writeAsBytes(u8, flush: true);
      final input = InputImage.fromFilePath(path);
      try {
        final la = await _latinEnsure.processImage(input);
        final t = la.text.trim();
        if (t.isNotEmpty) return t;
      } catch (_) {}
      // 拉丁空结果时再试中文模型（偶发把数字跑进中文引擎）
      try {
        final zh = await _zhEnsure.processImage(input);
        return zh.text.trim();
      } catch (_) {
        return '';
      }
    } finally {
      try {
        if (await file.exists()) await file.delete();
      } catch (_) {}
    }
  }

  /// 预创建识别器，减少首次银行卡/证号 OCR 空结果。
  Future<void> warmUp() async {
    try {
      _latinEnsure;
      _zhEnsure;
    } catch (_) {}
  }

  Future<void> dispose() async {
    final z = _zh;
    final l = _latin;
    _zh = null;
    _latin = null;
    if (z != null) await z.close();
    if (l != null) await l.close();
  }
}
