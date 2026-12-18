import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import '../../core/api_client.dart';
import '../../core/auth_state.dart';
import '../../core/employee_modules.dart';
import '../../widgets/form_sticky_actions.dart';
import '../../widgets/form_section_header.dart';
import '../../widgets/form_row.dart';
import '../../widgets/hub_entry_tile.dart';
import '../../core/notify_service.dart';
import 'process_return_page.dart';
import '../station/process_issue_history_page.dart';

/// 班组子页分区（hub 首页用 push 打开对应页，返回即销毁）。
enum WorkshopHubSection { home, overview, tasks, dispatch, flex, qcScrap, process, stock, processReturn }

/// 车间主任工作台：报工 + 任务派工 + 灵活派发 + 质检/返修/废料
class WorkshopPage extends StatefulWidget {
  const WorkshopPage({
    super.key,
    this.asTab = false,
    this.initialSection = WorkshopHubSection.home,
  });

  /// 作为产线壳 Tab 时仅展示入口首页。
  final bool asTab;

  /// 非 home 时作为独立子页（带 AppBar 返回），用于 Navigator.push。
  final WorkshopHubSection initialSection;

  @override
  State<WorkshopPage> createState() => _WorkshopPageState();
}

class _WorkshopPageState extends State<WorkshopPage> {
  final _flexQty = TextEditingController(text: '100');
  final _flexWorker = TextEditingController(text: '2');
  final _qcQty = TextEditingController(text: '10');
  final _scrapQty = TextEditingController(text: '5');
  final _reworkQty = TextEditingController(text: '5');
  int? _taskId;
  int? _processId;
  List<dynamic> _tasks = [];
  List<dynamic> _dispatches = [];
  List<dynamic> _flex = [];
  List<dynamic> _balances = [];
  List<dynamic> _processes = [];
  List<dynamic> _flows = [];
  List<dynamic> _qcs = [];
  List<dynamic> _scraps = [];
  List<dynamic> _reworks = [];
  List<dynamic> _drawings = [];
  Map<String, dynamic>? _overview;

