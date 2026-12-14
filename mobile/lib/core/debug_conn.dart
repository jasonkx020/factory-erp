import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;

import 'api_client.dart';

/// Debug 专用：把 API / 数据库探活 / MQTT 连接配置打到控制台，方便现场联调。
void debugConnLog(String message) {
  if (!kDebugMode) return;
  debugPrint('[ERP-CONN] $message');
}

String _maskSecret(String? raw) {
  final s = (raw ?? '').trim();
  if (s.isEmpty) return '(empty)';
  if (s.length <= 4) return '****';
  return '${s.substring(0, 2)}***${s.substring(s.length - 2)}';
}

/// 启动时打印客户端 API 配置，并请求 `/health` 看服务端库是否可达。
Future<void> debugDumpStartupConn(ApiClient api) async {
  if (!kDebugMode) return;
  debugConnLog('======== connection config (debug) ========');
  debugConnLog('API_BASE (define) : ${kApiBaseDefine.trim().isEmpty ? '(unset)' : kApiBaseDefine}');
  debugConnLog('MES_BASE (define) : ${kMesBaseDefine.trim().isEmpty ? '(unset → same as API)' : kMesBaseDefine}');
  debugConnLog('API_BASE (active) : ${api.baseUrl}');
  debugConnLog('MES_BASE (active) : ${api.mesBaseUrl}');
  debugConnLog('MES explicit      : ${api.hasExplicitMesBase}');
  debugConnLog('has access_token  : ${api.accessToken != null && api.accessToken!.isNotEmpty}');
  await debugProbeServerDb(api);
  debugConnLog('===========================================');
}

/// 探活服务端数据库（/health：driver + db up/down），客户端本身不直连库。
Future<void> debugProbeServerDb(ApiClient api) async {
  if (!kDebugMode) return;
  final uri = Uri.tryParse('${api.baseUrl}/health');
  if (uri == null) {
    debugConnLog('DB probe          : invalid health url');
    return;
  }
  try {
    final res = await http.get(uri).timeout(const Duration(seconds: 5));
    final body = res.body;
    Map<String, dynamic>? data;
    try {
      final j = jsonDecode(body);
      if (j is Map && j['data'] is Map) {
        data = Map<String, dynamic>.from(j['data'] as Map);
      } else if (j is Map) {
        data = Map<String, dynamic>.from(j);
      }
    } catch (_) {}
    if (data != null) {
      debugConnLog('DB /health HTTP   : ${res.statusCode}');
      debugConnLog('DB status         : ${data['db'] ?? '-'}');
      debugConnLog('DB driver         : ${data['driver'] ?? '-'}');
      debugConnLog('server status     : ${data['status'] ?? '-'}');
      debugConnLog('server_time       : ${data['server_time'] ?? '-'}');
    } else {
      debugConnLog('DB /health HTTP   : ${res.statusCode} body=$body');
    }
  } catch (e) {
    debugConnLog('DB /health failed : $e');
  }
}

/// 打印 MQTT 下发的连接参数（密码脱敏）。
void debugDumpMqttConn(Map<String, dynamic> mqtt, {String? status}) {
  if (!kDebugMode) return;
  debugConnLog('-------- MQTT connect --------');
  if (status != null) debugConnLog('status            : $status');
  debugConnLog('enabled           : ${mqtt['enabled']}');
  debugConnLog('broker_url        : ${mqtt['broker_url']}');
  debugConnLog('ws_url            : ${mqtt['ws_url'] ?? '-'}');
  debugConnLog('client_id         : ${mqtt['client_id']}');
  debugConnLog('username          : ${mqtt['username']}');
  debugConnLog('password          : ${_maskSecret(mqtt['password']?.toString())}');
  debugConnLog('keep_alive_sec    : ${mqtt['keep_alive_seconds']}');
  debugConnLog('token_ttl_sec     : ${mqtt['token_ttl_seconds'] ?? '-'}');
  final topics = mqtt['subscribe_topics'];
  if (topics is List) {
    debugConnLog('subscribe_topics  : ${topics.join(', ')}');
  } else {
    debugConnLog('subscribe_topics  : $topics');
  }
  debugConnLog('------------------------------');
}
