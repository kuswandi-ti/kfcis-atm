import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:kfcis_atm/core/theme/app_theme.dart';
import 'package:kfcis_atm/shared/widgets/app_button.dart';
import 'package:kfcis_atm/shared/widgets/app_card.dart';
import 'package:kfcis_atm/shared/widgets/app_feedback.dart';
import 'package:kfcis_atm/shared/widgets/app_identity.dart';
import 'package:kfcis_atm/shared/widgets/app_information.dart';
import 'package:kfcis_atm/shared/widgets/app_layout.dart';
import 'package:kfcis_atm/shared/widgets/app_list_item.dart';
import 'package:kfcis_atm/shared/widgets/app_navigation.dart';
import 'package:kfcis_atm/shared/widgets/app_otp_input.dart';
import 'package:kfcis_atm/shared/widgets/app_summary_item.dart';
import 'package:kfcis_atm/shared/widgets/app_text_field.dart';
import 'package:material_ui/material_ui.dart';

/// WCAG 1.4.3 evaluates resolved colors, not anti-aliased glyph histogram modes.
/// https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html
void verifyResolvedTextContrast(WidgetTester tester) {
  for (final element in find.byType(Text).evaluate()) {
    final text = element.widget as Text;
    final button = element.findAncestorWidgetOfExactType<AppButton>();
    if (button != null && button.onPressed == null && !button.loading) continue;
    final inherited = DefaultTextStyle.of(element).style;
    final style = text.style?.inherit == false
        ? text.style!
        : inherited.merge(text.style);
    final foreground = style.color;
    expect(foreground, isNotNull, reason: text.data);
    expect(
      foreground!.a,
      1,
      reason: 'Foreground must be fully specified: ${text.data}',
    );
    final backgrounds = <Color>[];
    bool addDecoration(Decoration? decoration) {
      if (decoration is! BoxDecoration) return false;
      final gradient = decoration.gradient;
      if (gradient != null) {
        for (var step = 0; step <= 100; step++) {
          backgrounds.add(
            Color.lerp(
              gradient.colors.first,
              gradient.colors.last,
              step / 100,
            )!,
          );
        }
        return true;
      }
      if (decoration.color?.a == 1) {
        backgrounds.add(decoration.color!);
        return true;
      }
      return false;
    }

    element.visitAncestorElements((ancestor) {
      final widget = ancestor.widget;
      if (widget is Ink && addDecoration(widget.decoration)) return false;
      if (widget is DecoratedBox && addDecoration(widget.decoration)) {
        return false;
      }
      if (widget is Material && widget.color?.a == 1) {
        backgrounds.add(widget.color!);
        return false;
      }
      if (widget is ColoredBox && widget.color.a == 1) {
        backgrounds.add(widget.color);
        return false;
      }
      return true;
    });
    expect(
      backgrounds,
      isNotEmpty,
      reason: 'Background must be specified: ${text.data}',
    );
    for (final background in backgrounds) {
      final a = foreground.computeLuminance(),
          b = background.computeLuminance();
      final ratio = ((a > b ? a : b) + 0.05) / ((a < b ? a : b) + 0.05);
      // Use the ordinary-text threshold for every fixture label, even large text.
      expect(ratio, greaterThanOrEqualTo(4.5), reason: text.data);
    }
  }
}

Future<void> loadPoppins() async {
  final loader = FontLoader('Poppins');
  for (final weight in ['Regular', 'Medium', 'SemiBold', 'Bold']) {
    loader.addFont(rootBundle.load('assets/fonts/Poppins-$weight.ttf'));
  }
  await loader.load();
  final icons = FontLoader('MaterialIcons');
  icons.addFont(rootBundle.load('fonts/MaterialIcons-Regular.otf'));
  await icons.load();
}

