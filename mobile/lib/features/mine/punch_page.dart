import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:geolocator/geolocator.dart';
import 'package:provider/provider.dart';

import '../../core/auth_state.dart';

class PunchPage extends StatefulWidget {
  const PunchPage({super.key});

  @override
  State<PunchPage> createState() => _PunchPageState();
}

class _LngLat {
  const _LngLat(this.lng, this.lat);
  final double lng;
  final double lat;
}

class _Fence {
  _Fence({required this.id, required this.name, required this.polygon});
  final int id;
  final String name;
  final List<_LngLat> polygon;
}

class _PunchPageState extends State<PunchPage> {
  String _msg = '';
  Color _msgColor = Colors.teal;
  Map<String, dynamic>? _lastPunch;
  Map<String, dynamic>? _wage;
  List<_Fence> _fences = [];
  bool _requireGeofence = true;
  Position? _pos;
  String _locStatus = '定位中…';
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      await Future.wait([_loadWage(), _loadFences(), _refreshLocation()]);
    });
  }

  Future<void> _loadWage() async {
    final r = await context.read<AuthState>().api.get('/production/piecework-summaries/mine');
    if (!mounted) return;
    setState(() => _wage = r.data is Map ? Map<String, dynamic>.from(r.data as Map) : null);
  }

  Future<void> _loadFences() async {
    final r = await context.read<AuthState>().api.get('/hr/attendance/geofences');
    if (!mounted) return;
    final list = <_Fence>[];
    var requireFence = true;
    if (r.ok && r.data is Map) {
      final data = r.data as Map;
      final rg = data['require_geofence'];
      if (rg is bool) {
        requireFence = rg;
      } else if (rg == 0 || rg == '0' || rg == 'false') {
        requireFence = false;
      }
      final raw = data['list'];
      if (raw is List) {
        for (final e in raw) {
          if (e is! Map) continue;
          if (e['enabled'] == false || e['enabled'] == 0) continue;
          final poly = <_LngLat>[];
          final p = e['polygon'];
          if (p is List) {
            for (final pt in p) {
              if (pt is Map) {
                final lng = (pt['lng'] as num?)?.toDouble();
                final lat = (pt['lat'] as num?)?.toDouble();
                if (lng != null && lat != null) poly.add(_LngLat(lng, lat));
              } else if (pt is List && pt.length >= 2) {
                poly.add(_LngLat((pt[0] as num).toDouble(), (pt[1] as num).toDouble()));
              }
            }
          }
          if (poly.length >= 3) {
            list.add(_Fence(
              id: (e['id'] as num?)?.toInt() ?? 0,
              name: e['name']?.toString() ?? '围栏',
              polygon: poly,
            ));
          }
        }
      }
    }
    setState(() {
      _fences = list;
      _requireGeofence = requireFence;
    });
  }

  Future<void> _refreshLocation() async {
    setState(() => _locStatus = '定位中…');
    try {
      final enabled = await Geolocator.isLocationServiceEnabled();
      if (!enabled) {
        setState(() => _locStatus = '请开启系统定位服务');
        return;
      }
      var perm = await Geolocator.checkPermission();
      if (perm == LocationPermission.denied) {
        perm = await Geolocator.requestPermission();
      }
      if (perm == LocationPermission.denied || perm == LocationPermission.deniedForever) {
        setState(() => _locStatus = '未授予定位权限');
        return;
      }
      final pos = await Geolocator.getCurrentPosition(
        locationSettings: const LocationSettings(accuracy: LocationAccuracy.high),
      );
      if (!mounted) return;
      setState(() {
        _pos = pos;
        _locStatus = '已定位 · 精度 ${pos.accuracy.toStringAsFixed(0)} m';
      });
    } catch (e) {
      if (!mounted) return;
      setState(() => _locStatus = '定位失败：$e');
    }
  }

  bool _pointInPolygon(double lng, double lat, List<_LngLat> pts) {
    if (pts.length < 3) return false;
    var inside = false;
    for (var i = 0, j = pts.length - 1; i < pts.length; j = i++) {
      final xi = pts[i].lng, yi = pts[i].lat;
      final xj = pts[j].lng, yj = pts[j].lat;
      final intersect = ((yi > lat) != (yj > lat)) &&
          (lng < (xj - xi) * (lat - yi) / ((yj - yi) + 1e-18) + xi);
      if (intersect) inside = !inside;
    }
    return inside;
  }

  _Fence? get _matchedFence {
    final p = _pos;
    if (p == null) return null;
    for (final f in _fences) {
      if (_pointInPolygon(p.longitude, p.latitude, f.polygon)) return f;
    }
    return null;
  }

  bool get _inFence => _matchedFence != null;

  Future<void> _punch(String type) async {
    if (_busy) return;
    final auth = context.read<AuthState>();
    setState(() {
      _busy = true;
      _msg = '';
    });
    try {
      await _refreshLocation();
      if (!mounted) return;
      final p = _pos;
      if (_requireGeofence) {
        if (p == null) {
          setState(() {
            _msg = '无法获取定位，不能打卡';
            _msgColor = Colors.red;
          });
          return;
        }
        if (_fences.isEmpty) {
          setState(() {
            _msg = '未配置可打卡范围，请联系人事在后台「打卡范围」绘制围栏';
            _msgColor = Colors.orange;
          });
          return;
        }
        if (!_inFence) {
          setState(() {
            _msg = '不在可打卡范围内，请进入厂区后再打卡';
            _msgColor = Colors.red;
          });
          return;
        }
      }
      final body = <String, dynamic>{
        'punch_type': type,
      };
      if (p != null) {
        body['lat'] = p.latitude;
        body['lng'] = p.longitude;
        body['accuracy_m'] = p.accuracy;
      }
      if (auth.employeeId > 0) body['employee_id'] = auth.employeeId;
      final r = await auth.api.post('/hr/attendance/records/punch', body);
      if (!mounted) return;
      setState(() {
        if (r.ok) {
          _lastPunch = r.data is Map ? Map<String, dynamic>.from(r.data as Map) : null;
          _msg = type == 'in' ? '上班打卡成功' : '下班打卡成功';
          _msgColor = Colors.teal;
        } else {
          _msg = _humanizePunchError(r.msg);
          _msgColor = Colors.red;
        }
      });
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  String _humanizePunchError(String raw) {
    if (raw.contains('OUT_OF_GEOFENCE')) return '不在可打卡范围内';
    if (raw.contains('LOCATION_REQUIRED')) return '缺少定位信息';
    if (raw.contains('GEOFENCE_NOT_CONFIGURED')) return '未配置可打卡范围';
    return raw.isEmpty ? '打卡失败' : raw;
  }

  @override
  Widget build(BuildContext context) {
    final matched = _matchedFence;
    return Scaffold(
      appBar: AppBar(
        title: const Text('打卡'),
        actions: [
          IconButton(
            tooltip: '刷新定位',
            onPressed: _busy ? null : () async {
              await Future.wait([_refreshLocation(), _loadFences()]);
            },
            icon: const Icon(Icons.my_location),
          ),
        ],
      ),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Card(
            child: Padding(
              padding: const EdgeInsets.all(12),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Icon(
                        _inFence ? Icons.check_circle : Icons.location_on,
                        color: _inFence ? Colors.teal : Colors.orange,
                      ),
                      const SizedBox(width: 8),
                      Expanded(
                        child: Text(
                          !_requireGeofence
                              ? '围栏校验已关闭（仍可打卡）'
                              : (_fences.isEmpty
                                  ? '暂无启用围栏'
                                  : (_inFence ? '已在可打卡范围：${matched!.name}' : '不在可打卡范围')),
                          style: const TextStyle(fontWeight: FontWeight.w700),
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 6),
                  Text(_locStatus, style: TextStyle(fontSize: 12, color: Colors.grey.shade700)),
                  if (_pos != null)
                    Text(
                      '经纬度 ${_pos!.longitude.toStringAsFixed(6)}, ${_pos!.latitude.toStringAsFixed(6)}',
                      style: TextStyle(fontSize: 12, color: Colors.grey.shade600),
                    ),
                  const SizedBox(height: 10),
                  SizedBox(
                    height: 180,
                    width: double.infinity,
                    child: DecoratedBox(
                      decoration: BoxDecoration(
                        color: const Color(0xFFEEF2F5),
                        borderRadius: BorderRadius.circular(8),
                        border: Border.all(color: const Color(0xFFD5DDE3)),
                      ),
                      child: CustomPaint(
                        painter: _FenceMiniMapPainter(
                          fences: _fences,
                          user: _pos == null ? null : _LngLat(_pos!.longitude, _pos!.latitude),
                          inFence: _inFence,
                        ),
                        child: const Center(),
                      ),
                    ),
                  ),
                  if (_fences.isNotEmpty) ...[
                    const SizedBox(height: 8),
                    Text('启用围栏 ${_fences.length} 个', style: TextStyle(fontSize: 12, color: Colors.grey.shade600)),
                  ],
                ],
              ),
            ),
          ),
          const SizedBox(height: 16),
          Row(
            children: [
              Expanded(
                child: FilledButton(
                  onPressed: _busy ? null : () => _punch('in'),
                  child: const Text('上班打卡'),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: FilledButton.tonal(
                  onPressed: _busy ? null : () => _punch('out'),
                  child: const Text('下班打卡'),
                ),
              ),
            ],
          ),
          if (_lastPunch != null)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text('上次 ${_lastPunch!['punch_type']} @ ${_lastPunch!['at']}'),
            ),
          if (_msg.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(_msg, style: TextStyle(color: _msgColor)),
            ),
          const Divider(height: 32),
          Text((_wage?['pay_type'] ?? '') == 'daily' ? '今日按天核对' : '今日计件核对', style: const TextStyle(fontWeight: FontWeight.bold)),
          if ((_wage?['pay_type'] ?? '') == 'daily') ...[
            ListTile(
              title: const Text('今日日工资'),
              trailing: Text(
                '¥${_wage?['daily_wage_today'] ?? 0}',
                style: const TextStyle(fontSize: 20, fontWeight: FontWeight.bold),
              ),
            ),
            ListTile(
              title: const Text('本月出勤'),
              trailing: Text('${_wage?['attend_days_month'] ?? 0} 天 · ¥${_wage?['daily_wage_month'] ?? 0}'),
            ),
          ] else ...[
            ListTile(
              title: const Text('预计工钱'),
              trailing: Text(
                '¥${_wage?['total_amount'] ?? 0}',
                style: const TextStyle(fontSize: 20, fontWeight: FontWeight.bold),
              ),
            ),
            ListTile(
              title: const Text('完工重量'),
              trailing: Text('${_wage?['total_output_weight'] ?? _wage?['total_qty'] ?? 0} kg'),
            ),
          ],
          TextButton(onPressed: _loadWage, child: const Text('刷新核对')),
        ],
      ),
    );
  }
}

