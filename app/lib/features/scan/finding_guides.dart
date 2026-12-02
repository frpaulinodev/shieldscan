// ignore_for_file: deprecated_member_use
// Guías de arreglo por plataforma de un hallazgo. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';

import '../../core/widgets/components.dart';

const guideOrder = ['nginx', 'apache', 'cloudflare', 'vercel', 'wordpress'];
const guideLabels = {
  'nginx': 'Nginx',
  'apache': 'Apache',
  'cloudflare': 'Cloudflare',
  'vercel': 'Vercel',
  'wordpress': 'WordPress',
};

/// Devuelve las guías ordenadas (conocidas primero) y descarta valores vacíos.
List<MapEntry<String, String>> sortedGuides(Object? raw) {
  if (raw is! Map) return const [];
  final m = <String, String>{
    for (final e in raw.entries)
      if (e.value is String && (e.value as String).isNotEmpty) '${e.key}': e.value as String,
  };
  final keys = [...guideOrder.where(m.containsKey), ...m.keys.where((k) => !guideOrder.contains(k))];
  return [for (final k in keys) MapEntry(k, m[k]!)];
}

/// Pestañas (Nginx, Apache…) con el arreglo de cada plataforma + enlace a docs.
class FindingGuides extends StatelessWidget {
  const FindingGuides({super.key, required this.guides, this.docs});
  final List<MapEntry<String, String>> guides;
  final String? docs;

  @override
  Widget build(BuildContext context) {
    if (guides.isEmpty && (docs == null || docs!.isEmpty)) return const SizedBox.shrink();
    return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
      if (guides.isNotEmpty)
        DefaultTabController(
          length: guides.length,
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
            TabBar(
              isScrollable: true,
              tabAlignment: TabAlignment.start,
              tabs: [for (final g in guides) Tab(text: guideLabels[g.key] ?? g.key)],
            ),
            const SizedBox(height: 8),
            // Un solo hijo visible a la vez, sin alto fijo.
            Builder(builder: (ctx) {
              final c = DefaultTabController.of(ctx);
              return ListenableBuilder(
                listenable: c,
                builder: (_, __) => CodeSnippet(guides[c.index].value, key: ValueKey(guides[c.index].key)),
              );
            }),
          ]),
        ),
      if (docs != null && docs!.isNotEmpty)
        Padding(
          padding: const EdgeInsets.only(top: 8),
          child: SelectableText('Documentación: $docs', style: const TextStyle(decoration: TextDecoration.underline)),
        ),
    ]);
  }
}
