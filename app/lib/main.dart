// ignore_for_file: deprecated_member_use
// ShieldScan — app Flutter (web, Android, iOS, escritorio). by FR · FRPROGRAMITY
import 'package:flutter/material.dart';

import 'core/theme.dart';
import 'features/scan/scan_page.dart';

void main() => runApp(const ShieldScanApp());

class ShieldScanApp extends StatelessWidget {
  const ShieldScanApp({super.key});
  @override
  Widget build(BuildContext context) => MaterialApp(
        title: 'ShieldScan by FR',
        debugShowCheckedModeBanner: false,
        theme: buildTheme(),
        home: const ScanPage(),
      );
}
