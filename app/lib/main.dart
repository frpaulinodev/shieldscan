// ignore_for_file: deprecated_member_use
// ShieldScan — app Flutter (web, Android, iOS, escritorio). by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import 'core/router.dart';
import 'core/theme/app_theme.dart';
import 'core/theme/theme_controller.dart';

void main() => runApp(const ProviderScope(child: ShieldScanApp()));

class ShieldScanApp extends ConsumerStatefulWidget {
  const ShieldScanApp({super.key, this.fonts = true, this.router});
  final bool fonts;
  final GoRouter? router;
  @override
  ConsumerState<ShieldScanApp> createState() => _ShieldScanAppState();
}

class _ShieldScanAppState extends ConsumerState<ShieldScanApp> {
  late final GoRouter _router = widget.router ?? buildRouter();

  @override
  Widget build(BuildContext context) => MaterialApp.router(
        title: 'ShieldScan by FR',
        debugShowCheckedModeBanner: false,
        theme: buildTheme(Brightness.light, fonts: widget.fonts),
        darkTheme: buildTheme(Brightness.dark, fonts: widget.fonts),
        themeMode: ref.watch(themeModeProvider),
        routerConfig: _router,
      );
}
