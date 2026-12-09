import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:provider/provider.dart';

import '../../core/api_client.dart';
import '../../core/auth_state.dart';
import '../../core/carrier_code_labels.dart';
import '../../core/debug_demo_accounts.dart';
import '../../core/notify_service.dart';

class LoginPage extends StatefulWidget {
  const LoginPage({super.key});

  @override
  State<LoginPage> createState() => _LoginPageState();
}

class _LoginPageState extends State<LoginPage> {
  late final TextEditingController _login;
  late final TextEditingController _password;
  late final TextEditingController _host;
  late final TextEditingController _port;
  late final TextEditingController _mesHost;
  late final TextEditingController _mesPort;
  String _scheme = 'http';
  String _mesScheme = 'http';
  bool _mesAuto = true;
  String _selectedDemoLogin = 'admin';
  String _savedBaseHint = '';
  String _savedMesHint = '';
  bool _serverFilled = false;

  @override
  void initState() {
    super.initState();
    final initial = showDebugDemoAccounts
        ? kDebugDemoAccounts.firstWhere((a) => a.login == 'admin', orElse: () => kDebugDemoAccounts.first)
        : null;
    _selectedDemoLogin = initial?.login ?? 'admin';
    _login = TextEditingController(text: initial?.login ?? 'admin');
    _password = TextEditingController(text: DebugDemoAccount.password);
    _host = TextEditingController();
    _port = TextEditingController(text: '80');
    _mesHost = TextEditingController();
    _mesPort = TextEditingController(text: '18081');
    WidgetsBinding.instance.addPostFrameCallback((_) => _fillServerFromApi(force: false));
  }

  void _applyParts(({String scheme, String host, String port}) parts) {
    _scheme = parts.scheme;
    _host.text = parts.host;
    _port.text = parts.port;
  }

  void _applyMesParts(({String scheme, String host, String port}) parts) {
    _mesScheme = parts.scheme;
    _mesHost.text = parts.host;
    _mesPort.text = parts.port;
  }

  void _fillServerFromApi({required bool force}) {
    if (!mounted) return;
    if (_serverFilled && !force) return;
    final api = context.read<AuthState>().api;
    _applyParts(splitApiHostPort(api.baseUrl));
    _mesAuto = !api.hasExplicitMesBase;
    if (api.hasExplicitMesBase) {
      _applyMesParts(splitApiHostPort(api.mesBaseUrl));
    } else {
      _applyMesParts(splitApiHostPort(ApiClient.deriveMesBaseUrl(api.baseUrl)));
    }
    _serverFilled = true;
    setState(() {
      _savedBaseHint = api.baseUrl;
      _savedMesHint = api.hasExplicitMesBase ? api.mesBaseUrl : '自动：${api.mesBaseUrl}';
    });
  }

  String get _serverRaw => joinApiHostPort(_host.text, _port.text, scheme: _scheme);

  String get _mesServerRaw =>
      joinApiHostPort(_mesHost.text, _mesPort.text, scheme: _mesScheme);

  void _onSchemeChanged(Set<String> next) {
    if (next.isEmpty) return;
    final nextScheme = next.first;
    final prevDefault = '${defaultPortForScheme(_scheme)}';
    final nextDefault = '${defaultPortForScheme(nextScheme)}';
    setState(() {
      _scheme = nextScheme;
      if (_port.text.trim().isEmpty || _port.text.trim() == prevDefault) {
        _port.text = nextDefault;
      }
    });
  }

  @override
  void dispose() {
    _login.dispose();
    _password.dispose();
    _host.dispose();
    _port.dispose();
    _mesHost.dispose();
    _mesPort.dispose();
    super.dispose();
  }

  void _applyDemoAccount(DebugDemoAccount acc) {
    setState(() {
      _selectedDemoLogin = acc.login;
      _login.text = acc.login;
      _password.text = DebugDemoAccount.password;
    });
  }

  Future<void> _persistServers() async {
    final api = context.read<AuthState>().api;
    await api.setBaseUrl(_serverRaw);
    if (_mesAuto) {
      await api.setMesBaseUrl('');
    } else {
      await api.setMesBaseUrl(_mesServerRaw);
    }
  }

