import 'package:material_ui/material_ui.dart';

/// Never expose exception text, configuration values, or stack traces in UI.
class StartupFailureApp extends StatelessWidget {
  const StartupFailureApp({super.key});

  @override
  Widget build(BuildContext context) => const MaterialApp(
    debugShowCheckedModeBanner: false,
    home: Scaffold(body: StartupFailureView()),
  );
}

class StartupFailureView extends StatelessWidget {
  const StartupFailureView({super.key});

  @override
  Widget build(BuildContext context) => MediaQuery(
    // A root render failure may occur before MaterialApp supplies inherited UI.
    data: MediaQuery.maybeOf(context) ?? const MediaQueryData(),
    child: const Directionality(
      textDirection: TextDirection.ltr,
      child: ColoredBox(
        color: Color(0xFFFFFFFF),
        child: SafeArea(
          child: Center(
            child: Padding(
              padding: EdgeInsets.all(16),
              child: Text(
                'Aplikasi belum dapat dimulai.\n'
                'Silakan tutup dan buka kembali aplikasi.',
                style: TextStyle(color: Color(0xFF000000), fontSize: 16),
                textAlign: TextAlign.center,
              ),
            ),
          ),
        ),
      ),
    ),
  );
}
