import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:kfcis_atm/core/theme/app_colors.dart';
import 'package:kfcis_atm/core/theme/app_dimensions.dart';
import 'package:kfcis_atm/core/theme/app_gradients.dart';
import 'package:kfcis_atm/core/theme/app_theme.dart';
import 'package:kfcis_atm/core/theme/app_typography.dart';
import 'package:material_ui/material_ui.dart';

Map<String, Color> values(AppColors colors) => {
  'primary': colors.primary,
  'primaryDark': colors.primaryDark,
  'primaryLight': colors.primaryLight,
  'onPrimary': colors.onPrimary,
  'background': colors.background,
  'surface': colors.surface,
  'surfaceSecondary': colors.surfaceSecondary,
  'surfaceDisabled': colors.surfaceDisabled,
  'textPrimary': colors.textPrimary,
  'textSecondary': colors.textSecondary,
  'textDisabled': colors.textDisabled,
  'textOnPrimary': colors.textOnPrimary,
  'border': colors.border,
  'divider': colors.divider,
  'focus': colors.focus,
  'success': colors.success,
  'successBackground': colors.successBackground,
  'warning': colors.warning,
  'warningBackground': colors.warningBackground,
  'error': colors.error,
  'errorBackground': colors.errorBackground,
  'info': colors.info,
  'infoBackground': colors.infoBackground,
};

