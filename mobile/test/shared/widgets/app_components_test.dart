import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/rendering.dart' show RenderRepaintBoundary;
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter/services.dart';
import 'package:kfcis_atm/core/theme/app_colors.dart';
import 'package:kfcis_atm/shared/widgets/app_button.dart';
import 'package:kfcis_atm/shared/widgets/app_card.dart';
import 'package:kfcis_atm/shared/widgets/app_feedback.dart';
import 'package:kfcis_atm/shared/widgets/app_information.dart';
import 'package:kfcis_atm/shared/widgets/app_list_item.dart';
import 'package:kfcis_atm/shared/widgets/app_navigation.dart';
import 'package:kfcis_atm/shared/widgets/app_otp_input.dart';
import 'package:kfcis_atm/shared/widgets/app_text_field.dart';
import 'package:material_ui/material_ui.dart';

import 'design_system_fixture.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(loadPoppins);

  for (final brightness in Brightness.values) {
    testWidgets(
      'Review scene renders with accessibility evidence: $brightness',
      (tester) async {
        const key = ValueKey('review-boundary');
        await pumpComponent(
          tester,
          Builder(
            builder: (context) => RepaintBoundary(
              key: key,
              child: ColoredBox(
                color: AppColors.of(context).background,
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: reviewScene(),
                ),
              ),
            ),
          ),
          brightness: brightness,
          size: const Size(360, 1400),
        );
        await tester.pump(const Duration(milliseconds: 300));
        expect(tester.takeException(), isNull);
        // Review artifacts are diagnostic outputs, never an invented golden baseline.
        final boundary = tester.renderObject<RenderRepaintBoundary>(
          find.byKey(key),
        );
        await tester.runAsync(() async {
          final image = await boundary.toImage();
          try {
            final png = await image.toByteData(format: ui.ImageByteFormat.png);
            final directory = Directory('build/t-04-13-review');
            await directory.create(recursive: true);
            await File('${directory.path}/components-${brightness.name}.png')
                .writeAsBytes(png!.buffer.asUint8List());
          } finally {
            image.dispose();
          }
        });
        await expectLater(tester, meetsGuideline(labeledTapTargetGuideline));
        await expectLater(tester, meetsGuideline(androidTapTargetGuideline));
        verifyResolvedTextContrast(tester);
      },
    );

    for (final size in [
      const Size(320, 640),
      const Size(360, 800),
      const Size(600, 960),
    ]) {
      for (final scale in [1.0, 1.3, 2.0]) {
        testWidgets(
          'All approved component patterns fit $brightness $size scale $scale',
          (tester) async {
            await pumpComponent(
              tester,
              allComponents(),
              brightness: brightness,
              size: size,
              scale: scale,
            );
            expect(tester.takeException(), isNull);
            expect(find.text('Simpanan Sukarela'), findsOneWidget);
            expect(find.text('Simpanan Sukarela 2 (SimSuk2)'), findsOneWidget);
            expect(find.byType(AppAmountDisplay), findsWidgets);
            expect(find.byType(AppDetailCard), findsOneWidget);
            await tester.drag(
              find.byType(SingleChildScrollView),
              const Offset(0, -10000),
            );
            await tester.pump();
            expect(tester.takeException(), isNull);
            expect(find.byType(AppBottomNavigationBar), findsOneWidget);
          },
        );
      }
    }

    for (final variant in AppButtonVariant.values) {
      testWidgets(
        'Button $variant $brightness blocks disabled/loading actions and exposes label',
        (tester) async {
          var calls = 0;
          await pumpComponent(
            tester,
            AppButton(
              label: 'Aksi uji',
              onPressed: () => calls++,
              variant: variant,
            ),
            brightness: brightness,
          );
          expect(
            tester.getSize(find.byType(TextButton)).height,
            greaterThanOrEqualTo(48),
          );
          expect(
            tester.getSize(find.byType(TextButton)).width,
            greaterThanOrEqualTo(48),
          );
          final colors = brightness == Brightness.light
              ? AppColors.light
              : AppColors.dark;
          final button = tester.widget<TextButton>(find.byType(TextButton));
          expect(
            button.style!.foregroundColor!.resolve({}),
            variant == AppButtonVariant.primary
                ? colors.onPrimary
                : variant == AppButtonVariant.text &&
                      brightness == Brightness.light
                ? colors.primaryDark
                : colors.primary,
          );
          final decoration =
              tester.widget<Ink>(find.byType(Ink)).decoration! as BoxDecoration;
          expect(
            decoration.color,
            variant == AppButtonVariant.secondary &&
                    brightness == Brightness.light
                ? colors.surface
                : null,
          );
          await tester.tap(find.text('Aksi uji'));
          expect(calls, 1);
          await expectLater(tester, meetsGuideline(labeledTapTargetGuideline));
          await expectLater(tester, meetsGuideline(androidTapTargetGuideline));
          await expectLater(tester, meetsGuideline(textContrastGuideline));
          await tester.sendKeyEvent(LogicalKeyboardKey.tab);
          await tester.pump();
          final side = tester
              .widget<TextButton>(find.byType(TextButton))
              .style!
              .side!
              .resolve({WidgetState.focused});
          expect(side!.width, 1.5);
          expect(
            side.color,
            brightness == Brightness.dark
                ? AppColors.dark.textPrimary
                : AppColors.light.textPrimary,
          );
          await pumpComponent(
            tester,
            AppButton(label: 'Aksi uji', onPressed: null, variant: variant),
            brightness: brightness,
          );
          await tester.tap(find.text('Aksi uji'));
          expect(calls, 1);
          expect(
            tester.widget<TextButton>(find.byType(TextButton)).onPressed,
            isNull,
          );
          await pumpComponent(
            tester,
            AppButton(
              label: 'Aksi uji',
              onPressed: () => calls++,
              variant: variant,
              loading: true,
            ),
            brightness: brightness,
          );
          expect(find.byType(CircularProgressIndicator), findsOneWidget);
          await tester.tap(find.text('Aksi uji'));
          expect(calls, 1);
          expect(
            tester.widget<TextButton>(find.byType(TextButton)).onPressed,
            isNull,
          );
        },
      );
    }

    testWidgets(
      'Input supports focus, caller validation, error removal and preserved values: $brightness',
      (tester) async {
        final controller = TextEditingController();
        final focus = FocusNode();
        final form = GlobalKey<FormState>();
        addTearDown(controller.dispose);
        addTearDown(focus.dispose);
        await pumpComponent(
          tester,
          Form(
            key: form,
            child: AppTextField(
              label: 'Field uji',
              controller: controller,
              focusNode: focus,
              validator: (value) =>
                  value == 'valid' ? null : 'Pesan validasi sintetis',
            ),
          ),
          brightness: brightness,
        );
        expect(
          tester.getTopLeft(find.text('Field uji')).dy,
          lessThan(tester.getTopLeft(find.byType(TextFormField)).dy),
        );
        await tester.tap(find.byType(TextFormField));
        await tester.pump();
        expect(focus.hasFocus, isTrue);
        expect(form.currentState!.validate(), isFalse);
        await tester.pump();
        expect(find.text('Pesan validasi sintetis'), findsOneWidget);
        await tester.enterText(find.byType(TextFormField), 'valid');
        expect(form.currentState!.validate(), isTrue);
        await tester.pump();
        expect(find.text('Pesan validasi sintetis'), findsNothing);
        expect(controller.text, 'valid');
        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'External input error updates without clearing another valid input: $brightness',
      (tester) async {
        final valid = TextEditingController(text: 'Nilai tetap');
        final other = TextEditingController();
        addTearDown(valid.dispose);
        addTearDown(other.dispose);
        Widget fields(String? error) => Column(
          children: [
            AppTextField(label: 'Field valid', controller: valid),
            AppTextField(
              label: 'Field lain',
              controller: other,
              errorText: error,
            ),
          ],
        );
        await pumpComponent(
          tester,
          fields('Kesalahan sintetis'),
          brightness: brightness,
        );
        expect(find.text('Kesalahan sintetis'), findsOneWidget);
        await pumpComponent(tester, fields(null), brightness: brightness);
        expect(find.text('Kesalahan sintetis'), findsNothing);
        expect(valid.text, 'Nilai tetap');
      },
    );

    testWidgets(
      'Password visibility never changes text or enables suggestions: $brightness',
      (tester) async {
        final controller = TextEditingController();
        addTearDown(controller.dispose);
        await pumpComponent(
          tester,
          AppPasswordField(label: 'Field rahasia uji', controller: controller),
          brightness: brightness,
        );
        await tester.enterText(find.byType(TextFormField), 'SyntheticValue123');
        expect(
          tester.widget<TextField>(find.byType(TextField)).obscureText,
          isTrue,
        );
        await tester.tap(find.byTooltip('Tampilkan kata sandi'));
        await tester.pump();
        final field = tester.widget<TextField>(find.byType(TextField));
        expect(field.obscureText, isFalse);
        expect(field.enableSuggestions, isFalse);
        expect(field.autocorrect, isFalse);
        expect(controller.text, 'SyntheticValue123');
        await tester.tap(find.byTooltip('Sembunyikan kata sandi'));
        await tester.pump();
        expect(
          tester.widget<TextField>(find.byType(TextField)).obscureText,
          isTrue,
        );
        expect(controller.text, 'SyntheticValue123');
        await pumpComponent(
          tester,
          AppPasswordField(
            label: 'Field rahasia uji',
            controller: controller,
            enabled: false,
          ),
          brightness: brightness,
        );
        expect(
          tester.widget<IconButton>(find.byType(IconButton)).onPressed,
          isNull,
        );
      },
    );

    testWidgets(
      'Navigation callbacks suppress selected destination; Back is caller-owned: $brightness',
      (tester) async {
        var selected = -1;
        var backCalls = 0;
        await pumpComponent(
          tester,
          Column(
            children: [
              AppBottomNavigationBar(
                items: navigationItems,
                selectedIndex: 0,
                onSelected: (value) => selected = value,
              ),
              AppBackNavigation(onPressed: () => backCalls++),
            ],
          ),
          brightness: brightness,
        );
        await tester.tap(find.text('Beranda'));
        expect(selected, -1);
        await tester.tap(find.text('Tabungan'));
        expect(selected, 1);
        await tester.tap(find.byTooltip('Kembali'));
        expect(backCalls, 1);
        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'Error is distinct from empty, retry requires caller permission and blocks duplicates: $brightness',
      (tester) async {
        var calls = 0;
        await pumpComponent(
          tester,
          const AppErrorState(title: 'Error uji', message: 'Pesan uji'),
          brightness: brightness,
        );
        expect(find.byType(AppEmptyState), findsNothing);
        expect(find.byType(AppButton), findsNothing);
        await pumpComponent(
          tester,
          AppErrorState(
            title: 'Error uji',
            message: 'Pesan uji',
            onRetry: () => calls++,
            retryLabel: 'Ulangi uji',
          ),
          brightness: brightness,
        );
        await tester.tap(find.text('Ulangi uji'));
        expect(calls, 1);
        await pumpComponent(
          tester,
          AppErrorState(
            title: 'Error uji',
            message: 'Pesan uji',
            onRetry: () => calls++,
            retryLabel: 'Ulangi uji',
            retrying: true,
          ),
          brightness: brightness,
        );
        await tester.tap(find.text('Ulangi uji'));
        expect(calls, 1);
      },
    );

    testWidgets(
      'Clickable list item invokes only its supplied callback: $brightness',
      (tester) async {
        var calls = 0;
        await pumpComponent(
          tester,
          AppListItem(title: 'Item uji', onPressed: () => calls++),
          brightness: brightness,
        );
        await tester.tap(find.text('Item uji'));
        expect(calls, 1);
      },
    );

    testWidgets(
      'OTP presentation accepts caller-defined cell count and controls availability: $brightness',
      (tester) async {
        var calls = 0;
        final cells = [
          for (var i = 0; i < 2; i++)
            GestureDetector(onTap: () => calls++, child: Text('Cell $i')),
        ];
        await pumpComponent(
          tester,
          AppOtpInput(label: 'Kotak uji', cells: cells),
          brightness: brightness,
        );
        expect(find.byType(TextFormField), findsNothing);
        await tester.tap(find.text('Cell 0'));
        expect(calls, 1);
        await pumpComponent(
          tester,
          AppOtpInput(label: 'Kotak uji', cells: cells, enabled: false),
          brightness: brightness,
        );
        await tester.tap(find.text('Cell 0'), warnIfMissed: false);
        expect(calls, 1);
      },
    );

    testWidgets(
      'Cards use approved padding and surface; essential labels remain accessible: $brightness',
      (tester) async {
        await pumpComponent(
          tester,
          const Column(
            children: [
              AppCard(child: Text('Standar uji')),
              AppCard(compact: true, child: Text('Compact uji')),
            ],
          ),
          brightness: brightness,
        );
        final standard = find
            .ancestor(
              of: find.text('Standar uji'),
              matching: find.byType(Padding),
            )
            .first;
        final compact = find
            .ancestor(
              of: find.text('Compact uji'),
              matching: find.byType(Padding),
            )
            .first;
        expect(
          tester.widget<Padding>(standard).padding,
          const EdgeInsets.all(16),
        );
        expect(
          tester.widget<Padding>(compact).padding,
          const EdgeInsets.all(12),
        );
        await expectLater(tester, meetsGuideline(textContrastGuideline));
        final context = tester.element(find.text('Standar uji'));
        expect(
          AppColors.of(context),
          same(
            brightness == Brightness.dark ? AppColors.dark : AppColors.light,
          ),
        );
      },
    );
  }

  testWidgets(
    'Input stays editable and scrolls above keyboard at large text scale',
    (tester) async {
      tester.view.viewInsets = const FakeViewPadding(bottom: 280);
      addTearDown(tester.view.resetViewInsets);
      await pumpComponent(
        tester,
        const Column(
          children: [
            Text('Judul pengujian dengan teks panjang'),
            SizedBox(height: 200),
            AppTextField(label: 'Input uji'),
          ],
        ),
        size: const Size(320, 640),
        scale: 2,
      );
      await tester.ensureVisible(find.byType(TextFormField));
      await tester.enterText(find.byType(TextFormField), 'Nilai sintetis');
      await tester.pump();
      expect(find.text('Nilai sintetis'), findsOneWidget);
      expect(
        tester.getBottomRight(find.byType(TextFormField)).dy,
        lessThanOrEqualTo(360),
      );
      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Theme extension falls back to approved palette in an isolated Material host',
    (tester) async {
      for (final brightness in Brightness.values) {
        await tester.pumpWidget(
          MaterialApp(
            key: ValueKey(brightness),
            theme: ThemeData(brightness: brightness),
            home: Builder(
              builder: (context) {
                expect(
                  AppColors.of(context),
                  same(
                    brightness == Brightness.dark
                        ? AppColors.dark
                        : AppColors.light,
                  ),
                );
                return const SizedBox();
              },
            ),
          ),
        );
      }
    },
  );

  testWidgets(
    'Input forwards editing and submit events without choosing submit semantics',
    (tester) async {
      String? changed, submitted;
      await pumpComponent(
        tester,
        AppTextField(
          label: 'Input uji',
          textInputAction: TextInputAction.done,
          onChanged: (value) => changed = value,
          onFieldSubmitted: (value) => submitted = value,
        ),
      );
      await tester.enterText(find.byType(TextFormField), 'Nilai uji');
      expect(changed, 'Nilai uji');
      expect(submitted, isNull);
      await tester.testTextInput.receiveAction(TextInputAction.done);
      expect(submitted, 'Nilai uji');
    },
  );
}
