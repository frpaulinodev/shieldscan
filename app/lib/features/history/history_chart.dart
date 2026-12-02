// ignore_for_file: deprecated_member_use
// Gráfico de la evolución de la nota con fl_chart. by FR · FRPROGRAMITY
import 'package:fl_chart/fl_chart.dart';
import 'package:flutter/material.dart';

import 'history_store.dart';

class HistoryChart extends StatelessWidget {
  const HistoryChart({super.key, required this.entries});
  final List<ScanEntry> entries;

  @override
  Widget build(BuildContext context) {
    if (entries.isEmpty) {
      return const Padding(
        padding: EdgeInsets.all(16),
        child: Text('Aún no hay escaneos. Escanea un sitio para ver su evolución.'),
      );
    }
    final spots = [for (var i = 0; i < entries.length; i++) FlSpot(i.toDouble(), entries[i].score.toDouble())];
    return Semantics(
      label: 'Evolución de la nota: ${entries.map((e) => '${e.score} (${e.grade})').join(', ')}',
      child: SizedBox(
        height: 180,
        child: LineChart(LineChartData(
          minY: 0,
          maxY: 100,
          minX: 0,
          maxX: entries.length == 1 ? 1 : (entries.length - 1).toDouble(),
          gridData: const FlGridData(drawVerticalLine: false),
          borderData: FlBorderData(show: false),
          titlesData: const FlTitlesData(
            topTitles: AxisTitles(),
            rightTitles: AxisTitles(),
            bottomTitles: AxisTitles(),
            leftTitles: AxisTitles(sideTitles: SideTitles(showTitles: true, reservedSize: 32, interval: 25)),
          ),
          lineBarsData: [
            LineChartBarData(
              spots: spots,
              isCurved: false,
              color: Theme.of(context).colorScheme.primary,
              barWidth: 3,
              dotData: const FlDotData(show: true),
              belowBarData: BarAreaData(show: true, color: Theme.of(context).colorScheme.primary.withOpacity(0.15)),
            ),
          ],
        )),
      ),
    );
  }
}
