import 'package:kfcis_atm/shared/widgets/app_information.dart';
import 'package:kfcis_atm/shared/widgets/app_list_item.dart';
import 'package:material_ui/material_ui.dart';

/// One supplied savings type per item; no merging or aggregation is performed.
class AppSavingsSummaryItem extends StatelessWidget {
  const AppSavingsSummaryItem({
    required this.label,
    required this.amountText,
    this.leading,
    super.key,
  });
  final String label;
  final String amountText;
  final Widget? leading;

  @override
  Widget build(BuildContext context) => AppListItem(
    title: label,
    leading: leading,
    trailing: AppAmountDisplay(text: amountText),
  );
}

class AppLoanSummaryItem extends StatelessWidget {
  const AppLoanSummaryItem({
    required this.label,
    required this.amountText,
    this.description,
    this.leading,
    super.key,
  });
  final String label;
  final String amountText;
  final String? description;
  final Widget? leading;

  @override
  Widget build(BuildContext context) => AppListItem(
    title: label,
    subtitle: description,
    leading: leading,
    trailing: AppAmountDisplay(text: amountText),
  );
}