class _FenceMiniMapPainter extends CustomPainter {
  _FenceMiniMapPainter({required this.fences, required this.user, required this.inFence});

  final List<_Fence> fences;
  final _LngLat? user;
  final bool inFence;

  @override
  void paint(Canvas canvas, Size size) {
    final all = <_LngLat>[];
    for (final f in fences) {
      all.addAll(f.polygon);
    }
    if (user != null) all.add(user!);
    if (all.isEmpty) {
      final tp = TextPainter(
        text: const TextSpan(text: '暂无围栏数据', style: TextStyle(color: Color(0xFF8A9AA3), fontSize: 13)),
        textDirection: TextDirection.ltr,
      )..layout();
      tp.paint(canvas, Offset((size.width - tp.width) / 2, (size.height - tp.height) / 2));
      return;
    }
    double minLng = all.first.lng, maxLng = all.first.lng, minLat = all.first.lat, maxLat = all.first.lat;
    for (final p in all) {
      minLng = math.min(minLng, p.lng);
      maxLng = math.max(maxLng, p.lng);
      minLat = math.min(minLat, p.lat);
      maxLat = math.max(maxLat, p.lat);
    }
    final pad = 16.0;
    final dx = (maxLng - minLng).abs() < 1e-9 ? 0.001 : (maxLng - minLng);
    final dy = (maxLat - minLat).abs() < 1e-9 ? 0.001 : (maxLat - minLat);

    Offset proj(_LngLat p) {
      final x = pad + (p.lng - minLng) / dx * (size.width - pad * 2);
      final y = pad + (1 - (p.lat - minLat) / dy) * (size.height - pad * 2);
      return Offset(x, y);
    }

    final fill = Paint()
      ..color = const Color(0xFF1B7A4E).withValues(alpha: 0.2)
      ..style = PaintingStyle.fill;
    final stroke = Paint()
      ..color = const Color(0xFF1B7A4E)
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.5;

    for (final f in fences) {
      if (f.polygon.length < 3) continue;
      final path = Path()..moveTo(proj(f.polygon.first).dx, proj(f.polygon.first).dy);
      for (var i = 1; i < f.polygon.length; i++) {
        final o = proj(f.polygon[i]);
        path.lineTo(o.dx, o.dy);
      }
      path.close();
      canvas.drawPath(path, fill);
      canvas.drawPath(path, stroke);
    }

    if (user != null) {
      final o = proj(user!);
      canvas.drawCircle(
        o,
        7,
        Paint()..color = inFence ? Colors.teal : Colors.deepOrange,
      );
      canvas.drawCircle(o, 7, Paint()..color = Colors.white..style = PaintingStyle.stroke..strokeWidth = 2);
    }
  }

  @override
  bool shouldRepaint(covariant _FenceMiniMapPainter oldDelegate) =>
      oldDelegate.user?.lat != user?.lat ||
      oldDelegate.user?.lng != user?.lng ||
      oldDelegate.inFence != inFence ||
      oldDelegate.fences.length != fences.length;
}
