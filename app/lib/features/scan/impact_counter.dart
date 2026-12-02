// ignore_for_file: deprecated_member_use
// Contador público de impacto. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/api_client.dart';
import '../../core/theme/tokens.dart';
import '../../core/widgets/components.dart';

class Impact {
  const Impact(this.findingsDetected, this.sitesImproved);
  final int findingsDetected;
  final int sitesImproved;

  factory Impact.fromJson(Map<String, dynamic> j) =>
      Impact((j['findingsDetected'] as num?)?.toInt() ?? 0, (j['sitesImproved'] as num?)?.toInt() ?? 0);
}

/// Carga los contadores; si la API no responde, la sección simplemente no se muestra.
final impactProvider = FutureProvider<Impact?>((ref) async {
  try {
    final r = await ApiClient.impact();
    return r.ok ? Impact.fromJson(r.data) : null;
  } catch (_) {
    return null;
  }
});

class ImpactCounter extends ConsumerWidget {
  const ImpactCounter({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final impact = ref.watch(impactProvider);
    return impact.when(
      loading: () => const SizedBox(height: 96, child: Center(child: CircularProgressIndicator())),
      error: (_, __) => const SizedBox.shrink(),
      data: (i) => i == null
          ? const SizedBox.shrink()
          : Wrap(spacing: Space.x4, runSpacing: Space.x4, children: [
              _Stat(Icons.bug_report_outlined, i.findingsDetected, 'fallos de seguridad detectados'),
              _Stat(Icons.trending_up, i.sitesImproved, 'sitios que mejoraron su nota'),
            ]),
    );
  }
}

class _Stat extends StatelessWidget {
  const _Stat(this.icon, this.value, this.label);
  final IconData icon;
  final int value;
  final String label;

  @override
  Widget build(BuildContext context) {
    final tt = Theme.of(context).textTheme;
    return Semantics(
      label: '$value $label',
      excludeSemantics: true,
      child: SizedBox(
        width: 260,
        child: SurfaceCard(
          padding: const EdgeInsets.all(Space.x6),
          child: Row(children: [
            Icon(icon, color: Theme.of(context).colorScheme.primary, size: 32),
            const SizedBox(width: Space.x3),
            Expanded(
              child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
                Text('$value', style: tt.headlineMedium?.copyWith(fontWeight: FontWeight.bold)),
                Text(label, style: tt.bodySmall),
              ]),
            ),
          ]),
        ),
      ),
    );
  }
}
