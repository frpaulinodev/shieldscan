// ignore_for_file: deprecated_member_use
// Facturación. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../core/api_client.dart';
import '../../core/theme/tokens.dart';
import '../../core/widgets/app_shell.dart';
import '../../core/widgets/components.dart';

class BillingPage extends StatefulWidget {
  const BillingPage({super.key, this.portal, this.trial});

  /// Inyectables para pruebas; por defecto llaman a la API real.
  final Future<ApiResult> Function()? portal;
  final Future<ApiResult> Function()? trial;

  @override
  State<BillingPage> createState() => _BillingPageState();
}

class _BillingPageState extends State<BillingPage> {
  bool _busy = false;

  void _say(String m) => ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(m)));

  Future<void> _portal() async {
    setState(() => _busy = true);
    try {
      final r = await (widget.portal ?? ApiClient.portal)();
      final url = r.data['url'] as String?;
      if (r.ok && url != null) {
        await launchUrl(Uri.parse(url), webOnlyWindowName: '_self');
      } else {
        _say((r.data['error'] as String?) ?? 'Inicia sesión y contrata un plan para gestionar tu suscripción.');
      }
    } catch (_) {
      _say('No se pudo conectar con el servidor. Inténtalo de nuevo.');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _trial() async {
    setState(() => _busy = true);
    try {
      final r = await (widget.trial ?? ApiClient.startTrial)();
      _say(r.ok
          ? '¡Listo! Tienes 7 días de Pro sin tarjeta.'
          : (r.data['error'] as String?) ?? 'Inicia sesión para activar la prueba.');
    } catch (_) {
      _say('No se pudo conectar con el servidor. Inténtalo de nuevo.');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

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
                OutlinedButton(onPressed: _busy ? null : _trial, child: const Text('Probar Pro 7 días gratis')),
                OutlinedButton(onPressed: _busy ? null : _portal, child: const Text('Gestionar suscripción')),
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
