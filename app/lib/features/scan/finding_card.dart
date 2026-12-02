// ignore_for_file: deprecated_member_use
// Tarjeta de un hallazgo, con aparición en cascada. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:flutter_animate/flutter_animate.dart';

import '../../core/responsive.dart';
import '../../core/theme/tokens.dart';
import '../../core/widgets/components.dart';
import 'finding_guides.dart';

class FindingCard extends StatelessWidget {
  const FindingCard({super.key, required this.finding, this.index = 0});
  final Map<String, dynamic> finding;
  final int index;

  @override
  Widget build(BuildContext context) {
    final f = finding;
    final tt = Theme.of(context).textTheme;
    final card = SurfaceCard(
      padding: EdgeInsets.zero,
      child: ExpansionTile(
        shape: const Border(),
        collapsedShape: const Border(),
        tilePadding: const EdgeInsets.symmetric(horizontal: Space.x4, vertical: Space.x1),
        expandedCrossAxisAlignment: CrossAxisAlignment.start,
        childrenPadding: const EdgeInsets.fromLTRB(Space.x4, 0, Space.x4, Space.x4),
        title: Wrap(spacing: Space.x3, runSpacing: Space.x2, crossAxisAlignment: WrapCrossAlignment.center, children: [
          SeverityChip(severityOf(f['severity'])),
          Text('${f['title']}', style: tt.titleMedium),
        ]),
        subtitle: Padding(padding: const EdgeInsets.only(top: Space.x2), child: Text('${f['detail']}')),
        children: [
          if (f['fix'] != null)
            Padding(
              padding: const EdgeInsets.only(bottom: Space.x3),
              child: SelectableText('Cómo arreglarlo: ${f['fix']}'),
            ),
          FindingGuides(guides: sortedGuides(f['guides']), docs: f['docs'] as String?),
        ],
      ),
    );
    if (reduceMotion(context)) return card;
    return card
        .animate(delay: Duration(milliseconds: 70 * index.clamp(0, 12)))
        .fadeIn(duration: 350.ms)
        .slideY(begin: 0.08, end: 0, duration: 350.ms, curve: Curves.easeOut);
  }
}
