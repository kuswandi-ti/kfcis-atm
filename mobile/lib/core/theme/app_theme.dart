import 'package:kfcis_atm/core/theme/app_colors.dart';
import 'package:kfcis_atm/core/theme/app_dimensions.dart';
import 'package:kfcis_atm/core/theme/app_typography.dart';
import 'package:material_ui/material_ui.dart';

abstract final class AppTheme {
  static ThemeData get light => _build(Brightness.light, AppColors.light);
  static ThemeData get dark => _build(Brightness.dark, AppColors.dark);

  static ThemeData _build(Brightness brightness, AppColors colors) {
    final scheme =
        ColorScheme(
          brightness: brightness,
          primary: colors.primary,
          onPrimary: colors.onPrimary,
          secondary: colors.textSecondary,
          onSecondary: colors.surface,
          error: colors.error,
          onError: colors.errorBackground,
          surface: colors.surface,
          onSurface: colors.textPrimary,
        ).copyWith(
          primaryContainer: colors.primaryLight,
          onPrimaryContainer: colors.textPrimary,
          secondaryContainer: colors.surfaceSecondary,
          onSecondaryContainer: colors.textPrimary,
          tertiary: colors.info,
          onTertiary: colors.infoBackground,
          tertiaryContainer: colors.infoBackground,
          onTertiaryContainer: colors.info,
          errorContainer: colors.errorBackground,
          onErrorContainer: colors.error,
          surfaceContainerLowest: colors.surface,
          surfaceContainerLow: colors.surface,
          surfaceContainer: colors.surfaceSecondary,
          surfaceContainerHigh: colors.surfaceSecondary,
          surfaceContainerHighest: colors.surfaceSecondary,
          surfaceBright: colors.surface,
          surfaceDim: colors.surfaceSecondary,
          onSurfaceVariant: colors.textSecondary,
          outline: colors.textSecondary,
          outlineVariant: colors.border,
          inverseSurface: colors.textPrimary,
          onInverseSurface: colors.surface,
          inversePrimary: colors.primaryLight,
        );
    OutlineInputBorder border(
      Color color, [
      double width = AppDimensions.borderThin,
    ]) => OutlineInputBorder(
      borderRadius: BorderRadius.circular(AppRadii.medium),
      borderSide: BorderSide(color: color, width: width),
    );
    return ThemeData(
      useMaterial3: true,
      useSystemColors: false,
      brightness: brightness,
      colorScheme: scheme,
      extensions: [colors],
      scaffoldBackgroundColor: colors.background,
      canvasColor: colors.surface,
      disabledColor: colors.surfaceDisabled,
      dividerColor: colors.divider,
      fontFamily: AppTypography.fontFamily,
      textTheme: AppTypography.textTheme(colors.textPrimary),
      iconTheme: IconThemeData(
        color: colors.textPrimary,
        size: AppIconSizes.medium,
      ),
      materialTapTargetSize: MaterialTapTargetSize.padded,
      cardTheme: CardThemeData(
        color: colors.surface,
        surfaceTintColor: Colors.transparent,
        shadowColor: colors.textPrimary.withValues(alpha: 0.08),
        elevation: 1,
        margin: EdgeInsets.zero,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadii.large),
        ),
      ),
      inputDecorationTheme: InputDecorationThemeData(
        filled: true,
        fillColor: WidgetStateColor.resolveWith(
          (states) => states.contains(WidgetState.disabled)
              ? colors.surfaceDisabled
              : colors.surface,
        ),
        isDense: true,
        constraints: const BoxConstraints(
          minHeight: AppDimensions.inputMinHeight,
        ),
        contentPadding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.lg,
          vertical: AppSpacing.md,
        ),
        hintStyle: AppTypography.body.copyWith(color: colors.textSecondary),
        errorStyle: AppTypography.bodySmall.copyWith(color: colors.error),
        border: border(colors.textSecondary),
        enabledBorder: border(colors.textSecondary),
        disabledBorder: border(colors.border),
        focusedBorder: border(colors.focus, AppDimensions.borderEmphasis),
        errorBorder: border(colors.error),
        focusedErrorBorder: border(colors.error, AppDimensions.borderEmphasis),
      ),
      progressIndicatorTheme: ProgressIndicatorThemeData(color: colors.primary),
    );
  }
}
