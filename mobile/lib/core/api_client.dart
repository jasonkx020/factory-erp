import 'dart:async';
import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

import 'debug_conn.dart';

/// Compiled-in API base from `--dart-define=API_BASE=...` (empty if unset).
const String kApiBaseDefine = String.fromEnvironment('API_BASE');

/// Optional MES base from `--dart-define=MES_BASE=...` (empty = derive from ERP).
const String kMesBaseDefine = String.fromEnvironment('MES_BASE');

/// Default: Android emulator → host machine. Override with --dart-define=API_BASE=...
const String kFallbackApiBase = 'http://10.0.2.2:18080/api/v1';

String get kDefaultApiBase =>
    kApiBaseDefine.trim().isEmpty ? kFallbackApiBase : normalizeApiBase(kApiBaseDefine);

const String _kApiBasePref = 'api_base_url';
const String _kMesBasePref = 'mes_api_base_url';

/// 把后端错误转成现场可读提示（尤其是 ERP/MES 打错服务）。
String humanizeApiError(String raw, {String? url}) {
  final msg = raw.trim();
  if (msg.isEmpty) return '请求失败';
  final lower = msg.toLowerCase();
  if (msg.contains('WRONG_SERVICE') || lower.contains('wrong_service')) {
    return '接口打到了错误的服务。单端口模式下请只配置 API_BASE（默认 :18080）。';
  }
  if (msg.contains('TENANT_') || lower.contains('tenant_')) {
    return '租户无效或未开通，请检查租户编码。';
  }
  if (lower.contains('socketexception') ||
      lower.contains('connection refused') ||
      lower.contains('failed host lookup') ||
      lower.contains('timed out') ||
      lower.contains('timeout')) {
    return '无法连接服务器。请检查 API_BASE 地址与网络（默认单端口 :18080）。';
  }
  return msg;
}

class ApiEnvelope {
  ApiEnvelope({required this.code, required this.msg, this.data});

  final int code;
  final String msg;
  final dynamic data;

  bool get ok => code == 1;

  factory ApiEnvelope.fromJson(Map<String, dynamic> j) => ApiEnvelope(
        code: (j['code'] as num?)?.toInt() ?? 0,
        msg: j['msg']?.toString() ?? '',
        data: j['data'],
      );
}

/// 把用户输入规范成 `http(s)://host:port/api/v1`
///
/// 未写端口时按协议默认：http→80、https→443。
/// 会把全角冒号等常见输入纠成半角，避免端口识别失败。
String normalizeApiBase(String raw) {
  var s = raw.trim();
  if (s.isEmpty) return kDefaultApiBase;
  s = s
      .replaceAll('：', ':')
      .replaceAll(RegExp(r'\s+'), '')
      .replaceAll(RegExp(r'/+$'), '');
  if (!s.contains('://')) {
    s = 'http://$s';
  }
  final uri = Uri.tryParse(s);
  if (uri == null || uri.host.isEmpty) return kDefaultApiBase;
  // 主机里误带了全角冒号等时，host 会变成 "ip：8080" 且 hasPort=false
  final host = uri.host;
  if (host.contains(':') || host.contains('：')) {
    return kDefaultApiBase;
  }
  final scheme = uri.scheme.isEmpty ? 'http' : uri.scheme;
  final port = uri.hasPort ? uri.port : defaultPortForScheme(scheme);
  if (port <= 0 || port > 65535) {
    return kDefaultApiBase;
  }
  var path = uri.path;
  if (path.isEmpty || path == '/') {
    path = '/api/v1';
  } else if (!path.contains('/api/v1')) {
    path = path.endsWith('/') ? '${path}api/v1' : '$path/api/v1';
  }
  path = path.replaceAll(RegExp(r'/+$'), '');
  return Uri(scheme: scheme, host: host, port: port, path: path).toString();
}

int defaultPortForScheme(String scheme) {
  final s = scheme.toLowerCase();
  if (s == 'https') return 443;
  return 80;
}

/// 登录页展示用：尽量显示 host:port
String displayApiHost(String baseUrl) {
  final u = Uri.tryParse(baseUrl);
  if (u == null || u.host.isEmpty) return baseUrl;
  final port = u.hasPort ? u.port : defaultPortForScheme(u.scheme);
  return '${u.host}:$port';
}

