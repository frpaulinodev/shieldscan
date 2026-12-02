// ignore_for_file: deprecated_member_use
import 'package:fl_chart/fl_chart.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shieldscan/features/history/history_chart.dart';
import 'package:shieldscan/features/history/history_store.dart';

void main() {
  test('forHost filtra y conserva el orden', () {
    final s = HistoryStore.forTest();
    final t = DateTime(2026);
    s.add(ScanEntry(host: 'a.com', score: 50, grade: 'C', at: t));
    s.add(ScanEntry(host: 'b.com', score: 90, grade: 'A', at: t));
    s.add(ScanEntry(host: 'a.com', score: 80, grade: 'B', at: t));
    expect(s.forHost('a.com').map((e) => e.score), [50, 80]);
  });

  testWidgets('HistoryChart vacío muestra mensaje', (t) async {
    await t.pumpWidget(const MaterialApp(home: HistoryChart(entries: [])));
    expect(find.textContaining('Aún no hay escaneos'), findsOneWidget);
  });

  testWidgets('HistoryChart con datos dibuja LineChart', (t) async {
    final e = [ScanEntry(host: 'a.com', score: 60, grade: 'C', at: DateTime(2026))];
    await t.pumpWidget(MaterialApp(home: Scaffold(body: HistoryChart(entries: e))));
    expect(find.byType(LineChart), findsOneWidget);
  });
}
