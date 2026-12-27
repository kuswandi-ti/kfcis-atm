import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:kfcis_atm/app/app_config_provider.dart';
import 'package:kfcis_atm/app/app_router.dart';
import 'package:material_ui/material_ui.dart';

class KfcisApp extends ConsumerWidget {
  const KfcisApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) => MaterialApp.router(
    title: ref.watch(appConfigProvider).displayName,
    debugShowCheckedModeBanner: false,
    routerConfig: ref.watch(appRouterProvider),
  );
}
