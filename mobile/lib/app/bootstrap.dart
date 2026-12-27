import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:kfcis_atm/app/app_config_provider.dart';
import 'package:kfcis_atm/app/kfcis_app.dart';
import 'package:kfcis_atm/app/startup_failure_app.dart';
import 'package:kfcis_atm/core/config/app_config.dart';
import 'package:material_ui/material_ui.dart';

/// Constructs the application without performing network or storage operations.
Widget createApplication({String? flavor = appFlavor}) {
  try {
    final config = AppConfig.fromFlavor(flavor);
    return ProviderScope(
      overrides: [appConfigProvider.overrideWithValue(config)],
      child: const KfcisApp(),
    );
  } catch (_) {
    return const StartupFailureApp();
  }
}

void bootstrap() {
  WidgetsFlutterBinding.ensureInitialized();
  LicenseRegistry.addLicense(() async* {
    final license = await rootBundle.loadString('assets/fonts/OFL.txt');
    yield LicenseEntryWithLineBreaks(const ['Poppins'], license);
  });
  // Rendering failures must not put the framework's diagnostic text on screen.
  ErrorWidget.builder = (_) => const StartupFailureView();
  runApp(createApplication());
}
