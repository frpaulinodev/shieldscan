// ignore_for_file: deprecated_member_use
// Pie de página y documentos legales (Markdown en assets/legal). by FR · FRPROGRAMITY
import 'package:flutter/material.dart';
import 'package:flutter/services.dart' show rootBundle;
import 'package:go_router/go_router.dart';

import '../../core/theme/tokens.dart';
import '../../core/widgets/app_shell.dart';
import '../../core/widgets/components.dart';

const legalNotice = 'Plantilla generada; revisar con un abogado antes de lanzar.';

/// Documentos legales: slug de la ruta → etiqueta corta (pie de página).
const legalDocs = <String, String>{
  'terminos': 'Términos',
  'privacidad': 'Privacidad',
  'reembolsos': 'Reembolsos',
  'cookies': 'Cookies',
  'uso-aceptable': 'Uso aceptable',
  'divulgacion': 'Divulgación responsable',
};

class AppFooter extends StatelessWidget {
  const AppFooter({super.key});
  @override
  Widget build(BuildContext context) => Center(
        child: Column(children: [
          Wrap(spacing: Space.x2, alignment: WrapAlignment.center, children: [
            for (final e in legalDocs.entries)
              TextButton(onPressed: () => context.go('/legal/${e.key}'), child: Text(e.value)),
          ]),
          Text('© 2026 ShieldScan · by FR · FRPROGRAMITY',
              textAlign: TextAlign.center, style: Theme.of(context).textTheme.bodySmall),
        ]),
      );
}

/// Carga el Markdown de un documento; falla si el slug no existe.
Future<String> Function(String) legalLoader = loadLegalDoc;

Future<String> loadLegalDoc(String doc) {
  if (!legalDocs.containsKey(doc)) return Future.error('Documento no encontrado');
  return rootBundle.loadString('assets/legal/$doc.md');
}

/// Pantalla de un documento legal.
class LegalPage extends StatefulWidget {
  const LegalPage({super.key, required this.doc, this.loader});
  final String doc;
  final Future<String> Function(String)? loader;
  @override
  State<LegalPage> createState() => _LegalPageState();
}

class _LegalPageState extends State<LegalPage> {
  late Future<String> _future = (widget.loader ?? legalLoader)(widget.doc);

  @override
  void didUpdateWidget(LegalPage old) {
    super.didUpdateWidget(old);
    if (old.doc != widget.doc) _future = (widget.loader ?? legalLoader)(widget.doc);
  }

  @override
  Widget build(BuildContext context) => AppShell(
        title: 'Legal',
        child: FutureBuilder<String>(
          future: _future,
          builder: (context, snap) {
            if (snap.hasError) {
              return const EmptyState(
                icon: Icons.error_outline,
                title: 'No pudimos cargar el documento',
                message: 'Vuelve a intentarlo más tarde.',
              );
            }
            if (!snap.hasData) return const Center(child: CircularProgressIndicator());
            return MarkdownView(snap.data!);
          },
        ),
      );
}

/// Renderizador mínimo de Markdown: títulos, listas, tablas, citas, negritas, código y enlaces (como texto).
class MarkdownView extends StatelessWidget {
  const MarkdownView(this.source, {super.key});
  final String source;

  static final _link = RegExp(r'\[([^\]]+)\]\([^)]*\)');
  static final _inline = RegExp(r'\*\*(.+?)\*\*|`(.+?)`');

  TextSpan _spans(String text, TextStyle base, TextStyle mono) {
    text = text.replaceAllMapped(_link, (m) => m[1]!);
    final out = <InlineSpan>[];
    var i = 0;
    for (final m in _inline.allMatches(text)) {
      if (m.start > i) out.add(TextSpan(text: text.substring(i, m.start)));
      out.add(m[1] != null
          ? TextSpan(text: m[1], style: const TextStyle(fontWeight: FontWeight.w700))
          : TextSpan(text: m[2], style: mono));
      i = m.end;
    }
    if (i < text.length) out.add(TextSpan(text: text.substring(i)));
    return TextSpan(style: base, children: out);
  }

  @override
  Widget build(BuildContext context) {
    final t = Theme.of(context).textTheme;
    final mono = TextStyle(fontFamily: 'monospace', backgroundColor: Theme.of(context).colorScheme.onSurface.withOpacity(0.08));
    final body = t.bodyLarge ?? const TextStyle();
    final kids = <Widget>[];
    for (final raw in source.split('\n')) {
      final line = raw.trimRight();
      if (line.isEmpty) continue;
      Widget w;
      if (line.startsWith('# ')) {
        w = Semantics(header: true, child: Text(line.substring(2), style: t.headlineMedium));
      } else if (line.startsWith('## ')) {
        w = Padding(
            padding: const EdgeInsets.only(top: Space.x3),
            child: Semantics(header: true, child: Text(line.substring(3), style: t.titleMedium)));
      } else if (line.startsWith('> ')) {
        w = Text(line.substring(2), style: const TextStyle(fontStyle: FontStyle.italic));
      } else if (line.startsWith('- ')) {
        w = Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
          const Padding(padding: EdgeInsets.only(right: Space.x2), child: Text('•')),
          Expanded(child: SelectableText.rich(_spans(line.substring(2), body, mono))),
        ]);
      } else if (line.startsWith('|')) {
        if (RegExp(r'^\|[\s|:-]+\|$').hasMatch(line)) continue; // separador de tabla
        final cells = line.substring(1, line.length - 1).split('|').map((c) => c.trim()).toList();
        w = Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
          for (final c in cells) Expanded(child: SelectableText.rich(_spans(c, body, mono))),
        ]);
      } else {
        w = SelectableText.rich(_spans(line, body, mono));
      }
      kids.add(Padding(padding: const EdgeInsets.only(bottom: Space.x2), child: w));
    }
    return Column(crossAxisAlignment: CrossAxisAlignment.start, children: kids);
  }
}
