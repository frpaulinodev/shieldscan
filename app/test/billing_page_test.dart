// ignore_for_file: deprecated_member_use
// Pruebas de la página de facturación. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:shieldscan/core/api_client.dart';
import 'package:shieldscan/features/billing/billing_page.dart';

Widget _app(BillingPage p) => ProviderScope(child: MaterialApp.router(
    routerConfig: GoRouter(routes: [GoRoute(path: '/', builder: (_, __) => p)])));

void main() {
  testWidgets('prueba gratis: éxito', (t) async {
    await t.binding.setSurfaceSize(const Size(1000, 900));
    await t.pumpWidget(_app(BillingPage(trial: () async => const ApiResult(true, {}))));
    await t.tap(find.text('Probar Pro 7 días gratis'));
    await t.pump();
    expect(find.textContaining('7 días de Pro'), findsOneWidget);
  });

  testWidgets('prueba gratis: ya usada', (t) async {
    await t.binding.setSurfaceSize(const Size(1000, 900));
    await t.pumpWidget(_app(BillingPage(
        trial: () async => const ApiResult(false, {'error': 'La prueba gratis ya se usó'}))));
    await t.tap(find.text('Probar Pro 7 días gratis'));
    await t.pump();
    expect(find.textContaining('ya se usó'), findsOneWidget);
  });

  testWidgets('portal sin suscripción muestra el error del servidor', (t) async {
    await t.binding.setSurfaceSize(const Size(1000, 900));
    await t.pumpWidget(_app(BillingPage(
        portal: () async => const ApiResult(false, {'error': 'todavía no tienes una suscripción'}))));
    await t.tap(find.text('Gestionar suscripción'));
    await t.pump();
    expect(find.textContaining('todavía no tienes'), findsOneWidget);
  });

  testWidgets('fallo de red no rompe la página', (t) async {
    await t.binding.setSurfaceSize(const Size(1000, 900));
    await t.pumpWidget(_app(BillingPage(portal: () async => throw Exception('sin red'))));
    await t.tap(find.text('Gestionar suscripción'));
    await t.pump();
    expect(find.textContaining('No se pudo conectar'), findsOneWidget);
  });
}
