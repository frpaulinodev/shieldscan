// ignore_for_file: deprecated_member_use
// Landing: hero + escáner + beneficios + precios + preguntas frecuentes. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../core/responsive.dart';
import '../../core/theme/tokens.dart';
import '../../core/widgets/app_shell.dart';
import '../../core/widgets/components.dart';
import '../billing/plans.dart';
import 'impact_counter.dart';
import 'scan_controller.dart';

class ScanPage extends ConsumerStatefulWidget {
  const ScanPage({super.key});
  @override
  ConsumerState<ScanPage> createState() => _ScanPageState();
}

class _ScanPageState extends ConsumerState<ScanPage> {
  final _ctrl = TextEditingController();

  @override
  void dispose() {
    _ctrl.dispose();
    super.dispose();
  }

  Future<void> _scan() async {
    final ok = await ref.read(scanProvider.notifier).scan(_ctrl.text);
    if (ok && mounted) context.go('/resultado');
  }

  @override
  Widget build(BuildContext context) {
    final s = ref.watch(scanProvider);
    final loading = s.status == ScanStatus.loading;
    final tt = Theme.of(context).textTheme;
    final mobile = isMobile(context);
    return AppShell(
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        const SizedBox(height: Space.x8),
        Semantics(
          header: true,
          child: Text('¿Qué tan segura es tu web?',
              style: (mobile ? tt.headlineLarge : tt.displayMedium)?.copyWith(fontWeight: FontWeight.bold)),
        ),
        const SizedBox(height: Space.x3),
        Text('Descúbrelo en 10 segundos: HTTPS, certificado, cabeceras, cookies y DNS, con la guía para arreglar cada fallo.',
            style: tt.bodyLarge),
        const SizedBox(height: Space.x6),
        _form(loading, mobile),
        if (loading)
          const Padding(padding: EdgeInsets.all(Space.x6), child: Center(child: RadarScan())),
        if (s.status == ScanStatus.error)
          Padding(
            padding: const EdgeInsets.only(top: Space.x4),
            child: SurfaceCard(
              child: Row(children: [
                Icon(Icons.error, color: ShieldTokens.of(context).high),
                const SizedBox(width: Space.x3),
                Expanded(child: Semantics(liveRegion: true, child: Text(s.error ?? 'Error'))),
              ]),
            ),
          ),
        const SizedBox(height: Space.x12),
        const ImpactCounter(),
        const SizedBox(height: Space.x12),
        _section('Por qué ShieldScan'),
        _benefits(context),
        const SizedBox(height: Space.x12),
        _section('Precios'),
        const PlansGrid(),
        const SizedBox(height: Space.x12),
        _section('Preguntas frecuentes'),
        const _Faq(),
      ]),
    );
  }

  Widget _section(String t) => Padding(
        padding: const EdgeInsets.only(bottom: Space.x4),
        child: Semantics(header: true, child: Text(t, style: Theme.of(context).textTheme.headlineSmall)),
      );

  Widget _form(bool loading, bool mobile) {
    final field = TextField(
      controller: _ctrl,
      enabled: !loading,
      keyboardType: TextInputType.url,
      textInputAction: TextInputAction.search,
      onSubmitted: (_) => _scan(),
      decoration: const InputDecoration(
        labelText: 'Dominio o URL',
        hintText: 'tusitio.com',
        prefixIcon: Icon(Icons.language),
      ),
    );
    final button = FilledButton.icon(
      onPressed: loading ? null : _scan,
      icon: const Icon(Icons.radar),
      label: const Text('Escanear'),
    );
    return mobile
        ? Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [field, const SizedBox(height: Space.x3), button])
        : Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
            Expanded(child: field),
            const SizedBox(width: Space.x3),
            SizedBox(height: 56, child: button),
          ]);
  }

  Widget _benefits(BuildContext context) {
    const items = [
      (Icons.lock_outline, 'Solo análisis pasivo', 'Nunca atacamos ni escaneamos puertos: solo leemos información pública.'),
      (Icons.build_outlined, 'Arreglos listos para copiar', 'Ejemplos para Nginx, Apache, Cloudflare, Vercel y WordPress.'),
      (Icons.notifications_active_outlined, 'Monitoreo y alertas', 'Te avisamos si baja la nota o el certificado está por vencer.'),
    ];
    final cols = columnsOf(context);
    return LayoutBuilder(builder: (_, c) {
      final w = (c.maxWidth - (cols - 1) * Space.x4) / cols;
      return Wrap(spacing: Space.x4, runSpacing: Space.x4, children: [
        for (final i in items)
          SizedBox(
            width: w,
            child: SurfaceCard(
              padding: const EdgeInsets.all(Space.x6),
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Icon(i.$1, color: Theme.of(context).colorScheme.primary, size: 32),
                const SizedBox(height: Space.x3),
                Text(i.$2, style: Theme.of(context).textTheme.titleMedium),
                const SizedBox(height: Space.x2),
                Text(i.$3),
              ]),
            ),
          ),
      ]);
    });
  }
}

class _Faq extends StatelessWidget {
  const _Faq();
  @override
  Widget build(BuildContext context) {
    const qa = [
      ('¿Es legal escanear cualquier sitio?', 'Solo debes escanear sitios propios o con permiso. Hacemos revisiones pasivas.'),
      ('¿Guardan mis datos?', 'Las IP se guardan solo como hash con sal y se borran a los 30 días.'),
      ('¿Puedo cancelar cuando quiera?', 'Sí, en cualquier momento y con reembolso en los primeros 7 días.'),
    ];
    return Column(children: [
      for (final q in qa)
        Padding(
          padding: const EdgeInsets.only(bottom: Space.x2),
          child: SurfaceCard(
            padding: EdgeInsets.zero,
            child: ExpansionTile(
              shape: const Border(),
              collapsedShape: const Border(),
              title: Text(q.$1),
              childrenPadding: const EdgeInsets.fromLTRB(Space.x4, 0, Space.x4, Space.x4),
              expandedAlignment: Alignment.centerLeft,
              children: [Text(q.$2)],
            ),
          ),
        ),
    ]);
  }
}
