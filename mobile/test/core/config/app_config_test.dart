import 'package:flutter_test/flutter_test.dart';
import 'package:kfcis_atm/core/config/app_config.dart';

void main() {
  test('development selects its approved public configuration', () {
    final config = AppConfig.fromFlavor('development');
    expect(config.environment, AppEnvironment.development);
    expect(config.apiBaseUrl, Uri.parse('https://api-dev.kfcis.org/api/v1'));
    expect(config.displayName, 'ATM KFCIS Dev');
    expect(config.environmentLabel, 'Development');
  });

  test('production has a separate approved URL without contacting it', () {
    final config = AppConfig.fromFlavor('production');
    expect(config.environment, AppEnvironment.production);
    expect(config.apiBaseUrl, Uri.parse('https://api.kfcis.org/api/v1'));
    expect(config.displayName, 'ATM Koperasi KFCIS');
    expect(config.environmentLabel, 'Production');
  });

  for (final flavor in <String?>[
    null,
    '',
    'Development',
    ' development ',
    'unknown',
    'https://example.invalid/api/v1',
  ]) {
    test('missing or unsupported flavor is rejected: $flavor', () {
      expect(
        () => AppConfig.fromFlavor(flavor),
        throwsA(isA<AppConfigurationException>()),
      );
    });
  }

  test('configuration errors disclose no rejected value or diagnostics', () {
    const exception = AppConfigurationException();
    expect(
      exception.toString(),
      'Konfigurasi lingkungan aplikasi tidak valid.',
    );
  });
}
