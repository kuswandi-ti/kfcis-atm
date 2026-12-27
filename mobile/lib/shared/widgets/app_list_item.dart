import 'package:kfcis_atm/core/theme/app_dimensions.dart';
import 'package:material_ui/material_ui.dart';

class AppListItem extends StatelessWidget {
  const AppListItem({
    required this.title,
    this.subtitle,
    this.leading,
    this.trailing,
    this.onPressed,
    super.key,
  });
  final String title;
  final String? subtitle;
  final Widget? leading;
  final Widget? trailing;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) {
    final content = Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (leading != null) ...[
            leading!,
            const SizedBox(width: AppSpacing.sm),
          ],
          Expanded(
            child: Wrap(
              alignment: WrapAlignment.spaceBetween,
              spacing: AppSpacing.md,
              runSpacing: AppSpacing.xs,
              children: [
                Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(title, style: Theme.of(context).textTheme.titleSmall),
                    if (subtitle != null)
                      Text(
                        subtitle!,
                        style: Theme.of(context).textTheme.bodySmall,
                      ),
                  ],
                ),
                ?trailing,
              ],
            ),
          ),
        ],
      ),
    );
    if (onPressed == null) return content;
    return Material(
      color: Colors.transparent,
      child: InkWell(
        onTap: onPressed,
        borderRadius: BorderRadius.circular(AppRadii.small),
        child: ConstrainedBox(
          constraints: const BoxConstraints(
            minHeight: AppDimensions.touchTarget,
          ),
          child: content,
        ),
      ),
    );
  }
}

/// Dates, amounts and transaction meaning are supplied by the owning feature.
class AppTransactionListItem extends StatelessWidget {
  const AppTransactionListItem({
    required this.title,
    required this.dateText,
    required this.amountText,
    this.leading,
    super.key,
  });
  final String title;
  final String dateText;
  final String amountText;
  final Widget? leading;

  @override
  Widget build(BuildContext context) => AppListItem(
    title: title,
    subtitle: dateText,
    leading: leading,
    trailing: Text(amountText, style: Theme.of(context).textTheme.titleSmall),
  );
}
