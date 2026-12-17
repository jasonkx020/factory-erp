import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../core/api_client.dart';
import '../../core/auth_state.dart';
import '../../widgets/form_row.dart';
import '../../widgets/trace_code_field.dart';
import 'gate_inbound_prefs.dart';

Future<void> _showPhotoPreview(BuildContext context, String url) async {
  await showDialog<void>(
    context: context,
    barrierColor: Colors.black87,
    builder: (ctx) => Dialog(
      backgroundColor: Colors.transparent,
      insetPadding: const EdgeInsets.all(12),
      child: Stack(
        children: [
          Center(
            child: InteractiveViewer(
              minScale: 0.8,
              maxScale: 4,
              child: Image.network(
                url,
                fit: BoxFit.contain,
                errorBuilder: (_, __, ___) => const Padding(
                  padding: EdgeInsets.all(24),
                  child: Text('图片加载失败', style: TextStyle(color: Colors.white)),
                ),
              ),
            ),
          ),
          Positioned(
            top: 0,
            right: 0,
            child: IconButton(
              onPressed: () => Navigator.of(ctx).pop(),
              icon: const Icon(Icons.close, color: Colors.white),
            ),
          ),
        ],
      ),
    ),
  );
}

typedef GateSubmitFn = Future<bool> Function({
  required String? nextRole,
  String? nextNodeId,
  int? nextAssigneeUserId,
  String settleMode,
});

/// 过磅入厂三步向导（仅 gate）：来货 → 过磅 → 确认交办。
class GateInboundWizard extends StatefulWidget {
  const GateInboundWizard({
    super.key,
    required this.batchNo,
    required this.unitPrice,
    required this.deductRate,
    required this.freight,
    required this.loadingFee,
    required this.weighFee,
    required this.gross,
    required this.plate,
    required this.recvAddr,
    required this.remark,
    required this.partyName,
    required this.partyMobile,
    required this.origin,
    this.originOptions = const [],
    required this.batchOk,
    this.bindingLocked = false,
    /// 任务已指定供应商：过磅直接绑定，不可清空（可换档另选）
    this.taskSupplierBound = false,
    /// 任务未指定供应商：来货步缺供应商时抖动提醒填写
    this.requireSupplierShake = false,
    required this.photoMaterial,
    required this.photoScale,
    required this.photoCloseup,
    required this.varieties,
    required this.varietyId,
    required this.channel,
    required this.coldStore,
    required this.grade,
    required this.farmerId,
    required this.farmerHits,
    required this.searchingFarmer,
    required this.msg,
    this.msgIsError = false,
    required this.onBatchChanged,
    required this.onValidateBatch,
    required this.onNameChanged,
    required this.onMobileChanged,
    required this.onApplyFarmer,
    required this.onClearFarmer,
    this.onOpenSupplierOnboard,
    required this.onTapManualTrace,
    required this.onGenerateTraceCode,
    required this.onShowGeneratedQr,
    required this.onApplyVariety,
    required this.onChannelChanged,
    required this.onColdStoreChanged,
    required this.onGradeChanged,
    required this.onTakePhoto,
    required this.onRemovePhoto,
    required this.onSubmit,
    required this.onMsg,
  });

  final TextEditingController batchNo;
  final TextEditingController unitPrice;
  final TextEditingController deductRate;
  final TextEditingController freight;
  final TextEditingController loadingFee;
  final TextEditingController weighFee;
  final TextEditingController gross;
  final TextEditingController plate;
  final TextEditingController recvAddr;
  final TextEditingController remark;
  final TextEditingController partyName;
  final TextEditingController partyMobile;
  final TextEditingController origin;
  /// 供应商已关联的产地地址；可下拉选用，也可手输新地址
  final List<String> originOptions;

  final bool batchOk;
  /// 溯源码已过站中：农户/品种锁定为首单关联信息
  final bool bindingLocked;
  final bool taskSupplierBound;
  final bool requireSupplierShake;
  final String? photoMaterial;
  final String? photoScale;
  final String? photoCloseup;
  final List<dynamic> varieties;
  final int? varietyId;
  final String channel;
  final String coldStore;
  final String grade;
  final int? farmerId;
  final List<dynamic> farmerHits;
  final bool searchingFarmer;
  final String msg;
  final bool msgIsError;

  final ValueChanged<String> onBatchChanged;
  final Future<bool> Function() onValidateBatch;
  final ValueChanged<String> onNameChanged;
  final ValueChanged<String> onMobileChanged;
  final Future<void> Function(Map<String, dynamic>) onApplyFarmer;
  final VoidCallback onClearFarmer;
  final VoidCallback? onOpenSupplierOnboard;
  final Future<void> Function() onTapManualTrace;
  final Future<bool> Function() onGenerateTraceCode;
  final Future<void> Function() onShowGeneratedQr;
  final ValueChanged<Map<String, dynamic>> onApplyVariety;
  final ValueChanged<String> onChannelChanged;
  final ValueChanged<String> onColdStoreChanged;
  final ValueChanged<String> onGradeChanged;
  final Future<void> Function(String slot) onTakePhoto;
  final ValueChanged<String> onRemovePhoto;
  final GateSubmitFn onSubmit;
  final ValueChanged<String> onMsg;

