// ignore_for_file: deprecated_member_use
// Misma prueba que integration_test/flow_test.dart, ejecutable sin dispositivo (CI).
// Flujo completo: escanear → ver resultado → registrarse → pagar (modo test). by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shieldscan/core/api_client.dart';
import 'package:shieldscan/core/router.dart';
import 'package:shieldscan/features/scan/scan_controller.dart';
import 'package:shieldscan/main.dart';

const _report = <String, dynamic>{
  'score': 72,
  'grade': 'C',
  'findings': [
    {'severity': 'high', 'title': 'Falta HSTS', 'detail': 'El sitio no obliga a usar HTTPS.'},
    {'severity': 'ok', 'title': 'HTTPS activo', 'detail': 'El certificado es válido.'},
  ],
};

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  testWidgets('escanear → resultado → registrarse → pagar en modo test', (t) async {
    final router = buildRouter();
    await t.pumpWidget(ProviderScope(
      overrides: [scanFnProvider.overrideWithValue((_) async => const ApiResult(true, _report))],
      child: ShieldScanApp(fonts: false, router: router),
    ));
    await t.pumpAndSettle();

    // 1. Escanear
    await t.enterText(find.widgetWithText(TextField, 'Dominio o URL'), 'ejemplo.com');
    await t.tap(find.text('Escanear'));
    await t.pumpAndSettle(const Duration(seconds: 3));

    // 2. Resultado
    expect(find.text('Falta HSTS'), findsWidgets);

    // 3. Registro (la casilla de términos es obligatoria)
    router.go('/registro');
    await t.pumpAndSettle();
    await t.enterText(find.widgetWithText(TextFormField, 'Email'), 'dueno@ejemplo.com');
    await t.enterText(find.widgetWithText(TextFormField, 'Contraseña'), 'Clave-Segura-123!');
    await t.tap(find.text('Crear cuenta').last);
    await t.pumpAndSettle();
    expect(find.text('Debes aceptar para crear la cuenta.'), findsOneWidget);
    await t.tap(find.byType(CheckboxListTile));
    await t.tap(find.text('Crear cuenta').last);
    await t.pumpAndSettle();

    await t.pump(const Duration(seconds: 5)); // deja que se cierre el SnackBar del registro
    await t.pumpAndSettle();

    // 4. Pago en modo test (Stripe se activa al poner las claves)
    router.go('/facturacion');
    await t.pumpAndSettle();
    await t.tap(find.text('Gestionar suscripción'));
    await t.pump(const Duration(milliseconds: 500)); // el SnackBar se cierra solo
    expect(find.textContaining('contrata un plan'), findsOneWidget);
  });
}
