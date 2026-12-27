import 'package:kfcis_atm/core/theme/app_colors.dart';
import 'package:material_ui/material_ui.dart';

/// Owner-approved T-04.13 treatment, separate from the original palette tokens.
abstract final class AppGradients {
  static const darkPrimaryEnd = Color(0xFFCF636F);

  static LinearGradient primary(Brightness brightness) => LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    stops: const [0, 1],
    colors: brightness == Brightness.dark
        ? [AppColors.dark.primary, darkPrimaryEnd]
        : [AppColors.light.primary, AppColors.light.primaryDark],
  );
}
