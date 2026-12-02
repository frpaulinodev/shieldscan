// ignore_for_file: deprecated_member_use
// Utilidades de test: arranca la app con tema, tamaño y ruta fijos. by FR · FRPROGRAMITY
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_riverpod/misc.dart' show Override;
import 'package:flutter_test/flutter_test.dart';
import 'package:shieldscan/core/router.dart';
import 'package:shieldscan/core/theme/theme_controller.dart';
import 'package:shieldscan/features/legal/legal.dart';
import 'package:shieldscan/features/scan/impact_counter.dart';
import 'package:shieldscan/features/scan/scan_controller.dart';
import 'package:shieldscan/main.dart';

class FixedTheme extends ThemeController {
  FixedTheme(this.mode);
  final ThemeMode mode;
  @override
  ThemeMode build() => mode;
}

class PresetScan extends ScanController {
  @override
  ScanState build() => const ScanState(status: ScanStatus.done, host: 'ejemplo.com', report: sampleReport);
}

const sampleReport = <String, dynamic>{
  'score': 72,
  'grade': 'C',
  'findings': [
    {
      'severity': 'high',
      'title': 'Falta HSTS',
      'detail': 'El sitio no obliga a usar HTTPS.',
      'fix': 'Agrega la cabecera Strict-Transport-Security.',
      'guides': {'nginx': 'add_header Strict-Transport-Security "max-age=31536000" always;'},
      'docs': 'https://developer.mozilla.org/docs/Web/HTTP/Headers/Strict-Transport-Security',
    },
    {'severity': 'medium', 'title': 'CSP con unsafe-inline', 'detail': 'La política permite scripts en línea.'},
    {'severity': 'low', 'title': 'Falta security.txt', 'detail': 'No hay un contacto de seguridad público.'},
    {'severity': 'ok', 'title': 'HTTPS activo', 'detail': 'El certificado es válido.'},
  ],
};

Future<void> pumpApp(
  WidgetTester t, {
  String route = '/',
  Size size = const Size(1280, 900),
  ThemeMode mode = ThemeMode.dark,
  bool withReport = false,
  List<Override> overrides = const [],
}) async {
  // rootBundle no completa bajo FakeAsync: los tests leen los .md del disco.
  legalLoader = (d) => legalDocs.containsKey(d)
      ? Future.value(File('assets/legal/$d.md').readAsStringSync())
      : Future.error('Documento no encontrado');
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  t.platformDispatcher.accessibilityFeaturesTestValue = const FakeAccessibilityFeatures(disableAnimations: true);
  addTearDown(() {
    t.view.resetPhysicalSize();
    t.view.resetDevicePixelRatio();
    t.platformDispatcher.clearAccessibilityFeaturesTestValue();
  });
  await t.pumpWidget(ProviderScope(
    key: UniqueKey(),
    overrides: [
      themeModeProvider.overrideWith(() => FixedTheme(mode)),
      if (withReport) scanProvider.overrideWith(PresetScan.new),
      impactProvider.overrideWith((_) async => const Impact(1234, 56)),
      ...overrides,
    ],
    child: ShieldScanApp(fonts: false, router: buildRouter(initial: route)),
  ));
  await t.pumpAndSettle();
}
