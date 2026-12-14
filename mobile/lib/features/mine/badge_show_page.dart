import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:provider/provider.dart';
import 'package:qr_flutter/qr_flutter.dart';

import '../../core/auth_state.dart';

/// 用工类型配色（与 Admin EMP_TYPE_BADGE_COLOR 对齐）
({Color dark, Color border, Color labelBg}) _badgeColors(String? empType) {
  switch ((empType ?? '').trim().toLowerCase()) {
    case 'temp':
      return (
        dark: const Color(0xFFC45C12),
        border: const Color(0xFFC45C12),
        labelBg: const Color(0xFFFFF7F0),
      );
    case 'fixed':
      return (
        dark: const Color(0xFF1A5F9E),
        border: const Color(0xFF1A5F9E),
        labelBg: const Color(0xFFEEF4FB),
      );
    case 'office':
      return (
        dark: const Color(0xFF5B4B8A),
        border: const Color(0xFF5B4B8A),
        labelBg: const Color(0xFFF3F0F8),
      );
    case 'admin':
      return (
        dark: const Color(0xFF333333),
        border: const Color(0xFF555555),
        labelBg: const Color(0xFFF0F0F0),
      );
    case 'piece':
    default:
      return (
        dark: const Color(0xFF1B7A4E),
        border: const Color(0xFF1B7A4E),
        labelBg: const Color(0xFFEEF6F1),
      );
  }
}

String _empTypeLabel(String? empType) {
  switch ((empType ?? '').trim().toLowerCase()) {
    case 'temp':
      return '临时工';
    case 'fixed':
      return '固定工';
    case 'office':
      return '职能/内勤';
    case 'admin':
      return '系统管理';
    case 'piece':
      return '计件工';
    default:
      return empType?.isNotEmpty == true ? empType! : '计件工';
  }
}

String _typeLine(String? empType, String? jobTitle) {
  final t = _empTypeLabel(empType);
  final note = (jobTitle ?? '').trim();
  if (note.isEmpty || note == t) return t;
  return '$t · $note';
}

/// 出示本人工牌（版式对齐 Admin 70×100mm 工牌卡）
class BadgeShowPage extends StatefulWidget {
  const BadgeShowPage({super.key});

  @override
  State<BadgeShowPage> createState() => _BadgeShowPageState();
}

class _BadgeShowPageState extends State<BadgeShowPage> {
  bool _loading = true;
  String _companyName = '加工厂';

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _refresh());
  }

  Future<void> _loadCompanyName() async {
    try {
      final r = await context.read<AuthState>().api.get('/system/settings');
      if (!r.ok || r.data is! Map) return;
      final data = r.data as Map;
      Map<String, dynamic>? row;
      final list = data['list'];
      if (list is List && list.isNotEmpty && list.first is Map) {
        row = Map<String, dynamic>.from(list.first as Map);
      } else {
        row = Map<String, dynamic>.from(data);
      }
      final name = (row['company_name'] ?? '').toString().trim();
      if (name.isNotEmpty && mounted) {
        setState(() => _companyName = name);
      }
    } catch (_) {
      /* keep default */
    }
  }

  Future<void> _refresh() async {
    setState(() => _loading = true);
    await Future.wait([
      context.read<AuthState>().fetchMe(),
      _loadCompanyName(),
    ]);
    if (!mounted) return;
    setState(() => _loading = false);
  }

  @override
  Widget build(BuildContext context) {
    final auth = context.watch<AuthState>();
    final badge = (auth.badgeCode ?? '').trim();
    final name = auth.name?.isNotEmpty == true ? auth.name! : (auth.loginName ?? '—');
    final empNo = (auth.empNo ?? '').trim();
    final dept = (auth.deptName ?? '').trim();
    final colors = _badgeColors(auth.empType);
    final typeLabel = _typeLine(auth.empType, auth.jobTitle);

    return Scaffold(
      backgroundColor: const Color(0xFFDFE6EC),
      appBar: AppBar(
        title: const Text('我的工牌'),
        backgroundColor: Colors.white,
        foregroundColor: const Color(0xFF1F2A33),
        elevation: 0.5,
        actions: [
          IconButton(
            tooltip: '刷新',
            onPressed: _loading ? null : _refresh,
            icon: const Icon(Icons.refresh),
          ),
        ],
      ),
      body: _loading
          ? const Center(child: CircularProgressIndicator())
          : badge.isEmpty
              ? Center(
                  child: Padding(
                    padding: const EdgeInsets.all(32),
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Icon(Icons.badge_outlined, size: 64, color: Colors.grey.shade400),
                        const SizedBox(height: 16),
                        const Text(
                          '未绑定工牌',
                          style: TextStyle(fontSize: 18, fontWeight: FontWeight.w600),
                        ),
                        const SizedBox(height: 8),
                        Text(
                          '请联系人事在后台生成工牌码后再出示。',
                          textAlign: TextAlign.center,
                          style: TextStyle(color: Colors.grey.shade600),
                        ),
                        const SizedBox(height: 20),
                        FilledButton.tonal(onPressed: _refresh, child: const Text('重新拉取')),
                      ],
                    ),
                  ),
                )
              : SafeArea(
                  child: SingleChildScrollView(
                    padding: const EdgeInsets.fromLTRB(20, 20, 20, 28),
                    child: Column(
                      children: [
                        Center(
                          child: ConstrainedBox(
                            constraints: const BoxConstraints(maxWidth: 320),
                            child: AspectRatio(
                              aspectRatio: 70 / 100,
                              child: _BadgeCard(
                                companyName: _companyName,
                                name: name,
                                typeLabel: typeLabel,
                                empNo: empNo.isEmpty ? '—' : empNo,
                                deptName: dept.isEmpty ? '—' : dept,
                                badgeCode: badge,
                                colors: colors,
                              ),
                            ),
                          ),
                        ),
                        const SizedBox(height: 16),
                        TextButton.icon(
                          onPressed: () async {
                            await Clipboard.setData(ClipboardData(text: badge));
                            if (!context.mounted) return;
                            ScaffoldMessenger.of(context).showSnackBar(
                              const SnackBar(content: Text('工牌码已复制')),
                            );
                          },
                          icon: const Icon(Icons.copy, size: 18),
                          label: const Text('复制工牌码'),
                        ),
                        const SizedBox(height: 8),
                        Text(
                          '版式同后台打印工牌 · 70×100mm · 过站 / 领料扫码',
                          textAlign: TextAlign.center,
                          style: TextStyle(fontSize: 12, color: Colors.grey.shade600),
                        ),
                      ],
                    ),
                  ),
                ),
    );
  }
}

