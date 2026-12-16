import 'package:flutter/foundation.dart';

import 'api_client.dart';

/// Display labels for carrier scan codes — permanently 板码.
class CarrierCodeLabels extends ChangeNotifier {
  CarrierCodeLabels(this.api);

  final ApiClient api;

  /// Always board (sys_setting may still send unit; ignored).
  String unit = 'board';

  String get code => '板码';
  String get short => '板';
  String get manageTitle => '板码管理';
  String get splitVerb => '分板';

  bool _loaded = false;

  Future<void> load({bool force = false}) async {
    if (_loaded && !force) return;
    try {
      await api.get('/system/settings');
      unit = 'board';
      _loaded = true;
      notifyListeners();
    } catch (_) {
      /* keep default board */
    }
  }

  void reset() {
    unit = 'board';
    _loaded = false;
    notifyListeners();
  }
}
