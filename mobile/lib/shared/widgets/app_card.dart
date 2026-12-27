import 'package:kfcis_atm/core/theme/app_dimensions.dart';
import 'package:material_ui/material_ui.dart';

/// Rounded surface shared by the four approved content patterns.
class AppCard extends StatelessWidget {
  const AppCard({required this.child, this.compact = false, super.key});

  final Widget child;
  final bool compact;

  @override
  Widget build(BuildContext context) => Card(
    child: Padding(
      padding: EdgeInsets.all(
        compact
            ? AppDimensions.contentPaddingCompact
            : AppDimensions.contentPadding,
      ),
      child: child,
    ),
  );
}

class AppSummaryCard extends StatelessWidget {
  const AppSummaryCard({required this.label, required this.value, super.key});
  final String label;
  final String value;

  @override
  Widget build(BuildContext context) => AppCard(
    child: Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(label, style: Theme.of(context).textTheme.bodyMedium),
        const SizedBox(height: AppSpacing.sm),
        Text(value, style: Theme.of(context).textTheme.displaySmall),
      ],
    ),
  );
}

class AppInformationCard extends StatelessWidget {
  const AppInformationCard({
    required this.children,
    this.compact = false,
    super.key,
  });
  final List<Widget> children;
  final bool compact;

  @override
  Widget build(BuildContext context) => AppCard(
    compact: compact,
    child: Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: AppSpacing.md,
      children: children,
    ),
  );
}

class AppListCard extends StatelessWidget {
  const AppListCard({required this.children, super.key});
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => AppCard(
    child: Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (var i = 0; i < children.length; i++) ...[
          if (i > 0)
            const Divider(
              height: AppSpacing.xxl,
              thickness: AppDimensions.borderThin,
            ),
          children[i],
        ],
      ],
    ),
  );
}

class AppDetailCard extends StatelessWidget {
  const AppDetailCard({required this.children, super.key});
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => AppInformationCard(children: children);
}
