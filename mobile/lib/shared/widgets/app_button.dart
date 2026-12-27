import 'package:kfcis_atm/core/theme/app_colors.dart';
import 'package:kfcis_atm/core/theme/app_dimensions.dart';
import 'package:kfcis_atm/core/theme/app_gradients.dart';
import 'package:kfcis_atm/core/theme/app_typography.dart';
import 'package:material_ui/material_ui.dart';

enum AppButtonVariant { primary, secondary, text }

/// The caller owns the operation; unavailable/loading buttons cannot invoke it.
class AppButton extends StatelessWidget {
  const AppButton({
    required this.label,
    required this.onPressed,
    this.variant = AppButtonVariant.primary,
    this.loading = false,
    super.key,
  });

  final String label;
  final VoidCallback? onPressed;
  final AppButtonVariant variant;
  final bool loading;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final brightness = Theme.of(context).brightness;
    final active = onPressed != null || loading;
    final primary = variant == AppButtonVariant.primary;
    final foreground = !active
        ? colors.textDisabled
        : primary
        ? colors.onPrimary
        : variant == AppButtonVariant.text && brightness == Brightness.light
        ? colors.primaryDark
        : colors.primary;
    final radius = BorderRadius.circular(AppRadii.medium);
    return Semantics(
      liveRegion: loading,
      child: Material(
        color: Colors.transparent,
        borderRadius: radius,
        child: Ink(
          decoration: BoxDecoration(
            borderRadius: radius,
            color: !active && variant != AppButtonVariant.text
                ? colors.surfaceDisabled
                : variant == AppButtonVariant.secondary &&
                      brightness == Brightness.light
                ? colors.surface
                : null,
            gradient: primary && active
                ? AppGradients.primary(brightness)
                : null,
          ),
          child: TextButton(
            onPressed: loading ? null : onPressed,
            style: ButtonStyle(
              minimumSize: const WidgetStatePropertyAll(
                Size(AppDimensions.touchTarget, AppDimensions.buttonMinHeight),
              ),
              padding: const WidgetStatePropertyAll(
                EdgeInsets.symmetric(
                  horizontal: AppSpacing.lg,
                  vertical: AppSpacing.md,
                ),
              ),
              foregroundColor: WidgetStatePropertyAll(foreground),
              textStyle: WidgetStatePropertyAll(AppTypography.button),
              // Keep approved foreground/background contrast during feedback.
              overlayColor: const WidgetStatePropertyAll(Colors.transparent),
              shape: WidgetStatePropertyAll(
                RoundedRectangleBorder(borderRadius: radius),
              ),
              side: WidgetStateProperty.resolveWith((states) {
                if (states.contains(WidgetState.focused)) {
                  return BorderSide(
                    color: colors.textPrimary,
                    width: AppDimensions.borderEmphasis,
                  );
                }
                return BorderSide(
                  color: variant == AppButtonVariant.secondary
                      ? foreground
                      : Colors.transparent,
                  width: AppDimensions.borderThin,
                );
              }),
            ),
            child: Wrap(
              alignment: WrapAlignment.center,
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: AppSpacing.sm,
              runSpacing: AppSpacing.sm,
              children: [
                if (loading)
                  SizedBox.square(
                    dimension: AppIconSizes.small,
                    child: CircularProgressIndicator(
                      color: foreground,
                      strokeWidth: AppDimensions.borderEmphasis,
                    ),
                  ),
                Text(label, textAlign: TextAlign.center),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