/// 拆出协议、主机与端口，供登录页分栏编辑。
({String scheme, String host, String port}) splitApiHostPort(String baseUrlOrHost) {
  final raw = baseUrlOrHost.trim().replaceAll('：', ':');
  if (raw.isEmpty) {
    return (scheme: 'http', host: '10.0.2.2', port: '80');
  }
  final normalized = raw.contains('://') || raw.contains('/') ? normalizeApiBase(raw) : null;
  final u = Uri.tryParse(normalized ?? (raw.contains('://') ? raw : 'http://$raw'));
  if (u != null && u.host.isNotEmpty && !u.host.contains('%')) {
    final scheme = (u.scheme == 'https') ? 'https' : 'http';
    final port = u.hasPort ? u.port : defaultPortForScheme(scheme);
    return (scheme: scheme, host: u.host, port: '$port');
  }
  // 容错：host:port 手工拆
  final idx = raw.lastIndexOf(':');
  if (idx > 0 && idx < raw.length - 1) {
    final host = raw.substring(0, idx).replaceFirst(RegExp(r'^https?://'), '');
    final port = raw.substring(idx + 1).replaceAll(RegExp(r'[^0-9]'), '');
    if (host.isNotEmpty && port.isNotEmpty) {
      final scheme = raw.toLowerCase().startsWith('https://') ? 'https' : 'http';
      return (scheme: scheme, host: host, port: port);
    }
  }
  final hostOnly = raw.replaceFirst(RegExp(r'^https?://'), '').split('/').first;
  final scheme = raw.toLowerCase().startsWith('https://') ? 'https' : 'http';
  return (scheme: scheme, host: hostOnly, port: '${defaultPortForScheme(scheme)}');
}

String joinApiHostPort(String host, String port, {String scheme = 'http'}) {
  final h = host.trim().replaceAll('：', ':').replaceAll(RegExp(r'\s+'), '');
  var p = port.trim().replaceAll(RegExp(r'[^0-9]'), '');
  final sch = scheme.trim().toLowerCase() == 'https' ? 'https' : 'http';
  if (h.isEmpty) return '';
  if (p.isEmpty) p = '${defaultPortForScheme(sch)}';
  return '$sch://$h:$p';
}

class ApiClient {
  ApiClient({String? baseUrl, String? mesBaseUrl})
      : baseUrl = baseUrl ?? kDefaultApiBase,
        _mesBaseOverride = _normalizeOptionalMes(mesBaseUrl ?? kMesBaseDefine);

  String baseUrl;

  /// 显式 MES 基址；null/空表示按 ERP 推导。
  String? _mesBaseOverride;

  /// 前缀表语义对齐 internal/apigen/owner.go（现场执行 → mes-api）。
  static const erpProductionExceptions = [
    '/production/tasks',
    '/production/boms',
    '/production/mrp',
    '/production/consignments',
    '/production/outsources',
    '/production/cost-hide',
    '/production/drawing',
    '/production/task-merges',
    '/production/work-orders',
    '/production/requisitions',
  ];

  static const mesPrefixes = [
    '/production/',
    '/purchase/weigh',
    '/purchase/trace-batch',
    '/purchase/trace-lots',
    '/inventory/board-codes',
    '/inventory/weighbridges',
    '/inventory/workshop-stocktakes',
    '/integration/outbox',
    '/integration/reconcile',
  ];

  /// 单端口默认：全部走 [baseUrl]。仅当显式配置 MES_BASE 时才分流。
  String rootFor(String path) {
    if (!hasExplicitMesBase) return baseUrl;
    if (path.startsWith('/auth/')) return baseUrl;
    for (final pre in erpProductionExceptions) {
      if (path == pre || path.startsWith('$pre/') || path.startsWith('$pre?')) return baseUrl;
    }
    for (final pre in mesPrefixes) {
      if (path.startsWith(pre)) return mesBaseUrl;
    }
    return baseUrl;
  }

  bool usesMes(String path) => rootFor(path) == mesBaseUrl && mesBaseUrl != baseUrl;

