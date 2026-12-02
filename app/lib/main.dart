// ShieldScan — app Flutter (web, Android, iOS, escritorio). by FR · FRPROGRAMITY
import 'dart:convert';
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:http/http.dart' as http;
import 'package:percent_indicator/circular_percent_indicator.dart';

const apiUrl = String.fromEnvironment('API_URL', defaultValue: 'http://localhost:8080');

void main() => runApp(const ShieldScanApp());

class ShieldScanApp extends StatelessWidget {
  const ShieldScanApp({super.key});
  @override
  Widget build(BuildContext context) => MaterialApp(
        title: 'ShieldScan by FR',
        debugShowCheckedModeBanner: false,
        theme: ThemeData(
          brightness: Brightness.dark,
          colorSchemeSeed: const Color(0xFF00E5A8),
          scaffoldBackgroundColor: const Color(0xFF0B1020),
          textTheme: GoogleFonts.spaceGroteskTextTheme(ThemeData.dark().textTheme),
          useMaterial3: true,
        ),
        home: const ScanPage(),
      );
}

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
      final r = await http.post(Uri.parse('$apiUrl/api/scan'),
          headers: {'Content-Type': 'application/json'},
          body: jsonEncode({'url': _ctrl.text.trim()}));
      final data = jsonDecode(utf8.decode(r.bodyBytes));
      setState(() => r.statusCode == 200 ? _report = data : _error = data['error']);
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
            const _Footer(),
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
      for (final f in r['findings'])
        Card(
          child: ExpansionTile(
            leading: Icon(f['severity'] == 'ok' ? Icons.check_circle : Icons.warning_rounded, color: _sev(f['severity'])),
            title: Text(f['title']),
            subtitle: Text(f['detail']),
            children: [
              if (f['fix'] != null)
                Padding(
                  padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
                  child: SelectableText('Cómo arreglarlo: ${f['fix']}', style: const TextStyle(color: Color(0xFF9FB3FF))),
                ),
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

class _Footer extends StatelessWidget {
  const _Footer();
  @override
  Widget build(BuildContext context) => Column(children: [
        Wrap(spacing: 16, alignment: WrapAlignment.center, children: [
          TextButton(onPressed: () => _legal(context, 'Política de privacidad', privacy), child: const Text('Privacidad')),
          TextButton(onPressed: () => _legal(context, 'Términos de uso', terms), child: const Text('Términos')),
        ]),
        const Text('© 2026 ShieldScan · by FR · FRPROGRAMITY', style: TextStyle(color: Colors.white54)),
      ]);

  void _legal(BuildContext c, String t, String body) => showDialog(
      context: c,
      builder: (_) => AlertDialog(title: Text(t), content: SingleChildScrollView(child: Text(body)),
          actions: [TextButton(onPressed: () => Navigator.pop(c), child: const Text('Cerrar'))]));
}

const privacy = 'ShieldScan solo analiza información pública de los sitios web (cabeceras HTTP y certificado). '
    'No guardamos las URLs escaneadas ni datos personales. La dirección IP se usa de forma temporal '
    'para aplicar el límite diario gratuito y se borra cada 24 horas. No vendemos ni compartimos datos.';
const terms = 'Solo escanea sitios que te pertenecen o que tienes permiso para analizar. ShieldScan hace '
    'revisiones pasivas y no ataca ni explota vulnerabilidades. Los resultados son orientativos y no '
    'sustituyen una auditoría profesional. Servicio ofrecido "tal cual" por FRPROGRAMITY.';