  bool get _isSubPage => widget.initialSection != WorkshopHubSection.home;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      if (!mounted) return;
      context.read<NotifyService>().addListener(_onNotify);
      await _boot();
    });
  }

  @override
  void dispose() {
    try {
      context.read<NotifyService>().removeListener(_onNotify);
    } catch (_) {}
    for (final c in [_flexQty, _flexWorker, _qcQty, _scrapQty, _reworkQty]) {
      c.dispose();
    }
    super.dispose();
  }

  void _onNotify() {
    if (!mounted) return;
    _refresh();
  }

  Future<void> _boot() async {
    final auth = context.read<AuthState>();
    if (!canAccessEmployeeModule(EmployeeModule.workshop, auth.permissions, auth.roles)) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('无车间模块权限')));
        if (Navigator.of(context).canPop()) Navigator.of(context).pop();
      }
      return;
    }
    await context.read<NotifyService>().start();
    await _refresh();
  }

  Future<void> _refresh() async {
    final api = context.read<AuthState>().api;
    final results = await Future.wait([
      api.get('/production/tasks'),
      api.get('/production/dispatches'),
      api.get('/inventory/balances'),
      api.get('/production/processes'),
      api.get('/production/flow-events'),
      api.get('/production/flex-dispatches'),
      api.get('/production/qc-orders'),
      api.get('/production/scraps'),
      api.get('/production/reworks'),
      api.get('/production/workshop-workbench/overview'),
      api.get('/production/drawing-links'),
    ]);
    if (!mounted) return;
    setState(() {
      _tasks = ApiClient.listOf(results[0].data);
      _dispatches = ApiClient.listOf(results[1].data);
      _balances = ApiClient.listOf(results[2].data);
      _processes = ApiClient.listOf(results[3].data);
      _flows = ApiClient.listOf(results[4].data);
      _flex = ApiClient.listOf(results[5].data);
      _qcs = ApiClient.listOf(results[6].data);
      _scraps = ApiClient.listOf(results[7].data);
      _reworks = ApiClient.listOf(results[8].data);
      _overview = results[9].data is Map ? Map<String, dynamic>.from(results[9].data as Map) : null;
      _drawings = ApiClient.listOf(results[10].data);
      if (_taskId == null && _tasks.isNotEmpty) {
        _taskId = (_tasks.first as Map)['id'] is num ? ((_tasks.first as Map)['id'] as num).toInt() : null;
      }
      if (_processId == null && _processes.isNotEmpty) {
        _processId = (_processes.first as Map)['id'] is num ? ((_processes.first as Map)['id'] as num).toInt() : null;
      }
    });
  }

  Future<void> _openIssueHistory({String bizStatus = ''}) async {
    await Navigator.of(context).push(
      MaterialPageRoute(
        builder: (_) => ProcessIssueHistoryPage(scope: 'all', bizStatus: bizStatus),
      ),
    );
    if (mounted) await _refresh();
  }

  Future<void> _pushSection(WorkshopHubSection section) async {
    await Navigator.of(context).push(
      MaterialPageRoute(builder: (_) => WorkshopPage(initialSection: section)),
    );
    if (mounted) await _refresh();
  }

  String get _sectionTitle {
    switch (widget.initialSection) {
      case WorkshopHubSection.home:
        return '班组';
      case WorkshopHubSection.overview:
        return '概览';
      case WorkshopHubSection.tasks:
        return '任务';
      case WorkshopHubSection.dispatch:
        return '派工';
      case WorkshopHubSection.flex:
        return '灵活派发';
      case WorkshopHubSection.qcScrap:
        return '质检废料';
      case WorkshopHubSection.process:
        return '工序';
      case WorkshopHubSection.stock:
        return '库存';
      case WorkshopHubSection.processReturn:
        return '剩余料退库';
    }
  }

  Future<void> _receiveDispatch(Map m) async {
    final id = (m['id'] as num?)?.toInt();
    if (id == null) return;
    final r = await context.read<AuthState>().api.post('/production/dispatches/$id/receive', {});
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(r.ok ? '已接收派工' : r.msg)));
    if (r.ok) await _refresh();
  }

  Future<void> _createFlex() async {
    final r = await context.read<AuthState>().api.post('/production/flex-dispatches', {
      'task_id': _taskId,
      'process_id': _processId,
      'worker_id': int.tryParse(_flexWorker.text) ?? 2,
      'qty': double.tryParse(_flexQty.text) ?? 100,
    });
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(r.ok ? '灵活派发成功' : r.msg)));
    if (r.ok) await _refresh();
  }

  Future<void> _reassign(Map m) async {
    final id = (m['id'] as num?)?.toInt();
    if (id == null) return;
    final wid = int.tryParse(_flexWorker.text) ?? 2;
    final r = await context.read<AuthState>().api.post('/production/flex-dispatches/$id/reassign', {'worker_id': wid});
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(r.ok ? '已改派工人 $wid' : r.msg)));
    if (r.ok) await _refresh();
  }

  Future<void> _createQc() async {
    final r = await context.read<AuthState>().api.post('/production/qc-orders', {
      'qc_type': 'process',
      'product_id': 3,
      'process_id': _processId,
      'qty': double.tryParse(_qcQty.text) ?? 10,
      'remark': '车间质检',
    });
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(r.ok ? '质检单已建' : r.msg)));
    if (r.ok) await _refresh();
  }

  Future<void> _completeQc(Map m, String result) async {
    final id = (m['id'] as num?)?.toInt();
    if (id == null) return;
    final r = await context.read<AuthState>().api.post('/production/qc-orders/$id/complete', {'result': result});
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(r.ok ? '质检$result' : r.msg)));
    if (r.ok) await _refresh();
  }

  Future<void> _createScrap() async {
    final r = await context.read<AuthState>().api.post('/production/scraps', {
      'task_id': _taskId,
      'process_id': _processId,
      'product_id': 3,
      'qty': double.tryParse(_scrapQty.text) ?? 5,
      'weight': double.tryParse(_scrapQty.text) ?? 5,
      'disposition': 'waste',
      'scrap_type': 'cut_defect',
      'remark': '车间废料登记',
    });
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(r.ok ? '废料已登记' : r.msg)));
    if (r.ok) await _refresh();
  }

  Future<void> _createRework() async {
    final r = await context.read<AuthState>().api.post('/production/reworks', {
      'task_id': _taskId,
      'process_id': _processId,
      'qty': double.tryParse(_reworkQty.text) ?? 5,
      'remark': '车间返修',
    });
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(r.ok ? '返修单已建' : r.msg)));
    if (r.ok) await _refresh();
  }

  Future<void> _closeRework(Map m) async {
    final id = (m['id'] as num?)?.toInt();
    if (id == null) return;
    final r = await context.read<AuthState>().api.post('/production/reworks/$id/close', {});
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(r.ok ? '返修已关闭' : r.msg)));
    if (r.ok) await _refresh();
  }

  Widget _list(List<dynamic> rows, String Function(Map) title, {Widget Function(Map)? trailing, void Function(Map)? onTap}) {
    if (rows.isEmpty) return const Padding(padding: EdgeInsets.all(24), child: Center(child: Text('暂无数据')));
    return ListView.builder(
      itemCount: rows.length,
      itemBuilder: (_, i) {
        final m = Map<String, dynamic>.from(rows[i] as Map);
        return ListTile(
          title: Text(title(m)),
          subtitle: Text(m['status']?.toString() ?? ''),
          trailing: trailing?.call(m),
          onTap: onTap == null ? null : () => onTap(m),
        );
      },
    );
  }

  int _ov(String key) {
    final v = _overview?[key];
    if (v is num) return v.toInt();
    return int.tryParse('$v') ?? 0;
  }

  Widget _homeBody() {
    final mqtt = context.watch<NotifyService>().mqttStatus;
    return ListView(
      padding: EdgeInsets.fromLTRB(16, widget.asTab ? 40 : 16, 16, 16),
      children: [
        const Text('班组工作台', style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600)),
        const SizedBox(height: 4),
        Text('MQTT · $mqtt', style: const TextStyle(fontSize: 13, color: Colors.black54)),
        if (_overview != null) ...[
          const SizedBox(height: 12),
          Card(
            color: Colors.teal.shade50,
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text('今日概览', style: TextStyle(fontWeight: FontWeight.bold, fontSize: 16)),
                  const SizedBox(height: 8),
                  Text(
                    '待确认结束 ${_ov('pending_confirm_done') > 0 ? _ov('pending_confirm_done') : _ov('pending_confirm')}'
                    ' · 工人占用 ${_ov('occupied_issues')}'
                    ' · 待审 ${_ov('issue_pending_warehouse') + _ov('return_pending') + _ov('stock_in_pending')}'
                    ' · 开工班次 ${_ov('open_shift_members')} 人',
                    style: const TextStyle(fontSize: 14),
                  ),
                ],
              ),
            ),
          ),
        ],
        const SizedBox(height: 16),
        const Text('常用', style: TextStyle(fontWeight: FontWeight.bold)),
        const SizedBox(height: 8),
        HubEntryTile(
          icon: Icons.task_alt_outlined,
          title: '待确认结束',
          subtitle: '占用已清、待主任确认的领料单',
          onTap: () => _openIssueHistory(bizStatus: 'pending_confirm'),
        ),
        HubEntryTile(
          icon: Icons.inventory_outlined,
          title: '工人占用单',
          subtitle: '尚未退净或转下道的领料占用',
          onTap: () => _openIssueHistory(bizStatus: 'occupied'),
        ),
        HubEntryTile(
          icon: Icons.undo_outlined,
          title: '退库待办',
          subtitle: '领料单上的退库待审',
          onTap: () => _openIssueHistory(bizStatus: 'return_pending'),
        ),
        HubEntryTile(
          icon: Icons.fact_check_outlined,
          title: '质检废料',
          subtitle: '质检 / 废料 / 返修',
          onTap: () => _pushSection(WorkshopHubSection.qcScrap),
        ),
        const SizedBox(height: 8),
        ExpansionTile(
          title: const Text('更多（例外）'),
          subtitle: const Text('任务 / 派工 / 旧板码退库，非日常入口'),
          childrenPadding: const EdgeInsets.only(bottom: 8),
          children: [
            HubEntryTile(
              icon: Icons.undo_outlined,
              title: '剩余料退库（旧板码）',
              subtitle: '例外：旧 pd_process_return 通道',
              onTap: () async {
                await Navigator.of(context).push(
                  MaterialPageRoute(builder: (_) => const ProcessReturnPage()),
                );
                if (mounted) await _refresh();
              },
            ),
            HubEntryTile(
              icon: Icons.dashboard_outlined,
              title: '概览',
              subtitle: '任务/派工/图纸/流转（例外）',
              onTap: () => _pushSection(WorkshopHubSection.overview),
            ),
            HubEntryTile(
              icon: Icons.assignment_outlined,
              title: '任务',
              subtitle: '生产任务列表，点选当前任务',
              onTap: () => _pushSection(WorkshopHubSection.tasks),
            ),
            HubEntryTile(
              icon: Icons.handshake_outlined,
              title: '派工',
              subtitle: '接收派工单',
              onTap: () => _pushSection(WorkshopHubSection.dispatch),
            ),
            HubEntryTile(
              icon: Icons.swap_horiz,
              title: '灵活派发',
              subtitle: '按任务/工序派工人',
              onTap: () => _pushSection(WorkshopHubSection.flex),
            ),
            HubEntryTile(
              icon: Icons.account_tree_outlined,
              title: '工序',
              subtitle: '工序定义一览',
              onTap: () => _pushSection(WorkshopHubSection.process),
            ),
            HubEntryTile(
              icon: Icons.inventory_2_outlined,
              title: '库存',
              subtitle: '库存结存查询',
              onTap: () => _pushSection(WorkshopHubSection.stock),
            ),
          ],
        ),
      ],
    );
  }

  Widget _overviewBody() {
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        if (_overview == null) const Text('加载中…'),
        if (_overview != null) ...[
          ListTile(title: const Text('待确认结束'), trailing: Text('${_overview!['pending_confirm_done'] ?? _overview!['pending_confirm'] ?? 0}')),
          ListTile(title: const Text('工人占用单'), trailing: Text('${_overview!['occupied_issues'] ?? 0}')),
          ListTile(title: const Text('领料待审'), trailing: Text('${_overview!['issue_pending_warehouse'] ?? 0}')),
          ListTile(title: const Text('退库待审'), trailing: Text('${_overview!['return_pending'] ?? 0}')),
          ListTile(title: const Text('入库待审'), trailing: Text('${_overview!['stock_in_pending'] ?? 0}')),
          ListTile(title: const Text('今日开工班次人数'), trailing: Text('${_overview!['open_shift_members'] ?? 0}')),
          ListTile(title: const Text('流转失败'), trailing: Text('${_overview!['failed_flow_events'] ?? 0}')),
          Text('${_overview!['hint'] ?? ''}', style: const TextStyle(color: Colors.black54, fontSize: 12)),
        ],
        const Divider(),
        const Text('图纸分发', style: TextStyle(fontWeight: FontWeight.bold)),
        if (_drawings.isEmpty) const Text('暂无图纸'),
        ..._drawings.take(15).map((e) {
          final m = Map<String, dynamic>.from(e as Map);
          return ListTile(
            dense: true,
            title: Text('${m['drawing_name'] ?? m['drawing_code'] ?? m['id']}'),
            subtitle: Text('${m['file_url'] ?? m['status'] ?? ''} · 任务${m['task_id'] ?? '-'}'),
          );
        }),
        const Divider(),
        const Text('最近流转', style: TextStyle(fontWeight: FontWeight.bold)),
        ..._flows.take(15).map((e) {
          final m = Map<String, dynamic>.from(e as Map);
          return ListTile(
            dense: true,
            title: Text('${m['event_type'] ?? m['status'] ?? m['id']}'),
            subtitle: Text('${m['board_code'] ?? m['box_code'] ?? m['doc_no'] ?? ''}'),
          );
        }),
      ],
    );
  }

  Widget _flexBody() {
    return ListView(
      keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
      padding: EdgeInsets.fromLTRB(12, 8, 12, 16 + MediaQuery.viewInsetsOf(context).bottom),
      children: [
        const FormSectionHeader('灵活派发'),
        FormRow(
          label: '任务',
          child: DropdownButtonHideUnderline(
            child: DropdownButton<int>(
              isExpanded: true,
              value: _taskId,
              alignment: Alignment.centerRight,
              hint: const Text('请选择', textAlign: TextAlign.right),
              items: _tasks.map((e) {
                final m = Map<String, dynamic>.from(e as Map);
                return DropdownMenuItem(value: (m['id'] as num?)?.toInt(), child: Text('${m['doc_no'] ?? m['id']}', textAlign: TextAlign.right));
              }).toList(),
              onChanged: (v) => setState(() => _taskId = v),
            ),
          ),
        ),
        FormRow(
          label: '工序',
          child: DropdownButtonHideUnderline(
            child: DropdownButton<int>(
              isExpanded: true,
              value: _processId,
              alignment: Alignment.centerRight,
              hint: const Text('请选择', textAlign: TextAlign.right),
              items: _processes.map((e) {
                final m = Map<String, dynamic>.from(e as Map);
                return DropdownMenuItem(value: (m['id'] as num?)?.toInt(), child: Text('${m['name'] ?? m['id']}', textAlign: TextAlign.right));
              }).toList(),
              onChanged: (v) => setState(() => _processId = v),
            ),
          ),
        ),
        FormRow.text(label: '工人员工ID', controller: _flexWorker, keyboardType: TextInputType.number, requiredMark: true),
        FormRow.text(label: '计划数量', controller: _flexQty, keyboardType: TextInputType.number, requiredMark: true),
        FormStickyActions(primaryLabel: '灵活派发', onPrimary: _createFlex),
        const Divider(),
        ..._flex.map((e) {
          final m = Map<String, dynamic>.from(e as Map);
          return ListTile(
            title: Text('${m['doc_no'] ?? m['id']}'),
            subtitle: Text('工人 ${m['worker_id']} · ${m['status']}'),
            trailing: TextButton(onPressed: () => _reassign(m), child: const Text('改派')),
          );
        }),
      ],
    );
  }

  Widget _qcScrapBody() {
    return ListView(
      keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
      padding: EdgeInsets.fromLTRB(12, 8, 12, 16 + MediaQuery.viewInsetsOf(context).bottom),
      children: [
        const FormSectionHeader('质检'),
        FormRow.text(label: '质检数量', controller: _qcQty, keyboardType: TextInputType.number, requiredMark: true),
        FormStickyActions(primaryLabel: '新建质检单', onPrimary: _createQc),
        ..._qcs.take(8).map((e) {
          final m = Map<String, dynamic>.from(e as Map);
          return ListTile(
            title: Text('${m['doc_no']} · ${m['status']}'),
            trailing: (m['status']?.toString() == 'draft' || m['status']?.toString() == 'open')
                ? Wrap(children: [
                    TextButton(onPressed: () => _completeQc(m, 'pass'), child: const Text('合格')),
                    TextButton(onPressed: () => _completeQc(m, 'fail'), child: const Text('不合格')),
                  ])
                : Text('${m['result'] ?? ''}'),
          );
        }),
        const Divider(),
        const FormSectionHeader('废料'),
        FormRow.text(label: '废料重量/数量', controller: _scrapQty, keyboardType: TextInputType.number, requiredMark: true),
        FormStickyActions(primaryLabel: '登记废料', onPrimary: _createScrap),
        ..._scraps.take(5).map((e) {
          final m = Map<String, dynamic>.from(e as Map);
          return ListTile(title: Text('${m['doc_no']}'), subtitle: Text('qty ${m['qty']} · ${m['status']}'));
        }),
        const Divider(),
        const FormSectionHeader('返修'),
        FormRow.text(label: '返修数量', controller: _reworkQty, keyboardType: TextInputType.number, requiredMark: true),
        FormStickyActions(primaryLabel: '新建返修', onPrimary: _createRework),
        ..._reworks.take(5).map((e) {
          final m = Map<String, dynamic>.from(e as Map);
          return ListTile(
            title: Text('${m['doc_no']} · ${m['status']}'),
            trailing: m['status']?.toString() != 'closed'
                ? TextButton(onPressed: () => _closeRework(m), child: const Text('关闭'))
                : null,
          );
        }),
      ],
    );
  }

  Widget _sectionContent() {
    switch (widget.initialSection) {
      case WorkshopHubSection.home:
        return _homeBody();
      case WorkshopHubSection.overview:
        return _overviewBody();
      case WorkshopHubSection.tasks:
        return _list(_tasks, (m) => '${m['doc_no'] ?? m['id']} · ${m['status']}', onTap: (m) {
          setState(() => _taskId = (m['id'] as num?)?.toInt());
          ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('已选任务 $_taskId')));
        });
      case WorkshopHubSection.dispatch:
        return _list(
          _dispatches,
          (m) => '${m['doc_no'] ?? m['id']} · 工人${m['worker_id'] ?? '-'}',
          trailing: (m) => TextButton(onPressed: () => _receiveDispatch(m), child: const Text('接收')),
        );
      case WorkshopHubSection.flex:
        return _flexBody();
      case WorkshopHubSection.qcScrap:
        return _qcScrapBody();
      case WorkshopHubSection.process:
        return _list(_processes, (m) => '${m['name'] ?? m['code'] ?? m['id']}');
      case WorkshopHubSection.stock:
        return _list(_balances, (m) => '${m['product_name'] ?? m['product_id']} · ${m['qty']}');
      case WorkshopHubSection.processReturn:
        return const ProcessReturnPage(asTab: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final mqtt = context.watch<NotifyService>().mqttStatus;
    // 子页 / 非 Tab：标准 AppBar + 返回 pop
    if (_isSubPage || !widget.asTab) {
      return Scaffold(
        appBar: AppBar(
          title: Text(_isSubPage ? _sectionTitle : '车间 · $mqtt'),
          actions: [IconButton(onPressed: _refresh, icon: const Icon(Icons.refresh))],
        ),
        body: _sectionContent(),
      );
    }
    // Tab 首页：无 AppBar，仅入口列表
    return Scaffold(
      body: _homeBody(),
    );
  }
}