  /// 显式 MES_BASE 优先；否则与 API_BASE 相同（单端口）。
  String get mesBaseUrl {
    final override = (_mesBaseOverride ?? '').trim();
    if (override.isNotEmpty) return normalizeApiBase(override);
    return deriveMesBaseUrl(baseUrl);
  }

  /// 是否配置了独立 MES 地址（非自动推导）。
  bool get hasExplicitMesBase => (_mesBaseOverride ?? '').trim().isNotEmpty;

  /// 单端口：默认 MES 与 ERP 同址；显式 MES_BASE 仍可拆分联调。
  static String deriveMesBaseUrl(String erpBase) => erpBase;

  static String? _normalizeOptionalMes(String? raw) {
    final s = (raw ?? '').trim();
    if (s.isEmpty) return null;
    return normalizeApiBase(s);
  }

  String? accessToken;
  String? refreshToken;

  /// refresh 失败（或无 refresh）时回调，由 AuthState 挂到 logout。
  VoidCallback? onSessionExpired;

  /// 并发 401 共用一次 refresh。
  Future<bool>? _refreshInFlight;

  /// 相对路径 `/files/...` → 绝对 URL（去掉 `/api/v1` 前缀挂到同源）
  String resolveMediaUrl(String? path) {
    final p = (path ?? '').trim();
    if (p.isEmpty) return '';
    if (p.startsWith('http://') || p.startsWith('https://')) return p;
    final origin = baseUrl.replaceFirst(RegExp(r'/api/v1/?$'), '');
    if (p.startsWith('/')) return '$origin$p';
    return '$origin/$p';
  }

  Future<void> loadToken() async {
    final p = await SharedPreferences.getInstance();
    accessToken = p.getString('access_token');
    refreshToken = p.getString('refresh_token');
    // --dart-define=API_BASE / MES_BASE 优先于本地缓存，避免旧地址导致启动卡死白屏
    if (kApiBaseDefine.trim().isNotEmpty) {
      baseUrl = normalizeApiBase(kApiBaseDefine);
    } else {
      final saved = p.getString(_kApiBasePref);
      if (saved != null && saved.trim().isNotEmpty) {
        baseUrl = normalizeApiBase(saved);
      }
    }
    if (kMesBaseDefine.trim().isNotEmpty) {
      _mesBaseOverride = normalizeApiBase(kMesBaseDefine);
    } else {
      final savedMes = p.getString(_kMesBasePref);
      _mesBaseOverride = _normalizeOptionalMes(savedMes);
    }
  }

  Future<void> setBaseUrl(String raw) async {
    baseUrl = normalizeApiBase(raw);
    final p = await SharedPreferences.getInstance();
    await p.setString(_kApiBasePref, baseUrl);
    if (kDebugMode) {
      debugConnLog('API_BASE updated  : $baseUrl');
      // ignore: unawaited_futures
      debugProbeServerDb(this);
    }
  }

  /// [raw] 为空则清除显式 MES，改回按 ERP 推导。
  Future<void> setMesBaseUrl(String raw) async {
    final p = await SharedPreferences.getInstance();
    final normalized = _normalizeOptionalMes(raw);
    _mesBaseOverride = normalized;
    if (normalized == null) {
      await p.remove(_kMesBasePref);
    } else {
      await p.setString(_kMesBasePref, normalized);
    }
  }

  Future<void> saveTokens(String access, String refresh) async {
    accessToken = access;
    refreshToken = refresh;
    final p = await SharedPreferences.getInstance();
    await p.setString('access_token', access);
    await p.setString('refresh_token', refresh);
  }

  Future<void> clearTokens() async {
    accessToken = null;
    refreshToken = null;
    final p = await SharedPreferences.getInstance();
    await p.remove('access_token');
    await p.remove('refresh_token');
  }

  Map<String, String> _headers({bool auth = true}) {
    final h = <String, String>{'Content-Type': 'application/json'};
    if (auth && accessToken != null && accessToken!.isNotEmpty) {
      h['Authorization'] = 'Bearer $accessToken';
    }
    return h;
  }

