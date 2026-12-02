// ignore_for_file: deprecated_member_use
// Facturación. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/theme/tokens.dart';
import '../../core/widgets/app_shell.dart';
import '../../core/widgets/components.dart';

class BillingPage extends StatelessWidget {
  const BillingPage({super.key});

  @override
  Widget build(BuildContext context) => AppShell(
        title: 'Facturación',
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          SurfaceCard(
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('Plan actual', style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: Space.x2),
              const Text('Gratis · 3 escaneos al día'),
              const SizedBox(height: Space.x4),
              Wrap(spacing: Space.x3, runSpacing: Space.x3, children: [
                FilledButton(onPressed: () => context.go('/precios'), child: const Text('Mejorar a Pro')),
                OutlinedButton(
                  onPressed: () => ScaffoldMessenger.of(context).showSnackBar(const SnackBar(
                      content: Text('El portal de Stripe se activa al configurar las claves (modo test).'))),
                  child: const Text('Gestionar suscripción'),
                ),
              ]),
            ]),
          ),
          const SizedBox(height: Space.x6),
          Text('Facturas', style: Theme.of(context).textTheme.titleMedium),
          const EmptyState(
            icon: Icons.receipt_long_outlined,
            title: 'Aún no hay facturas',
            message: 'Cuando contrates un plan de pago, tus facturas aparecerán aquí.',
          ),
        ]),
      );
}
