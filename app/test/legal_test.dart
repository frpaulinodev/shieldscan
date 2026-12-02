// ignore_for_file: deprecated_member_use
// Tests de la Fase 7: documentos legales, consentimiento y datos de cuenta. by FR · FRPROGRAMITY
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:shieldscan/core/api_client.dart';
import 'package:shieldscan/features/auth/auth_page.dart';
import 'package:shieldscan/features/legal/legal.dart';

import 'helpers.dart';

void main() {
  testWidgets('los 6 documentos cargan con aviso y crédito', (t) async {
    for (final doc in legalDocs.keys) {
      await pumpApp(t, route: '/legal/$doc');
      expect(find.textContaining(legalNotice), findsOneWidget, reason: doc);
      expect(find.textContaining('© 2026 ShieldScan · by FR · FRPROGRAMITY'), findsWidgets, reason: doc);
    }
  });

  testWidgets('documento desconocido muestra estado de error', (t) async {
    await pumpApp(t, route: '/legal/inexistente');
    expect(find.text('No pudimos cargar el documento'), findsOneWidget);
  });

  testWidgets('el pie de página enlaza a todos los documentos', (t) async {
    await pumpApp(t, route: '/');
    for (final label in legalDocs.values) {
      expect(find.text(label), findsWidgets, reason: label);
    }
  });

  test('los assets de la app son idénticos a legal/ y llevan el aviso', () {
    for (final doc in legalDocs.keys) {
      final a = File('assets/legal/$doc.md').readAsStringSync().replaceAll('\r\n', '\n');
      final b = File('../legal/$doc.md').readAsStringSync().replaceAll('\r\n', '\n');
      expect(a, b, reason: doc);
      expect(a, contains(legalNotice));
    }
  });

  testWidgets('exportar muestra los datos y avisa sin sesión', (t) async {
    final ok = AccountActions(export: () async => const ApiResult(true, {}, raw: '{"email":"a@b.com"}'));
    await pumpAccount(t, ok);
    await t.tap(find.text('Exportar mis datos'));
    await t.pumpAndSettle();
    expect(find.text('Tus datos (JSON)'), findsOneWidget);
    expect(find.textContaining('a@b.com'), findsOneWidget);

    final no = AccountActions(export: () async => const ApiResult(false, {}));
    await pumpAccount(t, no);
    await t.tap(find.text('Exportar mis datos'));
    await t.pumpAndSettle();
    expect(find.text('Inicia sesión para exportar tus datos.'), findsOneWidget);
  });

  testWidgets('borrar cuenta llama al backend tras confirmar', (t) async {
    var calls = 0;
    final a = AccountActions(delete: () async {
      calls++;
      return const ApiResult(false, {});
    });
    await pumpAccount(t, a);
    await t.tap(find.text('Borrar mi cuenta'));
    await t.pumpAndSettle();
    await t.tap(find.widgetWithText(FilledButton, 'Borrar'));
    await t.pumpAndSettle();
    expect(calls, 1);
    expect(find.text('Inicia sesión para borrar tu cuenta.'), findsOneWidget);
  });
}

Future<void> pumpAccount(WidgetTester t, AccountActions a) async {
  t.view.physicalSize = const Size(1280, 900);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.resetPhysicalSize);
  addTearDown(t.view.resetDevicePixelRatio);
  final router = GoRouter(routes: [GoRoute(path: '/', builder: (_, __) => AccountPage(actions: a))]);
  await t.pumpWidget(ProviderScope(child: MaterialApp.router(routerConfig: router)));
  await t.pumpAndSettle();
}
