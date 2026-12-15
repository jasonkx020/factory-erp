import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:image_picker/image_picker.dart';
import 'package:provider/provider.dart';

import '../../core/auth_state.dart';
import '../../core/bank_card_ocr.dart';
import '../../core/business_license_ocr.dart';
import '../../core/cn_mlkit_ocr.dart';
import '../../core/cn_number_display.dart';
import '../../core/id_card_ocr.dart';
import '../../core/native_ocr_reader.dart';
import '../../widgets/zoomable_photo_preview.dart';

/// 原料供应商现场录入：个人 / 企业 + 证件拍照 + OCR（失败可手填）
class SupplierOnboardPage extends StatefulWidget {
  const SupplierOnboardPage({super.key});

  @override
  State<SupplierOnboardPage> createState() => _SupplierOnboardPageState();
}

class _SupplierOnboardPageState extends State<SupplierOnboardPage> {
  String _partyKind = 'person';
  final _name = TextEditingController();
  final _mobile = TextEditingController();
  final _legalMobile = TextEditingController();
  final _idCard = TextEditingController();
  final _uscc = TextEditingController();
  final _legalPerson = TextEditingController();
  final _origin = TextEditingController();
  final _bankAccount = TextEditingController();
  final _bankName = TextEditingController();

  String? _idFrontUrl;
  String? _idBackUrl;
  String? _bankFrontUrl;
  String? _licenseUrl;
  String? _legalIdFrontUrl;
  String? _legalIdBackUrl;

  bool _busy = false;
  String _msg = '';

  final _idOcr = NativeIdCardOcr();
  final _bankOcr = NativeBankCardOcr();
  final _licenseOcr = NativeBusinessLicenseOcr();

  @override
  void initState() {
    super.initState();
    // 进入页即预热 OCR，减轻银行卡「第一次总失败」
    // ignore: discarded_futures
    NativeOcrReader.instance.warmUp();
    // ignore: discarded_futures
    CnMlKitOcr.instance.warmUp();
  }

  @override
  void dispose() {
    _name.dispose();
    _mobile.dispose();
    _legalMobile.dispose();
    _idCard.dispose();
    _uscc.dispose();
    _legalPerson.dispose();
    _origin.dispose();
    _bankAccount.dispose();
    _bankName.dispose();
    super.dispose();
  }

  Future<String?> _upload(List<int> bytes, String filename) async {
    final api = context.read<AuthState>().api;
    final r = await api.postMultipart('/biz/uploads', bytes, filename: filename);
    if (!r.ok) {
      setState(() => _msg = '上传失败：${r.msg}');
      return null;
    }
    final d = r.data;
    if (d is Map && d['url'] != null) return d['url'].toString();
    if (d is Map && d['path'] != null) return d['path'].toString();
    return null;
  }

  Future<void> _pickSlot({
    required void Function(String url) onUrl,
    required Future<void> Function(List<int> bytes, String filename)? onOcr,
  }) async {
    try {
      final file = await ImagePicker().pickImage(source: ImageSource.camera, imageQuality: 85);
      if (file == null) return;
      setState(() {
        _busy = true;
        _msg = '上传中…';
      });
      final bytes = await file.readAsBytes();
      final url = await _upload(bytes, file.name);
      if (url == null) {
        setState(() => _busy = false);
        return;
      }
      onUrl(url);
      if (onOcr != null) {
        setState(() => _msg = '识别中…');
        await onOcr(bytes, file.name);
      }
      if (!mounted) return;
      setState(() {
        _busy = false;
        if (_msg.isEmpty || _msg == '上传中…' || _msg == '识别中…') {
          _msg = '已拍照，可继续手改字段';
        }
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _msg = '拍照失败，请重试或手填';
      });
    }
  }

