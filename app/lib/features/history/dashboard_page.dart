// ignore_for_file: deprecated_member_use
// Dashboard: historial y monitores. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/theme/tokens.dart';
import '../../core/widgets/app_shell.dart';
import '../../core/widgets/components.dart';
import 'history_chart.dart';
import 'history_store.dart';

class DashboardPage extends StatelessWidget {
  const DashboardPage({super.key});

  @override
  Widget build(BuildContext context) => AppShell(
        title: 'Panel',
        child: ListenableBuilder(
          listenable: HistoryStore.instance,
          builder: (context, _) {
            final all = HistoryStore.instance.entries;
            final tt = Theme.of(context).textTheme;
            final last = all.isEmpty ? null : all.last;
            return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
              Text('Historial', style: tt.titleMedium),
              const SizedBox(height: Space.x3),
              if (last == null)
                SurfaceCard(
                  child: EmptyState(
                    icon: Icons.history,
                    title: 'Sin escaneos todavía',
                    message: 'Tus escaneos aparecerán aquí con su evolución.',
                    action: FilledButton(onPressed: () => context.go('/'), child: const Text('Escanear un sitio')),
                  ),
                )
              else ...[
                SurfaceCard(child: HistoryChart(entries: HistoryStore.instance.forHost(last.host))),
                const SizedBox(height: Space.x3),
                for (final e in all.reversed.take(10))
                  Padding(
                    padding: const EdgeInsets.only(bottom: Space.x2),
                    child: SurfaceCard(
                      child: Row(children: [
                        Expanded(child: Text(e.host, style: tt.titleMedium)),
                        Text('${e.grade} · ${e.score}/100'),
                      ]),
                    ),
                  ),
              ],
              const SizedBox(height: Space.x8),
              Text('Monitores', style: tt.titleMedium),
              const SizedBox(height: Space.x3),
              SurfaceCard(
                child: EmptyState(
                  icon: Icons.notifications_active_outlined,
                  title: 'Aún no tienes monitores',
                  message: 'Con Pro vigilamos tu sitio cada semana y te avisamos si baja la nota.',
                  action: OutlinedButton(onPressed: () => context.go('/precios'), child: const Text('Ver planes')),
                ),
              ),
            ]);
          },
        ),
      );
}
