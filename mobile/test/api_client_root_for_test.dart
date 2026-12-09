import 'package:flutter_test/flutter_test.dart';
import 'package:erp_employee/core/api_client.dart';

void main() {
  const erp = 'http://10.0.2.2:18080/api/v1';
  const mes = 'http://10.0.2.2:18081/api/v1';

  group('deriveMesBaseUrl', () {
    test('18080 maps to 18081', () {
      expect(ApiClient.deriveMesBaseUrl(erp), mes);
    });

    test('other ports use port+1', () {
      expect(
        ApiClient.deriveMesBaseUrl('http://192.168.1.9:8080/api/v1'),
        'http://192.168.1.9:8081/api/v1',
      );
    });
  });

  group('rootFor routing', () {
    late ApiClient api;

    setUp(() {
      api = ApiClient(baseUrl: erp);
    });

    test('auth and payroll stay on ERP', () {
      expect(api.rootFor('/auth/login'), erp);
      expect(api.rootFor('/auth/me'), erp);
      expect(api.rootFor('/payroll/sheets'), erp);
      expect(api.rootFor('/hr/leave-requests'), erp);
      expect(api.rootFor('/inventory/balances'), erp);
    });

    test('production plan exceptions stay on ERP', () {
      expect(api.rootFor('/production/tasks'), erp);
      expect(api.rootFor('/production/tasks/1'), erp);
      expect(api.rootFor('/production/boms'), erp);
      expect(api.rootFor('/production/requisitions'), erp);
    });

    test('field execution goes to MES', () {
      expect(api.rootFor('/production/piecework-summaries/mine'), mes);
      expect(api.rootFor('/production/dispatches'), mes);
      expect(api.rootFor('/purchase/weigh-tickets'), mes);
      expect(api.rootFor('/purchase/trace-batch-codes/generate'), mes);
      expect(api.rootFor('/inventory/box-codes'), mes);
    });

    test('explicit MES_BASE overrides derivation', () {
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

    test('connection refused on mes port', () {
      expect(
        humanizeApiError('SocketException: Connection refused', url: '$mes/x'),
        contains('MES'),
      );
    });
  });
}