double contrast(Color a, Color b) {
  final x = a.computeLuminance(), y = b.computeLuminance();
  return ((x > y ? x : y) + 0.05) / ((x < y ? x : y) + 0.05);
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test('Light and Dark values exactly match approved T-02.27 tables', () {
    expect(values(AppColors.light), {
      'primary': const Color(0xFFCA3A47),
      'primaryDark': const Color(0xFFA92E3A),
      'primaryLight': const Color(0xFFFCEBED),
      'onPrimary': const Color(0xFFFFFFFF),
      'background': const Color(0xFFE8F4FD),
      'surface': const Color(0xFFFDFDFD),
      'surfaceSecondary': const Color(0xFFF4F8FD),
      'surfaceDisabled': const Color(0xFFE5E7EB),
      'textPrimary': const Color(0xFF08224B),
      'textSecondary': const Color(0xFF53647D),
      'textDisabled': const Color(0xFF667085),
      'textOnPrimary': const Color(0xFFFFFFFF),
      'border': const Color(0xFFD5DCE6),
      'divider': const Color(0xFFE5EAF0),
      'focus': const Color(0xFFCA3A47),
      'success': const Color(0xFF2E7D32),
      'successBackground': const Color(0xFFEAF5EC),
      'warning': const Color(0xFFB45309),
      'warningBackground': const Color(0xFFFFF4E5),
      'error': const Color(0xFFC62828),
      'errorBackground': const Color(0xFFFDECEC),
      'info': const Color(0xFF1565C0),
      'infoBackground': const Color(0xFFEAF3FC),
    });
    expect(values(AppColors.dark), {
      'primary': const Color(0xFFE36A75),
      'primaryDark': const Color(0xFFB94350),
      'primaryLight': const Color(0xFF49262D),
      'onPrimary': const Color(0xFF1B1012),
      'background': const Color(0xFF101B2D),
      'surface': const Color(0xFF18263A),
      'surfaceSecondary': const Color(0xFF22334A),
      'surfaceDisabled': const Color(0xFF303B4B),
      'textPrimary': const Color(0xFFF4F7FB),
      'textSecondary': const Color(0xFFB8C4D4),
      'textDisabled': const Color(0xFF8290A3),
      'textOnPrimary': const Color(0xFF1B1012),
      'border': const Color(0xFF34445A),
      'divider': const Color(0xFF2B3A50),
      'focus': const Color(0xFFE36A75),
      'success': const Color(0xFF81C784),
      'successBackground': const Color(0xFF1D382C),
      'warning': const Color(0xFFFFCC80),
      'warningBackground': const Color(0xFF44351F),
      'error': const Color(0xFFEF9A9A),
      'errorBackground': const Color(0xFF44272B),
      'info': const Color(0xFF90CAF9),
      'infoBackground': const Color(0xFF1D344B),
    });
  });

  test(
    'Theme extension preserves complete palette during copying and transition',
    () {
      const a = AppColors.light, b = AppColors.dark;
      expect(values(a.copyWith()), values(a));
      final copy = a.copyWith(
        primary: b.primary,
        primaryDark: b.primaryDark,
        primaryLight: b.primaryLight,
        onPrimary: b.onPrimary,
        background: b.background,
        surface: b.surface,
        surfaceSecondary: b.surfaceSecondary,
        surfaceDisabled: b.surfaceDisabled,
        textPrimary: b.textPrimary,
        textSecondary: b.textSecondary,
        textDisabled: b.textDisabled,
        textOnPrimary: b.textOnPrimary,
        border: b.border,
        divider: b.divider,
        focus: b.focus,
        success: b.success,
        successBackground: b.successBackground,
        warning: b.warning,
        warningBackground: b.warningBackground,
        error: b.error,
        errorBackground: b.errorBackground,
        info: b.info,
        infoBackground: b.infoBackground,
      );
      expect(values(copy), values(b));
      expect(a.lerp(null, 0.5), same(a));
      expect(values(a.lerp(b, 0)), values(a));
      expect(values(a.lerp(b, 1)), values(b));
      final middle = values(a.lerp(b, 0.5));
      for (final name in values(a).keys) {
        expect(middle[name], Color.lerp(values(a)[name], values(b)[name], 0.5));
      }
    },
  );

  test(
    'Typography retains nominal line height, weight, family and zero tracking',
    () {
      final styles = [
        (AppTypography.display, 32.0, 40.0, FontWeight.w700),
        (AppTypography.heading1, 24.0, 32.0, FontWeight.w600),
        (AppTypography.heading2, 20.0, 28.0, FontWeight.w600),
        (AppTypography.heading3, 18.0, 26.0, FontWeight.w600),
        (AppTypography.bodyLarge, 16.0, 24.0, FontWeight.w400),
        (AppTypography.body, 14.0, 20.0, FontWeight.w400),
        (AppTypography.bodySmall, 12.0, 18.0, FontWeight.w400),
        (AppTypography.caption, 11.0, 16.0, FontWeight.w400),
      ];
      for (final (style, size, height, weight) in styles) {
        expect(style.fontSize, size);
        expect(style.height, height / size);
        expect(style.fontWeight, weight);
        expect(style.fontFamily, 'Poppins');
        expect(style.letterSpacing, 0);
      }
      expect(AppTypography.navigation.fontWeight, FontWeight.w500);
      expect(AppTypography.button.fontWeight, FontWeight.w600);
      expect(AppTypography.fieldLabel.fontWeight, FontWeight.w600);
    },
  );

  test(
    'Approved dimensions are logical pixels, independent of raster resolution',
    () {
      expect(
        [
          AppSpacing.zero,
          AppSpacing.xs,
          AppSpacing.sm,
          AppSpacing.md,
          AppSpacing.lg,
          AppSpacing.xl,
          AppSpacing.xxl,
          AppSpacing.xxxl,
          AppSpacing.spacious,
          AppSpacing.expansive,
        ],
        [0, 4, 8, 12, 16, 20, 24, 32, 40, 48],
      );
      expect(
        [
          AppRadii.small,
          AppRadii.medium,
          AppRadii.large,
          AppRadii.xlarge,
          AppRadii.pill,
        ],
        [8, 12, 16, 20, 999],
      );
      expect(
        [
          AppIconSizes.xsmall,
          AppIconSizes.small,
          AppIconSizes.medium,
          AppIconSizes.large,
          AppIconSizes.xlarge,
          AppIconSizes.display,
        ],
        [16, 20, 24, 32, 40, 48],
      );
      expect(
        [
          AppAvatarSizes.small,
          AppAvatarSizes.medium,
          AppAvatarSizes.large,
          AppAvatarSizes.xlarge,
        ],
        [32, 40, 56, 72],
      );
      expect(
        [
          AppDimensions.screenHorizontal,
          AppDimensions.screenTop,
          AppDimensions.screenBottom,
          AppDimensions.contentPadding,
          AppDimensions.contentPaddingCompact,
          AppDimensions.contentPaddingLarge,
        ],
        [16, 16, 16, 16, 12, 20],
      );
      expect(
        [
          AppDimensions.inlineTight,
          AppDimensions.inline,
          AppDimensions.element,
          AppDimensions.group,
          AppDimensions.section,
          AppDimensions.sectionLarge,
          AppDimensions.major,
        ],
        [4, 8, 12, 16, 20, 24, 32],
      );
      expect(
        [
          AppDimensions.borderThin,
          AppDimensions.borderEmphasis,
          AppDimensions.buttonMinHeight,
          AppDimensions.inputMinHeight,
        ],
        [1, 1.5, 48, 52],
      );
    },
  );

  for (final (brightness, colors, theme) in [
    (Brightness.light, AppColors.light, AppTheme.light),
    (Brightness.dark, AppColors.dark, AppTheme.dark),
  ]) {
    test(
      'Material bridge preserves approved roles and component appearance: $brightness',
      () {
        expect(theme.brightness, brightness);
        expect(theme.extension<AppColors>(), same(colors));
        expect(theme.colorScheme.primary, colors.primary);
        expect(theme.colorScheme.onPrimary, colors.onPrimary);
        expect(theme.colorScheme.surface, colors.surface);
        expect(theme.scaffoldBackgroundColor, colors.background);
        expect(theme.colorScheme.error, colors.error);
        expect(theme.colorScheme.outline, colors.textSecondary);
        expect(theme.colorScheme.outlineVariant, colors.border);
        expect(theme.textTheme.bodyMedium?.fontFamily, 'Poppins');
        expect(theme.textTheme.bodyMedium?.color, colors.textPrimary);
        expect(theme.textTheme.bodyMedium?.height, 20 / 14);
        expect(theme.cardTheme.elevation, 1);
        expect(theme.cardTheme.surfaceTintColor, Colors.transparent);
        expect(
          (theme.cardTheme.shape! as RoundedRectangleBorder).borderRadius,
          BorderRadius.circular(16),
        );
        final input = theme.inputDecorationTheme;
        expect(
          (input.enabledBorder! as OutlineInputBorder).borderSide.color,
          colors.textSecondary,
        );
        expect(
          (input.focusedBorder! as OutlineInputBorder).borderSide.color,
          colors.focus,
        );
        expect(
          (input.errorBorder! as OutlineInputBorder).borderSide.color,
          colors.error,
        );
        expect(
          (input.focusedErrorBorder! as OutlineInputBorder).borderSide.width,
          1.5,
        );
        expect(
          (input.disabledBorder! as OutlineInputBorder).borderSide.color,
          colors.border,
        );
        expect(
          WidgetStateProperty.resolveAs(input.fillColor!, {
            WidgetState.disabled,
          }),
          colors.surfaceDisabled,
        );
        expect(
          WidgetStateProperty.resolveAs(input.fillColor!, {}),
          colors.surface,
        );
      },
    );

    test(
      'Text, semantics and essential control cues meet agreed contrast: $brightness',
      () {
        for (final (foreground, background) in [
          (colors.textPrimary, colors.surface),
          (colors.textPrimary, colors.background),
          (colors.textSecondary, colors.surface),
          (colors.textSecondary, colors.background),
          (colors.textPrimary, colors.primaryLight),
          (colors.success, colors.successBackground),
          (colors.warning, colors.warningBackground),
          (colors.error, colors.errorBackground),
          (colors.info, colors.infoBackground),
        ]) {
          expect(contrast(foreground, background), greaterThanOrEqualTo(4.5));
        }
        for (final background in [colors.surface, colors.background]) {
          expect(
            contrast(colors.textSecondary, background),
            greaterThanOrEqualTo(3),
          );
          expect(contrast(colors.focus, background), greaterThanOrEqualTo(3));
          expect(contrast(colors.error, background), greaterThanOrEqualTo(3));
        }
        final gradient = AppGradients.primary(brightness);
        expect(gradient.begin, Alignment.topCenter);
        expect(gradient.end, Alignment.bottomCenter);
        expect(gradient.stops, [0, 1]);
        expect(gradient.colors.first, colors.primary);
        expect(
          gradient.colors.last,
          brightness == Brightness.dark
              ? const Color(0xFFCF636F)
              : colors.primaryDark,
        );
        for (var step = 0; step <= 100; step++) {
          final background = Color.lerp(
            gradient.colors.first,
            gradient.colors.last,
            step / 100,
          )!;
          expect(
            contrast(colors.onPrimary, background),
            greaterThanOrEqualTo(4.5),
          );
        }
      },
    );
  }

  test(
    'All local font files resolve and contain their declared OS/2 weights',
    () async {
      for (final (name, weight) in [
        ('Regular', 400),
        ('Medium', 500),
        ('SemiBold', 600),
        ('Bold', 700),
      ]) {
        final data = await rootBundle.load('assets/fonts/Poppins-$name.ttf');
        final count = data.getUint16(4);
        int? os2Offset;
        for (var i = 0; i < count; i++) {
          final offset = 12 + i * 16;
          if (String.fromCharCodes(
                data.buffer.asUint8List(data.offsetInBytes + offset, 4),
              ) ==
              'OS/2') {
            os2Offset = data.getUint32(offset + 8);
          }
        }
        expect(os2Offset, isNotNull);
        expect(data.getUint16(os2Offset! + 4), weight);
      }
      final license = await rootBundle.loadString('assets/fonts/OFL.txt');
      expect(license, contains('SIL OPEN FONT LICENSE Version 1.1'));
      expect(license, contains('Copyright 2020 The Poppins Project Authors'));
    },
  );
}