  Future<void> _ocrIdCard(List<int> bytes, String filename) async {
    final result = await _idOcr.recognizeBytes(Uint8List.fromList(bytes), filename: filename);
    if (!mounted) return;
    if (result.name.isNotEmpty) _name.text = result.name;
    if (result.idCardNo.isNotEmpty) _idCard.text = formatCnIdCardDisplay(result.idCardNo);
    setState(() {
      _msg = result.message.isNotEmpty
          ? result.message
          : (result.idCardNo.isEmpty ? '未识别到身份证号，请手填' : '已填入识别结果，可手改');
    });
  }

  Future<void> _ocrBankCard(List<int> bytes, String filename) async {
    final result = await _bankOcr.recognizeBytes(Uint8List.fromList(bytes), filename: filename);
    if (!mounted) return;
    if (result.cardNo.isNotEmpty) _bankAccount.text = formatBankCardDisplay(result.cardNo);
    if (result.bankName.isNotEmpty) _bankName.text = result.bankName;
    setState(() {
      _msg = result.message.isNotEmpty
          ? result.message
          : (result.cardNo.isEmpty ? '未识别到银行卡号，请手填' : '已填入卡号，可手改');
    });
  }

  Future<void> _ocrLicense(List<int> bytes, String filename) async {
    var result = await _licenseOcr.recognizeBytes(Uint8List.fromList(bytes), filename: filename);
    // 本地全空时可选兜底后端 OCR（未配置则忽略）
    if (result.isEmpty && mounted) {
      try {
        final api = context.read<AuthState>().api;
        final r = await api.postMultipart('/purchase/ocr/business-license', bytes, filename: filename, fieldName: 'file');
        if (r.ok && r.data is Map) {
          final d = Map<String, dynamic>.from(r.data as Map);
          result = BusinessLicenseOcrResult(
            name: '${d['name'] ?? ''}',
            uscc: '${d['uscc'] ?? d['license_no'] ?? ''}',
            legalPerson: '${d['legal_person'] ?? ''}',
            message: '已填入执照识别结果，可手改',
          );
        }
      } catch (_) {}
    }
    if (!mounted) return;
    if (result.name.isNotEmpty) _name.text = result.name;
    if (result.uscc.isNotEmpty) _uscc.text = result.uscc;
    if (result.legalPerson.isNotEmpty) _legalPerson.text = result.legalPerson;
    setState(() {
      _msg = result.message.isNotEmpty
          ? result.message
          : (result.isEmpty ? '未识别到执照信息，请手填' : '已填入执照识别结果，可手改');
    });
  }

