import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:kfcis_atm/app/foundation_page.dart';
import 'package:kfcis_atm/app/startup_failure_app.dart';

/// Only the approved technical foundation route is assembled in this task.
final appRouterProvider = Provider<GoRouter>((ref) {
  final router = GoRouter(
    errorBuilder: (context, state) => const StartupFailureView(),
    routes: [
      GoRoute(
        path: '/',
        name: 'foundation',
        builder: (context, state) => const FoundationPage(),
      ),
    ],
  );
  ref.onDispose(router.dispose);
  return router;
});
