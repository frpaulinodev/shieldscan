// ignore_for_file: deprecated_member_use
// Pantalla de escaneo y resultado. by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:percent_indicator/circular_percent_indicator.dart';

import '../../core/api_client.dart';
import '../history/history_chart.dart';
import '../history/history_store.dart';
import '../legal/legal.dart';
import 'finding_guides.dart';

class ScanPage extends StatefulWidget {
  const ScanPage({super.key});
  @override
  State<ScanPage> createState() => _ScanPageState();
}

class _ScanPageState extends State<ScanPage> {
  final _ctrl = TextEditingController();
  Map<String, dynamic>? _report;
  String? _error;
  bool _loading = false;

  Future<void> _scan() async {
    if (_ctrl.text.trim().isEmpty) return;
    setState(() { _loading = true; _error = null; _report = null; });
    try {
      final res = await ApiClient.scan(_ctrl.text.trim());
      if (res.ok) {
        HistoryStore.instance.add(ScanEntry(
          host: _ctrl.text.trim(),
          score: (res.data['score'] as num).toInt(),
          grade: res.data['grade'] as String,
          at: DateTime.now(),
        ));
      }
      setState(() => res.ok ? _report = res.data : _error = res.data['error']);
    } catch (_) {
      setState(() => _error = 'No se pudo conectar con el servidor.');
    } finally {
      setState(() => _loading = false);
    }
  }

  Color _sev(String s) => switch (s) {
        'ok' => const Color(0xFF00E5A8),
        'low' => const Color(0xFFFFC94D),
        'medium' => const Color(0xFFFF8A3D),
        _ => const Color(0xFFFF4D6D),
      };

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 760),
          child: ListView(padding: const EdgeInsets.all(24), children: [
            const SizedBox(height: 32),
            Row(children: [
              const Icon(Icons.shield_rounded, size: 40, color: Color(0xFF00E5A8)),
              const SizedBox(width: 12),
              Text('ShieldScan', style: Theme.of(context).textTheme.displaySmall?.copyWith(fontWeight: FontWeight.bold)),
            ]),
            const Text('¿Qué tan segura es tu web? Descúbrelo en 10 segundos.'),
            const SizedBox(height: 24),
            Row(children: [
              Expanded(
                child: TextField(
                  controller: _ctrl,
                  onSubmitted: (_) => _scan(),
                  decoration: InputDecoration(
                    hintText: 'tusitio.com',
                    prefixIcon: const Icon(Icons.language),
                    filled: true,
                    border: OutlineInputBorder(borderRadius: BorderRadius.circular(14)),
                  ),
                ),
              ),
              const SizedBox(width: 12),
              FilledButton.icon(
                onPressed: _loading ? null : _scan,
                icon: _loading
                    ? const SizedBox(width: 18, height: 18, child: CircularProgressIndicator(strokeWidth: 2))
                    : const Icon(Icons.radar),
                label: const Text('Escanear'),
                style: FilledButton.styleFrom(padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 20)),
              ),
            ]),
            if (_error != null) ...[
              const SizedBox(height: 16),
              Card(color: const Color(0x33FF4D6D), child: ListTile(leading: const Icon(Icons.error_outline), title: Text(_error!))),
            ],
            if (_report != null) ..._results(_report!),
            const SizedBox(height: 40),
            const AppFooter(),
          ]),
        ),
      ),
    );
  }

  List<Widget> _results(Map<String, dynamic> r) {
    final score = (r['score'] as num).toInt();
    final color = score >= 80 ? _sev('ok') : score >= 50 ? _sev('medium') : _sev('high');
    return [
      const SizedBox(height: 32),
      Center(
        child: CircularPercentIndicator(
          radius: 80, lineWidth: 14, percent: score / 100, animation: true,
          progressColor: color, backgroundColor: Colors.white10,
          circularStrokeCap: CircularStrokeCap.round,
          center: Column(mainAxisSize: MainAxisSize.min, children: [
            Text(r['grade'], style: TextStyle(fontSize: 44, fontWeight: FontWeight.bold, color: color)),
            Text('$score / 100'),
          ]),
        ),
      ),
      const SizedBox(height: 24),
      Text('Evolución de la nota', style: Theme.of(context).textTheme.titleMedium),
      const SizedBox(height: 8),
      HistoryChart(entries: HistoryStore.instance.forHost(_ctrl.text.trim())),
      const SizedBox(height: 24),
      for (final f in r['findings'])
        Card(
          child: ExpansionTile(
            leading: Icon(f['severity'] == 'ok' ? Icons.check_circle : Icons.warning_rounded, color: _sev(f['severity'])),
            title: Text(f['title']),
            subtitle: Text(f['detail']),
            expandedCrossAxisAlignment: CrossAxisAlignment.start,
            childrenPadding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
            children: [
              if (f['fix'] != null)
                Padding(
                  padding: const EdgeInsets.only(bottom: 12),
                  child: SelectableText('Cómo arreglarlo: ${f['fix']}', style: const TextStyle(color: Color(0xFF9FB3FF))),
                ),
              FindingGuides(guides: sortedGuides(f['guides']), docs: f['docs'] as String?),
            ],
          ),
        ),
      const SizedBox(height: 16),
      Card(
        color: const Color(0x2200E5A8),
        child: ListTile(
          leading: const Icon(Icons.workspace_premium, color: Color(0xFF00E5A8)),
          title: const Text('ShieldScan Pro — \$7/mes'),
          subtitle: const Text('Escaneos ilimitados, monitoreo semanal y alertas por email.'),
          trailing: FilledButton(onPressed: () {}, child: const Text('Mejorar')),
        ),
      ),
    ];
  }
}
