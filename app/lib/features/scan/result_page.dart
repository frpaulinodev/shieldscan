// ignore_for_file: deprecated_member_use
// Pantalla de resultado. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../core/responsive.dart';
import '../../core/theme/tokens.dart';
import '../../core/widgets/app_shell.dart';
import '../../core/widgets/components.dart';
import '../history/history_chart.dart';
import '../history/history_store.dart';
import 'finding_card.dart';
import 'scan_controller.dart';

class ResultPage extends ConsumerWidget {
  const ResultPage({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final s = ref.watch(scanProvider);
    final r = s.report;
    if (r == null) {
      return AppShell(
        title: 'Resultado',
        child: EmptyState(
          icon: Icons.radar,
          title: 'Todavía no has escaneado nada',
          message: 'Escribe un dominio en el inicio para ver su nota y cómo mejorarla.',
          action: FilledButton(onPressed: () => context.go('/'), child: const Text('Ir a escanear')),
        ),
      );
    }
    final findings = [for (final f in (r['findings'] as List? ?? const [])) Map<String, dynamic>.from(f as Map)];
    final bad = findings.where((f) => severityOf(f['severity']) != Severity.ok).length;
    final tt = Theme.of(context).textTheme;
    final header = [
      ScoreGauge(score: (r['score'] as num).toInt(), grade: '${r['grade']}'),
      const SizedBox(width: Space.x6, height: Space.x4),
      Expanded(
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
          Text(s.host, style: tt.headlineSmall),
          const SizedBox(height: Space.x2),
          Text(bad == 0 ? 'No encontramos problemas. ¡Buen trabajo!' : '$bad hallazgo(s) por revisar de ${findings.length}.'),
        ]),
      ),
    ];
    return AppShell(
      title: 'Resultado',
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
        isMobile(context)
            ? Column(children: [header[0], const SizedBox(height: Space.x4), Text(s.host, style: tt.headlineSmall)])
            : Row(children: header),
        const SizedBox(height: Space.x6),
        Text('Evolución de la nota', style: tt.titleMedium),
        const SizedBox(height: Space.x2),
        HistoryChart(entries: HistoryStore.instance.forHost(s.host)),
        const SizedBox(height: Space.x6),
        Text('Hallazgos', style: tt.titleMedium),
        const SizedBox(height: Space.x3),
        for (var i = 0; i < findings.length; i++)
          Padding(padding: const EdgeInsets.only(bottom: Space.x3), child: FindingCard(finding: findings[i], index: i)),
        if (bad > 0) ...[
          const SizedBox(height: Space.x3),
          SurfaceCard(
            highlight: true,
            child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('¿Quieres que lo arreglemos por ti?', style: tt.titleMedium),
              const SizedBox(height: Space.x2),
              const Text('FRPROGRAMITY corrige estos fallos por un precio fijo. O prueba Pro: monitoreo, PDF y alertas.'),
              const SizedBox(height: Space.x3),
              Wrap(spacing: Space.x3, runSpacing: Space.x3, children: [
                FilledButton(onPressed: () => context.go('/precios'), child: const Text('Ver planes')),
              ]),
            ]),
          ),
        ],
      ]),
    );
  }
}