  Future<void> _submit() async {
    final name = _name.text.trim();
    if (name.isEmpty) {
      setState(() => _msg = '请填写姓名');
      return;
    }
    if (_partyKind == 'person') {
      if (_mobile.text.trim().isEmpty) {
        setState(() => _msg = '请填写手机号');
        return;
      }
      if (_idFrontUrl == null || _idBackUrl == null) {
        setState(() => _msg = '请拍摄身份证正反面');
        return;
      }
    } else {
      if (_legalMobile.text.trim().isEmpty) {
        setState(() => _msg = '请填写法人手机号');
        return;
      }
      if (_licenseUrl == null) {
        setState(() => _msg = '请拍摄营业执照副本');
        return;
      }
    }
    setState(() {
      _busy = true;
      _msg = '';
    });
    final api = context.read<AuthState>().api;
    final body = <String, dynamic>{
      'party_kind': _partyKind,
      'name': name,
      'supplier_type': 'raw',
      'status': 'qualified',
      'origin': _origin.text.trim(),
      if (_partyKind == 'person') ...{
        'mobile': _mobile.text.trim(),
        'id_card_no': compactCnIdCard(_idCard.text),
        'id_card_front_url': _idFrontUrl,
        'id_card_back_url': _idBackUrl,
        if (_bankFrontUrl != null) 'bank_card_front_url': _bankFrontUrl,
        if (compactBankCard(_bankAccount.text).isNotEmpty) 'bank_account': compactBankCard(_bankAccount.text),
        if (_bankName.text.trim().isNotEmpty) 'bank_name': _bankName.text.trim(),
      } else ...{
        'legal_mobile': _legalMobile.text.trim(),
        'mobile': _legalMobile.text.trim(),
        'uscc': _uscc.text.trim(),
        'legal_person': _legalPerson.text.trim(),
        'license_copy_url': _licenseUrl,
        if (_legalIdFrontUrl != null) 'id_card_front_url': _legalIdFrontUrl,
        if (_legalIdBackUrl != null) 'id_card_back_url': _legalIdBackUrl,
        if (compactCnIdCard(_idCard.text).isNotEmpty) 'id_card_no': compactCnIdCard(_idCard.text),
      },
    };
    final r = await api.post('/purchase/suppliers', body);
    if (!mounted) return;
    setState(() => _busy = false);
    if (!r.ok) {
      setState(() => _msg = _errLabel(r.msg));
      return;
    }
    ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('供应商已建档')));
    Navigator.of(context).pop(r.data);
  }

  String _errLabel(String msg) {
    const map = {
      'MOBILE_REQUIRED': '请填写手机号',
      'MOBILE_INVALID': '手机号格式不正确',
      'LEGAL_MOBILE_REQUIRED': '请填写法人手机号',
      'ID_CARD_PHOTO_REQUIRED': '请拍摄身份证正反面',
      'LICENSE_COPY_REQUIRED': '请拍摄营业执照副本',
      'NAME_REQUIRED': '请填写姓名',
    };
    return map[msg] ?? msg;
  }

  InputDecoration _fieldDeco(String label, {bool required = false, String? hint}) {
    return InputDecoration(
      label: required
          ? Text.rich(
              TextSpan(
                children: [
                  TextSpan(text: label),
                  const TextSpan(text: ' *', style: TextStyle(color: Colors.redAccent)),
                ],
              ),
            )
          : Text(label),
      hintText: hint,
      border: const OutlineInputBorder(),
    );
  }

  /// 页内可缩放预览（无弹层），下方字段可继续输入。
  Widget _slot(String title, String? url, VoidCallback onTap, {bool required = false}) {
    final api = context.read<AuthState>().api;
    final resolved = (url == null || url.isEmpty) ? '' : api.resolveMediaUrl(url);
    final taken = resolved.isNotEmpty;
    return Container(
      margin: const EdgeInsets.only(bottom: 10),
      padding: const EdgeInsets.fromLTRB(10, 10, 10, 10),
      decoration: BoxDecoration(
        border: Border.all(color: taken ? const Color(0xFFB7D8C8) : const Color(0xFFE2E8F0)),
        borderRadius: BorderRadius.circular(10),
        color: taken ? const Color(0xFFF3FAF6) : const Color(0xFFFAFBFC),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text.rich(
                      TextSpan(
                        style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 14),
                        children: [
                          TextSpan(text: title),
                          if (required) const TextSpan(text: ' *', style: TextStyle(color: Colors.redAccent)),
                        ],
                      ),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      taken ? '可点 +/- 或双指缩放，下方字段可继续改' : '未拍摄',
                      style: const TextStyle(fontSize: 12, color: Colors.black54),
                    ),
                  ],
                ),
              ),
              TextButton.icon(
                onPressed: _busy ? null : onTap,
                icon: Icon(taken ? Icons.cameraswitch_outlined : Icons.photo_camera, size: 18),
                label: Text(taken ? '重拍' : '拍照'),
              ),
            ],
          ),
          const SizedBox(height: 8),
          if (taken)
            ZoomablePhotoPreview(networkUrl: resolved, height: 190)
          else
            Material(
              color: Colors.black12,
              borderRadius: BorderRadius.circular(8),
              clipBehavior: Clip.antiAlias,
              child: InkWell(
                onTap: _busy ? null : onTap,
                child: const SizedBox(
                  height: 96,
                  child: Center(child: Icon(Icons.add_a_photo_outlined, color: Colors.black38, size: 36)),
                ),
              ),
            ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('供应商录入')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          SegmentedButton<String>(
            segments: const [
              ButtonSegment(value: 'person', label: Text('个人')),
              ButtonSegment(value: 'enterprise', label: Text('企业')),
            ],
            selected: {_partyKind},
            onSelectionChanged: (s) => setState(() => _partyKind = s.first),
          ),
          const SizedBox(height: 16),
          TextField(controller: _name, decoration: _fieldDeco('姓名', required: true)),
          const SizedBox(height: 12),
          if (_partyKind == 'person') ...[
            TextField(
              controller: _mobile,
              keyboardType: TextInputType.phone,
              decoration: _fieldDeco('手机号', required: true),
            ),
            const SizedBox(height: 12),
            TextField(controller: _origin, decoration: _fieldDeco('产地')),
            const SizedBox(height: 8),
            // 先拍照预览，紧挨下方姓名已填 / 身份证号，便于同屏核对
            _slot('身份证正面', _idFrontUrl, () => _pickSlot(onUrl: (u) => setState(() => _idFrontUrl = u), onOcr: _ocrIdCard), required: true),
            TextField(
              controller: _idCard,
              keyboardType: TextInputType.visiblePassword,
              inputFormatters: [CnIdCardInputFormatter()],
              decoration: _fieldDeco('身份证号', hint: '110101 19900101 1237'),
            ),
            const SizedBox(height: 8),
            _slot('身份证反面', _idBackUrl, () => _pickSlot(onUrl: (u) => setState(() => _idBackUrl = u), onOcr: null), required: true),
            _slot('银行卡正面', _bankFrontUrl, () => _pickSlot(onUrl: (u) => setState(() => _bankFrontUrl = u), onOcr: _ocrBankCard)),
            TextField(
              controller: _bankAccount,
              keyboardType: TextInputType.number,
              inputFormatters: [BankCardInputFormatter()],
              decoration: _fieldDeco('银行卡号（可选）', hint: '6222 0212 3456 7890'),
            ),
            const SizedBox(height: 12),
            TextField(controller: _bankName, decoration: _fieldDeco('开户银行（可选，BIN 自动识别可手改）')),
          ] else ...[
            TextField(
              controller: _legalMobile,
              keyboardType: TextInputType.phone,
              decoration: _fieldDeco('法人手机号', required: true),
            ),
            const SizedBox(height: 8),
            _slot('营业执照副本', _licenseUrl, () => _pickSlot(onUrl: (u) => setState(() => _licenseUrl = u), onOcr: _ocrLicense), required: true),
            TextField(controller: _uscc, decoration: _fieldDeco('统一社会信用代码')),
            const SizedBox(height: 12),
            TextField(controller: _legalPerson, decoration: _fieldDeco('法人姓名')),
            const SizedBox(height: 8),
            _slot('法人身份证正面', _legalIdFrontUrl, () => _pickSlot(onUrl: (u) => setState(() => _legalIdFrontUrl = u), onOcr: _ocrIdCard)),
            TextField(
              controller: _idCard,
              keyboardType: TextInputType.visiblePassword,
              inputFormatters: [CnIdCardInputFormatter()],
              decoration: _fieldDeco('法人身份证号（可选）', hint: '110101 19900101 1237'),
            ),
            const SizedBox(height: 8),
            _slot('法人身份证反面', _legalIdBackUrl, () => _pickSlot(onUrl: (u) => setState(() => _legalIdBackUrl = u), onOcr: null)),
          ],
          if (_msg.isNotEmpty) ...[
            const SizedBox(height: 12),
            Text(_msg, style: TextStyle(color: Theme.of(context).colorScheme.error)),
          ],
          const SizedBox(height: 20),
          FilledButton(
            onPressed: _busy ? null : _submit,
            child: _busy ? const SizedBox(width: 22, height: 22, child: CircularProgressIndicator(strokeWidth: 2)) : const Text('提交建档'),
          ),
        ],
      ),
    );
  }
}
