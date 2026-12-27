import 'package:kfcis_atm/core/theme/app_dimensions.dart';
import 'package:kfcis_atm/shared/widgets/app_button.dart';
import 'package:material_ui/material_ui.dart';

/// The caller decides whether the result is empty; assets and copy are supplied.
class AppEmptyState extends StatelessWidget {
  const AppEmptyState({
    required this.title,
    required this.message,
    this.illustration,
    super.key,
  });
  final String title;
  final String message;
  final Widget? illustration;

  @override
  Widget build(BuildContext context) => _FeedbackContent(
    title: title,
    message: message,
    illustration: illustration,
  );
}

class _FeedbackContent extends StatelessWidget {
  const _FeedbackContent({
    required this.title,
    required this.message,
    this.illustration,
  });
  final String title;
  final String message;
  final Widget? illustration;

  @override
  Widget build(BuildContext context) => Column(
    mainAxisSize: MainAxisSize.min,
    spacing: AppSpacing.md,
    children: [
      ?illustration,
      Text(
        title,
        textAlign: TextAlign.center,
        style: Theme.of(context).textTheme.titleMedium,
      ),
      Text(message, textAlign: TextAlign.center),
    ],
  );
}

/// A retry action exists only when the caller explicitly supplies one.
class AppErrorState extends StatelessWidget {
  const AppErrorState({
    required this.title,
    required this.message,
    this.illustration,
    this.onRetry,
    this.retryLabel,
    this.retrying = false,
    super.key,
  }) : assert(onRetry == null || retryLabel != null);
  final String title;
  final String message;
  final Widget? illustration;
  final VoidCallback? onRetry;
  final String? retryLabel;
  final bool retrying;

  @override
  Widget build(BuildContext context) => Column(
    mainAxisSize: MainAxisSize.min,
    spacing: AppSpacing.md,
    children: [
      _FeedbackContent(
        title: title,
        message: message,
        illustration: illustration,
      ),
      if (onRetry != null)
        AppButton(label: retryLabel!, onPressed: onRetry, loading: retrying),
    ],
  );
}

class AppLoadingIndicator extends StatelessWidget {
  const AppLoadingIndicator({required this.label, super.key});
  final String label;

  @override
  Widget build(BuildContext context) => Column(
    mainAxisSize: MainAxisSize.min,
    spacing: AppSpacing.sm,
    children: [
      CircularProgressIndicator(semanticsLabel: label),
      Text(label, textAlign: TextAlign.center),
    ],
  );
}
