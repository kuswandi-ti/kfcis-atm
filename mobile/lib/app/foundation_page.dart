import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:kfcis_atm/app/app_config_provider.dart';
import 'package:material_ui/material_ui.dart';

/// Technical startup evidence, separate from the product splash/onboarding.
class FoundationPage extends ConsumerWidget {
  const FoundationPage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final config = ref.watch(appConfigProvider);
    return Scaffold(
      body: SafeArea(
        child: Center(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Text(
              'Fondasi aplikasi KFCIS — ${config.environmentLabel}',
              textAlign: TextAlign.center,
            ),
          ),
        ),
      ),
    );
  }
}