  Future<ApiEnvelope> post(
    String path,
    Map<String, dynamic> body, {
    bool auth = true,
    Duration? timeout,
  }) {
    return _send(
      'POST',
      path,
      () => http.post(
        Uri.parse('${rootFor(path)}$path'),
        headers: _headers(auth: auth),
        body: jsonEncode(body),
      ),
      requestBody: body,
      timeout: timeout,
    );
  }

  Future<ApiEnvelope> put(String path, Map<String, dynamic> body, {bool auth = true}) {
    return _send(
      'PUT',
      path,
      () => http.put(
        Uri.parse('${rootFor(path)}$path'),
        headers: _headers(auth: auth),
        body: jsonEncode(body),
      ),
      requestBody: body,
    );
  }

  Future<ApiEnvelope> get(String path, {bool auth = true}) {
    return _send(
      'GET',
      path,
      () => http.get(
        Uri.parse('${rootFor(path)}$path'),
        headers: _headers(auth: auth),
      ),
    );
  }

  Future<ApiEnvelope> delete(String path, {bool auth = true}) {
    return _send(
      'DELETE',
      path,
      () => http.delete(
        Uri.parse('${rootFor(path)}$path'),
        headers: _headers(auth: auth),
      ),
    );
  }

  Future<ApiEnvelope> postMultipart(
    String path,
    List<int> bytes, {
    String filename = 'upload.bin',
    String fieldName = 'file',
    bool auth = true,
  }) {
    return _send(
      'POST',
      path,
      () async {
        final req = http.MultipartRequest('POST', Uri.parse('${rootFor(path)}$path'));
        if (auth && accessToken != null && accessToken!.isNotEmpty) {
          req.headers['Authorization'] = 'Bearer $accessToken';
        }
        req.files.add(http.MultipartFile.fromBytes(fieldName, bytes, filename: filename));
        final streamed = await req.send();
        return http.Response.fromStream(streamed);
      },
      requestBody: {'field': fieldName, 'filename': filename, 'bytes': bytes.length},
    );
  }

  Future<ApiEnvelope> _send(
    String method,
    String path,
    Future<http.Response> Function() send, {
    Object? requestBody,
    Duration? timeout,
  }) async {
    final url = '${rootFor(path)}$path';
    final to = timeout ?? const Duration(seconds: 12);
    try {
      final res = await send().timeout(to);
      if (_shouldTryRefresh(path, res)) {
        final ok = await _refreshTokens();
        if (ok) {
          final retry = await send().timeout(to);
          return _parse(method, url, retry, requestBody: requestBody);
        }
      }
      return _parse(method, url, res, requestBody: requestBody);
    } catch (e, st) {
      _logApiError(method, url, error: e, stack: st, requestBody: requestBody);
      return ApiEnvelope(code: 0, msg: humanizeApiError(e.toString(), url: url));
    }
  }

  static bool _isAuthExemptPath(String path) {
    final p = path.split('?').first;
    return p == '/auth/login' ||
        p == '/auth/refresh' ||
        p == '/auth/oauth/token' ||
        p == '/platform/auth/login';
  }

  bool _shouldTryRefresh(String path, http.Response res) {
    if (_isAuthExemptPath(path)) return false;
    final rt = refreshToken;
    if (rt == null || rt.isEmpty) return false;
    if (res.statusCode == 401) return true;
    try {
      final j = jsonDecode(res.body);
      if (j is Map) {
        final msg = j['msg']?.toString() ?? '';
        if (msg == 'UNAUTHORIZED' || msg == 'TENANT_REQUIRED') return true;
      }
    } catch (_) {}
    return false;
  }

  Future<bool> _refreshTokens() {
    final inflight = _refreshInFlight;
    if (inflight != null) return inflight;
    final fut = _doRefreshTokens();
    _refreshInFlight = fut;
    fut.whenComplete(() {
      if (identical(_refreshInFlight, fut)) _refreshInFlight = null;
    });
    return fut;
  }