Future<void> pumpComponent(
  WidgetTester tester,
  Widget child, {
  Brightness brightness = Brightness.light,
  Size size = const Size(360, 800),
  double scale = 1,
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  tester.platformDispatcher.textScaleFactorTestValue = scale;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  addTearDown(tester.platformDispatcher.clearTextScaleFactorTestValue);
  await tester.pumpWidget(
    MaterialApp(
      theme: AppTheme.light,
      darkTheme: AppTheme.dark,
      themeMode: brightness == Brightness.dark
          ? ThemeMode.dark
          : ThemeMode.light,
      home: Scaffold(
        body: SingleChildScrollView(child: AppContentContainer(child: child)),
      ),
    ),
  );
  await tester.pump();
}

const navigationItems = [
  AppNavigationItem(label: 'Beranda', icon: Icon(Icons.home_outlined)),
  AppNavigationItem(label: 'Tabungan', icon: Icon(Icons.savings_outlined)),
  AppNavigationItem(label: 'Pinjaman', icon: Icon(Icons.description_outlined)),
  AppNavigationItem(label: 'Akun', icon: Icon(Icons.person_outline)),
];

/// Synthetic component composition, confined to tests; it is not an app route.
Widget allComponents() => Column(
  crossAxisAlignment: CrossAxisAlignment.stretch,
  spacing: 16,
  children: [
    const AppHeader(
      title: 'Judul uji yang cukup panjang untuk dibungkus',
      leading: Icon(Icons.circle_outlined),
      trailing: Icon(Icons.info_outline),
    ),
    const AppHeader(title: 'Judul tanpa slot'),
    AppSectionHeader(
      title: 'Bagian informasi untuk pengujian',
      action: AppButton(
        label: 'Aksi pengujian',
        onPressed: () {},
        variant: AppButtonVariant.text,
      ),
    ),
    const AppSectionHeader(title: 'Bagian tanpa aksi'),
    for (final variant in AppButtonVariant.values) ...[
      AppButton(
        label: 'Tindakan pengujian dengan label panjang',
        onPressed: () {},
        variant: variant,
      ),
      AppButton(label: 'Aksi nonaktif', onPressed: null, variant: variant),
      AppButton(
        label: 'Sedang diproses',
        onPressed: () {},
        variant: variant,
        loading: true,
      ),
    ],
    const AppTextField(
      label: 'Label field yang panjang untuk pengujian',
      hintText: 'Masukkan nilai uji',
    ),
    const AppTextField(label: 'Field nonaktif', enabled: false),
    const AppTextField(
      label: 'Field dengan kesalahan',
      errorText: 'Pesan kesalahan sintetis yang panjang harus tetap terbaca tanpa dipotong.',
    ),
    const AppPasswordField(label: 'Kata sandi uji'),
    const AppPasswordField(label: 'Kata sandi nonaktif', enabled: false),
    const AppOtpInput(
      label: 'Kotak visual uji',
      cells: [Text('A'), Text('B'), Text('C')],
    ),
    const AppOtpInput(
      label: 'Kotak fokus',
      focusedIndex: 0,
      cells: [Text('A'), Text('B')],
    ),
    const AppOtpInput(
      label: 'Kotak error',
      errorText: 'Pesan uji',
      cells: [Text('A'), Text('B')],
    ),
    const AppOtpInput(
      label: 'Kotak nonaktif',
      enabled: false,
      cells: [Text('A'), Text('B')],
    ),
    const AppSummaryCard(
      label: 'Ringkasan sintetis',
      value: 'Rp123.456.789,00',
    ),
    const AppInformationCard(
      children: [
        AppLabelValue(
          label: 'Label uji',
          value: 'Nilai informasi panjang yang tetap lengkap',
        ),
      ],
    ),
    const AppInformationCard(
      compact: true,
      children: [Text('Informasi compact')],
    ),
    const AppListCard(children: [Text('Item pertama'), Text('Item kedua')]),
    const AppDetailCard(
      children: [
        Text('Kelompok detail pertama'),
        Text('Kelompok detail kedua'),
      ],
    ),
    const AppInformationRow(
      label: 'Baris informasi',
      value: 'Nilai lengkap yang panjang',
      leading: Icon(Icons.info_outline),
    ),
    const AppInformationRow(
      label: 'Baris compact',
      value: 'Nilai compact',
      compact: true,
    ),
    const AppAmountDisplay(text: 'Rp123.456.789,00'),
    const AppAmountDisplay(text: 'Rp123.456.789,00', prominent: true),
    const AppListItem(
      title: 'Item daftar umum',
      subtitle: 'Deskripsi item umum',
    ),
    AppListItem(
      title: 'Item interaktif',
      leading: const Icon(Icons.info_outline),
      trailing: const Text('Nilai trailing panjang'),
      onPressed: () {},
    ),
    const AppTransactionListItem(
      title: 'Transaksi sintetis',
      dateText: 'Tanggal uji',
      amountText: 'Rp123.456,00',
      leading: Icon(Icons.info_outline),
    ),
    const AppSavingsSummaryItem(
      label: 'Simpanan Pokok',
      amountText: 'Nilai uji',
    ),
    const AppSavingsSummaryItem(
      label: 'Simpanan Wajib',
      amountText: 'Nilai uji',
    ),
    const AppSavingsSummaryItem(
      label: 'Simpanan Sukarela',
      amountText: 'Nilai uji',
    ),
    const AppSavingsSummaryItem(
      label: 'Simpanan Sukarela 2 (SimSuk2)',
      amountText: 'Nilai uji',
    ),
    const AppLoanSummaryItem(
      label: 'Pinjaman uji',
      amountText: 'Nominal uji',
      description: 'Deskripsi uji',
    ),
    const AppEmptyState(
      title: 'Hasil uji kosong',
      message: 'Pesan kosong sintetis',
      illustration: Icon(Icons.info_outline),
    ),
    const AppErrorState(
      title: 'Error tanpa retry',
      message: 'Pesan error sintetis',
    ),
    AppErrorState(
      title: 'Error dengan retry',
      message: 'Pesan error sintetis',
      illustration: const Icon(Icons.info_outline),
      onRetry: () {},
      retryLabel: 'Coba ulang uji',
    ),
    AppErrorState(
      title: 'Retry diproses',
      message: 'Pesan error sintetis',
      onRetry: () {},
      retryLabel: 'Coba ulang uji',
      retrying: true,
    ),
    const AppLoadingIndicator(label: 'Memuat data uji'),
    const AppUserAvatar(label: 'Avatar uji', child: Text('AB')),
    const AppProfileInformation(
      name: 'Nama sintetis untuk pengujian',
      avatar: AppUserAvatar(
        label: 'Avatar profil uji',
        child: Icon(Icons.person_outline),
      ),
      details: [
        AppLabelValue(label: 'Informasi profil', value: 'Nilai profil uji'),
      ],
    ),
    const AppProfileInformation(name: 'Nama tanpa avatar', details: []),
    AppBackNavigation(onPressed: () {}),
    const AppBackNavigation(onPressed: null),
    AppBottomNavigationBar(
      items: navigationItems,
      selectedIndex: 0,
      onSelected: (_) {},
    ),
  ],
);

Widget reviewScene() => Column(
  crossAxisAlignment: CrossAxisAlignment.stretch,
  spacing: 12,
  children: [
    const AppHeader(
      title: 'Tampilan uji KFCIS',
      leading: Icon(Icons.circle_outlined),
    ),
    const AppSectionHeader(title: 'Komponen presentasi'),
    const AppSummaryCard(label: 'Ringkasan sintetis', value: 'Rp123.456,00'),
    const AppTextField(label: 'Label input', hintText: 'Nilai pengujian'),
    const AppTextField(
      label: 'Input dengan kesalahan',
      errorText: 'Pesan validasi sintetis',
    ),
    const AppPasswordField(label: 'Kata sandi pengujian'),
    for (final variant in AppButtonVariant.values)
      AppButton(
        label: 'Tombol ${variant.name}',
        onPressed: () {},
        variant: variant,
      ),
    const AppButton(label: 'Tombol nonaktif', onPressed: null),
    AppButton(label: 'Proses pengujian', onPressed: () {}, loading: true),
    const AppInformationRow(
      label: 'Informasi sintetis',
      value: 'Nilai tetap terbaca',
    ),
    AppBottomNavigationBar(
      items: navigationItems,
      selectedIndex: 0,
      onSelected: (_) {},
    ),
  ],
);
