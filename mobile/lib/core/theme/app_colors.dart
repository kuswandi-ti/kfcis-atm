import 'package:material_ui/material_ui.dart';

/// Approved T-02.27.01 colors; semantic values remain independent of Material roles.
@immutable
class AppColors extends ThemeExtension<AppColors> {
  const AppColors({
    required this.primary,
    required this.primaryDark,
    required this.primaryLight,
    required this.onPrimary,
    required this.background,
    required this.surface,
    required this.surfaceSecondary,
    required this.surfaceDisabled,
    required this.textPrimary,
    required this.textSecondary,
    required this.textDisabled,
    required this.textOnPrimary,
    required this.border,
    required this.divider,
    required this.focus,
    required this.success,
    required this.successBackground,
    required this.warning,
    required this.warningBackground,
    required this.error,
    required this.errorBackground,
    required this.info,
    required this.infoBackground,
  });

  final Color primary;
  final Color primaryDark;
  final Color primaryLight;
  final Color onPrimary;
  final Color background;
  final Color surface;
  final Color surfaceSecondary;
  final Color surfaceDisabled;
  final Color textPrimary;
  final Color textSecondary;
  final Color textDisabled;
  final Color textOnPrimary;
  final Color border;
  final Color divider;
  final Color focus;
  final Color success;
  final Color successBackground;
  final Color warning;
  final Color warningBackground;
  final Color error;
  final Color errorBackground;
  final Color info;
  final Color infoBackground;

  static const light = AppColors(
    primary: Color(0xFFCA3A47),
    primaryDark: Color(0xFFA92E3A),
    primaryLight: Color(0xFFFCEBED),
    onPrimary: Color(0xFFFFFFFF),
    background: Color(0xFFE8F4FD),
    surface: Color(0xFFFDFDFD),
    surfaceSecondary: Color(0xFFF4F8FD),
    surfaceDisabled: Color(0xFFE5E7EB),
    textPrimary: Color(0xFF08224B),
    textSecondary: Color(0xFF53647D),
    textDisabled: Color(0xFF667085),
    textOnPrimary: Color(0xFFFFFFFF),
    border: Color(0xFFD5DCE6),
    divider: Color(0xFFE5EAF0),
    focus: Color(0xFFCA3A47),
    success: Color(0xFF2E7D32),
    successBackground: Color(0xFFEAF5EC),
    warning: Color(0xFFB45309),
    warningBackground: Color(0xFFFFF4E5),
    error: Color(0xFFC62828),
    errorBackground: Color(0xFFFDECEC),
    info: Color(0xFF1565C0),
    infoBackground: Color(0xFFEAF3FC),
  );

  static const dark = AppColors(
    primary: Color(0xFFE36A75),
    primaryDark: Color(0xFFB94350),
    primaryLight: Color(0xFF49262D),
    onPrimary: Color(0xFF1B1012),
    background: Color(0xFF101B2D),
    surface: Color(0xFF18263A),
    surfaceSecondary: Color(0xFF22334A),
    surfaceDisabled: Color(0xFF303B4B),
    textPrimary: Color(0xFFF4F7FB),
    textSecondary: Color(0xFFB8C4D4),
    textDisabled: Color(0xFF8290A3),
    textOnPrimary: Color(0xFF1B1012),
    border: Color(0xFF34445A),
    divider: Color(0xFF2B3A50),
    focus: Color(0xFFE36A75),
    success: Color(0xFF81C784),
    successBackground: Color(0xFF1D382C),
    warning: Color(0xFFFFCC80),
    warningBackground: Color(0xFF44351F),
    error: Color(0xFFEF9A9A),
    errorBackground: Color(0xFF44272B),
    info: Color(0xFF90CAF9),
    infoBackground: Color(0xFF1D344B),
  );

  static AppColors of(BuildContext context) {
    final theme = Theme.of(context);
    return theme.extension<AppColors>() ??
        (theme.brightness == Brightness.dark ? dark : light);
  }

  @override
  AppColors copyWith({
    Color? primary,
    Color? primaryDark,
    Color? primaryLight,
    Color? onPrimary,
    Color? background,
    Color? surface,
    Color? surfaceSecondary,
    Color? surfaceDisabled,
    Color? textPrimary,
    Color? textSecondary,
    Color? textDisabled,
    Color? textOnPrimary,
    Color? border,
    Color? divider,
    Color? focus,
    Color? success,
    Color? successBackground,
    Color? warning,
    Color? warningBackground,
    Color? error,
    Color? errorBackground,
    Color? info,
    Color? infoBackground,
  }) => AppColors(
    primary: primary ?? this.primary,
    primaryDark: primaryDark ?? this.primaryDark,
    primaryLight: primaryLight ?? this.primaryLight,
    onPrimary: onPrimary ?? this.onPrimary,
    background: background ?? this.background,
    surface: surface ?? this.surface,
    surfaceSecondary: surfaceSecondary ?? this.surfaceSecondary,
    surfaceDisabled: surfaceDisabled ?? this.surfaceDisabled,
    textPrimary: textPrimary ?? this.textPrimary,
    textSecondary: textSecondary ?? this.textSecondary,
    textDisabled: textDisabled ?? this.textDisabled,
    textOnPrimary: textOnPrimary ?? this.textOnPrimary,
    border: border ?? this.border,
    divider: divider ?? this.divider,
    focus: focus ?? this.focus,
    success: success ?? this.success,
    successBackground: successBackground ?? this.successBackground,
    warning: warning ?? this.warning,
    warningBackground: warningBackground ?? this.warningBackground,
    error: error ?? this.error,
    errorBackground: errorBackground ?? this.errorBackground,
    info: info ?? this.info,
    infoBackground: infoBackground ?? this.infoBackground,
  );

  @override
  AppColors lerp(AppColors? other, double t) {
    if (other == null) return this;
    // Two non-null endpoints always produce a non-null interpolated color.
    return AppColors(
      primary: Color.lerp(primary, other.primary, t)!,
      primaryDark: Color.lerp(primaryDark, other.primaryDark, t)!,
      primaryLight: Color.lerp(primaryLight, other.primaryLight, t)!,
      onPrimary: Color.lerp(onPrimary, other.onPrimary, t)!,
      background: Color.lerp(background, other.background, t)!,
      surface: Color.lerp(surface, other.surface, t)!,
      surfaceSecondary: Color.lerp(
        surfaceSecondary,
        other.surfaceSecondary,
        t,
      )!,
      surfaceDisabled: Color.lerp(surfaceDisabled, other.surfaceDisabled, t)!,
      textPrimary: Color.lerp(textPrimary, other.textPrimary, t)!,
      textSecondary: Color.lerp(textSecondary, other.textSecondary, t)!,
      textDisabled: Color.lerp(textDisabled, other.textDisabled, t)!,
      textOnPrimary: Color.lerp(textOnPrimary, other.textOnPrimary, t)!,
      border: Color.lerp(border, other.border, t)!,
      divider: Color.lerp(divider, other.divider, t)!,
      focus: Color.lerp(focus, other.focus, t)!,
      success: Color.lerp(success, other.success, t)!,
      successBackground: Color.lerp(
        successBackground,
        other.successBackground,
        t,
      )!,
      warning: Color.lerp(warning, other.warning, t)!,
      warningBackground: Color.lerp(
        warningBackground,
        other.warningBackground,
        t,
      )!,
      error: Color.lerp(error, other.error, t)!,
      errorBackground: Color.lerp(errorBackground, other.errorBackground, t)!,
      info: Color.lerp(info, other.info, t)!,
      infoBackground: Color.lerp(infoBackground, other.infoBackground, t)!,
    );
  }
}
