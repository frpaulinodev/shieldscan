// ignore_for_file: deprecated_member_use
// Planes y pantalla de precios. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/responsive.dart';
import '../../core/theme/tokens.dart';
import '../../core/widgets/app_shell.dart';
import '../../core/widgets/components.dart';

/// Tres tarjetas de plan en rejilla responsive.
class PlansGrid extends StatelessWidget {
  const PlansGrid({super.key});

  @override
  Widget build(BuildContext context) {
    final cards = [
      PlanCard(
        name: 'Gratis',
        price: '\$0',
        features: const ['3 escaneos al día', 'Resultado básico'],
        cta: 'Escanear gratis',
        onTap: () => context.go('/'),
      ),
      PlanCard(
        name: 'Pro',
        price: '\$7/mes',
        note: 'o \$59/año · 7 días de prueba sin tarjeta',
        highlighted: true,
        features: const ['Escaneos ilimitados', 'Historial', 'Reporte PDF', '3 monitores semanales', 'Alertas por email'],
        cta: 'Probar Pro',
        onTap: () => context.go('/acceso'),
      ),
      PlanCard(
        name: 'Agency',
        price: '\$25/mes',
        features: const ['25 monitores diarios', 'PDF con tu marca', 'API key', 'Varios clientes'],
        cta: 'Elegir Agency',
        onTap: () => context.go('/acceso'),
      ),
    ];
    final cols = columnsOf(context);
    if (cols == 1) {
      return Column(children: [for (final c in cards) Padding(padding: const EdgeInsets.only(bottom: Space.x4), child: c)]);
    }
    return Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
      for (var i = 0; i < cards.length; i++) ...[
        if (i > 0) const SizedBox(width: Space.x4),
        Expanded(child: cards[i]),
      ],
    ]);
  }
}

class PricingPage extends StatelessWidget {
  const PricingPage({super.key});

  @override
  Widget build(BuildContext context) => AppShell(
        title: 'Precios',
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          const Text('Empieza gratis. Mejora cuando necesites monitoreo, historial y reportes.'),
          const SizedBox(height: Space.x6),
          const PlansGrid(),
          const SizedBox(height: Space.x6),
          SurfaceCard(
            child: Row(children: [
              Icon(Icons.build_circle_outlined, color: Theme.of(context).colorScheme.primary),
              const SizedBox(width: Space.x3),
              const Expanded(child: Text('¿Prefieres que lo arreglemos por ti? FRPROGRAMITY corrige los fallos por un precio fijo.')),
            ]),
          ),
        ]),
      );
}