  Future<bool> _doRefreshTokens() async {
    final rt = refreshToken;
    if (rt == null || rt.isEmpty) {
      await _failSession();
      return false;
    }
    final path = '/auth/refresh';
    final url = '${rootFor(path)}$path';
    try {
      final res = await http
          .post(
            Uri.parse(url),
            headers: const {'Content-Type': 'application/json'},
            body: jsonEncode({'refresh_token': rt}),
          )
          .timeout(const Duration(seconds: 12));
      ApiEnvelope env;
      try {
        final j = jsonDecode(res.body);
        env = j is Map<String, dynamic>
            ? ApiEnvelope.fromJson(j)
            : ApiEnvelope(code: 0, msg: 'HTTP_${res.statusCode}');
      } catch (_) {
        env = ApiEnvelope(code: 0, msg: 'HTTP_${res.statusCode}');
      }
      if (!env.ok || env.data is! Map) {
        _logApiError('POST', url, status: res.statusCode, code: env.code, msg: env.msg, responseBody: res.body);
        await _failSession();
        return false;
      }
      final data = Map<String, dynamic>.from(env.data as Map);
      final access = data['access_token']?.toString() ?? '';
      final refresh = data['refresh_token']?.toString() ?? '';
      if (access.isEmpty) {
        await _failSession();
        return false;
      }
      await saveTokens(access, refresh.isNotEmpty ? refresh : rt);
      return true;
    } catch (e, st) {
      _logApiError('POST', url, error: e, stack: st, requestBody: {'refresh_token': '***'});
      await _failSession();
      return false;
    }
  }

  Future<void> _failSession() async {
    await clearTokens();
    final cb = onSessionExpired;
    if (cb != null) cb();
  }

  ApiEnvelope _parse(String method, String url, http.Response res, {Object? requestBody}) {
    ApiEnvelope env;
    try {
      final j = jsonDecode(res.body);
      env = j is Map<String, dynamic>
          ? ApiEnvelope.fromJson(j)
          : ApiEnvelope(code: 0, msg: 'HTTP_${res.statusCode}');
    } catch (_) {
      env = ApiEnvelope(code: 0, msg: 'HTTP_${res.statusCode}');
    }
    if (!env.ok) {
      env = ApiEnvelope(
        code: env.code,
        msg: humanizeApiError(env.msg, url: url),
        data: env.data,
      );
    }
    final httpBad = res.statusCode < 200 || res.statusCode >= 300;
    if (httpBad || !env.ok) {
      _logApiError(
        method,
        url,
        status: res.statusCode,
        code: env.code,
        msg: env.msg,
        responseBody: res.body,
        requestBody: requestBody,
      );
    }
    return env;
  }

  static const int _logBodyLimit = 4000;

  static void _logApiError(
    String method,
    String url, {
    int? status,
    int? code,
    String? msg,
    String? responseBody,
    Object? requestBody,
    Object? error,
    StackTrace? stack,
  }) {
    final line = StringBuffer('[API ERROR] $method $url');
    if (status != null) line.write(' HTTP $status');
    if (code != null) line.write(' code=$code');
    if (msg != null && msg.isNotEmpty) line.write(' msg=$msg');
    if (error != null) line.write(' exception=$error');
    debugPrint(line.toString());
    if (requestBody != null) {
      debugPrint('[API ERROR] request: ${_clipJson(_redact(requestBody))}');
    }
    if (responseBody != null && responseBody.isNotEmpty) {
      debugPrint('[API ERROR] response: ${_clip(responseBody)}');
    }
    if (kDebugMode && stack != null) {
      debugPrint('[API ERROR] $stack');
    }
  }

  static Object? _redact(Object? body) {
    if (body is Map) {
      return body.map((k, v) {
        final key = k.toString().toLowerCase();
        if (key.contains('password') || key.contains('token') || key.contains('secret')) {
          return MapEntry(k, '***');
        }
        return MapEntry(k, v);
      });
    }
    return body;
  }

  static String _clipJson(Object? value) {
    try {
      return _clip(jsonEncode(value));
    } catch (_) {
      return _clip(value.toString());
    }
  }

  static String _clip(String s) {
    if (s.length <= _logBodyLimit) return s;
    return '${s.substring(0, _logBodyLimit)}…(${s.length} chars)';
  }

  static List<dynamic> listOf(dynamic data) {
    if (data is Map) return (data['list'] as List?) ?? [];
    if (data is List) return data;
    return [];
  }
}