  @override
  State<GateInboundWizard> createState() => _GateInboundWizardState();
}

class _GateInboundWizardState extends State<GateInboundWizard> with SingleTickerProviderStateMixin {
  final _pages = PageController();
  /// 本单先结清再入厂（默认关）
  bool _fieldFirst = false;
  int _step = 0;
  bool _busy = false;
  bool _prefsLoaded = false;

  List<dynamic> _options = [];
  String? _nextRole;
  String? _nextNodeId;
  int? _nextAssignee;
  bool _loadingOptions = false;

  late final AnimationController _shakeCtrl;
  late final Animation<double> _shakeAnim;

  static const _titles = ['来货', '过磅', '确认交办'];

  @override
  void initState() {
    super.initState();
    _shakeCtrl = AnimationController(vsync: this, duration: const Duration(milliseconds: 450));
    _shakeAnim = TweenSequence<double>([
      TweenSequenceItem(tween: Tween(begin: 0, end: -10), weight: 1),
      TweenSequenceItem(tween: Tween(begin: -10, end: 10), weight: 2),
      TweenSequenceItem(tween: Tween(begin: 10, end: -8), weight: 2),
      TweenSequenceItem(tween: Tween(begin: -8, end: 8), weight: 2),
      TweenSequenceItem(tween: Tween(begin: 8, end: -4), weight: 1),
      TweenSequenceItem(tween: Tween(begin: -4, end: 0), weight: 1),
    ]).animate(CurvedAnimation(parent: _shakeCtrl, curve: Curves.easeOut));
    _loadPrefs();
  }

  @override
  void dispose() {
    _shakeCtrl.dispose();
    _pages.dispose();
    super.dispose();
  }

  Future<void> _shakeSupplierFields() async {
    _shakeCtrl.reset();
    await _shakeCtrl.forward();
  }

  Future<void> _loadPrefs() async {
    final m = await GateInboundPrefs.load();
    if (!mounted) return;
    void apply(TextEditingController c, String key, String fallback) {
      final v = m[key]?.trim() ?? '';
      if (v.isNotEmpty) {
        c.text = v;
      } else if (c.text.isEmpty) {
        c.text = fallback;
      }
    }

    apply(widget.unitPrice, 'unit_price', '1.2');
    apply(widget.deductRate, 'deduct_rate', '0');
    apply(widget.freight, 'freight_fee', '0');
    apply(widget.loadingFee, 'loading_fee', '0');
    apply(widget.weighFee, 'weigh_fee', '0');
    final lastRole = m['next_role']?.trim() ?? '';
    setState(() {
      _prefsLoaded = true;
      if (lastRole.isNotEmpty) _nextRole = lastRole;
    });
  }

  int _myUserId() {
    final auth = context.read<AuthState>();
    if (auth.userId <= 0) auth.syncUserIdFromToken();
    return auth.userId;
  }

  Future<void> _loadNextOptions() async {
    if (_loadingOptions) return;
    setState(() => _loadingOptions = true);
    final r = await context.read<AuthState>().api.get(
          '/purchase/weigh-flow/next-options?receive_kind=gate&from_action=submit',
        );
    if (!mounted) return;
    final myId = _myUserId();
    final data = r.data is Map ? Map<String, dynamic>.from(r.data as Map) : <String, dynamic>{};
    final opts = r.ok ? ApiClient.listOf(data['options']) : <dynamic>[];
    setState(() {
      _loadingOptions = false;
      _options = opts;
      if (_nextRole == null || _nextRole!.isEmpty) {
        if (opts.isNotEmpty) {
          final first = Map<String, dynamic>.from(opts.first as Map);
          _nextRole = first['role_code']?.toString();
          _nextNodeId = first['node_id']?.toString();
          _nextAssignee = _firstAssigneeExcluding(first['users'], myId);
        }
      } else {
        _syncAssigneeForRole(_nextRole!);
      }
      if (!r.ok) widget.onMsg('下一部门加载失败：${r.msg}');
    });
  }

  int? _firstAssigneeExcluding(dynamic usersRaw, int myId) {
    final users = (usersRaw as List?) ?? [];
    for (final u in users) {
      final uid = ((u as Map)['user_id'] as num?)?.toInt() ?? 0;
      if (uid <= 0) continue;
      if (myId > 0 && uid == myId) continue;
      return uid;
    }
    return null;
  }

  void _syncAssigneeForRole(String role) {
    final myId = _myUserId();
    Map<String, dynamic>? hit;
    for (final e in _options) {
      final m = Map<String, dynamic>.from(e as Map);
      if (m['role_code']?.toString() == role) {
        hit = m;
        break;
      }
    }
    if (hit == null) return;
    _nextNodeId = hit['node_id']?.toString();
    final users = (hit['users'] as List?) ?? [];
    final stillValid = users.any((u) {
      final uid = ((u as Map)['user_id'] as num?)?.toInt() ?? 0;
      if (uid <= 0 || uid != _nextAssignee) return false;
      if (myId > 0 && uid == myId) return false;
      return true;
    });
    if (!stillValid) {
      _nextAssignee = _firstAssigneeExcluding(users, myId);
    }
  }

