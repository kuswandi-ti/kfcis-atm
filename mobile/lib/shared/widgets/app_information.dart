import 'package:kfcis_atm/core/theme/app_colors.dart';
import 'package:kfcis_atm/core/theme/app_dimensions.dart';
import 'package:material_ui/material_ui.dart';

/// Accepts already-formatted text and performs no financial arithmetic.
class AppAmountDisplay extends StatelessWidget {
  const AppAmountDisplay({
    required this.text,
    this.prominent = false,
    super.key,
  });
  final String text;
  final bool prominent;

  @override
  Widget build(BuildContext context) => Text(
    text,
    style: prominent
        ? Theme.of(context).textTheme.displaySmall
        : Theme.of(context).textTheme.bodyLarge
              ?.copyWith(fontWeight: FontWeight.w600),
  );
}

class AppLabelValue extends StatelessWidget {
  const AppLabelValue({required this.label, required this.value, super.key});
  final String label;
  final String value;

  @override
  Widget build(BuildContext context) => Column(
    mainAxisSize: MainAxisSize.min,
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      Text(
        label,
        style: Theme.of(context).textTheme.bodySmall
            ?.copyWith(color: AppColors.of(context).textSecondary),
      ),
      const SizedBox(height: AppSpacing.xs),
      Text(value, style: Theme.of(context).textTheme.bodyMedium),
    ],
  );
}

class AppInformationRow extends StatelessWidget {
  const AppInformationRow({
    required this.label,
    required this.value,
    this.leading,
    this.compact = false,
    super.key,
  });
  final String label;
  final String value;
  final Widget? leading;
  final bool compact;

  @override
  Widget build(BuildContext context) => Padding(
    padding: EdgeInsets.symmetric(
      vertical: compact ? AppSpacing.xs : AppSpacing.sm,
    ),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (leading != null) ...[
          leading!,
          const SizedBox(width: AppSpacing.sm),
        ],
        Expanded(
          child: AppLabelValue(label: label, value: value),
        ),
      ],
    ),
  );
}
