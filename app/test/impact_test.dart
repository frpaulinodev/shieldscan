// ignore_for_file: deprecated_member_use
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shieldscan/features/scan/impact_counter.dart';

Widget _wrap(Future<Impact?> Function() f) => ProviderScope(
      overrides: [impactProvider.overrideWith((_) => f())],
      child: const MaterialApp(home: Scaffold(body: ImpactCounter())),
    );

void main() {
  testWidgets('muestra los contadores públicos', (t) async {
    await t.pumpWidget(_wrap(() async => const Impact(1234, 56)));
    await t.pumpAndSettle();
    expect(find.text('1234'), findsOneWidget);
    expect(find.text('56'), findsOneWidget);
    expect(find.text('fallos de seguridad detectados'), findsOneWidget);
  });

  testWidgets('si la API falla no muestra nada', (t) async {
    await t.pumpWidget(_wrap(() async => null));
    await t.pumpAndSettle();
    expect(find.byType(Card), findsNothing);
    expect(find.textContaining('sitios'), findsNothing);
  });

  test('Impact.fromJson tolera campos ausentes', () {
    final i = Impact.fromJson(const {});
    expect(i.findingsDetected, 0);
    expect(i.sitesImproved, 0);
  });
}
