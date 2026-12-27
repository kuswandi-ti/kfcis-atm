import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:kfcis_atm/app/app_config_provider.dart';
import 'package:kfcis_atm/app/app_router.dart';
import 'package:kfcis_atm/app/bootstrap.dart';
import 'package:kfcis_atm/app/startup_failure_app.dart';
import 'package:kfcis_atm/core/config/app_config.dart';
import 'package:kfcis_atm/core/theme/app_colors.dart';
import 'package:kfcis_atm/core/theme/app_typography.dart';
import 'package:kfcis_atm/main.dart' as application;
import 'package:material_ui/material_ui.dart';

void main() {
  testWidgets(
    'system brightness selects approved themes without changing route or configuration',
    (tester) async {
      tester.platformDispatcher.platformBrightnessTestValue = Brightness.light;
      addTearDown(tester.platformDispatcher.clearPlatformBrightnessTestValue);
      await tester.pumpWidget(createApplication(flavor: 'development'));
      await tester.pumpAndSettle();
      final app = tester.widget<MaterialApp>(find.byType(MaterialApp));
      expect(app.themeMode, ThemeMode.system);
      var context = tester.element(
        find.textContaining('Fondasi aplikasi KFCIS'),
      );
      expect(AppColors.of(context).primary, AppColors.light.primary);
      expect(
        Theme.of(context).textTheme.bodyMedium?.fontFamily,
        AppTypography.fontFamily,
      );
      tester.platformDispatcher.platformBrightnessTestValue = Brightness.dark;
      await tester.pumpAndSettle();
      context = tester.element(find.textContaining('Fondasi aplikasi KFCIS'));
      expect(AppColors.of(context).primary, AppColors.dark.primary);
      expect(
        Theme.of(context).scaffoldBackgroundColor,
        AppColors.dark.background,
      );
      expect(find.text('Fondasi aplikasi KFCIS — Development'), findsOneWidget);
      final container = ProviderScope.containerOf(context);
      expect(
        container
            .read(appRouterProvider)
            .routeInformationProvider
            .value
            .uri
            .path,
        '/',
      );
      expect(
        container.read(appConfigProvider).environment,
        AppEnvironment.development,
      );
      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'bundled Poppins redistribution license is registered at startup',
    (tester) async {
      final originalErrorBuilder = ErrorWidget.builder;
      addTearDown(() => ErrorWidget.builder = originalErrorBuilder);
      application.main();
      await tester.pumpAndSettle();
      final license = await tester.runAsync(
        () => LicenseRegistry.licenses.firstWhere(
          (entry) => entry.packages.contains('Poppins'),
        ),
      );
      final text = license!.paragraphs
          .map((paragraph) => paragraph.text)
          .join('\n');
      expect(text, contains('SIL OPEN FONT LICENSE'));
      expect(text, contains('Copyright 2020 The Poppins Project Authors'));
    },
  );

  for (final hasMaterialApp in [true, false]) {
    testWidgets('render failure is safe with MaterialApp=$hasMaterialApp', (
      tester,
    ) async {
      final originalErrorBuilder = ErrorWidget.builder;
      addTearDown(() => ErrorWidget.builder = originalErrorBuilder);
      application.main();
      final failingWidget = Builder(
        builder: (_) => throw StateError('Synthetic internal diagnostic'),
      );
      await tester.pumpWidget(
        hasMaterialApp ? MaterialApp(home: failingWidget) : failingWidget,
      );
      expect(tester.takeException(), isA<StateError>());
      expect(find.byType(StartupFailureView), findsOneWidget);
      expect(
        find.textContaining('Aplikasi belum dapat dimulai.'),
        findsOneWidget,
      );
      expect(
        find.textContaining('Synthetic internal diagnostic'),
        findsNothing,
      );
    });
  }

  testWidgets('validated configuration reaches the root provider and route', (
    tester,
  ) async {
    await tester.pumpWidget(createApplication(flavor: 'development'));
    await tester.pumpAndSettle();

    final element = tester.element(find.byType(MaterialApp));
    final container = ProviderScope.containerOf(element);
    expect(
      container.read(appConfigProvider).environment,
      AppEnvironment.development,
    );
    final router = container.read(appRouterProvider);
    expect(router.routeInformationProvider.value.uri.path, '/');
    expect(
      router.routerDelegate.currentConfiguration.last.route.name,
      'foundation',
    );
    expect(find.text('Fondasi aplikasi KFCIS — Development'), findsOneWidget);
    expect(
      tester.widget<MaterialApp>(find.byType(MaterialApp)).title,
      'ATM KFCIS Dev',
    );
    expect(tester.takeException(), isNull);
  });

  testWidgets('an unknown route does not expose routing diagnostics', (
    tester,
  ) async {
    await tester.pumpWidget(createApplication(flavor: 'development'));
    await tester.pumpAndSettle();
    final element = tester.element(find.byType(MaterialApp));
    final container = ProviderScope.containerOf(element);
    container.read(appRouterProvider).go('/unsupported');
    await tester.pumpAndSettle();
    expect(find.byType(StartupFailureView), findsOneWidget);
    expect(find.textContaining('/unsupported'), findsNothing);
    expect(find.textContaining('GoException'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  for (final flavor in <String?>[null, '', 'unknown']) {
    testWidgets(
      'invalid startup stays outside the application scope: $flavor',
      (tester) async {
        await tester.pumpWidget(createApplication(flavor: flavor));
        await tester.pumpAndSettle();
        expect(find.byType(StartupFailureApp), findsOneWidget);
        expect(find.byType(ProviderScope), findsNothing);
        expect(
          find.text(
            'Aplikasi belum dapat dimulai.\n'
            'Silakan tutup dan buka kembali aplikasi.',
          ),
          findsOneWidget,
        );
        expect(find.textContaining('StackTrace'), findsNothing);
        expect(find.textContaining('https://'), findsNothing);
        expect(tester.takeException(), isNull);
      },
    );
  }

  testWidgets('technical startup remains readable on a narrow scaled display', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(320, 640);
    tester.view.devicePixelRatio = 1;
    tester.platformDispatcher.textScaleFactorTestValue = 2;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);
    addTearDown(tester.platformDispatcher.clearTextScaleFactorTestValue);
    await tester.pumpWidget(createApplication(flavor: 'development'));
    await tester.pumpAndSettle();
    expect(find.text('Fondasi aplikasi KFCIS — Development'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });
}
