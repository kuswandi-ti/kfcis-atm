import 'dart:math' as math;

import 'package:kfcis_atm/core/theme/app_colors.dart';
import 'package:kfcis_atm/core/theme/app_dimensions.dart';
import 'package:kfcis_atm/core/theme/app_typography.dart';
import 'package:material_ui/material_ui.dart';

/// Consistent box presentation; caller-owned cells define all editing policy.
class AppOtpInput extends StatelessWidget {
  const AppOtpInput({
    required this.label,
    required this.cells,
    this.focusedIndex,
    this.errorText,
    this.enabled = true,
    super.key,
  }) : assert(focusedIndex == null || focusedIndex >= 0);

  final String label;
  final List<Widget> cells;
  final int? focusedIndex;
  final String? errorText;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    assert(cells.isNotEmpty);
    assert(focusedIndex == null || focusedIndex! < cells.length);
    final colors = AppColors.of(context);
    final cellWidth = math.max(
      AppDimensions.inputMinHeight,
      MediaQuery.textScalerOf(context).scale(AppTypography.body.fontSize!) +
          AppSpacing.md * 2,
    );
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(label, style: Theme.of(context).textTheme.titleSmall),
        const SizedBox(height: AppSpacing.sm),
        Wrap(
          spacing: AppSpacing.sm,
          runSpacing: AppSpacing.sm,
          children: [
            for (var i = 0; i < cells.length; i++)
              Container(
                width: cellWidth,
                constraints: const BoxConstraints(
                  minHeight: AppDimensions.inputMinHeight,
                ),
                child: DecoratedBox(
                  decoration: BoxDecoration(
                    color: enabled ? colors.surface : colors.surfaceDisabled,
                    borderRadius: BorderRadius.circular(AppRadii.medium),
                    border: Border.all(
                      color: !enabled
                          ? colors.border
                          : errorText != null
                          ? colors.error
                          : i == focusedIndex
                          ? colors.focus
                          : colors.textSecondary,
                      width: i == focusedIndex
                          ? AppDimensions.borderEmphasis
                          : AppDimensions.borderThin,
                    ),
                  ),
                  child: Padding(
                    padding: const EdgeInsets.all(AppSpacing.md),
                    child: IgnorePointer(
                      ignoring: !enabled,
                      child: ExcludeFocus(excluding: !enabled, child: cells[i]),
                    ),
                  ),
                ),
              ),
          ],
        ),
        if (errorText != null)
          Padding(
            padding: const EdgeInsets.only(top: AppSpacing.sm),
            child: Text(
              errorText!,
              style: Theme.of(context).textTheme.bodySmall
                  ?.copyWith(color: colors.error),
            ),
          ),
      ],
    );
  }
}
