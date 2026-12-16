import 'package:flutter_test/flutter_test.dart';
import 'package:erp_employee/core/api_client.dart';

void main() {
  const erp = 'http://10.0.2.2:18080/api/v1';

  group('deriveMesBaseUrl', () {
    test('defaults to same single-port base', () {
      expect(ApiClient.deriveMesBaseUrl(erp), erp);
    });
  });

  group('rootFor routing', () {
    late ApiClient api;

    setUp(() {
      api = ApiClient(baseUrl: erp);
    });

    test('single port: all paths stay on API_BASE', () {
      expect(api.rootFor('/auth/login'), erp);
      expect(api.rootFor('/auth/me'), erp);
      expect(api.rootFor('/payroll/sheets'), erp);
      expect(api.rootFor('/production/piecework-summaries/mine'), erp);
      expect(api.rootFor('/purchase/weigh-tickets'), erp);
      expect(api.rootFor('/inventory/board-codes'), erp);
      expect(api.hasExplicitMesBase, isFalse);
    });

    test('explicit MES_BASE still splits field routes', () {
      const custom = 'http://mes.local:19081/api/v1';
      final c = ApiClient(baseUrl: erp, mesBaseUrl: custom);
      expect(c.mesBaseUrl, custom);
      expect(c.rootFor('/purchase/weigh-tickets'), custom);
      expect(c.rootFor('/payroll/sheets'), erp);
      expect(c.hasExplicitMesBase, isTrue);
    });
  });

  group('humanizeApiError', () {
    test('WRONG_SERVICE', () {
      expect(
        humanizeApiError('WRONG_SERVICE:expected mes'),
        contains('错误的服务'),
      );
    });

    test('connection refused', () {
      expect(
        humanizeApiError('SocketException: Connection refused', url: '$erp/x'),
        contains('API_BASE'),
      );
    });
  });
}
