// ignore_for_file: deprecated_member_use
// Golden tests: pantallas principales en móvil y escritorio, claro y oscuro. by FR · FRPROGRAMITY
// Regenerar: flutter test --update-goldens test/golden_test.dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'helpers.dart';

void main() {
  setUp(() => SharedPreferences.setMockInitialValues({}));

  const screens = {
    'landing': ('/', false),
    'resultado': ('/resultado', true),
    'registro': ('/registro', false),
    'panel': ('/panel', false),
    'precios': ('/precios', false),
    'legal': ('/legal/terminos', false),
    'cuenta': ('/cuenta', false),
  };
  const sizes = {'movil': Size(390, 1600), 'escritorio': Size(1280, 1400)};
  const modes = {'oscuro': ThemeMode.dark, 'claro': ThemeMode.light};

  for (final s in screens.entries) {
    for (final sz in sizes.entries) {
      for (final m in modes.entries) {
        testWidgets('golden ${s.key} ${sz.key} ${m.key}', (t) async {
          await pumpApp(t, route: s.value.$1, size: sz.value, mode: m.value, withReport: s.value.$2);
          await expectLater(find.byType(MaterialApp), matchesGoldenFile('goldens/${s.key}_${sz.key}_${m.key}.png'));
        });
      }
    }
  }
}
