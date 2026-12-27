import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';
import 'package:kfcis_atm/app/startup_failure_app.dart';
import 'package:kfcis_atm/main.dart' as application;

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  testWidgets('Development Android starts without creating an HTTP client', (
    tester,
  ) async {
    final originalErrorBuilder = ErrorWidget.builder;
    addTearDown(() => ErrorWidget.builder = originalErrorBuilder);
    expect(appFlavor, 'development');
    var httpClientsCreated = 0;
    await HttpOverrides.runZoned(
      () async {
        application.main();
        await tester.pumpAndSettle();
        expect(
          find.text('Fondasi aplikasi KFCIS — Development'),
          findsOneWidget,
        );
        expect(find.byType(StartupFailureApp), findsNothing);
        expect(tester.takeException(), isNull);
      },
      createHttpClient: (_) {
        httpClientsCreated++;
        throw StateError('Network access is outside the foundation scope.');
      },
    );
    expect(httpClientsCreated, 0);
  });
}
