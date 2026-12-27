import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:kfcis_atm/core/config/app_config.dart';

/// Bootstrap must supply a validated configuration for this application scope.
final appConfigProvider = Provider<AppConfig>((ref) {
  throw StateError('Application configuration has not been initialized.');
});
