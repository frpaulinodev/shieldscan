// ignore_for_file: deprecated_member_use
// Tests de widgets de la app. by FR · FRPROGRAMITY
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter/material.dart';
import 'package:shieldscan/features/scan/finding_guides.dart';
import 'package:shieldscan/main.dart';

void main() {
  test('sortedGuides ordena plataformas conocidas y tolera datos nulos', () {
    final g = sortedGuides({'wordpress': 'w', 'nginx': 'n', 'otro': 'x', 'apache': ''});
    expect(g.map((e) => e.key), ['nginx', 'wordpress', 'otro']);
    expect(sortedGuides(null), isEmpty);
  });

  testWidgets('la pantalla inicial muestra el escáner', (tester) async {
    await tester.pumpWidget(const ShieldScanApp());
    expect(find.text('ShieldScan'), findsOneWidget);
    expect(find.text('Escanear'), findsOneWidget);
  });

  testWidgets('FindingGuides cambia de plataforma y muestra la documentación', (tester) async {
    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: FindingGuides(
          guides: sortedGuides({'nginx': 'add_header X;', 'apache': 'Header set X'}),
          docs: 'https://docs.example/x',
        ),
      ),
    ));
    expect(find.text('add_header X;'), findsOneWidget);
    await tester.tap(find.text('Apache'));
    await tester.pumpAndSettle();
    expect(find.text('Header set X'), findsOneWidget);
    expect(find.textContaining('https://docs.example/x'), findsOneWidget);
  });
}