  List<Map<String, dynamic>> get _usersForRole {
    final myId = _myUserId();
    for (final e in _options) {
      final m = Map<String, dynamic>.from(e as Map);
      if (m['role_code']?.toString() == _nextRole) {
        return ((m['users'] as List?) ?? [])
            .map((u) => Map<String, dynamic>.from(u as Map))
            .where((u) {
              final uid = (u['user_id'] as num?)?.toInt() ?? 0;
              if (uid <= 0) return false;
              if (myId > 0 && uid == myId) return false;
              return true;
            })
            .toList();
      }
    }
    return [];
  }

  bool _supplierFilled() {
    if ((widget.farmerId ?? 0) > 0) return true;
    if (widget.partyName.text.trim().isNotEmpty) return true;
    if (widget.batchOk) return true;
    return false;
  }

  String? _validateStep(int step) {
    switch (step) {
      case 0:
        if (!_supplierFilled()) {
          if (widget.requireSupplierShake) {
            return '任务未指定供应商，请填写或选用供应商';
          }
          return '请填写供应商姓名';
        }
        if (widget.varieties.isEmpty) return '暂无过磅品种，请联系管理员在 Admin「过磅品种」中配置';
        if (widget.varietyId == null) return '请选择品种';
        return null;
      case 1:
        if ((widget.photoMaterial ?? '').isEmpty) return '请拍摄材料过磅照片';
        if ((widget.photoScale ?? '').isEmpty) return '请拍摄磅显特写';
        if ((widget.photoCloseup ?? '').isEmpty) return '请拍摄近距离照片';
        if ((double.tryParse(widget.gross.text) ?? 0) <= 0) return '请填写入场重量（kg）';
        return null;
      case 2:
        if (_nextRole == null || _nextRole!.isEmpty) return '请选择下一处理部门';
        final myId = _myUserId();
        if (_nextAssignee != null && myId > 0 && _nextAssignee == myId) {
          dynamic usersRaw;
          for (final e in _options) {
            final m = Map<String, dynamic>.from(e as Map);
            if (m['role_code']?.toString() == _nextRole) {
              usersRaw = m['users'];
              break;
            }
          }
          _nextAssignee = _firstAssigneeExcluding(usersRaw, myId);
          if (_nextAssignee == null || _nextAssignee == myId) {
            return '不能指派自己为下一处理人，请选择其他仓管';
          }
        }
        if (_nextAssignee == null || _nextAssignee! <= 0) {
          if (_options.isEmpty) {
            return '未配置下一处理人：请联系管理员配置「过磅流程编排」与仓管账号';
          }
          if (_usersForRole.isEmpty) {
            return '该部门没有其他可指派人员（不能指派自己），请联系管理员配置仓管账号';
          }
          return '请选择处理人';
        }
        return null;
    }
    return null;
  }

