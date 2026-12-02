// ignore_for_file: deprecated_member_use
// Tests de widgets y flujos de la app. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:shieldscan/core/api_client.dart';
import 'package:shieldscan/core/theme/theme_controller.dart';
import 'package:shieldscan/core/theme/tokens.dart';
import 'package:shieldscan/core/widgets/components.dart';
import 'package:shieldscan/features/scan/finding_guides.dart';
import 'package:shieldscan/features/scan/scan_controller.dart';

import 'helpers.dart';

Widget _wrap(Widget w, {Brightness b = Brightness.dark}) => MaterialApp(
      theme: ThemeData(brightness: b, extensions: [b == Brightness.dark ? ShieldTokens.dark : ShieldTokens.light]),
      home: Scaffold(body: Center(child: w)),
    );

void main() {
  setUp(() => SharedPreferences.setMockInitialValues({}));

  test('sortedGuides ordena plataformas conocidas y tolera datos nulos', () {
    final g = sortedGuides({'wordpress': 'w', 'nginx': 'n', 'otro': 'x', 'apache': ''});
    expect(g.map((e) => e.key), ['nginx', 'wordpress', 'otro']);
    expect(sortedGuides(null), isEmpty);
  });

  test('severityOf mapea y desconocidos son altos', () {
    expect(severityOf('ok'), Severity.ok);
    expect(severityOf('low'), Severity.low);
    expect(severityOf('medium'), Severity.medium);
    expect(severityOf('critical'), Severity.high);
    expect(Severity.high.label, 'Alto');
  });

  testWidgets('SeverityChip muestra icono y texto, no solo color', (t) async {
    await t.pumpWidget(_wrap(const SeverityChip(Severity.medium)));
    expect(find.text('Medio'), findsOneWidget);
    expect(find.byIcon(Icons.warning_amber_rounded), findsOneWidget);
  });

  testWidgets('ScoreGauge cuenta de 0 a N', (t) async {
    await t.pumpWidget(_wrap(const ScoreGauge(score: 80, grade: 'B')));
    expect(find.text('0 / 100'), findsOneWidget);
    await t.pumpAndSettle();
    expect(find.text('80 / 100'), findsOneWidget);
    expect(find.text('B'), findsOneWidget);
  });

  testWidgets('EmptyState y PlanCard dibujan su contenido y aceptan toques', (t) async {
    var taps = 0;
    await t.pumpWidget(_wrap(SingleChildScrollView(
      child: Column(children: [
        const EmptyState(icon: Icons.history, title: 'Vacío', message: 'Nada aún'),
        PlanCard(name: 'Pro', price: '\$7/mes', features: const ['PDF'], highlighted: true, cta: 'Probar', onTap: () => taps++),
      ]),
    )));
    expect(find.text('Vacío'), findsOneWidget);
    expect(find.text('Popular'), findsOneWidget);
    await t.tap(find.text('Probar'));
    expect(taps, 1);
  });

  testWidgets('CodeSnippet muestra el código y un botón de copiar', (t) async {
    await t.pumpWidget(_wrap(const CodeSnippet('add_header X;')));
    expect(find.text('add_header X;'), findsOneWidget);
    expect(find.byTooltip('Copiar'), findsOneWidget);
  });

  testWidgets('RadarScan se dibuja y se destruye sin dejar animaciones', (t) async {
    await t.pumpWidget(_wrap(const RadarScan()));
    await t.pump(const Duration(milliseconds: 500));
    expect(find.byType(RadarScan), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('la pantalla inicial muestra el escáner, precios y FAQ', (t) async {
    await pumpApp(t);
    expect(find.text('¿Qué tan segura es tu web?'), findsOneWidget);
    expect(find.text('Escanear'), findsOneWidget);
    expect(find.text('Preguntas frecuentes'), findsOneWidget);
    expect(find.textContaining('by FR · FRPROGRAMITY'), findsOneWidget);
  });

  testWidgets('en móvil el menú abre un drawer con la navegación', (t) async {
    await pumpApp(t, size: const Size(390, 800));
    await t.tap(find.byTooltip('Abrir menú'));
    await t.pumpAndSettle();
    await t.tap(find.descendant(of: find.byType(Drawer), matching: find.text('Precios')));
    await t.pumpAndSettle();
    expect(find.text('Empieza gratis. Mejora cuando necesites monitoreo, historial y reportes.'), findsOneWidget);
  });

  testWidgets('el botón de tema cambia y guarda la preferencia', (t) async {
    await t.pumpWidget(const ProviderScope(child: _ThemeProbe()));
    await t.pumpAndSettle();
    expect(find.text('dark'), findsOneWidget);
    await t.tap(find.byType(ElevatedButton));
    await t.pumpAndSettle();
    expect(find.text('light'), findsOneWidget);
    expect((await SharedPreferences.getInstance()).getString('theme_mode'), 'light');
  });

  testWidgets('escanear con dominio vacío muestra error y con éxito va al resultado', (t) async {
    await pumpApp(t, overrides: [
      scanFnProvider.overrideWithValue((_) async => const ApiResult(true, sampleReport)),
    ]);
    await t.tap(find.text('Escanear'));
    await t.pumpAndSettle();
    expect(find.text('Escribe el dominio que quieres revisar.'), findsOneWidget);
    await t.enterText(find.byType(TextField), 'ejemplo.com');
    await t.tap(find.text('Escanear'));
    await t.pumpAndSettle();
    expect(find.text('Resultado'), findsOneWidget);
    expect(find.text('Falta HSTS'), findsOneWidget);
    expect(find.text('72 / 100'), findsOneWidget);
  });

  testWidgets('error de la API se muestra en la landing', (t) async {
    await pumpApp(t, overrides: [
      scanFnProvider.overrideWithValue((_) async => const ApiResult(false, {'error': 'Host no permitido'})),
    ]);
    await t.enterText(find.byType(TextField), '127.0.0.1');
    await t.tap(find.text('Escanear'));
    await t.pumpAndSettle();
    expect(find.text('Host no permitido'), findsOneWidget);
  });

  testWidgets('resultado sin escaneo previo muestra estado vacío', (t) async {
    await pumpApp(t, route: '/resultado');
    expect(find.text('Todavía no has escaneado nada'), findsOneWidget);
  });

  testWidgets('FindingGuides cambia de plataforma y muestra la documentación', (tester) async {
    await tester.pumpWidget(MaterialApp(
      theme: ThemeData(extensions: [ShieldTokens.dark]),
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

  testWidgets('registro exige aceptar términos y valida email/contraseña', (t) async {
    await pumpApp(t, route: '/registro');
    await t.tap(find.widgetWithText(FilledButton, 'Crear cuenta'));
    await t.pumpAndSettle();
    expect(find.text('Escribe un email válido.'), findsOneWidget);
    expect(find.text('Usa al menos 10 caracteres.'), findsOneWidget);
    expect(find.text('Debes aceptar para crear la cuenta.'), findsOneWidget);
    expect(find.text('Acepto los Términos y la Política de Privacidad'), findsOneWidget);
  });

  testWidgets('cuenta, facturación, panel, precios y legal cargan', (t) async {
    for (final (route, text) in [
      ('/cuenta', 'Exportar mis datos'),
      ('/facturacion', 'Aún no hay facturas'),
      ('/panel', 'Aún no tienes monitores'),
      ('/precios', 'Agency'),
      ('/legal/terminos', 'Términos y Condiciones'),
      ('/legal/privacidad', 'Política de Privacidad'),
    ]) {
      await pumpApp(t, route: route);
      expect(find.text(text), findsWidgets, reason: route);
    }
  });

  testWidgets('borrar cuenta pide confirmación', (t) async {
    await pumpApp(t, route: '/cuenta');
    await t.tap(find.text('Borrar mi cuenta'));
    await t.pumpAndSettle();
    expect(find.text('¿Borrar tu cuenta?'), findsOneWidget);
    await t.tap(find.text('Cancelar'));
    await t.pumpAndSettle();
    expect(find.text('¿Borrar tu cuenta?'), findsNothing);
  });
}

class _ThemeProbe extends ConsumerWidget {
  const _ThemeProbe();
  @override
  Widget build(BuildContext context, WidgetRef ref) => MaterialApp(
        home: Column(children: [
          Text(ref.watch(themeModeProvider).name),
          ElevatedButton(onPressed: () => ref.read(themeModeProvider.notifier).toggle(), child: const Text('t')),
        ]),
      );
}
