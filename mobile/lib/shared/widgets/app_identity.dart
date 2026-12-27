import 'package:kfcis_atm/core/theme/app_colors.dart';
import 'package:kfcis_atm/core/theme/app_dimensions.dart';
import 'package:material_ui/material_ui.dart';

/// The caller provides the image/initials and identity label; no profile lookup.
class AppUserAvatar extends StatelessWidget {
  const AppUserAvatar({
    required this.child,
    required this.label,
    this.size = AppAvatarSizes.medium,
    super.key,
  });
  final Widget child;
  final String label;
  final double size;

  @override
  Widget build(BuildContext context) => Semantics(
    label: label,
    image: true,
    child: ExcludeSemantics(
      child: SizedBox.square(
        dimension: size,
        child: ClipOval(
          child: ColoredBox(
            color: AppColors.of(context).surfaceSecondary,
            child: Center(child: child),
          ),
        ),
      ),
    ),
  );
}

class AppProfileInformation extends StatelessWidget {
  const AppProfileInformation({
    required this.name,
    required this.details,
    this.avatar,
    super.key,
  });
  final String name;
  final List<Widget> details;
  final Widget? avatar;

  @override
  Widget build(BuildContext context) => Row(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      if (avatar != null) ...[avatar!, const SizedBox(width: AppSpacing.sm)],
      Expanded(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          spacing: AppSpacing.sm,
          children: [
            Text(name, style: Theme.of(context).textTheme.titleLarge),
            ...details,
          ],
        ),
      ),
    ],
  );
}
