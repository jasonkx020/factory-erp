import 'package:flutter/material.dart';
import 'package:image_picker/image_picker.dart';
import 'package:provider/provider.dart';

import '../../core/auth_state.dart';

/// 先结后入：现场登记结清（现金 / 微信转账 + 凭证），无真实支付通道。
Future<bool?> showFieldSettleSheet(
  BuildContext context, {
  required int settlementId,
  required double amount,
  String? settlementDocNo,
  String? weighDocNo,
}) {
  return showModalBottomSheet<bool>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    builder: (ctx) => _FieldSettleBody(
      settlementId: settlementId,
      amount: amount,
      settlementDocNo: settlementDocNo,
      weighDocNo: weighDocNo,
    ),
  );
}

class _FieldSettleBody extends StatefulWidget {
  const _FieldSettleBody({
    required this.settlementId,
    required this.amount,
    this.settlementDocNo,
    this.weighDocNo,
  });

  final int settlementId;
  final double amount;
  final String? settlementDocNo;
  final String? weighDocNo;

  @override
  State<_FieldSettleBody> createState() => _FieldSettleBodyState();
}

class _FieldSettleBodyState extends State<_FieldSettleBody> {
  String _channel = 'cash';
  final _transferNo = TextEditingController();
  String? _evidenceUrl;
  bool _busy = false;
  String? _err;

  @override
  void dispose() {
    _transferNo.dispose();
    super.dispose();
  }

  Future<void> _takeEvidence() async {
    final picker = ImagePicker();
    final file = await picker.pickImage(source: ImageSource.camera, imageQuality: 85);
    if (file == null || !mounted) return;
    setState(() {
      _busy = true;
      _err = null;
    });
    final bytes = await file.readAsBytes();
    if (!mounted) return;
    final api = context.read<AuthState>().api;
    final r = await api.postMultipart(
      '/biz/uploads',
      bytes,
      filename: 'field_settle_${widget.settlementId}.jpg',
    );
    if (!mounted) return;
    setState(() => _busy = false);
    if (!r.ok) {
      setState(() => _err = r.msg.isEmpty ? '凭证上传失败' : r.msg);
      return;
    }
    final data = r.data is Map ? Map<String, dynamic>.from(r.data as Map) : <String, dynamic>{};
    final url = (data['url'] ?? data['file_url'] ?? data['path'] ?? '').toString();
    if (url.isEmpty) {
      setState(() => _err = '上传成功但未返回地址');
      return;
    }
    setState(() => _evidenceUrl = url);
  }

  Future<void> _submit() async {
    if (_evidenceUrl == null || _evidenceUrl!.isEmpty) {
      setState(() => _err = '请拍摄结清凭证');
      return;
    }
    setState(() {
      _busy = true;
      _err = null;
    });
    final body = <String, dynamic>{
      'amount': widget.amount,
      'pay_channel': _channel,
      'pay_evidence_url': _evidenceUrl,
      if (_transferNo.text.trim().isNotEmpty) 'transfer_no': _transferNo.text.trim(),
    };
    final r = await context.read<AuthState>().api.post(
          '/purchase/farmer-settlements/${widget.settlementId}/field-pay',
          body,
        );
    if (!mounted) return;
    setState(() => _busy = false);
    if (!r.ok) {
      setState(() => _err = _mapErr(r.msg));
      return;
    }
    Navigator.of(context).pop(true);
  }

  String _mapErr(String code) {
    switch (code.trim()) {
      case 'AMOUNT_MISMATCH':
        return '金额与应付不一致，请到 Admin 核价后再结清';
      case 'ALREADY_PAID':
        return '该结算单已结清';
      case 'PAY_CHANNEL_REQUIRED':
        return '请选择结清渠道';
      case 'EVIDENCE_INCOMPLETE:pay_receipt':
        return '请上传结清凭证';
      case 'SETTLE_MODE_NOT_FIELD_FIRST':
        return '本单不是先结后入，请走 Admin 农户结算';
      case 'ROLE_FORBIDDEN':
        return '当前账号无现场结清权限';
      default:
        return code.isEmpty ? '结清失败' : code;
    }
  }

  @override
  Widget build(BuildContext context) {
    final bottom = MediaQuery.of(context).viewInsets.bottom;
    return Padding(
      padding: EdgeInsets.fromLTRB(16, 12, 16, 16 + bottom),
      child: SingleChildScrollView(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            Row(
              children: [
                const Expanded(
                  child: Text('现场结清', style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600)),
                ),
                IconButton(onPressed: () => Navigator.pop(context, false), icon: const Icon(Icons.close)),
              ],
            ),
            Text(
              [
                if ((widget.weighDocNo ?? '').isNotEmpty) '过磅 ${widget.weighDocNo}',
                if ((widget.settlementDocNo ?? '').isNotEmpty) '结算 ${widget.settlementDocNo}',
              ].join(' · '),
              style: const TextStyle(color: Colors.black54, fontSize: 13),
            ),
            const SizedBox(height: 12),
            Text(
              '应付 ¥${widget.amount.toStringAsFixed(2)}',
              style: const TextStyle(fontSize: 22, fontWeight: FontWeight.bold, color: Colors.teal),
            ),
            const SizedBox(height: 4),
            const Text('登记现金/微信转账凭证，不做真实扣款；结清后方可入厂。', style: TextStyle(fontSize: 12, color: Colors.black54)),
            const SizedBox(height: 16),
            const Text('结清渠道', style: TextStyle(fontWeight: FontWeight.w600)),
            const SizedBox(height: 8),
            Wrap(
              spacing: 8,
              children: [
                ChoiceChip(
                  label: const Text('现金'),
                  selected: _channel == 'cash',
                  onSelected: (_) => setState(() => _channel = 'cash'),
                ),
                ChoiceChip(
                  label: const Text('微信转账'),
                  selected: _channel == 'wechat_transfer',
                  onSelected: (_) => setState(() => _channel = 'wechat_transfer'),
                ),
              ],
            ),
            if (_channel == 'wechat_transfer') ...[
              const SizedBox(height: 12),
              TextField(
                controller: _transferNo,
                decoration: const InputDecoration(
                  labelText: '转账单号（可选）',
                  border: OutlineInputBorder(),
                  isDense: true,
                ),
              ),
            ],
            const SizedBox(height: 16),
            OutlinedButton.icon(
              onPressed: _busy ? null : _takeEvidence,
              icon: const Icon(Icons.photo_camera),
              label: Text(_evidenceUrl == null ? '拍摄结清凭证' : '已拍凭证（可重拍）'),
            ),
            if (_err != null) ...[
              const SizedBox(height: 8),
              Text(_err!, style: TextStyle(color: Theme.of(context).colorScheme.error)),
            ],
            const SizedBox(height: 16),
            FilledButton(
              onPressed: _busy ? null : _submit,
              child: _busy
                  ? const SizedBox(width: 22, height: 22, child: CircularProgressIndicator(strokeWidth: 2, color: Colors.white))
                  : const Text('确认已结清'),
            ),
          ],
        ),
      ),
    );
  }
}
