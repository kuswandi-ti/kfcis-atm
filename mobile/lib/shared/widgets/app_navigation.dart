import 'package:kfcis_atm/core/theme/app_colors.dart';
import 'package:kfcis_atm/core/theme/app_dimensions.dart';
import 'package:kfcis_atm/core/theme/app_typography.dart';
import 'package:material_ui/material_ui.dart';

@immutable
class AppNavigationItem {
  const AppNavigationItem({required this.label, required this.icon});
  final String label;
  final Widget icon;
}

/// No routes, shell, fetching or session decisions belong to this visual bar.
class AppBottomNavigationBar extends StatelessWidget {
  const AppBottomNavigationBar({
    required this.items,
    required this.selectedIndex,
    required this.onSelected,
    super.key,
  }) : assert(selectedIndex >= 0);
  final List<AppNavigationItem> items;
  final int selectedIndex;
  final ValueChanged<int> onSelected;

  @override
  Widget build(BuildContext context) {
    assert(items.length > 1);
    assert(selectedIndex < items.length);
    final colors = AppColors.of(context);
    return SafeArea(
      top: false,
      child: Material(
        color: colors.surface,
        borderRadius: BorderRadius.circular(AppRadii.xlarge),
        child: Padding(
          padding: const EdgeInsets.all(AppSpacing.sm),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              for (var i = 0; i < items.length; i++)
                Expanded(
                  child: Semantics(
                    selected: i == selectedIndex,
                    child: TextButton(
                      onPressed: () {
                        if (i != selectedIndex) onSelected(i);
                      },
                      style: ButtonStyle(
                        minimumSize: const WidgetStatePropertyAll(
                          Size(
                            AppDimensions.touchTarget,
                            AppDimensions.touchTarget,
                          ),
                        ),
                        padding: const WidgetStatePropertyAll(
                          EdgeInsets.all(AppSpacing.xs),
                        ),
                        backgroundColor: WidgetStatePropertyAll(
                          i == selectedIndex
                              ? colors.primaryLight
                              : colors.surface,
                        ),
                        foregroundColor: WidgetStatePropertyAll(
                          i == selectedIndex
                              ? colors.primary
                              : colors.textSecondary,
                        ),
                        shape: WidgetStatePropertyAll(
                          RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(AppRadii.large),
                          ),
                        ),
                        overlayColor: const WidgetStatePropertyAll(
                          Colors.transparent,
                        ),
                        side: WidgetStateProperty.resolveWith(
                          (states) => BorderSide(
                            color: states.contains(WidgetState.focused)
                                ? colors.textPrimary
                                : Colors.transparent,
                            width: AppDimensions.borderEmphasis,
                          ),
                        ),
                      ),
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          ExcludeSemantics(child: items[i].icon),
                          const SizedBox(height: AppSpacing.xs),
                          Text(
                            items[i].label,
                            textAlign: TextAlign.center,
                            style: AppTypography.navigation.copyWith(
                              color: i == selectedIndex
                                  ? colors.textPrimary
                                  : colors.textSecondary,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class AppBackNavigation extends StatelessWidget {
  const AppBackNavigation({
    required this.onPressed,
    this.label = 'Kembali',
    super.key,
  });
  final VoidCallback? onPressed;
  final String label;

  @override
  Widget build(BuildContext context) => IconButton(
    tooltip: label,
    onPressed: onPressed,
    icon: const Icon(Icons.arrow_back),
  );
}
