enum AppEnvironment { development, production }

/// Public build configuration; credentials never belong in this object.
final class AppConfig {
  const AppConfig._(this.environment, this.apiBaseUrl);

  factory AppConfig.fromFlavor(String? flavor) => switch (flavor) {
    'development' => AppConfig._(
      AppEnvironment.development,
      Uri.parse('https://api-dev.kfcis.org/api/v1'),
    ),
    'production' => AppConfig._(
      AppEnvironment.production,
      Uri.parse('https://api.kfcis.org/api/v1'),
    ),
    _ => throw const AppConfigurationException(),
  };

  final AppEnvironment environment;
  final Uri apiBaseUrl;

  String get displayName => switch (environment) {
    AppEnvironment.development => 'ATM KFCIS Dev',
    AppEnvironment.production => 'ATM Koperasi KFCIS',
  };

  String get environmentLabel => switch (environment) {
    AppEnvironment.development => 'Development',
    AppEnvironment.production => 'Production',
  };
}

/// The rejected value is deliberately omitted from diagnostics.
final class AppConfigurationException implements Exception {
  const AppConfigurationException();

  @override
  String toString() => 'Konfigurasi lingkungan aplikasi tidak valid.';
}