  Future<void> _applyServer() async {
    await _persistServers();
    if (!mounted) return;
    final api = context.read<AuthState>().api;
    setState(() {
      _applyParts(splitApiHostPort(api.baseUrl));
      if (api.hasExplicitMesBase) {
        _applyMesParts(splitApiHostPort(api.mesBaseUrl));
      } else {
        _applyMesParts(splitApiHostPort(ApiClient.deriveMesBaseUrl(api.baseUrl)));
      }
      _savedBaseHint = api.baseUrl;
      _savedMesHint = api.hasExplicitMesBase ? api.mesBaseUrl : '自动：${api.mesBaseUrl}';
    });
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text('已保存：ERP ${api.baseUrl}\nMES ${api.mesBaseUrl}')),
    );
  }

  Future<void> _submit() async {
    final auth = context.read<AuthState>();
    await _persistServers();
    if (!mounted) return;
    setState(() {
      _applyParts(splitApiHostPort(auth.api.baseUrl));
      _savedBaseHint = auth.api.baseUrl;
      _savedMesHint =
          auth.api.hasExplicitMesBase ? auth.api.mesBaseUrl : '自动：${auth.api.mesBaseUrl}';
    });
    final ok = await auth.login(_login.text.trim(), _password.text);
    if (!ok && mounted) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(humanizeApiError(auth.error, url: auth.api.baseUrl))),
      );
      return;
    }
    if (ok && mounted) {
      await context.read<CarrierCodeLabels>().load(force: true);
      await context.read<NotifyService>().start();
    }
  }

  Future<void> _loginAsDemo(DebugDemoAccount acc) async {
    _applyDemoAccount(acc);
    await _submit();
  }

  Future<void> _oauthStub() async {
    final auth = context.read<AuthState>();
    await _persistServers();
    if (!mounted) return;
    final ok = await auth.loginWithOAuth(provider: 'wechat', code: 'stub');
    if (!mounted) return;
    if (!ok) {
      final msg = auth.error == 'OAUTH_NOT_CONFIGURED' || auth.error.contains('OAUTH')
          ? '第三方登录暂未开通'
          : humanizeApiError(auth.error, url: auth.api.baseUrl);
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(msg)));
      return;
    }
    await context.read<CarrierCodeLabels>().load(force: true);
    await context.read<NotifyService>().start();
  }

  @override
  Widget build(BuildContext context) {
    final loading = context.watch<AuthState>().loading;
    final portHint = _scheme == 'https' ? '443' : '80';
    return Scaffold(
      body: SafeArea(
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 400),
            child: SingleChildScrollView(
              padding: const EdgeInsets.all(24),
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Text('员工端', style: Theme.of(context).textTheme.headlineMedium),
                  const SizedBox(height: 8),
                  Text(
                    '登录后按角色展示作业步骤 · client_type=mobile',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                  const SizedBox(height: 4),
                  Text(
                    '现场功能需同时可达 ERP 与 MES（默认同主机 :18080 / :18081）',
                    style: Theme.of(context).textTheme.bodySmall?.copyWith(color: Colors.blueGrey),
                  ),
                  const SizedBox(height: 16),
                  SegmentedButton<String>(
                    segments: const [
                      ButtonSegment(value: 'http', label: Text('http')),
                      ButtonSegment(value: 'https', label: Text('https')),
                    ],
                    selected: {_scheme},
                    onSelectionChanged: loading ? null : _onSchemeChanged,
                  ),
                  const SizedBox(height: 12),
                  Text('ERP 后台', style: Theme.of(context).textTheme.titleSmall),
                  const SizedBox(height: 8),
                  Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(
                        flex: 3,
                        child: TextField(
                          controller: _host,
                          keyboardType: TextInputType.url,
                          autocorrect: false,
                          enableSuggestions: false,
                          decoration: InputDecoration(
                            labelText: '主机',
                            hintText: '192.168.1.100',
                            helperText: _savedBaseHint.isEmpty ? '模拟器可用 10.0.2.2' : _savedBaseHint,
                            helperMaxLines: 2,
                            border: const OutlineInputBorder(),
                          ),
                        ),
                      ),
                      const SizedBox(width: 8),
                      Expanded(
                        flex: 2,
                        child: TextField(
                          controller: _port,
                          keyboardType: TextInputType.number,
                          inputFormatters: [FilteringTextInputFormatter.digitsOnly],
                          decoration: InputDecoration(
                            labelText: '端口',
                            hintText: portHint,
                            helperText: '空则 $portHint',
                            border: const OutlineInputBorder(),
                          ),
                        ),
                      ),
                      IconButton(
                        tooltip: '保存地址',
                        onPressed: loading ? null : _applyServer,
                        icon: const Icon(Icons.save_outlined),
                      ),
                    ],
                  ),
                  const SizedBox(height: 8),
                  SwitchListTile(
                    contentPadding: EdgeInsets.zero,
                    title: const Text('MES 地址自动推导'),
                    subtitle: Text(_mesAuto ? _savedMesHint : '手动指定 mes-api'),
                    value: _mesAuto,
                    onChanged: loading
                        ? null
                        : (v) {
                            setState(() {
                              _mesAuto = v;
                              if (v) {
                                final derived = ApiClient.deriveMesBaseUrl(
                                  joinApiHostPort(_host.text, _port.text, scheme: _scheme),
                                );
                                _applyMesParts(splitApiHostPort(derived));
                                _savedMesHint = '自动：$derived';
                              }
                            });
                          },
                  ),
                  if (!_mesAuto) ...[
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Expanded(
                          flex: 3,
                          child: TextField(
                            controller: _mesHost,
                            keyboardType: TextInputType.url,
                            autocorrect: false,
                            enableSuggestions: false,
                            decoration: InputDecoration(
                              labelText: 'MES 主机',
                              helperText: _savedMesHint,
                              helperMaxLines: 2,
                              border: const OutlineInputBorder(),
                            ),
                          ),
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          flex: 2,
                          child: TextField(
                            controller: _mesPort,
                            keyboardType: TextInputType.number,
                            inputFormatters: [FilteringTextInputFormatter.digitsOnly],
                            decoration: const InputDecoration(
                              labelText: 'MES 端口',
                              hintText: '18081',
                              border: OutlineInputBorder(),
                            ),
                          ),
                        ),
                      ],
                    ),
                  ],
                  if (showDebugDemoAccounts) ...[
                    const SizedBox(height: 20),
                    Card(
                      margin: EdgeInsets.zero,
                      child: Padding(
                        padding: const EdgeInsets.fromLTRB(12, 12, 12, 8),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            Text(
                              '调试账号（密码均为 admin123）',
                              style: Theme.of(context).textTheme.titleSmall,
                            ),
                            const SizedBox(height: 10),
                            DropdownButtonFormField<String>(
                              isExpanded: true,
                              initialValue: _selectedDemoLogin,
                              decoration: const InputDecoration(
                                labelText: '选择角色用户',
                                border: OutlineInputBorder(),
                                isDense: true,
                              ),
                              items: [
                                for (final a in kDebugDemoAccounts)
                                  DropdownMenuItem(
                                    value: a.login,
                                    child: Text(a.menuLabel, overflow: TextOverflow.ellipsis),
                                  ),
                              ],
                              onChanged: loading
                                  ? null
                                  : (v) {
                                      if (v == null) return;
                                      final acc = kDebugDemoAccounts.firstWhere((e) => e.login == v);
                                      _applyDemoAccount(acc);
                                    },
                            ),
                            const SizedBox(height: 8),
                            FilledButton.tonal(
                              onPressed: loading
                                  ? null
                                  : () {
                                      final acc = kDebugDemoAccounts.firstWhere(
                                        (e) => e.login == _selectedDemoLogin,
                                        orElse: () => kDebugDemoAccounts.first,
                                      );
                                      _loginAsDemo(acc);
                                    },
                              child: const Text('用所选账号登录'),
                            ),
                          ],
                        ),
                      ),
                    ),
                  ],
                  const SizedBox(height: 20),
                  TextField(
                    controller: _login,
                    decoration: const InputDecoration(labelText: '用户名'),
                    onChanged: (_) {
                      if (showDebugDemoAccounts &&
                          kDebugDemoAccounts.any((a) => a.login == _login.text.trim())) {
                        setState(() => _selectedDemoLogin = _login.text.trim());
                      }
                    },
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: _password,
                    obscureText: true,
                    decoration: const InputDecoration(labelText: '密码'),
                  ),
                  const SizedBox(height: 20),
                  FilledButton(
                    onPressed: loading ? null : _submit,
                    child: loading
                        ? const SizedBox(height: 20, width: 20, child: CircularProgressIndicator(strokeWidth: 2))
                        : const Text('账号登录'),
                  ),
                  const SizedBox(height: 12),
                  OutlinedButton.icon(
                    onPressed: loading ? null : _oauthStub,
                    icon: const Icon(Icons.chat_bubble_outline),
                    label: const Text('第三方登录'),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