class _BadgeCard extends StatelessWidget {
  const _BadgeCard({
    required this.companyName,
    required this.name,
    required this.typeLabel,
    required this.empNo,
    required this.deptName,
    required this.badgeCode,
    required this.colors,
  });

  final String companyName;
  final String name;
  final String typeLabel;
  final String empNo;
  final String deptName;
  final String badgeCode;
  final ({Color dark, Color border, Color labelBg}) colors;

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(4),
        border: Border.all(color: const Color(0xFFCFD8DE)),
        boxShadow: [
          BoxShadow(
            color: Colors.black.withValues(alpha: 0.14),
            blurRadius: 18,
            offset: const Offset(0, 8),
          ),
        ],
      ),
      child: Column(
        children: [
          // 顶栏
          Container(
            width: double.infinity,
            padding: const EdgeInsets.fromLTRB(12, 12, 12, 10),
            color: colors.border,
            child: Column(
              children: [
                Text(
                  companyName,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  textAlign: TextAlign.center,
                  style: const TextStyle(
                    color: Colors.white,
                    fontSize: 16,
                    fontWeight: FontWeight.w800,
                    height: 1.2,
                    letterSpacing: 0.3,
                  ),
                ),
                const SizedBox(height: 4),
                Text(
                  '员工工牌',
                  style: TextStyle(
                    color: Colors.white.withValues(alpha: 0.92),
                    fontSize: 11,
                    letterSpacing: 2.2,
                  ),
                ),
              ],
            ),
          ),
          // 主体
          Expanded(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(12, 10, 12, 6),
              child: Column(
                children: [
                  Text(
                    name,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(
                      fontSize: 22,
                      fontWeight: FontWeight.w800,
                      color: Color(0xFF1F2A33),
                      height: 1.1,
                    ),
                  ),
                  const SizedBox(height: 6),
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 3),
                    decoration: BoxDecoration(
                      color: colors.labelBg,
                      borderRadius: BorderRadius.circular(999),
                      border: Border.all(color: colors.border),
                    ),
                    child: Text(
                      typeLabel,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        color: colors.border,
                        fontWeight: FontWeight.w700,
                        fontSize: 12,
                      ),
                    ),
                  ),
                  const SizedBox(height: 8),
                  Row(
                    children: [
                      Expanded(child: _MetaBox(label: '工号', value: empNo)),
                      const SizedBox(width: 6),
                      Expanded(child: _MetaBox(label: '部门', value: deptName)),
                    ],
                  ),
                  const Spacer(),
                  Container(
                    padding: const EdgeInsets.all(6),
                    decoration: BoxDecoration(
                      color: colors.labelBg,
                      borderRadius: BorderRadius.circular(8),
                      border: Border.all(color: colors.border, width: 1.5),
                    ),
                    child: QrImageView(
                      data: badgeCode,
                      version: QrVersions.auto,
                      size: 148,
                      backgroundColor: Colors.white,
                      padding: EdgeInsets.zero,
                      eyeStyle: QrEyeStyle(eyeShape: QrEyeShape.square, color: colors.dark),
                      dataModuleStyle: QrDataModuleStyle(
                        dataModuleShape: QrDataModuleShape.square,
                        color: colors.dark,
                      ),
                    ),
                  ),
                  const SizedBox(height: 6),
                  Text(
                    badgeCode,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    textAlign: TextAlign.center,
                    style: const TextStyle(
                      fontSize: 12,
                      fontWeight: FontWeight.w700,
                      color: Color(0xFF1F2A33),
                      letterSpacing: 0.2,
                    ),
                  ),
                  const SizedBox(height: 2),
                  const Text(
                    '过站 / 领料扫此码',
                    style: TextStyle(fontSize: 10, color: Color(0xFF6B7A85)),
                  ),
                ],
              ),
            ),
          ),
          // 底栏
          Container(
            width: double.infinity,
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 7),
            decoration: const BoxDecoration(
              color: Color(0xFFFAFBFC),
              border: Border(top: BorderSide(color: Color(0xFFE8EEF2))),
            ),
            child: const Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Text('人事监制', style: TextStyle(fontSize: 10, color: Color(0xFF6B7A85))),
                Text('遗失即报', style: TextStyle(fontSize: 10, color: Color(0xFF6B7A85))),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _MetaBox extends StatelessWidget {
  const _MetaBox({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 6),
      decoration: BoxDecoration(
        color: const Color(0xFFF4F7F9),
        borderRadius: BorderRadius.circular(6),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(label, style: const TextStyle(fontSize: 10, color: Color(0xFF8A9AA3), height: 1.1)),
          const SizedBox(height: 2),
          Text(
            value,
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: const TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w700,
              color: Color(0xFF1F2A33),
              height: 1.15,
            ),
          ),
        ],
      ),
    );
  }
}