  Future<void> _goNext() async {
    FormRow.dismissKeyboard();
    if (_step == 0) {
      final code = widget.batchNo.text.trim().toUpperCase();
      if (code.isNotEmpty && !widget.batchOk) {
        final ok = await widget.onValidateBatch();
        if (!ok) return;
        await Future<void>.delayed(const Duration(milliseconds: 0));
      }
    }
    final err = _validateStep(_step);
    if (err != null) {
      if (_step == 0 && !_supplierFilled()) {
        await _shakeSupplierFields();
      }
      widget.onMsg(err);
      return;
    }
    if (_step == 0) {
      if (widget.batchNo.text.trim().isEmpty) {
        final generate = await showDialog<bool>(
          context: context,
          builder: (ctx) => AlertDialog(
            title: const Text('生成溯源码'),
            content: const Text('未填溯源码，是否新生成？'),
            actions: [
              TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('否')),
              FilledButton(onPressed: () => Navigator.pop(ctx, true), child: const Text('是')),
            ],
          ),
        );
        if (generate != true) return;
        final ok = await widget.onGenerateTraceCode();
        if (!ok) return;
        await widget.onShowGeneratedQr();
      } else if (!widget.batchOk) {
        final ok = await widget.onValidateBatch();
        if (!ok) return;
      }
    }
    if (_step < 2) {
      if (_step + 1 == 2) await _loadNextOptions();
      setState(() => _step++);
      await _pages.animateToPage(_step, duration: const Duration(milliseconds: 250), curve: Curves.easeOut);
      return;
    }
    setState(() => _busy = true);
    final ok = await widget.onSubmit(
      nextRole: _nextRole,
      nextNodeId: (_nextNodeId != null && _nextNodeId!.isNotEmpty) ? _nextNodeId : null,
      nextAssigneeUserId: _nextAssignee,
      settleMode: _fieldFirst ? 'field_first' : 'after_inbound',
    );
    if (!mounted) return;
    setState(() => _busy = false);
    if (ok) {
      await GateInboundPrefs.save(
        unitPrice: widget.unitPrice.text,
        deductRate: widget.deductRate.text,
        freight: widget.freight.text,
        loadingFee: widget.loadingFee.text,
        weighFee: widget.weighFee.text,
        nextRole: _nextRole,
      );
      setState(() => _step = 0);
      _pages.jumpToPage(0);
    }
  }

  Future<void> _goPrev() async {
    if (_step <= 0) return;
    FormRow.dismissKeyboard();
    setState(() => _step--);
    await _pages.animateToPage(_step, duration: const Duration(milliseconds: 250), curve: Curves.easeOut);
  }

  Future<void> _jumpToStep(int step) async {
    if (step < 0 || step > 2 || step == _step) return;
    if (step == 2) await _loadNextOptions();
    setState(() => _step = step);
    await _pages.animateToPage(_step, duration: const Duration(milliseconds: 250), curve: Curves.easeOut);
  }

  String _varietyLabel() {
    for (final e in widget.varieties) {
      final m = Map<String, dynamic>.from(e as Map);
      if ((m['id'] as num?)?.toInt() == widget.varietyId) {
        return m['name']?.toString() ?? m['code']?.toString() ?? '-';
      }
    }
    return '-';
  }

  String _coldLabel(String v) {
    switch (v) {
      case 'semi':
        return '半成品库';
      case 'fg':
        return '成品库';
      case 'fresh':
        return '原料库';
      default:
        return '原料库';
    }
  }

  String _feeSummary() {
    return '单价 ${widget.unitPrice.text} · 扣损 ${widget.deductRate.text}% · '
        '运/装/磅 ${widget.freight.text}/${widget.loadingFee.text}/${widget.weighFee.text}';
  }

  double _previewNet() {
    final gross = double.tryParse(widget.gross.text) ?? 0;
    var rate = double.tryParse(widget.deductRate.text) ?? 0;
    if (rate > 1) rate = rate / 100;
    final net = gross - gross * rate;
    return net < 0 ? 0 : net;
  }

  @override
  Widget build(BuildContext context) {
    if (!_prefsLoaded) {
      return const Center(child: CircularProgressIndicator());
    }
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('步骤 ${_step + 1}/3 · ${_titles[_step]}', style: const TextStyle(fontWeight: FontWeight.w600)),
              const SizedBox(height: 8),
              Row(
                children: List.generate(3, (i) {
                  final active = i <= _step;
                  return Expanded(
                    child: Container(
                      height: 4,
                      margin: EdgeInsets.only(right: i < 2 ? 4 : 0),
                      decoration: BoxDecoration(
                        color: active ? Theme.of(context).colorScheme.primary : Colors.black12,
                        borderRadius: BorderRadius.circular(2),
                      ),
                    ),
                  );
                }),
              ),
            ],
          ),
        ),
        Expanded(
          child: PageView(
            controller: _pages,
            physics: const NeverScrollableScrollPhysics(),
            children: [
              _stepFarmer(),
              _stepWeighPhotos(),
              _stepNextDept(),
            ],
          ),
        ),
        if (widget.msg.isNotEmpty)
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16),
            child: Align(
              alignment: Alignment.centerLeft,
              child: Text(
                widget.msg,
                style: TextStyle(
                  color: widget.msgIsError ? Theme.of(context).colorScheme.error : Colors.black54,
                  fontSize: 13,
                  fontWeight: widget.msgIsError ? FontWeight.w600 : FontWeight.normal,
                ),
              ),
            ),
          ),
        SafeArea(
          child: Padding(
            padding: const EdgeInsets.fromLTRB(16, 8, 16, 12),
            child: Row(
              children: [
                if (_step > 0)
                  OutlinedButton(onPressed: _busy ? null : _goPrev, child: const Text('上一步')),
                if (_step > 0) const SizedBox(width: 12),
                Expanded(
                  child: FilledButton(
                    onPressed: _busy ? null : _goNext,
                    child: Text(_busy ? '提交中…' : (_step < 2 ? '下一步' : '确认入厂')),
                  ),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }

  Widget _textRow(
    String label,
    TextEditingController c, {
    String? hint,
    TextInputType? keyboardType,
    bool requiredMark = false,
  }) {
    return FormRow.text(
      label: label,
      controller: c,
      hint: hint,
      keyboardType: keyboardType,
      requiredMark: requiredMark,
    );
  }

  Widget _stepFarmer() {
    return ListView(
      keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
      padding: const EdgeInsets.fromLTRB(12, 8, 12, 16),
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(4, 0, 4, 6),
          child: Text(
            widget.requireSupplierShake
                ? '本任务未指定供应商，请先搜选或填写后再过磅。有码先扫，没有下一步可生成。'
                : (widget.taskSupplierBound
                    ? '已带入任务指定供应商；有码先扫，没有下一步可生成。'
                    : '搜姓名/手机选用农户；无档案可填姓名继续。有码先扫，没有下一步可生成。'),
            style: TextStyle(
              fontSize: 13,
              color: widget.requireSupplierShake ? Colors.deepOrange.shade800 : Colors.black54,
              fontWeight: widget.requireSupplierShake ? FontWeight.w600 : FontWeight.normal,
            ),
          ),
        ),
        AnimatedBuilder(
          animation: _shakeAnim,
          builder: (context, child) => Transform.translate(
            offset: Offset(_shakeAnim.value, 0),
            child: child,
          ),
          child: Column(children: _farmerFields()),
        ),
        TraceCodeField(
          controller: widget.batchNo,
          label: '溯源码',
          hint: '扫码或手输；可空，下一步可生成',
          validated: widget.batchOk,
          scannerTitle: '扫描溯源码',
          compact: true,
          requiredMark: false,
          onChanged: widget.onBatchChanged,
          onEditingComplete: () {
            widget.onValidateBatch();
          },
          onTapManual: () {
            widget.onTapManualTrace();
          },
          onScanned: (_) async {
            widget.onBatchChanged(widget.batchNo.text);
            await widget.onValidateBatch();
          },
        ),
        if (widget.bindingLocked)
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: Text(
              '已选过站中码：农户与品种锁定，本单可追加重量',
              style: TextStyle(fontSize: 12, color: Colors.blue.shade800),
            ),
          ),
        if (widget.varieties.isEmpty)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 8),
            child: Text('暂无过磅品种，请联系管理员在 Admin「过磅品种」中配置', style: TextStyle(color: Colors.orange)),
          )
        else
          FormRow(
            label: '品种',
            requiredMark: true,
            child: DropdownButtonHideUnderline(
              child: DropdownButton<int>(
                isExpanded: true,
                value: widget.varietyId,
                alignment: AlignmentDirectional.centerEnd,
                hint: const Text('请选择', textAlign: TextAlign.right),
                items: widget.varieties.map((e) {
                  final m = Map<String, dynamic>.from(e as Map);
                  return DropdownMenuItem(
                    value: (m['id'] as num?)?.toInt(),
                    alignment: AlignmentDirectional.centerEnd,
                    child: Text('${m['name'] ?? m['code']}', textAlign: TextAlign.right),
                  );
                }).toList(),
                onChanged: widget.bindingLocked
                    ? null
                    : (v) {
                        if (v == null) return;
                        final hit = widget.varieties
                            .cast<dynamic>()
                            .map((e) => Map<String, dynamic>.from(e as Map))
                            .where((m) => (m['id'] as num?)?.toInt() == v);
                        if (hit.isNotEmpty) widget.onApplyVariety(hit.first);
                      },
              ),
            ),
          ),
      ],
    );
  }

  List<Widget> _farmerFields() {
    if (widget.bindingLocked || (widget.taskSupplierBound && (widget.farmerId ?? 0) > 0)) {
      return [
        FormRow(
          label: widget.taskSupplierBound ? '任务供应商' : '已锁定供应商',
          child: Align(
            alignment: Alignment.centerRight,
            child: InputChip(
              avatar: Icon(widget.taskSupplierBound ? Icons.task_alt : Icons.lock_outline, size: 16),
              label: Text(
                '${widget.farmerId != null ? '#${widget.farmerId} ' : ''}${widget.partyName.text}'.trim(),
              ),
            ),
          ),
        ),
        _previewRow('电话', widget.partyMobile.text.trim().isEmpty ? '-' : widget.partyMobile.text.trim()),
        _previewRow('产地', widget.origin.text.trim().isEmpty ? '-' : widget.origin.text.trim()),
        if (widget.taskSupplierBound && !widget.bindingLocked)
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton(
              onPressed: widget.onClearFarmer,
              child: const Text('更换供应商'),
            ),
          ),
      ];
    }
    final typed = widget.partyName.text.trim().isNotEmpty || widget.partyMobile.text.trim().isNotEmpty;
    return [
      FormRow.text(
        label: '姓名',
        controller: widget.partyName,
        hint: widget.requireSupplierShake ? '必填：搜选或手填' : '输入后自动搜索',
        requiredMark: true,
        onChanged: widget.onNameChanged,
      ),
      FormRow.text(
        label: '手机号',
        controller: widget.partyMobile,
        hint: '选填，输入后自动搜索',
        keyboardType: TextInputType.phone,
        onChanged: widget.onMobileChanged,
      ),
      if (widget.searchingFarmer)
        const Padding(
          padding: EdgeInsets.symmetric(vertical: 8),
          child: Center(child: SizedBox(width: 18, height: 18, child: CircularProgressIndicator(strokeWidth: 2))),
        ),
      if (widget.farmerHits.isNotEmpty)
        Card(
          margin: const EdgeInsets.only(top: 6, bottom: 6),
          child: Column(
            children: [
              for (final e in widget.farmerHits.take(8))
                ListTile(
                  dense: true,
                  title: Text('${(e as Map)['name'] ?? ''}'),
                  subtitle: Text('${e['mobile'] ?? ''} · ${e['origin'] ?? ''}'),
                  trailing: const Icon(Icons.check_circle_outline),
                  onTap: () => widget.onApplyFarmer(Map<String, dynamic>.from(e)),
                ),
            ],
          ),
        ),
      if (typed && !widget.searchingFarmer && widget.farmerHits.isEmpty && widget.farmerId == null) ...[
        const Padding(
          padding: EdgeInsets.symmetric(vertical: 6),
          child: Text('未找到档案：可用此姓名继续，确认入厂时简易建档', style: TextStyle(color: Colors.black45, fontSize: 13)),
        ),
        Align(
          alignment: Alignment.centerLeft,
          child: FilledButton.tonal(
            onPressed: () {
              FormRow.dismissKeyboard();
            },
            child: const Text('用此姓名继续'),
          ),
        ),
        if (widget.onOpenSupplierOnboard != null)
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton(
              onPressed: widget.onOpenSupplierOnboard,
              child: const Text('去供应商录入（完整 KYC）'),
            ),
          ),
      ],
      if (widget.farmerId != null)
        FormRow(
          label: '已选用',
          child: Align(
            alignment: Alignment.centerRight,
            child: InputChip(
              avatar: const Icon(Icons.link, size: 16),
              label: Text('#${widget.farmerId} ${widget.partyName.text}'),
              onDeleted: widget.onClearFarmer,
            ),
          ),
        ),
      _originField(),
    ];
  }

  Widget _originField() {
    final opts = widget.originOptions
        .map((e) => e.trim())
        .where((e) => e.isNotEmpty)
        .toSet()
        .toList();
    return FormRow(
      label: '产地',
      child: Row(
        children: [
          Expanded(
            child: TextField(
              controller: widget.origin,
              textAlign: TextAlign.right,
              decoration: InputDecoration(
                isDense: true,
                border: InputBorder.none,
                hintText: opts.isEmpty ? '选填，手输将自动记住' : '下拉选用或手输',
                hintStyle: const TextStyle(color: Colors.black38, fontSize: 13),
              ),
            ),
          ),
          if (opts.isNotEmpty)
            PopupMenuButton<String>(
              tooltip: '选用已关联产地',
              padding: EdgeInsets.zero,
              icon: Icon(Icons.arrow_drop_down, color: Colors.grey.shade700),
              onSelected: (v) {
                widget.origin.text = v;
                widget.origin.selection = TextSelection.collapsed(offset: v.length);
              },
              itemBuilder: (ctx) => [
                for (final a in opts)
                  PopupMenuItem<String>(
                    value: a,
                    child: Text(a, textAlign: TextAlign.right),
                  ),
              ],
            ),
        ],
      ),
    );
  }

  Widget _stepWeighPhotos() {
    return ListView(
      keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
      padding: const EdgeInsets.fromLTRB(12, 8, 12, 16),
      children: [
        _textRow(
          '入场重量（kg）',
          widget.gross,
          hint: '对照磅显填写',
          requiredMark: true,
          keyboardType: const TextInputType.numberWithOptions(decimal: true),
        ),
        const SizedBox(height: 8),
        const Text('必拍三张（全景 / 磅显 / 近景）', style: TextStyle(fontSize: 12, color: Colors.black54)),
        const SizedBox(height: 8),
        Row(
          children: [
            Expanded(
              child: _photoSlotCompact(
                slot: 'material',
                title: '全景',
                url: widget.photoMaterial,
              ),
            ),
            const SizedBox(width: 8),
            Expanded(
              child: _photoSlotCompact(
                slot: 'scale_display',
                title: '磅显',
                url: widget.photoScale,
              ),
            ),
            const SizedBox(width: 8),
            Expanded(
              child: _photoSlotCompact(
                slot: 'closeup',
                title: '近景',
                url: widget.photoCloseup,
              ),
            ),
          ],
        ),
        const SizedBox(height: 12),
        ExpansionTile(
          tilePadding: EdgeInsets.zero,
          title: const Text('结算费用（可改）', style: TextStyle(fontSize: 14, fontWeight: FontWeight.w600)),
          subtitle: Text(_feeSummary(), style: const TextStyle(fontSize: 12, color: Colors.black54)),
          children: [
            _textRow('单价（元）', widget.unitPrice, hint: '0', keyboardType: const TextInputType.numberWithOptions(decimal: true)),
            _textRow('扣损率（%）', widget.deductRate, hint: '0', keyboardType: const TextInputType.numberWithOptions(decimal: true)),
            _textRow('运费（元）', widget.freight, hint: '0', keyboardType: const TextInputType.numberWithOptions(decimal: true)),
            _textRow('装卸费（元）', widget.loadingFee, hint: '0', keyboardType: const TextInputType.numberWithOptions(decimal: true)),
            _textRow('过磅费（元）', widget.weighFee, hint: '0', keyboardType: const TextInputType.numberWithOptions(decimal: true)),
          ],
        ),
        ExpansionTile(
          tilePadding: EdgeInsets.zero,
          title: const Text('车辆与其它', style: TextStyle(fontSize: 14, fontWeight: FontWeight.w600)),
          children: [
            FormRow(
              label: '过磅方式',
              child: Align(
                alignment: Alignment.centerRight,
                child: SegmentedButton<String>(
                  style: const ButtonStyle(visualDensity: VisualDensity.compact, tapTargetSize: MaterialTapTargetSize.shrinkWrap),
                  segments: const [
                    ButtonSegment(value: 'internal', label: Text('厂内秤')),
                    ButtonSegment(value: 'external', label: Text('外磅单')),
                  ],
                  selected: {widget.channel},
                  onSelectionChanged: (s) => widget.onChannelChanged(s.first),
                ),
              ),
            ),
            _textRow('车牌号', widget.plate, hint: '选填'),
            _textRow('收货地址', widget.recvAddr, hint: '选填'),
            FormRow(
              label: '目标库',
              child: DropdownButtonHideUnderline(
                child: DropdownButton<String>(
                  isExpanded: true,
                  value: widget.coldStore,
                  alignment: AlignmentDirectional.centerEnd,
                  items: const [
                    DropdownMenuItem(value: 'fresh', alignment: AlignmentDirectional.centerEnd, child: Text('原料库', textAlign: TextAlign.right)),
                    DropdownMenuItem(value: 'semi', alignment: AlignmentDirectional.centerEnd, child: Text('半成品库', textAlign: TextAlign.right)),
                  ],
                  onChanged: (v) => widget.onColdStoreChanged(v ?? 'fresh'),
                ),
              ),
            ),
            FormRow(
              label: '等级',
              child: DropdownButtonHideUnderline(
                child: DropdownButton<String>(
                  isExpanded: true,
                  value: widget.grade,
                  alignment: AlignmentDirectional.centerEnd,
                  items: const [
                    DropdownMenuItem(value: 'A', alignment: AlignmentDirectional.centerEnd, child: Text('A', textAlign: TextAlign.right)),
                    DropdownMenuItem(value: 'B', alignment: AlignmentDirectional.centerEnd, child: Text('B', textAlign: TextAlign.right)),
                    DropdownMenuItem(value: 'C', alignment: AlignmentDirectional.centerEnd, child: Text('C', textAlign: TextAlign.right)),
                  ],
                  onChanged: (v) => widget.onGradeChanged(v ?? 'A'),
                ),
              ),
            ),
            _textRow('备注', widget.remark, hint: '选填'),
          ],
        ),
      ],
    );
  }

  Widget _photoSlotCompact({
    required String slot,
    required String title,
    required String? url,
  }) {
    final api = context.read<AuthState>().api;
    final resolved = (url ?? '').isEmpty ? '' : api.resolveMediaUrl(url!);
    final taken = resolved.isNotEmpty;
    return Material(
      color: taken ? const Color(0xFFF3FAF6) : const Color(0xFFFAFBFC),
      borderRadius: BorderRadius.circular(10),
      child: InkWell(
        borderRadius: BorderRadius.circular(10),
        onTap: () => widget.onTakePhoto(slot),
        onLongPress: taken ? () => _showPhotoPreview(context, resolved) : null,
        child: Container(
          height: 110,
          decoration: BoxDecoration(
            border: Border.all(color: taken ? const Color(0xFFB7D8C8) : const Color(0xFFE2E8F0)),
            borderRadius: BorderRadius.circular(10),
          ),
          child: Column(
            children: [
              Expanded(
                child: taken
                    ? ClipRRect(
                        borderRadius: const BorderRadius.vertical(top: Radius.circular(9)),
                        child: Image.network(
                          resolved,
                          width: double.infinity,
                          fit: BoxFit.cover,
                          errorBuilder: (_, __, ___) => const Center(child: Icon(Icons.broken_image_outlined)),
                        ),
                      )
                    : const Center(child: Icon(Icons.add_a_photo_outlined, color: Colors.black38)),
              ),
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 6),
                child: Text(
                  taken ? '$title · 重拍' : '$title *',
                  style: TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                    color: taken ? Colors.teal.shade800 : Colors.black87,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _previewSection(String title, int editStep, List<Widget> rows) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(child: Text(title, style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 13))),
            TextButton(
              onPressed: () => _jumpToStep(editStep),
              child: const Text('修改'),
            ),
          ],
        ),
        ...rows,
        const Divider(height: 20),
      ],
    );
  }

  Widget _previewRow(String label, String value) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 108,
            child: Text(label, style: TextStyle(fontSize: 13, color: Colors.black.withValues(alpha: 0.6))),
          ),
          Expanded(child: Text(value, textAlign: TextAlign.right, style: const TextStyle(fontSize: 14))),
        ],
      ),
    );
  }

  Widget _stepNextDept() {
    if (_loadingOptions) {
      return const Center(child: CircularProgressIndicator());
    }
    final users = _usersForRole;
    final net = _previewNet();
    final gross = double.tryParse(widget.gross.text) ?? 0;
    final rate = double.tryParse(widget.deductRate.text) ?? 0;
    final unit = double.tryParse(widget.unitPrice.text) ?? 0;
    final freight = double.tryParse(widget.freight.text) ?? 0;
    final loading = double.tryParse(widget.loadingFee.text) ?? 0;
    final weigh = double.tryParse(widget.weighFee.text) ?? 0;
    final settle = net * unit + freight + loading + weigh;
    return ListView(
      keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
      padding: const EdgeInsets.fromLTRB(12, 8, 12, 16),
      children: [
        const Text('请核对后选择下一处理人；有误点「修改」', style: TextStyle(fontSize: 12, color: Colors.black54)),
        const SizedBox(height: 8),
        _previewSection('来货', 0, [
          _previewRow('供应商', widget.farmerId == null
              ? (widget.partyName.text.trim().isEmpty ? '确认入厂时建档' : '${widget.partyName.text.trim()}（简易建档）')
              : '#${widget.farmerId} ${widget.partyName.text.trim()}'),
          _previewRow('品种', _varietyLabel()),
          _previewRow('溯源码', widget.batchNo.text.trim().toUpperCase()),
        ]),
        _previewSection('重量与费用', 1, [
          _previewRow('入场重量(kg)', gross.toString()),
          _previewRow('预估净重(kg)', net.toStringAsFixed(2)),
          _previewRow('单价 / 扣损', '$unit / ${widget.deductRate.text}%'),
          _previewRow('运/装/磅费', '$freight / $loading / $weigh'),
          _previewRow('预估结算', settle.toStringAsFixed(2)),
          _previewRow(
            '三张照片',
            (widget.photoMaterial ?? '').isNotEmpty &&
                    (widget.photoScale ?? '').isNotEmpty &&
                    (widget.photoCloseup ?? '').isNotEmpty
                ? '已齐'
                : '未齐',
          ),
          _previewRow('目标库', _coldLabel(widget.coldStore)),
          if (widget.plate.text.trim().isNotEmpty) _previewRow('车牌', widget.plate.text.trim()),
          if (widget.remark.text.trim().isNotEmpty) _previewRow('备注', widget.remark.text.trim()),
        ]),
        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('本单先结清再入厂'),
          subtitle: const Text('仅登记现金/微信凭证，不代替财务支付；仓管未结清不可入厂确认'),
          value: _fieldFirst,
          onChanged: (v) => setState(() => _fieldFirst = v),
        ),
        Text.rich(
          TextSpan(
            style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 13, color: Colors.black87),
            children: const [
              TextSpan(text: '下一处理部门'),
              TextSpan(text: ' *', style: TextStyle(color: Colors.redAccent)),
            ],
          ),
        ),
        const SizedBox(height: 8),
        if (_options.isEmpty)
          const Text('暂无部门选项，请检查流程图或角色用户', style: TextStyle(color: Colors.orange))
        else
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              for (final e in _options)
                Builder(builder: (_) {
                  final m = Map<String, dynamic>.from(e as Map);
                  final code = m['role_code']?.toString() ?? '';
                  final name = m['role_name']?.toString() ?? code;
                  final selected = _nextRole == code;
                  return ChoiceChip(
                    label: Text(name),
                    selected: selected,
                    onSelected: (_) => setState(() {
                      _nextRole = code;
                      _syncAssigneeForRole(code);
                    }),
                  );
                }),
            ],
          ),
        const SizedBox(height: 12),
        Text.rich(
          TextSpan(
            style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 13, color: Colors.black87),
            children: const [
              TextSpan(text: '处理人'),
              TextSpan(text: ' *', style: TextStyle(color: Colors.redAccent)),
            ],
          ),
        ),
        const SizedBox(height: 8),
        if (users.isEmpty)
          const Text('该部门暂无其他可指派用户（不能指派自己）', style: TextStyle(color: Colors.orange))
        else
          ...users.map((u) {
            final uid = (u['user_id'] as num?)?.toInt();
            final selected = uid != null && uid == _nextAssignee;
            return ListTile(
              dense: true,
              contentPadding: EdgeInsets.zero,
              leading: Icon(selected ? Icons.radio_button_checked : Icons.radio_button_off),
              title: Text('${u['name'] ?? u['login_name'] ?? uid}'),
              subtitle: Text('${u['login_name'] ?? ''}'),
              selected: selected,
              onTap: uid == null
                  ? null
                  : () {
                      final myId = _myUserId();
                      if (myId > 0 && uid == myId) {
                        widget.onMsg('不能指派自己为下一处理人');
                        return;
                      }
                      setState(() => _nextAssignee = uid);
                    },
            );
          }),
        const SizedBox(height: 8),
        Text(
          '确认后本张过磅单独立绑定并推仓管（结算按单）；同码追加须同农户同产品。扣损率按 $rate${rate > 1 ? '%' : ''} 估算净重。',
          style: const TextStyle(fontSize: 12, color: Colors.black54),
        ),
      ],
    );
  }
}
